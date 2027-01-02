// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// jsonLines reads a JSON log's lines.
func jsonLines(t *testing.T, text string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(text), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not JSON: %q", l)
		}
		out = append(out, m)
	}
	return out
}

// An event's line says its level, its source and kind, its Cube, device,
// serial, command and who started it, then its summary; a server's job
// that failed says so in its message; a line below the logger's level is
// not written.
func TestEventLine(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	ev := event{Kind: "backup", Source: "system", Level: "info", Device: "0a0101", Serial: "MEQ0000101", Command: 7,
		By: &eventUser{Name: "anna"}, Summary: map[string]any{"reason": "manual", "id": 3}}
	eventLine(log, "KEQ0000100", ev)
	ev.Level, ev.Error, ev.By, ev.userID = "warn", "disk full", nil, 4
	eventLine(log, "KEQ0000100", ev)
	eventLine(log, "", event{Kind: "hello", Source: "cube", Level: "debug"})
	eventLine(log, "", event{Kind: "server_started", Source: "system", Level: "info", Summary: map[string]any{"version": "v1"}})
	lines := jsonLines(t, buf.String())
	if len(lines) != 3 {
		t.Fatalf("%d lines:\n%s", len(lines), buf.String())
	}
	want := map[string]any{"level": "INFO", "msg": "backup taken", "source": "system", "kind": "backup", "cube": "KEQ0000100", "device": "0a0101",
		"serial": "MEQ0000101", "command": float64(7), "by": "anna", "reason": "manual", "id": float64(3)}
	for k, v := range want {
		if lines[0][k] != v {
			t.Errorf("the backup's line: %s = %v, want %v", k, lines[0][k], v)
		}
	}
	if l := lines[1]; l["level"] != "WARN" || l["msg"] != "backup failed" || l["error"] != "disk full" || l["user_id"] != float64(4) {
		t.Errorf("the failed backup's line: %v", l)
	}
	if l := lines[2]; l["msg"] != "server started" || l["cube"] != nil || l["version"] != "v1" {
		t.Errorf("the server's line: %v", l)
	}
}

// Every event the server keeps is one line of the process log, and the
// line and the row say the same: the Cube's connection and its devices'
// states, each once, with no second line of the server's or the Cube
// client's saying it again.
func TestEventLinesMatchTheRows(t *testing.T) {
	t.Parallel()
	log, logs := testkit.LogWatch(nil)
	rg := startServer(t, stored(), withOptions(Options{Logger: log}))
	s, st := rg.s, rg.st
	s.logServer(systemEvent("backups_pruned", 0, map[string]any{"removed": 2}))
	// The connect burst, which the start has through the pump, and the
	// line just kept, once the writer has written them.
	rows := storekit.Events(t, st, store.EventQuery{CubeID: 1, Server: true})
	states := 0
	for _, r := range rows {
		if r.Kind == "state" {
			states++
		}
	}
	if states < 6 {
		t.Fatalf("the connect burst in the store: %d state rows", states)
	}
	// A line of its own for each row: the lines of the last rows may come
	// after the rows.
	type key struct{ kind, source, device, level string }
	keyOf := func(l testkit.Record) (key, bool) {
		kind, ok := l.Attrs["kind"]
		return key{kind, l.Attrs["source"], l.Attrs["device"], strings.ToLower(l.Level.String())}, ok
	}
	var lines []func(testkit.Record) bool
	want := map[key]int{}
	for _, r := range rows {
		if r.Level < store.LevelInfo {
			continue
		}
		k := key{r.Kind, r.Source, r.Device, store.LevelName(r.Level)}
		want[k]++
		lines = append(lines, func(l testkit.Record) bool {
			got, ok := keyOf(l)
			return ok && got == k
		})
	}
	logs.AwaitAll(t, 0, "a line for each row", lines...)
	// Each once: once the pump has handled the connect burst, which it
	// writes the lines of, as many lines say a row's kind, source, device
	// and level as rows do.
	pumpSync(t, s)
	got := map[key]int{}
	for _, l := range logs.Since(0, nil) {
		if k, ok := keyOf(l); ok && want[k] > 0 {
			got[k]++
		}
	}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("%d lines of %+v, want %d, one for each row", got[k], k, n)
		}
	}
	for _, l := range logs.Since(0, nil) {
		if _, ok := l.Attrs["kind"]; !ok && (l.Msg == "device state" || l.Msg == "cube connected") {
			t.Errorf("a line of %v without kind: %v", l.Attrs["source"], l)
		}
	}
}

// A step's line says its state, a hold's what the radio waits for.
func TestEventMessages(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		ev   event
		want string
	}{
		{event{Kind: "command", Summary: map[string]any{"state": "acknowledged"}}, "command acknowledged"},
		{event{Kind: "command", Summary: map[string]any{"state": "failed", "more": 3, "like": int64(4711)}}, "3 more failed commands of proxy clients like #4711"},
		{event{Kind: "command", Summary: map[string]any{"state": "failed", "more": 1}}, "1 more failed command of proxy clients"},
		{event{Kind: "command", Summary: map[string]any{"rest": true, "more": 7, "like": int64(4711)}}, "7 more failed commands of proxy clients, for other devices or rooms"},
		{event{Kind: "hold", Summary: map[string]any{"reason": engine.HoldDutyCycle}}, "radio duty cycle exhausted, holding radio commands until the budget is read again"},
		{event{Kind: "hold", Summary: map[string]any{"reason": engine.HoldMemorySlots}}, "few free memory slots on the cube, holding radio commands"},
		{event{Kind: "login_failed"}, "login failed"},
		{event{Kind: "login_pending"}, "login pending"},
		{event{Kind: "restart", Error: "no"}, "restart not started"},
		{event{Kind: "proxy_refused", Summary: map[string]any{"why": "connections"}}, "proxy: too many connections from the address, refusing client"},
		{event{Kind: "proxy_refused", Summary: map[string]any{"why": "cube not connected"}}, "proxy: cube not connected, refusing client"},
		{event{Kind: "proxy_discarded", Summary: map[string]any{"why": "rate"}}, "proxy: too many radio commands a minute, answering client with a discard"},
		{event{Kind: "proxy_discarded", Summary: map[string]any{"duty_pct": 80}}, "proxy: duty cycle exhausted, answering client with a discard"},
		{event{Kind: "proxy_command_refused", Summary: map[string]any{"line": "s", "why": "zero_address"}}, "proxy: a command to radio address 000000 refused"},
	} {
		if got := eventMessage(c.ev); got != c.want {
			t.Errorf("%s: %q, want %q", c.ev.Kind, got, c.want)
		}
	}
}

// A level nobody knows, which the event is kept with as info, is said.
func TestUnknownEventLevelIsSaid(t *testing.T) {
	t.Parallel()
	r := startServer(t, withLog(slog.LevelInfo), quiet())
	m := r.log.Mark()
	r.rt.emit(event{Kind: "backup", Level: "loud", Time: time.Now()})
	r.log.Await(t, m, "the line of the unknown level",
		testkit.MsgAt(slog.LevelError, "log: an event of an unknown level, kept as info", "level", "loud"))
}
