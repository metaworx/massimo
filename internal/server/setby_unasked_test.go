// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What nobody sent (AP SetpointHistory v1.2, Block 4): a boost's end, a
// window, the week programme, a change at the device and one the server
// did not watch (setby.go). As in setby_test.go the fake's devices are
// deaf, so that each test gives their states itself.

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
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

// contactsIn puts the fixture's window contact into room 2, beside 0a0204
// to 0a0206, and gives it a second one.
func contactsIn(t *testing.T) startOpt {
	return changeGreeting(func(g []cube.Message) []cube.Message {
		out := slices.Clone(g)
		var second cube.Message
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
// stays open. A mode's row completes the window's.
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
	// A mode's row after the window's setpoint completes it.
	stateOf(t, r, "", nobodyRT, "", 20)
	window(t, r, nobodyContact2, true)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", open), setByWindow)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "manual", 0), setByWindow)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "auto", 0), setByDevice)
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
		if got := contactRecent(times, now); got != c.want {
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
// the programme's; a mode's change after it is another one, and so is a
// manual setpoint of the same temperature.
func TestSetByTheProgramme(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...), cubeAt(19, 31))
	autoAt(t, r, nobodyRT, 17)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByProgram)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "manual", 0), setByDevice)
	stateOf(t, r, "", nobodyRT, "", 17)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 21), setByDevice)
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
// temperature changes, and over the hour that summer time skips or runs
// twice.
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
	plain := func(w *cube.WeekProgram, now time.Time, ahead time.Duration) bool {
		return switchNear(w, now.Add(-switchWithin), now, now.Add(switchWithin), ahead, 21)
	}
	for name, c := range map[string]struct {
		got, want bool
	}{
		"just after":                 {plain(&week, at(19, 35), 0), true},
		"just before":                {plain(&week, at(19, 25), 0), true},
		"too late":                   {plain(&week, at(19, 36), 0), false},
		"the same temperature":       {plain(&flat, at(19, 30), 0), false},
		"a clock ahead":              {plain(&week, at(19, 10), 20*time.Minute), true},
		"a clock ahead, by the Cube": {plain(&week, at(19, 30), 20*time.Minute), false},
		"summer time begins":         {switchNear(&night, at(1, 55), at(3, 0), at(3, 5), 0, 21), true},
		"summer time ends, later":    {switchNear(&late, at(2, 55), at(2, 0), at(2, 5), 0, 21), true},
		"summer time ends, far":      {switchNear(&night, at(2, 55), at(2, 0), at(2, 5), 0, 21), false},
		"no summer time":             {plain(&night, at(3, 0), 0), false},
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
	first.stop()
	setpoint := 23.0
	if err := first.fc.SetState(nobodyRT, fakecube.State{Setpoint: &setpoint}); err != nil {
		t.Fatal(err)
	}
	r := startServer(t, confirming(time.Hour, 0), again(first))
	ev := newestState(t, r, nobodyRT)
	isUnsent(t, ev, setByUnseen)
	if len(ev.Changes) != 1 || ev.Changes["setpoint"].From != 17.0 || ev.Changes["setpoint"].To != 23.0 {
		t.Errorf("the changes after the restart: %+v", ev.Changes)
	}
	if ev := newestState(t, r, 0x0a0205); ev.SetBy != "" || len(ev.Changes) != 0 {
		t.Errorf("an unchanged device after the restart: %q %+v", ev.SetBy, ev.Changes)
	}
	isUnsent(t, stateOf(t, r, "", nobodyRT, "auto", 0), setByUnseen)
	isUnsent(t, stateOf(t, r, "", nobodyRT, "", 18), setByDevice)
	isUnsent(t, stateOf(t, r, "", 0x0a0205, "", 18), setByDevice)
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
