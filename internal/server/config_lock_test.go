// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The settings lock of a settings run (AP HouseSettings v1.13, Block 4).

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// lockedRoutes are the writes of settings, each a method, a path below the
// Cube and a body.
func lockedRoutes() [][3]string {
	day := `{"monday":` + longDay(18, 3) + `}`
	return [][3]string{
		{"PUT", "/rooms/2/config", `{"eco_temp":18}`},
		{"PUT", "/rooms/2/program", day},
		{"PUT", "/devices/0a0204/config", `{"eco_temp":18}`},
		{"PUT", "/devices/0a0204/program", day},
		{"PUT", "/devices/0a0204/lock", `{"locked":true}`},
		// The virtual wall thermostat of room 1.
		{"PUT", "/devices/000001/config", `{"eco_temp":18}`},
		{"PUT", "/devices/000001/program", day},
		{"PUT", "/devices/000001/lock", `{"locked":true}`},
		{"PUT", "/devices/0a0204", `{"room_id":1}`},
		{"POST", "/devices/0a0204/repair/config?plan=x", ``},
		{"POST", "/devices/0a0204/life/restore?plan=x", ``},
	}
}

// locked asserts that each write of settings is refused.
func (r *rig) locked(token, id string) {
	r.t.Helper()
	for _, x := range lockedRoutes() {
		code, text := callAPI(r.t, r.ts, x[0], confirmBase+x[1], token, x[2])
		if code != 409 || !strings.Contains(text, "config_locked") || !strings.Contains(text, id) {
			r.t.Errorf("%s %s: %d %s", x[0], x[1], code, text)
		}
	}
}

// While a run is going every write of settings is refused, and setpoints,
// names, copies that are none and the reading pass; once it is over the
// settings are free.
func TestConfigRunLocksSettings(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	// The repair's preview gives its plan while the settings are free.
	r.startRun(oneEco)
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	from := r.lines.Mark()
	r.locked("", r.runID())
	r.lines.HasNot(t, from, "a settings command", cubewatch.Type('s', 'z', 'm'))
	for _, x := range [][3]string{
		{"PUT", "/devices/0a0204/setpoint", `{"mode":"manual","temp":20}`},
		{"PUT", "/rooms/2/setpoint", `{"mode":"auto"}`},
		{"PUT", "/rooms/1", `{"name":"Sample"}`},
		{"PUT", "/devices/0a0204", `{"name":"Example"}`},
		{"PUT", "/devices/0a0205", `{"room_id":1,"copy":false}`},
	} {
		if code, text := callAPI(t, r.ts, x[0], confirmBase+x[1], "", x[2]); strings.Contains(text, "config_locked") || code != 200 {
			t.Errorf("%s %s: %d %s", x[0], x[1], code, text)
		}
	}
	if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	r.awaitRun(runAborted, "", unitUnsent)
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", "", `{"eco_temp":18}`); code != 200 {
		t.Errorf("a write after the run: %d %s", code, text)
	}
}

// An integration's key is refused as everyone is.
func TestConfigRunLocksIntegration(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), quiet(), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }), settled(nil))
	_, key := registerHA(t, r.st, []string{"read", "setpoint", "lock", "configure"})
	boss := userToken(t, r.st, "boss", store.RoleOwner)
	var v configPlanView
	code, text := callAPI(t, r.ts, "POST", planPath, boss, oneEco)
	if code != 200 || json.Unmarshal([]byte(text), &v) != nil {
		t.Fatalf("plan: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", runPath+"?plan="+v.Plan, boss, oneEco); code != 202 {
		t.Fatalf("run: %d %s", code, text)
	}
	code, text = callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", key, `{"eco_temp":18}`)
	if code != 409 || !strings.Contains(text, "config_locked") {
		t.Errorf("an integration's write: %d %s", code, text)
	}
}

// Right after a restart the settings are locked from the first request,
// and where the stored run cannot be read they stay locked.
func TestConfigRunLocksAfterRestart(t *testing.T) {
	t.Parallel()
	hour := settled(func(o *runTimes) { o.settle = time.Hour })
	t.Run("from the first request", func(t *testing.T) {
		t.Parallel()
		r, st := killedRun(t, "kept", oneEco, "")
		after := startedAgain(t, r, st, hour)
		code, text := callAPI(t, after.ts, "PUT", confirmBase+"/devices/0a0204/config", "", `{"eco_temp":18}`)
		if code != 409 || !strings.Contains(text, "config_locked") {
			t.Errorf("a write: %d %s", code, text)
		}
	})
	t.Run("a run that cannot be read", func(t *testing.T) {
		t.Parallel()
		r, st := killedRun(t, "kept", oneEco, `ALTER TABLE config_run_values RENAME TO lost`)
		from := r.lines.Mark()
		after := startedAgain(t, r, st, hour)
		code, text := callAPI(t, after.ts, "PUT", confirmBase+"/devices/0a0204/config", "", `{"eco_temp":18}`)
		if code < 500 {
			t.Errorf("a write: %d %s", code, text)
		}
		if !after.s.proxyLocked(after.rt) {
			t.Error("the proxy's settings are free")
		}
		after.lines.HasNot(t, from, "a settings command", cubewatch.Type('s', 'z'))
	})
	// A Cube configured by its address is connected before the pump has
	// found its row: the store is asked by the greeting's serial number.
	t.Run("before the Cube's row is found", func(t *testing.T) {
		t.Parallel()
		r, st := killedRun(t, "kept", oneEco, "")
		after := startServer(t, withCubes(CubeConfig{Addr: r.addr}), hour, editOptions(func(o *Options) { o.Store = st }))
		var rt *runtime
		testkit.Eventually(t, "the run taken up", func() bool {
			after.s.mu.RLock()
			defer after.s.mu.RUnlock()
			rt = after.s.cubes["keq0000100"]
			return rt != nil && rt.runs.live() != nil
		})
		// As between the connection and the pump.
		rt.storeID.Store(0)
		rt.runs.mu.Lock()
		rt.runs.run = nil
		rt.runs.mu.Unlock()
		if id, err := after.s.lockedBy(context.Background(), rt); err != nil || id == "" {
			t.Errorf("locked by %q %v", id, err)
		}
	})
}

// A write that passed the first look and waits for the configuration's
// lock is refused where a run registered meanwhile.
func TestConfigRunLocksUnderTheLock(t *testing.T) {
	t.Parallel()
	passed := make(chan struct{}, 1)
	r := startServer(t, rooms(), runTimesFor(func(o *runTimes) {
		o.crash = func(at string) {
			if at == "unlocked" {
				select {
				case passed <- struct{}{}:
				default:
				}
			}
		}
	}))
	for _, x := range [][3]string{
		{"PUT", "/devices/0a0204/lock", `{"locked":true}`},
		{"PUT", "/devices/0a0204/config", `{"eco_temp":18}`},
	} {
		unlock, err := r.rt.lockConfig(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		answered := make(chan reply, 1)
		from := r.lines.Mark()
		go func() { answered <- tryDo(r.ts, x[0], confirmBase+x[1], x[2]) }()
		select {
		case <-passed:
		case got := <-answered:
			t.Fatalf("%s %s answered before it waited for the lock: %+v", x[0], x[1], got)
		}
		// The run registers, as it does under this lock.
		run := &configRun{id: restoreID(), state: runWaiting}
		if err := r.rt.runs.start(run, func(context.Context, context.Context, int) {}); err != nil {
			t.Fatal(err)
		}
		unlock()
		if got := <-answered; got.err != nil || got.code != 409 || !strings.Contains(fmt.Sprint(got.out), "config_locked") {
			t.Errorf("%s %s: %+v", x[0], x[1], got)
		}
		r.lines.HasNot(t, from, "a settings command", cubewatch.Type('s', 'z'))
		run.set(runDone, "")
	}
}

// The LAN proxy answers a client's settings with a discard while a run is
// going, and passes its setpoints.
func TestConfigRunLocksProxy(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	proxyAddr := ports.Hold(t)
	r := startServer(t, rooms(), withOptions(Options{Proxy: []ProxyListener{{Addr: proxyAddr}}}), listenOn(ports),
		quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	r.startRun(oneEco)
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	conn, rd := proxyClient(t, proxyAddr)
	target := cube.Target{RFAddress: 0x0a0204, RoomID: 2}
	send := func(m cube.Message) *cube.SendResult {
		t.Helper()
		if _, err := conn.Write([]byte(m.String() + "\r\n")); err != nil {
			t.Fatal(err)
		}
		got, err := rd.Read()
		if err != nil || got.Type != 'S' {
			t.Fatalf("%s answered %v %v", m, got, err)
		}
		res, err := cube.ParseSendResult(got.Data)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	temps, err := cube.CmdSetTemperatures(target, cube.TemperatureSettings{Comfort: 21, Eco: 17, Max: 30.5, Min: 4.5, WindowOpen: 12, WindowOpenMinutes: 15})
	if err != nil {
		t.Fatal(err)
	}
	valve, err := cube.CmdSetValveConfig(target, cube.ValveSettings{BoostMinutes: 5, BoostValvePct: 80, MaxValvePct: 100})
	if err != nil {
		t.Fatal(err)
	}
	days, err := cube.CmdSetDayProgram(target, cube.Monday, cube.DayProgram{{Temp: 17, Until: 24 * 60}})
	if err != nil {
		t.Fatal(err)
	}
	from := r.lines.Mark()
	for _, m := range append(days, temps, valve, cube.CmdLockControls(target, true), cube.CmdSetDisplayActual(target, true)) {
		if res := send(m); !res.Discarded {
			t.Errorf("%s passed", m)
		}
	}
	r.lines.HasNot(t, from, "a settings command", cubewatch.Type('s'))
	set, err := cube.CmdSetTemperature(cube.Target{RoomID: 2, Room: true}, 20, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	if res := send(set); res.Discarded {
		t.Error("the setpoint was discarded")
	}
	r.lines.Await(t, from, "the setpoint", cubewatch.Type('s'))
}

// besideTheLock is a write of the API that reaches the Cube although a run
// is going, standing for one the lock cannot see, as of another tool: the
// run is not the Cube's while it is made.
func (r *rig) besideTheLock(method, path, body string) (int, string) {
	r.t.Helper()
	swap := func(run *configRun) *configRun {
		r.rt.runs.mu.Lock()
		defer r.rt.runs.mu.Unlock()
		old := r.rt.runs.run
		r.rt.runs.run = run
		return old
	}
	run := swap(nil)
	defer swap(run)
	return callAPI(r.t, r.ts, method, confirmBase+path, "", body)
}
