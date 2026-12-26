// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
)

func TestInvalidateCommands(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	t.Setenv(tokenVar, "the-settings-token-of-a-test")
	ctx := context.Background()
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	olga, err := st.AddUserOpaque(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Bootstrap(ctx, "the-settings-token-of-a-test"); err != nil {
		t.Fatal(err)
	}
	_, key, err := st.AddToken(ctx, olga.ID, store.TokenAPI, "a key", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.AddSession(ctx, olga.ID, "browser", time.Now().Add(time.Hour), false); err != nil {
		t.Fatal(err)
	}
	password := func() bool {
		t.Helper()
		u, _, err := st.User(ctx, "olga")
		if err != nil {
			t.Fatal(err)
		}
		return u.HasPassword
	}
	for _, cmd := range []string{"end-sessions", "remove-passwords", "end-keys"} {
		if _, err := runUserWith(t, "y\n", cmd); err == nil || !strings.Contains(err.Error(), "-all") {
			t.Errorf("%s without -all: %v", cmd, err)
		}
		if _, err := runUserWith(t, "y\n", cmd, "-all", "olga"); err == nil {
			t.Errorf("%s with a name", cmd)
		}
		out, err := runUserWith(t, "n\n", cmd, "-all")
		if err == nil || !strings.Contains(out, "[y/N]") || !strings.Contains(out, "What stops working") || !strings.Contains(out, "Ways back") {
			t.Errorf("%s refused: %q %v", cmd, out, err)
		}
	}
	if !password() {
		t.Fatal("a refused command changed something")
	}
	out, err := runUserWith(t, "y\n", "end-sessions", "-all")
	if err != nil || !strings.Contains(out, "1 session(s) ended") || strings.Contains(out, "one-time code of") || !password() {
		t.Fatalf("end-sessions: %q %v", out, err)
	}
	if _, err := runMaintenanceWith(t, "on"); err != nil {
		t.Fatal(err)
	}
	codeOf := regexp.MustCompile(`one-time code of olga: ([a-z2-7]{5}-[a-z2-7]{5})\n`)
	out, err = runUserWith(t, "", "remove-passwords", "-all", "-yes")
	if err != nil || codeOf.FindString(out) == "" || strings.Contains(out, "[y/N]") || !strings.Contains(out, "maintenance mode is on") || password() {
		t.Fatalf("remove-passwords: %q %v", out, err)
	}
	out, err = runUserWith(t, "yes\n", "end-keys", "-all")
	if err != nil || codeOf.FindString(out) == "" || !strings.Contains(out, tokenVar+" in ") || !strings.Contains(out, "not ended") {
		t.Fatalf("end-keys: %q %v", out, err)
	}
	if _, ok, _ := st.TokenByHash(ctx, store.HashToken(key)); ok {
		t.Error("the key lives")
	}
	code := codeOf.FindStringSubmatch(out)[1]

	audit, err := st.AuditList(ctx, time.Time{}, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]int{}
	for _, e := range audit {
		if strings.HasPrefix(e.Action, "auth.") {
			rows[e.Action]++
			if d := string(e.Detail); strings.Contains(d, "olga") || strings.Contains(d, code) || e.Remote != store.RemoteCLI || e.EffectiveUserID != 0 {
				t.Errorf("audit row: %s %s", e.Action, d)
			}
		}
	}
	if len(rows) != 3 || rows["auth.end_sessions"] != 1 || rows["auth.remove_passwords"] != 1 || rows["auth.end_keys"] != 1 {
		t.Errorf("audit rows: %v", rows)
	}

	out, err = runUserWith(t, "", "added", "-since", "2020-01-02")
	if err != nil || !strings.Contains(out, "olga") || !strings.Contains(out, "removed since") {
		t.Errorf("added: %q %v", out, err)
	}
	for _, args := range [][]string{{"added"}, {"added", "-since", "yesterday"}, {"added", "-since", "2020-01-02", "olga"}} {
		if _, err := runUserWith(t, "", args...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
	after, err := st.AuditList(ctx, time.Time{}, 100, "")
	if err != nil || len(after) != len(audit) {
		t.Errorf("added wrote an audit row: %d %d %v", len(audit), len(after), err)
	}
}
