// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The heating units' stream (AP HeatSource v1.3, Block 4;
// docs/api-v1.md, "GET /api/v1/units/events"): one for the whole server,
// beside the Cubes' own, with a ring of its own (event_ring.go).
//
// The source's own key also gets its units' commands here, outside the ring
// (units_commands.go).
//
// A write announces the unit it changed (unitChanged, announceUnit,
// unitsChanged). The stream keeps what each unit was last announced as,
// and the ring keeps of each change only the unit and what decided its
// visibility before. Each subscriber renders a change for itself, outside
// the lock, from the unit as it is now: unitVisible decides what it was
// and is to this caller, so that one who loses sight of a unit is told
// unit_gone and one who gains it unit, live and in a replay alike, and
// nothing a caller may no longer see is replayed. A replay tells each unit
// once, however often it changed (collapseUnitChanges). unit_gone says
// that the caller is to take the unit away: one that only became
// unavailable is told whole, with available false (D23-A). A keep-alive
// that finds units.control gained or lost tells the units again, so that
// their control marks are right (D24-B), and so does a resume from an id
// no newer than one at which the key was sent events with the other marks.
//
// An id is a number a client can make up, so the stream keeps for each
// key, and each user a key acts for, the number it first subscribed at and
// the units it was sent: it resumes no id from before that, and tells no
// unit_gone of a unit it did not send it, whose uuid it would give away.
// A replay tells gone also a unit that came and went since the id it
// resumes, where the key was sent it meanwhile: a client may have read it
// and been cut off before an id that says so (sentSince). A unit that is
// gone and in no change of the ring is forgotten, and a stream
// that reaches a change the ring has dropped ends.

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// unitsTarget is the ticket target of the units' stream, and
// unitEventsRoute the route that opens it.
const (
	unitsTarget     = "units"
	unitEventsRoute = "GET /api/v1/units/events"
)

// The events of the units' stream: a unit whose description or labels
// changed, or that the caller sees from now on; one whose values or
// availability changed; and one that the caller is to take away.
const (
	unitEvent      = "unit"
	unitStateEvent = "unit_state"
	unitGoneEvent  = "unit_gone"
)

// unitGone is the data of a unit_gone event: the unit was deleted, or the
// caller sees it no more.
type unitGone struct {
	ID string `json:"id"`
}

// unitSubscriberBuffer is how many changes a subscriber may be behind
// before its stream is ended.
const unitSubscriberBuffer = 256

// unitSnap is a unit as announced, with the integration that provides it,
// which decides who sees it, and whether that source was connected. It is
// replaced, never changed.
type unitSnap struct {
	unit      store.Unit
	source    store.Integration
	connected bool
}

// sameAs is whether two snapshots say the same of a unit: its row, whether
// its source is connected, and what of its source decides who sees it.
func (a *unitSnap) sameAs(b *unitSnap) bool {
	return a.unit.Version == b.unit.Version && a.unit.Available == b.unit.Available && a.connected == b.connected &&
		a.source.ID == b.source.ID && a.source.InstanceID == b.source.InstanceID &&
		a.source.UnitsToIntegrations == b.source.UnitsToIntegrations
}

// judged is what of a snapshot unitVisible asks, which the ring keeps.
func (a *unitSnap) judged() *unitSnap {
	u := a.unit
	return &unitSnap{unit: store.Unit{ID: u.ID, UUID: u.UUID, IntegrationID: u.IntegrationID}, source: a.source}
}

// unitChange is one change in the ring: the unit's uuid, the event it is
// to one who saw it before and sees it now, and the unit as it was judged
// before, nil for a new one.
type unitChange struct {
	seq  uint64
	id   string
	kind string
	was  *unitSnap
	// Of a replay's collapsed change alone: first is the number of the
	// oldest change folded into it, and noID says that its event carries
	// no id (collapseUnitChanges).
	first uint64
	noID  bool
}

// collapseUnitChanges folds the changes a replay is to tell into one for
// each unit: the first one's was, which is what the client knows at the id
// it resumes from, the last one's number, and unit where any was one. They
// are ordered by that number. A change carries no id where a unit still to
// come changed at or before it, so that a client cut off within the replay
// resumes from an id that has told it every change before it.
func collapseUnitChanges(changes []unitChange) []unitChange {
	at := map[string]int{}
	var out []unitChange
	for _, c := range changes {
		i, ok := at[c.id]
		if !ok {
			at[c.id], c.first = len(out), c.seq
			out = append(out, c)
			continue
		}
		out[i].seq = c.seq
		if c.kind == unitEvent {
			out[i].kind = unitEvent
		}
	}
	slices.SortFunc(out, func(a, b unitChange) int { return cmp.Compare(a.seq, b.seq) })
	oldest := ^uint64(0) // the first change of the units after out[i]
	for i := len(out) - 1; i >= 0; i-- {
		out[i].noID = oldest <= out[i].seq
		oldest = min(oldest, out[i].first)
	}
	return out
}

// unitStream is the units' stream: its ring, the units as last announced
// and its subscribers. The zero value is ready: the ring and the units are
// made at the first subscription, and until then nothing is announced,
// since nobody holds an id of the ring.
type unitStream struct {
	mu sync.Mutex
	eventRing[unitChange]
	known map[string]*unitSnap // by uuid; nil until loaded
	subs  map[chan unitChange]chan struct{}
	told  map[unitCaller]*unitTold
}

// unitCaller is who a units stream sends to: a key, by its uuid, and the
// integration's user it acts for, by the identity's, "" for itself. Both
// are "" on a server without users.
type unitCaller struct{ token, actsFor string }

// unitCallerOf is p as the stream remembers it.
func unitCallerOf(p *principal) unitCaller {
	c := unitCaller{token: p.token.UUID}
	if p.actsFor != nil {
		c.actsFor = p.actsFor.UUID
	}
	return c
}

// unitTold is what the ring has sent a caller: first is the number of the
// newest change at its first subscription, before which no id is one it
// read; where that subscription was told to start over (resynced), first
// itself may be the id it came with, and is not resumed either. units is
// the uuids it was sent, each with the newest change's number at the last
// sending. marked is the newest change's
// number when an event was last sent to it with units.control held, and
// without: a client with an id no newer than that of the other value may
// show the other control marks. One key may have several clients, each
// with its own id and each stream with its own principal, so this is kept
// by what was sent, not by what is seen. streams counts those open. Under
// the stream's mu.
type unitTold struct {
	first    uint64
	resynced bool
	units    map[string]uint64
	marked   map[bool]uint64
	streams  int
}

// publish numbers a change, keeps it and hands it to the subscribers. One
// whose channel is full is told to end, so that it reconnects and
// resumes. mu must be held.
func (h *unitStream) publish(c unitChange) {
	c.seq = h.next()
	var dropped string
	if len(h.replay) == replaySize {
		dropped = h.replay[0].id
	}
	h.keep(c)
	if dropped != "" && !h.holds(dropped) {
		for _, t := range h.told {
			delete(t.units, dropped)
		}
	}
	for ch, gone := range h.subs {
		select {
		case ch <- c:
		default:
			delete(h.subs, ch)
			close(gone)
		}
	}
}

// holds is whether the unit uuid is known or named by a change in the
// ring: one that is neither can be told gone no more. mu must be held.
func (h *unitStream) holds(uuid string) bool {
	return h.known[uuid] != nil || slices.ContainsFunc(h.replay, func(c unitChange) bool { return c.id == uuid })
}

// reset forgets the ring and ends every stream, so that each client starts
// over with a resync. mu must be held.
func (h *unitStream) reset() {
	for ch, gone := range h.subs {
		delete(h.subs, ch)
		close(gone)
	}
	h.eventRing, h.known, h.told = eventRing[unitChange]{}, nil, nil
}

// readUnit reads the snapshot of a unit, nil where no read shows it.
func (s *Server) readUnit(ctx context.Context, uuid string) (*unitSnap, error) {
	u, ok, err := s.opts.Store.UnitByUUID(ctx, uuid)
	if err != nil || !ok {
		return nil, err
	}
	return s.snapUnit(ctx, u, map[int64]store.Integration{})
}

// snapUnit is u with its source, read once into sources.
func (s *Server) snapUnit(ctx context.Context, u store.Unit, sources map[int64]store.Integration) (*unitSnap, error) {
	i, ok := sources[u.IntegrationID]
	if !ok {
		var err error
		if i, ok, err = s.opts.Store.IntegrationByID(ctx, u.IntegrationID); err != nil || !ok {
			return nil, fmt.Errorf("unit %s: its integration %d is not read (%v)", u.UUID, u.IntegrationID, err)
		}
		sources[u.IntegrationID] = i
	}
	return &unitSnap{unit: u, source: i, connected: s.unitCmds.connected(u.IntegrationID, s.clock().Now())}, nil
}

// readUnits reads the snapshots of all units.
func (s *Server) readUnits(ctx context.Context) (map[string]*unitSnap, error) {
	list, err := s.opts.Store.Units(ctx)
	if err != nil {
		return nil, err
	}
	out, sources := map[string]*unitSnap{}, map[int64]store.Integration{}
	for _, u := range list {
		if out[u.UUID], err = s.snapUnit(ctx, u, sources); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// unitChanged announces that the unit uuid changed in what its answers
// say: it is what a write that the unit's row does not show, such as one of
// its labels, calls, and its subscribers get the unit again.
func (s *Server) unitChanged(ctx context.Context, uuid string) {
	s.announceUnit(ctx, uuid, true)
}

// announceUnit announces the unit uuid after a write of it. Without force,
// a write that changed nothing announces nothing.
func (s *Server) announceUnit(ctx context.Context, uuid string, force bool) {
	ctx = context.WithoutCancel(ctx) // the write is made, whoever waits
	h := &s.unitStream
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.known == nil {
		return
	}
	now, err := s.readUnit(ctx, uuid)
	if err != nil {
		logFailed(ctx, s.log, slog.LevelError, "units stream: a unit not read, its streams start over", err, "unit", uuid)
		h.reset()
		return
	}
	s.announce(h, uuid, now, force)
}

// unitsChanged announces what a write of an integration changed of the
// units: who sees them, and whether they are available; and what a source
// that connects or goes away changed, whether they are connected.
func (s *Server) unitsChanged(ctx context.Context) {
	ctx = context.WithoutCancel(ctx)
	h := &s.unitStream
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.known == nil {
		return
	}
	now, err := s.readUnits(ctx)
	if err != nil {
		logFailed(ctx, s.log, slog.LevelError, "units stream: the units not read, its streams start over", err)
		h.reset()
		return
	}
	ids := slices.Collect(maps.Keys(h.known))
	for id := range now {
		if h.known[id] == nil {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		s.announce(h, id, now[id], false)
	}
}

// announce keeps now as the unit's snapshot and publishes the change from
// the one before: as unit where its description changed, or with force,
// else as unit_state. The two snapshots decide it, not the write that
// announces, which another may have overtaken. h.mu must be held.
func (s *Server) announce(h *unitStream, uuid string, now *unitSnap, force bool) {
	was := h.known[uuid]
	switch {
	case now == nil:
		if was == nil {
			return
		}
		delete(h.known, uuid)
	default:
		h.known[uuid] = now
		if was != nil && !force && was.sameAs(now) {
			return
		}
	}
	c := unitChange{id: uuid, kind: unitStateEvent}
	if force || was != nil && now != nil && !reflect.DeepEqual(was.unit.Description, now.unit.Description) {
		c.kind = unitEvent
	}
	if was != nil {
		c.was = was.judged()
	}
	h.publish(c)
}

// unitStreamReset ends every units stream and forgets the ring, for a write
// that may change who sees any unit on either side, such as an
// integration's installation id: each client starts over with a resync.
func (s *Server) unitStreamReset() {
	s.unitStream.mu.Lock()
	defer s.unitStream.mu.Unlock()
	s.unitStream.reset()
}

// unitSubscription is a stream's place in the units' stream: what it
// resumes, or the units as they are, and the changes that come after.
type unitSubscription struct {
	ch      chan unitChange
	gone    chan struct{}
	epoch   string
	replay  []unitChange
	resumed bool
	remark  bool        // resumed: the units are to be told again, for their control marks
	units   []*unitSnap // where not resumed, the oldest first
	head    string      // the id of the newest change so far
	told    *unitTold
}

// id is the stream id of a change of the subscription.
func (u *unitSubscription) id(c unitChange) string {
	return (&eventRing[unitChange]{epoch: u.epoch}).streamID(c.seq)
}

// subscribeUnits subscribes p to the units' stream after the id last, ""
// for none, under one lock, so that no change falls between what is
// returned and what comes. An id from before p's first subscription is not
// resumed, and a scoped p's is never resumed.
func (s *Server) subscribeUnits(ctx context.Context, p *principal, last string) (*unitSubscription, error) {
	h := &s.unitStream
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.known == nil {
		known, err := s.readUnits(ctx)
		if err != nil {
			return nil, err
		}
		h.eventRing, h.known = eventRing[unitChange]{epoch: "u" + newEpoch()}, known
	}
	sub := &unitSubscription{ch: make(chan unitChange, unitSubscriberBuffer), gone: make(chan struct{}), epoch: h.epoch, head: h.streamID(h.seq)}
	caller := unitCallerOf(p)
	told := h.told[caller]
	first := told == nil
	if first {
		if h.told == nil {
			h.told = map[unitCaller]*unitTold{}
		}
		// Forgetting those with no stream costs each of them one resync.
		if len(h.told) >= maxTracked {
			maps.DeleteFunc(h.told, func(_ unitCaller, t *unitTold) bool { return t.streams == 0 })
		}
		told = &unitTold{first: h.seq, resynced: last != "", units: map[string]uint64{}, marked: map[bool]uint64{}}
		h.told[caller] = told
	}
	told.streams++
	sub.told = told
	kept, ok := h.after(last)
	from := h.seq - uint64(len(kept)) // the number of last, where ok
	if ok && !first && !p.scoped() && (from > told.first || from == told.first && !told.resynced) {
		sub.replay, sub.resumed = slices.Clone(kept), true
		at, sent := told.marked[!p.has("units.control")]
		sub.remark = sent && from <= at
	} else {
		sub.units = oldestUnits(h.known)
	}
	if h.subs == nil {
		h.subs = map[chan unitChange]chan struct{}{}
	}
	h.subs[sub.ch] = sub.gone
	return sub, nil
}

// oldestUnits is the snapshots, the oldest unit first.
func oldestUnits(known map[string]*unitSnap) []*unitSnap {
	return slices.SortedFunc(maps.Values(known), func(a, b *unitSnap) int { return cmp.Compare(a.unit.ID, b.unit.ID) })
}

// currentUnits is the units as last announced, the oldest first; false
// where the ring of epoch is no more.
func (s *Server) currentUnits(epoch string) ([]*unitSnap, bool) {
	s.unitStream.mu.Lock()
	defer s.unitStream.mu.Unlock()
	if s.unitStream.epoch != epoch {
		return nil, false
	}
	return oldestUnits(s.unitStream.known), true
}

// unsubscribeUnits ends a subscription.
func (s *Server) unsubscribeUnits(sub *unitSubscription) {
	s.unitStream.mu.Lock()
	defer s.unitStream.mu.Unlock()
	delete(s.unitStream.subs, sub.ch)
	sub.told.streams--
}

// tellUnit says whether the event kind of the unit uuid may go to the
// caller of sub, and remembers what it is sent: unit_gone goes only for a
// unit it was sent. control is whether the principal that rendered the
// event holds units.control, and seq the number of its change, 0 for none;
// live is false where the ring has dropped that change, so that its unit
// may be forgotten and the stream is to end.
func (s *Server) tellUnit(sub *unitSubscription, kind, uuid string, control bool, seq uint64) (send, live bool) {
	h := &s.unitStream
	h.mu.Lock()
	defer h.mu.Unlock()
	if seq != 0 && seq+uint64(len(h.replay)) <= h.seq {
		return false, false
	}
	switch {
	case kind == unitGoneEvent:
		if _, sent := sub.told.units[uuid]; !sent {
			return false, true
		}
	case h.holds(uuid):
		sub.told.units[uuid] = h.seq
	}
	sub.told.marked[control] = h.seq
	return true, true
}

// sentSince says whether the caller of sub was sent the unit uuid when
// the newest change's number was seq or later.
func (s *Server) sentSince(sub *unitSubscription, uuid string, seq uint64) bool {
	s.unitStream.mu.Lock()
	defer s.unitStream.mu.Unlock()
	at, sent := sub.told.units[uuid]
	return sent && at >= seq
}

// currentUnit is the unit as last announced, nil for one gone; false where
// the ring of epoch is no more.
func (s *Server) currentUnit(uuid, epoch string) (*unitSnap, bool) {
	s.unitStream.mu.Lock()
	defer s.unitStream.mu.Unlock()
	if s.unitStream.epoch != epoch {
		return nil, false
	}
	return s.unitStream.known[uuid], true
}

// unitSeen says whether p sees the unit of the snapshot, as its source was
// then, and returns the viewer that decided, for its view.
func (s *Server) unitSeen(ctx context.Context, p *principal, snap *unitSnap) (bool, *unitViewer, error) {
	v := s.newUnitViewer(p)
	v.sources[snap.unit.IntegrationID] = snap.source
	visible, err := s.unitVisible(ctx, v, snap.unit)
	return visible, v, err
}

// renderUnit is the event a change is to the caller p, now being the unit
// as it is; "" where p is told nothing.
func (s *Server) renderUnit(ctx context.Context, p *principal, c unitChange, now *unitSnap) (string, any, error) {
	var was, is bool
	var viewer *unitViewer
	var err error
	if c.was != nil {
		if was, _, err = s.unitSeen(ctx, p, c.was); err != nil {
			return "", nil, err
		}
	}
	if now != nil {
		if is, viewer, err = s.unitSeen(ctx, p, now); err != nil {
			return "", nil, err
		}
	}
	switch {
	case !is && was:
		return unitGoneEvent, unitGone{ID: c.id}, nil
	case !is:
		return "", nil, nil
	}
	view, err := s.viewUnit(ctx, viewer, now.unit, now.connected)
	if err != nil {
		return "", nil, err
	}
	if !was {
		return unitEvent, view, nil
	}
	return c.kind, view, nil
}

// seenUnits is the views of those of snaps that p sees; false, which is
// logged, ends the stream where one is not judged or shown.
func (s *Server) seenUnits(ctx context.Context, p *principal, snaps []*unitSnap) ([]unitView, bool) {
	var views []unitView
	for _, snap := range snaps {
		visible, viewer, err := s.unitSeen(ctx, p, snap)
		if err != nil {
			logFailed(ctx, s.log, slog.LevelError, "units stream ended: a unit not judged", err, "unit", snap.unit.UUID)
			return nil, false
		}
		if !visible {
			continue
		}
		view, err := s.viewUnit(ctx, viewer, snap.unit, snap.connected)
		if err != nil {
			logFailed(ctx, s.log, slog.LevelError, "units stream ended: a unit not shown", err, "unit", snap.unit.UUID)
			return nil, false
		}
		views = append(views, view)
	}
	return views, true
}

// writeUnitEvent writes an event of the units' stream.
func writeUnitEvent(w http.ResponseWriter, kind string, data any, id string) {
	raw, _ := json.Marshal(data)
	if id != "" {
		fmt.Fprintf(w, "id: %s\n", id)
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw)
}

// unitStreamRoutes registers the units' stream. It is filtered, as the
// units' reads are.
//
// A scoped caller's stream (AP HeatSource v1.3, Block 9) resumes nothing: the
// ring judges what a unit was by today's scope, so a unit taken from the
// caller would leave no unit_gone. Its ids are a count of its own, since the
// ring's count the changes of hidden units too. It ends at the scope's until,
// by a timer on the server's clock, and no event is written once the scope is
// not the one it opened with, which is asked before each write.
func (s *Server) unitStreamRoutes(api func(string, string, func(http.ResponseWriter, *http.Request) error)) {
	api(unitEventsRoute, "units.read", s.unitEvents)
	api("POST /api/v1/units/events/ticket", "units.read", s.issueUnitTicket)
}

// issueUnitTicket handles POST /api/v1/units/events/ticket: a single-use
// ticket that opens the units' stream within TicketLifetime.
func (s *Server) issueUnitTicket(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.userStore(); err != nil {
		return err
	}
	return s.writeTicket(w, unitsTarget, principalOf(r))
}

// unitEvents handles GET /api/v1/units/events: the units the caller sees,
// and then their changes, each filtered for this caller and named in its
// language. It resumes and ends as a Cube's stream does (server.go,
// events), but asks units.read, not read, at each keep-alive.
func (s *Server) unitEvents(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.userStore(); err != nil {
		return err
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		return fail(http.StatusNotImplemented, "streaming not supported")
	}
	p := principalOf(r)
	ls := s.streamLabels(r, p)
	ctx := context.WithValue(r.Context(), labelsKey{}, ls)
	last := r.Header.Get("Last-Event-ID")
	if last == "" {
		last = r.URL.Query().Get("last_event_id")
	}
	// Taken before the answer's headers, as for a Cube's stream.
	nudged := s.streamNudge.wait()
	// Asked again after that: a mode switched on since api let the
	// request in may have nudged before.
	if s.streamShut(r, p) {
		return refuse(http.StatusServiceUnavailable, codeMaintenance)
	}
	sub, err := s.subscribeUnits(ctx, p, last)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	defer s.unsubscribeUnits(sub)
	// A source's own key also gets the commands to its units, on wake.
	var wake <-chan struct{}
	var source *unitSourceStream
	if ownSourceKey(p) {
		// Each may connect or disconnect the source; unitsChanged tells
		// only what did change.
		source = s.unitCmds.join(p.integration.ID)
		defer func() {
			s.unitCmds.leave(source, s.clock().Now())
			// at a stop no stream is left to tell, and the store closes
			if s.runContext().Err() == nil {
				s.unitsChanged(ctx)
			}
		}()
		s.unitsChanged(ctx)
		wake = source.wake
	}
	w.Header().Set("Content-Type", "text/event-stream")
	// no-store for a scoped caller, as the filtered routes answer it
	if p.scoped() {
		w.Header().Set("Cache-Control", "no-store")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	ls.reset()
	// who is the caller as it is now: taken again at each keep-alive
	who := p
	// A scoped caller's stream is held to the scope it opened with (see
	// unitStreamRoutes): held says whether it still is, asked before each
	// write, and scopedID gives the ids of its own.
	held := func() bool {
		if !p.scoped() {
			return true
		}
		if !p.scope.Until.IsZero() && !s.now().Before(p.scope.Until) {
			return false
		}
		q, ok := s.streamAdmittedHolding(r, p, "units.read")
		return ok && !s.streamShut(r, q)
	}
	var scopedIDs uint64
	scopedID := func() string {
		scopedIDs++
		return strconv.FormatUint(scopedIDs, 10)
	}
	var timeUp <-chan struct{}
	if p.scoped() && !p.scope.Until.IsZero() {
		up := make(chan struct{})
		timeUp = up
		if d := p.scope.Until.Sub(s.now()); d <= 0 {
			close(up)
		} else {
			tm := s.clock().AfterFunc(d, func() { close(up) })
			defer tm.Stop()
		}
	}
	// write writes the event of a change; false ends the stream, which is
	// logged here where it is a failure.
	write := func(c unitChange) bool {
		now, live := s.currentUnit(c.id, sub.epoch)
		if !live {
			return false
		}
		kind, data, err := s.renderUnit(ctx, who, c, now)
		if err != nil {
			logFailed(ctx, s.log, slog.LevelError, "units stream ended: a unit not judged", err, "unit", c.id)
			return false
		}
		if kind == "" {
			// A replay's unit that was neither there for the caller at
			// the id nor is now, c.first being its first change since.
			if c.first == 0 || !s.sentSince(sub, c.id, c.first) {
				return true
			}
			kind, data = unitGoneEvent, unitGone{ID: c.id}
		}
		if !held() {
			return false
		}
		send, live := s.tellUnit(sub, kind, c.id, who.has("units.control"), c.seq)
		if send {
			id := ""
			switch {
			case p.scoped():
				id = scopedID()
			case !c.noID:
				id = sub.id(c)
			}
			writeUnitEvent(w, kind, data, id)
		}
		return live
	}
	// remark tells the caller its units again, for their control marks
	// (D24-B); false ends the stream. The events carry no id: they are no
	// changes of the ring, and a resume is to skip none for them. Where the
	// ring is no more, the stream ends by sub.gone.
	remark := func() bool {
		snaps, live := s.currentUnits(sub.epoch)
		if !live {
			return true
		}
		views, ok := s.seenUnits(ctx, who, snaps)
		if len(views) > 0 && !held() {
			return false
		}
		for _, view := range views {
			s.tellUnit(sub, unitEvent, view.ID, who.has("units.control"), 0)
			writeUnitEvent(w, unitEvent, view, "")
		}
		return ok
	}
	if sub.resumed {
		// Before the replay, so that a client that reads an id of the
		// replay has had all of it. One cut off sooner resumes from its
		// old id, which still asks for it, and is told gone what it was
		// shown and is gone by then (sentSince).
		if sub.remark && !remark() {
			return nil
		}
		for _, c := range collapseUnitChanges(sub.replay) {
			if !write(c) {
				return nil
			}
		}
	} else {
		if last != "" {
			// An empty id has an EventSource forget its last one: cut off
			// before the last unit, which alone carries an id, it asks for
			// all of them again.
			fmt.Fprint(w, "id:\n")
			writeEvent(w, event{Kind: "resync", Source: "system", Level: "info", Time: time.Now()}, "")
		}
		views, ok := s.seenUnits(ctx, who, sub.units)
		if !ok || len(views) > 0 && !held() {
			return nil
		}
		// the last carries the newest id, where a reconnection resumes
		for i, view := range views {
			id := ""
			if i == len(views)-1 {
				if id = sub.head; p.scoped() {
					id = scopedID()
				}
			}
			s.tellUnit(sub, unitEvent, view.ID, who.has("units.control"), 0)
			writeUnitEvent(w, unitEvent, view, id)
		}
	}
	fl.Flush()
	keep := time.NewTicker(time.Duration(s.streamKeepAlive.Load()))
	defer keep.Stop()
	keepAlive := func() bool {
		q, ok := s.streamAdmittedHolding(r, p, "units.read")
		if ok && s.streamShut(r, q) {
			ok = false
		}
		if !ok {
			s.log.Info("units stream ended: its caller is not let in any more", "remote", s.clientIP(r))
			return false
		}
		controlled := who.has("units.control")
		who = q
		ls.refreshLanguage(q.userID())
		ls.reset()
		if q.has("units.control") != controlled && !remark() {
			return false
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
		case <-timeUp:
			return nil
		case c := <-sub.ch:
			if !write(c) {
				return nil
			}
			fl.Flush()
		case <-sub.gone:
			// Fell behind, or the ring was reset: the changes still
			// queued go out where the ring is there, then the stream
			// ends, and the client's reconnection resumes or resyncs.
			for drained := false; !drained; {
				select {
				case c := <-sub.ch:
					drained = !write(c)
				default:
					drained = true
				}
			}
			fl.Flush()
			s.log.Info("units stream ended: its client fell behind, or the stream started over", "remote", s.clientIP(r))
			return nil
		case <-wake:
			// Asked before a command is written, so that a key revoked
			// since the last keep-alive gets none.
			q, ok := s.streamAdmittedHolding(r, p, "units.read")
			if !ok || s.streamShut(r, q) {
				return nil
			}
			if !s.writeUnitCommands(ctx, w, source) {
				return nil
			}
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
