// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// The wakeups on demand (AP ClockWakeup v1.1, Block 2). TestRepairNeedsRepair
// (repair_api_test.go) refuses them without repair.

// A room's wakeup sends z:1e,G,<room>, a device's z:1e,D,<rf>, the
// device named by its radio address or by its serial, one in no room
// included (copyGreeting's copyNew, TEQ0000001); each answers that the
// Cube accepted its line, with the line and the budget.
func TestWakeups(t *testing.T) {
	t.Parallel()
	r := startServer(t, repairing())
	received := cubewatch.Lines(r.fc)
	for _, c := range []struct{ path, line string }{
		{"/rooms/1/wakeup", "z:1e,G,01"},
		{"/devices/0a010a/wakeup", "z:1e,D,0a010a"},
		{"/devices/TEQ0000001/wakeup", "z:1e,D,0a0b0c"},
	} {
		sent := received.Mark()
		code, out := do(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100"+c.path, "")
		budget, _ := out["budget"].(map[string]any)
		if code != 200 || out["ok"] != true || out["accepted"] != true || out["line"] != c.line || budget == nil || budget["duty_cycle_pct"] == nil {
			t.Fatalf("POST %s: %d %v", c.path, code, out)
		}
		sameLines(t, received, sent, []string{c.line})
	}
}

// A wakeup is refused, nothing sent, for a room or a device the Cube does
// not have, with the codes the other routes give them (404), and for a
// bad room or device, a virtual wall thermostat and the Cube itself
// (400).
func TestWakeupRefused(t *testing.T) {
	t.Parallel()
	r := startServer(t)
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	for _, c := range []struct {
		path   string
		status int
		code   string // "" for none
		error  string
	}{
		{"/rooms/9/wakeup", 404, "room_unknown", "no room 9"},
		{"/rooms/0/wakeup", 400, "", `bad room id "0"`},
		{"/devices/0a0fff/wakeup", 404, "device_unknown", "no device 0a0fff"},
		{"/devices/MEQ0000999/wakeup", 404, "device_unknown", "no device MEQ0000999"},
		{"/devices/xyz/wakeup", 400, "", `bad device "xyz": a radio address of six hex digits, or a serial number`},
		{"/devices/room-1/wakeup", 400, "", "the virtual wall thermostat of room 1 is no device of the Cube: wake its room"},
		{"/devices/room-9/wakeup", 404, "room_unknown", "no room 9"},
		{"/devices/0a0107/wakeup", 400, "", "device 0a0107 is the Cube itself"},
	} {
		code, text := callAPI(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100"+c.path, "", "")
		if code != c.status || answerCode(text) != c.code || errorOf(text) != c.error {
			t.Errorf("POST %s: %d %s, want %d %q %s", c.path, code, text, c.status, c.error, c.code)
		}
	}
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent %v", cubewatch.Strings(got))
	}
}

// A wakeup waits for the queue's holds as every radio command does: with
// too few memory slots free it goes only once the hold has passed, which
// the test holds until it has seen nothing sent ("A write's deadline",
// docs/testing.md).
func TestWakeupWaitsForTheHolds(t *testing.T) {
	t.Parallel()
	r := startServer(t, editOptions(func(o *Options) { o.Queue.SlotWait = time.Millisecond }))
	r.fc.SetFreeSlots(2)
	// A radiogram's answer reads the slots.
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	release := r.holdQueue()
	answered := make(chan reply, 1)
	go func() { answered <- tryDo(r.ts, "POST", "/api/v1/cubes/KEQ0000100/rooms/6/wakeup", "") }()
	r.queueHeld()
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent within the hold: %v", cubewatch.Strings(got))
	}
	release()
	testkit.Eventually(t, "the wakeup's answer", func() bool { return len(answered) == 1 })
	if a := <-answered; a.err != nil {
		t.Fatal(a.err)
	} else if a.code != 200 {
		t.Fatalf("the wakeup: %d %v", a.code, a.out)
	}
	sameLines(t, received, sent, []string{"z:1e,G,06"})
}
