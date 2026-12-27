// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The corners of a user's address (users_email.go; AP Mail v1.0, Block 6):
// what a held-back or overtaken request leaves, whom no mail goes to, what
// is refused, and what is kept of an address that is gone.

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync/atomic"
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

// otherMailsTwice has another account, ben, mail address twice, the two
// gone out: half of an unverified address's share of a day.
func (a *addressRig) otherMailsTwice(t *testing.T, address string) {
	t.Helper()
	bobKey, _ := keyWithPassword(t, a.st, "ben", store.RoleViewer, "ben's password 1")
	for _, want := range []string{store.MailSent, store.MailSent + " " + store.MailSent} {
		a.mailed(t, address, func() {
			a.call(t, "PUT", ownRoute, bobKey, `{"email":"`+address+`","current_password":"ben's password 1"}`, "")
		})
		a.outboxStates(t, want)
	}
}

// A resend that the recipient's limit holds back keeps the link of the mail
// before it: the answer says sent, no mail goes, and the last link redeems.
func TestEmailHeldBackResendKeepsLink(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.otherMailsTwice(t, "ann@example.org")
	sent := store.MailSent + " " + store.MailSent + " " + store.MailSent
	a.mailed(t, "ann@example.org", func() { a.own(t, "ann@example.org") })
	a.outboxStates(t, sent)
	second := a.mailed(t, "ann@example.org", func() { a.resend(t, emailMailSent) })
	a.outboxStates(t, sent+" "+store.MailSent)
	a.resend(t, emailMailSent)
	if rows := a.rows(t); len(rows) != 4 {
		t.Errorf("%d rows after the held-back resend, want 4", len(rows))
	}
	if code, why := a.redeem(t, a.annSession, second); code != 204 {
		t.Errorf("the second link: %d %s", code, why)
	}
}

// The same address set again is a mail sent again: one that no mail goes for
// keeps the link mailed before, held back by the recipient's limit or by the
// account's, a repeated Idempotency-Key among them.
func TestEmailSameAddressSetAgainKeepsLink(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	again := func() emailAnswer {
		t.Helper()
		resp, text := callWith(t, a.ts, "PUT", ownRoute, a.annSession, `{"email":"ann@example.org","current_password":"`+annPassword+`"}`,
			map[string]string{"Idempotency-Key": "set-ann"})
		if resp.StatusCode != 200 {
			t.Fatalf("set: %d %s", resp.StatusCode, text)
		}
		var got emailAnswer
		if err := json.Unmarshal([]byte(text), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	a.otherMailsTwice(t, "ann@example.org")
	sent := store.MailSent + " " + store.MailSent + " " + store.MailSent
	a.mailed(t, "ann@example.org", func() { again() })
	a.outboxStates(t, sent)
	second := a.mailed(t, "ann@example.org", func() { again() })
	a.outboxStates(t, sent+" "+store.MailSent)
	// held back by the address's limit, then by the account's
	for _, want := range []string{emailMailSent, emailMailLimited} {
		if got := again(); got.EmailMail != want {
			t.Errorf("again: %s, want %s", got.EmailMail, want)
		}
	}
	if rows := a.rows(t); len(rows) != 4 {
		t.Errorf("%d rows, want 4", len(rows))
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

// A waiting mail that a new one cancels counts for nothing in the address's
// limit: with one sent already, the mail that waits is replaced, not held.
func TestEmailResendReplacesTheWaitingMail(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.mailed(t, "ann@example.org", func() { a.own(t, "ann@example.org") })
	a.outboxStates(t, store.MailSent)
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	a.resend(t, emailMailSent)
	// the smarthost has refused it and paused the outbox: it waits again
	testkit.Eventually(t, "the outbox paused", func() bool { return a.mailLines(t) != "" && a.states(t) == store.MailSent+" "+store.MailQueued })
	a.resend(t, emailMailSent)
	a.outboxStates(t, store.MailSent+" "+store.MailCancelled+" "+store.MailQueued)
}

// unverifiedRig is the address rig with a mail that is never sent: the
// outbox holds what it admits.
type unverifiedRig struct {
	*addressRig
	n int
}

// account adds a user and returns its own request setting the address
// shared by all of them.
func (r *unverifiedRig) account(t *testing.T) func() {
	t.Helper()
	r.n++
	name := "u" + strconv.Itoa(r.n)
	key, _ := keyWithPassword(t, r.st, name, store.RoleViewer, name+"'s password 1")
	return func() {
		t.Helper()
		got := r.call(t, "PUT", ownRoute, key, `{"email":"x@example.org","current_password":"`+name+`'s password 1"}`, "")
		if got.status != 200 || got.EmailMail != emailMailSent {
			t.Errorf("%s: %d %s", name, got.status, got.text)
		}
	}
}

// admitted checks how many mails of the shared address the outbox took.
func (r *unverifiedRig) admitted(t *testing.T, what string, want int) {
	t.Helper()
	if rows := r.rows(t); len(rows) != want {
		t.Errorf("%s: %d mails admitted, want %d", what, len(rows), want)
	}
}

// Four accounts fill the address's share of a day; an account that mailed it
// nothing is still admitted once, up to eight; a ninth is held back and
// answered as sent all the same. The count stands after a restart.
func TestEmailLimitOfAnUnverifiedAddress(t *testing.T) {
	t.Parallel()
	a := &unverifiedRig{addressRig: startAddress(t)}
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	var sets []func()
	for range mailUnverifiedPerAddressCap {
		set := a.account(t)
		sets = append(sets, set)
		set()
	}
	a.admitted(t, "a first mail each", mailUnverifiedPerAddressCap)
	a.account(t)()
	a.admitted(t, "the ninth", mailUnverifiedPerAddressCap)
	a.clock.Add(24 * time.Hour)
	sets[0]()
	a.admitted(t, "a day later", mailUnverifiedPerAddressCap+1)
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
	// giving up the address that waits names it too
	a.own(t, "ann@example.org")
	if got := a.call(t, "PUT", ownRoute, a.annSession, `{"drop_pending":"ann@example.org","current_password":"`+annPassword+`"}`, ""); got.status != 200 {
		t.Fatalf("drop: %d %s", got.status, got.text)
	}
	if n := count(); n != 0 {
		t.Errorf("%d command rows with the address given up", n)
	}
	a.call(t, "PUT", ownRoute, a.annSession, `{"display_name":"Ann"}`, "")
	if n := count(); n != 1 {
		t.Errorf("%d command rows after a change of the name", n)
	}
}

// Opening a verification link says which address it confirms.
func TestEmailWriteWithTrailingBytesKeepsNoCommandRow(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	got := a.call(t, "PUT", ownRoute, a.annSession, `{"email":"ann@example.org","current_password":"`+annPassword+`"} x`, "")
	if got.status != 200 || got.EmailPending != "ann@example.org" {
		t.Fatalf("set: %d %s", got.status, got.text)
	}
	var n int
	if err := a.db(t).QueryRow(`SELECT count(*) FROM commands WHERE action = 'user.update'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d command rows of the write: %v", n, err)
	}
}

// Listing the users reads whether this server sends a link once, however
// many addresses wait.
func TestEmailListReadsTheMailSetupOnce(t *testing.T) {
	t.Parallel()
	var reads atomic.Int64
	a := startAddress(t, func(o *Options) { o.mailBlockedRead = func() { reads.Add(1) } })
	for _, u := range []store.User{a.ann, a.olga} {
		if _, err := a.st.SetEmail(t.Context(), u.ID, u.Name+"@example.org", a.clock.Now(), 0); err != nil {
			t.Fatal(err)
		}
	}
	before := reads.Load()
	if code, text := callAPI(t, a.ts, "GET", "/api/v1/users", "secret", ""); code != 200 || !strings.Contains(text, "ann@example.org") {
		t.Fatalf("list: %d %s", code, text)
	}
	if n := reads.Load() - before; n != 1 {
		t.Errorf("read %d times", n)
	}
}

// A provider's verified address is held to a person's form as one typed.
func TestEmailProviderAddressRule(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	ben := r.withProvider(t, "ben", store.RoleViewer)
	ben.signIn(t, "a@[127.0.0.1]")
	if got := ben.address(t); got != (store.UserEmail{}) {
		t.Errorf("taken: %+v", got)
	}
	ben.signIn(t, "ben@example.org")
	if got := ben.address(t).Verified(); got != "ben@example.org" {
		t.Errorf("a plain one: %q", got)
	}
}

// Neither the provider's account alone, for a user who has a factor, nor a
// limited session, for one whose role needs a factor it has not given, sets
// the address the provider vouches for.
func TestEmailProviderAddressNeedsTheFactor(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	for name, c := range map[string]struct {
		role   string
		factor bool
	}{
		"ben":  {store.RoleViewer, true},    // a factor, not asked at the provider
		"cora": {store.RoleOperator, false}, // none, and the role needs one
	} {
		u := r.withProvider(t, name, c.role)
		if c.factor {
			if _, err := r.st.SetFactor(t.Context(), u.user.ID, secondSecret, 0); err != nil {
				t.Fatal(err)
			}
		}
		u.signIn(t, name+"@example.org")
		if got := u.address(t); got != (store.UserEmail{}) {
			t.Errorf("%s: taken: %+v", name, got)
		}
	}
}

// providerUser is a user with an identity at a fake provider.
type providerUser struct {
	r    secondRig
	f    *fakeIdP
	user store.User
}

// withProvider adds the user name with an identity at a provider of its own.
func (r secondRig) withProvider(t *testing.T, name, role string) providerUser {
	t.Helper()
	u, err := r.st.AddUser(t.Context(), store.User{Name: name, Role: role}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	f := newFakeIdP(t)
	if _, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "idp-" + name, Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddSubjectIdentity(t.Context(), u.ID, "idp-"+name, "sub-"+name, 0); err != nil {
		t.Fatal(err)
	}
	return providerUser{r: r, f: f, user: u}
}

// signIn signs the user in through its provider, which vouches for address,
// and wants a session.
func (p providerUser) signIn(t *testing.T, address string) {
	t.Helper()
	run := p.f.signIn(t, p.r.ts, "idp-"+p.user.Name, map[string]any{"sub": "sub-" + p.user.Name, "email": address, "email_verified": true})
	if status, out := finish(t, p.r.ts, run); status != 200 || out["token"] == nil {
		t.Fatalf("%s: %d %v", p.user.Name, status, out)
	}
}

// address is what the store holds of the user's address.
func (p providerUser) address(t *testing.T) store.UserEmail {
	t.Helper()
	e, ok, err := p.r.st.UserEmail(t.Context(), p.user.ID)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	return e
}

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
		strings.Repeat("a", 65) + "@example.org", "a@0x7f.0x1", "a@ex%ample.org", "a@example.org/x", "a@exa_mple.org", "a@-example.org"} {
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

// A removal, one's own or a manager's, holds against the provider: its
// sign-in days later fills nothing, until an address is set again, which it
// then verifies.
func TestEmailRemovalHoldsAgainstTheProvider(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(outboxStart)
	r := limitedRig(t, func(o *Options) { o.AuthFailures, o.mailClock = 100, kitClock{clock} })
	r.withSecond(t, "olga", store.RoleOwner)
	olga, _, err := r.st.User(t.Context(), "olga")
	if err != nil {
		t.Fatal(err)
	}
	for name, remove := range map[string]func(p providerUser) (int, string){
		"ben": func(p providerUser) (int, string) { // the user's own
			return callAPI(t, r.ts, "PUT", ownRoute, r.session(t, p.user, false), `{"email":"","current_password":"`+secondPassword+`"}`)
		},
		"cora": func(p providerUser) (int, string) { // a manager's
			return callAPI(t, r.ts, "PUT", "/api/v1/users/cora", r.session(t, olga, true), `{"email":""}`)
		},
	} {
		p := r.withProvider(t, name, store.RoleViewer)
		address := name + "@example.org"
		p.signIn(t, address)
		if got := p.address(t).Verified(); got != address {
			t.Fatalf("%s: the first is not filled: %q", name, got)
		}
		if code, text := remove(p); code != 200 {
			t.Fatalf("%s: remove: %d %s", name, code, text)
		}
		clock.Add(8 * 24 * time.Hour)
		p.signIn(t, address)
		if e := p.address(t); e.Email != "" || e.Pending != "" {
			t.Errorf("%s: filled again: %+v", name, e)
		}
		if _, text := callAPI(t, r.ts, "GET", "/api/v1/audit", "secret", ""); strings.Contains(text, address) {
			t.Errorf("%s: an address in the audit: %s", name, text)
		}
		if _, err := r.st.SetEmail(t.Context(), p.user.ID, address, clock.Now(), 0); err != nil {
			t.Fatal(err)
		}
		p.signIn(t, address)
		if got := p.address(t).Verified(); got != address {
			t.Errorf("%s: set again and vouched for: %q", name, got)
		}
	}
}

// An address before that still gets notices is shown with its end, to who
// sees the address, until that end.
func TestEmailRemovedIsShownWithItsEnd(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(outboxStart)
	r := limitedRig(t, func(o *Options) { o.AuthFailures, o.mailClock = 100, kitClock{clock} })
	r.withSecond(t, "olga", store.RoleOwner)
	olga, _, err := r.st.User(t.Context(), "olga")
	if err != nil {
		t.Fatal(err)
	}
	p := r.withProvider(t, "ben", store.RoleViewer)
	p.signIn(t, "ben@example.org")
	if code, text := callAPI(t, r.ts, "PUT", ownRoute, r.session(t, p.user, false), `{"email":"","current_password":"`+secondPassword+`"}`); code != 200 ||
		!strings.Contains(text, `"email_kept": "ben@example.org"`) {
		t.Fatalf("remove: %d %s", code, text)
	}
	manager := r.session(t, olga, true)
	until := `"email_kept_until": "` + outboxStart.Add(7*24*time.Hour).UTC().Format(time.RFC3339) + `"`
	if code, text := callAPI(t, r.ts, "GET", "/api/v1/users/ben", manager, ""); code != 200 || !strings.Contains(text, until) {
		t.Errorf("the manager's view: %d %s, want %s", code, text, until)
	}
	clock.Add(7 * 24 * time.Hour)
	if _, text := callAPI(t, r.ts, "GET", "/api/v1/users/ben", manager, ""); strings.Contains(text, "email_kept") {
		t.Errorf("after its end: %s", text)
	}
}

// mailIdentityOf is the user's identity at the provider "idp", both made where
// missing: what a provider's address is taken through (store.ProviderEmail).
func mailIdentityOf(t *testing.T, st *store.Store, userID int64) int64 {
	t.Helper()
	ctx := t.Context()
	all, err := st.Identities(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) > 0 {
		return all[0].ID
	}
	if _, ok, err := st.Provider(ctx, "idp"); err != nil {
		t.Fatal(err)
	} else if !ok {
		if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "idp", Issuer: "https://idp.example.org", ClientID: "massimo", ClientSecret: "s3cret"}, 0); err != nil {
			t.Fatal(err)
		}
	}
	i, err := st.AddSubjectIdentity(ctx, userID, "idp", "sub-"+strconv.FormatInt(userID, 10), 0)
	if err != nil {
		t.Fatal(err)
	}
	return i.ID
}

// A sign-in records the identity the address came through, and unlinking it
// on the API removes the address where the request does not say.
func TestEmailProviderAddressGoesWithTheLink(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(outboxStart)
	r := limitedRig(t, func(o *Options) { o.AuthFailures, o.mailClock = 100, kitClock{clock} })
	p := r.withProvider(t, "ben", store.RoleViewer)
	p.signIn(t, "ben@example.org")
	e := p.address(t)
	if e.Identity == 0 || e.ChangedSince().IsZero() {
		t.Fatalf("filled: %+v", e)
	}
	if code, text := callAPI(t, r.ts, "DELETE", "/api/v1/users/ben/identities/"+strconv.FormatInt(e.Identity, 10), "secret", ""); code != 200 && code != 204 {
		t.Fatalf("unlink: %d %s", code, text)
	}
	if e := p.address(t); e.Email != "" || e.Old != "ben@example.org" || !e.Removed {
		t.Errorf("after the unlink: %+v", e)
	}
}

// "Drop the new address" names what it drops: a page that names one that
// waits no longer changes nothing.
func TestEmailDropPendingNamesIt(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(outboxStart)
	r := limitedRig(t, func(o *Options) { o.AuthFailures, o.mailClock = 100, kitClock{clock} })
	p := r.withProvider(t, "ben", store.RoleViewer)
	p.signIn(t, "ben@example.org")
	session := r.session(t, p.user, false)
	put := func(body string) (int, string) {
		return callAPI(t, r.ts, "PUT", ownRoute, session, `{`+body+`,"current_password":"`+secondPassword+`"}`)
	}
	if code, text := put(`"email":"new@example.org"`); code != 200 {
		t.Fatalf("set: %d %s", code, text)
	}
	for _, body := range []string{`"drop_pending":"old@example.org"`, `"drop_pending":""`} {
		if code, text := put(body); code != 409 || !strings.Contains(text, "email_pending_changed") {
			t.Errorf("%s: %d %s", body, code, text)
		}
	}
	if code, text := put(`"drop_pending":"new@example.org","email":"x@example.org"`); code != 400 || !strings.Contains(text, "email_alone") {
		t.Errorf("both: %d %s", code, text)
	}
	if e := p.address(t); e.Pending != "new@example.org" {
		t.Fatalf("after the refusals: %+v", e)
	}
	identity := p.address(t).Identity
	if code, text := put(`"drop_pending":"New@example.org"`); code != 200 {
		t.Fatalf("drop: %d %s", code, text)
	}
	if e := p.address(t); e.Pending != "" || e.Verified() != "ben@example.org" || e.Identity != identity || e.Removed {
		t.Errorf("dropped: %+v", e)
	}
	// the only address, never confirmed: its drop is a removal
	o := r.withProvider(t, "cora", store.RoleViewer)
	session = r.session(t, o.user, false)
	put(`"email":"cora@example.org"`)
	if code, text := put(`"drop_pending":"cora@example.org"`); code != 200 {
		t.Fatalf("drop the only one: %d %s", code, text)
	}
	if e := o.address(t); e.Pending != "" || !e.Removed {
		t.Errorf("the only one: %+v", e)
	}
}

// A confirmation of the address by another account lets every account mail
// it anew.
func TestEmailLimitStartsAnewAtAConfirmation(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	q := testMail("new")
	q.Kind = "test"
	fill := func() {
		t.Helper()
		for range mailUnverifiedPerAddress {
			a.add(t, q, mailQueued)
		}
		a.add(t, q, mailLimited)
	}
	fill()
	a.clock.Add(time.Minute)
	_, ben := keyWithPassword(t, a.st, "ben", store.RoleViewer, "ben's password 1")
	if took, err := a.st.ProviderEmail(t.Context(), ben.ID, mailIdentityOf(t, a.st, ben.ID), q.To, a.clock.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
	a.clock.Add(time.Minute)
	fill()
}
