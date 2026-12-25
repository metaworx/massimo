# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page's loading state (index.html #boot, style.css, login.js
endLoading, boot.js): until the server has said who is in, Massimo's mark
alone in the middle of the window on the page's background, no top bar and
no sign-in card; then in one step the card or the page. A read of who is in
that fails shows an error with Retry in its place, and a stored Dark choice
is on the page before its scripts have run, in light and dark alike."""
import pytest

from conftest import URL
from helpers import own_page, released, safe_route, wait_held, wait_until

ME = "**/api/v1/me*"
BOOT_MARK = "#boot .brand-mark"
BOARD = "document.getElementById('boot')"
# The page's background, per mode: --bg of style.css.
BACKGROUND = {"light": "rgb(246, 246, 244)", "dark": "rgb(21, 21, 20)"}

SCHEMES = pytest.mark.parametrize("scheme", ["light", "dark"])


def hold_me(page):
    """GET /api/v1/me held until the test lets it go; mode["abort"] fails
    it instead, mode["pass"] lets it go to the server at once. Returns the
    held routes and the mode, whose "beside" holds the version check (let_go_beside)."""
    held, held_beside = [], []
    mode = {"abort": False, "pass": False, "beside": held_beside}

    def handle(route):
        if mode["abort"]:
            route.abort("failed")
        elif mode["pass"]:
            route.continue_()
        else:
            held.append(route)
    safe_route(page, ME, handle)
    # The page's check for a new version, sent beside it, is refused without a
    # token and opens the sign-in card by itself: held too, so that the mark's
    # state ends with who is in, as one answer of the server would end it.
    safe_route(page, "**/api/v1/update*", lambda route: held_beside.append(route))
    return held, mode


def let_go_beside(mode):
    """The requests held beside who is in (hold_me) go on."""
    for route in mode["beside"]:
        route.continue_()
    mode["beside"].clear()


def assert_only_the_mark(page, scheme, what):
    """Nothing of the page shows but the mark, in the middle of the window, on the page's background."""
    assert page.locator(BOOT_MARK).is_visible(), f"{what}: the mark shows"
    assert not page.locator(".top").is_visible(), f"{what}: no top bar"
    assert not page.locator("#login-dialog").is_visible(), f"{what}: no sign-in card"
    assert not page.locator(".top .brand-name").is_visible(), f"{what}: no logo row"
    box = page.locator(BOOT_MARK).bounding_box()
    view = page.viewport_size
    assert abs(box["x"] + box["width"] / 2 - view["width"] / 2) <= 2, f"{what}: the mark is in the middle, across: {box}"
    assert abs(box["y"] + box["height"] / 2 - view["height"] / 2) <= 2, f"{what}: the mark is in the middle, down: {box}"
    assert page.locator("#boot-error").is_hidden(), f"{what}: no error"
    boot_bg = page.evaluate(f"getComputedStyle({BOARD}).backgroundColor")
    body_bg = page.evaluate("getComputedStyle(document.body).backgroundColor")
    assert boot_bg == body_bg == BACKGROUND[scheme], f"{what}: on the page's background in {scheme}: {boot_bg}, {body_bg}"


@SCHEMES
def test_the_mark_alone_until_signed_out_is_known(new_context, case, watch, guard, scheme):
    """With who is in not yet answered, only the mark shows, centred;
    once the server says nobody is, the sign-in card is open and the mark
    and the bar are gone."""
    page = own_page(new_context, guard, watch, color_scheme=scheme)
    held, mode = hold_me(page)
    page.goto(URL)
    assert wait_held(page, held), "the read of who is in is held"
    assert_only_the_mark(page, scheme, "loading")
    released(page, held.pop(0))
    assert wait_until(page, "document.getElementById('login-dialog').open", 5), "signed out: the card opens"
    assert page.evaluate("document.body.classList.contains('loading')") is False, "the state ended"
    assert page.locator("#boot").is_hidden(), "the mark is gone"
    assert not page.locator(".top").is_visible(), "the bar stays hidden behind the card"
    let_go_beside(mode)


@SCHEMES
def test_the_mark_alone_until_signed_in_is_known(new_context, case, watch, guard, scheme):
    """With who is in not yet answered, only the mark shows; signed in,
    the bar and its full logo show and the mark is gone."""
    page = own_page(new_context, guard, watch, token=True, color_scheme=scheme)
    held, mode = hold_me(page)
    page.goto(URL)
    assert wait_held(page, held), "the read of who is in is held"
    assert_only_the_mark(page, scheme, "loading")
    released(page, held.pop(0))
    assert wait_until(page, "!document.body.classList.contains('loading')", 5), "the state ended"
    assert page.locator("#boot").is_hidden(), "the mark is gone"
    assert page.locator(".top").is_visible(), "the bar shows"
    assert page.locator(".top .brand-name").is_visible(), "with its logo"
    assert page.evaluate("document.getElementById('login-dialog').open") is False, "no card"
    let_go_beside(mode)


def test_an_error_with_retry_where_the_server_does_not_answer(new_context, case, watch, guard):
    """A read of who is in that is not answered shows the error and Retry
    in the mark's place, in the page's language (boot.js shows it after 15 s;
    bootError(true) is its timer's call); Retry shows the mark alone while it
    reads again, and an answer ends in the page."""
    page = own_page(new_context, guard, watch, token=True)
    held, mode = hold_me(page)
    page.goto(URL)
    assert wait_held(page, held), "the read of who is in is held"
    page.evaluate("bootError(true)")
    page.locator("#boot-error").wait_for(state="visible")
    for key in ("boot.error", "boot.hint", "boot.retry"):
        assert page.locator(f"#boot [data-i18n='{key}']").inner_text() == page.evaluate("(k) => t(k)", key), f"{key} in the page's language"
    assert page.locator("#boot-retry").is_visible(), "Retry"
    assert page.locator(BOOT_MARK).is_visible(), "the mark stays"
    assert not page.locator(".top").is_visible(), "no bar"
    page.locator("#boot-retry").click()
    assert wait_held(page, held, n=2), "Retry reads again"
    assert page.locator("#boot-error").is_hidden(), "under the mark alone while it reads"
    released(page, held.pop(1))
    assert wait_until(page, "!document.body.classList.contains('loading')", 5), "the state ended"
    assert page.locator(".top").is_visible(), "signed in: the bar"
    assert page.locator("#boot").is_hidden(), "no mark"
    released(page, held.pop(0))  # the first read's late answer changes nothing
    let_go_beside(mode)


def test_a_failed_read_ends_the_loading_state_as_before(new_context, case, watch, guard):
    """A read of who is in that fails shows no error: the state ends and the
    page goes on with nobody known, as it always did."""
    page = own_page(new_context, guard, watch, token=True)
    held, mode = hold_me(page)
    mode["abort"] = True
    page.goto(URL)
    assert wait_until(page, "!document.body.classList.contains('loading')", 10), "the state ended"
    assert page.locator("#boot").is_hidden(), "no mark, no error"
    mode["pass"], mode["abort"] = True, False
    let_go_beside(mode)


def test_a_late_answer_takes_the_error_away(new_context, case, watch, guard):
    """The error shown while the read is still on its way (boot.js, as
    its timer does) goes with the late answer, which ends in the card."""
    page = own_page(new_context, guard, watch)
    held, mode = hold_me(page)
    page.goto(URL)
    assert wait_held(page, held), "the read of who is in is held"
    page.evaluate("bootError(true)")
    assert page.locator("#boot-error").is_visible(), "the error shows"
    assert page.locator("#boot-retry").is_visible(), "with Retry"
    released(page, held.pop(0))
    assert wait_until(page, "document.getElementById('login-dialog').open", 5), "the card opens"
    assert page.locator("#boot").is_hidden(), "the error and the mark are gone"
    let_go_beside(mode)


def test_a_stored_dark_choice_is_on_the_page_before_its_scripts(new_context, case, watch, guard):
    """The stored Dark choice, on a light system, is on <html> and in the
    mark's background while the page's scripts, held, have not run yet
    (boot.js in <head>), so that the loading state does not flash light."""
    page = own_page(new_context, guard, watch, color_scheme="light", init="localStorage.setItem('massimo.theme', 'dark')")
    held = []
    safe_route(page, "**/ui/i18n.js", lambda route: held.append(route))
    page.goto(URL, wait_until="commit")
    try:
        assert wait_held(page, held), "the first script of the body is held"
        # the browser asks for the body's scripts ahead of the head's running:
        # the body there says the head's scripts have run
        assert wait_until(page, f"!!{BOARD}", 5), "the head has run"
        assert page.evaluate("typeof t") == "undefined", "the page's scripts have not run"
        assert page.evaluate("document.documentElement.dataset.theme") == "dark", "the choice is on the page"
        assert page.evaluate(f"getComputedStyle({BOARD}).backgroundColor") == BACKGROUND["dark"], "the mark stands on the dark background"
    finally:
        for route in held:
            route.continue_()
