// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The security notices (mail_notices.go; AP Mail v1.0, Block 7): one for
// each event, against the fake smarthost, with its address and its actor.

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http/httptest"
	netmail "net/mail"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
	"go.metaworx.ch/massimo/internal/totp"
)

// noticeRig is the address rig with ann's address verified.
type noticeRig struct {
	*addressRig
	sec secondRig
	// began is the wall clock at the rig's start: the store, which no test
	// clock drives, dates a step of an invalidation after it.
	began time.Time
}

// serverTime is at as a mail says a time: in the server's zone of st.
func serverTime(t *testing.T, st *store.Store, at time.Time) string {
	t.Helper()
	zone, _ := st.ServerZone(t.Context())
	return at.In(zone).Format("2006-01-02 15:04 MST")
}

func startNotices(t *testing.T, change ...func(*Options)) *noticeRig {
	t.Helper()
	began := time.Now()
	a := startAddress(t, change...)
	n := &noticeRig{addressRig: a, began: began, sec: secondRig{rig: a.rig, st: a.st, opts: a.o, clock: &askClock{at: a.askAt}}}
	n.confirmed(t, a.ann, "ann@example.org")
	return n
}

// confirmed gives u a verified address, as a provider's counts.
func (n *noticeRig) confirmed(t *testing.T, u store.User, address string) {
	t.Helper()
	n.confirmedBy(t, u, mailIdentityOf(t, n.st, u.ID), address)
}

// confirmedBy is confirmed by the identity's word. A change leaves a release
// mail to the address before; it is sent when this returns.
func (n *noticeRig) confirmedBy(t *testing.T, u store.User, identity int64, address string) {
	t.Helper()
	if took, err := n.st.ProviderEmail(t.Context(), u.ID, identity, address, n.clock.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
	e := n.stored(t, u)
	if e.OldAt(n.clock.Now()) == "" {
		return
	}
	n.releasesSent(t)
}

// releasesSent has the release mails that are due queued and every mail
// sent: a change made outside told leaves them to the worker, and one sent
// within told would be counted in the place of a notice.
func (n *noticeRig) releasesSent(t *testing.T) {
	t.Helper()
	n.s.wakeMail()
	testkit.Eventually(t, "the release mail sent", func() bool {
		due, err := n.st.ReleaseDue(t.Context())
		if err != nil || len(due) > 0 {
			return false
		}
		for _, m := range n.rows(t) {
			if m.State == store.MailQueued || m.State == store.MailSending {
				return false
			}
		}
		return true
	})
}

// code is the code of secondSecret at the rig's ask clock.
func (n *noticeRig) code() string { return totp.Code(secondSecret, totp.Step(n.askAt)) }

// factor gives ann a factor and returns its recovery codes.
func (n *noticeRig) factor(t *testing.T) []string {
	t.Helper()
	codes, err := n.st.SetFactor(t.Context(), n.ann.ID, secondSecret, 0)
	if err != nil {
		t.Fatal(err)
	}
	return codes
}

// wrongCode is a code that is none of those the server takes now.
func (n *noticeRig) wrongCode() string {
	step := totp.Step(n.askAt)
	for i := 0; ; i++ {
		c := fmt.Sprintf("%06d", i)
		if c != totp.Code(secondSecret, step-1) && c != totp.Code(secondSecret, step) && c != totp.Code(secondSecret, step+1) {
			return c
		}
	}
}

// noticed is a mail the smarthost took.
type noticed struct{ to, subject, body string }

// told does what is told, waits for its notices to be sent and returns
// them; none where nothing was queued.
func (n *noticeRig) told(t *testing.T, do func()) []noticed {
	t.Helper()
	rows, sent := len(n.rows(t)), len(n.fake.Messages())
	do()
	n.s.notices.Wait()
	// the release mail to an address before is queued by the worker
	testkit.Eventually(t, "the release mails queued", func() bool {
		due, err := n.st.ReleaseDue(t.Context())
		return err == nil && len(due) == 0
	})
	want := sent + len(n.rows(t)) - rows
	n.reach(t, "the notices sent", want)
	n.written(t)
	var out []noticed
	for _, m := range n.fake.Messages()[sent:want] {
		msg, err := netmail.ReadMessage(strings.NewReader(m.Data))
		if err != nil {
			t.Fatal(err)
		}
		subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, noticed{m.To[0], subject, mailBodyText(t, m)})
	}
	return out
}

// releasesApart splits got into the notices and the addresses that got the
// mail with the link to drop an old address.
func releasesApart(t *testing.T, got []noticed) (notices []noticed, released []string) {
	t.Helper()
	subject := mailTables(t)["en"]["mail.release.subject"]
	for _, m := range got {
		if m.subject == subject {
			released = append(released, m.to)
			continue
		}
		notices = append(notices, m)
	}
	return notices, released
}

// atSignIn is want's by for a change made at a sign-in.
const atSignIn = "@sign-in"

// want holds the notices to these kinds, each sent to to, saying who did it
// (by; "" for a kind that does not) from the loopback address and naming the
// account ann, with no link and none of the secrets.
func (n *noticeRig) want(t *testing.T, got []noticed, to, by string, secrets []string, kinds ...string) {
	t.Helper()
	tables := mailTables(t)
	var want, have []string
	for _, k := range kinds {
		want = append(want, tables["en"]["mail."+k+".subject"])
	}
	for _, m := range got {
		have = append(have, m.subject)
		if m.to != to {
			t.Errorf("to %s, want %s", m.to, to)
		}
		lines := []string{"The account's login name: “ann”\r\n", "When: " + serverTime(t, n.st, n.clock.Now()) + "\r\n", "From the address: 127.0.0.1\r\n",
			"Massimo never asks you by mail"}
		switch by {
		case "":
		case atSignIn:
			lines = append(lines, "Done at a sign-in to this account.\r\n")
		default:
			lines = append(lines, "Done by: “"+by+"”\r\n")
		}
		for _, l := range lines {
			if !strings.Contains(m.body, l) {
				t.Errorf("%q: no %q in %q", m.subject, l, m.body)
			}
		}
		for _, s := range append([]string{"#mail=", "http"}, secrets...) {
			if s != "" && strings.Contains(m.body, s) {
				t.Errorf("%q holds %q", m.subject, s)
			}
		}
	}
	slices.Sort(want)
	slices.Sort(have)
	if !slices.Equal(want, have) {
		t.Errorf("notices %q, want %q", have, want)
	}
}

// written waits until no mail is being sent: the smarthost has a mail before
// its row says so.
func (n *noticeRig) written(t *testing.T) {
	t.Helper()
	testkit.Eventually(t, "the rows written", func() bool {
		return !slices.ContainsFunc(n.rows(t), func(m store.OutboxMail) bool { return m.State == store.MailSending })
	})
}

// ok sends a request and wants the status; it returns the answer's text.
func (n *noticeRig) ok(t *testing.T, status int, method, path, bearer, body, proof string) string {
	t.Helper()
	got := n.call(t, method, path, bearer, body, proof)
	if got.status != status {
		t.Fatalf("%s %s: %d %s", method, path, got.status, got.text)
	}
	return got.text
}

func (n *noticeRig) olgaProof(t *testing.T) string { return proofFor(t, n.s, n.olga.ID) }

func (n *noticeRig) annProof(t *testing.T) string { return proofFor(t, n.s, n.ann.ID) }

// A password changed by the user, set by another for a user who had none
// and removed by another is told, with who did it; stored anew it is not.
func TestMailNoticePassword(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	got := n.told(t, func() {
		n.ok(t, 200, "PUT", ownRoute, n.annSession, `{"password":"new-placeholder-1","current_password":"`+annPassword+`"}`, "")
	})
	n.want(t, got, "ann@example.org", "ann", []string{"new-placeholder-1", annPassword}, noticePasswordChanged)
	got = n.told(t, func() {
		n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"password":""}`, n.olgaProof(t))
	})
	n.want(t, got, "ann@example.org", "olga", nil, noticePasswordRemoved)
	got = n.told(t, func() {
		n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"password":"new-placeholder-2"}`, n.olgaProof(t))
	})
	n.want(t, got, "ann@example.org", "olga", []string{"new-placeholder-2"}, noticePasswordSet)
}

// Removing another's password takes the factor too, and both are told.
func TestMailNoticePasswordRemovedWithFactor(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.factor(t)
	got := n.told(t, func() {
		n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"password":""}`, n.olgaProof(t))
	})
	n.want(t, got, "ann@example.org", "olga", nil, noticePasswordRemoved, noticeFactorReset)
}

// A one-time code, beside the password or in place of it, and the password
// then set at a sign-in with it.
func TestMailNoticeOneTimeCode(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	const route = "/api/v1/users/ann/second-factor/code"
	var shown struct {
		Code string `json:"setup_code"`
	}
	got := n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 200, "POST", route, n.olgaSession, "", n.olgaProof(t))), &shown)
	})
	n.want(t, got, "ann@example.org", "olga", []string{shown.Code}, noticeCodeGiven)
	got = n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 200, "POST", route, n.olgaSession, `{"replaces_password":true}`, n.olgaProof(t))), &shown)
	})
	n.want(t, got, "ann@example.org", "olga", []string{shown.Code}, noticeCodePassword)
	got = n.told(t, func() {
		step := n.sec.loginWithCode(t, "ann", shown.Code)
		done := n.sec.choose(t, step, map[string]any{"password": "new-placeholder-3"})
		if done.status != 200 || done.Token == "" {
			t.Fatalf("the new password: %d %s", done.status, done.text)
		}
	})
	n.want(t, got, "ann@example.org", atSignIn, []string{"new-placeholder-3", shown.Code}, noticePasswordSet)
}

// The factor turned on, its recovery codes renewed, turned off, and reset
// by another.
func TestMailNoticeFactor(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	const route = "/api/v1/users/ann/second-factor"
	var enrol struct {
		Secret string   `json:"secret"`
		Codes  []string `json:"recovery_codes"`
	}
	got := n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 200, "POST", route, n.annSession, "", n.annProof(t))), &enrol)
		code := n.sec.codeFrom(t, enrol.Secret, 0)
		json.Unmarshal([]byte(n.ok(t, 200, "PUT", route, n.annSession, `{"code":"`+code+`"}`, "")), &enrol)
	})
	n.want(t, got, "ann@example.org", "ann", append(enrol.Codes, enrol.Secret), noticeFactorOn)
	secrets := enrol.Codes
	got = n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 200, "POST", route+"/recovery", n.annSession, `{"code":"`+secrets[0]+`"}`, n.annProof(t))), &enrol)
	})
	n.want(t, got, "ann@example.org", "ann", enrol.Codes, noticeFactorRenewed)
	got = n.told(t, func() {
		n.ok(t, 200, "DELETE", route, n.annSession, `{"code":"`+enrol.Codes[0]+`"}`, n.annProof(t))
	})
	n.want(t, got, "ann@example.org", "ann", enrol.Codes, noticeFactorOff)
	n.factor(t)
	got = n.told(t, func() { n.ok(t, 200, "DELETE", route, n.olgaSession, "", n.olgaProof(t)) })
	n.want(t, got, "ann@example.org", "olga", nil, noticeFactorReset)
}

// A recovery code used at a sign-in is told, a wrong code is not, and the
// closing of the code entry is, with nobody named.
func TestMailNoticeSignInCodes(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	codes := n.factor(t)
	step := func() secondAnswer {
		a := readSecond(callAPI(t, n.ts, "POST", "/api/v1/login", "", `{"user":"ann","password":"`+annPassword+`"}`))
		if a.Pending == "" {
			t.Fatalf("no step: %d %s", a.status, a.text)
		}
		return a
	}
	got := n.told(t, func() {
		if a := answerSecond(t, n.ts, step().Pending, "code", n.wrongCode()); a.status != 401 {
			t.Fatalf("a wrong code: %d %s", a.status, a.text)
		}
	})
	if len(got) != 0 {
		t.Errorf("a wrong code mailed %v", got)
	}
	got = n.told(t, func() {
		if a := answerSecond(t, n.ts, step().Pending, "code", codes[0]); a.Token == "" {
			t.Fatalf("a recovery code: %d %s", a.status, a.text)
		}
	})
	n.want(t, got, "ann@example.org", atSignIn, codes, noticeRecoveryUsed)
	if _, err := storekit.Raw(t, n.st).Exec(`UPDATE user_factors SET failures = ? WHERE user_id = ?`, store.FactorMaxFailures-1, n.ann.ID); err != nil {
		t.Fatal(err)
	}
	got = n.told(t, func() {
		if a := answerSecond(t, n.ts, step().Pending, "code", n.wrongCode()); a.status != 401 {
			t.Fatalf("the last wrong code: %d %s", a.status, a.text)
		}
	})
	n.want(t, got, "ann@example.org", "", codes, noticeCodesClosed)
	if len(got) == 1 && strings.Contains(got[0].body, "Done by:") {
		t.Errorf("somebody named: %q", got[0].body)
	}
}

// A recovery code taken from a signed-in session is told as the user's own
// act, not as one at a sign-in.
func TestMailNoticeRecoveryFromSession(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	codes := n.factor(t)
	n.askAt = n.askAt.Add(passwordFresh + time.Second)
	got := n.told(t, func() {
		n.ok(t, 200, "POST", "/api/v1/users/ann/second-factor/recovery", n.annSession, `{"code":"`+codes[0]+`"}`, n.annProof(t))
	})
	if len(got) != 2 {
		t.Fatalf("%v", got)
	}
	n.want(t, got, "ann@example.org", "ann", codes, noticeRecoveryUsed, noticeFactorRenewed)
}

// A session unlocked by a one-time code is told.
func TestMailNoticeUnlocked(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	code, _, err := n.st.MakeSetupCode(t.Context(), n.ann.ID, store.SetupCodeUse{})
	if err != nil {
		t.Fatal(err)
	}
	var shown struct {
		Code string `json:"setup_code"`
	}
	got := n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 200, "POST", "/api/v1/me/second-factor", n.annSession, `{"code":"`+code+`"}`, "")), &shown)
	})
	n.want(t, got, "ann@example.org", "ann", []string{code, shown.Code}, noticeUnlocked)
}

// A key made and given a new secret is told with its label, its secret not.
func TestMailNoticeKey(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	var key struct {
		ID    int64  `json:"id"`
		Token string `json:"token"`
	}
	got := n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", n.annSession, `{"label":"heating script"}`, n.annProof(t))), &key)
	})
	n.want(t, got, "ann@example.org", "ann", []string{key.Token, "heating script"}, noticeKeyMade)
	stored, ok, err := n.st.Token(t.Context(), key.ID)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if len(got) == 1 && !strings.Contains(got[0].body, "Key: ID "+strconv.FormatInt(key.ID, 10)+", created "+serverTime(t, n.st, stored.CreatedAt)) {
		t.Errorf("no label: %q", got[0].body)
	}
	got = n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 200, "POST", "/api/v1/users/ann/tokens/"+strconv.FormatInt(key.ID, 10)+"/rekey", n.olgaSession, "", n.olgaProof(t))), &key)
	})
	n.want(t, got, "ann@example.org", "olga", []string{key.Token}, noticeKeyRekeyed)
}

// An account at a provider assigned to the user, changed and removed, and
// one the user links itself, are told with the provider's name.
func TestMailNoticeProviderAccount(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	f := newFakeIdP(t)
	if _, err := n.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Name: "Family cloud", Issuer: f.srv.URL, ClientID: fakeClientID,
		ClientSecret: f.secret, Enabled: true, EmailNotCounted: true}, 0); err != nil {
		t.Fatal(err)
	}
	const route = "/api/v1/users/ann/identities"
	var i struct {
		ID int64 `json:"id"`
	}
	named := func(got []noticed, by, kind string) {
		t.Helper()
		n.want(t, got, "ann@example.org", by, []string{"other@example.org", "another@example.org", "Family cloud"}, kind)
		if len(got) == 1 && !strings.Contains(got[0].body, "Provider: “cloud”\r\n") {
			t.Errorf("no provider: %q", got[0].body)
		}
	}
	got := n.told(t, func() {
		json.Unmarshal([]byte(n.ok(t, 201, "POST", route, n.olgaSession, `{"provider":"cloud","email":"other@example.org"}`, n.olgaProof(t))), &i)
	})
	named(got, "olga", noticeAccountLinked)
	one := route + "/" + strconv.FormatInt(i.ID, 10)
	got = n.told(t, func() { n.ok(t, 200, "PUT", one, n.olgaSession, `{"email":"another@example.org"}`, n.olgaProof(t)) })
	named(got, "olga", noticeAccountLinked)
	got = n.told(t, func() { n.ok(t, 200, "DELETE", one, n.olgaSession, "", "") })
	named(got, "olga", noticeAccountRemoved)
	got = n.told(t, func() {
		text := n.ok(t, 200, "POST", route+"/link/cloud", n.annSession, `{"redirect":"`+n.ts.URL+`/"}`, "")
		run := f.grant(t, n.ts, text, map[string]any{"sub": "a1"})
		code, ok := strings.CutPrefix(run.fragment, "oidc-link-confirm=")
		if !ok {
			t.Fatalf("the link: %+v", run)
		}
		n.ok(t, 200, "POST", route+"/link/pending/"+code, n.annSession, "", n.annProof(t))
	})
	named(got, "ann", noticeAccountLinked)
}

// A change of the address is told to the one before (and the new one, which
// every notice goes to while the one before lasts), a removal to whatever
// still receives; a first address is no change. Each change or removal also
// sends the release mail, whose "a separate mail told you so" the notice is.
func TestMailNoticeAddress(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	var token string
	token = n.mailed(t, "new@example.org", func() { n.own(t, "new@example.org") })
	got := n.told(t, func() {
		if code, why := n.redeem(t, n.annSession, token); code != 204 {
			t.Fatalf("redeem: %d %s", code, why)
		}
	})
	got, released := releasesApart(t, got)
	slices.SortFunc(got, func(a, b noticed) int { return strings.Compare(a.to, b.to) })
	if !slices.Equal(released, []string{"ann@example.org"}) {
		t.Errorf("the release mail: to %v", released)
	}
	if len(got) != 2 {
		t.Fatalf("notices: %v", got)
	}
	n.want(t, got[:1], "ann@example.org", "ann", []string{token, "new@example.org"}, noticeAddressChanged)
	n.want(t, got[1:], "new@example.org", "ann", []string{token}, noticeAddressChanged)
	// while the one before lasts, every notice goes to it too
	got = n.told(t, func() {
		n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", n.annSession, `{"label":"a"}`, n.annProof(t))
	})
	if len(got) != 2 {
		t.Fatalf("a notice within seven days: %v", got)
	}
	if to := []string{got[0].to, got[1].to}; !slices.Contains(to, "ann@example.org") || !slices.Contains(to, "new@example.org") {
		t.Errorf("a notice within seven days: %v", to)
	}
	// removed within seven days of the change: the oldest address keeps its
	// time, the one in between goes, and both are told
	got, released = releasesApart(t, n.told(t, func() { n.own(t, "") }))
	slices.SortFunc(got, func(a, b noticed) int { return strings.Compare(a.to, b.to) })
	if len(got) != 2 {
		t.Fatalf("a removal within seven days: %v", got)
	}
	n.want(t, got[:1], "ann@example.org", "ann", nil, noticeAddressRemoved)
	n.want(t, got[1:], "new@example.org", "ann", nil, noticeAddressRemoved)
	if !slices.Equal(released, []string{"ann@example.org"}) {
		t.Errorf("the release mail after a removal: to %v", released)
	}
}

// A provider that vouches for the address that waits puts it in effect, and
// the change is told as one by the link is.
func TestMailNoticeAddressByProvider(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	bob := n.sec.withProvider(t, "bob", store.RoleViewer)
	n.confirmed(t, bob.user, "bob@example.org")
	if _, err := n.st.SetEmail(t.Context(), bob.user.ID, "robert@example.org", n.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	got, released := releasesApart(t, n.told(t, func() { bob.signIn(t, "robert@example.org") }))
	if !slices.Equal(released, []string{"bob@example.org"}) {
		t.Errorf("the release mail: to %v", released)
	}
	var to []string
	for _, m := range got {
		to = append(to, m.to)
		if m.subject != mailTables(t)["en"]["mail."+noticeAddressChanged+".subject"] || !strings.Contains(m.body, "Done at a sign-in to this account.\r\n") {
			t.Errorf("%q %q", m.subject, m.body)
		}
	}
	slices.Sort(to)
	if !slices.Equal(to, []string{"bob@example.org", "robert@example.org"}) {
		t.Errorf("to %v", to)
	}
}

// Without a verified address nothing is mailed: none, or one that waits.
func TestMailNoticeNeedsVerifiedAddress(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	n := &noticeRig{addressRig: a}
	key := func() {
		n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", n.annSession, `{"label":"a"}`, n.annProof(t))
	}
	if got := n.told(t, key); len(got) != 0 {
		t.Errorf("no address: %v", got)
	}
	n.mailed(t, "ann@example.org", func() { n.own(t, "ann@example.org") })
	if got := n.told(t, key); len(got) != 0 {
		t.Errorf("an address that waits: %v", got)
	}
	if got := n.told(t, func() { n.own(t, "") }); len(got) != 0 {
		t.Errorf("the waiting one removed: %v", got)
	}
}

// A notice that fails, is over a kind's limit or cannot be sent changes
// nothing of the change it reports; a kind's limit is its own.
func TestMailNoticeNeverFailsTheChange(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	key := func() {
		n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", n.annSession, `{"label":"a"}`, n.annProof(t))
	}
	for i := range store.MailNoticesPerKind {
		if got := n.told(t, key); len(got) != 1 {
			t.Fatalf("key %d: %v", i, got)
		}
	}
	// over the limit: one mail a day says that more followed
	got := n.told(t, key)
	more := mailTables(t)["en"]["mail."+noticeMore+".subject"]
	if len(got) != 1 || got[0].subject != more || !strings.Contains(got[0].body, "Check the account now.") {
		t.Errorf("over the limit: %v", got)
	}
	if got := n.told(t, key); len(got) != 0 {
		t.Errorf("a second one: %v", got)
	}
	// the limit is the kind's alone
	got = n.told(t, func() {
		n.ok(t, 200, "PUT", ownRoute, n.annSession, `{"password":"new-placeholder-1","current_password":"`+annPassword+`"}`, "")
	})
	n.want(t, got, "ann@example.org", "ann", nil, noticePasswordChanged)
	// a smarthost that refuses: the change stands, the mail waits
	n.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"password":""}`, n.olgaProof(t))
	n.s.notices.Wait()
	if u, _, err := n.st.User(t.Context(), "ann"); err != nil || u.HasPassword {
		t.Errorf("the change did not stand: %v %v", u.HasPassword, err)
	}
	// tried, refused and put back: before that the row is being sent
	testkit.Eventually(t, "the refused notice waits", func() bool {
		return slices.ContainsFunc(n.rows(t), func(m store.OutboxMail) bool {
			return m.Kind == noticePasswordRemoved && m.State == store.MailQueued && m.Tries == 1
		})
	})
}

// Twenty notices of other kinds do not silence one that tells of a
// takeover, and the first dropped of the others says that more followed.
func TestMailNoticeReserve(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.factor(t)
	others := []string{noticeKeyMade, noticeKeyRekeyed, noticeFactorOn, noticeFactorRenewed}
	tell := func(kind string) []noticed {
		return n.told(t, func() {
			n.s.tellAccount(n.ann.ID, kind, toldBy{cause: causeSession, from: "127.0.0.1", actor: "ann"},
				map[string]string{"key": "1", "created": n.clock.Now().Format(time.RFC3339)})
		})
	}
	for _, kind := range others {
		for range store.MailNoticesPerKind {
			// the clock moves so that the user's share of the hour is free
			n.clock.Add(7 * time.Minute)
			if got := tell(kind); len(got) != 1 {
				t.Fatalf("%s: %v", kind, got)
			}
		}
	}
	n.clock.Add(time.Hour)
	got := tell(noticeUnlocked)
	if len(got) != 1 || got[0].subject != mailTables(t)["en"]["mail."+noticeMore+".subject"] {
		t.Errorf("the 21st: %v", got)
	}
	if got := tell(noticeRecoveryUsed); len(got) != 0 {
		t.Errorf("the 22nd: %v", got)
	}
	got = n.told(t, func() {
		n.ok(t, 200, "PUT", ownRoute, n.annSession, `{"password":"new-placeholder-1","current_password":"`+annPassword+`","code":"`+n.code()+`"}`, "")
	})
	n.want(t, got, "ann@example.org", "ann", nil, noticePasswordChanged)
}

// A disabled user is told what changed, whether disabled before the change,
// with it, or while the notice waits.
func TestMailNoticeDisabledUser(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]func(n *noticeRig){
		"before": func(n *noticeRig) {
			n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"disabled":true}`, n.olgaProof(t))
			n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"password":"new-placeholder-1"}`, n.olgaProof(t))
		},
		"with it": func(n *noticeRig) {
			n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"password":"new-placeholder-1","disabled":true}`, n.olgaProof(t))
		},
		"after": func(n *noticeRig) {
			n.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
			n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"password":"new-placeholder-1"}`, n.olgaProof(t))
			n.s.notices.Wait()
			n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"disabled":true}`, n.olgaProof(t))
			n.s.notices.Wait()
			n.refused(t)
			n.fake.SetReply(smtpfake.MAIL, "")
		},
	} {
		n := startNotices(t)
		c(n)
		n.s.notices.Wait()
		n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"disabled":false}`, n.olgaProof(t))
		n.clock.Add(time.Minute)
		n.s.wakeMail()
		subject := mailTables(t)["en"]["mail."+noticePasswordChanged+".subject"]
		// the disabling and the enabling are told beside it
		n.s.notices.Wait()
		testkit.Eventually(t, name+": the outbox", func() bool {
			return !slices.ContainsFunc(n.rows(t), func(m store.OutboxMail) bool { return m.State != store.MailSent && m.State != store.MailCancelled })
		})
		count := 0
		for _, m := range n.fake.Messages() {
			msg, err := netmail.ReadMessage(strings.NewReader(m.Data))
			if err != nil {
				t.Fatal(err)
			}
			if msg.Header.Get("Subject") == subject {
				count++
			}
		}
		if count != 1 {
			t.Errorf("%s: the notice sent %d times", name, count)
		}
	}
}

// Mail switched off keeps the notice until it is on again.
func TestMailNoticeWhileMailIsOff(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.put(t, `{"on":false}`)
	n.ok(t, 201, "POST", "/api/v1/users/ann/tokens", n.olgaSession, `{"label":"b"}`, n.olgaProof(t))
	n.s.notices.Wait()
	if len(n.fake.Messages()) != 0 || n.states(t) != store.MailQueued {
		t.Fatalf("while off: %d mails, %s", len(n.fake.Messages()), n.states(t))
	}
	n.put(t, `{"on":true}`)
	testkit.Eventually(t, "the notice", func() bool { return len(n.fake.Messages()) == 1 })

	// nothing set up: a line with the kind and the user, and no row
	n.put(t, `{"on":false,"host":""}`)
	rows := len(n.rows(t))
	n.ok(t, 201, "POST", "/api/v1/users/ann/tokens", n.olgaSession, `{"label":"c"}`, n.olgaProof(t))
	n.s.notices.Wait()
	n.log.Await(t, 0, "the line of a notice not queued", func(rec testkit.Record) bool {
		return strings.Contains(rec.Line, "mail is not set up") && strings.Contains(rec.Line, "mail="+noticeKeyMade) &&
			strings.Contains(rec.Line, "user="+strconv.FormatInt(n.ann.ID, 10))
	})
	if len(n.rows(t)) != rows {
		t.Error("a row where mail is not set up")
	}
}

// reach waits until the smarthost has count mails, a wait for each: a wait
// covers one send, however many there are and however slow the run.
func (n *noticeRig) reach(t *testing.T, what string, count int) {
	t.Helper()
	for had := len(n.fake.Messages()); had < count; had = len(n.fake.Messages()) {
		testkit.Eventually(t, what, func() bool { return len(n.fake.Messages()) > had })
	}
}

// refused waits until every mail that waits has had a try refused: a test
// moves the clock or changes the smarthost's reply only then, since a try
// under way would take the new reply, or set its next one from the new time,
// which the clock never reaches.
func (n *noticeRig) refused(t *testing.T) {
	t.Helper()
	testkit.Eventually(t, "the tries refused", func() bool {
		waits := false
		for _, m := range n.rows(t) {
			switch {
			case m.State == store.MailSending, m.State == store.MailQueued && m.Tries == 0:
				return false
			case m.State == store.MailQueued:
				waits = true
			}
		}
		return waits
	})
}

// One user's notices take at most a third of the server's budget, so that
// another's goes at once.
func TestMailNoticeShareOfTheBudget(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmed(t, n.olga, "olga@example.org")
	n.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	// kinds enough for more mails of ann than the hour's budget, all older
	// than the other's: each send takes its time, so no more than that
	kinds := slices.DeleteFunc(store.NoticeKinds(), func(k string) bool { return !store.NoticeReserved(k) })[:mailNoticesPerHour/store.MailNoticesPerKind+1]
	for _, kind := range kinds {
		for range store.MailNoticesPerKind {
			n.add(t, outgoingMail{Kind: kind, To: "ann@example.org", UserID: n.ann.ID, Subject: "s", Body: "b\n"}, mailQueued)
		}
	}
	n.add(t, outgoingMail{Kind: noticeKeyMade, To: "olga@example.org", UserID: n.olga.ID, Subject: "victim", Body: "b\n"}, mailQueued)
	n.fake.SetReply(smtpfake.AUTH, "")
	n.s.mailChanged()
	// a third of the hour, the first of each kind, and the other's
	want := mailNoticesPerHour/3 + len(kinds) + 1
	n.reach(t, "the mails of the hour", want)
	// a pass more: what is left is held
	n.step(t, "a pass with nothing to send", n.s.wakeMail)
	sent := n.fake.Messages()
	if len(sent) != want || !slices.ContainsFunc(sent, func(m smtpfake.Message) bool { return m.To[0] == "olga@example.org" }) {
		t.Errorf("%d mails sent, want %d with the other's", len(sent), want)
	}
}

// A key that acts is said to be one.
func TestMailNoticeByAPIKey(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	got := n.told(t, func() {
		n.ok(t, 201, "POST", "/api/v1/users/ann/tokens", n.olgaKey, `{"label":"a"}`, n.olgaProof(t))
	})
	if len(got) != 1 || !strings.Contains(got[0].body, "Done by: an API key of “olga”\r\n") {
		t.Errorf("%v", got)
	}
}

// A key's label and a login name that reads as a link stand in no mail as
// they are, and a login name is shown whole.
func TestMailNoticeHoldsNoForeignText(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	evil, err := n.st.AddUser(t.Context(), store.User{Name: "www.evil-example.com", Role: store.RoleViewer}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	n.confirmed(t, evil, "evil@example.org")
	got := n.told(t, func() {
		n.ok(t, 201, "POST", "/api/v1/users/www.evil-example.com/tokens", n.olgaSession, `{"label":"Call +41 900 123 456 to restore access!"}`, n.olgaProof(t))
		n.s.tellAccount(n.ann.ID, noticeUnlocked, toldBy{cause: causeSession, from: "127.0.0.1", actor: "j.doe@www.evil-example.com"}, nil)
	})
	if len(got) != 2 {
		t.Fatalf("%v", got)
	}
	for _, m := range got {
		for _, s := range []string{"+41 900", "evil-example.com", "@www", "\u2060"} {
			if strings.Contains(m.body, s) {
				t.Errorf("%q holds %q", m.body, s)
			}
		}
		// search still finds the parts
		if !strings.Contains(m.body, "www . evil-example . com") {
			t.Errorf("the login name: %q", m.body)
		}
	}
}

// The time is the server's zone's.
func TestMailNoticeServerZone(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	if err := n.st.SetSetting(t.Context(), store.TimeZoneKey, "Asia/Kolkata"); err != nil {
		t.Fatal(err)
	}
	got := n.told(t, func() {
		n.ok(t, 201, "POST", "/api/v1/users/ann/tokens", n.olgaSession, `{"label":"a"}`, n.olgaProof(t))
	})
	if len(got) != 1 || !strings.Contains(got[0].body, " IST\r\n") || strings.Count(got[0].body, " IST") != 2 {
		t.Errorf("%v", got)
	}
}

// A version 1 password moved to version 2 is told: the server cannot know
// that the record is of the same one.
func TestMailNoticePasswordUpgrade(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	u, err := n.st.AddUser(t.Context(), store.User{Name: "vera", Role: store.RoleViewer}, "pw", 0)
	if err != nil {
		t.Fatal(err)
	}
	n.confirmed(t, u, "vera@example.org")
	ke1, _ := opaqueClient(t).GenerateKE1([]byte("pw"))
	_, body := callAPI(t, n.ts, "POST", "/api/v1/login/start", "", `{"user":"vera","ke1":"`+opaqueB64.EncodeToString(ke1.Serialize())+`"}`)
	var started loginStarted
	json.Unmarshal([]byte(body), &started)
	_, body = callAPI(t, n.ts, "POST", "/api/v1/login", "", `{"user":"vera","password":"pw","login":"`+started.Login+`"}`)
	var sess struct{ Token, Upgrade string }
	json.Unmarshal([]byte(body), &sess)
	if sess.Upgrade == "" {
		t.Fatalf("no proof: %s", body)
	}
	got := n.told(t, func() {
		rec := opaqueRecord(t, n.ts, sess.Token, "vera", "pw")
		n.ok(t, 200, "PUT", "/api/v1/users/vera", sess.Token, `{"record":"`+rec+`","ksf":"`+store.OpaqueKSF+`","proof":"`+sess.Upgrade+`"}`, "")
	})
	en := mailTables(t)["en"]
	if len(got) != 1 || got[0].subject != en["mail.notice_upgrade.subject"] || !strings.Contains(got[0].body, en["mail.notice_upgrade.intro"]) ||
		!strings.Contains(got[0].body, "Done at a sign-in") || strings.Contains(got[0].body, en["mail.notice_password_changed.intro"]) ||
		strings.Contains(got[0].body, en["mail.notice.check"]) {
		t.Errorf("%v", got)
	}
}

// Deleting a provider tells each user whose account went with it.
func TestMailNoticeProviderDeleted(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.sec.withProvider(t, "bob", store.RoleViewer)
	bob, _, err := n.st.User(t.Context(), "bob")
	if err != nil {
		t.Fatal(err)
	}
	// confirmed by another provider's account, which stays
	if _, ok, err := n.st.Provider(t.Context(), "idp"); err != nil || !ok {
		t.Fatal("the rig's provider", ok, err)
	}
	other, err := n.st.AddSubjectIdentity(t.Context(), bob.ID, "idp", "sub-other", 0)
	if err != nil {
		t.Fatal(err)
	}
	n.confirmedBy(t, bob, other.ID, "bob@example.org")
	got := n.told(t, func() {
		n.ok(t, 200, "DELETE", "/api/v1/providers/idp-bob", n.olgaSession, "", n.olgaProof(t))
	})
	if len(got) != 1 || got[0].to != "bob@example.org" || got[0].subject != mailTables(t)["en"]["mail."+noticeAccountRemoved+".subject"] ||
		!strings.Contains(got[0].body, "Provider: “idp-bob”\r\n") {
		t.Errorf("%v", got)
	}
}

// A notice goes on where the server stops right after the change, one that
// panics ends nothing, and a failure for one address does not keep it from
// the other.
func TestMailNoticeGoroutine(t *testing.T) {
	t.Parallel()
	stopped, held := make(chan struct{}), make(chan error, 1)
	a := startAddress(t, func(o *Options) {
		o.noticeQueuing = func(ctx context.Context, kind string) {
			switch kind {
			case noticeFactorOn:
				panic("a test's")
			case noticeUnlocked:
				<-stopped
				held <- ctx.Err()
			}
		}
	})
	n := &noticeRig{addressRig: a}
	n.confirmed(t, a.ann, "ann@example.org")
	n.confirmed(t, a.olga, "olga@example.org")
	tell := func(kind string) {
		a.s.tellAccount(a.ann.ID, kind, toldBy{cause: causeSession, from: "127.0.0.1", actor: "ann"}, nil)
	}
	tell(noticeFactorOn) // logged, not a crash
	a.s.notices.Wait()

	// the first address fails in the store, the second still gets its mail
	if _, err := n.st.SetEmail(t.Context(), a.ann.ID, "new@example.org", n.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	n.confirmed(t, a.ann, "new@example.org")
	if _, err := storekit.Raw(t, a.st).Exec(`CREATE TRIGGER fail_one BEFORE INSERT ON mail_outbox WHEN NEW.recipient = 'new@example.org'
		BEGIN SELECT RAISE(ABORT, 'a test''s'); END`); err != nil {
		t.Fatal(err)
	}
	got := n.told(t, func() { tell(noticeFactorRenewed) })
	if len(got) != 1 || got[0].to != "ann@example.org" {
		t.Errorf("the other address: %v", got)
	}

	tell(noticeUnlocked)
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.stop()
	}()
	testkit.Eventually(t, "the server stopping", func() bool {
		if a.s.track() == nil {
			return true
		}
		a.s.wg.Done()
		return false
	})
	close(stopped)
	if err := <-held; err != nil {
		t.Errorf("the notice's context ended with the server: %v", err)
	}
	<-done
	if !slices.ContainsFunc(a.rows(t), func(m store.OutboxMail) bool { return m.Kind == noticeUnlocked }) {
		t.Error("no row of the notice queued while the server stopped")
	}
	// a change told once the server has stopped is queued in place
	a.s.tellAccount(a.ann.ID, noticeCodeGiven, toldBy{cause: causeSession, from: "127.0.0.1", actor: "ann"}, nil)
	if !slices.ContainsFunc(a.rows(t), func(m store.OutboxMail) bool { return m.Kind == noticeCodeGiven }) {
		t.Error("no row of a notice told after the stop")
	}
}

// A notice is in its recipient's language, and no address in it or in a log
// line.
func TestMailNoticeLanguage(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	if _, err := n.st.SetPreference(t.Context(), n.ann.ID, "ui", json.RawMessage(`{"lang": "de"}`)); err != nil {
		t.Fatal(err)
	}
	got := n.told(t, func() {
		n.ok(t, 201, "POST", "/api/v1/users/ann/tokens", n.olgaSession, `{"label":"a"}`, n.olgaProof(t))
	})
	if len(got) != 1 || got[0].subject != mailTables(t)["de"]["mail."+noticeKeyMade+".subject"] || !strings.Contains(got[0].body, "Anmeldename des Kontos: „ann“\r\n") {
		t.Errorf("%v", got)
	}
	n.noAddress(t)
}

// tellAs tells ann a notice of kind, as a change of its own would.
func (n *noticeRig) tellAs(t *testing.T, kind string) []noticed {
	t.Helper()
	return n.told(t, func() {
		n.s.tellAccount(n.ann.ID, kind, toldBy{cause: causeSession, from: "127.0.0.1", actor: "ann"},
			map[string]string{"key": "1", "created": n.clock.Now().Format(time.RFC3339)})
	})
}

// A full queue drops no notice of a takeover, and a notice it does drop is
// said.
func TestMailNoticeQueueFull(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	now := n.clock.Now()
	for range 2 * store.MailNoticesPerDay {
		if _, err := n.st.NewMail(t.Context(), store.OutboxMail{MessageID: "<full@example.org>", Kind: noticeKeyMade, Class: store.MailNotice,
			Recipient: "other@example.org", GiveUp: now.Add(mailGiveUp), NextTry: now, Created: now}, `{}`, now,
			func([]store.OutboxMail) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	of := func(kind string) int {
		n.s.notices.Wait()
		k := 0
		for _, m := range n.rows(t) {
			if m.Kind == kind && m.Recipient == "ann@example.org" {
				k++
			}
		}
		return k
	}
	n.s.tellPassword(n.ann.ID, true, true, toldBy{cause: causeSession, from: "127.0.0.1", actor: "ann"})
	if got := of(noticePasswordChanged); got != 1 {
		t.Errorf("%d rows of the password's", got)
	}
	n.s.tellAccount(n.ann.ID, noticeUnlocked, toldBy{cause: causeSession, from: "127.0.0.1", actor: "ann"}, nil)
	if got, more := of(noticeUnlocked), of(noticeMore); got != 0 || more != 1 {
		t.Errorf("unlocked %d, more %d", got, more)
	}
}

// A dropped notice of a takeover is said again although the day's one has
// gone, at most once an hour.
func TestMailNoticeMoreAgain(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	more := mailTables(t)["en"]["mail."+noticeMore+".subject"]
	isMore := func(got []noticed) bool { return len(got) == 1 && got[0].subject == more }
	for range store.MailNoticesPerKind {
		n.tellAs(t, noticeKeyMade)
	}
	if got := n.tellAs(t, noticeKeyMade); !isMore(got) {
		t.Fatalf("the sixth key: %v", got)
	}
	n.clock.Add(61 * time.Minute)
	for i := range store.MailNoticesPerKind {
		if got := n.tellAs(t, noticePasswordChanged); len(got) != 1 || isMore(got) {
			t.Fatalf("password %d: %v", i, got)
		}
	}
	if got := n.tellAs(t, noticePasswordChanged); !isMore(got) {
		t.Errorf("the sixth password: %v", got)
	}
	if got := n.tellAs(t, noticePasswordChanged); len(got) != 0 {
		t.Errorf("within the hour: %v", got)
	}
	n.clock.Add(30 * time.Minute)
	if got := n.tellAs(t, noticeKeyMade); len(got) != 0 {
		t.Errorf("a kind of no takeover, again: %v", got)
	}
	n.clock.Add(31 * time.Minute)
	if got := n.tellAs(t, noticePasswordChanged); !isMore(got) {
		t.Errorf("an hour on: %v", got)
	}
}

// user adds a user with a verified address.
func (n *noticeRig) user(t *testing.T, name string) store.User {
	t.Helper()
	u, err := n.st.AddUser(t.Context(), store.User{Name: name, Role: store.RoleViewer}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	n.confirmed(t, u, name+"@example.org")
	return u
}

// sentTo waits for a mail to address.
func (n *noticeRig) sentTo(t *testing.T, address string) {
	t.Helper()
	testkit.Eventually(t, "a mail to "+address, func() bool {
		return slices.ContainsFunc(n.fake.Messages(), func(m smtpfake.Message) bool { return m.To[0] == address })
	})
}

// queueFor queues count notices of kind to u.
func (n *noticeRig) queueFor(t *testing.T, u store.User, kind string, count int) {
	t.Helper()
	for range count {
		n.add(t, outgoingMail{Kind: kind, To: u.Name + "@example.org", UserID: u.ID, Subject: "s", Body: "b\n"}, mailQueued)
	}
}

// Users who fill the server's budget of the hour do not hold another's first
// notice of a takeover.
func TestMailNoticeFirstOutsideTheBudget(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	for _, name := range []string{"ben", "cleo", "dan"} {
		u := n.user(t, name)
		for _, kind := range []string{noticePasswordChanged, noticeFactorReset, noticeAddressChanged} {
			n.queueFor(t, u, kind, store.MailNoticesPerKind)
		}
	}
	// the hour's 30, and the first of each of three kinds of three users
	n.reach(t, "the hour's mails", mailNoticesPerHour+9)
	n.step(t, "a pass with nothing to send", n.s.wakeMail)
	if got := len(n.fake.Messages()); got != mailNoticesPerHour+9 {
		t.Fatalf("%d mails in the hour", got)
	}
	n.queueFor(t, n.ann, noticePasswordChanged, 1)
	n.sentTo(t, "ann@example.org")
}

// A user's own notices of other kinds do not hold its first of a takeover.
func TestMailNoticeFirstOutsideTheShare(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	for range store.MailNoticesPerKind {
		n.tellAs(t, noticeKeyMade)
		n.tellAs(t, noticeKeyRekeyed)
	}
	if got := n.tellAs(t, noticePasswordChanged); len(got) != 1 {
		t.Errorf("%v", got)
	}
}

// The first of a takeover kind goes before everything, then the other news
// of a takeover and the one that says more were dropped, and among mails of
// one turn the user who has had the fewest goes first.
func TestMailNoticeTurns(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	ben := n.user(t, "ben")
	n.queueFor(t, ben, noticeKeyMade, 2)
	n.queueFor(t, ben, noticePasswordChanged, 1)
	sent := func(count int) {
		t.Helper()
		testkit.Eventually(t, "the mails sent", func() bool {
			rows := n.rows(t)
			return len(rows) == count && !slices.ContainsFunc(rows, func(m store.OutboxMail) bool { return m.State != store.MailSent })
		})
	}
	sent(3)
	n.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	n.queueFor(t, ben, noticeKeyMade, 1)
	// the pause is written: the mail taken is back in the queue, held
	testkit.Eventually(t, "the pause", func() bool {
		rows := n.rows(t)
		return n.mailLines(t) != "" && rows[3].State == store.MailQueued && !rows[3].HeldSince.IsZero()
	})
	n.queueFor(t, n.ann, noticeKeyMade, 1)
	n.queueFor(t, ben, noticeMore, 1)
	n.queueFor(t, ben, noticePasswordChanged, 1)
	n.queueFor(t, ben, noticeFactorReset, 1)
	n.fake.SetReply(smtpfake.AUTH, "")
	n.s.mailChanged()
	sent(8)
	var order []string
	for _, m := range n.fake.Messages()[3:] {
		for _, row := range n.rows(t) {
			if strings.Contains(m.Data, "Message-ID: "+row.MessageID) {
				order = append(order, row.Kind+" "+m.To[0])
			}
		}
	}
	want := []string{noticeFactorReset + " ben@example.org", noticeMore + " ben@example.org", noticePasswordChanged + " ben@example.org",
		noticeKeyMade + " ann@example.org", noticeKeyMade + " ben@example.org"}
	if !slices.Equal(order, want) {
		t.Errorf("sent %v, want %v", order, want)
	}
}

// The firsts of the takeover kinds have a reserve of their own, in which
// they wait: however many users there are, no more than it holds goes in an
// hour, and all of them within the day.
func TestMailNoticeReserveOfTheFirsts(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	const users = 25 // 75 firsts, past the hour's 60
	kinds := []string{noticePasswordChanged, noticeFactorReset, noticeAddressChanged}
	for i := range users {
		u := n.user(t, "u"+strconv.Itoa(i))
		for _, kind := range kinds {
			n.queueFor(t, u, kind, 1)
		}
	}
	// done counts the mails sent and held for a budget, and says whether
	// all that wait are held
	done := func() (count int, all bool) {
		count, all = len(n.fake.Messages()), true
		for _, m := range n.rows(t) {
			switch {
			case m.State == store.MailQueued && !m.HeldSince.IsZero():
				count++
			case m.State == store.MailQueued || m.State == store.MailSending:
				all = false
			}
		}
		return count, all
	}
	for hour, total := 1, users*len(kinds); ; hour++ {
		want := min(hour*mailFirstsPerHour, total)
		// a wait for each step: hundreds take long under the race detector
		for {
			had, all := done()
			if all && len(n.fake.Messages()) >= want {
				break
			}
			testkit.Eventually(t, "the next mail sent or held", func() bool {
				count, all := done()
				return count != had || all && len(n.fake.Messages()) >= want
			})
		}
		if got := len(n.fake.Messages()); got != want {
			t.Fatalf("hour %d: %d mails, want %d", hour, got, want)
		}
		if want == total {
			break
		}
		n.clock.Add(time.Hour)
		n.s.wakeMail()
	}
}

// reserveFree holds the firsts to a day's number too.
func TestMailNoticeReserveOfADay(t *testing.T) {
	t.Parallel()
	now := outboxStart
	var sent []store.OutboxMail
	for i := range mailFirstsPerDay {
		sent = append(sent, store.OutboxMail{ID: int64(i + 1), SentAt: now.Add(-20*time.Hour + time.Duration(i)*time.Second)})
	}
	if got := reserveFree(sent, nil, now); !got.Equal(sent[0].SentAt.Add(24 * time.Hour)) {
		t.Errorf("the day's: %v", got)
	}
	if got := reserveFree(sent, sent[:1], now); !got.IsZero() {
		t.Errorf("a counted mail takes of the reserve: %v", got)
	}
}

// One user's share of a day holds its mails, but not the one that says more
// were dropped, which does not count in it either.
func TestMailNoticeShareOfADay(t *testing.T) {
	t.Parallel()
	now := outboxStart
	var sent []store.OutboxMail
	for i := range mailNoticesPerDay / 3 {
		sent = append(sent, store.OutboxMail{Class: store.MailNotice, UserID: 7, Kind: noticeKeyMade, SentAt: now.Add(-20*time.Hour + time.Duration(i)*time.Minute)})
	}
	row := store.OutboxMail{Class: store.MailNotice, UserID: 7, Kind: noticeKeyMade}
	if got := shareFree(row, sent, now); !got.Equal(sent[0].SentAt.Add(24 * time.Hour)) {
		t.Errorf("the day's share: %v", got)
	}
	more := row
	more.Kind = noticeMore
	if got := shareFree(more, sent, now); !got.IsZero() {
		t.Errorf("the one that says more: held until %v", got)
	}
	sent[0].Kind = noticeMore
	if got := shareFree(row, sent, now); !got.IsZero() {
		t.Errorf("it counts: held until %v", got)
	}
}

// The line a restore asks of a notice is the one every language writes, and
// the one before it still counts.
func TestMailNoticeClosings(t *testing.T) {
	t.Parallel()
	var want []string
	for _, lang := range store.LabelLanguages {
		want = append(want, mailTables(t)[lang]["mail.notice.never"])
	}
	// today's lead, one of each language; those of before stay after them
	got := store.NoticeClosings()
	if len(got) < 2*len(want) {
		t.Fatalf("%q: the closings of before are gone", got)
	}
	current := slices.Clone(got[:len(want)])
	slices.Sort(current)
	slices.Sort(want)
	if !slices.Equal(current, want) {
		t.Errorf("%q, the texts %q", current, want)
	}
	// a mail that asks for a link to be opened is true to none of them
	for _, line := range got[:len(want)] {
		if slices.Contains(got[len(want):], line) {
			t.Errorf("%q is a closing of before", line)
		}
	}
}

// A removed address is told at itself, beside the mail with the link to drop
// it, which says that a separate mail told it so.
func TestMailNoticeAddressRemovedBesideItsRelease(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	got, released := releasesApart(t, n.told(t, func() { n.own(t, "") }))
	n.want(t, got, "ann@example.org", "ann", nil, noticeAddressRemoved)
	if !slices.Equal(released, []string{"ann@example.org"}) {
		t.Errorf("the release mail: to %v", released)
	}
}

// unvouched are the notices of got of an address whose provider account no
// longer confirms it, each as its recipient and the outcome its intro tells.
func unvouched(t *testing.T, got []noticed) []string {
	t.Helper()
	en := mailTables(t)["en"]
	var out []string
	for _, m := range got {
		if m.subject != en["mail."+noticeAddressUnvouched+".subject"] {
			continue
		}
		how := "?"
		for _, o := range []string{outcomeGone, outcomeKept} {
			if strings.Contains(m.body, en["mail."+noticeAddressUnvouched+"_"+o+".intro"]) {
				how = o
			}
		}
		if before, _, _ := strings.Cut(en["mail."+noticeAddressUnvouched+".intro"], "{until}"); strings.Contains(m.body, before) {
			how = outcomeRemoved
		}
		out = append(out, m.to+" "+how)
	}
	slices.Sort(out)
	return out
}

// An address that a provider's account confirmed stands on that account:
// where the account stops vouching for it, the address is told what became
// of it, and so is every address that gets the account's security notices.
func TestMailNoticeAddressGoesWithItsIdentity(t *testing.T) {
	t.Parallel()
	const bob, robert = "bob@example.org", "robert@example.org"
	for _, c := range []struct {
		how     string
		path    string // "" for the provider's switch
		remove  bool
		before  string
		notices []string
	}{
		{"unlinked", "unlink", true, "", []string{robert + " removed"}},
		{"unlinked", "unlink", true, bob, []string{bob + " gone", robert + " gone"}},
		{"unlinked and kept", "unlink", false, "", []string{robert + " kept"}},
		{"unlinked and kept", "unlink", false, bob, []string{bob + " kept", robert + " kept"}},
		{"provider deleted", "delete", true, "", []string{robert + " removed"}},
		{"provider deleted", "delete", true, bob, []string{bob + " gone", robert + " gone"}},
		{"provider deleted and kept", "delete", false, bob, []string{bob + " kept", robert + " kept"}},
		{"no longer counts", "", true, "", []string{robert + " removed"}},
		{"no longer counts and kept", "", false, "", []string{robert + " kept"}},
	} {
		t.Run(c.how+" "+c.before, func(t *testing.T) {
			t.Parallel()
			n := startNotices(t)
			// the store drops an address at its own time, which is the
			// host's: the rig's clock is brought up to it
			n.clock.Add(time.Since(n.clock.Now()))
			bobUser := n.sec.withProvider(t, "bob", store.RoleViewer)
			i, err := n.st.AddSubjectIdentity(t.Context(), bobUser.user.ID, "idp", "sub-other", 0)
			if err != nil {
				t.Fatal(err)
			}
			if c.before != "" {
				// through another identity than the one tried
				all, err := n.st.Identities(t.Context(), bobUser.user.ID)
				if err != nil {
					t.Fatal(err)
				}
				other := all[slices.IndexFunc(all, func(o store.Identity) bool { return o.ID != i.ID })].ID
				n.confirmedBy(t, bobUser.user, other, c.before)
				// the address waits, then the provider vouches for it
				if _, err := n.st.SetEmail(t.Context(), bobUser.user.ID, robert, n.clock.Now(), 0); err != nil {
					t.Fatal(err)
				}
			}
			n.confirmedBy(t, bobUser.user, i.ID, robert)
			got := n.told(t, func() {
				remove := strconv.FormatBool(c.remove)
				switch c.path {
				case "unlink":
					n.ok(t, 200, "DELETE", "/api/v1/users/bob/identities/"+strconv.FormatInt(i.ID, 10)+"?remove_address="+remove, n.olgaSession, "", n.olgaProof(t))
				case "delete":
					n.ok(t, 200, "DELETE", "/api/v1/providers/idp?remove_addresses="+remove, n.olgaSession, "", n.olgaProof(t))
				default:
					n.ok(t, 200, "PUT", "/api/v1/providers/idp", n.olgaSession, `{"email_counts":false,"remove_addresses":`+remove+`}`, n.olgaProof(t))
				}
			})
			// ann, who signs in by the same provider, is told of an address of
			// ann's own
			got, _ = releasesApart(t, got)
			got = slices.DeleteFunc(got, func(m noticed) bool { return strings.Contains(m.body, "“ann”") })
			if told := unvouched(t, got); !slices.Equal(told, c.notices) {
				t.Errorf("told %v, want %v; stored %+v", told, c.notices, n.stored(t, bobUser.user))
			}
			for _, m := range got {
				if strings.Contains(m.body, "http") {
					t.Errorf("a link: %q", m.body)
				}
			}
		})
	}
}

// What the server settles at its start is told as made by nobody: no line of
// who did it or from where.
func TestMailNoticeAddressUntiedByTheServer(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.clock.Add(time.Since(n.clock.Now()))
	identity := mailIdentityOf(t, n.st, n.ann.ID)
	got := n.told(t, func() {
		dropped := n.s.watchProviderAddresses(t.Context())
		if err := n.st.DeleteIdentity(t.Context(), n.ann.ID, identity, store.AddressRemove); err != nil {
			t.Fatal(err)
		}
		dropped(toldBy{cause: causeServer})
		n.s.wakeMail()
	})
	got, _ = releasesApart(t, got)
	if told := unvouched(t, got); !slices.Equal(told, []string{"ann@example.org removed"}) {
		t.Fatalf("told %v", got)
	}
	if body := got[0].body; strings.Contains(body, "Done ") || strings.Contains(body, "From the address") {
		t.Errorf("body %q", body)
	}
}

// What a restore took from its provider's account is told to the address,
// which stays in the account's list of those that get security notices.
func TestMailNoticeAddressUntiedByARestore(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.clock.Add(time.Since(n.clock.Now()))
	was := n.stored(t, n.ann)
	if err := n.st.DeleteIdentity(t.Context(), n.ann.ID, was.Identity, store.AddressRemove); err != nil {
		t.Fatal(err)
	}
	// the release mail of that removal is not what told counts
	n.releasesSent(t)
	is := n.stored(t, n.ann)
	r := httptest.NewRequest("POST", "/api/v1/server/restore", nil)
	res := serverbackup.Restored{Committed: true, Report: store.RestoreReport{Untied: []store.Untied{{UserID: n.ann.ID, Was: was, Is: is}}}}
	got, _ := releasesApart(t, n.told(t, func() { n.s.tellRestored(r, res) }))
	if told := unvouched(t, got); !slices.Equal(told, []string{"ann@example.org removed"}) {
		t.Errorf("told %v", got)
	}
}

// An address in between, which a further change within the seven days drops,
// is told of the change that drops it, though it gets nothing after.
func TestMailNoticeAddressDroppedInBetween(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	change := func(address string) []noticed {
		token := n.mailed(t, address, func() { n.own(t, address) })
		got, _ := releasesApart(t, n.told(t, func() {
			if code, why := n.redeem(t, n.annSession, token); code != 204 {
				t.Fatalf("redeem: %d %s", code, why)
			}
		}))
		slices.SortFunc(got, func(a, b noticed) int { return strings.Compare(a.to, b.to) })
		return got
	}
	change("b@example.org")
	got := change("c@example.org")
	var to []string
	for _, m := range got {
		if m.subject != mailTables(t)["en"]["mail."+noticeAddressChanged+".subject"] {
			t.Errorf("subject %q", m.subject)
		}
		to = append(to, m.to)
	}
	if !slices.Equal(to, []string{"ann@example.org", "b@example.org", "c@example.org"}) {
		t.Errorf("told %v", to)
	}
	// and no other notice reaches it after
	got = n.told(t, func() {
		n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", n.annSession, `{"label":"a"}`, n.annProof(t))
	})
	for _, m := range got {
		if m.to == "b@example.org" {
			t.Errorf("mailed to the one that went: %q", m.subject)
		}
	}
}

// Every security notice reaches the address before, and the release mail;
// no other kind does. An address that a change took from the account is
// admitted for a security notice alone.
func TestMailNoticeKindsReachTheAddressBefore(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.clock.Add(time.Since(n.clock.Now()))
	if _, err := n.st.SetEmail(t.Context(), n.ann.ID, "new@example.org", n.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	n.confirmed(t, n.ann, "new@example.org")
	ctx := t.Context()
	queue := func(kind, to string, former bool) mailQueueResult {
		t.Helper()
		res, err := n.s.queueMail(ctx, outgoingMail{Kind: kind, To: to, UserID: n.ann.ID, Subject: "s", Body: "b", former: former})
		if err != nil {
			t.Fatal(kind, err)
		}
		return res
	}
	notices := 0
	for kind, k := range mailKinds {
		if k.unverified {
			continue
		}
		notice := k.class == store.MailNotice
		if notice {
			notices++
		}
		if got := queue(kind, "ann@example.org", false) != mailUnverified; got != (notice || k.before) {
			t.Errorf("%s to the address before: admitted %v", kind, got)
		}
		if got := queue(kind, "gone@example.org", true) != mailUnverified; got != notice {
			t.Errorf("%s to an address a change took: admitted %v", kind, got)
		}
		if queue(kind, "gone@example.org", false) != mailUnverified {
			t.Errorf("%s to a stranger's address admitted", kind)
		}
	}
	if notices < len(store.NoticeKinds()) {
		t.Errorf("%d kinds of notices", notices)
	}
}

// The release mail is no security notice: it goes with the notices switched
// off.
func TestMailNoticesOffLeavesTheReleaseMail(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	if _, _, err := n.st.SetMail(t.Context(), func(m *store.Mail) error { m.NoticesOff = true; return nil }, nil, 0); err != nil {
		t.Fatal(err)
	}
	n.s.mailChanged()
	got, released := releasesApart(t, n.told(t, func() { n.own(t, "") }))
	if len(got) != 0 || !slices.Equal(released, []string{"ann@example.org"}) {
		t.Errorf("notices %v, release mails to %v", got, released)
	}
}

// An old address dropped by its link is told to the address in effect alone;
// where a removal left none, nobody is told.
func TestMailNoticeAddressReleased(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	token := n.mailed(t, "new@example.org", func() { n.own(t, "new@example.org") })
	release := n.mailed(t, "ann@example.org", func() {
		if code, why := n.redeem(t, n.annSession, token); code != 204 {
			t.Fatalf("redeem: %d %s", code, why)
		}
	})
	got := n.told(t, func() {
		if code, why := n.releaseCall(t, redeemRoute, n.annSession, release); code != 204 {
			t.Fatalf("release: %d %s", code, why)
		}
	})
	n.want(t, got, "new@example.org", "ann", []string{release, "ann@example.org"}, noticeAddressReleased)

	release = n.mailed(t, "new@example.org", func() { n.own(t, "") })
	got = n.told(t, func() {
		if code, why := n.releaseCall(t, redeemRoute, n.annSession, release); code != 204 {
			t.Fatalf("release after a removal: %d %s", code, why)
		}
	})
	if len(got) != 0 {
		t.Errorf("no address in effect: %v", got)
	}
}
