# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The maintenance mode on the page (AP IncidentTools v1.0, Block 3): one
card in the sign-in's place while massimo maintenance on holds, the
session kept meanwhile, a wrong key refused, the key's session with its
banner and switch, and the connect page's "in maintenance". The kept
session is the operator's: the suite's token is the settings file's key,
which the mode lets in from the box."""
import contextlib

from conftest import URL, api_call
from helpers import (OPERATOR_PASSWORD, apartment_with_rooms, assert_login_card_centred, axe_results, choose_apartment, key_of, maintenance,
                     own_page, remove_role, remove_user, scaled_ms, sent_requests, settled, sign_in, wait_rooms, wait_until)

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


def test_an_apartment_gets_the_card_and_asks_for_no_stream_again(new_context, case, watch, guard, after_pages):
    """A page showing an apartment gets the card when the mode goes on, and
    its apartment's stream is not asked for again behind the card."""
    _, uid, _ = apartment_with_rooms(case, after_pages, "mm")
    # a user of the test's own: the run's owner is left as it is
    name, key = "mm" + key_of(case), "mm-" + key_of(case)
    remove = lambda: (remove_user(name), remove_role(key))
    remove()
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read", "apartments"]})
    api_call("POST", "api/v1/users", {"name": name, "role": key, "password": "lamp-by-the-gate"})
    after_pages(remove)
    page = signed_out(new_context, guard, watch)
    sign_in(page, name, "lamp-by-the-gate")
    choose_apartment(page, uid)
    assert wait_until(page, "state.aptEventsOpen", 10), "the apartment's stream is open"
    tickets = sent_requests(page, "POST", "**/api/v1/apartments/*/events/ticket")
    with mode_on():
        card_shown(page)
        assert wait_until(page, "!state.aptEvents && !state.events", 10), "the streams are closed"
        asked = len(tickets)
        # several retries' time, were there a loop
        again, count = settled(page, lambda: len(tickets), lambda n: n > asked, 5)
        assert not again, f"no ticket asked for behind the card: {count - asked} more"


def test_an_invitations_link_gets_the_card(new_context, case, watch, guard):
    """An invitation's link opened while the mode is on shows the
    maintenance card, and its code is sent nowhere."""
    page = signed_out(new_context, guard, watch)
    seen = sent_requests(page, "POST", "**/api/v1/login/code")
    with mode_on():
        page.goto(URL + "#invite=ABCD-EFGH-JKLM&user=anna")
        page.reload()
        card_shown(page)
        assert page.locator("#login-form").count() == 0, "no sign-in card beside it"
        assert not seen, "the code is not sent"


def test_no_cube_ticket_is_asked_for_behind_the_card(new_context, case, watch, guard):
    """A connect of the Cube's stream that comes while the card stands (a
    read under way that ends then) asks for no ticket."""
    page = signed_out(new_context, guard, watch)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    wait_rooms(page)
    with mode_on():
        card_shown(page)
        tickets = sent_requests(page, "POST", "**/api/v1/cubes/*/events/ticket")
        page.evaluate("async () => { await connectCubeEvents(); }")
        assert not tickets, "no ticket asked for behind the card"


INVITE = "#invite=ABCD-EFGH-JKLM&user=anna"


def filled(page):
    """Waits for the invitation's card, name and code filled in, the code
    nowhere but in its field."""
    page.locator("#login-code-user").wait_for(timeout=scaled_ms(CARD_SECONDS))
    assert wait_until(page, "document.getElementById('login-code-user').value === 'anna' && document.getElementById('login-one-time').value === 'ABCD-EFGH-JKLM'", 10), "as the link opened it"
    assert "invite" not in page.url, "the address stays stripped"
    assert "ABCD" not in page.evaluate("JSON.stringify([localStorage, sessionStorage, history.state])"), "the code is kept nowhere"


def test_an_invitations_link_is_as_opened_after_the_mode(new_context, case, watch, guard):
    """A link opened while the mode is on: once it has ended, the card is as
    the link opened it, without the link again."""
    page = own_page(new_context, guard, watch, token=False)
    seen = sent_requests(page, "POST", "**/api/v1/login/code")
    with mode_on():
        page.goto(URL + INVITE)
        card_shown(page)
    filled(page)
    assert not seen, "the code is not sent"


def test_an_invitations_card_comes_back_as_it_was(new_context, case, watch, guard):
    """The mode goes on under the invitation's card, met by its Sign in:
    once it has ended, the card is filled as before."""
    page = own_page(new_context, guard, watch, token=False)
    page.goto(URL + INVITE)
    filled(page)
    with mode_on():
        page.locator("#login-code-form [type=submit]").click()
        card_shown(page)
    filled(page)


def test_a_way_back_from_a_provider_goes_on_after_the_mode(new_context, case, watch, guard):
    """A step kept for a way to a provider, the way back met by the mode:
    once it has ended, the step is read again."""
    page = signed_out(new_context, guard, watch)
    page.evaluate("sessionStorage.setItem('massimo-invite-step', 'a-step-of-the-test')")
    seen = sent_requests(page, "POST", "**/api/v1/**")
    with mode_on():
        page.reload()
        card_shown(page)
    resumed = lambda: [r for r in seen if '"resume":true' in (r.post_data or "")]
    assert wait_until(page, "!!document.getElementById('login-code-form')", CARD_SECONDS), "the sign-in card"
    again, n = settled(page, lambda: len(resumed()), lambda n: n > 0, 10)
    assert again, "the step is read again"
