// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// POST /api/v1/invitations and the invited guest's sign-in (AP Apartments
// v1.6, Block 15).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/qrcode"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// inviteRig is a server with the apartments a1 and a2 (in UTC), olga, the
// owner, signed in with a factor's session, and an address and a CA for the
// links. The password is not asked again unless a test turns that on.
type inviteRig struct {
	codeRig
	logs *testkit.Watch[testkit.Record]
}

func newInviteRig(t *testing.T, mods ...func(*Options)) inviteRig {
	t.Helper()
	c := newAskClock()
	opts := askingOptions(t, t.TempDir(), "secret")
	opts.askClock, opts.AuthFailures, opts.asksOff = c.now, 1000, true
	opts.PublicURL = "https://heating.example.invalid"
	opts.TLS = boxAndPublic{fakeSource{certs.Status{Source: "files"}}}
	for _, m := range mods {
		m(&opts)
	}
	s := startServer(t, quiet(), withLog(slog.LevelDebug), withOptions(opts))
	r := secondRig{rig: s, opts: opts, st: opts.Store, clock: c}
	olga, _ := r.withSecond(t, "olga", store.RoleOwner)
	m := marksRig{secondRig: r, olga: olga}
	for _, k := range []string{"a1", "a2"} {
		if _, err := r.st.AddApartment(t.Context(), store.Apartment{Key: k, Name: "Flat " + k, TimeZone: "UTC"}, 0); err != nil {
			t.Fatal(err)
		}
	}
	return inviteRig{codeRig: codeRig{marksRig: m, owner: m.session(t, olga, true)}, logs: s.log}
}

// compact is a JSON answer without its indentation.
func compact(t *testing.T, text string) string {
	t.Helper()
	var b bytes.Buffer
	if err := json.Compact(&b, []byte(text)); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
	return b.String()
}

// inviteStart is the one reading of the clock that every day of these tests
// counts from: an entry built twice is the same entry, whatever minute it is.
var inviteStart = time.Now().UTC()

// day is the local time, in UTC, d days from inviteStart.
func day(d int) string { return inviteStart.AddDate(0, 0, d).Format("2006-01-02T15:04") }

// entry is an entry of an invitation: the apartment from day a to day b.
func entry(apt string, a, b int) map[string]any {
	return map[string]any{"key": apt, "starts_local": day(a), "ends_local": day(b)}
}

// inviting is the body of an invitation of name with the entries and more
// fields.
func inviting(name string, entries []map[string]any, more map[string]any) string {
	body := map[string]any{"name": name, "apartments": entries}
	for k, v := range more {
		body[k] = v
	}
	b, _ := json.Marshal(body)
	return string(b)
}

type invited struct {
	status int
	text   string

	State      string     `json:"state"`
	User       userView   `json:"user"`
	Stays      []stayView `json:"stays"`
	SetupCode  string     `json:"setup_code"`
	CodeEnds   time.Time  `json:"setup_code_expires_at"`
	Link       string     `json:"link"`
	LinkBare   string     `json:"link_bare"`
	Direct     string     `json:"direct"`
	DirectBare string     `json:"direct_bare"`
	OwnCA      *bool      `json:"direct_own_ca"`
	QR         string     `json:"qr"`
	Code       string     `json:"code"`
	Params     struct {
		Apartment string  `json:"apartment"`
		User      string  `json:"user"`
		Field     string  `json:"field"`
		Min       float64 `json:"min"`
		Max       float64 `json:"max"`
	} `json:"params"`
}

func (r inviteRig) invite(t *testing.T, bearer, body string) invited {
	t.Helper()
	status, text := callAPI(t, r.ts, "POST", "/api/v1/invitations", bearer, body)
	a := invited{status: status, text: text}
	json.Unmarshal([]byte(text), &a)
	return a
}

// tryInvite is invite for a goroutine other than the test's: an error of the
// request is reported and leaves the answer without a status.
func (r inviteRig) tryInvite(t *testing.T, bearer, body string) invited {
	resp, text, err := testkit.TryRequest(r.ts.URL, "POST", "/api/v1/invitations", bearer, body)
	if err != nil {
		t.Error(err)
		return invited{}
	}
	a := invited{status: resp.StatusCode, text: text}
	json.Unmarshal([]byte(text), &a)
	return a
}

// invite1 invites name to a1 for a few days, which must answer status.
func (r inviteRig) invite1(t *testing.T, name string, status int, more map[string]any) invited {
	t.Helper()
	a := r.invite(t, r.owner, inviting(name, []map[string]any{entry("a1", 1, 4)}, more))
	if a.status != status {
		t.Fatalf("the invitation of %s: %d %s", name, a.status, a.text)
	}
	return a
}

// staysOf counts the stays of the user name.
func (r inviteRig) staysOf(t *testing.T, name string) int {
	t.Helper()
	rows, err := r.st.StaysOf(t.Context(), r.user(t, name).UUID)
	if err != nil {
		t.Fatal(err)
	}
	return len(rows)
}

func (r inviteRig) hasUser(t *testing.T, name string) bool {
	t.Helper()
	_, ok, err := r.st.User(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// The five states of a user an invitation names.
func TestInvitationStates(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)

	// no user: made, with a code and the stays
	made := r.invite1(t, "Anna", 201, map[string]any{"display_name": "Anna A"})
	if made.State != "made" || made.SetupCode == "" || made.CodeEnds.IsZero() || made.User.Name != "anna" ||
		made.User.DisplayName != "Anna A" || made.User.Role != "guest" || made.User.HasPassword || len(made.Stays) != 1 || r.staysOf(t, "anna") != 1 {
		t.Fatalf("made: %s", made.text)
	}
	if got := r.user(t, "anna"); got.InvitedBy != r.olga.ID || !got.Scoped {
		t.Errorf("made by the owner and scoped: %+v", got)
	}

	// never signed in: a new code, the old one gone, the stay it has kept
	body := inviting("anna", []map[string]any{entry("a1", 1, 4), entry("a2", 5, 6)}, nil)
	again := r.invite(t, r.owner, body)
	if again.status != 200 || again.State != "renewed" || again.SetupCode == "" || again.SetupCode == made.SetupCode || len(again.Stays) != 2 ||
		again.Stays[0].ID != made.Stays[0].ID || r.staysOf(t, "anna") != 2 {
		t.Fatalf("renewed: %d %s", again.status, again.text)
	}
	if a := r.loginWithCode(t, "anna", made.SetupCode); a.status != 403 {
		t.Errorf("the replaced code: %d %s", a.status, a.text)
	}
	// the same again: nothing more is written
	if third := r.invite(t, r.owner, body); third.status != 200 || r.staysOf(t, "anna") != 2 || third.Stays[1].ID != again.Stays[1].ID {
		t.Errorf("the same invitation again: %d %s", third.status, third.text)
	}

	// signs in already: a password, a provider, a factor or a first sign-in
	pw, err := r.st.AddUser(t.Context(), store.User{Name: "pam", Role: "guest"}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	factor := r.invite1(t, "fay", 201, nil).User.Name
	if _, err := r.st.SetFactor(t.Context(), r.user(t, factor).ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	seen := r.invite1(t, "sam", 201, nil).User.Name
	if err := r.st.NoteLogin(t.Context(), r.user(t, seen).ID); err != nil {
		t.Fatal(err)
	}
	prov := r.invite1(t, "pia", 201, nil).User.Name
	idp, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "idp", Name: "IdP", Issuer: "https://idp.example.invalid", ClientID: "massimo", Enabled: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddIdentity(t.Context(), r.user(t, prov).ID, idp.Key, "pia@example.invalid", 0); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{pw.Name, factor, seen, prov} {
		before := r.user(t, name)
		a := r.invite(t, r.owner, inviting(name, []map[string]any{entry("a2", 10, 12)}, map[string]any{"display_name": "Changed", "expires_at": time.Now().Add(time.Hour)}))
		if a.status != 200 || a.State != "existing" || a.SetupCode != "" || !a.CodeEnds.IsZero() || a.Link != "" || a.Direct != "" || !strings.HasSuffix(a.LinkBare, "&user="+name) || strings.Contains(a.LinkBare, "invite") ||
			a.DirectBare != "https://heating.example.invalid/#user="+name || a.QR == "" || len(a.Stays) != 1 {
			t.Errorf("existing %s: %d %s", name, a.status, a.text)
		}
		after := r.user(t, name)
		if after.HasPassword != before.HasPassword || after.DisplayName != before.DisplayName || !after.ExpiresAt.Equal(before.ExpiresAt) {
			t.Errorf("existing %s was changed: %+v", name, after)
		}
	}
	// an API key alone makes no user existing
	key := r.invite1(t, "kim", 201, nil)
	if _, _, err := r.st.AddToken(t.Context(), r.user(t, "kim").ID, store.TokenAPI, "k", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if a := r.invite1(t, "kim", 200, nil); a.State != "renewed" || a.SetupCode == key.SetupCode {
		t.Errorf("a key alone: %s", a.text)
	}

	// signs in already, and no guest: refused, and not scoped
	if _, err := r.st.AddUser(t.Context(), store.User{Name: "vera", Role: store.RoleViewer}, secondPassword, 0); err != nil {
		t.Fatal(err)
	}
	a := r.invite1(t, "vera", 409, nil)
	if a.Code != "invitation_not_guest" || r.user(t, "vera").Scoped || r.staysOf(t, "vera") != 0 {
		t.Errorf("no guest: %s", a.text)
	}
}

// The body's form is refused before anything is read of the user.
func TestInvitationForm(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	one := []map[string]any{entry("a1", 1, 2)}
	for _, c := range []struct {
		body, code string
		status     int
	}{
		{inviting("bad name", one, nil), "user_name_bad", 400},
		{inviting("anna", one, map[string]any{"life": 0}), "code_life_bad", 400},
		{inviting("anna", one, map[string]any{"life": 3599}), "code_life_bad", 400},
		{inviting("anna", one, map[string]any{"life": 31 * 86400}), "code_life_bad", 400},
		{inviting("anna", one, map[string]any{"role": "viewer"}), "invitation_role_not_guest", 400},
		{inviting("anna", one, map[string]any{"role": "nobody"}), "invitation_role_not_guest", 400},
		{inviting("anna", nil, nil), "", 400},
		{inviting("anna", []map[string]any{entry("zz", 1, 2)}, nil), "apartment_unknown", 404},
		{inviting("anna", []map[string]any{entry("a1", 1, 2), {"key": "a2", "starts_local": "tomorrow"}}, nil), "stay_local_bad", 400},
		{inviting("anna", []map[string]any{{"key": "a1", "ends_local": day(-1)}}, nil), "", 400},
		{inviting("anna", slices.Repeat(one, maxInvitationStays+1), nil), "", 400},
		// the number is judged first, before the store is asked of anything
		{inviting("anna", slices.Repeat([]map[string]any{entry("zz", 1, 2)}, maxInvitationStays+1), map[string]any{"role": "nobody"}), "", 400},
	} {
		a := r.invite(t, r.owner, c.body)
		if a.status != c.status || a.Code != c.code {
			t.Errorf("%s: %d %s, want %d %q", c.body, a.status, a.text, c.status, c.code)
		}
		if c.code == "stay_local_bad" && a.Params.Field != "apartments[1].starts_local" {
			t.Errorf("the field: %s", a.text)
		}
		if c.code == "code_life_bad" && (a.Params.Min != 3600 || a.Params.Max != 2592000) {
			t.Errorf("the bounds: %s", a.text)
		}
	}
	if r.hasUser(t, "anna") {
		t.Error("a refused invitation made the user")
	}
	// the entry at fault is named
	a := r.invite(t, r.owner, inviting("anna", []map[string]any{entry("a1", 1, 2), entry("a2", 4, 3)}, nil))
	if a.status != 400 || !strings.Contains(a.text, "apartments[1]: ") {
		t.Errorf("the entry: %d %s", a.status, a.text)
	}
	if a := r.invite(t, r.owner, inviting("anna", slices.Repeat(one, maxInvitationStays), nil)); a.status != 201 {
		t.Errorf("%d entries: %d %s", maxInvitationStays, a.status, a.text)
	}
}

// The user, its code and its stays are written together or not at all.
func TestInvitationAllOrNothing(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	over := []map[string]any{entry("a1", 1, 4), entry("a2", 1, 4), entry("a1", 3, 6)}
	a := r.invite(t, r.owner, inviting("anna", over, nil))
	if a.status != 409 || a.Code != "stay_overlap" || a.Params.Apartment != "a1" || a.Params.User != "anna" || r.hasUser(t, "anna") {
		t.Fatalf("an overlap for a new user: %d %s", a.status, a.text)
	}
	made := r.invite1(t, "anna", 201, nil)
	a = r.invite(t, r.owner, inviting("anna", []map[string]any{entry("a2", 1, 4), entry("a1", 3, 6)}, nil))
	if a.status != 409 || a.Params.Apartment != "a1" || r.staysOf(t, "anna") != 1 {
		t.Fatalf("an overlap for a renewed user: %d %s", a.status, a.text)
	}
	// its code was not replaced
	atStep(t, "the first code", r.loginWithCode(t, "anna", made.SetupCode), "password")
}

// maker gives the role of a scoped maker and returns mia, with a stay in a1
// from yesterday for ten days, and its session.
func (r inviteRig) maker(t *testing.T) (store.User, string) {
	t.Helper()
	// what the built-in guest holds and guests, and no more
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "host", Capabilities: []string{"read", "setpoint", "guests", "units.read"}}, 0); err != nil {
		t.Fatal(err)
	}
	mia, err := r.st.AddUser(t.Context(), store.User{Name: "mia", DisplayName: "Mia", Role: "host"}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddStay(t.Context(), "a1", "mia", day(-1), day(10), 0); err != nil {
		t.Fatal(err)
	}
	return mia, r.marksRig.session(t, mia, true)
}

// A scoped maker invites within its own stay, to the users it made alone,
// and learns of any other user that its name is taken and no more: the
// answer of POST /api/v1/users.
func TestInvitationOfAScopedMaker(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	mia, session := r.maker(t)

	ok := r.invite(t, session, inviting("dave", []map[string]any{entry("a1", 1, 4)}, nil))
	if ok.status != 201 || r.user(t, "dave").InvitedBy != mia.ID || !r.user(t, "dave").BoundByMaker {
		t.Fatalf("the maker's guest: %d %s", ok.status, ok.text)
	}
	for _, c := range []struct {
		what string
		e    []map[string]any
	}{
		{"another apartment", []map[string]any{entry("a2", 1, 4)}},
		{"an unknown apartment", []map[string]any{entry("zz", 1, 4)}},
		{"beyond its own stay", []map[string]any{entry("a1", 1, 11)}},
		{"an open end", []map[string]any{{"key": "a1", "starts_local": day(1)}}},
	} {
		a := r.invite(t, session, inviting("erin", c.e, nil))
		if a.status != 400 || a.Code != "stay_outside_yours" || r.hasUser(t, "erin") {
			t.Errorf("%s: %d %s", c.what, a.status, a.text)
		}
	}

	// a stay the user has already is that stay, though it lies beyond the
	// maker's own now
	if _, err := r.st.AddStay(t.Context(), "a1", "dave", day(20), day(22), 0); err != nil {
		t.Fatal(err)
	}
	have := entry("a1", 20, 22)
	if a := r.invite(t, session, inviting("dave", []map[string]any{have}, nil)); a.status != 200 || len(a.Stays) != 1 || r.staysOf(t, "dave") != 2 {
		t.Errorf("a stay it has: %d %s", a.status, a.text)
	}

	// every user it did not make, whatever it is
	for name, role := range map[string]string{"zed": "guest", "vera": store.RoleViewer} {
		if _, err := r.st.AddUser(t.Context(), store.User{Name: name, Role: role}, secondPassword, 0); err != nil {
			t.Fatal(err)
		}
	}
	_, taken := callAPI(t, r.ts, "POST", "/api/v1/users", session, `{"name":"zed","role":"guest"}`)
	for _, name := range []string{"zed", "vera", "olga", "mia"} {
		for _, e := range [][]map[string]any{{entry("a1", 1, 4)}, {entry("a2", 1, 4)}, {{"key": "a1", "starts_local": "x"}}} {
			a := r.invite(t, session, inviting(name, e, nil))
			if a.status != http.StatusConflict || strings.ReplaceAll(a.text, name, "zed") != taken {
				t.Errorf("%s with %v: %d %s, POST /users answers %s", name, e, a.status, a.text, taken)
			}
		}
	}
	// a role it may not give
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "visitor", Guest: true, Capabilities: []string{"read", "lock"}}, 0); err != nil {
		t.Fatal(err)
	}
	a := r.invite(t, session, inviting("erin", []map[string]any{entry("a1", 1, 4)}, map[string]any{"role": "visitor"}))
	if a.status != 403 || r.hasUser(t, "erin") {
		t.Errorf("a role it may not give: %d %s", a.status, a.text)
	}
}

// Who may call: a signed-in session with guests, unscoped with apartments
// too.
func TestInvitationCallers(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	st := r.st
	sessionOf := func(name string, caps ...string) string {
		if _, err := st.AddRole(t.Context(), store.Role{Key: name, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
		u, err := st.AddUser(t.Context(), store.User{Name: name, Role: name}, secondPassword, 0)
		if err != nil {
			t.Fatal(err)
		}
		return r.marksRig.session(t, u, true)
	}
	_, key, err := st.AddToken(t.Context(), r.olga.ID, store.TokenAPI, "k", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	body := inviting("anna", []map[string]any{entry("a1", 1, 2)}, nil)
	for _, c := range []struct{ what, bearer, code string }{
		{"an API key", key, "2fa_reset_session"},
		{"guests without apartments", sessionOf("g", "read", "guests"), "capability_required"},
		{"apartments without guests", sessionOf("k", "read", "apartments"), "capability_required"},
	} {
		if a := r.invite(t, c.bearer, body); a.status != 403 || a.Code != c.code {
			t.Errorf("%s: %d %s, want %s", c.what, a.status, a.text, c.code)
		}
	}
	if r.hasUser(t, "anna") {
		t.Error("a refused caller made a user")
	}
}

// The password is asked once, after every refusal and before any write.
func TestInvitationAsks(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t, func(o *Options) { o.asksOff = false })
	r.clock.step(time.Hour)
	body := inviting("anna", []map[string]any{entry("a1", 1, 4)}, nil)
	if a := r.invite(t, r.owner, body); a.status != 403 || a.Code != "password_needed" || r.hasUser(t, "anna") {
		t.Fatalf("without the password: %d %s", a.status, a.text)
	}
	// a refusal comes before the ask
	over := inviting("anna", []map[string]any{entry("a1", 1, 4), entry("a1", 2, 5)}, nil)
	if a := r.invite(t, r.owner, over); a.Code != "stay_overlap" {
		t.Errorf("an overlap: %d %s", a.status, a.text)
	}
	status, text := askedWith(t, r.ts, "POST", "/api/v1/invitations", r.owner, body, proofFor(t, r.s, r.olga.ID))
	if status != 201 || !r.hasUser(t, "anna") || r.staysOf(t, "anna") != 1 {
		t.Errorf("with the password: %d %s", status, text)
	}
}

// Lives, on all three routes, and the cut at the account's end.
func TestInvitationLife(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	near := func(what string, got time.Time, after time.Duration) {
		t.Helper()
		if d := time.Until(got) - after; d > time.Minute || d < -time.Minute {
			t.Errorf("%s: the code ends in %v, want %v", what, time.Until(got), after)
		}
	}
	near("none", r.invite1(t, "a", 201, nil).CodeEnds, 7*24*time.Hour)
	near("null", r.invite1(t, "b", 201, map[string]any{"life": nil}).CodeEnds, 7*24*time.Hour)
	near("an hour", r.invite1(t, "c", 201, map[string]any{"life": 3600}).CodeEnds, time.Hour)
	near("30 days", r.invite1(t, "d", 201, map[string]any{"life": 2592000}).CodeEnds, 30*24*time.Hour)
	// the account's end cuts it, under an hour too, and not a stay's end
	end := time.Now().Add(20 * time.Minute)
	near("the account", r.invite1(t, "e", 201, map[string]any{"expires_at": end.Format(time.RFC3339)}).CodeEnds, 20*time.Minute)
	near("the account, renewed", r.invite1(t, "e", 200, map[string]any{"life": 86400}).CodeEnds, 20*time.Minute)

	// POST /users and the factor's code take it too
	var u struct {
		Ends time.Time `json:"setup_code_expires_at"`
	}
	code, text := callAPI(t, r.ts, "POST", "/api/v1/users", r.owner, `{"name":"f","role":"guest","one_time_code":true,"life":7200}`)
	json.Unmarshal([]byte(text), &u)
	if code != 201 {
		t.Fatalf("POST /users: %d %s", code, text)
	}
	near("POST /users", u.Ends, 2*time.Hour)
	for body, want := range map[string]string{
		`{"name":"g","role":"guest","life":7200}`:                         "",
		`{"name":"g","role":"guest","one_time_code":true,"life":2678400}`: "code_life_bad",
	} {
		if code, text := callAPI(t, r.ts, "POST", "/api/v1/users", r.owner, body); code != 400 || want != "" && answerCode(text) != want {
			t.Errorf("%s: %d %s", body, code, text)
		}
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/users/f", r.owner, `{"life":7200}`); code != 400 {
		t.Errorf("PUT with life: %d %s", code, text)
	}
	code, text = callAPI(t, r.ts, "POST", codePath("f"), r.owner, `{"replaces_password":true,"life":3600}`)
	var shown invited
	json.Unmarshal([]byte(text), &shown)
	if code != 200 || shown.Link == "" || shown.LinkBare == "" || shown.Direct == "" || shown.DirectBare == "" || shown.QR == "" || shown.OwnCA == nil {
		t.Fatalf("a guest's new code: %d %s", code, text)
	}
	near("the factor's code", shown.CodeEnds, time.Hour)
	if code, text := callAPI(t, r.ts, "POST", codePath("f"), r.owner, `{"replaces_password":true,"life":60}`); code != 400 || answerCode(text) != "code_life_bad" {
		t.Errorf("a short life: %d %s", code, text)
	}
	// no links for a user that is no guest
	if _, err := r.st.AddUser(t.Context(), store.User{Name: "vera", Role: store.RoleViewer}, secondPassword, 0); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, r.ts, "POST", codePath("vera"), r.owner, `{"replaces_password":true}`); code != 200 || strings.Contains(text, "link") {
		t.Errorf("a viewer's code: %d %s", code, text)
	}
}

// The links name the server's configured address, never the request's host;
// without a CA of its own there is no app link.
func TestInvitationLinksOfTheServer(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	a := r.invite1(t, "anna@example.invalid", 201, nil)
	const want = "https://heating.example.invalid/#invite="
	if !strings.HasPrefix(a.Direct, want+a.SetupCode+"&user=anna%40example.invalid") || a.OwnCA == nil || *a.OwnCA ||
		!strings.Contains(a.Link, "&invite="+a.SetupCode+"&user=anna%40example.invalid") || !strings.Contains(a.LinkBare, "&invite=&user=") || a.QR == "" {
		t.Errorf("the links: %s", a.text)
	}
	if strings.Contains(a.text, "127.0.0.1") {
		t.Errorf("the request's address is in the answer: %s", a.text)
	}
	noCA := newInviteRig(t, func(o *Options) { o.TLS = nil })
	if a := noCA.invite1(t, "anna", 201, nil); a.Link != "" || a.LinkBare != "" || a.Direct == "" {
		t.Errorf("without a CA: %s", a.text)
	}
}

// What the password step says of an invitation, and that looking at it
// spends nothing.
func TestInvitationSignIn(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	mia, session := r.maker(t)
	made := r.invite(t, session, inviting("anna", []map[string]any{entry("a1", 1, 4), entry("a1", 5, 6)}, nil))
	if made.status != 201 {
		t.Fatalf("%d %s", made.status, made.text)
	}
	code := made.SetupCode

	step := r.passwordStepWith(t, "anna", code)
	const want = `"invitation":{"by":"Mia","apartments":[{"key":"a1","name":"Flat a1"}]}`
	if !strings.Contains(compact(t, step.text), want) {
		t.Fatalf("the step: %s", step.text)
	}
	// the code is good, and nothing was made of it
	if u := r.user(t, "anna"); u.HasPassword || !u.LastLoginAt.IsZero() {
		t.Errorf("the step changed the user: %+v", u)
	}
	// a step that timed out leaves the code good
	r.clock.step(10 * time.Minute)
	if a := r.choose(t, step, typed); a.status == 200 {
		t.Errorf("a step of ten minutes ago: %s", a.text)
	}
	// two look and the guest signs in: one code, one session
	steps := []secondAnswer{r.passwordStepWith(t, "anna", code), r.passwordStepWith(t, "anna", code), r.passwordStepWith(t, "anna", code)}
	var wg sync.WaitGroup
	answers := make([]secondAnswer, len(steps))
	for i := range steps {
		body := map[string]any{"pending": steps[i].Pending}
		maps.Copy(body, typed)
		text, _ := json.Marshal(body)
		wg.Go(func() {
			resp, out, err := testkit.TryRequest(r.ts.URL, "POST", "/api/v1/login/second", "", string(text))
			if err != nil {
				t.Error(err)
				return
			}
			answers[i] = readSecond(resp.StatusCode, out)
		})
	}
	wg.Wait()
	sessions := 0
	for _, a := range answers {
		if a.Token != "" {
			sessions++
		}
	}
	if sessions != 1 {
		t.Errorf("%d sessions of one code: %v", sessions, answers)
	}

	// after a factor, the step says it too
	other := r.invite(t, session, inviting("bea", []map[string]any{entry("a1", 1, 4)}, nil))
	if _, err := r.st.SetFactor(t.Context(), r.user(t, "bea").ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	next := r.choose(t, atStep(t, "bea's code", r.loginWithCode(t, "bea", other.SetupCode), "code"), map[string]any{"code": r.code(0)})
	if !strings.Contains(compact(t, next.text), `"invitation":{"by":"Mia"`) {
		t.Errorf("after a factor: %s", next.text)
	}

	// no invitation: a viewer, a guest nobody made, a guest whose maker is
	// gone; past stays count for none
	_, vera := r.newCodeUser(t, "vera", store.RoleViewer)
	if a := r.passwordStepWith(t, "vera", vera); strings.Contains(a.text, "invitation") {
		t.Errorf("a viewer: %s", a.text)
	}
	fay := r.invite(t, session, inviting("fay", []map[string]any{entry("a1", 1, 4)}, nil))
	if err := r.st.DeleteUser(t.Context(), mia.Name, 0); err != nil {
		t.Fatal(err)
	}
	if a := r.passwordStepWith(t, "fay", fay.SetupCode); strings.Contains(a.text, "invitation") {
		t.Errorf("the maker is gone: %s", a.text)
	}
}

// The code is in the one answer that made it: no log line, no audit row, no
// row of the store carries it.
func TestInvitationCodeIsKeptNowhere(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	a := r.invite1(t, "anna", 201, nil)
	b := r.invite1(t, "anna", 200, nil)
	// an invitation refused after the user was judged
	r.invite(t, r.owner, inviting("anna", []map[string]any{entry("a1", 2, 3)}, nil))
	r.choose(t, r.passwordStepWith(t, "anna", b.SetupCode), typed)
	testkit.Eventually(t, "the audit's rows", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
		return strings.Count(text, `"user.invite"`) >= 3
	})
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, audit := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
	_, events := callAPI(t, r.ts, "GET", "/api/v1/log?limit=200", "secret", "")
	var lines []string
	for _, rec := range r.logs.Since(0, nil) {
		lines = append(lines, rec.Line)
	}
	everything := audit + events + storeText(t, r.st) + strings.Join(lines, "\n")
	if !slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, "user invited") }) {
		t.Fatal("the log is not watched")
	}
	for _, secret := range []string{a.SetupCode, b.SetupCode} {
		for _, form := range []string{secret, strings.ReplaceAll(secret, "-", "")} {
			if secret == "" || strings.Contains(everything, form) {
				t.Errorf("%q is kept", form)
			}
		}
	}
}

// A right code at step one counts one failure for the name, which the
// sign-in's success clears, so that looking at an invitation counts but does
// not lock a guest that signs in.
func TestInvitationCodeCountsUntilTheSignInEnds(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t, func(o *Options) { o.AuthFailures = 3 })
	code := r.invite1(t, "anna", 201, nil).SetupCode
	// neither the page nor anything read beside it redeems
	if status, _ := callAPI(t, r.ts, "GET", "/", "", ""); status != 200 {
		t.Fatalf("GET /: %d", status)
	}
	r.passwordStepWith(t, "anna", code)
	step := r.passwordStepWith(t, "anna", code)
	r.wantSession(t, "the guest", r.choose(t, step, typed), false)
	// cleared: two more looks would not have fitted beside the two before
	next := r.invite1(t, "bea", 201, nil).SetupCode
	r.passwordStepWith(t, "bea", next)
	r.passwordStepWith(t, "bea", next)
	// and without a success they add up to the lockout
	r.passwordStepWith(t, "bea", next)
	if a := r.loginWithCode(t, "bea", next); a.status != http.StatusTooManyRequests {
		t.Errorf("after three looks: %d %s", a.status, a.text)
	}
}

// past makes the user's stay in the apartment one that is over, which the
// store makes none of.
func (r inviteRig) past(t *testing.T, apt, name string) {
	t.Helper()
	res, err := storekit.Raw(t, r.st).ExecContext(t.Context(), `UPDATE apartment_users SET starts_local = '2020-01-01T00:00', ends_local = '2020-01-02T00:00'
		WHERE user_uuid = ? AND apartment_id = (SELECT id FROM apartments WHERE key = ?)`, r.user(t, name).UUID, apt)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		t.Fatalf("the stay of %s in %s: %d rows %v", name, apt, n, err)
	}
}

// A limited session, a call through an integration, though it acts for a
// user that may invite, and a server without users invite nobody.
func TestInvitationFromASignedInSessionAlone(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	body := inviting("anna", []map[string]any{entry("a1", 1, 4)}, nil)
	refused := func(what string, status int, text, code string) {
		t.Helper()
		if status != 403 || answerCode(text) != code {
			t.Errorf("%s: %d %s, want %s", what, status, text, code)
		}
	}

	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "keeper", Capabilities: []string{"read", "setpoint", "preferences", "guests", "apartments"}}, 0); err != nil {
		t.Fatal(err)
	}
	kim, err := r.st.AddUser(t.Context(), store.User{Name: "kim", Role: "keeper"}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	requireFactor(t, r.st, "preferences")
	a := r.invite(t, r.marksRig.session(t, kim, false), body)
	refused("a limited session", a.status, a.text, "2fa_full_session")

	mia, _ := r.maker(t)
	i, key := registerHA(t, r.st, []string{"read", "guests"})
	if _, err := r.st.IntegrationUser(t.Context(), i, store.IntegrationSeen{Subject: haAnna, Name: "Mia", Level: LevelAdmin}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.LinkIntegrationUser(t.Context(), i.ID, haAnna, mia.ID, 0); err != nil {
		t.Fatal(err)
	}
	resp, text := callWith(t, r.ts, "POST", "/api/v1/invitations", key, body, as(haAnna, LevelAdmin))
	refused("an integration", resp.StatusCode, text, "2fa_reset_session")
	if r.hasUser(t, "anna") {
		t.Error("a refused caller made a user")
	}

	open := startServer(t, quiet(), withOptions(storeOptions(t, t.TempDir(), "")))
	if _, err := open.st.AddApartment(t.Context(), store.Apartment{Key: "a1", Name: "Flat"}, 0); err != nil {
		t.Fatal(err)
	}
	status, text := callAPI(t, open.ts, "POST", "/api/v1/invitations", "", body)
	refused("an open server", status, text, "2fa_reset_session")
}

// The write waits for factorMu, which a sign-in under way holds.
func TestInvitationWaitsForFactorMu(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	body := inviting("anna", []map[string]any{entry("a1", 1, 4)}, nil)
	r.s.factorMu.Lock()
	locked := true
	defer func() {
		if locked {
			r.s.factorMu.Unlock()
		}
	}()
	done := make(chan invited, 1)
	go func() { done <- r.tryInvite(t, r.owner, body) }()
	// a pace, not a wait for something: without the lock the answer is here
	// long before
	if testkit.Within(2*time.Second, func() bool { return len(done) == 1 }) {
		t.Fatal("answered while factorMu was held")
	}
	if r.hasUser(t, "anna") {
		t.Error("written while factorMu was held")
	}
	r.s.factorMu.Unlock()
	locked = false
	if a := <-done; a.status != 201 {
		t.Errorf("after the lock: %d %s", a.status, a.text)
	}
}

// The user's streams are told at once.
func TestInvitationNudgesTheStreams(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	nudged := r.s.streamNudge.wait()
	r.invite1(t, "anna", 201, nil)
	select {
	case <-nudged:
	default:
		t.Error("the streams are not nudged")
	}
}

// An invitation's stay may be the first user of an apartment: the shared-LAN
// alert is judged at once.
func TestInvitationRaisesTheProxyAlert(t *testing.T) {
	t.Parallel()
	clock := newAlertClock()
	r := startAlert(t, clock, alertOptions(t, t.TempDir(), clock, nil))
	listeningAt(t, r.proxySwitchRig, "KEQ0000100", r.addr)
	olga, err := r.st.AddUser(t.Context(), store.User{Name: "olga", Role: store.RoleOwner}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, session, err := r.st.AddSession(t.Context(), olga.ID, "browser", clock.Now().Add(SessionLifetime), false)
	if err != nil {
		t.Fatal(err)
	}
	r.read(proxyAlertStay)
	if got := r.raised(); len(got) != 0 {
		t.Fatalf("before: %d lines", len(got))
	}
	body := inviting("anna", []map[string]any{{"key": "casa", "starts_local": r.local(-1)}}, nil)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/invitations", session, body); code != 201 {
		t.Fatalf("%d %s", code, text)
	}
	if got := r.raised(); len(got) != 1 {
		t.Errorf("after the invitation: %d lines", len(got))
	}
}

// The QR code holds the app link, without one the server's page; of either
// the bare one where there is no code.
func TestInvitationQR(t *testing.T) {
	t.Parallel()
	holds := func(what string, a invited, link string) {
		t.Helper()
		want, err := qrcode.PNGURL(link)
		if err != nil {
			t.Fatal(err)
		}
		if link == "" || a.QR != want {
			t.Errorf("%s: the QR code does not hold %q: %s", what, link, a.text)
		}
	}
	r := newInviteRig(t)
	a := r.invite1(t, "anna", 201, nil)
	holds("with a code", a, a.Link)
	if err := r.st.NoteLogin(t.Context(), r.user(t, "anna").ID); err != nil {
		t.Fatal(err)
	}
	a = r.invite1(t, "anna", 200, nil)
	holds("existing", a, a.LinkBare)
	noCA := newInviteRig(t, func(o *Options) { o.TLS = nil })
	a = noCA.invite1(t, "anna", 201, nil)
	holds("without a CA", a, a.Direct)
}

// The step's invitation: the apartments of current and coming stays, named
// in the guest's language as me/stays names them, and the maker's login name
// where it has no display name.
func TestInvitationStepNames(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	a := r.invite(t, r.owner, inviting("anna", []map[string]any{entry("a1", 1, 4), entry("a2", 1, 4)}, nil))
	r.past(t, "a2", "anna")
	apt, ok, err := r.st.Apartment(t.Context(), "a1")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, _, err := r.st.SetLabel(t.Context(), store.LabelApartment, apt.ID, "de", "Wohnung eins", 0); err != nil {
		t.Fatal(err)
	}
	german := map[string]string{"Accept-Language": "de"}
	resp, step := callWith(t, r.ts, "POST", "/api/v1/login/code", "", `{"user":"anna","code":"`+a.SetupCode+`"}`, german)
	const want = `"invitation":{"by":"olga","apartments":[{"key":"a1","name":"Wohnung eins"}]}`
	if resp.StatusCode != 200 || !strings.Contains(compact(t, step), want) {
		t.Fatalf("the step: %d %s", resp.StatusCode, step)
	}
	// the right code alone is no session
	if readSecond(resp.StatusCode, step).Token != "" {
		t.Errorf("a session of the code alone: %s", step)
	}
	var sessions int
	if err := storekit.Raw(t, r.st).QueryRowContext(t.Context(), `SELECT count(*) FROM tokens WHERE user_id = ?`, r.user(t, "anna").ID).Scan(&sessions); err != nil || sessions != 0 {
		t.Errorf("%d sessions of the code alone, %v", sessions, err)
	}
	signed := r.choose(t, readSecond(resp.StatusCode, step), typed)
	resp, stays := callWith(t, r.ts, "GET", "/api/v1/me/stays", signed.Token, "", german)
	if resp.StatusCode != 200 || !strings.Contains(stays, "Wohnung eins") {
		t.Errorf("me/stays: %d %s", resp.StatusCode, stays)
	}
}

// Two invitations of a new name at once make one user and one stay.
func TestInvitationTwiceAtOnce(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	answers := make([]invited, 4)
	body := inviting("anna", []map[string]any{entry("a1", 1, 4)}, nil)
	var wg sync.WaitGroup
	for i := range answers {
		wg.Go(func() {
			answers[i] = r.tryInvite(t, r.owner, body)
		})
	}
	wg.Wait()
	made := 0
	for _, a := range answers {
		switch {
		case a.status == 201 && a.State == store.InviteMade:
			made++
		case a.status == 200 && a.State == store.InviteRenewed:
		case a.status == 409 && a.Code == "user_exists":
		default:
			t.Errorf("%d %s", a.status, a.text)
		}
	}
	if made != 1 || r.staysOf(t, "anna") != 1 {
		t.Errorf("%d made, %d stays", made, r.staysOf(t, "anna"))
	}
}

// No answer is kept for an Idempotency-Key: a retry has another code, and
// the first is dead.
func TestInvitationRetried(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	body := inviting("anna", []map[string]any{entry("a1", 1, 4)}, nil)
	send := func() invited {
		t.Helper()
		resp, text := callWith(t, r.ts, "POST", "/api/v1/invitations", r.owner, body, map[string]string{"Idempotency-Key": "k1"})
		a := invited{status: resp.StatusCode, text: text}
		json.Unmarshal([]byte(text), &a)
		return a
	}
	first, again := send(), send()
	if again.status != 200 || again.State != "renewed" || again.SetupCode == "" || again.SetupCode == first.SetupCode {
		t.Fatalf("the retry: %d %s", again.status, again.text)
	}
	if a := r.loginWithCode(t, "anna", first.SetupCode); a.status != 403 {
		t.Errorf("the first code: %d %s", a.status, a.text)
	}
	r.passwordStepWith(t, "anna", again.SetupCode)
}

// An entry equal to a stay that is over is that stay; a disabled or ended
// user stays so.
func TestInvitationOfPastDisabledAndEnded(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	made := r.invite1(t, "anna", 201, nil)
	r.past(t, "a1", "anna")
	over := []map[string]any{{"key": "a1", "starts_local": "2020-01-01T00:00", "ends_local": "2020-01-02T00:00"}}
	a := r.invite(t, r.owner, inviting("anna", over, nil))
	if a.status != 200 || len(a.Stays) != 1 || a.Stays[0].ID != made.Stays[0].ID || r.staysOf(t, "anna") != 1 {
		t.Errorf("a past stay it has: %d %s", a.status, a.text)
	}

	for name, change := range map[string]func(*store.User){
		"dis": func(u *store.User) { u.Disabled = true },
		"end": func(u *store.User) { u.ExpiresAt = time.Now().Add(-time.Hour) },
	} {
		r.invite1(t, name, 201, nil)
		if _, err := r.st.UpdateUser(t.Context(), name, func(u *store.User) error { change(u); return nil }, 0); err != nil {
			t.Fatal(err)
		}
		before := r.user(t, name)
		a := r.invite1(t, name, 200, nil)
		after := r.user(t, name)
		if a.State != "renewed" || after.Disabled != before.Disabled || !after.ExpiresAt.Equal(before.ExpiresAt) {
			t.Errorf("%s: %s", name, a.text)
		}
		if l := r.loginWithCode(t, name, a.SetupCode); l.status == 200 {
			t.Errorf("%s signs in: %s", name, l.text)
		}
	}
}

// A maker at the end of a chain of makers invites nobody.
func TestInvitationAtTheEndOfAChain(t *testing.T) {
	t.Parallel()
	r := newInviteRig(t)
	// a room of a1: a user bound by its maker keeps an apartment by its
	// rooms alone
	cube, err := r.st.AddCube(t.Context(), store.Cube{Serial: "KEQ0000200", Configured: true, Name: "second"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	rooms, err := r.st.SyncRooms(t.Context(), cube.ID, []uint8{1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddApartmentRoom(t.Context(), "a1", rooms[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	prev, _ := r.maker(t)
	for i := 1; i <= store.MaxScopeDepth; i++ {
		u, err := r.st.AddUser(t.Context(), store.User{Name: fmt.Sprintf("u%d", i), Role: "host"}, secondPassword, prev.ID)
		if err != nil {
			t.Fatal(err)
		}
		prev = u
	}
	// its own stay, which it may invite within
	if _, err := r.st.AddStay(t.Context(), "a1", prev.Name, day(-1), day(10), 0); err != nil {
		t.Fatal(err)
	}
	a := r.invite(t, r.marksRig.session(t, prev, true), inviting("anna", []map[string]any{entry("a1", 1, 4)}, nil))
	if a.status != 400 || a.Code != "scope_chain_too_deep" || r.hasUser(t, "anna") {
		t.Errorf("%d %s", a.status, a.text)
	}
}
