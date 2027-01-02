// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The refusals of the heating units' routes (units_api.go).
var (
	codeUnitUnknown    = errorCode("unit_unknown", "no unit %s", "unit")
	codeUnitSourceOnly = errorCode("unit_source_only", "only the own key of the integration that provides a unit writes it")
)

// The owner's labels (unit_labels_api.go): an item written that the unit's
// description does not have, or has twice; and a path's option item whose
// value is not encoded as units.WireOptionItem has it.
var (
	codeUnitItemUnknown  = errorCode("unknown_item", "the unit's description has no one item %q", "item")
	codeUnitItemEncoding = errorCode("unit_item_encoding", "the option's value in %q is not base64url of UTF-8", "item")
)

// The bounds: a body over units.MaxDescription (413, as a preference's), and
// a new unit beyond units.MaxUnits.
var (
	codeUnitBodyTooLarge = errorCode("unit_body_too_large", "a unit's body holds at most %d bytes", "max")
	codeUnitLimit        = errorCode("unit_limit", "an integration provides at most %d units", "max")
)

// The commands to units (units_commands.go): a write the description does
// not allow, and the bounds; and the codes of a command's result.
var (
	codeUnitUnavailable  = errorCode("unit_unavailable", "the unit is not available")
	codeUnitNotConnected = errorCode("unit_not_connected", "the unit's source is not connected")
	codeUnitNoControl    = errorCode("unit_no_control", "the unit has no such field to set or action to run")
	codeUnitValue        = errorCode("unit_value_invalid", "the value of %s is refused (%s)", "key", "reason")
	codeUnitParamUnknown = errorCode("unit_param_unknown", "the action has no such parameter")
	codeUnitCommandLimit = errorCode("unit_command_limit", "%d commands of the unit wait already", "max")
	// of a user limited to apartments, whatever the units (AP HeatSource
	// v1.3, Block 9)
	codeUnitOwnCommandLimit = errorCode("unit_own_command_limit", "%d of your commands to heating units wait already", "max")
	// of all such users together, on one unit (D50-A)
	codeUnitGroupCommandLimit = errorCode("unit_group_command_limit", "%d commands of apartment users to the unit wait already", "max")

	codeUnitRefused = errorCode("unit_refused", "the unit's source refused the command")
	codeUnitTimeout = errorCode("unit_timeout", "the unit's source did not confirm the command")
	codeUnitLost    = errorCode("unit_lost", "the command did not reach the unit's source")
	codeUnitDeleted = errorCode("unit_deleted", "the unit was removed")
)
