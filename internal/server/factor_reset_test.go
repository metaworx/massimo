// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A reset of a user's second factor as a finding of the audit, which the user
// is told of in a notice that settles nothing (AP SecondFactor v1.8, Block 11:
// D88-C, D94-C; v1.20, Block 32: Dropdowns.D59-A, D122-A, D123-A).

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// resetsOf are the resets an answer of GET /api/v1/me, or of a sign-in,
// lists.
func resetsOf(t *testing.T, body string) []factorResetNotice {
	t.Helper()
	var out struct {
		FactorResets []factorResetNotice `json:"factor_resets"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return out.FactorResets
}

// myResets are the resets GET /api/v1/me lists to token.
func myResets(t *testing.T, ts *httptest.Server, token string) []factorResetNotice {
	t.Helper()
	status, body := callAPI(t, ts, "GET", "/api/v1/me", token, "")
	if status != 200 {
		t.Fatalf("me: %d %s", status, body)
	}
	return resetsOf(t, body)
}

// resetAlerts are the open alerts of resets that token's user has, by
// their lines' ids: whether each has settle.
func resetAlerts(t *testing.T, ts *httptest.Server, token string) map[int64]bool {
	t.Helper()
	alerts, _ := alertsOf(t, ts, token, "")
	out := map[int64]bool{}
	for _, a := range alerts {
		if a.Kind == kindFactorReset {
			out[a.ID] = a.Settle != nil && *a.Settle
		}
	}
	return out
}

// resetRig is a rig with the users that settle and make resets: mona holds
// users, without audit; aud1 and aud2 hold users and audit, so that either
// makes a reset and settles, aud2 of a role (senior) that aud1's does not
// outrank; olga, the rig's owner, holds everything.
type resetRig struct {
	marksRig
	mona, aud1, aud2, owner string
}

func newResetRig(t *testing.T) resetRig {
	t.Helper()
	r := resetRig{marksRig: newMarksRig(t)}
	caps := append(slices.Clone(roleSets[store.RoleOperator]), "users", "audit", "settings")
	r.role(t, "auditor", caps...)
	r.role(t, "senior", append(slices.Clone(caps), "restart")...)
	r.role(t, "keeper", append(slices.Clone(roleSets[store.RoleOperator]), "users")...)
	for _, n := range []string{"mona", "aud1", "aud2"} {
		role := "auditor"
		switch n {
		case "mona":
			role = "keeper"
		case "aud2":
			role = "senior"
		}
		u := r.withPassword(t, n, role)
		tok := r.session(t, u, true)
		switch n {
		case "mona":
			r.mona = tok
		case "aud1":
			r.aud1 = tok
		default:
			r.aud2 = tok
		}
	}
	r.owner = r.session(t, r.olga, true)
	return r
}

// settleOf is whether the reset line id is among token's alerts, and whether
// it carries settle.
func settleOf(t *testing.T, ts *httptest.Server, token string, id int64) (listed, settle bool) {
	t.Helper()
	got := resetAlerts(t, ts, token)
	settle, listed = got[id]
	return listed, settle
}

// lineOf is the id of the newest reset line of the user name.
func lineOf(t *testing.T, r resetRig, name string) int64 {
	t.Helper()
	var lines []event
	if code := getJSON(t, r.ts, r.owner, "/api/v1/log?kind="+kindFactorReset, &lines); code != 200 {
		t.Fatalf("the log: %d", code)
	}
	for _, l := range lines {
		if l.Summary["user"] == name {
			return l.ID
		}
	}
	t.Fatalf("no reset line of %s in %+v", name, lines)
	return 0
}

// A reset is a finding of the audit: its user is told by GET /api/v1/me,
// by whom and when, and by the line My profile keeps; only a holder of
// audit has it among the alerts, and of a user's reset only an owner
// settles it, not users, not the user of that name.
func TestResetSecondFactorIsAFinding(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	r.withSecond(t, "anna", store.RoleViewer)
	r.withPassword(t, "vera", store.RoleViewer)
	other := signedInSession(t, r.secondRig, "vera")
	signIn := r.signInPastReset(t, "anna", r.resetBy(t, r.mona, "anna"))
	told := resetsOf(t, signIn.text)
	if signIn.status != 200 || len(told) != 1 || told[0].By != "mona" || told[0].Time.IsZero() {
		t.Fatalf("the sign-in after the reset: %d %s", signIn.status, signIn.text)
	}
	id := told[0].ID
	if me := r.me(t, signIn.Token); me.LastFactorReset == nil || me.LastFactorReset.ID != id || me.LastFactorReset.By != "mona" {
		t.Errorf("last_factor_reset: %+v", me.LastFactorReset)
	}
	var lines []event
	if code := getJSON(t, r.ts, "secret", "/api/v1/log?kind="+kindFactorReset, &lines); code != 200 || len(lines) != 1 ||
		lines[0].Summary["user"] != "anna" || lines[0].Summary["by"] != "mona" || lines[0].Summary["remote"] != "127.0.0.1" {
		t.Errorf("the reset's line: %d %+v", code, lines)
	}
	for who, token := range map[string]string{"a holder of audit": r.aud1, "the owner": r.owner} {
		if listed, settle := settleOf(t, r.ts, token, id); !listed || settle != (token == r.owner) {
			t.Errorf("the alerts of %s: listed %v, settle %v", who, listed, settle)
		}
	}
	// users without audit, the user and another user: no alert, no settle
	for who, token := range map[string]string{"a holder of users without audit": r.mona, "the user": signIn.Token, "another user": other} {
		if listed, _ := settleOf(t, r.ts, token, id); listed {
			t.Errorf("%s has it among the alerts", who)
		}
		if status, code := settleAlert(t, r.ts, token, id); status != 404 || code != "alert_unknown" {
			t.Errorf("%s settles it: %d %q", who, status, code)
		}
	}
	if got := myResets(t, r.ts, other); len(got) != 0 {
		t.Errorf("another user is told: %+v", got)
	}
	if status, code := settleAlert(t, r.ts, r.aud1, id); status != 403 || code != "alert_settle_forbidden" {
		t.Errorf("a holder of audit who is no owner settles it: %d %q", status, code)
	}
	if status, code := settleAlert(t, r.ts, r.owner, id); status != 200 {
		t.Fatalf("an owner settles it: %d %q", status, code)
	}
	if listed, _ := settleOf(t, r.ts, r.owner, id); listed {
		t.Error("it stays open after the settle")
	}
	// the user's notice and line outlast the settle: they are the user's
	if got := myResets(t, r.ts, signIn.Token); len(got) != 1 || got[0].ID != id {
		t.Errorf("me after the settle: %+v", got)
	}
	// the profile's line is read from the log: a settled finding goes from it
	if me := r.me(t, signIn.Token); me.LastFactorReset != nil {
		t.Errorf("the last reset after the settle: %+v", me.LastFactorReset)
	}
}

// A reset that a user made is settled by an owner alone, their own too; Key
// only's finding follows the same rule; a reset from the command line is
// settled by any holder of audit; with the setting off, the one who made it settles it
// with audit, and no one without audit does (D122-A).
func TestWhoSettlesAReset(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	for _, n := range []string{"bert", "cara", "dan", "eli", "fay"} {
		r.withSecond(t, n, store.RoleViewer)
	}
	// by a holder of audit
	r.resetBy(t, r.aud1, "bert")
	bert := lineOf(t, r, "bert")
	if listed, settle := settleOf(t, r.ts, r.aud1, bert); !listed || settle {
		t.Errorf("the one who made it: listed %v, settle %v", listed, settle)
	}
	if status, code := settleAlert(t, r.ts, r.aud1, bert); status != 403 || code != "alert_settle_forbidden" {
		t.Errorf("the one who made it settles it: %d %q", status, code)
	}
	if _, settle := settleOf(t, r.ts, r.aud2, bert); settle {
		t.Error("another holder of audit, no owner, settles it")
	}
	if _, settle := settleOf(t, r.ts, r.owner, bert); !settle {
		t.Error("the owner does not settle it")
	}
	// by an owner, who settles their own
	r.resetBy(t, r.owner, "cara")
	cara := lineOf(t, r, "cara")
	if _, settle := settleOf(t, r.ts, r.owner, cara); !settle {
		t.Error("an owner may not settle their own reset")
	}
	if _, settle := settleOf(t, r.ts, r.aud1, cara); settle {
		t.Error("a holder of audit settles an owner's reset, whom the owner outranks")
	}
	if status, _ := settleAlert(t, r.ts, r.owner, cara); status != 200 {
		t.Errorf("an owner's own settle: %d", status)
	}
	// Key only
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/users/dan", r.aud1, `{"password":""}`); code != 200 {
		t.Fatalf("Key only: %d %s", code, text)
	}
	dan := lineOf(t, r, "dan")
	if _, settle := settleOf(t, r.ts, r.aud1, dan); settle {
		t.Error("the one who took the factor by Key only settles the finding")
	}
	if _, settle := settleOf(t, r.ts, r.aud2, dan); settle {
		t.Error("another holder of audit, no owner, settles Key only's finding")
	}
	if _, settle := settleOf(t, r.ts, r.owner, dan); !settle {
		t.Error("the owner does not settle Key only's finding")
	}
	// from the command line
	u, _, err := r.st.User(t.Context(), "eli")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.st.InsertEvent(t.Context(), CommandLineFactorReset(u)); err != nil {
		t.Fatal(err)
	}
	eli := lineOf(t, r, "eli")
	for who, token := range map[string]string{"aud1": r.aud1, "aud2": r.aud2} {
		if _, settle := settleOf(t, r.ts, token, eli); !settle {
			t.Errorf("%s does not settle the command line's reset", who)
		}
	}
	if listed, _ := settleOf(t, r.ts, r.mona, eli); listed {
		t.Error("a holder of users without audit has the command line's reset")
	}

	// the setting: only an owner changes it, either way, audited
	body := `{"` + store.ResetSettleByOtherKey + `":false}`
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", r.aud1, body); code != 403 || answerCode(text) != "setting_owner_only" {
		t.Errorf("a holder of settings changes it: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", r.aud1, `{"`+store.ResetSettleByOtherKey+`":null}`); code != 403 {
		t.Errorf("a holder of settings clears it: %d %s", code, text)
	}
	if !r.st.ResetSettleByOther(t.Context()) {
		t.Fatal("a refused request changed it")
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", r.owner, body); code != 200 {
		t.Fatalf("an owner switches it off: %d %s", code, text)
	}
	if r.st.ResetSettleByOther(t.Context()) {
		t.Error("it is still on")
	}
	if _, text := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", r.owner, ""); !strings.Contains(text, store.ResetSettleByOtherKey) {
		t.Errorf("the change is no row of the audit: %s", text)
	}
	if _, settle := settleOf(t, r.ts, r.aud1, bert); !settle {
		t.Error("with the setting off the one who made it does not settle it")
	}
	r.resetBy(t, r.aud1, "fay")
	fay := lineOf(t, r, "fay")
	if listed, _ := settleOf(t, r.ts, r.mona, fay); listed {
		t.Error("with the setting off a holder of users without audit has it")
	}
	if status, code := settleAlert(t, r.ts, r.mona, fay); status != 404 || code != "alert_unknown" {
		t.Errorf("with the setting off users settles it: %d %q", status, code)
	}
	if status, _ := settleAlert(t, r.ts, r.aud1, fay); status != 200 {
		t.Errorf("with the setting off the one who made it settles it: %d", status)
	}
	if code, _ := callAPI(t, r.ts, "PUT", "/api/v1/settings", r.owner, `{"`+store.ResetSettleByOtherKey+`":true}`); code != 200 {
		t.Errorf("an owner switches it on: %d", code)
	}
}

// Setting a new factor up settles nothing (D59-A) and ends the user's
// notice and line: the reset stays open for the audit.
func TestNewSecondFactorSettlesNothing(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	r.withSecond(t, "anna", store.RoleViewer)
	r.withSecond(t, "bert", store.RoleViewer)
	annas := r.resetBy(t, r.mona, "anna")
	r.resetBy(t, r.mona, "bert")
	anna, bert := lineOf(t, r, "anna"), lineOf(t, r, "bert")
	sess := r.signInPastReset(t, "anna", annas).Token
	if me := r.me(t, sess); me.LastFactorReset == nil {
		t.Fatal("no last reset before the new factor")
	}
	start := factorCall(t, r.secondRig, "POST", factorPath("anna"), sess, "", "")
	factorCall(t, r.secondRig, "PUT", factorPath("anna"), sess, `{"code":"`+r.codeFrom(t, start.Secret, 0)+`"}`, "").want(t, "a new factor", 200, "")
	if got := myResets(t, r.ts, sess); len(got) != 0 {
		t.Errorf("anna with a new factor: %+v", got)
	}
	// the line stays until an auditor settles the finding (D129-A): where the
	// one who reset it set a factor up, the real user still sees it
	if me := r.me(t, sess); me.LastFactorReset == nil || me.LastFactorReset.ID != anna || me.LastFactorReset.By != "mona" {
		t.Errorf("the last reset after a new factor: %+v", me.LastFactorReset)
	}
	for _, id := range []int64{anna, bert} {
		if listed, settle := settleOf(t, r.ts, r.owner, id); !listed || !settle {
			t.Errorf("the finding %d after the enrolment: listed %v, settle %v", id, listed, settle)
		}
	}
	// a sign-in that requires a factor and sets one up settles nothing either
	requireFactor(t, r.st, "setpoint")
	r.withSecond(t, "carl", store.RoleOperator)
	setup := setupWith(t, r.ts, "carl", r.resetBy(t, r.mona, "carl"))
	done := answerSecond(t, r.ts, setup.Pending, "code", r.codeFrom(t, setup.Secret, 0))
	if done.status != 200 || len(resetsOf(t, done.text)) != 0 {
		t.Fatalf("the sign-in that set it up: %d %s", done.status, done.text)
	}
	if listed, settle := settleOf(t, r.ts, r.owner, lineOf(t, r, "carl")); !listed || !settle {
		t.Errorf("carl's finding after the sign-in: listed %v, settle %v", listed, settle)
	}
}

// The last reset's line goes once an owner settles the finding.
func TestLastFactorResetGoesWithTheSettle(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	r.withSecond(t, "anna", store.RoleViewer)
	sess := r.signInPastReset(t, "anna", r.resetBy(t, r.mona, "anna")).Token
	start := factorCall(t, r.secondRig, "POST", factorPath("anna"), sess, "", "")
	factorCall(t, r.secondRig, "PUT", factorPath("anna"), sess, `{"code":"`+r.codeFrom(t, start.Secret, 0)+`"}`, "").want(t, "a new factor", 200, "")
	if status, _ := settleAlert(t, r.ts, r.owner, lineOf(t, r, "anna")); status != 200 {
		t.Fatalf("the settle: %d", status)
	}
	if me := r.me(t, sess); me.LastFactorReset != nil {
		t.Errorf("the last reset after the settle: %+v", me.LastFactorReset)
	}
}

// The setting only an owner writes is not written by a limited session of an
// owner, and is by the caller of an open server, as allowed(capOwner) does.
func TestOwnerOnlyAsAllowedDoes(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	body := `{"` + store.ResetSettleByOtherKey + `":false}`
	requireFactor(t, r.st, "restart")
	limited := r.session(t, r.olga, false)
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", limited, body); code != 403 || answerCode(text) != "setting_owner_only" {
		t.Errorf("a limited owner writes it: %d %s", code, text)
	}
	if !r.st.ResetSettleByOther(t.Context()) {
		t.Error("a limited session changed it")
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", r.owner, body); code != 200 {
		t.Errorf("a full owner session: %d %s", code, text)
	}
	open := startServer(t, withOptions(storeOptions(t, t.TempDir(), ""))).s
	if rec := sendFrom(open, "PUT", "/api/v1/settings", "192.168.1.20:5000", "", body); rec.Code != 200 {
		t.Errorf("an open server: %d %s", rec.Code, rec.Body.String())
	}
}

// A reset goes with the account: a new user under a removed user's name is
// told of none.
func TestResetSecondFactorNotInherited(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	r.withSecond(t, "anna", store.RoleViewer)
	old := myResets(t, r.ts, r.signInPastReset(t, "anna", r.resetBy(t, r.mona, "anna")).Token)
	if len(old) != 1 {
		t.Fatalf("the user is told: %+v", old)
	}
	if err := r.st.DeleteUser(t.Context(), "anna", 0); err != nil {
		t.Fatal(err)
	}
	r.withPassword(t, "anna", store.RoleViewer)
	signIn := signInAs(t, r.ts, "anna", "")
	if signIn.status != 200 || len(resetsOf(t, signIn.text)) != 0 {
		t.Fatalf("the sign-in of the new user: %d %s", signIn.status, signIn.text)
	}
	if got := myResets(t, r.ts, signIn.Token); len(got) != 0 {
		t.Errorf("the new user is told: %+v", got)
	}
	if me := r.me(t, signIn.Token); me.LastFactorReset != nil {
		t.Errorf("the new user has a last reset: %+v", me.LastFactorReset)
	}
}

// A reset stays its user's when the user gets another login name: they are
// told of it and do not settle it, be they an owner; and who gets the name
// afterwards is told of none, and settles it as any owner does.
func TestResetSecondFactorAfterRename(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	otto, _ := r.withSecond(t, "otto", store.RoleOwner)
	bert := r.withPassword(t, "bert", store.RoleOwner)
	r.resetBy(t, r.owner, "otto")
	line := lineOf(t, r, "otto")
	for _, names := range [][2]string{{"otto", "ottokar"}, {"bert", "otto"}} {
		if _, err := r.st.RenameUser(t.Context(), names[0], names[1], "", 0); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		who    string
		token  string
		told   int
		settle bool
	}{
		{"the renamed user", r.session(t, otto, true), 1, false},
		{"who has the name now", r.session(t, bert, true), 0, true},
	} {
		if got := myResets(t, r.ts, c.token); len(got) != c.told {
			t.Errorf("%s is told of %+v, want %d", c.who, got, c.told)
		}
		if last := r.me(t, c.token).LastFactorReset; (last != nil) != (c.told > 0) {
			t.Errorf("%s has the last reset %+v", c.who, last)
		}
		if listed, settle := settleOf(t, r.ts, c.token, line); !listed || settle != c.settle {
			t.Errorf("%s has the finding: %v, to settle: %v, want %v", c.who, listed, settle, c.settle)
		}
	}
}

// factorResetSettles: audit is the first of its conditions, whatever else a
// principal is, then the user the line names, and only then the setting, who
// made the reset and the owner.
func TestFactorResetSettlesRule(t *testing.T) {
	t.Parallel()
	user := func(id int64, name, role string, caps ...string) *principal {
		m := map[string]bool{}
		for _, c := range caps {
			m[c] = true
		}
		return &principal{mode: modeUsers, user: store.User{ID: id, Name: name, Role: role}, caps: m}
	}
	line := &event{Kind: kindFactorReset, userID: 7, Summary: map[string]any{"user": "vic"}}
	cli := &event{Kind: kindFactorReset, Summary: map[string]any{"user": "vic"}}
	viaKey := user(1, "a", store.RoleIntegration, "audit")
	viaKey.integration = &store.Integration{}
	viaUser := user(1, "a", store.RoleIntegration, "audit")
	viaUser.user.IntegrationID = 3
	for _, c := range []struct {
		what    string
		p       *principal
		line    *event
		byOther bool
		want    bool
	}{
		{"an integration's key, a holder of audit", viaKey, line, true, false},
		{"an integration's key, the setting off", viaKey, line, false, false},
		{"an integration's key, the command line's", viaKey, cli, true, false},
		{"a key of an integration's user", viaUser, line, false, false},
		{"users and guests without audit", user(1, "a", "keeper", "users", "guests"), line, true, false},
		{"users without audit, the setting off", user(1, "a", "keeper", "users"), line, false, false},
		{"the one who made it, without audit, the setting off", user(7, "m", "keeper", "users"), line, false, false},
		{"a holder of audit who is no owner, a user's reset", user(1, "a", "keeper", "audit"), line, true, false},
		{"a holder of audit who is no owner, the setting off", user(1, "a", "keeper", "audit"), line, false, true},
		{"the user the line names", user(1, "Vic", "keeper", "audit"), line, true, false},
		{"the user the line names, the setting off", user(1, "vic", "keeper", "audit"), line, false, false},
		{"the user the line names, an owner", user(1, "vic", store.RoleOwner, "audit"), line, true, false},
		{"the one who made it", user(7, "m", "keeper", "audit"), line, true, false},
		{"the one who made it, the setting off", user(7, "m", "keeper", "audit"), line, false, true},
		{"an owner who made it", user(7, "m", store.RoleOwner, "audit"), line, true, true},
		{"an owner, of another's reset", user(1, "o", store.RoleOwner, "audit"), line, true, true},
		{"an owner without audit (a limited session)", user(7, "m", store.RoleOwner), line, true, false},
		{"the command line's, a holder of audit", user(1, "a", "keeper", "audit"), cli, true, true},
		{"the command line's, the user it names", user(1, "vic", "keeper", "audit"), cli, true, false},
		{"the command line's, without audit", user(1, "a", "keeper", "users"), cli, true, false},
	} {
		if got := factorResetSettles(c.p, c.line, c.byOther); got != c.want {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
	}
}

// The key of an integration settles no reset, so that whoever made one does
// not settle it through an integration they approved themselves, the setting
// on or off; the finding stays for a person (ANALYSIS ReviewThree, M3).
func TestAnIntegrationSettlesNoReset(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	r.role(t, "integrator", append(slices.Clone(roleSets[store.RoleOperator]), "users", "audit", "integrations")...)
	ina := r.session(t, r.withPassword(t, "ina", "integrator"), true)
	r.withSecond(t, "vic", store.RoleViewer)
	r.resetBy(t, ina, "vic")
	id := lineOf(t, r, "vic")

	code, text := callAPI(t, r.ts, "POST", "/api/v1/integrations/requests", "",
		`{"kind":"homeassistant","name":"Casa Esempio","instance_id":"0123456789abcdef0123456789abcdef"}`)
	var req struct{ ID, Code string }
	testkit.DecodeInto(t, text, &req)
	if code != 201 {
		t.Fatalf("request: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/integrations/"+req.ID+"/approve", ina, `{"max_caps":["read","audit"]}`); code != 200 {
		t.Fatalf("the maker approves it: %d %s", code, text)
	}
	code, text = callAPI(t, r.ts, "GET", "/api/v1/integrations/requests/"+req.ID+"?code="+req.Code, "", "")
	var got struct{ Key string }
	testkit.DecodeInto(t, text, &got)
	if code != 200 || got.Key == "" {
		t.Fatalf("collect: %d %s", code, text)
	}

	for _, byOther := range []bool{true, false} {
		if err := r.st.SetSetting(t.Context(), store.ResetSettleByOtherKey, byOther); err != nil {
			t.Fatal(err)
		}
		if listed, settle := settleOf(t, r.ts, got.Key, id); !listed || settle {
			t.Errorf("the integration's key, setting on %v: listed %v, settle %v", byOther, listed, settle)
		}
		if status, code := settleAlert(t, r.ts, got.Key, id); status != 403 || code != "alert_settle_forbidden" {
			t.Errorf("settled with the integration's key, setting on %v: %d %q", byOther, status, code)
		}
	}
	if _, settle := settleOf(t, r.ts, r.owner, id); !settle {
		t.Error("the finding is not left for the owner")
	}
}

// Nobody but an owner settles a reset that a user made, so that whoever made
// one does not settle it as someone else: not as the user it names, not as a
// user whose password they set; with the setting off such a user does, the
// user it names never (ANALYSIS ReviewThree, M3).
func TestWhoMadeAResetSettlesNothingAsAnother(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	vic, _ := r.withSecond(t, "vic", "auditor")
	wal := r.withPassword(t, "wal", "auditor")
	r.resetBy(t, r.aud1, "vic")
	id := lineOf(t, r, "vic")
	asVic := r.session(t, vic, true) // password and code known to the maker
	asWal := r.session(t, wal, true) // password set by the maker
	for _, byOther := range []bool{true, false} {
		if err := r.st.SetSetting(t.Context(), store.ResetSettleByOtherKey, byOther); err != nil {
			t.Fatal(err)
		}
		for who, token := range map[string]string{"the user it names": asVic, "a user whose password the maker set": asWal} {
			listed, settle := settleOf(t, r.ts, token, id)
			want := !byOther && who != "the user it names"
			if !listed || settle != want {
				t.Errorf("%s, setting on %v: listed %v, settle %v", who, byOther, listed, settle)
			}
			if !want {
				if status, code := settleAlert(t, r.ts, token, id); status != 403 || code != "alert_settle_forbidden" {
					t.Errorf("settled as %s, setting on %v: %d %q", who, byOther, status, code)
				}
			}
		}
	}
	if _, settle := settleOf(t, r.ts, r.owner, id); !settle {
		t.Error("the owner does not settle it")
	}
}

// A holder of users and audit who is no owner does not close their own reset
// through another user: neither by resetting as a user they made and settling
// as themselves, nor by lowering their own role first and settling as a user
// they made; the owner keeps the alert (ANALYSIS ReviewThree, M3).
func TestNoResetIsSettledThroughAnotherUser(t *testing.T) {
	t.Parallel()
	r := newResetRig(t)
	made := func(name, role string) string {
		t.Helper()
		if code, text := callAPI(t, r.ts, "POST", "/api/v1/users", r.aud1, `{"name":"`+name+`","role":"`+role+`","password":"`+secondPassword+`"}`); code != 201 {
			t.Fatalf("the user %s: %d %s", name, code, text)
		}
		return signedInSession(t, r.secondRig, name)
	}
	refused := func(what, token, name string) {
		t.Helper()
		id := lineOf(t, r, name)
		if status, code := settleAlert(t, r.ts, token, id); status != 403 || code != "alert_settle_forbidden" {
			t.Errorf("%s: %d %q", what, status, code)
		}
		if listed, settle := settleOf(t, r.ts, r.owner, id); !listed || !settle {
			t.Errorf("%s: the owner's alert: listed %v, settle %v", what, listed, settle)
		}
	}
	lower := made("low", "keeper") // users, without audit
	same := made("sec", "auditor")
	r.withSecond(t, "vic", store.RoleViewer)
	r.withSecond(t, "wim", store.RoleViewer)

	r.resetBy(t, lower, "vic")
	refused("the maker settles the reset made as a lower user", r.aud1, "vic")

	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/users/aud1", r.aud1, `{"role":"keeper"}`); code != 200 {
		t.Fatalf("the maker lowers their own role: %d %s", code, text)
	}
	r.resetBy(t, r.aud1, "wim")
	refused("a second user settles the reset of a lowered maker", same, "wim")
}
