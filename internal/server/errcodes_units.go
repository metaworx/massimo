// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The refusals of the heating units' routes (units_api.go).
var (
	codeUnitUnknown    = errorCode("unit_unknown", "no unit %s", "unit")
	codeUnitSourceOnly = errorCode("unit_source_only", "only the own key of the integration that provides a unit writes it")
)
