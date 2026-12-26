// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"testing"
	"time"
)

// The notices queued before their address was last confirmed count no more
// against its day.
func TestNoticeFullCountsAnewAfterAConfirmation(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	now := s.Now()
	rows := make([]OutboxMail, MailNoticesPerRecipient)
	for i := range rows {
		rows[i] = OutboxMail{Kind: NoticeKeyMade, Class: MailNotice, Recipient: "ann@example.org", State: MailSent, Created: now}
	}
	full := func() bool { return s.NoticeFull(rows, now.Add(-time.Hour), NoticeUnlocked, "ann@example.org") }
	if !full() {
		t.Error("a full day is not full")
	}
	rows[0].Reset = true
	if full() {
		t.Error("a mail of before the confirmation counts")
	}
}
