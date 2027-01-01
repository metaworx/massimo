// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"database/sql"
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
	for _, want := range []string{"stays by design", "provider links", "the settings file's key", "the maintenance key", "massimo user added -since"} {
		if !strings.Contains(out, want) {
			t.Errorf("end-keys does not say %q: %s", want, out)
		}
	}
	if _, err := runUserWith(t, "", "token", "olga", "-label", store.BootstrapLabel); err == nil {
		t.Error("a key under the settings file's label")
	}

	audit, err := st.AuditList(ctx, time.Time{}, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]int{}
	for _, e := range audit {
		if strings.HasPrefix(e.Action, "auth.") {
			rows[e.Action]++
			if d := string(e.Detail); !strings.Contains(d, `"settings_key_spared":`) {
				t.Errorf("audit row without the settings key: %s", d)
			} else if strings.Contains(d, "olga") || strings.Contains(d, code) || e.Remote != store.RemoteCLI || e.EffectiveUserID != 0 {
				t.Errorf("audit row: %s %s", e.Action, d)
			}
		}
	}
	if len(rows) != 3 || rows["auth.end_sessions"] != 1 || rows["auth.remove_passwords"] != 1 || rows["auth.end_keys"] != 1 {
		t.Errorf("audit rows: %v", rows)
	}

	out, err = runUserWith(t, "", "added", "-since", "2020-01-02")
	if err != nil || !strings.Contains(out, "olga") || !strings.Contains(out, "removed since") || !strings.Contains(out, "retention of 365 days") {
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

// The command says how many addresses it sets back and what stops working,
// asks, and records a count and no address (AP IncidentTools v1.3, Block 9).
func TestConfirmAddressesCommand(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	olga, err := st.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	const address = "olga@example.org"
	if _, err := st.SetEmail(ctx, olga.ID, address, now, olga.ID); err != nil {
		t.Fatal(err)
	}
	link := store.LinkHash("a link of a test")
	if err := st.NewMailLink(ctx, link, store.LinkVerify, olga.ID, address, now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.RedeemMailLink(ctx, link, store.LinkVerify, now, func(tx *sql.Tx, l store.MailLink) error {
		return st.VerifyEmail(ctx, tx, l, now)
	}); err != nil || !ok {
		t.Fatal(ok, err)
	}
	verified := func() string {
		t.Helper()
		e, _, err := st.UserEmail(ctx, olga.ID)
		if err != nil {
			t.Fatal(err)
		}
		return e.Verified()
	}
	const cmd = "confirm-addresses"
	if _, err := runUserWith(t, "y\n", cmd); err == nil || !strings.Contains(err.Error(), "-all") {
		t.Errorf("without -all: %v", err)
	}
	if _, err := runUserWith(t, "y\n", cmd, "-all", "olga"); err == nil {
		t.Error("with a name")
	}
	out, err := runUserWith(t, "n\n", cmd, "-all")
	for _, want := range []string{"confirmed again: 1", "no password reset by mail", "no mail to them as a manager", "security notices while it waits", "for 7 days after", "[y/N]"} {
		if !strings.Contains(out, want) {
			t.Errorf("the question lacks %q: %s", want, out)
		}
	}
	if err == nil || verified() != address {
		t.Fatalf("refused: %v, verified %q", err, verified())
	}
	out, err = runUserWith(t, "", cmd, "-all", "-yes")
	if err != nil || !strings.Contains(out, "1 address(es) to be confirmed again") || strings.Contains(out, "[y/N]") || verified() != "" {
		t.Fatalf("done: %q %v, verified %q", out, err, verified())
	}
	audit, err := st.AuditList(ctx, time.Time{}, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	rows := 0
	for _, e := range audit {
		if e.Action == "auth.confirm_addresses" {
			rows++
			if d := string(e.Detail); !strings.Contains(d, `"addresses":1`) || strings.Contains(d, "@") || e.Remote != store.RemoteCLI {
				t.Errorf("audit row: %s", d)
			}
		}
	}
	if rows != 1 {
		t.Errorf("%d audit rows", rows)
	}
	if out, err = runUserWith(t, "", "added", "-since", "2020-01-02"); err != nil || !strings.Contains(out, "auth.confirm_addresses") {
		t.Errorf("added: %q %v", out, err)
	}
}

// A settings file whose token is no key of the store's is said, and no key
// is spared.
func TestEndKeysWithAnUnmatchedToken(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	t.Setenv(tokenVar, "a-token-the-server-never-saw")
	ctx := context.Background()
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	olga, err := st.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, key, err := st.AddToken(ctx, olga.ID, store.TokenAPI, store.BootstrapLabel, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	out, err := runUserWith(t, "", "end-keys", "-all", "-yes")
	if err != nil || !strings.Contains(out, "matches no live key") || !strings.Contains(out, "after changing the line, reload or restart the server") {
		t.Fatalf("end-keys: %q %v", out, err)
	}
	if _, ok, _ := st.TokenByHash(ctx, store.HashToken(key)); ok {
		t.Error("the key lives")
	}
}

// The two steps that remove passwords say the cut-off of the reset by mail, or
// that it is off, and how many it admits, before they ask and after; the two
// flags are refused together, for a time to come and with end-sessions.
func TestInvalidateCommandsResetByMail(t *testing.T) {
	clearCubeEnv(t)
	dir := t.TempDir()
	t.Setenv(env.DataVar, dir)
	ctx := context.Background()
	st, err := store.Open(dir, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	vic, err := st.AddUser(ctx, store.User{Name: "vic", Role: store.RoleViewer}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	// the server's zone, not the process's, is the one a date counts in
	if err := st.SetSetting(ctx, store.TimeZoneKey, "Asia/Tokyo"); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(-40 * 24 * time.Hour)
	if _, err := st.SetEmail(ctx, vic.ID, "vic@example.org", at, 0); err != nil {
		t.Fatal(err)
	}
	hash := store.LinkHash("vic")
	if err := st.NewMailLink(ctx, hash, store.LinkVerify, vic.ID, "vic@example.org", at.Add(time.Hour), at); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.RedeemMailLink(ctx, hash, store.LinkVerify, at, func(tx *sql.Tx, l store.MailLink) error {
		return st.VerifyEmail(ctx, tx, l, at)
	}); err != nil || !ok {
		t.Fatal(ok, err)
	}

	for _, args := range [][]string{
		{"end-sessions", "-all", "-no-reset-by-mail"},
		{"end-sessions", "-all", "-addresses-before", "2026-01-02"},
		{"remove-passwords", "-all", "-addresses-before", "2026-01-02", "-no-reset-by-mail"},
		{"end-keys", "-all", "-addresses-before", "2999-01-02"},
		{"remove-passwords", "-all", "-addresses-before", "soon"},
		{"remove-passwords", "-all", "-addresses-before", "0001-01-01"},
	} {
		if out, err := runUserWith(t, "y\n", args...); err == nil {
			t.Errorf("%v accepted: %s", args, out)
		}
	}
	if u, _, err := st.User(ctx, "vic"); err != nil || !u.HasPassword {
		t.Fatalf("a refused command changed something: %v", err)
	}
	for _, c := range []struct {
		flags []string
		want  []string
	}{
		{nil, []string{"reset by mail: for addresses confirmed before ", "will be admitted to it: 1", "reset by mail is not on at this server"}},
		{[]string{"-addresses-before", "2000-01-02"}, []string{"confirmed before 2000-01-02T00:00:00+09:00 (time zone Asia/Tokyo)", "will be admitted to it: 0",
			"since 2000-01-02T00:00:00+09:00 that will be set back to be confirmed again: 1"}},
		{[]string{"-no-reset-by-mail"}, []string{"reset by mail: off", "will be admitted to it: 0"}},
	} {
		out, _ := runUserWith(t, "n\n", append([]string{"remove-passwords", "-all"}, c.flags...)...)
		for _, want := range c.want {
			if !strings.Contains(out, want) {
				t.Errorf("%v: no %q in %s", c.flags, want, out)
			}
		}
	}
	out, err := runUserWith(t, "", "remove-passwords", "-all", "-yes")
	if err != nil || !strings.Contains(out, "will be admitted to it: 1") || !strings.Contains(out, "are admitted to it: 1") {
		t.Fatalf("remove-passwords: %q %v", out, err)
	}
	// vic has no password left and keeps the mark; off is the stricter choice
	out, err = runUserWith(t, "", "end-keys", "-all", "-yes", "-no-reset-by-mail")
	if err != nil || !strings.Contains(out, "are admitted to it: 0") {
		t.Fatalf("end-keys: %q %v", out, err)
	}
	audit, err := st.AuditList(ctx, time.Time{}, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	details := map[string]string{}
	for _, e := range audit {
		details[e.Action] = string(e.Detail)
	}
	// what a reader of the log alone sees says nothing of the reset by mail
	lines, err := st.Events(ctx, store.EventQuery{Server: true, Limit: 100})
	if err != nil || len(lines) == 0 {
		t.Fatal(len(lines), err)
	}
	for _, line := range lines {
		if strings.Contains(string(line.Data), "reset_") || strings.Contains(string(line.Data), "set_back") {
			t.Errorf("a reader's line: %s %s", line.Kind, line.Data)
		}
	}
	if d := details["auth.remove_passwords"]; !strings.Contains(d, `"reset_admitted":1`) || !strings.Contains(d, `"reset_before":"`) || strings.Contains(d, "example.org") {
		t.Errorf("remove-passwords' row: %s", d)
	}
	if d := details["auth.end_keys"]; !strings.Contains(d, `"reset_before":"off"`) || !strings.Contains(d, `"reset_admitted":0`) {
		t.Errorf("end-keys' row: %s", d)
	}
}
