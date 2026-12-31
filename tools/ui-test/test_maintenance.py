# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The maintenance mode on the page (AP IncidentTools v1.0, Block 3; the
owner's switch, v1.1, Block 10): one
card in the sign-in's place while massimo maintenance on holds, the
session kept meanwhile, a wrong key refused, the key's session with its
banner and switch, and the connect page's "in maintenance". The kept
session is the operator's: the suite's token is the settings file's key,
which the mode lets in from the box."""
import contextlib

import pytest

from conftest import URL, api_call, clear_preferences, server_holds_settings
from helpers import (OPERATOR_PASSWORD, answer_ask, assert_login_card_centred, axe_results, maintenance, own_page, remove_user,
                     Refusal, safe_route, scaled_ms, sent_requests, settled, show_view, sign_in,
                     start_pushed, wait_rooms, wait_until)

KEPT = "localStorage.getItem('massimo.token')"
MAINT = "sessionStorage.getItem('massimo.maintenance')"
# The card comes at the stream's end, at the latest at the poll, 10 s.
CARD_SECONDS = 25


@contextlib.contextmanager
def mode_on():
    """The mode on for the block, the key massimo maintenance on printed
    given to it; off at its end, whatever the test did."""
    key = maintenance("on", "-user", "owner").split()[-1]
    try:
        yield key
    finally:
        maintenance("off")


def signed_out(new_context, guard, watch):
    return own_page(new_context, guard, watch, token=False, ready="card")


def card_shown(page):
    page.locator("#maintenance-form").wait_for(timeout=scaled_ms(CARD_SECONDS))


def test_the_card_the_key_and_the_switch(new_context, case, watch, guard):
    """A signed-in page gets the card when the mode goes on, keeps its
    token, has a wrong key refused in the server's words, enters with the
    key into the page with its banner, and switches the mode off, which
    brings the kept session's page back."""
    page = signed_out(new_context, guard, watch)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    kept = page.evaluate(KEPT)
    assert kept, "a session kept"
    with mode_on() as key:
        card_shown(page)
        assert page.locator("main").is_hidden(), "the page behind hidden"
        assert page.locator("#login-form").count() == 0, "the card stands in the sign-in card's place"
        assert page.evaluate(KEPT) == kept, "the token is kept"
        assert_login_card_centred(page, "the maintenance card")
        results = axe_results(page)
        assert results.violations_count == 0, results.generate_report()

        page.locator("#maintenance-key").fill("not-the-key")
        page.locator("#maintenance-form [type=submit]").click()
        refusal = page.locator("#maintenance-error")
        assert wait_until(page, "document.getElementById('maintenance-error').textContent === t('err.token_wrong')", 10), refusal.inner_text()
        assert page.locator("#maintenance-key").input_value() == "", "a refused key goes from its field"

        page.locator("#maintenance-key").fill(key)
        page.locator("#maintenance-form [type=submit]").click()
        page.locator("#maintenance-banner").wait_for(timeout=scaled_ms(CARD_SECONDS))
        wait_rooms(page)
        assert page.evaluate(MAINT), "the key's session in the tab"
        assert page.evaluate(KEPT) == kept, "the kept token untouched"
        assert page.evaluate("state.me.user.name") == "owner", "in as the key's user"

        page.locator("#maintenance-off").click()
        page.locator(".confirm-yes").click()
        assert wait_until(page, f"!{MAINT} && !!state.me && state.me.user.name === 'operator'", CARD_SECONDS), "back as the kept user"
        wait_rooms(page)
        assert page.locator("#maintenance-banner").is_hidden(), "no banner after"
        assert page.evaluate(KEPT) == kept, "the kept session's page again"


def test_a_key_of_a_mode_ended_on_the_box_goes(new_context, case, watch, guard, after_pages):
    """Where massimo maintenance off ends the mode while the switch's key is
    on the screen, the page loads itself anew, without the dead key."""
    name, password = f"ui-test-ended-{case.width}-{case.lang}", "copper-lane-orchard-7"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "owner", "password": password})
    after_pages(lambda: remove_user(name))
    page = signed_out(new_context, guard, watch)
    sign_in(page, name, password)
    show_view(page, "maint")
    try:
        page.locator("#maint-switch-on").click()
        page.locator(".confirm-yes").click()
        page.locator(".maint-key").wait_for()
        maintenance("off")
        assert wait_until(page, "!document.querySelector('.maint-key') && !!state.me && !!document.getElementById('maint-switch-on')",
                          CARD_SECONDS), "the ordinary page again, the key gone"
        assert page.locator("#maintenance-form").count() == 0, "no card"
    finally:
        maintenance("off")


def test_the_owner_switches_the_mode_on(new_context, case, watch, guard, after_pages):
    """The owner's switch on Maintenance: it asks, then for the password, and
    shows the maintenance key once, the maintenance card held back while the
    key is on the screen; the button beside it enters with it into the page
    with its banner, which switches the mode off. The tick box for the Cube
    proxies goes with the request."""
    # an owner of the test's own: a page's sign-in upgrades a password's record, which the suite's owner must keep
    name, password = f"ui-test-switch-{case.width}-{case.lang}", "copper-lane-orchard-7"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "owner", "password": password})
    after_pages(lambda: remove_user(name))
    page = signed_out(new_context, guard, watch)
    sign_in(page, name, password)
    # a session whose password is not fresh is asked
    page.evaluate("api('DELETE', 'api/v1/me/password-mark')")
    watch.expected += [("/api/v1/maintenance/on", 403)]  # the ask
    sent = []
    page.on("request", lambda r: sent.append(r.post_data_json) if r.url.endswith("/api/v1/maintenance/on") else None)
    show_view(page, "maint")
    switch = page.locator("#maint-switch-on")
    switch.wait_for()
    assert not page.locator("#maint-keep-proxies").is_checked(), "unticked by default"
    try:
        page.locator("#maint-keep-proxies").check()
        switch.click()
        assert page.locator(".confirm-box, .confirm-yes").first.is_visible(), "it asks first"
        page.locator(".confirm-yes").click()
        answer_ask(page, name, password)
        shown = page.locator(".maint-key")
        shown.wait_for()
        key = shown.inner_text()
        assert len(key) >= 32 and sent[-1] == {"keep_proxies": True}, f"the key shown, and what was asked: {sent}"
        assert key not in (shown.get_attribute("aria-label") or ""), "the copy's name does not tell the key"
        assert page.locator("#maint-switch-on").count() == 0, "no second switch beside the key"
        # the mode refuses the page's own reads now: the card waits for the key
        page.evaluate("poll(false).catch(() => {})")
        assert wait_until(page, "state.maintWaiting", CARD_SECONDS), "the page was refused"
        assert shown.is_visible() and page.locator("#maintenance-form").count() == 0, "no card over the key"
        assert key not in page.evaluate("JSON.stringify([localStorage, sessionStorage])"), "the key is kept in no storage"

        page.locator("#maint-enter").click()
        page.locator("#maintenance-banner").wait_for(timeout=scaled_ms(CARD_SECONDS))
        # loaded anew where it was, on Maintenance
        assert wait_until(page, "!!state.me && !!document.getElementById('sys-maint-body').firstElementChild", CARD_SECONDS), "the card drawn"
        assert page.evaluate("state.me.user.name") == name, "in as the owner who switched"
        assert page.locator("#maint-switch-on, .maint-key").count() == 0, "no switch in the mode"
        show_view(page, "tiles")
        wait_rooms(page)
        page.locator("#maintenance-off").click()
        page.locator(".confirm-yes").click()
        assert wait_until(page, f"!{MAINT} && !!state.me", CARD_SECONDS), "off"
        wait_rooms(page)
        assert page.locator("#maintenance-banner").is_hidden(), "no banner after"
    finally:
        maintenance("off")


def test_the_sign_in_card_comes_back(new_context, case, watch, guard):
    """A page loaded signed out while the mode is on shows the card, and
    the sign-in card by itself once the mode has ended on the server."""
    page = signed_out(new_context, guard, watch)
    with mode_on():
        page.reload()
        card_shown(page)
    page.locator("#login-form").wait_for(timeout=scaled_ms(CARD_SECONDS))


def test_the_card_of_a_mode_without_a_key(new_context, case, watch, guard):
    """Where /healthz says that the mode has no key, as a phone's server
    does (the set's server is a box's, so its answer is given that here),
    the card leaves the key's field and its button out and says that the
    mode ends in the app's App settings (AP IncidentTools v1.2, Block 12)."""
    def keyless(route):
        answer = route.fetch()
        body = answer.json()
        if body.get("maintenance"):
            body["maintenance_key"] = False
        route.fulfill(response=answer, json=body)

    page = signed_out(new_context, guard, watch)
    safe_route(page, "**/healthz", keyless)
    with mode_on():
        page.reload()
        card_shown(page)
        assert wait_until(page, "document.querySelector('#maintenance-form p').textContent === t('maintMode.textApp')", 10)
        assert page.locator("#maintenance-key").is_hidden(), "no field for a key that is none"
        assert page.locator("#maintenance-form [type=submit]").is_hidden(), "nor its button"
        results = axe_results(page)
        assert results.violations_count == 0, results.generate_report()
    page.locator("#login-form").wait_for(timeout=scaled_ms(CARD_SECONDS))


def test_the_connect_page_says_in_maintenance(new_context, case, watch, guard):
    """A server whose /healthz says maintenance is listed as in
    maintenance, its ⋯ offering no sign-in."""
    lan = "http://192.168.1.10:8099/"
    node = "11111111-1111-4111-8111-111111111111"
    saved = {"id": "s1", "name": "Home", "node": node, "lan": lan, "remote": "", "fp": "", "login": "", "login_key": 0, "ask": "start",
             "push": False, "start": False, "session": None, "trusted_at": "", "unrevoked": [], "unended": []}
    config = {"servers": [saved], "answers": {lan: {"node": node, "maintenance": True}}}
    page = own_page(new_context, guard, watch, bridge=config)
    page.goto(URL + "ui/connect.html")
    badge = page.locator(".server-row .server-open .flag").first
    badge.wait_for()
    assert wait_until(page, "document.querySelector('.server-row .server-open .flag').textContent.includes(t('connect.state.maintenance'))", 10), badge.inner_text()
    page.locator(".server-menu-btn").click()
    page.locator(".server-menu-info").wait_for()
    assert page.locator(".server-menu-signin, .server-menu-open").count() == 0, "no sign-in offered"


# What the browser keeps of its guest's or user's settings.
BROWSERS = """Object.fromEntries(['poll', 'theme', 'order', 'schemes', 'settings.owner', 'held', 'device']
  .map((k) => [k, localStorage.getItem('massimo.' + k)]))"""


@pytest.mark.parametrize("holds", ["a-guests", "a-users"])
def test_the_keys_session_leaves_the_browsers_settings(new_context, case, watch, guard, holds):
    """A browser holds settings, a colour scheme and an order of the cards,
    a guest's or a signed-out user's with a change still held. Entered with
    the maintenance key, a user's session, nothing of them changes, goes or
    is sent, and a setting changed there is neither kept nor sent; all is
    there once the mode has ended."""
    clear_preferences()
    if holds == "a-users":
        server_holds_settings(True, theme="light", poll=20)
    had = api_call("GET", "api/v1/me/preferences")
    page = signed_out(new_context, guard, watch)
    try:
        page.evaluate("""() => { setSetting('theme', 'dark'); setSetting('poll', 41); setSetting('order', ['KEQ0000100']);
          const d = schemeById('massimo'); putCustomScheme('Mine', d.light, d.dark); setDeviceOnly('clock', true); }""")
        if holds == "a-users":
            page.evaluate("""() => { localStorage.setItem('massimo.settings.owner', 'user:operator');
              localStorage.setItem('massimo.held', JSON.stringify({ who: 'user:operator', ui: { poll: { from: 10, to: 41, at: Date.now() } } })); }""")
        mine = page.evaluate(BROWSERS)
        assert mine["theme"] == "dark" and mine["schemes"] and mine["order"] and mine["device"], f"held: {mine}"
        saves = [sent_requests(page, method, "**/api/v1/me/preferences**") for method in ("PATCH", "PUT")]
        watch.expected += [("/api/v1/me", 503)]  # the page loaded in the mode
        with mode_on() as key:
            page.reload()
            card_shown(page)
            page.locator("#maintenance-key").fill(key)
            page.locator("#maintenance-form [type=submit]").click()
            page.locator("#maintenance-banner").wait_for(timeout=scaled_ms(CARD_SECONDS))
            wait_rooms(page)
            assert page.evaluate("state.me.user.name") == "owner", "in as the key's user"
            assert page.evaluate(BROWSERS) == mine, "as entered"
            page.evaluate("() => { setSetting('theme', 'light'); setSetting('clock', 'cube'); applySettings(); }")
            assert page.evaluate("[state.settings.theme, state.device.clock]") == ["light", "cube"], "the tab shows its changes"
            assert page.evaluate(BROWSERS) == mine, "which the browser does not keep"
            page.locator("#maintenance-off").click()
            page.locator(".confirm-yes").click()
            assert wait_until(page, f"!{MAINT} && !!document.getElementById('login-form')", CARD_SECONDS), "back at the sign-in"
        assert page.evaluate(BROWSERS) == mine, "all is there"
        assert not any(saves), "nothing sent"
        assert api_call("GET", "api/v1/me/preferences") == had, "the key's user's own stay"
    finally:
        page.context.close()
        clear_preferences()


# What a tab shows of the settings, and what it holds with the browser beside it.
SHOWN = "[state.settings.poll, themeState.custom.map((c) => c.name)]"
HELD = f"""() => [{SHOWN}, [...prefsSync.changed.ui.keys()], [...prefsSync.changed.schemes.keys()],
  localStorage.getItem('massimo.poll'), JSON.parse(localStorage.getItem('massimo.schemes') || '[]').map((s) => s.name)]"""
CHANGE = """([poll, name]) => { const s = schemeById('massimo'); setSetting('poll', poll); putCustomScheme(name, s.light, s.dark); }"""
QUIET = "new Promise((done) => setTimeout(done, 500))"


def test_a_maintenance_tab_and_a_users_tab_keep_to_their_own(new_context, case, watch, guard):
    """A tab the maintenance key opened beside the owner's: it takes nothing
    of what the owner's stores, and what is chosen in it neither reaches the
    browser nor ends a change of the owner's that waits to be saved."""
    clear_preferences()
    page = signed_out(new_context, guard, watch)
    sign_in(page, key=True)
    assert start_pushed(page)
    try:
        Refusal(page, "**/api/v1/me/preferences/*", "PATCH", armed=2, status=500, error="internal", watch=watch)
        page.evaluate(CHANGE, [41, "Owners"])
        owners = [[41, ["Owners"]], ["poll"], ["Owners"], "41", ["Owners"]]
        ok, got = settled(page, lambda: page.evaluate(HELD), owners.__eq__)
        assert ok, f"both saves failed: {got}"
        with mode_on() as key:
            card_shown(page)
            tab = page.context.new_page()
            tab.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
            tab.goto(URL)
            card_shown(tab)
            tab.locator("#maintenance-key").fill(key)
            tab.locator("#maintenance-form [type=submit]").click()
            tab.locator("#maintenance-banner").wait_for(timeout=scaled_ms(CARD_SECONDS))
            tab.evaluate(CHANGE, [50, "Keyed"])
            page.evaluate(QUIET)
            assert page.evaluate(HELD) == owners, "the owner's tab and the browser are as they were"
            shown = tab.evaluate(SHOWN)
            page.evaluate(CHANGE, [42, "Later"])
            tab.evaluate(QUIET)
            assert tab.evaluate(SHOWN) == shown, "the maintenance tab takes nothing"
            # The stored token alone keeps it out as things are; the tab says so by itself as well.
            assert not tab.evaluate("""() => { const kept = localStorage.getItem('massimo.token');
              localStorage.setItem('massimo.token', state.token);
              const takes = ownStorage(); localStorage.setItem('massimo.token', kept); return takes; }"""), "whatever token is stored"
    finally:
        clear_preferences()
