// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The merged event stream (AP HomePage v1.0, Block 5): the streams of
// several Cubes as one, and the route of all Cubes over it, GET
// /api/v1/events (docs/api-v1.md, "GET /api/v1/events"). The merge takes
// from its route what differs from another's (mergedStream), so that an
// apartment's stream can move onto it without a change of its API.
//
// One channel is subscribed to each Cube's runtime, under that runtime's
// subsMu, by a subscriber of its own; the subscribers share one end for a
// client that falls behind. No two runtimes' locks are held at once, and
// the publisher never blocks on the channel.
//
// The stream's id is the whole cursor, "<part>:<epoch>-<seq>" for each
// Cube it has read from, joined by ",": part names the Cube (here its
// serial), epoch-seq is the id of the Cube's own stream. A part the cursor
// lacks, or has an id of that the Cube's ring cannot resume, is a "resync"
// for that Cube alone, followed by the state of its devices; the other
// Cubes resume. The events replayed are merged by their times; each Cube's
// own order stands, and the live events come as they arrive, so that the
// stream promises no order between the events of two Cubes.
//
// What every Cube's ring holds a copy of (the server's events, cube_found
// among them, and notifications) has one number for all its copies
// (publishCopies) and is written once, from whichever Cube brings it first:
// the cursor's item "*:<epoch>-<number>" is the newest written, so that a
// resumption sends none again, and sends those missed from any Cube that
// resumes.

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/view"
)

const (
	// copiesPart is the cursor's item of the copied events; no Cube's part
	// is "*".
	copiesPart = "*"
	// maxCursorBytes bounds the cursor a client names; a longer one
	// resumes nothing.
	maxCursorBytes = 8192
	// allCubesTicket is the ticket target of the stream of all Cubes
	// (streamTarget); a Cube's and an apartment's have a prefix of their own.
	allCubesTicket = "*"
)

// publishCopies hands each runtime its copy of one event, for user (0 for
// every subscriber), all under one number. The lock is held over the
// whole, so that every ring holds the copies in the order of their numbers.
func (s *Server) publishCopies(rts []*runtime, ev event, user int64) {
	s.copyMu.Lock()
	defer s.copyMu.Unlock()
	s.copies++
	ev.copy = s.copies
	for _, rt := range rts {
		rt.sendUser(user, ev)
	}
}

// copyEpoch names the server's run in the cursor's item of the copies.
func (s *Server) copyEpoch() string { return strconv.FormatInt(s.started.UnixNano(), 36) }

// copiesRead is the number of the newest copy the cursor's item id says
// the client has, 0 for an id of another run or one not issued.
func (s *Server) copiesRead(id string) uint64 {
	epoch, num, _ := strings.Cut(id, "-")
	n, err := strconv.ParseUint(num, 10, 64)
	s.copyMu.Lock()
	defer s.copyMu.Unlock()
	if err != nil || epoch != s.copyEpoch() || n > s.copies {
		return 0
	}
	return n
}

// end tells the stream to end, once however often it is called.
func (sub *subscriber) end() {
	if sub.goneOnce == nil {
		close(sub.gone)
		return
	}
	sub.goneOnce.Do(func() { close(sub.gone) })
}

// stamp is the event as the subscriber is handed it: with the Cube's part
// where the stream is a merged one.
func (sub *subscriber) stamp(ev event) event {
	if sub.part != "" {
		ev.part = sub.part
	}
	return ev
}

// mergedCube is a Cube of a merged stream: its runtime, and the part that
// names it in the cursor and in its events, "" for a Cube with no name
// yet, which is not resumed.
type mergedCube struct {
	rt   *runtime
	part string
}

// mergedStream is what a route gives the merge (serveMerged).
type mergedStream struct {
	// p is the stream's caller, as the request was authorized.
	p     *principal
	kind  view.Kind
	cubes []mergedCube
	// narrow gives a Cube's subscriber the route's filter, under the
	// runtime's subsMu, before it subscribes and at each keep-alive; nil
	// for none.
	narrow func(mergedCube, *subscriber)
	// shows says which devices' state a resync sends; nil for all.
	shows func(mergedCube, view.Device) bool
	// resumes says whether the client's last id is read.
	resumes bool
	// write changes an event and the id it is written with, the cursor,
	// before writing: it returns what is sent as the data, with the Cube's
	// part in the field the route writes it in; false leaves it out.
	write func(c mergedCube, ev event, id string) (data any, newID string, ok bool)
	// check asks, at a keep-alive or a nudge, whether the stream goes on,
	// and returns the caller as it is now.
	check func() (*principal, bool)
	// ended, closed, ends the stream.
	ended <-chan struct{}
	// log is what the lines that say the stream ended name it by.
	log []any
}

// openCube is a Cube of an open merged stream.
type openCube struct {
	mergedCube
	sub *subscriber
	// replay is what the cursor's id resumes, nil with resumed false where
	// the Cube is a resync
	replay  []event
	resumed bool
	head    string // the id of the Cube's newest event as it was subscribed
}

// parseCursor reads a merged stream's cursor, "<part>:<id>" items joined
// by ",". An item not of that form is left out, so that its Cube is a
// resync, as is every item past the first of its part; the ids are not
// judged here (runtime.since, copiesRead).
func parseCursor(s string) map[string]string {
	out := map[string]string{}
	if len(s) > maxCursorBytes {
		return out
	}
	for item := range strings.SplitSeq(s, ",") {
		part, id, ok := strings.Cut(item, ":")
		if _, dup := out[part]; ok && !dup && part != "" && id != "" {
			out[part] = id
		}
	}
	return out
}

// formatCursor is the cursor as a stream writes it: the parts in the order
// given, those it holds an id of.
func formatCursor(cur map[string]string, parts []string) string {
	var b strings.Builder
	for _, p := range parts {
		id, ok := cur[p]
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

// mergeByTime merges lists of events, each in its own order, by the
// events' times, the earlier list first for equal times: each list's order
// is kept, which a sort by time alone would not promise.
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

// serveMerged writes the merged stream of m's Cubes until the client goes,
// falls behind or is let in no more, m.ended is closed or the server stops.
func (s *Server) serveMerged(w http.ResponseWriter, r *http.Request, m *mergedStream) error {
	fl, ok := w.(http.Flusher)
	if !ok {
		return fail(http.StatusNotImplemented, "streaming not supported")
	}
	last := r.Header.Get("Last-Event-ID")
	if last == "" {
		last = r.URL.Query().Get("last_event_id")
	}
	cursor := map[string]string{}
	if m.resumes {
		cursor = parseCursor(last)
	}
	p := m.p
	gone, once := make(chan struct{}), new(sync.Once)
	bound := p.throughIntegration()
	var told map[string]bool
	if len(cursor) > 0 && !bound {
		// read before the locks (resume.go, subscriber.told)
		told = s.toldKinds(r.Context(), p.userID())
	}
	cubes := make([]*openCube, len(m.cubes))
	byTag := make(map[string]*openCube, len(m.cubes))
	parts := make([]string, 0, len(m.cubes)+1)
	for i, mc := range m.cubes {
		tag := cmp.Or(mc.part, "\x00"+strconv.Itoa(i))
		c := &openCube{mergedCube: mc, sub: &subscriber{user: p.userID(), audit: p.has("audit"), bound: bound, holds: heldNeeds(p), withheld: p.withheld,
			told: told, kind: m.kind, gone: gone, goneOnce: once, part: tag}}
		cubes[i], byTag[tag] = c, c
		if mc.part != "" {
			parts = append(parts, mc.part)
		}
	}
	parts = append(parts, copiesPart)
	ch := make(chan event, 64*max(1, len(cubes)))
	// Taken before the answer's headers, so that a nudge reaches every
	// stream whose caller has its answer (streamNudge).
	nudged := s.streamNudge.wait()
	// as a Cube's stream asks (events)
	if s.streamShut(r, m.p) {
		return refuse(http.StatusServiceUnavailable, codeMaintenance)
	}
	defer func() {
		for _, c := range cubes {
			c.rt.subsMu.Lock()
			delete(c.rt.subs, ch)
			c.rt.subsMu.Unlock()
		}
	}()
	// Each Cube's replay and subscription under its own lock, so that no
	// event of it falls between them.
	for _, c := range cubes {
		c.rt.subsMu.Lock()
		if m.narrow != nil {
			m.narrow(c.mergedCube, c.sub)
		}
		if id, ok := cursor[c.part]; ok {
			c.replay, c.resumed = c.rt.since(id, c.sub)
		}
		c.head = c.rt.streamID(c.rt.seq)
		c.rt.subs[ch] = c.sub
		c.rt.subsMu.Unlock()
	}
	w.Header().Set("Content-Type", "text/event-stream")
	// a stricter Cache-Control the authorization set stays
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-cache")
	}
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	// the names of a heating unit's line, in the caller's language
	ls := s.streamLabels(r, p)
	ls.reset()

	cur := map[string]string{}
	copies := s.copiesRead(cursor[copiesPart]) // the newest copy written
	if copies > 0 {
		cur[copiesPart] = cursor[copiesPart]
	}
	// write writes an event of c, with the cursor as its id where withID.
	// A heating unit's line is written only where the caller sees the unit
	// now.
	write := func(c *openCube, ev event, withID bool) {
		if isUnitLine(ev) {
			var ok bool
			if ev, ok = s.unitLineFor(r, m.p, ls, ev); !ok {
				return
			}
		}
		id := ""
		if withID {
			id = formatCursor(cur, parts)
		}
		data, id, ok := m.write(c.mergedCube, ev, id)
		if !ok {
			return
		}
		b, _ := json.Marshal(data)
		if id != "" {
			fmt.Fprintf(w, "id: %s\n", id)
		}
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Kind, b)
	}
	// send writes a published event, a copy only where it has not been.
	send := func(c *openCube, ev event) {
		if ev.copy != 0 {
			if ev.copy <= copies {
				return
			}
			copies = ev.copy
			cur[copiesPart] = s.copyEpoch() + "-" + strconv.FormatUint(copies, 10)
		}
		write(c, ev, true)
	}
	at := func(c *openCube, seq uint64) {
		if c.part != "" {
			cur[c.part] = c.rt.streamID(seq)
		}
	}
	// A resumed Cube's item is in the cursor before any event is written,
	// so that the id of an earlier Cube's state does not lose it.
	for _, c := range cubes {
		if c.resumed {
			cur[c.part] = cursor[c.part]
		}
	}
	var replays [][]event
	missed := map[uint64]event{} // the copies to replay, by their numbers
	for _, c := range cubes {
		if c.resumed {
			for i, ev := range c.replay {
				c.replay[i] = c.sub.stamp(ev)
				if ev.copy > copies {
					missed[ev.copy] = c.replay[i]
				}
			}
			replays = append(replays, c.replay)
			continue
		}
		// A Cube without a name yet is never resumed: nothing is said to be
		// lost, and a resync would name no Cube; its state alone follows.
		if last != "" && c.part != "" {
			write(c, event{Kind: "resync", Source: "system", Level: "info", Time: time.Now()}, false)
		}
		// Current state first, so a client needs no separate fetch; the
		// last of a Cube's carries its newest id.
		var devs []view.Device
		for _, d := range s.devicesOf(c.rt, m.kind) {
			if m.shows == nil || m.shows(c.mergedCube, d) {
				devs = append(devs, d)
			}
		}
		for i, d := range devs {
			if i == len(devs)-1 && c.part != "" {
				cur[c.part] = c.head
			}
			write(c, event{Kind: "state", Device: d.RFAddress, State: d, Time: time.Now()}, i == len(devs)-1)
		}
		if c.part != "" {
			cur[c.part] = c.head
		}
	}
	// Each Cube's replay keeps its order, its copies among it. Before a
	// copy, every copy of a lower number that any Cube brings is written,
	// so that the newest written says which the client has. One Cube's
	// replay can lack a copy that another's holds: a Cube subscribed after
	// the copy reached its ring, as a resync, has a cursor past it before
	// the client read it from the other. The times alone could then write a
	// later copy first, and the earlier one would be skipped.
	pending := slices.Sorted(maps.Keys(missed))
	for _, ev := range mergeByTime(replays) {
		if ev.copy == 0 {
			c := byTag[ev.part]
			at(c, ev.seq)
			write(c, ev, true)
			continue
		}
		for ; len(pending) > 0 && pending[0] <= ev.copy; pending = pending[1:] {
			m := missed[pending[0]]
			send(byTag[m.part], m)
		}
	}
	fl.Flush()
	// live moves the cursor for every event that arrives, a copy written
	// before too: what its Cube published before it has arrived.
	live := func(ev event) {
		if c := byTag[ev.part]; c != nil {
			at(c, ev.seq)
			send(c, ev)
		}
	}
	keep := time.NewTicker(time.Duration(s.streamKeepAlive.Load()))
	defer keep.Stop()
	keepAlive := func() bool {
		q, ok := m.check()
		if !ok {
			return false
		}
		if s.streamShut(r, q) {
			s.log.Info("event stream ended: maintenance mode", m.log...)
			return false
		}
		audit, holds := q.has("audit"), heldNeeds(q)
		// the language of the unit lines' names too, as a Cube's stream
		ls.refreshLanguage(q.userID())
		ls.reset()
		for _, c := range cubes {
			c.rt.subsMu.Lock()
			c.sub.audit, c.sub.holds, c.sub.withheld = audit, holds, q.withheld
			if m.narrow != nil {
				m.narrow(c.mergedCube, c.sub)
			}
			c.rt.subsMu.Unlock()
		}
		fmt.Fprint(w, ": keep-alive\n\n")
		fl.Flush()
		return true
	}
	stopped := s.runContext().Done()
	for {
		select {
		case <-r.Context().Done():
			return nil
		case <-stopped:
			return nil
		case <-m.ended:
			s.log.Info("event stream ended: what it streams changed", m.log...)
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
			s.log.Info("event stream ended: its client fell behind", m.log...)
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

// allEvents handles GET /events, the stream of every Cube the server
// serves. Every event names its Cube in cube_serial, but what every Cube's
// ring holds a copy of, which is no one Cube's. A Cube added, removed, or
// whose serial the server learns, ends the stream, and the client opens a
// new one.
func (s *Server) allEvents(w http.ResponseWriter, r *http.Request) error {
	// before the Cubes are listed, so that no change falls between
	changed := s.cubesChanged.wait()
	rts := s.runtimes()
	if len(rts) == 0 {
		return refuse(http.StatusNotFound, codeCubeNone)
	}
	kind, err := kindOf(r)
	if err != nil {
		return err
	}
	p := principalOf(r)
	remote := s.clientIP(r)
	// the names as each Cube's stream resolves them (labels.go)
	ls := s.streamLabels(r, p)
	ls.reset()
	m := &mergedStream{p: p, kind: kind, resumes: true, ended: changed, log: []any{"cube", "all", "remote", remote},
		write: func(c mergedCube, ev event, id string) (any, string, bool) {
			ev = ls.labelEvent(c.rt, ev)
			if ev.copy == 0 {
				ev.CubeSerial = c.part
			}
			return ev, id, true
		},
		check: func() (*principal, bool) {
			// as a Cube's stream asks (events): a caller limited to
			// apartments meanwhile is let go (sameScope)
			q, ok := s.streamAdmitted(r, p)
			if !ok {
				s.log.Info("event stream ended: its caller is not let in any more", "cube", "all", "remote", remote)
				return q, ok
			}
			// a language or a label changed meanwhile, as a Cube's stream
			// reads them again
			ls.refreshLanguage(q.userID())
			ls.reset()
			return q, ok
		},
	}
	for _, rt := range s.onePerSerial(rts) {
		m.cubes = append(m.cubes, mergedCube{rt: rt, part: rt.cubeSerial()})
	}
	return s.serveMerged(w, r, m)
}

// onePerSerial drops a runtime whose serial another one serves: one served
// by its address that has just learned such a serial is listed until the
// pump has removed it, and two runtimes under one part would mix their
// numbers in the cursor. The runtime registered under the serial stays.
func (s *Server) onePerSerial(rts []*runtime) []*runtime {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seen := map[string]bool{}
	return slices.DeleteFunc(slices.Clone(rts), func(rt *runtime) bool {
		key := strings.ToLower(rt.cubeSerial())
		if key == "" {
			return false
		}
		if reg := s.cubes[key]; reg != nil && reg != rt || seen[key] {
			return true
		}
		seen[key] = true
		return false
	})
}

// issueAllTicket handles POST /events/ticket: a single-use ticket that
// opens the stream of all Cubes within TicketLifetime.
func (s *Server) issueAllTicket(w http.ResponseWriter, r *http.Request) error {
	if len(s.runtimes()) == 0 {
		return refuse(http.StatusNotFound, codeCubeNone)
	}
	return s.writeTicket(w, allCubesTicket, principalOf(r))
}
