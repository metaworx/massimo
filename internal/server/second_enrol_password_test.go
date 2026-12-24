// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// An enrolment's secret is asked for with a password: once the user has
// another, its first code turns nothing on until the current one is given.

import (
	"encoding/json"
	"testing"
	"time"
)

// startEnrolment asks for a secret with session, with the request's body
// send, and returns it in groups.
func startEnrolment(t *testing.T, r secondRig, name, session, send string) string {
	t.Helper()
	code, body := callAPI(t, r.ts, "POST", "/api/v1/users/"+name+"/second-factor", session, send)
	var started struct{ Secret string }
	if err := json.Unmarshal([]byte(body), &started); err != nil || code != 200 || started.Secret == "" {
		t.Fatalf("starting the enrolment: %d %s", code, body)
	}
	return started.Secret
}

func TestEnrolmentAfterPasswordChange(t *testing.T) {
	t.Parallel()
	const newPassword = "placeholder-pass-2"
	for _, w := range []struct {
		what        string
		oneTimeCode bool // the enrolment is started with a one-time code
	}{{"by the password alone", false}, {"with a one-time code", true}} {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			r := newSecondRig(t)
			u := r.withPassword(t, "anna", "owner")
			session := signedInSession(t, r, "anna") // marked: its password just entered
			start := ""
			if w.oneTimeCode {
				start = `{"code":"` + r.codeFor(t, u) + `"}`
			}
			secret := startEnrolment(t, r, "anna", session, start)
			// another has set the password; the session stays
			if err := r.st.SetPassword(t.Context(), "anna", newPassword, 0); err != nil {
				t.Fatal(err)
			}
			confirm := `{"code":"` + r.codeFrom(t, secret, 0) + `"}`
			put := func(what, proof string, status int, want string) {
				t.Helper()
				code, answer := askedWith(t, r.ts, "PUT", "/api/v1/users/anna/second-factor", session, confirm, proof)
				wantAsk(t, what, code, answer, status, want)
				_, has, err := r.st.Factor(t.Context(), u.ID)
				if err != nil || has != (status == 200) {
					t.Fatalf("%s: a factor %v, %v", what, has, err)
				}
			}
			put("the first code after the password changed", "", 403, "password_needed")
			// the enrolment waits: the current password given, it goes through
			put("with a proof of the new password", proofFor(t, r.s, u.ID), 200, "")
		})
	}
}

// The session that changes its own password confirms without being asked.
func TestEnrolmentAfterOwnPasswordChange(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withPassword(t, "anna", "owner")
	session := signedInSession(t, r, "anna")
	secret := startEnrolment(t, r, "anna", session, "")
	code, body := callAPI(t, r.ts, "PUT", "/api/v1/users/anna", session,
		`{"password":"placeholder-pass-2","current_password":"`+secondPassword+`"}`)
	if code != 200 {
		t.Fatalf("one's own change: %d %s", code, body)
	}
	code, answer := askedWith(t, r.ts, "PUT", "/api/v1/users/anna/second-factor", session,
		`{"code":"`+r.codeFrom(t, secret, 0)+`"}`, "")
	wantAsk(t, "the first code", code, answer, 200, "")
}

// Another sign-in's upgrade of the stored record changes no password: the
// waiting secret's first code asks nothing.
func TestEnrolmentStandsThroughAnUpgrade(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u := r.withPassword(t, "anna", "owner")
	if err := r.st.SetPassword(t.Context(), "anna", changeOld, 0); err != nil { // version 1
		t.Fatal(err)
	}
	c := changeRig{ts: r.ts, st: r.st, id: u.ID}
	code, body := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"`+changeOld+`"}`)
	var sess struct{ Token string }
	if err := json.Unmarshal([]byte(body), &sess); err != nil || code != 200 || sess.Token == "" {
		t.Fatalf("the sign-in: %d %s", code, body)
	}
	secret := startEnrolment(t, r, "anna", sess.Token, "")
	c.upgrade(t)
	// the mark's time over: what lets the code through is the secret's own
	// password
	r.clock.step(passwordFresh + time.Second)
	status, answer := askedWith(t, r.ts, "PUT", "/api/v1/users/anna/second-factor", sess.Token,
		`{"code":"`+r.codeFrom(t, secret, 0)+`"}`, "")
	wantAsk(t, "the first code after the upgrade", status, answer, 200, "")
}

// A mark and an enrolment of a password changed before stay refused through
// the upgrade of the new one: the upgrade carries over its own record's
// alone.
func TestOutdatedStaysRefusedThroughAnUpgrade(t *testing.T) {
	t.Parallel()
	const older = "placeholder-pass-0"
	r := newSecondRig(t)
	u := r.withPassword(t, "anna", "owner")
	if err := r.st.SetPassword(t.Context(), "anna", older, 0); err != nil {
		t.Fatal(err)
	}
	c := changeRig{ts: r.ts, st: r.st, id: u.ID}
	code, body := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"`+older+`"}`)
	var sess struct{ Token string }
	if err := json.Unmarshal([]byte(body), &sess); err != nil || code != 200 || sess.Token == "" {
		t.Fatalf("the sign-in: %d %s", code, body)
	}
	secret := startEnrolment(t, r, "anna", sess.Token, "")
	if err := r.st.SetPassword(t.Context(), "anna", changeOld, 0); err != nil {
		t.Fatal(err)
	}
	c.upgrade(t)
	status, answer := c.newKey(t, sess.Token, "")
	wantAsk(t, "a key by the session of the older password", status, answer, 403, "password_needed")
	status, answer = askedWith(t, r.ts, "PUT", "/api/v1/users/anna/second-factor", sess.Token,
		`{"code":"`+r.codeFrom(t, secret, 0)+`"}`, "")
	wantAsk(t, "the first code of its enrolment", status, answer, 403, "password_needed")
	if _, has, err := r.st.Factor(t.Context(), u.ID); err != nil || has {
		t.Errorf("a factor: %v %v", has, err)
	}
}
