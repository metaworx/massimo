# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The server's page tells an app older than the server needs (AP
AppPages v1.4, Block 22, D30-F): in the app, where the bridge's contract
number (massimo.version) is below the app_contract.min of /healthz,
a note at the top of the page says "Update the app", with no Hide, in the
way of nothing, and the sign-in card says it too, since the page is
hidden while signed out; at the number, in a browser, and from an answer
with no min, there is none; the answer is read at each look, so that a
server restarted with a higher min shows it at the next poll. /healthz is
answered through safe_route with the min, as test_maint_updates.py does
its updates; the bridge is the fake one of kind server."""
import json

from conftest import TOKEN, URL
from helpers import click_aside, open_main_menu, page_text, safe_route, wait_until, own_page

NOTICE = "#app-old"
CARD_NOTICE = "#login-app-old"


def healthz_min(page, answer):
    """GET /healthz answered with the server's own answer and app_contract.min set to answer()'s number, left out for None. Returns the
    reads' count."""
    reads = []

    def handle(route):
        res = route.fetch()
        body = res.json()
        got = answer()
        if got is None:
            body.pop("app_contract", None)
        else:
            body["app_contract"] = {"min": got}
        reads.append(route.request.url)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
    safe_route(page, "**/healthz", handle)
    return reads


def server_page(new_context, guard, watch, min_, *, contract=None, bridge=True, token=True):
    """The page loaded with /healthz saying min_ (None: no field), in the app's bridge of kind server with the contract number, or
    without a bridge for a browser; token False for the sign-in card."""
    config = {"kind": "server", "token": TOKEN if token else None}
    if contract is not None:
        config["contract"] = contract
    page = own_page(new_context, guard, watch, bridge=config if bridge else None, token=token and not bridge)
    mins = [min_]
    healthz_min(page, lambda: mins[0])
    page.mins = mins
    page.goto(URL)
    # the version check has run: the page holds the server's version
    assert wait_until(page, "state.version !== null", 10), "the version check ran"
    return page


def test_an_app_below_min_shows_the_notice(new_context, case, watch, guard):
    """The bridge's number below min: the note shows its words, with no
    Hide, a click elsewhere leaves it, and it blocks nothing; a server
    restarted with another min shows or drops it at the next look."""
    page = server_page(new_context, guard, watch, 14, contract=12)
    note = page.locator(NOTICE)
    note.wait_for(state="visible")
    assert note.inner_text() == page_text(page, "notice.appOld"), "its words"
    assert note.get_attribute("role") == "note"
    assert note.locator("button").count() == 0, "no Hide"
    click_aside(page)
    page.keyboard.press("Escape")
    assert note.is_visible(), "a click elsewhere leaves it"
    assert page.locator("#app-old-slot").evaluate("(el) => el.closest('main') !== null && el === el.closest('main').firstElementChild"), "at the top of main"
    assert page.locator(CARD_NOTICE).is_hidden(), "the card is not open"
    # the page is not blocked: the header's menu still opens
    assert open_main_menu(page).get_attribute("open") is not None, "blocks nothing"
    # the next look reads min again: the server restarted at the number drops it, at a higher one shows it again
    page.mins[0] = 12
    page.evaluate("() => checkVersion()")
    note.wait_for(state="detached")
    page.mins[0] = 13
    page.evaluate("() => checkVersion()")
    note.wait_for(state="visible")


def test_an_app_at_min_shows_none(new_context, case, watch, guard):
    """At min, above it, and from an answer without the field: no note on
    the page (the sign-in card's is the last test's)."""
    for min_, contract in ((12, 12), (9, 12), (None, 12), (None, 3), (0, 3)):
        page = server_page(new_context, guard, watch, min_, contract=contract)
        assert page.locator(NOTICE).count() == 0, f"min {min_}, the app's number {contract}: none"
        page.context.close()


def test_a_browser_shows_none(new_context, case, watch, guard):
    """No bridge, a browser: there is no check, whatever min says."""
    page = server_page(new_context, guard, watch, 99, bridge=False)
    assert page.evaluate("!window.massimo"), "no bridge"
    assert page.locator(NOTICE).count() == 0 and page.locator(CARD_NOTICE).count() == 0


def test_the_sign_in_card_says_it_too(new_context, case, watch, guard):
    """Signed out in the app, where <main> is hidden: the card draws the
    same note with its own copy, none at the number."""
    page = server_page(new_context, guard, watch, 14, contract=12, token=False)
    page.locator("#login-dialog[open]").wait_for()
    assert page.locator("main").is_hidden(), "the page is hidden while signed out"
    card = page.locator(CARD_NOTICE)
    card.wait_for(state="visible")
    assert card.inner_text() == page_text(page, "notice.appOld"), "the card's own copy"
    assert card.locator("button").count() == 0, "no Hide"
    assert page.locator(NOTICE).is_hidden(), "the page's copy stays in the hidden main"
    # at the number it goes, the same signal
    page.mins[0] = 12
    page.evaluate("() => checkVersion()")
    card.wait_for(state="detached")
