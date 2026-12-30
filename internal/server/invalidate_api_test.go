// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// An owner's buttons of the invalidation for all (GET
// /api/v1/auth/invalidation, POST /api/v1/auth/end-sessions and
// /remove-passwords; AP IncidentTools v1.3, Block 7; /confirm-addresses,
// Block 9, whose effect confirm_addresses_test.go holds).

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

const (
	invalidationPath    = "/api/v1/auth/invalidation"
	endSessionsPath     = "/api/v1/auth/end-sessions"
	removePasswordsPath = "/api/v1/auth/remove-passwords"
	confirmPath         = "/api/v1/auth/confirm-addresses"
	newPassword         = "placeholder-pass-2"
)

// recordBody is the body of remove-passwords with a record of a password
// for anna.
func recordBody(t *testing.T, r switchRig, password string) string {
	t.Helper()
	return fmt.Sprintf(`{"record":%q,"ksf":%q}`, opaqueRecord(t, r.ts, "secret", "anna", password), store.OpaqueKSF)
}

// canSignIn says whether a password signs a user in: a typed one by
// /api/v1/login, a record by OPAQUE.
func canSignIn(t *testing.T, r switchRig, name, password string) bool {
	t.Helper()
	if status, _ := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"`+name+`","password":"`+password+`"}`); status == 200 {
		return true
	}
	_, code, _ := opaqueSignIn(t, r.ts, name, password, "")
	return code == 200
}

// doneRows are the audit's rows of an action with the result ok, as JSON.
func doneRows(t *testing.T, r switchRig, action string) []string {
	t.Helper()
	var rows []map[string]any
	if code := getJSON(t, r.ts, "secret", "/api/v1/audit?limit=1000", &rows); code != 200 {
		t.Fatalf("audit: %d", code)
	}
	var done []string
	for _, row := range rows {
		if row["action"] == action && row["result"] == store.ResultOK {
			b, _ := json.Marshal(row)
			done = append(done, string(b))
		}
	}
	return done
}

// manyFailures lets a test try passwords that are wrong.
func manyFailures(o *Options) { o.AuthFailures = 100 }

// The sessions' step ends every session but the pressing one, its user's
// others among them, closes their streams and leaves the passwords; it
// wants the password, and one entry runs one step.
func TestEndSessionsButton(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t, manyFailures)
	keyWithPassword(t, r.st, "mona", store.RoleManager, switchPassword)
	mine := passwordSignIn(t, r.ts, "anna", switchPassword)
	mona := passwordSignIn(t, r.ts, "mona", switchPassword)

	var plan invalidationView
	if code := getJSON(t, r.ts, mine, invalidationPath+"?step=sessions", &plan); code != 200 || plan.Sessions != 2 || plan.Passwords != 0 {
		t.Fatalf("plan: %d %+v", code, plan)
	}
	if status, body := callAPI(t, r.ts, "GET", invalidationPath+"?step=keys", mine, ""); status != 400 {
		t.Errorf("the keys' step: %d %s", status, body)
	}

	r.clock.step(passwordFresh)
	status, body := callAPI(t, r.ts, "POST", endSessionsPath, mine, `{}`)
	wantAsk(t, "without the password", status, answerCode(body), 403, "password_needed")
	stream := openStream(t, r.ts, mona)
	logged := r.log.Mark()
	resp, body := callWith(t, r.ts, "POST", endSessionsPath, mine, `{}`, map[string]string{ProofHeader: proofFor(t, r.s, r.anna.ID)})
	var done invalidatedView
	json.Unmarshal([]byte(body), &done)
	if resp.StatusCode != 200 || done.Sessions != 2 || len(done.Owners) != 0 || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("end: %d %s", resp.StatusCode, body)
	}
	testkit.Eventually(t, "the end of the ended session's stream", stream.Ended)
	for what, s := range map[string]string{"mona's": mona, "anna's other": r.sess} {
		if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", s, ""); status != 401 {
			t.Errorf("%s session: %d, want 401", what, status)
		}
	}
	if status, body := callAPI(t, r.ts, "GET", "/api/v1/me", mine, ""); status != 200 {
		t.Fatalf("the pressing session: %d %s", status, body)
	}
	if !canSignIn(t, r, "mona", switchPassword) {
		t.Error("a password went with the sessions")
	}
	status, body = callAPI(t, r.ts, "POST", endSessionsPath, mine, `{}`)
	wantAsk(t, "a second press", status, answerCode(body), 403, "password_needed")

	if rows := doneRows(t, r, "auth.end_sessions"); len(rows) != 1 || !strings.Contains(rows[0], `"sessions":2`) {
		t.Errorf("the rows of the step done: %v", rows)
	}
	_, lines := callAPI(t, r.ts, "GET", "/api/v1/log?kind=invalidated", mine, "")
	for _, want := range []string{`"by":"anna"`, `"remote":`, `"step":"sessions"`} {
		if !strings.Contains(strings.ReplaceAll(lines, " ", ""), want) {
			t.Errorf("the log's line lacks %s: %s", want, lines)
		}
	}
	if strings.Contains(lines, `"cli"`) {
		t.Errorf("the line says the command line: %s", lines)
	}
	if !strings.Contains(fmt.Sprint(r.log.Since(logged, func(testkit.Record) bool { return true })), "invalidated") {
		t.Error("no line in the server's log")
	}
}

// The passwords' step writes the caller's new password with it and answers
// the other owners' codes, which no row or line holds; a password that is
// refused changes nothing and leaves the mark.
func TestRemovePasswordsButton(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t, manyFailures)
	keyWithPassword(t, r.st, "mona", store.RoleManager, switchPassword)
	keyWithPassword(t, r.st, "olga", store.RoleOwner, switchPassword)
	mona := passwordSignIn(t, r.ts, "mona", switchPassword)

	// the other owners are olga and the settings file's user, without a
	// password
	var plan invalidationView
	if code := getJSON(t, r.ts, r.sess, invalidationPath+"?step=passwords", &plan); code != 200 || plan.Passwords != 2 || plan.Sessions != 1 || plan.Ways.Users != 3 || plan.Ways.Box != 2 {
		t.Fatalf("plan: %d %+v", code, plan)
	}
	for what, body := range map[string]string{
		"a weak password": `{"password":"short"}`,
		"none":            `{}`,
		"two":             `{"record":"AAAA","ksf":"x","password":"placeholder-pass-2"}`,
		"a broken record": `{"record":"AAAA","ksf":"m=1,t=1,p=1"}`,
	} {
		if status, got := callAPI(t, r.ts, "POST", removePasswordsPath, r.sess, body); status != 400 {
			t.Errorf("%s: %d %s, want 400", what, status, got)
		}
		if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", mona, ""); status != 200 {
			t.Fatalf("%s: mona's session ended", what)
		}
	}
	if !canSignIn(t, r, "olga", switchPassword) {
		t.Fatal("a refused password removed passwords")
	}

	// the mark of the sign-in is still unspent
	logged := r.log.Mark()
	record := recordBody(t, r, newPassword)
	resp, body := callWith(t, r.ts, "POST", removePasswordsPath, r.sess, record, map[string]string{"Idempotency-Key": "remove-1"})
	var done invalidatedView
	json.Unmarshal([]byte(body), &done)
	if resp.StatusCode != 200 || done.Passwords != 2 || resp.Header.Get("Cache-Control") != "no-store" || len(done.Owners) != 2 {
		t.Fatalf("remove: %d %s", resp.StatusCode, body)
	}
	var code string
	for _, o := range done.Owners {
		if o.Name == "anna" || o.Code == "" || o.ExpiresAt.IsZero() {
			t.Errorf("an owner's code: %q", o.Name)
		}
		if o.Name == "olga" {
			code = o.Code
		}
	}
	olga, _, _ := r.st.User(t.Context(), "olga")
	if _, right, _, err := r.st.JudgeSetupCode(t.Context(), olga.ID, code, false); err != nil || !right {
		t.Errorf("olga's code does not stand: %v %v", right, err)
	}
	if !canSignIn(t, r, "anna", newPassword) || canSignIn(t, r, "anna", switchPassword) || canSignIn(t, r, "olga", switchPassword) || canSignIn(t, r, "mona", switchPassword) {
		t.Error("who signs in with what")
	}
	if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", mona, ""); status != 401 {
		t.Error("mona's session lives")
	}
	status, got := callAPI(t, r.ts, "POST", removePasswordsPath, r.sess, record)
	wantAsk(t, "a second press", status, answerCode(got), 403, "password_needed")
	if from, err := r.st.PasswordMailFrom(t.Context(), r.anna.ID); err != nil || !from.IsZero() {
		t.Errorf("a wait after one's own change: %v %v", from, err)
	}

	// no row, line or alert holds the code, the password or the record
	var parts struct{ Record string }
	json.Unmarshal([]byte(record), &parts)
	for _, path := range []string{"/api/v1/audit?limit=1000", "/api/v1/log?limit=1000", "/api/v1/log/alerts"} {
		status, text := callAPI(t, r.ts, "GET", path, "secret", "")
		for what, secret := range map[string]string{"the code": code, "the password": newPassword, "the record": parts.Record} {
			if status != 200 || strings.Contains(text, secret) {
				t.Errorf("%s: %d, or it holds %s", path, status, what)
			}
		}
	}
	if n := r.log.Count(logged, func(rec testkit.Record) bool {
		text := fmt.Sprintf("%+v", rec)
		return strings.Contains(text, code) || strings.Contains(text, newPassword) || strings.Contains(text, parts.Record)
	}); n != 0 {
		t.Errorf("%d lines of the server's log hold a secret", n)
	}
	if rows := doneRows(t, r, "auth.remove_passwords"); len(rows) != 1 || !strings.Contains(rows[0], `"passwords":2`) || strings.Contains(rows[0], "olga") {
		t.Errorf("the rows of the step done: %v", rows)
	}
}

// Who is not an owner's own session with the password presses neither
// button, and nothing changes.
func TestInvalidationButtonsRefuse(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t)
	st := r.st
	annaKey := userKeyOf(t, st, "anna")
	_, mona := keyWithPassword(t, st, "mona", store.RoleManager, switchPassword)
	_, integKey := registerHA(t, st, []string{"read", "setpoint"})
	monaSession := passwordSignIn(t, r.ts, "mona", switchPassword)
	for _, path := range []string{endSessionsPath, removePasswordsPath, confirmPath} {
		for _, c := range []struct {
			what, bearer, proof, code string
			status                    int
		}{
			{"no token", "", "", "token_wrong", 401},
			{"a manager", monaSession, proofFor(t, r.s, mona.ID), "capability_owner_only", 403},
			{"an owner's API key", annaKey, proofFor(t, r.s, r.anna.ID), "invalidation_session_only", 403},
			{"the settings file's key", "secret", "", "invalidation_session_only", 403},
			{"an integration", integKey, "", "capability_owner_only", 403},
			{"a session without a password", signedIn(t, st, "anna"), "", "password_needed", 403},
			{"another user's proof", signedIn(t, st, "anna"), proofFor(t, r.s, mona.ID), "password_proof_wrong", 403},
		} {
			body := `{}`
			if path == removePasswordsPath {
				body = `{"password":"placeholder-pass-2"}`
			}
			code, got := askedWith(t, r.ts, "POST", path, c.bearer, body, c.proof)
			if code != c.status || got != c.code {
				t.Errorf("%s %s: %d %q, want %d %q", path, c.what, code, got, c.status, c.code)
			}
		}
		resp, body := callWith(t, r.ts, "POST", path, r.sess, `{}`, map[string]string{"Sec-Fetch-Site": "cross-site"})
		wantAsk(t, "another site's page", resp.StatusCode, answerCode(body), 403, "cross_origin_refused")
	}
	if !canSignIn(t, r, "mona", switchPassword) {
		t.Error("a refused press removed passwords")
	}
	if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", monaSession, ""); status != 200 {
		t.Error("a refused press ended sessions")
	}
	status, body := callAPI(t, r.ts, "GET", invalidationPath+"?step=sessions", monaSession, "")
	wantAsk(t, "a manager's plan", status, answerCode(body), 403, "capability_owner_only")

	open := startServer(t, withOptions(storeOptions(t, t.TempDir(), "")))
	for _, path := range []string{endSessionsPath, removePasswordsPath, confirmPath} {
		status, body := callAPI(t, open.ts, "POST", path, "", `{}`)
		wantAsk(t, "the open server", status, answerCode(body), 403, "capability_owner_only")
	}
}

// A limited session, which has given no second factor, presses nothing.
func TestInvalidationButtonsLimitedSession(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	u, _ := r.withSecond(t, "anna", store.RoleOwner)
	sess := r.session(t, u, false)
	for _, path := range []string{endSessionsPath, removePasswordsPath, confirmPath} {
		if status, body := callAPI(t, r.ts, "POST", path, sess, `{}`); status != 403 {
			t.Errorf("%s: %d %s, want 403", path, status, body)
		}
	}
	if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", sess, ""); status != 200 {
		t.Error("the session ended")
	}
}

// Of two presses at once with one entry of the password one runs.
func TestInvalidationButtonsOnce(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t)
	var mu sync.Mutex
	var codes []int
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			resp, _, err := testkit.TryRequest(r.ts.URL, "POST", endSessionsPath, r.sess, `{}`)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				codes = append(codes, resp.StatusCode)
			}
		})
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == 200 {
			ok++
		}
	}
	if ok != 1 || len(codes) != 3 {
		t.Errorf("answers %v, want one 200", codes)
	}
}

// A maintenance session of an owner presses both (P16): it stays, the
// session it was before the mode ends, and the new password is written.
func TestInvalidationButtonsMaintenanceSession(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t)
	status, body := callAPI(t, r.ts, "POST", switchPath, r.sess, `{}`)
	if status != 200 {
		t.Fatalf("switch: %d %s", status, body)
	}
	status, session, body := enterMaintenance(t, r.ts, switchKey(body))
	if status != 200 {
		t.Fatalf("enter: %d %s", status, body)
	}
	for _, path := range []string{endSessionsPath, removePasswordsPath, confirmPath} {
		req := `{}`
		if path == removePasswordsPath {
			req = `{"password":"placeholder-pass-2"}`
		}
		status, got := callAPI(t, r.ts, "POST", path, session, req)
		wantAsk(t, path+" without the password", status, answerCode(got), 403, "password_needed")
		resp, body := callWith(t, r.ts, "POST", path, session, req, map[string]string{ProofHeader: proofFor(t, r.s, r.anna.ID)})
		if resp.StatusCode != 200 {
			t.Fatalf("%s: %d %s", path, resp.StatusCode, body)
		}
		if status, body := callAPI(t, r.ts, "GET", "/api/v1/me", session, ""); status != 200 {
			t.Fatalf("%s: the maintenance session: %d %s", path, status, body)
		}
	}
	if from, err := r.st.PasswordMailFrom(t.Context(), r.anna.ID); err != nil || !from.IsZero() {
		t.Errorf("a wait after one's own change: %v %v", from, err)
	}
	if _, ok, err := r.st.TokenByHash(t.Context(), store.HashToken(r.sess)); err != nil || ok {
		t.Errorf("the session from before the mode: %v %v", ok, err)
	}
}

// The step's lines in the log are read with audit alone: a viewer's key,
// which the step leaves, reads neither.
func TestInvalidationButtonsLinesAreTheAudits(t *testing.T) {
	t.Parallel()
	for path, action := range map[string]string{endSessionsPath: "auth.end_sessions", removePasswordsPath: "auth.remove_passwords", confirmPath: "auth.confirm_addresses"} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()
			r := newSwitchRig(t)
			viewer, _ := keyWithPassword(t, r.st, "vera", store.RoleViewer, switchPassword)
			body := `{}`
			if path == removePasswordsPath {
				body = `{"password":"` + newPassword + `"}`
			}
			if status, got := callAPI(t, r.ts, "POST", path, r.sess, body); status != 200 {
				t.Fatalf("press: %d %s", status, got)
			}
			for bearer, reads := range map[string]bool{viewer: false, userKeyOf(t, r.st, "anna"): true} {
				status, lines := callAPI(t, r.ts, "GET", "/api/v1/log?limit=1000", bearer, "")
				if status != 200 || strings.Contains(lines, action) != reads || strings.Contains(lines, "invalidated") != reads {
					t.Errorf("holds audit %v: %d %s", reads, status, lines)
				}
			}
		})
	}
}

// The presser's new password, proven by the old one, waits for nothing and
// leaves a wait that runs as it is (AP Mail v1.0, Block 11).
func TestRemovePasswordsButtonKeepsAWait(t *testing.T) {
	t.Parallel()
	r := newSwitchRig(t)
	keyWithPassword(t, r.st, "olga", store.RoleOwner, switchPassword)
	olga := passwordSignIn(t, r.ts, "olga", switchPassword)
	// another writes anna's password: anna's waits
	if status, body := callAPI(t, r.ts, "PUT", "/api/v1/users/anna", olga, `{"password":"placeholder-pass-3"}`); status != 200 {
		t.Fatalf("set: %d %s", status, body)
	}
	before, err := r.st.PasswordMailFrom(t.Context(), r.anna.ID)
	if err != nil || before.IsZero() {
		t.Fatalf("no wait running: %v %v", before, err)
	}
	mine := passwordSignIn(t, r.ts, "anna", "placeholder-pass-3")
	if status, body := callAPI(t, r.ts, "POST", removePasswordsPath, mine, `{"password":"placeholder-pass-4"}`); status != 200 {
		t.Fatalf("remove: %d %s", status, body)
	}
	if after, err := r.st.PasswordMailFrom(t.Context(), r.anna.ID); err != nil || !after.Equal(before) {
		t.Errorf("the wait: %v %v, want %v", after, err, before)
	}
}

// An owner without a password, asked by the mark a sign-in at a provider
// leaves, ends with a first password, which waits as every first one.
func TestRemovePasswordsButtonFirstPasswordWaits(t *testing.T) {
	t.Parallel()
	r := startFirstPassword(t)
	r.ok(t, 200, "POST", removePasswordsPath, r.session, `{"password":"`+olafPassword+`"}`, "")
	if from := r.countsFrom(t); time.Until(from) < mailWait-time.Hour {
		t.Fatalf("a first password counts from %v", from)
	}
	r.refusedNew(t, "the mail settings", "PUT", mailRoute, `{"host":"other.example.org"}`, proofFor(t, r.s, r.olaf.ID))
}
