// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// The copy of a room's settings and the re-sent configuration beside
// configuration writes still on their way (AP ConfigWrites v1.3, Blocks
// 3 to 5), and a restore's.

// configLinesSince are the s: lines since from that configWant reads: a
// copy sends its links and its 0x40 besides.
func configLinesSince(l *testkit.Watch[cube.Message], from testkit.Cursor) []cube.Message {
	var out []cube.Message
	for _, m := range l.Since(from, cubewatch.Type('s')) {
		if c, err := cube.ParseRadioCommand(m.Data); err == nil {
			if _, _, ok := configWant(c); ok {
				out = append(out, m)
			}
		}
	}
	return out
}

// putOnTheWay is a PUT that must answer 200.
func putOnTheWay(t *testing.T, r *rig, path, body string) {
	t.Helper()
	if code, out := do(t, r.ts, "PUT", confirmBase+path, body); code != 200 {
		t.Fatalf("PUT %s %s: %d %v", path, body, code, out)
	}
}

// wantSent checks the last value sent to rf of each field of want.
func wantSent(t *testing.T, got map[cube.RFAddress]map[string]any, rf cube.RFAddress, want map[string]any) {
	t.Helper()
	for f, v := range want {
		if !reflect.DeepEqual(got[rf][f], v) {
			t.Errorf("%s: %s left with %v, want %v", rf, f, got[rf][f], v)
		}
	}
}

// mondayBody is a day unlike the fixtures'.
const mondayBody = `{"monday":[{"temp":17.5,"until":"06:35"},{"temp":21.5,"until":"24:00"}]}`

// A device brought into a room while a change of the room's settings is
// on its way.
func TestCopyKeepsThePendingConfig(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, path, body string
		rf               cube.RFAddress // the device looked at
		want             map[string]any
	}{
		{"temperatures, the newcomer", "/rooms/1/config", `{"comfort_temp":23.5}`, newcomer, map[string]any{cfgComfort: 23.5}},
		{"temperatures, the member", "/rooms/1/config", `{"comfort_temp":23.5}`, 0x0a0202, map[string]any{cfgComfort: 23.5}},
		{"offset, the member", "/devices/0a0202/config", `{"temp_offset":1.5}`, 0x0a0202, map[string]any{cfgOffset: 1.5}},
		{"valve, the newcomer", "/rooms/1/config", `{"boost_minutes":10}`, newcomer, map[string]any{cfgBoostMins: 10}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startNewcomer(t, 0, nil, nil)
			t.Cleanup(r.fc.HoldApply())
			from := r.lines.Mark()
			putOnTheWay(t, r.rig, c.path, c.body)
			r.putNewcomer(1)
			wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), c.rf, c.want)
		})
	}
	t.Run("programme, the newcomer", func(t *testing.T) {
		t.Parallel()
		r := startNewcomer(t, 0, nil, nil)
		t.Cleanup(r.fc.HoldApply())
		from := r.lines.Mark()
		putOnTheWay(t, r.rig, "/rooms/1/program", mondayBody)
		day := sentConfig(t, configLinesSince(r.lines, from))
		var set any
		for _, fields := range day {
			set = fields["program.monday"]
		}
		if set == nil {
			t.Fatalf("no Monday sent: %v", day)
		}
		from = r.lines.Mark()
		r.putNewcomer(1)
		wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), newcomer, map[string]any{"program.monday": set})
	})
}

// The other way round: a change to the device just brought in, whose
// copied settings are on their way.
func TestConfigWriteKeepsTheCopy(t *testing.T) {
	t.Parallel()
	r := startNewcomer(t, 0, nil, nil)
	t.Cleanup(r.fc.HoldApply())
	from := r.lines.Mark()
	r.putNewcomer(1)
	copied := sentConfig(t, configLinesSince(r.lines, from))[newcomer]
	shows := r.rt.client.Snapshot().Config(newcomer).Wall
	if copied[cfgComfort] == shows.ComfortTemp && copied[cfgEco] == shows.EcoTemp && copied[cfgMin] == shows.MinSetpoint {
		t.Fatal("the copy changed no temperature: the test shows nothing")
	}
	from = r.lines.Mark()
	putOnTheWay(t, r.rig, "/devices/0a0201/config", `{"temp_offset":1.5}`)
	wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), newcomer,
		map[string]any{cfgComfort: copied[cfgComfort], cfgEco: copied[cfgEco], cfgMin: copied[cfgMin], cfgMax: copied[cfgMax], cfgOffset: 1.5})
}

// startResend is a Cube with copyNew in room 1 beside three others.
func startResend(t *testing.T, opts ...startOpt) *rig {
	t.Helper()
	return startServer(t, append([]startOpt{repairing(), withFake(func(fc *fakecube.Server) { withRoom1Thermostats(t, fc.Greeting, true) })}, opts...)...)
}

const resendPath = "/devices/0a0b0c/repair/config"

// A configuration re-sent while a change of the room's or of the
// device's own settings is on its way.
func TestResendKeepsThePendingConfig(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, path, body string
		want             map[string]any
	}{
		{"the room's", "/rooms/1/config", `{"comfort_temp":23.5}`, map[string]any{cfgComfort: 23.5}},
		{"its own offset", "/devices/0a0b0c/config", `{"temp_offset":1.5}`, map[string]any{cfgOffset: 1.5}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startResend(t)
			t.Cleanup(r.fc.HoldApply())
			from := r.lines.Mark()
			putOnTheWay(t, r, c.path, c.body)
			if _, code, out := runRepairOf(t, r.ts, confirmBase+resendPath, ""); code != 200 {
				t.Fatalf("the repair: %d %v", code, out)
			}
			wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), copyNew, c.want)
		})
	}
}

// The other way round: a change made while the re-sent configuration is
// on its way.
func TestConfigWriteKeepsTheResent(t *testing.T) {
	t.Parallel()
	r := startResend(t)
	t.Cleanup(r.fc.HoldApply())
	from := r.lines.Mark()
	if _, code, out := runRepairOf(t, r.ts, confirmBase+resendPath, ""); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	sent := sentConfig(t, configLinesSince(r.lines, from))[copyNew]
	if shows := r.rt.client.Snapshot().Config(copyNew).Thermostat; sent[cfgComfort] == shows.ComfortTemp {
		t.Fatalf("the repair changed no comfort temperature: %v", sent)
	}
	from = r.lines.Mark()
	putOnTheWay(t, r, "/devices/0a0b0c/config", `{"temp_offset":1.5}`)
	wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), copyNew, map[string]any{cfgComfort: sent[cfgComfort], cfgOffset: 1.5})
}

// A change replaces what a repair sent before it: where the change is not
// confirmed, the next one starts from what the device shows (D3-A), not
// from the repair's values.
func TestConfigWriteReplacesTheResent(t *testing.T) {
	t.Parallel()
	r := startResend(t, editOptions(func(o *Options) {
		o.PollInterval, o.FollowUpDelays, o.FollowUpReconnectGap = 50*time.Millisecond, shortFollow, time.Hour
	}))
	r.fc.SetDeaf(copyNew, true)
	shows := r.rt.client.Snapshot().Config(copyNew).Thermostat.ComfortTemp
	if _, code, out := runRepairOf(t, r.ts, confirmBase+resendPath, ""); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	putOnTheWay(t, r, "/devices/0a0b0c/config", `{"comfort_temp":23.5}`)
	waitUnconfirmed(t, r.ts, "not_confirmed")
	from := r.lines.Mark()
	putOnTheWay(t, r, "/devices/0a0b0c/config", `{"eco_temp":15.5}`)
	wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), copyNew, map[string]any{cfgComfort: shows, cfgEco: 15.5})
}

// A week programme waits for the configuration write before it, as every
// other does, and is not sent where its time ends first.
func TestProgramWaitsItsTurn(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/rooms/2/program", "/devices/0a0204/program"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, confirming(time.Hour, 0, time.Hour))
			unlock, err := r.rt.lockConfig(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			from := r.lines.Mark()
			if rec := putUntil(t, r, testkit.Scale(100*time.Millisecond), confirmBase+path, mondayBody); rec.Code != 502 {
				t.Fatalf("behind another write: %d %s", rec.Code, rec.Body)
			}
			if got := r.lines.Since(from, cubewatch.Type('s')); len(got) != 0 {
				t.Fatalf("sent %v", cubewatch.Strings(got))
			}
			unlock()
			putOnTheWay(t, r, path, mondayBody)
		})
	}
}

// openConfig are the fields rf has not shown of the configuration writes
// reported on, those not confirmed included.
func openConfig(rt *runtime, rf cube.RFAddress) []string {
	c := &rt.confirms
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for _, w := range c.writes {
		if w.byConfig {
			out = append(out, w.open[rf]...)
		}
	}
	return out
}

// repairFollowed is a repair's Cube that applies the writes it takes,
// their C lines re-read after delays.
func repairFollowed(delays ...time.Duration) startOpt {
	return func(c *startConfig) {
		withFake(func(fc *fakecube.Server) { fc.Apply = true })(c)
		editOptions(func(o *Options) {
			o.PollInterval, o.FollowUpDelays, o.FollowUpReconnectGap = 50*time.Millisecond, delays, time.Hour
		})(c)
	}
}

// often re-reads a C line for a minute.
func often() []time.Duration { return slices.Repeat([]time.Duration{50 * time.Millisecond}, 1200) }

// A repair over a device's own change still on its way: once the device
// shows the repair's value, the change is done with, and the next write
// carries the repair's value.
func TestRepairReplacesThePendingConfig(t *testing.T) {
	t.Parallel()
	r := startResend(t, repairFollowed(often()...))
	release := r.fc.HoldApply()
	putOnTheWay(t, r, "/devices/0a0b0c/config", `{"comfort_temp":23.5}`)
	from := r.lines.Mark()
	if _, code, out := runRepairOf(t, r.ts, confirmBase+resendPath, ""); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	sent := sentConfig(t, configLinesSince(r.lines, from))[copyNew]
	if sent[cfgComfort] == 23.5 {
		t.Fatal("the repair sent the change's own comfort temperature: the test shows nothing")
	}
	release()
	testkit.Eventually(t, "the repair in the C line", func() bool {
		return r.rt.client.Snapshot().Config(copyNew).Thermostat.ComfortTemp == sent[cfgComfort]
	})
	testkit.Eventually(t, "the replaced change done with", func() bool { return len(openConfig(r.rt, copyNew)) == 0 })
	from = r.lines.Mark()
	putOnTheWay(t, r, "/devices/0a0b0c/config", `{"temp_offset":1.5}`)
	wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), copyNew, map[string]any{cfgComfort: sent[cfgComfort], cfgOffset: 1.5})
}

// A change reported not confirmed stays so over a repair the device does
// not take either, and is done with once the device shows the repair's
// value.
func TestRepairEndsTheUnconfirmedOnceTaken(t *testing.T) {
	t.Parallel()
	r := startResend(t, repairFollowed(shortFollow...))
	r.fc.SetDeaf(copyNew, true)
	putOnTheWay(t, r, "/devices/0a0b0c/config", `{"comfort_temp":23.5}`)
	waitUnconfirmed(t, r.ts, "not_confirmed")
	followed := func() {
		t.Helper()
		if _, code, out := runRepairOf(t, r.ts, confirmBase+resendPath, ""); code != 200 {
			t.Fatalf("the repair: %d %v", code, out)
		}
		testkit.Eventually(t, "the follow-up's end", func() bool {
			r.rt.follow.mu.Lock()
			defer r.rt.follow.mu.Unlock()
			return len(r.rt.follow.devices) == 0
		})
	}
	followed()
	if got := openConfig(r.rt, copyNew); !slices.Equal(got, []string{cfgComfort}) {
		t.Fatalf("after a repair not taken: not confirmed %v, want the comfort temperature", got)
	}
	r.rt.confirms.mu.Lock()
	r.rt.confirms.sent = nil // as after pendingTimeout: the repair has something to send again
	r.rt.confirms.mu.Unlock()
	r.fc.SetDeaf(copyNew, false)
	followed()
	if got := r.rt.client.Snapshot().Config(copyNew).Thermostat.ComfortTemp; got != 22 {
		t.Fatalf("the repair not taken: the device shows %v", got)
	}
	if c := r.rt.roomConfirmation(1); c != nil {
		t.Fatalf("after the repair was taken: still reported %+v", *c)
	}
}

// A copy that carries a change still on its way leaves it reported: it is
// confirmed, or not, as without the copy.
func TestCopyLeavesTheSameChangeReported(t *testing.T) {
	t.Parallel()
	r := startNewcomer(t, 0, nil, nil)
	t.Cleanup(r.fc.HoldApply())
	putOnTheWay(t, r.rig, "/rooms/1/config", `{"comfort_temp":23.5}`)
	r.putNewcomer(1)
	if got := openConfig(r.rt, 0x0a0202); !slices.Contains(got, cfgComfort) {
		t.Fatalf("on its way after the copy: %v, want the comfort temperature", got)
	}
}

// A day written with more points than one radiogram holds, then with
// fewer: nothing of the first's second part is left.
func TestShortDayReplacesALongOne(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0, time.Hour))
	t.Cleanup(r.fc.HoldApply())
	const dev, path = 0x0a0204, "/devices/0a0204/program"
	putOnTheWay(t, r, path, `{"monday":[{"temp":17,"until":"02:00"},{"temp":18,"until":"04:00"},{"temp":19,"until":"06:00"},{"temp":20,"until":"08:00"},{"temp":21,"until":"10:00"},{"temp":20,"until":"12:00"},{"temp":19,"until":"14:00"},{"temp":18,"until":"16:00"},{"temp":17,"until":"24:00"}]}`)
	if got := r.rt.written(dev).Thermostat.WeekProgram[cube.Monday]; len(got) != 9 {
		t.Fatalf("the long day: %v", got)
	}
	putOnTheWay(t, r, path, mondayBody)
	if got := r.rt.written(dev).Thermostat.WeekProgram[cube.Monday]; len(got) != 2 {
		t.Errorf("the short day after it: %v", got)
	}
	if got := openConfig(r.rt, dev); !slices.Equal(got, []string{"program.monday"}) {
		t.Errorf("on its way: %v, want the short day alone", got)
	}
}

const restoredDev, restoredPath = cube.RFAddress(0x0a010d), "/devices/0a010d/config"

// unread re-reads no C line within a test.
var unread = editOptions(func(o *Options) {
	o.FollowUpDelays, o.FollowUpReconnectGap = []time.Duration{time.Hour}, time.Hour
})

// restore sends f and waits for its end; it returns the plan's steps.
func restore(t *testing.T, r *rig, f *backup.File) int {
	t.Helper()
	p := plan(t, r.ts, "?skip=clock", f)
	n := len(p["steps"].([]any))
	if code, out := postBackup(t, r.ts, restoreBase+"?skip=clock&plan="+p["plan"].(string), "application/json", marshal(t, f)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	testkit.Eventually(t, "the restore", func() bool {
		_, st := do(t, r.ts, "GET", restoreBase, "")
		return st["state"] == "done"
	})
	return n
}

// A restore while a change is on its way: the backup's value is sent,
// though the C line shows it still, and the next write keeps it.
func TestRestoreReplacesThePendingConfig(t *testing.T) {
	t.Parallel()
	r := startServer(t, unread)
	f := backupOf(t, r.ts)
	d, _ := f.Device(restoredDev)
	comfort, monday := d.Thermostat.ComfortTemp, d.Thermostat.WeekProgram[cube.Monday]
	t.Cleanup(r.fc.HoldApply())
	putOnTheWay(t, r, restoredPath, `{"comfort_temp":23.5}`)
	putOnTheWay(t, r, "/devices/0a010d/program", mondayBody)
	from := r.lines.Mark()
	if n := restore(t, r, f); n != 1 {
		t.Errorf("the restore has %d steps, want the device's", n)
	}
	wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), restoredDev, map[string]any{cfgComfort: comfort})
	from = r.lines.Mark()
	putOnTheWay(t, r, restoredPath, `{"temp_offset":1.5}`)
	wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), restoredDev, map[string]any{cfgComfort: comfort, cfgOffset: 1.5})
	if got := r.rt.written(restoredDev).Thermostat.WeekProgram[cube.Monday]; !slices.Equal(got, monday) {
		t.Errorf("Monday after the restore: %v, want the backup's %v", got, monday)
	}
}

// A write soon after a restore keeps what the restore sent.
func TestConfigWriteKeepsTheRestored(t *testing.T) {
	t.Parallel()
	r := startServer(t, unread)
	t.Cleanup(r.fc.HoldApply())
	restore(t, r, backupWithEco(backupOf(t, r.ts), 17))
	from := r.lines.Mark()
	putOnTheWay(t, r, restoredPath, `{"comfort_temp":23.5}`)
	wantSent(t, sentConfig(t, configLinesSince(r.lines, from)), restoredDev, map[string]any{cfgEco: 17.0, cfgComfort: 23.5})
}

// A restore's step waits for the configuration write under way.
func TestRestoreWaitsItsTurn(t *testing.T) {
	t.Parallel()
	// The run is held before its first step, so that the write's lock is
	// taken after the restore is registered.
	var gate testkit.Gate
	release := gate.Hold()
	t.Cleanup(release)
	r := startServer(t, unread, runTimesFor(func(o *runTimes) {
		o.crash = func(at string) {
			if at == "kept" {
				gate.Pass()
			}
		}
	}))
	f := backupWithEco(backupOf(t, r.ts), 17)
	from := r.lines.Mark()
	p := plan(t, r.ts, "?skip=clock", f)
	if code, out := postBackup(t, r.ts, restoreBase+"?skip=clock&plan="+p["plan"].(string), "application/json", marshal(t, f)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	unlock, err := r.rt.lockConfig(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	release()
	time.Sleep(testkit.Scale(200 * time.Millisecond))
	if got := configLinesSince(r.lines, from); len(got) != 0 {
		t.Errorf("sent under another write's lock: %v", got)
	}
	unlock()
	testkit.Eventually(t, "the restore", func() bool { return len(configLinesSince(r.lines, from)) == 1 })
}
