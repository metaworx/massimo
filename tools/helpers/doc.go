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
// code of its own; helpers_test.go is the check. kitlist_test.go holds the
// list of the kit in docs/testing.md, "The kit", to the exported names of
// internal/testkit and its packages (AP TestHelpers v1.1, Block 2).
// refused_test.go keeps a test's dead address out of a listener closed: a
// test file that opens a listener or a test server for its address alone,
// closes it and uses the address after fails, unless refused.txt (empty)
// names its function; the dead address of a test is testkit.RefusedAddr,
// whose port a TCP socket holds until the test ends, against the system's
// choice of a port for another socket: bound and connected to a second
// socket on unix, bound alone on Windows.
// requests_test.go keeps a request out of a test's own hands where the kit
// sends it (AP RequestHelpers v1.0, Block 5): a call of http.NewRequest,
// http.NewRequestWithContext, http.Get, http.Post or Get on a call of
// Client, in a test file under cmd, internal, packaging or tools (every
// build tag, read by a parse, so that a form in a string or a comment is no
// site), fails unless the comment directly above it reads "Built by hand,
// not through <helper>: <reason>", the helper a function of internal/testkit
// (testkit.Request) or of a test file of the same package (callWith) and
// the reason not empty. The comment is the allowance, and there is no list
// file; the core's own files, internal/testkit/request*.go, are the one
// exception. A request for a handler (httptest.NewRequest) and Get on a
// client of the test's own are not read, and neither is a reason's truth,
// which review reads.
package helpers
