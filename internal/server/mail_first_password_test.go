// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A first password, one given to a user who had none, counts for the mail
// settings only 24 hours later (mail_api.go asksItself; AP Mail
// v1.0, Block 11).

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// firstRig is the notice rig with olaf, an owner without a password, signed
// in with the mark a fresh sign-in at a provider leaves.
type firstRig struct {
	*noticeRig
	olaf    store.User
	session string
}

const (
	olafRoute    = "/api/v1/users/olaf"
	olafPassword = "first placeholder 1"
	// day is the wait, written out: the test holds the server to it
	day = 24 * time.Hour
)

func startFirstPassword(t *testing.T) *firstRig {
	t.Helper()
	r := &firstRig{noticeRig: startNotices(t)}
	u, err := r.st.AddUser(t.Context(), store.User{Name: "olaf", Role: store.RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	r.olaf = u
	r.session = signedIn(t, r.st, "olaf")
	tokens, err := r.st.Tokens(t.Context(), u.ID)
	if err != nil || len(tokens) != 1 {
		t.Fatal(tokens, err)
	}
	r.s.marks.mark(tokens[0].ID, r.s.askNow(), store.NoPassword)
	return r
}

// given is when olaf got its password, after none.
func (r *firstRig) given(t *testing.T) time.Time {
	t.Helper()
	at, err := r.st.PasswordFirstSetAt(t.Context(), r.olaf.ID)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

// refusedNew sends a request as olaf, which is refused for the password's
// age, naming the time 24 hours after it was given.
func (r *firstRig) refusedNew(t *testing.T, what, method, path, body, proof string) {
	t.Helper()
	got := r.call(t, method, path, r.session, body, proof)
	var answer struct {
		Params struct {
			Until time.Time `json:"until"`
		} `json:"params"`
	}
	json.Unmarshal([]byte(got.text), &answer)
	// the answer's time is to the second
	want := r.given(t).Add(day).UTC().Truncate(time.Second)
	if got.status != 403 || got.code != "mail_password_too_new" || !answer.Params.Until.Equal(want) {
		t.Errorf("%s: %d %s, want 403 mail_password_too_new until %v", what, got.status, got.text, want)
	}
}

// A session's sign-in at a provider sets a first password, which changes no
// sensitive mail setting for 24 hours: refused before any password or proof
// is looked at, and taken from then on.
func TestMailFirstPasswordWaits(t *testing.T) {
	t.Parallel()
	r := startFirstPassword(t)
	r.ok(t, 200, "PUT", olafRoute, r.session, `{"password":"`+olafPassword+`"}`, "")
	const host = `{"host":"other.example.org"}`
	r.refusedNew(t, "without a proof", "PUT", mailRoute, host, "")
	r.refusedNew(t, "with a wrong proof", "PUT", mailRoute, host, "no-such-proof")
	r.refusedNew(t, "switching off", "PUT", mailRoute, `{"on":false}`, "")
	r.refusedNew(t, "the dismissal", "POST", mailRoute+"/dismiss", "", "")

	r.askAt = r.given(t).Add(day - time.Minute)
	r.refusedNew(t, "at 23 h 59", "PUT", mailRoute, host, proofFor(t, r.s, r.olaf.ID))
	r.askAt = r.given(t).Add(day - time.Second)
	proof := proofFor(t, r.s, r.olaf.ID)
	r.refusedNew(t, "a second before", "PUT", mailRoute, host, proof)
	// the same proof: the refusal before spent none
	r.askAt = r.given(t).Add(day)
	r.ok(t, 200, "PUT", mailRoute, r.session, host, proof)

	rows, err := r.st.AuditList(t.Context(), time.Time{}, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if strings.Contains(string(row.Detail), olafPassword) {
			t.Errorf("the password in the audit row %s", row.Action)
		}
	}
}

// A change of the password within the wait leaves its end where it was;
// removed and given again, it waits anew.
func TestMailFirstPasswordChangedAndGivenAgain(t *testing.T) {
	t.Parallel()
	r := startFirstPassword(t)
	r.ok(t, 200, "PUT", olafRoute, r.session, `{"password":"`+olafPassword+`"}`, "")
	first := r.given(t)
	const host = `{"host":"other.example.org"}`
	r.ok(t, 200, "PUT", olafRoute, r.session, `{"password":"first placeholder 2","current_password":"`+olafPassword+`"}`, "")
	if at := r.given(t); !at.Equal(first) {
		t.Errorf("after a change: %v, want %v", at, first)
	}
	r.refusedNew(t, "after a change", "PUT", mailRoute, host, proofFor(t, r.s, r.olaf.ID))

	r.askAt = first.Add(day)
	r.ok(t, 200, "PUT", mailRoute, r.session, host, proofFor(t, r.s, r.olaf.ID))
	r.ok(t, 200, "PUT", olafRoute, r.olgaSession, `{"password":""}`, r.olgaProof(t))
	r.ok(t, 200, "PUT", olafRoute, r.olgaSession, `{"password":"first placeholder 3"}`, r.olgaProof(t))
	if at := r.given(t); !at.After(first) {
		t.Fatalf("given again: %v, not after %v", at, first)
	}
	r.askAt = r.given(t).Add(time.Hour)
	// the sessions ended with the removal
	r.session = signedIn(t, r.st, "olaf")
	r.refusedNew(t, "given again", "PUT", mailRoute, `{"host":"third.example.org"}`, proofFor(t, r.s, r.olaf.ID))
}

// An old password, and one an account was made with, wait for nothing.
func TestMailFirstPasswordNotForOthers(t *testing.T) {
	t.Parallel()
	r := startFirstPassword(t)
	r.ok(t, 200, "PUT", ownRoute, r.annSession, `{"password":"second placeholder 2","current_password":"`+annPassword+`"}`, "")
	r.ok(t, 200, "PUT", mailRoute, r.olgaSession, `{"host":"other.example.org"}`, r.olgaProof(t))
	r.ok(t, 200, "PUT", "/api/v1/users/olga", r.olgaSession, `{"password":"second placeholder 3","current_password":"`+olgaPassword+`"}`, "")
	r.ok(t, 200, "PUT", mailRoute, r.olgaSession, `{"host":"third.example.org"}`, r.olgaProof(t))

	r.ok(t, 201, "POST", "/api/v1/users", r.olgaSession, `{"name":"oda","role":"owner","password":"third placeholder 1"}`, r.olgaProof(t))
	u, ok, err := r.st.User(t.Context(), "oda")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	r.ok(t, 200, "PUT", mailRoute, signedIn(t, r.st, "oda"), `{"host":"fourth.example.org"}`, proofFor(t, r.s, u.ID))
}

// The user is told of a first password, with what it does not count for yet:
// given by itself, by another, and at a sign-in with a one-time code.
func TestMailNoticeFirstPassword(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	intro := mailTables(t)["en"]["mail.notice_password_set.intro"]
	if !strings.Contains(intro, "24 hours") {
		t.Fatalf("the notice says no wait: %q", intro)
	}
	said := func(got []noticed, by string) {
		t.Helper()
		n.want(t, got, "ann@example.org", by, []string{"new-placeholder-1"}, noticePasswordSet)
		if len(got) == 1 && !strings.Contains(strings.ReplaceAll(got[0].body, "\r\n", " "), "24 hours") {
			t.Errorf("no wait in %q", got[0].body)
		}
	}
	remove := func() {
		t.Helper()
		if err := n.st.SetPassword(t.Context(), "ann", "", 0); err != nil {
			t.Fatal(err)
		}
	}

	remove()
	tokens, err := n.st.Tokens(t.Context(), n.ann.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range tokens {
		n.s.marks.mark(tok.ID, n.s.askNow(), store.NoPassword)
	}
	said(n.told(t, func() {
		n.ok(t, 200, "PUT", ownRoute, n.annSession, `{"password":"new-placeholder-1"}`, "")
	}), "ann")

	remove()
	said(n.told(t, func() {
		n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"password":"new-placeholder-1"}`, n.olgaProof(t))
	}), "olga")

	var shown struct {
		Code string `json:"setup_code"`
	}
	n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 200, "POST", "/api/v1/users/ann/second-factor/code", n.olgaSession, `{"replaces_password":true}`, n.olgaProof(t))), &shown)
	})
	said(n.told(t, func() {
		step := n.sec.loginWithCode(t, "ann", shown.Code)
		if done := n.sec.choose(t, step, map[string]any{"password": "new-placeholder-1"}); done.status != 200 {
			t.Fatalf("the new password: %d %s", done.status, done.text)
		}
	}), atSignIn)
}
