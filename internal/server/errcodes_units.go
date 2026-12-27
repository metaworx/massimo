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
