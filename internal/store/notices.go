// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The security notices as the outbox bounds them (AP Mail v1.0, Block 7).
// The server writes them (internal/server, mail_notices.go); the restore
// brings the waiting ones over (restore_notices.go), and both ask here.

import (
	"slices"
	"time"
)

// The kinds of security notice.
const (
	NoticePasswordSet     = "notice_password_set"
	NoticePasswordChanged = "notice_password_changed"
	NoticePasswordRemoved = "notice_password_removed"
	NoticeCodeGiven       = "notice_code_given"
	NoticeCodePassword    = "notice_code_password"
	NoticeFactorOn        = "notice_factor_on"
	NoticeFactorOff       = "notice_factor_off"
	NoticeFactorReset     = "notice_factor_reset"
	NoticeFactorRenewed   = "notice_factor_renewed"
	NoticeRecoveryUsed    = "notice_recovery_used"
	NoticeCodesClosed     = "notice_codes_closed"
	NoticeUnlocked        = "notice_unlocked"
	NoticeKeyMade         = "notice_key_made"
	NoticeKeyRekeyed      = "notice_key_rekeyed"
	NoticeAccountLinked   = "notice_account_linked"
	NoticeAccountRemoved  = "notice_account_removed"
	NoticeAddressChanged  = "notice_address_changed"
	NoticeAddressRemoved  = "notice_address_removed"
	// NoticeFactorAsked says that a reset of the second factor was asked
	// for after the password (AP Mail v1.0, Block 8).
	NoticeFactorAsked = "notice_factor_asked"
	// NoticeMore says that further notices were dropped for a limit.
	NoticeMore = "notice_more"
)

// NoticeKinds returns every kind of security notice.
func NoticeKinds() []string {
	return []string{NoticePasswordSet, NoticePasswordChanged, NoticePasswordRemoved, NoticeCodeGiven, NoticeCodePassword,
		NoticeFactorOn, NoticeFactorOff, NoticeFactorReset, NoticeFactorRenewed, NoticeRecoveryUsed, NoticeCodesClosed,
		NoticeUnlocked, NoticeKeyMade, NoticeKeyRekeyed, NoticeAccountLinked, NoticeAccountRemoved, NoticeAddressChanged,
		NoticeAddressRemoved, NoticeFactorAsked, NoticeMore}
}

// NoticeReserved reports whether a kind of notice tells of a takeover: it
// is bound by its own kind's limit alone, so that no number of other
// notices silences it, and it is sent ahead of the others.
func NoticeReserved(kind string) bool {
	switch kind {
	case NoticePasswordSet, NoticePasswordChanged, NoticePasswordRemoved, NoticeAddressChanged, NoticeAddressRemoved,
		NoticeFactorOff, NoticeFactorReset, NoticeCodePassword, NoticeAccountLinked, NoticeFactorAsked:
		return true
	}
	return false
}

// NoticeFull reports whether the recipient to has had what a day gives it of
// notices of kind, by the mails of rows queued since since: of NoticeMore
// one; of a reserved kind no bound here; of any other,
// MailNoticesPerRecipient of the kinds that are neither.
func (s *Store) NoticeFull(rows []OutboxMail, since time.Time, kind, to string) bool {
	if NoticeReserved(kind) {
		return false
	}
	bound := MailNoticesPerRecipient
	if kind == NoticeMore {
		bound = 1
	}
	n := 0
	for _, m := range rows {
		counts := m.Class == MailNotice && !NoticeReserved(m.Kind) && (m.Kind == NoticeMore) == (kind == NoticeMore)
		if counts && m.State != MailCancelled && m.Created.After(since) && s.SentTo(m, to) {
			n++
		}
	}
	return n >= bound
}

// noticeKind reports whether kind is one of NoticeKinds.
func noticeKind(kind string) bool { return slices.Contains(NoticeKinds(), kind) }
