// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The refusals of account mail (mail_api.go; AP Mail v1.0): the settings,
// the test mail, and the capability mail, which only the owner holds.
var (
	codeMailNeedsUsers       = errorCode("mail_needs_users", "mail is set up on a server with users only")
	codeMailBadValue         = errorCode("mail_bad_value", "%s: not a value the server takes", "field")
	codeMailNotSetUp         = errorCode("mail_not_set_up", "mail has no smarthost or no sender address yet")
	codeMailPasswordMissing  = errorCode("mail_password_missing", "the smarthost has a user but no password is stored; enter it")
	codeMailPasswordLost     = errorCode("mail_password_lost", "the stored password does not open (opaque.key lost or another store's); enter it again")
	codeMailAddressBad       = errorCode("mail_address_bad", "not one plain e-mail address")
	codeMailTestLimit        = errorCode("mail_test_limit", "at most 5 test mails in 10 minutes; try again later")
	codeMailTestDay          = errorCode("mail_test_day", "at most 20 test mails a day; try again later")
	codeMailTestBudget       = errorCode("mail_test_budget", "the server's mail limit of the hour or the day is used up; try again later")
	codeMailNoPublicAddress  = errorCode("mail_no_public_address", "no public https address: set MASSIMO_PUBLIC_URL")
	codeMailLinkGone         = errorCode("mail_link_gone", "this link is unknown, used or expired")
	codeMailLinkSignIn       = errorCode("mail_link_sign_in", "sign in as the user this link was sent to, then open it again")
	codeMailOff              = errorCode("mail_off", "this server sends no mail")
	codeMailLinkLimit        = errorCode("mail_link_limit", "too many link requests; try again later")
	codeEmailAlone           = errorCode("email_alone", "the e-mail address is changed in a request of its own")
	codeEmailNeedsPassword   = errorCode("email_needs_password", "set a password first: your e-mail address is changed with your password alone")
	codeMailNeedsPassword    = errorCode("mail_needs_password", "set a password first: where e-mail goes, switching it or its notices off, the password reset by mail and the warning after a restore are changed with your password alone")
	codeMailPasswordTooNew   = errorCode("mail_password_too_new", "your first password is less than 24 hours old: it counts for these changes of the e-mail settings from %s on", "until")
	codeEmailIntegrationUser = errorCode("email_integration_user", "%s is an integration's user, which has no e-mail address", "user")
	codeEmailNonePending     = errorCode("email_none_pending", "no e-mail address waits to be confirmed")
	codeEmailPendingChanged  = errorCode("email_pending_changed", "another e-mail address waits by now, or none; nothing was dropped")
	codeEmailVerifyLimit     = errorCode("email_verify_limit", "at most %d confirmation mails an hour and %d a day for one account; try again later", "hour", "day")
	codeOwnerCapability      = errorCode("owner_capability", "only the owner holds the capability %q", "capability")
)
