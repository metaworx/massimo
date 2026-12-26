// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The security notices (mail_notices.go; AP Mail v1.0, Block 7): one for
// each event, against the fake smarthost, with its address and its actor.

import (
	"encoding/json"
	"fmt"
	"mime"
	netmail "net/mail"
	"slices"
	"strconv"
	"strings"
	"testing"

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
}

func startNotices(t *testing.T) *noticeRig {
	t.Helper()
	a := startAddress(t)
	n := &noticeRig{addressRig: a, sec: secondRig{rig: a.rig, st: a.st, opts: a.o, clock: &askClock{at: a.askAt}}}
	n.confirmed(t, a.ann, "ann@example.org")
	return n
}

// confirmed gives u a verified address, as a provider's counts.
func (n *noticeRig) confirmed(t *testing.T, u store.User, address string) {
	t.Helper()
	if took, err := n.st.ProviderEmail(t.Context(), u.ID, address, n.clock.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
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
	want := sent + len(n.rows(t)) - rows
	testkit.Eventually(t, "the notices sent", func() bool { return len(n.fake.Messages()) >= want })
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
		lines := []string{"The account's login name: ann\r\n", "When: 2026-", "From the address: 127.0.0.1\r\n"}
		if by != "" {
			lines = append(lines, "Done by: "+by+"\r\n")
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
	n.want(t, got, "ann@example.org", "ann", []string{"new-placeholder-3", shown.Code}, noticePasswordSet)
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
	n.want(t, got, "ann@example.org", "ann", codes, noticeRecoveryUsed)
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
	n.want(t, got, "ann@example.org", "ann", []string{key.Token}, noticeKeyMade)
	if len(got) == 1 && !strings.Contains(got[0].body, "Key: heating script\r\n") {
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
		n.want(t, got, "ann@example.org", by, []string{"other@example.org", "another@example.org"}, kind)
		if len(got) == 1 && !strings.Contains(got[0].body, "Provider: Family cloud\r\n") {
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
// every notice goes to while the one before lasts), a removal to the one
// removed; a first address is no change.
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
	slices.SortFunc(got, func(a, b noticed) int { return strings.Compare(a.to, b.to) })
	if len(got) != 2 {
		t.Fatalf("notices: %v", got)
	}
	n.want(t, got[:1], "ann@example.org", "ann", []string{token, "new@example.org"}, noticeAddressChanged)
	n.want(t, got[1:], "new@example.org", "ann", []string{token}, noticeAddressChanged)
	// while the one before lasts, every notice goes to it too
	got = n.told(t, func() {
		n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", n.annSession, `{"label":"a"}`, n.annProof(t))
	})
	if to := []string{got[0].to, got[1].to}; len(got) != 2 || !slices.Contains(to, "ann@example.org") || !slices.Contains(to, "new@example.org") {
		t.Errorf("a notice within seven days: %v", to)
	}
	// removed: in effect, and the only one that receives, for seven days
	got = n.told(t, func() { n.own(t, "") })
	n.want(t, got, "new@example.org", "ann", nil, noticeAddressRemoved)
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
	got := n.told(t, func() { bob.signIn(t, "robert@example.org") })
	var to []string
	for _, m := range got {
		to = append(to, m.to)
		if m.subject != mailTables(t)["en"]["mail."+noticeAddressChanged+".subject"] || !strings.Contains(m.body, "Done by: bob\r\n") {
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
	for i := range store.MailNoticesPerKind + 1 {
		got := n.told(t, key)
		if want := 1; i == store.MailNoticesPerKind {
			want = 0
			if len(got) != want {
				t.Errorf("over the limit: %v", got)
			}
		} else if len(got) != want {
			t.Fatalf("key %d: %v", i, got)
		}
	}
	// the limit is the kind's alone
	got := n.told(t, func() {
		n.ok(t, 200, "PUT", ownRoute, n.annSession, `{"password":"new-placeholder-1","current_password":"`+annPassword+`"}`, "")
	})
	n.want(t, got, "ann@example.org", "ann", nil, noticePasswordChanged)
	// a smarthost that refuses, and mail switched off
	n.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"password":""}`, n.olgaProof(t))
	n.s.notices.Wait()
	n.put(t, `{"on":false}`)
	n.ok(t, 201, "POST", "/api/v1/users/ann/tokens", n.olgaSession, `{"label":"b"}`, n.olgaProof(t))
	n.s.notices.Wait()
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
	if len(got) != 1 || got[0].subject != mailTables(t)["de"]["mail."+noticeKeyMade+".subject"] || !strings.Contains(got[0].body, "Anmeldename des Kontos: ann\r\n") {
		t.Errorf("%v", got)
	}
	n.noAddress(t)
}
