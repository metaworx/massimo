// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Who sent a setpoint change (AP SetpointHistory v1.2, Block 3): the
// state rows' set_by, from the requests' record (asked.go, setby.go). The
// fake's members are deaf where a test gives their states itself, the
// setpoint first and the mode later, as a device reports them.

import (
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

var sbDevices = []cube.RFAddress{0x0a0204, 0x0a0205, 0x0a0206}

// byRig is a confirming server with a store whose devices of rfs take no
// radio command: the test gives their states.
func byRig(t *testing.T, rfs []cube.RFAddress, opts ...startOpt) *rig {
	t.Helper()
	r := startServer(t, append([]startOpt{confirming(time.Hour, 0), stored()}, opts...)...)
	deafen(r, rfs...)
	return r
}

func deafen(r *rig, rfs ...cube.RFAddress) {
	for _, rf := range rfs {
		r.fc.SetDeaf(rf, true)
	}
}

// stateOf gives rf's entry the setpoint and the mode that are given, and
// returns its state line once it is in the log.
func stateOf(t *testing.T, r *rig, token string, rf cube.RFAddress, mode string, setpoint float64) event {
	t.Helper()
	var st fakecube.State
	if mode != "" {
		st.Mode = &mode
	}
	if setpoint != 0 {
		st.Setpoint = &setpoint
	}
	from := logMarkAs(t, r.ts, token)
	if err := r.fc.SetState(rf, st); err != nil {
		t.Fatal(err)
	}
	ev, _ := logAfter(t, from, "the state line of "+rf.String(), func(e event) bool {
		return logLine("state", rf.String())(e) && (e.Changes["setpoint"].To != nil || e.Changes["mode"].To != nil)
	})
	return ev
}

// isBy fails unless ev's source is setBy, "" for none, by the user name,
// "" for no name.
func isBy(t *testing.T, ev event, setBy, name string) {
	t.Helper()
	got := ""
	if ev.By != nil {
		got = ev.By.Name
	}
	if ev.SetBy != setBy || got != name {
		t.Errorf("%s %+v: set_by %q by %q, want %q by %q", ev.Device, ev.Changes, ev.SetBy, got, setBy, name)
	}
}

func putAs(t *testing.T, r *rig, token, path, body string) {
	t.Helper()
	if code, out := callAPI(t, r.ts, "PUT", confirmBase+path, token, body); code != 200 {
		t.Fatalf("PUT %s %s: %d %s", path, body, code, out)
	}
}

// A room setpoint of a named user gives each member's rows the user's
// name and the command, the setpoint's row and the mode's, which comes
// later; a device's setpoint does so for the rows of its room's others,
// linked devices passing it on. The log's user choice finds them, and the
// server's log names nobody on them.
func TestSetByAUser(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, withLog(slog.LevelDebug))
	token := userToken(t, r.st, "anna", "owner")
	putAs(t, r, token, "/rooms/2/setpoint", `{"mode":"manual","temp":22}`)
	var command int64
	for _, rf := range sbDevices {
		first := stateOf(t, r, token, rf, "", 22)
		later := stateOf(t, r, token, rf, "manual", 0)
		for _, ev := range []event{first, later} {
			isBy(t, ev, setByUser, "anna")
			if ev.Command == 0 || command != 0 && ev.Command != command {
				t.Errorf("%s: command %d, want %d", rf, ev.Command, command)
			}
			command = ev.Command
		}
	}
	var page []event
	getJSON(t, r.ts, token, confirmBase+"/log?user=anna&kind=state", &page)
	if len(page) != 2*len(sbDevices) || page[0].SetBy != setByUser || page[0].RealUser == nil {
		t.Errorf("user=anna: %+v", page)
	}
	putAs(t, r, token, "/devices/0a0204/setpoint", `{"mode":"manual","temp":23}`)
	for _, rf := range []cube.RFAddress{0x0a0205, 0x0a0204} {
		isBy(t, stateOf(t, r, token, rf, "", 23), setByUser, "anna")
	}
	r.log.Has(t, 0, "a state line", testkit.Contains("device state", "device=0a0204"))
	r.log.HasNot(t, 0, "a state line that names its user", testkit.Contains("device state", "anna"))
}

// Auto without a temperature asks the programme's temperature now; a
// value once shown is not claimed again.
func TestSetByAutoOnTheProgramme(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...)) // 21 °C at the fake Cube's 19:51
	for _, rf := range sbDevices {
		stateOf(t, r, "", rf, "manual", 17)
	}
	putAs(t, r, "", "/rooms/2/setpoint", `{"mode":"auto"}`)
	isBy(t, stateOf(t, r, "", 0x0a0204, "", 21), setByUser, "")
	// by hand, before the mode's report: not the request's
	isBy(t, stateOf(t, r, "", 0x0a0204, "", 18), "", "")
	isBy(t, stateOf(t, r, "", 0x0a0204, "", 21), "", "")
	// nor its mode, once the setpoint went elsewhere
	isBy(t, stateOf(t, r, "", 0x0a0204, "auto", 0), "", "")
	isBy(t, stateOf(t, r, "", 0x0a0205, "", 21), setByUser, "")
	isBy(t, stateOf(t, r, "", 0x0a0205, "auto", 0), setByUser, "")
	isBy(t, stateOf(t, r, "", 0x0a0205, "", 18), "", "")
	isBy(t, stateOf(t, r, "", 0x0a0205, "", 21), "", "")
}

// A temperature in auto, a preset's button, and a boost, which asks for
// the mode alone: the boost's end is not the request's.
func TestSetByPresetAndBoost(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	putAs(t, r, "", "/rooms/2/setpoint", `{"mode":"auto","temp":19}`)
	isBy(t, stateOf(t, r, "", 0x0a0204, "", 19), setByUser, "")
	putAs(t, r, "", "/rooms/2/setpoint", `{"mode":"boost"}`)
	isBy(t, stateOf(t, r, "", 0x0a0205, "boost", 0), setByUser, "")
	isBy(t, stateOf(t, r, "", 0x0a0205, "auto", 0), "", "")
}

// Of two users who asked for the same, the newer one is the source.
func TestSetByTheNewerUser(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	anna, ben := userToken(t, r.st, "anna", "owner"), userToken(t, r.st, "ben", "owner")
	putAs(t, r, anna, "/rooms/2/setpoint", `{"mode":"manual","temp":22}`)
	putAs(t, r, ben, "/rooms/2/setpoint", `{"mode":"manual","temp":22}`)
	isBy(t, stateOf(t, r, anna, 0x0a0204, "", 22), setByUser, "ben")
	isBy(t, stateOf(t, r, anna, 0x0a0204, "manual", 0), setByUser, "ben")
}

// A line the Cube discards asks nothing.
func TestSetByADiscardedLine(t *testing.T) {
	t.Parallel()
	var discard atomic.Bool
	r := byRig(t, sbDevices, withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool { return m.Type == 's' && discard.Load() }
	}))
	discard.Store(true)
	if code, out := do(t, r.ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"manual","temp":22}`); code == 200 {
		t.Fatalf("not discarded: %v", out)
	}
	isBy(t, stateOf(t, r, "", 0x0a0204, "manual", 22), "", "")
}

// A setpoint of a LAN proxy client is the proxy's, by its address, which
// its command's row names with what it asked.
func TestSetByAProxyClient(t *testing.T) {
	t.Parallel()
	for name, store := range map[string]bool{"with a store": true, "without one": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ports := &testkit.Ports{}
			addr := ports.Hold(t)
			opts := []startOpt{confirming(time.Hour, 0), withLog(slog.LevelDebug), listenOn(ports),
				editOptions(func(o *Options) { o.Proxy = []ProxyListener{{Addr: addr}} })}
			if store {
				opts = append(opts, stored())
			}
			r := startServer(t, opts...)
			deafen(r, sbDevices...)
			conn, reader := proxyClient(t, addr)
			m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 22, cube.ModeManual, cube.Until{})
			if err != nil {
				t.Fatal(err)
			}
			conn.Write([]byte(m.Wire()))
			for {
				reply, err := reader.Read()
				if err != nil {
					t.Fatal(err)
				}
				if reply.Type == 'S' {
					break
				}
			}
			ev := stateOf(t, r, "", 0x0a0205, "", 22)
			isBy(t, ev, setByProxy, "")
			if remote, _ := ev.Summary["remote"].(string); !strings.HasPrefix(remote, "127.0.0.1:") {
				t.Errorf("remote: %+v", ev.Summary)
			}
			r.log.HasNot(t, 0, "a state line with the address", testkit.Contains("device state", "remote="))
			if !store {
				if ev.Command != 0 {
					t.Errorf("command %d without a store", ev.Command)
				}
				return
			}
			c, ok, err := r.st.Command(t.Context(), ev.Command)
			req := string(c.Request)
			if err != nil || !ok || !strings.Contains(req, `"mode":"manual"`) || !strings.Contains(req, `"temp":22`) || !strings.Contains(req, `"room":2`) {
				t.Errorf("the command %d: %s %v", ev.Command, req, err)
			}
		})
	}
}

// The room check's own write is the server's.
func TestSetByTheRoomCheck(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	firstConnected(t, r.ts)
	r.s.resendRoom(t.Context(), r.rt, resend{room: 2, mode: cube.ModeManual, temp: 22})
	ev := stateOf(t, r, "", 0x0a0204, "", 22)
	isBy(t, ev, setByServer, "")
	if ev.Command != 0 || len(ev.Summary) != 0 {
		t.Errorf("the server's row: %+v", ev)
	}
}

// A room setpoint sent once more keeps its user and its command.
func TestSetByAfterAResend(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	token := userToken(t, r.st, "anna", "owner")
	putAs(t, r, token, "/rooms/2/setpoint", `{"mode":"manual","temp":22}`)
	first := stateOf(t, r, token, 0x0a0204, "", 22)
	stateOf(t, r, token, 0x0a0204, "manual", 0)
	for _, rf := range sbDevices {
		r.rt.asked.forget(rf) // the first send's record: only the re-send's can tell
	}
	r.dueNow(2)
	testkit.Eventually(t, "the re-send's record", func() bool {
		r.rt.asked.mu.Lock()
		defer r.rt.asked.mu.Unlock()
		return len(r.rt.asked.by[0x0a0205]) == 1
	})
	ev := stateOf(t, r, token, 0x0a0205, "", 22)
	isBy(t, ev, setByUser, "anna")
	if ev.Command != first.Command || ev.Command == 0 {
		t.Errorf("command %d, want %d", ev.Command, first.Command)
	}
}

// A restore's state, a copy's to a device moved into a room and the link
// that moves it say so.
func TestSetByViaRestorePlacementAndLink(t *testing.T) {
	t.Parallel()
	t.Run("restore", func(t *testing.T) {
		t.Parallel()
		r := byRig(t, sbDevices)
		firstConnected(t, r.ts)
		f := backupOf(t, r.ts)
		manual, temp := cube.ModeManual, 22.0
		for i := range f.Devices {
			if f.Devices[i].RFAddress == 0x0a0204 {
				f.Devices[i].State.Mode, f.Devices[i].State.Setpoint = manual, &temp
			}
		}
		hash := plan(t, r.ts, "?state", f)["plan"].(string)
		if code, out := postBackup(t, r.ts, restoreBase+"?state&plan="+hash, "application/json", marshal(t, f)); code != 202 {
			t.Fatalf("restore: %d %v", code, out)
		}
		testkit.Eventually(t, "the restore", func() bool {
			_, st := do(t, r.ts, "GET", restoreBase, "")
			return st["state"] == "done"
		})
		ev := stateOf(t, r, "", 0x0a0204, "", 22)
		isBy(t, ev, setByUser, "")
		if ev.Summary["via"] != viaRestore {
			t.Errorf("via %+v", ev.Summary)
		}
	})
	for name, c := range map[string]struct{ body, via string }{
		"placement": {`{"room_id":1}`, viaPlacement},
		"link":      {`{"room_id":1,"copy":false}`, viaLink},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := byRig(t, []cube.RFAddress{0x0a0204})
			for _, rf := range []cube.RFAddress{0x0a0201, 0x0a0202, 0x0a0203} {
				stateOf(t, r, "", rf, "manual", 22)
			}
			putAs(t, r, "", "/devices/0a0204", c.body)
			ev := stateOf(t, r, "", 0x0a0204, "manual", 22)
			isBy(t, ev, setByUser, "")
			if ev.Summary["via"] != c.via {
				t.Errorf("via %+v", ev.Summary)
			}
		})
	}
}

// A new setpoint equal to a preset or to the programme's temperature that
// a write changed is that write's, where the device stood at the old one.
func TestSetByAConfigurationWrite(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		path, body string
		old        func(t *testing.T, r *rig) float64
		new        float64
		via        string
	}{
		"a preset":    {"/config", `{"comfort_temp":24.5}`, comfortOf, 24.5, viaPreset},
		"a programme": {"/program", weekAt(23.5), func(*testing.T, *rig) float64 { return 21 }, 23.5, viaProgramme},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for _, at := range []bool{true, false} {
				r := byRig(t, sbDevices, radiatorDay(t, evening...))
				setpoint := c.old(t, r)
				if !at {
					setpoint = 18 // a hand change after it is no write's
				}
				autoAt(t, &rig{t: t, fc: r.fc, rt: r.rt}, 0x0a0204, setpoint)
				putAs(t, r, "", "/devices/0a0204"+c.path, c.body)
				ev := stateOf(t, r, "", 0x0a0204, "", c.new)
				if !at {
					isBy(t, ev, "", "")
					continue
				}
				isBy(t, ev, setByUser, "")
				if ev.Summary["via"] != c.via {
					t.Errorf("via %+v", ev.Summary)
				}
			}
		})
	}
}

// comfortOf is 0a0204's comfort temperature.
func comfortOf(t *testing.T, r *rig) float64 {
	t.Helper()
	c := r.rt.client.Snapshot().Config(0x0a0204)
	if c == nil || c.Thermostat == nil {
		t.Fatal("no C line of 0a0204")
	}
	return c.Thermostat.ComfortTemp
}

// weekAt is a week programme of temp all day, as a PUT takes it.
func weekAt(temp float64) string {
	var days []string
	for _, d := range []string{"saturday", "sunday", "monday", "tuesday", "wednesday", "thursday", "friday"} {
		days = append(days, strconv.Quote(d)+`:[{"temp":`+strconv.FormatFloat(temp, 'f', -1, 64)+`,"until":"24:00"}]`)
	}
	return "{" + strings.Join(days, ",") + "}"
}

// A programme's write moves a setpoint in auto alone.
func TestSetByAProgrammeInAutoAlone(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...))
	stateOf(t, r, "", 0x0a0204, "manual", 21)
	putAs(t, r, "", "/devices/0a0204/program", weekAt(23.5))
	isBy(t, stateOf(t, r, "", 0x0a0204, "", 23.5), "", "")
}

// An unchanged preset and an unchanged programme temperature ask nothing.
func TestSetByAnUnchangedValue(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices, radiatorDay(t, evening...))
	autoAt(t, &rig{t: t, fc: r.fc, rt: r.rt}, 0x0a0204, 21)
	c := r.rt.client.Snapshot().Config(0x0a0204).Thermostat
	unchanged := func(temp float64) []*ask {
		m, err := cube.CmdSetTemperatures(cube.Target{RFAddress: 0x0a0204}, cube.TemperatureSettings{Comfort: c.ComfortTemp,
			Eco: c.EcoTemp, Max: c.MaxSetpoint, Min: c.MinSetpoint, Offset: c.TempOffset, WindowOpen: c.WindowOpenTemp,
			WindowOpenMinutes: c.WindowOpenMins})
		if err != nil {
			t.Fatal(err)
		}
		autoAt(t, &rig{t: t, fc: r.fc, rt: r.rt}, 0x0a0204, temp)
		rc, err := cube.ParseRadioCommand(m.Data)
		if err != nil {
			t.Fatal(err)
		}
		return r.rt.asksOf(rc, 0x0a0204, askedBy{by: setByUser})
	}
	if asks := unchanged(c.ComfortTemp); len(asks) != 0 {
		t.Errorf("an unchanged preset: %+v", asks[0])
	}
	now, ok := r.rt.client.Snapshot().CubeClock(time.Now())
	if !ok {
		t.Fatal("no Cube clock")
	}
	lines, err := cube.CmdSetDayProgram(cube.Target{RFAddress: 0x0a0204}, cube.Weekday((int(now.Weekday())+1)%7), cube.DayProgram(evening))
	if err != nil {
		t.Fatal(err)
	}
	autoAt(t, &rig{t: t, fc: r.fc, rt: r.rt}, 0x0a0204, 21)
	for _, m := range lines {
		rc, err := cube.ParseRadioCommand(m.Data)
		if err != nil {
			t.Fatal(err)
		}
		if asks := r.rt.asksOf(rc, 0x0a0204, askedBy{by: setByUser}); len(asks) != 0 {
			t.Errorf("an unchanged programme: %+v", asks[0])
		}
	}
}

// A setpoint's request is the source before a preset's write of the same
// value, the mode's row too.
func TestSetByASetpointBeforeAPreset(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	anna, ben := userToken(t, r.st, "anna", "owner"), userToken(t, r.st, "ben", "owner")
	stateOf(t, r, anna, 0x0a0204, "", comfortOf(t, r))
	putAs(t, r, anna, "/devices/0a0204/setpoint", `{"mode":"manual","temp":24.5}`)
	putAs(t, r, ben, "/devices/0a0204/config", `{"comfort_temp":24.5}`)
	isBy(t, stateOf(t, r, anna, 0x0a0204, "", 24.5), setByUser, "anna")
	isBy(t, stateOf(t, r, anna, 0x0a0204, "manual", 0), setByUser, "anna")
}

// A request shown is over, a later one for the same value too: what is
// changed by hand after it has no source.
func TestSetByNothingAfterTheRequestIsShown(t *testing.T) {
	t.Parallel()
	for _, second := range []string{"anna", "ben"} {
		t.Run(second, func(t *testing.T) {
			t.Parallel()
			r := byRig(t, sbDevices)
			tokens := map[string]string{"anna": userToken(t, r.st, "anna", "owner"), "ben": userToken(t, r.st, "ben", "owner")}
			anna := tokens["anna"]
			const body = `{"mode":"manual","temp":22}`
			putAs(t, r, anna, "/rooms/2/setpoint", body)
			isBy(t, stateOf(t, r, anna, 0x0a0204, "", 22), setByUser, "anna")
			putAs(t, r, tokens[second], "/rooms/2/setpoint", body)
			isBy(t, stateOf(t, r, anna, 0x0a0204, "manual", 0), setByUser, "anna")
			if second == "ben" { // a change by hand and back between
				isBy(t, stateOf(t, r, anna, 0x0a0204, "", 18), "", "")
				isBy(t, stateOf(t, r, anna, 0x0a0204, "", 22), "", "")
			}
			isBy(t, stateOf(t, r, anna, 0x0a0204, "auto", 0), "", "")
			isBy(t, stateOf(t, r, anna, 0x0a0204, "manual", 0), "", "")
		})
	}
}

// A setpoint the device showed at the send is over once it goes
// elsewhere, its mode too; a claimed mode's once the setpoint does.
func TestSetByASetpointGoneElsewhere(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	autoAt(t, &rig{t: t, fc: r.fc, rt: r.rt}, 0x0a0204, 21.5)
	putAs(t, r, "", "/devices/0a0204/setpoint", `{"mode":"manual","temp":21.5}`)
	isBy(t, stateOf(t, r, "", 0x0a0204, "", 18), "", "")
	isBy(t, stateOf(t, r, "", 0x0a0204, "manual", 0), "", "")
	putAs(t, r, "", "/rooms/2/setpoint", `{"mode":"manual","temp":23}`)
	isBy(t, stateOf(t, r, "", 0x0a0205, "manual", 0), setByUser, "")
	isBy(t, stateOf(t, r, "", 0x0a0205, "", 18), "", "")
	isBy(t, stateOf(t, r, "", 0x0a0205, "", 23), "", "")
}

// Auto without a temperature asks the programme's temperature at the
// send: after a switch point the report is the programme's.
func TestSetByAutoAcrossASwitchPoint(t *testing.T) {
	t.Parallel()
	clockAt := func(hour, minute int) func() time.Time {
		return func() time.Time { return time.Date(2026, 1, 5, hour, minute, 0, 0, time.Local) }
	}
	r := byRig(t, sbDevices, radiatorDay(t, evening...), withFake(func(fc *fakecube.Server) { fc.SetClock(clockAt(19, 29)) }))
	stateOf(t, r, "", 0x0a0204, "manual", 18)
	putAs(t, r, "", "/rooms/2/setpoint", `{"mode":"auto"}`)
	r.fc.SetClock(clockAt(19, 31))
	regreeted(t, r.fc, r.rt)
	deafen(r, sbDevices...)
	isBy(t, stateOf(t, r, "", 0x0a0204, "", 21), "", "")
}

// A holiday's end is the request's only where it is the one asked.
func TestSetByAHolidaysEnd(t *testing.T) {
	t.Parallel()
	mode, temp := cube.ModeVacation, 19.0
	asked := cube.Until{Year: 2027, Month: 1, Day: 5, Minutes: 12 * 60}
	other := asked
	other.Day = 6
	changed := []string{fieldMode, fieldSetpoint, fieldUntil}
	for _, c := range []struct {
		until cube.Until
		user  int64
	}{{other, 0}, {asked, 1}} {
		r := &askedRecord{}
		r.add(1, &ask{askedBy: askedBy{by: setByUser, userID: 1}, mode: &mode, temp: &temp, until: &asked}, nil)
		who, _ := r.claim(1, changed, askedState{mode: mode, setpoint: &temp, until: &c.until})
		if who.userID != c.user {
			t.Errorf("until %+v: user %d, want %d", c.until, who.userID, c.user)
		}
	}
}

// A removed device's requests are forgotten.
func TestSetByForgetsARemovedDevice(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	putAs(t, r, "", "/rooms/2/setpoint", `{"mode":"manual","temp":22}`)
	kept := func() int {
		r.rt.asked.mu.Lock()
		defer r.rt.asked.mu.Unlock()
		return len(r.rt.asked.by[0x0a0206])
	}
	if kept() != 1 {
		t.Fatalf("%d kept", kept())
	}
	if code, out := do(t, r.ts, "DELETE", confirmBase+"/devices/0a0206", ""); code != 200 {
		t.Fatalf("delete: %d %v", code, out)
	}
	testkit.Eventually(t, "the removed device's record gone", func() bool { return kept() == 0 })
}

// A second request made while the first is on its way keeps its source,
// though it asks what the device shows at its send.
func TestSetByARequestBehindAnother(t *testing.T) {
	t.Parallel()
	type shows struct {
		mode     string
		setpoint float64
	}
	for name, c := range map[string]struct {
		before        shows
		first, second string
		between       bool // the first's setpoint is shown before the second is sent
		reports       []shows
	}{
		"up and back": {before: shows{"manual", 22}, first: `{"mode":"manual","temp":22.5}`, second: `{"mode":"manual","temp":22}`,
			reports: []shows{{"", 22.5}, {"", 22}}},
		"auto before the mode": {first: `{"mode":"manual","temp":22}`, second: `{"mode":"auto"}`, between: true,
			reports: []shows{{"manual", 0}, {"auto", 21}}},
		"manual then auto": {first: `{"mode":"manual","temp":22}`, second: `{"mode":"auto","temp":19}`,
			reports: []shows{{"", 22}, {"manual", 0}, {"", 19}, {"auto", 0}}},
		"auto then manual": {before: shows{"manual", 0}, first: `{"mode":"auto","temp":22}`, second: `{"mode":"manual","temp":19}`,
			reports: []shows{{"", 22}, {"auto", 0}, {"manual", 19}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := byRig(t, sbDevices, radiatorDay(t, evening...))
			anna := userToken(t, r.st, "anna", "owner")
			const rf = 0x0a0204
			if c.before != (shows{}) {
				stateOf(t, r, anna, rf, c.before.mode, c.before.setpoint)
			}
			putAs(t, r, anna, "/devices/0a0204/setpoint", c.first)
			if c.between {
				isBy(t, stateOf(t, r, anna, rf, "", 22), setByUser, "anna")
			}
			putAs(t, r, anna, "/devices/0a0204/setpoint", c.second)
			for _, s := range c.reports {
				isBy(t, stateOf(t, r, anna, rf, s.mode, s.setpoint), setByUser, "anna")
			}
		})
	}
}

// A restore of the server's store that the server goes on from forgets
// the requests: the rows they name may be gone.
func TestSetByForgottenOnARestore(t *testing.T) {
	t.Parallel()
	r, keyFile := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &made)
	temp := 22.0
	r.rt.asked.add(0x0a010a, &ask{askedBy: askedBy{by: setByUser, userID: 7, commandID: 7}, temp: &temp}, nil)
	body, _ := json.Marshal(map[string]any{"key_file": string(keyFile), "scopes": []string{"settings"}})
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+made.Backup.UUID+"/restore", "secret", string(body)); code != 200 {
		t.Fatalf("restore: %d %s", code, text)
	}
	r.rt.asked.mu.Lock()
	defer r.rt.asked.mu.Unlock()
	if len(r.rt.asked.by) != 0 {
		t.Errorf("kept after the restore: %v", r.rt.asked.by)
	}
}

// The record: a line sent and not answered stays and a discarded one is
// taken back, a request ages out, a device keeps only the newest, a
// value the device shows already is not asked, and a mode's report keeps
// the source that claimed the setpoint.
func TestSetByTheRecord(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Now())
	manual, t22 := cube.ModeManual, 22.0
	shows := askedState{mode: manual, setpoint: &t22}
	both := []string{fieldMode, fieldSetpoint}
	of := func(userID int64) *ask {
		return &ask{askedBy: askedBy{by: setByUser, userID: userID}, mode: &manual, temp: &t22}
	}
	claim := func(r *askedRecord, changed []string) int64 {
		who, _ := r.claim(1, changed, shows)
		return who.userID
	}
	r := &askedRecord{now: clock.Now}
	r.add(1, of(1), nil)
	clock.Add(askedKept)
	if got := claim(r, both); got != 1 {
		t.Errorf("within its time: user %d", got)
	}
	r.add(1, of(1), nil)
	clock.Add(askedKept + time.Second)
	if got := claim(r, both); got != 0 || len(r.by) != 0 {
		t.Errorf("past its time: user %d, %v", got, r.by)
	}
	for i := range askedPerDevice + 3 {
		r.add(1, of(int64(i+1)), nil)
	}
	if n := len(r.by[1]); n != askedPerDevice {
		t.Errorf("%d kept", n)
	}
	// A field the device showed already when the line was sent is not
	// claimed when it comes back to it.
	r = &askedRecord{now: clock.Now}
	already := of(1)
	already.shown = map[string]bool{fieldMode: true}
	r.add(1, already, nil)
	if got := claim(r, []string{fieldMode}); got != 0 {
		t.Errorf("a field shown already: user %d", got)
	}
	// The setpoint's row claims the older; a newer request then does not
	// take the mode's row from it.
	r = &askedRecord{now: clock.Now}
	r.add(1, of(1), nil)
	before := askedState{mode: cube.ModeAuto, setpoint: &t22} // the mode not reported yet
	if who, _ := r.claim(1, []string{fieldSetpoint}, before); who.userID != 1 {
		t.Errorf("the setpoint: user %d", who.userID)
	}
	newer := of(2)
	newer.shown = map[string]bool{fieldSetpoint: true}
	r.add(1, newer, nil)
	if got := claim(r, []string{fieldMode}); got != 1 {
		t.Errorf("the mode after it: user %d, want 1", got)
	}
}

// A request older than the one that claimed a change claims none any
// more: its value later is someone else's.
func TestSetByAnOlderRequestIsOver(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	putAs(t, r, "", "/rooms/2/setpoint", `{"mode":"manual","temp":22}`)
	putAs(t, r, "", "/rooms/2/setpoint", `{"mode":"manual","temp":23}`)
	isBy(t, stateOf(t, r, "", 0x0a0204, "", 23), setByUser, "")
	isBy(t, stateOf(t, r, "", 0x0a0204, "", 22), "", "")
}

// A line the Cube did not answer may have reached its devices and keeps
// its record; a discarded one and a device that shows it already have
// none.
func TestSetByWhatALineLeaves(t *testing.T) {
	t.Parallel()
	r := byRig(t, sbDevices)
	firstConnected(t, r.ts)
	line := func(temp float64, mode cube.Mode) cube.Message {
		m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, temp, mode, cube.Until{})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	kept := func() int {
		r.rt.asked.mu.Lock()
		defer r.rt.asked.mu.Unlock()
		return len(r.rt.asked.by[0x0a0205])
	}
	r.rt.onRadio(engine.Command{}, line(22, cube.ModeManual))(nil, errors.New("no reply"))
	if kept() != 1 {
		t.Errorf("unanswered: %d kept", kept())
	}
	r.rt.onRadio(engine.Command{}, line(23, cube.ModeManual))(&cube.SendResult{Discarded: true}, nil)
	if kept() != 1 {
		t.Errorf("discarded: %d kept", kept())
	}
	// A line that was never written asks nothing; an ErrNotConnected that
	// may have ended the wait for the reply keeps its record.
	_, unsent := cubelan.New(cubelan.Options{Addr: "192.0.2.1:62910"}).SendRadio(t.Context(), line(23, cube.ModeManual))
	r.rt.onRadio(engine.Command{}, line(23, cube.ModeManual))(nil, unsent)
	if kept() != 1 {
		t.Errorf("never written: %d kept", kept())
	}
	// A line for what the device shows asks nothing, unless an older one
	// still pending moves it away first.
	other := func() int {
		r.rt.asked.mu.Lock()
		defer r.rt.asked.mu.Unlock()
		return len(r.rt.asked.by[0x0a0201])
	}
	shown, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0201, RoomID: 1, Room: true}, 20, cube.ModeAuto, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	if done := r.rt.onRadio(engine.Command{}, shown); done != nil || other() != 0 {
		t.Errorf("shown already: %d kept", other())
	}
	r.rt.onRadio(engine.Command{}, line(20, cube.ModeAuto))
	if kept() != 2 {
		t.Errorf("back to what is shown: %d kept", kept())
	}
	// A line to one device of a room, its room not flagged, reaches the
	// others through their links.
	direct, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0204}, 24, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	r.rt.onRadio(engine.Command{}, direct)
	if kept() != 3 {
		t.Errorf("a device of a room: %d kept", kept())
	}
	r.rt.onRadio(engine.Command{}, line(22.5, cube.ModeManual))(nil, cubelan.ErrNotConnected)
	if kept() != 4 {
		t.Errorf("not connected while waiting: %d kept", kept())
	}
}

// A settings run sends its lines outside the request that started it: a
// setpoint its programme moves in auto is still the starter's, by the
// programme.
func TestSetByASettingsRun(t *testing.T) {
	t.Parallel()
	for name, restored := range map[string]bool{"the starter's": false, "after a restore of the server's store": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			setByASettingsRun(t, restored)
		})
	}
}

func setByASettingsRun(t *testing.T, restored bool) {
	t.Helper()
	// The ceiling holds the run until the test frees the budget.
	r := byRig(t, sbDevices, radiatorDay(t, evening...), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	token := userToken(t, r.st, "anna", "owner")
	autoAt(t, r, 0x0a0204, 21)
	body := changes([3]string{"2", "", `{"program":` + weekAt(23.5) + `}`})
	code, text := callAPI(t, r.ts, "POST", confirmBase+"/config/plan", token, body)
	var v configPlanView
	if code != 200 || json.Unmarshal([]byte(text), &v) != nil {
		t.Fatalf("plan: %d %s", code, text)
	}
	from := r.lines.Mark()
	if code, text := callAPI(t, r.ts, "POST", runPath+"?plan="+v.Plan, token, body); code != 202 {
		t.Fatalf("run: %d %s", code, text)
	}
	name, command := "anna", true
	if restored {
		r.s.forgetAsked()
		name, command = "", false
	}
	r.fc.SetDuty(0)
	r.fc.Drop() // the next greeting reports the free budget
	r.lines.AwaitN(t, from, "the week to the room", 7, cubewatch.Type('s'))
	ev := stateOf(t, r, token, 0x0a0204, "", 23.5)
	isBy(t, ev, setByUser, name)
	if (ev.Command != 0) != command || ev.Summary["via"] != viaProgramme {
		t.Errorf("command %d, %+v", ev.Command, ev.Summary)
	}
}

// A settings run resumed after a restart moves a setpoint for the user who
// started it; after a restore of the server's store for a user unnamed.
func TestSetByAResumedSettingsRun(t *testing.T) {
	t.Parallel()
	for name, restored := range map[string]bool{"the starter's": false, "after a restore of the server's store": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// The ceiling holds the run over the restart.
			r := byRig(t, sbDevices, radiatorDay(t, evening...), quick(nil), settled(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
			token := userToken(t, r.st, "anna", "owner")
			autoAt(t, r, 0x0a0204, 21)
			body := changes([3]string{"2", "", `{"program":` + weekAt(23.5) + `}`})
			code, text := callAPI(t, r.ts, "POST", confirmBase+"/config/plan", token, body)
			var v configPlanView
			if code != 200 || json.Unmarshal([]byte(text), &v) != nil {
				t.Fatalf("plan: %d %s", code, text)
			}
			if code, text := callAPI(t, r.ts, "POST", runPath+"?plan="+v.Plan, token, body); code != 202 {
				t.Fatalf("run: %d %s", code, text)
			}
			r.stop()
			want, command := "anna", true
			if restored {
				if _, err := storekit.Raw(t, r.st).Exec(`UPDATE config_runs SET real_user_id = NULL`); err != nil {
					t.Fatal(err)
				}
				want, command = "", false
			}
			from := r.lines.Mark()
			after := startedAgain(t, r, r.st, confirming(time.Hour, 0), settled(nil))
			r.fc.SetDuty(0)
			r.fc.Drop() // the next greeting reports the free budget
			after.lines = r.lines
			r.lines.AwaitN(t, from, "the week to the room", 7, cubewatch.Type('s'))
			ev := stateOf(t, after, token, 0x0a0204, "", 23.5)
			isBy(t, ev, setByUser, want)
			if (ev.Command != 0) != command {
				t.Errorf("command %d, %+v", ev.Command, ev.Summary)
			}
		})
	}
}
