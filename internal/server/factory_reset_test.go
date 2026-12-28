// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

const factoryResetPath = "/api/v1/cubes/KEQ0000100/factory-reset"

// quickReplies has the server give up on a Cube's reply soon.
func quickReplies(c *cubelan.Options) { c.ReplyTimeout = testkit.Scale(2 * time.Second) }

// The server's factory reset sends a: to the Cube, with no window open,
// answers accepted on the Cube's A: alone, writes the line with it, and
// closes a window that was open.
func TestFactoryResetAcceptedByTheCube(t *testing.T) {
	t.Parallel()
	rg := startServer(t, stored())
	callAPI(t, rg.ts, "POST", resetWindowPath, "", "")
	mark := logMark(t, rg.ts)
	code, body := callAPI(t, rg.ts, "POST", factoryResetPath, "", "{}")
	if code != 200 || !strings.Contains(body, `"accepted": true`) {
		t.Fatalf("factory reset: %d %s", code, body)
	}
	if n := resets(rg); n != 1 {
		t.Fatalf("the Cube got %d a:, want 1", n)
	}
	for _, m := range rg.fc.Received() {
		if m.Type == 'a' && m.Wire() != "a:\r\n" {
			t.Errorf("the Cube got %q", m.Wire())
		}
	}
	ev, _ := logAfter(t, mark, "the reset's line", isChange("cube.factory_reset"))
	if ev.Summary["target"] != "cube:KEQ0000100" {
		t.Errorf("the line's summary: %v", ev.Summary)
	}
	if windowOpen(t, rg, resetWindowPath) {
		t.Error("the window stays open after an accepted reset")
	}
}

// An a: without the Cube's A: is no reset taken as done: the request
// fails and says it may or may not have been done, the line says so, and
// while one waits another is refused. A Cube that is not connected is
// sent nothing.
func TestFactoryResetWithoutTheCubesAnswer(t *testing.T) {
	t.Parallel()
	rg := startServer(t, stored(), withOptions(Options{cubeOptions: quickReplies}))
	mark := logMark(t, rg.ts)
	rg.fc.SetSilent(true)
	t.Cleanup(func() { rg.fc.SetSilent(false) })
	type answer struct {
		code int
		body string
		err  error
	}
	first := make(chan answer, 1)
	go func() {
		resp, body, err := testkit.TryRequest(rg.ts.URL, "POST", factoryResetPath, "", "{}")
		if err != nil {
			first <- answer{err: err}
			return
		}
		first <- answer{code: resp.StatusCode, body: body}
	}()
	testkit.Eventually(t, "the a: at the Cube", func() bool { return resets(rg) == 1 })
	if code, body := callAPI(t, rg.ts, "POST", factoryResetPath, "", "{}"); code != 409 || !strings.Contains(body, "cube_reset_running") {
		t.Errorf("a second reset: %d %s", code, body)
	}
	got := <-first
	if got.err != nil || got.code != 502 || !strings.Contains(got.body, "cube_reset_not_confirmed") {
		t.Fatalf("an unanswered reset: %d %s %v", got.code, got.body, got.err)
	}
	logAfter(t, mark, "the unanswered line", isChange(actionResetNotConfirmed))
	for _, e := range logLines(t, mark, isChange("cube.factory_reset")) {
		t.Errorf("a line says it was done: %v", e.Summary)
	}
	// Until the Cube is read again, nothing else may rewrite it.
	ctx, cancel := context.WithTimeout(t.Context(), testkit.Scale(200*time.Millisecond))
	defer cancel()
	if unlock, err := rg.rt.lockStructure(ctx); err == nil {
		unlock()
		t.Fatal("the structure lock is free before the Cube is read again")
	}
	rg.fc.SetSilent(false)
	testkit.Eventually(t, "the locks released", func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), testkit.Scale(time.Millisecond))
		defer cancel()
		unlock, err := rg.rt.lockStructure(ctx)
		if err != nil {
			return false
		}
		unlock()
		return true
	})
}

// A Cube that is not connected is refused and sent nothing.
func TestFactoryResetNotConnected(t *testing.T) {
	t.Parallel()
	rg := startServer(t, stored())
	rg.fc.Pause()
	testkit.Eventually(t, "the Cube gone", func() bool { return !rg.rt.client.Connected() })
	if code, body := callAPI(t, rg.ts, "POST", factoryResetPath, "", "{}"); code != 503 || !strings.Contains(body, "cube_not_connected") {
		t.Fatalf("a reset without the Cube: %d %s", code, body)
	}
	if n := resets(rg); n != 0 {
		t.Fatalf("the Cube got %d a:", n)
	}
}

// Who may reset a Cube: the owner, and a role given factory.reset.
func TestFactoryResetNeedsItsCapability(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := rg.s.opts.Store
	if _, err := st.AddRole(context.Background(), store.Role{Key: "resetter", Capabilities: []string{"read", "factory.reset"}}, 0); err != nil {
		t.Fatal(err)
	}
	manager := userToken(t, st, "m", store.RoleManager)
	code, text := callAPI(t, rg.ts, "POST", factoryResetPath, manager, "{}")
	if !isRefusal(code, text, 403, "capability_required", `{"capability":"factory.reset"}`, `capability "factory.reset" required`) {
		t.Fatalf("a manager: %d %s", code, text)
	}
	if n := resets(rg); n != 0 {
		t.Fatalf("the Cube got %d a:", n)
	}
	testkit.Eventually(t, "the Cube", rg.rt.client.Connected)
	if code, text := callAPI(t, rg.ts, "POST", factoryResetPath, userToken(t, st, "g", "resetter"), "{}"); code != 200 {
		t.Fatalf("a given role: %d %s", code, text)
	}
}

// An a: the server never wrote is not reported as one that may have been
// done.
func TestResetOutcomeOfAnUnsentLine(t *testing.T) {
	t.Parallel()
	rg := startServer(t)
	rg.fc.Pause()
	testkit.Eventually(t, "the Cube gone", func() bool { return !rg.rt.client.Connected() })
	_, err := rg.rt.client.Send(t.Context(), cube.Message{Type: 'a'})
	if !cubelan.Unsent(err) {
		t.Fatalf("Send without the Cube: %v", err)
	}
	if sent, _ := resetOutcome(engine.Result{Sent: 1, Err: err}); sent {
		t.Error("taken as sent")
	}
}

// A Cube that goes while the server's reset waits for its turn is not
// connected, not another Cube.
func TestFactoryResetCubeGoneAtItsTurn(t *testing.T) {
	t.Parallel()
	rg := startServer(t, stored())
	release := holdTurn(t, rg)
	type answer struct {
		code int
		body string
		err  error
	}
	got := make(chan answer, 1)
	go func() {
		resp, body, err := testkit.TryRequest(rg.ts.URL, "POST", factoryResetPath, "", "{}")
		if err != nil {
			got <- answer{err: err}
			return
		}
		got <- answer{code: resp.StatusCode, body: body}
	}()
	waiting(t, rg)
	rg.fc.Pause()
	testkit.Eventually(t, "the Cube gone", func() bool { return !rg.rt.client.Connected() })
	release()
	if a := <-got; a.err != nil || a.code != 503 || !strings.Contains(a.body, "cube_not_connected") {
		t.Fatalf("the reset: %d %s %v", a.code, a.body, a.err)
	}
}

// The locks of a reset are released where the runtime ends, at the Cube's
// removal or the server's stop: its queue has drained and resolves nothing
// enqueued afterwards.
func TestResetLocksReleasedWithTheRuntime(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"removed", "stopped"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			rg := startServer(t, stored())
			testkit.Eventually(t, "the Cube", rg.rt.client.Connected)
			if how == "removed" {
				rg.s.stopRuntime(rg.rt)
			} else {
				rg.stop()
			}
			released := make(chan struct{})
			rg.rt.afterReset(func() { close(released) })
			select {
			case <-released:
			case <-time.After(testkit.Scale(5 * time.Second)):
				t.Fatal("the locks are held for good")
			}
		})
	}
}
