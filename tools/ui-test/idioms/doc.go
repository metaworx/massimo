// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package idioms holds the guard of the UI tests' old idioms (AP
// SteadyTests, Blocks 4, 6, 23, 39 and 46): per test file of
// tools/ui-test, its fixed pauses (wait_for_timeout), its plain routes
// (page.route, not helpers.py's safe_route), its own definitions of a
// name helpers.py defines, its page scripts' writes of the page's state
// (state.<field>), its fills followed by a change event of its own (not
// helpers.py's commit_field), on the next line or on the same locator
// later in the function, and its deadlines of its own on the host's
// clock; and per Python file of the suite, its kit's among them, its
// literal timeouts of 1000 ms or more, which no UI_TEST_SCALE reaches;
// each counted against its list in this directory; and (AP TestHelpers
// v1.1, Block 3) per test file the names it imports from another test
// file (cross_imports.txt, the kit's files too), and every pair of
// functions of two files of the suite, test files and kit alike, that are
// equal, or 90 % alike over four lines or more, or 90 % alike over the
// characters of 60 or more, docstring and comments dropped (copies.txt, a
// pair and its reason a line; copies_test.go); and per test file the
// users and Cubes it removes in a finally, the page still open, in place
// of handing them to the after_pages fixture (removal_in_finally.txt), and
// (AP UiCleanup, Block 10) its own axe runs, Axe() in place of the kit's
// axe_results, which waits for the messages at the page's foot to be at
// rest (axe_run.txt), and its reads of a message card's rendered text,
// inner_text of a selector of the messages at the page's foot, which is
// none of a card that is not drawn yet, in place of the kit's wait_toast
// (toast_text.txt); and per Python file of the suite, the kit's among them,
// the boxes of two elements it reads apart, two bounding_box() reads of
// different expressions in one function whose results are used together,
// outside a settled(…) look and a boxes(…) call and in a function that does
// not pause the page's clock, in place of boxes() of helpers.py inside
// settled() (separate_boxes.txt). A list may only fall:
// a count above its listed one fails `go test`, and so does a count
// below it, until the commit that lowered it lowers the list too
// (docs/ui-testing.md, section 1). It has no code of its own;
// idioms_test.go is the guard. kitindex_test.go holds the index of the kit's
// names in docs/ui-testing.md, section 1, to the public names of helpers.py
// and conftest.py (AP TestHelpers v1.1, Block 2).
package idioms
