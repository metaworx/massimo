# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A write of the page carries a key of its own (Idempotency-Key), so that
the server runs it once where it is sent again on the way (AP ServerTrust,
Block 13): a new key for each write, none for a read, and a write refused
because its first sending still runs is asked for again under the same key,
its caller reading the headers of that answer too."""
import json

from helpers import safe_route

PATH = "**/api/v1/test-write"


def test_write_key(page, case, watch):
    watch.expected.append(("/api/v1/test-write", 409))  # the refusal is the test's
    seen = []

    def answer(route):
        seen.append(route.request.headers.get("idempotency-key"))
        if len(seen) == 1:
            route.fulfill(status=409, content_type="application/json",
                          body=json.dumps({"error": "still running", "code": "idempotency_running"}))
        else:
            route.fulfill(status=200, content_type="application/json", body='{"ok": true}')

    safe_route(page, PATH, answer)
    try:
        assert page.evaluate("api('POST', 'api/v1/test-write', {a: 1})") == {"ok": True}, "the answer of the second asking"
        assert len(seen) == 2 and seen[0] and seen[0] == seen[1], f"one key, asked twice ({seen})"
        seen[:] = ["first"]
        page.evaluate("api('PUT', 'api/v1/test-write', {a: 1})")
        assert seen[1] and seen[1] != seen[0], f"a new key for each write ({seen})"
        page.evaluate("api('GET', 'api/v1/test-write')")
        assert seen[2] is None, f"none for a read ({seen})"
    finally:
        page.unroute(PATH)


def test_a_retried_request_shows_its_caller_each_answer(page, case, watch):
    watch.expected.append(("/api/v1/test-write", 409))  # the refusal is the test's
    seen = []

    def answer(route):
        seen.append(route.request.url)
        if len(seen) == 1:
            route.fulfill(status=409, content_type="application/json",
                          body=json.dumps({"error": "still running", "code": "idempotency_running"}))
        else:
            route.fulfill(status=200, content_type="application/json", body='{"ok": true}',
                          headers={"X-Massimo-Passwords-Removed": "2026-11-20"})

    safe_route(page, PATH, answer)
    try:
        got = page.evaluate("""async () => {
          const got = [];
          await apiRequest('POST', 'api/v1/test-write', {a: 1}, {
            answered: (resp) => got.push([resp.status, resp.headers.get('X-Massimo-Passwords-Removed')]),
          });
          return got;
        }""")
        assert got == [[409, None], [200, "2026-11-20"]], f"the caller reads the second answer's header too ({got})"
    finally:
        page.unroute(PATH)
