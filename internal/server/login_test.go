// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// A login answers a session that works until it is logged out; wrong
// pairs, disabled users and API keys are refused where they should be.
func TestLogin(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", DisplayName: "Anna", Role: store.RoleOperator}, "pw", 0)
	if err != nil {
		t.Fatal(err)
	}
	st.AddUser(ctx, store.User{Name: "nopw", Role: store.RoleViewer}, "", 0)
	before := time.Now()
	code, text := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"Anna","password":"pw","label":"test browser"}`)
	after := time.Now()
	if code != 200 {
		t.Fatalf("login: %d %s", code, text)
	}
	var sess struct {
		Token        string    `json:"token"`
		ExpiresAt    time.Time `json:"expires_at"`
		User         userView  `json:"user"`
		Role         roleRef   `json:"role"`
		Capabilities []string  `json:"capabilities"`
	}
	json.Unmarshal([]byte(text), &sess)
	if len(sess.Token) != 64 || sess.User.Name != "anna" || sess.User.DisplayName != "Anna" || sess.Role.Key != store.RoleOperator ||
		strings.Join(sess.Capabilities, ",") != "backup,configure,discover,lock,notifications,preferences,read,setpoint" || sess.User.LastLoginAt == nil {
		t.Fatalf("session %+v", sess)
	}
	// The session's end went through the store in milliseconds.
	testkit.Between(t, "the session's end", sess.ExpiresAt, before.Truncate(time.Millisecond), after, SessionLifetime)
	if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", sess.Token, ""); code != 200 {
		t.Fatalf("session on a route: %d", code)
	}
	code, text = callAPI(t, ts, "GET", "/api/v1/me", sess.Token, "")
	var me meView
	json.Unmarshal([]byte(text), &me)
	if code != 200 || me.Mode != "users" || me.User == nil || me.User.Name != "anna" || me.Token == nil || me.Token.Kind != store.TokenSession || me.Token.Label != "test browser" || me.Setup || len(me.Capabilities) != 8 {
		t.Fatalf("me: %d %+v", code, me)
	}
	tokens, _ := st.Tokens(ctx, anna.ID)
	if len(tokens) != 1 || tokens[0].LastUsedFrom != "127.0.0.1" || tokens[0].LastUsedAt.IsZero() {
		t.Fatalf("session row %+v", tokens)
	}

	for _, c := range []struct {
		body string
		want int
	}{
		{`{"user":"anna","password":"wrong"}`, 401},
		{`{"user":"nobody","password":"pw"}`, 401},
		{`{"user":"nopw","password":""}`, 400},
		{`{"user":"nopw","password":"x"}`, 401},
		{`{"user":"anna"}`, 400},
		{`nope`, 400},
	} {
		if code, text := callAPI(t, ts, "POST", "/api/v1/login", "", c.body); code != c.want {
			t.Errorf("login %s: %d %s, want %d", c.body, code, text, c.want)
		}
	}
	st.UpdateUser(ctx, "anna", func(u *store.User) error { u.Disabled = true; return nil }, 0)
	if code, text := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"pw"}`); code != 403 || !strings.Contains(text, "disabled") {
		t.Fatalf("disabled user's login: %d %s", code, text)
	}
	st.UpdateUser(ctx, "anna", func(u *store.User) error { u.Disabled = false; return nil }, 0)

	// A user whose role is disabled logs in and is refused every route.
	st.SetRoleDisabled(ctx, store.RoleOperator, true, 0)
	code, text = callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"pw"}`)
	if code != 200 {
		t.Fatalf("login with a disabled role: %d %s", code, text)
	}
	st.SetRoleDisabled(ctx, store.RoleOperator, false, 0)

	// Logout ends the session; an API key is not a session.
	if code, _ := callAPI(t, ts, "POST", "/api/v1/logout", "secret", ""); code != 400 {
		t.Fatalf("logout with a key: %d", code)
	}
	if code, _ := callAPI(t, ts, "POST", "/api/v1/logout", sess.Token, ""); code != 200 {
		t.Fatalf("logout: %d", code)
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes", sess.Token, ""); code != 401 {
		t.Fatalf("session after logout: %d", code)
	}
	if code, _ := callAPI(t, ts, "POST", "/api/v1/logout", sess.Token, ""); code != 401 {
		t.Fatalf("logout twice: %d", code)
	}
}

// The name of a failed sign-in is what anyone typed: the log takes it
// cut, by either way to sign in with a password.
func TestLoginNameLogBounded(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")), withLog(nil), quiet())
	// the limit falls inside one of these two-byte characters
	long := "a" + strings.Repeat("é", 100_000)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"`+long+`","password":"wrong"}`); code != 401 {
		t.Fatalf("login: %d %.200s", code, text)
	}
	// the OPAQUE route takes a body of 8 KiB (maxOpaqueBody): a name of 6001 bytes, the cut inside it as well
	if _, code, text := opaqueSignIn(t, r.ts, long[:6001], "wrong", ""); code != 401 {
		t.Fatalf("login by OPAQUE: %d %.200s", code, text)
	}
	cut := long[:store.MaxUserName+utf8.UTFMax-1]
	for _, line := range r.log.Since(0, nil) {
		if len(line.Line) > 1000 {
			t.Errorf("a log line of %d bytes: %.150s", len(line.Line), line)
		}
	}
	if n := r.log.Count(0, testkit.Msg("login failed", "user", cut)); n != 2 {
		t.Errorf("%d failed sign-ins of the name cut, not 2", n)
	}
	var lines []struct{ Summary struct{ User string } }
	if code := getJSON(t, r.ts, "secret", "/api/v1/log?kind=login_failed", &lines); code != 200 || len(lines) != 2 {
		t.Fatalf("the log: %d, %d lines", code, len(lines))
	}
	for _, line := range lines {
		if line.Summary.User != cut {
			t.Errorf("the log's line has a user of %d bytes: %.300q", len(line.Summary.User), line.Summary.User)
		}
	}
}

// The longest name a user may have is kept whole: that user is told of a
// failed sign-in of its own by it.
func TestLoginNameOfFullLengthKeptWhole(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	name := strings.Repeat("a", store.MaxUserName)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"`+name+`","password":"wrong"}`); code != 401 {
		t.Fatalf("login: %d %.200s", code, text)
	}
	var lines []struct{ Summary struct{ User string } }
	if code := getJSON(t, r.ts, "secret", "/api/v1/log?kind=login_failed", &lines); code != 200 || len(lines) != 1 || lines[0].Summary.User != name {
		t.Errorf("the log: %d %v", code, lines)
	}
}

// A longer name, cut for the log, is no user's: not that of the user
// whose name of full length it begins with, the next character being
// one of more than a byte.
func TestLoginNameLongerThanAnyIsNobodys(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	name := strings.Repeat("a", store.MaxUserName)
	for _, typed := range []string{name + "é" + name, name + "a" + name} {
		if code, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"`+typed+`","password":"wrong"}`); code != 401 && code != 429 {
			t.Fatalf("login: %d %.200s", code, text)
		}
	}
	var lines []struct{ Summary struct{ User string } }
	if code := getJSON(t, r.ts, "secret", "/api/v1/log?kind=login_failed", &lines); code != 200 || len(lines) != 2 {
		t.Fatalf("the log: %d, %d lines", code, len(lines))
	}
	for _, line := range lines {
		if u := line.Summary.User; len(u) <= store.MaxUserName || len(u) > store.MaxUserName+utf8.UTFMax {
			t.Errorf("a name of %d bytes in the log: %.20q", len(u), u)
		}
	}
}

// The audit's rows of a sign-in take the name cut too, each step's: a
// password's, the start and the finish by OPAQUE, and a one-time code's.
func TestLoginNameAuditBounded(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	// the limit falls inside one of these two-byte characters
	long := "a" + strings.Repeat("é", 3000)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"`+long+`","password":"wrong"}`); code != 401 {
		t.Fatalf("login: %d %.200s", code, text)
	}
	if _, code, text := opaqueSignIn(t, r.ts, long, "wrong", ""); code != 401 {
		t.Fatalf("login by OPAQUE: %d %.200s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/login/code", "", `{"user":"`+long+`","code":"abcde-fghij"}`); code != 403 {
		t.Fatalf("login by a one-time code: %d %.200s", code, text)
	}
	rows := auditRows(t, r.ts, "secret", "")
	if len(rows) != 4 {
		t.Errorf("%d rows, not one of the password, two by OPAQUE and one of the code", len(rows))
	}
	for _, row := range rows {
		if want := "user:" + long[:store.MaxUserName+utf8.UTFMax-1]; row.Target != want {
			t.Errorf("the row %s has a target of %d bytes: %.300q", row.Action, len(row.Target), row.Target)
		}
	}
}

// Failed logins count against the user name as well as the address.
func TestLoginLockout(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.AuthFailures = 3
	r := startServer(t, withOptions(opts))
	ts, s := r.ts, r.s
	st := s.opts.Store
	st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleViewer}, "pw", 0)
	for i := 0; i < 2; i++ {
		if code, _ := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"wrong"}`); code != 401 {
			t.Fatalf("failure %d: %d", i+1, code)
		}
	}
	// A success forgets the failures of both keys.
	if code, _ := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"pw"}`); code != 200 {
		t.Fatal("right password after two failures")
	}
	for i := 0; i < 3; i++ {
		callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"wrong"}`)
	}
	l := st.Lockout(3, time.Minute, 5*time.Minute)
	if d, _ := l.LockedFor(t.Context(), store.LockoutUser("anna")); d == 0 {
		t.Fatal("the user name is not locked")
	}
	if d, _ := l.LockedFor(t.Context(), store.LockoutAddr("127.0.0.1")); d == 0 {
		t.Fatal("the address is not locked")
	}
	if code, _ := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"pw"}`); code != 429 {
		t.Fatalf("login while locked: %d", code)
	}
}

// An address signs in once at a time: while its sign-in runs another is
// 429 with Retry-After and counts as no failure; once it is done the
// next goes through. A full set of addresses signing in is 503.
func TestLoginOneAtATime(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.AuthFailures = 2
	rg := startServer(t, withOptions(opts))
	ts, s := rg.ts, rg.s
	s.opts.Store.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleViewer}, "pw", 0)
	login := func(password string) *http.Response {
		t.Helper()
		resp, _ := testkit.Request(t, ts.URL, "POST", "/api/v1/login", "", `{"user":"anna","password":"`+password+`"}`, testkit.WithoutToken())
		return resp
	}
	key := store.LockoutAddr("127.0.0.1")
	if ok, _ := s.signIns.claim(key); !ok {
		t.Fatal("the address is signing in already")
	}
	for range 3 {
		if r := login("wrong"); r.StatusCode != 429 || r.Header.Get("Retry-After") != "1" {
			t.Fatalf("a second sign-in: %d, Retry-After %q", r.StatusCode, r.Header.Get("Retry-After"))
		}
	}
	s.signIns.release(key)
	if r := login("pw"); r.StatusCode != 200 {
		t.Fatalf("once the first is done: %d", r.StatusCode)
	}
	if len(s.signIns.keys) != 0 {
		t.Fatalf("claims kept after the sign-in: %v", s.signIns.keys)
	}

	for i := range maxTracked {
		s.signIns.claim("addr:192.0.2." + strconv.Itoa(i))
	}
	if r := login("pw"); r.StatusCode != 503 || r.Header.Get("Retry-After") == "" {
		t.Fatalf("with every slot of the set taken: %d", r.StatusCode)
	}
}

// GET /api/v1/me in every mode, and the login's answers outside users
// mode.
func TestMeModes(t *testing.T) {
	t.Parallel()
	read := func(ts string) meView {
		var me meView
		json.Unmarshal([]byte(ts), &me)
		return me
	}
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")))
	open, s := r.ts, r.s
	code, text := callAPI(t, open, "GET", "/api/v1/me", "", "")
	if me := read(text); code != 200 || me.Mode != "open" || me.User != nil || !me.Setup || len(me.Capabilities) != len(capabilities) {
		t.Fatalf("open: %d %+v", code, text)
	}
	if code, text := callAPI(t, open, "POST", "/api/v1/login", "", `{"user":"a","password":"b"}`); code != 409 || !strings.Contains(text, "no users yet") {
		t.Fatalf("login on an open server: %d %s", code, text)
	}
	userToken(t, s.opts.Store, "anna", store.RoleViewer)
	if code, _ := callAPI(t, open, "GET", "/api/v1/me", "", ""); code != 401 {
		t.Fatalf("me without a token in users mode: %d", code)
	}

	legacy := startServer(t, withOptions(Options{Token: "secret"})).ts
	code, text = callAPI(t, legacy, "GET", "/api/v1/me", "secret", "")
	if me := read(text); code != 200 || me.Mode != "token" || me.User != nil || me.Setup {
		t.Fatalf("token mode: %d %s", code, text)
	}
	if code, _ := callAPI(t, legacy, "POST", "/api/v1/login", "", `{"user":"a","password":"b"}`); code != 409 {
		t.Fatalf("login without a store: %d", code)
	}
	if code, _ := callAPI(t, legacy, "POST", "/api/v1/logout", "secret", ""); code != 400 {
		t.Fatalf("logout without a store: %d", code)
	}
	none := startServer(t).ts
	code, text = callAPI(t, none, "GET", "/api/v1/me", "", "")
	if me := read(text); code != 200 || me.Mode != "none" {
		t.Fatalf("no authentication: %d %s", code, text)
	}
}

// A sign-in with the purpose proof answers a proof of the password for
// the asks, good once, and makes no session (AP KeyLife v1.3, Block 9,
// D31-A); a wrong password counts as a sign-in's does; with the password
// sign-in off it is refused as a sign-in is; another purpose is 400.
func TestLoginProof(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.AuthFailures = 2
	r := startServer(t, withOptions(opts))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"placeholder-pass-1","purpose":"proof"}`)
	var got struct {
		Proof     string    `json:"proof"`
		ExpiresAt time.Time `json:"expires_at"`
		Token     string    `json:"token"`
	}
	if json.Unmarshal([]byte(text), &got); code != 200 || got.Proof == "" || got.Token != "" || got.ExpiresAt.IsZero() {
		t.Fatalf("the proof: %d %s", code, text)
	}
	if tokens, _ := st.Tokens(ctx, anna.ID); len(tokens) != 0 {
		t.Errorf("a session made: %+v", tokens)
	}
	for i, want := range []bool{true, false} {
		if _, ok, err := s.redeemProof(ctx, got.Proof, anna.ID, s.askNow()); err != nil || ok != want {
			t.Errorf("the proof at use %d: %v %v, want %v: good once", i+1, ok, err, want)
		}
	}
	if code, _ := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"placeholder-pass-1","purpose":"session"}`); code != 400 {
		t.Errorf("another purpose: %d", code)
	}
	for range 2 {
		if code, _ := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"wrong","purpose":"proof"}`); code != 401 {
			t.Errorf("a wrong password: %d", code)
		}
	}
	if d, _ := st.Lockout(2, time.Minute, 5*time.Minute).LockedFor(ctx, store.LockoutUser("anna")); d == 0 {
		t.Error("the wrong passwords are not counted")
	}
	if err := st.SetSetting(ctx, store.PasswordLoginKey, false); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"placeholder-pass-1","purpose":"proof"}`); code != 403 || answerCode(text) != "login_password_off" {
		t.Errorf("the password sign-in off: %d %s", code, text)
	}
}
