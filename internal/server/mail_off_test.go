// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"mime"
	netmail "net/mail"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
)

// switchMailOn answers a restore's hold of mail, as the card's switch does.
func switchMailOn(t *testing.T, a *addressRig) {
	t.Helper()
	if _, _, err := a.st.SetMail(t.Context(), func(m *store.Mail) error { m.On = true; return nil }, nil, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.LiftMailRestore(t.Context(), a.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	a.s.mailChanged()
}

// heldByRestore is a rig with a notice that waits, restored onto itself:
// the clocks are the host's, as the store's is.
func heldByRestore(t *testing.T) *noticeRig {
	t.Helper()
	a := startAddress(t)
	a.clock.Add(time.Since(a.clock.Now()))
	n := &noticeRig{addressRig: a}
	n.confirmed(t, a.ann, "ann@example.org")
	n.confirmed(t, a.olga, "olga@example.org")
	a.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", n.annSession, `{"label":"a"}`, n.annProof(t))
	a.s.notices.Wait()
	testkit.Eventually(t, "the try refused", func() bool {
		rows := a.rows(t)
		return len(rows) == 1 && rows[0].State == store.MailQueued && rows[0].Tries == 1
	})
	dir := backupDir(t, a)
	a.fake.SetReply(smtpfake.MAIL, "")
	a.step(t, "the restore", func() {
		if _, err := a.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: dir, OwnBackup: true}); err != nil {
			t.Fatal(err)
		}
		a.s.wakeMail()
	})
	return n
}

// cardOf is what the Mail card reads.
func cardOf(t *testing.T, n *noticeRig, method, path, body, proof string) mailView {
	t.Helper()
	var v mailView
	if err := json.Unmarshal([]byte(n.ok(t, 200, method, path, n.olgaSession, body, proof)), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// mailAlerts are the open alerts of the two switches as the owner reads them,
// each its state and whether it is theirs to settle.
func mailAlerts(t *testing.T, n *noticeRig) (out []string, ids []int64) {
	t.Helper()
	var raw struct {
		Alerts []struct {
			ID     int64  `json:"id"`
			Kind   string `json:"kind"`
			Settle bool   `json:"settle"`
			Line   struct {
				Summary map[string]any `json:"summary"`
			} `json:"line"`
		} `json:"alerts"`
	}
	text := n.ok(t, 200, "GET", "/api/v1/log/alerts?lines=true", n.olgaSession, "", "")
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		t.Fatal(err)
	}
	for _, a := range raw.Alerts {
		if a.Kind == "mail" {
			state, _ := a.Line.Summary["state"].(string)
			// the warning of the send that the smarthost refused is not theirs
			if state == mailStateFailing {
				continue
			}
			out, ids = append(out, state+" "+strconv.FormatBool(a.Settle)), append(ids, a.ID)
		}
	}
	return out, ids
}

func wantAlerts(t *testing.T, n *noticeRig, want ...string) {
	t.Helper()
	var got []string
	t.Cleanup(func() {
		if t.Failed() {
			t.Log("the mail alerts were", got)
		}
	})
	testkit.Eventually(t, "the mail alerts "+strings.Join(want, ", "), func() bool {
		got, _ = mailAlerts(t, n)
		slices.Sort(got)
		return slices.Equal(got, want)
	})
}

// After a restore of the users nothing is sent and nothing ages, the card
// and the log say so, and switching mail on sends what waited.
func TestMailOffByRestoreThenOn(t *testing.T) {
	t.Parallel()
	n := heldByRestore(t)
	before := len(n.fake.Messages())
	v := cardOf(t, n, "GET", "/api/v1/mail", "", "")
	if !v.OffByRestore || v.On || v.Waiting != 1 {
		t.Fatalf("the card: %+v", v)
	}
	wantAlerts(t, n, "restored true")
	n.advance(t, 100*time.Hour)
	n.step(t, "a wake after 100 hours", n.s.wakeMail)
	if got := n.states(t); !strings.HasSuffix(got, store.MailQueued) || len(n.fake.Messages()) != before {
		t.Fatalf("after 100 hours: %s, %d mails", got, len(n.fake.Messages())-before)
	}
	v = cardOf(t, n, "PUT", "/api/v1/mail", `{"on":true}`, n.olgaProof(t))
	if v.OffByRestore || !v.On {
		t.Errorf("switched on: %+v", v)
	}
	// and the owner's notice of the lift
	testkit.Eventually(t, "what waited and the lift's notice", func() bool {
		return len(n.fake.Messages()) == before+2 && changedNotices(t, n.fake, "olga@example.org") == 1
	})
	wantAlerts(t, n)
}

// Dismissing leaves mail off as any other off: the mails age again from
// then. Settling the log's warning is the same.
func TestMailOffByRestoreDismissed(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"the card", "the log"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			n := heldByRestore(t)
			before := len(n.fake.Messages())
			wantAlerts(t, n, "restored true")
			if code, _ := callAPI(t, n.ts, "POST", "/api/v1/mail/dismiss", n.annSession, ""); code != 403 {
				t.Errorf("a user dismisses: %d", code)
			}
			// the restore brought the settings on: dismissing keeps them off
			if _, _, err := n.st.SetMail(t.Context(), func(m *store.Mail) error { m.On = true; return nil }, nil, 0); err != nil {
				t.Fatal(err)
			}
			// a session alone ends no hold: the password is asked
			path := "/api/v1/mail/dismiss"
			if how == "the log" {
				_, ids := mailAlerts(t, n)
				path = "/api/v1/log/alerts/" + strconv.FormatInt(ids[0], 10) + "/settle"
			}
			// nor does the mark of one just entered: a change that a mark
			// passes leaves the session marked
			cardOf(t, n, "PUT", "/api/v1/mail", `{"per_hour":100}`, n.olgaProof(t))
			if got := n.call(t, "POST", path, n.olgaSession, "", ""); got.status != 403 || !strings.Contains(got.text, `"password_needed"`) {
				t.Fatalf("unasked: %d %s", got.status, got.text)
			}
			if v := cardOf(t, n, "GET", "/api/v1/mail", "", ""); !v.OffByRestore {
				t.Fatal("lifted unasked")
			}
			n.step(t, "the dismissal", func() {
				if how == "the card" {
					cardOf(t, n, "POST", path, "", n.olgaProof(t))
					return
				}
				n.ok(t, 200, "POST", path, n.olgaSession, "", n.olgaProof(t))
			})
			if v := cardOf(t, n, "GET", "/api/v1/mail", "", ""); v.OffByRestore || v.On {
				t.Fatalf("dismissed: %+v", v)
			}
			// what waited is a notice, which waits with mail off
			wantAlerts(t, n, "notices_waiting false")
			if got := n.states(t); !strings.HasSuffix(got, store.MailQueued) {
				t.Fatalf("at once: %s", got)
			}
			n.pass(t, mailGiveUp+time.Minute)
			if got := n.states(t); !strings.HasSuffix(got, store.MailFailed) || len(n.fake.Messages()) != before {
				t.Errorf("a day later: %s", got)
			}
			wantAlerts(t, n)
		})
	}
}

// Switched off, the security notices are not queued; the owners are told at
// that moment and when they are on again. Other mails go on.
func TestMailSecurityNoticesSwitch(t *testing.T) {
	t.Parallel()
	n := startNotices(t)
	n.confirmed(t, n.olga, "olga@example.org")
	en := mailTables(t)["en"]
	if code, _ := callAPI(t, n.ts, "PUT", "/api/v1/mail", n.annSession, `{"security_notices":false}`); code != 403 {
		t.Errorf("a user switches: %d", code)
	}
	got := n.told(t, func() {
		if v := cardOf(t, n, "PUT", "/api/v1/mail", `{"security_notices":false}`, n.olgaProof(t)); v.SecurityNotices {
			t.Error("still on")
		}
	})
	if len(got) != 1 || got[0].to != "olga@example.org" || got[0].subject != en["mail."+noticeNoticesOff+".subject"] ||
		!strings.Contains(got[0].body, "Done by: “olga”") {
		t.Fatalf("the last notice: %v", got)
	}
	wantAlerts(t, n, "notices_off false")
	rows := len(n.rows(t))
	by := toldBy{cause: causeSession, from: "127.0.0.1", actor: "ann"}
	for _, kind := range []string{noticeUnlocked, noticeKeyMade, noticePasswordChanged, noticeAddressChanged, noticeRestored, store.NoticeMore} {
		n.s.tellAccount(n.ann.ID, kind, by, map[string]string{"backup": "2026-12-01T10:00:00Z"})
	}
	n.s.notices.Wait()
	if k := len(n.rows(t)); k != rows {
		t.Errorf("%d notices queued while off", k-rows)
	}
	said := n.log.Since(0, func(r testkit.Record) bool {
		return strings.Contains(r.Line, "switched off") && strings.Contains(r.Line, "mail="+noticeUnlocked)
	})
	if len(said) != 1 {
		t.Errorf("%d log lines of a skipped notice", len(said))
	}
	// another class goes on: the verification of a new address
	n.mailed(t, "new@example.org", func() { n.own(t, "new@example.org") })

	got = n.told(t, func() { cardOf(t, n, "PUT", "/api/v1/mail", `{"security_notices":true}`, n.olgaProof(t)) })
	if len(got) != 1 || got[0].to != "olga@example.org" || got[0].subject != en["mail."+noticeNoticesOn+".subject"] {
		t.Errorf("on again: %v", got)
	}
	wantAlerts(t, n)
	got = n.told(t, func() { n.s.tellAccount(n.ann.ID, noticeUnlocked, by, nil) })
	if len(got) != 1 {
		t.Errorf("a notice after: %v", got)
	}
}

// A release mail that is due while mail is off by a restore waits, and goes
// once mail is switched on.
func TestMailReleaseWaitsWhileOffByARestore(t *testing.T) {
	t.Parallel()
	n := heldByRestore(t)
	if _, err := n.st.SetEmail(t.Context(), n.ann.ID, "new@example.org", n.clock.Now(), 0); err != nil {
		t.Fatal(err)
	}
	sent := len(n.fake.Messages())
	if took, err := n.st.ProviderEmail(t.Context(), n.ann.ID, mailIdentityOf(t, n.st, n.ann.ID), "new@example.org", n.clock.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
	n.step(t, "a pass while off", func() { n.s.wakeMail() })
	due, err := n.st.ReleaseDue(t.Context())
	if _, waits := due[n.ann.ID]; err != nil || !waits {
		t.Fatalf("the release mail does not wait: %v %v", due, err)
	}
	for _, m := range n.rows(t) {
		if m.Kind == kindReleaseMail {
			t.Fatalf("queued while off: %+v", m)
		}
	}
	switchMailOn(t, n.addressRig)
	release := mailTables(t)["en"]["mail.release.subject"]
	testkit.Eventually(t, "the release mail sent", func() bool {
		for _, m := range n.fake.Messages()[sent:] {
			msg, err := netmail.ReadMessage(strings.NewReader(m.Data))
			if err != nil || m.To[0] != "ann@example.org" {
				continue
			}
			if got, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject")); err == nil && got == release {
				return true
			}
		}
		return false
	})
}
