// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/base64"
	"fmt"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
)

const confirmBase = "/api/v1/cubes/KEQ0000100"

// confirming is the start of the confirmations' tests: the fake Cube's
// rooms fixture (rooms), which applies the commands it takes after
// applyAfter, polled often, a write's devices given within to show it
// (AP RoomConfirm v1.0, Block 1), and a written C line re-read after
// follow, nil for the start's noFollowUp (none within the test), without
// reconnects.
func confirming(within, applyAfter time.Duration, follow ...time.Duration) startOpt {
	return func(c *startConfig) {
		rooms()(c)
		withFake(func(fc *fakecube.Server) { fc.ApplyAfter = applyAfter })(c)
		editOptions(func(o *Options) {
			o.PollInterval, o.FollowUpDelays, o.FollowUpReconnectGap, o.confirmWithin = 50*time.Millisecond, follow, time.Hour, within
		})(c)
	}
}

// confirmRoom is a room of the API's list.
func confirmRoom(t *testing.T, ts *httptest.Server, id uint8) view.Room {
	t.Helper()
	var rooms []view.Room
	getJSON(t, ts, "", confirmBase+"/rooms", &rooms)
	for _, r := range rooms {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("no room %d in %+v", id, rooms)
	return view.Room{}
}

// confirmDevice is a device of the API.
func confirmDevice(t *testing.T, ts *httptest.Server, rf string) view.Device {
	t.Helper()
	var d view.Device
	if code := getJSON(t, ts, "", confirmBase+"/devices/"+rf, &d); code != 200 {
		t.Fatalf("device %s: %d", rf, code)
	}
	return d
}

// unconfirmedOf matches the log's unconfirmed events of an outcome.
func unconfirmedOf(outcome string) func(event) bool {
	return func(e event) bool { return logLine("unconfirmed", "")(e) && e.Summary["outcome"] == outcome }
}

// unconfirmedEvents are the log's unconfirmed events of an outcome,
// oldest first.
func unconfirmedEvents(t *testing.T, ts *httptest.Server, outcome string) []event {
	t.Helper()
	return logLines(t, logStart(ts), unconfirmedOf(outcome))
}

// waitUnconfirmed waits for the log's first unconfirmed event of an
// outcome.
func waitUnconfirmed(t *testing.T, ts *httptest.Server, outcome string) event {
	t.Helper()
	ev, _ := logAfter(t, logStart(ts), "an unconfirmed event, "+outcome, unconfirmedOf(outcome))
	return ev
}

// openWrites is how many writes the runtime has open.
func openWrites(rt *runtime) int {
	rt.confirms.mu.Lock()
	defer rt.confirms.mu.Unlock()
	return len(rt.confirms.writes)
}

// dueNow makes the deadline of room's open write now and wakes the
// follow-up, which judges it at once: a test of what comes at a write's
// deadline gives its writes one it never reaches (confirmWithin of an
// hour) and sets the moment itself, once it has checked what holds while
// the write is pending ("A write's deadline", docs/testing.md). It waits
// for a write to the room whose deadline is still to come, such as a
// re-send's once the write before it is past its own. Where none comes,
// its failure names the room's unconfirmed lines, such as a not_resent
// and its why.
func (r *rig) dueNow(room uint8) {
	r.t.Helper()
	c := &r.rt.confirms
	if !testkit.Within(testkit.Wait, func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		now, found := time.Now(), false
		for _, w := range c.writes {
			if w.room == room && !w.late && !w.byConfig {
				w.due, found = now, true
			}
		}
		return found
	}) {
		r.t.Fatalf("timed out after %v waiting for a write to room %d before its deadline; %s", testkit.Scale(testkit.Wait), room, roomUnconfirmed(r.t, r.ts, room))
	}
	select {
	case r.rt.follow.wake <- struct{}{}:
	default: // a wake is pending already
	}
}

// roomUnconfirmed names the log's unconfirmed lines of room, oldest
// first, the last 10 where more came, each by its outcome, its why and
// its device where it has them, for a failure: "not_resent why=busy"
// says that the re-send a test waits for was never sent, and why.
func roomUnconfirmed(t testing.TB, ts *httptest.Server, room uint8) string {
	t.Helper()
	evs := logLines(t, logStart(ts), func(e event) bool {
		return logLine("unconfirmed", "")(e) && e.Summary["room"] == float64(room)
	})
	if len(evs) == 0 {
		return fmt.Sprintf("no unconfirmed line of room %d in the log", room)
	}
	head := fmt.Sprintf("the room's %d unconfirmed lines:", len(evs))
	if len(evs) > 10 {
		head = fmt.Sprintf("the room's %d unconfirmed lines, the last 10:", len(evs))
		evs = evs[len(evs)-10:]
	}
	parts := make([]string, len(evs))
	for i, e := range evs {
		parts[i] = summaryText(&e, "outcome")
		if why := summaryText(&e, "why"); why != "" {
			parts[i] += " why=" + why
		}
		if e.Device != "" {
			parts[i] += " device=" + e.Device
		}
	}
	return head + " " + strings.Join(parts, ", ")
}

// A room command its members take is pending, then done once every
// member shows it, with no line: pending while the fake Cube holds its
// apply, done after the release.
func TestRoomCommandConfirmed(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(testkit.Scale(3*time.Second), 0))
	ts, rt := r.ts, r.rt
	release := r.fc.HoldApply()
	t.Cleanup(release)
	code, out := do(t, ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"manual","temp":22}`)
	if code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	release()
	testkit.Eventually(t, "room 2 confirmed", func() bool { return confirmRoom(t, ts, 2).Confirmation == nil && openWrites(rt) == 0 })
	if evs := unconfirmedEvents(t, ts, "not_confirmed"); len(evs) != 0 {
		t.Fatalf("lines %+v", evs)
	}
}

// A member that does not take a room command keeps the room pending,
// then not confirmed at the deadline: one warning names it, what it
// shows and its flags; once the command's re-send is not confirmed
// either (resend.go), the room and the device say so until it shows it,
// which a line at info says. The test sets each deadline (dueNow).
func TestRoomCommandNotConfirmed(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0))
	fc, ts := r.fc, r.ts
	fc.SetDeaf(0x0a0205, true)
	fc.KeepErrors(true) // the Cube flags the deaf member again at each radiogram
	on := true
	if err := fc.SetState(0x0a0205, fakecube.State{Error: &on}); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the error flag", func() bool {
		d := confirmDevice(t, ts, "0a0205")
		return d.State != nil && d.State.Error
	})
	code, out := do(t, ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"manual","temp":22}`)
	if code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	if c := confirmRoom(t, ts, 2).Confirmation; c == nil || c.State != "pending" || !reflect.DeepEqual(c.Fields, []string{"mode", "setpoint"}) {
		t.Fatalf("pending room: %+v", c)
	}

	testkit.Eventually(t, "the members that hear showing it", func() bool {
		c := confirmRoom(t, ts, 2).Confirmation
		return c != nil && reflect.DeepEqual(c.Devices, []string{"0a0205"})
	})
	r.dueNow(2)
	ev := waitUnconfirmed(t, ts, "not_confirmed")
	if ev.Level != "warn" || ev.Source != "device" || ev.Device != "" || ev.Summary["write"] != "setpoint" || ev.Summary["target"] != "room:2" ||
		ev.Summary["room"] != float64(2) || ev.Summary["source"] != "api" || ev.Summary["confirmed"] != float64(2) {
		t.Fatalf("event %+v", ev)
	}
	if want := map[string]any{"mode": "manual", "setpoint": float64(22)}; !reflect.DeepEqual(ev.Summary["expected"], want) {
		t.Fatalf("expected %v", ev.Summary["expected"])
	}
	want := []any{map[string]any{"rf_address": "0a0205", "serial": "MEQ0000205", "fields": []any{"mode", "setpoint"},
		"shows": map[string]any{"mode": "auto", "setpoint": float64(20)}, "error": true, "link_error": false, "out_of_date": false}}
	if !reflect.DeepEqual(ev.Summary["devices"], want) {
		t.Fatalf("devices %v", ev.Summary["devices"])
	}
	r.dueNow(2) // the re-send's
	waitUnconfirmed(t, ts, "resend_not_confirmed")
	c := confirmRoom(t, ts, 2).Confirmation
	if c == nil || c.State != "unconfirmed" || !reflect.DeepEqual(c.Devices, []string{"0a0205"}) || !reflect.DeepEqual(c.Fields, []string{"mode", "setpoint"}) {
		t.Fatalf("room: %+v", c)
	}
	if c := confirmDevice(t, ts, "0a0205").Confirmation; c == nil || c.State != "unconfirmed" {
		t.Fatalf("device: %+v", c)
	}
	if c := confirmDevice(t, ts, "0a0204").Confirmation; c != nil {
		t.Fatalf("a member that took it: %+v", c)
	}

	manual, temp := "manual", 22.0
	if err := fc.SetState(0x0a0205, fakecube.State{Mode: &manual, Setpoint: &temp}); err != nil {
		t.Fatal(err)
	}
	late := waitUnconfirmed(t, ts, "confirmed_late")
	if late.Level != "info" || late.Device != "0a0205" || late.Serial != "MEQ0000205" || late.Summary["target"] != "room:2" {
		t.Fatalf("late %+v", late)
	}
	testkit.Eventually(t, "room 2 confirmed", func() bool { return confirmRoom(t, ts, 2).Confirmation == nil })
	if evs := unconfirmedEvents(t, ts, "not_confirmed"); len(evs) != 1 {
		t.Fatalf("%d warnings", len(evs))
	}
}

// A newer setpoint of a room replaces the one before it: one write open,
// one warning, for the newer, at its deadline, and no second one up to
// the report of its re-send (resend.go), not confirmed either, which the
// room then says. The test sets each deadline (dueNow).
func TestNewerWriteReplaces(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0))
	fc, ts, rt := r.fc, r.ts, r.rt
	fc.SetDeaf(0x0a0205, true)
	for _, body := range []string{`{"mode":"manual","temp":22}`, `{"mode":"manual","temp":23}`} {
		if code, out := do(t, ts, "PUT", confirmBase+"/rooms/2/setpoint", body); code != 200 || out["confirmation"] != "pending" {
			t.Fatalf("setpoint %s: %d %v", body, code, out)
		}
	}
	if n := openWrites(rt); n != 1 {
		t.Fatalf("%d writes open", n)
	}
	r.dueNow(2)
	ev, next := logAfter(t, logStart(ts), "the warning", unconfirmedOf("not_confirmed"))
	if e := ev.Summary["expected"].(map[string]any); e["setpoint"] != float64(23) {
		t.Fatalf("expected %v", e)
	}
	r.dueNow(2) // the re-send's
	logAfter(t, next, "the re-send's report", unconfirmedOf("resend_not_confirmed"))
	if c := confirmRoom(t, ts, 2).Confirmation; c == nil || c.State != "unconfirmed" {
		t.Fatalf("room after the re-send's report: %+v", c)
	}
	// From the warning on, not from the report: the lines between them too.
	if more := logLines(t, next, unconfirmedOf("not_confirmed")); len(more) != 0 {
		t.Fatalf("%d warnings after the first: %+v", len(more), more)
	}
}

// A setpoint a client of the LAN proxy sent to a room is confirmed by
// the room's thermostats as the API's are: here none takes it.
func TestProxyWriteConfirmed(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(300*time.Millisecond, 0))
	ts, rt := r.ts, r.rt
	m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 21.5, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	c, err := cube.ParseRadioCommand(m.Data)
	if err != nil {
		t.Fatal(err)
	}
	rt.proxyWrote(c) // as if the Cube had taken it
	ev := waitUnconfirmed(t, ts, "not_confirmed")
	devices, _ := ev.Summary["devices"].([]any)
	if ev.Summary["source"] != "proxy" || ev.Summary["target"] != "room:2" || ev.Summary["confirmed"] != float64(0) || len(devices) != 3 {
		t.Fatalf("event %+v", ev)
	}
	if e := ev.Summary["expected"].(map[string]any); e["mode"] != "manual" || e["setpoint"] != 21.5 {
		t.Fatalf("expected %v", e)
	}
}

// A key lock and a display mode are confirmed by the L entry, and the
// display write is no C line's to follow: pending while the fake Cube
// holds its apply, confirmed after the release.
func TestLockAndDisplayConfirmed(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(testkit.Scale(3*time.Second), 0))
	ts, rt := r.ts, r.rt
	release := r.fc.HoldApply()
	t.Cleanup(release)
	if code, out := do(t, ts, "PUT", confirmBase+"/devices/0a0204/lock", `{"locked":true}`); code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("lock: %d %v", code, out)
	}
	if code, out := do(t, ts, "PUT", confirmBase+"/devices/0a0201/config", `{"display_actual":true}`); code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("display: %d %v", code, out)
	}
	rt.follow.mu.Lock()
	_, followed := rt.follow.devices[0x0a0201]
	rt.follow.mu.Unlock()
	if followed {
		t.Fatal("the display write's C line followed")
	}
	if c := confirmDevice(t, ts, "0a0201").Confirmation; c == nil || !reflect.DeepEqual(c.Fields, []string{"display_actual"}) {
		t.Fatalf("display pending: %+v", c)
	}
	release()
	testkit.Eventually(t, "both confirmed", func() bool { return openWrites(rt) == 0 })
	if d := confirmDevice(t, ts, "0a0204"); d.Confirmation != nil || !d.State.PanelLocked {
		t.Fatalf("locked: %+v", d)
	}
}

// A temperature in auto in a room already in auto is not confirmed by
// the mode: it is pending while the fake Cube holds its apply, and done
// once every member shows the temperature.
func TestAutoTemperatureConfirmedBySetpoint(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0))
	ts, rt := r.ts, r.rt
	release := r.fc.HoldApply()
	t.Cleanup(release)
	code, out := do(t, ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"auto","temp":19}`)
	if code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	if c := confirmRoom(t, ts, 2).Confirmation; c == nil || !reflect.DeepEqual(c.Fields, []string{"setpoint"}) {
		t.Fatalf("pending room: %+v", c)
	}
	release()
	testkit.Eventually(t, "room 2 confirmed", func() bool { return confirmRoom(t, ts, 2).Confirmation == nil && openWrites(rt) == 0 })
}

// radiatorDay gives the radiator thermostats of the greeting day as
// their week programme of every day.
func radiatorDay(t *testing.T, day ...cube.SwitchPoint) startOpt {
	t.Helper()
	return changeGreeting(radiatorLines(t, day...))
}

// radiatorLines gives the radiator thermostats' C lines of g day as their
// week programme of every day.
func radiatorLines(t *testing.T, day ...cube.SwitchPoint) func(g []cube.Message) []cube.Message {
	t.Helper()
	var week cube.WeekProgram
	for i := range week {
		week[i] = day
	}
	enc, err := cube.EncodeWeekProgram(week)
	if err != nil {
		t.Fatal(err)
	}
	return func(g []cube.Message) []cube.Message {
		out := slices.Clone(g)
		for i, m := range out {
			rf, data, ok := strings.Cut(m.Data, ",")
			if m.Type != 'C' || !ok {
				continue
			}
			raw, err := base64.StdEncoding.DecodeString(data)
			if err != nil {
				t.Fatal(err)
			}
			if !cube.DeviceType(raw[4]).IsRadiatorThermostat() {
				continue
			}
			copy(raw[0x1d:], enc)
			out[i] = cube.Message{Type: 'C', Data: rf + "," + base64.StdEncoding.EncodeToString(raw)}
		}
		return out
	}
}

// sentBefore moves the writes to room, and the setpoint asked for with them,
// back by d, as if d had passed since: the fake Cube's clock, 19:51 at
// its greeting, cannot be moved on. A device's write is room 0's.
func sentBefore(rt *runtime, room uint8, d time.Duration) {
	c := &rt.confirms
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, w := range c.writes {
		if w.room == room {
			w.at = w.at.Add(-d)
		}
	}
	if at, ok := c.setAt[room]; ok {
		c.setAt[room] = at.Add(-d)
	}
}

// autoAt puts a device of the fake in auto at setpoint and waits until
// the server has taken it in.
func autoAt(t *testing.T, r *rig, rf cube.RFAddress, setpoint float64) {
	t.Helper()
	auto := "auto"
	if err := r.fc.SetState(rf, fakecube.State{Mode: &auto, Setpoint: &setpoint}); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, rf.String()+" in auto", func() bool {
		st, ok := r.rt.client.Snapshot().State(rf)
		return ok && st.Mode == cube.ModeAuto && st.Setpoint != nil && *st.Setpoint == setpoint
	})
	r.rt.pumpSync(t)
}

// evening is a day that goes from 17 to 21 °C at 19:30, before the fake
// Cube's 19:51.
var evening = []cube.SwitchPoint{{Temp: 17, Until: 19*60 + 30}, {Temp: 21, Until: 24 * 60}}

// From a switch point on a member meets a temperature sent in auto by
// its programme's new one, one that still shows the old one does not;
// the re-send goes on the week programme, the member that shows the new
// temperature not read as changed by hand, and is not confirmed by the
// mode alone: each member is to show its programme's temperature.
func TestAutoTemperatureAcrossSwitchPoint(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0), radiatorDay(t, evening...))
	fc, ts, rt := r.fc, r.ts, r.rt
	for _, rf := range []cube.RFAddress{0x0a0205, 0x0a0206} {
		autoAt(t, r, rf, 17)
		fc.SetDeaf(rf, true)
	}
	code, out := do(t, ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"auto","temp":19}`)
	if code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	left := func(want ...string) func() bool {
		return func() bool {
			c := confirmRoom(t, ts, 2).Confirmation
			return c != nil && reflect.DeepEqual(c.Devices, want)
		}
	}
	testkit.Eventually(t, "the member that hears showing it", left("0a0205", "0a0206"))
	sentBefore(rt, 2, 30*time.Minute) // sent at 19:21, before the switch point
	autoAt(t, r, 0x0a0206, 21)
	testkit.Eventually(t, "the programme's new temperature taken for the write's", left("0a0205"))

	release := fc.HoldApply()
	t.Cleanup(release)
	r.dueNow(2)
	ev := waitUnconfirmed(t, ts, "not_confirmed")
	want := []any{map[string]any{"rf_address": "0a0205", "serial": "MEQ0000205", "fields": []any{"setpoint"},
		"shows": map[string]any{"setpoint": float64(17)}, "error": false, "link_error": false, "out_of_date": false}}
	if !reflect.DeepEqual(ev.Summary["devices"], want) {
		t.Fatalf("devices %v", ev.Summary["devices"])
	}
	resent := waitUnconfirmed(t, ts, "resent")
	if resent.Summary["program"] != true {
		t.Fatalf("re-sent not on the programme: %+v", resent)
	}
	if evs := unconfirmedEvents(t, ts, "resend_confirmed"); len(evs) != 0 {
		t.Fatalf("confirmed by the mode alone: %+v", evs)
	}
	testkit.Eventually(t, "the re-send pending", func() bool {
		c := confirmRoom(t, ts, 2).Confirmation
		return c != nil && c.State == "pending" && slices.Equal(c.Fields, []string{"setpoint"})
	})
	r.dueNow(2)
	warn := waitUnconfirmed(t, ts, "resend_not_confirmed")
	if want := map[string]any{"mode": "auto", "setpoint": float64(21)}; !reflect.DeepEqual(warn.Summary["expected"], want) {
		t.Fatalf("expected %v, want %v", warn.Summary["expected"], want)
	}
	devices, _ := warn.Summary["devices"].([]any)
	if len(devices) != 2 || !reflect.DeepEqual(devices[0].(map[string]any)["expected"], map[string]any{"setpoint": float64(21)}) ||
		!reflect.DeepEqual(devices[0].(map[string]any)["fields"], []any{"setpoint"}) {
		t.Fatalf("%d devices: %v", len(devices), warn.Summary["devices"])
	}
	for _, rf := range []cube.RFAddress{0x0a0204, 0x0a0205} {
		autoAt(t, r, rf, 21)
	}
	testkit.Eventually(t, "the re-send shown late", func() bool { return openWrites(rt) == 0 })
}

// A temperature in auto a member does not take is not confirmed: with a
// switch point between it that changes the temperature, the member still
// on the old one; across midnight with the temperature unchanged; and
// sent just after a switch point the Cube's clock, behind by up to 59 s,
// puts after it. A member in auto at its programme's temperature past a
// switch point is dropped once the warning is out.
func TestAutoTemperatureLost(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		day         []cube.SwitchPoint
		shows, temp float64
		back        func(cubeNow time.Time) time.Duration
		ended       bool
	}{
		"a switch point, the old temperature": {evening, 17, 19, func(time.Time) time.Duration { return 30 * time.Minute }, false},
		"midnight, the temperature unchanged": {[]cube.SwitchPoint{{Temp: 17, Until: 24 * 60}}, 17, 19,
			func(time.Time) time.Duration { return 24 * time.Hour }, true},
		"the Cube's clock behind": {evening, 21, 23, func(now time.Time) time.Duration {
			return now.Sub(time.Date(now.Year(), now.Month(), now.Day(), 19, 29, 50, 0, now.Location()))
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, confirming(time.Hour, 0), radiatorDay(t, tc.day...))
			ts := r.ts
			autoAt(t, r, 0x0a0205, tc.shows)
			r.fc.SetDeaf(0x0a0205, true)
			code, out := do(t, ts, "PUT", confirmBase+"/devices/0a0205/setpoint", fmt.Sprintf(`{"mode":"auto","temp":%g}`, tc.temp))
			if code != 200 || out["confirmation"] != "pending" {
				t.Fatalf("setpoint: %d %v", code, out)
			}
			cubeNow, ok := r.rt.client.Snapshot().CubeClock(time.Now())
			if !ok {
				t.Fatal("no Cube clock")
			}
			sentBefore(r.rt, 0, tc.back(cubeNow))
			// a report before the deadline, as at it
			autoAt(t, r, 0x0a0205, tc.shows+0.5)
			autoAt(t, r, 0x0a0205, tc.shows)
			if c := confirmDevice(t, ts, "0a0205").Confirmation; c == nil || c.State != "pending" {
				t.Fatalf("pending: %+v", c)
			}
			r.dueNow(0)
			waitUnconfirmed(t, ts, "not_confirmed")
			c := confirmDevice(t, ts, "0a0205").Confirmation
			if tc.ended && (c != nil || openWrites(r.rt) != 0) || !tc.ended && (c == nil || c.State != "unconfirmed") {
				t.Fatalf("after the deadline: %+v, %d writes", c, openWrites(r.rt))
			}
		})
	}
}

// The mode and the setpoint of a temperature in auto count together: a
// device in manual at it does not confirm the write, before its deadline
// or after; in auto at it, it does, late.
func TestAutoTemperatureNeedsTheMode(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0), radiatorDay(t, evening...))
	ts := r.ts
	autoAt(t, r, 0x0a0205, 17)
	r.fc.SetDeaf(0x0a0205, true)
	if code, out := do(t, ts, "PUT", confirmBase+"/devices/0a0205/setpoint", `{"mode":"auto","temp":19}`); code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	manual := func() {
		t.Helper()
		mode, sp := "manual", 19.0
		if err := r.fc.SetState(0x0a0205, fakecube.State{Mode: &mode, Setpoint: &sp}); err != nil {
			t.Fatal(err)
		}
		testkit.Eventually(t, "manual at 19", func() bool {
			st, ok := r.rt.client.Snapshot().State(0x0a0205)
			return ok && st.Mode == cube.ModeManual && st.Setpoint != nil && *st.Setpoint == sp
		})
		r.rt.pumpSync(t)
	}
	manual()
	if c := confirmDevice(t, ts, "0a0205").Confirmation; c == nil || !reflect.DeepEqual(c.Fields, []string{"mode"}) {
		t.Fatalf("in manual before the deadline: %+v", c)
	}
	autoAt(t, r, 0x0a0205, 17)
	r.dueNow(0)
	waitUnconfirmed(t, ts, "not_confirmed")
	manual()
	if evs := unconfirmedEvents(t, ts, "confirmed_late"); len(evs) != 0 {
		t.Fatalf("confirmed late in manual: %+v", evs)
	}
	autoAt(t, r, 0x0a0205, 19)
	waitUnconfirmed(t, ts, "confirmed_late")
}

// A temperature in auto past its deadline, not sent again, is over once a
// switch point has passed and the member shows its programme's: no late
// confirmation, and no setpoint left that keeps the room checks from
// sending.
func TestAutoTemperatureEndsAtSwitchPoint(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0), radiatorDay(t, evening...))
	fc, ts, rt := r.fc, r.ts, r.rt
	members := []cube.RFAddress{0x0a0204, 0x0a0205, 0x0a0206}
	for _, rf := range members {
		autoAt(t, r, rf, 17)
	}
	fc.SetDeaf(0x0a0205, true)
	d := &rt.drift
	d.mu.Lock()
	d.initLocked()
	d.seeded, d.resent[2] = true, time.Now() // the room had its re-send today
	d.mu.Unlock()
	if code, out := do(t, ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"auto","temp":19}`); code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	testkit.Eventually(t, "the members that hear showing it", func() bool {
		c := confirmRoom(t, ts, 2).Confirmation
		return c != nil && slices.Equal(c.Devices, []string{"0a0205"})
	})
	confirming := func() bool {
		snap := rt.client.Snapshot()
		cubeNow, clock := snap.CubeClock(time.Now())
		for _, c := range rt.scanRooms(snap, snap.Metadata(), cubeNow, clock) {
			if c.id == 2 {
				return c.why&leftOutConfirming != 0
			}
		}
		t.Fatal("no room 2")
		return false
	}
	if !confirming() {
		t.Fatal("the room checks take the room while the write is pending")
	}
	r.dueNow(2)
	waitUnconfirmed(t, ts, "not_confirmed")
	waitUnconfirmed(t, ts, "not_resent")
	testkit.Eventually(t, "the room checks take the room back once the write is late", func() bool { return !confirming() })
	if !rt.setpointUnshown(2) || openWrites(rt) != 1 {
		t.Fatalf("the late write, unshown %v, %d writes open", rt.setpointUnshown(2), openWrites(rt))
	}
	sentBefore(rt, 2, 30*time.Minute) // the switch point passes
	for _, rf := range members {
		autoAt(t, r, rf, 21)
	}
	testkit.Eventually(t, "the write over", func() bool { return !rt.setpointUnshown(2) })
	if openWrites(rt) != 0 {
		t.Fatalf("%d writes open", openWrites(rt))
	}
	if evs := unconfirmedEvents(t, ts, "confirmed_late"); len(evs) != 0 {
		t.Fatalf("confirmed late by the programme: %+v", evs)
	}
}

// A temperature in auto a client of the LAN proxy sent to a room is
// confirmed as the API's is: the room's thermostats, in auto already,
// are to show it.
func TestProxyAutoTemperatureConfirmed(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(300*time.Millisecond, 0))
	m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 19, cube.ModeAuto, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	c, err := cube.ParseRadioCommand(m.Data)
	if err != nil {
		t.Fatal(err)
	}
	r.rt.proxyWrote(c) // as if the Cube had taken it
	ev := waitUnconfirmed(t, r.ts, "not_confirmed")
	devices, _ := ev.Summary["devices"].([]any)
	if ev.Summary["source"] != "proxy" || len(devices) != 3 {
		t.Fatalf("event %+v", ev)
	}
	if e := ev.Summary["expected"].(map[string]any); e["mode"] != "auto" || e["setpoint"] != float64(19) {
		t.Fatalf("expected %v", e)
	}
}

// What a 0x40 write is confirmed by: the mode always, the setpoint in
// manual and vacation and, where one is sent, in auto, a vacation's end.
func TestSetpointWant(t *testing.T) {
	t.Parallel()
	end := cube.Until{Year: 2026, Month: 11, Day: 20, Minutes: 600}
	for _, tc := range []struct {
		st   cube.SetTemperature
		want map[string]any
	}{
		{cube.SetTemperature{Mode: cube.ModeManual, Setpoint: 21}, map[string]any{"mode": cube.ModeManual, "setpoint": 21.0}},
		{cube.SetTemperature{Mode: cube.ModeAuto, Setpoint: 19}, map[string]any{"mode": cube.ModeAuto, "setpoint": 19.0}},
		{cube.SetTemperature{Mode: cube.ModeAuto}, map[string]any{"mode": cube.ModeAuto}},
		{cube.SetTemperature{Mode: cube.ModeBoost, Setpoint: 20}, map[string]any{"mode": cube.ModeBoost}},
		{cube.SetTemperature{Mode: cube.ModeVacation, Setpoint: 12, Until: end}, map[string]any{"mode": cube.ModeVacation, "setpoint": 12.0, "until": end}},
	} {
		if got := setpointWant(tc.st); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%+v: %v, want %v", tc.st, got, tc.want)
		}
	}
	// An entry out of date shows nothing.
	sp := 21.0
	st := cube.DeviceState{Mode: cube.ModeManual, Setpoint: &sp, Initialized: true, OutOfDate: true}
	if m := missing(st, true, map[string]any{"mode": cube.ModeManual, "setpoint": 21.0}); len(m) != 2 {
		t.Errorf("out of date: %v", m)
	}
	st.Valid, st.OutOfDate = true, false
	if m := missing(st, true, map[string]any{"mode": cube.ModeManual, "setpoint": 21.0}); len(m) != 0 {
		t.Errorf("valid: %v", m)
	}
}

// shortFollow re-reads a written C line three times within a fraction of
// a second.
var shortFollow = []time.Duration{50 * time.Millisecond, 50 * time.Millisecond, 100 * time.Millisecond}

// A configuration write the C line shows at once, as the writer re-reads
// it, is confirmed in the answer.
func TestConfigWriteShownAtOnce(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Minute, 0, shortFollow...))
	ts, rt := r.ts, r.rt
	if code, out := do(t, ts, "PUT", confirmBase+"/devices/0a0206/config", `{"eco_temp":16}`); code != 200 || out["confirmation"] != "confirmed" {
		t.Fatalf("config: %d %v", code, out)
	}
	if n := openWrites(rt); n != 0 {
		t.Fatalf("%d writes open", n)
	}
}

// A configuration write the C line shows is pending, then done: pending
// while the fake Cube holds its apply, and done at the first re-read
// after the release. The follow-up re-reads every 100 ms for a minute,
// so that a re-read comes after the release on any runner; it ends at
// the first that shows the write.
func TestConfigWriteConfirmed(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Minute, 0, slices.Repeat([]time.Duration{100 * time.Millisecond}, 600)...))
	ts, rt := r.ts, r.rt
	release := r.fc.HoldApply() // the device asleep: the write stays on its way
	t.Cleanup(release)
	code, out := do(t, ts, "PUT", confirmBase+"/devices/0a0204/config", `{"eco_temp":16.5,"boost_minutes":10}`)
	if code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("config: %d %v", code, out)
	}
	release() // it wakes and takes it
	var lost []event
	testkit.Eventually(t, "the C line shows it", func() bool {
		lost = unconfirmedEvents(t, ts, "not_confirmed")
		return len(lost) > 0 || openWrites(rt) == 0
	})
	if len(lost) != 0 {
		t.Fatalf("not confirmed at a re-read after the release: %+v", lost)
	}
}

// A configuration write the device does not take is not confirmed after
// the follow-up's last re-read, the fields that differ named.
func TestConfigWriteNotConfirmed(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Minute, 0, shortFollow...))
	fc, ts := r.fc, r.ts
	fc.SetDeaf(0x0a0205, true)
	code, out := do(t, ts, "PUT", confirmBase+"/devices/0a0205/config", `{"eco_temp":16.5,"boost_minutes":10}`)
	if code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("config: %d %v", code, out)
	}
	ev := waitUnconfirmed(t, ts, "not_confirmed")
	devices, _ := ev.Summary["devices"].([]any)
	if ev.Device != "0a0205" || ev.Summary["write"] != "config" || ev.Summary["target"] != "device:0a0205" || len(devices) != 1 {
		t.Fatalf("event %+v", ev)
	}
	d := devices[0].(map[string]any)
	shows, _ := d["shows"].(map[string]any)
	if !reflect.DeepEqual(d["fields"], []any{"boost_minutes", "eco_temp"}) || shows["eco_temp"] == 16.5 || shows["boost_minutes"] == float64(10) || shows["eco_temp"] == nil {
		t.Fatalf("device %v", d)
	}
	if c := confirmDevice(t, ts, "0a0205").Confirmation; c == nil || c.State != "unconfirmed" || !reflect.DeepEqual(c.Fields, []string{"boost_minutes", "eco_temp"}) {
		t.Fatalf("device: %+v", c)
	}
}

// A room's week programme is confirmed by each thermostat's C line: the
// one that does not take the day is named with it.
func TestProgramDayNotConfirmed(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Minute, 0, shortFollow...))
	fc, ts, rt := r.fc, r.ts, r.rt
	fc.SetDeaf(0x0a0205, true)
	body := `{"monday": [{"temp": 17, "until": "07:00"}, {"temp": 21, "until": "20:30"}, {"temp": 17, "until": "24:00"}]}`
	if code, out := do(t, ts, "PUT", confirmBase+"/rooms/2/program", body); code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("program: %d %v", code, out)
	}
	ev := waitUnconfirmed(t, ts, "not_confirmed")
	devices, _ := ev.Summary["devices"].([]any)
	if ev.Device != "0a0205" || ev.Summary["write"] != "program" || ev.Summary["target"] != "room:2" || len(devices) != 1 ||
		!reflect.DeepEqual(devices[0].(map[string]any)["fields"], []any{"program.monday"}) {
		t.Fatalf("event %+v", ev)
	}
	testkit.Eventually(t, "the others confirmed", func() bool { return openWrites(rt) == 1 })
	if c := confirmRoom(t, ts, 2).Confirmation; c == nil || !reflect.DeepEqual(c.Devices, []string{"0a0205"}) || !reflect.DeepEqual(c.Fields, []string{"program.monday"}) {
		t.Fatalf("room: %+v", c)
	}
}

// A LAN proxy client's 0x11 to a room is compared with each thermostat's
// C line: here none takes it.
func TestProxyConfigWriteConfirmed(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Minute, 0, shortFollow...))
	ts, rt := r.ts, r.rt
	m, err := cube.CmdSetTemperatures(cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true},
		cube.TemperatureSettings{Comfort: 22.5, Eco: 16.5, Max: 30.5, Min: 4.5, WindowOpen: 12, WindowOpenMinutes: 15})
	if err != nil {
		t.Fatal(err)
	}
	c, err := cube.ParseRadioCommand(m.Data)
	if err != nil {
		t.Fatal(err)
	}
	rt.proxyWrote(c) // as if the Cube had taken it
	evs, next := logAfterN(t, logStart(ts), "three warnings", 3, unconfirmedOf("not_confirmed"))
	if more := logLines(t, next, unconfirmedOf("not_confirmed")); len(more) != 0 {
		t.Fatalf("%d warnings more than three: %+v", len(more), more)
	}
	for _, ev := range evs {
		if ev.Summary["source"] != "proxy" || ev.Summary["write"] != "config" || ev.Summary["target"] != "room:2" || ev.Device == "" {
			t.Fatalf("event %+v", ev)
		}
	}
}

// What a C line shows of each field, and a newer write's field replaces
// an older one's.
func TestMissingConfig(t *testing.T) {
	t.Parallel()
	day := cube.DayProgram{{Temp: 17, Until: 420}, {Temp: 21, Until: 1230}, {Temp: 17, Until: 1440}}
	var week cube.WeekProgram
	week[cube.Monday] = day
	c := &cube.DeviceConfig{Thermostat: &cube.ThermostatConfig{EcoTemp: 16.5, BoostMinutes: 10, DecalcDay: cube.Saturday, WeekProgram: week}}
	want := map[string]any{"eco_temp": 16.5, "boost_minutes": 5, "decalc_day": cube.Saturday,
		"program.monday":  cube.DayProgramPart{Day: cube.Monday, Points: day, Last: true},
		"program.tuesday": cube.DayProgramPart{Day: cube.Tuesday, Points: day, Last: true}}
	if m := missingConfig(c, want); !reflect.DeepEqual(m, []string{"boost_minutes", "program.tuesday"}) {
		t.Errorf("missing %v", m)
	}
	if m := missingConfig(nil, map[string]any{"eco_temp": 16.5}); len(m) != 1 {
		t.Errorf("without a C line: %v", m)
	}
	wall := &cube.DeviceConfig{Wall: &cube.WallConfig{EcoTemp: 16.5}}
	if m := missingConfig(wall, map[string]any{"eco_temp": 16.5, "decalc_day": cube.Saturday}); !reflect.DeepEqual(m, []string{"decalc_day"}) {
		t.Errorf("a wall thermostat's %v", m)
	}

	var cs confirmations
	old := &confirmWrite{what: writeConfig, byConfig: true, want: map[string]any{"eco_temp": 16.5, "boost_minutes": 5},
		open: map[cube.RFAddress][]string{0x0a0204: {"boost_minutes", "eco_temp"}}}
	cs.writes = []*confirmWrite{old}
	cs.replaceLocked(&confirmWrite{what: writeConfig, byConfig: true, want: map[string]any{"eco_temp": 17}}, 0x0a0204)
	if len(cs.writes) != 1 || !reflect.DeepEqual(old.open[0x0a0204], []string{"boost_minutes"}) {
		t.Errorf("after a newer eco: %v", old.open)
	}
	cs.replaceLocked(&confirmWrite{what: writeConfig, byConfig: true, want: map[string]any{"boost_minutes": 10}}, 0x0a0204)
	if len(cs.writes) != 0 {
		t.Errorf("after a newer boost: %d writes", len(cs.writes))
	}
}

// A boost that begins before the members of a room show a mode sent to
// them keeps that mode as the one before it, whether the boost is started
// through the server, whose write replaces the open one, or at the
// devices, and whether the API or a client of the LAN proxy sent the
// mode (AP SetpointModes v1.4, Block 7).
func TestBoostKeepsSentMode(t *testing.T) {
	t.Parallel()
	manualByAPI := func(t *testing.T, r *rig) {
		t.Helper()
		if code, out := do(t, r.ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"manual","temp":22}`); code != 200 || out["confirmation"] != "pending" {
			t.Fatalf("manual: %d %v", code, out)
		}
	}
	atDevices := func(t *testing.T, r *rig, members []cube.RFAddress) {
		t.Helper()
		boost := "boost"
		for _, rf := range members {
			if err := r.fc.SetState(rf, fakecube.State{Mode: &boost}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for name, c := range map[string]struct {
		send  func(t *testing.T, r *rig)
		boost func(t *testing.T, r *rig, members []cube.RFAddress, release func())
	}{
		"a boost through the server": {send: manualByAPI, boost: func(t *testing.T, r *rig, _ []cube.RFAddress, release func()) {
			t.Helper()
			if code, out := do(t, r.ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"boost"}`); code != 200 || out["confirmation"] != "pending" {
				t.Fatalf("boost: %d %v", code, out)
			}
			release() // the devices take both at once: none reports manual
		}},
		"a boost at the devices": {send: manualByAPI, boost: func(t *testing.T, r *rig, members []cube.RFAddress, _ func()) {
			t.Helper()
			atDevices(t, r, members)
		}},
		"a mode of a LAN proxy client's": {
			send: func(t *testing.T, r *rig) {
				t.Helper()
				m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 22, cube.ModeManual, cube.Until{})
				if err != nil {
					t.Fatal(err)
				}
				cmd, err := cube.ParseRadioCommand(m.Data)
				if err != nil {
					t.Fatal(err)
				}
				r.rt.proxyWrote(cmd) // as if the Cube had taken it
			},
			boost: func(t *testing.T, r *rig, members []cube.RFAddress, _ func()) {
				t.Helper()
				atDevices(t, r, members)
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, confirming(time.Hour, 0))
			radiators, walls := roomThermostats(r.rt, 2)
			members := append(radiators, walls...)
			for _, rf := range members {
				if st := confirmDevice(t, r.ts, rf.String()).State; st == nil || st.Mode != cube.ModeAuto {
					t.Fatalf("%s before: %+v", rf, st)
				}
			}
			release := r.fc.HoldApply()
			t.Cleanup(release)
			c.send(t, r)
			c.boost(t, r, members, release)
			for _, rf := range members {
				var d view.Device
				testkit.Eventually(t, rf.String()+" in a boost", func() bool {
					d = confirmDevice(t, r.ts, rf.String())
					return d.State != nil && d.State.Mode == cube.ModeBoost
				})
				if d.ModeBeforeBoost != "manual" {
					t.Errorf("%s: %q before the boost, want manual", rf, d.ModeBeforeBoost)
				}
			}
		})
	}
}

// A mode sent that the devices did not show by the write's deadline is
// not kept for a boost that begins then: the mode they report is (AP
// SetpointModes v1.4, Block 7).
func TestBoostAfterDeadlineKeepsReportedMode(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(100*time.Millisecond, 0))
	release := r.fc.HoldApply()
	t.Cleanup(release)
	// A device's write, which is not sent once more.
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204/setpoint", `{"mode":"manual","temp":22}`); code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("manual: %d %v", code, out)
	}
	waitUnconfirmed(t, r.ts, "not_confirmed")
	boost := "boost"
	if err := r.fc.SetState(0x0a0204, fakecube.State{Mode: &boost}); err != nil {
		t.Fatal(err)
	}
	var d view.Device
	testkit.Eventually(t, "the boost", func() bool {
		d = confirmDevice(t, r.ts, "0a0204")
		return d.State != nil && d.State.Mode == cube.ModeBoost
	})
	if d.ModeBeforeBoost != "auto" {
		t.Errorf("%q before the boost, want auto", d.ModeBeforeBoost)
	}
}
