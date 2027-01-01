// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of the apartments routes (apartments_api.go; AP Apartments
// v1.4, Block 4, D51-E), declared as errcodes.go declares its own.

var (
	codeApartmentUnknown        = errorCode("apartment_unknown", "no apartment %q", "apartment")
	codeApartmentKeyTaken       = errorCode("apartment_key_taken", "an apartment with the key %q exists already", "key")
	codeApartmentKeyReserved    = errorCode("apartment_key_reserved", "the key %q is reserved: choose another", "key")
	codeApartmentRoomUnknown    = errorCode("apartment_room_unknown", "no room %q", "room")
	codeApartmentRoomAbsent     = errorCode("apartment_room_absent", "the apartment holds no room %q", "room")
	codeApartmentUnitAbsent     = errorCode("apartment_unit_absent", "the apartment holds no heating unit %q", "unit")
	codeStayUnknown             = errorCode("stay_unknown", "no stay %q of %s in the apartment", "stay", "user")
	codeStayOverlap             = errorCode("stay_overlap", "the stay overlaps another stay of %s in the apartment", "user")
	codeStayPast                = errorCode("stay_past", "the stay is over: it is not changed, and only a purge removes it")
	codeApartmentZoneBad        = errorCode("apartment_zone_bad", "%q is no time zone: a name such as Europe/Zurich, or an offset such as +01:00", "zone")
	codeStayLocalBad            = errorCode("stay_local_bad", "%s: a local date and time as 2026-12-24T15:00, without a zone", "field")
	codeSettingZoneBad          = errorCode("setting_zone_bad", "%s %q is no time zone: a name such as Europe/Zurich, or an offset such as +01:00", "key", "zone")
	codeOwnerUnscoped           = errorCode("owner_unscoped", "an owner is never scoped: it takes no stay")
	codeIntegrationUserUnscoped = errorCode("integration_user_unscoped", "an integration's user takes the scope of its linked user: give the stay to that user")
	codeScopeChainTooDeep       = errorCode("scope_chain_too_deep", "the chain of who made whom is too long or broken (at most %d)", "limit")
	codeStayOutsideYours        = errorCode("stay_outside_yours", "a stay is given to a user you made, in an apartment of yours, and within your own stay there")
	codeCodeLifeBad             = errorCode("code_life_bad", "life is between %d and %d seconds", "min", "max")
	codeInvitationRoleNotGuest  = errorCode("invitation_role_not_guest", "%q is no guest role", "role")
	codeInvitationNotGuest      = errorCode("invitation_not_guest", "%s is no guest: add the stay on the apartment's card", "user")
	codeUserFlagsClearOnly      = errorCode("user_flags_clear_only", "bound_by_maker and scoped are cleared with false, never set, and never at a user's creation")
)
