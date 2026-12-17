# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The proxy's two switches (AP Apartments v1.4, Block 8, the page): a
Cube's own, proxy_enabled, in its panel in System settings → Cubes for a
holder of cubes, and the server's, proxy.enabled, on the Cubes card for a
holder of settings. Each is saved at once; turning it off asks first, that
clients such as Home Assistant's maxcube and the original software are cut
off and that it can be turned on again, and Cancel sends nothing; turning
it on asks nothing. Where -proxy fixes the proxy (fixed_by,
proxy_fixed_by) the switch is disabled and says the flag; the Cube's panel
says which switch keeps its listener stopped. The suite's server runs
-proxy off, so every proxy there is fixed: the Cube, the settings and
their writes are stubbed (the real stop is the Go tests' and
make lan-test's), as test_cubes.py stubs proxy_failing."""
import json

import pytest

from helpers import (CUBES, answered, fixed_read, open_cube_panel, page_text, safe_route, scroll_width, show_view, stub_me, switch_off_asks, wait_until)

SERIAL = "KEQ0000100"
CUBE_SWITCH = f"#cube-{SERIAL}-proxy-enabled"
SERVER_SWITCH = "#proxy-enabled"
SETTINGS = "**/api/v1/settings"
CUBE_URL = f"**/api/v1/cubes/{SERIAL}"
JSON = {"content_type": "application/json"}


def stub_cube(page, reads, refuse=None, **fields):
    """The Cube as the page reads it with fields (proxy_enabled, proxy_fixed_by, proxy_stopped) and its PUT answered as the
    server would: the switch stored, a Cube whose switch is off stopped by it; the bodies the PUTs sent are the list returned."""
    puts = []
    reads.cube(SERIAL, **{"proxy_enabled": True, "proxy_fixed_by": None, "proxy_stopped": None, **fields})

    def put(route):
        if route.request.method != "PUT":
            route.fallback()
            return
        body = route.request.post_data_json
        puts.append(body)
        if refuse:
            route.fulfill(status=refuse, body=json.dumps({"error": "nope"}), **JSON)
            return
        on = body["proxy_enabled"]
        reads.cube(SERIAL, proxy_enabled=on, proxy_fixed_by=None, proxy_stopped=None if on else "cube")
        route.fulfill(status=200, body="{}", **JSON)

    safe_route(page, CUBE_URL, put)
    page.evaluate("loadCubes()")  # the page reads the Cube as told
    return puts


def stub_setting(page, reads, on=True, fixed_by=None, follow_cube=False, held=None, in_effect=None, refuse=None):
    """The setting proxy.enabled as the page reads it, and its PUT answered as the server would; the bodies sent are the list returned.
    With follow_cube the Cube (stub_cube's) is read as stopped by the server's switch while the setting is off; held, a dict
    {"on": ...}, is the setting's value the test may change meanwhile; in_effect is what runs where -proxy fixes it; with refuse,
    a status, the PUT is refused with it."""
    puts = []
    held = held if held is not None else {}
    held["on"] = on

    def entry():
        v = "true" if held["on"] else "false"
        return {"value": v, "default": "true", "set": True, "in_effect": in_effect or v, "applies": "now", **({"fixed_by": fixed_by} if fixed_by else {})}

    def change(body):
        body["proxy.enabled"] = entry()
        return body

    def put(route):
        if route.request.method != "PUT":
            route.fallback()
            return
        body = route.request.post_data_json
        puts.append(body)
        if refuse:
            route.fulfill(status=refuse, body=json.dumps({"error": "nope"}), **JSON)
            return
        held["on"] = body["proxy.enabled"]
        if follow_cube:
            reads.cube(SERIAL, proxy_enabled=True, proxy_fixed_by=None, proxy_stopped=None if held["on"] else "server")
        route.fulfill(status=200, body=json.dumps({"proxy.enabled": entry()}), **JSON)

    reads.change(SETTINGS, change)
    safe_route(page, SETTINGS, put)
    return puts


def stubs_away(page, reads):
    """The routes of the stubs taken away and the Cubes read as the server gives them."""
    page.unroute(CUBE_URL)
    page.unroute(SETTINGS)
    reads.clear(CUBES)
    reads.clear(SETTINGS)
    page.evaluate("loadCubes()")


def test_cube_switch_asks_before_it_turns_off(page, case, reads):
    """The Cube's switch, on, in the panel's form, before the proxy address: turning it off
    asks (the Cube named, the clients cut off, turning it on again), and
    Cancel, the keyboard and Yes behave as a saved-at-once switch does;
    the body is proxy_enabled alone; the panel says the listener is
    stopped, in the page's language, and the notice goes with turning
    it on."""
    puts = stub_cube(page, reads)
    try:
        panel, _ = open_cube_panel(page)
        assert page.locator(CUBE_SWITCH).count() == 1, "the Cube's proxy switch"
        name = page.evaluate("(s) => state.cubes.find((c) => c.serial === s).name || s", SERIAL)
        asked = page_text(page, "proxySwitch.askCube", name=name)
        assert "maxcube" in asked, "the question names Home Assistant's maxcube"
        assert wait_until(page, "document.querySelector(%s).checked" % json.dumps(CUBE_SWITCH), 5), "on as the Cube says"
        notice = page.locator(f"#cube-{SERIAL}-proxy-enabled-row .notice")
        assert notice.count() == 0, "no notice while the listener runs"
        switch_off_asks(page, CUBE_SWITCH, puts, asked, {"proxy_enabled": False}, {"proxy_enabled": True},
                        page_text(page, "proxySwitch.off"), page_text(page, "proxySwitch.on"))
        assert notice.count() == 0, "and none once it is on again"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        assert panel.locator("form.cube-form").is_visible(), "the form stays"
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_cube_switch_off_says_it_is_stopped(page, case, reads):
    """A Cube whose switch is off, or whose listener the server's switch
    stopped, says which stopped it, in the page's language; a running one
    says nothing."""
    stub_cube(page, reads, proxy_enabled=False, proxy_stopped="cube")
    row = f"#cube-{SERIAL}-proxy-enabled-row"
    try:
        open_cube_panel(page)
        want = page_text(page, "proxySwitch.stoppedCube")
        assert wait_until(page, "document.querySelector(%s + ' .notice')?.textContent.includes(%s)" % (json.dumps(row), json.dumps(want)), 5), \
            "stopped by the Cube's own switch"
        assert not page.locator(CUBE_SWITCH).is_checked() and page.locator(CUBE_SWITCH).is_enabled(), "off, and open"
        reads.cube(SERIAL, proxy_enabled=True, proxy_fixed_by=None, proxy_stopped="server")
        page.evaluate("loadCubes()")
        want = page_text(page, "proxySwitch.stoppedServer")
        assert wait_until(page, "document.querySelector(%s + ' .notice')?.textContent.includes(%s)" % (json.dumps(row), json.dumps(want)), 5), \
            "stopped by the server's switch, the Cube's own on"
        assert page.locator(CUBE_SWITCH).is_checked(), "its own switch on"
        reads.cube(SERIAL, proxy_enabled=True, proxy_fixed_by=None, proxy_stopped=None)
        page.evaluate("loadCubes()")
        assert wait_until(page, "!document.querySelector(%s + ' .notice')" % json.dumps(row), 5), "running: nothing said"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_cube_switch_fixed_by_the_flag(page, case, reads):
    """Under -proxy (proxy_fixed_by) the Cube's switch is disabled, as
    stored, and its line names the flag; a click sends nothing and asks
    nothing."""
    puts = stub_cube(page, reads, proxy_fixed_by="-proxy")
    try:
        open_cube_panel(page)
        text = fixed_read(page, CUBE_SWITCH, "-proxy")
        assert text, "disabled, its line naming -proxy"
        assert page.locator(CUBE_SWITCH).is_checked(), "the stored value shown"
        page.locator(f"label.switch:has(> {CUBE_SWITCH})").click(force=True)
        answered(page)
        assert page.locator(".confirm-box").count() == 0 and not puts, "nothing asked, nothing sent"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_cube_switch_needs_cubes(page, case, reads):
    """The Cube's switch is the holder of cubes': a role with pair alone
    sees the panel without it."""
    stub_cube(page, reads)
    routed = None
    try:
        routed = stub_me(page, ["read", "cubes", "pair"])
        open_cube_panel(page)
        assert page.locator(CUBE_SWITCH).is_visible(), "shown with cubes"
        page.unroute("**/api/v1/me", routed)
        routed = stub_me(page, ["read", "pair"])
        assert wait_until(page, "document.body.classList.contains('no-cubes')", 5), "the page took the capabilities"
        assert not page.locator(CUBE_SWITCH).is_visible(), "hidden without cubes"
    finally:
        if routed is not None:
            page.unroute("**/api/v1/me", routed)
            page.evaluate("loadMe()")
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_server_switch_asks_before_it_turns_off(page, case, reads):
    """The server's switch on the Cubes card, above the Cubes, with its
    one-line note: turning it off asks (every Cube's proxy, the clients cut
    off, turning it on again), Cancel sends nothing, the keyboard works,
    the body is proxy.enabled alone, turning it on asks nothing."""
    puts = stub_setting(page, reads)
    try:
        show_view(page, "system")
        assert wait_until(page, "!document.querySelector(%s)?.disabled && document.querySelector(%s)?.checked" % (json.dumps(SERVER_SWITCH), json.dumps(SERVER_SWITCH)), 5), \
            "read, on and open"
        assert page.locator("#sys-cubes " + SERVER_SWITCH).count() == 1, "on the Cubes card"
        hint = page_text(page, "proxySwitch.serverHint")
        assert page.locator(SERVER_SWITCH + "-text").inner_text() == hint, "its note"
        asked = page_text(page, "proxySwitch.askServer")
        assert "maxcube" in asked, "the question names Home Assistant's maxcube"
        switch_off_asks(page, SERVER_SWITCH, puts, asked, {"proxy.enabled": False}, {"proxy.enabled": True},
                        page_text(page, "proxySwitch.off"), page_text(page, "proxySwitch.on"))
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_server_switch_fixed_by_the_flag(page, case, reads):
    """Under -proxy (fixed_by) the server's switch is disabled, as stored,
    and its line names the flag and what runs for this run (in_effect)."""
    puts = stub_setting(page, reads, on=False, fixed_by="-proxy", in_effect="true")
    try:
        show_view(page, "system")
        text = fixed_read(page, SERVER_SWITCH, "-proxy")
        assert text, "disabled, its line naming -proxy"
        assert text.endswith(page_text(page, "proxySwitch.on") + "."), f"the line says the proxy runs: {text!r}"
        assert not page.locator(SERVER_SWITCH).is_checked(), "the stored value shown"
        page.locator(f"label.switch:has(> {SERVER_SWITCH})").click(force=True)
        answered(page)
        assert page.locator(".confirm-box").count() == 0 and not puts, "nothing asked, nothing sent"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_server_switch_needs_settings(page, case, reads):
    """The server's switch is the holder of settings': a role with cubes
    alone sees the Cubes card without it."""
    stub_setting(page, reads)
    routed = None
    try:
        routed = stub_me(page, ["read", "cubes", "settings"])
        show_view(page, "system")
        assert wait_until(page, "document.querySelector(%s)?.checked === true" % json.dumps(SERVER_SWITCH), 5), "shown with settings"
        page.unroute("**/api/v1/me", routed)
        routed = stub_me(page, ["read", "cubes"])
        assert wait_until(page, "document.body.classList.contains('no-settings')", 5), "the page took the capabilities"
        assert not page.locator(SERVER_SWITCH).is_visible(), "hidden without settings"
        assert page.locator("#sys-cubes").is_visible(), "the Cubes card stays"
    finally:
        if routed is not None:
            page.unroute("**/api/v1/me", routed)
            page.evaluate("loadMe()")
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_server_switch_stops_the_cubes_it_says(page, case, reads):
    """The server's switch off, the Cube's panel then reads the Cube as
    stopped by it (proxy_stopped server, the Cubes read again after the
    save) and says so; on again, the notice goes."""
    stub_cube(page, reads)
    stub_setting(page, reads, follow_cube=True)
    row = f"#cube-{SERIAL}-proxy-enabled-row"
    try:
        open_cube_panel(page)
        assert wait_until(page, "!document.querySelector(%s)?.disabled && document.querySelector(%s)?.checked" % (json.dumps(SERVER_SWITCH), json.dumps(SERVER_SWITCH)), 5), \
            "read"
        page.locator(f"label.switch:has(> {SERVER_SWITCH})").click()
        page.locator(".confirm-box .confirm-yes").click()
        want = page_text(page, "proxySwitch.stoppedServer")
        assert wait_until(page, "document.querySelector(%s + ' .notice')?.textContent.includes(%s)" % (json.dumps(row), json.dumps(want)), 5), \
            "the Cube's panel says the server's switch stopped it"
        page.locator(f"label.switch:has(> {SERVER_SWITCH})").click()
        assert wait_until(page, "!document.querySelector(%s + ' .notice')" % json.dumps(row), 5), "on again: the notice goes"
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_server_switch_follows_the_event(page, case, reads):
    """A change event that sets proxy.enabled, from another client, reads
    the setting again while System settings is shown, and the switch
    follows."""
    held = {}
    stub_setting(page, reads, held=held)
    try:
        show_view(page, "system")
        assert wait_until(page, "document.querySelector(%s)?.checked === true" % json.dumps(SERVER_SWITCH), 5), "on"
        held["on"] = False
        page.evaluate("""() => state.events.dispatchEvent(new MessageEvent("change", { data: JSON.stringify({ kind: "change", time: new Date().toISOString(),
          source: "system", summary: { action: "settings.update", set: { "proxy.enabled": false } } }) }))""")
        assert wait_until(page, "document.querySelector(%s)?.checked === false" % json.dumps(SERVER_SWITCH), 5), "the switch follows the setting"
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")


@pytest.mark.parametrize("status", [403, 500])
def test_a_refused_save_says_so_and_the_switch_goes_back(page, case, reads, watch, status):
    """A refused change (403, 500), either switch: its line says it was not
    saved, with the server's reason, and the switch is back on."""
    watch.expected.extend([("/api/v1/settings", status), (f"/api/v1/cubes/{SERIAL}", status)])
    stub_cube(page, reads, refuse=status)
    stub_setting(page, reads, refuse=status)
    try:
        open_cube_panel(page)
        for switch in (CUBE_SWITCH, SERVER_SWITCH):
            assert wait_until(page, "!document.querySelector(%s)?.disabled && document.querySelector(%s)?.checked" % (json.dumps(switch), json.dumps(switch)), 5), "read"
            page.locator(f"label.switch:has(> {switch})").click()
            page.locator(".confirm-box .confirm-yes").click()
            line = page.locator(switch + "-msg")
            assert wait_until(page, "document.querySelector(%s).textContent.includes('nope')" % json.dumps(switch + "-msg"), 5), f"{switch}: the line says why"
            assert wait_until(page, "document.querySelector(%s).checked" % json.dumps(switch), 5), f"{switch}: back on"
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_enter_on_the_cube_switch_does_not_save_the_form(page, case, reads):
    """The Cube's switch stands outside the form with Save: with a changed
    name, Enter on the switch sends no PUT, the name stays typed, and the
    question the switch asks is answered by its own buttons."""
    puts = stub_cube(page, reads)
    try:
        panel, form = open_cube_panel(page)
        form.locator("input[name=name]").fill("Typing")
        assert form.locator("button[type=submit]").is_enabled(), "Save is on with the name changed"
        assert page.locator(CUBE_SWITCH).evaluate("(e) => !e.closest('form')"), "the switch is outside the form"
        page.focus(CUBE_SWITCH)
        page.keyboard.press("Enter")
        answered(page)
        assert not puts, f"Enter sent {puts!r}"
        assert form.locator("input[name=name]").input_value() == "Typing", "the name stays typed"
        page.keyboard.press("Space")
        assert wait_until(page, "!!document.querySelector('.confirm-box')", 5), "Space asks"
        page.keyboard.press("Enter")
        answered(page)
        assert not puts, f"Enter on the switch while it asks sent {puts!r}"
        page.locator(".confirm-box .confirm-no").click()
        form.locator(".form-reset").click()
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")


def test_turning_back_on_while_it_asks_sends_nothing(page, case, reads):
    """Chosen back to on with the keyboard while the question is open (the
    focus stays on the switch), the switch takes the question back and
    sends nothing, and says nothing was saved."""
    puts = stub_cube(page, reads)
    try:
        open_cube_panel(page)
        page.focus(CUBE_SWITCH)
        page.keyboard.press("Space")
        assert wait_until(page, "!!document.querySelector('.confirm-box')", 5), "turning it off asks"
        page.keyboard.press("Space")
        assert wait_until(page, "!document.querySelector('.confirm-box')", 5), "on again: the question is taken back"
        answered(page)
        assert not puts, f"sent {puts!r}"
        assert page.locator(CUBE_SWITCH).is_checked(), "on"
        assert page.locator(CUBE_SWITCH + "-msg").inner_text() == "", "no line: nothing was saved"
    finally:
        stubs_away(page, reads)
        show_view(page, "tiles")
