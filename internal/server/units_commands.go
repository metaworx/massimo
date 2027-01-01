// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The commands to heating units (AP HeatSource v1.3, Block 5;
// docs/api-v1.md, "Units"): a set of one writable field or a run of one
// action, sent to the unit's source on the units' stream, and ended by the
// source's confirmation, by the timeout, or by the server where the unit or
// its integration goes, or at a start.
//
// A command is a row of the store's commands with the unit's id, queued and
// then sent. It ends once: only by a compare-and-set of the store
// (FinishCommand), and only its winner writes the unit's log line.
//
// Delivery (D35-D): the unit_command event goes to the newest stream of the
// source's own key alone, outside the ring of the units' stream, so that no
// replay has it. A command is written at most once: what was written is
// kept in memory, and one that no stream took is written to the next that
// connects.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/units"
)

const (
	unitSetRoute     = "POST /api/v1/units/{id}/set"
	unitActionRoute  = "POST /api/v1/units/{id}/actions/{key}"
	unitConfirmRoute = "POST /api/v1/units/{id}/commands/{cmd}"
	unitTicketRoute  = "POST /api/v1/units/events/ticket"
	commandRoute     = "GET /api/v1/commands/{id}"

	// unitSetAction and unitRunAction are the actions of the commands'
	// rows (audit.go).
	unitSetAction = "unit.set"
	unitRunAction = "unit.action"

	// unitCommandEventKind is the event of a command on the source's
	// stream.
	unitCommandEventKind = "unit_command"

	// unitCommandTimeout is how long a command waits for its
	// confirmation (H3).
	unitCommandTimeout = 60 * time.Second

	// unitSignOfLife is how long a source's last request counts it as there
	// (HeatSource.D42-B).
	unitSignOfLife = 90 * time.Second

	// unitSourceGrace is how long a source may be not connected before a
	// command to its units is refused (HeatSource.D40-A).
	unitSourceGrace = 15 * time.Second

	// maxUnitCommands bounds the open commands of one unit,
	// maxScopedUnitCommands those waiting of one user limited to apartments,
	// over all units, and maxScopedUnitPlaces those of one unit that all
	// such users hold together, so that places stay free for the others
	// (AP HeatSource v1.3, Block 9, D50-A).
	maxUnitCommands       = 8
	maxScopedUnitCommands = 3
	maxScopedUnitPlaces   = 6

	// unitEndRetry is the delay after which the end of a command that ran
	// out of time is tried again where the store refused it, and
	// unitEndRetries how often; the next start ends what is left.
	unitEndRetry   = 5 * time.Second
	unitEndRetries = 5
)

// unitCommandRoutes registers the commands' routes. The confirmation is for
// any caller, and its handler admits the source's own key alone.
func (s *Server) unitCommandRoutes(api, filtered func(string, string, func(http.ResponseWriter, *http.Request) error)) {
	filtered(unitSetRoute, "units.control", s.setUnitField)
	filtered(unitActionRoute, "units.control", s.runUnitAction)
	api(unitConfirmRoute, capAny, s.confirmUnitCommand)
}

// unitAccepted is the 202 of a command, and what a replay of it answers.
type unitAccepted struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

func acceptedUnit(uuid string) unitAccepted {
	return unitAccepted{ID: uuid, State: store.StateSent}
}

// unitCommandEvent is the data of a unit_command event: the command, the
// unit by its id and the source's own key, the item ("field:<key>" or
// "action:<key>"), what is written or given, and the seconds left to
// confirm it.
type unitCommandEvent struct {
	Command   string `json:"command"`
	Unit      string `json:"unit"`
	SourceKey string `json:"source_key"`
	Item      string `json:"item"`
	Value     any    `json:"value,omitempty"`  // of a field, also false and 0
	Params    any    `json:"params,omitempty"` // of an action, {} for none
	ExpiresIn int    `json:"expires_in"`
}

// How far a waiting command got to its source.
const (
	unitNotSent    = iota // to be written to a stream that takes it
	unitSentOut           // written, or being written: never again
	unitSendFailed        // its write failed: never again
)

// unitPending is a command that waits for its confirmation.
type unitPending struct {
	id          int64
	integration int64
	event       unitCommandEvent
	line        unitCommandLine
	deadline    time.Time
	sent        int
	// limited says that the command's author was limited to apartments
	// when it was taken (D50-A).
	limited bool
	timer   notify.Timer
	failed  int // how often the store refused its end
}

// unitSourceStream is a stream of a source's own key; wake asks it to write
// what waits.
type unitSourceStream struct {
	integration int64
	wake        chan struct{}
}

// unitDispatch holds the waiting commands and the sources' streams. The
// zero value is ready.
type unitDispatch struct {
	// order is held where a command is made, claimed or ended, so that the
	// cap on a unit's open commands counts them all, and a unit or an
	// integration that goes leaves none behind.
	order sync.Mutex

	// late are the commands, by row id, known to have their late line, so
	// that a source repeating its success costs no read of the log; at
	// most maxTracked, then forgotten, and the log asked again.
	lateMu sync.Mutex
	late   map[int64]bool

	mu      sync.Mutex
	pending map[int64]*unitPending        // by command row id
	streams map[int64][]*unitSourceStream // by integration id, the newest last
	closed  bool
	// A source is connected while a stream of its own key is open and its
	// last request is not older than unitSignOfLife. All times are the
	// server's clock's, and all are by integration id: started is the
	// server's start, heard the source's last request, down when it ceased
	// to be connected as its last stream ended, and lapse the timer that
	// finds it without a sign of life.
	started time.Time
	heard   map[int64]time.Time
	down    map[int64]time.Time
	lapse   map[int64]notify.Timer
}

// fresh reports whether the integration's last request is recent enough at
// now. mu must be held.
func (d *unitDispatch) fresh(integration int64, now time.Time) bool {
	at, ok := d.heard[integration]
	return ok && now.Sub(at) < unitSignOfLife
}

// connected reports whether the integration's source is connected at now.
func (d *unitDispatch) connected(integration int64, now time.Time) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.streams[integration]) > 0 && d.fresh(integration, now)
}

// away reports whether the integration's source has been not connected for
// longer than unitSourceGrace at now.
func (d *unitDispatch) away(integration int64, now time.Time) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	since := d.started
	switch at, heard := d.heard[integration]; {
	case len(d.streams[integration]) == 0:
		if down, ok := d.down[integration]; ok {
			since = down
		}
	case d.fresh(integration, now):
		return false
	case heard:
		since = at.Add(unitSignOfLife)
	}
	return now.Sub(since) > unitSourceGrace
}

// hear keeps that the integration's source made a request at now, and
// reports whether that connects it again, a stream of it being open. expire
// is called once its time is up (lapsed).
func (d *unitDispatch) hear(integration int64, now time.Time, clock notify.Clock, expire func(int64)) (revived bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return false
	}
	revived = len(d.streams[integration]) > 0 && !d.fresh(integration, now)
	if d.heard == nil {
		d.heard, d.lapse = map[int64]time.Time{}, map[int64]notify.Timer{}
	}
	d.heard[integration] = now
	// one timer for each integration, not moved by each request
	if d.lapse[integration] == nil {
		d.lapse[integration] = clock.AfterFunc(unitSignOfLife, func() { expire(integration) })
	}
	return revived
}

// lapsed is asked as the integration's timer fires: where a later request
// gave it more time, the timer is set for the rest, else it reports whether
// an open stream's source is no longer connected.
func (d *unitDispatch) lapsed(integration int64, now time.Time, clock notify.Clock, expire func(int64)) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return false
	}
	if rest := d.heard[integration].Add(unitSignOfLife).Sub(now); rest > 0 {
		d.lapse[integration] = clock.AfterFunc(rest, func() { expire(integration) })
		return false
	}
	delete(d.lapse, integration)
	return len(d.streams[integration]) > 0
}

// wakeNewest asks the newest stream of the integration to write what
// waits. mu must be held.
func (d *unitDispatch) wakeNewest(integration int64) {
	if l := d.streams[integration]; len(l) > 0 {
		select {
		case l[len(l)-1].wake <- struct{}{}:
		default:
		}
	}
}

// join adds a stream of the integration's own key, the newest, which alone
// is written the commands.
func (d *unitDispatch) join(integration int64) *unitSourceStream {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.streams == nil {
		d.streams = map[int64][]*unitSourceStream{}
	}
	st := &unitSourceStream{integration: integration, wake: make(chan struct{}, 1)}
	d.streams[integration] = append(d.streams[integration], st)
	d.wakeNewest(integration)
	return st
}

// leave removes a stream; the next newest takes over. Where none is left,
// the integration is not connected from now, or from before where its sign
// of life ran out first.
func (d *unitDispatch) leave(st *unitSourceStream, now time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	l := slices.DeleteFunc(d.streams[st.integration], func(x *unitSourceStream) bool { return x == st })
	if len(l) == 0 {
		delete(d.streams, st.integration)
		if at, ok := d.heard[st.integration]; ok {
			if d.down == nil {
				d.down = map[int64]time.Time{}
			}
			if end := at.Add(unitSignOfLife); end.Before(now) {
				now = end
			}
			d.down[st.integration] = now
		}
		return
	}
	d.streams[st.integration] = l
	d.wakeNewest(st.integration)
}

// add keeps a new command with its timer and wakes the source's stream.
func (d *unitDispatch) add(p *unitPending, clock notify.Clock, expire func(int64)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return
	}
	if d.pending == nil {
		d.pending = map[int64]*unitPending{}
	}
	d.pending[p.id] = p
	id := p.id
	p.timer = clock.AfterFunc(unitCommandTimeout, func() { expire(id) })
	d.wakeNewest(p.integration)
}

// again keeps a command whose end was not written, to expire after delay.
func (d *unitDispatch) again(p *unitPending, clock notify.Clock, delay time.Duration, expire func(int64)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return
	}
	d.pending[p.id] = p
	id := p.id
	p.timer = clock.AfterFunc(delay, func() { expire(id) })
}

// unlimited reports whether the command id waits here and its author was
// not limited to apartments. One that does not wait here, though its row is
// open (its end refused by the store until given up), counts as a limited
// user's.
func (d *unitDispatch) unlimited(id int64) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	p := d.pending[id]
	return p != nil && !p.limited
}

// take removes the command and stops its timer; nil where none waits.
func (d *unitDispatch) take(id int64) *unitPending {
	d.mu.Lock()
	defer d.mu.Unlock()
	p := d.pending[id]
	if p == nil {
		return nil
	}
	delete(d.pending, id)
	p.timer.Stop()
	return p
}

// claim marks as written the oldest unsent command of st's integration
// whose time is not up at now, and returns it; nil where none is left or st
// is not the newest. A command is claimed directly before its own write, so
// that one behind a write that stalls is not taken for written, and one
// that ended meanwhile is not there to claim.
func (d *unitDispatch) claim(st *unitSourceStream, now time.Time) *unitPending {
	d.order.Lock() // not while commands are being ended
	defer d.order.Unlock()
	d.mu.Lock()
	defer d.mu.Unlock()
	if l := d.streams[st.integration]; len(l) == 0 || l[len(l)-1] != st {
		return nil
	}
	var next *unitPending
	for _, p := range d.pending {
		if p.integration == st.integration && p.sent == unitNotSent && now.Before(p.deadline) && (next == nil || p.id < next.id) {
			next = p
		}
	}
	if next != nil {
		next.sent = unitSentOut
	}
	return next
}

// writeFailed keeps that the write of a claimed command failed: it is never
// written again.
func (d *unitDispatch) writeFailed(p *unitPending) {
	d.mu.Lock()
	defer d.mu.Unlock()
	p.sent = unitSendFailed
}

// sentTo is how far the command got.
func (d *unitDispatch) sentTo(p *unitPending) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return p.sent
}

// firstLate marks the command as having its late line and reports whether
// it was not marked yet.
func (d *unitDispatch) firstLate(id int64) bool {
	d.lateMu.Lock()
	defer d.lateMu.Unlock()
	if d.late[id] {
		return false
	}
	if d.late == nil || len(d.late) >= maxTracked {
		d.late = map[int64]bool{}
	}
	d.late[id] = true
	return true
}

// forgetLate takes firstLate's mark back: the line was not written.
func (d *unitDispatch) forgetLate(id int64) {
	d.lateMu.Lock()
	defer d.lateMu.Unlock()
	delete(d.late, id)
}

// close stops every timer: the commands left are ended at the next start.
func (d *unitDispatch) close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	for _, t := range d.lapse {
		t.Stop()
	}
	d.lapse = nil
	for _, p := range d.pending {
		p.timer.Stop()
	}
	d.pending = nil
}

// writeUnitCommands writes to st what waits for its source, each once, one
// after the other; false ends the stream, a write having failed.
func (s *Server) writeUnitCommands(ctx context.Context, w http.ResponseWriter, st *unitSourceStream) bool {
	rc := http.NewResponseController(w)
	for {
		if ctx.Err() != nil {
			return false
		}
		now := s.clock().Now()
		p := s.unitCmds.claim(st, now)
		if p == nil {
			return true
		}
		ev := p.event
		ev.ExpiresIn = int(math.Ceil(p.deadline.Sub(now).Seconds()))
		raw, err := json.Marshal(ev)
		if err == nil {
			// No id: the event is no change of the ring, and a resume is
			// to skip nothing for it.
			_, err = io.WriteString(w, "event: "+unitCommandEventKind+"\ndata: "+string(raw)+"\n\n")
		}
		if err == nil {
			err = rc.Flush()
		}
		if err != nil {
			s.log.Warn("units stream ended: a command not written", "command", ev.Command, "error", err)
			s.unitCmds.writeFailed(p)
			return false
		}
	}
}

// hearSource keeps that the source of the integration made a request, its
// sign of life (HeatSource.D42-B), in memory alone, and tells the units'
// streams where that connects it again.
func (s *Server) hearSource(ctx context.Context, integration int64) {
	if s.unitCmds.hear(integration, s.clock().Now(), s.clock(), s.expireSource) {
		s.unitsChanged(ctx)
	}
}

// expireSource tells the units' streams of a source that has made no
// request for unitSignOfLife.
func (s *Server) expireSource(integration int64) {
	if s.track() == nil {
		return // stopping
	}
	defer s.wg.Done()
	if s.unitCmds.lapsed(integration, s.clock().Now(), s.clock(), s.expireSource) {
		s.unitsChanged(context.Background())
	}
}

// ownSourceKey reports whether p is an integration's own key, acting for
// nobody: the source of its units.
func ownSourceKey(p *principal) bool { return p.integration != nil && p.actsFor == nil }

// unitCommandBody decodes a command's body: one JSON value with no member
// the route does not know; an empty body is read as {} where it may be. The
// refusal repeats nothing of it.
func unitCommandBody(w http.ResponseWriter, r *http.Request, emptyOK bool, to any) error {
	body, err := unitBody(w, r)
	if err != nil {
		return err
	}
	if emptyOK && len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(to); err != nil {
		return fail(http.StatusBadRequest, "bad body")
	}
	if _, err := dec.Token(); err != io.EOF {
		return fail(http.StatusBadRequest, "bad body: more than one value")
	}
	return nil
}

// setUnitField handles POST /api/v1/units/{id}/set: {"field": key,
// "value": v}.
func (s *Server) setUnitField(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Field string `json:"field"`
		Value any    `json:"value"`
	}
	if err := unitCommandBody(w, r, false, &req); err != nil {
		return err
	}
	return s.commandUnit(w, r, unitSetAction, unitFieldItem+req.Field, req.Value, nil,
		func(d units.Description) error { return d.CheckSet(req.Field, req.Value) })
}

// runUnitAction handles POST /api/v1/units/{id}/actions/{key}: {"params":
// {...}}, or no body for an action without parameters.
func (s *Server) runUnitAction(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Params map[string]any `json:"params"`
	}
	if err := unitCommandBody(w, r, true, &req); err != nil {
		return err
	}
	if req.Params == nil {
		req.Params = map[string]any{}
	}
	key := r.PathValue("key")
	return s.commandUnit(w, r, unitRunAction, unitActionItem+key, nil, req.Params,
		func(d units.Description) error { return d.CheckAction(key, req.Params) })
}

// unitCheckRefusal is the refusal of a write the description does not
// allow. It names the field or parameter of the description, never what
// the caller sent.
func unitCheckRefusal(err error) error {
	var v *units.ValueError
	switch {
	case errors.Is(err, units.ErrNoField), errors.Is(err, units.ErrNotWritable), errors.Is(err, units.ErrNoAction):
		return refuse(http.StatusUnprocessableEntity, codeUnitNoControl)
	case errors.As(err, &v) && v.Reason == units.ReasonUnknown:
		return refuse(http.StatusBadRequest, codeUnitParamUnknown)
	case errors.As(err, &v):
		return refuse(http.StatusBadRequest, codeUnitValue, v.Key, v.Reason)
	}
	return fail(http.StatusInternalServerError, "%v", err)
}

// commandUnit makes the request's command row a command of the unit, hands
// it to the source and answers 202.
func (s *Server) commandUnit(w http.ResponseWriter, r *http.Request, action, item string, value any, params map[string]any,
	check func(units.Description) error) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ctx := r.Context()
	p := principalOf(r)
	id := r.PathValue("id")
	viewer := s.newUnitViewer(p)
	// read finds the unit, one the caller does not see as one that is not
	// there.
	read := func() (store.Unit, error) {
		u, ok, err := st.UnitByUUID(ctx, id)
		if err == nil && ok {
			ok, err = s.unitVisible(ctx, viewer, u)
		}
		if err != nil {
			return u, fail(http.StatusInternalServerError, "%v", err)
		}
		if !ok {
			return u, refuse(http.StatusNotFound, codeUnitUnknown, units.Cut(id, units.MaxEcho))
		}
		return u, nil
	}
	a := auditOf(r)
	if a == nil || a.commandID == 0 {
		return fail(http.StatusInternalServerError, "the command was not recorded; see the log")
	}

	unlock := sync.OnceFunc(s.unitCmds.order.Unlock)
	s.unitCmds.order.Lock()
	defer unlock()
	if p.scoped() {
		// The scope as it is now: a stay may have ended, or the unit been
		// taken out of the apartment, while the request waited. An unscoped
		// caller is not read again, since that costs each command the reads
		// of an admission: one given its first stay meanwhile has this one
		// command taken.
		q, ok := s.admittedHolding(ctx, p, "units.control")
		if !ok {
			return refuse(http.StatusNotFound, codeUnitUnknown, units.Cut(id, units.MaxEcho))
		}
		p, viewer = q, s.newUnitViewer(q)
	}
	u, err := read()
	if err != nil {
		return err
	}
	if err := check(u.Description); err != nil {
		return unitCheckRefusal(err)
	}
	if ok, err := s.unitItemAllowed(ctx, viewer, u, item); err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	} else if !ok {
		return refuse(http.StatusForbidden, codeUnitNoControl)
	}
	if !u.Available {
		return refuse(http.StatusConflict, codeUnitUnavailable)
	}
	if s.unitCmds.away(u.IntegrationID, s.clock().Now()) {
		return refuse(http.StatusConflict, codeUnitNotConnected)
	}
	if p.scoped() {
		// Before the unit's own cap, whose refusal tells of others' commands.
		open, err := st.OpenUnitCommands(ctx, 0)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		mine, limited := 0, 0
		for _, c := range open {
			if c.UserID == p.userID() {
				mine++
			}
			if c.UnitID == u.ID && !s.unitCmds.unlimited(c.ID) {
				limited++
			}
		}
		if mine >= maxScopedUnitCommands {
			return refuse(http.StatusConflict, codeUnitOwnCommandLimit, maxScopedUnitCommands)
		}
		if limited >= maxScopedUnitPlaces {
			return refuse(http.StatusConflict, codeUnitGroupCommandLimit, maxScopedUnitPlaces)
		}
	}
	n, err := st.CountOpenUnitCommands(ctx, u.ID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if n >= maxUnitCommands {
		return refuse(http.StatusConflict, codeUnitCommandLimit, maxUnitCommands)
	}
	if h := s.opts.unitCommandChecked; h != nil {
		h()
	}
	if err := st.SetCommandUnit(context.WithoutCancel(ctx), a.commandID, u.ID, store.UnitRequest{Item: item, Value: value, Params: params}); err != nil {
		return unitFail(err, units.Cut(id, units.MaxEcho))
	}
	pend := &unitPending{id: a.commandID, integration: u.IntegrationID, limited: p.scoped(), deadline: s.clock().Now().Add(unitCommandTimeout),
		event: unitCommandEvent{Command: a.commandUUID, Unit: u.UUID, SourceKey: u.SourceKey, Item: item, Value: value},
		line:  unitCommandLine{Unit: u, Item: item, Value: value, Params: params, Command: a.commandID, UserID: p.userID(), RealUserID: p.realUserID()}}
	if action == unitRunAction {
		pend.event.Params = params
	}
	s.unitCmds.add(pend, s.clock(), s.expireUnitCommand)
	unlock()
	if h := s.opts.unitCommandSent; h != nil {
		h(a.commandUUID)
	}
	writeJSON(w, http.StatusAccepted, acceptedUnit(a.commandUUID))
	return nil
}

// unitResult is a command's result: whether it went through, and why not.
func unitResult(code *errCode, text string) json.RawMessage {
	out := map[string]any{"ok": code == nil}
	if code != nil {
		out["code"] = code.name
		if text == "" {
			text = code.format
		}
		out["error"] = text
	}
	raw, _ := json.Marshal(out)
	return raw
}

// expireUnitCommand ends a command whose time is up: lost where it never
// reached the source, else unanswered. Each raises the alert (D36-C),
// but where a command made later for the same item was confirmed
// meanwhile: the unit is then as last wished, and the line is at info,
// which is no alert.
func (s *Server) expireUnitCommand(id int64) {
	if s.track() == nil {
		return // stopping: the next start ends it
	}
	defer s.wg.Done()
	// held until the line is written: a success confirmed meanwhile is
	// written after the alert it settles
	s.unitCmds.order.Lock()
	defer s.unitCmds.order.Unlock()
	p := s.unitCmds.take(id)
	if p == nil {
		return
	}
	result, code := unitResultTimeout, codeUnitTimeout
	state := store.StateFailed
	if s.unitCmds.sentTo(p) != unitSentOut {
		result, code, state = unitResultLost, codeUnitLost, store.StateDropped
	}
	won, err := s.opts.Store.FinishCommand(context.Background(), id, state, http.StatusAccepted, unitResult(code, ""))
	if err != nil && !won {
		if p.failed++; p.failed == 1 {
			s.log.Error("api: a unit command not ended, tried again", "command", p.event.Command, "error", err)
		}
		if p.failed <= unitEndRetries {
			s.unitCmds.again(p, s.clock(), unitEndRetry, s.expireUnitCommand)
		}
		return
	}
	if won {
		if h := s.opts.unitCommandEnded; h != nil {
			h(p.event.Command)
		}
		line := p.line.line(result, "")
		later, err := s.opts.Store.UnitItemConfirmedAfter(context.Background(), p.line.Unit.ID, p.line.Item, id)
		if err != nil {
			s.log.Warn("api: a unit's later commands not read", "command", p.event.Command, "error", err)
		}
		if later {
			line.Level = "info"
		}
		s.logUnitLine(line)
	}
}

// confirmUnitCommand handles POST /api/v1/units/{id}/commands/{cmd} of the
// unit's source: {"ok": true} or {"ok": false, "error": "…"}. The first
// ends the command; a later one is answered the row's state and changes
// nothing, but a success after a timeout or a lost delivery writes one
// line, which settles the alert.
func (s *Server) confirmUnitCommand(w http.ResponseWriter, r *http.Request) error {
	p, err := unitSource(r)
	if err != nil {
		return err
	}
	st, err := s.userStore()
	if err != nil {
		return err
	}
	var req struct {
		OK    *bool  `json:"ok"`
		Error string `json:"error"`
	}
	if err := unitCommandBody(w, r, false, &req); err != nil {
		return err
	}
	if req.OK == nil || *req.OK && req.Error != "" {
		return fail(http.StatusBadRequest, `bad body: "ok" is true, or false with an optional "error"`)
	}
	ctx := context.WithoutCancel(r.Context())
	id, cmdID := r.PathValue("id"), r.PathValue("cmd")
	// the source's own units alone, the deleted ones among them
	list, err := st.HistoryUnits(ctx, p.integration.ID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	i := slices.IndexFunc(list, func(u store.Unit) bool { return u.UUID == id })
	if i < 0 {
		return refuse(http.StatusNotFound, codeUnitUnknown, units.Cut(id, units.MaxEcho))
	}
	c, ok, err := st.CommandByUUID(ctx, cmdID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || c.ParentID != 0 || c.UnitID != list[i].ID || !isUnitCommand(c) {
		return refuse(http.StatusNotFound, codeCommandUnknown, units.Cut(cmdID, units.MaxEcho))
	}
	state, result, code, text := store.StateAcknowledged, unitResultOK, (*errCode)(nil), ""
	if !*req.OK {
		state, result, code, text = store.StateFailed, unitResultRefused, codeUnitRefused, cleanUnitError(req.Error)
	}
	won := false
	if !store.Final(c.State) {
		if won, err = s.endByConfirmation(ctx, c, state, result, code, text); err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
	}
	if won {
		writeJSON(w, http.StatusOK, unitAccepted{ID: c.UUID, State: state})
		return nil
	}
	// ended by another: by now or before
	if c, ok, err = st.CommandByUUID(ctx, c.UUID); err != nil || !ok {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if *req.OK {
		if err := s.lateUnitCommand(ctx, st, c); err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
	}
	writeJSON(w, http.StatusOK, unitAccepted{ID: c.UUID, State: c.State})
	return nil
}

// endByConfirmation ends the command c as its source confirmed it and writes
// its line, where nothing else ended it, which won reports.
func (s *Server) endByConfirmation(ctx context.Context, c store.Command, state, result string, code *errCode, text string) (won bool, err error) {
	s.unitCmds.order.Lock()
	defer s.unitCmds.order.Unlock()
	if won, err = s.opts.Store.FinishCommand(ctx, c.ID, state, http.StatusAccepted, unitResult(code, text)); !won {
		return false, err
	}
	var line unitCommandLine
	if pend := s.unitCmds.take(c.ID); pend != nil {
		line = pend.line
	} else {
		line = s.unitLineOfRow(ctx, c)
	}
	s.logUnitCommand(line, result, text)
	return true, err
}

// lateUnitCommand writes the line of a success confirmed after its command
// ended unanswered, once per command: the server remembers it, and after a
// restart the log itself says whether it was written.
func (s *Server) lateUnitCommand(ctx context.Context, st *store.Store, c store.Command) (err error) {
	var res struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(c.Result, &res) != nil || res.Code != codeUnitTimeout.name && res.Code != codeUnitLost.name {
		return nil
	}
	if !s.unitCmds.firstLate(c.ID) {
		return nil
	}
	defer func() {
		if err != nil {
			s.unitCmds.forgetLate(c.ID)
		}
	}()
	// Whoever ended the command holds order until its line is written, which
	// is to stand before this one; the lock is not held over the read.
	s.unitCmds.order.Lock()
	s.unitCmds.order.Unlock()
	if err := st.FlushEvents(ctx); err != nil {
		return err
	}
	had, err := st.Events(ctx, store.EventQuery{Server: true, Kind: "unit_late", CommandID: c.ID, Audit: true, Limit: 1})
	if err != nil || len(had) > 0 {
		return err
	}
	s.logUnitCommand(s.unitLineOfRow(ctx, c), unitResultLate, "")
	return nil
}

// isUnitCommand reports whether a row is a unit's command, by its action: a
// refused one has no unit's id.
func isUnitCommand(c store.Command) bool {
	return c.Action == unitSetAction || c.Action == unitRunAction
}

// unitLineOfRow is the line's command of a row that waits no more in
// memory: its unit as it is now, what it asked, and its author as its audit
// row has it.
func (s *Server) unitLineOfRow(ctx context.Context, c store.Command) unitCommandLine {
	st := s.opts.Store
	var req store.UnitRequest
	if err := json.Unmarshal(c.Request, &req); err != nil {
		s.log.Warn("api: a unit command's request not read", "command", c.UUID, "error", err)
	}
	u, ok, err := st.HistoryUnit(ctx, c.UnitID)
	if err != nil || !ok {
		s.log.Warn("api: the unit of a command not read", "command", c.UUID, "error", err)
		u = store.Unit{ID: c.UnitID}
	}
	line := unitCommandLine{Unit: u, Item: req.Item, Value: req.Value, Params: req.Params, Command: c.ID, UserID: c.UserID, RealUserID: c.UserID}
	if e, found, err := st.AuditOfCommand(ctx, c.ID); err == nil && found {
		line.RealUserID = e.RealUserID
	}
	return line
}

// endUnitCommands ends the open commands that match, each with the reason
// code, and writes the line of each it ended. status below 0 keeps the one
// the row has.
func (s *Server) endUnitCommands(ctx context.Context, unitID int64, match func(store.Command) bool, status int, code *errCode, reason string) {
	st := s.opts.Store
	ctx = context.WithoutCancel(ctx) // the unit is gone, whoever waits
	s.unitCmds.order.Lock()
	defer s.unitCmds.order.Unlock()
	list, err := st.OpenUnitCommands(ctx, unitID)
	if err != nil {
		logFailed(ctx, s.log, slog.LevelError, "api: unit commands not ended", err)
		return
	}
	for _, c := range list {
		if match != nil && !match(c) {
			continue
		}
		won, err := st.FinishCommand(ctx, c.ID, store.StateDropped, status, unitResult(code, ""))
		if err != nil {
			logFailed(ctx, s.log, slog.LevelError, "api: a unit command not ended", err, "command", c.UUID)
		}
		if !won {
			continue
		}
		var line unitCommandLine
		if pend := s.unitCmds.take(c.ID); pend != nil {
			line = pend.line
		} else {
			line = s.unitLineOfRow(ctx, c)
		}
		s.logUnitCommand(line, unitResultCancelled, reason)
	}
}

// endCommandsOfDisabled ends the commands of the integration's units where
// it is disabled.
func (s *Server) endCommandsOfDisabled(ctx context.Context, uuid string) {
	st := s.opts.Store
	ctx = context.WithoutCancel(ctx)
	i, ok, err := st.IntegrationByUUID(ctx, uuid)
	if err != nil {
		logFailed(ctx, s.log, slog.LevelError, "api: unit commands not ended", err, "integration", uuid)
	}
	if err != nil || !ok || i.State != store.IntegrationDisabled {
		return
	}
	list, err := st.HistoryUnits(ctx, i.ID)
	if err != nil {
		logFailed(ctx, s.log, slog.LevelError, "api: unit commands not ended", err, "integration", uuid)
		return
	}
	of := map[int64]bool{}
	for _, u := range list {
		of[u.ID] = true
	}
	s.endUnitCommands(ctx, 0, func(c store.Command) bool { return of[c.UnitID] }, http.StatusAccepted, codeIntegrationDisabled, "integration_disabled")
}

// endUnitCommandsOfTheStop ends the commands a server before left open, at
// a start and before the other unfinished commands are dropped: what waited
// for them is gone with it. An answered one keeps its 202 for a replay.
func (s *Server) endUnitCommandsOfTheStop(ctx context.Context) {
	if s.opts.Store.ReadOnly() {
		return
	}
	s.endUnitCommands(ctx, 0, nil, -1, codeServerRestarted, "restart")
}

// unitCommandReadable says whether the caller p may read the command c of a
// unit (D32-A, D37-A): its author, or a holder of audit that sees the unit;
// through an integration either only where the caller sees the unit, so
// never where the unit is unknown. Without the integration, a holder of
// audit reads the command of an unknown unit. A scoped caller reads its own
// commands alone, and only while it sees the unit (D11-A). The unit of a
// refused command, whose row has no unit's id, is the one its target names;
// unknown is only where no unit is kept under it.
func (s *Server) unitCommandReadable(ctx context.Context, st *store.Store, p *principal, c store.Command) (bool, error) {
	if p.scoped() && (!p.named() || c.UserID == 0 || c.UserID != p.user.ID) {
		return false, nil
	}
	v := s.newUnitViewer(p)
	caller, err := v.callerIntegration(ctx)
	if err != nil {
		return false, err
	}
	u, known, err := commandedUnit(ctx, st, c)
	if err != nil {
		return false, err
	}
	var visible bool
	if known {
		if visible, err = s.unitVisible(ctx, v, u); err != nil {
			return false, err
		}
	}
	if (caller != nil || p.scoped()) && !visible {
		return false, nil
	}
	if !p.named() || c.UserID == p.user.ID {
		return true, nil
	}
	return p.has("audit") && (visible || !known), nil
}

// commandedUnit is the kept unit of the command c: by the row's unit id,
// and for a row that has none, refused before the unit was set on it, by
// its target unit:<uuid>.
func commandedUnit(ctx context.Context, st *store.Store, c store.Command) (store.Unit, bool, error) {
	if c.UnitID != 0 {
		return st.HistoryUnit(ctx, c.UnitID)
	}
	uuid, ok := strings.CutPrefix(c.Target, "unit:")
	if !ok {
		return store.Unit{}, false, nil
	}
	list, err := st.HistoryUnits(ctx, 0)
	if err != nil {
		return store.Unit{}, false, err
	}
	i := slices.IndexFunc(list, func(u store.Unit) bool { return u.UUID == uuid })
	if i < 0 {
		return store.Unit{}, false, nil
	}
	return list[i], true, nil
}
