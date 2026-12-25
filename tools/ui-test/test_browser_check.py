# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The check of the browser at a page's load (browser-probe.js,
browser-check.js), on the page at / and on the apps' connect page: with
everything there, no warning; with something the page needs taken away
before its scripts, the warning names it and can be closed, the page as
usable as before; and its text is in the page's language, read by the
check itself where the page cannot translate it."""
import pytest

from conftest import URL
from helpers import own_page, safe_route, settled, wait_rooms, wait_until

PAGES = pytest.mark.parametrize("where", ["web", "connect"])
WARNING = "#browser-warning"
TITLE = "#browser-warning .browser-title"
TITLES = {"en": "This browser is too old for Massimo", "de": "Dieser Browser ist zu alt für Massimo"}
MISSING = "window.massimoBrowser.missing"


def open_checked(new_context, guard, watch, where, init=None, routes=(), ready=True):
    """The page of where, in a context of its own: the page at / signed in,
    or the connect page with the fake bridge and no server. init runs
    before the page's scripts; routes, as (pattern, handler), are on the
    page before it loads; with ready, the page's usual state is waited
    for, the room tiles or the list of servers."""
    if where == "web":
        page = own_page(new_context, guard, watch, token=True, init=init, fresh_preferences=True)
    else:
        page = own_page(new_context, guard, watch, bridge={"servers": []}, init=init)
    for pattern, handler in routes:
        safe_route(page, pattern, handler)
    page.goto(URL if where == "web" else URL + "ui/connect.html")
    if ready:
        if where == "web":
            wait_rooms(page)
        else:
            page.locator("#servers").wait_for(state="visible")
    return page


def empty_script(route):
    """A script answered empty, as one the browser could not parse leaves it: nothing of it runs."""
    route.fulfill(status=200, content_type="text/javascript", body="")


def only_scripts(*names):
    """A route handler: every script of the page but those of names answered empty."""
    kept = tuple("/ui/" + name for name in names)

    def handler(route):
        if route.request.url.split("?")[0].endswith(kept):
            route.fallback()
        else:
            empty_script(route)

    return handler


@PAGES
def test_nothing_missing_shows_no_warning(new_context, case, watch, guard, where):
    page = open_checked(new_context, guard, watch, where)
    assert page.evaluate(MISSING) == []
    assert page.locator(WARNING).is_hidden()


@PAGES
def test_a_missing_feature_is_named_and_the_warning_closes(new_context, case, watch, guard, where):
    """EventSource taken away: the warning names it, in the case's language,
    the page reaches its usual state, and Close hides the warning. The page at / then fails to
    open its event stream, which is the lack the warning names."""
    page = open_checked(new_context, guard, watch, where, init="delete window.EventSource;")
    page.locator(WARNING).wait_for(state="visible")
    assert page.evaluate(MISSING) == ["EventSource"]
    assert page.locator("#browser-missing").inner_text() == "EventSource"
    assert page.locator(TITLE).inner_text() == TITLES[case.lang]
    page.locator("#browser-close").click()
    assert page.locator(WARNING).is_hidden()
    if where == "web":  # the connect page opens no stream
        # The page asks for the stream's ticket first, so its error may come late.
        came, _ = settled(page, lambda: any("EventSource" in p for p in watch.problems), bool, 10)
        assert came, "the page at / fails to open its event stream"
    watch.problems[:] = [p for p in watch.problems if "EventSource" not in p]


@PAGES
def test_a_syntax_the_browser_cannot_parse_is_named(new_context, case, watch, guard, where):
    """The probe answered empty, as a browser that cannot parse it leaves
    it: the warning names the syntax."""
    page = open_checked(new_context, guard, watch, where, routes=[("**/ui/browser-probe.js", empty_script)])
    page.locator(WARNING).wait_for(state="visible")
    assert page.locator("#browser-missing").inner_text() == "syntax"


# The page cannot translate, as in a browser too old: the probe and the check alone run.
CANNOT_TRANSLATE = [("**/ui/*.js", only_scripts("browser-probe.js", "browser-check.js"))]


@PAGES
def test_the_check_translates_where_the_page_cannot(new_context, case, watch, guard, where):
    """fetch taken away, and none of the page's scripts run: the warning is
    in the case's language all the same, the German read by the check
    itself. The page at / stays loading, as a browser too old leaves it,
    and the warning shows over the loading state."""
    page = open_checked(new_context, guard, watch, where, init="delete window.fetch;", routes=CANNOT_TRANSLATE, ready=False)
    page.locator(WARNING).wait_for(state="visible")
    assert wait_until(page, f"document.querySelector('{TITLE}').textContent === '{TITLES[case.lang]}'", 5)
    assert page.locator("#browser-missing").inner_text() == "fetch"
    if where == "web":
        assert page.evaluate("document.body.classList.contains('loading')"), "still loading"
        assert page.locator("#boot").is_visible()


@pytest.mark.cases("1100-de", "390-de")
@PAGES
def test_the_check_translates_where_the_syntax_cannot_be_parsed(new_context, case, watch, guard, where):
    """The probe and every other script of the page but the check answered
    empty, fetch left in place: the warning names the syntax, and its German
    is read by the check itself."""
    page = open_checked(new_context, guard, watch, where, routes=[("**/ui/*.js", only_scripts("browser-check.js"))], ready=False)
    page.locator(WARNING).wait_for(state="visible")
    assert wait_until(page, f"document.querySelector('{TITLE}').textContent === '{TITLES['de']}'", 5)
    assert page.locator("#browser-missing").inner_text() == "syntax"


@pytest.mark.cases("1100-en", "390-en")  # a German browser would get German anyway
def test_the_check_reads_the_stored_language(new_context, case, watch, guard):
    """German stored on this device, whatever the browser's language: the
    check, translating itself, writes the German."""
    page = open_checked(new_context, guard, watch, "web", init="delete window.fetch; localStorage.setItem('massimo.lang', 'de');",
                        routes=CANNOT_TRANSLATE, ready=False)
    page.locator(WARNING).wait_for(state="visible")
    assert wait_until(page, f"document.querySelector('{TITLE}').textContent === '{TITLES['de']}'", 5)
