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
    puts = sent_requests(page, "PUT", UI)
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
        with page.expect_request(lambda r: r.method == "PUT" and r.url.endswith("/api/v1/me/preferences/ui")):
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
    still unanswered: the moved order is what is shown, what the browser
    keeps and what the next save of another setting carries."""
    table, asked, held, sent = "**/ui/i18n/fr.json", [], [], []
    hold(page, table, "GET", asked, [])
    hold(page, UI, "PUT", held, sent)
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
        with page.expect_request(lambda r: r.method == "PUT" and r.url.endswith("/api/v1/me/preferences/ui")) as again:
            page.evaluate("setSetting('toastShown', 60)")
        assert again.value.post_data_json["order"] == TURNED, "the next save carries it"
        ui = saved(page, None, lambda ui: ui.get("toastShown") == 60)
        assert ui["order"] == TURNED and shown_order(page) == TURNED
    finally:
        unhold(page, table, asked)
        unhold(page, UI, held)


def test_a_save_that_fails_late_takes_no_move_back_from_a_limited_user(new_context, case, watch, guard, after_pages, cubes):
    """A setting's write, sent as the page was hidden, is held while a card is
    moved and that move's write goes through; the user is limited and the
    first write then fails: the server keeps the moved order over the retry,
    and the limit lifted shows it."""
    page = signed_in(new_context, guard, watch, user(case, after_pages))
    token = page.evaluate("state.token")
    saved(page, token, lambda ui: ui.get("poll") == 10)
    held = []

    def first(route):
        if route.request.method == "PUT" and not held:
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
        with page.expect_request(lambda r: r.method == "PUT" and r.url.endswith("/api/v1/me/preferences/ui")):
            held[0].abort()
        answered(page)
        assert server_ui(token).get("order") == TURNED, f"the move stays on the server: {server_ui(token)}"
        page.unroute("**/api/v1/me", routed)
        page.evaluate("loadMe(false)")
        ok, got = settled(page, lambda: shown_order(page), lambda got: got == TURNED, 15)
        assert ok, f"the cards stand as moved: {got}"
    finally:
        unhold(page, UI, held[1:])


def test_a_read_of_the_order_answered_late_sends_nothing_under_the_next_user(new_context, case, watch, guard, after_pages, cubes):
    """A user limited whose page has to read the server's order before it can
    save, the read held, signs out and another signs in: the late answer
    brings no write with the first user's order under the second's sign-in."""
    one, two = user(case, after_pages), user(case, after_pages)
    server_holds_settings(True, token=guest_session(one), order=TURNED)
    watch.expected.extend([("/api/v1/me/preferences", 500), ("/api/v1/me/preferences/ui", 401)])
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    failing = safe_route(page, "**/api/v1/me/preferences", lambda route: route.fulfill(status=500, content_type="application/json", body='{"error": "down"}'))
    enter(page, one)
    frames(page)
    page.unroute("**/api/v1/me/preferences", failing)
    page.evaluate("(o) => localStorage.setItem('massimo.order', o)", json.dumps(TURNED, separators=(",", ":")))  # the order this browser keeps of the first user
    routed = limit(page)
    held, sent = [], []
    hold(page, UI, "GET", held, sent)
    try:
        page.evaluate("setSetting('toastShown', 60)")
        assert wait_held(page, held, 10), "the save reads the server's order first"
        sign_out(page)
        page.unroute("**/api/v1/me", routed)
        puts = sent_requests(page, "PUT", UI)
        enter(page, two)
        token = page.evaluate("state.token")
        held.pop(0).fulfill(status=200, content_type="application/json", body=json.dumps({"order": TURNED}))
        page.evaluate("setSetting('toastShown', 25)")
        ui = saved(page, token, lambda ui: ui.get("toastShown") == 25)
        assert not ui.get("order"), f"nothing of the first user's order on the server: {ui}"
        theirs = [r.post_data_json for r in puts if r.post_data_json.get("order")]
        assert not theirs, f"no write carries it: {theirs}"
    finally:
        unhold(page, UI, held)


SERVER_ORDER = ["KEQ0000901", "KEQ0000902"]
BROWSER_ORDER = ["KEQ0000903", "KEQ0000904"]
OTHER_CUBE = "KEQ00009"  # the start of every serial of the two orders


def test_a_limited_user_never_takes_up_the_stored_order_of_the_cards(new_context, case, watch, guard, after_pages):
    """A limited user whose browser and preferences both hold an order of
    Cube serials: neither is on the page or in its settings, the browser's is
    in no request, My settings offers no order, and both stored values are as
    they were after a setting of another kind is saved (the page sends the
    server's order back as it is, since a write replaces the preference)."""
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
        told = [(m, u) for m, u, body in sent for serial in BROWSER_ORDER if serial in u + body]
        assert not told, f"{when}: the browser's order is in a request: {told}"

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
