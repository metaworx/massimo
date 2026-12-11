// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The sign-in's steps with a one-time code (AP SecondFactor v1.12, Block
// 21).

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// wantCodeStep fails the test unless a is the pending step that asks the
// one-time code and nothing beside: no secret, no session, no proof.
func wantCodeStep(t *testing.T, what string, a secondAnswer) {
	t.Helper()
	if a.status != 200 || a.Second != "setup_code" || a.Pending == "" || a.ExpiresAt.IsZero() || a.Secret != "" ||
		a.Token != "" || a.Proof != "" || a.Upgrade != "" || strings.Contains(a.text, "capabilities") {
		t.Fatalf("%s: want the step of the one-time code alone, got %d %s", what, a.status, a.text)
	}
}

// codeStepFor signs name in with its password, which must ask the one-time
// code.
func codeStepFor(t *testing.T, ts *httptest.Server, name string) secondAnswer {
	t.Helper()
	a := signInAs(t, ts, name, "")
	wantCodeStep(t, "the sign-in of "+name, a)
	return a
}

// setupWith signs name in with its password and then the one-time code:
// the step that sets a factor up.
func setupWith(t *testing.T, ts *httptest.Server, name, code string) secondAnswer {
	t.Helper()
	step := codeStepFor(t, ts, name)
	a := answerSecond(t, ts, step.Pending, "code", code)
	wantSetup(t, "the one-time code of "+name, a)
	if a.Pending != step.Pending {
		t.Errorf("another pending step: %s", a.text)
	}
	return a
}

// skipStep answers a step that sets a factor up with skip.
func skipStep(t *testing.T, ts *httptest.Server, pending string) secondAnswer {
	t.Helper()
	return readSecond(callAPI(t, ts, "POST", "/api/v1/login/second", "", `{"pending":"`+pending+`","skip":true}`))
}

// wantSkipped fails the test unless a is a session with a new one-time
// code, which is the user's.
func (r secondRig) wantSkipped(t *testing.T, what string, a secondAnswer, u store.User) {
	t.Helper()
	if a.status != 200 || a.Token == "" || a.SetupCode == "" || a.RecoveryCodes != nil {
		t.Fatalf("%s: want a session with a new code, got %d %s", what, a.status, a.text)
	}
	if !r.codeIs(t, u, a.SetupCode) {
		t.Errorf("%s: the code shown is not the user's", what)
	}
}

// resetUser adds a user of version 1 whose factor has been reset, as the
// command line or a manager does, and returns the one-time code.
func (r secondRig) resetUser(t *testing.T, name, role string) (store.User, string) {
	t.Helper()
	u, _ := r.withSecond(t, name, role)
	code, _, err := r.st.ResetFactor(t.Context(), u.ID)
	if err != nil {
		t.Fatal(err)
	}
	return u, code
}

// resetBy resets name's factor through the API as bearer, and returns the
// one-time code.
func (r secondRig) resetBy(t *testing.T, bearer, name string) string {
	t.Helper()
	a := factorCall(t, r, "DELETE", factorPath(name), bearer, "", "")
	if a.status != 200 || a.SetupCode == "" {
		t.Fatalf("the reset of %s: %d %s", name, a.status, a.text)
	}
	return a.SetupCode
}

// signInPastReset signs name in after a reset, with the password and the
// one-time code, and takes a new code in place of a factor.
func (r secondRig) signInPastReset(t *testing.T, name, code string) secondAnswer {
	t.Helper()
	a := skipStep(t, r.ts, setupWith(t, r.ts, name, code).Pending)
	if a.status != 200 || a.Token == "" {
		t.Fatalf("the sign-in of %s past its reset: %d %s", name, a.status, a.text)
	}
	return a
}

// What a password gives, by the user (AP SecondFactor v1.12, Block 21):
// after a reset the one-time code is asked, whatever the user needs and
// whether or not the code is still good; a first sign-in that needs a
// factor sets one up; everybody else gets a session, limited where the
// user needs a factor, one whose code a manager made too (D105-C).
func TestWhatAPasswordGives(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	requireFactor(t, r.st, "setpoint")
	session := func(what, name string, limited bool) {
		t.Helper()
		a := signInAs(t, r.ts, name, "")
		if a.status != 200 || a.Token == "" || a.Second != "" || a.Pending != "" {
			t.Fatalf("%s: want a session, got %d %s", what, a.status, a.text)
		}
		if got := len(r.me(t, a.Token).Withheld) > 0; got != limited {
			t.Errorf("%s: limited %v, want %v", what, got, limited)
		}
	}

	r.withSecond(t, "fay", store.RoleOperator)
	pendingFor(t, r.ts, "fay", "")

	_, ritas := r.resetUser(t, "rita", store.RoleOperator)
	codeStepFor(t, r.ts, "rita")
	r.resetUser(t, "rudi", store.RoleViewer) // needs none
	codeStepFor(t, r.ts, "rudi")
	if _, err := storekit.Raw(t, r.st).Exec(`UPDATE setup_codes SET expires_at = '2000-01-01T00:00:00Z'`); err != nil {
		t.Fatal(err)
	}
	wantRefused(t, "an expired code", answerSecond(t, r.ts, codeStepFor(t, r.ts, "rita").Pending, "code", ritas), 403, "2fa_setup_code_wrong")
	codeStepFor(t, r.ts, "rudi")

	r.withPassword(t, "nora", store.RoleOperator)
	setupFor(t, r.ts, "nora")

	mia := r.withPassword(t, "mia", store.RoleOperator)
	if _, _, err := r.st.MakeSetupCode(t.Context(), mia.ID, store.SetupCodeUse{}); err != nil {
		t.Fatal(err)
	}
	session("never signed in, with a code a manager made", "mia", true)

	// a code made once, and gone since, is a code made all the same
	max := r.withPassword(t, "max", store.RoleOperator)
	_, c, err := r.st.MakeSetupCode(t.Context(), max.ID, store.SetupCodeUse{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.SpendSetupCode(t.Context(), c.UUID); err != nil {
		t.Fatal(err)
	}
	session("never signed in, a code once made", "max", true)

	old := r.withPassword(t, "otto", store.RoleOperator)
	if err := r.st.NoteLogin(t.Context(), old.ID); err != nil {
		t.Fatal(err)
	}
	session("signed in before", "otto", true)

	r.withPassword(t, "vera", store.RoleViewer)
	session("needs no factor", "vera", false)
}

// The password asked again asks no one-time code and sets nothing up
// (D92-A), and a sign-in by a key asks neither (D99-A).
func TestResetAsksNoCodeOfAProofOrAKey(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, _ := r.resetUser(t, "anna", store.RoleOperator)
	if a := signInAs(t, r.ts, "anna", `,"purpose":"proof"`); a.status != 200 || a.Proof == "" || a.Second != "" {
		t.Errorf("the proof: %d %s", a.status, a.text)
	}
	if a := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/key", userKeyOf(t, r.st, "anna"), "")); a.status != 200 || a.Token == "" {
		t.Errorf("by a key: %d %s", a.status, a.text)
	}
	if _, has, _ := r.st.SetupCodeOf(t.Context(), u.ID); !has {
		t.Error("the code went")
	}
}

// After a reset the password signs in only with the one-time code: the
// code gives the step that sets a factor up, with the reset it follows,
// and spends nothing until a factor is stored; the session then is marked,
// and the next sign-in asks the app's code.
func TestResetSignIn(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withKeeper(t, "mona")
	manager := signedInSession(t, r, "mona")
	anna, _ := r.withSecond(t, "anna", store.RoleOperator)
	code := r.resetBy(t, manager, "anna")
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}

	step := codeStepFor(t, r.ts, "anna")
	wantRefused(t, "a wrong code", answerSecond(t, r.ts, step.Pending, "code", "aaaaa-aaaaa"), 403, "2fa_setup_code_wrong")
	wantRefused(t, "six digits", answerSecond(t, r.ts, step.Pending, "code", "123456"), 403, "2fa_setup_code_wrong")
	if a := skipStep(t, r.ts, step.Pending); a.status != 400 || a.Token != "" {
		t.Fatalf("skip before the code: %d %s", a.status, a.text)
	}
	setup := answerSecond(t, r.ts, step.Pending, "code", strings.ToUpper(code))
	wantSetup(t, "the one-time code", setup)
	if setup.Reset == nil || setup.Reset.By != "mona" || setup.Reset.Time.IsZero() {
		t.Errorf("the reset shown: %s", setup.text)
	}
	if n := sessionsOf(t, r.st, anna.ID); n != 0 || !r.codeIs(t, anna, code) {
		t.Fatalf("before the factor: %d sessions, the code good %v", n, r.codeIs(t, anna, code))
	}
	// the step abandoned: the code still serves the next one
	setup = setupWith(t, r.ts, "anna", code)
	wantRefused(t, "a wrong first code", answerSecond(t, r.ts, setup.Pending, "code", "000000x"), 403, "2fa_code_wrong")
	if !r.codeIs(t, anna, code) {
		t.Fatal("the code spent by a wrong first code")
	}
	a := answerSecond(t, r.ts, setup.Pending, "code", r.codeFrom(t, setup.Secret, 0))
	if a.status != 200 || a.Token == "" || len(a.RecoveryCodes) != store.RecoveryCodeCount || a.SetupCode != "" {
		t.Fatalf("the first code: %d %s", a.status, a.text)
	}
	if !hasFactor(t, r.st, "anna") || !sessionToken(t, r.st, a.Token).Factor || sessionsOf(t, r.st, anna.ID) != 1 {
		t.Error("want the factor and one session, marked")
	}
	if !r.fresh(t, a.Token) {
		t.Error("the first code of the sign-in's setup does not count as just entered")
	}
	if _, has, _ := r.st.SetupCodeOf(t.Context(), anna.ID); has {
		t.Error("the code stayed")
	}
	pendingFor(t, r.ts, "anna", "")
}

// Skip takes a new code in the used one's place and gives a session with
// everything the user's role holds (D96-B); the next sign-in asks the new
// code beside the password (D103-A).
func TestResetSignInSkipped(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	requireFactor(t, r.st, "setpoint")
	anna, code := r.resetUser(t, "anna", store.RoleOperator)
	first := skipStep(t, r.ts, setupWith(t, r.ts, "anna", code).Pending)
	r.wantSkipped(t, "skip", first, anna)
	if me := r.me(t, first.Token); len(me.Withheld) != 0 || !sessionToken(t, r.st, first.Token).Factor {
		t.Errorf("the session lacks %v", me.Withheld)
	}
	if r.fresh(t, first.Token) {
		t.Error("a one-time code counts as a code of the factor")
	}
	if r.codeIs(t, anna, code) {
		t.Error("the used code still passes")
	}
	step := codeStepFor(t, r.ts, "anna")
	wantRefused(t, "the used code", answerSecond(t, r.ts, step.Pending, "code", code), 403, "2fa_setup_code_wrong")
	second := skipStep(t, r.ts, setupWith(t, r.ts, "anna", first.SetupCode).Pending)
	r.wantSkipped(t, "skip again", second, anna)
	if second.SetupCode == first.SetupCode {
		t.Error("the same code")
	}
	codeStepFor(t, r.ts, "anna")
	if lines := changeSummaries(t, r.rig, "second_factor.code", "user:anna"); len(lines) != 2 {
		t.Errorf("%d change lines of the codes, want 2", len(lines))
	}
}

// A first sign-in that skips gets a limited session with a code for later,
// which the next sign-in does not ask.
func TestFirstSignInSkipped(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u := r.requiring(t, "anna", store.RoleOperator)
	a := skipStep(t, r.ts, setupFor(t, r.ts, "anna").Pending)
	r.wantSkipped(t, "skip", a, u)
	if me := r.me(t, a.Token); len(me.Withheld) == 0 || sessionToken(t, r.st, a.Token).Factor {
		t.Error("the session is not limited")
	}
	next := signInAs(t, r.ts, "anna", "")
	if next.status != 200 || next.Token == "" {
		t.Fatalf("the next sign-in: %d %s", next.status, next.text)
	}
}

// A step that asks the factor's code takes nothing else: skip is refused.
func TestSkipOnlyASetup(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	if a := skipStep(t, r.ts, step.Pending); a.status != 400 || a.Token != "" {
		t.Errorf("skip: %d %s", a.status, a.text)
	}
}

// One field takes the app's code and a recovery code, told apart by their
// form, under either name.
func TestOneFieldForEveryCode(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	_, codes := r.withSecond(t, "anna", store.RoleOperator)
	for what, c := range map[string][2]string{
		"a recovery code as code":     {"code", codes[0]},
		"typed otherwise":             {"code", strings.ToUpper(strings.ReplaceAll(codes[1], "-", " "))},
		"a recovery code as recovery": {"recovery", codes[2]},
		"the app's code as recovery":  {"recovery", r.code(0)},
	} {
		if a := answerSecond(t, r.ts, pendingFor(t, r.ts, "anna", "").Pending, c[0], c[1]); a.status != 200 || a.Token == "" {
			t.Errorf("%s: %d %s", what, a.status, a.text)
		}
	}
}

// A wrong one-time code counts as a wrong code of a factor: against the
// code, in the lockout, in the log with its step, and the user is told; the
// third spends the step.
func TestWrongOneTimeCode(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var told []string
	r := newSecondRig(t, func(o *Options) {
		o.Deliverers = []push.Deliverer{push.Local(func(_ int64, n notify.Notification) {
			mu.Lock()
			defer mu.Unlock()
			told = append(told, fmt.Sprint(n.Values["event"]))
		})}
	})
	anna, code := r.resetUser(t, "anna", store.RoleOperator)
	subscribePush(t, r, "anna", signedIn(t, r.st, "anna"))
	step := codeStepFor(t, r.ts, "anna")
	for range secondTries {
		wantRefused(t, "a wrong code", answerSecond(t, r.ts, step.Pending, "code", "aaaaa-aaaaa"), 403, "2fa_setup_code_wrong")
	}
	wantRefused(t, "the step after the third", answerSecond(t, r.ts, step.Pending, "code", code), 401, "2fa_not_started")
	if c, _, _ := r.st.SetupCodeOf(t.Context(), anna.ID); c.Failures != secondTries {
		t.Errorf("%d failures counted against the code, want %d", c.Failures, secondTries)
	}
	testkit.Eventually(t, "the wrong code told", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return strings.Contains(strings.Join(told, " "), factorWrongCode)
	})
	testkit.Eventually(t, "the log's line", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/log?kind=login_failed", "secret", "")
		return strings.Contains(strings.Join(strings.Fields(text), ""), `"step":"setup_code"`)
	})
}

// The lockout holds the one-time code: once locked out, the right one is
// refused.
func TestWrongOneTimeCodesLockOut(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, func(o *Options) { o.AuthFailures = 3 })
	_, code := r.resetUser(t, "anna", store.RoleOperator)
	step := codeStepFor(t, r.ts, "anna") // 1
	for range 2 {                        // 2, 3
		wantRefused(t, "a wrong code", answerSecond(t, r.ts, step.Pending, "code", "aaaaa-aaaaa"), 403, "2fa_setup_code_wrong")
	}
	wantRefused(t, "the right code when locked", answerSecond(t, r.ts, step.Pending, "code", code), 429, "address_locked_out")
	wantRefused(t, "the password when locked", signInAs(t, r.ts, "anna", ""), 429, "address_locked_out")
}

// One code gives one session: of several sign-ins opened with it, the first
// to end gets it, and the others are ended with nothing, whether the first
// skipped or set a factor up.
func TestOneCodeOneSession(t *testing.T) {
	t.Parallel()
	for _, firstSkips := range []bool{true, false} {
		t.Run(fmt.Sprint("skip first ", firstSkips), func(t *testing.T) {
			t.Parallel()
			r := newSecondRig(t)
			anna, code := r.resetUser(t, "anna", store.RoleOperator)
			first, other := setupWith(t, r.ts, "anna", code), setupWith(t, r.ts, "anna", code)
			if firstSkips {
				r.wantSkipped(t, "the first", skipStep(t, r.ts, first.Pending), anna)
			} else if a := answerSecond(t, r.ts, first.Pending, "code", r.codeFrom(t, first.Secret, 0)); a.status != 200 {
				t.Fatalf("the first: %d %s", a.status, a.text)
			}
			had := hasFactor(t, r.st, "anna")
			wantRefused(t, "the other, its first code", answerSecond(t, r.ts, other.Pending, "code", r.codeFrom(t, other.Secret, 0)), 403, "2fa_setup_code_wrong")
			wantRefused(t, "the other again", skipStep(t, r.ts, other.Pending), 401, "2fa_not_started")
			if n := sessionsOf(t, r.st, anna.ID); n != 1 || hasFactor(t, r.st, "anna") != had {
				t.Errorf("%d sessions, a factor %v", n, hasFactor(t, r.st, "anna"))
			}
		})
	}
	t.Run("at once", func(t *testing.T) {
		t.Parallel()
		r := newSecondRig(t)
		anna, code := r.resetUser(t, "anna", store.RoleOperator)
		var steps []secondAnswer
		for range 6 {
			steps = append(steps, setupWith(t, r.ts, "anna", code))
		}
		list := atOnce(len(steps), func(i int) secondAnswer {
			return r.postSecond(t, map[string]any{"pending": steps[i].Pending, "skip": true})
		})
		if n := passedOf(list); n != 1 || sessionsOf(t, r.st, anna.ID) != 1 {
			t.Errorf("one code: %d answers with a session, %d sessions", n, sessionsOf(t, r.st, anna.ID))
		}
	})
}

// A code replaced while a step waits ends that step; the new one is not
// spent.
func TestCodeReplacedWhileAStepWaits(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	anna, code := r.resetUser(t, "anna", store.RoleOperator)
	step := setupWith(t, r.ts, "anna", code)
	next, _, err := r.st.MakeSetupCode(t.Context(), anna.ID, store.SetupCodeUse{})
	if err != nil {
		t.Fatal(err)
	}
	wantRefused(t, "the first code", answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0)), 403, "2fa_setup_code_wrong")
	if hasFactor(t, r.st, "anna") || sessionsOf(t, r.st, anna.ID) != 0 || !r.codeIs(t, anna, next) {
		t.Error("the step changed something")
	}
}

// A first sign-in's step ends where a code was made for the user meanwhile:
// its factor then takes the code (D105-C).
func TestFirstSetupOvertakenByACode(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u := r.requiring(t, "anna", store.RoleOperator)
	step := setupFor(t, r.ts, "anna")
	if _, _, err := r.st.MakeSetupCode(t.Context(), u.ID, store.SetupCodeUse{}); err != nil {
		t.Fatal(err)
	}
	wantRefused(t, "the first code", answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0)), 401, "2fa_not_started")
	if hasFactor(t, r.st, "anna") || sessionsOf(t, r.st, u.ID) != 0 {
		t.Error("a factor or a session all the same")
	}
}

// A password sign-in that read the user before a reset and ends after it
// asks the one-time code: the password alone gives nothing.
func TestSignInOvertakenByAReset(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	before := r.withPassword(t, "anna", store.RoleOperator)
	if _, err := r.st.SetFactor(t.Context(), before.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.st.ResetFactor(t.Context(), before.ID); err != nil {
		t.Fatal(err)
	}
	in := signIn{by: byPassword, attempt: &pendingLogin{name: "anna", addrKey: store.LockoutAddr("192.0.2.1"), userKey: store.LockoutUser("anna")}}
	w := httptest.NewRecorder()
	if err := r.s.openSessionFrom(w, httptest.NewRequest("POST", "/api/v1/login", nil), before, in); err != nil {
		t.Fatal(err)
	}
	wantCodeStep(t, "the sign-in", readSecond(w.Code, w.Body.String()))
	if n := sessionsOf(t, r.st, before.ID); n != 0 {
		t.Errorf("%d sessions", n)
	}
}

// No code of a reset, a sign-in or a skip is kept anywhere: not in the log,
// the audit, the commands or the events, nor in any other table.
func TestOneTimeCodesAreKeptNowhere(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withKeeper(t, "mona")
	manager := signedInSession(t, r, "mona")
	r.withSecond(t, "anna", store.RoleOperator)
	codes := []string{r.resetBy(t, manager, "anna")}
	for range 2 {
		a := r.signInPastReset(t, "anna", codes[len(codes)-1])
		codes = append(codes, a.SetupCode)
	}
	testkit.Eventually(t, "the audit's rows", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
		return strings.Count(text, "/api/v1/login/second") >= 4
	})
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, audit := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
	_, log := callAPI(t, r.ts, "GET", "/api/v1/log?limit=200", "secret", "")
	everything := audit + log + storeText(t, r.st)
	for _, code := range codes {
		for _, form := range []string{code, strings.ReplaceAll(code, "-", "")} {
			if code == "" || strings.Contains(everything, form) {
				t.Errorf("the code %q is kept", code)
			}
		}
	}
}

// storeText is every row of every table of the store, as text.
func storeText(t *testing.T, st *store.Store) string {
	t.Helper()
	db := storekit.Raw(t, st)
	var tables []string
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	var out strings.Builder
	for _, table := range tables {
		rows, err := db.Query(`SELECT * FROM "` + table + `"`)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			values := make([]any, len(cols))
			into := make([]any, len(cols))
			for i := range values {
				into[i] = &values[i]
			}
			if err := rows.Scan(into...); err != nil {
				t.Fatal(err)
			}
			for _, v := range values {
				if b, ok := v.([]byte); ok {
					v = string(b)
				}
				fmt.Fprintln(&out, v)
			}
		}
		rows.Close()
	}
	b, _ := json.Marshal(out.String())
	return out.String() + string(b)
}
