// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The provider choice at the first sign-in (AP Apartments v1.6, Block 18).

import (
	"encoding/json"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// providerRig is a code rig with the providers cloud, at the fake, and off,
// which is switched off.
type providerRig struct {
	inviteRig
	idp *fakeIdP
}

func newProviderRig(t *testing.T, mods ...func(*Options)) providerRig {
	t.Helper()
	r := providerRig{idp: newFakeIdP(t)}
	r.inviteRig = newInviteRig(t, mods...)
	for _, p := range []store.AuthProvider{
		{Key: "cloud", Name: "Cloud", Enabled: true},
		{Key: "off", Name: "Off"},
	} {
		p.Issuer, p.ClientID, p.ClientSecret = r.idp.srv.URL, fakeClientID, r.idp.secret
		if _, err := r.st.AddProvider(t.Context(), p, 0); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

// start starts a sign-in at cloud for the step, and returns the answer.
func (r providerRig) start(t *testing.T, step secondAnswer) string {
	t.Helper()
	a := r.choose(t, step, map[string]any{"provider": "cloud", "redirect": r.ts.URL + "/"})
	if a.status != 200 || !strings.Contains(a.text, `"url"`) || a.Token != "" {
		t.Fatalf("the start: %d %s", a.status, a.text)
	}
	return a.text
}

// back reads a callback's fragment, which must be the way back: the confirm
// code (invite-back) or the reason (invite-back-error), one of the two, and
// never the step's id, in no address of it (D72-A).
func back(t *testing.T, step secondAnswer, run oidcRun) url.Values {
	t.Helper()
	v, err := url.ParseQuery(run.fragment)
	if err != nil || run.status != 303 || run.cache != "no-store" || len(v) != 1 || v.Get("invite-back") == "" && v.Get("invite-back-error") == "" {
		t.Fatalf("the way back: %+v %v", run, err)
	}
	if strings.Contains(run.fragment, step.Pending) {
		t.Errorf("the way back holds the step's id: %s", run.fragment)
	}
	return v
}

// held runs a whole sign-in at cloud for the step, and returns the confirm
// code of the account held.
func (r providerRig) held(t *testing.T, step secondAnswer, claims map[string]any) string {
	t.Helper()
	v := back(t, step, r.idp.grant(t, r.ts, r.start(t, step), claims))
	if v.Get("invite-back") == "" {
		t.Fatalf("no confirmation: %v", v)
	}
	return v.Get("invite-back")
}

func (r providerRig) link(t *testing.T, step secondAnswer, confirm string) secondAnswer {
	t.Helper()
	return r.choose(t, step, map[string]any{"confirm": confirm, "link": true})
}

// linked are the subjects of the user's identities.
func (r providerRig) linked(t *testing.T, name string) string {
	t.Helper()
	list, err := r.st.Identities(t.Context(), r.user(t, name).ID)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, i := range list {
		out = append(out, i.Subject)
	}
	return strings.Join(out, ",")
}

// untouched fails the test unless the user's code is still good, and nothing
// was made of it.
func (r providerRig) untouched(t *testing.T, name, code string) {
	t.Helper()
	u := r.user(t, name)
	if !r.codeIs(t, u, code) || u.HasPassword || !u.LastLoginAt.IsZero() || r.linked(t, name) != "" {
		t.Errorf("%s: something was spent or stored: %+v, linked %q", name, u, r.linked(t, name))
	}
}

// The password step lists the enabled providers; a sign-in at one, confirmed,
// spends the code, links the account and gives the session together.
func TestProviderAtThePasswordStep(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	if want := `"providers":[{"key":"cloud","name":"Cloud"}]`; !strings.Contains(compact(t, step.text), want) {
		t.Fatalf("the step: %s", step.text)
	}

	confirm := r.held(t, step, map[string]any{"sub": "a1", "email": "Anna@example.com", "name": "Anna B", "preferred_username": "anna.b"})
	resumed := r.choose(t, step, map[string]any{"resume": true})
	if resumed.status != 200 || resumed.Second != "password" || resumed.Pending != step.Pending || !strings.Contains(compact(t, resumed.text), `"user":"anna"`) ||
		!strings.Contains(resumed.text, `"providers"`) {
		t.Fatalf("resumed: %s", resumed.text)
	}
	seen := r.choose(t, step, map[string]any{"confirm": confirm})
	const account = `"account":{"email":"anna@example.com","name":"Anna B","provider":"cloud","provider_name":"Cloud","replaces":[],"subject":"a1","username":"anna.b"}`
	if text := compact(t, seen.text); seen.status != 200 || seen.Token != "" || !strings.Contains(text, account) || !strings.Contains(text, `"step":{`) {
		t.Fatalf("the account: %d %s", seen.status, seen.text)
	}
	r.untouched(t, "anna", code)
	if a := r.link(t, step, "not-the-code"); a.status != 404 || a.Token != "" {
		t.Fatalf("a wrong confirm code: %d %s", a.status, a.text)
	}

	a := r.link(t, step, confirm)
	r.wantSession(t, "the link", a, false)
	if u := r.user(t, "anna"); u.LastLoginAt.IsZero() || u.HasPassword || r.linked(t, "anna") != "a1" {
		t.Errorf("after: %+v, linked %q", u, r.linked(t, "anna"))
	}
	if _, has, _ := r.st.SetupCodeOf(t.Context(), r.user(t, "anna").ID); has {
		t.Error("the code stayed")
	}
	wantRefused(t, "the used step", r.link(t, step, confirm), 401, "2fa_not_started")
	// and the account signs in from now on
	signedInAs(t, r.ts, r.idp.signIn(t, r.ts, "cloud", map[string]any{"sub": "a1"}))

	// neither the step's id nor the confirm code is kept
	var audit string
	testkit.Eventually(t, "the audit's rows", func() bool {
		_, audit = callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
		return strings.Contains(audit, `"identity.link"`)
	})
	if !strings.Contains(compact(t, audit), `"provider":"cloud","subject":"a1"`) {
		t.Errorf("the audit names no account: %s", audit)
	}
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, events := callAPI(t, r.ts, "GET", "/api/v1/log?limit=200", "secret", "")
	var lines []string
	for _, rec := range r.logs.Since(0, nil) {
		lines = append(lines, rec.Line)
	}
	everything := audit + events + storeText(t, r.st) + strings.Join(lines, "\n")
	for what, secret := range map[string]string{"the pending id": step.Pending, "the confirm code": confirm} {
		if strings.Contains(everything, secret) {
			t.Errorf("%s is kept", what)
		}
	}
}

// Each way a sign-in at a provider goes wrong sends the reason back, counts nothing and leaves the code good.
func TestProviderAtThePasswordStepRefused(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t, func(o *Options) { o.AuthFailures = 3 })
	if _, err := r.st.UpdateProvider(t.Context(), "cloud", func(p *store.AuthProvider) error { p.AllowedGroups = []string{"family"}; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	other, err := r.st.AddUser(t.Context(), store.User{Name: "bert", Role: store.RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddSubjectIdentity(t.Context(), other.ID, "cloud", "bert-sub", 0); err != nil {
		t.Fatal(err)
	}
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	family := []string{"family"}

	for reason, run := range map[string]func() oidcRun{
		"denied": func() oidcRun {
			return callback(t, r.ts, "error=access_denied&state="+providerStateOf(t, r.start(t, step)))
		},
		"failed": func() oidcRun { return callback(t, r.ts, "code=wrong&state="+providerStateOf(t, r.start(t, step))) },
		"group":  func() oidcRun { return r.idp.grant(t, r.ts, r.start(t, step), map[string]any{"sub": "a1"}) },
		"taken": func() oidcRun {
			return r.idp.grant(t, r.ts, r.start(t, step), map[string]any{"sub": "bert-sub", "groups": family})
		},
	} {
		if v := back(t, step, run()); v.Get("invite-back-error") != reason || v.Get("invite-back") != "" {
			t.Errorf("%s: %v", reason, v)
		}
	}
	r.untouched(t, "anna", code)
	// nothing counted against the address: the code still signs in
	r.passwordStepWith(t, "anna", code)
}

// The first start moves the step's end once; five starts are all; only the
// newest flow's callback counts, once.
func TestProviderStartsOfAStep(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	claims := map[string]any{"sub": "a1"}

	expires := func() time.Time {
		t.Helper()
		a := r.choose(t, step, map[string]any{"resume": true})
		if a.status != 200 {
			t.Fatalf("resume: %d %s", a.status, a.text)
		}
		return a.ExpiresAt
	}
	before := expires()
	first := r.start(t, step)
	moved := expires()
	if want := r.clock.now().Add(providerStepTTL); !moved.After(before) || !moved.Equal(want) {
		t.Errorf("the step's end %v, then %v, not %v", before, moved, want)
	}
	r.clock.step(time.Minute)
	confirmed := r.held(t, step, claims)
	if got := expires(); !got.Equal(moved) {
		t.Errorf("moved again: %v", got)
	}
	// the older flow comes back after a newer one started
	if v := back(t, step, r.idp.grant(t, r.ts, first, claims)); v.Get("invite-back-error") != "failed" {
		t.Errorf("the older flow: %v", v)
	}
	third := r.start(t, step)
	if a := r.link(t, step, confirmed); a.status != 404 || a.Token != "" {
		t.Errorf("the account held before a new start: %d %s", a.status, a.text)
	}
	if v := back(t, step, r.idp.grant(t, r.ts, third, claims)); v.Get("invite-back") == "" {
		t.Errorf("the newest flow: %v", v)
	}
	if run := callback(t, r.ts, "code=x&state="+providerStateOf(t, third)); run.status != 400 {
		t.Errorf("the same state twice: %+v", run)
	}
	r.start(t, step)
	r.start(t, step)
	wantRefused(t, "the sixth start", r.choose(t, step, map[string]any{"provider": "cloud", "redirect": r.ts.URL + "/"}), 409, "2fa_provider_starts")
	// the step still takes a password
	r.wantSession(t, "a password after", r.choose(t, step, typed), false)
}

// A step that is gone, by time or by another end, takes no account, and a
// step gone by time leaves the code good.
func TestProviderStepGone(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	answer := r.start(t, step)
	r.clock.step(providerStepTTL)
	if v := back(t, step, r.idp.grant(t, r.ts, answer, map[string]any{"sub": "a1"})); v.Get("invite-back-error") != "failed" {
		t.Errorf("expired: %v", v)
	}
	wantRefused(t, "resume when gone", r.choose(t, step, map[string]any{"resume": true}), 401, "2fa_not_started")
	r.untouched(t, "anna", code)

	// finished by a password in another tab
	step = r.passwordStepWith(t, "anna", code)
	confirm := r.held(t, step, map[string]any{"sub": "a1"})
	r.wantSession(t, "the password", r.choose(t, step, typed), false)
	wantRefused(t, "the account after", r.link(t, step, confirm), 401, "2fa_not_started")
	if r.linked(t, "anna") != "" {
		t.Error("linked by a step that was gone")
	}
}

// A request that does not fit: another step's, a bad address, an unknown or
// switched off provider, and a step asked from elsewhere.
func TestProviderStepRequests(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t, func(o *Options) { o.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")} })
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	here := r.ts.URL + "/"
	for what, c := range map[string]struct {
		fields map[string]any
		status int
	}{
		"no redirect":         {map[string]any{"provider": "cloud"}, 400},
		"a redirect alone":    {map[string]any{"password": chosenPassword, "redirect": here}, 400},
		"a link alone":        {map[string]any{"password": chosenPassword, "link": true}, 400},
		"two answers":         {map[string]any{"resume": true, "new_code": true}, 400},
		"an unknown provider": {map[string]any{"provider": "nope", "redirect": here}, 404},
		"one switched off":    {map[string]any{"provider": "off", "redirect": here}, 404},
		"no account held":     {map[string]any{"confirm": "x"}, 404},
	} {
		if a := r.choose(t, step, c.fields); a.status != c.status || a.Token != "" {
			t.Errorf("%s: %d %s", what, a.status, a.text)
		}
	}
	resp, text := testkit.Request(t, r.ts.URL, "POST", "/api/v1/login/second", "", `{"pending":"`+step.Pending+`","resume":true}`,
		testkit.WithoutToken(), testkit.WithHeaders(map[string]string{"X-Forwarded-For": "192.0.2.9"}))
	if resp.StatusCode != 401 || strings.Contains(text, "anna") {
		t.Errorf("resumed from another address: %d %s", resp.StatusCode, text)
	}
	// a callback that comes from another address holds nothing
	v := back(t, step, r.idp.grantFrom(t, r.ts, r.start(t, step), map[string]any{"sub": "a1"}, "192.0.2.9"))
	if v.Get("invite-back-error") != "failed" || v.Get("invite-back") != "" {
		t.Errorf("called back from another address: %v", v)
	}
	r.untouched(t, "anna", code)

	// switched off between the start and the callback, and between the
	// callback and the link
	off := func(on bool) {
		t.Helper()
		if _, err := r.st.UpdateProvider(t.Context(), "cloud", func(p *store.AuthProvider) error { p.Enabled = on; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	answer := r.start(t, step)
	off(false)
	if v := back(t, step, r.idp.grant(t, r.ts, answer, map[string]any{"sub": "a1"})); v.Get("invite-back-error") != "failed" {
		t.Errorf("switched off: %v", v)
	}
	off(true)
	confirm := r.held(t, step, map[string]any{"sub": "a1"})
	off(false)
	wantRefused(t, "switched off before the link", r.link(t, step, confirm), 404, "provider_unknown")
	r.untouched(t, "anna", code)

	// a factor's step takes none of them
	fay, _ := r.withSecond(t, "fay", store.RoleViewer)
	factor := atStep(t, "fay's code", r.loginWithCode(t, "fay", r.passwordCode(t, r.owner, fay.Name)), "code")
	for what, f := range map[string]map[string]any{"a start": {"provider": "cloud", "redirect": here}, "a resume": {"resume": true}, "a confirm": {"confirm": "x"}} {
		if a := r.choose(t, factor, f); a.status != 400 || a.Token != "" {
			t.Errorf("%s before the factor: %d %s", what, a.status, a.text)
		}
	}
}

// An account another user got between the confirmation and the end writes
// nothing and leaves the code good.
func TestProviderAccountTakenAtTheEnd(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	bert, err := r.st.AddUser(t.Context(), store.User{Name: "bert", Role: store.RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	confirm := r.held(t, step, map[string]any{"sub": "a1"})
	if _, err := r.st.AddSubjectIdentity(t.Context(), bert.ID, "cloud", "a1", 0); err != nil {
		t.Fatal(err)
	}
	wantRefused(t, "taken meanwhile", r.link(t, step, confirm), 409, "identity_taken")
	r.untouched(t, "anna", code)
	r.wantSession(t, "a password after", r.choose(t, step, typed), false)
}

// A user with a marked capability is led on to set a factor up after the
// provider, and the account is linked only when that step ends.
func TestProviderThenSettingAFactorUp(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	requireFactor(t, r.st, "setpoint")
	_, code := r.newCodeUser(t, "anna", store.RoleOperator)
	step := r.passwordStepWith(t, "anna", code)
	setup := r.link(t, step, r.held(t, step, map[string]any{"sub": "a1"}))
	wantSetup(t, "after the provider", setup)
	r.untouched(t, "anna", code)
	a := r.choose(t, setup, map[string]any{"code": r.codeFrom(t, setup.Secret, 0)})
	r.wantSession(t, "the factor", a, true)
	if len(a.RecoveryCodes) != store.RecoveryCodeCount || r.linked(t, "anna") != "a1" || r.user(t, "anna").HasPassword {
		t.Errorf("the factor set up: %s", a.text)
	}

	later, code := r.newCodeUser(t, "later", store.RoleOperator)
	step = r.passwordStepWith(t, "later", code)
	a = r.choose(t, r.link(t, step, r.held(t, step, map[string]any{"sub": "b1"})), skipIt)
	r.wantSession(t, "skip", a, false)
	if c, has, _ := r.st.SetupCodeOf(t.Context(), later.ID); !has || c.ReplacesPassword || r.linked(t, "later") != "b1" {
		t.Errorf("the code for later: %+v", c)
	}
}

// The confirm code alone is worth nothing: without the step's id, or with
// another step's, it is refused and spends nothing (D72-A).
func TestProviderConfirmNeedsItsStep(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	_, other := r.newCodeUser(t, "bea", store.RoleViewer)
	second := r.passwordStepWith(t, "bea", other)
	confirm := r.held(t, step, map[string]any{"sub": "a1"})

	for what, body := range map[string]string{
		"a look without a step": `{"confirm":"` + confirm + `"}`,
		"a link without a step": `{"confirm":"` + confirm + `","link":true}`,
	} {
		status, text := callAPI(t, r.ts, "POST", "/api/v1/login/second", "", body)
		if status != 404 || !strings.Contains(text, `"identity_link_unknown"`) {
			t.Errorf("%s: %d %s", what, status, text)
		}
	}
	wantRefused(t, "another step's look", r.choose(t, second, map[string]any{"confirm": confirm}), 404, "identity_link_unknown")
	wantRefused(t, "another step's link", r.link(t, second, confirm), 404, "identity_link_unknown")
	r.untouched(t, "anna", code)
	r.untouched(t, "bea", other)
	r.wantSession(t, "its own step", r.link(t, step, confirm), false)
}

// providerStateOf is the state of the authorization URL a start answered.
func providerStateOf(t *testing.T, answer string) string {
	t.Helper()
	var s struct{ URL string }
	if err := json.Unmarshal([]byte(answer), &s); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(s.URL)
	if err != nil || u.Query().Get("state") == "" {
		t.Fatalf("no state in %s: %v", answer, err)
	}
	return u.Query().Get("state")
}

// A link over another account of the user at the provider names it before,
// and then replaces it.
func TestProviderLinkReplaces(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	anna := r.withPassword(t, "anna", store.RoleViewer)
	if _, err := r.st.AddSubjectIdentity(t.Context(), anna.ID, "cloud", "old-sub", 0); err != nil {
		t.Fatal(err)
	}
	step := r.passwordStepWith(t, "anna", r.passwordCode(t, r.owner, "anna"))
	confirm := r.held(t, step, map[string]any{"sub": "new-sub"})
	seen := r.choose(t, step, map[string]any{"confirm": confirm})
	var out struct {
		Account struct{ Replaces []identityView }
	}
	if json.Unmarshal([]byte(seen.text), &out); len(out.Account.Replaces) != 1 || out.Account.Replaces[0].Subject != "old-sub" {
		t.Fatalf("replaces: %s", seen.text)
	}
	r.wantSession(t, "the link", r.link(t, step, confirm), false)
	if got := r.linked(t, "anna"); got != "new-sub" {
		t.Errorf("linked %q", got)
	}
}

// A callback takes no account for a step that moved on to a factor's set-up,
// nor for a user changed during the trip.
func TestProviderStepMovedOn(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	requireFactor(t, r.st, "setpoint")
	_, code := r.newCodeUser(t, "anna", store.RoleOperator)
	step := r.passwordStepWith(t, "anna", code)
	answer := r.start(t, step)
	wantSetup(t, "after the password", r.choose(t, step, typed))
	if v := back(t, step, r.idp.grant(t, r.ts, answer, map[string]any{"sub": "a1"})); v.Get("invite-back-error") != "failed" || v.Get("invite-back") != "" {
		t.Errorf("at the set-up: %v", v)
	}

	_, code = r.newCodeUser(t, "bea", store.RoleViewer)
	step = r.passwordStepWith(t, "bea", code)
	answer = r.start(t, step)
	if status, text := callAPI(t, r.ts, "PUT", "/api/v1/users/bea", r.owner, `{"disabled":true}`); status != 200 {
		t.Fatalf("disable: %d %s", status, text)
	}
	if v := back(t, step, r.idp.grant(t, r.ts, answer, map[string]any{"sub": "b1"})); v.Get("invite-back-error") != "failed" || v.Get("invite-back") != "" {
		t.Errorf("disabled meanwhile: %v", v)
	}
}

// What fails at the end of the factor's set-up puts the step back to its
// password, with the confirm code used up.
func TestProviderPutBackAtTheSetUp(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		spoil  func(providerRig)
		status int
		code   string
	}{
		"the account taken": {func(r providerRig) {
			bert := r.user(t, "bert")
			if _, err := r.st.AddSubjectIdentity(t.Context(), bert.ID, "cloud", "a1", 0); err != nil {
				t.Fatal(err)
			}
		}, 409, "identity_taken"},
		"the provider switched off": {func(r providerRig) {
			if _, err := r.st.UpdateProvider(t.Context(), "cloud", func(p *store.AuthProvider) error { p.Enabled = false; return nil }, 0); err != nil {
				t.Fatal(err)
			}
		}, 404, "provider_unknown"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newProviderRig(t)
			requireFactor(t, r.st, "setpoint")
			if _, err := r.st.AddUser(t.Context(), store.User{Name: "bert", Role: store.RoleViewer}, "", 0); err != nil {
				t.Fatal(err)
			}
			_, code := r.newCodeUser(t, "anna", store.RoleOperator)
			step := r.passwordStepWith(t, "anna", code)
			confirm := r.held(t, step, map[string]any{"sub": "a1"})
			setup := r.link(t, step, confirm)
			wantSetup(t, "after the provider", setup)
			c.spoil(r)
			wantRefused(t, name, r.choose(t, setup, map[string]any{"code": r.codeFrom(t, setup.Secret, 0)}), c.status, c.code)
			r.untouched(t, "anna", code)
			if hasFactor(t, r.st, "anna") {
				t.Error("the factor was stored")
			}
			if a := r.choose(t, step, map[string]any{"resume": true}); a.status != 200 || a.Second != "password" {
				t.Errorf("resumed: %d %s", a.status, a.text)
			}
			if a := r.link(t, step, confirm); a.status == 200 || a.Token != "" {
				t.Errorf("the confirm code again: %d %s", a.status, a.text)
			}
		})
	}
}

// The confirm code is good once: after the step was put back it links
// nothing, though the account is free again.
func TestProviderConfirmGoodOnce(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	bert, err := r.st.AddUser(t.Context(), store.User{Name: "bert", Role: store.RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	confirm := r.held(t, step, map[string]any{"sub": "a1"})
	i, err := r.st.AddSubjectIdentity(t.Context(), bert.ID, "cloud", "a1", 0)
	if err != nil {
		t.Fatal(err)
	}
	wantRefused(t, "taken", r.link(t, step, confirm), 409, "identity_taken")
	if status, text := callAPI(t, r.ts, "DELETE", "/api/v1/users/bert/identities/"+itoa(i.ID), "secret", ""); status != 200 {
		t.Fatalf("free the account: %d %s", status, text)
	}
	wantRefused(t, "the confirm code again", r.link(t, step, confirm), 404, "identity_link_unknown")
	r.untouched(t, "anna", code)
}

// The sign-in's success clears the failures its code counted.
func TestProviderClearsTheFailures(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t, func(o *Options) { o.AuthFailures = 3 })
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	r.passwordStepWith(t, "anna", code)
	step := r.passwordStepWith(t, "anna", code)
	r.wantSession(t, "the link", r.link(t, step, r.held(t, step, map[string]any{"sub": "a1"})), false)
	// two more looks would not have fitted beside the two before
	next := r.passwordCode(t, r.owner, "anna")
	r.passwordStepWith(t, "anna", next)
	r.passwordStepWith(t, "anna", next)
}

// Another user's waiting e-mail is not bound by a link at this step.
func TestProviderLeavesAWaitingEmail(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	bert, err := r.st.AddUser(t.Context(), store.User{Name: "bert", Role: store.RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddIdentity(t.Context(), bert.ID, "cloud", "bert@example.com", 0); err != nil {
		t.Fatal(err)
	}
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	confirm := r.held(t, step, map[string]any{"sub": "a1", "email": "bert@example.com", "email_verified": true})
	r.wantSession(t, "the link", r.link(t, step, confirm), false)
	list, err := r.st.Identities(t.Context(), bert.ID)
	if err != nil || len(list) != 1 || list[0].Bound() || r.linked(t, "anna") != "a1" {
		t.Errorf("bert's: %+v %v", list, err)
	}
}

// A user with a factor gives its code first, and then links; an invited
// guest that linked is one that signs in already.
func TestProviderAfterAFactorAndAnInvitation(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	fay, _ := r.withSecond(t, "fay", store.RoleViewer)
	first := atStep(t, "fay's code", r.loginWithCode(t, "fay", r.passwordCode(t, r.owner, fay.Name)), "code")
	step := atStep(t, "her factor", r.choose(t, first, map[string]any{"code": r.code(0)}), "password")
	r.wantSession(t, "the link", r.link(t, step, r.held(t, step, map[string]any{"sub": "f1"})), true)

	code := r.invite1(t, "anna", 201, nil).SetupCode
	step = r.passwordStepWith(t, "anna", code)
	r.wantSession(t, "the guest", r.link(t, step, r.held(t, step, map[string]any{"sub": "a1"})), false)
	if a := r.invite1(t, "anna", 200, nil); a.State != store.InviteExisting {
		t.Errorf("invited again: %s", a.text)
	}
}

// A sign-in through a provider whose code stands in place of the password
// reaches this step, and lists the providers.
func TestProviderSignInReachesTheStep(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	anna := r.withPassword(t, "anna", store.RoleViewer)
	if _, err := r.st.AddSubjectIdentity(t.Context(), anna.ID, "cloud", "a1", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := storekit.Raw(t, r.st).ExecContext(t.Context(), `UPDATE users SET provider_2fa = 1 WHERE id = ?`, anna.ID); err != nil {
		t.Fatal(err)
	}
	code := r.passwordCode(t, r.owner, "anna")
	status, out := finish(t, r.ts, r.idp.signIn(t, r.ts, "cloud", map[string]any{"sub": "a1"}))
	pending, _ := out["pending"].(string)
	if status != 200 || out["second"] != "setup_code" || pending == "" {
		t.Fatalf("the sign-in: %d %v", status, out)
	}
	step := atStep(t, "the code", r.choose(t, secondAnswer{Pending: pending}, map[string]any{"code": code}), "password")
	if !strings.Contains(step.text, `"providers"`) || !strings.Contains(step.text, `"cloud"`) {
		t.Errorf("the step: %s", step.text)
	}
}

// A provider not reached is no start of the step, and a list of providers
// that cannot be read leaves the step without one.
func TestProviderNotReachedOrNotRead(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	gone := newFakeIdP(t)
	gone.srv.Close()
	if _, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "gone", Issuer: gone.srv.URL, ClientID: fakeClientID, ClientSecret: "s", Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	for range providerStarts + 1 {
		wantRefused(t, "not reached", r.choose(t, step, map[string]any{"provider": "gone", "redirect": r.ts.URL + "/"}), 502, "provider_unreached")
	}
	for range providerStarts {
		r.start(t, step)
	}
	wantRefused(t, "the sixth", r.choose(t, step, map[string]any{"provider": "cloud", "redirect": r.ts.URL + "/"}), 409, "2fa_provider_starts")

	if _, err := storekit.Raw(t, r.st).ExecContext(t.Context(), `ALTER TABLE auth_providers RENAME TO auth_providers_away`); err != nil {
		t.Fatal(err)
	}
	a := r.passwordStepWith(t, "anna", code)
	if !strings.Contains(compact(t, a.text), `"providers":[]`) {
		t.Errorf("the step: %s", a.text)
	}
}

// A start that failed still counts for the step's flows, which only rise, and
// does not move the step's end again.
func TestProviderFailedStart(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	gone := newFakeIdP(t)
	gone.srv.Close()
	if _, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "gone", Issuer: gone.srv.URL, ClientID: fakeClientID, ClientSecret: "s", Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	fail := func() {
		t.Helper()
		wantRefused(t, "not reached", r.choose(t, step, map[string]any{"provider": "gone", "redirect": r.ts.URL + "/"}), 502, "provider_unreached")
	}
	expires := func() time.Time {
		t.Helper()
		a := r.choose(t, step, map[string]any{"resume": true})
		if a.status != 200 {
			t.Fatalf("resume: %d %s", a.status, a.text)
		}
		return a.ExpiresAt
	}

	// no start has succeeded: a second failure extends nothing
	fail()
	moved := expires()
	r.clock.step(time.Minute)
	fail()
	if got := expires(); !got.Equal(moved) {
		t.Errorf("a failed start moved the end again: %v, then %v", moved, got)
	}

	// a flow from before a failed start stays outdated
	older := r.start(t, step)
	fail()
	if v := back(t, step, r.idp.grant(t, r.ts, older, map[string]any{"sub": "a1"})); v.Get("invite-back-error") != "failed" || v.Get("invite-back") != "" {
		t.Errorf("the flow from before the failed start: %v", v)
	}
}

// A provider's answer may be of any size: the log of a link refused at
// the sign-in takes of it what it takes of every error of the flow.
func TestProviderRefusedAtTheStepIsLoggedCut(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	started := r.start(t, r.passwordStepWith(t, "anna", code))
	// the callback reads the provider's discovery again
	r.s.oidc.mu.Lock()
	r.s.oidc.discovery = nil
	r.s.oidc.mu.Unlock()
	r.idp.issuer = "http://example.invalid/" + strings.Repeat("a", 100<<10)
	r.idp.grant(t, r.ts, started, map[string]any{"sub": "a1"})
	var cur testkit.Cursor
	line, _ := r.logs.Await(t, cur, "the refusal", testkit.Msg("api: OpenID Connect link at the sign-in refused"))
	if why := line.Attrs["error"]; len(why) == 0 || len(why) > oidcLogError {
		t.Errorf("an error of %d bytes in the log", len(why))
	}
}

// The answer of a provider not reached, at the start of a sign-in and so
// to who follows an invitation, takes no more of its error than the log.
func TestProviderNotReachedIsAnsweredCut(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	_, code := r.newCodeUser(t, "anna", store.RoleViewer)
	step := r.passwordStepWith(t, "anna", code)
	r.idp.issuer = "http://example.invalid/" + strings.Repeat("a", 100<<10)
	a := r.choose(t, step, map[string]any{"provider": "cloud", "redirect": r.ts.URL + "/"})
	wantRefused(t, "not reached", a, 502, "provider_unreached")
	if len(a.text) > 4*oidcLogError {
		t.Errorf("an answer of %d bytes", len(a.text))
	}
}

// A sign-in through a provider that is refused keeps the account's name
// whole up to the longest a user may have, as every failed sign-in does.
func TestProviderSignInRefusedKeepsALongName(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	email := strings.Repeat("a", store.MaxUserName-len("@example.invalid")) + "@example.invalid"
	r.idp.signIn(t, r.ts, "cloud", map[string]any{"sub": "x1", "email": email, "email_verified": true})
	var lines []struct{ Summary struct{ User string } }
	if code := getJSON(t, r.ts, r.owner, "/api/v1/log?kind=login_failed", &lines); code != 200 || len(lines) != 1 || lines[0].Summary.User != email {
		t.Errorf("the log: %d %v", code, lines)
	}
}

// An address of any size that a provider verified, and no user is created
// for, is logged cut.
func TestProviderUserNotCreatedIsLoggedCut(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	if _, err := r.st.UpdateProvider(t.Context(), "cloud", func(p *store.AuthProvider) error {
		p.AutoCreate, p.AutoRole, p.AutoDomains = true, store.RoleGuest, []string{"example.invalid"}
		return nil
	}, 0); err != nil {
		t.Fatal(err)
	}
	// where a name must be an e-mail address, the address is the name
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", r.owner, `{"auth.user_names":"email"}`); code != 200 {
		t.Fatalf("the setting: %d %s", code, text)
	}
	r.idp.signIn(t, r.ts, "cloud", map[string]any{"sub": "x1", "email": strings.Repeat("a", 100<<10) + "@example.invalid", "email_verified": true})
	var cur testkit.Cursor
	line, _ := r.logs.Await(t, cur, "the refusal", testkit.Msg("api: a provider's user not created"))
	if why := line.Attrs["error"]; len(why) == 0 || len(why) > oidcLogError {
		t.Errorf("an error of %d bytes in the log", len(why))
	}
}
