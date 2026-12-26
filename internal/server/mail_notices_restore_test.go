// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
)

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
	if m.To[0] != "ann@example.org" || !strings.Contains(mailBodyText(t, m), "The account's login name: ann\r\n") ||
		!strings.Contains(m.Data, "Message-ID: "+row.MessageID) {
		t.Errorf("%v %q", m.To, mailBodyText(t, m))
	}
}
