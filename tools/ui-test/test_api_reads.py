# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page's reads counted (helpers.ApiReads, answered): a read the
page's document left open when the main frame got a new document is
forgotten, since neither requestfinished nor requestfailed comes for it
(Playwright 1.64, Chromium 156); the new document's reads are counted,
and a navigation within the document, or a request for a document that
brings none (a 204, a file to download), keeps every read open.

The page is the test's own, at an address of a host that does not exist,
whose document and PUTs the test's routes answer: a PUT is held, a server
that has not answered, which is the state the debounced push of the
user's settings (login.js) was in when page.goto left its document on CI
(test_a_closed_panel_reads_no_identities: "still open PUT
.../me/preferences/ui"). Nothing reaches the server under test, and no
wait is a pause: a request the test waits for is held, and what it
checks follows the event it waited for."""
from urllib.parse import urlparse

import pytest

from helpers import answer_all, answered, api_reads, hold, own_page, safe_route, wait_held

# The test's page: its host does not exist, its routes are the server.
ORIGIN = "http://api-reads.test"
# The debounced push of the user's settings, the PUT of the flake.
PUSH = "/api/v1/me/preferences/ui"
# The document: send(path) is a PUT the page makes on a call; with
# ?early it makes one of its own, as the page's start does at its load.
DOCUMENT = """<!doctype html><title>reads</title><script>
const send = (path) => { fetch(path, { method: "PUT", body: "{}" }).catch(() => {}); };
if (location.search.includes("early")) send("/api/v1/me/early");
</script>"""

# What the test's routes answer for a request for a document that brings
# none, by its path: nothing to show, and a file to download.
NO_DOCUMENT = {
    "/204": {"status": 204},
    "/download": {"status": 200, "content_type": "text/plain", "headers": {"Content-Disposition": 'attachment; filename="a.txt"'}, "body": "a"},
}

# The ways the main frame gets a new document, each from the page.
NAVIGATIONS = {
    "goto, another address": lambda page, search: page.goto(ORIGIN + "/?" + search + "&other"),
    "goto, the same address": lambda page, search: page.goto(ORIGIN + "/?" + search),
    "reload": lambda page, search: page.reload(),
}

pytestmark = pytest.mark.cases("1100-en")


def probe(new_context, guard, watch, search=""):
    """The test's page loaded at ?search, its requests counted from the
    start (api_reads), and the list of the PUTs it sends, held, each as
    the route that holds it."""
    page = own_page(new_context, guard, watch)
    held = []
    safe_route(page, ORIGIN + "/**", lambda route: route.fulfill(
        **NO_DOCUMENT.get(urlparse(route.request.url).path, {"status": 200, "content_type": "text/html", "body": DOCUMENT})))
    hold(page, ORIGIN + "/api/v1/**", "PUT", held, [])  # the later route, which a PUT meets first
    page.goto(ORIGIN + "/?" + search)
    return page, held


@pytest.mark.parametrize("how", NAVIGATIONS)
def test_a_read_left_open_at_a_navigation_is_forgotten(new_context, guard, watch, how):
    """The PUT of the settings is on its way, unanswered, when the page
    is loaded anew: its document is gone with it, and answered does not
    wait for it (it failed on CI so, naming the PUT still open). Fails
    on ApiReads before: the PUT stays open, and answered gives up."""
    page, held = probe(new_context, guard, watch)
    reads = api_reads(page)
    page.evaluate(f"() => {{ send({PUSH!r}); }}")
    assert wait_held(page, held), "the PUT is held: sent, and not answered"
    assert reads.pending() == [f"PUT {ORIGIN}{PUSH}"], "the PUT is the page's read without an answer"
    NAVIGATIONS[how](page, "")
    answered(page)
    assert reads.pending() == [], f"no read of the document that was left is open: {reads.pending()}"


@pytest.mark.parametrize("how", NAVIGATIONS)
def test_a_read_of_the_new_document_is_counted(new_context, guard, watch, how):
    """The new document's first read, which its own script sends at once,
    is open until it is answered, whatever the navigation that brought
    the document, and the one of the document that was left, open at
    that time, is not. Fails on a forgetting that comes after the new
    document's first read: it would be gone from the list."""
    page, held = probe(new_context, guard, watch, "early")
    reads = api_reads(page)
    assert wait_held(page, held), "the first document's read is held"
    old = held[0]
    assert reads.open == {old.request}, "and open"
    NAVIGATIONS[how](page, "early")
    assert wait_held(page, held, n=2), "the new document's read is held"
    new = held[1]
    assert new.request is not old.request, "another request"
    assert reads.open == {new.request}, f"the new document's read is open, the left one's is not: {reads.pending()}"
    answered(page, held=[new])  # held aside, it is the only one open
    answer_all([new])  # the server answers at last
    answered(page)
    assert reads.pending() == [], "answered, the new document's read is no longer open"


def test_a_navigation_within_the_document_keeps_its_reads_open(new_context, guard, watch):
    """A hash and history.pushState are navigations Playwright reports as
    the main frame's (framenavigated) with no new document: a read
    started before is still in flight, and answered waits for it."""
    page, held = probe(new_context, guard, watch)
    reads = api_reads(page)
    page.evaluate(f"() => {{ send({PUSH!r}); }}")
    assert wait_held(page, held), "the PUT is held"
    with page.expect_event("framenavigated"):
        page.evaluate("() => { location.hash = '#within'; }")
    with page.expect_event("framenavigated"):
        page.evaluate("() => { history.pushState({}, '', '/within'); }")
    assert reads.pending() == [f"PUT {ORIGIN}{PUSH}"], "the read of the same document is open still"
    assert not reads.answered(1, held=()), "and answered waits for it"
    answer_all([held[0]])
    answered(page)
    assert reads.pending() == [], "answered, it is no longer open"


@pytest.mark.parametrize("path, ends", [("/204", "requestfinished"), ("/download", "requestfailed")])
def test_a_request_for_a_document_that_brings_none_forgets_nothing(new_context, guard, watch, path, ends):
    """A request for a document that is answered with a 204, or with a
    file to download, ends without a commit: the page's reads stay open,
    and a hash change after it, which is a framenavigated too, forgets
    none of them either, as it would if the request had left the mark of
    a document on its way."""
    page, held = probe(new_context, guard, watch)
    reads = api_reads(page)
    page.evaluate(f"() => {{ send({PUSH!r}); }}")
    assert wait_held(page, held), "the PUT is held"
    with page.expect_event(ends, lambda r: r.url.endswith(path)):
        page.evaluate(f"() => {{ location.assign({path!r}); }}")
    with page.expect_event("framenavigated"):
        page.evaluate("() => { location.hash = '#after'; }")
    assert reads.pending() == [f"PUT {ORIGIN}{PUSH}"], "the read of the same document is open still"
    answer_all([held[0]])
    answered(page)
