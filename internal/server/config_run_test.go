// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

const runPath = confirmBase + "/config/run"

// runTimesFor sets the settings run's waits and limits, a tick of 10 ms;
// a room waits only shortly for the one before it to be confirmed.
func runTimesFor(f func(*runTimes)) startOpt {
	return editOptions(func(o *Options) {
		o.run.tick, o.run.turn, o.run.gap = 10*time.Millisecond, 20*time.Millisecond, time.Millisecond
		if f != nil {
			f(&o.run)
		}
	})
}

// longDay is a day of seven switch points, one radiogram, or of eight,
// two, told apart by temp.
func longDay(temp float64, points int) string {
	var p []string
	for i := 1; i < points; i++ {
		p = append(p, `{"temp":`+strconv.FormatFloat(temp+float64(i%2), 'f', 1, 64)+`,"until":"`+strconv.Itoa(5+i)+`:00"}`)
	}
	p = append(p, `{"temp":16,"until":"24:00"}`)
	return "[" + strings.Join(p, ",") + "]"
}

// changes is a request's body of changes, each a room, a thermostat or ""
// and the set.
func changes(c ...[3]string) string {
	var out []string
	for _, x := range c {
		device := ""
		if x[1] != "" {
			device = `"rf_address":"` + x[1] + `",`
		}
		out = append(out, `{"room_id":`+x[0]+`,`+device+`"set":`+x[2]+`}`)
	}
	return `{"changes":[` + strings.Join(out, ",") + `]}`
}

// planned is the plan of body; it must be made.
func (r *rig) planned(body string) configPlanView {
	r.t.Helper()
	code, text := callAPI(r.t, r.ts, "POST", confirmBase+"/config/plan", "", body)
	var v configPlanView
	if code != 200 || json.Unmarshal([]byte(text), &v) != nil {
		r.t.Fatalf("plan: %d %s", code, text)
	}
	return v
}

// startRun plans body and starts its run.
func (r *rig) startRun(body string) {
	r.t.Helper()
	plan := r.planned(body).Plan
	if code, text := callAPI(r.t, r.ts, "POST", runPath+"?plan="+plan, "", body); code != 202 {
		r.t.Fatalf("run: %d %s", code, text)
	}
}

// ran is GET /config/run.
type ran struct {
	State string
	Why   string
	Rooms []runRoomView
}

func (r *rig) ran() ran {
	r.t.Helper()
	var v ran
	if code := getJSON(r.t, r.ts, "", runPath, &v); code != 200 {
		r.t.Fatalf("GET run: %d", code)
	}
	return v
}

// awaitRun waits until the run is in state, for why, and its rooms in
// theirs.
func (r *rig) awaitRun(state, why string, rooms ...string) ran {
	r.t.Helper()
	var v ran
	what := "the run " + state + " " + why + " with its rooms " + strings.Join(rooms, ",")
	if !testkit.Within(testkit.Scale(10*time.Second), func() bool {
		v = r.ran()
		got := []string{}
		for _, room := range v.Rooms {
			got = append(got, room.State)
		}
		return v.State == state && v.Why == why && (len(rooms) == 0 || slices.Equal(got, rooms))
	}) {
		r.t.Fatalf("waited for %s; it is %s %s %+v", what, v.State, v.Why, v.Rooms)
	}
	return v
}

// sentTo are the radio commands the fake Cube received since from, each
// as its command byte and the room or the device it addresses, a wakeup
// as "z".
func (r *rig) sentTo(from testkit.Cursor) []string {
	r.t.Helper()
	var out []string
	for _, m := range r.lines.Since(from, cubewatch.Type('s', 'z')) {
		if m.Type == 'z' {
			out = append(out, "z")
			continue
		}
		c, err := cube.ParseRadioCommand(m.Data)
		if err != nil {
			r.t.Fatal(err)
		}
		to := c.Target.RFAddress.String()
		if c.Target.Room {
			to = "room " + strconv.Itoa(int(c.Target.RoomID))
		}
		out = append(out, strconv.FormatInt(int64(c.Command), 16)+" "+to)
	}
	return out
}

func TestConfigPlan(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), runTimesFor(nil))

	// Eco differs, comfort does not: one radiogram per thermostat.
	v := r.planned(changes([3]string{"2", "", `{"comfort_temp":22,"eco_temp":16}`}))
	if len(v.Rooms) != 1 || len(v.Rooms[0].Devices) != 3 || v.Rooms[0].Wakeups != 1 || v.Rooms[0].Radiograms != 3 ||
		v.Rooms[0].CostPct != 7 || v.CostPct != 7 || v.CeilingPct != 70 || v.RoomsNow != 1 || v.Backup || len(v.Equal) != 3 {
		t.Errorf("plan %+v", v)
	}
	for _, d := range v.Rooms[0].Devices {
		if len(d.Changes) != 1 || d.Changes[0].Field != "eco_temp" {
			t.Errorf("changes of %s: %+v", d.RFAddress, d.Changes)
		}
	}
	// A later change of a thermostat wins over the room's.
	own := r.planned(changes([3]string{"2", "", `{"eco_temp":16}`}, [3]string{"2", "0a0204", `{"eco_temp":18}`}))
	if own.Plan == v.Plan || own.Rooms[0].Devices[0].Changes[0].New != 18.0 {
		t.Errorf("own value: %+v", own.Rooms[0].Devices[0])
	}

	for body, want := range map[string]string{
		changes([3]string{"2", "", `{"comfort_temp":22}`}):                   "400 config_nothing_to_send",
		changes([3]string{"2", "", `{"min_setpoint":25,"max_setpoint":20}`}): "400 config_min_above_max",
		changes([3]string{"9", "", `{"eco_temp":16}`}):                       "404 room_unknown",
		changes([3]string{"2", "0a0202", `{"eco_temp":16}`}):                 "404 device_unknown",
		changes([3]string{"2", "", `{"eco_temp":99}`}):                       "400 ",
		changes([3]string{"2", "", `{"temp_offset":1}`}):                     "400 config_field_not_for_room",
		changes([3]string{"2", "", `{"display_actual":true}`}):               "400 config_field_not_for_room",
		changes([3]string{"2", "0a0204", `{"display_actual":true}`}):         "400 config_field_not_for_device",
		changes([3]string{"1", "0a0201", `{"decalc_hour":3}`}):               "400 config_field_not_for_device",
		changes([3]string{"2", "", `{"comfort":25,"eco_temp":17}`}):          "400 ",
		changes([3]string{"2", "", `{"program":{"monday":[{"temp":20}]}}`}):  "400 ",
		changes([3]string{"3", "", `{"eco_temp":16}`}):                       "409 ",
	} {
		code, text := callAPI(t, r.ts, "POST", confirmBase+"/config/plan", "", body)
		var e failure
		_ = json.Unmarshal([]byte(text), &e)
		status, name, _ := strings.Cut(want, " ")
		if strconv.Itoa(code) != status || name != "" && e.Code != name {
			t.Errorf("%s: %d %s, want %s", body, code, text, want)
		}
	}
}

func TestConfigRunSendsRoomsInOrder(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Minute, 0), runTimesFor(nil))
	// Room 2 before room 1; Monday differs, and in room 1 the eco
	// temperature of one thermostat.
	body := changes([3]string{"2", "", `{"program":{"monday":` + longDay(18, 3) + `}}`},
		[3]string{"1", "", `{"program":{"monday":` + longDay(18, 3) + `}}`},
		[3]string{"1", "0a0202", `{"eco_temp":17,"locked":true}`})
	from := r.lines.Mark()
	r.startRun(body)
	r.awaitRun(runDone, "", unitConfirmed, unitConfirmed)
	want := []string{"z", "10 room 2", "z", "11 0a0202", "80 0a0202", "10 room 1"}
	got := r.sentTo(from)
	// The command bytes of a lock and a day are the fake's to say; the
	// order and the addressees are the run's.
	addressees := func(l []string) []string {
		out := []string{}
		for _, s := range l {
			_, to, ok := strings.Cut(s, " ")
			if !ok {
				to = s
			}
			out = append(out, to)
		}
		return out
	}
	if !slices.Equal(addressees(got), addressees(want)) {
		t.Errorf("sent %v", got)
	}
	// Nothing differs any more, and nothing is sent twice.
	if code, text := callAPI(t, r.ts, "POST", confirmBase+"/config/plan", "", body); code != 400 {
		t.Errorf("plan after the run: %d %s", code, text)
	}
}

func TestConfigRunWaitsAtTheCeiling(t *testing.T) {
	t.Parallel()
	// The H line says 65 % used.
	r := startServer(t, rooms(), withFake(func(fc *fakecube.Server) { fc.SetDuty(65) }), runTimesFor(nil))
	// One wakeup and two radiograms, 5.5 %: above the 70 % ceiling.
	body := changes([3]string{"1", "0a0202", `{"eco_temp":17,"locked":true}`})
	if v := r.planned(body); v.RoomsNow != 0 || v.DutyCyclePct != 65 {
		t.Errorf("plan %+v", v)
	}
	from := r.lines.Mark()
	r.startRun(body)
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	r.lines.HasNot(t, from, "a radio command above the ceiling", cubewatch.Type('s', 'z'))

	// One run at a time, and no restore beside it.
	other := changes([3]string{"2", "", `{"eco_temp":17}`})
	if code, text := callAPI(t, r.ts, "POST", runPath+"?plan="+r.planned(other).Plan, "", other); code != 409 || !strings.Contains(text, "config_run_running") {
		t.Errorf("second run: %d %s", code, text)
	}
	// A waiting run holds no update.
	if why := r.s.radioBusy(); why != "" {
		t.Errorf("radio busy %q", why)
	}

	// Abort ends the waiting at once; nothing is sent.
	code, text := callAPI(t, r.ts, "DELETE", runPath, "", "")
	if code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	r.awaitRun(runAborted, "", unitUnsent)
	r.lines.HasNot(t, from, "a radio command of an aborted run", cubewatch.Type('s', 'z'))
	if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 404 || !strings.Contains(text, "config_run_none") {
		t.Errorf("abort again: %d %s", code, text)
	}
}

func TestConfigRunCountsWhatTheReportedDutyLacks(t *testing.T) {
	t.Parallel()
	// The H line says 62 % used; the S replies go on saying 0.
	r := startServer(t, rooms(), withFake(func(fc *fakecube.Server) { fc.SetDuty(62); fc.Duty = 0 }), runTimesFor(nil))
	day := `{"program":{"monday":` + longDay(18, 3) + `}}`
	from := r.lines.Mark()
	// Each room is a wakeup and a radiogram, 4.25 %.
	r.startRun(changes([3]string{"1", "", day}, [3]string{"2", "", day}))
	r.awaitRun(runWaiting, whyBudget, unitConfirmed, unitWaiting)
	if got := r.sentTo(from); len(got) != 2 {
		t.Errorf("sent %v", got)
	}
}

func TestConfigRunSplitsARoom(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), runTimesFor(nil))
	// A week of two radiograms a day for each of three thermostats, each
	// its own: 42 radiograms, and with their settings more memory slots
	// than a command may take.
	var each [][3]string
	for i, rf := range []string{"0a0204", "0a0205", "0a0206"} {
		var days []string
		for d := cube.Saturday; d <= cube.Friday; d++ {
			days = append(days, `"`+d.String()+`":`+longDay(16+float64(i), 9))
		}
		each = append(each, [3]string{"2", rf, `{"eco_temp":17,"boost_minutes":10,"locked":true,"program":{` + strings.Join(days, ",") + `}}`})
	}
	body := changes(each...)
	if v := r.planned(body); v.Rooms[0].Wakeups < 2 || v.Rooms[0].Radiograms != 51 {
		t.Errorf("plan %+v", v.Rooms[0])
	}
	from := r.lines.Mark()
	r.startRun(body)
	// The estimate of what was sent stops the run within the room.
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	wakeups, radiograms := 0, 0
	for _, s := range r.sentTo(from) {
		if s == "z" {
			wakeups++
		} else {
			radiograms++
		}
	}
	if wakeups < 2 || 3*float64(wakeups)+radioCostPct*float64(radiograms) > runCeilingPct {
		t.Errorf("%d wakeups and %d radiograms", wakeups, radiograms)
	}
	if code, _ := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Fatalf("abort: %d", code)
	}
	r.awaitRun(runAborted, "", unitPartial)
}

func TestConfigRunAndASilentMember(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), withFake(func(fc *fakecube.Server) {
		silent := false
		if err := fc.SetState(0x0a0204, fakecube.State{Reported: &silent}); err != nil {
			t.Fatal(err)
		}
	}), runTimesFor(nil))
	body := changes([3]string{"2", "", `{"program":{"monday":` + longDay(18, 3) + `}}`})
	if v := r.planned(body); !slices.Equal(v.Rooms[0].Warnings, []string{warningSilent}) || v.Rooms[0].Radiograms != 3 {
		t.Errorf("plan %+v", v.Rooms[0])
	}
	// Silent before the run: sent to each thermostat, at once.
	from := r.lines.Mark()
	r.startRun(body)
	r.lines.AwaitN(t, from, "a day for each thermostat", 3, cubewatch.Type('s'))
	for _, s := range r.sentTo(from) {
		if strings.Contains(s, "room") {
			t.Errorf("a command to the room with a silent member: %v", r.sentTo(from))
		}
	}
}

// A member that falls silent after the run began is waited for, the other
// rooms going on, and given up after the run's time; a run waits while the
// Cube is gone and goes on after it.
func TestConfigRunWaitsForASilenceAndTheCube(t *testing.T) {
	t.Parallel()
	day := `{"program":{"monday":` + longDay(18, 3) + `}}`
	rooms12 := changes([3]string{"2", "", day}, [3]string{"1", "", day})
	for name, c := range map[string]struct {
		limit, idle time.Duration
		body        string
		why         string
		lines       int // the radio commands once it goes on
	}{
		"waits":    {time.Hour, 0, rooms12, whySilent, 0},
		"gives up": {300 * time.Millisecond, 0, rooms12, "", 4},
		// Three quarters of the run's idle time are a silence's most.
		"gives up before the run is idle": {time.Hour, 4 * time.Second, rooms12, "", 4},
		"a setting of one thermostat": {time.Hour, 0,
			changes([3]string{"2", "0a0205", `{"eco_temp":17}`}, [3]string{"1", "", day}), "", 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }),
				runTimesFor(func(o *runTimes) { o.silent, o.idle = c.limit, c.idle }))
			r.startRun(c.body)
			r.awaitRun(runWaiting, whyBudget, unitWaiting, unitWaiting)

			// The Cube goes away.
			r.fc.Pause()
			r.awaitRun(runWaiting, whyCube, unitWaiting, unitWaiting)
			// It comes back with its budget free and a member of room 2
			// silent, as after a restart.
			r.fc.SetDuty(0)
			silent := false
			if err := r.fc.SetState(0x0a0204, fakecube.State{Reported: &silent}); err != nil {
				t.Fatal(err)
			}
			from := r.lines.Mark()
			r.fc.Resume()
			if c.why != "" {
				r.awaitRun(runWaiting, whySilent, unitWaiting, unitConfirmed)
				if got := r.sentTo(from); !slices.Equal(got, []string{"z", "10 room 1"}) {
					t.Errorf("sent %v", got)
				}
				return
			}
			r.awaitRun(runDone, "")
			if got := r.lines.Since(from, cubewatch.Type('s')); len(got) != c.lines {
				t.Errorf("sent %v", r.sentTo(from))
			}
		})
	}
}

func TestConfigRunHeldCommandIsWithdrawn(t *testing.T) {
	t.Parallel()
	for _, then := range []string{"goes later", "aborted", "refused at its turn"} {
		t.Run(then, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(), runTimesFor(func(o *runTimes) {
				if then != "refused at its turn" {
					o.held = 50 * time.Millisecond
				}
			}))
			// The Cube answers nothing: a command before the run's holds
			// the queue.
			speak := r.muteAt('s')
			first := r.lines.Mark()
			r.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Lines: []cube.Message{cube.CmdLockControls(cube.Target{RFAddress: 0x0a0203}, true)}})
			r.lines.Await(t, first, "the command in front", cubewatch.Type('s'))
			from := r.lines.Mark()
			r.startRun(changes([3]string{"1", "0a0202", `{"eco_temp":17}`}))
			if then == "refused at its turn" {
				// The budget is above the ceiling by the time the queue
				// comes to the command: its Wanted refuses it.
				testkit.Eventually(t, "the run's command queued", func() bool { return r.rt.queue.Pending(func(c engine.Command) bool { return c.Wakeup }) })
				r.fc.SetDuty(80)
				speak()
				r.awaitRun(runWaiting, whyBudget, unitWaiting)
				r.lines.HasNot(t, from, "the refused command's wakeup", cubewatch.Type('z'))
				return
			}
			r.awaitRun(runWaiting, whyQueue, unitWaiting)
			if then == "aborted" {
				if code, _ := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
					t.Fatalf("abort: %d", code)
				}
				r.awaitRun(runAborted, "", unitUnsent)
				speak()
				testkit.Eventually(t, "the queue drained", func() bool { return !r.rt.queue.Pending(func(engine.Command) bool { return true }) })
				r.lines.HasNot(t, from, "the aborted run's wakeup", cubewatch.Type('z'))
				return
			}
			speak()
			r.lines.Await(t, from, "the run's wakeup", cubewatch.Type('z'))
			testkit.Eventually(t, "the run done", func() bool { return r.ran().State == runDone })
		})
	}
}

func TestConfigRunWithAnUnknownBudget(t *testing.T) {
	t.Parallel()
	// A greeting whose H line says no budget.
	r := startServer(t, rooms(), changeGreeting(func(g []cube.Message) []cube.Message {
		out := slices.Clone(g)
		for i, m := range out {
			if m.Type == 'H' {
				out[i].Data = strings.Join(strings.Split(m.Data, ",")[:5], ",")
			}
		}
		return out
	}), runTimesFor(nil))
	n := r.fc.Connections()
	from := r.lines.Mark()
	r.startRun(changes([3]string{"1", "0a0202", `{"eco_temp":17}`}))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	testkit.Eventually(t, "a reconnect for the budget", func() bool { return r.fc.Connections() > n })
	r.lines.HasNot(t, from, "a radio command without a budget", cubewatch.Type('s', 'z'))
}

func TestConfigRunEndsAfterIdleAndIsBackedUp(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }),
		runTimesFor(func(o *runTimes) { o.idle = 200 * time.Millisecond }))
	body := changes([3]string{"1", "0a0202", `{"eco_temp":17}`})
	if v := r.planned(body); !v.Backup {
		t.Error("the plan names no backup")
	}
	// A plan that is not the body's is refused.
	if code, text := callAPI(t, r.ts, "POST", runPath+"?plan=x", "", body); code != 409 || !strings.Contains(text, "config_plan_changed") {
		t.Errorf("run of another plan: %d %s", code, text)
	}
	r.startRun(body)
	r.awaitRun(runInterrupted, whyIdle, unitUnsent)
	if code, text := callAPI(t, r.ts, "GET", confirmBase+"/backups", "", ""); code != 200 || !strings.Contains(text, `"settings run"`) {
		t.Errorf("no backup of the run: %d %s", code, text)
	}
}

// A restore and a settings run refuse each other.
func TestConfigRunAndARestore(t *testing.T) {
	t.Parallel()
	body := changes([3]string{"1", "0a0202", `{"eco_temp":17}`})

	restoring := startServer(t, rooms(), runTimesFor(nil))
	plan := restoring.planned(body).Plan
	fakeRestore(restoring.rt, "x")
	if code, text := callAPI(t, restoring.ts, "POST", runPath+"?plan="+plan, "", body); code != 409 || !strings.Contains(text, "restore_running") {
		t.Errorf("a run during a restore: %d %s", code, text)
	}

	r := startServer(t, rooms(), stored(), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }), runTimesFor(nil))
	r.startRun(body)
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	// The restore of the backup the run took.
	code, text := callAPI(t, r.ts, "POST", confirmBase+"/restore/plan?backup=1", "", "")
	var v struct{ Plan string }
	if code != 200 || json.Unmarshal([]byte(text), &v) != nil {
		t.Fatalf("restore plan: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", confirmBase+"/restore?backup=1&plan="+v.Plan, "", ""); code != 409 || !strings.Contains(text, "config_run_running") {
		t.Errorf("a restore during a run: %d %s", code, text)
	}
}

// Rooms the Cube discards fail and the run goes on; a value changed while
// its room waited is not sent.
func TestConfigRunDiscardedAndChanged(t *testing.T) {
	t.Parallel()
	discard := withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool {
			c, err := cube.ParseRadioCommand(m.Data)
			return err == nil && c.Target.RFAddress == 0x0a0204
		}
	})
	r := startServer(t, rooms(), discard, runTimesFor(nil))
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}, [3]string{"1", "0a0202", `{"eco_temp":17}`}))
	r.awaitRun(runDone, "", unitFailed, unitConfirmed)

	r = startServer(t, rooms(), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }), runTimesFor(nil))
	r.startRun(changes([3]string{"1", "0a0202", `{"eco_temp":17}`}))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	if code, text := r.besideTheLock("PUT", "/devices/0a0202/config", `{"eco_temp":18}`); code != 200 {
		t.Fatalf("write: %d %s", code, text)
	}
	from := r.lines.Mark()
	r.fc.SetDuty(0)
	r.fc.Drop()
	v := r.awaitRun(runDone, "", unitSkipped)
	if v.Rooms[0].Why != skipChanged {
		t.Errorf("why %q", v.Rooms[0].Why)
	}
	r.lines.HasNot(t, from, "the skipped value", cubewatch.Type('s', 'z'))
}

// An abort while a command is on its way lets it finish; the next room is
// not sent.
func TestConfigRunAbortedWhileSending(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), runTimesFor(nil))
	speak := r.muteAt('z')
	from := r.lines.Mark()
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}, [3]string{"1", "0a0202", `{"eco_temp":17}`}))
	r.lines.Await(t, from, "the first room's wakeup", cubewatch.Type('z'))
	if code, _ := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Fatalf("abort: %d", code)
	}
	speak()
	r.awaitRun(runAborted, "", unitConfirmed, unitUnsent)
	if got := r.sentTo(from); !slices.Equal(got, []string{"z", "11 0a0204"}) {
		t.Errorf("sent %v", got)
	}
}
