// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The mailed links (mail_links.go; AP Mail v1.0, Block 5): their token, one
// refusal, single use, expiry, limits, the public address and what is kept
// of them. The kinds are the tests' own: the blocks that add the acts are
// not built.

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
)

const (
	linkPublic   = "https://massimo.example.org/"
	openRoute    = "/api/v1/mail-links/open"
	regRoute     = "/api/v1/mail-links/register"
	redeemRoute  = "/api/v1/mail-links/redeem"
	linkKindBare = "bare" // a kind no redeem serves
)

// linkRig is a server with mail set up and a public address, whose links'
// acts count their calls.
type linkRig struct {
	*outboxRig
	ann     store.User
	annKey  string
	acts    atomic.Int64
	actFail atomic.Bool
	// actRefuse makes the act refuse, as a block's check of its own would.
	actRefuse atomic.Bool
}

func startLinks(t *testing.T, change ...func(*Options)) *linkRig {
	t.Helper()
	l := &linkRig{}
	act := func(*Server, context.Context, *sql.Tx, store.MailLink) error {
		if l.actFail.Load() {
			return errors.New("the act failed")
		}
		if l.actRefuse.Load() {
			return refuse(409, codeMailNoPublicAddress)
		}
		l.acts.Add(1)
		return nil
	}
	edit := func(o *Options) {
		o.PublicURL = linkPublic
		o.linkKinds = map[string]linkKind{
			store.LinkReset:  {life: 30 * time.Minute, register: true, act: act},
			store.LinkVerify: {life: 24 * time.Hour, session: true, act: act},
			linkKindBare:     {life: time.Hour},
		}
		o.mailKinds["linked"] = mailKind{class: store.MailNormal, link: true, unverified: true}
		for _, c := range change {
			c(o)
		}
	}
	l.outboxRig = startOutbox(t, smtpfake.Options{}, edit)
	l.annKey, l.ann = keyWithPassword(t, l.st, "ann", store.RoleViewer, "ann's password 1")
	return l
}

// link makes a link of kind for ann and returns its token.
func (l *linkRig) link(t *testing.T, kind string) string {
	t.Helper()
	got, err := l.s.newMailLink(t.Context(), kind, l.ann.ID, "ann@example.org", time.Minute*10)
	if err != nil {
		t.Fatal(err)
	}
	token, ok := strings.CutPrefix(got, linkPublic+"#mail=")
	if !ok {
		t.Fatalf("link %q", got)
	}
	return token
}

// postFrom sends a body of a link route from the address addr, and returns the
// status and the answer.
func (l *linkRig) postFrom(path, addr, bearer string, body map[string]any) (int, string) {
	raw, _ := json.Marshal(body)
	rec := sendFrom(l.s, "POST", path, addr, bearer, string(raw))
	return rec.Code, rec.Body.String()
}

// next is a caller's address of its own, so that no test's refusals lock
// another's out.
var linkCallers atomic.Int64

func nextCaller() string {
	n := linkCallers.Add(1)
	return "198.51." + itoa(n/250) + "." + itoa(n%250+1) + ":4000"
}

func (l *linkRig) open(token string) (int, string) {
	return l.postFrom(openRoute, nextCaller(), "", map[string]any{"token": token})
}

func (l *linkRig) redeem(token, purpose string) (int, string) {
	return l.postFrom(redeemRoute, nextCaller(), "", map[string]any{"token": token, "purpose": purpose})
}

func (l *linkRig) wantGone(t *testing.T, what string, code int, body string) {
	t.Helper()
	if code != 404 || answerCode(body) != "mail_link_gone" {
		t.Errorf("%s: %d %s, want 404 mail_link_gone", what, code, body)
	}
}

// The token is 32 random bytes, and the store holds its hash alone.
func TestMailLinkKeepsHashOnly(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	token := l.link(t, store.LinkReset)
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != 32 {
		t.Fatalf("token %q: %d bytes, %v", token, len(raw), err)
	}
	if other := l.link(t, store.LinkVerify); other == token {
		t.Error("two links with one token")
	}
	var row string
	if err := l.db(t).QueryRow(`SELECT kind || '|' || address || '|' || hash || '|' || expires_at || '|' || password_changed_at || '|' || created_at FROM mail_links WHERE kind = ?`, store.LinkReset).Scan(&row); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(row, "|"+store.LinkHash(token)+"|") || strings.Contains(row, token) {
		t.Errorf("the row: %s", row)
	}
}

// open and register consume nothing, and no GET does anything.
func TestMailLinkOpenConsumesNothing(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	token := l.link(t, store.LinkReset)
	for range 3 {
		code, body := l.open(token)
		var v linkView
		if json.Unmarshal([]byte(body), &v); code != 200 || v != (linkView{Purpose: "reset", User: "ann", Name: "ann"}) {
			t.Fatalf("open: %d %s", code, body)
		}
	}
	if code, body := l.postFrom(regRoute, nextCaller(), "", map[string]any{"token": token, "request": registrationRequest(t)}); code != 200 || !strings.Contains(body, `"response":`) {
		t.Fatalf("register: %d %s", code, body)
	}
	for _, path := range []string{openRoute, regRoute, redeemRoute} {
		if code, _ := callAPI(t, l.ts, "GET", path+"?token="+token, "", ""); code != 405 && code != 404 {
			t.Errorf("GET %s: %d", path, code)
		}
	}
	if n := l.acts.Load(); n != 0 {
		t.Fatalf("%d acts before a redeem", n)
	}
	if code, body := l.redeem(token, "reset"); code != 204 || l.acts.Load() != 1 {
		t.Fatalf("redeem: %d %s, %d acts", code, body, l.acts.Load())
	}
}

// Of two redeems of one token, one succeeds, and the act runs once.
func TestMailLinkRedeemedOnce(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	token := l.link(t, store.LinkReset)
	codes := make([]int, 2)
	var wg sync.WaitGroup
	for i := range codes {
		addr := nextCaller()
		wg.Go(func() {
			codes[i], _ = l.postFrom(redeemRoute, addr, "", map[string]any{"token": token, "purpose": "reset"})
		})
	}
	wg.Wait()
	if codes[0]+codes[1] != 204+404 || l.acts.Load() != 1 {
		t.Errorf("codes %v, %d acts", codes, l.acts.Load())
	}
}

// An act that fails keeps the link.
func TestMailLinkFailedActKeepsIt(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	token := l.link(t, store.LinkReset)
	l.actFail.Store(true)
	if code, body := l.redeem(token, "reset"); code != 500 {
		t.Fatalf("redeem: %d %s", code, body)
	}
	l.actFail.Store(false)
	if code, body := l.redeem(token, "reset"); code != 204 {
		t.Fatalf("redeem again: %d %s", code, body)
	}
}

// Unknown, used, expired, replaced, wrong-kind, a disabled user's: one
// refusal, the same text.
func TestMailLinkOneRefusal(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	answers := map[string]string{}
	refused := func(what string, code int, body string) {
		t.Helper()
		l.wantGone(t, what, code, body)
		answers[body] = what
	}
	code, body := l.open("no such token")
	refused("unknown", code, body)
	used := l.link(t, store.LinkReset)
	if code, body := l.redeem(used, "reset"); code != 204 {
		t.Fatalf("redeem: %d %s", code, body)
	}
	code, body = l.redeem(used, "reset")
	refused("used", code, body)
	old := l.link(t, store.LinkReset)
	l.link(t, store.LinkReset)
	code, body = l.open(old)
	refused("replaced", code, body)
	verify := l.link(t, store.LinkVerify)
	code, body = l.redeem(verify, "reset")
	refused("wrong kind", code, body)
	code, body = l.redeem(verify, "")
	refused("no kind", code, body)
	code, body = l.postFrom(regRoute, nextCaller(), "", map[string]any{"token": verify, "request": registrationRequest(t)})
	refused("register for no reset", code, body)
	bare := l.link(t, linkKindBare)
	code, body = l.redeem(bare, linkKindBare)
	refused("a kind no redeem serves", code, body)
	expiring := l.link(t, store.LinkReset)
	l.clock.Add(10*time.Minute - time.Second)
	if code, body := l.open(expiring); code != 200 {
		t.Fatalf("before its end: %d %s", code, body)
	}
	l.clock.Add(time.Second)
	code, body = l.open(expiring)
	refused("expired", code, body)
	gone := l.link(t, store.LinkReset)
	if _, err := l.st.UpdateUser(t.Context(), "ann", func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	code, body = l.redeem(gone, "reset")
	refused("disabled", code, body)
	if len(answers) != 1 {
		t.Errorf("answers differ: %v", answers)
	}
	if n := l.acts.Load(); n != 1 {
		t.Errorf("%d acts", n)
	}
}

// A link that confirms an address takes the user's own session, and no
// redeem makes one.
func TestMailLinkNeedsOwnSession(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	_, bob := keyWithPassword(t, l.st, "bob", store.RoleViewer, "bob's password 1")
	token := l.link(t, store.LinkVerify)
	code, body := l.open(token)
	if code != 200 || !strings.Contains(body, `"sign_in": true`) {
		t.Fatalf("open: %d %s", code, body)
	}
	body2 := map[string]any{"token": token, "purpose": "verify"}
	for what, bearer := range map[string]string{"no session": "", "another's": signedIn(t, l.st, bob.Name), "an API key": l.annKey} {
		if code, body := l.postFrom(redeemRoute, nextCaller(), bearer, body2); code != 403 || answerCode(body) != "mail_link_sign_in" {
			t.Errorf("%s: %d %s", what, code, body)
		}
	}
	code, body = l.postFrom(redeemRoute, nextCaller(), signedIn(t, l.st, "ann"), body2)
	if code != 204 || body != "" || l.acts.Load() != 1 {
		t.Errorf("ann's own session: %d %q, %d acts", code, body, l.acts.Load())
	}
}

// Without an https public address no link is made and no mail that holds one
// is queued.
func TestMailLinkNeedsHTTPS(t *testing.T) {
	t.Parallel()
	for name, public := range map[string]string{"none": "", "plain": "http://massimo.example.org", "the loopback": "https://localhost/"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			l := startLinks(t, func(o *Options) { o.PublicURL = public })
			_, err := l.s.newMailLink(t.Context(), store.LinkReset, l.ann.ID, "ann@example.org", time.Minute)
			var he *httpError
			if !errors.As(err, &he) || he.status != 409 || !strings.Contains(err.Error(), "MASSIMO_PUBLIC_URL") {
				t.Errorf("a link: %v", err)
			}
			m := testMail("ann")
			m.Kind = "linked"
			l.add(t, m, mailNoAddress)
			if rows := l.rows(t); len(rows) != 0 {
				t.Errorf("queued: %v", rows)
			}
			var v mailView
			if code := getJSON(t, l.ts, "secret", mailRoute, &v); code != 200 || v.PublicURL != "" {
				t.Errorf("settings: %d %+v", code, v)
			}
		})
	}
	t.Run("https", func(t *testing.T) {
		t.Parallel()
		l := startLinks(t)
		m := testMail("ann")
		m.Kind = "linked"
		l.queue(t, m)
		var v mailView
		if code := getJSON(t, l.ts, "secret", mailRoute, &v); code != 200 || v.PublicURL != linkPublic {
			t.Errorf("settings: %d %+v", code, v)
		}
	})
}

// A request's Host and forwarding headers change no link.
func TestMailLinkHostFromSettingsAlone(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	forged := testkit.WithHeaders(map[string]string{"X-Forwarded-Host": "evil.example.org", "X-Forwarded-Proto": "https"})
	for _, path := range []string{mailRoute, "/api/v1/me"} {
		testkit.Request(t, l.ts.URL, "GET", path, "secret", "", testkit.WithHost("evil.example.org"), forged)
	}
	_, body := testkit.Request(t, l.ts.URL, "GET", mailRoute, "secret", "", testkit.WithHost("evil.example.org"), forged)
	if strings.Contains(body, "evil.example.org") || !strings.Contains(body, `"public_url": "`+linkPublic+`"`) {
		t.Errorf("settings: %s", body)
	}
	l.link(t, store.LinkReset) // checks the host
}

// The sixth registration finds the link void.
func TestMailLinkSixthRegisterVoids(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	token := l.link(t, store.LinkReset)
	for i := range 5 {
		if code, body := l.postFrom(regRoute, nextCaller(), "", map[string]any{"token": token, "request": registrationRequest(t)}); code != 200 {
			t.Fatalf("register %d: %d %s", i+1, code, body)
		}
	}
	code, body := l.postFrom(regRoute, nextCaller(), "", map[string]any{"token": token, "request": registrationRequest(t)})
	l.wantGone(t, "the sixth", code, body)
	code, body = l.open(token)
	l.wantGone(t, "open after", code, body)
}

// The refusals of the addresses of one IPv6 /64 share their count.
func TestMailLinkFailuresCountBySlash64(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	token := l.link(t, store.LinkReset)
	var locked bool
	for i := range 20 {
		addr := "[2001:db8:0:1::" + itoa(int64(i+1)) + "]:4000"
		code, body := l.postFrom(openRoute, addr, "", map[string]any{"token": "no such token"})
		if code == 429 {
			if answerCode(body) != "address_locked_out" {
				t.Fatalf("%d %s", code, body)
			}
			locked = true
			break
		}
	}
	if !locked {
		t.Fatal("the /64 was never locked out")
	}
	if code, body := l.postFrom(openRoute, "[2001:db8:0:1::999]:4000", "", map[string]any{"token": token}); code != 429 {
		t.Errorf("another address of the /64: %d %s", code, body)
	}
	if code, body := l.postFrom(openRoute, "[2001:db8:0:2::1]:4000", "", map[string]any{"token": token}); code != 200 {
		t.Errorf("another /64: %d %s", code, body)
	}
}

// Registrations count against the address, an IPv6 client's /64, in a count
// of their own: past it there are no more, and a right one is no failed
// sign-in, so the lockout is left as it was.
func TestMailLinkRegistrationsCountByAddress(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	var token string
	register := func(addr string) (int, string) {
		return l.postFrom(regRoute, addr, "", map[string]any{"token": token, "request": registrationRequest(t)})
	}
	for i := range linkRegisterPerAddress {
		if i%linkRegisterMost == 0 {
			token = l.link(t, store.LinkReset)
		}
		if code, body := register("[2001:db8:0:1::" + itoa(int64(i+1)) + "]:4000"); code != 200 {
			t.Fatalf("register %d: %d %s", i+1, code, body)
		}
	}
	token = l.link(t, store.LinkReset)
	if code, body := register("[2001:db8:0:1::999]:4000"); code != 429 || answerCode(body) != "mail_link_limit" {
		t.Errorf("over the address's registrations: %d %s", code, body)
	}
	if code, body := l.postFrom(openRoute, "[2001:db8:0:1::999]:4000", "", map[string]any{"token": token}); code != 200 {
		t.Errorf("the address is not locked out: %d %s", code, body)
	}
	if code, body := register("[2001:db8:0:2::1]:4000"); code != 200 {
		t.Errorf("another /64: %d %s", code, body)
	}
}

// One address makes so many requests, and no more.
func TestMailLinkRequestLimits(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	token := l.link(t, store.LinkReset)
	body := map[string]any{"token": token}
	for i := range linkPerAddress {
		if code, text := l.postFrom(openRoute, "203.0.113.7:1", "", body); code != 200 {
			t.Fatalf("request %d: %d %s", i+1, code, text)
		}
	}
	if code, text := l.postFrom(openRoute, "203.0.113.7:1", "", body); code != 429 || answerCode(text) != "mail_link_limit" {
		t.Errorf("over the address's: %d %s", code, text)
	}
}

// The limit of all addresses is of refused tokens alone: junk from many
// addresses does not stop a usable link from another.
func TestMailLinkJunkStopsNoLink(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	l.s.linkAll.mu.Lock()
	l.s.linkAll.burst = 2
	l.s.linkAll.mu.Unlock()
	for range 2 {
		code, body := l.open("junk")
		l.wantGone(t, "junk", code, body)
	}
	for range 3 {
		if code, body := l.open("junk"); code != 429 || answerCode(body) != "mail_link_limit" {
			t.Fatalf("junk over all: %d %s", code, body)
		}
	}
	token := l.link(t, store.LinkReset)
	if code, body := l.open(token); code != 200 {
		t.Fatalf("open: %d %s", code, body)
	}
	if code, body := l.postFrom(regRoute, nextCaller(), "", map[string]any{"token": token, "request": registrationRequest(t)}); code != 200 {
		t.Fatalf("register: %d %s", code, body)
	}
	if code, body := l.redeem(token, "reset"); code != 204 {
		t.Fatalf("redeem: %d %s", code, body)
	}
}

// Refused redeems are counted per address and minute, in one row, however
// many come.
func TestMailLinkRefusedRedeemsAuditedOnce(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	for range 100 {
		l.postFrom(redeemRoute, "203.0.113.9:1", "", map[string]any{"token": "junk", "purpose": "reset"})
	}
	l.s.linkRefusals.close() // writes the minute's row now
	var found []auditView
	for _, row := range auditRows(t, l.ts, "secret", "?limit=1000") {
		if row.Action == "mail_link.redeem" {
			found = append(found, row)
		}
	}
	if len(found) != 1 || detailOf(t, found[0])["count"] != float64(100) {
		t.Errorf("rows: %d, %+v", len(found), found)
	}
}

// A refused redeem and a refused revoke by code from one address within a
// minute have a row each, whichever came first.
func TestMailLinkRefusalsApartFromRevokeByCode(t *testing.T) {
	t.Parallel()
	for _, linkFirst := range []bool{true, false} {
		l := startLinks(t)
		const addr = "203.0.113.10:1"
		redeem := func() { l.postFrom(redeemRoute, addr, "", map[string]any{"token": "junk", "purpose": "reset"}) }
		revoke := func() { l.postFrom("/api/v1/tokens/revoke", addr, "", map[string]any{"code": "junk"}) }
		if linkFirst {
			redeem()
			revoke()
			revoke()
		} else {
			revoke()
			revoke()
			redeem()
		}
		l.s.linkRefusals.close()
		l.s.codeRefusals.close()
		counts := map[string]any{}
		for _, row := range auditRows(t, l.ts, "secret", "?limit=1000") {
			if row.Action == "mail_link.redeem" || row.Action == "token.revoke_code" {
				counts[row.Action] = detailOf(t, row)["count"]
			}
		}
		if len(counts) != 2 || counts["mail_link.redeem"] != float64(1) || counts["token.revoke_code"] != float64(2) {
			t.Errorf("link first %v: %v", linkFirst, counts)
		}
	}
}

// What an act refuses keeps the link and counts against the address, so that
// nothing it checks can be guessed past the lockout.
func TestMailLinkActRefusalCounted(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	token := l.link(t, store.LinkReset)
	l.actRefuse.Store(true)
	body := map[string]any{"token": token, "purpose": "reset"}
	var locked bool
	for range linkPerAddress {
		code, text := l.postFrom(redeemRoute, "203.0.113.8:1", "", body)
		if code == 429 && answerCode(text) == "address_locked_out" {
			locked = true
			break
		}
		if code != 409 {
			t.Fatalf("redeem: %d %s", code, text)
		}
	}
	if !locked {
		t.Fatal("never locked out")
	}
	l.actRefuse.Store(false)
	if code, text := l.redeem(token, "reset"); code != 204 {
		t.Errorf("the link is kept: %d %s", code, text)
	}
}

// The kinds' longest lives, which no link passes.
func TestMailLinkLifetimes(t *testing.T) {
	t.Parallel()
	l := startLinks(t, func(o *Options) { o.linkKinds = nil })
	want := map[string]time.Duration{store.LinkVerify: 24 * time.Hour, store.LinkReset: 30 * time.Minute, store.LinkInvite: 7 * 24 * time.Hour,
		store.LinkRelease: 7 * 24 * time.Hour}
	if len(linkKinds) != len(want) {
		t.Errorf("%d kinds", len(linkKinds))
	}
	for kind, life := range want {
		if got := linkKinds[kind].life; got != life {
			t.Errorf("%s: %s, want %s", kind, got, life)
		}
		if _, err := l.s.newMailLink(t.Context(), kind, l.ann.ID, "ann@example.org", life+time.Second); err == nil {
			t.Errorf("%s: a longer life made a link", kind)
		}
		if _, err := l.s.newMailLink(t.Context(), kind, l.ann.ID, "ann@example.org", life); err != nil {
			t.Errorf("%s: %v", kind, err)
		}
	}
}

// A session that has given no second factor where its user needs one
// confirms no address; the link is kept for the full one.
func TestMailLinkLimitedSession(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) {
		o.PublicURL = linkPublic
		o.linkKinds = map[string]linkKind{store.LinkVerify: {life: time.Hour, session: true,
			act: func(*Server, context.Context, *sql.Tx, store.MailLink) error { return nil }}}
	})
	olga, _ := r.withSecond(t, "olga", store.RoleOwner)
	link, err := r.s.newMailLink(t.Context(), store.LinkVerify, olga.ID, "olga@example.org", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"token":"` + strings.TrimPrefix(link, linkPublic+"#mail=") + `","purpose":"verify"}`
	if code, text := callAPI(t, r.ts, "POST", redeemRoute, r.session(t, olga, false), body); code != 403 || answerCode(text) != "2fa_full_session" {
		t.Errorf("a limited session: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", redeemRoute, r.session(t, olga, true), body); code != 204 {
		t.Errorf("a full one: %d %s", code, text)
	}
}

// A server without a store says so, as the other routes of users do.
func TestMailLinkNoStore(t *testing.T) {
	t.Parallel()
	ts := startServer(t).ts
	for _, path := range []string{openRoute, regRoute, redeemRoute} {
		if code, text := callAPI(t, ts, "POST", path, "", "{}"); code != 503 || answerCode(text) != "user_no_store" {
			t.Errorf("%s: %d %s", path, code, text)
		}
	}
}

// The token is in no log line, audit row or URL the server received: the
// link holds it in the fragment alone, and the routes take it in the body.
func TestMailLinkTokenKeptNowhere(t *testing.T) {
	t.Parallel()
	l := startLinks(t)
	token := l.link(t, store.LinkReset)
	request := registrationRequest(t)
	l.open(token)
	l.postFrom(regRoute, nextCaller(), "", map[string]any{"token": token, "request": request})
	l.redeem(token, "verify")
	l.redeem(token, "reset")
	l.redeem(token, "reset")
	code, text := callAPI(t, l.ts, "GET", "/api/v1/audit", "secret", "")
	if code != 200 || !strings.Contains(text, "mail_link.redeem") {
		t.Fatalf("audit: %d %s", code, text)
	}
	if strings.Contains(text, token) || strings.Contains(text, "#mail=") {
		t.Errorf("the token in the audit: %s", text)
	}
	for _, rec := range l.log.Since(0, func(testkit.Record) bool { return true }) {
		if strings.Contains(rec.Line, token) {
			t.Errorf("the token in the log: %s", rec.Line)
		}
	}
}

// registrationRequest is the first message of a password's registration, as
// the page sends it.
func registrationRequest(t *testing.T) string {
	t.Helper()
	req, err := opaqueClient(t).RegistrationInit([]byte("a new password 1"))
	if err != nil {
		t.Fatal(err)
	}
	return opaqueB64.EncodeToString(req.Serialize())
}
