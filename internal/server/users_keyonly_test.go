// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"errors"
	"net/http/httptest"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// keyOnlyRig is a server over a store with the roles and users the removal
// of another's password (Key only, AP Dropdowns v1.6, Block 17) is tried with:
// the keeper, a role with users; the warden, one with users and passwords; the
// limiter, one with users and lock, which a second factor can be required
// for without taking users from it; the greeter, a role with guests alone,
// which outranks a guest; and a manager, who holds passwords and guests.
type keyOnlyRig struct {
	*rig
	keeper, manager, greeter string // their API keys
}

func newKeyOnlyRig(t *testing.T, mod ...func(*Options)) keyOnlyRig {
	t.Helper()
	opts := storeOptions(t, t.TempDir(), "secret")
	for _, m := range mod {
		m(&opts)
	}
	r := startServer(t, withOptions(opts))
	st := r.st
	for _, role := range []store.Role{
		{Key: "keeper", Capabilities: []string{"read", "preferences", "notifications", "users", "units.read"}},
		{Key: "warden", Capabilities: []string{"read", "preferences", "notifications", "users", "passwords", "units.read"}},
		{Key: "limiter", Capabilities: []string{"read", "preferences", "notifications", "users", "lock", "units.read"}},
		{Key: "greeter", Capabilities: []string{"read", "setpoint", "configure", "guests", "units.read"}},
	} {
		if _, err := st.AddRole(t.Context(), role, 0); err != nil {
			t.Fatal(err)
		}
	}
	return keyOnlyRig{rig: r, keeper: userToken(t, st, "keeper1", "keeper"), manager: userToken(t, st, "manager1", store.RoleManager),
		greeter: userToken(t, st, "greeter1", "greeter")}
}

// target adds a user with a password, a second factor and a session, and
// returns its API key and its session.
func (r keyOnlyRig) target(t *testing.T, name, role string) (key, session string) {
	t.Helper()
	key, u := keyWithPassword(t, r.st, name, role, "pw-"+name+"-1")
	if _, err := r.st.SetFactor(t.Context(), u.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	return key, signedIn(t, r.st, name)
}

// plain adds a user with a password and nothing else, and returns its API
// key.
func (r keyOnlyRig) plain(t *testing.T, name, role string) string {
	t.Helper()
	key, _ := keyWithPassword(t, r.st, name, role, "pw-"+name+"-1")
	return key
}

// is says whether the user has a password and a second factor, read from the
// store.
func (r keyOnlyRig) is(t *testing.T, name string) (password, factor bool) {
	t.Helper()
	u, ok, err := r.st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	return u.HasPassword, u.HasFactor
}

// Another user's password removed by a holder of users takes the second
// factor with its recovery codes, and a pending one-time code, in the same
// request; the user's sessions end and its API keys stay; the request is the
// user's change line, saying what it took. A second factor goes by a
// signed-in session, a pending code by a key too.
func TestKeyOnlyByUsersTakesAllThree(t *testing.T) {
	t.Parallel()
	r := newKeyOnlyRig(t)
	ts, st := r.ts, r.st
	key, session := r.target(t, "viewer1", store.RoleViewer)
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", session, ""); code != 200 {
		t.Fatalf("the session before: %d %s", code, text)
	}
	keeper := signedIn(t, st, "keeper1")
	code, text := callAPI(t, ts, "PUT", "/api/v1/users/viewer1", keeper, `{"display_name":"Vera","password":""}`)
	if u := decodeUserView(text); code != 200 || u.HasPassword || u.SecondFactor || u.DisplayName != "Vera" {
		t.Fatalf("PUT, the password removed by users: %d %s", code, text)
	}
	if password, factor := r.is(t, "viewer1"); password || factor {
		t.Errorf("after: password %v, factor %v", password, factor)
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/me", session, ""); code != 401 {
		t.Errorf("the session after: %d, want 401", code)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", key, ""); code != 200 {
		t.Errorf("the key after: %d %s", code, text)
	}
	lines := changeSummaries(t, r.rig, "user.update", "user:viewer1")
	if len(lines) != 1 {
		t.Fatalf("%d change lines of the user: %v", len(lines), lines)
	}
	changes, _ := lines[0]["changes"].(map[string]any)
	factor, _ := changes["second_factor"].(map[string]any)
	if factor["from"] != true || factor["to"] != false || changes["setup_code"] != nil {
		t.Errorf("the change line: %v", changes)
	}

	// a pending code, a user with no factor: it goes, and the line says so
	cora, err := st.AddUser(t.Context(), store.User{Name: "cora", Role: store.RoleViewer}, "pw-cora-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.MakeSetupCode(t.Context(), cora.ID, store.SetupCodeUse{}); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/users/cora", r.keeper, ""); code != 200 || decodeUserView(text).SetupCodeExpiresAt == nil {
		t.Fatalf("cora's code before: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "PUT", "/api/v1/users/cora", r.keeper, `{"password":""}`)
	if u := decodeUserView(text); code != 200 || u.HasPassword || u.SetupCodeExpiresAt != nil {
		t.Fatalf("PUT, a pending code: %d %s", code, text)
	}
	if _, ok, _ := st.SetupCodeOf(t.Context(), cora.ID); ok {
		t.Error("the code stayed")
	}
	lines = changeSummaries(t, r.rig, "user.update", "user:cora")
	if len(lines) != 1 {
		t.Fatalf("%d change lines of cora: %v", len(lines), lines)
	}
	changes, _ = lines[0]["changes"].(map[string]any)
	code2, _ := changes["setup_code"].(map[string]any)
	if code2["from"] != true || code2["to"] != false || changes["second_factor"] != nil {
		t.Errorf("cora's change line: %v", changes)
	}

	// the server's own key holds users with no rank to keep: it removes too,
	// of a user without a factor
	r.plain(t, "viewer2", store.RoleViewer)
	if code, text := callAPI(t, ts, "PUT", "/api/v1/users/viewer2", "secret", `{"password":""}`); code != 200 {
		t.Errorf("the settings file's key: %d %s", code, text)
	}
	if password, factor := r.is(t, "viewer2"); password || factor {
		t.Errorf("viewer2 after: password %v, factor %v", password, factor)
	}
}

// Key only on a user with a second factor, which it takes away, is the rule of
// a reset of one (mayReset): an API key used directly, a key switched to
// manage users, the settings file's key and a limited session are refused,
// with the reset's codes, before anything is written, the display name of the
// same request included; the same keys remove a password of a user without a
// factor; a signed-in session that is not limited removes a user's factor
// with it, as a reset does.
func TestKeyOnlyOfAFactorNeedsASignedInSession(t *testing.T) {
	t.Parallel()
	r := newKeyOnlyRig(t)
	ts, st, ctx := r.ts, r.st, t.Context()
	key, session := r.target(t, "viewer1", store.RoleViewer)
	keeper, _, _ := st.User(ctx, "keeper1")
	_, switched, err := st.AddKey(ctx, keeper.ID, store.KeyOptions{Label: "switched", ManagesUsers: true,
		AllowedFrom: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}})
	if err != nil {
		t.Fatal(err)
	}
	// a holder of users with a factor of its own, whose sessions are limited
	// once lock needs one: made now, marked below
	r.target(t, "limiter1", "limiter")
	limiter1, _, _ := st.User(ctx, "limiter1")

	// untouched says that the refused request wrote nothing
	untouched := func(what string) {
		t.Helper()
		u, _, _ := st.User(ctx, "viewer1")
		if !u.HasPassword || !u.HasFactor || u.DisplayName == "Changed" {
			t.Errorf("%s: the refused request wrote: %+v", what, u)
		}
		if code, text := callAPI(t, ts, "GET", "/api/v1/me", session, ""); code != 200 {
			t.Errorf("%s: the user's session ended: %d %s", what, code, text)
		}
	}
	refused := func(what, bearer, body, errCode, errText string) {
		t.Helper()
		code, text := callAPI(t, ts, "PUT", "/api/v1/users/viewer1", bearer, body)
		if code != 403 || answerCode(text) != errCode || errorOf(text) != errText {
			t.Errorf("%s: %d %s, want 403 %s %q", what, code, text, errCode, errText)
		}
		untouched(what)
	}
	const reset = "another user's second factor is reset, and a one-time code made for them, by a signed-in user, never with an API key, or with massimo on the server"
	const named = `{"display_name":"Changed","password":""}`
	refused("a plain API key", r.keeper, named, "2fa_reset_session", reset)
	refused("a key switched to manage users", switched, named, "2fa_reset_session", reset)
	refused("the settings file's key", "secret", named, "2fa_reset_session", reset)
	refused("a plain API key, the password alone", r.keeper, `{"password":""}`, "2fa_reset_session", reset)
	refused("a key switched to manage users, the password alone", switched, `{"password":""}`, "2fa_reset_session", reset)

	// the same keys, a user without a factor: its password removed, as before
	for _, c := range []struct{ what, name, bearer string }{
		{"a plain API key", "plain1", r.keeper},
		{"a switched key", "plain2", switched},
		{"the settings file's key", "plain3", "secret"},
	} {
		r.plain(t, c.name, store.RoleViewer)
		code, text := callAPI(t, ts, "PUT", "/api/v1/users/"+c.name, c.bearer, `{"password":""}`)
		if u := decodeUserView(text); code != 200 || u.HasPassword {
			t.Errorf("%s, a user without a factor: %d %s", c.what, code, text)
		}
	}

	// a limited session: lock, which the role holds beside users, needs a
	// second factor that it has not given, and users stays
	requireFactor(t, st, "lock")
	_, limited, err := st.AddSession(ctx, limiter1.ID, "browser", time.Now().Add(SessionLifetime), false)
	if err != nil {
		t.Fatal(err)
	}
	refused("a limited session", limited, `{"password":""}`, "2fa_full_session", "give your second factor first: this session has not got all your rights")
	refused("a limited session, with a display name", limited, named, "2fa_full_session", "give your second factor first: this session has not got all your rights")

	// one that has given it: the factor goes with the password
	_, full, err := st.AddSession(ctx, limiter1.ID, "browser", time.Now().Add(SessionLifetime), true)
	if err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, ts, "PUT", "/api/v1/users/viewer1", full, `{"display_name":"Changed","password":""}`)
	if u := decodeUserView(text); code != 200 || u.HasPassword || u.SecondFactor || u.DisplayName != "Changed" {
		t.Fatalf("a full session: %d %s", code, text)
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/me", session, ""); code != 401 {
		t.Errorf("the session after: %d, want 401", code)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", key, ""); code != 200 {
		t.Errorf("the key after: %d %s", code, text)
	}
}

// Another user's password is removed by users alone, and by users that
// outrank it: a holder of passwords, the manager's, which sets one, and a
// holder of guests, which reaches a guest, are 403 capability_required naming
// users; a user beyond the caller's rank and an owner are the rank rule's;
// and what is refused writes nothing, a display name of the same request
// included.
func TestKeyOnlyRefusals(t *testing.T) {
	t.Parallel()
	r := newKeyOnlyRig(t)
	ts := r.ts
	r.target(t, "operator1", store.RoleOperator)
	r.target(t, "guest1", store.RoleGuest)
	keyWithPassword(t, r.st, "boss", store.RoleOwner, "pw-boss-1")
	for _, c := range []struct {
		what, key, path string
		code            int
		err, errCode    string
	}{
		{"passwords", r.manager, "operator1", 403, `capability "users" required`, "capability_required"},
		{"guests, a guest", r.greeter, "guest1", 403, `capability "users" required`, "capability_required"},
		{"passwords and guests, a guest", r.manager, "guest1", 403, `capability "users" required`, "capability_required"},
		{"users, an operator", r.keeper, "operator1", 403, "the role operator has capabilities yours lacks", "role_beyond_yours"},
		{"users, an owner", r.keeper, "boss", 403, "only an owner changes an owner", "user_owner_only"},
	} {
		// with a display name, which users' own reach is asked of first, and the
		// password alone, which the removal's rule is
		for _, body := range []string{`{"display_name":"Changed","password":""}`, `{"password":""}`} {
			code, text := callAPI(t, ts, "PUT", "/api/v1/users/"+c.path, c.key, body)
			if code != c.code || errorOf(text) != c.err || answerCode(text) != c.errCode {
				t.Errorf("%s, %s: %d %s, want %d %q %s", c.what, body, code, text, c.code, c.err, c.errCode)
			}
			if _, ok, _ := r.st.User(t.Context(), c.path); !ok {
				t.Fatalf("%s: no user", c.what)
			}
			if u, _, _ := r.st.User(t.Context(), c.path); u.DisplayName == "Changed" || c.path != "boss" && (!u.HasPassword || !u.HasFactor) {
				t.Errorf("%s, %s: the refused request wrote: %+v", c.what, body, u)
			}
		}
	}
	// a holder of passwords still sets one, the removal's rule not touching it
	if code, text := callAPI(t, ts, "PUT", "/api/v1/users/operator1", r.manager, `{"password":"o-pass-2"}`); code != 200 {
		t.Errorf("passwords sets a password: %d %s", code, text)
	}
	if password, factor := r.is(t, "operator1"); !password || !factor {
		t.Errorf("operator1 after a password set: password %v, factor %v", password, factor)
	}

	// users marked as needing a second factor: a session that has given none
	// is limited, and the refusal says that the factor would give users
	// (rankFail, refuseCapability), not that users is missing; a warden,
	// whose passwords sets a password all the same, is refused the removal
	r.plain(t, "viewer9", store.RoleViewer)
	r.target(t, "warden1", "warden")
	warden1, _, _ := r.st.User(t.Context(), "warden1")
	requireFactor(t, r.st, "users")
	_, limited, err := r.st.AddSession(t.Context(), warden1.ID, "browser", time.Now().Add(SessionLifetime), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"password":""}`, `{"display_name":"Changed","password":""}`} {
		code, text := callAPI(t, ts, "PUT", "/api/v1/users/viewer9", limited, body)
		if code != 403 || answerCode(text) != "capability_needs_2fa" {
			t.Errorf("a limited session whose users is marked, %s: %d %s, want 403 capability_needs_2fa", body, code, text)
		}
		if u, _, _ := r.st.User(t.Context(), "viewer9"); !u.HasPassword || u.DisplayName == "Changed" {
			t.Errorf("the limited session's refused request wrote: %+v", u)
		}
	}
}

// Key only that takes a second factor writes the finding a reset writes (AP
// Dropdowns v1.7, Block 21, D64-A): one second_factor_reset line naming the
// user and who did it, an open alert, which the user is told of by GET
// /api/v1/me, and the notice as before. Where it takes no factor, a password
// alone or a pending code alone, it writes none; nor does a refused request,
// nor one's own removal.
func TestKeyOnlyWritesTheFactorResetsFinding(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var told []string
	r := newKeyOnlyRig(t, func(o *Options) {
		o.Deliverers = []push.Deliverer{push.Local(func(_ int64, n notify.Notification) {
			mu.Lock()
			defer mu.Unlock()
			told = append(told, n.Kind+" "+jsonOf(n.Values))
		})}
	})
	ts, st := r.ts, r.st
	written := func() []event {
		t.Helper()
		var lines []event
		if code := getJSON(t, ts, "secret", "/api/v1/log?kind="+kindFactorReset, &lines); code != 200 {
			t.Fatalf("the log: %d", code)
		}
		return lines
	}
	remove := func(what, name, bearer string, want int) {
		t.Helper()
		if code, text := callAPI(t, ts, "PUT", "/api/v1/users/"+name, bearer, `{"password":""}`); code != want {
			t.Fatalf("%s: %d %s, want %d", what, code, text, want)
		}
		if lines := written(); len(lines) != 0 {
			t.Errorf("%s: written: %+v", what, lines)
		}
	}

	// no factor taken
	r.plain(t, "viewer1", store.RoleViewer)
	remove("a password alone", "viewer1", r.keeper, 200)
	cora, err := st.AddUser(t.Context(), store.User{Name: "cora", Role: store.RoleViewer}, "pw-cora-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.MakeSetupCode(t.Context(), cora.ID, store.SetupCodeUse{ReplacesPassword: true}); err != nil {
		t.Fatal(err)
	}
	remove("a pending code alone", "cora", r.keeper, 200)
	if _, ok, _ := st.SetupCodeOf(t.Context(), cora.ID); ok {
		t.Error("the code stayed")
	}
	key, _ := r.target(t, "viewer2", store.RoleViewer)
	remove("refused, an API key on a user with a factor", "viewer2", r.keeper, 403)
	own, _ := r.target(t, "keeper2", "keeper")
	remove("one's own removal", "keeper2", own, 200)

	// a factor taken, by a signed-in holder of users
	subscribePush(t, ts, "viewer2", key)
	keeper := signedIn(t, st, "keeper1")
	if code, text := callAPI(t, ts, "PUT", "/api/v1/users/viewer2", keeper, `{"password":""}`); code != 200 {
		t.Fatalf("the removal: %d %s", code, text)
	}
	lines := written()
	if len(lines) != 1 || lines[0].Summary["user"] != "viewer2" || lines[0].Summary["by"] != "keeper1" || lines[0].Summary["remote"] != "127.0.0.1" {
		t.Fatalf("the finding's line: %+v", lines)
	}
	resets := myResets(t, ts, key)
	if len(resets) != 1 || resets[0].By != "keeper1" {
		t.Fatalf("me: %+v, want one reset by keeper1", resets)
	}
	// a finding of the audit: the owner, who holds audit, settles it; the
	// holder of users that took the factor has it no more than any holder of
	// users without audit does (AP SecondFactor v1.20, Block 32)
	if alerts := resetAlerts(t, ts, "secret"); len(alerts) != 1 || !alerts[resets[0].ID] {
		t.Errorf("the alerts of the owner: %v, want line %d to settle", alerts, resets[0].ID)
	}
	if alerts := resetAlerts(t, ts, keeper); len(alerts) != 0 {
		t.Errorf("the alerts of a holder of users: %v, want none", alerts)
	}
	testkit.Eventually(t, "the user told", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return slices.Contains(told, `second_factor {"by":"keeper1","event":"reset"}`)
	})
}

// A user removing its own password prunes nothing: the second factor and a
// pending code stay, as does the session's end that a password set by someone
// else brings (open point 14 of the plan); an integration's user is the
// existing rule's (TestWhoManagesAnIntegrationsUsers).
func TestKeyOnlyOwnRemovalPrunesNothing(t *testing.T) {
	t.Parallel()
	r := newKeyOnlyRig(t)
	key, session := r.target(t, "keeper2", "keeper")
	u, _, _ := r.st.User(t.Context(), "keeper2")
	if _, _, err := r.st.MakeSetupCode(t.Context(), u.ID, store.SetupCodeUse{ReplacesPassword: true}); err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, r.ts, "PUT", "/api/v1/users/keeper2", key, `{"password":""}`)
	if v := decodeUserView(text); code != 200 || v.HasPassword || !v.SecondFactor {
		t.Fatalf("PUT, one's own removal: %d %s", code, text)
	}
	if password, factor := r.is(t, "keeper2"); password || !factor {
		t.Errorf("after: password %v, factor %v", password, factor)
	}
	if _, ok, _ := r.st.SetupCodeOf(t.Context(), u.ID); !ok {
		t.Error("the pending code went")
	}
	if code, text := callAPI(t, r.ts, "GET", "/api/v1/me", session, ""); code != 200 {
		t.Errorf("the session after one's own removal: %d %s", code, text)
	}
}

// The rule's closures run inside a store transaction, which holds the store's
// one connection: one that asked the store for a role it had not read would
// wait for ever. A user whose role changed after the caller looked is
// refused at once with the answers of a rank that no longer holds, the
// closure asking the real rule on a user whose role is the one it was made
// for, which reads nothing (keyOnlyOn). Both go through the real rule in
// SetKeyOnly's transaction, with a deadline far above what they take.
func TestKeyOnlyCheckReadsNothingInTheTransaction(t *testing.T) {
	t.Parallel()
	r := newKeyOnlyRig(t)
	s, st := r.s, r.st
	r.plain(t, "viewer1", store.RoleViewer) // its role stays
	r.plain(t, "viewer2", store.RoleViewer) // its role changes after the read, twice
	ctx, cancel := context.WithTimeout(t.Context(), testkit.Scale(5*time.Second))
	defer cancel()
	p, err := s.resolve(ctx, modeUsers, r.keeper, clientFrom{ip: "127.0.0.1"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	req := withPrincipal(httptest.NewRequestWithContext(ctx, "PUT", "/api/v1/users/viewer1", nil), p)
	// the caller's read of the user, and what the request did before the write
	checkOf := func(name string) func(store.User) error {
		was, _, err := st.User(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		return s.keyOnlyOn(req, was, s.accessOf(ctx, p, name))
	}
	unchanged, moved, movedToOwner := checkOf("viewer1"), checkOf("viewer2"), checkOf("viewer2")
	// another request gave viewer2 a role the rule has not read: greeter, whose set
	// is no part of the keeper's, and then the owner's
	if _, err := st.UpdateUser(ctx, "viewer2", func(u *store.User) error { u.Role = "greeter"; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	refusedAtOnce := func(what string, check func(store.User) error, code *errCode, user string) {
		t.Helper()
		start := time.Now()
		got, err := st.SetKeyOnly(ctx, user, 0, check)
		var he *httpError
		if !errors.As(err, &he) || he.status != 403 || he.code != code || got != (store.Pruned{}) {
			t.Errorf("%s: %+v %v, want 403 %s", what, got, err, code.name)
		}
		if errors.Is(err, context.DeadlineExceeded) || time.Since(start) > testkit.Scale(2*time.Second) {
			t.Errorf("%s: waited %v for the store: %v", what, time.Since(start), err)
		}
		if u, _, _ := st.User(ctx, user); !u.HasPassword {
			t.Errorf("%s: the password went", what)
		}
	}
	refusedAtOnce("a role changed to one not read", moved, codeRoleBeyondYours, "viewer2")
	if _, err := st.UpdateUser(ctx, "viewer2", func(u *store.User) error { u.Role = store.RoleOwner; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	refusedAtOnce("a role changed to owner", movedToOwner, codeUserOwnerOnly, "viewer2")

	// the role as read: the real rule is asked inside the transaction and lets it through
	start := time.Now()
	if got, err := st.SetKeyOnly(ctx, "viewer1", 0, unchanged); err != nil || got != (store.Pruned{}) {
		t.Fatalf("a role as read: %+v %v", got, err)
	}
	if time.Since(start) > testkit.Scale(2*time.Second) {
		t.Errorf("a role as read: waited %v", time.Since(start))
	}
	if u, _, _ := st.User(ctx, "viewer1"); u.HasPassword {
		t.Error("the password stayed")
	}
}

// A second factor set up, or a role changed, after the request read the user
// is judged where the write reads it: Key only for a user who has a factor
// by then is refused for a key as it is for one who had it from the start,
// and a display name of the same request is not written; a signed-in session
// is let through.
func TestKeyOnlyAsksAgainOnTheRowWritten(t *testing.T) {
	t.Parallel()
	var meanwhile atomic.Pointer[func(name string)]
	r := newKeyOnlyRig(t, func(o *Options) {
		o.keyOnlyChecked = func(name string) {
			if h := meanwhile.Load(); h != nil {
				(*h)(name)
			}
		}
	})
	ts, st, ctx := r.ts, r.st, t.Context()
	setUp := func(name string) {
		u, ok, err := st.User(ctx, name)
		if err != nil || !ok {
			t.Errorf("user %s: %v %v", name, ok, err)
			return
		}
		if _, err := st.SetFactor(ctx, u.ID, secondSecret, 0); err != nil {
			t.Error(err)
		}
	}
	meanwhile.Store(&setUp)
	const reset = "another user's second factor is reset, and a one-time code made for them, by a signed-in user, never with an API key, or with massimo on the server"
	for _, c := range []struct{ name, body string }{
		{"viewer1", `{"display_name":"Changed","password":""}`},
		{"viewer2", `{"password":""}`},
	} {
		r.plain(t, c.name, store.RoleViewer)
		code, text := callAPI(t, ts, "PUT", "/api/v1/users/"+c.name, r.keeper, c.body)
		if code != 403 || answerCode(text) != "2fa_reset_session" || errorOf(text) != reset {
			t.Errorf("%s, a factor set up after the read, by a key: %d %s", c.body, code, text)
		}
		u, _, _ := st.User(ctx, c.name)
		if !u.HasPassword || !u.HasFactor || u.DisplayName == "Changed" {
			t.Errorf("%s: the refused request wrote: %+v", c.body, u)
		}
		if left, _ := st.RecoveryLeft(ctx, u.ID); left == 0 {
			t.Errorf("%s: the recovery codes went", c.body)
		}
	}
	// a signed-in session may take it
	r.plain(t, "viewer3", store.RoleViewer)
	code, text := callAPI(t, ts, "PUT", "/api/v1/users/viewer3", signedIn(t, st, "keeper1"), `{"display_name":"Changed","password":""}`)
	if u := decodeUserView(text); code != 200 || u.HasPassword || u.SecondFactor || u.DisplayName != "Changed" {
		t.Errorf("a factor set up after the read, by a session: %d %s", code, text)
	}
}

// Key only through an integration's call is refused for a user who has a
// second factor: a call through an integration is no signed-in session
// (signedInOnly), however many capabilities it holds. An integration's key
// holds no users, so that the route itself refuses it (the answer below); the
// rule's own answer is asked of a principal through an integration that does
// hold it and has a session, which only the rule can tell from a user's.
func TestKeyOnlyOfAFactorThroughAnIntegrationIsRefused(t *testing.T) {
	t.Parallel()
	r := newKeyOnlyRig(t)
	r.target(t, "viewer1", store.RoleViewer)
	_, integ := registerHA(t, r.st, []string{"read", "users"})
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/users/viewer1", integ, `{"password":""}`); code != 403 {
		t.Errorf("an integration's key: %d %s, want 403", code, text)
	}
	if password, factor := r.is(t, "viewer1"); !password || !factor {
		t.Errorf("the refused request wrote: password %v, factor %v", password, factor)
	}
	factored := store.User{Name: "viewer1", Role: store.RoleViewer, HasFactor: true}
	req := httptest.NewRequest("PUT", "/api/v1/users/viewer1", nil)
	for _, c := range []struct {
		what string
		p    *principal
	}{
		{"an integration's call, a session of a user", &principal{mode: modeUsers, user: store.User{Name: "keeper1", Role: "keeper"},
			integration: &store.Integration{ID: 7}, token: store.Token{Kind: store.TokenSession}, caps: map[string]bool{"users": true}}},
		{"a user of an integration, a session", &principal{mode: modeUsers, user: store.User{Name: "keeper1", Role: "keeper", IntegrationID: 7},
			token: store.Token{Kind: store.TokenSession}, caps: map[string]bool{"users": true}}},
	} {
		err := r.s.mayKeyOnly(withPrincipal(req, c.p), factored, access{all: true, p: c.p})
		var he *httpError
		if !errors.As(err, &he) || he.status != 403 || he.code != code2FAResetSession {
			t.Errorf("%s: %v, want 403 2fa_reset_session", c.what, err)
		}
	}
	// the same principal for a user without a factor passes the rule, as a key does
	plainUser := store.User{Name: "viewer2", Role: store.RoleViewer}
	p := &principal{mode: modeUsers, user: store.User{Name: "keeper1", Role: "keeper"}, integration: &store.Integration{ID: 7},
		token: store.Token{Kind: store.TokenSession}, caps: map[string]bool{"users": true}}
	if err := r.s.mayKeyOnly(withPrincipal(req, p), plainUser, access{all: true, p: p}); err != nil {
		t.Errorf("a user without a factor: %v", err)
	}
}
