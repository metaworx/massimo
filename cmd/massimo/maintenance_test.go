// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// runMaintenanceWith runs massimo maintenance and returns what it printed.
func runMaintenanceWith(t *testing.T, args ...string) (string, error) {
	t.Helper()
	testkit.Swapping(t)
	var out bytes.Buffer
	stdout = &out
	defer func() { stdout = nil }()
	err := runMaintenance(args)
	return out.String(), err
}

// The command's three forms against a store in a temporary directory.
func TestMaintenanceCommands(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	for _, cmd := range []string{"on", "off", "status"} {
		if _, err := runMaintenanceWith(t, cmd); err == nil || !strings.Contains(err.Error(), "no store") {
			t.Errorf("%s without a store: %v", cmd, err)
		}
	}
	if _, err := os.Stat(store.Path(dir)); !os.IsNotExist(err) {
		t.Fatalf("a store was made: %v", err)
	}
	for _, args := range [][]string{{"add", "vera", "-role", "viewer", "-no-password"}, {"add", "anna", "-role", "owner", "-no-password"}} {
		if _, err := runUserWith(t, "", args...); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := runMaintenanceWith(t, "status"); err != nil || !strings.Contains(out, "maintenance mode is off") {
		t.Errorf("status: %q %v", out, err)
	}
	for _, args := range [][]string{{"on", "-proxies", "close"}, {"on", "-user", "nobody"}, {"on", "now"}, {"off", "now"}} {
		if _, err := runMaintenanceWith(t, args...); err == nil {
			t.Errorf("%v: taken", args)
		}
	}
	out, err := runMaintenanceWith(t, "on", "-proxies", "keep")
	if err != nil || !strings.Contains(out, "maintenance key of anna") {
		t.Fatalf("on: %q %v", out, err)
	}
	key := regexp.MustCompile(`(?m)^[0-9a-f]{64}$`).FindString(out)
	if key == "" {
		t.Fatalf("no key printed: %q", out)
	}
	st := storekit.Open(t, dir)
	m, err := st.Maintenance(ctx)
	if err != nil || !m.On || !m.KeepProxies || m.KeyHash != store.HashToken(key) || m.By != store.RemoteCLI || m.Since.IsZero() {
		t.Fatalf("setting: %+v %v", m, err)
	}
	if out, err := runMaintenanceWith(t, "status"); err != nil || !strings.Contains(out, "is on since") || !strings.Contains(out, "proxies: kept open") ||
		!strings.Contains(out, "for anna, 0 session(s)") || strings.Contains(out, key) {
		t.Errorf("status: %q %v", out, err)
	}
	if out, err := runMaintenanceWith(t, "on", "-user", "vera"); err != nil || !strings.Contains(out, "maintenance key of vera") ||
		!strings.Contains(out, "closes its proxies") {
		t.Errorf("on again: %q %v", out, err)
	}
	if out, err := runMaintenanceWith(t, "status"); err != nil || !strings.Contains(out, "proxies: closed by a running server") {
		t.Errorf("status without -proxies keep: %q %v", out, err)
	}
	// The alert a server raised for the mode on: off's line settles it.
	on := store.Event{Kind: "maintenance", Source: "server", Level: store.LevelWarn, Time: time.Now(),
		Data: []byte(`{"kind":"maintenance","source":"server","level":"warn","summary":{"on":true}}`)}
	if err := st.InsertEvent(ctx, on); err != nil {
		t.Fatal(err)
	}
	alert, err := st.NewestEventID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, open, err := st.OpenEvent(ctx, alert); err != nil || !open {
		t.Fatalf("the alert before off: open %v (%v)", open, err)
	}
	if out, err := runMaintenanceWith(t, "off"); err != nil || !strings.Contains(out, "maintenance mode is off") {
		t.Errorf("off: %q %v", out, err)
	}
	if _, open, err := st.OpenEvent(ctx, alert); err != nil || open {
		t.Errorf("the alert after off: open %v (%v)", open, err)
	}
	if m, err := st.Maintenance(ctx); err != nil || m.On {
		t.Errorf("after off: %+v %v", m, err)
	}
	if out, err := runMaintenanceWith(t, "off"); err != nil || !strings.Contains(out, "off already") {
		t.Errorf("off twice: %q %v", out, err)
	}
	rows, err := st.AuditList(ctx, time.Time{}, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	var actions []string
	for _, r := range rows {
		if strings.HasPrefix(r.Action, "maintenance.") {
			if r.Remote != store.RemoteCLI || strings.Contains(string(r.Detail), key) {
				t.Errorf("row %+v", r)
			}
			actions = append(actions, r.Action)
		}
	}
	if len(actions) != 4 {
		t.Errorf("audit rows %v", actions)
	}
}

// The maintenance key is for no user that reaches its apartments alone:
// its session could not switch the mode off. Nothing is switched on then.
func TestMaintenanceRefusesAScopedUser(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	for _, args := range [][]string{{"add", "anna", "-role", "owner", "-no-password"}, {"add", "gina", "-role", "guest", "-no-password"}} {
		if _, err := runUserWith(t, "", args...); err != nil {
			t.Fatal(err)
		}
	}
	out, err := runMaintenanceWith(t, "on", "-user", "gina")
	if err == nil || !strings.Contains(err.Error(), "could not switch the mode off") || strings.Contains(out, "maintenance key") {
		t.Errorf("on -user gina: %q %v", out, err)
	}
	if m, err := storekit.Open(t, dir).Maintenance(context.Background()); err != nil || m.On {
		t.Errorf("after the refusal: %+v %v", m, err)
	}
}
