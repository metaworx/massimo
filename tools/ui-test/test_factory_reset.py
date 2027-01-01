# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A Cube's factory reset (AP ProxyLimits, Block 3): on Cube settings, in
expert mode, the window in which a client of the LAN proxy may send it
(ui/src/cubes/ResetWindow.tsx), and on Maintenance the reset itself
(ui/src/maintenance/FactoryReset.tsx). The window is the server's own,
and the reset's request is stubbed: nothing is sent to the fake Cube."""
import json

from conftest import api_call
from helpers import boxes, expert, hold, pick_page_cube, safe_route, show_view, stub_me, unhold, wait_held, wait_until

SERIAL = "KEQ0000100"
SECOND = "KEQ0000200"
WINDOW = f"api/v1/cubes/{SERIAL}/proxy/reset-window"
PANEL = "#cube-page .cube-panel"
RESET = PANEL + " .cube-reset"
ROW = "#sys-maint .factory-reset"
SEND = f"**/api/v1/cubes/{SERIAL}/factory-reset"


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
        pick_page_cube(page, SECOND)
        second = f"#cube-page .cube-panel[data-serial='{SECOND}'] .cube-reset"
        page.locator(second).wait_for(state="visible")
        wait_held(page, held)
        assert page.locator(second + " .cube-reset-countdown").count() == 0, "no countdown of the first Cube"
    finally:
        unhold(page, pattern, held)
        api_call("DELETE", WINDOW)
        page.evaluate("seeCube('KEQ0000100')")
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


def test_maintenance_resets_a_cube_after_its_serial_is_typed(page, case, watch):
    """Maintenance's row asks first: the Cube named, what is lost and that a
    backup comes first; the button is off until the Cube's serial is typed,
    Cancel sends nothing; what the server refuses is said as a failure, and
    only its accepted answer as the Cube's acceptance."""
    sent = []
    answer = {"status": 502, "body": {"error": "the cube did not confirm", "code": "cube_reset_not_confirmed", "params": {"reason": "no A:"}}}

    def reset(route):
        sent.append(route.request.method)
        route.fulfill(status=answer["status"], content_type="application/json", body=json.dumps(answer["body"]))

    watch.expected.append((SEND.lstrip("*"), 502))  # the browser writes a refused request to the console
    safe_route(page, SEND, reset)
    try:
        show_view(page, "maint")
        row = page.locator(ROW)
        row.wait_for(state="visible")
        name = next(c for c in api_call("GET", "api/v1/cubes") if c["serial"] == SERIAL).get("name")
        named = f"{name} ({SERIAL})" if name else SERIAL
        row.locator("#factory-reset-cube").select_option(SERIAL)
        start = row.locator("#factory-reset-btn")
        start.click()
        form = row.locator("form.factory-reset-confirm")
        form.wait_for(state="visible")
        assert form.locator(".factory-reset-warning").inner_text() == page.evaluate("(c) => t('maint.factoryReset.warning', {cube: c})", named)
        assert page.evaluate("t('maint.factoryReset.backup')") in form.inner_text(), "a backup first"
        confirm = form.locator("button[type=submit]")
        field = form.locator(".factory-reset-input")
        assert confirm.is_disabled(), "off before the serial is typed"
        field.fill(SERIAL[:-1])
        field.press("Enter")
        assert confirm.is_disabled(), "off with another text"
        box = form.bounding_box()
        assert box["x"] >= 0 and box["x"] + box["width"] <= page.viewport_size["width"] + 1, "within the window's width"
        form.locator(".factory-reset-cancel").click()
        assert form.count() == 0 and not sent, "Cancel sends nothing"
        said = row.locator("#factory-reset-msg")
        for status, body, key in ((502, answer["body"], "failed"), (200, {"accepted": True}, "accepted")):
            answer.update(status=status, body=body)
            start.click()
            assert field.input_value() == "", "typed anew each time"
            field.fill(SERIAL)
            confirm.click()
            form.wait_for(state="detached")
            said.wait_for(state="visible")
            if key == "accepted":
                want = page.evaluate("(c) => t('maint.factoryReset.accepted', {cube: c})", named)
                assert wait_until(page, "document.getElementById('factory-reset-msg').textContent.includes(%s)" % json.dumps(want), 5), said.inner_text()
            else:
                error = page.evaluate("t('err.cube_reset_not_confirmed', {reason: 'no A:'})")
                want = page.evaluate("([c, e]) => t('maint.factoryReset.failed', {cube: c, error: e})", [named, error])
                assert wait_until(page, "document.getElementById('factory-reset-msg').textContent.includes(%s)" % json.dumps(want), 5), said.inner_text()
        assert sent == ["POST", "POST"], sent
    finally:
        page.unroute(SEND)


def test_maintenance_offers_the_reset_with_factory_reset_alone(page):
    """A role with factory.reset has Maintenance in ☰ with the row; one
    without it sees Maintenance without the row."""
    try:
        stub_me(page, ["read", "factory.reset"])
        show_view(page, "maint")
        page.locator(ROW).wait_for(state="visible")
        page.unroute("**/api/v1/me")
        stub_me(page, ["read", "restart"])
        assert wait_until(page, "!document.querySelector(%r)" % ROW, 5), "no row without factory.reset"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
