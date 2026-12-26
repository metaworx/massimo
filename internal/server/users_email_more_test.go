// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The corners of a user's address (users_email.go; AP Mail v1.0, Block 6):
// what a held-back or overtaken request leaves, whom no mail goes to, what
// is refused, and what is kept of an address that is gone.

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
)

// outboxStates waits until the outbox's rows have the states.
func (a *addressRig) outboxStates(t *testing.T, want string) {
	t.Helper()
	testkit.Eventually(t, "the outbox "+want, func() bool { return a.states(t) == want })
}

// resend asks for ann's verification mail again and wants the answer.
func (a *addressRig) resend(t *testing.T, want string) {
	t.Helper()
	if got := a.call(t, "POST", ownVerify, a.annSession, "", ""); got.status != 200 || got.EmailMail != want {
		t.Errorf("again: %d %s, want %s", got.status, got.text, want)
	}
}

// A resend that the recipient's limit holds back keeps the link of the mail
// before it: the answer says sent, no mail goes, and the last link redeems.
func TestEmailHeldBackResendKeepsLink(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.mailed(t, "ann@example.org", func() { a.own(t, "ann@example.org") })
	a.outboxStates(t, store.MailSent)
	second := a.mailed(t, "ann@example.org", func() { a.resend(t, emailMailSent) })
	a.outboxStates(t, store.MailSent+" "+store.MailSent)
	a.resend(t, emailMailSent)
	if rows := a.rows(t); len(rows) != 2 {
		t.Errorf("%d rows after the held-back resend, want 2", len(rows))
	}
	if code, why := a.redeem(t, a.annSession, second); code != 204 {
		t.Errorf("the second link: %d %s", code, why)
	}
}

// A mail sent again cancels the one that waits, in the same write.
func TestEmailResendCancelsTheMailBefore(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	a.own(t, "ann@example.org")
	a.resend(t, emailMailSent)
	a.outboxStates(t, store.MailCancelled+" "+store.MailQueued)
}

// The limit of an unverified address is an account's own: another account
// that set it twice leaves this one's mail to it going out. Over all
// accounts there is a higher bound.
func TestEmailLimitPerAccountAndAddress(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	bobKey, _ := keyWithPassword(t, a.st, "bob", store.RoleViewer, "bob's password 1")
	set := func(bearer, password string) {
		a.call(t, "PUT", ownRoute, bearer, `{"email":"x@example.org","current_password":"`+password+`"}`, "")
	}
	a.mailed(t, "x@example.org", func() { set(bobKey, "bob's password 1") })
	a.outboxStates(t, store.MailSent)
	a.mailed(t, "x@example.org", func() { set(bobKey, "bob's password 1") })
	a.outboxStates(t, store.MailSent+" "+store.MailSent)
	a.mailed(t, "x@example.org", func() { a.own(t, "x@example.org") })
}

// The bound over all accounts: a seventh mail a day to one unverified
// address is held back, whoever asks, and answered as sent.
func TestEmailLimitOverAllAccounts(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	for i := range mailUnverifiedPerAddressAll + 1 {
		name := "u" + strconv.Itoa(i)
		key, _ := keyWithPassword(t, a.st, name, store.RoleViewer, name+"'s password 1")
		got := a.call(t, "PUT", ownRoute, key, `{"email":"x@example.org","current_password":"`+name+`'s password 1"}`, "")
		if got.status != 200 || got.EmailMail != emailMailSent {
			t.Errorf("%s: %d %s", name, got.status, got.text)
		}
	}
	waiting, err := a.st.QueuedMail(t.Context())
	if err != nil || len(waiting) != mailUnverifiedPerAddressAll {
		t.Errorf("%d mails wait, want %d: %v", len(waiting), mailUnverifiedPerAddressAll, err)
	}
}

// A user added with an e-mail address is refused, and the address is in no
// audit row: a user's address goes with a request of its own.
func TestEmailNotInPostUser(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	code, why := askedWith(t, a.ts, "POST", "/api/v1/users", a.olgaSession,
		`{"name":"cora","role":"viewer","password":"a new password 12","email":"cora.private@example.org"}`, proofFor(t, a.s, a.olga.ID))
	if code != 400 || why != "email_alone" {
		t.Errorf("added with an address: %d %s", code, why)
	}
	if _, ok, err := a.st.User(t.Context(), "cora"); err != nil || ok {
		t.Errorf("the user was added: %v %v", ok, err)
	}
	if _, text := callAPI(t, a.ts, "GET", "/api/v1/audit", "secret", ""); strings.Contains(text, "private@") {
		t.Errorf("an address in the audit: %s", text)
	}
}

// A disabled or ended user gets no mail, says so, and uses up no limit.
func TestEmailNoMailForDisabledOrEnded(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	ctx := t.Context()
	for what, change := range map[string]func(u *store.User) error{
		"disabled": func(u *store.User) error { u.Disabled = true; return nil },
		"ended":    func(u *store.User) error { u.ExpiresAt = a.clock.Now().Add(-time.Hour); return nil },
	} {
		if _, err := a.st.UpdateUser(ctx, "ann", func(u *store.User) error { u.Disabled, u.ExpiresAt = false, time.Time{}; return change(u) }, 0); err != nil {
			t.Fatal(err)
		}
		for range verifyPerDay + 1 {
			got := a.call(t, "PUT", "/api/v1/users/ann", a.olgaSession, `{"email":"ann@example.org"}`, proofFor(t, a.s, a.olga.ID))
			if got.status != 200 || got.EmailMail != "user_off" {
				t.Fatalf("%s: %d %s", what, got.status, got.text)
			}
		}
	}
	if rows := a.rows(t); len(rows) != 0 {
		t.Errorf("queued: %+v", rows)
	}
}

// A full queue is said as a mail that could not be queued, not as sent.
func TestEmailQueueFull(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	a.put(t, `{"per_day":1}`)
	a.queue(t, testMail("anna"))
	a.queue(t, testMail("ben"))
	if got := a.own(t, "ann@example.org"); got.status != 200 || got.EmailMail != "failed" {
		t.Errorf("a full queue: %d %s", got.status, got.text)
	}
}

// Past the day's limit the answer's Retry-After says when the day has room,
// not an hour.
func TestEmailRetryAfterOfTheDay(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.put(t, `{"on":false}`)
	a.put(t, `{"on":true}`)
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	a.own(t, "ann@example.org")
	a.resend(t, emailMailSent)
	a.resend(t, emailMailSent)
	a.advance(t, time.Hour)
	for range 3 {
		a.resend(t, emailMailSent)
	}
	a.advance(t, time.Hour)
	resp, text := callWith(t, a.ts, "POST", ownVerify, a.annSession, "", nil)
	after, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
	if want := int((22 * time.Hour) / time.Second); resp.StatusCode != 429 || after != want {
		t.Errorf("the seventh of the day: %d %s, Retry-After %d, want %d", resp.StatusCode, text, after, want)
	}
}

// The password changed between its check and the write of the address
// refuses the request, and nothing is written.
func TestEmailOwnPasswordChangedMeanwhile(t *testing.T) {
	t.Parallel()
	var a *addressRig
	a = startAddress(t, func(o *Options) {
		o.passwordChecked = func(name string) {
			if name == "ann" {
				if err := a.st.SetPassword(t.Context(), "ann", "another password 12", 0); err != nil {
					t.Error(err)
				}
			}
		}
	})
	if got := a.own(t, "ann@example.org"); got.status != 403 || got.code != "password_current_wrong" {
		t.Errorf("overtaken: %d %s", got.status, got.text)
	}
	if e := a.stored(t, a.ann); e != (store.UserEmail{}) {
		t.Errorf("written: %+v", e)
	}
}

// A limited session mails nothing: the link a mail before made stays.
func TestEmailVerifyLimitedSession(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	olga, _ := r.withSecond(t, "olga", store.RoleOperator)
	if _, err := r.st.SetEmail(t.Context(), olga.ID, "olga@example.org", time.Now(), 0); err != nil {
		t.Fatal(err)
	}
	r.wantCode(t, "a limited session", "POST", ownVerify, r.session(t, olga, false), "", 403, "2fa_full_session")
	r.wantCode(t, "the full session", "POST", ownVerify, r.session(t, olga, true), "", 200, "")
}

// An address write leaves no command row, whose hash of the body would give
// the address away to a guess; another change of a user leaves one.
func TestEmailWriteKeepsNoCommandRow(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.own(t, "ann@example.org")
	a.call(t, "PUT", "/api/v1/users/ann", a.olgaSession, `{"Email":""}`, proofFor(t, a.s, a.olga.ID))
	count := func() (n int) {
		if err := a.db(t).QueryRow(`SELECT count(*) FROM commands WHERE action = 'user.update'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(); n != 0 {
		t.Errorf("%d command rows of address writes", n)
	}
	a.call(t, "PUT", ownRoute, a.annSession, `{"display_name":"Ann"}`, "")
	if n := count(); n != 1 {
		t.Errorf("%d command rows after a change of the name", n)
	}
}

// Opening a verification link says which address it confirms.
func TestEmailOpenNamesTheAddress(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	token := a.mailed(t, "ann@example.org", func() { a.own(t, "ann@example.org") })
	code, text := callAPI(t, a.ts, "POST", openRoute, "", `{"token":"`+token+`"}`)
	if code != 200 || !strings.Contains(text, `"address": "ann@example.org"`) {
		t.Errorf("open: %d %s", code, text)
	}
}

// A user's address needs a domain of the internet and a short, plain local
// part.
func TestEmailUserAddressRule(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	for _, address := range []string{"a@[127.0.0.1]", "root@localhost", "a@x", "a@127.0.0.1", "a%b@example.org", "a!b@example.org",
		strings.Repeat("a", 65) + "@example.org"} {
		got := a.call(t, "PUT", ownRoute, a.annSession, `{"email":"`+address+`","current_password":"`+annPassword+`"}`, "")
		if got.status != 400 || got.code != "mail_address_bad" {
			t.Errorf("%s: %d %s", address, got.status, got.text)
		}
	}
	if got := a.own(t, strings.Repeat("a", 64)+"@example.org"); got.status != 200 {
		t.Errorf("a 64-byte local part: %d %s", got.status, got.text)
	}
}

// An address that is gone, removed or its user deleted, is in clear in no
// row of the outbox, and the address's limit still counts it.
func TestEmailForgottenInTheOutbox(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	clear := func(what string) {
		t.Helper()
		for _, row := range a.rows(t) {
			if strings.Contains(row.Recipient, "@") {
				t.Errorf("%s: a row keeps %q in %s", what, row.Recipient, row.State)
			}
		}
	}
	a.mailed(t, "one@example.org", func() { a.own(t, "one@example.org") })
	a.outboxStates(t, store.MailSent)
	a.own(t, "two@example.org") // a change: the address before is nowhere else
	testkit.Eventually(t, "the second mail", func() bool { return a.states(t) == store.MailSent+" "+store.MailSent })
	for _, row := range a.rows(t)[:1] {
		if strings.Contains(row.Recipient, "@") {
			t.Errorf("after a change: %q", row.Recipient)
		}
	}
	a.own(t, "")
	clear("removed")
	// the limit of the address still counts the mail that went
	a.mailed(t, "one@example.org", func() { a.own(t, "one@example.org") })
	a.outboxStates(t, store.MailSent+" "+store.MailSent+" "+store.MailSent)
	before := len(a.rows(t))
	a.own(t, "one@example.org")
	if n := len(a.rows(t)); n != before {
		t.Errorf("the address's limit forgot its mail: %d rows", n-before)
	}
	if err := a.st.DeleteUser(t.Context(), "ann", 0); err != nil {
		t.Fatal(err)
	}
	clear("deleted")
}

// The address a provider vouches for is taken where the session opens in
// full: not at the callback of a user whose factor is asked there, but once
// its code is given.
func TestEmailOfAProviderAfterTheFactor(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	anna, _ := r.withSecond(t, "anna", store.RoleOperator)
	f := newFakeIdP(t)
	if _, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddSubjectIdentity(t.Context(), anna.ID, "cloud", "sub-1", 0); err != nil {
		t.Fatal(err)
	}
	if err := r.st.SetProviderFactor(t.Context(), anna.ID, true); err != nil {
		t.Fatal(err)
	}
	address := func() string {
		t.Helper()
		e, ok, err := r.st.UserEmail(t.Context(), anna.ID)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		return e.Verified()
	}
	status, out := finish(t, r.ts, f.signIn(t, r.ts, "cloud", map[string]any{"sub": "sub-1", "email": "anna@example.com", "email_verified": true}))
	pending, _ := out["pending"].(string)
	if status != 200 || pending == "" {
		t.Fatalf("finish: %d %v", status, out)
	}
	if got := address(); got != "" {
		t.Errorf("written without the factor's code: %s", got)
	}
	if done := answerSecond(t, r.ts, pending, "code", r.code(0)); done.status != 200 || done.Token == "" {
		t.Fatalf("the code: %d %s", done.status, done.text)
	}
	if got := address(); got != "anna@example.com" {
		t.Errorf("after the code: %q", got)
	}
}

// A mail asked for an address that waits no longer, a resend overtaken by a
// change, queues nothing and leaves the link of the new one.
func TestEmailStaleResendDoesNothing(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.mailed(t, "old@example.org", func() { a.own(t, "old@example.org") })
	a.outboxStates(t, store.MailSent)
	token := a.mailed(t, "new@example.org", func() { a.own(t, "new@example.org") })
	a.outboxStates(t, store.MailSent+" "+store.MailSent)
	if said, _ := a.s.sendVerification(t.Context(), a.ann, "old@example.org"); said != emailMailFailed {
		t.Errorf("the stale address: %s", said)
	}
	if rows := a.rows(t); len(rows) != 2 {
		t.Errorf("%d rows, want 2", len(rows))
	}
	if code, why := a.redeem(t, a.annSession, token); code != 204 {
		t.Errorf("the new address's link: %d %s", code, why)
	}
}

// The confirmed address set again drops the one that waits, by itself: the
// confirmed one stays, and the waiting one's link is void.
func TestEmailWaitingDroppedAlone(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	first := a.mailed(t, "one@example.org", func() { a.own(t, "one@example.org") })
	if code, why := a.redeem(t, a.annSession, first); code != 204 {
		t.Fatalf("verify: %d %s", code, why)
	}
	second := a.mailed(t, "two@example.org", func() { a.own(t, "two@example.org") })
	a.own(t, "one@example.org")
	e, _, err := a.st.UserEmail(t.Context(), a.ann.ID)
	if err != nil || e.Verified() != "one@example.org" || e.Pending != "" {
		t.Errorf("dropped: %+v %v", e, err)
	}
	if code, why := a.redeem(t, a.annSession, second); code != 404 {
		t.Errorf("the dropped address's link: %d %s", code, why)
	}
}
