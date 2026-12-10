// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of the refusals AP KeyLife added to the API keys' routes
// (users_api.go; docs/api-v1.md, "Tokens" and "Error codes"): an end
// date that has passed or is no time, the exclusion from the idle limit
// for who manages the key's user alone, a later end and a kept key's
// new secret for who manages the user alone, a key's life and its new
// secret refused for a session, an integration's key and a key that has
// ended. A key, or a session made from it, changes its own life with the
// password (AP KeyLife v1.3, D39-A; asks.go). The token routes' refusals
// from before KeyLife (the settings file's key, a token of another user,
// the sign-in's) are AP ErrorCodes' Block 4's.

// An API key's end date (AP KeyLife, Block 4): one not after the
// store's now, POST and PUT …/tokens; and an expires_at that reads as
// the zero time, which would else be taken for none, a user's too.
var (
	codeKeyEndPassed = errorCode("key_end_passed",
		"expires_at: %s has passed: an API key's end date is in the future; Revoke ends a key now", "expires_at")
	codeEndDateYearOne = errorCode("end_date_year_one",
		"expires_at: %s is no end date: want a time such as 2026-12-24T18:00:00Z, or null for none", "expires_at")
)

// A key kept from the idle limit, or held to it again, by a caller that
// does not manage the key's user (AP KeyLife, D7-A), at POST and PUT
// …/tokens.
var codeKeyKeepForbidden = errorCode("key_keep_forbidden",
	"only who manages user %s keeps a key from the idle limit, or holds it to it again", "user")

// A key's end moved later, or removed, by a caller that does not manage
// the key's user (AP KeyLife, D10-A), at PUT …/tokens/{id}.
var codeKeyEndLater = errorCode("key_end_later",
	"only who manages user %s moves a key's end date later or removes it; an earlier one is the key's user's too", "user")

// A key's life, PUT …/tokens/{id} (AP KeyLife, Blocks 3 and 4): a
// session's, and an integration's key kept from the limit.
var (
	codeKeyLifeSession = errorCode("key_life_session",
		"token %d is a session: it lasts 30 days from its last use, and only an API key's life changes", "token")
	codeKeyLifeIntegrationKept = errorCode("key_life_integration_kept",
		"the key is an integration's: it is always held to the idle limit, and its integration registers again once it ended")
)

// A key's new secret, POST …/tokens/{id}/rekey (AP KeyLife, Block 5): a
// session's, an integration's key, a key kept from the idle limit for
// who does not manage its user (D10-A), and a key that has ended.
var (
	codeNewSecretSession = errorCode("new_secret_session",
		"token %d is a session: only an API key takes a new secret; a session ends with Revoke or a sign-out", "token")
	codeNewSecretIntegration = errorCode("new_secret_integration",
		"the key is an integration's: it takes no new secret, since the integration learns its key by its approval's code alone; revoke it, and the integration registers again")
	codeNewSecretKept = errorCode("new_secret_kept",
		"key %d is kept from the idle limit: only who manages user %s gives it a new secret", "key", "user")
	codeNewSecretEnded = errorCode("new_secret_ended",
		"key %d has ended: only a live key takes a new secret; move its end date later or keep it from the idle limit first, or create another key", "key")
)

// A key held to addresses (AP KeyLife v1.3, Block 11, D25-A, D44-A): an
// entry of allowed_from that is neither an address nor a range; and a key
// made by a key held to addresses, or by a session made from one, with a
// list beyond that key's, at POST …/tokens. A request from none of the
// addresses, forwarded through a peer that is no trusted proxy, or
// through a trusted proxy whose X-Real-IP names another client than its
// X-Forwarded-For, is 401 token_wrong as a token that ended is (auth.go,
// keyFromRefused; AP MobileApp v1.7, Block 22, D150-F), its code
// key_address_refused withdrawn.
var (
	codeKeyFromBad = errorCode("key_from_bad",
		"allowed_from: %s is neither an address nor a CIDR range", "entry")
	codeKeyFromWider = errorCode("key_from_wider",
		"allowed_from: a key made by a key held to addresses lies within that key's, and %s does not", "entry")
)

// The refusal of a key's switch to manage other users without the
// password (AP KeyLife v1.3, Block 12, D26-A, D45-A): manages_users on a
// key without a list of addresses, at POST …/tokens or PUT …/tokens/{id},
// and a list removed while the switch is on.
var codeKeySwitchNeedsFrom = errorCode("key_switch_needs_from",
	"manages_users needs allowed_from: only a key held to addresses manages other users without the password")

// A key bound to the phone that made it (AP MobileApp v1.7, Block 22;
// keyproof.go): a header whose time is more than 30 s off the server's,
// 401 whatever the token, named by the offset in seconds (D152-C);
// bind_key at POST …/tokens that is no EC P-256 public key as an SPKI in
// base64url, or whose make proof is missing or wrong, and one beside
// allowed_from or manages_users, whatever their value (D156-C); and a
// bound key's list, switch
// or new secret, which it does not take (D156-C).
var (
	codeClockOff = errorCode("clock_off",
		"this phone's time for the server is %d s off the server's clock: try again", "offset")
	codeKeyBindBad = errorCode("key_bind_bad",
		"bind_key: not an EC P-256 public key (SPKI, base64url), or the bind_proof of purpose make does not match it")
	codeKeyBindList = errorCode("key_bind_list",
		"bind_key: a key bound to its phone holds no list of addresses and no manages_users switch")
	codeKeyBound = errorCode("key_bound",
		"key %d is bound to its phone: it takes no allowed_from, no manages_users and no new secret; the phone keeps its login anew", "key")
)
