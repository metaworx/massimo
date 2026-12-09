// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A device's clock (AP ClockWakeup v1.1, Block 5, D8-A to D10-A): no line
// of the Cube carries it, so the server estimates it at the switch points
// of a thermostat's week programme in auto mode (internal/devclock). Each
// runtime keeps a devclock.Tracker, which the pump hands every state of a
// thermostat outside a greeting, at the state event's time, the time its
// log row keeps, and the server's clock in the Cube's zone by the Cube's
// own rules (cube.CubeConfig.Local). New batteries, a low battery level
// ok again by the server's rules (the battery events, battery.go), and a
// v: with the time through Massimo (clock_set, cube_clock.go) make a
// clock not known again; the tracker itself sees a wall thermostat's
// return, a Cube restart and the change of summer or winter time.
//
// At the Cube's first greeting the tracker is rebuilt from the log's rows
// of the last clockHistory, as the battery levels are: the states, the
// battery events and clock_set, in the order of their times, a state
// between a hello or disconnected row and the next connected row counting
// as a greeting's; then the greeting's own states, which the pump leaves
// to it. A device's programme and the Cube's zone are the Cube's as it is
// then.
//
// A device's view carries clock (view.Clock): its offset in whole
// minutes, when the switch point that told it was seen, and its level by
// the settings clock_warn and clock_error in effect, ok, warn or error;
// or unknown, why, and since when. A level of warn or error is a sign on
// its row and tile and puts it among its Cube's problems (problems.go).
// An offset that changes a device's level from the one its newest clock
// event has is a clock event: at warn for warn and error, the level in
// its summary, an alert, which the same device's next clock event settles
// (logalerts.go); at info for ok, which a device's first known level
// writes only where its last was not ok. A clock not known writes
// nothing, and a change of the settings shows at once and reaches the
// log at the device's next switch point. The remedy is Set the clocks on
// the Cube's page (POST …/clock).

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/battery"
	"go.metaworx.ch/massimo/internal/devclock"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// clockHistory is how far back the log is read at the start for the
// devices' clocks: a week of switch points, as for the battery levels.
const clockHistory = batteryHistory

// The levels of a device's clock, view.Clock's level and a clock event's
// summary's.
const (
	clockOK      = "ok"
	clockWarn    = "warn"
	clockError   = "error"
	clockUnknown = "unknown"
)

// deviceClocks is what a runtime keeps of its devices' clocks beside the
// tracker: whether the rebuild has run, and the level each device's
// newest clock event has, none counting as ok.
type deviceClocks struct {
	mu      sync.Mutex
	rebuilt bool
	logged  map[string]string
}

// newDeviceClocks is the tracker of a runtime's devices' clocks, its
// programmes and the Cube's zone read from the runtime's snapshot when
// it asks.
func newDeviceClocks(rt *runtime) *devclock.Tracker {
	return &devclock.Tracker{
		ProgramOf: func(dev string) *cube.WeekProgram {
			rf, err := cube.ParseRFAddress(dev)
			if err != nil {
				return nil
			}
			return roomorder.Program(rt.client.Snapshot().Config(rf))
		},
		Local: func(t time.Time) (time.Time, bool) {
			z, ok := cubeZone(rt.client.Snapshot())
			if !ok {
				return time.Time{}, false
			}
			return z.Local(t), true
		},
		LastSwitch: func(t time.Time) (time.Time, bool) {
			z, ok := cubeZone(rt.client.Snapshot())
			if !ok {
				return time.Time{}, false
			}
			return z.LastSwitch(t)
		},
		WallSilence: func() time.Duration { return time.Duration(wallSilence.Load()) },
	}
}

// SetClockLimits sets how far off a device's clock may be before it
// counts as a warning, then an error; 0 or less goes back to
// devclock.DefaultWarn and devclock.DefaultError.
func (s *Server) SetClockLimits(warn, errorAt time.Duration) {
	if warn <= 0 {
		warn = devclock.DefaultWarn
	}
	if errorAt <= 0 {
		errorAt = devclock.DefaultError
	}
	s.clockWarn.Store(int64(warn))
	s.clockError.Store(int64(errorAt))
}

// clockLimits are the two limits in effect.
func (s *Server) clockLimits() (warn, errorAt time.Duration) {
	return time.Duration(s.clockWarn.Load()), time.Duration(s.clockError.Load())
}

// loadClockLimits takes the two limits from the store's settings.
func (s *Server) loadClockLimits(ctx context.Context) {
	var lim [2]time.Duration
	for i, key := range []string{store.ClockWarnKey, store.ClockErrorKey} {
		v, ok, err := s.opts.Store.SettingDuration(ctx, key)
		if err != nil {
			s.log.Warn("setting ignored", "key", key, "error", err)
		} else if ok {
			lim[i] = v
		}
	}
	s.SetClockLimits(lim[0], lim[1])
}

// clockLevel is the level of a clock off by by.
func (s *Server) clockLevel(by time.Duration) string {
	warn, errorAt := s.clockLimits()
	by = max(by, -by)
	switch {
	case by >= errorAt:
		return clockError
	case by >= warn:
		return clockWarn
	}
	return clockOK
}

// clockReport is what the tracker reads of a thermostat's view, autoDST
// its entry's flag of switching summer time by itself, which the view
// does not carry; greeting says the state was read in a greeting. False
// for a virtual wall thermostat and a device that is no thermostat.
func clockReport(d view.Device, autoDST, greeting bool) (devclock.Report, bool) {
	if d.Virtual || !d.Type.IsThermostat() {
		return devclock.Report{}, false
	}
	r := devclock.Report{Wall: d.Type == cube.DeviceWallThermostat, Initialized: d.Reported || d.OutOfDate,
		Valid: d.Reported && d.State != nil, AutoDST: autoDST, Greeting: greeting}
	if r.Valid {
		r.Auto, r.Setpoint = d.State.Mode == cube.ModeAuto, d.State.Setpoint
	}
	return r, true
}

// autoDSTOf is a device's flag of switching summer time by itself, as
// the Cube shows it now: a setting of the device, which the log's rows
// do not keep.
func autoDSTOf(rt *runtime, dev string) bool {
	rf, err := cube.ParseRFAddress(dev)
	if err != nil {
		return false
	}
	st, _ := rt.client.Snapshot().State(rf)
	return st.AutoDST
}

// clockOf is a thermostat's clock for its view at now, and the tracker's
// estimate it came from; nil for a virtual wall thermostat and a device
// that is no thermostat. A clock not known for no event says why from
// the device's view: no current report, not in auto mode, a programme of
// one temperature, or no two switch points that agree yet.
func (s *Server) clockOf(rt *runtime, d view.Device, now time.Time) (*view.Clock, devclock.Clock) {
	if d.Virtual || !d.Type.IsThermostat() {
		return nil, devclock.Clock{}
	}
	c, seen := rt.devClocks.Clock(d.RFAddress, now)
	v := &view.Clock{Level: clockUnknown}
	switch {
	case c.Known:
		// In whole minutes: the poll's 10 s and a wall thermostat's 3
		// minutes between reports leave no seconds worth saying.
		by := c.By.Round(time.Minute)
		n, at := int(by/time.Second), c.Last.At
		v.Level, v.OffsetS, v.Seen = s.clockLevel(by), &n, &at
	case seen && c.Why != "":
		since := c.Since
		v.Why, v.Since = string(c.Why), &since
	case d.State == nil:
		v.Why = string(devclock.NoReport)
	case d.State.Mode != cube.ModeAuto:
		v.Why = string(devclock.NotAuto)
	case !devclock.HasSwitch(rt.devClocks.ProgramOf(d.RFAddress)):
		v.Why = string(devclock.NoSwitch)
	default:
		v.Why = string(devclock.Waiting)
	}
	return v, c
}

// setClock gives a device's view its clock (clockOf).
func (s *Server) setClock(rt *runtime, d *view.Device) {
	d.Clock, _ = s.clockOf(rt, *d, s.now())
}

// withClock gives each device of a list its clock.
func (s *Server) withClock(rt *runtime, devs []view.Device) []view.Device {
	now := s.now()
	for i := range devs {
		devs[i].Clock, _ = s.clockOf(rt, devs[i], now)
	}
	return devs
}

// clockProblem reports whether a device's clock is a problem: known, and
// off by the warning's limit or more.
func clockProblem(d view.Device) bool {
	return d.Clock != nil && (d.Clock.Level == clockWarn || d.Clock.Level == clockError)
}

// clockState hands a thermostat's state, dv, seen at at, to its clock's
// tracker, once the rebuild has run, and reports whether it gave an
// offset; greeting says the pump reads a greeting. Only the pump calls
// it.
func (s *Server) clockState(rt *runtime, dv view.Device, at time.Time, greeting bool) bool {
	l := &rt.devClockLog
	l.mu.Lock()
	rebuilt := l.rebuilt
	l.mu.Unlock()
	if !rebuilt {
		return false // the rebuild takes the greeting's states
	}
	r, ok := clockReport(dv, autoDSTOf(rt, dv.RFAddress), greeting)
	return ok && rt.devClocks.Report(dv.RFAddress, at, r)
}

// clockEvent is the clock event of a device whose state, dv with its
// clock, at at, gave an offset, where its level differs from the one its
// newest clock event has: at warn for warn and error, at info for ok,
// its state dv; nil where it does not, or the clock is not known.
func (s *Server) clockEvent(rt *runtime, dv view.Device, at time.Time) *event {
	v, c := s.clockOf(rt, dv, at)
	if v == nil || !c.Known {
		return nil
	}
	l := &rt.devClockLog
	l.mu.Lock()
	was := cmp.Or(l.logged[dv.RFAddress], clockOK)
	if was == v.Level {
		l.mu.Unlock()
		return nil
	}
	if l.logged == nil {
		l.logged = map[string]string{}
	}
	l.logged[dv.RFAddress] = v.Level
	l.mu.Unlock()
	level := "warn"
	if v.Level == clockOK {
		level = "info"
	}
	dv.Clock = v
	return &event{Kind: "clock", Source: "device", Device: dv.RFAddress, Serial: dv.Serial, Level: level, Time: at, State: dv,
		Summary: map[string]any{"level": v.Level, "from": was, "offset_s": *v.OffsetS, "seen": c.Last.At.UTC().Format(time.RFC3339),
			"switch_at": c.Last.Switch.Format("2006-01-02 15:04")}}
}

// forgetClock forgets a device that left the Cube: its estimate and the
// level its last clock event has, so that a device paired again at its
// address starts afresh, its first warning a clock event that settles
// the old one's alert.
func (rt *runtime) forgetClock(dev string) {
	rt.devClocks.Forget(dev)
	l := &rt.devClockLog
	l.mu.Lock()
	delete(l.logged, dev)
	l.mu.Unlock()
}

// newBatteries reports whether a battery event's summary says new
// batteries: marked (causeReplaced), or a low level ok again by the
// server's rules, which a held flag never is by itself (internal/battery,
// ClearLow).
func newBatteries(summary map[string]any) bool {
	return summary["cause"] == causeReplaced || summary["from"] == string(battery.Low) && summary["level"] == string(battery.OK)
}

// clockBatteries makes a device's clock not known from a change of its
// battery level that says new batteries: marked (replaced), or a low
// level ok again (newBatteries, which reads the change's event in the
// log). Called before the change's event is made, which shows the clock.
func (rt *runtime) clockBatteries(c battery.Change, replaced bool) {
	if replaced || c.From == battery.Low && c.To == battery.OK {
		rt.devClocks.Reset(c.Device, c.At, devclock.Batteries)
	}
}

// clockRows are the kinds of the log's rows the rebuild reads, with
// their source: the devices' states and battery levels, the clocks set,
// and the Cube's greetings, connections and losses, which tell a
// greeting's states.
var clockRows = []struct{ kind, source string }{
	{"state", "device"}, {"battery", "device"}, {"clock_set", "cube"},
	{"hello", "cube"}, {"connected", "cube"}, {"disconnected", "cube"},
}

// rebuildClocks rebuilds the devices' clocks once, at the Cube's first
// greeting, its configurations and time-zone rules read: the log's rows
// (replayClocks), then the greeting's states at now, which the pump left
// to it. From then on the pump hands the tracker each state.
func (s *Server) rebuildClocks(ctx context.Context, rt *runtime) {
	l := &rt.devClockLog
	l.mu.Lock()
	done := l.rebuilt
	l.mu.Unlock()
	if done {
		return
	}
	now := s.now()
	s.replayClocks(ctx, rt, now)
	snap := rt.client.Snapshot()
	hidden := rt.hidden()
	for _, rf := range snap.Devices() {
		if hidden[rf] {
			continue
		}
		if _, ok := snap.State(rf); !ok {
			continue
		}
		dv := view.DeviceOf(snap, rf, s.staleness())
		if r, ok := clockReport(dv, autoDSTOf(rt, dv.RFAddress), true); ok {
			rt.devClocks.Report(dv.RFAddress, now, r)
		}
	}
	l.mu.Lock()
	l.rebuilt = true
	l.mu.Unlock()
}

// replayClocks replays the log's rows of the Cube of the last
// clockHistory before now into the tracker, the oldest first: a state as
// the pump hands it, one between a hello or disconnected row and the next
// connected row as a greeting's; a battery event of new batteries and a
// clock_set as the resets they are. Then it takes each device's level
// from its newest clock event, whatever its age. A Cube without a row in
// the store has no log to replay.
func (s *Server) replayClocks(ctx context.Context, rt *runtime, now time.Time) {
	id := rt.storeID.Load()
	if rt.store == nil || id == 0 {
		return
	}
	since := now.Add(-clockHistory)
	var rows []store.Event
	for _, k := range clockRows {
		page, err := eventRows(ctx, rt.store, store.EventQuery{CubeID: id, Kind: k.kind, Source: k.source, Since: since})
		if err != nil {
			s.log.Warn("devices' clocks not rebuilt from the log", "cube", rt.cubeSerial(), "error", err)
			return
		}
		rows = append(rows, page...)
	}
	slices.SortStableFunc(rows, func(a, b store.Event) int {
		if c := a.Time.Compare(b.Time); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	greeting := false
	for _, row := range rows {
		switch row.Kind {
		case "hello", "disconnected":
			greeting = true
			continue
		case "connected":
			greeting = false
			continue
		}
		var data struct {
			State   view.Device    `json:"state"`
			Summary map[string]any `json:"summary"`
		}
		if json.Unmarshal(row.Data, &data) != nil {
			continue
		}
		switch row.Kind {
		case "state":
			if row.Device == "" {
				continue
			}
			if r, ok := clockReport(data.State, autoDSTOf(rt, row.Device), greeting); ok {
				rt.devClocks.Report(row.Device, row.Time, r)
			}
		case "battery":
			if row.Device != "" && newBatteries(data.Summary) {
				rt.devClocks.Reset(row.Device, row.Time, devclock.Batteries)
			}
		case "clock_set":
			rt.devClocks.ResetAll(row.Time, devclock.ClockSet)
		}
	}
	levels, err := eventRows(ctx, rt.store, store.EventQuery{CubeID: id, Kind: "clock", Source: "device"})
	if err != nil {
		s.log.Warn("devices' clock levels not read from the log", "cube", rt.cubeSerial(), "error", err)
		return
	}
	l := &rt.devClockLog
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.logged == nil {
		l.logged = map[string]string{}
	}
	for _, row := range levels { // the newest first
		if _, ok := l.logged[row.Device]; ok || row.Device == "" {
			continue
		}
		var data struct {
			Summary map[string]any `json:"summary"`
		}
		if json.Unmarshal(row.Data, &data) == nil {
			if level, ok := data.Summary["level"].(string); ok {
				l.logged[row.Device] = level
			}
		}
	}
}
