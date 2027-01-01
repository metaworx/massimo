// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The maintenance mode and a factory reset's window (AP ProxyLimits,
// Block 3): the mode closes every window, and while it is on no client's
// a: passes and no window opens, the proxies kept too.

import (
	"fmt"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// maintenanceKeeps switches the mode on as the command line does with
// -proxies keep where keep, without a key.
func maintenanceKeeps(t *testing.T, st *store.Store, keep bool) {
	t.Helper()
	if _, err := st.SetMaintenance(t.Context(), store.Maintenance{Since: time.Now(), By: store.RemoteCLI, KeepProxies: keep}); err != nil {
		t.Fatal(err)
	}
}

// The command line switches the mode on beside the server: a client's a:
// that comes before the server's tick has read it does not pass, and the
// window closes with a line in the log.
func TestMaintenanceRefusesResetBeforeTheTick(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{maintenanceEvery: time.Hour})
	conn, r := proxyClient(t, addr)
	callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":300}`)
	mark := logMark(t, rg.ts)
	maintenanceKeeps(t, rg.st, true)
	sendReset(t, conn)
	answeredList(t, conn, r)
	if n := resets(rg); n != 0 {
		t.Fatalf("the Cube got %d a: in maintenance mode", n)
	}
	maintenanceEnds(t, rg.st)
	if windowOpen(t, rg, resetWindowPath) {
		t.Error("the window stays open")
	}
	_, mark = logAfter(t, mark, "the closing", isChange(actionResetClosed))
	logAfter(t, mark, "the refusal", isRefusedReset(""))
}

// An a: that waits for its turn as the mode comes on is not sent.
func TestMaintenanceDropsAWaitingReset(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{maintenanceEvery: time.Hour})
	conn, r := proxyClient(t, addr)
	callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":300}`)
	mark := logMark(t, rg.ts)
	release := holdTurn(t, rg)
	sendReset(t, conn)
	waiting(t, rg)
	maintenanceKeeps(t, rg.st, true)
	release()
	// The next answer comes once the a: is done with: the mode stays on
	// until then.
	answeredList(t, conn, r)
	maintenanceEnds(t, rg.st)
	logAfter(t, mark, "the a: not sent", isRefusedReset("dropped"))
	if n := resets(rg); n != 0 {
		t.Fatalf("the Cube got %d a:", n)
	}
}

// The server's tick closes every Cube's window, the proxies kept or
// closed, with one line each.
func TestMaintenanceTickClosesEveryWindow(t *testing.T) {
	t.Parallel()
	for _, keep := range []bool{false, true} {
		t.Run(fmt.Sprint("keep ", keep), func(t *testing.T) {
			t.Parallel()
			_, second := cubewatch.Start(t, cubewatch.WithGreeting(recorded(t)))
			rg, _ := windowRig(t, Options{maintenanceEvery: quickMaintenance}, alsoCube(CubeConfig{Serial: "KEQ0000200", Addr: second}))
			const other = "/api/v1/cubes/KEQ0000200/"
			paths := []string{resetWindowPath, other + "proxy/reset-window"}
			for _, path := range paths {
				callAPI(t, rg.ts, "POST", path, "", `{"seconds":300}`)
			}
			mark := logMark(t, rg.ts)
			maintenanceKeeps(t, rg.st, keep)
			testkit.Eventually(t, "both windows closed", func() bool {
				for _, rt := range rg.s.runtimes() {
					if rt.reset.state()["open"] != false {
						return false
					}
				}
				return true
			})
			maintenanceEnds(t, rg.st)
			for _, path := range paths {
				if windowOpen(t, rg, path) {
					t.Errorf("%s: open after the mode", path)
				}
			}
			logAfter(t, mark, "the first Cube's closing", isChange(actionResetClosed))
			testkit.Eventually(t, "the other Cube's closing", func() bool {
				var lines []event
				getJSON(t, rg.ts, "", other+"log", &lines)
				n := 0
				for _, ev := range lines {
					if isChange(actionResetClosed)(ev) {
						n++
					}
				}
				return n == 1
			})
			if got := logLines(t, mark, isChange(actionResetClosed)); len(got) != 1 {
				t.Errorf("%d closing lines of the first Cube, want 1", len(got))
			}
		})
	}
}

// The page's switch closes the windows at once, and a session the
// maintenance key opened, which the mode lets in, opens none.
func TestMaintenanceSwitchClosesTheWindow(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	addr := ports.Hold(t)
	o := storeOptions(t, t.TempDir(), "")
	o.maintenanceEvery, o.Proxy = time.Hour, []ProxyListener{{Addr: addr}}
	rg := startServer(t, withOptions(o), listenOn(ports))
	st := rg.s.opts.Store
	keyWithPassword(t, st, "anna", store.RoleOwner, switchPassword)
	sess := passwordSignIn(t, rg.ts, "anna", switchPassword)
	conn, r := proxyClient(t, addr)
	if code, body := callAPI(t, rg.ts, "POST", resetWindowPath, sess, `{"seconds":300}`); code != 200 {
		t.Fatalf("open: %d %s", code, body)
	}
	code, body := callAPI(t, rg.ts, "POST", switchPath, sess, `{"keep_proxies":true}`)
	if code != 200 {
		t.Fatalf("switch: %d %s", code, body)
	}
	if rg.rt.reset.state()["open"] != false {
		t.Error("the window stays open at the switch")
	}
	_, key, err := st.EnterMaintenance(t.Context(), store.HashToken(switchKey(body)), "test", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	code, body = callAPI(t, rg.ts, "POST", resetWindowPath, key, "")
	if !isRefusal(code, body, 409, "reset_window_in_maintenance", "", "no factory reset for proxy clients while the server is in maintenance mode") {
		t.Errorf("open in the mode: %d %s", code, body)
	}
	if rg.rt.reset.state()["open"] != false {
		t.Error("a window opened in the mode")
	}
	sendReset(t, conn)
	answeredList(t, conn, r)
	if n := resets(rg); n != 0 {
		t.Fatalf("the Cube got %d a:", n)
	}
	var lines []event
	getJSON(t, rg.ts, key, cubeLogPath+"?limit=100", &lines)
	n := 0
	for _, ev := range lines {
		if isChange(actionResetClosed)(ev) {
			n++
			if ev.By == nil {
				t.Errorf("the closing line names nobody: %+v", ev)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d closing lines, want 1", n)
	}
}
