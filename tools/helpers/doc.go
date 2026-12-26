// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package helpers holds the check that keeps a copied test helper out of
// the Go tests (AP TestHelpers v1.1, Block 3; docs/testing.md, "The
// authors' rule"): a function without a receiver, no test, benchmark, fuzz
// target or example, of a test file under app, cmd, internal, packaging or
// tools (every build tag) or of the kit's own files under internal/testkit,
// whose body is another's in a second package, comments and blanks apart, or
// whose name, its first letter folded, and its parameter and result types
// are those of an exported function of the kit, fails `go test`, unless
// allowed.txt names the pair with its reason.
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
// Client, in a test file under app, cmd, internal, packaging or tools (every
// build tag, read by a parse, so that a form in a string or a comment is no
// site), fails unless the comment directly above it reads "Built by hand,
// not through <helper>: <reason>", the helper a function of internal/testkit
// (testkit.Request) or of a test file of the same package (callWith) and
// the reason not empty. The comment is the allowance, and there is no list
// file; the core's own files, internal/testkit/request*.go, are the one
// exception. A request for a handler (httptest.NewRequest) and Get on a
// client of the test's own are not read, and neither is a reason's truth,
// which review reads.
// unscaled_test.go keeps a wait by a literal out of the tests (AP
// UnscaledWaits v1.0, Block 4): a time.Sleep, After, AfterFunc, NewTimer,
// NewTicker or Tick whose duration is not the kit's scale, a context's
// WithTimeout, WithDeadline or their Cause forms and a connection's deadline
// of a duration written out, and time.Since(x) or time.Now().Sub(x), x a
// variable, compared with one (also through a variable that holds it) fail
// unless the line says, in a comment, `Built by hand, not through <helper>:
// <reason>`, the helper a function or a method of the module and the reason
// three words at least. A duration is the scale's where it comes from
// testkit.Scale, or from a name, a function or a package value of the
// module, all of whose values do. It does not read whether the reason is true.
// Its comment has the form of requests_test.go's, and each guard reads it
// with a parser of its own.
// goroutines_test.go keeps a request that fails the test on the test's own
// goroutine (AP TestLeftovers v1.1, Block 1): in the test files under cmd,
// internal, packaging and tools, a call of testkit.Request, or of a function
// or method of the same package's test files that reaches it (a local
// function literal among them), fails where a go statement, a method Go,
// time.AfterFunc, context.AfterFunc or a function of the package's that runs
// its parameter so (atOnce) runs it. There is no list and no comment that
// excuses a place. It does not see a callback that the product, a server or
// a fake Cube runs, nor a helper reached through a struct field or an
// interface, and it takes two methods of one name for one.
package helpers
