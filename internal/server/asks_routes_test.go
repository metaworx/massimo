// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// askCapabilities are the capabilities whose writes give or take access:
// every write route under one of them, or under /api/v1/users/ or
// /api/v1/me/profile (its twins), has a row
// in askRoutes.
var askCapabilities = []string{"users", "passwords", "guests", "roles", "roles.disable", "capabilities", "auth", "integrations", "settings", "mail", "backup.server", "backup.retry", "owner"}

// askTableHeading opens the table of askRoutes in docs/api-v1.md.
const askTableHeading = "| Route | Asks | Never |"

// The table of the routes that ask (AP KeyLife v1.3, Block 10): every
// write route of the users, roles, sign-in, integrations, settings and
// server backups has a row, every row is a registered route, and
// docs/api-v1.md's table is the same, row for row.
func TestAskTableCoversRoutes(t *testing.T) {
	t.Parallel()
	rows := map[string]askRoute{}
	for _, a := range askRoutes {
		if _, twice := rows[a.route]; twice {
			t.Errorf("askRoutes: %s twice", a.route)
		}
		rows[a.route] = a
	}
	registered := map[string]bool{}
	for _, r := range registeredRoutes(t) {
		name := r.method + " " + r.path
		registered[name] = true
		if r.method == "GET" || !slices.Contains(askCapabilities, r.capability) && !strings.HasPrefix(r.path, "/api/v1/users/") && !profileTwin(r.method+" "+r.path) {
			continue
		}
		if _, ok := rows[name]; !ok {
			t.Errorf("askRoutes: no row for %s (%s)", name, r.capability)
		}
	}
	for _, a := range askRoutes {
		if !registered[a.route] {
			t.Errorf("askRoutes: %s is no registered route", a.route)
		}
	}

	doc, err := os.ReadFile("../../docs/api-v1.md")
	if err != nil {
		t.Fatal(err)
	}
	_, table, ok := strings.Cut(string(doc), "\n"+askTableHeading+"\n")
	if !ok {
		t.Fatalf("docs/api-v1.md: no table %q", askTableHeading)
	}
	var got []askRoute
	for i, line := range strings.Split(table, "\n") {
		if i == 0 {
			continue // the separator
		}
		if !strings.HasPrefix(line, "|") {
			break
		}
		cells := strings.Split(strings.Trim(line, "|"), " | ")
		if len(cells) != 3 {
			t.Errorf("docs/api-v1.md: row %q has %d cells", line, len(cells))
			continue
		}
		got = append(got, askRoute{strings.Trim(strings.TrimSpace(cells[0]), "`"), strings.TrimSpace(cells[1]), strings.TrimSpace(cells[2])})
	}
	if !slices.Equal(got, askRoutes) {
		t.Errorf("docs/api-v1.md's table is not askRoutes:\n%v\nwant\n%v", got, askRoutes)
	}
}

// Each change that gives access asks (AP KeyLife v1.3, Block 10; D22-A):
// a session past its 5 minutes is refused 403 password_needed, and the
// same change passes with an API key used directly and a proof; each
// change that takes access away passes on that session unasked. The
// upload, the pull, a restore, a backup key added or confirmed and an
// installation accepted are seen refused, and passing the ask with a
// proof, the change then failing or not on its own (a backup, a target or
// a key that is not there). A user without a password is made by a key used
// directly unasked, and an integration makes its guest unasked.
func TestGivingRoutesAsk(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	own := "/api/v1/users/" + store.BootstrapUser
	if code, text := callAPI(t, ts, "PUT", own, "secret", `{"password":"bolted-gate-1"}`); code != 200 {
		t.Fatalf("the owner's first password: %d %s", code, text)
	}
	owner, _, err := st.User(ctx, store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	sess := passwordSignIn(t, ts, store.BootstrapUser, "bolted-gate-1")
	c.step(passwordFresh)

	if _, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(ctx, store.User{Name: "vera", Role: store.RoleViewer, Disabled: true}, "", 0); err != nil {
		t.Fatal(err)
	}
	end := func(d time.Duration) string {
		return time.Now().Add(d).UTC().Truncate(time.Second).Format(time.RFC3339)
	}
	gina, err := st.AddUser(ctx, store.User{Name: "gina", Role: store.RoleGuest}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/users/gina", "secret", `{"expires_at":"`+end(24*time.Hour)+`"}`); code != 200 {
		t.Fatalf("gina's end (user %d): %d %s", gina.ID, code, text)
	}
	if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Name: "Cloud", Issuer: "https://idp.example.com", ClientID: "massimo"}, 0); err != nil {
		t.Fatal(err)
	}
	integ, integKey := registerHA(t, st, []string{"read", "setpoint", "guests"})
	actsAs(t, r.s, integKey, haAnna, LevelControl)
	request := func(instance, code string) string {
		t.Helper()
		req, err := st.AddIntegrationRequest(ctx, store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Casa Esempio", InstanceID: instance}, code)
		if err != nil {
			t.Fatal(err)
		}
		return "/api/v1/integrations/" + req.UUID
	}
	approve := request("abcdef0123456789abcdef0123456789", "GHIJKL")
	refused := request("bbbbbbbb0123456789abcdef01234567", "MNOPQR")
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	restore, _ := json.Marshal(map[string]any{"key_file": string(k.File(time.Now())), "scopes": []string{"settings"}})

	give := func(what, method, path, body string, done int) string {
		t.Helper()
		code, answer := askedWith(t, ts, method, path, sess, body, "")
		wantAsk(t, what+", a session past 5 minutes", code, answer, 403, "password_needed")
		resp, text := callWith(t, ts, method, path, "secret", body, map[string]string{ProofHeader: proofFor(t, r.s, owner.ID)})
		switch got := answerCode(text); {
		case done == 0 && (got == "password_needed" || got == "password_proof_wrong"):
			// the ask alone: the change itself may then fail on its own
			t.Errorf("%s, a key with a proof: %d %s, the ask not passed", what, resp.StatusCode, text)
		case done != 0 && resp.StatusCode != done:
			t.Errorf("%s, a key with a proof: %d %s, want %d", what, resp.StatusCode, text, done)
		}
		return text
	}
	take := func(what, method, path, body string, done int) {
		t.Helper()
		if code, text := callAPI(t, ts, method, path, sess, body); code != done {
			t.Errorf("%s, unasked: %d %s, want %d", what, code, text, done)
		}
	}
	integration := "/api/v1/integrations/" + integ.UUID

	// users
	give("a user with a password", "POST", "/api/v1/users", `{"name":"neo","role":"viewer","password":"copper-lane-2"}`, 201)
	take("a user removed", "DELETE", "/api/v1/users/neo", "", 200)
	give("another's password", "PUT", "/api/v1/users/anna", `{"password":"copper-lane-3"}`, 200)
	give("another's first password", "PUT", "/api/v1/users/vera", `{"password":"copper-lane-5"}`, 200)
	take("another's first password removed", "PUT", "/api/v1/users/vera", `{"password":""}`, 200)
	take("another's password removed", "PUT", "/api/v1/users/anna", `{"password":""}`, 200)
	take("a narrower role", "PUT", "/api/v1/users/anna", `{"role":"viewer"}`, 200)
	give("a role beyond the user's", "PUT", "/api/v1/users/anna", `{"role":"operator"}`, 200)
	take("a display name", "PUT", "/api/v1/users/vera", `{"display_name":"Vera"}`, 200)
	give("a disabled user enabled", "PUT", "/api/v1/users/vera", `{"disabled":false}`, 200)
	take("a user disabled", "PUT", "/api/v1/users/vera", `{"disabled":true}`, 200)
	take("an earlier end", "PUT", "/api/v1/users/gina", `{"expires_at":"`+end(12*time.Hour)+`"}`, 200)
	give("a later end", "PUT", "/api/v1/users/gina", `{"expires_at":"`+end(48*time.Hour)+`"}`, 200)
	give("an end removed", "PUT", "/api/v1/users/gina", `{"expires_at":null}`, 200)
	if code, text := callAPI(t, ts, "POST", "/api/v1/users", "secret", `{"name":"keyed","role":"viewer"}`); code != 201 {
		t.Errorf("a user without a password, a key used directly: %d %s", code, text)
	}
	// an integration's own guest, disabled, enabled again through it
	seen, err := st.IntegrationUser(ctx, integ, store.IntegrationSeen{Subject: "cccccccc11112222333344445555cccc", Name: "Visitor", Level: LevelView})
	if err != nil {
		t.Fatal(err)
	}
	visitor, _, err := st.UserByID(ctx, seen.RealUserID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpdateUser(ctx, visitor.Name, func(u *store.User) error { u.Role, u.Disabled = store.RoleGuest, true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/users/"+visitor.Name, integKey, `{"disabled":false}`); code != 200 {
		t.Errorf("an integration's guest enabled through it: %d %s", code, text)
	}

	// identities and providers
	text := give("an identity", "POST", own+"/identities", `{"provider":"cloud","subject":"sub-1"}`, 201)
	var id identityView
	json.Unmarshal([]byte(text), &id)
	one := own + "/identities/" + strconv.FormatInt(id.ID, 10)
	give("an identity changed", "PUT", one, `{"subject":"sub-2"}`, 200)
	take("an identity removed", "DELETE", one, "", 200)
	give("a provider", "POST", "/api/v1/providers", `{"key":"other","name":"Other","issuer":"https://other.example.com","client_id":"massimo","enabled":false}`, 201)
	give("a provider changed", "PUT", "/api/v1/providers/other", `{"name":"Another"}`, 200)
	take("a provider switched off", "PUT", "/api/v1/providers/other", `{"enabled":false}`, 200)
	take("a provider removed", "DELETE", "/api/v1/providers/other", "", 200)

	// roles and capabilities
	give("a role", "POST", "/api/v1/roles", `{"key":"night","name":"Night","capabilities":["read","setpoint"]}`, 201)
	take("a capability taken from a role", "PUT", "/api/v1/roles/night", `{"capabilities":["read"]}`, 200)
	give("a capability added to a role", "PUT", "/api/v1/roles/night", `{"capabilities":["read","setpoint"]}`, 200)
	take("a role disabled", "PUT", "/api/v1/roles/night/disabled", `{"disabled":true}`, 200)
	give("a role enabled", "PUT", "/api/v1/roles/night/disabled", `{"disabled":false}`, 200)
	// asked both ways (D97-A); off takes a session that passed a factor
	// (TestCapabilityMarkOff), so the mark goes by the store
	// the caller has a one-time code and confirms whom it affects, so that
	// the password is what is left to ask (TestTheCallerChoosesFirst)
	boss, _, err := st.User(ctx, store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.MakeSetupCode(ctx, boss.ID, store.SetupCodeUse{}); err != nil {
		t.Fatal(err)
	}
	give("a capability marked as needing a second factor", "PUT", "/api/v1/capabilities/lock/second-factor?second_factor=confirmed", `{"required":true}`, 200)
	if err := st.SetCapabilitySecondFactor(ctx, "lock", false, 0); err != nil {
		t.Fatal(err)
	}
	take("a capability disabled", "PUT", "/api/v1/capabilities/lock", `{"disabled":true}`, 200)
	give("a capability enabled", "PUT", "/api/v1/capabilities/lock", `{"disabled":false}`, 200)

	// integrations
	give("an integration approved", "POST", approve+"/approve", `{"max_caps":["read"]}`, 200)
	take("an integration refused", "POST", refused+"/refuse", "", 200)
	give("an installation accepted", "POST", integration+"/accept-instance", "", 0)
	take("a narrower maximum", "PUT", integration, `{"max_caps":["read","guests"]}`, 200)
	give("a capability added to the maximum", "PUT", integration, `{"max_caps":["read","setpoint","guests"]}`, 200)
	take("an integration disabled", "PUT", integration, `{"state":"disabled"}`, 200)
	give("an integration made active", "PUT", integration, `{"state":"active"}`, 200)
	give("an integration's user linked", "PUT", integration+"/users/"+haAnna, `{"user":"anna"}`, 200)
	take("an integration's user unlinked", "PUT", integration+"/users/"+haAnna, `{"user":null}`, 200)

	// server backups
	give("an upload", "POST", "/api/v1/server-backups/upload", "", 0)
	give("a pull", "POST", "/api/v1/server-backups/someone/copies/elsewhere/pull", "", 0)
	give("a restore", "POST", "/api/v1/server-backups/someone/restore", string(restore), 0)
	give("a backup key", "POST", "/api/v1/server-backup-keys", `{"label":"laptop","make":"classic"}`, 0)
	give("a backup key confirmed", "POST", "/api/v1/server-backup-keys/elsewhere/confirm", `{"last_six":"AAAAAA"}`, 0)

	// settings, last: the password sign-in switched off
	take("another setting", "PUT", "/api/v1/settings", `{"auth.key_idle_days": 0}`, 200)
	take("the password sign-in switched off", "PUT", "/api/v1/settings", `{"auth.password_login": false}`, 200)
	give("the password sign-in switched on", "PUT", "/api/v1/settings", `{"auth.password_login": true}`, 200)

	// a session marked by a proof gives unasked
	code, answer := askedWith(t, ts, "POST", "/api/v1/roles", sess, `{"key":"day","name":"Day","capabilities":["read"]}`, proofFor(t, r.s, owner.ID))
	wantAsk(t, "a role, a session with a proof", code, answer, 201, "")
	code, answer = askedWith(t, ts, "PUT", "/api/v1/roles/day", sess, `{"capabilities":["read","setpoint"]}`, "")
	wantAsk(t, "a capability added, a marked session", code, answer, 200, "")
}

// A server's first way in may be a provider (AP KeyLife v1.3, Block 10;
// D36-A): on a server of keys alone a provider is added and an account
// assigned unasked; once the account is there, both are asked.
func TestFirstProvider(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, _ := askedServer(t, "secret", c)
	own := "/api/v1/users/" + store.BootstrapUser
	code, answer := askedWith(t, r.ts, "POST", "/api/v1/providers", "secret", `{"key":"cloud","name":"Cloud","issuer":"https://idp.example.com","client_id":"massimo","enabled":false}`, "")
	wantAsk(t, "the first provider", code, answer, 201, "")
	code, answer = askedWith(t, r.ts, "POST", own+"/identities", "secret", `{"provider":"cloud","subject":"sub-1"}`, "")
	wantAsk(t, "the first account", code, answer, 201, "")
	code, answer = askedWith(t, r.ts, "PUT", "/api/v1/providers/cloud", "secret", `{"name":"Nextcloud"}`, "")
	wantAsk(t, "the provider changed then", code, answer, 403, "password_needed")
	code, answer = askedWith(t, r.ts, "POST", own+"/identities", "secret", `{"provider":"cloud","subject":"sub-2"}`, "")
	wantAsk(t, "a second account", code, answer, 403, "password_needed")
}

// A role gives more (roleBeyond; AP KeyLife v1.3, Block 10) where it is
// the owner, an enabled role in place of a disabled one, a role not
// known, or one with a capability the user's role lacks; the same role,
// a narrower one and any role in place of the owner do not.
func TestRoleBeyond(t *testing.T) {
	t.Parallel()
	roles := []store.Role{
		{Key: store.RoleViewer, Capabilities: []string{"read", "preferences"}},
		{Key: store.RoleOperator, Capabilities: []string{"read", "preferences", "setpoint"}},
		{Key: "shut", Disabled: true, Capabilities: []string{"read", "preferences", "setpoint"}},
		{Key: "late", Disabled: true, Capabilities: []string{"read"}},
	}
	for _, c := range []struct {
		to, was string
		want    bool
	}{
		{store.RoleViewer, store.RoleViewer, false},
		{store.RoleViewer, store.RoleOperator, false},
		{store.RoleOperator, store.RoleViewer, true},
		{store.RoleOwner, store.RoleOperator, true},
		{store.RoleViewer, store.RoleOwner, false},
		{store.RoleViewer, "shut", true},
		{"late", "shut", false},
		{"nobody", store.RoleOperator, true},
	} {
		if got := roleBeyond(roles, c.to, c.was); got != c.want {
			t.Errorf("roleBeyond(%s for %s) = %v, want %v", c.to, c.was, got, c.want)
		}
	}
}

// The first way in may be a user added with a password (AP KeyLife v1.3,
// Block 10; D36-A): on a server of keys alone it is added unasked, by a
// key used directly; the next is asked.
func TestFirstUserWithAPassword(t *testing.T) {
	t.Parallel()
	r, _ := askedServer(t, "secret", newAskClock())
	code, answer := askedWith(t, r.ts, "POST", "/api/v1/users", "secret", `{"name":"anna","role":"viewer","password":"copper-lane-6"}`, "")
	wantAsk(t, "the first user with a password", code, answer, 201, "")
	code, answer = askedWith(t, r.ts, "POST", "/api/v1/users", "secret", `{"name":"bert","role":"viewer","password":"copper-lane-7"}`, "")
	wantAsk(t, "the second", code, answer, 403, "password_needed")
}
