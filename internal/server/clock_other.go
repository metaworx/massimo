// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !linux || android

package server

// clockSynced is nil off Linux and on Android: whether the clock is
// synchronised is not asked there (clock_linux.go says why not on Android).
func clockSynced() *bool { return nil }
