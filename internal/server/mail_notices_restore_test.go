// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// backupDir is a copy of the rig's store with its keys, as a backup holds
// them.
func backupDir(t *testing.T, a *addressRig) string {
	t.Helper()
	dir := t.TempDir()
	if err := a.st.Backup(t.Context(), store.Path(dir)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{store.IdentityKeyFileName, store.OpaqueKeyFileName} {
		key, err := os.ReadFile(filepath.Join(a.dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), key, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A notice that waited in a backup is sent by the server its users are
// restored onto, as the mail it was (D27-C).
func TestMailNoticeSentAfterRestore(t *testing.T) {
	t.Parallel()
	a := startAddress(t)
	// the store's clock is the real one, so the outboxes' are too
	a.clock.Add(time.Since(a.clock.Now()))
	n := &noticeRig{addressRig: a}
	n.confirmed(t, a.ann, "ann@example.org")
	a.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", n.annSession, `{"label":"a"}`, n.annProof(t))
	a.s.notices.Wait()
	n.refused(t)
	dir := backupDir(t, a)
	// the live queue loses it, as that of a box whose store is older would
	row := a.rows(t)[0]
	if err := a.st.EndMail(t.Context(), row.ID, store.MailCancelled, row.Tries, 0, a.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if err := a.st.PruneMail(t.Context(), a.clock.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	a.fake.SetReply(smtpfake.MAIL, "")
	if _, err := a.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	a.clock.Add(time.Minute)
	switchMailOn(t, a)
	testkit.Eventually(t, "the restored notice sent", func() bool { return len(a.fake.Messages()) == 1 })
	m := a.fake.Messages()[0]
	if m.To[0] != "ann@example.org" || !strings.Contains(mailBodyText(t, m), "The account's login name: “ann”\r\n") ||
		!strings.Contains(m.Data, "Message-ID: "+row.MessageID) {
		t.Errorf("%v %q", m.To, mailBodyText(t, m))
	}
}

// A restore that takes another box's key leaves the outbox alone until the
// restart: what was brought over and what waited are not given up, on the
// wake and on the worker's timer.
func TestMailNoticeRestoreTakesAnotherKey(t *testing.T) {
	t.Parallel()
	a, b := startAddress(t), startAddress(t)
	for _, box := range []*addressRig{a, b} {
		box.clock.Add(time.Since(box.clock.Now()))
		box.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	}
	n := &noticeRig{addressRig: b}
	n.confirmed(t, b.ann, "ann@example.org")
	n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", b.annSession, `{"label":"a"}`, n.annProof(t))
	b.s.notices.Wait()
	n.refused(t)
	// both rigs have the same token of the settings, which one store holds once
	if _, err := storekit.Raw(t, b.st).Exec(`DELETE FROM tokens`); err != nil {
		t.Fatal(err)
	}
	dir := backupDir(t, b)
	a.queue(t, testMail("live"))
	if _, err := a.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: dir, TakeKey: true}); err != nil {
		t.Fatal(err)
	}
	a.fake.SetReply(smtpfake.MAIL, "")
	// held until the restart, and off by the restore: past the longest wait
	// nothing goes
	if r, err := a.st.MailRestore(t.Context()); err != nil || !r.Off {
		t.Fatal("not off by the restore", r, err)
	}
	a.step(t, "the wake", a.s.wakeMail)
	a.pass(t, mailMaxAge+time.Hour)
	rows := a.rows(t)
	if len(rows) != 2 || len(a.fake.Messages()) != 0 {
		t.Fatalf("%d rows, %d mails", len(rows), len(a.fake.Messages()))
	}
	for _, row := range rows {
		if row.State != store.MailQueued || row.Body == "" {
			t.Errorf("%s: %s, body %d bytes", row.Kind, row.State, len(row.Body))
		}
	}
}

// The restore route wakes the worker, so that a notice it brings goes at
// once.
func TestMailNoticeRestoreRouteWakes(t *testing.T) {
	t.Parallel()
	a := startAddress(t, func(o *Options) {
		o.serverBackupZone = time.UTC
		o.Restart = RestartOptions{By: "systemd", Restart: func() error { return nil }}
	})
	// ahead of the store's real clock, so that what it queues is due at once
	a.clock.Add(time.Since(a.clock.Now()) + time.Minute)
	n := &noticeRig{addressRig: a}
	n.confirmed(t, a.ann, "ann@example.org")
	a.fake.SetReply(smtpfake.MAIL, "451 4.3.0 try later")
	n.ok(t, 201, "POST", "/api/v1/me/profile/tokens", a.annSession, `{"label":"a"}`, n.annProof(t))
	a.s.notices.Wait()
	n.refused(t)
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line,
		Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(n.ok(t, 201, "POST", "/api/v1/server-backups", a.olgaSession, "", n.olgaProof(t))), &made)
	row := a.rows(t)[0]
	if err := a.st.EndMail(t.Context(), row.ID, store.MailCancelled, row.Tries, 0, a.clock.Now()); err != nil {
		t.Fatal(err)
	}
	a.fake.SetReply(smtpfake.MAIL, "")
	body, err := json.Marshal(map[string]any{"key_file": string(k.File(time.Now())), "scopes": []string{"users"}})
	if err != nil {
		t.Fatal(err)
	}
	n.ok(t, 200, "POST", "/api/v1/server-backups/"+made.Backup.UUID+"/restore", a.olgaSession, string(body), n.olgaProof(t))
	// the restore tells of itself beside it; both go once mail is on again
	switchMailOn(t, a)
	subject := "Subject: " + mailTables(t)["en"]["mail."+noticeKeyMade+".subject"] + "\r\n"
	testkit.Eventually(t, "the restored notice sent", func() bool {
		return slices.ContainsFunc(a.fake.Messages(), func(m smtpfake.Message) bool { return strings.Contains(m.Data, subject) })
	})
}

// A notice told after a restore that took another key, before the restart, is
// sealed with that key: the next start opens it. The log warns that the
// outbox is held, and a mail past its longest wait goes although, but no
// security notice.
func TestMailNoticeSealedForTheNextStart(t *testing.T) {
	t.Parallel()
	a, b := startAddress(t), startAddress(t)
	for _, box := range []*addressRig{a, b} {
		box.clock.Add(time.Since(box.clock.Now()))
	}
	(&noticeRig{addressRig: b}).confirmed(t, b.ann, "ann@example.org")
	// both rigs have the same token of the settings, which one store holds once
	if _, err := storekit.Raw(t, b.st).Exec(`DELETE FROM tokens`); err != nil {
		t.Fatal(err)
	}
	dir := backupDir(t, b)
	if _, err := a.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: dir, TakeKey: true}); err != nil {
		t.Fatal(err)
	}
	// the hold of the other key alone from here on
	switchMailOn(t, a)
	a.step(t, "the wake", a.s.wakeMail)
	if !strings.Contains(a.mailLines(t), "paused") {
		t.Errorf("no warning of the hold: %q", a.mailLines(t))
	}
	u, ok, err := a.st.User(t.Context(), "ann")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	a.s.tellAccount(u.ID, noticeUnlocked, toldBy{cause: causeSession, from: "127.0.0.1", actor: "ann"}, nil)
	a.s.notices.Wait()

	next := t.TempDir()
	if err := a.st.Backup(t.Context(), store.Path(next)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{store.IdentityKeyFileName, store.OpaqueKeyFileName} {
		key, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(next, name), key, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	st, err := store.Open(next, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	rows, err := st.OutboxMails(t.Context())
	if err != nil || len(rows) != 1 {
		t.Fatal(len(rows), err)
	}
	if body, lost := st.OpenMailBody(rows[0]); lost || !strings.Contains(body, "example.org") {
		t.Errorf("the body does not open at the next start: %q", body)
	}

	// past the longest wait a notice stays, any other mail goes
	a.queue(t, testMail("plain"))
	a.pass(t, mailMaxAge+time.Minute)
	if got := a.states(t); got != store.MailQueued+" "+store.MailFailed {
		t.Errorf("past the longest wait: %s", got)
	}
}

// A restore that lands between the worker's look and its send gives the mail
// up no more than one before it.
func TestMailNoticeRestoreDuringASend(t *testing.T) {
	t.Parallel()
	a, b := startAddress(t), startAddress(t)
	for _, box := range []*addressRig{a, b} {
		box.clock.Add(time.Since(box.clock.Now()))
	}
	// the smarthost's refusal keeps the mail waiting
	a.fake.SetReply(smtpfake.AUTH, "535 5.7.8 no")
	a.queue(t, testMail("live"))
	testkit.Eventually(t, "the pause", func() bool { return a.mailLines(t) != "" })
	if _, err := storekit.Raw(t, b.st).Exec(`DELETE FROM tokens`); err != nil {
		t.Fatal(err)
	}
	dir := backupDir(t, b)
	m, secret, err := a.st.Mail(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	seen, err := a.st.QueuedMail(t.Context())
	if err != nil || len(seen) != 1 {
		t.Fatal(len(seen), err)
	}
	if _, err := a.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: dir, TakeKey: true}); err != nil {
		t.Fatal(err)
	}
	w := &mailWorker{s: a.s, st: a.st, refused: map[string]bool{}}
	if err := w.send(t.Context(), seen[0], m, secret); err != nil {
		t.Fatal(err)
	}
	if rows := a.rows(t); len(rows) != 1 || rows[0].State != store.MailQueued || rows[0].Body == "" {
		t.Errorf("%+v", rows)
	}
}

// A server that still runs after a restore that took another key, its
// restart failed, refuses the next restore and its plan.
func TestMailNoticeRestoreRouteRefusesASecond(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	r, keyFile := startSB(t, at)
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if err := json.Unmarshal([]byte(text), &made); err != nil || code != http.StatusCreated {
		t.Fatal(code, text, err)
	}
	// the server's own store with another box's keys
	other, src := storekit.Box(t, ""), t.TempDir()
	if err := r.st.Backup(t.Context(), store.Path(src)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{store.IdentityKeyFileName, store.OpaqueKeyFileName} {
		key, err := os.ReadFile(filepath.Join(other.Dir(), name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, name), key, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.st.Restore(t.Context(), store.RestoreSelection{Scopes: []string{store.ScopeUsers}, Source: src, TakeKey: true}); err != nil {
		t.Fatal(err)
	}
	body := `{"key_file":` + string(jsonBody(string(keyFile))) + `,"scopes":["settings"]}`
	path := "/api/v1/server-backups/" + made.Backup.UUID + "/restore"
	code, text = callAPI(t, r.ts, "POST", path, "secret", body)
	if code != http.StatusConflict || !strings.Contains(text, `"code": "server_restore_key_waits"`) {
		t.Errorf("a restore: %d %s", code, text)
	}
	code, text = callAPI(t, r.ts, "POST", path+"/plan", "secret", body)
	if code != http.StatusOK || !strings.Contains(text, `"refused_code": "server_restore_key_waits"`) {
		t.Errorf("a plan: %d %s", code, text)
	}
}
