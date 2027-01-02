# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The maintenance mode on the page (AP IncidentTools v1.0, Block 3; the
owner's switch, v1.1, Block 10): one
card in the sign-in's place while massimo maintenance on holds, the
session kept meanwhile, a wrong key refused, the key's session with its
banner and switch, and the connect page's "in maintenance"; and the owner's
"For all users" (v1.3, Block 7), whose two steps are answered here, never by
the server: they would end the suite's sessions and passwords. The kept
session is the operator's: the suite's token is the settings file's key,
which the mode lets in from the box."""
import contextlib

import pytest

from conftest import (URL, api_call, clear_preferences, server_holds_settings)
from helpers import (show_cubes, OPERATOR_PASSWORD, answer_ask, apartment_with_rooms, assert_login_card_centred, axe_results, choose_apartment, hold, key_of,
                     maintenance, own_page, remove_role, remove_user, safe_route, scaled_ms, sent_requests, settled, show_view, sign_in, unhold, wait_held,
                     wait_rooms, wait_until, Refusal, start_pushed)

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


def stub_step(page, path, password_of, answer, sent):
    """path's POSTs answered here: the first of each without a proof with the
    server's ask for password_of's password, the one with it with answer; sent
    gets each body with whether it came with a proof. None reaches the server."""
    def handle(route):
        request = route.request
        proof = "x-massimo-password-proof" in request.headers
        sent.append((proof, request.post_data_json))
        if proof:
            route.fulfill(status=200, json=answer)
        else:
            route.fulfill(status=403, json={"error": "asked", "code": "password_needed", "params": {"user": password_of, "way": "password"}})
    safe_route(page, "**/api/v1/auth/" + path, handle)


def test_the_owners_steps_for_all_users(new_context, case, watch, guard, after_pages):
    """For all users on Maintenance: nothing read until a button is pressed;
    each row asks with the server's counts, then for the password; the
    passwords' row takes the owner's new password first, registered and not
    sent, and shows the other owners' codes once, with a copy each, until they
    are kept. The addresses' row asks with the count and says how many are to
    be confirmed again."""
    name, password = f"ui-test-forall-{case.width}-{case.lang}", "copper-lane-orchard-7"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "owner", "password": password})
    after_pages(lambda: remove_user(name))
    page = signed_out(new_context, guard, watch)
    sign_in(page, name, password)
    reads, sessions, passwords, addresses = [], [], [], []
    page.on("request", lambda r: reads.append(r.url) if "/api/v1/auth/invalidation" in r.url else None)
    stub_step(page, "end-sessions", name, {"sessions": 3, "passwords": 0, "codes": 0, "owners": []}, sessions)
    stub_step(page, "remove-passwords", name, {"sessions": 0, "passwords": 4, "codes": 0, "owners": [
        {"name": "other-owner", "code": "abcde-fghjk", "expires_at": "2030-01-02T12:00:00Z"}]}, passwords)
    stub_step(page, "confirm-addresses", name, {"sessions": 0, "passwords": 0, "codes": 0, "addresses": 2, "owners": []}, addresses)
    watch.expected += [("/api/v1/auth/end-sessions", 403), ("/api/v1/auth/remove-passwords", 403),  # the asks
                       ("/api/v1/auth/confirm-addresses", 403)]
    show_view(page, "maint")
    button = page.locator("#end-sessions")
    button.wait_for()
    assert not reads, f"nothing read until asked: {reads}"

    button.click()
    box = page.locator(".confirm-box")
    box.wait_for()
    plan = api_call("GET", "api/v1/auth/invalidation?step=sessions")
    assert plan["sessions"] > 0, plan
    assert page.locator(".confirm-yes").is_visible() and not sessions, "it asks before it sends"
    results = axe_results(page, ".for-all")
    assert results.violations_count == 0, results.generate_report()
    page.locator(".confirm-yes").click()
    answer_ask(page, name, password)
    said = page.evaluate("t('forAll.sessionsDone', { sessions: 3 })")
    assert wait_until(page, f"document.getElementById('end-sessions-msg').textContent.includes({said!r})", 10), "the row says what ended"
    assert [proof for proof, _ in sessions] == [False, True], sessions

    page.locator("#remove-passwords").click()
    page.locator("#for-all-new").fill("short")
    page.locator("#for-all-again").fill("short")
    page.locator("#remove-passwords-go").click()
    assert page.locator(".confirm-box").count() == 0 and not passwords, "a password the rule refuses asks nothing"
    new = "walnut-ferry-meadow-9"
    page.locator("#for-all-new").fill(new)
    page.locator("#for-all-again").fill(new)
    page.locator("#remove-passwords-go").click()
    page.locator(".confirm-box").wait_for()
    assert not passwords, "it asks before it sends"
    page.locator(".confirm-yes").click()
    answer_ask(page, name, password)
    code = page.locator(".owners-code")
    code.wait_for()
    assert code.inner_text() == "abcde-fghjk", "the other owner's code"
    assert page.locator(".owners-codes .copy-icon").count() == 1, "with its copy"
    assert page.locator("#remove-passwords-form").count() == 0, "the fields gone"
    assert [proof for proof, _ in passwords] == [False, True], passwords
    body = passwords[-1][1]
    assert set(body) == {"record", "ksf"} and new not in str(passwords), "the new password registered, not sent"
    assert "abcde-fghjk" not in page.evaluate("JSON.stringify([localStorage, sessionStorage])"), "the code is kept in no storage"
    page.locator(".owners-codes-kept").click()
    assert page.locator(".owners-codes").count() == 0, "gone once kept"

    page.locator("#confirm-addresses").click()
    box.wait_for()
    plan = api_call("GET", "api/v1/auth/invalidation?step=addresses")
    ask = page.evaluate("([a, w]) => t('forAll.addressesAsk', { addresses: a, waiting: w })", [plan["addresses"], plan["waiting"]])
    assert ask in box.inner_text() and not addresses, "it asks with the counts before it sends"
    page.locator(".confirm-yes").click()
    answer_ask(page, name, password)
    said = page.evaluate("t('forAll.addressesDone', { addresses: 2 })")
    assert wait_until(page, f"document.getElementById('confirm-addresses-msg').textContent.includes({said!r})", 10), "the row says how many"
    assert [proof for proof, _ in addresses] == [False, True], addresses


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
        tickets = sent_requests(page, "POST", "**/api/v1/events/ticket")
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
    assert page.evaluate("location.hash") == "", "the address holds no fragment"
    assert wait_until(page, "document.getElementById('login-version').textContent.trim() !== ''", 10), "the version at the card's foot"


@contextlib.contextmanager
def who_is_in_held(page, meanwhile=lambda: None):
    """Holds GET /api/v1/me from here; at the block's end, the mode off by
    then, the page has loaded anew and asks, and draws nothing of its frame
    before the answer; meanwhile is called while it waits."""
    held, sent = [], []
    hold(page, "**/api/v1/me", "GET", held, sent)
    try:
        yield
        assert wait_held(page, held, CARD_SECONDS), "the new load asks who is in"
        assert page.evaluate("document.body.classList.contains('loading')"), "still loading"
        assert page.locator("header").first.is_hidden() and page.locator("main").is_hidden(), "nothing of the page's frame"
        meanwhile()
        held.pop(0).continue_()
    finally:
        unhold(page, "**/api/v1/me", held)


def test_an_invitations_link_is_as_opened_after_the_mode(new_context, case, watch, guard):
    """A link opened while the mode is on: once it has ended, the card is as
    the link opened it, without the link again."""
    page = own_page(new_context, guard, watch, token=False)
    seen = sent_requests(page, "POST", "**/api/v1/login/code")
    with mode_on():
        page.goto(URL + INVITE)
        card_shown(page)
        held = who_is_in_held(page)
        held.__enter__()
    held.__exit__(None, None, None)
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
        held = who_is_in_held(page)
        held.__enter__()
    held.__exit__(None, None, None)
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
        held = who_is_in_held(page)
        held.__enter__()
    held.__exit__(None, None, None)
    resumed = lambda: [r for r in seen if '"resume":true' in (r.post_data or "")]
    assert wait_until(page, "!!document.getElementById('login-code-form')", CARD_SECONDS), "the sign-in card"
    again, n = settled(page, lambda: len(resumed()), lambda n: n > 0, 10)
    assert again, "the step is read again"
    assert page.evaluate("location.hash") == "", "the address holds no fragment"
    assert wait_until(page, "document.getElementById('login-version').textContent.trim() !== ''", 10), "the version at the card's foot"


def test_a_signed_in_pages_question_is_asked_again_on_a_fresh_page(new_context, case, watch, guard, after_pages):
    """A page signed in, asking whether to sign out for a link, is loaded
    anew at the mode's end: the question stands again, and a role changed
    meanwhile shows."""
    name, key = "mq" + key_of(case), "mq-" + key_of(case)
    remove = lambda: (remove_user(name), remove_role(key))
    remove()
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read"]})
    api_call("POST", "api/v1/users", {"name": name, "role": key, "password": "lamp-by-the-gate"})
    after_pages(remove)
    page = signed_out(new_context, guard, watch)
    sign_in(page, name, "lamp-by-the-gate")
    wait_rooms(page)
    page.evaluate("(h) => { location.hash = h; }", INVITE)
    question = page.locator("#invitation-ask .confirm-box")
    question.wait_for()
    # the API is shut while the mode is on: the role changes before the new load is answered who is in
    widen = lambda: api_call("PUT", "api/v1/roles/" + key, {"capabilities": ["read", "setpoint"]})
    with mode_on():
        page.evaluate("() => { loadRooms().catch(() => {}); }")
        card_shown(page)
        held = who_is_in_held(page, widen)
        held.__enter__()
    held.__exit__(None, None, None)
    assert wait_until(page, "typeof state !== 'undefined' && !!state.me && (state.me.capabilities || []).includes('setpoint')", CARD_SECONDS), "who is in, read anew"
    question.wait_for()
    assert page.evaluate("location.hash") == "", "the address holds no fragment"


def test_a_confirm_code_not_sent_yet_goes_with_the_new_load(new_context, case, watch, guard):
    """A way back from a provider with an account to confirm, met by the
    mode before its code went out: the new load sends it with the step."""
    page = own_page(new_context, guard, watch, token=False)
    page.goto(URL)
    page.locator("#login-form").wait_for(timeout=scaled_ms(CARD_SECONDS))
    page.evaluate("sessionStorage.setItem('massimo-invite-step', 'a-step-of-the-test')")
    seen = sent_requests(page, "POST", "**/api/v1/**")
    sent = lambda: [r for r in seen if '"confirm":"a-code-of-the-test"' in (r.post_data or "")]
    with mode_on():
        page.goto("about:blank")
        page.goto(URL + "#invite-back=a-code-of-the-test")
        card_shown(page)
        assert not sent(), "not sent behind the card"
    again, n = settled(page, lambda: len(sent()), lambda n: n > 0, CARD_SECONDS)
    assert again, "the confirm code is sent by the new load"
    assert page.evaluate("location.hash") == "", "the address holds no fragment"


def test_a_reload_refused_leaves_no_code_in_the_address(new_context, case, watch, guard):
    """Where the person refuses the reload at the mode's end, the browser
    asking about unsaved changes, the invitation goes out of the address
    again and stays held in memory."""
    page = own_page(new_context, guard, watch, token=False)
    page.goto(URL + INVITE)
    filled(page)
    asked = []
    page.on("dialog", lambda d: (asked.append(d.type), d.dismiss()))
    with mode_on():
        page.locator("#login-code-form [type=submit]").click()
        card_shown(page)
        page.locator("#maintenance-key").click()  # a person's act: the browser asks then
        page.evaluate("() => { window.addEventListener('beforeunload', (e) => e.preventDefault()); }")
    ok, seen = settled(page, lambda: (list(asked), page.evaluate("location.hash")), lambda got: got == (["beforeunload"], ""), CARD_SECONDS)
    assert ok, f"asked, and the address stripped again: {seen}"
    assert page.evaluate("!!(invited || carried.invited)"), "held in memory"
    assert "ABCD" not in page.evaluate("JSON.stringify([location.href, localStorage, sessionStorage, history.state])")


def test_a_reload_answered_late_still_has_the_invitation(new_context, case, watch, guard):
    """A new document that comes later than the address is stripped again
    still opens with the link's invitation."""
    page = own_page(new_context, guard, watch, token=False)
    page.goto(URL + INVITE)
    filled(page)
    held, sent = [], []
    # the address is watched by its events: a page whose next document is on
    # its way answers no look into it
    try:
        with page.expect_event("framenavigated", lambda f: "#" not in f.url, timeout=scaled_ms(CARD_SECONDS)):
            with mode_on():
                page.locator("#login-code-form [type=submit]").click()
                card_shown(page)
                hold(page, URL, "GET", held, sent)
        assert len(held) == 1, "stripped while the reload's document is on its way"
        held.pop(0).continue_()
    finally:
        unhold(page, URL, held)
    filled(page)


@pytest.mark.parametrize("reload", ["late", "refused"])
def test_a_step_at_a_reload_that_is_late_or_refused(new_context, case, watch, guard, reload):
    """A way back with an account to confirm, met by the mode: a new document
    that comes late still finds the step's id, and a page whose reload is
    refused leaves none in the tab's storage."""
    page = own_page(new_context, guard, watch, token=False)
    page.goto(URL)
    page.locator("#login-form").wait_for(timeout=scaled_ms(CARD_SECONDS))
    page.evaluate("sessionStorage.setItem('massimo-invite-step', 'a-step-of-the-test')")
    seen = sent_requests(page, "POST", "**/api/v1/**")
    sent = lambda: [r for r in seen if '"confirm":"a-code-of-the-test"' in (r.post_data or "")]
    kept = "sessionStorage.getItem('massimo-invite-step')"
    held, asked = [], []
    try:
        with mode_on():
            page.goto("about:blank")
            page.goto(URL + "#invite-back=a-code-of-the-test")
            card_shown(page)
            if reload == "late":
                hold(page, URL, "GET", held, [])
                # listens from here (the page loaded already strips no more); left once the mode is off, the new document held
                stripped = page.expect_event("framenavigated", lambda f: "#" not in f.url, timeout=scaled_ms(CARD_SECONDS))
                stripped.__enter__()
            else:
                page.on("dialog", lambda d: (asked.append(d.type), d.dismiss()))
                page.locator("#maintenance-key").click()  # a person's act: the browser asks then
                page.evaluate("() => { window.addEventListener('beforeunload', (e) => e.preventDefault()); }")
        if reload == "late":
            stripped.__exit__(None, None, None)
            assert len(held) == 1 and not sent(), "the new document is on its way"
            held.pop(0).continue_()
            ok, n = settled(page, lambda: len(sent()), lambda n: n > 0, CARD_SECONDS)
            assert ok, "the confirm code is sent with the step"
        else:
            ok, got = settled(page, lambda: (list(asked), page.evaluate("location.hash"), page.evaluate(kept)), lambda got: got == (["beforeunload"], "", None), CARD_SECONDS)
            assert ok, f"asked, and nothing left: {got}"
    finally:
        unhold(page, URL, held)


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


def test_the_factory_reset_stays_with_an_apartment_chosen(page, case, after_pages):
    """Maintenance's factory reset names its Cube by a choice of its own: it
    is offered while Home shows an apartment too."""
    _, uid, _ = apartment_with_rooms(case, after_pages)
    choose_apartment(page, uid)
    show_view(page, "maint")
    page.locator("#sys-maint .factory-reset").wait_for(state="attached")
    show_view(page, "tiles")
    show_cubes(page)
