// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The Cube's clock (AP ClockWakeup v1.1, Block 3). A Cube that reaches its
// NTP servers corrects its clock within minutes, so a difference that a
// greeting shows says that it does not; and a wrong Cube clock shifts every
// programme of that Cube, its devices taking their time from it. So at each
// greeting the server compares the H line's date and time, the Cube's local
// time to the minute, with its own clock in the Cube's time zone, by the
// Cube's own rules (cube.CubeConfig.Local): more than clockLimit apart,
// whichever way the H line's lost seconds fall, gives the Cube's log event
// cube_clock at warn (state off), once in a run; a later greeting within
// it gives cube_clock at info (state ok), which settles it. The Cube's
// panel says so (clock_off in GET /api/v1/cubes). At the Cube's first
// greeting the watch takes its state from the store's newest cube_clock
// event, as the slots' watch does (slots.go).
//
// POST /api/v1/cubes/{sn}/clock (capability cubes, ClockWakeup.D2-A) is the
// remedy: a v: with the server's time and the Cube's own time-zone rules
// (cube.CmdSetTime), which the Cube answered A: on the test Cube and then
// pushed to its devices by radio on its own (docs/cube-protocol.md): 1
// point of the duty cycle per device that answers and 3 per silent one
// (ClockWakeup.D19-D). The queue holds the
// command, as radio traffic of its own (engine.Command.Radio), for its
// normal holds alone, a duty cycle at its limit and too few memory slots,
// not until the duty cycle has room for the estimate, which held the
// whole queue: the Cube's view shows the estimate next to the room left
// below the limit (clock_room_pct), and the person decides (AP
// ClockWakeup v1.2, D16-A). The line is built again as it is sent, so
// that a hold does not make it carry an old time. Once the Cube took it,
// the log's clock_set event records the push, which can change the
// devices' clocks (Block 5), and a refresh clockReadBack later reads the
// Cube's clock back, whose greeting settles the warning where it agrees.

import (
	"context"
	"net/http"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/devclock"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// The rule of the Cube's clock and the cost of setting it.
const (
	// clockLimit is how far apart the Cube's clock and the server's may
	// be at a greeting before the warning: wider than the minutes NTP
	// takes, narrower than a programme's step.
	clockLimit = 5 * time.Minute
	// clockPointsAnswering and clockPointsSilent are the duty cycle a v:
	// with the time is expected to cost per device of the Cube, in points,
	// for a device the Cube holds a valid state for and for one it does
	// not (ClockWakeup.D19-D). Seven readings on the test Cube, firmware 1.1.3,
	// put a device that answers at about 1 point and a silent one at about 2½
	// to 3 (docs/cube-protocol.md, "The Cube's clock pushed to its
	// devices").
	clockPointsAnswering = 1
	clockPointsSilent    = 3
	// clockTimeout bounds the request, its wait in the queue's holds
	// included, as a wakeup's is (wakeup_api.go).
	clockTimeout = 2 * time.Minute
	// clockReadBackAfter is how long after the Cube took its time the
	// server reconnects to read its clock back: the H line showed the new
	// time 11 s after the A: on the test Cube.
	clockReadBackAfter = 15 * time.Second
)

// The states of a cube_clock event, in its summary.
const (
	clockStateOff = "off" // more than clockLimit apart, at warn
	clockStateOK  = "ok"  // within clockLimit again, at info
)

// clockOff is a Cube's clock found off at a greeting, while the warning
// stands, as GET /api/v1/cubes shows it in clock_off.
type clockOff struct {
	// OffsetS is how far the Cube's clock is ahead of the server's, in
	// seconds, negative behind: to about 30 s, the H line having minutes
	// only. CubeTime is the H line's date and time, ServerTime the
	// server's at that greeting in the Cube's zone; Since the first
	// greeting of the run that found it off; Logged when it was logged.
	OffsetS    int       `json:"offset_s"`
	CubeTime   string    `json:"cube_time"`
	ServerTime string    `json:"server_time"`
	Since      time.Time `json:"since"`
	Logged     time.Time `json:"logged"`
}

// clockWatch is a Cube's clock as its greetings showed it, for the
// warning.
type clockWatch struct {
	mu     sync.Mutex
	seeded bool      // the store's newest cube_clock event read
	off    *clockOff // the warning that stands; nil for none
	checks stepCount // the greetings checked, counted once their events are out; the tests wait for it
}

// cubeClockNow is the server's clock the Cubes' clocks are checked
// against and set to: Options.cubeClock in the tests.
func (s *Server) cubeClockNow() time.Time {
	if s.opts.cubeClock != nil {
		return s.opts.cubeClock()
	}
	return time.Now()
}

// clockEstimate is what setting the clocks of a Cube is expected to cost
// of its duty cycle, in points, from the devices that answer and the ones
// that are silent (ClockWakeup.D19-D; view.Answers).
func clockEstimate(answering, silent int) int {
	return answering*clockPointsAnswering + silent*clockPointsSilent
}

// clockRoom is the room the Cube's duty cycle leaves below the queue's
// limit, at which radio commands wait, in points, by the budget b the
// Cube last reported: what the confirmation of "Set the clocks" shows
// next to the estimate (AP ClockWakeup v1.2, D16-A).
func clockRoom(q *engine.Queue, b cubelan.Budget) int {
	return max(0, q.MaxDutyPct()-b.DutyCyclePct)
}

// cubeZone is the Cube's own configuration, with its time-zone rules,
// from its C line; false before the greeting brought it.
func cubeZone(snap *cubelan.Snapshot) (cube.CubeConfig, bool) {
	h := snap.Hello()
	if h == nil {
		return cube.CubeConfig{}, false
	}
	c := snap.Config(h.RFAddress)
	if c == nil || c.Cube == nil {
		return cube.CubeConfig{}, false
	}
	return *c.Cube, true
}

// clockGreeting checks the Cube's clock at a greeting, once it is
// complete: first the store's newest cube_clock event, then the reading.
// A greeting without the Cube's time, the portal's short H line, or
// without its C line says nothing of it.
func (s *Server) clockGreeting(ctx context.Context, rt *runtime) {
	if s.opts.noClockCheck {
		return
	}
	snap := rt.client.Snapshot()
	h := snap.Hello()
	zone, ok := cubeZone(snap)
	if h == nil || !ok || h.CubeDate == "" || h.CubeTime == "" {
		return
	}
	read, err := time.Parse("2006-01-02 15:04", h.CubeDate+" "+h.CubeTime)
	if err != nil {
		return
	}
	// The server's clock as the greeting ended, a second or so after its
	// H line: well within the H line's minute.
	at := s.cubeClockNow()
	s.seedClock(ctx, rt)
	s.clockRead(rt, read, zone.Local(at), at)
}

// clockRead is one greeting's reading of the Cube's clock: read, its H
// line's local time to the minute, against local, the server's at, in
// the Cube's zone. The Cube's clock lies within the minute from read on,
// so it is off only where that whole minute lies beyond clockLimit.
func (s *Server) clockRead(rt *runtime, read, local, at time.Time) {
	lo := read.Sub(local)
	off := lo > clockLimit || lo+time.Minute <= -clockLimit
	w := &rt.clockCheck
	w.mu.Lock()
	reading := clockOff{OffsetS: int((lo + 30*time.Second).Round(time.Second) / time.Second),
		CubeTime: read.Format("2006-01-02 15:04"), ServerTime: local.Format(time.DateTime)}
	var ev *event
	switch {
	case off && w.off == nil:
		reading.Since, reading.Logged = at, time.Now()
		w.off = &reading
		ev = w.event(clockStateOff, reading)
	case off:
		// The warning stands: its figures are the newest greeting's.
		w.off.OffsetS, w.off.CubeTime, w.off.ServerTime = reading.OffsetS, reading.CubeTime, reading.ServerTime
	case w.off != nil:
		reading.Since = w.off.Since
		w.off = nil
		ev = w.event(clockStateOK, reading)
	}
	w.mu.Unlock()
	if ev != nil {
		rt.emit(*ev)
	}
	w.checks.done()
}

// event is the cube_clock event of a state, with the reading; w.mu is
// held.
func (w *clockWatch) event(state string, r clockOff) *event {
	level := "info"
	if state == clockStateOff {
		level = "warn"
	}
	summary := map[string]any{"state": state, "offset_s": r.OffsetS, "cube_time": r.CubeTime, "server_time": r.ServerTime}
	if !r.Since.IsZero() {
		summary["since"] = r.Since.UTC().Format(time.RFC3339)
	}
	return &event{Kind: "cube_clock", Source: "cube", Level: level, Time: time.Now(), Summary: summary}
}

// seedClock takes, once, the watch's state from the Cube's newest
// cube_clock event in the store: a warning there, which only the next
// cube_clock event settles, stands. A Cube without a row in the store has
// none to read.
func (s *Server) seedClock(ctx context.Context, rt *runtime) {
	w := &rt.clockCheck
	w.mu.Lock()
	done := w.seeded
	w.mu.Unlock()
	id := rt.storeID.Load()
	if done || rt.store == nil || id == 0 {
		return
	}
	evs, err := s.storedLog(ctx, rt.store, map[int64]string{id: rt.cubeSerial()}, logQuery{kind: "cube_clock", minLevel: store.LevelDebug, limit: 1})
	if err != nil {
		s.log.Warn("cube clock: the log's last cube_clock event not read", "cube", rt.cubeSerial(), "error", err)
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.seeded = true
	if len(evs) == 0 || evs[0].Level != "warn" || w.off != nil {
		return
	}
	e := &evs[0]
	since, err := time.Parse(time.RFC3339, summaryText(e, "since"))
	if err != nil {
		since = e.Time
	}
	w.off = &clockOff{CubeTime: summaryText(e, "cube_time"), ServerTime: summaryText(e, "server_time"), Since: since, Logged: e.Time}
	if n, ok := e.Summary["offset_s"].(float64); ok {
		w.off.OffsetS = int(n)
	}
}

// clockState is the Cube's clock found off for its view, nil while no
// warning stands.
func (rt *runtime) clockState() *clockOff {
	w := &rt.clockCheck
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.off == nil {
		return nil
	}
	v := *w.off
	return &v
}

// setCubeClock handles POST /api/v1/cubes/{sn}/clock: 409 while the
// Cube's serial or address is not known yet or it reboots, 503 before its
// greeting brought its time-zone rules; else the v: with the server's
// time through the queue, held for the queue's normal holds alone
// (ClockWakeup.D16-A), and 200 with whether the Cube accepted it,
// the line sent, the time it carries, the devices, how many answer and how many
// are silent, and the estimate, and the budget the Cube
// last reported (an A: carries none). The queue's error is the command's
// (commandError).
func (s *Server) setCubeClock(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	if rt.cubeSerial() == "" {
		return refuse(http.StatusConflict, codeCubeSerialNotKnownYet)
	}
	if rt.client.Address() == "" {
		return refuse(http.StatusConflict, codeCubeAddressNotKnownYet)
	}
	if rt.client.Link().State == cubelan.LinkRebooting {
		return refuse(http.StatusConflict, codeCubeRebooting)
	}
	snap := rt.client.Snapshot()
	zone, ok := rt.rulesHeld()
	if !ok {
		return refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	_, devices := view.Counts(snap, rt.hidden())
	answering, silent := view.Answers(snap, rt.hidden())
	estimate := clockEstimate(answering, silent)
	// stamp builds the line with the server's time now, by the rules the
	// Cube has then.
	var mu sync.Mutex
	stamp := func() (cube.Message, time.Time, error) {
		mu.Lock()
		defer mu.Unlock()
		if z, ok := rt.rulesHeld(); ok {
			zone = z
		}
		at := s.cubeClockNow()
		m, err := cube.CmdSetTime(zone.Winter, zone.Summer, at)
		return m, at, err
	}
	first, at, err := stamp()
	if err != nil {
		// the server's own fault, not the Cube's: the rules come decoded
		// from its C line, whose 5-byte names Encode always takes (AP
		// ClockWakeup v1.1, Block 3), so no page meets it
		return fail(http.StatusInternalServerError, "the cube's time-zone rules: %v", err)
	}
	ctx, cancel := context.WithTimeout(r.Context(), clockTimeout)
	defer cancel()
	sent, sentAt := first, at
	cmd := engine.Command{Key: "clock", Priority: engine.PriorityHigh, Lines: []cube.Message{first}, Radio: true,
		// a command held past its request is not sent at the hold's end
		Wanted: func() bool { return ctx.Err() == nil },
		Stamp: func() ([]cube.Message, error) {
			m, t, err := stamp()
			if err != nil {
				return nil, err
			}
			mu.Lock()
			sent, sentAt = m, t
			mu.Unlock()
			return []cube.Message{m}, nil
		}}
	// a line already being sent is waited for, though the request ends
	res := rt.sendWrite(ctx, cmd)
	if err := s.commandError(rt, res, 0); err != nil {
		return err
	}
	mu.Lock()
	line, when, rules := sent, sentAt, zone
	mu.Unlock()
	accepted := len(res.Replies) == 1 && res.Replies[0].Type == 'A'
	if accepted {
		rt.tookRules(rules.Winter, rules.Summer)
		s.clockSet(r, rt, line, when, devices, answering, silent, estimate, res.Budget)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "accepted": accepted, "line": line.String(), "time": when.UTC().Format(time.RFC3339),
		"devices": devices, "devices_answering": answering, "devices_silent": silent, "estimate_pct": estimate, "budget": res.Budget})
	return nil
}

// clockSet logs the Cube's taking of the server's time, the push to its
// devices with it, for the request's user and command, and reads the
// clock back later. Its summary keeps the duty cycle the Cube reported
// before, so that the push's cost can be read from the read-back's.
func (s *Server) clockSet(r *http.Request, rt *runtime, line cube.Message, at time.Time, devices, answering, silent, estimate int, b cubelan.Budget) {
	summary := map[string]any{"line": line.String(), "time": at.UTC().Format(time.RFC3339), "devices": devices,
		"devices_answering": answering, "devices_silent": silent, "estimate_pct": estimate}
	if !b.UpdatedAt.IsZero() {
		summary["duty_pct"] = b.DutyCyclePct
	}
	ev := event{Kind: "clock_set", Source: "cube", Level: "info", Time: time.Now(), Summary: summary}
	if p := principalOf(r); p.named() {
		ev.userID, ev.realUserID = p.user.ID, p.realUserID()
	}
	if a := auditOf(r); a != nil {
		ev.Command = a.commandID
	}
	s.emitBy(rt, ev)
	// The push can change every device's clock (AP ClockWakeup v1.1,
	// Block 5): on the server's clock of the devices' states.
	rt.devClocks.ResetAll(s.now(), devclock.ClockSet)
	s.readBackClock(rt)
}

// readBackClock reconnects to the Cube clockReadBack after it took its
// time, through the queue as an asked refresh (cube_refresh.go), so that
// its next greeting shows the clock and its check settles the warning.
// Nothing before Run, nor once the Cube is removed.
func (s *Server) readBackClock(rt *runtime) {
	after := s.opts.clockReadBack
	if after == 0 {
		after = clockReadBackAfter
	}
	if after < 0 {
		return
	}
	ctx := s.track()
	if ctx == nil {
		return
	}
	go func() {
		defer s.wg.Done()
		t := time.NewTimer(after)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		s.proxyMu.Lock()
		gone := rt.removed
		s.proxyMu.Unlock()
		if !gone {
			rt.enqueue(ctx, engine.Command{Key: "refresh", Priority: engine.PriorityNormal, Reconnect: true})
		}
	}()
}
