// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Every user asked to confirm their address again (POST
// /api/v1/auth/confirm-addresses; AP IncidentTools v1.3, Block 9): what the
// button does, what gets no mail then, and how an address is confirmed.

import (
	"encoding/json"
	"slices"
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

// The security notices after the step, which the address gets as the one
// before, do not hold back the link that confirms it; an address the account
// never confirmed is held to its share.
func TestConfirmAddressesThenTheLinkWithNoticesSince(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	// the step reads the store's clock: the notices after it are later by the
	// mail's too, so that the count begun anew does not leave them out
	n.clock.Add(time.Since(n.clock.Now()))
	n.confirmAgain(t)
	n.clock.Add(time.Minute)
	for _, kind := range []string{noticePasswordSet, noticePasswordChanged, noticeFactorOn, noticeFactorOff, noticeFactorAsked} {
		if got := n.tellAs(t, kind); len(got) != 1 || got[0].to != "ann@example.org" {
			t.Fatalf("%s: %v", kind, got)
		}
	}
	n.mailed(t, "ann@example.org", func() {
		if got := n.call(t, "POST", ownVerify, n.annSession, "", ""); got.status != 200 || got.EmailMail != emailMailSent {
			t.Fatalf("send: %d %s", got.status, got.text)
		}
	})

	// another account with the same address waiting has no such right: the
	// notices count, so that it is admitted once beyond the share and no more
	links := func() (to int) {
		n.s.notices.Wait()
		for _, m := range n.rows(t) {
			if m.Kind == kindVerifyMail && m.UserID == n.olga.ID {
				to++
			}
		}
		return to
	}
	n.ok(t, 200, "PUT", "/api/v1/users/olga", n.olgaSession, `{"email":"ann@example.org"}`, n.olgaProof(t))
	n.ok(t, 200, "POST", "/api/v1/users/olga/email/verify", n.olgaSession, "", n.olgaProof(t))
	if got := links(); got != 1 {
		t.Errorf("%d links of the second account", got)
	}

	const other = "new@example.org"
	now := n.clock.Now()
	for range mailUnverifiedPerAddress {
		if _, err := n.st.NewMail(t.Context(), store.OutboxMail{MessageID: "<share@example.org>", Kind: noticeFactorOn, Class: store.MailNotice,
			Recipient: other, UserID: n.ann.ID, GiveUp: now.Add(time.Hour), NextTry: now.Add(time.Hour), Created: now}, `{}`, now,
			func([]store.OutboxMail) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if got := n.own(t, other); got.status != 200 {
		t.Fatalf("set: %d %s", got.status, got.text)
	}
	n.s.notices.Wait()
	for _, m := range n.rows(t) {
		if m.Kind == kindVerifyMail && m.Recipient == other {
			t.Errorf("a link beyond the share of an address never confirmed: %+v", m)
		}
	}
}

// The address that was confirmed gets the notices for its seven days
// (Mail.D49-A); where an older address before still lasts, that one gets them
// in its place (D28-D). One who never had another gets them at its own.
func TestConfirmAddressesThenNoticesToTheAddressBefore(t *testing.T) {
	t.Parallel()
	n := startUntold(t)
	// the step reads the store's clock: the addresses' days go by it too
	n.clock.Add(time.Since(n.clock.Now()))
	n.confirmed(t, n.olga, "olga@example.org")
	// ann: new@ verified, ann@ is the address before
	n.verify(t, "new@example.org")
	n.releasesSent(t)
	n.confirmAgain(t)
	got := n.told(t, func() {
		n.stepped(t, store.StepSessions)
		n.s.tellInvalidated(t.Context())
	})
	n.invalidated(t, got, store.StepSessions, nil, "ann@example.org", "olga@example.org")

	got = n.told(t, func() {
		if _, err := n.st.SetFactor(t.Context(), n.olga.ID, secondSecret, 0); err != nil {
			t.Fatal(err)
		}
		n.s.tellAccount(n.olga.ID, noticeFactorAsked, toldBy{cause: causeSignIn}, nil)
	})
	if len(got) != 1 || got[0].to != "olga@example.org" {
		t.Errorf("a notice to an address to be confirmed: %v", got)
	}
}

// The invalidation notice that waits to be told when the step runs is still
// sent, to the address now to be confirmed.
func TestConfirmAddressesKeepsTheInvalidationNotice(t *testing.T) {
	t.Parallel()
	n := startUntold(t)
	n.stepped(t, store.StepSessions)
	n.confirmAgain(t)
	got := n.told(t, func() { n.s.tellInvalidated(t.Context()) })
	n.invalidated(t, got, store.StepSessions, nil, "ann@example.org")
}

// Another address set after the step, by its user or a manager: the one that
// was confirmed keeps the notices, and once the other is confirmed, on the
// same day or after more than seven, it is told of the change and mailed the
// link that drops it, its seven days from then (Mail.D49-A, D50-A).
func TestConfirmAddressesThenAnotherAddress(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		by           string
		before, then time.Duration // days gone before the other is typed, and confirmed
	}{
		"its user":               {by: "its user"},
		"a manager":              {by: "a manager"},
		"confirmed on day 8":     {by: "its user", then: 8 * 24 * time.Hour},
		"typed after eight days": {by: "its user", before: 8 * 24 * time.Hour},
	} {
		by := c.by
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := startNotices(t)
			n.confirmAgain(t)
			n.clock.Add(c.before)
			token := n.mailed(t, "new@example.org", func() {
				if by == "its user" {
					n.own(t, "new@example.org")
					return
				}
				n.ok(t, 200, "PUT", "/api/v1/users/ann", n.olgaSession, `{"email":"new@example.org"}`, n.olgaProof(t))
			})
			now := n.clock.Now()
			if e := n.stored(t, n.ann); e.Pending != "new@example.org" || e.OldAt(now) != "ann@example.org" || e.Verified() != "" || e.ReleaseDue {
				t.Fatalf("%+v", e)
			}
			got := n.tellAs(t, noticeFactorOn)
			if len(got) != 1 || got[0].to != "ann@example.org" {
				t.Errorf("a notice while the other waits: %v", got)
			}
			if c.then > 0 {
				// a link lives a day: another is asked for
				n.clock.Add(c.then)
				token = n.mailed(t, "new@example.org", func() {
					if got := n.call(t, "POST", ownVerify, n.annSession, "", ""); got.status != 200 || got.EmailMail != emailMailSent {
						t.Fatalf("send: %d %s", got.status, got.text)
					}
				})
			}
			got = n.told(t, func() {
				if code, why := n.redeem(t, n.annSession, token); code != 204 {
					t.Fatalf("redeem: %d %s", code, why)
				}
			})
			got, released := releasesApart(t, got)
			slices.SortFunc(got, func(a, b noticed) int { return strings.Compare(a.to, b.to) })
			if !slices.Equal(released, []string{"ann@example.org"}) || len(got) != 2 {
				t.Fatalf("released %v, notices %v", released, got)
			}
			n.want(t, got[:1], "ann@example.org", "ann", []string{token, "new@example.org"}, noticeAddressChanged)
			n.want(t, got[1:], "new@example.org", "ann", []string{token}, noticeAddressChanged)
			e := n.stored(t, n.ann)
			if left := e.OldUntil.Sub(n.clock.Now()); e.Verified() != "new@example.org" || e.OldAt(n.clock.Now()) != "ann@example.org" || left > 7*24*time.Hour || left < 6*24*time.Hour {
				t.Errorf("%+v", e)
			}
		})
	}
}

// The address removed after the step, on the same day or after more than
// seven, is told as a confirmed one removed: the notice and the release link
// go to it.
func TestConfirmAddressesThenRemoved(t *testing.T) {
	t.Parallel()
	for name, later := range map[string]time.Duration{"at once": 0, "after eight days": 8 * 24 * time.Hour} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := startNotices(t)
			n.confirmAgain(t)
			// the profile says no end while it waits
			if got := n.call(t, "GET", ownRoute, n.annSession, "", ""); got.status != 200 || !strings.Contains(got.text, `"email_kept": "ann@example.org"`) || strings.Contains(got.text, "email_kept_until") {
				t.Errorf("the profile: %d %s", got.status, got.text)
			}
			n.clock.Add(later)
			got, released := releasesApart(t, n.told(t, func() {
				if got := n.own(t, ""); got.status != 200 {
					t.Fatalf("remove: %d %s", got.status, got.text)
				}
			}))
			if !slices.Equal(released, []string{"ann@example.org"}) || len(got) != 1 {
				t.Fatalf("released %v, notices %v", released, got)
			}
			n.want(t, got, "ann@example.org", "ann", nil, noticeAddressRemoved)
			if e := n.stored(t, n.ann); e.Pending != "" || !e.Removed || e.OldAt(n.clock.Now()) != "ann@example.org" || e.OldOpen() {
				t.Errorf("%+v", e)
			}
		})
	}
}

// Until confirmed the reset by mail mails nothing, by name or by address,
// though the address still gets the notices.
func TestConfirmAddressesThenNoReset(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.confirmAgain(t)
	refused := func(when string, names ...string) {
		t.Helper()
		for _, name := range names {
			if code, body := r.ask(t, name); code != 204 && code != 200 && code != 202 {
				t.Fatalf("ask: %d %s", code, body)
			}
		}
		if mails := r.resetMails(t); len(mails) != 0 {
			t.Errorf("%s: reset mails: %+v", when, mails)
		}
	}
	refused("set back", "ann", "ann@example.org")
	set := func(address string) {
		t.Helper()
		if _, err := r.st.SetEmail(t.Context(), r.ann.ID, address, r.clock.Now(), r.ann.ID); err != nil {
			t.Fatal(err)
		}
	}
	set("new@example.org")
	refused("another waits", "ann", "ann@example.org", "new@example.org")
	set("")
	refused("removed", "ann", "ann@example.org")
}

// Until confirmed a manager is not mailed of a request for a factor's reset.
func TestConfirmAddressesThenNoManagerMail(t *testing.T) {
	t.Parallel()
	a := startAsk(t)
	a.confirmAgain(t)
	a.ask(t, a.annStep(t).Pending)
	a.drained(t)
	// the user's own notice still goes to the address before; no manager is
	// mailed
	var to []string
	for _, m := range a.rows(t) {
		switch m.Kind {
		case kindFactorAsk, kindFactorAskMore:
			t.Errorf("a mail to a manager: %+v", m)
		case noticeFactorAsked:
			to = append(to, m.Recipient)
		}
	}
	if !slices.Equal(to, []string{"ann@example.org"}) {
		t.Errorf("the user's notice to %v", to)
	}
}

// A request that waits for a manager is cancelled with the address it was
// for, though that one stays the one before.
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
	if m, got := moot(); !got || m.State != store.MailCancelled {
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
			// the same address: nothing is replaced, so nothing is told and no
			// link drops it
			got := n.told(t, func() {
				if status, code := n.redeem(t, session, token); status != 204 && status != 200 {
					t.Fatalf("redeem: %d %s", status, code)
				}
			})
			if len(got) != 0 {
				t.Errorf("told of the same address: %v", got)
			}
			if e := n.stored(t, n.ann); e.Verified() != "ann@example.org" || e.Pending != "" || e.Old != "" || e.ReleaseDue {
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
