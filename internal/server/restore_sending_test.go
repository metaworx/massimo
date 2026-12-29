package server

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// crowded adds n radiator thermostats (RT) to the rooms fixture's room 2.
func crowded(n int) startOpt {
	return func(c *startConfig) {
		rooms()(c)
		raw := rawConfig(c.t, c.greeting, 0x0a0204)
		var lines []cube.Message
		for i := range n {
			rf := cube.RFAddress(0x0a0300 + i)
			serial := fmt.Sprintf("MEQ%07d", 300+i)
			lines = append(lines, configLine(raw, rf, 2, serial))
			listIn(c.t, c.greeting, rf, cube.DeviceRadiatorThermostat, serial, 2)
		}
		last := len(c.greeting) - 1
		c.greeting = append(c.greeting[:last:last], append(lines, c.greeting[last])...)
	}
}

// withState is f with each of devices set to hold temp by hand.
func withState(f *backup.File, temp float64, devices ...cube.RFAddress) *backup.File {
	for i := range f.Devices {
		if d := &f.Devices[i]; slices.Contains(devices, d.RFAddress) {
			d.State.Mode, d.State.Setpoint, d.State.Until = cube.ModeManual, &temp, nil
		}
	}
	return f
}

// radioCommands are the commands of the radio lines the fake took since
// from, in their order.
func radioCommands(r *rig, from testkit.Cursor) []byte {
	var out []byte
	for _, m := range r.lines.Since(from, cubewatch.Type('s')) {
		if rc, err := cube.ParseRadioCommand(m.Data); err == nil {
			out = append(out, rc.Command)
		}
	}
	return out
}

func count(commands []byte, want byte) int {
	n := 0
	for _, c := range commands {
		if c == want {
			n++
		}
	}
	return n
}

// replyWait has the server give up on a Cube's reply after d.
func replyWait(d time.Duration) startOpt {
	return editOptions(func(o *Options) {
		o.cubeOptions = func(c *cubelan.Options) { c.ReplyTimeout = testkit.Scale(d) }
	})
}

// muted leaves unanswered what pick picks, while on.
func muted(on *atomic.Bool, pick func(cube.Message) bool) startOpt {
	return withFake(func(fc *fakecube.Server) {
		fc.MuteIf = func(m cube.Message) bool { return on.Load() && pick(m) }
	})
}

func radio(command byte) func(cube.Message) bool {
	return func(m cube.Message) bool {
		if m.Type != 's' {
			return false
		}
		rc, err := cube.ParseRadioCommand(m.Data)
		return err == nil && rc.Command == command
	}
}

func stepsOf(st map[string]any) []map[string]any {
	var out []map[string]any
	list, _ := st["steps"].([]any)
	for _, v := range list {
		out = append(out, v.(map[string]any))
	}
	return out
}

// A move whose links do not fit the Cube's memory slots fails before the
// device leaves its room.
func TestRestoreMoveWithTooManySlots(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, short, crowded(20))
	from := r.lines.Mark()
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	st := restoreOver(t, r, restoreFailed)
	steps := stepsOf(st)
	if got := stepStates(st); !slices.Equal(got, []string{unitFailed + "/" + stepSlots}) || steps[0]["result"].(map[string]any)["code"] != "restore_move_slots" {
		t.Errorf("%v %v", got, steps)
	}
	if sent := radioCommands(r, from); len(sent) != 0 {
		t.Errorf("sent %v", sent)
	}
	wantRooms(t, r, map[cube.RFAddress]uint8{moved: 1})
}

// A move that does not fit under the ceiling waits with both halves ahead
// of it, and nothing of a later phase goes meanwhile; then the names, the
// move, the device and the state go, in this order.
func TestRestoreMoveOverTheCeilingHoldsLaterPhases(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, short, crowded(10), duty(50))
	f := movedTo(backupOf(t, r.ts), moved, 2)
	f = withState(withEcoOf(f, 0x0a0204, 17), 18, 0x0a0201, 0x0a0203)
	for i := range f.Devices {
		if f.Devices[i].RFAddress == 0x0a0203 {
			f.Devices[i].Name = "Heizung Wohnen Neu"
		}
	}
	from := r.lines.Mark()
	restoreStarts(t, r, "state", f)
	restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == "budget" })
	r.lines.Await(t, from, "the names", cubewatch.Type('m'))
	// Some more turns of the run, each of which could send.
	time.Sleep(testkit.Scale(300 * time.Millisecond))
	if sent := radioCommands(r, from); len(sent) != 0 {
		t.Fatalf("sent over the ceiling or ahead of the move: %v", sent)
	}
	r.fc.SetDuty(0)
	restoreShows(t, r, "over", func(st map[string]any) bool { return st["state"] != "running" })
	sent := radioCommands(r, from)
	joined := slices.Index(sent, cube.RFSetGroupAddress)
	device, state := slices.Index(sent, cube.RFSetTemperatures), slices.Index(sent, cube.RFSetTemperature)
	if joined < 0 || device < joined || state < device {
		t.Errorf("order %v", sent)
	}
}

// No step begins while one of an earlier phase is to be sent, one that
// is only waiting to be read included.
func TestRestorePhaseOrderPastACutMove(t *testing.T) {
	t.Parallel()
	var on atomic.Bool
	on.Store(true)
	// One line of the join gets no reply, on a connection that stays.
	r := restoreRig(t, func(o *runTimes) {
		short(o)
		o.answer = testkit.Scale(500 * time.Millisecond)
	}, replyWait(300*time.Millisecond), muted(&on, func(m cube.Message) bool {
		return radio(cube.RFAddLinkPartner)(m) && on.CompareAndSwap(true, false)
	}))
	from := r.lines.Mark()
	restoreStarts(t, r, "", withEcoOf(movedTo(backupOf(t, r.ts), moved, 2), 0x0a0204, 17))
	restoreOver(t, r, restoreDone)
	sent := radioCommands(r, from)
	if device, joined := slices.Index(sent, cube.RFSetTemperatures), slices.Index(sent, cube.RFSetGroupAddress); joined < 0 || device < joined {
		t.Errorf("order %v", sent)
	}
}

// Once the leave was accepted the join goes, whatever the budget says and
// however long it waits in the queue.
func TestRestoreJoinPastCeilingAndWithdrawal(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, func(o *runTimes) {
		short(o)
		o.held = 100 * time.Millisecond
	}, editOptions(func(o *Options) { o.Queue.DutyWait = 300 * time.Millisecond }))
	var on atomic.Bool
	on.Store(true)
	r.fc.OnReceive(func(m cube.Message) {
		if radio(cube.RFRemoveGroup)(m) && on.CompareAndSwap(true, false) {
			r.fc.SetDuty(100)
		}
	})
	from := r.lines.Mark()
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	testkit.Eventually(t, "the leave", func() bool { return !on.Load() })
	// Longer than the withdrawal and than the queue's first hold.
	time.Sleep(testkit.Scale(time.Second))
	r.fc.SetDuty(0)
	restoreOver(t, r, restoreDone)
	// No line of the move went twice.
	twice := map[string]bool{}
	for _, m := range r.lines.Since(from, cubewatch.Type('s')) {
		if twice[m.Data] {
			t.Errorf("sent twice: %v", radioCommands(r, from))
			break
		}
		twice[m.Data] = true
	}
	wantRooms(t, r, map[cube.RFAddress]uint8{moved: 2})
}

// killedTwice starts the restore of what f makes of the backup, kills the
// server at first and, started again, at second, and starts it a third
// time.
func killedTwice(t *testing.T, first, second, query string, f func(*backup.File) *backup.File, opts ...startOpt) (*rig, testkit.Cursor) {
	t.Helper()
	k, crash := killAt(t, first)
	r := startServer(t, append([]startOpt{rooms(), stored(), settled(func(o *runTimes) { short(o); crash(o) })}, opts...)...)
	k.st = r.st
	from := r.lines.Mark()
	file := f(backupOf(t, r.ts))
	p := plan(t, r.ts, query, file)
	q := "?plan=" + p["plan"].(string)
	if query != "" {
		q = query + "&plan=" + p["plan"].(string)
	}
	if code, out := postBackup(t, r.ts, restoreBase+q, "application/json", marshal(t, file)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	st := k.kill(r)
	if second == "" {
		return startedAgain(t, r, st, settled(short)), from
	}
	k2, crash2 := killAt(t, second)
	k2.st = st
	again := startedAgain(t, r, st, settled(func(o *runTimes) { short(o); crash2(o) }))
	st = k2.kill(again)
	return startedAgain(t, r, st, settled(short)), from
}

// A device step cut off and sent once more after a restart is not sent a
// third time after another.
func TestRestoreDeviceSentAgainOnceAfterRestarts(t *testing.T) {
	t.Parallel()
	var on atomic.Bool
	on.Store(true)
	k, crash := killAt(t, "replied")
	r := startServer(t, rooms(), stored(), settled(func(o *runTimes) { short(o); crash(o) }))
	k.st = r.st
	t.Cleanup(r.fc.HoldApply()) // the device never shows it
	cutting(r, cube.RFSetTemperatures, &on)
	from := r.lines.Mark()
	restoreStarts(t, r, "", withEcoOf(backupOf(t, r.ts), moved, 17))
	st := k.kill(r)
	k2, crash2 := killAt(t, "replied")
	k2.st = st
	again := startedAgain(t, r, st, settled(func(o *runTimes) { short(o); crash2(o) }))
	st = k2.kill(again)
	third := startedAgain(t, r, st, settled(short))
	over := restoreOver(t, third, restoreFailed)
	if got, sent := stepStates(over), radioCommands(r, from); !slices.Equal(got, []string{unitUnknown + "/" + stepRestart}) || len(sent) != 2 {
		t.Errorf("%v, sent %v", got, sent)
	}
}

// A state step and a clock step that a kill left as being sent are read
// and, where still due, sent after the restart; the clock also after a
// second one, the state not.
func TestRestoreResumesStateAndClock(t *testing.T) {
	t.Parallel()
	state := func(f *backup.File) *backup.File { return withState(f, 18, 0x0a0204, 0x0a0205, 0x0a0206) }
	clock := func(f *backup.File) *backup.File {
		f.NTP = []string{"ntp.example.org"}
		return f
	}
	t.Run("state", func(t *testing.T) {
		t.Parallel()
		r, from := killedTwice(t, "sending", "", "?skip=clock&state=true", state)
		restoreOver(t, r, restoreDone)
		if sent := radioCommands(r, from); count(sent, cube.RFSetTemperature) != 1 {
			t.Errorf("sent %v", sent)
		}
	})
	t.Run("state twice", func(t *testing.T) {
		t.Parallel()
		r, from := killedTwice(t, "sending", "sending", "?skip=clock&state=true", state)
		st := restoreOver(t, r, restoreFailed)
		if got, sent := stepStates(st), radioCommands(r, from); !slices.Equal(got, []string{unitUnknown + "/" + stepRestart}) || len(sent) != 0 {
			t.Errorf("%v, sent %v", got, sent)
		}
	})
	t.Run("clock twice", func(t *testing.T) {
		t.Parallel()
		r, from := killedTwice(t, "sending", "sending", "", clock)
		st := restoreOver(t, r, restoreDone)
		writes := r.lines.Since(from, func(m cube.Message) bool { return m.Type == 'f' && m.Data != "" })
		if got := stepStates(st); !slices.Equal(got, []string{unitConfirmed}) || len(writes) != 1 {
			t.Errorf("%v, sent %v", got, writes)
		}
	})
}

// A retry of a step that was sent and is not shown yet waits out its
// confirmation before it sends it again.
func TestRestoreRetryWaitsForTheConfirmation(t *testing.T) {
	t.Parallel()
	confirm := testkit.Scale(3 * time.Second)
	r := restoreRig(t, func(o *runTimes) {
		short(o)
		o.confirm = confirm
	})
	t.Cleanup(r.fc.HoldApply())
	from := r.lines.Mark()
	began := time.Now()
	id := restoreStarts(t, r, "", withEcoOf(backupOf(t, r.ts), moved, 17))
	restoreShows(t, r, "sent", func(st map[string]any) bool { return slices.Equal(stepStates(st), []string{unitSent}) })
	// The run is over while the step is still being confirmed.
	st := restoreOver(t, r, restoreDone)
	if got := stepStates(st); !slices.Equal(got, []string{unitSent}) {
		t.Fatalf("at the end: %v", got)
	}
	if code, out := retry(t, r, id); code != 202 {
		t.Fatalf("retry: %d %v", code, out)
	}
	if !testkit.Within(testkit.Scale(15*time.Second), func() bool { return len(radioCommands(r, from)) > 1 }) {
		t.Fatal("never sent again")
	}
	if d := time.Since(began); d < confirm {
		t.Errorf("sent again after %v, before the %v of its confirmation", d, confirm)
	}
}

// A state step waits while a setpoint for its room is in the queue.
func TestRestoreStateWaitsForAQueuedSetpoint(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	// No withdrawal ends the wait: it is the step's own.
	r := restoreRig(t, func(o *runTimes) { short(o); times(o); o.held = time.Hour })
	until := 22.0
	setpoint := func(rf cube.RFAddress, room uint8) []cube.Message {
		cmd, err := backup.StateCommand(rf, room, withState(backupOf(t, r.ts), until, rf).Devices[deviceAt(t, backupOf(t, r.ts), rf)].State)
		if err != nil {
			t.Fatal(err)
		}
		return cmd.Lines
	}
	first, queued := setpoint(0x0a0201, 1), setpoint(0x0a0204, 2)
	from := r.lines.Mark()
	restoreStarts(t, r, "state", withState(backupOf(t, r.ts), 18, 0x0a0204, 0x0a0205, 0x0a0206))
	// The queue is kept at a command that is given up in the end.
	gate := &testkit.Gate{}
	open := gate.Hold()
	t.Cleanup(open)
	var at atomic.Bool
	r.rt.queue.Enqueue(engine.Command{Lines: first, Wanted: func() bool {
		at.Store(true)
		gate.Pass()
		return false
	}})
	testkit.Eventually(t, "the queue held", at.Load)
	r.rt.queue.Enqueue(engine.Command{Lines: queued})
	release()
	restoreShows(t, r, "the wait for the queue", func(st map[string]any) bool { return st["waiting"] == whyQueue })
	if sent := radioCommands(r, from); len(sent) != 0 {
		t.Errorf("sent beside the queued setpoint: %v", sent)
	}
	open()
	restoreOver(t, r, restoreDone)
}

func deviceAt(t *testing.T, f *backup.File, rf cube.RFAddress) int {
	t.Helper()
	i := slices.IndexFunc(f.Devices, func(d backup.Device) bool { return d.RFAddress == rf })
	if i < 0 {
		t.Fatalf("no device %s", rf)
	}
	return i
}

// A Cube that stays connected and answers nothing counts as not
// reachable: the restore ends once that has lasted.
func TestRestoreEndsForAMuteCube(t *testing.T) {
	t.Parallel()
	var on atomic.Bool
	times, release := held(t)
	r := restoreRig(t, func(o *runTimes) {
		short(o)
		times(o)
		o.idle = testkit.Scale(2 * time.Second)
	}, replyWait(200*time.Millisecond), muted(&on, func(m cube.Message) bool { return m.Type == 'm' }))
	f := backupOf(t, r.ts)
	f.Devices[deviceAt(t, f, moved)].Name = "Heizung Wohnen Neu"
	restoreStarts(t, r, "", f)
	on.Store(true)
	release()
	st := restoreOver(t, r, restoreFailed)
	if st["why"] != whyIdle {
		t.Errorf("%v", st)
	}
}

// A names step that fails ends the restore: no move follows it.
func TestRestoreFailedNamesEndsTheRun(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	r := restoreRig(t, func(o *runTimes) { short(o); times(o) }, withFake(func(fc *fakecube.Server) {
		withMetadata(t, fc.Greeting, func(md *cube.Metadata) {
			md.Devices = slices.DeleteFunc(md.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == 0x0a0203 })
		})
	}))
	f := movedTo(backupOf(t, r.ts), moved, 2)
	f.Devices[deviceAt(t, f, 0x0a0203)].Name = "Heizung Wohnen Neu"
	f.Devices[deviceAt(t, f, 0x0a0203)].Serial = "MEQ0000203"
	from := r.lines.Mark()
	restoreStarts(t, r, "", f)
	// The list is full by then: the name of one more does not fit.
	md := *r.rt.client.Snapshot().Metadata()
	md.Devices = slices.Clone(md.Devices)
	for i := len(md.Devices); i < 255; i++ {
		rf := cube.RFAddress(0x0a1000 + i)
		md.Devices = append(md.Devices, cube.DeviceMeta{Type: cube.DeviceShutterContact, RFAddress: rf, Serial: fmt.Sprintf("OEQ%07d", i), Name: "x", RoomID: 3})
	}
	cmd, err := cube.WriteMetadataCommands(&md)
	if err != nil {
		t.Fatal(err)
	}
	r.rt.client.ApplyMetadataWrite(cmd)
	release()
	st := restoreOver(t, r, restoreFailed)
	if sent := radioCommands(r, from); len(sent) != 0 {
		t.Errorf("%v, sent %v", stepStates(st), sent)
	}
}

// 11a: a move whose join got no reply reads the device's configuration
// first.
func TestRestoreReadsBeforeAMoveIsSentAgain(t *testing.T) {
	t.Parallel()
	var on atomic.Bool
	on.Store(true)
	// The first join alone gets no reply.
	r := restoreRig(t, short, replyWait(500*time.Millisecond), muted(&on, func(m cube.Message) bool {
		return radio(cube.RFSetGroupAddress)(m) && on.CompareAndSwap(true, false)
	}))
	from := r.lines.Mark()
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	restoreOver(t, r, restoreDone)
	// The C line, read, names the new room: the list alone is left.
	read := slices.ContainsFunc(r.lines.Since(from, cubewatch.Type('c')), func(m cube.Message) bool { return strings.Contains(m.Data, moved.String()) })
	if sent := radioCommands(r, from); !read || count(sent, cube.RFRemoveGroup) != 1 || count(sent, cube.RFSetGroupAddress) != 1 {
		t.Errorf("read %v, sent %v", read, sent)
	}
	wantRooms(t, r, map[cube.RFAddress]uint8{moved: 2})
}

// 11b: what the Cube took of a command whose later line it discarded is
// read back.
func TestRestoreFollowsTheAcceptedLines(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, short, withFake(func(fc *fakecube.Server) { fc.DiscardIf = radio(cube.RFSetValveConfig) }))
	f := withEcoOf(backupOf(t, r.ts), moved, 17)
	f.Devices[deviceAt(t, f, moved)].Thermostat.BoostMinutes = 30
	from := r.lines.Mark()
	restoreStarts(t, r, "", f)
	restoreOver(t, r, restoreFailed)
	if sent := radioCommands(r, from); count(sent, cube.RFSetTemperatures) != 1 || count(sent, cube.RFSetValveConfig) == 0 {
		t.Fatalf("sent %v", sent)
	}
	if !testkit.Within(testkit.Scale(3*time.Second), func() bool { return r.rt.client.Snapshot().Config(moved).Thermostat.EcoTemp == 17 }) {
		t.Errorf("eco still %v", r.rt.client.Snapshot().Config(moved).Thermostat.EcoTemp)
	}
}

// 11d: a clock step whose servers a connected Cube does not tell fails
// after a few tries, and the restore goes on.
func TestRestoreUnansweredClockRead(t *testing.T) {
	t.Parallel()
	var on atomic.Bool
	times, release := held(t)
	r := restoreRig(t, func(o *runTimes) { short(o); times(o) },
		replyWait(500*time.Millisecond), muted(&on, func(m cube.Message) bool { return m.Type == 'f' }))
	f := withEcoOf(backupOf(t, r.ts), moved, 17)
	f.NTP = []string{"ntp.example.org"}
	p := plan(t, r.ts, "", f)
	if code, out := postBackup(t, r.ts, restoreBase+"?plan="+p["plan"].(string), "application/json", marshal(t, f)); code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	on.Store(true)
	release()
	st := restoreOver(t, r, restoreFailed)
	if got := stepStates(st); !slices.Equal(got, []string{unitFailed, unitConfirmed}) {
		t.Errorf("%v", got)
	}
}

// 11e: a device that the Cube's list does not name stays of its new room
// while its C line still names the old one.
func TestRestoreUnlistedDeviceKeepsItsState(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, short, withFake(func(fc *fakecube.Server) {
		withMetadata(t, fc.Greeting, func(md *cube.Metadata) {
			md.Devices = slices.DeleteFunc(md.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == moved })
		})
	}))
	t.Cleanup(r.fc.HoldApply()) // the C line keeps the old room
	from := r.lines.Mark()
	restoreStarts(t, r, "state", withState(movedTo(backupOf(t, r.ts), moved, 3), 18, moved))
	restoreShows(t, r, "over", func(st map[string]any) bool { return st["state"] != "running" })
	if sent := radioCommands(r, from); count(sent, cube.RFSetTemperature) != 1 {
		t.Errorf("sent %v", sent)
	}
}

// An abort that finishes a move while the queue holds it at a full duty
// cycle gives up with its time, and names the device; nothing having gone,
// the move stays owed until then.
func TestRestoreAbortEndsWhileTheQueueHolds(t *testing.T) {
	t.Parallel()
	for name, line := range map[string]byte{"the leave": cube.RFRemoveGroup, "the join": cube.RFAddLinkPartner} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := restoreRig(t, func(o *runTimes) {
				short(o)
				o.finish = testkit.Scale(time.Second)
			})
			var on atomic.Bool
			on.Store(true)
			r.fc.OnReceive(func(m cube.Message) {
				if radio(line)(m) && on.CompareAndSwap(true, false) {
					r.fc.SetDuty(100)
					r.fc.Drop()
				}
			})
			restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
			restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == "budget" })
			do(t, r.ts, "DELETE", restoreBase, "")
			wantParted(t, restoreOver(t, r, restoreFailed))
		})
	}
}

// A move refused at its first line, retried and aborted before anything of
// it went again, is unsent: the device never left its room.
func TestRestoreAbortedRetryOfARefusedMove(t *testing.T) {
	t.Parallel()
	var on atomic.Bool
	on.Store(true)
	r := restoreRig(t, short, withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool { return on.Load() && radio(cube.RFRemoveGroup)(m) }
	}))
	id := restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	restoreOver(t, r, restoreFailed)
	on.Store(false)
	r.fc.SetDuty(69)
	// The server learns it from the next greeting.
	if res := r.rt.queue.Enqueue(engine.Command{Reconnect: true}).Wait(t.Context()); res.Err != nil {
		t.Fatal(res.Err)
	}
	if code, out := retry(t, r, id); code != 202 {
		t.Fatalf("retry: %d %v", code, out)
	}
	restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == "budget" })
	do(t, r.ts, "DELETE", restoreBase, "")
	st := restoreOver(t, r, restoreFailed)
	if got := stepStates(st); !slices.Equal(got, []string{unitUnsent}) || st["code"] != "restore_aborted" || stepsOf(st)[0]["no_room"] == true {
		t.Errorf("%v %v", got, st)
	}
}

// A move whose third try was taken, its reply lost, has its list written.
func TestRestoreListWrittenAfterTheLastTry(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, short)
	var tries atomic.Int32
	r.fc.OnReceive(func(m cube.Message) {
		// Two joins lost on their way, the third one's last reply.
		if radio(cube.RFAddLinkPartner)(m) && tries.Load() < 2 {
			tries.Add(1)
			r.fc.Drop()
		} else if radio(cube.RFSetGroupAddress)(m) && tries.Load() == 2 {
			tries.Add(1)
			r.fc.Drop()
		}
	})
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	restoreOver(t, r, restoreDone)
	wantRooms(t, r, map[cube.RFAddress]uint8{moved: 2})
}

// What a move's rooms showed excuses the device moved alone: another
// member of those rooms showing it was changed by somebody.
func TestRestoreLeavesAMembersOwnChange(t *testing.T) {
	t.Parallel()
	var once sync.Once
	var r *rig
	manual := "manual"
	low, want := 19.0, 22.0
	r = restoreRig(t, func(o *runTimes) {
		short(o)
		o.crash = func(at string) {
			if at != "saved" {
				return
			}
			once.Do(func() {
				_ = r.fc.SetState(0x0a0203, fakecube.State{Mode: &manual, Setpoint: &low})
				_, _ = r.rt.client.Send(context.Background(), cube.CmdList)
			})
		}
	})
	for _, rf := range []cube.RFAddress{0x0a0204, 0x0a0205, 0x0a0206} {
		if err := r.fc.SetState(rf, fakecube.State{Mode: &manual, Setpoint: &low}); err != nil {
			t.Fatal(err)
		}
	}
	testkit.Eventually(t, "the room's state seen", func() bool {
		if _, err := r.rt.client.Send(t.Context(), cube.CmdList); err != nil {
			return false
		}
		s, ok := r.rt.client.Snapshot().State(0x0a0206)
		return ok && s.Setpoint != nil && *s.Setpoint == low
	})
	f := withState(movedTo(backupOf(t, r.ts), moved, 2), want, 0x0a0201, 0x0a0203)
	restoreStarts(t, r, "state", f)
	st := restoreOver(t, r, restoreDone)
	found := false
	for _, s := range stepsOf(st) {
		if s["kind"] == backup.StepState && s["room"] == float64(1) {
			found = true
			if s["state"] != unitSkipped || s["why"] != skipChanged {
				t.Errorf("room 1: %v", s)
			}
		}
	}
	if !found {
		t.Errorf("no state step for room 1: %v", st)
	}
}

// stopping is a context that has ended, whose queue drains as the write
// starts to wait: its ticket and its context are both ready then.
type stopping struct {
	context.Context
	once  *sync.Once
	drain func()
}

func (c stopping) Done() <-chan struct{} {
	c.once.Do(c.drain)
	return c.Context.Done()
}

// A write whose context ends as its queue stops returns: the queue's
// answer for it says the same as the context.
func TestSendWriteWhileTheQueueStops(t *testing.T) {
	t.Parallel()
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		// Which of the two the write takes first is chance, each time.
		for range 100 {
			rt := &runtime{queue: engine.NewQueue(nil, engine.Options{})}
			ctx := stopping{Context: ended, once: &sync.Once{}, drain: func() { _ = rt.queue.Run(ended) }}
			rt.sendWrite(ctx, engine.Command{Lines: []cube.Message{cube.CmdList}})
		}
	}()
	select {
	case <-done:
	case <-time.After(testkit.Scale(10 * time.Second)):
		t.Fatal("a write never returned")
	}
}
