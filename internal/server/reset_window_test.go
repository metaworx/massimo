// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

const resetWindowPath = "/api/v1/cubes/KEQ0000100/proxy/reset-window"

// windowRig is a server with one proxy listener, on a store, whose log the
// test reads.
func windowRig(t *testing.T, opts Options, more ...startOpt) (*rig, string) {
	t.Helper()
	ports := &testkit.Ports{}
	addr := ports.Hold(t)
	opts.Proxy = []ProxyListener{{Addr: addr}}
	return startServer(t, append([]startOpt{stored(), withOptions(opts), listenOn(ports)}, more...)...), addr
}

// sendReset sends a client's a:.
func sendReset(t *testing.T, conn net.Conn) {
	t.Helper()
	if _, err := conn.Write([]byte("a:\r\n")); err != nil {
		t.Fatal(err)
	}
}

// answeredList sends l: and reads its answer, which is the next line: the
// proxy takes a client's lines in their order, and writes nothing for an
// a: it refuses, so an L here says that the a: before got no reply.
func answeredList(t *testing.T, conn net.Conn, r *cube.Reader) {
	t.Helper()
	if _, err := conn.Write([]byte("l:\r\n")); err != nil {
		t.Fatal(err)
	}
	if m, err := r.Read(); err != nil || m.Type != 'L' {
		t.Fatalf("l: answered %v %v, want the device list", m, err)
	}
}

// resets counts the a: lines the fake Cube received.
func resets(rg *rig) int {
	n := 0
	for _, m := range rg.fc.Received() {
		if m.Type == 'a' {
			n++
		}
	}
	return n
}

func isRefusedReset(why string) func(event) bool {
	return func(ev event) bool {
		w, _ := ev.Summary["why"].(string)
		return ev.Kind == "proxy_reset_refused" && ev.Level == "warn" && ev.Source == "proxy" && w == why
	}
}

func isChange(action string) func(event) bool {
	return func(ev event) bool { return ev.Kind == "change" && ev.Summary["action"] == action }
}

func windowOpen(t *testing.T, rg *rig, path string) bool {
	t.Helper()
	var got struct {
		Open bool `json:"open"`
	}
	if code := getJSON(t, rg.ts, "", path, &got); code != 200 {
		t.Fatalf("GET %s: %d", path, code)
	}
	return got.Open
}

// A client's a: is not passed on and gets no reply while no window is
// open; in one it passes, the Cube's A: is the client's, and the window
// closes with it.
func TestProxyResetNeedsAnOpenWindow(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{})
	conn, r := proxyClient(t, addr)
	mark := logMark(t, rg.ts)
	sendReset(t, conn)
	answeredList(t, conn, r)
	_, mark = logAfter(t, mark, "the refusal", isRefusedReset(""))
	if n := resets(rg); n != 0 {
		t.Fatalf("the Cube got %d a: without a window", n)
	}

	if code, body := callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":30}`); code != 200 {
		t.Fatalf("open: %d %s", code, body)
	}
	_, mark = logAfter(t, mark, "the opening", isChange("cube.reset_window.open"))
	sendReset(t, conn)
	if m, err := r.Read(); err != nil || m.Type != 'A' {
		t.Fatalf("a: in the window answered %v %v", m, err)
	}
	ev, mark := logAfter(t, mark, "the passed a:", isChange(actionResetAccepted))
	if ev.Summary["target"] != "cube:KEQ0000100" || ev.Summary["remote"] != conn.LocalAddr().String() {
		t.Errorf("the passed line's summary: %v", ev.Summary)
	}
	if n := resets(rg); n != 1 {
		t.Fatalf("the Cube got %d a:, want 1", n)
	}
	if windowOpen(t, rg, resetWindowPath) {
		t.Error("the window stays open after the Cube's A:")
	}
}

// A window that ran out, and one closed by hand, pass nothing.
func TestProxyResetAfterTheWindow(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{})
	clock := testkit.NewClock(time.Now())
	rg.rt.reset.now = clock.Now
	conn, r := proxyClient(t, addr)

	refused := func(what string) {
		t.Helper()
		mark := logMark(t, rg.ts)
		sendReset(t, conn)
		answeredList(t, conn, r)
		logAfter(t, mark, what, func(ev event) bool { return ev.Kind == "proxy_reset_refused" })
		if n := resets(rg); n != 0 {
			t.Fatalf("%s: the Cube got %d a:", what, n)
		}
	}
	if code, body := callAPI(t, rg.ts, "POST", resetWindowPath, "", ""); code != 200 || !strings.Contains(body, `"seconds": 60`) {
		t.Fatalf("open with the default: %d %s", code, body)
	}
	clock.Add(59 * time.Second)
	if !windowOpen(t, rg, resetWindowPath) {
		t.Fatal("closed before its time")
	}
	clock.Add(time.Second)
	if windowOpen(t, rg, resetWindowPath) {
		t.Fatal("open after its time")
	}
	refused("refused after it ended")

	callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":300}`)
	if code, body := callAPI(t, rg.ts, "DELETE", resetWindowPath, "", ""); code != 200 || !strings.Contains(body, `"open": false`) {
		t.Fatalf("close: %d %s", code, body)
	}
	clock.Add(time.Second)
	// The equal refusal is counted, not written again (proxycount.go).
	sendReset(t, conn)
	answeredList(t, conn, r)
	if n := resets(rg); n != 0 {
		t.Fatalf("after a close the Cube got %d a:", n)
	}
}

// An a: the Cube does not answer leaves the window open, and while it
// waits another is refused.
func TestProxyResetOneAtATime(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{cubeOptions: func(c *cubelan.Options) { c.ReplyTimeout = testkit.Scale(2 * time.Second) }})
	conn, _ := proxyClient(t, addr)
	other, or := proxyClient(t, addr)
	callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":300}`)
	mark := logMark(t, rg.ts)
	rg.fc.SetSilent(true)
	t.Cleanup(func() { rg.fc.SetSilent(false) })
	sendReset(t, conn)
	testkit.Eventually(t, "the a: at the Cube", func() bool { return resets(rg) == 1 })
	sendReset(t, other)
	answeredList(t, other, or)
	_, mark = logAfter(t, mark, "the second refused", isRefusedReset("waiting"))
	logAfter(t, mark, "the first unanswered", isChange(actionResetUnanswered))
	if !windowOpen(t, rg, resetWindowPath) {
		t.Error("an unanswered a: closed the window")
	}
	if n := resets(rg); n != 1 {
		t.Errorf("the Cube got %d a:, want 1", n)
	}
}

// A CR, a NUL or another control character inside a line cannot carry an
// a: past the check.
func TestProxyResetNotSmuggledBehindAControlCharacter(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{})
	conn, r := proxyClient(t, addr)
	for _, c := range []string{"\r", "\x00", "\x01", "\t", "\x7f"} {
		if _, err := conn.Write([]byte("z:1e,G,01" + c + "a:\r\n")); err != nil {
			t.Fatal(err)
		}
	}
	answeredList(t, conn, r)
	for _, m := range rg.fc.Received() {
		if strings.Contains(m.Data, "a:") || m.Type == 'a' {
			t.Fatalf("the Cube got %q", m.Wire())
		}
	}
}

// A: is a: to the proxy: refused without a window, and sent as a: in one.
func TestProxyResetInCapitals(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{})
	conn, r := proxyClient(t, addr)
	if _, err := conn.Write([]byte("A:\r\n")); err != nil {
		t.Fatal(err)
	}
	answeredList(t, conn, r)
	for _, m := range rg.fc.Received() {
		if m.Type == 'A' || m.Type == 'a' {
			t.Fatalf("without a window the Cube got %q", m.Wire())
		}
	}
	callAPI(t, rg.ts, "POST", resetWindowPath, "", "")
	if _, err := conn.Write([]byte("A:\r\n")); err != nil {
		t.Fatal(err)
	}
	if m, err := r.Read(); err != nil || m.Type != 'A' || resets(rg) != 1 {
		t.Fatalf("A: in the window answered %v %v, %d a: at the Cube", m, err, resets(rg))
	}
}

// holdTurn holds the queue at a command that sends nothing, until
// release, so that what is enqueued meanwhile waits for its turn.
func holdTurn(t *testing.T, rg *rig) (release func()) {
	t.Helper()
	gate := &testkit.Gate{}
	release = gate.Hold()
	t.Cleanup(release)
	rg.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Lines: []cube.Message{cube.CmdGetNTP},
		Wanted: func() bool { gate.Pass(); return false }})
	gate.Held(t, "the queue held at a command's turn")
	return release
}

// waiting waits for a command to wait for its turn.
func waiting(t *testing.T, rg *rig) {
	t.Helper()
	testkit.Eventually(t, "a command waiting", func() bool { return rg.rt.queue.Len() == 1 })
}

// An a: that waits for its turn is not sent once the window is closed or
// over, the client is gone or the Cube is another.
func TestProxyResetAskedAgainAtItsTurn(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"closed", "closed and opened again", "over", "client gone", "another cube", "cube gone"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			rg, addr := windowRig(t, Options{})
			clock := testkit.NewClock(time.Now())
			rg.rt.reset.now = clock.Now
			conn, _ := proxyClient(t, addr)
			callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":30}`)
			mark := logMark(t, rg.ts)
			release := holdTurn(t, rg)
			sendReset(t, conn)
			waiting(t, rg)
			switch how {
			case "closed":
				if _, body := callAPI(t, rg.ts, "DELETE", resetWindowPath, "", ""); strings.Contains(body, "sending") {
					t.Errorf("close of a waiting a: says it is on its way: %s", body)
				}
			case "closed and opened again":
				callAPI(t, rg.ts, "DELETE", resetWindowPath, "", "")
				callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":30}`)
			case "over":
				clock.Add(31 * time.Second)
			case "client gone":
				// A line behind the a:, so that the client's end is read past it.
				if _, err := conn.Write([]byte("l:\r\n")); err != nil {
					t.Fatal(err)
				}
				conn.Close()
				testkit.Eventually(t, "the a: given up", func() bool { return rg.rt.queue.Len() == 0 })
			case "cube gone":
				rg.fc.Pause()
				testkit.Eventually(t, "the Cube gone", func() bool { return !rg.rt.client.Connected() })
			case "another cube":
				rg.rt.serialMu.Lock()
				rg.rt.serial = "KEQ0000999"
				rg.rt.serialMu.Unlock()
			}
			release()
			why := "dropped"
			if how == "cube gone" {
				why = "offline"
			}
			logAfter(t, mark, "the a: not sent", isRefusedReset(why))
			if n := resets(rg); n != 0 {
				t.Fatalf("the Cube got %d a:", n)
			}
		})
	}
}

// An a: whose answer is late keeps the Cube claimed until the queue is
// done with it, and closing the window says that it is on its way.
func TestProxyResetClaimedUntilAnswered(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{})
	conn, _ := proxyClient(t, addr)
	other, or := proxyClient(t, addr)
	callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":300}`)
	mark := logMark(t, rg.ts)
	rg.fc.SetSilent(true)
	t.Cleanup(func() { rg.fc.SetSilent(false) })
	sendReset(t, conn)
	testkit.Eventually(t, "the a: at the Cube", func() bool { return resets(rg) == 1 })
	if code, body := callAPI(t, rg.ts, "POST", factoryResetPath, "", "{}"); code != 409 || !strings.Contains(body, "cube_reset_running") {
		t.Errorf("the server's reset beside it: %d %s", code, body)
	}
	if _, body := callAPI(t, rg.ts, "DELETE", resetWindowPath, "", ""); !strings.Contains(body, `"sending": true`) {
		t.Errorf("close does not say that the a: is on its way: %s", body)
	}
	callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":300}`)
	sendReset(t, other)
	answeredList(t, other, or)
	logAfter(t, mark, "the second refused", isRefusedReset("waiting"))
}

// The reset waits for a restore or a settings run to be over, and for a
// change of the Cube's structure or configuration, and is refused while
// one goes.
func TestResetRefusedWhileTheCubeIsRewritten(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"restore", "settings run", "structure", "configuration"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			rg, addr := windowRig(t, Options{})
			conn, r := proxyClient(t, addr)
			callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":300}`)
			code, name := 0, ""
			switch how {
			case "restore":
				rg.rt.startRestore(&restoreRun{ID: restoreID(), State: "running"})
				code, name = 409, "restore_running"
			case "settings run":
				run := &configRun{id: restoreID(), kind: runKindSend, started: time.Now(), state: runRunning}
				if err := rg.rt.runs.start(run, func(context.Context, context.Context, int) {}); err != nil {
					t.Fatal(err)
				}
				code, name = 409, "config_run_running"
			case "structure":
				unlock, err := rg.rt.lockStructure(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(unlock)
			case "configuration":
				unlock, err := rg.rt.lockConfig(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(unlock)
			}
			mark := logMark(t, rg.ts)
			sendReset(t, conn)
			answeredList(t, conn, r)
			logAfter(t, mark, "the client's refused", isRefusedReset("busy"))
			if code != 0 { // the server's own waits for a lock instead
				if got, body := callAPI(t, rg.ts, "POST", factoryResetPath, "", "{}"); got != code || !strings.Contains(body, name) {
					t.Errorf("the server's reset: %d %s", got, body)
				}
			}
			if n := resets(rg); n != 0 {
				t.Fatalf("the Cube got %d a:", n)
			}
		})
	}
}

// Where the store holds a run that cannot be read, nothing says that no
// settings run goes: no reset.
func TestResetRefusedWhileAStoredRunCannotBeRead(t *testing.T) {
	t.Parallel()
	hour := settled(func(o *runTimes) { o.settle = time.Hour })
	r, st := killedRun(t, "kept", oneEco, `ALTER TABLE config_run_values RENAME TO lost`)
	from := r.lines.Mark()
	after := startedAgain(t, r, st, hour)
	if code, body := callAPI(t, after.ts, "POST", factoryResetPath, "", "{}"); code < 500 {
		t.Errorf("the server's reset: %d %s", code, body)
	}
	after.lines.HasNot(t, from, "a factory reset", cubewatch.Type('a'))
}

// A change that comes while the reset goes waits until the Cube is read
// again, and reaches it after that read's new connection.
func TestChangeWaitsForTheReadAfterAReset(t *testing.T) {
	t.Parallel()
	rg := startServer(t, stored())
	var mu sync.Mutex
	at := map[byte]int{}
	rg.fc.OnReceive(func(m cube.Message) {
		mu.Lock()
		defer mu.Unlock()
		if m.Type == 'a' || m.Type == 'm' {
			at[m.Type] = rg.fc.Connections()
		}
	})
	release := holdTurn(t, rg)
	done := make(chan error, 2)
	send := func(method, path, body string) {
		_, _, err := testkit.TryRequest(rg.ts.URL, method, path, "", body)
		done <- err
	}
	go send("POST", factoryResetPath, "{}")
	waiting(t, rg)
	go send("PUT", "/api/v1/cubes/KEQ0000100/rooms/1", `{"name":"Afterwards"}`)
	testkit.Eventually(t, "the change waiting for the lock", func() bool { return rg.rt.queue.Len() == 1 })
	release()
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if at['a'] == 0 || at['m'] <= at['a'] {
		t.Errorf("a: on connection %d, m: on %d", at['a'], at['m'])
	}
}

// A Cube that is not the one asked for, at its address now, is sent no
// reset, by the server or by a client.
func TestResetRefusedForAnotherCubeAtTheAddress(t *testing.T) {
	t.Parallel()
	fc, second := cubewatch.Start(t, cubewatch.WithGreeting(recorded(t)))
	ports := &testkit.Ports{}
	addr := ports.Hold(t)
	rg := startServer(t, stored(), withOptions(Options{Proxy: []ProxyListener{{Serial: "KEQ0000200", Addr: addr}}}), listenOn(ports),
		alsoCube(CubeConfig{Serial: "KEQ0000200", Addr: second}))
	conn, r := proxyClient(t, addr)
	const path = "/api/v1/cubes/KEQ0000200/"
	code, body := callAPI(t, rg.ts, "POST", path+"factory-reset", "", "{}")
	if code != 409 || !strings.Contains(body, "cube_reset_wrong_cube") {
		t.Errorf("the server's reset: %d %s", code, body)
	}
	callAPI(t, rg.ts, "POST", path+"proxy/reset-window", "", "")
	sendReset(t, conn)
	answeredList(t, conn, r)
	testkit.Eventually(t, "the client's refused", func() bool {
		var lines []event
		getJSON(t, rg.ts, "", path+"log", &lines)
		return slices.ContainsFunc(lines, isRefusedReset("cube"))
	})
	for _, m := range fc.Received() {
		if m.Type == 'a' {
			t.Fatal("the other Cube got an a:")
		}
	}
}

// The window of one Cube is not another's.
func TestResetWindowIsItsCubesAlone(t *testing.T) {
	t.Parallel()
	_, second := cubewatch.Start(t, cubewatch.WithGreeting(recorded(t)))
	rg, _ := windowRig(t, Options{}, alsoCube(CubeConfig{Serial: "KEQ0000200", Addr: second}))
	callAPI(t, rg.ts, "POST", resetWindowPath, "", `{"seconds":300}`)
	if !windowOpen(t, rg, resetWindowPath) {
		t.Fatal("not open")
	}
	if windowOpen(t, rg, "/api/v1/cubes/KEQ0000200/proxy/reset-window") {
		t.Error("the other Cube's window is open")
	}
}

// Who may open and close the window: the owner, and a role given
// factory.reset; reading it needs read.
func TestResetWindowNeedsFactoryReset(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := rg.s.opts.Store
	if _, err := st.AddRole(context.Background(), store.Role{Key: "resetter", Capabilities: []string{"read", "factory.reset"}}, 0); err != nil {
		t.Fatal(err)
	}
	owner := userToken(t, st, "o", store.RoleOwner)
	manager := userToken(t, st, "m", store.RoleManager)
	given := userToken(t, st, "g", "resetter")
	for _, c := range []struct {
		who, method, token string
		want               int
	}{
		{"owner opens", "POST", owner, 200},
		{"manager opens", "POST", manager, 403},
		{"manager closes", "DELETE", manager, 403},
		{"manager reads", "GET", manager, 200},
		{"a given role opens", "POST", given, 200},
		{"a given role closes", "DELETE", given, 200},
	} {
		code, text := callAPI(t, rg.ts, c.method, resetWindowPath, c.token, "")
		if code != c.want {
			t.Errorf("%s: %d %s, want %d", c.who, code, text, c.want)
		}
		if c.want == 403 && !isRefusal(code, text, 403, "capability_required", `{"capability":"factory.reset"}`, `capability "factory.reset" required`) {
			t.Errorf("%s: %s", c.who, text)
		}
	}
	for _, bad := range []string{`{"seconds":0}`, `{"seconds":301}`, `{"seconds":9223372036854775807}`} {
		code, text := callAPI(t, rg.ts, "POST", resetWindowPath, owner, bad)
		var e struct{ Code string }
		json.Unmarshal([]byte(text), &e)
		if code != 400 || e.Code != "reset_window_seconds_invalid" {
			t.Errorf("%s: %d %s", bad, code, text)
		}
	}
}

// A client's a: while the Cube is not connected is refused as that, not as
// another Cube's.
func TestProxyResetWithoutTheCube(t *testing.T) {
	t.Parallel()
	rg, addr := windowRig(t, Options{})
	conn, r := proxyClient(t, addr)
	callAPI(t, rg.ts, "POST", resetWindowPath, "", "")
	mark := logMark(t, rg.ts)
	rg.fc.Pause()
	testkit.Eventually(t, "the Cube gone", func() bool { return !rg.rt.client.Connected() })
	sendReset(t, conn)
	answeredList(t, conn, r)
	logAfter(t, mark, "the refusal", isRefusedReset("offline"))
}

// A withdrawn a:, answered already, is not marked as on its way by a
// command's turn that comes late.
func TestResetGateMarksOnlyAResetUnderWay(t *testing.T) {
	t.Parallel()
	g := &resetGate{}
	g.open(time.Minute, 0, 0)
	gen, _, _, _, ok := g.claimWindow()
	if !ok {
		t.Fatal("not claimed")
	}
	g.answered(false)
	if g.send(gen) {
		t.Error("an answered a: may still be sent")
	}
	g.sendOwn()
	if _, on := g.state()["sending"]; on {
		t.Error("an answered a: is said to be on its way")
	}
}
