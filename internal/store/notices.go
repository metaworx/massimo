// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The security notices as the outbox bounds them (AP Mail v1.0, Block 7).
// The server writes them (internal/server, mail_notices.go); the restore
// brings the waiting ones over (restore_notices.go), and both ask here.

import (
	"slices"
	"strings"
	"time"
)

// The kinds of security notice.
const (
	NoticePasswordSet       = "notice_password_set"
	NoticePasswordChanged   = "notice_password_changed"
	NoticePasswordRemoved   = "notice_password_removed"
	NoticeCodeGiven         = "notice_code_given"
	NoticeCodePassword      = "notice_code_password"
	NoticeFactorOn          = "notice_factor_on"
	NoticeFactorOff         = "notice_factor_off"
	NoticeFactorReset       = "notice_factor_reset"
	NoticeFactorRenewed     = "notice_factor_renewed"
	NoticeRecoveryUsed      = "notice_recovery_used"
	NoticeCodesClosed       = "notice_codes_closed"
	NoticeUnlocked          = "notice_unlocked"
	NoticeKeyMade           = "notice_key_made"
	NoticeKeyRekeyed        = "notice_key_rekeyed"
	NoticeAccountLinked     = "notice_account_linked"
	NoticeAccountRemoved    = "notice_account_removed"
	NoticeAddressChanged    = "notice_address_changed"
	NoticeAddressRemoved    = "notice_address_removed"
	NoticeUserDisabled      = "notice_user_disabled"
	NoticeUserEnabled       = "notice_user_enabled"
	NoticeRoleRaised        = "notice_role_raised"
	NoticeRoleLowered       = "notice_role_lowered"
	NoticeProviderFactorOff = "notice_provider_factor_off"
	NoticeProviderFactorOn  = "notice_provider_factor_on"
	NoticeKeyWidened        = "notice_key_widened"
	NoticeProviderChanged   = "notice_provider_changed"
	NoticeSessionsEnded     = "notice_sessions_ended"
	// NoticeInvalidated tells every user that sign-ins, passwords or keys
	// were ended for all users (AP IncidentTools v1.3, Block 8).
	NoticeInvalidated     = "invalidated"
	NoticeRestored        = "notice_restored"
	NoticeUserEndLater    = "notice_user_end_later"
	NoticeScopeCleared    = "notice_scope_cleared"
	NoticeBoundCleared    = "notice_bound_cleared"
	NoticeAddressReleased = "notice_address_released"
	// NoticeFactorAsked says that a reset of the second factor was asked
	// for after the password (AP Mail v1.0, Block 8).
	NoticeFactorAsked = "notice_factor_asked"
	// NoticeAddressUnvouched tells of an address whose provider account
	// no longer confirms it: removed or kept.
	NoticeAddressUnvouched = "notice_address_unvouched"
	// The two of the security notices' own switch, told to the owners.
	NoticeNoticesOff = "notice_notices_off"
	NoticeNoticesOn  = "notice_notices_on"
	// NoticeMailChanged tells the owners, by the settings of before, that
	// mail was switched off or its smarthost or sender changed.
	NoticeMailChanged = "notice_mail_changed"
	// NoticeUserDeleted tells the addresses a removed user had.
	NoticeUserDeleted = "notice_user_deleted"
	// NoticePasswordReset tells that the password was set anew by a mailed
	// link (AP Mail v1.0, Block 10).
	NoticePasswordReset = "notice_password_reset"
	// NoticeOwnerWait tells the other owners that somebody else made an
	// account an owner or gave an owner a way in, and what that means for the
	// sensitive mail settings' wait (AP Mail v1.0, Block 11).
	NoticeOwnerWait = "notice_owner_wait"
	// NoticeMore says that further notices were dropped for a limit.
	NoticeMore = "notice_more"
)

// NoticeKinds returns every kind of security notice.
func NoticeKinds() []string {
	return []string{NoticePasswordSet, NoticePasswordChanged, NoticePasswordRemoved, NoticeCodeGiven, NoticeCodePassword,
		NoticeFactorOn, NoticeFactorOff, NoticeFactorReset, NoticeFactorRenewed, NoticeRecoveryUsed, NoticeCodesClosed,
		NoticeUnlocked, NoticeKeyMade, NoticeKeyRekeyed, NoticeAccountLinked, NoticeAccountRemoved, NoticeAddressChanged,
		NoticeAddressRemoved, NoticeUserDisabled, NoticeUserEnabled, NoticeRoleRaised, NoticeRoleLowered, NoticeProviderFactorOff,
		NoticeProviderFactorOn, NoticeKeyWidened, NoticeProviderChanged, NoticeSessionsEnded, NoticeInvalidated, NoticeRestored, NoticeUserEndLater, NoticeScopeCleared,
		NoticeBoundCleared, NoticeAddressReleased, NoticeAddressUnvouched, NoticeMailChanged, NoticeUserDeleted,
		NoticeNoticesOff, NoticeNoticesOn,
		NoticeFactorAsked, NoticePasswordReset, NoticeOwnerWait, NoticeMore}
}

// NoticeReserved reports whether a kind of notice tells of a takeover: it
// is bound by its own kind's limit alone, so that no number of other
// notices silences it, and it is sent ahead of the others.
func NoticeReserved(kind string) bool {
	switch kind {
	case NoticePasswordSet, NoticePasswordChanged, NoticePasswordRemoved, NoticeAddressChanged, NoticeAddressRemoved,
		NoticeFactorOff, NoticeFactorReset, NoticeCodePassword, NoticeAccountLinked,
		NoticeUserEnabled, NoticeRoleRaised, NoticeProviderFactorOff, NoticeKeyWidened, NoticeProviderChanged,
		NoticeUserEndLater, NoticeScopeCleared, NoticeBoundCleared, NoticeAddressReleased, NoticeAddressUnvouched, NoticeMailChanged, NoticeUserDeleted,
		NoticeNoticesOff, NoticeNoticesOn, NoticeFactorAsked, NoticePasswordReset, NoticeOwnerWait, NoticeInvalidated:
		return true
	}
	return false
}

// NoticeFull reports whether the recipient to has had what the window since
// since gives it of notices of kind, by the mails of rows queued in it: of
// NoticeMore one (the window a day, or MailMoreAgain for a dropped notice of
// a reserved kind); of a reserved kind no bound here; of any other,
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

// NoticeClosings returns the lines a notice ends with, in each language the
// server writes it in: today's first (the text mail.notice.never of the
// page's i18n files, which a test holds it to), then those of before, so that
// an older notice is still one. A restore brings no notice without one.
func NoticeClosings() []string {
	return []string{
		"Massimo never asks you by mail for a password or a code. A link in a mail from Massimo only opens your own server's page: check its address before you type anything.",
		"Massimo fragt dich nie per E-Mail nach einem Passwort oder einem Code. Ein Link in einer E-Mail von Massimo öffnet nur die Seite deines eigenen Servers: Prüfe ihre Adresse, bevor du etwas eingibst.",
		"Massimo ne vous demande jamais par e-mail un mot de passe ou un code. Un lien dans un e-mail de Massimo n'ouvre que la page de votre propre serveur : vérifiez son adresse avant de saisir quoi que ce soit.",
		"Massimo non ti chiede mai per e-mail una password o un codice. Un link in un'e-mail di Massimo apre solo la pagina del tuo server: controllane l'indirizzo prima di digitare qualcosa.",
		"Massimo vraagt je nooit per e-mail om een wachtwoord of een code. Een link in een e-mail van Massimo opent alleen de pagina van je eigen server: controleer het adres voordat je iets invult.",
		"Massimo nigdy nie prosi e-mailem o hasło ani kod. Link w e-mailu od Massimo otwiera tylko stronę Twojego serwera: sprawdź jej adres, zanim cokolwiek wpiszesz.",
		// the closings of before: a notice queued with one is one still
		"Massimo never asks you by mail to call a number, open a link or send a password.",
		"Massimo bittet dich nie per E-Mail, eine Nummer anzurufen, einen Link zu öffnen oder ein Passwort zu senden.",
		"Massimo ne vous demande jamais par e-mail d'appeler un numéro, d'ouvrir un lien ou d'envoyer un mot de passe.",
		"Massimo non ti chiede mai per e-mail di chiamare un numero, aprire un link o inviare una password.",
		"Massimo vraagt je nooit per e-mail om een nummer te bellen, een link te openen of een wachtwoord te sturen.",
		"Massimo nigdy nie prosi e-mailem o telefon, otwarcie linku ani przesłanie hasła.",
	}
}

// closed reports whether body holds one of NoticeClosings.
func closed(body string) bool {
	return slices.ContainsFunc(NoticeClosings(), func(line string) bool { return strings.Contains(body, line) })
}

// noticeKind reports whether kind is one of NoticeKinds.
func noticeKind(kind string) bool { return slices.Contains(NoticeKinds(), kind) }
