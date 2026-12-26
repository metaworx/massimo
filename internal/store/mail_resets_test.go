// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The confirmation of an address starts its counting anew (mail_resets.go;
// AP Mail v1.0, Block 6).

import (
	"context"
	"testing"
	"time"
)

// recentResets is, for the mails NewMail's admit is given, whether each was
// reset by a confirmation; nothing is queued.
func recentResets(t *testing.T, s *Store) []bool {
	t.Helper()
	var out []bool
	now := s.Now()
	_, err := s.NewMail(context.Background(), OutboxMail{MessageID: "<r@example.org>", Kind: "notice", Recipient: "none@example.org",
		GiveUp: now.Add(time.Hour), NextTry: now, Created: now}, "body", now.Add(-24*time.Hour), func(mails []OutboxMail) error {
		for _, m := range mails {
			out = append(out, m.Reset)
		}
		return context.Canceled
	})
	if err == nil {
		t.Fatal("queued")
	}
	return out
}

func TestMailConfirmationStartsTheCountAnew(t *testing.T) {
	t.Parallel()
	for name, confirm := range map[string]func(t *testing.T, s *Store, userID int64){
		"a link":     func(t *testing.T, s *Store, userID int64) { verifyBy(t, s, userID, "x@example.org", s.Now()) },
		"a provider": func(t *testing.T, s *Store, userID int64) { vouch(t, s, userID, "x@example.org", 0) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			s := open(t, dir)
			ann, ben := emailUser(t, s, "ann"), emailUser(t, s, "ben")
			// not ann's address, so the row keeps its mark alone
			first := sentTo(t, s, ann.ID, "x@example.org")
			wantRecipient(t, s, "hashed", first, "x@example.org", false)
			sentTo(t, s, ann.ID, "other@example.org")
			if got := recentResets(t, s); len(got) != 2 || got[0] || got[1] {
				t.Fatalf("before: %v", got)
			}
			confirm(t, s, ben.ID) // by another account
			s.Close()
			s = open(t, dir)
			if got := recentResets(t, s); len(got) != 2 || !got[0] || got[1] {
				t.Errorf("after, and a restart: %v", got)
			}
			sentTo(t, s, ann.ID, "x@example.org")
			if got := recentResets(t, s); len(got) != 3 || got[2] {
				t.Errorf("a mail after it counts: %v", got)
			}
			if err := s.PruneMailResets(context.Background(), s.Now().Add(mailResetLife)); err != nil {
				t.Fatal(err)
			}
			var n int
			if err := s.db.QueryRow(`SELECT count(*) FROM mail_address_resets`).Scan(&n); err != nil || n != 0 {
				t.Errorf("after a day: %d rows %v", n, err)
			}
		})
	}
}
