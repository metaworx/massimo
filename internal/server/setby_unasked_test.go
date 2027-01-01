// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What nobody sent (AP SetpointHistory v1.2, Block 4): a boost's end, a
// window, the week programme, a change at the device and one the server
// did not watch (setby.go). As in setby_test.go the fake's devices are
// deaf, so that each test gives their states itself.

import (
	"context"
	"encoding/base64"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/devclock"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
)

const (
	nobodyRT       cube.RFAddress = 0x0a0204
	nobodyContact  cube.RFAddress = 0x0a0207
	nobodyContact2 cube.RFAddress = 0x0a0208
)

// isUnsent fails unless ev is by, which nobody sent: no user, no address
// and no command.
func isUnsent(t *testing.T, ev event, by string) {
	t.Helper()
	isBy(t, ev, by, "")
	if ev.Command != 0 || ev.Summary["remote"] != nil || ev.Summary["via"] != nil || ev.RealUser != nil || ev.EffectiveUser != nil {
		t.Errorf("%s %+v: %q names somebody: %+v", ev.Device, ev.Changes, by, ev)
	}
}

// newestState is the newest state line of rf, at any level.
func newestState(t *testing.T, r *rig, rf cube.RFAddress) event {
	t.Helper()
	var page []event
	getJSON(t, r.ts, "", confirmBase+"/log?kind=state&level=debug&limit=1000", &page)
	for _, e := range slices.Backward(page) {
		if e.Device == rf.String() {
			return e
		}
	}
	t.Fatalf("no state line of %s", rf)
	return event{}
}

// deviceShows waits until the server has taken in a state of rf that holds.
func deviceShows(t *testing.T, r *rig, rf cube.RFAddress, what string, holds func(cube.DeviceState) bool) {
	t.Helper()
	testkit.Eventually(t, rf.String()+" "+what, func() bool {
		st, ok := r.rt.client.Snapshot().State(rf)
		return ok && holds(st)
	})
	r.rt.pumpSync(t)
}

// A switch point still ahead is not used up: a hand's turn to its
// temperature just before leaves the switch the programme's.
func TestSetByAHandBeforeASwitch(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...), cubeAt(19, 27))
	autoAt(t, r, nobodyRT, 17)
	stateOf(t, r, "", nobodyRT, "", 21)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 18), setByDevice)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByProgram)
}

// lose cuts r's connection for the time given by the server's clock, runs
// during while nothing is watched, and connects again.
func lose(t *testing.T, r *rig, clock *testkit.Clock, long time.Duration, during func()) {
	t.Helper()
	r.fc.SetSilent(true)
	r.fc.Drop()
	testkit.Eventually(t, "disconnected", func() bool { return !r.rt.client.Connected() }, awayWait)
	r.rt.pumpSync(t)
	during()
	clock.Add(long)
	n := r.fc.Connections()
	r.fc.SetSilent(false)
	r.fc.Drop()
	testkit.Eventually(t, "connected again", func() bool { return r.fc.Connections() > n && r.rt.client.Connected() }, awayWait)
	r.rt.pumpSync(t)
	deafen(r, sbDevices...)
}

// A contact that opened or closed while the server watched still counts
// after a short loss of the connection.
func TestSetByAWindowOverAShortLoss(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Now())
	r := byRig(t, sbDevices, contactsIn(t), editOptions(func(o *Options) { o.clock = kitClock{clock} }))
	temp := windowTemp(t, r)
	stateOf(t, r, "", nobodyRT, "manual", 21)
	window(t, r, nobodyContact, true)
	lose(t, r, clock, time.Second, func() {})
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", temp), setByWindow)
	window(t, r, nobodyContact, false)
	lose(t, r, clock, time.Second, func() {})
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByWindow)
}

// A change that nothing else explains is the device's: the setpoint's row
// and the mode's after it. It names no command, though one was sent to
// the device last.
func TestSetByTheDevice(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	stateOf(t, r, "", nobodyRT, "manual", 17)
	putAs(t, r, "", "/devices/0a0204/setpoint", `{"mode":"manual","temp":22}`)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 18), setByDevice)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "auto", 0), setByDevice)
}

// A boost that runs out is the end's, one asked by a user or pressed at
// the device; one left by turning the wheel to another setpoint is the
// device's.
func TestSetByABoostsEnd(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	stateOf(t, r, "", nobodyRT, "manual", 21)
	putAs(t, r, "", "/devices/0a0204/setpoint", `{"mode":"boost"}`)
	isBy(t, stateOf(t, r, "", nobodyRT, "boost", 0), setByUser, "")
	isUnsent(t, stateOf(t, r, "", nobodyRT, "manual", 0), setByEnd)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "boost", 0), setByDevice)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "manual", 0), setByEnd)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "boost", 0), setByDevice)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "manual", 24), setByDevice)
}

// A boost returns to the mode it began in: auto during one that began in
// manual is a hand's, with another setpoint and with the same; one that
// ends by itself is the end's in either mode.
func TestSetByAutoDuringABoost(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...), cubeAt(19, 31))
	for rf, from := range map[cube.RFAddress]float64{0x0a0204: 17, 0x0a0205: 21} {
		stateOf(t, r, "", rf, "manual", from)
		stateOf(t, r, "", rf, "boost", 0)
		isUnsent(t, stateOf(t, r, "", rf, "auto", 21), setByDevice)
	}
	stateOf(t, r, "", 0x0a0206, "manual", 17)
	stateOf(t, r, "", 0x0a0206, "boost", 0)
	isUnsent(t, stateOf(t, r, "", 0x0a0206, "manual", 0), setByEnd)
	autoAt(t, r, 0x0a0206, 17)
	stateOf(t, r, "", 0x0a0206, "boost", 0)
	isUnsent(t, stateOf(t, r, "", 0x0a0206, "auto", 0), setByEnd)
}

// contactsIn puts the fixture's window contact into room 2, beside 0a0204
// to 0a0206, and gives it a second one, both by their C lines and by the
// metadata.
func contactsIn(t *testing.T) startOpt {
	return changeGreeting(func(g []cube.Message) []cube.Message {
		out := slices.Clone(g)
		var second cube.Message
		var serial string
		for i, m := range out {
			rf, data, ok := strings.Cut(m.Data, ",")
			if m.Type != 'C' || !ok || rf != nobodyContact.String() {
				continue
			}
			raw, err := base64.StdEncoding.DecodeString(data)
			if err != nil {
				t.Fatal(err)
			}
			raw[5] = 2
			out[i] = cube.Message{Type: 'C', Data: rf + "," + base64.StdEncoding.EncodeToString(raw)}
			other := slices.Clone(raw)
			other[3], other[17] = 0x08, '8'
			serial = string(other[8:18])
			second = cube.Message{Type: 'C', Data: nobodyContact2.String() + "," + base64.StdEncoding.EncodeToString(other)}
		}
		last := len(out) - 1
		list, err := base64.StdEncoding.DecodeString(out[last].Data)
		if err != nil || second.Type == 0 {
			t.Fatalf("no contact %s in the greeting: %v", nobodyContact, err)
		}
		for i := 0; i < len(list); i += 1 + int(list[i]) {
			if rf := nobodyContact; list[i+3] == byte(rf) && list[i+2] == byte(rf>>8) {
				e := slices.Clone(list[i : i+1+int(list[i])])
				rf2 := nobodyContact2
				e[3] = byte(rf2)
				list = append(list, e...)
				break
			}
		}
		out[last] = cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(list)}
		listIn(t, out, nobodyContact, cube.DeviceShutterContact, "", 2)
		listIn(t, out, nobodyContact2, cube.DeviceShutterContact, serial, 2)
		return slices.Insert(out, last, second)
	})
}

// window opens or closes a contact and waits until the server knows.
func window(t *testing.T, r *rig, rf cube.RFAddress, open bool) {
	t.Helper()
	if err := r.fc.SetState(rf, fakecube.State{WindowOpen: &open}); err != nil {
		t.Fatal(err)
	}
	deviceShows(t, r, rf, "window", func(st cube.DeviceState) bool { return st.WindowOpen != nil && *st.WindowOpen == open })
}

// windowTemp is the window-open temperature of 0a0204.
func windowTemp(t *testing.T, r *rig) float64 {
	t.Helper()
	c := r.rt.client.Snapshot().Config(nobodyRT)
	if c == nil || c.Thermostat == nil {
		t.Fatal("no C line of 0a0204")
	}
	return c.Thermostat.WindowOpenTemp
}

// A contact of the room that just opened explains the window-open
// temperature, one that closed the setpoint from before; a change by hand
// while it is open is the device's, and so is one while another contact
// stays open. A mode's row after it is another change.
func TestSetByAWindow(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, contactsIn(t))
	open := windowTemp(t, r)
	stateOf(t, r, "", nobodyRT, "manual", 21)
	// No contact changed: the temperature alone says nothing.
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", open), setByDevice)
	stateOf(t, r, "", nobodyRT, "", 21)
	window(t, r, nobodyContact, true)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", open), setByWindow)
	window(t, r, nobodyContact, false)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByWindow)
	window(t, r, nobodyContact, true)
	window(t, r, nobodyContact2, true)
	stateOf(t, r, "", nobodyRT, "", open)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 19), setByDevice)
	window(t, r, nobodyContact, false)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByDevice) // the other stays open
	stateOf(t, r, "", nobodyRT, "", 19)
	window(t, r, nobodyContact2, false)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByWindow)
	// A mode with the setpoint is no window's.
	window(t, r, nobodyContact, true)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "auto", open), setByDevice)
	// A mode's row after the window's setpoint.
	stateOf(t, r, "", nobodyRT, "", 20)
	window(t, r, nobodyContact2, true)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", open), setByWindow)
	// A window does not change the mode.
	isUnsent(t, stateOf(t, r, "", nobodyRT, "manual", 0), setByDevice)
}

// In auto a window that closes leaves the programme's temperature now.
func TestSetByAWindowInAuto(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, contactsIn(t), radiatorDay(t, evening...)) // 21 °C at the fake Cube's 19:51
	window(t, r, nobodyContact, true)
	stateOf(t, r, "", nobodyRT, "auto", windowTemp(t, r))
	r.rt.asked.forget(nobodyRT)
	window(t, r, nobodyContact, false)
	// From a temperature that was not there before the window: the server
	// saw no opening's row of it.
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByWindow)
}

// A contact's change counts for contactWithin, and its first sighting
// not at all.
func TestSetByAContactsTime(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct {
		age    time.Duration
		change bool
		want   bool
	}{
		"just changed": {contactWithin, true, true},
		"too long ago": {contactWithin + time.Second, true, false},
		"first seen":   {0, false, false},
	} {
		times := cubelan.StateTimes{Fields: map[string]time.Time{"window_open": now.Add(-c.age)}, Changes: map[string]bool{"window_open": c.change}}
		if got := contactRecent(times, time.Time{}, now); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// cubeAt is the fake Cube's clock at a time of a winter's day, in its
// zone, which is UTC in the fixture's configuration.
func cubeAt(hour, minute int) startOpt {
	return withFake(func(fc *fakecube.Server) { fc.SetClock(clockOf(hour, minute)) })
}

func clockOf(hour, minute int) func() time.Time {
	return func() time.Time { return time.Date(2026, 1, 5, hour, minute, 0, 0, time.UTC) }
}

// In auto a new setpoint at a switch point of the device's programme is
// the programme's, once; a mode's change after it is another one, and so
// is a manual setpoint of the same temperature.
func TestSetByTheProgramme(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...), cubeAt(19, 31))
	autoAt(t, r, nobodyRT, 17)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByProgram)
	// Once: a turn away and back by hand is the device's.
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 19), setByDevice)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByDevice)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "manual", 0), setByDevice)
	// Not in manual, nor where the mode changes with it: Auto pressed.
	for _, rf := range []cube.RFAddress{0x0a0205, 0x0a0206} {
		stateOf(t, r, "", rf, "manual", 17)
	}
	isUnsent(t, stateOf(t, r, "", 0x0a0205, "", 21), setByDevice)
	isUnsent(t, stateOf(t, r, "", 0x0a0206, "auto", 21), setByDevice)
}

// triedDay is the programme of the tries of 2026-12-29: 17 °C on both sides
// of midnight.
var triedDay = []cube.SwitchPoint{{Temp: 17, Until: 6 * 60}, {Temp: 21, Until: 22*60 + 10}, {Temp: 17, Until: 24 * 60}}

// In auto a temporary temperature ends at midnight, also where the
// programme holds one temperature on both sides of it: the change back to
// that one is the programme's, once. Not to another temperature, in manual,
// with the mode, nor during a boost.
func TestSetByMidnight(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, triedDay...), cubeAt(0, 1))
	autoAt(t, r, nobodyRT, 6)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 17), setByProgram)
	// Once: a turn away and back by hand is the device's.
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 19), setByDevice)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 17), setByDevice)

	autoAt(t, r, 0x0a0205, 6)
	isUnsent(t, stateOf(t, r, "", 0x0a0205, "", 16), setByDevice)
	stateOf(t, r, "", 0x0a0205, "boost", 0)
	isUnsent(t, stateOf(t, r, "", 0x0a0205, "", 17), setByDevice)

	stateOf(t, r, "", 0x0a0206, "manual", 6)
	isUnsent(t, stateOf(t, r, "", 0x0a0206, "", 17), setByDevice)
	stateOf(t, r, "", 0x0a0206, "", 6)
	isUnsent(t, stateOf(t, r, "", 0x0a0206, "auto", 17), setByDevice)
}

// The same change just before midnight is the programme's too, and at
// another time of day the device's.
func TestSetByMidnightsTime(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		hour, minute int
		by           string
	}{
		"just before": {23, 58, setByProgram},
		"in the day":  {12, 0, setByDevice},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := byRig(t, sbDevices, radiatorDay(t, triedDay...), cubeAt(c.hour, c.minute))
			autoAt(t, r, nobodyRT, 6)
			isUnsent(t, stateOf(t, r, "", nobodyRT, "", 17), c.by)
		})
	}
}

// A turn to the programme's temperature at midnight while a contact is open
// is no window's, which takes only the window-open temperature then, and
// reads as at any switch point.
func TestSetByMidnightWithAWindowOpen(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, contactsIn(t), radiatorDay(t, triedDay...), cubeAt(0, 1))
	window(t, r, nobodyContact, true)
	autoAt(t, r, nobodyRT, windowTemp(t, r))
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 17), setByProgram)
}

// Auto pressed just before a switch point asks the temperature of before
// it: the programme's new one that is then reported is the programme's.
func TestSetByAutoJustBeforeASwitch(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...), cubeAt(19, 29))
	autoAt(t, r, nobodyRT, 19)
	putAs(t, r, "", "/devices/0a0204/setpoint", `{"mode":"auto"}`)
	r.fc.SetClock(clockOf(19, 31))
	regreeted(t, r.fc, r.rt)
	deafen(r, sbDevices...)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByProgram)
}

// The switch point is looked for by the device's offset, only where the
// temperature changes, and at midnight where asked, and over the hour that
// summer time skips or runs twice.
func TestSetBySwitchNear(t *testing.T) {
	t.Parallel()
	var week, night, late, flat cube.WeekProgram
	for i := range week {
		week[i] = evening
		night[i] = []cube.SwitchPoint{{Temp: 17, Until: 2*60 + 30}, {Temp: 21, Until: 24 * 60}}
		late[i] = []cube.SwitchPoint{{Temp: 17, Until: 2*60 + 58}, {Temp: 21, Until: 24 * 60}}
		flat[i] = []cube.SwitchPoint{{Temp: 21, Until: 19*60 + 30}, {Temp: 21, Until: 24 * 60}}
	}
	at := func(hour, minute int) time.Time { return time.Date(2026, 3, 29, hour, minute, 0, 0, time.UTC) }
	near := func(w *cube.WeekProgram, before, now, after time.Time, ahead time.Duration) bool {
		_, ok := switchNear(w, before, now, after, ahead, 21, time.Time{}, true)
		return ok
	}
	plain := func(w *cube.WeekProgram, now time.Time, ahead time.Duration) bool {
		return near(w, now.Add(-switchWithin), now, now.Add(switchWithin), ahead)
	}
	_, again := switchNear(&week, at(19, 26), at(19, 31), at(19, 36), 0, 21, at(19, 30), true)
	midnight := at(24, 0)
	_, midnightAgain := switchNear(&flat, at(23, 56), at(24, 1), at(24, 6), 0, 21, midnight, true)
	_, unasked := switchNear(&flat, at(23, 55), midnight, at(24, 5), 0, 21, time.Time{}, false)
	for name, c := range map[string]struct {
		got, want bool
	}{
		"just after":                 {plain(&week, at(19, 35), 0), true},
		"just before":                {plain(&week, at(19, 25), 0), true},
		"too late":                   {plain(&week, at(19, 36), 0), false},
		"the same temperature":       {plain(&flat, at(19, 30), 0), false},
		"a clock ahead":              {plain(&week, at(19, 10), 20*time.Minute), true},
		"a clock ahead, by the Cube": {plain(&week, at(19, 30), 20*time.Minute), false},
		"summer time begins":         {near(&night, at(1, 55), at(3, 0), at(3, 5), 0), true},
		"summer time ends, later":    {near(&late, at(2, 55), at(2, 0), at(2, 5), 0), true},
		"summer time ends, far":      {near(&night, at(2, 55), at(2, 0), at(2, 5), 0), false},
		"no summer time":             {plain(&night, at(3, 0), 0), false},
		"the used one":               {again, false},
		"midnight, just after":       {plain(&flat, at(24, 5), 0), true},
		"midnight, just before":      {plain(&flat, at(23, 55), 0), true},
		"midnight, too late":         {plain(&flat, at(24, 6), 0), false},
		"midnight, a clock ahead":    {plain(&flat, at(23, 40), 20*time.Minute), true},
		"midnight, a clock behind":   {plain(&flat, at(24, 20), -20*time.Minute), true},
		"the used midnight":          {midnightAgain, false},
		"midnight not asked for":     {unasked, false},
	} {
		if c.got != c.want {
			t.Errorf("%s: %v", name, c.got)
		}
	}
}

// A restart adds no source and no change for a device that is as the log
// has it; one that differs was changed unseen, the setpoint's row and the
// mode's that completes it, and the next change is not.
func TestSetByAfterARestart(t *testing.T) {
	t.Parallel()
	first := byRig(t, sbDevices)
	stateOf(t, first, "", nobodyRT, "manual", 17)
	stateOf(t, first, "", 0x0a0205, "manual", 17)
	stateOf(t, first, "", 0x0a0206, "manual", 17)
	first.stop()
	setpoint := 23.0
	for _, rf := range []cube.RFAddress{nobodyRT, 0x0a0206, 0x0a0202} {
		if err := first.fc.SetState(rf, fakecube.State{Setpoint: &setpoint}); err != nil {
			t.Fatal(err)
		}
	}
	clock := testkit.NewClock(time.Now())
	r := startServer(t, confirming(time.Hour, 0), again(first), editOptions(func(o *Options) { o.clock = kitClock{clock} }))
	ev := newestState(t, r, nobodyRT)
	isUnsent(t, ev, setByUnseen)
	if len(ev.Changes) != 1 || ev.Changes["setpoint"].From != 17.0 || ev.Changes["setpoint"].To != 23.0 {
		t.Errorf("the changes after the restart: %+v", ev.Changes)
	}
	if ev := newestState(t, r, 0x0a0205); ev.SetBy != "" || len(ev.Changes) != 0 {
		t.Errorf("an unchanged device after the restart: %q %+v", ev.SetBy, ev.Changes)
	}
	isUnsent(t, stateOf(t, r, "", nobodyRT, "auto", 0), setByUnseen)
	// A boost is no completion, and a mode's row long after none either.
	isUnsent(t, stateOf(t, r, "", 0x0a0206, "boost", 0), setByDevice)
	clock.Add(unseenSecondRowWithin + time.Second)
	isUnsent(t, stateOf(t, r, "", 0x0a0202, "manual", 0), setByDevice)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 18), setByDevice)
	isUnsent(t, stateOf(t, r, "", 0x0a0205, "", 18), setByDevice)
}

// A Cube that restarted shows a WT in manual as auto first, and its mode
// up to 290 s later: neither row is a press at the device. One after the
// time for it is.
func TestSetByTheModeAfterACubesRestart(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Now())
	r := byRig(t, sbDevices, editOptions(func(o *Options) { o.clock = kitClock{clock} }))
	wts := []cube.RFAddress{0x0a0205, 0x0a0206, 0x0a0202}
	for _, rf := range wts {
		stateOf(t, r, "", rf, "manual", 17)
	}
	auto := "auto"
	lose(t, r, clock, 10*time.Second, func() {
		for _, rf := range wts {
			if err := r.fc.SetState(rf, fakecube.State{Mode: &auto}); err != nil {
				t.Fatal(err)
			}
		}
	})
	for _, rf := range wts {
		ev := newestState(t, r, rf)
		isUnsent(t, ev, setByUnseen)
		if len(ev.Changes) != 1 || ev.Changes["mode"].To != "auto" {
			t.Errorf("%s after the restart: %+v", rf, ev.Changes)
		}
	}
	// Lost again in between: still the first restart's.
	lose(t, r, clock, 10*time.Second, func() {})
	clock.Add(280 * time.Second)
	isUnsent(t, stateOf(t, r, "", wts[0], "manual", 0), setByUnseen)
	isUnsent(t, stateOf(t, r, "", wts[0], "auto", 0), setByDevice)
	// A linked device passed its setpoint on in between.
	isUnsent(t, stateOf(t, r, "", wts[1], "", 20), setByDevice)
	isUnsent(t, stateOf(t, r, "", wts[1], "manual", 0), setByUnseen)
	clock.Add(unseenSecondRowWithin)
	isUnsent(t, stateOf(t, r, "", wts[2], "manual", 0), setByDevice)
}

// What differs after a disconnect was not seen; a routine reconnect is no
// gap, and a request sent before the loss still says who asked.
func TestSetByAfterADisconnect(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, quiet())
	set := func(rf cube.RFAddress, temp float64) {
		t.Helper()
		if err := r.fc.SetState(rf, fakecube.State{Setpoint: &temp}); err != nil {
			t.Fatal(err)
		}
	}
	putAs(t, r, "", "/devices/0a0204/setpoint", `{"mode":"manual","temp":23}`)
	set(nobodyRT, 23)
	set(0x0a0201, 23)
	regreeted(t, r.fc, r.rt)
	isBy(t, newestState(t, r, nobodyRT), setByUser, "")
	isUnsent(t, newestState(t, r, 0x0a0201), setByUnseen)
	set(0x0a0201, 18)
	n := r.fc.Connections()
	r.rt.client.Reconnect(t.Context())
	testkit.Eventually(t, "the refresh's greeting", func() bool { return r.fc.Connections() > n && r.rt.client.Connected() }, awayWait)
	r.rt.pumpSync(t)
	isUnsent(t, newestState(t, r, 0x0a0201), setByDevice)
}

// comeBack makes the Cube hold a state for rf again.
func comeBack(t *testing.T, r *rig, rf cube.RFAddress) {
	t.Helper()
	on := true
	if err := r.fc.SetState(rf, fakecube.State{Reported: &on}); err != nil {
		t.Fatal(err)
	}
	deviceShows(t, r, rf, "back", func(st cube.DeviceState) bool { return st.Valid })
}

// A state that comes back as it was is no setpoint change, and no request
// claims it; one that comes back different was not seen.
func TestSetByAStateThatComesBack(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	stateOf(t, r, "", nobodyRT, "manual", 17)
	// Asked while the Cube holds no state: not claimed by the old one, and
	// still the request's when it is shown.
	r.kill(nobodyRT)
	putAs(t, r, "", "/devices/0a0204/setpoint", `{"mode":"manual","temp":22}`)
	comeBack(t, r, nobodyRT)
	ev := newestState(t, r, nobodyRT)
	if _, ok := ev.Changes["setpoint"]; ok || ev.Changes["mode"].To != nil || ev.SetBy != "" {
		t.Errorf("back as it was: %q %+v", ev.SetBy, ev.Changes)
	}
	isBy(t, stateOf(t, r, "", nobodyRT, "", 22), setByUser, "")
	// Asked for what it shows: spent when it comes back showing it.
	r.kill(nobodyRT)
	putAs(t, r, "", "/devices/0a0204/setpoint", `{"mode":"manual","temp":22}`)
	comeBack(t, r, nobodyRT)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 18), setByDevice)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 22), setByDevice)
	// Different when it is back.
	r.kill(nobodyRT)
	other, on := 24.0, true
	if err := r.fc.SetState(nobodyRT, fakecube.State{Setpoint: &other, Reported: &on}); err != nil {
		t.Fatal(err)
	}
	deviceShows(t, r, nobodyRT, "back at 24", func(st cube.DeviceState) bool { return st.Valid && st.Setpoint != nil && *st.Setpoint == 24 })
	ev = newestState(t, r, nobodyRT)
	isUnsent(t, ev, setByUnseen)
	if ev.Changes["setpoint"].From != 22.0 || ev.Changes["mode"].From != nil {
		t.Errorf("from the last known value: %+v", ev.Changes)
	}
}

// A removed device's last known state goes with it.
func TestSetByForgetsWhatItKnew(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	stateOf(t, r, "", 0x0a0206, "manual", 17)
	r.rt.pumpSync(t)
	if r.rt.known[0x0a0206] == nil {
		t.Fatal("nothing known")
	}
	if code, out := do(t, r.ts, "DELETE", confirmBase+"/devices/0a0206", ""); code != 200 {
		t.Fatalf("delete: %d %v", code, out)
	}
	testkit.Eventually(t, "the removed device's state gone", func() bool {
		r.rt.pumpSync(t)
		return r.rt.client.Snapshot().Config(0x0a0206) == nil
	})
	r.rt.pumpSync(t)
	if k := r.rt.known[0x0a0206]; k != nil {
		t.Errorf("still known: %+v", k)
	}
}

// hide hides rf from the server's views and its pump, or shows it again.
func hide(r *rig, rfs ...cube.RFAddress) {
	r.rt.cfgMu.Lock()
	defer r.rt.cfgMu.Unlock()
	r.rt.cfg.Hidden = rfs
}

// setHiddenState gives a hidden device a setpoint and waits until the pump has
// passed it over.
func setHiddenState(t *testing.T, r *rig, rf cube.RFAddress, temp float64) {
	t.Helper()
	if err := r.fc.SetState(rf, fakecube.State{Setpoint: &temp}); err != nil {
		t.Fatal(err)
	}
	deviceShows(t, r, rf, "hidden", func(st cube.DeviceState) bool { return st.Setpoint != nil && *st.Setpoint == temp })
}

// What changes while a device is hidden is not seen, and a reconnect does
// not make it seen.
func TestSetByAHiddenDevice(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	stateOf(t, r, "", nobodyRT, "manual", 17)
	hide(r, nobodyRT)
	setHiddenState(t, r, nobodyRT, 23)
	hide(r)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 18), setByUnseen)
	hide(r, nobodyRT)
	setHiddenState(t, r, nobodyRT, 23)
	regreeted(t, r.fc, r.rt)
	hide(r)
	ev := stateOf(t, r, "", nobodyRT, "", 24)
	isUnsent(t, ev, setByUnseen)
	if ev.Changes["setpoint"].From != 18.0 {
		t.Errorf("from the last known value: %+v", ev.Changes)
	}
}

// A boost in auto that runs over a switch point ends at the programme's
// new temperature, or moves there while it still shows as a boost; in
// manual the same temperature is no programme's, and after the end a turn
// to it is not the end's.
func TestSetByABoostOverASwitch(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...), cubeAt(19, 31))
	for _, rf := range sbDevices[:2] {
		autoAt(t, r, rf, 17)
		isUnsent(t, stateOf(t, r, "", rf, "boost", 0), setByDevice)
	}
	isUnsent(t, stateOf(t, r, "", 0x0a0204, "auto", 21), setByEnd)
	isUnsent(t, stateOf(t, r, "", 0x0a0205, "", 21), setByProgram)
	isUnsent(t, stateOf(t, r, "", 0x0a0205, "auto", 0), setByEnd)
	stateOf(t, r, "", 0x0a0206, "manual", 17)
	stateOf(t, r, "", 0x0a0206, "boost", 0)
	isUnsent(t, stateOf(t, r, "", 0x0a0206, "", 21), setByDevice)

	later := byRig(t, sbDevices, radiatorDay(t, evening...)) // 19:51, 21 °C
	autoAt(t, later, nobodyRT, 17)
	stateOf(t, later, "", nobodyRT, "boost", 0)
	isUnsent(t, stateOf(t, later, "", nobodyRT, "auto", 0), setByEnd)
	isUnsent(t, stateOf(t, later, "", nobodyRT, "", 21), setByDevice)
}

// A boost that begins while a mode sent is not shown yet began in that
// mode or in the one shown, as the device took the write or not: an end in
// either is the boost's, and a switch point during it is the programme's
// where either is auto (AP SetpointModes v1.4, Block 7).
func TestSetByABoostAfterAModeSent(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...), cubeAt(19, 31))
	// Deaf devices: the Cube takes each write, and no device does.
	for _, rf := range sbDevices[:2] {
		autoAt(t, r, rf, 17)
		putAs(t, r, "", "/devices/"+rf.String()+"/setpoint", `{"mode":"manual","temp":22}`)
	}
	stateOf(t, r, "", 0x0a0206, "manual", 17)
	putAs(t, r, "", "/devices/0a0206/setpoint", `{"mode":"auto"}`)
	// What is judged here is what nobody asked for: a write is recorded for
	// the room's other devices too.
	for _, rf := range sbDevices {
		r.rt.asked.forget(rf)
		isUnsent(t, stateOf(t, r, "", rf, "boost", 0), setByDevice)
		if d := confirmDevice(t, r.ts, rf.String()); d.ModeBeforeBoost == "" {
			t.Fatalf("%s: no mode before the boost", rf)
		}
	}
	// Never taken: back in auto, which it showed all along.
	isUnsent(t, stateOf(t, r, "", 0x0a0204, "auto", 0), setByEnd)
	// Never taken: the programme switches during the boost.
	isUnsent(t, stateOf(t, r, "", 0x0a0205, "", 21), setByProgram)
	isUnsent(t, stateOf(t, r, "", 0x0a0205, "auto", 0), setByEnd)
	// Taken, and not shown before the boost: in auto, as sent.
	isUnsent(t, stateOf(t, r, "", 0x0a0206, "", 21), setByProgram)
	isUnsent(t, stateOf(t, r, "", 0x0a0206, "auto", 0), setByEnd)
}

// A holiday that reaches its end is the end's.
func TestSetByAHolidaysEndingByItself(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices[1:], cubeAt(19, 31))
	stateOf(t, r, "", nobodyRT, "manual", 17)
	until := cube.Until{Year: 2026, Month: 1, Day: 5, Minutes: 20 * 60}
	m, err := cube.CmdSetTemperature(cube.Target{RFAddress: nobodyRT}, 15, cube.ModeVacation, until)
	if err != nil {
		t.Fatal(err)
	}
	// Past the queue: no request's.
	if _, err := r.rt.client.SendRadio(t.Context(), m); err != nil {
		t.Fatal(err)
	}
	deviceShows(t, r, nobodyRT, "on holiday", func(st cube.DeviceState) bool { return st.Mode == cube.ModeVacation })
	isUnsent(t, stateOf(t, r, "", nobodyRT, "auto", 21), setByEnd)
}

// A closing window whose opening's row the server did not see, or did not
// tell, is still the window's: back from the window-open temperature.
func TestSetByAWindowClosingWithoutAnOpening(t *testing.T) {
	t.Parallel()
	t.Run("after a restart", func(t *testing.T) {
		t.Parallel()
		first := byRig(t, sbDevices, contactsIn(t))
		temp := windowTemp(t, first)
		stateOf(t, first, "", nobodyRT, "manual", 21)
		window(t, first, nobodyContact, true)
		stateOf(t, first, "", nobodyRT, "", temp)
		first.stop()
		r := startServer(t, confirming(time.Hour, 0), again(first))
		window(t, r, nobodyContact, false)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByWindow)
	})
	t.Run("the RT before the contact", func(t *testing.T) {
		t.Parallel()
		r := byRig(t, sbDevices, contactsIn(t))
		stateOf(t, r, "", nobodyRT, "manual", 21)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", windowTemp(t, r)), setByDevice)
		window(t, r, nobodyContact, true)
		window(t, r, nobodyContact, false)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByWindow)
	})
	t.Run("opened again", func(t *testing.T) {
		t.Parallel()
		r := byRig(t, sbDevices, contactsIn(t))
		temp := windowTemp(t, r)
		stateOf(t, r, "", nobodyRT, "manual", 21)
		window(t, r, nobodyContact, true)
		stateOf(t, r, "", nobodyRT, "", temp)
		stateOf(t, r, "", nobodyRT, "", 23)
		window(t, r, nobodyContact, false)
		window(t, r, nobodyContact, true)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", temp), setByWindow)
		window(t, r, nobodyContact, false)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", 23), setByWindow)
		// The setpoint from before is the newest opening's, also where the
		// closing before it moved nothing.
		window(t, r, nobodyContact, true)
		stateOf(t, r, "", nobodyRT, "", temp)
		stateOf(t, r, "", nobodyRT, "", 25)
		window(t, r, nobodyContact, false)
		window(t, r, nobodyContact, true)
		stateOf(t, r, "", nobodyRT, "", temp)
		stateOf(t, r, "", nobodyRT, "", 19)
		window(t, r, nobodyContact, false)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", 25), setByWindow)
	})
}

// What says nothing of a window: a contact of another room, one open
// since the server first saw it, one that changed during a gap, and an
// open one without a valid state; in manual the programme's temperature;
// and the setpoint from before a window that is long closed.
func TestSetByNoWindow(t *testing.T) {
	t.Parallel()
	t.Run("another room", func(t *testing.T) {
		t.Parallel()
		r := byRig(t, sbDevices)
		stateOf(t, r, "", nobodyRT, "manual", 21)
		window(t, r, nobodyContact, true)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", windowTemp(t, r)), setByDevice)
	})
	// A move by the metadata alone: the C lines keep the old room, so the
	// contact's window is not known to be the RT's.
	for name, moved := range map[string]cube.RFAddress{
		"the RT moved away by the metadata":      nobodyRT,
		"the contact moved away by the metadata": nobodyContact,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := byRig(t, sbDevices, contactsIn(t))
			temp := windowTemp(t, r)
			stateOf(t, r, "", nobodyRT, "manual", 21)
			md := planCopy(r.rt.client.Snapshot())
			for i := range md.Devices {
				if md.Devices[i].RFAddress == moved {
					md.Devices[i].RoomID = 1
				}
			}
			if err := r.s.writeMetadata(t.Context(), r.rt, md); err != nil {
				t.Fatal(err)
			}
			r.rt.pumpSync(t)
			split := func() {
				t.Helper()
				c := r.rt.client.Snapshot().Config(moved)
				if room := r.rt.deviceRoom(moved.String()); room != 1 || c == nil || c.RoomID != 2 {
					t.Fatalf("%s: metadata room %d, C line %+v, want rooms 1 and 2", moved, room, c)
				}
			}
			split()
			window(t, r, nobodyContact, true)
			isUnsent(t, stateOf(t, r, "", nobodyRT, "", temp), setByDevice)
			split()
		})
	}
	t.Run("open at the first sight", func(t *testing.T) {
		t.Parallel()
		open := true
		r := byRig(t, sbDevices, contactsIn(t), withFake(func(fc *fakecube.Server) {
			if err := fc.SetState(nobodyContact, fakecube.State{WindowOpen: &open}); err != nil {
				t.Error(err)
			}
		}))
		stateOf(t, r, "", nobodyRT, "manual", 21)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", windowTemp(t, r)), setByDevice)
	})
	t.Run("changed during a long gap", func(t *testing.T) {
		t.Parallel()
		clock := testkit.NewClock(time.Now())
		r := byRig(t, sbDevices, contactsIn(t), editOptions(func(o *Options) { o.clock = kitClock{clock} }))
		stateOf(t, r, "", nobodyRT, "manual", 21)
		lose(t, r, clock, contactWithin+time.Second, func() {
			open := true
			if err := r.fc.SetState(nobodyContact, fakecube.State{WindowOpen: &open}); err != nil {
				t.Fatal(err)
			}
		})
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", windowTemp(t, r)), setByDevice)
	})
	t.Run("no valid state", func(t *testing.T) {
		t.Parallel()
		r := byRig(t, sbDevices, contactsIn(t))
		stateOf(t, r, "", nobodyRT, "manual", 21)
		window(t, r, nobodyContact2, true)
		r.kill(nobodyContact2)
		window(t, r, nobodyContact, true)
		stateOf(t, r, "", nobodyRT, "", windowTemp(t, r))
		window(t, r, nobodyContact, false)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByWindow)
	})
	t.Run("the programme's temperature in manual", func(t *testing.T) {
		t.Parallel()
		r := byRig(t, sbDevices, contactsIn(t), radiatorDay(t, evening...))
		stateOf(t, r, "", nobodyRT, "manual", 19)
		window(t, r, nobodyContact, true)
		window(t, r, nobodyContact, false)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByDevice)
	})
	t.Run("long closed", func(t *testing.T) {
		t.Parallel()
		clock := testkit.NewClock(time.Now())
		r := byRig(t, sbDevices, contactsIn(t), editOptions(func(o *Options) { o.clock = kitClock{clock} }))
		temp := windowTemp(t, r)
		stateOf(t, r, "", nobodyRT, "manual", 21)
		window(t, r, nobodyContact, true)
		stateOf(t, r, "", nobodyRT, "", temp)
		window(t, r, nobodyContact, false)
		// The long loss makes the closing an old one.
		lose(t, r, clock, contactWithin+time.Second, func() {})
		stateOf(t, r, "", nobodyRT, "", 19)
		window(t, r, nobodyContact, true)
		window(t, r, nobodyContact, false)
		isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByDevice)
	})
}

// A device's clock that is ahead switches earlier by the Cube's.
func TestSetByADevicesClock(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...), cubeAt(19, 10))
	autoAt(t, r, nobodyRT, 17)
	setpoint := func(v float64) *float64 { return &v }
	for day := 3; day <= 4; day++ {
		for minute, temp := range []float64{17, 21} {
			r.rt.devClocks.Report(nobodyRT.String(), time.Date(2026, 1, day, 19, 9+minute, 0, 0, time.UTC),
				devclock.Report{Initialized: true, Valid: true, Auto: true, Setpoint: setpoint(temp), AutoDST: true})
		}
	}
	if clock, ok := r.rt.devClocks.Clock(nobodyRT.String(), time.Now()); !ok || !clock.Known || clock.By != 20*time.Minute {
		t.Fatalf("the clock: %+v %v", clock, ok)
	}
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByProgram)
}

// A restart of the Cube that a user asked for reports no disconnect, and
// is a gap all the same.
func TestSetByAfterARebootAskedFor(t *testing.T) {
	t.Parallel()
	at, err := fakecube.StartDiscovery("127.0.0.1:0", "KEQ0000100", 0x0a0107)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { at.Close() })
	r := byRig(t, sbDevices, quiet(), discovering(Options{DiscoveryAddr: "127.0.0.1:0", DiscoveryTargets: []string{at.Addr()}}))
	// The fake is not restarted: its closing the connection would be a
	// disconnect, which the pump hears of anyway.
	temp := 23.0
	if err := r.fc.SetState(0x0a0201, fakecube.State{Setpoint: &temp}); err != nil {
		t.Fatal(err)
	}
	n := r.fc.Connections()
	if code, out := do(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100/reboot", `{}`); code != 202 {
		t.Fatalf("reboot: %d %v", code, out)
	}
	testkit.Eventually(t, "the greeting after the reboot", func() bool { return r.fc.Connections() > n && r.rt.client.Connected() }, awayWait)
	r.rt.pumpSync(t)
	isUnsent(t, newestState(t, r, 0x0a0201), setByUnseen)
}

// The last known states are read where the runtime has no row's id yet,
// never over what is known, and a failed read is tried again at a
// connection or knownRetry later, not at each event.
func TestSetByReadingWhatIsKnown(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Now())
	r := byRig(t, sbDevices, editOptions(func(o *Options) { o.clock = kitClock{clock} }))
	stateOf(t, r, "", nobodyRT, "manual", 17)
	r.rt.pumpSync(t)
	// A runtime of the test's own on the same client and store: what a
	// runtime knows is its pump's alone.
	var rt *runtime
	forget := func() {
		rt = &runtime{client: r.rt.client, store: r.rt.store}
		rt.storeID.Store(r.rt.storeID.Load())
	}
	setpoint := func() float64 {
		k := rt.known[nobodyRT]
		if k == nil || k.state.Setpoint == nil {
			return 0
		}
		return *k.state.Setpoint
	}
	forget()
	rt.storeID.Store(0)
	r.s.readKnown(t.Context(), rt)
	if !rt.knownRead || setpoint() != 17 {
		t.Fatalf("without the row's id: read %v, %v", rt.knownRead, setpoint())
	}
	other := 30.0
	rt.known[nobodyRT].state.Setpoint = &other
	rt.knownRead, rt.knownTried = false, time.Time{}
	r.s.readKnown(t.Context(), rt)
	if setpoint() != 30 {
		t.Errorf("over what is known: %v", setpoint())
	}
	forget()
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	r.s.readKnown(ended, rt)
	r.s.readKnown(t.Context(), rt)
	if rt.knownRead {
		t.Fatal("read again at once after a failure")
	}
	clock.Add(knownRetry)
	r.s.readKnown(t.Context(), rt)
	if !rt.knownRead || setpoint() != 17 {
		t.Errorf("a minute later: read %v, %v", rt.knownRead, setpoint())
	}
	// The pump's own, as after a failed read.
	forget = func() { r.rt.known, r.rt.knownRead = nil, false }
	forget()
	r.rt.knownTried = clock.Now()
	// The test's own call reconnects, so that the pump comes after the
	// write above.
	n := r.fc.Connections()
	if err := r.rt.client.Reconnect(t.Context()); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "connected again", func() bool { return r.fc.Connections() > n && r.rt.client.Connected() }, awayWait)
	r.rt.pumpSync(t)
	if !r.rt.knownRead {
		t.Error("not read at a connection")
	}
}

// Room 1 of the fixture: a WT and two RTs.
const (
	linkedWT  cube.RFAddress = 0x0a0201
	linkedRT  cube.RFAddress = 0x0a0202
	linkedRT2 cube.RFAddress = 0x0a0203
)

var linkedDevices = []cube.RFAddress{linkedWT, linkedRT, linkedRT2}

// flat is a day at one temperature.
func flat(temp float64) []cube.SwitchPoint { return []cube.SwitchPoint{{Temp: temp, Until: 24 * 60}} }

// ownProgrammes gives each device of days its week programme of every
// day, and puts the WT's C line behind the RTs', so that the WT is not
// first in the server's list of devices.
func ownProgrammes(t *testing.T, days map[cube.RFAddress][]cube.SwitchPoint) startOpt {
	t.Helper()
	return changeGreeting(func(g []cube.Message) []cube.Message {
		var out []cube.Message
		var wall cube.Message
		for _, m := range g {
			rf, data, ok := strings.Cut(m.Data, ",")
			if m.Type != 'C' || !ok {
				out = append(out, m)
				continue
			}
			for device, day := range days {
				if rf != device.String() {
					continue
				}
				var week cube.WeekProgram
				for i := range week {
					week[i] = day
				}
				enc, err := cube.EncodeWeekProgram(week)
				raw, err2 := base64.StdEncoding.DecodeString(data)
				if err != nil || err2 != nil {
					t.Fatal(err, err2)
				}
				at := 0x1d
				if cube.DeviceType(raw[4]) == cube.DeviceWallThermostat {
					at = 0x16
				}
				copy(raw[at:], enc)
				m.Data = rf + "," + base64.StdEncoding.EncodeToString(raw)
			}
			if rf == linkedWT.String() {
				wall = m
				continue
			}
			out = append(out, m)
		}
		if i := slices.IndexFunc(out, func(m cube.Message) bool { return m.Type == 'L' }); i >= 0 && wall.Type != 0 {
			return slices.Insert(out, i, wall)
		}
		return append(out, wall)
	})
}

// linkedRig is a server at 19:31 by the Cube's clock whose room 1 holds
// days, its three devices in auto at 17 °C, with a clock of the server's
// that the test moves.
func linkedRig(t *testing.T, days map[cube.RFAddress][]cube.SwitchPoint, opts ...startOpt) (*rig, *testkit.Clock) {
	t.Helper()
	clock := testkit.NewClock(time.Now())
	r := byRig(t, linkedDevices, append([]startOpt{ownProgrammes(t, days), cubeAt(19, 31),
		editOptions(func(o *Options) { o.clock = kitClock{clock} })}, opts...)...)
	// In one reading, which a quiet server takes too.
	reading(t, r, "auto", map[cube.RFAddress]float64{linkedWT: 17, linkedRT: 17, linkedRT2: 17})
	clock.Add(time.Second)
	return r, clock
}

// switching is a room in which the RT alone switches, from 17 to 21 °C
// at 19:30: the WT and the other RT hold 17.
func switching() map[cube.RFAddress][]cube.SwitchPoint {
	return map[cube.RFAddress][]cube.SwitchPoint{linkedWT: flat(17), linkedRT: evening, linkedRT2: flat(17)}
}

// isLinked fails unless ev is linked, which nobody sent, and names partner.
func isLinked(t *testing.T, ev event, partner cube.RFAddress) {
	t.Helper()
	isBy(t, ev, setByLinked, "")
	if ev.Command != 0 || ev.Summary["remote"] != nil || ev.Summary["via"] != nil || ev.RealUser != nil || ev.EffectiveUser != nil {
		t.Errorf("%s %+v names somebody: %+v", ev.Device, ev.Changes, ev)
	}
	if got := ev.Summary["partner"]; got != partner.String() {
		t.Errorf("%s %+v: partner %v, want %s", ev.Device, ev.Changes, got, partner)
	}
}

// isDevice fails unless ev is the device's own, with no partner.
func isDevice(t *testing.T, ev event) {
	t.Helper()
	isUnsent(t, ev, setByDevice)
	if ev.Summary["partner"] != nil {
		t.Errorf("%s %+v: a partner: %+v", ev.Device, ev.Changes, ev.Summary)
	}
}

// Where the devices of a room hold different week programmes, one that
// takes the setpoint another's switch set follows it, also through a
// third, until linkedWithin after that switch; a change of mode with it
// does not, nor does a device that was turned away by hand meanwhile.
func TestSetByFollowingALinkedDevice(t *testing.T) {
	t.Parallel()
	r, clock := linkedRig(t, switching())
	isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
	isLinked(t, stateOf(t, r, "", linkedRT2, "", 21), linkedRT)
	isDevice(t, stateOf(t, r, "", linkedRT, "", 25))
	// Through the other RT, which came to 21 by following.
	clock.Add(linkedWithin)
	isLinked(t, stateOf(t, r, "", linkedWT, "", 21), linkedRT2)
	isDevice(t, stateOf(t, r, "", linkedRT2, "", 23))
	isDevice(t, stateOf(t, r, "", linkedRT2, "", 21))
	// The mode changing with it is somebody's press.
	isDevice(t, stateOf(t, r, "", linkedRT, "manual", 21))
}

// The five minutes are the switch's, not renewed by each device that
// follows.
func TestSetByAChainEndsWithItsSwitch(t *testing.T) {
	t.Parallel()
	r, clock := linkedRig(t, switching())
	isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
	clock.Add(linkedWithin)
	isLinked(t, stateOf(t, r, "", linkedRT2, "", 21), linkedRT)
	clock.Add(time.Second)
	isDevice(t, stateOf(t, r, "", linkedWT, "", 21))
}

// The WT is named where more than one fits.
func TestSetByNamesTheWT(t *testing.T) {
	t.Parallel()
	r, _ := linkedRig(t, switching())
	isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
	isLinked(t, stateOf(t, r, "", linkedWT, "", 21), linkedRT)
	isLinked(t, stateOf(t, r, "", linkedRT2, "", 21), linkedWT)
}

// Where the devices of a room hold one week programme, they switch
// minutes apart, and a hand that turns them back or on and back meanwhile
// is never a linked device's work.
func TestSetByAHandTurnWithOneProgramme(t *testing.T) {
	t.Parallel()
	one := map[cube.RFAddress][]cube.SwitchPoint{linkedWT: evening, linkedRT: evening, linkedRT2: evening}
	t.Run("back before the others switched", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, one)
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedWT, "", 21), setByProgram)
		clock.Add(20 * time.Second)
		isDevice(t, stateOf(t, r, "", linkedWT, "", 17))
	})
	t.Run("back before the switch by the Cube's clock", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, one, cubeAt(19, 27))
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedWT, "", 21), setByProgram)
		clock.Add(20 * time.Second)
		isDevice(t, stateOf(t, r, "", linkedWT, "", 17))
	})
	t.Run("back to a hand's setpoint", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, one)
		for _, rf := range linkedDevices {
			isDevice(t, stateOf(t, r, "", rf, "", 23))
		}
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedWT, "", 21), setByProgram)
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		clock.Add(20 * time.Second)
		isDevice(t, stateOf(t, r, "", linkedWT, "", 23))
		isDevice(t, stateOf(t, r, "", linkedRT, "", 23))
	})
	t.Run("away and back, one late", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, one)
		for _, rf := range linkedDevices {
			isUnsent(t, stateOf(t, r, "", rf, "", 21), setByProgram)
		}
		for _, temp := range []float64{23, 21} {
			clock.Add(30 * time.Second)
			isDevice(t, stateOf(t, r, "", linkedWT, "", temp))
			isDevice(t, stateOf(t, r, "", linkedRT, "", temp))
		}
	})
	t.Run("away, one switches late, and back", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, one)
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedWT, "", 21), setByProgram)
		clock.Add(time.Minute)
		isDevice(t, stateOf(t, r, "", linkedWT, "", 23))
		clock.Add(30 * time.Second)
		isUnsent(t, stateOf(t, r, "", linkedRT2, "", 21), setByProgram)
		clock.Add(30 * time.Second)
		isDevice(t, stateOf(t, r, "", linkedWT, "", 21))
	})
	t.Run("away, and back as one switches late, in one reading", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, one, quiet())
		for _, temp := range []float64{21, 23} {
			clock.Add(time.Minute)
			reading(t, r, "", map[cube.RFAddress]float64{linkedWT: temp})
		}
		clock.Add(30 * time.Second)
		reading(t, r, "", map[cube.RFAddress]float64{linkedWT: 21, linkedRT: 21, linkedRT2: 21})
		isDevice(t, newestState(t, r, linkedWT))
	})
	t.Run("back at a device whose clock is far ahead", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, one, cubeAt(19, 11))
		// Two days on which the WT switched at 19:10 by the Cube's clock.
		for _, day := range []int{1, 2} {
			for minute, temp := range []float64{17, 21} {
				r.rt.devClocks.Report(linkedWT.String(), time.Date(2026, 1, day, 19, 9+minute, 0, 0, time.UTC),
					devclock.Report{Initialized: true, Valid: true, Auto: true, Setpoint: &temp, AutoDST: true})
			}
		}
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedWT, "", 21), setByProgram)
		clock.Add(20 * time.Second)
		isDevice(t, stateOf(t, r, "", linkedWT, "", 17))
	})
	t.Run("back as another switches, in one reading", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, one, quiet())
		clock.Add(time.Second)
		reading(t, r, "", map[cube.RFAddress]float64{linkedWT: 21})
		clock.Add(time.Second)
		reading(t, r, "", map[cube.RFAddress]float64{linkedWT: 17, linkedRT: 21, linkedRT2: 21})
		isDevice(t, newestState(t, r, linkedWT))
	})
}

// A device in manual takes no other's switch, and one in manual sets no
// other back.
func TestSetByNoLinkInManual(t *testing.T) {
	t.Parallel()
	r, clock := linkedRig(t, switching())
	for _, rf := range []cube.RFAddress{linkedWT, linkedRT2} {
		isDevice(t, stateOf(t, r, "", rf, "manual", 0))
	}
	clock.Add(time.Second)
	isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
	isDevice(t, stateOf(t, r, "", linkedRT2, "", 21))
	isDevice(t, stateOf(t, r, "", linkedRT, "", 17))
}

// A device that its own programme switched away, and that goes back
// within linkedWithin to what another held all the time, is set back,
// named by the WT; after that time, or to another setpoint, it is not.
func TestSetByBeingSetBack(t *testing.T) {
	t.Parallel()
	t.Run("set back", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, switching())
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		clock.Add(linkedWithin)
		isLinked(t, stateOf(t, r, "", linkedRT, "", 17), linkedWT)
		// Its own last change is not the programme's any more.
		isDevice(t, stateOf(t, r, "", linkedRT, "", 25))
		isDevice(t, stateOf(t, r, "", linkedRT, "", 17))
	})
	t.Run("too late", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, switching())
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		clock.Add(linkedWithin + time.Second)
		isDevice(t, stateOf(t, r, "", linkedRT, "", 17))
	})
	t.Run("not to what it left", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, switching())
		isDevice(t, stateOf(t, r, "", linkedWT, "", 18))
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		isDevice(t, stateOf(t, r, "", linkedRT, "", 18))
	})
	t.Run("not switched by its programme", func(t *testing.T) {
		t.Parallel()
		r, _ := linkedRig(t, switching())
		isDevice(t, stateOf(t, r, "", linkedRT, "", 25))
		isDevice(t, stateOf(t, r, "", linkedRT, "", 17))
	})
	t.Run("after the partner's gap", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, switching())
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		clock.Add(time.Second)
		for _, rf := range []cube.RFAddress{linkedWT, linkedRT2} {
			r.kill(rf)
			comeBack(t, r, rf)
		}
		isDevice(t, stateOf(t, r, "", linkedRT, "", 17))
	})
	t.Run("after a short loss", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, switching())
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		lose(t, r, clock, time.Second, func() {})
		deafen(r, linkedDevices...)
		isDevice(t, stateOf(t, r, "", linkedRT, "", 17))
	})
}

// A turn by hand shows at both devices, and each of the rows is the
// device's: to a new value, and back to what the programme switched away
// from, which the partner held only until this turn.
func TestSetByAHandTurnAtLinkedDevices(t *testing.T) {
	t.Parallel()
	days := switching()
	r, clock := linkedRig(t, days)
	isDevice(t, stateOf(t, r, "", linkedRT2, "", 18)) // holds nothing of what follows
	isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
	clock.Add(time.Second)
	isLinked(t, stateOf(t, r, "", linkedWT, "", 21), linkedRT)
	for _, temp := range []float64{25, 17} {
		clock.Add(time.Second)
		isDevice(t, stateOf(t, r, "", linkedWT, "", temp))
		isDevice(t, stateOf(t, r, "", linkedRT, "", temp))
	}
}

// A turn back to what a third device held all the time cannot be told
// from being set back by it; the row of the next device does not follow
// that one.
func TestSetByNothingFollowsASetBackDevice(t *testing.T) {
	t.Parallel()
	r, clock := linkedRig(t, switching())
	isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
	isLinked(t, stateOf(t, r, "", linkedWT, "", 21), linkedRT)
	clock.Add(time.Second)
	isLinked(t, stateOf(t, r, "", linkedRT, "", 17), linkedRT2)
	isDevice(t, stateOf(t, r, "", linkedWT, "", 17))
}

// Only a watched, shown RT or WT of the same room that is known to hold
// the setpoint counts, and only one that came to it lately and by a
// programme.
func TestSetByNoLinkedDevice(t *testing.T) {
	t.Parallel()
	for name, without := range map[string]func(*testing.T, *rig, *testkit.Clock){
		"too late": func(_ *testing.T, _ *rig, c *testkit.Clock) { c.Add(linkedWithin + time.Second) },
		"hidden":   func(_ *testing.T, r *rig, _ *testkit.Clock) { hide(r, linkedRT) },
		"not watched": func(t *testing.T, r *rig, _ *testkit.Clock) {
			r.kill(linkedRT)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, clock := linkedRig(t, switching())
			isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
			without(t, r, clock)
			isDevice(t, stateOf(t, r, "", linkedWT, "", 21))
		})
	}
	t.Run("another room", func(t *testing.T) {
		t.Parallel()
		days := switching()
		days[nobodyRT] = flat(17)
		r, clock := linkedRig(t, days)
		deafen(r, nobodyRT)
		autoAt(t, r, nobodyRT, 17)
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		isDevice(t, stateOf(t, r, "", nobodyRT, "", 21))
	})
	t.Run("moved here since", func(t *testing.T) {
		t.Parallel()
		days := switching()
		days[nobodyRT] = flat(17)
		r, clock := linkedRig(t, days)
		deafen(r, nobodyRT)
		autoAt(t, r, nobodyRT, 17)
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		r.fc.SetDeaf(linkedRT, false) // it takes the move
		putAs(t, r, "", "/devices/0a0202", `{"room_id":2,"copy":false}`)
		// The new room comes with the C lines of a greeting.
		if err := r.rt.client.Reconnect(t.Context()); err != nil {
			t.Fatal(err)
		}
		testkit.Eventually(t, "the RT in room 2", func() bool {
			c := r.rt.client.Snapshot().Config(linkedRT)
			return r.rt.client.Connected() && c != nil && c.RoomID == 2
		}, awayWait)
		r.rt.pumpSync(t)
		// The links of the move asked for a state, which is not this turn.
		r.rt.asked.forget(nobodyRT)
		isDevice(t, stateOf(t, r, "", nobodyRT, "", 21))
	})
	// A move by the metadata alone: the fake's C lines keep the old room,
	// since no link command goes to a device, so that reading them again
	// cannot change it.
	for name, moved := range map[string]cube.RFAddress{
		"partner moved away by the metadata": linkedRT,
		"moved away by the metadata":         linkedWT,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, clock := linkedRig(t, switching())
			isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
			md := planCopy(r.rt.client.Snapshot())
			for i := range md.Devices {
				if md.Devices[i].RFAddress == moved {
					md.Devices[i].RoomID = 2
				}
			}
			if err := r.s.writeMetadata(t.Context(), r.rt, md); err != nil {
				t.Fatal(err)
			}
			r.rt.pumpSync(t)
			split := func() {
				t.Helper()
				c := r.rt.client.Snapshot().Config(moved)
				if room := r.rt.deviceRoom(moved.String()); room != 2 || c == nil || c.RoomID != 1 {
					t.Fatalf("%s: metadata room %d, C line %+v, want rooms 2 and 1", moved, room, c)
				}
			}
			split()
			clock.Add(time.Second)
			isDevice(t, stateOf(t, r, "", linkedWT, "", 21))
			split()
		})
	}
	t.Run("asked for at the partner", func(t *testing.T) {
		t.Parallel()
		r, _ := linkedRig(t, switching())
		// The partner's own programme first: the request's change after it
		// is the one that counts.
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		putAs(t, r, "", "/devices/0a0202/setpoint", `{"mode":"auto","temp":23}`)
		isBy(t, stateOf(t, r, "", linkedRT, "", 23), setByUser, "")
		r.rt.asked.forget(linkedWT)
		isDevice(t, stateOf(t, r, "", linkedWT, "", 23))
	})
	t.Run("after a gap", func(t *testing.T) {
		t.Parallel()
		r, clock := linkedRig(t, switching())
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 21), setByProgram)
		lose(t, r, clock, time.Second, func() {
			temp := 21.0
			if err := r.fc.SetState(linkedWT, fakecube.State{Setpoint: &temp}); err != nil {
				t.Fatal(err)
			}
		})
		isUnsent(t, newestState(t, r, linkedWT), setByUnseen)
	})
}

// reading gives the devices the setpoints, the mode where one is given,
// in one L line, and waits until the server has taken it in. The rig is
// quiet, so that no poll reads between two of them.
func reading(t *testing.T, r *rig, mode string, setpoints map[cube.RFAddress]float64) {
	t.Helper()
	for rf, temp := range setpoints {
		st := fakecube.State{Setpoint: &temp}
		if mode != "" {
			st.Mode = &mode
		}
		if err := r.fc.SetState(rf, st); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.rt.client.Send(t.Context(), cube.CmdList); err != nil {
		t.Fatal(err)
	}
	for rf, temp := range setpoints {
		deviceShows(t, r, rf, "the reading", func(st cube.DeviceState) bool { return st.Setpoint != nil && *st.Setpoint == temp })
	}
}

// Midnight counts for the linked rule as every switch point does: a partner
// whose temporary temperature it ends explains the follower's change in the
// same reading, and a hand's turn back to what it brought is no follow.
func TestSetByAPartnerAtMidnight(t *testing.T) {
	t.Parallel()
	// Not the 17 °C of linkedRig's first reading, which would use the
	// midnight up.
	t.Run("in one reading", func(t *testing.T) {
		t.Parallel()
		// The WT follows, its row the first of the reading.
		days := map[cube.RFAddress][]cube.SwitchPoint{linkedWT: flat(19), linkedRT: flat(18), linkedRT2: flat(19)}
		r, clock := linkedRig(t, days, cubeAt(0, 1), quiet())
		reading(t, r, "", map[cube.RFAddress]float64{linkedWT: 6, linkedRT: 6})
		clock.Add(time.Second)
		reading(t, r, "", map[cube.RFAddress]float64{linkedWT: 18, linkedRT: 18})
		isUnsent(t, newestState(t, r, linkedRT), setByProgram)
		isLinked(t, newestState(t, r, linkedWT), linkedRT)
	})
	t.Run("away, one switches late, and back", func(t *testing.T) {
		t.Parallel()
		days := map[cube.RFAddress][]cube.SwitchPoint{linkedWT: flat(18), linkedRT: flat(18), linkedRT2: flat(18)}
		r, clock := linkedRig(t, days, cubeAt(0, 1))
		for _, rf := range []cube.RFAddress{linkedWT, linkedRT} {
			stateOf(t, r, "", rf, "", 6)
		}
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedWT, "", 18), setByProgram)
		clock.Add(time.Minute)
		isDevice(t, stateOf(t, r, "", linkedWT, "", 23))
		clock.Add(30 * time.Second)
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 18), setByProgram)
		clock.Add(30 * time.Second)
		isDevice(t, stateOf(t, r, "", linkedWT, "", 18))
	})
	// The follower's own programme holds the new temperature at the midnight
	// ahead, so the change that would be linked is its programme's.
	t.Run("a switch just before, the follower's own midnight", func(t *testing.T) {
		t.Parallel()
		days := map[cube.RFAddress][]cube.SwitchPoint{
			linkedWT: {{Temp: 20, Until: 23*60 + 55}, {Temp: 18, Until: 24 * 60}},
			linkedRT: flat(18), linkedRT2: flat(18),
		}
		r, clock := linkedRig(t, days, cubeAt(23, 57))
		for _, rf := range []cube.RFAddress{linkedWT, linkedRT} {
			stateOf(t, r, "", rf, "", 20)
		}
		clock.Add(time.Second)
		isUnsent(t, stateOf(t, r, "", linkedWT, "", 18), setByProgram)
		clock.Add(time.Second)
		ev := stateOf(t, r, "", linkedRT, "", 18)
		isUnsent(t, ev, setByProgram)
		if ev.Summary["partner"] != nil {
			t.Errorf("a partner: %+v", ev.Summary)
		}
	})
	// A device that midnight brought away from what another holds, and that
	// goes back, is set back.
	t.Run("set back", func(t *testing.T) {
		t.Parallel()
		days := map[cube.RFAddress][]cube.SwitchPoint{linkedWT: flat(19), linkedRT: flat(18), linkedRT2: flat(19)}
		r, clock := linkedRig(t, days, cubeAt(0, 1))
		for _, rf := range linkedDevices {
			stateOf(t, r, "", rf, "", 19)
		}
		// Past the time in which the RT could follow the WT's change.
		clock.Add(linkedWithin + time.Second)
		isUnsent(t, stateOf(t, r, "", linkedRT, "", 18), setByProgram)
		clock.Add(time.Minute)
		isLinked(t, stateOf(t, r, "", linkedRT, "", 19), linkedWT)
	})
}

// Where both rows come from one reading, the follower's may be handled
// first: the partner counts where its own programme explains what the
// snapshot shows of it, and not for a hand's turn at both.
func TestSetByAPartnerInTheSameReading(t *testing.T) {
	t.Parallel()
	rig := func(t *testing.T) *rig {
		t.Helper()
		r, _ := linkedRig(t, switching(), quiet())
		return r
	}
	both := func(temp float64) map[cube.RFAddress]float64 {
		return map[cube.RFAddress]float64{linkedWT: temp, linkedRT: temp}
	}
	t.Run("the programme's", func(t *testing.T) {
		t.Parallel()
		r := rig(t)
		reading(t, r, "", both(21))
		isLinked(t, newestState(t, r, linkedWT), linkedRT)
		isUnsent(t, newestState(t, r, linkedRT), setByProgram)
	})
	t.Run("a hand's", func(t *testing.T) {
		t.Parallel()
		r := rig(t)
		reading(t, r, "", both(25))
		isDevice(t, newestState(t, r, linkedWT))
		isDevice(t, newestState(t, r, linkedRT))
	})
	t.Run("a switch used already", func(t *testing.T) {
		t.Parallel()
		r := rig(t)
		reading(t, r, "", map[cube.RFAddress]float64{linkedRT: 21})
		reading(t, r, "", map[cube.RFAddress]float64{linkedRT: 19})
		reading(t, r, "", both(21))
		isDevice(t, newestState(t, r, linkedWT))
		isDevice(t, newestState(t, r, linkedRT))
	})
	t.Run("not in auto", func(t *testing.T) {
		t.Parallel()
		r := rig(t)
		reading(t, r, "manual", map[cube.RFAddress]float64{linkedRT: 17.5})
		reading(t, r, "", both(21))
		isDevice(t, newestState(t, r, linkedWT))
	})
	t.Run("a mode with it", func(t *testing.T) {
		t.Parallel()
		r := rig(t)
		reading(t, r, "manual", map[cube.RFAddress]float64{linkedRT: 17.5})
		// The RT comes back to auto with its programme's setpoint: the
		// WT's row, handled first, must not see that as a switch.
		auto, temp := "auto", 21.0
		for rf, mode := range map[cube.RFAddress]*string{linkedRT: &auto, linkedWT: nil} {
			if err := r.fc.SetState(rf, fakecube.State{Mode: mode, Setpoint: &temp}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := r.rt.client.Send(t.Context(), cube.CmdList); err != nil {
			t.Fatal(err)
		}
		deviceShows(t, r, linkedWT, "the reading", func(st cube.DeviceState) bool { return st.Setpoint != nil && *st.Setpoint == temp })
		isDevice(t, newestState(t, r, linkedWT))
	})
}

// setpoints=no_program leaves the linked changes out, with a store and
// from memory.
func TestSetByLinkedIsTheProgrammesInTheFilter(t *testing.T) {
	t.Parallel()
	for name, opts := range map[string][]startOpt{"store": {stored()}, "ring": nil} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, append(opts, rooms(), quiet())...)
			emitted(t, r, "0a0204", "device", 3*time.Second)
			emitted(t, r, "0a0205", setByLinked, 2*time.Second)
			emitted(t, r, "0a0206", "program", time.Second)
			route := "/api/v1/cubes/KEQ0000100/log"
			pageIs(t, r.ts, route+"?setpoints=all", "0a0204 device", "0a0205 linked", "0a0206 program")
			pageIs(t, r.ts, route+"?setpoints=no_program", "0a0204 device")
		})
	}
}
