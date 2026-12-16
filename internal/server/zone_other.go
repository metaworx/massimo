// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !windows

package server

// systemZoneKey is the key name of the host's zone in Windows' registry:
// none on another system (timezone.go).
func systemZoneKey() string { return "" }
