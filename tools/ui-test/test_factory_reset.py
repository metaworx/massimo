# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A Cube's factory reset (AP ProxyLimits, Block 3): on Cube settings, in
expert mode, the window in which a client of the LAN proxy may send it
(ui/src/cubes/ResetWindow.tsx). The window is the server's own; nothing
is sent to the fake Cube."""
from conftest import api_call
from helpers import boxes, choose_cube, expert, hold, safe_route, show_view, stub_me, unhold, wait_held, wait_until

SERIAL = "KEQ0000100"
SECOND = "KEQ0000200"
WINDOW = f"api/v1/cubes/{SERIAL}/proxy/reset-window"
PANEL = "#cube-page .cube-panel"
RESET = PANEL + " .cube-reset"


def test_the_reset_window_is_opened_and_closed(page, case):
    """In expert mode the Cube's panel offers the time, 60 s to begin
    with, and Allow; a time the server would refuse is refused in the
    page; while the window is open its countdown and Stop allowing stand
    there; a window closed elsewhere goes from the panel by itself."""
    try:
        show_view(page, "cube")
        page.locator(PANEL).wait_for(state="visible")
        assert page.locator(RESET).is_hidden(), "not outside expert mode"
        expert(page)
        row = page.locator(RESET)
        row.wait_for(state="visible")
        seconds = row.locator("input[name=seconds]")
        assert seconds.input_value() == "60", "60 s to begin with"
        allow = row.locator("button[type=submit]")
        assert allow.inner_text() == page.evaluate("t('cubes.resetWindow.allow')")
        for bad in ("0", "301"):
            seconds.fill(bad)
            allow.click()
        assert api_call("GET", WINDOW) == {"open": False}, "a bad time opens nothing"
        field, button = boxes(page, seconds, allow)
        if page.viewport_size["width"] > 600:
            assert abs(field["y"] + field["height"] / 2 - button["y"] - button["height"] / 2) <= 1.5, "the button in line with its field"
        seconds.fill("240")
        allow.click()
        countdown = row.locator(".cube-reset-countdown")
        countdown.wait_for(state="visible")
        got = api_call("GET", WINDOW)
        assert got["open"] and 200 < got["seconds"] <= 240, got
        assert wait_until(page, "/\\b2[0-3]\\d\\b/.test(document.querySelector(%r).textContent)" % (RESET + " .cube-reset-countdown"), 5), \
            "the countdown counts down"
        box = row.bounding_box()
        assert box["x"] >= 0 and box["x"] + box["width"] <= page.viewport_size["width"] + 1, "within the window's width"
        row.get_by_role("button", name=page.evaluate("t('cubes.resetWindow.close')")).click()
        allow.wait_for(state="visible")
        assert api_call("GET", WINDOW) == {"open": False}, "closed"
        row.locator("input[name=seconds]").fill("300")
        allow.click()
        countdown.wait_for(state="visible")
        api_call("DELETE", WINDOW)
        allow.wait_for(state="visible")
    finally:
        api_call("DELETE", WINDOW)


def test_another_cubes_panel_has_no_countdown_of_the_first(page, after_pages):
    """With the first Cube's window open, another Cube chosen shows no
    countdown, its own window not read yet."""
    pattern = f"**/api/v1/cubes/{SECOND}/proxy/reset-window"
    held, sent = [], []
    api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
    try:
        hold(page, pattern, "GET", held, sent)
        api_call("POST", WINDOW, {"seconds": 300})
        page.evaluate("loadCubes()")
        show_view(page, "cube")
        expert(page)
        page.locator(RESET + " .cube-reset-countdown").wait_for(state="visible")
        choose_cube(page, SECOND)
        second = f"#cube-page .cube-panel[data-serial='{SECOND}'] .cube-reset"
        page.locator(second).wait_for(state="visible")
        wait_held(page, held)
        assert page.locator(second + " .cube-reset-countdown").count() == 0, "no countdown of the first Cube"
    finally:
        unhold(page, pattern, held)
        api_call("DELETE", WINDOW)
        page.evaluate("selectCube('KEQ0000100')")
        after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + SECOND))


def test_the_window_says_that_a_reset_is_on_its_way(page, case):
    """Where the server says that a factory reset is on its way to the
    Cube, the panel says so."""
    pattern = f"**/{WINDOW}"
    safe_route(page, pattern, lambda route: route.fulfill(status=200, content_type="application/json", body='{"open": false, "sending": true}'))
    try:
        show_view(page, "cube")
        expert(page)
        line = page.locator(RESET + " .cube-reset-sending")
        line.wait_for(state="visible")
        assert line.inner_text() == page.evaluate("t('cubes.resetWindow.sending')")
    finally:
        page.unroute(pattern)


def test_the_reset_window_needs_factory_reset(page):
    """A role without factory.reset sees no row, in expert mode too."""
    stub_me(page, ["read", "preferences", "cubes", "restart"])
    try:
        show_view(page, "cube")
        page.locator(PANEL).wait_for(state="visible")
        expert(page)
        assert page.locator(RESET).count() == 0
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
