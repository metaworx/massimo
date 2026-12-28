// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A first password, one given to a user who had none, counts for the mail
// settings only 24 hours later (mail_api.go asksItself; AP Mail
// v1.0, Block 11).

import (
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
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

// The user is told of a first password, with what it does not count for yet
// and until when: given by itself, by another, and at a sign-in with a
// one-time code.
func TestMailNoticeFirstPassword(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	zone, _ := n.st.ServerZone(t.Context())
	// until is the end of ann's wait as the notice writes a time
	until := func() string {
		t.Helper()
		at, err := n.st.PasswordFirstSetAt(t.Context(), n.ann.ID)
		if err != nil || at.IsZero() {
			t.Fatal(at, err)
		}
		return at.Add(day).In(zone).Format("2006-01-02 15:04 MST")
	}
	said := func(got []noticed, by string) {
		t.Helper()
		n.want(t, got, "ann@example.org", by, []string{"new-placeholder-1"}, noticePasswordSet)
		if len(got) == 1 && !strings.Contains(strings.ReplaceAll(got[0].body, "\r\n", " "), until()) {
			t.Errorf("no end of the wait, %s, in %q", until(), got[0].body)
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

// Each of the six languages has the sentence that names the end of the wait.
func TestMailNoticeFirstPasswordInEveryLanguage(t *testing.T) {
	t.Parallel()
	const key, until = "mail.notice_password_set.intro", "2026-12-02 10:00 UTC"
	tables := mailTables(t)
	if len(store.LabelLanguages) != 6 {
		t.Fatal(store.LabelLanguages)
	}
	for _, lang := range store.LabelLanguages {
		text := tables[lang][key]
		if !strings.Contains(text, "{until}") || lang != "en" && text == tables["en"][key] {
			t.Errorf("%s: %q", lang, text)
		}
		_, body, err := renderMail(slog.Default(), noticePasswordSet, lang,
			map[string]string{"user": "ann", "when": "x", "from": "x", "by": "x", "until": until})
		if err != nil || !strings.Contains(body, until) {
			t.Errorf("%s: %v %q", lang, err, body)
		}
	}
}

// A stored time that cannot be read refuses the change, as one that does not
// count yet, and never passes for none.
func TestMailFirstPasswordUnreadable(t *testing.T) {
	t.Parallel()
	r := startFirstPassword(t)
	r.ok(t, 200, "PUT", olafRoute, r.session, `{"password":"`+olafPassword+`"}`, "")
	for _, stored := range []string{"yesterday", ""} {
		if _, err := storekit.Raw(t, r.st).ExecContext(t.Context(), `UPDATE users SET password_first_set_at = ? WHERE id = ?`, stored, r.olaf.ID); err != nil {
			t.Fatal(err)
		}
		if got := r.call(t, "PUT", mailRoute, r.session, `{"host":"other.example.org"}`, proofFor(t, r.s, r.olaf.ID)); got.status != 500 {
			t.Errorf("%q: %d %s, want 500", stored, got.status, got.text)
		}
	}
	if m, _, err := r.st.Mail(t.Context()); err != nil || m.Host == "other.example.org" {
		t.Errorf("the settings: %+v %v", m, err)
	}
}

// The reset turned on waits too, and an API key of the user as its session
// does; a change that is not sensitive still passes on the mark.
func TestMailFirstPasswordOtherChanges(t *testing.T) {
	t.Parallel()
	r := startFirstPassword(t)
	r.ok(t, 200, "PUT", olafRoute, r.session, `{"password":"`+olafPassword+`"}`, "")
	r.refusedNew(t, "the reset turned on", "PUT", mailRoute, `{"reset":true}`, "")
	_, key, err := r.st.AddToken(t.Context(), r.olaf.ID, store.TokenAPI, "test", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	got := r.call(t, "PUT", mailRoute, key, `{"host":"other.example.org"}`, proofFor(t, r.s, r.olaf.ID))
	if got.status != 403 || got.code != "mail_password_too_new" {
		t.Errorf("an API key: %d %s", got.status, got.text)
	}
	r.ok(t, 200, "PUT", mailRoute, r.session, `{"per_day":250}`, "")
}

// The mark of a real sign-in at a provider sets a first password, sent as a
// record, and it waits as a typed one.
func TestMailFirstPasswordFromAProvidersSignIn(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	u, err := n.st.AddUser(t.Context(), store.User{Name: "pia", Role: store.RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	session := providerSession(t, n.sec, newFakeIdP(t), u.ID)
	n.ok(t, 200, "PUT", "/api/v1/users/pia", session,
		`{"record":"`+recordFrom(t, n.s, "pia", "first placeholder 1", session)+`","ksf":"`+store.OpaqueKSF+`"}`, "")
	got := n.call(t, "PUT", mailRoute, session, `{"host":"other.example.org"}`, "")
	if got.status != 403 || got.code != "mail_password_too_new" {
		t.Errorf("after a provider's sign-in: %d %s", got.status, got.text)
	}
}

// Every way to end a restore's hold waits: the card's dismissal, the log
// alert's settle and switching mail on.
func TestMailFirstPasswordHoldsARestore(t *testing.T) {
	t.Parallel()
	n := heldByRestore(t)
	wantAlerts(t, n, "restored true")
	// olga's password taken and given again: a first one
	for _, password := range []string{"", "first placeholder 1"} {
		if err := n.st.SetPassword(t.Context(), "olga", password, 0); err != nil {
			t.Fatal(err)
		}
	}
	_, ids := mailAlerts(t, n)
	for what, change := range map[string][3]string{
		"the log's settle":     {"POST", "/api/v1/log/alerts/" + strconv.FormatInt(ids[0], 10) + "/settle", ""},
		"the card's dismissal": {"POST", mailRoute + "/dismiss", ""},
		"switched on":          {"PUT", mailRoute, `{"on":true}`},
	} {
		got := n.call(t, change[0], change[1], n.olgaSession, change[2], n.olgaProof(t))
		if got.status != 403 || got.code != "mail_password_too_new" {
			t.Errorf("%s: %d %s", what, got.status, got.text)
		}
	}
	if v := cardOf(t, n, "GET", "/api/v1/mail", "", ""); !v.OffByRestore {
		t.Error("the hold was lifted")
	}
	wantAlerts(t, n, "restored true")
}
