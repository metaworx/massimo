// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// A step run beside the running server: an ended session and an ended key
// are refused, the streams end at their next check, the settings file's key
// goes on, and the owners' codes sign in, the second factor still asked.
func TestInvalidatedCredentials(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	r := newSecondRig(t)
	st := r.st
	anna, err := st.AddUserOpaque(ctx, store.User{Name: "olga", Role: store.RoleOwner}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	fred, err := st.AddUserOpaque(ctx, store.User{Name: "fred", Role: store.RoleOwner}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetFactor(ctx, fred.ID, []byte("placeholder-secret-0"), 0); err != nil {
		t.Fatal(err)
	}
	_, session, err := st.AddSession(ctx, anna.ID, "browser", time.Now().Add(time.Hour), false)
	if err != nil {
		t.Fatal(err)
	}
	_, key, err := st.AddToken(ctx, anna.ID, store.TokenAPI, "a key", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	me := func(token string, want int) {
		t.Helper()
		if code := getJSON(t, r.ts, token, "/api/v1/me", nil); code != want {
			t.Errorf("me: %d, want %d", code, want)
		}
	}
	me(session, 200)
	stream := openStream(t, r.ts, session)

	// a sign-in by OPAQUE under way when the passwords go
	_, code, body, finish := opaqueStart(t, r.ts, "olga", secondPassword, "")
	if code != 200 {
		t.Fatalf("start: %d %s", code, body)
	}

	done, err := st.RemoveAllPasswords(ctx)
	if err != nil {
		t.Fatal(err)
	}
	me(session, 401)
	me(key, 200)
	r.s.streamNudge.nudge()
	testkit.Eventually(t, "the end of the ended session's stream", stream.Ended)
	if code, body := finish(); code != 401 {
		t.Errorf("a sign-in started before: %d %s", code, body)
	}
	codes := map[string]string{}
	for _, o := range done.Owners {
		codes[o.Name] = o.Code
	}
	if a := r.loginWithCode(t, "olga", codes["olga"]); a.status != 200 {
		t.Errorf("olga's code: %d %s", a.status, a.text)
	}
	if a := r.loginWithCode(t, "fred", codes["fred"]); a.status != 200 || a.Second == "" || a.Token != "" {
		t.Errorf("fred's code, the second factor first: %d %s", a.status, a.text)
	}

	if _, err := st.EndAllKeys(ctx, "secret"); err != nil {
		t.Fatal(err)
	}
	me(key, 401)
	me("secret", 200)

	for _, k := range []string{store.AuthInvalidatedKey, store.KeysInvalidatedKey, store.InvalidationUntoldKey} {
		if code, body := callAPI(t, r.ts, "PUT", "/api/v1/settings", "secret", `{"`+k+`":"2026-01-02T03:04:05Z"}`); code != 400 {
			t.Errorf("PUT %s: %d %s", k, code, body)
		}
	}
}

// The providers' answer says when the passwords were removed, to everyone,
// for 14 days.
func TestPasswordsRemovedHeader(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Now())
	r := startServer(t, withOptions(storeOptionsAt(t, t.TempDir(), "secret", clock.Now)))
	header := func() string {
		t.Helper()
		resp, body := callWith(t, r.ts, "GET", "/api/v1/login/providers", "", "", nil)
		if resp.StatusCode != 200 {
			t.Fatalf("providers: %d %s", resp.StatusCode, body)
		}
		if got := resp.Header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control: %q", got)
		}
		return resp.Header.Get(PasswordsRemovedHeader)
	}
	if got := header(); got != "" {
		t.Errorf("before: %q", got)
	}
	if _, err := r.st.RemoveAllPasswords(t.Context()); err != nil {
		t.Fatal(err)
	}
	want := clock.Now().Local().Format(time.DateOnly)
	if got := header(); got != want {
		t.Errorf("after: %q, want %q", got, want)
	}
	clock.Add(14*24*time.Hour - time.Minute)
	if got := header(); got != want {
		t.Errorf("on the last day: %q", got)
	}
	clock.Add(time.Minute)
	if got := header(); got != "" {
		t.Errorf("after 14 days: %q", got)
	}
}

// Every action that massimo user added lists by its whole name is one the
// audit writes: a route's, or one a handler renames its row to.
func TestAuditedActionsAreActions(t *testing.T) {
	t.Parallel()
	written := append(slices.Collect(maps.Values(actions)), renamedActions...)
	for _, a := range store.AuditedActions {
		if !slices.Contains(written, a) {
			t.Errorf("%s is no action of a route", a)
		}
	}
}

// A sign-in by a one-time code begun before the passwords were removed
// gets no session at its end.
func TestCodeSignInBegunBeforeThePasswordsStep(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	_, code := r.newCodeUser(t, "nina", store.RoleViewer)
	step := r.passwordStepWith(t, "nina", code)
	if _, err := r.st.RemoveAllPasswords(t.Context()); err != nil {
		t.Fatal(err)
	}
	if a := r.choose(t, step, typed); a.status == 200 || a.Token != "" {
		t.Errorf("finished after the step: %d %s", a.status, a.text)
	}
	if r.user(t, "nina").HasPassword {
		t.Error("a password was set after the step")
	}
}

// Nobody makes a key under the label of the settings file's.
func TestSettingsKeyLabelReserved(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	r.withPassword(t, "anna", store.RoleViewer)
	status, text := callAPI(t, r.ts, "POST", "/api/v1/users/anna/tokens", r.owner, `{"label":" `+store.BootstrapLabel+` "}`)
	if status != 400 || !strings.Contains(text, "token_label_reserved") {
		t.Errorf("%d %s", status, text)
	}
}
