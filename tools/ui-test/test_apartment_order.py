# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The order of Home's cards where a user is limited to apartments while the
page runs (AP HomePage, Block 7; AP Apartments v1.6): the order of one user
never reaches another's settings, a change made before the limit is not lost,
and one held over a failed read of who is in is shown and sent.

The users are the test's own; a user is limited by a scope added to the
server's own answer of who is in, as the server does for a stay or a maker."""
import json
import time

from conftest import URL, api_call, server_holds_settings, token_user
from helpers import (GUEST_PASSWORD, HIDE_PAGE, TWO_FIRST, TWO_SECOND, GuestSet, answered, dots_button, expire, frames, guest_session, hold, own_page,
                     pause_clock, safe_route, sent_requests, settled, shown_order, show_view, sign_in, sign_out, unhold, wait_held, wait_until)

LISTED = [TWO_FIRST, TWO_SECOND]
TURNED = [TWO_SECOND, TWO_FIRST]
UI = "**/api/v1/me/preferences/ui"


def user(case, after_pages):
    """The name of an operator of the test's own, with no apartment."""
    return GuestSet(case, after_pages, 0, role="operator").name


def signed_in(new_context, guard, watch, name):
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    enter(page, name)
    return page


def enter(page, name):
    sign_in(page, name, GUEST_PASSWORD, wait=None)
    page.locator("#rooms .cube-card").first.wait_for(state="attached")
    assert wait_until(page, "document.querySelectorAll('#rooms .cube-card').length === 2 && !!state.me && !document.body.classList.contains('no-sync')", 15)


def server_ui(token):
    return (api_call("GET", "api/v1/me/preferences", token=token) or {}).get("ui") or {}


def saved(page, token, check, seconds=10):
    """Waits until the server's ui of the token's user satisfies check; answers it."""
    ok, ui = settled(page, lambda: server_ui(token), check, seconds)
    assert ok, f"the server's ui: {ui}"
    return ui


def limited_by_answer(page):
    """Who is in answered from now on as of a user limited to apartments; answers the route, to take away."""
    def handle(route):
        got = route.fetch()
        if got.status != 200:
            route.fulfill(response=got)
            return
        route.fulfill(status=200, content_type="application/json", body=json.dumps(dict(got.json(), scope={"apartments": []})))
    return safe_route(page, "**/api/v1/me", handle)


def limit(page):
    """The user of the page limited to apartments from now on; answers the route, to take away."""
    routed = limited_by_answer(page)
    page.evaluate("loadMe(false)")
    assert wait_until(page, "cubeless()", 10), "limited"
    return routed


def turn(page):
    """The second card moved above the first, by its menu."""
    head = page.locator(f".cube-card[data-cube='{TWO_SECOND}'] .cube-card-head")
    dots_button(head).click()
    head.locator(".card-up").click()
    assert shown_order(page) == TURNED


def next_user_takes_nothing(new_context, case, guard, watch, after_pages, how):
    one, two = user(case, after_pages), user(case, after_pages)
    watch.expected.extend([("/api/v1/me", 401), ("/api/v1/cubes", 401), ("/api/v1/me/preferences/ui", 401)])
    page = signed_in(new_context, guard, watch, one)
    turn(page)
    saved(page, page.evaluate("state.token"), lambda ui: ui.get("order") == TURNED)
    routed = limit(page)
    if how == "sign-out":
        sign_out(page)
    else:
        expire(page)
    page.unroute("**/api/v1/me", routed)
    puts = sent_requests(page, "PATCH", UI)
    enter(page, two)
    token = page.evaluate("state.token")
    assert shown_order(page) == LISTED, "the next user's cards stand in the server's order"
    page.evaluate("setSetting('toastShown', 60)")
    ui = saved(page, token, lambda ui: ui.get("toastShown") == 60)
    assert not ui.get("order"), f"nothing of the first user's order on the server: {ui}"
    theirs = [r.post_data_json for r in puts if r.headers.get("authorization") == "Bearer " + token and r.post_data_json.get("order")]
    assert not theirs, f"nor in any write: {theirs}"


def test_the_next_user_takes_no_order_of_a_limited_user_who_signed_out(new_context, case, watch, guard, after_pages, cubes):
    next_user_takes_nothing(new_context, case, guard, watch, after_pages, "sign-out")


def test_the_next_user_takes_no_order_of_a_limited_user_whose_session_expired(new_context, case, watch, guard, after_pages, cubes):
    next_user_takes_nothing(new_context, case, guard, watch, after_pages, "expired")


def test_a_move_sent_as_the_page_is_hidden_is_kept_over_a_limit(new_context, case, watch, guard, after_pages, cubes):
    """A card moved, the page hidden within the second, the user limited and
    another setting changed: the server holds the order as moved, and with
    the limit lifted the cards stand in it."""
    page = signed_in(new_context, guard, watch, user(case, after_pages))
    token = page.evaluate("state.token")
    saved(page, token, lambda ui: ui.get("poll") == 10)
    pause_clock(page)
    try:
        turn(page)
        with page.expect_request(lambda r: r.method == "PATCH" and r.url.endswith("/api/v1/me/preferences/ui")):
            page.evaluate(HIDE_PAGE)
    finally:
        page.clock.resume()
    saved(page, token, lambda ui: ui.get("order") == TURNED)
    routed = limit(page)
    page.evaluate("setSetting('toastShown', 60)")
    ui = saved(page, token, lambda ui: ui.get("toastShown") == 60)
    assert ui.get("order") == TURNED, f"the order moved stays: {ui}"
    page.unroute("**/api/v1/me", routed)
    page.evaluate("loadMe(false)")
    ok, got = settled(page, lambda: shown_order(page), lambda got: got == TURNED, 15)
    assert ok, f"the cards stand as moved: {got}"


def load_with_a_held_change(page, watch, theirs, browser, changes, **more):
    """The page loaded anew with the server holding the order theirs, the
    browser the order browser and the changes kept from before (each as
    (from, to)), and the first read of who is in failing."""
    server_holds_settings(True, order=theirs, **more)
    now = int(time.time() * 1000)
    mark = {"who": "user:" + token_user(), "ui": {k: {"from": was, "to": new, "at": now} for k, (was, new) in changes.items()}}
    page.evaluate("([mark, order]) => { localStorage.setItem('massimo.held', mark); localStorage.setItem('massimo.order', order); }",
                  [json.dumps(mark), json.dumps(browser, separators=(",", ":"))])
    watch.expected.append(("/api/v1/me", 500))
    failed = []

    def once(route):
        if failed:
            route.fallback()
            return
        failed.append(True)
        route.fulfill(status=500, content_type="application/json", body='{"error": "down"}')
    safe_route(page, "**/api/v1/me", once)
    page.reload()
    return failed


def test_a_held_change_of_the_order_outlives_a_failed_first_read_of_who_is_in(page, case, watch, cubes):
    """The page is loaded with a change of the order kept from before, and
    the first read of who is in fails: once who is in is read, the change is
    what the cards show and what is sent."""
    failed = load_with_a_held_change(page, watch, LISTED, TURNED, {"order": (LISTED, TURNED)})
    ok, got = settled(page, lambda: shown_order(page), lambda got: got == TURNED, 20)
    assert failed and ok, f"the change is shown: {got}"
    ui = saved(page, None, lambda ui: ui.get("order") == TURNED)
    assert ui["order"] == TURNED


def test_another_held_change_leaves_the_servers_order_after_a_failed_first_read(page, case, watch, cubes):
    """Another setting's change is kept from before and the order is
    unchanged: the server's order, not the browser's, is shown once who is in
    is read, and stays on the server as the other change is sent."""
    failed = load_with_a_held_change(page, watch, TURNED, LISTED, {"toastShown": (40, 60)})
    ui = saved(page, None, lambda ui: ui.get("toastShown") == 60, 20)
    ok, got = settled(page, lambda: shown_order(page), lambda got: got == TURNED, 20)
    assert failed and ok, f"the server's order is shown: {got}"
    assert ui.get("order") == TURNED, f"and stays: {ui}"


def test_a_held_move_stays_where_the_language_arrives_while_it_is_being_sent(page, case, watch, cubes):
    """The first read of who is in fails with a move of a card kept from
    before; the retry's read takes it, and the table of the language the
    server holds arrives only after the move's write has gone out, which is
    still unanswered: the moved order is what is shown and what the browser
    keeps, and the next save of another setting sends that setting alone and
    leaves the server's order."""
    table, asked, held, sent = "**/ui/i18n/fr.json", [], [], []
    hold(page, table, "GET", asked, [])
    hold(page, UI, "PATCH", held, sent)
    stored = "localStorage.getItem('massimo.order')"
    moved = json.dumps(TURNED, separators=(",", ":"))
    try:
        load_with_a_held_change(page, watch, LISTED, TURNED, {"order": (LISTED, TURNED)}, lang="fr")
        assert wait_held(page, asked, 20), "the table of the server's language is asked for"
        assert wait_held(page, held, 10), "the move is being sent"
        asked.pop(0).continue_()
        assert wait_until(page, "i18n.lang === 'fr'", 10), "the table has arrived"
        ok, got = settled(page, lambda: shown_order(page), lambda got: len(got) == len(TURNED), 15)
        assert ok, f"the cards are drawn after the table: {got}"
        assert got == TURNED, "the move is shown"
        assert page.evaluate(stored) == moved, "and kept in the browser"
        assert held[0].request.post_data_json["order"] == TURNED, "as it was sent"
        held.pop(0).continue_()
        saved(page, None, lambda ui: ui.get("order") == TURNED)
        page.unroute(UI)
        with page.expect_request(lambda r: r.method == "PATCH" and r.url.endswith("/api/v1/me/preferences/ui")) as again:
            page.evaluate("setSetting('toastShown', 60)")
        assert "order" not in again.value.post_data_json, "the next save sends what changed alone"
        ui = saved(page, None, lambda ui: ui.get("toastShown") == 60)
        assert ui["order"] == TURNED and shown_order(page) == TURNED
    finally:
        unhold(page, table, asked)
        unhold(page, UI, held)


def test_a_save_that_fails_late_takes_no_move_back_from_a_limited_user(new_context, case, watch, guard, after_pages, cubes):
    """A setting's write, sent as the page was hidden, is held while a card is
    moved and that move's write goes through; the user is limited and the
    first write then fails: the server holds the setting and keeps the moved
    order, and the limit lifted shows it."""
    page = signed_in(new_context, guard, watch, user(case, after_pages))
    token = page.evaluate("state.token")
    saved(page, token, lambda ui: ui.get("poll") == 10)
    held = []

    def first(route):
        if route.request.method == "PATCH" and not held:
            held.append(route)
        else:
            route.continue_()
    safe_route(page, UI, first)
    try:
        page.evaluate("setSetting('toastShown', 60)")
        page.evaluate(HIDE_PAGE)
        assert wait_held(page, held), "the hidden page's write is out"
        turn(page)
        saved(page, token, lambda ui: ui.get("order") == TURNED)
        answered(page, held=held)
        routed = limit(page)
        held[0].abort()
        answered(page)
        saved(page, token, lambda ui: ui.get("toastShown") == 60, 20)
        assert server_ui(token).get("order") == TURNED, f"the move stays on the server: {server_ui(token)}"
        page.unroute("**/api/v1/me", routed)
        page.evaluate("loadMe(false)")
        ok, got = settled(page, lambda: shown_order(page), lambda got: got == TURNED, 15)
        assert ok, f"the cards stand as moved: {got}"
    finally:
        unhold(page, UI, held[1:])


SERVER_ORDER = ["KEQ0000901", "KEQ0000902"]
BROWSER_ORDER = ["KEQ0000903", "KEQ0000904"]
OTHER_CUBE = "KEQ00009"  # the start of every serial of the two orders


def test_a_limited_user_never_takes_up_the_stored_order_of_the_cards(new_context, case, watch, guard, after_pages):
    """A limited user whose browser and preferences both hold an order of
    Cube serials: neither is on the page or in its settings, the browser's is
    in no request, My settings offers no order, and both stored values are as
    they were after a setting of another kind is saved (a write sends what
    changed alone, and no request names the order)."""
    token = guest_session(user(case, after_pages))
    server_holds_settings(True, token=token, order=SERVER_ORDER)
    kept = json.dumps(BROWSER_ORDER, separators=(",", ":"))
    page = own_page(new_context, guard, watch, token=token, init=f"localStorage.setItem('massimo.order', '{kept}')")
    limited_by_answer(page)
    sent = []
    page.on("request", lambda r: sent.append((r.method, r.url, r.post_data or "")))
    page.goto(URL)
    assert wait_until(page, "state.me && state.me.scope && state.lastPoll", 15), "the limited user's start is over"
    answered(page)

    def nothing(when):
        assert OTHER_CUBE not in page.evaluate("JSON.stringify(state.settings)"), f"{when}: in the settings: {page.evaluate('state.settings.order')}"
        assert OTHER_CUBE not in page.content(), f"{when}: in the DOM"
        told = [(m, u) for m, u, body in sent if any(x in u + body for x in BROWSER_ORDER) or ("/me/preferences" in u and '"order"' in body)]
        assert not told, f"{when}: a request names the order: {told}"

    nothing("at the start")
    show_view(page, "prefs")
    page.locator("#me [data-device-only]").first.wait_for(state="attached")
    assert page.locator(".order-group").count() == 0, "no order in My settings"
    page.evaluate("setSetting('toastShown', 60)")
    ui = saved(page, token, lambda ui: ui.get("toastShown") == 60)
    answered(page)
    nothing("after another setting is saved")
    assert page.evaluate("localStorage.getItem('massimo.order')") == kept, "the browser's is left"
    assert ui.get("order") == SERVER_ORDER, "the server's is left"


def test_a_limited_users_tabs_take_no_order_from_a_writes_answer_or_from_each_other(new_context, case, watch, guard, after_pages):
    """Two tabs of a limited user whose preferences hold an order: after a
    write, whose answer holds the whole preference, and after the other tab's
    change, neither tab keeps a serial of it in the browser's store, its
    settings or the page."""
    token = guest_session(user(case, after_pages))
    server_holds_settings(True, token=token, order=SERVER_ORDER)
    page = own_page(new_context, guard, watch, token=token)
    tab = page.context.new_page()
    tab.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
    for at in (page, tab):
        limited_by_answer(at)
        at.goto(URL)
        assert wait_until(at, "state.me && state.me.scope && state.lastPoll", 15), "the limited user's start is over"
        answered(at)

    def nothing(when):
        for name, at in (("first", page), ("other", tab)):
            held = at.evaluate("JSON.stringify([Object.entries(localStorage), state.settings])") + at.content()
            assert OTHER_CUBE not in held, f"{when}: the {name} tab holds a serial: {at.evaluate('[localStorage.getItem(\'massimo.order\'), state.settings.order]')}"

    with page.expect_response(lambda r: r.request.method == "PATCH" and r.url.endswith("/api/v1/me/preferences/ui")) as answer:
        page.evaluate("setSetting('toastShown', 60)")
    assert answer.value.json()["value"].get("order") == SERVER_ORDER, "the write's answer holds the order"
    answered(page)
    assert wait_until(tab, "state.settings.toastShown === 60", 10), "the other tab follows"
    nothing("after a write's answer")
    tab.evaluate("setSetting('toastShown', 25)")
    assert wait_until(page, "state.settings.toastShown === 25", 10), "the first tab follows"
    answered(page)
    nothing("after the other tab's change")
    assert server_ui(token).get("order") == SERVER_ORDER, "the server's is left"
