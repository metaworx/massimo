// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The apartment's merged stream (AP Apartments v1.4, Block 7b): GET
// /api/v1/apartments/{id}/events carries the events of the apartment's
// rooms of every Cube the apartment holds rooms of, and their devices'.
//
// The stream is the merge's (merged_stream.go), with a subscriber of each
// Cube that holds the Cube's room numbers (subscriber.rooms): the replay
// and the live path go through the same sees, so that both drop the same
// events. Of the events of a room and its
// devices (aptKinds) it keeps those that resolve to a held room
// (runtime.markRoom); the Cube's own events, the server's and the users'
// notifications are none of them.
//
// The stream's id is the merge's cursor, whose part is the Cube's keyed
// part (store.CubeKey, P2), which "cube" names in every event. A scoped
// caller resumes nothing and is given a count of its own as the id.

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"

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

// aptEvent is an event as an apartment's stream writes it: with its
// Cube's keyed part in "cube" (which stands for the found Cube's of a
// cube_found event in the Cube's own stream, an event this one never
// carries).
type aptEvent struct {
	event
	Cube string `json:"cube"`
}

// apartmentEvents handles GET /apartments/{id}/events (see the top of the
// file).
func (s *Server) apartmentEvents(w http.ResponseWriter, r *http.Request) error {
	a, _ := r.Context().Value(apartmentKey).(*store.Apartment)
	if a == nil {
		return fail(http.StatusInternalServerError, "the apartment was not resolved")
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
	var cubes []mergedCube
	uids := map[string][]string{} // each Cube's held rooms, by its part
	for _, m := range members {
		if m.rt == nil {
			continue
		}
		part, err := s.cubeKeyPart(m.rt)
		if err != nil {
			return fail(http.StatusInternalServerError, "a Cube's key part not made: %v", err)
		}
		cubes = append(cubes, mergedCube{rt: m.rt, part: part})
		uids[part] = m.uids
	}
	// held are each Cube's room numbers as the stream opened, for the state
	// of its devices
	held := map[string]map[uint8]bool{}
	narrow := func(c mergedCube, sub *subscriber) {
		if sub.rooms == nil {
			// Before the subscription: a subscriber without a map of rooms
			// sees every event of its Cube (holdsRoom).
			sub.rooms, sub.uids = map[uint8]bool{}, uids[c.part]
			if p.scoped() {
				// the scope's until bounds what is sent (AP Apartments
				// v1.5, Block 11, item 2), and its notifications come on
				// this stream (item 5), the Cube's being closed to it
				sub.notices, sub.first, sub.until = true, c.part == cubes[0].part, p.scope.Until
			}
		}
		sub.refreshRooms(c.rt.roomInfo())
		if held[c.part] == nil {
			held[c.part] = map[uint8]bool{}
			for n := range sub.rooms {
				held[c.part][n] = true
			}
		}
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
		up := make(chan struct{})
		timeUp = up
		if d := p.scope.Until.Sub(s.now()); d <= 0 {
			close(up)
		} else {
			tm := s.clock().AfterFunc(d, func() { close(up) })
			defer tm.Stop()
		}
	}
	// names is who a scoped reader is told by name on the stream, as the log
	// tells it (nameRule); read again at each check, so that a user no longer
	// its own loses its name there. One made while the stream is open is
	// "other" until then.
	var names nameRule
	if p.scoped() {
		if names, err = s.scopedNames(r.Context(), s.opts.Store, p); err != nil {
			return err
		}
	}
	var scopedIDs uint64
	ls.reset()
	return s.serveMerged(w, r, &mergedStream{
		p: p, kind: kind, cubes: cubes, narrow: narrow, ended: timeUp,
		shows: func(c mergedCube, d view.Device) bool { return held[c.part][d.RoomID] },
		// A scoped caller resumes nothing (AP Apartments v1.5, Block 11,
		// item 2): the ring judges its events by today's room set, so that a
		// cursor from an earlier stay would replay what happened between
		// two stays while the ring holds it. Every Cube is a resync across
		// stays, which says so where the client had a cursor, and then the
		// state of its rooms: that sends less than a replay cut at the
		// scope's start would, and the page reads the state anyway. The
		// replay's bound at until (sees) stays as a second guard.
		resumes: !p.scoped(),
		write: func(c mergedCube, ev event, id string) (any, string, bool) {
			// the policy of notifications is scopeTold's, by the scope the
			// stream was admitted with, which may be an integration chain's
			// and not the user's own (AP Apartments v1.5, Block 11);
			// holdsRoom only routes
			if p.scoped() && ev.Notification != nil && !s.scopeTold(p.scope, *ev.Notification) {
				return nil, "", false
			}
			if p.scoped() && id != "" {
				// The Cube's ids count the events of every room: their gaps
				// would tell a guest how much the others' rooms do. It
				// resumes nothing, so its id is a count of its own, which
				// only keeps the client sending a Last-Event-ID to be told
				// to resync.
				scopedIDs++
				id = strconv.FormatUint(scopedIDs, 10)
			}
			ev = ls.labelEvent(c.rt, ev)
			if p.scoped() {
				// stripped, with the names and the set_by of the log; a
				// live line is of its device's room now
				ev.cubeRow = c.rt.storeID.Load()
				if d, ok := c.rt.deviceOf(ev.Device); ok {
					ev.roomRow = d.RoomID
				}
				ev = names.told(ev)
				ev = ls.scopedNotification(c.rt, ev)
			}
			return aptEvent{event: ev, Cube: c.part}, id, true
		},
		// the Cube stream's check, with that of the apartment's Cubes and
		// rooms (aptStillHeld) beside the caller's; the rooms' numbers are
		// read anew after it (narrow: a room the Cube deleted drops out)
		check: func() (*principal, bool) {
			q, ok := s.streamAdmitted(r, p)
			if !ok {
				s.log.Info("event stream ended: its caller is not let in any more", "apartment", a.Key, "remote", s.clientIP(r))
				return nil, false
			}
			if !s.aptStillHeld(r, q, a.UUID, members) {
				s.log.Info("event stream ended: the apartment or the caller's right to it changed", "apartment", a.Key, "remote", s.clientIP(r))
				return nil, false
			}
			if q.scoped() {
				var err error
				if names, err = s.scopedNames(r.Context(), s.opts.Store, q); err != nil {
					// no name rather than one read before
					s.log.Warn("event stream: the reader's users not read", "error", err)
					names = nameRule{}
				}
			}
			ls.refreshLanguage(q.userID())
			ls.reset()
			return q, true
		},
		log: []any{"apartment", a.Key, "remote", s.clientIP(r)},
	})
}
