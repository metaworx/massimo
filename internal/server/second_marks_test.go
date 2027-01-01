// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// requireFactor marks the capabilities as needing a second factor, as the
// API's switch does.
func requireFactor(t *testing.T, st *store.Store, caps ...string) {
	t.Helper()
	for _, c := range caps {
		if err := st.SetCapabilitySecondFactor(t.Context(), c, true, 0); err != nil {
			t.Fatal(err)
		}
	}
}

// marksRig is a server whose password asks are off, with an owner olga who
// has a factor.
type marksRig struct {
	secondRig
	olga store.User
}

func newMarksRig(t *testing.T) marksRig {
	t.Helper()
	r := newSecondRig(t, passwordNotAsked)
	olga, _ := r.withSecond(t, "olga", store.RoleOwner)
	return marksRig{secondRig: r, olga: olga}
}

// role adds a role of caps.
func (r secondRig) role(t *testing.T, key string, caps ...string) {
	t.Helper()
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: key, Capabilities: caps}, 0); err != nil {
		t.Fatal(err)
	}
}

// session is a session of u made past the sign-in, marked where it has
// passed a factor.
func (r secondRig) session(t *testing.T, u store.User, passed bool) string {
	t.Helper()
	_, secret, err := r.st.AddSession(t.Context(), u.ID, "browser", time.Now().Add(SessionLifetime), passed)
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// me is GET /api/v1/me of bearer.
func (r secondRig) me(t *testing.T, bearer string) meView {
	t.Helper()
	var me meView
	if code := getJSON(t, r.ts, bearer, "/api/v1/me", &me); code != 200 {
		t.Fatalf("/me: %d", code)
	}
	return me
}

// wantCode fails the test unless the call answers status with the code.
func (r secondRig) wantCode(t *testing.T, what, method, path, bearer, body string, status int, code string) {
	t.Helper()
	got, text := callAPI(t, r.ts, method, path, bearer, body)
	if got != status || code != "" && answerCode(text) != code {
		t.Errorf("%s: %d %s, want %d %q", what, got, text, status, code)
	}
}

// A user needs a factor where what their role holds has a marked
// capability: the owner as soon as anything is marked, the integration's
// users never; a disabled capability or role needs nothing.
func TestNeedsFactor(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.role(t, "updater", "read", "update")
	r.role(t, "restarter", "read", "restart")
	needs := func(what string, want ...string) {
		t.Helper()
		var got []string
		for _, role := range []string{store.RoleOwner, store.RoleOperator, store.RoleViewer, "updater", "restarter", store.RoleIntegration} {
			n, err := r.s.needsFactor(t.Context(), role)
			if err != nil {
				t.Fatal(err)
			}
			if n {
				got = append(got, role)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v need a factor, want %v", what, got, want)
		}
	}
	needs("nothing marked")
	requireFactor(t, r.st, "lock")
	needs("lock", store.RoleOwner, store.RoleOperator)
	if err := r.st.SetCapabilityDisabled(t.Context(), "lock", true, 0); err != nil {
		t.Fatal(err)
	}
	needs("lock, disabled for every role but owner", store.RoleOwner)
	if err := r.st.SetCapabilityDisabled(t.Context(), "lock", false, 0); err != nil {
		t.Fatal(err)
	}
	if err := r.st.SetRoleDisabled(t.Context(), store.RoleOperator, true, 0); err != nil {
		t.Fatal(err)
	}
	needs("lock, the operators' role disabled", store.RoleOwner)
	if err := r.st.SetCapabilitySecondFactor(t.Context(), "lock", false, 0); err != nil {
		t.Fatal(err)
	}
	requireFactor(t, r.st, "restart")
	needs("restart, which update includes", store.RoleOwner, "updater", "restarter")
}

// A session that has given no factor lacks exactly the marked
// capabilities and what only they include; one that has, a key, a key's
// session and an integration's call have everything (D99-A, D101-C).
func TestLimitedSession(t *testing.T) {
	t.Parallel()
	f := newFakeIdP(t)
	r := newSecondRig(t)
	r.role(t, "boss", "read", "preferences", "setpoint", "update", "audit")
	anna, codes := r.withSecond(t, "anna", "boss")
	limited := r.session(t, anna, false)
	passed := passedSession(t, r, "anna", codes[0])
	key, keySecret := keyOf(t, r.st, anna.ID, false)
	ofKey := keySession(t, r.st, key.ID)
	provided := providerSession(t, r, f, anna.ID)
	_, integKey := registerHA(t, r.st, []string{"read", "setpoint", "update", "audit"})

	requireFactor(t, r.st, "update", "audit")
	const all = "audit preferences read restart setpoint update"
	for what, c := range map[string]struct {
		bearer         string
		caps, withheld string
	}{
		"a session without a factor": {limited, "preferences read setpoint", "audit restart update"},
		"a provider's session":       {provided, "preferences read setpoint", "audit restart update"},
		"a session that passed":      {passed, all, ""},
		"an API key":                 {keySecret, all, ""},
		"a key's session":            {ofKey, all, ""},
	} {
		me := r.me(t, c.bearer)
		got := slices.Sorted(slices.Values(me.Capabilities))
		if strings.Join(got, " ") != c.caps || strings.Join(me.Withheld, " ") != c.withheld {
			t.Errorf("%s: holds %v, withheld %v; want %q, %q", what, got, me.Withheld, c.caps, c.withheld)
		}
	}
	if me := r.me(t, integKey); len(me.Withheld) != 0 || !slices.Contains(me.Capabilities, "update") {
		t.Errorf("an integration's call: %v, withheld %v", me.Capabilities, me.Withheld)
	}
	if me := r.me(t, limited); me.User == nil || !me.User.SecondFactorRequired || me.Role == nil || !me.Role.SecondFactor {
		t.Errorf("/me does not say that a factor is needed: %+v %+v", me.User, me.Role)
	}
	for _, path := range []string{"/api/v1/audit", "/api/v1/restart"} {
		status, text := callAPI(t, r.ts, "GET", path, limited, "")
		if status != 403 || answerCode(text) != "capability_needs_2fa" {
			t.Errorf("GET %s, limited: %d %s", path, status, text)
		}
		if status, text := callAPI(t, r.ts, "GET", path, passed, ""); status != 200 {
			t.Errorf("GET %s, passed: %d %s", path, status, text)
		}
	}
	r.wantCode(t, "what the role lacks anyway", "GET", "/api/v1/roles", limited, "", 403, "capability_required")

	// restart marked alone: update stays, and no longer includes it
	for _, c := range []string{"update", "audit"} {
		if err := r.st.SetCapabilitySecondFactor(t.Context(), c, false, 0); err != nil {
			t.Fatal(err)
		}
	}
	requireFactor(t, r.st, "restart")
	if me := r.me(t, limited); !slices.Contains(me.Capabilities, "update") || slices.Contains(me.Capabilities, "restart") || strings.Join(me.Withheld, " ") != "restart" {
		t.Errorf("restart marked: holds %v, withheld %v", me.Capabilities, me.Withheld)
	}
}

// With read marked, a limited session still sees who it is, sets its own
// second factor up and signs out: that is where it is unlocked.
func TestLimitedSessionKeepsItsOwn(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked)
	anna := r.withPassword(t, "anna", store.RoleViewer)
	sess := r.session(t, anna, false)
	requireFactor(t, r.st, "read")
	if me := r.me(t, sess); !slices.Contains(me.Withheld, "read") {
		t.Errorf("not limited: %+v", me)
	}
	factorCall(t, r, "GET", factorPath("anna"), sess, "", "").want(t, "one's own second factor", 200, "")
	code, _, err := r.st.MakeSetupCode(t.Context(), anna.ID, store.SetupCodeUse{})
	if err != nil {
		t.Fatal(err)
	}
	factorCall(t, r, "POST", factorPath("anna"), sess, `{"code":"`+code+`"}`, "").want(t, "setting it up", 200, "")
	r.wantCode(t, "signing out", "POST", "/api/v1/logout", sess, "", 200, "")
}

// A limited owner is no owner: it passes no route of the owner's alone,
// resets nobody and manages only whom the unmarked capabilities reach.
func TestLimitedOwner(t *testing.T) {
	t.Parallel()
	r := newMarksRig(t)
	otto := r.withPassword(t, "otto", store.RoleOwner)
	limited := r.session(t, otto, false)
	passed := r.session(t, r.olga, true)
	r.withPassword(t, "opal", store.RoleOperator)
	r.withSecond(t, "vera", store.RoleViewer)
	requireFactor(t, r.st, "lock")

	r.wantCode(t, "a route of the owner's alone", "DELETE", "/api/v1/server-backup-keys/none", limited, "", 403, "2fa_full_session")
	if status, text := callAPI(t, r.ts, "DELETE", "/api/v1/server-backup-keys/none", passed, ""); status == 403 {
		t.Errorf("the owner's route, passed: %d %s", status, text)
	}
	r.wantCode(t, "another owner's password", "PUT", "/api/v1/users/olga", limited, `{"password":"copper-lane-9"}`, 403, "capability_needs_2fa")
	r.wantCode(t, "a user whose role holds the marked one", "PUT", "/api/v1/users/opal", limited, `{"disabled":true}`, 403, "capability_needs_2fa")
	r.wantCode(t, "a reset", "DELETE", factorPath("vera"), limited, "", 403, "2fa_full_session")
	r.wantCode(t, "a capability marked", "PUT", "/api/v1/capabilities/pair/second-factor", limited, `{"required":true}`, 403, "2fa_full_session")
	if !hasFactor(t, r.st, "vera") {
		t.Error("reset all the same")
	}
	// the rank rule less the marked ones: a viewer is still within reach
	r.wantCode(t, "a user within the unmarked set", "PUT", "/api/v1/users/vera", limited, `{"display_name":"Vera"}`, 200, "")
	r.wantCode(t, "the operator, passed", "PUT", "/api/v1/users/opal", passed, `{"disabled":true}`, 200, "")
}

// With every capability marked, every route that asks for one tells a
// limited owner to give its second factor.
func TestLimitedSessionOnEveryRoute(t *testing.T) {
	t.Parallel()
	r := newMarksRig(t)
	otto := r.withPassword(t, "otto", store.RoleOwner)
	limited := r.session(t, otto, false)
	requireFactor(t, r.st, capabilities...)
	for _, route := range registeredRoutes(t) {
		want := "capability_needs_2fa"
		switch route.capability {
		case capNone, capAny:
			continue
		case capOwner, capMail: // the owner's alone
			want = "2fa_full_session"
		}
		body := ""
		if route.method == "PUT" || route.method == "POST" {
			body = "{}"
		}
		r.wantCode(t, route.method+" "+route.path, route.method, fillRoute(route.path), limited, body, 403, want)
	}
}

// A refusal made inside a handler says as well that the second factor
// would lift it: by a capability the route did not ask for, by a setting's,
// and by the rank rule. One that the factor would not lift says what it
// always said.
func TestLimitedSessionRefusedInside(t *testing.T) {
	t.Parallel()
	r := newMarksRig(t)
	r.role(t, "keeper", "read", "rename", "structure", "settings", "audit", "users", "lock")
	r.role(t, "locker", "read", "lock")
	r.role(t, "pairer", "read", "pair")
	kim := r.withPassword(t, "kim", "keeper")
	limited := r.session(t, kim, false)
	r.withPassword(t, "lou", "locker")
	r.withPassword(t, "pia", "pairer")
	r.role(t, "plain", "read")
	r.withPassword(t, "vera", "plain")
	requireFactor(t, r.st, "structure", "audit", "lock")
	const needs = "capability_needs_2fa"
	for _, c := range []struct{ what, method, path, body, code string }{
		{"a move on the rename route", "PUT", "/api/v1/cubes/KEQ0000100/devices/0a010d", `{"room_id":6}`, needs},
		{"a setting with a capability of its own", "PUT", "/api/v1/settings", `{"audit.keep_days":30}`, needs},
		{"a user whose role holds a marked one", "PUT", "/api/v1/users/lou", `{"disabled":true}`, needs},
		{"such a role given", "PUT", "/api/v1/users/vera", `{"role":"locker"}`, needs},
		{"a user created with it", "POST", "/api/v1/users", `{"name":"neo","role":"locker"}`, needs},
		{"a role beyond it with the factor too", "PUT", "/api/v1/users/pia", `{"disabled":true}`, "role_beyond_yours"},
		{"an owner, which it is not", "PUT", "/api/v1/users/olga", `{"disabled":true}`, "user_owner_only"},
		{"what its role lacks", "GET", "/api/v1/roles", "", "capability_required"},
	} {
		r.wantCode(t, c.what, c.method, c.path, limited, c.body, 403, c.code)
	}
	r.wantCode(t, "a user within the unmarked set", "PUT", "/api/v1/users/vera", limited, `{"display_name":"Vera"}`, 200, "")
	// role_beyond_yours names what the session's role lacks (setpoint), not
	// what it holds and its second factor withholds (lock). A guest role, so
	// that the caller, which holds no roles, is told.
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "mixed", Guest: true, Capabilities: []string{"read", "lock", "setpoint"}}, 0); err != nil {
		t.Fatal(err)
	}
	r.withPassword(t, "max", "mixed")
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/users/max", limited, `{"disabled":true}`); !isRefusal(code, text, 403, "role_beyond_yours",
		`{"capability":["setpoint"],"role":"mixed"}`, "the role mixed has capabilities yours lacks: setpoint") {
		t.Errorf("a role with a marked capability and one lacked: %d %s", code, text)
	}
	// roles that waits for the second factor is not held: of pairer, no guest
	// role, nothing is named, though the session's role holds roles.
	r.role(t, "reader", "read", "users", "roles")
	rex := r.withPassword(t, "rex", "reader")
	requireFactor(t, r.st, "roles")
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/users/pia", r.session(t, rex, false), `{"disabled":true}`); !isRefusal(code, text, 403, "role_beyond_yours",
		`{"role":"pairer"}`, "the role pairer has capabilities yours lacks") {
		t.Errorf("a limited session whose roles waits for the factor: %d %s", code, text)
	}
}

// Every refusal of a missing capability is made by refuseCapability, which
// says where the second factor would lift it: a new one made beside it
// would not.
func TestCapabilityRefusalsGoThroughOne(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	found := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "errcodes") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		var through [][2]token.Pos // the calls of refuseCapability
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if fn, ok := call.Fun.(*ast.Ident); ok && fn.Name == "refuseCapability" {
					through = append(through, [2]token.Pos{call.Pos(), call.End()})
				}
			}
			if id, ok := n.(*ast.Ident); ok && strings.HasPrefix(id.Name, "codeCapabilityRequired") {
				found++
				if !slices.ContainsFunc(through, func(c [2]token.Pos) bool { return c[0] <= id.Pos() && id.End() <= c[1] }) {
					t.Errorf("%s: %s refused outside refuseCapability", fset.Position(id.Pos()), id.Name)
				}
			}
			return true
		})
	}
	if found == 0 {
		t.Fatal("no refusal of a capability found")
	}
}

// The requirement is switched with the capability capabilities, on and off,
// by any caller that has nothing off: a limited session switches it neither
// way (D107-A).
func TestCapabilityMarkSwitch(t *testing.T) {
	t.Parallel()
	r := newMarksRig(t)
	r.role(t, "warden", "read", "capabilities", "pair")
	wanda := r.withPassword(t, "wanda", "warden")
	passed := r.session(t, r.olga, true)
	limited := r.session(t, wanda, false)
	const path = "/api/v1/capabilities/lock/second-factor"
	marks := func() []string {
		t.Helper()
		got, err := r.st.SecondFactorCapabilities(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	// nothing of hers is marked: she is not limited
	r.wantCode(t, "on, one who needs no factor", "PUT", path, limited, `{"required":true}`, 200, "")
	r.wantCode(t, "off again", "PUT", path, limited, `{"required":false}`, 200, "")
	requireFactor(t, r.st, "pair", "lock")
	for _, body := range []string{`{"required":false}`, `{"required":true}`} {
		r.wantCode(t, "a limited session, "+body, "PUT", path, limited, body, 403, "2fa_full_session")
	}
	if got := marks(); len(got) != 2 {
		t.Fatalf("a limited session switched: %v", got)
	}
	r.wantCode(t, "off, an API key", "PUT", path, "secret", `{"required":false}`, 200, "")
	r.wantCode(t, "on, an API key", "PUT", path, "secret", `{"required":true}`, 200, "")
	r.wantCode(t, "no such capability", "PUT", "/api/v1/capabilities/nothing/second-factor", passed, `{"required":true}`, 404, "capability_unknown")
	r.wantCode(t, "no body", "PUT", path, passed, `{}`, 400, "")
	r.wantCode(t, "off, passed", "PUT", path, passed, `{"required":false}`, 200, "")
	var list []capabilityView
	getJSON(t, r.ts, "secret", "/api/v1/capabilities", &list)
	for _, c := range list {
		if c.SecondFactor != (c.Key == "pair") {
			t.Errorf("%s: second_factor %v", c.Key, c.SecondFactor)
		}
	}
	if lines := changeSummaries(t, r.rig, "capability.second_factor", "capability:lock"); len(lines) == 0 {
		t.Error("no change line")
	}
}

// A key takes a session that has passed where its user needs a factor
// (D77-A, D109-B); and turning one's factor off takes every session's mark.
func TestKeyNeedsPassedSessionAndTurnOffUnmarks(t *testing.T) {
	t.Parallel()
	r := newMarksRig(t)
	requireFactor(t, r.st, "lock")
	r.wantCode(t, "a key, a limited session", "POST", "/api/v1/users/olga/tokens", r.session(t, r.olga, false), `{"label":"x"}`, 403, "2fa_needed_for_key")
	passed, other := r.session(t, r.olga, true), r.session(t, r.olga, true)
	r.wantCode(t, "a key, passed", "POST", "/api/v1/users/olga/tokens", passed, `{"label":"x"}`, 201, "")
	factorCall(t, r.secondRig, "DELETE", factorPath("olga"), passed, `{"code":"`+r.code(0)+`"}`, "").want(t, "turned off", 200, "")
	for what, bearer := range map[string]string{"the calling session": passed, "another": other} {
		if me := r.me(t, bearer); !slices.Contains(me.Withheld, "lock") {
			t.Errorf("%s after the turn-off: withheld %v", what, me.Withheld)
		}
	}
}

// A limited session's push subscription and event stream get nothing that
// needs a marked capability, and do once the session has passed.
func TestLimitedSessionIsToldNothingMarked(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked)
	r.keepAliveByTest()
	r.role(t, "watcher", "read", "notifications", "audit", "backup.retry")
	anna, _ := r.withSecond(t, "anna", "watcher")
	sess := r.session(t, anna, false)
	subscribePush(t, r.ts, "anna", sess)
	subs, err := r.st.PushSubscriptions(t.Context(), anna.ID)
	if err != nil || len(subs) != 1 {
		t.Fatalf("subscriptions: %v %v", subs, err)
	}
	failed := func(step string) notify.Notification {
		return notify.Notification{Kind: notify.KindServerBackupFailed, Values: map[string]any{"step": step}, Time: time.Now(), URL: "/"}
	}
	stream := openStream(t, r.ts, sess)
	r.s.logSignIn("login", "seen-before", 0, "192.0.2.1")
	first, _ := stream.Await(t, 0, "the sign-in before the mark", testkit.Kind("login"))

	requireFactor(t, r.st, "audit", "backup.retry")
	r.keepAlive("the capabilities marked", []eventStream{stream}, nil)
	if r.s.admitPush(t.Context(), subs[0], failed("push")) {
		t.Error("a limited session's subscription is sent a marked kind")
	}
	mark := stream.Mark()
	r.s.logSignIn("login", "hidden", 0, "192.0.2.1")
	r.s.deliverNotification(anna.ID, failed("hidden"))
	r.s.logServer(systemEvent("open_setup", 0, map[string]any{"user": "after"}))
	stream.Await(t, mark, "an event everyone sees", testkit.Kind("open_setup"))
	stream.HasNot(t, mark, "an audit's event", testkit.Kind("login"))
	stream.HasNot(t, mark, "a marked kind's notification", testkit.Kind("notification"))
	// the same on a resume
	again := openStreamAt(t, r.ts, "?last_event_id="+first.ID, sess, nil)
	again.Await(t, 0, "the replay", testkit.Kind("open_setup"))
	again.HasNot(t, 0, "an audit's event replayed", testkit.Kind("login"))
	again.HasNot(t, 0, "a marked kind's notification replayed", testkit.Kind("notification"))

	if err := r.st.MarkTokenFactor(t.Context(), sessionToken(t, r.st, sess).ID); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("the session marked", []eventStream{stream, again}, nil)
	if !r.s.admitPush(t.Context(), subs[0], failed("push")) {
		t.Error("a passed session's subscription is not sent to")
	}
	mark = stream.Mark()
	r.s.logSignIn("login", "shown", 0, "192.0.2.1")
	r.s.deliverNotification(anna.ID, failed("shown"))
	stream.Await(t, mark, "the audit's event", testkit.Kind("login"))
	ev, _ := stream.Await(t, mark, "the notification", testkit.Kind("notification"))
	if got := notificationOf(ev).Values["step"]; got != "shown" {
		t.Errorf("the notification: %v", got)
	}
}

// What migration 0501 copies holds in a session (AP HeatSource, D17-A): an
// operator lacks units.control where setpoint was switched off for every
// role, and a session without its factor where setpoint needs one; where
// setpoint is neither, the session holds it. The migration's statements run
// here on a store that already has setpoint switched off or marked, and
// change nothing else there.
func TestUnitsControlFollowsSetpoint(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name     string
		restrict func(t *testing.T, st *store.Store)
		control  bool
	}{
		{"neither", func(*testing.T, *store.Store) {}, true},
		{"setpoint switched off", func(t *testing.T, st *store.Store) {
			if err := st.SetCapabilityDisabled(t.Context(), "setpoint", true, 0); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"setpoint needs a factor", func(t *testing.T, st *store.Store) { requireFactor(t, st, "setpoint") }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newSecondRig(t)
			c.restrict(t, r.st)
			files, err := filepath.Glob("../store/migrations/*_units_capabilities.sql")
			if err != nil || len(files) != 1 {
				t.Fatalf("the migration: %v %v", files, err)
			}
			statements, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			if _, err := storekit.Raw(t, r.st).ExecContext(t.Context(), string(statements)); err != nil {
				t.Fatal(err)
			}
			u, err := r.st.AddUser(t.Context(), store.User{Name: "otto", Role: store.RoleOperator}, "", 0)
			if err != nil {
				t.Fatal(err)
			}
			me := r.me(t, r.session(t, u, false))
			if got := slices.Contains(me.Capabilities, "units.control"); got != c.control || !slices.Contains(me.Capabilities, "units.read") {
				t.Errorf("holds %v, units.control wanted %v", me.Capabilities, c.control)
			}
		})
	}
}

// A mark of units.control limits a session, never an API key (AP
// HeatSource; docs/api-v1.md, "Authentication"): an operator's session
// without its factor has it withheld, and a call through an integration
// for one of its users keeps it.
func TestMarkedUnitsControlKeepsIntegrationCall(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	_, key := registerHA(t, r.st, []string{"read", "setpoint", "units.control", "units.read"})
	requireFactor(t, r.st, "units.control")
	u, err := r.st.AddUser(t.Context(), store.User{Name: "otto", Role: store.RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	me := r.me(t, r.session(t, u, false))
	if slices.Contains(me.Capabilities, "units.control") || strings.Join(me.Withheld, " ") != "units.control" {
		t.Errorf("the session: holds %v, withheld %v", me.Capabilities, me.Withheld)
	}
	rec := sendFromWith(r.s, "GET", "/api/v1/me", lan, key, "", as(haAnna, LevelControl))
	var through meView
	if err := json.Unmarshal(rec.Body.Bytes(), &through); err != nil || rec.Code != 200 {
		t.Fatalf("through the integration: %d %s", rec.Code, rec.Body.String())
	}
	if !slices.Contains(through.Capabilities, "units.control") || len(through.Withheld) != 0 {
		t.Errorf("through the integration: holds %v, withheld %v", through.Capabilities, through.Withheld)
	}
}
