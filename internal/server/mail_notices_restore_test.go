// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"os"
	"path/filepath"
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
	a.s.wakeMail()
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
	a.step(t, "the wake", a.s.wakeMail)
	a.pass(t, mailIdle)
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
	testkit.Eventually(t, "the restored notice sent", func() bool { return len(a.fake.Messages()) == 1 })
}
