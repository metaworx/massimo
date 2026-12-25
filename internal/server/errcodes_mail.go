// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The refusals of account mail (mail_api.go; AP Mail v1.0): the settings,
// the test mail, and the capability mail, which only the owner holds.
var (
	codeMailNeedsUsers      = errorCode("mail_needs_users", "mail is set up on a server with users only")
	codeMailBadValue        = errorCode("mail_bad_value", "%s: not a value the server takes", "field")
	codeMailNotSetUp        = errorCode("mail_not_set_up", "mail has no smarthost or no sender address yet")
	codeMailPasswordMissing = errorCode("mail_password_missing", "the smarthost has a user but no password is stored; enter it")
	codeMailPasswordLost    = errorCode("mail_password_lost", "the stored password does not open (opaque.key lost or another store's); enter it again")
	codeMailAddressBad      = errorCode("mail_address_bad", "not one plain e-mail address")
	codeMailTestLimit       = errorCode("mail_test_limit", "at most 5 test mails in 10 minutes; try again later")
	codeOwnerCapability     = errorCode("owner_capability", "only the owner holds the capability %q", "capability")
)
