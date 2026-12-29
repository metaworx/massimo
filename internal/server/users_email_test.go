// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A user's e-mail address and its verification (users_email.go; AP Mail
// v1.0, Block 6): who sets it and with what, what makes it the verified
// one, what the verification mail's limits hold, and who is shown it.

import (
	"encoding/json"
	"io"
	"mime/quotedprintable"
	netmail "net/mail"
	"net/netip"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
	"go.metaworx.ch/massimo/internal/totp"
)

const (
	annPassword  = "ann's password 1"
	olgaPassword = "olga's password 1"
	ownRoute     = "/api/v1/me/profile"
	ownVerify    = "/api/v1/me/profile/email/verify"
)

// addressRig is a server that mails through the fake smarthost, with a
// public address, the password's asks on, the viewer ann and the owner
// olga, each with a password, a session and an API key.
type addressRig struct {
	*outboxRig
	ann, olga               store.User
	annKey, annSession      string
	olgaKey, olgaSession    string
	askAt                   time.Time
	annPassword, olgaSecret string
}

func startAddress(t *testing.T, change ...func(*Options)) *addressRig {
	t.Helper()
	a := &addressRig{askAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	a.outboxRig = startOutbox(t, smtpfake.Options{}, func(o *Options) {
		o.PublicURL = linkPublic
		o.AuthFailures = 1000
		o.asksOff = false
		o.askClock = func() time.Time { return a.askAt }
		for _, c := range change {
			c(o)
		}
	})
	a.annKey, a.ann = keyWithPassword(t, a.st, "ann", store.RoleViewer, annPassword)
	a.olgaKey, a.olga = keyWithPassword(t, a.st, "olga", store.RoleOwner, olgaPassword)
	a.annSession, a.olgaSession = signedIn(t, a.st, "ann"), signedIn(t, a.st, "olga")
	return a
}

// roles adds the roles keys, a viewer with passwords, and clerk, a viewer
// with users.
func (a *addressRig) roles(t *testing.T) {
	t.Helper()
	viewer, ok, err := a.st.Role(t.Context(), store.RoleViewer)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	for key, more := range map[string]string{"keys": "passwords", "clerk": "users"} {
		caps := append(slices.Clone(viewer.Capabilities), more)
		if _, err := a.st.AddRole(t.Context(), store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
}

// emailAnswer is the answer of an address set or read.
type emailAnswer struct {
	status int
	text   string
	code   string

	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	EmailPending  string `json:"email_pending"`
	EmailMail     string `json:"email_mail"`
	May           struct {
		Email bool `json:"email"`
	} `json:"may"`
}

// call sends a request with a proof in ProofHeader where proof is not "".
func (a *addressRig) call(t *testing.T, method, path, bearer, body, proof string) emailAnswer {
	t.Helper()
	h := map[string]string{}
	if proof != "" {
		h[ProofHeader] = proof
	}
	resp, text := callWith(t, a.ts, method, path, bearer, body, h)
	out := emailAnswer{status: resp.StatusCode, text: text, code: answerCode(text)}
	json.Unmarshal([]byte(text), &out)
	return out
}

// own sets ann's own address with her password, from her session.
func (a *addressRig) own(t *testing.T, address string) emailAnswer {
	t.Helper()
	return a.call(t, "PUT", ownRoute, a.annSession, `{"email":"`+address+`","current_password":"`+annPassword+`"}`, "")
}

// mailed does what queues one mail, waits for the worker to send it, and
// returns the token of the link in the newest mail, which went to address.
func (a *addressRig) mailed(t *testing.T, address string, do func()) string {
	t.Helper()
	token, _ := a.linkMailed(t, address, do)
	return token
}

// linkMailed is mailed with the mail's text too. Security notices may go out
// beside it; they hold no link, so the mail with one is the only other kind.
func (a *addressRig) linkMailed(t *testing.T, address string, do func()) (token, text string) {
	t.Helper()
	before := len(a.fake.Messages())
	a.step(t, "a verification mail to "+address, do)
	// a change wakes the worker more than once: the mail itself is waited for,
	// and whatever else the change queued
	testkit.Eventually(t, "the mail to "+address, func() bool {
		a.s.notices.Wait()
		due, err := a.st.ReleaseDue(t.Context())
		if err != nil || len(due) > 0 {
			return false
		}
		for _, m := range a.rows(t) {
			if m.State == store.MailQueued || m.State == store.MailSending {
				return false
			}
		}
		return len(a.fake.Messages()) > before
	})
	links := 0
	for _, m := range a.fake.Messages()[before:] {
		body := mailBodyText(t, m)
		found := linkToken.FindStringSubmatch(body)
		if found == nil {
			continue
		}
		links++
		if len(m.To) != 1 || m.To[0] != address {
			t.Fatalf("a link to %v, want %s", m.To, address)
		}
		token, text = found[1], body
	}
	if links != 1 {
		t.Fatalf("%d mails with a link, want one, to %s", links, address)
	}
	return token, text
}

var linkToken = regexp.MustCompile(regexp.QuoteMeta(linkPublic) + `#mail=([A-Za-z0-9_-]+)`)

// keySession is a session made from the API key secret, as a phone's is.
func (a *addressRig) keySession(t *testing.T, secret string) string {
	t.Helper()
	key, ok, err := a.st.TokenByHash(t.Context(), store.HashToken(secret))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	return keySession(t, a.st, key.ID)
}

// mailBodyText is the text of a mail the fake smarthost took.
func mailBodyText(t *testing.T, m smtpfake.Message) string {
	t.Helper()
	msg, err := netmail.ReadMessage(strings.NewReader(m.Data))
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// redeem redeems a verification link with a bearer.
func (a *addressRig) redeem(t *testing.T, bearer, token string) (int, string) {
	t.Helper()
	code, text := callAPI(t, a.ts, "POST", redeemRoute, bearer, `{"token":"`+token+`","purpose":"verify"}`)
	return code, answerCode(text)
}

// stored are the addresses the store holds of a user.
func (a *addressRig) stored(t *testing.T, u store.User) store.UserEmail {
	t.Helper()
	e, ok, err := a.st.UserEmail(t.Context(), u.ID)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	return e
}

// verify sets ann's own address and redeems its link with her session.
func (a *addressRig) verify(t *testing.T, address string) {
	t.Helper()
	token := a.mailed(t, address, func() {
		if got := a.own(t, address); got.status != 200 || got.EmailMail != emailMailSent {
			t.Fatalf("set %s: %d %s", address, got.status, got.text)
		}
	})
	if code, why := a.redeem(t, a.annSession, token); code != 204 {
		t.Fatalf("redeem: %d %s", code, why)
	}
}

// An address set waits and its mail goes out; the link, redeemed with the
// user's own session, makes it the verified one. A change leaves the
// verified one the account's until the new one is verified, and then it gets
// notices for seven days more; so does a removed one.
func TestEmailSetVerifyChangeRemove(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	var got emailAnswer
	token := a.mailed(t, "ann@example.org", func() { got = a.own(t, " Ann@Example.org ") })
	if got.status != 200 || got.Email != "" || got.EmailVerified || got.EmailPending != "ann@example.org" || got.EmailMail != emailMailSent || !got.May.Email {
		t.Fatalf("set: %d %s", got.status, got.text)
	}
	body := mailBodyText(t, a.fake.Messages()[0])
	if !strings.Contains(body, "login name: ann\r\n") || strings.Count(body, "#mail=") != 1 {
		t.Errorf("the mail: %q", body)
	}
	if e := a.stored(t, a.ann); e.Verified() != "" || e.InEffect(a.clock.Now()) != "" {
		t.Errorf("verified before its link: %+v", e)
	}
	if code, why := a.redeem(t, a.annSession, token); code != 204 {
		t.Fatalf("redeem: %d %s", code, why)
	}
	if code, why := a.redeem(t, a.annSession, token); code != 404 || why != "mail_link_gone" {
		t.Errorf("a second redeem: %d %s", code, why)
	}
	got = a.call(t, "GET", ownRoute, a.annSession, "", "")
	if got.Email != "ann@example.org" || !got.EmailVerified || got.EmailPending != "" {
		t.Fatalf("verified: %s", got.text)
	}

	// a change: the verified one stays until the new one is verified
	a.advance(t, time.Hour)
	token = a.mailed(t, "new@example.org", func() { got = a.own(t, "new@example.org") })
	if got.Email != "ann@example.org" || !got.EmailVerified || got.EmailPending != "new@example.org" {
		t.Fatalf("changed: %s", got.text)
	}
	if e := a.stored(t, a.ann); e.InEffect(a.clock.Now()) != "ann@example.org" || e.Receiving("new@example.org", a.clock.Now()) {
		t.Errorf("while the new one waits: %+v", e)
	}
	if code, why := a.redeem(t, a.annSession, token); code != 204 {
		t.Fatalf("redeem of the new one: %d %s", code, why)
	}
	changed := a.clock.Now()
	e := a.stored(t, a.ann)
	if e.Verified() != "new@example.org" || e.Old != "ann@example.org" || !e.ChangedSince().Equal(changed) {
		t.Fatalf("the new one verified: %+v", e)
	}
	a.advance(t, 7*24*time.Hour-time.Second)
	if got := a.stored(t, a.ann).Receives(a.clock.Now()); len(got) != 2 || got[1] != "ann@example.org" {
		t.Errorf("notices within seven days go to %v", got)
	}
	a.advance(t, time.Second)
	a.put(t, `{"on":true}`) // wakes the worker, which forgets what has ended
	// an earlier wake's pass may answer the wait of put: the prune is waited for
	testkit.Eventually(t, "the worker's prune of the address before", func() bool { return a.stored(t, a.ann).Old == "" })
	if got := a.stored(t, a.ann).Receives(a.clock.Now()); len(got) != 1 {
		t.Errorf("notices after seven days go to %v", got)
	}

	// a removal: notices for seven days more, the account no address
	got = a.own(t, "")
	if got.status != 200 || got.Email != "" || got.EmailVerified || got.EmailPending != "" || got.EmailMail != "" {
		t.Fatalf("removed: %d %s", got.status, got.text)
	}
	removed := a.clock.Now()
	e = a.stored(t, a.ann)
	if e.InEffect(removed) != "" || !slices.Equal(e.Receives(removed), []string{"new@example.org"}) || len(e.Receives(removed.Add(7*24*time.Hour))) != 0 {
		t.Errorf("after the removal: %+v", e)
	}
}

// One's own address is set and removed only with the current password or a
// proof of it: never on a session's mark, however fresh, and whatever the
// user holds.
func TestEmailOwnNeedsPasswordNotAMark(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	// a session the password was just entered on
	marked := passwordSignIn(t, a.ts, "ann", annPassword)
	if got := a.call(t, "PUT", ownRoute, marked, `{"display_name":"Ann"}`, ""); got.status != 200 {
		t.Fatalf("the marked session: %d %s", got.status, got.text)
	}
	ownerMarked := passwordSignIn(t, a.ts, "olga", olgaPassword)
	for what, c := range map[string]struct{ path, bearer, body string }{
		"a fresh mark":               {ownRoute, marked, `{"email":"ann@example.org"}`},
		"a fresh mark, a removal":    {ownRoute, marked, `{"email":""}`},
		"a fresh mark, by the name":  {"/api/v1/users/ann", marked, `{"email":"ann@example.org"}`},
		"an owner's fresh mark":      {ownRoute, ownerMarked, `{"email":"olga@example.org"}`},
		"an owner's, by the name":    {"/api/v1/users/olga", ownerMarked, `{"email":"olga@example.org"}`},
		"an API key without a proof": {ownRoute, a.annKey, `{"email":"ann@example.org"}`},
	} {
		if got := a.call(t, "PUT", c.path, c.bearer, c.body, ""); got.status != 403 || got.code != "password_needed" {
			t.Errorf("%s: %d %s", what, got.status, got.text)
		}
	}
	if got := a.call(t, "PUT", ownRoute, marked, `{"email":"ann@example.org","current_password":"wrong password 1"}`, ""); got.status != 403 || got.code != "password_current_wrong" {
		t.Errorf("a wrong password: %d %s", got.status, got.text)
	}
	if got := a.call(t, "PUT", ownRoute, marked, `{"email":"ann@example.org","proof":"made-up"}`, ""); got.status != 403 || got.code != "password_proof_wrong" {
		t.Errorf("a made-up proof: %d %s", got.status, got.text)
	}
	if got := a.call(t, "PUT", ownRoute, marked, `{"email":"ann@example.org"}`, proofFor(t, a.s, a.olga.ID)); got.status != 403 || got.code != "password_proof_wrong" {
		t.Errorf("another user's proof: %d %s", got.status, got.text)
	}
	if e := a.stored(t, a.ann); e != (store.UserEmail{}) {
		t.Fatalf("written unproved: %+v", e)
	}
	if e := a.stored(t, a.olga); e != (store.UserEmail{}) {
		t.Fatalf("the owner's written unproved: %+v", e)
	}
	// the three proofs that pass: the password, a proof in the body, one in the header
	for what, c := range map[string]struct{ body, proof string }{
		"the current password":  {`{"email":"one@example.org","current_password":"` + annPassword + `"}`, ""},
		"a proof in the body":   {`{"email":"two@example.org","proof":"` + proofFor(t, a.s, a.ann.ID) + `"}`, ""},
		"a proof in the header": {`{"email":"three@example.org"}`, proofFor(t, a.s, a.ann.ID)},
	} {
		if got := a.call(t, "PUT", ownRoute, a.annKey, c.body, c.proof); got.status != 200 || got.EmailPending == "" {
			t.Errorf("%s: %d %s", what, got.status, got.text)
		}
	}
	// the address goes alone, and is one plain address
	for what, c := range map[string]struct{ body, code string }{
		"with a display name": {`{"email":"x@example.org","display_name":"Ann","current_password":"` + annPassword + `"}`, "email_alone"},
		"with a password":     {`{"email":"x@example.org","password":"a new password 12","current_password":"` + annPassword + `"}`, "email_alone"},
		"a name beside it":    {`{"email":"Ann <x@example.org>","current_password":"` + annPassword + `"}`, "mail_address_bad"},
		"no ASCII":            {`{"email":"änn@example.org","current_password":"` + annPassword + `"}`, "mail_address_bad"},
	} {
		if got := a.call(t, "PUT", ownRoute, a.annSession, c.body, ""); got.status != 400 || got.code != c.code {
			t.Errorf("%s: %d %s", what, got.status, got.text)
		}
	}
	// a code's life is refused beside an address too, never ignored
	if got := a.call(t, "PUT", "/api/v1/users/ann", a.annSession, `{"email":"x@example.org","life":3600,"current_password":"`+annPassword+`"}`, ""); got.status != 400 || !strings.Contains(got.text, "life goes with") {
		t.Errorf("with a life: %d %s", got.status, got.text)
	}
	// a user without a password has none to give
	_, keyed := keyWithPassword(t, a.st, "kay", store.RoleViewer, "")
	if got := a.call(t, "PUT", ownRoute, signedIn(t, a.st, keyed.Name), `{"email":"kay@example.org"}`, ""); got.status != 403 || got.code != "email_needs_password" {
		t.Errorf("a user without a password: %d %s", got.status, got.text)
	}
}

// A user with a second factor gives its code beside the password, and a
// session that has not given the factor it needs sets no address.
func TestEmailFactorUserNeedsCode(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	if _, err := a.st.SetFactor(t.Context(), a.ann.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	body := func(more string) string {
		return `{"email":"ann@example.org","current_password":"` + annPassword + `"` + more + `}`
	}
	if got := a.call(t, "PUT", ownRoute, a.annSession, body(""), ""); got.status != 403 || got.code != "2fa_code_needed" {
		t.Errorf("without the code: %d %s", got.status, got.text)
	}
	if got := a.call(t, "PUT", ownRoute, a.annSession, body(`,"code":"000000"`), ""); got.status != 403 || got.code != "2fa_code_wrong" {
		t.Errorf("a wrong code: %d %s", got.status, got.text)
	}
	// a proof given without the factor's code proves the password alone
	if got := a.call(t, "PUT", ownRoute, a.annSession, `{"email":"ann@example.org"}`, proofFor(t, a.s, a.ann.ID)); got.status != 403 || got.code != "2fa_code_needed" {
		t.Errorf("a proof without the code: %d %s", got.status, got.text)
	}
	if e := a.stored(t, a.ann); e != (store.UserEmail{}) {
		t.Fatalf("written without the code: %+v", e)
	}
	code := totp.Code(secondSecret, totp.Step(a.askAt))
	if got := a.call(t, "PUT", ownRoute, a.annSession, body(`,"code":"`+code+`"`), ""); got.status != 200 || got.EmailPending != "ann@example.org" {
		t.Errorf("with the code: %d %s", got.status, got.text)
	}
}

// A limited session, which has not given the second factor its user needs,
// sets no address, the password given or not.
func TestEmailLimitedSession(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	olga, _ := r.withSecond(t, "olga", store.RoleOperator)
	body := `{"email":"olga@example.org","current_password":"` + secondPassword + `","code":"` + r.code(0) + `"}`
	r.wantCode(t, "a limited session", "PUT", ownRoute, r.session(t, olga, false), body, 403, "2fa_full_session")
	if e, _, err := r.st.UserEmail(t.Context(), olga.ID); err != nil || e != (store.UserEmail{}) {
		t.Errorf("written from a limited session: %+v %v", e, err)
	}
	r.wantCode(t, "the full session", "PUT", ownRoute, r.session(t, olga, true), body, 200, "")
}

// A verification link does nothing without its user's own session: none,
// another user's, the setter's, an API key. A link of an address that no
// longer waits is gone.
func TestEmailVerifyNeedsOwnSession(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	var token string
	token = a.mailed(t, "ann@example.org", func() {
		// set by the owner, who is asked for the password
		if got := a.call(t, "PUT", "/api/v1/users/ann", a.olgaSession, `{"email":"ann@example.org"}`, proofFor(t, a.s, a.olga.ID)); got.status != 200 {
			t.Fatalf("the owner's set: %d %s", got.status, got.text)
		}
	})
	for what, bearer := range map[string]string{"no session": "", "the setter's": a.olgaSession, "an API key": a.annKey, "the setter's key": a.olgaKey, "a key's session": a.keySession(t, a.annKey)} {
		if code, why := a.redeem(t, bearer, token); code != 403 || why != "mail_link_sign_in" {
			t.Errorf("%s: %d %s", what, code, why)
		}
	}
	if e := a.stored(t, a.ann); e.Verified() != "" || e.Pending != "ann@example.org" {
		t.Fatalf("verified without ann's session: %+v", e)
	}
	// the address changed: the link of the one before is gone, in the same write
	next := a.mailed(t, "next@example.org", func() { a.own(t, "next@example.org") })
	if code, why := a.redeem(t, a.annSession, token); code != 404 || why != "mail_link_gone" {
		t.Errorf("the link of the address before: %d %s", code, why)
	}
	if code, why := a.redeem(t, a.annSession, next); code != 204 {
		t.Errorf("ann's own session: %d %s", code, why)
	}
	if e := a.stored(t, a.ann); e.Verified() != "next@example.org" {
		t.Errorf("after ann's redeem: %+v", e)
	}
}

// The mail is sent again with a new link in place of the one before; an
// address set and a mail sent again count together, 3 an hour and 6 a day
// for the account.
func TestEmailResendAndLimits(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	if got := a.call(t, "POST", ownVerify, a.annSession, "", ""); got.status != 409 || got.code != "email_none_pending" {
		t.Errorf("nothing waits: %d %s", got.status, got.text)
	}
	a.otherMailsTwice(t, "ann@example.org")
	first := a.mailed(t, "ann@example.org", func() { a.own(t, "ann@example.org") })
	second := a.mailed(t, "ann@example.org", func() {
		if got := a.call(t, "POST", ownVerify, a.annSession, "", ""); got.status != 200 || got.EmailMail != emailMailSent {
			t.Fatalf("again: %d %s", got.status, got.text)
		}
	})
	// the third of the hour is the account's last; the recipient's own limit
	// of an unverified address has held its mail back, which the answer does
	// not tell
	before := len(a.fake.Messages())
	if got := a.call(t, "POST", ownVerify, a.annSession, "", ""); got.status != 200 || got.EmailMail != emailMailSent {
		t.Errorf("the third: %d %s", got.status, got.text)
	}
	if got := a.call(t, "POST", ownVerify, a.annSession, "", ""); got.status != 429 || got.code != "email_verify_limit" {
		t.Errorf("the fourth of the hour: %d %s", got.status, got.text)
	}
	// an address set over the limit is saved, and says that no mail went
	if got := a.own(t, "other@example.org"); got.status != 200 || got.EmailPending != "other@example.org" || got.EmailMail != emailMailLimited {
		t.Errorf("set over the limit: %d %s", got.status, got.text)
	}
	if n := len(a.fake.Messages()); n != before {
		t.Errorf("%d mails past the limits", n-before)
	}
	for _, token := range []string{first, second} {
		if code, why := a.redeem(t, a.annSession, token); code != 404 || why != "mail_link_gone" {
			t.Errorf("a link of the address before: %d %s", code, why)
		}
	}
	// the next hour has room for three more, which fill the day's six
	a.advance(t, time.Hour)
	a.mailed(t, "other@example.org", func() { a.call(t, "POST", ownVerify, a.annSession, "", "") })
	for range 2 {
		if got := a.call(t, "POST", ownVerify, a.annSession, "", ""); got.status != 200 {
			t.Errorf("the next hour: %d %s", got.status, got.text)
		}
	}
	a.advance(t, time.Hour)
	if got := a.call(t, "POST", ownVerify, a.annSession, "", ""); got.status != 429 || got.code != "email_verify_limit" {
		t.Errorf("the seventh of the day: %d %s", got.status, got.text)
	}
	a.advance(t, 23*time.Hour)
	if got := a.call(t, "POST", ownVerify, a.annSession, "", ""); got.status != 200 {
		t.Errorf("a day later: %d %s", got.status, got.text)
	}
	// the owner's mail for ann counts into ann's account
	if got := a.call(t, "POST", "/api/v1/users/ann/email/verify", a.olgaSession, "", ""); got.status != 200 {
		t.Errorf("the owner's: %d %s", got.status, got.text)
	}
	if got := a.call(t, "POST", "/api/v1/users/ann/email/verify", a.olgaSession, "", ""); got.status != 200 {
		t.Errorf("the owner's second: %d %s", got.status, got.text)
	}
	if got := a.call(t, "POST", "/api/v1/users/ann/email/verify", a.olgaSession, "", ""); got.status != 429 {
		t.Errorf("the owner's, over ann's hour: %d %s", got.status, got.text)
	}
}

// The verification mail sent again takes no link away: the one mailed before
// confirms the address still, and using one voids the other.
func TestEmailResendKeepsTheLinkBefore(t *testing.T) {
	t.Parallel()
	for name, use := range map[string]int{"the one before": 0, "the newer one": 1} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := startAddress(t)
			first := a.mailed(t, "ann@example.org", func() { a.own(t, "ann@example.org") })
			second := a.mailed(t, "ann@example.org", func() { a.call(t, "POST", ownVerify, a.annSession, "", "") })
			links := []string{first, second}
			if code, why := a.redeem(t, a.annSession, links[use]); code != 204 {
				t.Fatalf("redeem: %d %s", code, why)
			}
			if code, why := a.redeem(t, a.annSession, links[1-use]); code != 404 || why != "mail_link_gone" {
				t.Errorf("the other: %d %s", code, why)
			}
		})
	}
}

// While mail is off or the server has no public address the address is
// saved, pending, and the answer says why no mail went; the mail is sent
// once that is put right.
func TestEmailSavedWhileMailOff(t *testing.T) {
	t.Parallel()
	t.Run("mail off", func(t *testing.T) {
		t.Parallel()
		a := startAddress(t)
		a.put(t, `{"on":false}`)
		got := a.own(t, "ann@example.org")
		if got.status != 200 || got.EmailPending != "ann@example.org" || got.EmailMail != emailMailOff {
			t.Fatalf("set: %d %s", got.status, got.text)
		}
		if got := a.call(t, "POST", ownVerify, a.annSession, "", ""); got.status != 200 || got.EmailMail != emailMailOff {
			t.Errorf("again: %d %s", got.status, got.text)
		}
		if rows := a.rows(t); len(rows) != 0 {
			t.Errorf("queued: %+v", rows)
		}
		a.put(t, `{"on":true}`)
		token := a.mailed(t, "ann@example.org", func() { a.call(t, "POST", ownVerify, a.annSession, "", "") })
		if code, why := a.redeem(t, a.annSession, token); code != 204 {
			t.Errorf("redeem: %d %s", code, why)
		}
	})
	t.Run("no public address", func(t *testing.T) {
		t.Parallel()
		a := startAddress(t, func(o *Options) { o.PublicURL = "" })
		got := a.own(t, "ann@example.org")
		if got.status != 200 || got.EmailPending != "ann@example.org" || got.EmailMail != emailMailNoURL {
			t.Fatalf("set: %d %s", got.status, got.text)
		}
		if rows := a.rows(t); len(rows) != 0 {
			t.Errorf("queued: %+v", rows)
		}
	})
}

// Who may set another user's address: whoever may set that user's password,
// asked for its own password, and nobody else (D19-A).
func TestEmailWhoMaySet(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.roles(t)
	kimKey, kim := keyWithPassword(t, a.st, "kim", "keys", "kim's password 1")
	_, cleo := keyWithPassword(t, a.st, "cleo", "clerk", "cleo's password 1")
	bobKey, _ := keyWithPassword(t, a.st, "bob", store.RoleViewer, "bob's password 1")
	kimSession, cleoSession := signedIn(t, a.st, "kim"), signedIn(t, a.st, "cleo")
	set := func(bearer, name, proof string) emailAnswer {
		return a.call(t, "PUT", "/api/v1/users/"+name, bearer, `{"email":"`+name+`@example.org"}`, proof)
	}
	for _, c := range []struct {
		what, bearer, name string
		by                 store.User
		status             int
		code               string
	}{
		{"the owner, a viewer", a.olgaSession, "ann", a.olga, 200, ""},
		{"a holder of passwords, a viewer", kimSession, "ann", kim, 200, ""},
		{"a holder of passwords by its key", kimKey, "ann", kim, 200, ""},
		{"a holder of users, a viewer", cleoSession, "ann", cleo, 200, ""},
		{"a holder of passwords, the owner", kimSession, "olga", kim, 403, ""},
		{"a holder of users, a role beyond its own", cleoSession, "kim", cleo, 403, "role_beyond_yours"},
	} {
		// asked first, whatever the caller holds
		if got := set(c.bearer, c.name, ""); got.status != 403 || c.status == 200 && got.code != "password_needed" {
			t.Errorf("%s, unasked: %d %s", c.what, got.status, got.text)
		}
		if got := set(c.bearer, c.name, proofFor(t, a.s, c.by.ID)); got.status != c.status || c.code != "" && got.code != c.code {
			t.Errorf("%s: %d %s, want %d %s", c.what, got.status, got.text, c.status, c.code)
		}
	}
	// a viewer sets nobody's but its own, and learns of no other
	if got := set(bobKey, "ann", ""); got.status != 403 || got.code == "password_needed" {
		t.Errorf("a viewer, another's: %d %s", got.status, got.text)
	}
	if got := a.call(t, "POST", "/api/v1/users/ann/email/verify", bobKey, "", ""); got.status != 403 {
		t.Errorf("a viewer's mail for another: %d %s", got.status, got.text)
	}
	// the password of one's own goes with one's own address alone
	if got := a.call(t, "PUT", "/api/v1/users/ann", a.olgaSession, `{"email":"x@example.org","current_password":"`+olgaPassword+`"}`, ""); got.status != 400 {
		t.Errorf("current_password for another's: %d %s", got.status, got.text)
	}
	// set by another, the address waits: only ann's own session verifies it
	if e := a.stored(t, a.ann); e.Pending != "ann@example.org" || e.Verified() != "" {
		t.Errorf("ann's, set by others: %+v", e)
	}
	if e := a.stored(t, a.olga); e != (store.UserEmail{}) {
		t.Errorf("the owner's, set by a holder of passwords: %+v", e)
	}
}

// A key switched to manage users sets other users' passwords unasked, and
// no address: an address is asked as a change that gives (D19-A).
func TestEmailNeverThroughASwitchedKey(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	ctx := t.Context()
	_, key, err := a.st.AddKey(ctx, a.olga.ID, store.KeyOptions{Label: "switched",
		AllowedFrom: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}, ManagesUsers: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := a.call(t, "PUT", "/api/v1/users/ann", key, `{"password":"a new password 12"}`, ""); got.status != 200 {
		t.Fatalf("the switch itself: %d %s", got.status, got.text)
	}
	if got := a.call(t, "PUT", "/api/v1/users/ann", key, `{"email":"ann@example.org"}`, ""); got.status != 403 || got.code != "password_needed" {
		t.Errorf("an address through the switch: %d %s", got.status, got.text)
	}
}

// A scoped principal sets and learns no address but its own.
func TestEmailScopedPrincipal(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	ctx := t.Context()
	now := m.clock.Now()
	for _, u := range []store.User{m.dave, m.mia} {
		if _, err := m.st.SetEmail(ctx, u.ID, u.Name+"@example.org", now, 0); err != nil {
			t.Fatal(err)
		}
	}
	code, text := callAPI(t, m.ts, "GET", "/api/v1/users", m.miaSession, "")
	if code != 200 || !strings.Contains(text, `"dave"`) || strings.Contains(text, "dave@example.org") {
		t.Errorf("the maker's list: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "GET", "/api/v1/users/dave", m.miaSession, ""); code != 200 || strings.Contains(text, "@example.org") {
		t.Errorf("the maker's guest: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/dave", m.miaSession, `{"email":"other@example.org"}`); code != 403 {
		t.Errorf("the maker sets its guest's: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users/dave/email/verify", m.miaSession, ""); code != 403 {
		t.Errorf("the maker mails its guest's: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "GET", ownRoute, m.miaSession, ""); code != 200 || !strings.Contains(text, `"email_pending": "mia@example.org"`) {
		t.Errorf("the maker's own: %d %s", code, text)
	}
	if e, _, err := m.st.UserEmail(ctx, m.dave.ID); err != nil || e.Pending != "dave@example.org" {
		t.Errorf("dave's: %+v %v", e, err)
	}
}

// The address is shown to the user itself and to who may set it, and to
// nobody else: a holder of users sees every user, and the address of those
// alone whose password it may set.
func TestEmailShownToWhoMaySetAlone(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	ctx := t.Context()
	a.roles(t)
	keyWithPassword(t, a.st, "kim", "keys", "kim's password 1")
	cleoKey, _ := keyWithPassword(t, a.st, "cleo", "clerk", "cleo's password 1")
	bobKey, _ := keyWithPassword(t, a.st, "bob", store.RoleViewer, "bob's password 1")
	now := a.clock.Now()
	for _, name := range []string{"ann", "olga", "kim"} {
		u, _, err := a.st.User(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := a.st.SetEmail(ctx, u.ID, name+"@example.org", now, 0); err != nil {
			t.Fatal(err)
		}
	}
	list := func(bearer string) map[string]emailAnswer {
		code, text := callAPI(t, a.ts, "GET", "/api/v1/users", bearer, "")
		var users []struct {
			Name string `json:"name"`
			emailAnswer
		}
		if code != 200 || json.Unmarshal([]byte(text), &users) != nil {
			t.Fatalf("the list: %d %s", code, text)
		}
		out := map[string]emailAnswer{}
		for _, u := range users {
			out[u.Name] = u.emailAnswer
		}
		return out
	}
	seen := list(cleoKey)
	if got := seen["ann"]; got.EmailPending != "ann@example.org" || !got.May.Email {
		t.Errorf("a holder of users, a viewer's: %+v", got)
	}
	for _, name := range []string{"olga", "kim"} {
		if got, ok := seen[name]; !ok || got.EmailPending != "" || got.May.Email {
			t.Errorf("a holder of users, the address of %s, whom it does not outrank: %+v", name, got)
		}
		if code, text := callAPI(t, a.ts, "GET", "/api/v1/users/"+name, cleoKey, ""); code != 200 || strings.Contains(text, "@example.org") {
			t.Errorf("%s as a holder of users reads it: %d %s", name, code, text)
		}
	}
	if seen = list(a.olgaKey); seen["ann"].EmailPending != "ann@example.org" || seen["olga"].EmailPending != "olga@example.org" {
		t.Errorf("the owner's list: %+v", seen)
	}
	// a viewer reads no list, and no route names another's address to it
	for _, path := range []string{"/api/v1/users", "/api/v1/users/ann", "/api/v1/me", "/api/v1/audit"} {
		if _, text := callAPI(t, a.ts, "GET", path, bobKey, ""); strings.Contains(text, "@example.org") {
			t.Errorf("%s names an address to a viewer: %s", path, text)
		}
	}
}

// No address is in an audit row, a command row or a line of the log: the
// rows say that one waits, the log shows it masked.
func TestEmailInNoAuditRowOrLogLine(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.verify(t, "ann.private@example.org")
	a.mailed(t, "second.private@example.org", func() {
		if got := a.call(t, "PUT", "/api/v1/users/ann", a.olgaSession, `{"email":"second.private@example.org"}`, proofFor(t, a.s, a.olga.ID)); got.status != 200 {
			t.Fatalf("the owner's set: %d %s", got.status, got.text)
		}
	})
	a.call(t, "POST", ownVerify, a.annSession, "", "")
	a.call(t, "PUT", ownRoute, a.annSession, `{"email":"refused.private@example.org","current_password":"wrong password 1"}`, "")
	a.own(t, "")
	code, text := callAPI(t, a.ts, "GET", "/api/v1/audit", "secret", "")
	if code != 200 || !strings.Contains(text, "user.update") || !strings.Contains(text, "user.email.verify") {
		t.Fatalf("audit: %d %s", code, text)
	}
	if strings.Contains(text, "private@") {
		t.Errorf("an address in the audit: %s", text)
	}
	db := a.db(t)
	for _, q := range []string{`SELECT coalesce(group_concat(detail, ' '), '') FROM audit`, `SELECT coalesce(group_concat(request || ' ' || result, ' '), '') FROM commands`,
		`SELECT coalesce(group_concat(data, ' '), '') FROM log`} {
		var all string
		if err := db.QueryRow(q).Scan(&all); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(all, "private@") {
			t.Errorf("an address by %q: %s", q, all)
		}
	}
	masked, change := false, false
	for _, rec := range a.log.Since(0, func(testkit.Record) bool { return true }) {
		if strings.Contains(rec.Line, "private@") {
			t.Errorf("an address in the log: %s", rec.Line)
		}
		masked = masked || strings.Contains(rec.Line, "a***@example.org")
		change = change || strings.Contains(rec.Line, "email_pending")
	}
	if !masked || !change {
		t.Errorf("the log: the address masked %v, the change line of what waits %v", masked, change)
	}
}

// No address of any state is in a command row or an audit row: the answers
// of a change and of a resend, the address given up, and the address a
// provider account is assigned by.
func TestEmailOfEveryStateInNoRow(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.verify(t, "old.private@example.org")
	a.verify(t, "new.private@example.org")
	a.askAt = a.askAt.Add(2 * time.Hour)
	a.clock.Add(2 * time.Hour)
	if got := a.own(t, "third.private@example.org"); got.status != 200 {
		t.Fatalf("set: %d %s", got.status, got.text)
	}
	// each answers with the address in effect, the one kept and the one
	// that waits
	for _, c := range [][3]string{
		{"PUT", ownRoute, `{"display_name":"Ann"}`},
		{"PUT", "/api/v1/users/ann", `{"display_name":"Ann B"}`},
		{"POST", ownVerify, ""},
		{"POST", "/api/v1/users/ann/email/verify", ""},
		{"PUT", ownRoute, `{"drop_pending":"no.private@example.org","current_password":"` + annPassword + `"}`},
		{"PUT", ownRoute, `{"drop_pending":"third.private@example.org","current_password":"` + annPassword + `"}`},
		{"POST", "/api/v1/users", `{"name":"zed","drop_pending":"zed.private@example.org"}`},
	} {
		key, proof := a.annSession, ""
		if strings.HasPrefix(c[1], "/api/v1/users") {
			key, proof = a.olgaSession, proofFor(t, a.s, a.olga.ID)
		}
		got := a.call(t, c[0], c[1], key, c[2], proof)
		if strings.Contains(c[2], "display_name") && !(strings.Contains(got.text, "old.private@") && strings.Contains(got.text, "third.private@")) {
			t.Fatalf("%s %s: the answer lacks an address: %s", c[0], c[1], got.text)
		}
	}
	if _, err := a.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Name: "Cloud", Issuer: "https://idp.example.com", ClientID: "massimo"}, 0); err != nil {
		t.Fatal(err)
	}
	added := a.call(t, "POST", "/api/v1/users/ann/identities", a.olgaSession, `{"provider":"cloud","email":"assigned.private@example.org"}`, proofFor(t, a.s, a.olga.ID))
	var identity struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(added.text), &identity); err != nil || added.status != 201 {
		t.Fatalf("assign: %d %s", added.status, added.text)
	}
	one := "/api/v1/users/ann/identities/" + strconv.FormatInt(identity.ID, 10)
	if got := a.call(t, "PUT", one, a.olgaSession, `{"email":"changed.private@example.org"}`, proofFor(t, a.s, a.olga.ID)); got.status != 200 {
		t.Fatalf("change: %d %s", got.status, got.text)
	}
	// refused writes name the address neither: its refusal is in the audit
	own := "/api/v1/me/profile/identities"
	for _, c := range []struct {
		method, path, body string
		status             int
	}{
		{"POST", own, `{"provider":"cloud","email":"mine.private@example.org"}`, 201},
		{"POST", "/api/v1/users/ann/identities", `{"provider":"cloud","email":"changed.private@example.org"}`, 409},
		{"POST", own, `{"provider":"cloud","email":"mine.private@example.org"}`, 409},
		{"PUT", one, `{"email":"mine.private@example.org"}`, 409},
		{"POST", "/api/v1/users/ann/identities", `{"provider":"cloud","email":"bad.private@"}`, 400},
		{"POST", own, `{"provider":"cloud","email":"bad.private@"}`, 400},
		{"PUT", one, `{"email":"bad.private@"}`, 400},
	} {
		if got := a.call(t, c.method, c.path, a.olgaSession, c.body, proofFor(t, a.s, a.olga.ID)); got.status != c.status || c.status >= 400 && strings.Contains(got.text, "private@") {
			t.Errorf("%s %s %s: %d %s", c.method, c.path, c.body, got.status, got.text)
		}
	}
	a.noAddressKept(t, "private@")
}

// noAddressKept fails where mark is in an audit row, a command row or the
// log's table or lines.
func (a *addressRig) noAddressKept(t *testing.T, mark string) {
	t.Helper()
	db := a.db(t)
	for _, q := range []string{`SELECT coalesce(group_concat(detail, ' '), '') FROM audit`, `SELECT coalesce(group_concat(request || ' ' || coalesce(result, ''), ' '), '') FROM commands`,
		`SELECT coalesce(group_concat(data, ' '), '') FROM log`} {
		var all string
		if err := db.QueryRow(q).Scan(&all); err != nil {
			t.Fatal(err)
		}
		if i := strings.Index(all, mark); i >= 0 {
			t.Errorf("an address by %q: …%s…", q, all[max(0, i-200):min(len(all), i+80)])
		}
	}
	for _, rec := range a.log.Since(0, func(testkit.Record) bool { return true }) {
		if strings.Contains(rec.Line, mark) {
			t.Errorf("an address in the log: %s", rec.Line)
		}
	}
}

// Every field of a user's answer that names an address is one its command
// row leaves out.
func TestUserAnswerAddressesAreSecret(t *testing.T) {
	t.Parallel()
	for f := range reflect.TypeFor[userView]().Fields() {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if !strings.HasPrefix(name, "email") || name == "email_verified" {
			continue
		}
		if !slices.Contains(userAddressFields, name) {
			t.Errorf("%s is kept by a command row", name)
		}
	}
}

// An address that is not verified receives its verification mail and
// nothing else, at most two a day of one account; the answer of a set is
// the same whether or not another account has the address.
func TestEmailUnverifiedGetsItsVerificationOnly(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	// none is sent: the outbox waits for the smarthost
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	var answers []string
	for _, name := range []string{"ann", "bob", "cleo"} {
		key := a.annKey
		password := annPassword
		if name != "ann" {
			password = name + "'s password 1"
			key, _ = keyWithPassword(t, a.st, name, store.RoleViewer, password)
		}
		got := a.call(t, "PUT", ownRoute, key, `{"email":"Shared@Example.org","current_password":"`+password+`"}`, "")
		if got.status != 200 || got.EmailMail != emailMailSent || got.EmailPending != "shared@example.org" {
			t.Fatalf("%s: %d %s", name, got.status, got.text)
		}
		// the answer but for the user's own fields
		answers = append(answers, got.EmailPending+" "+got.EmailMail+" "+got.Email)
	}
	if answers[0] != answers[1] || answers[1] != answers[2] {
		t.Errorf("the answers differ: %q", answers)
	}
	rows := a.rows(t)
	// one of each account, within the bound over all of them
	if len(rows) != len(answers) {
		t.Fatalf("%d mails wait for the address, want %d", len(rows), len(answers))
	}
	for _, row := range rows {
		if row.Kind != kindVerifyMail || row.Recipient != "shared@example.org" {
			t.Errorf("queued: %+v", row)
		}
	}
	// no other kind goes to it, whoever's user the caller names
	for _, kind := range []string{"notice", "reset"} {
		a.add(t, outgoingMail{Kind: kind, To: "shared@example.org", UserID: a.ann.ID, Subject: "s", Body: "b\n"}, mailUnverified)
	}
	// verified, the address takes its user's notices, and no other user's
	if took, err := a.st.ProviderEmail(t.Context(), a.olga.ID, mailIdentityOf(t, a.st, a.olga.ID), "olga@example.org", a.clock.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
	a.add(t, outgoingMail{Kind: "notice", To: "olga@example.org", UserID: a.olga.ID, Subject: "s", Body: "b\n"}, mailQueued)
	a.add(t, outgoingMail{Kind: "notice", To: "olga@example.org", UserID: a.ann.ID, Subject: "s", Body: "b\n"}, mailUnverified)
}

// A new address cancels the mail that waits for the one before.
func TestEmailChangeCancelsItsMail(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	a.own(t, "one@example.org")
	// the first mail has paused the outbox before the change
	testkit.Eventually(t, "the outbox paused", func() bool { return a.mailLines(t) != "" })
	a.own(t, "two@example.org")
	a.outboxStates(t, store.MailCancelled+" "+store.MailQueued)
	a.own(t, "")
	a.outboxStates(t, store.MailCancelled+" "+store.MailCancelled)
}

// The provider's switch, on unless set off, in the routes of the providers.
func TestProviderEmailCountsSwitch(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	body := `{"key":"cloud","issuer":"https://cloud.example.com","client_id":"massimo","enabled":false`
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/providers", "secret", body+`}`); code != 201 || !strings.Contains(text, `"email_counts": true`) {
		t.Fatalf("a new provider: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/providers/cloud", "secret", `{"email_counts":false}`); code != 200 || !strings.Contains(text, `"email_counts": false`) {
		t.Errorf("switched off: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/providers/cloud", "secret", `{"name":"Cloud"}`); code != 200 || !strings.Contains(text, `"email_counts": false`) {
		t.Errorf("another field leaves it: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "GET", "/api/v1/providers", "secret", ""); code != 200 || !strings.Contains(text, `"email_counts": false`) {
		t.Errorf("listed: %d %s", code, text)
	}
}

// A provider's verified address fills an empty one and verifies the same
// one at the user's sign-in through it, once its session is made; an unverified one, and a provider
// whose switch is off, verify nothing, and none replaces an address set.
func TestOIDCAddressCounts(t *testing.T) {
	t.Parallel()
	f := newFakeIdP(t)
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st, ctx := r.s.opts.Store, t.Context()
	if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	users := map[string]store.User{}
	for _, name := range []string{"empty", "unverified", "same", "set", "off"} {
		u, err := st.AddUser(ctx, store.User{Name: name, Role: store.RoleViewer}, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.AddIdentity(ctx, u.ID, "cloud", name+"@example.com", 0); err != nil {
			t.Fatal(err)
		}
		users[name] = u
	}
	opened := func(name string, claims map[string]any) {
		t.Helper()
		run := f.signIn(t, r.ts, "cloud", claims)
		if status, out := finish(t, r.ts, run); status != 200 {
			t.Fatalf("%s: %d %v", name, status, out)
		}
	}
	signIn := func(name string, verified bool) {
		t.Helper()
		claims := map[string]any{"sub": "sub-" + name, "email": name + "@example.com", "email_verified": true}
		// the first sign-in binds the identity by its verified address
		opened(name, claims)
		claims["email_verified"] = verified
		opened(name+" again", claims)
	}
	address := func(name string) store.UserEmail {
		t.Helper()
		e, ok, err := st.UserEmail(ctx, users[name].ID)
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		return e
	}
	now := time.Now()
	// the switch off: a verified address is not taken
	if _, err := st.UpdateProvider(ctx, "cloud", func(p *store.AuthProvider) error { p.EmailNotCounted = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	signIn("off", true)
	if e := address("off"); e != (store.UserEmail{}) {
		t.Errorf("the switch off: %+v", e)
	}
	if _, err := st.UpdateProvider(ctx, "cloud", func(p *store.AuthProvider) error { p.EmailNotCounted = false; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	// the same address waits, and one of the user's own is set
	if _, err := st.SetEmail(ctx, users["same"].ID, "same@example.com", now, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetEmail(ctx, users["set"].ID, "mine@example.org", now, 0); err != nil {
		t.Fatal(err)
	}
	signIn("empty", true)
	signIn("same", true)
	signIn("set", true)
	if e := address("empty"); e.Verified() != "empty@example.com" {
		t.Errorf("an empty address: %+v", e)
	}
	if e := address("same"); e.Verified() != "same@example.com" || e.Pending != "" {
		t.Errorf("the same address: %+v", e)
	}
	if e := address("set"); e.Verified() != "" || e.Pending != "mine@example.org" {
		t.Errorf("an address the user set: %+v", e)
	}
	// an unverified claim, from a provider whose user is bound already
	if _, err := st.UpdateProvider(ctx, "cloud", func(p *store.AuthProvider) error { p.EmailNotCounted = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	signIn("unverified", true) // bound, the switch off
	if _, err := st.UpdateProvider(ctx, "cloud", func(p *store.AuthProvider) error { p.EmailNotCounted = false; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	opened("unverified", map[string]any{"sub": "sub-unverified", "email": "unverified@example.com", "email_verified": false})
	if e := address("unverified"); e != (store.UserEmail{}) {
		t.Errorf("an unverified address: %+v", e)
	}
}
