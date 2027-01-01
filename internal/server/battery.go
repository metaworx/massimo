// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/battery"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// The devices' battery levels (AP LegacyLogs v1.0, Block 11, D137-C):
// each runtime keeps a battery.Tracker, fed with every reported state
// of a device by the pump, evaluated every minute by batteryTicks,
// paused by the pump while the Cube is lost (AP BatteryReplay v1.0,
// Block 3), and rebuilt at the start from the log's rows of the last
// batteryHistory. A change of a level is an event of the kind
// battery, in the log, on the stream and for the notification rules. New
// batteries marked through the API (battery_api.go, AP RefreshBatteries
// v1.0, Block 3) make a weak or low device ok at once; their event says
// so (causeReplaced), and the rebuild replays it.

// batteryHistory is how far back the log is read at the start: a weak
// level lasts until the next decalcification, a week at most.
const batteryHistory = 8 * 24 * time.Hour

// batteryTick is how often the levels' rules of time are evaluated.
const batteryTick = time.Minute

// decalcOf is a radiator thermostat's decalcification, from its C line;
// nil for a device without one.
func (rt *runtime) decalcOf(dev string) *battery.Decalc {
	rf, err := cube.ParseRFAddress(dev)
	if err != nil {
		return nil
	}
	c := rt.client.Snapshot().Config(rf)
	if c == nil || c.Thermostat == nil || c.Type == cube.DeviceWallThermostat {
		return nil
	}
	// The Cube counts the days from Saturday, the time package from
	// Sunday.
	return &battery.Decalc{Day: time.Weekday((int(c.Thermostat.DecalcDay) + 6) % 7), Hour: c.Thermostat.DecalcHour}
}

// batteryReport is what the tracker reads of a device's view: its flag,
// and a radiator thermostat's valve.
func batteryReport(d view.Device) (battery.Report, bool) {
	if !d.Reported || d.State == nil || d.Virtual {
		return battery.Report{}, false
	}
	r := battery.Report{Flag: d.State.BatteryLow}
	if d.Type.IsRadiatorThermostat() {
		r.Valve = d.State.ValvePct
	}
	return r, true
}

// setBattery gives a device's view its battery level.
func (rt *runtime) setBattery(d *view.Device) {
	if d.State == nil || d.Virtual || d.Type == cube.DeviceCube {
		return
	}
	d.Battery = string(rt.battery.Level(d.RFAddress))
}

// withBattery gives each device of a list its battery level.
func (rt *runtime) withBattery(devs []view.Device) []view.Device {
	for i := range devs {
		rt.setBattery(&devs[i])
	}
	return devs
}

// batteryEvent is the event of a change of a level: low at warn, the
// others at info, its summary the level and the one before, its state
// the device's view where the device has a state; false for a device
// that is no radio address.
func (s *Server) batteryEvent(rt *runtime, c battery.Change) (event, bool) {
	rf, err := cube.ParseRFAddress(c.Device)
	if err != nil {
		return event{}, false
	}
	snap := rt.client.Snapshot()
	level := "info"
	if c.To == battery.Low {
		level = "warn"
	}
	ev := event{Kind: "battery", Source: "device", Device: c.Device, Serial: snap.Serial(rf), Level: level, Time: c.At,
		Summary: map[string]any{"level": string(c.To), "from": string(c.From)}}
	if _, ok := snap.State(rf); ok {
		dv := view.DeviceOf(snap, rf, s.staleness())
		rt.setBattery(&dv)
		rt.setUID(&dv)
		s.setClock(rt, &dv)
		ev.State = dv
	}
	return ev, true
}

// emitBattery makes an event of each change of a level: in the log, on
// the stream and for the notification rules.
func (s *Server) emitBattery(rt *runtime, changes []battery.Change) {
	for _, c := range changes {
		rt.clockBatteries(c, false) // a low level ok again, before the event shows the clock (device_clock.go)
		if ev, ok := s.batteryEvent(rt, c); ok {
			rt.emit(ev)
			s.notifyEvent(rt, ev)
		}
	}
}

// batteryTicks evaluates the levels' rules of time every batteryTick.
func (s *Server) batteryTicks(ctx context.Context, rt *runtime) {
	t := time.NewTicker(batteryTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			s.emitBattery(rt, rt.battery.Tick(now))
		}
	}
}

// batteryRows are the kinds of the log's rows the rebuild reads, with
// their source: the devices' states and levels, and the Cube's
// greetings (hello, the first line of each), connections and losses.
var batteryRows = []struct{ kind, source string }{
	{"state", "device"}, {"battery", "device"},
	{"hello", "cube"}, {"connected", "cube"}, {"disconnected", "cube"},
}

// batteryRow is a row of the log the rebuild replays, its data read.
type batteryRow struct {
	store.Event
	State   view.Device
	Summary map[string]any
}

// cause is a connected row's cause; a row without one is a start's, as
// connectedSummary writes it.
func (r batteryRow) cause() string {
	if c, _ := r.Summary["cause"].(string); c != "" {
		return c
	}
	return cubelan.CauseStart
}

// rebuildBattery replays the log's state rows of the Cube's devices of
// the last batteryHistory into the tracker, and its battery rows, in the
// order of their times, the oldest first, so that a level outlives a
// restart: a battery row of new batteries marked (causeReplaced) is
// replayed as the mark, any other restores the level it recorded, as the
// live tracker decided it (AP BatteryReplay v1.0, Block 2).
//
// The time the server did not see the Cube does not count (Block 3): a
// disconnected row pauses the tracker; a start pauses it at the row
// replayed before the start's greeting (startGreetings), where it is not
// paused, as the server was down from then; the greeting's first state,
// or else the connected row, resumes it, a loss whose down_for_s is
// GapMin or less counting as seen; a reconnect resumes it where paused.
// The rebuild ends paused at its last row, so that the first connection
// after this start resumes it.
//
// Its changes make no events, as they are not news. A Cube without a
// row in the store has no log to replay.
func (s *Server) rebuildBattery(ctx context.Context, rt *runtime) {
	id := rt.storeID.Load()
	if rt.store == nil || id == 0 {
		return
	}
	since := time.Now().Add(-batteryHistory)
	var rows []store.Event
	for _, k := range batteryRows {
		page, err := eventRows(ctx, rt.store, store.EventQuery{CubeID: id, Kind: k.kind, Source: k.source, Since: since})
		if err != nil {
			s.log.Warn("battery levels not rebuilt from the log", "cube", rt.cubeSerial(), "error", err)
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
	replay := make([]batteryRow, 0, len(rows))
	for _, row := range rows {
		if row.Source == "device" && row.Device == "" {
			continue
		}
		var data struct {
			State   view.Device    `json:"state"`
			Summary map[string]any `json:"summary"`
		}
		if json.Unmarshal(row.Data, &data) != nil {
			continue
		}
		replay = append(replay, batteryRow{Event: row, State: data.State, Summary: data.Summary})
	}
	starts := startGreetings(replay)
	// prev is the row replayed last, pausedAt the time of the pause,
	// zero while the tracker is not paused.
	var prev, pausedAt time.Time
	pause := func(at time.Time) {
		if pausedAt.IsZero() {
			rt.battery.Pause(at)
			pausedAt = at
		}
	}
	for i, row := range replay {
		if starts[i] && !prev.IsZero() {
			pause(prev) // the server was down from its last row
		}
		switch row.Kind {
		case "state":
			if r, ok := batteryReport(row.State); ok {
				rt.battery.Report(row.Device, row.Time, r) // resumes where paused
				pausedAt = time.Time{}
			}
		case "battery":
			if row.Summary["cause"] == causeReplaced {
				rt.battery.Replaced(row.Device, row.Time)
			} else if level, ok := row.Summary["level"].(string); ok {
				rt.battery.Restore(row.Device, battery.Level(level))
			}
		case "disconnected":
			pause(row.Time)
		case "connected":
			at := row.Time
			down, ok := row.Summary["down_for_s"].(float64)
			if ok && row.cause() == cubelan.CauseLoss && down <= battery.GapMin.Seconds() && !pausedAt.IsZero() {
				at = pausedAt // a short loss counts as seen, whatever the rows' times
			}
			rt.battery.Resume(at)
			pausedAt = time.Time{}
		}
		prev = row.Time
	}
	if !prev.IsZero() {
		pause(prev)
	}
}

// startGreetings marks, of the rows the rebuild replays, where each start
// of the server begins. A start's greeting comes before its connected
// row: its hello row, then the states of its devices, all within
// seconds. So a start begins at the first hello row within GapMin before
// its connected row, or where the log has none at the first row of that
// minute, or else at the connected row itself; a row up to the connected
// row of the greeting before is never the start's.
func startGreetings(rows []batteryRow) map[int]bool {
	starts := map[int]bool{}
	after := 0 // the first row after the connected row before
	for j, row := range rows {
		if row.Kind != "connected" {
			continue
		}
		if row.cause() == cubelan.CauseStart {
			from := row.Time.Add(-battery.GapMin)
			first, hello := j, -1
			for k := j - 1; k >= after && !rows[k].Time.Before(from); k-- {
				first = k
				if rows[k].Kind == "hello" {
					hello = k
				}
			}
			if hello >= 0 {
				first = hello
			}
			starts[first] = true
		}
		after = j + 1
	}
	return starts
}

// eventRows reads every row of the log that q asks for, page by page,
// the newest first.
func eventRows(ctx context.Context, st *store.Store, q store.EventQuery) ([]store.Event, error) {
	q.Limit = store.MaxEventsPage
	var rows []store.Event
	for {
		page, err := st.Events(ctx, q)
		if err != nil {
			return nil, err
		}
		rows = append(rows, page...)
		if len(page) < store.MaxEventsPage {
			return rows, nil
		}
		q.BeforeID = page[len(page)-1].ID
	}
}
