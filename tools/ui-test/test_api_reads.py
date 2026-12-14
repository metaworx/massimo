# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page's reads counted (helpers.ApiReads, answered): a read the
page's document left open when the main frame got a new document is
forgotten, since neither requestfinished nor requestfailed comes for it
(Playwright 1.64, Chromium 156); the new document's reads are counted,
and a navigation within the document, or a request for a document that
brings none (a 204, a file to download), keeps every read open. A goto
to about:blank or a data: URL sends no request and is not in this: the
reads wait for the next navigation that loads from the network.

The page is the test's own, at an address of a host that does not exist,
whose document and PUTs the test's routes answer: a PUT is held, a server
that has not answered, which is the state the debounced push of the
user's settings (login.js) was in when page.goto left its document on CI
(test_a_closed_panel_reads_no_identities: "still open PUT
.../me/preferences/ui"). Nothing reaches the server under test, and no
wait is a pause: a request the test waits for is held, and what it
checks follows the event it waited for."""
from types import SimpleNamespace
from urllib.parse import urlparse

import pytest
from playwright.sync_api import Error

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
# none, by its path: nothing to show (a 204, a 205), a file to download
# (by its header, and by its type alone).
NO_DOCUMENT = {
    "/204": {"status": 204},
    "/205": {"status": 205},
    "/download": {"status": 200, "content_type": "text/plain", "headers": {"Content-Disposition": 'attachment; filename="a.txt"'}, "body": "a"},
    "/zip": {"status": 200, "content_type": "application/zip", "body": "PK"},
}

# The ways the main frame gets a new document, each from the page.
NAVIGATIONS = {
    "goto, another address": lambda page, search: page.goto(ORIGIN + "/?" + search + "&other"),
    "goto, the same address": lambda page, search: page.goto(ORIGIN + "/?" + search),
    "reload": lambda page, search: page.reload(),
}

pytestmark = pytest.mark.cases("1100-en")


class Stand(SimpleNamespace):
    """A stand-in for a Playwright request, response or frame, by its
    attributes; hashable, as the reads are kept in a set."""
    __hash__ = object.__hash__


class NoFrame(Stand):
    """A stand-in for a navigation request whose frame Playwright does not
    have yet, as the request of a popup that is issued before its page."""

    @property
    def frame(self):
        raise Error("Frame for this navigation request is not available")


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
    NAVIGATIONS[how](page, "")  # the held PUT is not unheld (hold): its host does not exist, the navigation cancels it, the context closes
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
    NAVIGATIONS[how](page, "early")  # the left document's held PUT is not unheld (hold): its host does not exist, the navigation cancels it, the context closes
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


@pytest.mark.parametrize("path, ends", [
    ("/204", "requestfinished"), ("/205", "requestfailed"), ("/download", "requestfailed"), ("/zip", "requestfailed")])
def test_a_request_for_a_document_that_brings_none_forgets_nothing(new_context, guard, watch, path, ends):
    """A request for a document that is answered with a 204 or 205, with
    a file to download (Content-Disposition: attachment) or with one the
    browser downloads for its type (a zip), ends without a commit: the
    page's reads stay open, and a hash change after it, which is a
    framenavigated too, forgets none of them either, as it would if the
    request had left the mark of a document on its way."""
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
    assert reads.pending() == [], "answered, it is no longer open"


def test_a_document_that_ends_before_it_commits_is_still_a_new_document(new_context, guard, watch):
    """The order of a navigation's events is measured, not guaranteed: the
    response, the commit (framenavigated), then the end of the request,
    and a small document might end first. A route cannot make the browser
    do that, so the events are replayed to the page's ApiReads by its
    listeners (_sent, _responded, _done, _navigated: rename them here
    with them), with stand-ins for the request, its response and the
    frame, in that other order: the mark of the request stands until the
    commit, which forgets the read of the document that was left."""
    page, held = probe(new_context, guard, watch)
    reads = api_reads(page)
    page.evaluate(f"() => {{ send({PUSH!r}); }}")
    assert wait_held(page, held), "the PUT is held"
    frame = Stand(parent_frame=None)
    request = Stand(url=ORIGIN + "/small", method="GET", frame=frame, is_navigation_request=lambda: True)
    reads._sent(request)
    reads._responded(Stand(request=request, status=200, headers={"content-type": "text/html"}))
    reads._done(request)  # the end of the request, before the commit
    assert reads.pending() == [f"PUT {ORIGIN}{PUSH}"], "nothing is forgotten before the commit"
    reads._navigated(frame)
    assert reads.pending() == [], f"the commit forgets the read of the document that was left: {reads.pending()}"


def test_a_navigation_request_whose_frame_is_not_available_is_no_main_document(new_context, guard, watch):
    """Playwright raises on request.frame for a navigation request that is
    issued before its frame belongs to a page (a popup's first request):
    the listener does not raise, it takes the request for none of this
    page's main frame, and the commit that follows forgets nothing."""
    page, held = probe(new_context, guard, watch)
    reads = api_reads(page)
    page.evaluate(f"() => {{ send({PUSH!r}); }}")
    assert wait_held(page, held), "the PUT is held"
    request = NoFrame(url=ORIGIN + "/popup", method="GET", is_navigation_request=lambda: True)
    reads._sent(request)  # does not raise
    reads._navigated(Stand(parent_frame=None))
    assert reads.pending() == [f"PUT {ORIGIN}{PUSH}"], "no document was asked for: nothing is forgotten"
