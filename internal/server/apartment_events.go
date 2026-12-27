// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The apartment's merged stream (AP Apartments v1.4, Block 7b): GET
// /api/v1/apartments/{id}/events carries the events of the apartment's
// rooms of every Cube the apartment holds rooms of, and their devices'.
//
// One channel is subscribed to each Cube's runtime, under that runtime's
// subsMu, by a subscriber of its own that holds the Cube's room numbers
// (subscriber.rooms): the replay and the live path go through the same
// sees, so that both drop the same events. Of the events of a room and its
// devices (aptKinds) it keeps those that resolve to a held room
// (runtime.markRoom); the Cube's own events, the server's and the users'
// notifications are none of them.
//
// The stream's id is the whole cursor, "<part>:<epoch>-<seq>" for each
// Cube it has read from, joined by ",": part is the Cube's keyed part
// (store.CubeKey, P2), epoch-seq the id of the Cube's own stream. A part
// the cursor lacks, or has an id of that the Cube's ring cannot resume
// (another epoch, one not issued, a malformed one, one the ring dropped),
// is a "resync" for that Cube alone, which names it in "cube", followed by
// the state of the Cube's held rooms' devices; the other Cubes resume. The
// events replayed are merged by their times; each Cube's own order stands,
// and the live events come as they arrive, so that the stream promises no
// order between the events of two Cubes.

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// aptMember is a Cube of an apartment with the uids of its held rooms
// (those not lost) and the runtime that serves it, nil for a Cube that is
// not served; Block 9's scope check and the keep-alive's membership check
// compare them.
type aptMember struct {
	serial string
	rt     *runtime
	uids   []string // sorted
}

// aptMembers lists the Cubes of the apartment's rooms, in the order of
// their serials; for a scoped principal only the rooms of its scope.
func (s *Server) aptMembers(p *principal, a store.Apartment) []aptMember {
	var out []aptMember
	for _, ar := range a.Rooms {
		if ar.Lost || !roomScoped(p, ar.RoomUUID) {
			continue
		}
		i := slices.IndexFunc(out, func(m aptMember) bool { return m.serial == ar.Cube })
		if i < 0 {
			out = append(out, aptMember{serial: ar.Cube, rt: s.runtimeOfSerial(ar.Cube)})
			i = len(out) - 1
		}
		out[i].uids = append(out[i].uids, ar.RoomUUID)
	}
	for i := range out {
		slices.Sort(out[i].uids)
	}
	slices.SortFunc(out, func(a, b aptMember) int { return cmp.Compare(a.serial, b.serial) })
	return out
}

// sameMembers reports whether two lists name the same Cubes, served by the
// same runtimes, with the same rooms.
func sameMembers(a, b []aptMember) bool {
	return slices.EqualFunc(a, b, func(x, y aptMember) bool {
		return x.serial == y.serial && x.rt == y.rt && slices.Equal(x.uids, y.uids)
	})
}

// streamAdmitted asks whether the caller of an open stream would be let in
// now, at a keep-alive or a nudge: a stream outlives neither a key
// revoked, nor the first user of an open server (auth.go), nor a key's
// list of addresses narrowed past the stream's (AP KeyLife v1.3, D44-A).
// It returns the principal as it is now.
//
// A stream also ends where its caller's scope is no longer the one it was
// opened with (sameScope): the scope of a ticket's stream is its redeem's
// (auth.go), a scope changed by a write ends it at the next keep-alive or
// nudge, and the client resumes with a new ticket. The end by the clock
// is the stream's timer on the scope's until (AP Apartments v1.5, Block
// 11); a scope that the clock moved is seen here too, at the next
// keep-alive, which only ends a stream the clock would end.
func (s *Server) streamAdmitted(r *http.Request, p *principal) (*principal, bool) {
	return s.streamAdmittedHolding(r, p, "read")
}

// streamAdmittedHolding is streamAdmitted of a stream whose caller needs
// the capability need.
func (s *Server) streamAdmittedHolding(r *http.Request, p *principal, need string) (*principal, bool) {
	q, ok := s.admittedHolding(r.Context(), p, need)
	if ok && s.keyFromRefused(r.Context(), q.token, s.fromOf(r)) != nil {
		ok = false
	}
	if ok && !sameScope(p.scope, q.scope) {
		ok = false
	}
	// a scoped stream's timer and its bound on events are fixed at its
	// opening: a write that moves the scope's until (a zone changed, a stay
	// shortened) ends it, and the client opens one with the new until (AP
	// Apartments v1.5, Block 11, item 2)
	if ok && p.scope != nil && q.scope != nil && !p.scope.Until.Equal(q.scope.Until) {
		ok = false
	}
	return q, ok
}

// aptStillHeld asks, at a keep-alive, whether an apartment's stream goes
// on: the apartment is still there and the caller's, the caller still
// holds apartments, and the apartment's Cubes and rooms are those the
// stream opened with (was). A stream that fails it ends, and the client
// resumes with a new ticket, its cursor telling what it has. Block 9's
// scope test joins it through apartmentScoped.
func (s *Server) aptStillHeld(r *http.Request, q *principal, uid string, was []aptMember) bool {
	if !q.scoped() && !s.allowed(q, "apartments", r) {
		return false
	}
	a, ok, err := s.opts.Store.Apartment(r.Context(), uid)
	if err != nil || !ok || !apartmentScoped(q, a) {
		return false
	}
	return sameMembers(was, s.aptMembers(q, a))
}

// cubeKeyPart is the Cube's keyed part, read from the store each time as
// GET …/rooms reads it, so that both follow the tenant.id (a restore of
// the identity scope changes it).
func (s *Server) cubeKeyPart(rt *runtime) (string, error) {
	return s.opts.Store.CubeKey(rt.cubeSerial())
}

// aptCursor is the cursor of an apartment's stream, by the Cubes' keyed
// parts.
type aptCursor map[string]string

// parseAptCursor reads a cursor: "<part>:<epoch>-<seq>" items joined by
// ",". An item that is not of that form is left out, so that its Cube is a
// resync; the rest of the id is not judged here (runtime.since does).
func parseAptCursor(s string) aptCursor {
	out := aptCursor{}
	for _, item := range strings.Split(s, ",") {
		part, id, ok := strings.Cut(item, ":")
		if !ok || len(part) != 12 || id == "" || strings.ContainsAny(part, ":,-") {
			continue
		}
		out[part] = id
	}
	return out
}

// format is the cursor as the stream writes it: the parts in the order
// given, those it holds an id of.
func (c aptCursor) format(parts []string) string {
	var b strings.Builder
	for _, p := range parts {
		id, ok := c[p]
		if !ok {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(p + ":" + id)
	}
	return b.String()
}

// aptEvent is an event as an apartment's stream writes it: with its
// Cube's keyed part in "cube" (which stands for the found Cube's of a
// cube_found event in the Cube's own stream, an event this one never
// carries).
type aptEvent struct {
	event
	Cube string `json:"cube"`
}

// writeAptEvent writes an event to an apartment's stream, with the cursor
// as its id.
func writeAptEvent(w http.ResponseWriter, ev event, id string) {
	data, _ := json.Marshal(aptEvent{event: ev, Cube: ev.part})
	if id != "" {
		fmt.Fprintf(w, "id: %s\n", id)
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Kind, data)
}

// aptCube is a Cube of an open apartment stream.
type aptCube struct {
	rt   *runtime
	part string
	sub  *subscriber
	// held are the room numbers the stream held as it opened, for the
	// state of its devices
	held map[uint8]bool
	// replay is what the cursor's id resumes, nil with resumed false
	// where the Cube is a resync
	replay  []event
	resumed bool
	head    string // the id of the Cube's newest event as it was subscribed
}

// mergeByTime merges the per-Cube lists of events, each in its own order,
// by the events' times, the Cube of the earlier in the list first for
// equal times: each Cube's order is kept, which a sort by time alone would
// not promise.
func mergeByTime(lists [][]event) []event {
	var out []event
	idx := make([]int, len(lists))
	for {
		best := -1
		for i, l := range lists {
			if idx[i] >= len(l) {
				continue
			}
			if best < 0 || l[idx[i]].Time.Before(lists[best][idx[best]].Time) {
				best = i
			}
		}
		if best < 0 {
			return out
		}
		out = append(out, lists[best][idx[best]])
		idx[best]++
	}
}

// apartmentEvents handles GET /apartments/{id}/events (see the top of the
// file).
func (s *Server) apartmentEvents(w http.ResponseWriter, r *http.Request) error {
	a, _ := r.Context().Value(apartmentKey).(*store.Apartment)
	if a == nil {
		return fail(http.StatusInternalServerError, "the apartment was not resolved")
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		return fail(http.StatusNotImplemented, "streaming not supported")
	}
	kind, err := kindOf(r)
	if err != nil {
		return err
	}
	p := principalOf(r)
	ls := labelsOf(r.Context())
	if lang := r.URL.Query().Get("lang"); lang != "" {
		ls = s.newLabels(r.Context(), p.userID(), lang)
	}
	members := s.aptMembers(p, *a)
	gone, once := make(chan struct{}), new(sync.Once)
	var cubes []*aptCube
	for _, m := range members {
		if m.rt == nil {
			continue
		}
		part, err := s.cubeKeyPart(m.rt)
		if err != nil {
			return fail(http.StatusInternalServerError, "a Cube's key part not made: %v", err)
		}
		sub := &subscriber{user: p.userID(), audit: p.has("audit"), bound: p.throughIntegration(), holds: heldNeeds(p), withheld: p.withheld,
			kind: kind, gone: gone, goneOnce: once, rooms: map[uint8]bool{}, uids: m.uids, part: part}
		if p.scoped() {
			// the scope's until bounds what is sent (AP Apartments v1.5,
			// Block 11, item 2), and its notifications come on this stream
			// (item 5), the Cube's being closed to it
			sub.notices, sub.first, sub.until = true, len(cubes) == 0, p.scope.Until
		}
		cubes = append(cubes, &aptCube{rt: m.rt, part: part, held: map[uint8]bool{}, sub: sub})
	}
	parts := make([]string, len(cubes))
	byPart := make(map[string]*aptCube, len(cubes))
	for i, c := range cubes {
		parts[i], byPart[c.part] = c.part, c
	}
	last := r.Header.Get("Last-Event-ID")
	if last == "" {
		last = r.URL.Query().Get("last_event_id")
	}
	cursor := parseAptCursor(last)
	if p.scoped() {
		// A scoped caller resumes nothing (AP Apartments v1.5, Block 11,
		// item 2): the ring judges its events by today's room set, so that a
		// cursor from an earlier stay would replay what happened between
		// two stays while the ring holds it. Every Cube is a resync across
		// stays, which says so where the client had a cursor, and then the
		// state of its rooms: that sends less than a replay cut at the
		// scope's start would, and the page reads the state anyway. The
		// replay's bound at until (sees) stays as a second guard.
		cursor = aptCursor{}
	}
	ch := make(chan event, 64*max(1, len(cubes)))
	nudged := s.streamNudge.wait()
	// Each Cube's replay and subscription under its own lock, so that no
	// event of it falls between them; the Cubes one after the other, no
	// lock held while another is taken.
	for _, c := range cubes {
		c.rt.subsMu.Lock()
		c.sub.refreshRooms(c.rt.roomInfo())
		for n := range c.sub.rooms {
			c.held[n] = true
		}
		if id, ok := cursor[c.part]; ok {
			c.replay, c.resumed = c.rt.since(id, c.sub)
		}
		c.head = c.rt.streamID(c.rt.seq)
		c.rt.subs[ch] = c.sub
		c.rt.subsMu.Unlock()
	}
	defer func() {
		for _, c := range cubes {
			c.rt.subsMu.Lock()
			delete(c.rt.subs, ch)
			c.rt.subsMu.Unlock()
		}
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	// a scoped principal's answers are all no-store (authorize; AP Apartments
	// v1.5, Block 10, part 10e)
	if !p.scoped() {
		w.Header().Set("Cache-Control", "no-cache")
	}
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	ls.reset()
	cur := aptCursor{}
	var scopedIDs uint64
	write := func(c *aptCube, ev event, withID bool) {
		// the policy of notifications is scopeTold's, by the scope the stream
		// was admitted with, which may be an integration chain's and not
		// the user's own (AP Apartments v1.5, Block 11); holdsRoom only routes
		if p.scoped() && ev.Notification != nil && !s.scopeTold(p.scope, *ev.Notification) {
			return
		}
		if ev.seq != 0 {
			cur[c.part] = c.rt.streamID(ev.seq)
		}
		id := ""
		if withID {
			id = cur.format(parts)
			if p.scoped() {
				// The Cube's ids count the events of every room: their gaps
				// would tell a guest how much the others' rooms do. It resumes
				// nothing, so its id is a count of its own, which only keeps
				// the client sending a Last-Event-ID to be told to resync.
				scopedIDs++
				id = strconv.FormatUint(scopedIDs, 10)
			}
		}
		ev = ls.labelEvent(c.rt, ev)
		if p.scoped() {
			ev = scopedEvent(ev)
			ev = ls.scopedNotification(c.rt, ev)
		}
		writeAptEvent(w, ev, id)
	}
	// A Cube is resumed, or a resync, with the state of its held rooms'
	// devices, whose last event carries the newest id of the Cube.
	// A resumed Cube's item is in the cursor before any event is written,
	// so that the id of an earlier Cube's burst does not lose it.
	var replays [][]event
	for _, c := range cubes {
		if c.resumed {
			cur[c.part] = cursor[c.part]
		}
	}
	for _, c := range cubes {
		if c.resumed {
			replays = append(replays, c.replay)
			continue
		}
		if last != "" {
			writeAptEvent(w, event{Kind: "resync", Source: "system", Level: "info", Time: time.Now(), part: c.part}, "")
		}
		var devs []view.Device
		for _, d := range s.devicesOf(c.rt, kind) {
			if c.held[d.RoomID] {
				devs = append(devs, d)
			}
		}
		for i, d := range devs {
			if i == len(devs)-1 {
				cur[c.part] = c.head
			}
			write(c, event{Kind: "state", Device: d.RFAddress, State: d, Time: time.Now(), part: c.part}, i == len(devs)-1)
		}
		cur[c.part] = c.head
	}
	// A scoped caller's replay is empty (above), and what it is written
	// is stripped of serial, by, effective_user and real_user (scopedEvent).
	for _, ev := range mergeByTime(replays) {
		c := byPart[ev.part]
		write(c, ev, true)
	}
	fl.Flush()
	keep := time.NewTicker(time.Duration(s.streamKeepAlive.Load()))
	defer keep.Stop()
	// keepAlive is the Cube stream's, with the check of the apartment's
	// Cubes and rooms (aptStillHeld) beside the caller's, and the rooms'
	// numbers read anew (a room the Cube deleted drops out of the set).
	keepAlive := func() bool {
		q, ok := s.streamAdmitted(r, p)
		if !ok {
			s.log.Info("event stream ended: its caller is not let in any more", "apartment", a.Key, "remote", s.clientIP(r))
			return false
		}
		if !s.aptStillHeld(r, q, a.UUID, members) {
			s.log.Info("event stream ended: the apartment or the caller's right to it changed", "apartment", a.Key, "remote", s.clientIP(r))
			return false
		}
		audit, holds := q.has("audit"), heldNeeds(q)
		ls.refreshLanguage(q.userID())
		ls.reset()
		for _, c := range cubes {
			c.rt.subsMu.Lock()
			c.sub.audit, c.sub.holds, c.sub.withheld = audit, holds, q.withheld
			c.sub.refreshRooms(c.rt.roomInfo())
			c.rt.subsMu.Unlock()
		}
		fmt.Fprint(w, ": keep-alive\n\n")
		fl.Flush()
		return true
	}
	// The stream ends at the scope's until, which the clock brings, by a
	// timer on the server's clock: events with a time at or after it are
	// never sent (sees), but the timer does not flush what is queued, so an
	// event from before it that is still in the queue may go unsent; the
	// client opens a new stream with a new ticket and resyncs. The keep-alive
	// stays the check for what a write changes (AP Apartments v1.5, Block 11,
	// item 2).
	var timeUp <-chan struct{}
	if p.scoped() && !p.scope.Until.IsZero() {
		up, once := make(chan struct{}), new(sync.Once)
		timeUp = up
		if d := p.scope.Until.Sub(s.now()); d <= 0 {
			once.Do(func() { close(up) })
		} else {
			tm := s.clock().AfterFunc(d, func() { once.Do(func() { close(up) }) })
			defer tm.Stop()
		}
	}
	stopped := s.runContext().Done()
	live := func(ev event) {
		if c := byPart[ev.part]; c != nil {
			write(c, ev, true)
		}
	}
	for {
		select {
		case <-r.Context().Done():
			return nil
		case <-stopped:
			return nil
		case <-timeUp:
			s.log.Info("event stream ended: the caller's scope ran out", "apartment", a.Key, "remote", s.clientIP(r))
			return nil
		case ev := <-ch:
			live(ev)
			fl.Flush()
		case <-gone:
			// Fell behind: the events still queued go out, then the stream
			// ends, and the client's reconnection resumes.
			for {
				select {
				case ev := <-ch:
					live(ev)
					continue
				default:
				}
				break
			}
			fl.Flush()
			s.log.Info("event stream ended: its client fell behind", "apartment", a.Key, "remote", s.clientIP(r))
			return nil
		case <-keep.C:
			if !keepAlive() {
				return nil
			}
		case <-nudged:
			nudged = s.streamNudge.wait()
			if !keepAlive() {
				return nil
			}
		}
	}
}
