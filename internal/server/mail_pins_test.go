// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
)

// Switching the security notices off is told the owners also where the same
// request changes the smarthost or switches mail off.
func TestMailNoticesOffToldBesideAnotherChange(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"another smarthost": `{"security_notices":false,"host":"mail.example.org"}`,
		"mail off":          `{"security_notices":false,"on":false}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := startNotices(t)
			n.confirmed(t, n.olga, "olga@example.org")
			cardOf(t, n, "PUT", mailRoute, body, n.olgaProof(t))
			n.s.notices.Wait()
			if !slices.ContainsFunc(n.rows(t), func(m store.OutboxMail) bool { return m.Kind == noticeNoticesOff && m.UserID == n.olga.ID }) {
				t.Error("no notice that the notices went off")
			}
		})
	}
}

// The worker sends no mail of a user disabled after it was queued, a
// security notice aside.
func TestWorkerCancelsADisabledUsersMail(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{}, func(o *Options) { o.mailKinds["plain"] = mailKind{class: store.MailNormal} })
	m := r.verified(t, "bob")
	m.Kind = "plain"
	r.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	r.queue(t, m)
	// past the change's own cancelling, as a mail queued after it is
	if _, err := r.db(t).Exec(`UPDATE users SET disabled = 1 WHERE id = ?`, m.UserID); err != nil {
		t.Fatal(err)
	}
	r.fake.SetReply(smtpfake.MAIL, "")
	r.pass(t, store.MailGiveUp/2)
	r.wantStates(t, store.MailCancelled)
	if n := len(r.fake.Messages()); n != 0 {
		t.Errorf("%d mails sent", n)
	}
}

// A reset link does nothing, and its mail is not sent, once the address it
// was mailed to is the account's no longer, however that came about.
func TestResetOfAnAddressNoLongerOwned(t *testing.T) {
	t.Parallel()
	away := func(t *testing.T, r *mailResetRig) {
		t.Helper()
		if _, err := r.db(t).Exec(`UPDATE users SET email = 'other@example.org' WHERE id = ?`, r.ann.ID); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("redeemed", func(t *testing.T) {
		t.Parallel()
		r := startMailReset(t)
		token := r.link(t, "ann", "ann@example.org")
		away(t, r)
		code, text := r.redeem(token)
		r.gone(t, "another address", code, text)
	})
	// between the redeem's first look and its write: the trigger runs as the
	// write takes the link, before it asks again
	t.Run("in the write", func(t *testing.T) {
		t.Parallel()
		r := startMailReset(t)
		token := r.link(t, "ann", "ann@example.org")
		if _, err := r.db(t).Exec(`CREATE TRIGGER away BEFORE DELETE ON mail_links BEGIN
			UPDATE users SET email = 'other@example.org' WHERE id = OLD.user_id; END`); err != nil {
			t.Fatal(err)
		}
		code, text := r.redeem(token)
		r.gone(t, "another address by the write", code, text)
	})
	t.Run("waiting", func(t *testing.T) {
		t.Parallel()
		r := startMailReset(t)
		r.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
		r.ask(t, "ann")
		testkit.Eventually(t, "the first try refused", func() bool {
			rows := r.resetMails(t)
			return len(rows) == 1 && rows[0].Tries == 1 && rows[0].State == store.MailQueued
		})
		away(t, r)
		r.fake.SetReply(smtpfake.MAIL, "")
		r.pass(t, 5*time.Minute)
		rows := r.resetMails(t)
		if len(rows) != 1 || rows[0].State != store.MailCancelled {
			t.Errorf("%d mails, %s", len(rows), r.states(t))
		}
	})
}

// A factor closed to codes takes none at a reset's redeem.
func TestResetWithAClosedFactor(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	r.factor(t)
	token := r.link(t, "ann", "ann@example.org")
	if _, err := r.db(t).Exec(`UPDATE user_factors SET failures = ? WHERE user_id = ?`, store.FactorMaxFailures, r.ann.ID); err != nil {
		t.Fatal(err)
	}
	if code, text := r.redeem(token, "code", r.code()); code != 403 || answerCode(text) != "2fa_codes_closed" {
		t.Errorf("%d %s", code, text)
	}
}

// The public routes of a reset keep no command row: their bodies hold a
// token or a password.
func TestResetRoutesKeepNoCommandRow(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	token := r.link(t, "ann", "ann@example.org")
	if code, text := r.redeem(token); code != 204 {
		t.Fatalf("%d %s", code, text)
	}
	var rows int
	if err := r.db(t).QueryRow(`SELECT count(*) FROM commands WHERE action IN ('mail_link.redeem', 'password_reset.request')`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Errorf("%d command rows", rows)
	}
}
