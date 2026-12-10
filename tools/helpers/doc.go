// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package helpers holds the check that keeps a copied test helper out of
// the Go tests (AP TestHelpers v1.1, Block 3; docs/testing.md, "The
// authors' rule"): a function without a receiver, no test, benchmark, fuzz
// target or example, of a test file under cmd, internal, packaging or tools (every
// build tag) or of the kit's own files under internal/testkit, whose body
// is another's in a second package, comments and blanks apart, or whose
// name, its first letter folded, and its parameter and result types are
// those of an exported function of the kit, fails `go test`, unless allowed.txt names the pair with its reason.
// The list starts with the copies there were and only falls. It has no
// code of its own; helpers_test.go is the check.
package helpers
