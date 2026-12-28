# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The maintenance mode on the page (AP IncidentTools v1.0, Block 3): one
card in the sign-in's place while massimo maintenance on holds, the
session kept meanwhile, a wrong key refused, the key's session with its
banner and switch, and the connect page's "in maintenance". The kept
session is the operator's: the suite's token is the settings file's key,
which the mode lets in from the box."""
import contextlib

from conftest import URL
from helpers import (OPERATOR_PASSWORD, assert_login_card_centred, axe_results, maintenance, own_page, scaled_ms, sign_in,
                     wait_rooms, wait_until)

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


def test_the_sign_in_card_comes_back(new_context, case, watch, guard):
    """A page loaded signed out while the mode is on shows the card, and
    the sign-in card by itself once the mode has ended on the server."""
    page = signed_out(new_context, guard, watch)
    with mode_on():
        page.reload()
        card_shown(page)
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
