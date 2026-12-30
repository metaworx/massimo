// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Every user asked to confirm their address again (POST
// /api/v1/auth/confirm-addresses; AP IncidentTools v1.3, Block 9): what the
// button does, what gets no mail then, and how an address is confirmed.

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// confirmAgain runs the step as the command line does.
func (n *noticeRig) confirmAgain(t *testing.T) store.Invalidation {
	t.Helper()
	done, err := n.st.ConfirmAddressesAgain(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return done
}

// waits fails the test unless u's address waits to be confirmed as address,
// with none verified.
func (n *noticeRig) waits(t *testing.T, u store.User, address string) {
	t.Helper()
	if e := n.stored(t, u); e.Verified() != "" || e.Email != "" || e.Pending != address {
		t.Fatalf("%s: %+v, want %s waiting", u.Name, e, address)
	}
}

// The button sets every verified address back, the presser's own too, mails
// nobody, and records a count and no address.
func TestConfirmAddressesButton(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmed(t, n.olga, "olga@example.org")

	var plan invalidationView
	if code := getJSON(t, n.ts, n.olgaSession, invalidationPath+"?step=addresses", &plan); code != 200 || plan.Addresses != 2 || plan.Waiting != 0 || plan.Sessions != 0 {
		t.Fatalf("plan: %d %+v", code, plan)
	}
	var done invalidatedView
	got := n.told(t, func() {
		text := n.ok(t, 200, "POST", confirmPath, n.olgaSession, `{}`, n.olgaProof(t))
		if err := json.Unmarshal([]byte(text), &done); err != nil {
			t.Fatal(err)
		}
	})
	if done.Addresses != 2 || done.Sessions != 0 || len(done.Owners) != 0 || len(got) != 0 || n.waiting(t) {
		t.Errorf("done %+v, mails %v, a notice waiting %v", done, got, n.waiting(t))
	}
	n.waits(t, n.ann, "ann@example.org")
	n.waits(t, n.olga, "olga@example.org")
	// the sessions stay
	for _, session := range []string{n.olgaSession, n.annSession} {
		if status, body := callAPI(t, n.ts, "GET", "/api/v1/me", session, ""); status != 200 {
			t.Errorf("a session: %d %s", status, body)
		}
	}
	_, rows := callAPI(t, n.ts, "GET", "/api/v1/audit?limit=1000", n.olgaKey, "")
	_, lines := callAPI(t, n.ts, "GET", "/api/v1/log?kind=invalidated", n.olgaKey, "")
	squeezed := strings.ReplaceAll(lines, " ", "")
	for _, want := range []string{`"step":"addresses"`, `"addresses":2`, `"by":"olga"`} {
		if !strings.Contains(squeezed, want) {
			t.Errorf("the log's line lacks %s: %s", want, lines)
		}
	}
	if !strings.Contains(rows, "auth.confirm_addresses") {
		t.Errorf("no row: %s", rows)
	}
	if strings.Contains(lines, "@example.org") {
		t.Errorf("an address in the line: %s", lines)
	}
	for _, row := range doneRows(t, switchRig{rig: n.rig}, "auth.confirm_addresses") {
		if strings.Contains(row, "@example.org") {
			t.Errorf("an address in the row: %s", row)
		}
	}
}

// The notices an address got today as the verified one do not hold back the
// link that confirms it again (D31-D's share of an unverified address).
func TestConfirmAddressesThenTheLinkAfterNotices(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	for _, kind := range []string{noticePasswordSet, noticePasswordChanged, noticeFactorOn, noticeFactorOff} {
		n.tellAs(t, kind)
	}
	n.confirmAgain(t)
	session := signedIn(t, n.st, "ann")
	n.mailed(t, "ann@example.org", func() {
		if got := n.call(t, "POST", ownVerify, session, "", ""); got.status != 200 || got.EmailMail != emailMailSent {
			t.Fatalf("send: %d %s", got.status, got.text)
		}
	})
}

// Until confirmed there is no notice of a change and no mail after a later
// invalidation; the address before, still live, gets that one.
func TestConfirmAddressesThenNoNotice(t *testing.T) {
	t.Parallel()
	n := startUntold(t)
	n.confirmed(t, n.olga, "olga@example.org")
	// ann: new@ verified, ann@ is the address before
	n.verify(t, "new@example.org")
	n.releasesSent(t)
	n.confirmAgain(t)
	got := n.told(t, func() {
		n.stepped(t, store.StepSessions)
		n.s.tellInvalidated(t.Context())
	})
	invalidated(t, got, store.StepSessions, nil, "ann@example.org")

	got = n.told(t, func() {
		if _, err := n.st.SetFactor(t.Context(), n.olga.ID, secondSecret, 0); err != nil {
			t.Fatal(err)
		}
		n.s.tellAccount(n.olga.ID, noticeFactorAsked, toldBy{cause: causeSignIn}, nil)
	})
	if len(got) != 0 {
		t.Errorf("a notice to an address to be confirmed: %v", got)
	}
}

// Until confirmed the reset by mail mails nothing, by name or by address.
func TestConfirmAddressesThenNoReset(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.confirmAgain(t)
	for _, name := range []string{"ann", "ann@example.org"} {
		if code, body := r.ask(t, name); code != 204 && code != 200 && code != 202 {
			t.Fatalf("ask: %d %s", code, body)
		}
	}
	if mails := r.resetMails(t); len(mails) != 0 {
		t.Errorf("reset mails: %+v", mails)
	}
}

// Until confirmed a manager is not mailed of a request for a factor's reset.
func TestConfirmAddressesThenNoManagerMail(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	a.confirmAgain(t)
	a.ask(t, a.annStep(t).Pending)
	a.drained(t)
	if n := a.askMails(t); n != 0 {
		t.Errorf("%d mails to managers", n)
	}
}

// A request that waits for a manager whose verified address became the one
// before is for nothing when it is to be sent.
func TestConfirmAddressesDropsAQueuedAsk(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	if _, err := a.st.SetEmail(t.Context(), a.olga.ID, "olga2@example.org", a.clock.Now(), a.olga.ID); err != nil {
		t.Fatal(err)
	}
	factor, ok, err := a.st.Factor(t.Context(), a.ann.ID)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	now := a.clock.Now()
	// due in an hour, so that the worker leaves it
	if _, err := a.st.QueueAsk(t.Context(), factor.UUID, store.OutboxMail{MessageID: "<ask@example.org>", Kind: kindFactorAsk, Class: store.MailAsk,
		Recipient: "olga@example.org", UserID: a.olga.ID, GiveUp: now.Add(2 * time.Hour), NextTry: now.Add(time.Hour), Created: now},
		"body", now, func([]store.OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
	moot := func() (store.OutboxMail, bool) {
		t.Helper()
		for _, m := range a.rows(t) {
			if m.Kind == kindFactorAsk {
				got, err := a.s.askMoot(t.Context(), m)
				if err != nil {
					t.Fatal(err)
				}
				return m, got
			}
		}
		t.Fatal("no request in the outbox")
		return store.OutboxMail{}, false
	}
	if _, got := moot(); got {
		t.Fatal("for nothing before the step")
	}
	a.confirmAgain(t)
	if m, got := moot(); !got || m.State != store.MailQueued {
		t.Errorf("after the step: moot %v, %s", got, m.State)
	}
}

// The user asks for the link and confirms with it, also with no password
// left after every password was removed.
func TestConfirmAddressesThenTheLink(t *testing.T) {
	t.Parallel()
	for name, removed := range map[string]bool{"with a password": false, "with none": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := startNotices(t)
			if removed {
				if _, err := n.st.RemoveAllPasswords(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			n.confirmAgain(t)
			session := signedIn(t, n.st, "ann")
			token := n.mailed(t, "ann@example.org", func() {
				if got := n.call(t, "POST", ownVerify, session, "", ""); got.status != 200 || got.EmailMail != emailMailSent {
					t.Fatalf("send: %d %s", got.status, got.text)
				}
			})
			if status, code := n.redeem(t, session, token); status != 204 && status != 200 {
				t.Fatalf("redeem: %d %s", status, code)
			}
			if e := n.stored(t, n.ann); e.Verified() != "ann@example.org" || e.Pending != "" {
				t.Errorf("%+v", e)
			}
		})
	}
}

// A provider that names the address at the next sign-in confirms it.
func TestConfirmAddressesThenTheProvider(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmAgain(t)
	n.waits(t, n.ann, "ann@example.org")
	n.confirmed(t, n.ann, "ann@example.org")
	if e := n.stored(t, n.ann); e.Verified() != "ann@example.org" || e.Pending != "" {
		t.Errorf("%+v", e)
	}
}
