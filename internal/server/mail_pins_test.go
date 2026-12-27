// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"slices"
	"strings"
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
	// no try under way takes the next reply or sets its retry from a later time
	testkit.Eventually(t, "the first try refused", func() bool {
		rows, err := r.st.OutboxMails(t.Context())
		return err == nil && len(rows) == 1 && rows[0].Tries == 1 && rows[0].State == store.MailQueued
	})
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

// An address kept when its provider's account goes takes a reset a day after,
// no sooner.
func TestResetOfAKeptAddressWaitsADay(t *testing.T) {
	t.Parallel()
	r := startMailReset(t)
	// the store keeps the address at its own time, which is the host's
	r.advance(t, time.Since(r.clock.Now()))
	identity := mailIdentityOf(t, r.st, r.ann.ID)
	if _, err := r.db(t).Exec(`UPDATE users SET email_identity = ? WHERE id = ?`, identity, r.ann.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.st.DeleteIdentity(t.Context(), r.ann.ID, identity, store.AddressKeep); err != nil {
		t.Fatal(err)
	}
	r.ask(t, "ann")
	r.advance(t, resetHold-time.Hour)
	r.ask(t, "ann")
	if n := len(r.resetMails(t)); n != 0 {
		t.Fatalf("%d reset mails within the day", n)
	}
	r.advance(t, time.Hour+time.Minute)
	r.link(t, "ann", "ann@example.org")
	kept := mailTables(t)["en"]["mail."+noticeAddressUnvouched+"_"+outcomeKept+".intro"]
	if !strings.Contains(kept, "waits a day") {
		t.Errorf("the notice of a kept address: %q", kept)
	}
}

// testSend asks for a test mail and returns the answer.
func testSend(t *testing.T, r *outboxRig) (int, string, string) {
	t.Helper()
	resp, text := testkit.Request(t, r.ts.URL, "POST", testRoute, "secret", `{"to":"`+mailTo+`"}`)
	return resp.StatusCode, answerCode(text), resp.Header.Get("Retry-After")
}

// A test mail takes no room the server's limit does not have, neither past
// the mails sent nor in the place of one that is due.
func TestMailTestKeepsToTheLimit(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{})
	r.put(t, `{"per_hour":1}`)
	m := r.verified(t, "bob")
	body, err := json.Marshal(sealedMail{To: m.To, UserID: m.UserID, Subject: "s", Body: "b"})
	if err != nil {
		t.Fatal(err)
	}
	// due and not yet sent: the worker is not woken
	now := r.clock.Now()
	if _, err := r.st.NewMail(t.Context(), store.OutboxMail{MessageID: "<due@example.org>", Kind: "notice", Class: store.MailNormal,
		Recipient: m.To, UserID: m.UserID, GiveUp: now.Add(mailGiveUp), NextTry: now, Created: now}, string(body), now, func([]store.OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if code, answer, after := testSend(t, r); code != 429 || answer != "mail_test_budget" || after == "" {
		t.Fatalf("beside a mail due: %d %s %q", code, answer, after)
	}
	if n := len(r.fake.Messages()); n != 0 {
		t.Fatalf("%d mails", n)
	}
	r.pass(t, time.Hour+time.Second)
	if code, answer, _ := testSend(t, r); code != 429 || answer != "mail_test_budget" {
		t.Errorf("after the send: %d %s", code, answer)
	}
	r.advance(t, time.Hour+time.Second)
	if code, answer, _ := testSend(t, r); code != 200 {
		t.Errorf("an hour on: %d %s", code, answer)
	}
}

// A server tries 20 test mails a day, failed ones among them, which a
// restart does not forget.
func TestMailTestPerDay(t *testing.T) {
	t.Parallel()
	r := startOutbox(t, smtpfake.Options{})
	r.fake.SetReply(smtpfake.MAIL, "550 5.7.1 no")
	for i := range mailTestPerDay {
		if i%mailTestBurst == 0 {
			r.s.mailTests.seen = nil // past the 10 minutes' bound
		}
		if code, answer, _ := testSend(t, r); code != 200 {
			t.Fatalf("test %d: %d %s", i, code, answer)
		}
	}
	// none of them counts as sent
	sent, err := r.st.SentMailSince(t.Context(), r.clock.Now().Add(-24*time.Hour))
	if err != nil || len(sent) != 0 {
		t.Fatalf("%d sent, %v", len(sent), err)
	}
	r.stop()
	r.start(t)
	if code, answer, after := testSend(t, r); code != 429 || answer != "mail_test_day" || after == "" {
		t.Errorf("the 21st: %d %s %q", code, answer, after)
	}
	r.advance(t, 24*time.Hour+time.Second)
	if code, answer, _ := testSend(t, r); code != 200 {
		t.Errorf("a day on: %d %s", code, answer)
	}
}

// A read-only store counts no test mail, so it sends none.
func TestMailTestOnAReadOnlyStoreIsRefused(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	rw, err := store.Open(dir, store.Options{Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	rw.Close()
	ro, err := store.OpenReadOnly(dir, store.Options{Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	s := &Server{opts: Options{Store: ro}}
	row, err := s.admitTestMail(t.Context(), store.DefaultMail(), "<test@example.org>")
	if err == nil || row != 0 {
		t.Errorf("admitted: %d %v", row, err)
	}
}
