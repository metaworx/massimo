# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""System settings → Users and Roles as the owner (the test token is the
owner's): the operator run.sh creates is listed with the owner, the
roles with the six default ones."""

import json
import re

import pytest

from conftest import TOKEN, URL, address_failures, api_call, case_ended, keys_only_page, raw_call, status_with
from helpers import (ends_by_menu, TOAST, toast_gone, wait_toast, card_dots, fill_pair, open_add_user, KEY_COPY, NAME_BAD, NAME_TAKEN, OWNER_PASSWORD, answer_ask, assert_busy, choose_dots, close_fold, copies, dots_button,
                     frames, grant_clipboard, has_focus, hold, icon_after_last_line, named_buttons, open_fold, own_id, proofs_of, safe_route, scroll_width,
                     show_view,
                     held_timers, open_system_panel, page_text, sign_out, stub_integration_users, stub_me, Refusal, released, undo, unhold, wait_held, wait_rooms, wait_until, sign_in, remove_user, revoke_keys, INTEGRATION_USERS,
                     INTEGRATION_UUID, ON_BEHALF_HEADER, PHONE_USER, own_page, FACTOR_PASSWORD, factor_user, remove_role,
                     assert_saved_but_not_read, capability_switch, refuse_the_read,
                     drawn_from, new_code_shown)


# New API key's fold in the operator's panel (AP Dropdowns v1.3, Block 9): closed, the fields are not shown.
OPERATOR_KEY_FOLD = ".user-panel[data-name='operator'] .key-new"


def test_users_and_roles(page, case):
    """The operator is listed with its tokens, the roles with the
    operator's ten capabilities on, notifications among them (AP
    IntegrationLeftovers, D11-A), every button has a name, and nothing
    overflows."""
    show_view(page, "system")
    users = page.locator(".users-settings")
    assert users.is_visible(), "System settings → Users shown to the owner"
    assert wait_until(page, "document.querySelectorAll('.user-panel').length >= 2", 5), "the users are listed"
    assert page.locator(".user-panel[data-name='operator']").count() == 1, "the operator is listed"
    page.locator(".user-panel[data-name='operator'] > summary").click()
    assert wait_until(page, "document.querySelectorAll(\".user-panel[data-name='operator'] .user-tokens li\").length >= 1", 5), \
        "the operator's tokens are listed"
    named_buttons(page, "System settings → Users")
    roles = page.locator(".roles-settings")
    assert roles.is_visible() and wait_until(page, "document.querySelectorAll('.role-panel').length >= 6", 5), "the roles are listed"
    page.locator(".role-panel[data-key='operator'] > summary").click()
    open_fold(page, ".role-panel[data-key='operator'] .role-caps-fold")
    assert page.locator(".role-panel[data-key='operator'] .cap-grid input:checked").count() == 10, "the operator's ten capabilities are on"
    told = page.locator(".role-panel[data-key='operator'] .cap-grid").get_by_role("checkbox", name=page.evaluate("t('cap.notifications')"), exact=True)
    assert told.is_checked(), "notifications among them, a switch of its own"
    named_buttons(page, "System settings → Roles")
    assert scroll_width(page) <= case.width, "no horizontal scroll in System settings → Users and Roles"
    show_view(page, "tiles")


PANEL_HEAD = """(sel) => {
    const s = document.querySelector(sel + ' > summary');
    const box = (q) => s.querySelector(q).getBoundingClientRect();
    const name = box('.panel-name'), key = box('.mono'), badges = box('.panel-badges');
    const head = s.querySelector(':scope > .panel-head');
    return {
        gap: key.left - name.right,
        sameLine: Math.abs(key.top - name.top) < 4,
        // without a ⋯ the badges end at the right edge of the head; with one, null: ends_by_menu looks at them
        right: s.querySelector(':scope > details.dots') ? null : (head || s).getBoundingClientRect().right - badges.right,
    };
}"""


def test_panel_heads(page, case):
    """A user's and a role's head (FoldHead of shared/fold.tsx): the name
    and the login or key apart, the badges at the right edge (beside a ⋯
    left of it, or under it and ending where it does), and on the
    signed-in owner's own panel the you badge first."""
    show_view(page, "system")
    assert wait_until(page, "document.querySelectorAll('.user-panel').length >= 2 && "
                            "document.querySelectorAll('.role-panel').length >= 6", 5), "the users and roles are listed"
    for sel in (".user-panel[data-name='operator']", ".role-panel[data-key='operator']", ".user-panel[data-name='owner']"):
        geo = page.evaluate(PANEL_HEAD, sel)
        assert geo["gap"] >= 6 or not geo["sameLine"], f"{sel}: the name and the key apart ({geo})"
        if geo["right"] is None:
            ends_by_menu(page, page.locator(f"{sel} > summary > .panel-head"), sel)
        else:
            assert abs(geo["right"]) <= 1, f"{sel}: the badges at the right edge ({geo})"
    first = page.locator(".user-panel[data-name='owner'] .panel-badges > :first-child")
    assert "ok" in (first.get_attribute("class") or ""), "you is the first of the owner's badges"
    show_view(page, "tiles")


def test_integration_users_by_their_chain(page, case, reads):
    """An integration's users (the list stubbed) are shown by their
    chain, "<the integration's name> › <the user's>, as <login name>",
    without their login name, the uuid and the id; the user they act as
    names them so (AP StoreRaise v1.2, Block 4)."""
    def answer(body):
        for u in body:
            if u["name"] == "operator":
                u["links"] = [{"integration": INTEGRATION_UUID, "id": "a" * 32, "name": "Anna's phone", "display": "Home › Anna's phone"}]
        return body + INTEGRATION_USERS

    reads.change("**/api/v1/users", answer)
    try:
        show_view(page, "system")
        phone = f".user-panel[data-name='{PHONE_USER}']"
        assert wait_until(page, f"!!document.querySelector(\"{phone}\")", 5), "the integration's user listed"
        assert page.locator(f"{phone} > summary .panel-name").inner_text() == "Home › Anna's phone, as operator", "by its chain"
        assert page.locator(f"{phone} > summary .mono").count() == 0, "without its login name"
        assert page.evaluate("t('users.integrationUser')") in page.locator(f"{phone} > summary").inner_text(), "marked an integration's user"
        own = f".user-panel[data-name='{INTEGRATION_UUID}:']"
        assert page.locator(f"{own} > summary .panel-name").inner_text() == "Home", "the integration's own by its name"
        links = page.locator(".user-panel[data-name='operator'] .user-integration-links").text_content()
        assert "Home › Anna's phone" in links and INTEGRATION_UUID not in links, f"the operator's panel names it by its chain: {links}"
        named_buttons(page, "System settings → Users, an integration's users")
        assert scroll_width(page) <= case.width, "no horizontal scroll with an integration's users"
    finally:
        reads.clear("**/api/v1/users")
    show_view(page, "tiles")


PROVIDERS = [{"key": "cloud", "name": "Cloud"}]


def test_an_integrations_user_has_no_way_in(page, case, reads):
    """An integration's users (the list stubbed, a provider enabled) are
    offered no new key and no identity to assign, and the line says why; one that holds a password and a key from before is
    offered the password's removal, which sends an empty one, and the
    key's Revoke; a regular user's panel offers the new key and the identity
    as before, and no password in its form, which a session's Reset
    password… takes (AP LooseEnds, D1; AP Dropdowns v1.4, Block 17)."""
    held = [dict(u, has_password=u["name"] == PHONE_USER) for u in INTEGRATION_USERS]
    reads.change("**/api/v1/users", lambda body: body + held)
    reads.change("**/api/v1/login/providers", lambda body: PROVIDERS)
    held_key = {"id": 901, "kind": "api", "label": "from before", "created_at": "2026-11-16T10:00:00Z"}

    def keys_and_identities(route):
        # the stubbed users' identities none, the phone's user one key
        mine = "/tokens" in route.request.url and route.request.url.split("/tokens")[0].endswith("a" * 32)
        route.fulfill(status=200, content_type="application/json", body=json.dumps([held_key] if mine else []))

    sent = []

    def put_phone(route):
        if route.request.method != "PUT":
            route.fallback()
            return
        sent.append(route.request.post_data_json)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(dict(held[1], has_password=False)))

    stub_integration_users(page, keys_and_identities)
    phone_path = re.compile(r"/api/v1/users/" + INTEGRATION_UUID + r"(%3A|:)" + "a" * 32 + r"$")
    put_routed = safe_route(page, phone_path, put_phone)
    try:
        show_view(page, "system")
        line = page.evaluate("t('users.integrationNoSignIn')")
        for name in (INTEGRATION_UUID + ":", PHONE_USER, "operator"):
            panel = page.locator(f".user-panel[data-name='{name}']")
            panel.wait_for()
            panel.locator("> summary").click()
            regular = name == "operator"
            assert panel.locator("input[name='password']").count() == 0, f"{name}: no password in the user's form (Reset password… is a session's, test_reset_password.py)"
            assert panel.locator(".create-key").count() == (1 if regular else 0), f"{name}: a new key offered"
            assert panel.locator(f"[id='user-identity-provider-{name}']").count() == (1 if regular else 0), f"{name}: an identity to assign offered"
            said = panel.locator(".user-no-sign-in")
            assert said.count() == (0 if regular else 1), f"{name}: the line"
            if not regular:
                assert said.inner_text() == line, f"{name}: the line's words"
            assert panel.locator(".remove-password").count() == (1 if name == PHONE_USER else 0), f"{name}: the held password's removal"
            # an integration's key is always held to the idle limit: no Keep while unused; the regular user's,
            # which the owner manages, has it (AP KeyLife, Block 3); its Change… has the end date alone (Block 4)
            assert panel.locator(".key-keep").count() == (1 if regular else 0), f"{name}: Create key's Keep while unused"
            if name == PHONE_USER:
                row = panel.locator(f".user-tokens li[data-id='{held_key['id']}']")
                row.wait_for()
                assert row.locator(".revoke-token").count() == 1, "the held key's Revoke"
                assert row.locator(".new-secret").count() == 0, "no New secret on an integration's key (AP KeyLife, Block 5)"
                choose_dots(row, ".change-key")
                form = row.locator("form.token-change")
                form.wait_for()
                assert form.locator(".token-end-input").count() == 1, "Change… of an integration's key: its end date"
                assert form.locator("input[name=idle_exempt]").count() == 0, "Change… of an integration's key: no Keep while unused"
                form.locator(".form-cancel").click()
                choose_dots(panel, ".remove-password", own=True)
                question = panel.locator(".confirm-box")
                question.wait_for()
                question.locator(".confirm-no").click()
                assert question.count() == 0 and sent == [], f"Remove the password asks, and Cancel sends nothing: {sent}"
                choose_dots(panel, ".remove-password", own=True)
                question.locator(".confirm-yes").click()
                # the route's own list: Playwright's request event of the PUT comes before the route has run
                assert wait_held(page, sent), "the removal is sent"
                assert sent == [{"password": ""}], f"the removal sends an empty password: {sent}"
            assert panel.locator(".remove-user").count() == (0 if name == INTEGRATION_UUID + ":" else 1), f"{name}: Remove offered, but not for the integration's own user"
            panel.locator("> summary").click()
        named_buttons(page, "System settings → Users, an integration's users without a way in")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        page.unroute(phone_path, put_routed)
        reads.clear("**/api/v1/users")
        reads.clear("**/api/v1/login/providers")
    show_view(page, "tiles")


def role_choice(panel):
    """The keys a panel's role choice offers, in its order."""
    return panel.locator("select[name='role'] option").evaluate_all("(os) => os.map((o) => o.value)")


def test_an_integrations_role_choice_stays_within_its_maximum(page, case, reads):
    """An integration's users (the list stubbed, the server's may.roles
    guest and integration) are offered those roles alone; one stored as
    owner, beyond its integration's maximum, is offered owner too,
    chosen, with the line that it acts within the maximum all the same,
    which goes while another role is chosen. The operator's own panel,
    as the server answers it, still offers owner and offers no
    integration, nor does Add a user (AP AccessEnds, D3 to D5). Fails
    on the page before: every role offered."""
    within = ["guest", "integration"]
    stubbed = [dict(INTEGRATION_USERS[0], may=dict(INTEGRATION_USERS[0]["may"], roles=within)),
               dict(INTEGRATION_USERS[1], role="owner", may=dict(INTEGRATION_USERS[1]["may"], roles=within, beyond=True))]
    reads.change("**/api/v1/users", lambda body: body + stubbed)
    stub_integration_users(page)
    try:
        show_view(page, "system")
        line = page.evaluate("t('users.roleAboveMax')")
        own = page.locator(f".user-panel[data-name='{INTEGRATION_UUID}:']")
        own.wait_for()
        own.locator("> summary").click()
        assert role_choice(own) == within, f"the integration's own user: {role_choice(own)}"
        assert own.locator(f"[id='user-{INTEGRATION_UUID}:-role-hint']").count() == 0, "no line under a role within the maximum"
        phone = page.locator(f".user-panel[data-name='{PHONE_USER}']")
        phone.locator("> summary").click()
        select = phone.locator("select[name='role']")
        assert role_choice(phone) == within + ["owner"], f"the stored owner kept: {role_choice(phone)}"
        assert select.input_value() == "owner", "the stored owner chosen"
        hint = phone.locator(f"[id='user-{PHONE_USER}-role-hint']")
        assert hint.is_visible() and hint.inner_text() == line, "the line under it"
        assert select.get_attribute("aria-describedby") == f"user-{PHONE_USER}-role-hint", "the choice described by the line"
        select.select_option("guest")
        hint.wait_for(state="detached")  # no line while a role within the maximum is chosen
        select.select_option("owner")
        hint.wait_for(state="visible")  # the line again with the stored owner chosen back
        operator = page.locator(".user-panel[data-name='operator']")
        operator.locator("> summary").click()
        offered = role_choice(operator)
        assert "owner" in offered and "integration" not in offered, f"the operator's own panel: {offered}"
        open_add_user(page)
        new = page.locator("#user-new-role")
        new.wait_for()
        offered = new.locator("option").evaluate_all("(os) => os.map((o) => o.value)")
        assert "integration" not in offered and "viewer" in offered, f"Add a user: {offered}"
        named_buttons(page, "System settings → Users, an integration's role choice")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        page.locator("#user-new .form-cancel").click()
    finally:
        reads.clear("**/api/v1/users")
    show_view(page, "tiles")


def test_a_chosen_role_stays_when_the_maximum_narrows(page, case, reads):
    """An integration's user offered operator, guest, viewer and
    integration (the list stubbed), operator chosen and not saved; the
    list read again with may.roles narrowed to guest and integration, as
    after a lower maximum: the choice still shows operator, with the line
    that the user acts within its maximum all the same, and Save stays
    on; the stored role chosen back, operator is offered no more (AP
    AccessEnds, D4). Fails where the choice kept the stored role alone:
    it showed nothing, while Save would send operator."""
    roles = {"now": ["operator", "guest", "viewer", "integration"]}
    reads.change("**/api/v1/users", lambda body: body + [dict(INTEGRATION_USERS[1], may=dict(INTEGRATION_USERS[1]["may"], roles=roles["now"]))])
    stub_integration_users(page)
    try:
        show_view(page, "system")
        phone = page.locator(f".user-panel[data-name='{PHONE_USER}']")
        phone.wait_for()
        phone.locator("> summary").click()
        select = phone.locator("select[name='role']")
        hint = phone.locator(f"[id='user-{PHONE_USER}-role-hint']")
        select.select_option("operator")
        assert hint.count() == 0, "no line under a role within the maximum"
        roles["now"] = ["guest", "integration"]
        page.evaluate("() => MassimoParts.users.load()")  # the users read again, as a change in Integrations reads them
        hint.wait_for(state="visible")
        assert select.input_value() == "operator", f"the role chosen still shown: {select.input_value()!r}"
        assert role_choice(phone) == ["guest", "integration", "operator"], f"and offered: {role_choice(phone)}"
        assert hint.inner_text() == page.evaluate("t('users.roleAboveMax')"), "with the line"
        assert phone.locator("form button[type=submit]").is_enabled(), "Save still on"
        select.select_option("integration")
        hint.wait_for(state="detached")
        assert wait_until(page, f"[...document.querySelectorAll(\"[id='user-{PHONE_USER}-role'] option\")].map((o) => o.value).join() === 'guest,integration'", 5), \
            f"the stored role chosen back: operator offered no more ({role_choice(phone)})"
    finally:
        reads.clear("**/api/v1/users")
    show_view(page, "tiles")


def test_a_role_beyond_the_maximum_is_offered_no_more_once_saved(page, case, reads):
    """An integration's user stored as owner, beyond its maximum (the
    list stubbed, may.roles guest and integration, the PUT stubbed), given
    guest by Save: guest is sent, the list read again gives it, and owner
    is offered no more, nor the line (AP AccessEnds, D4). Fails on the
    page before: every role offered, owner among them."""
    stored = {"role": "owner"}
    within = ["guest", "integration"]

    def theirs():
        return dict(INTEGRATION_USERS[1], role=stored["role"], may=dict(INTEGRATION_USERS[1]["may"], roles=within))

    reads.change("**/api/v1/users", lambda body: body + [theirs()])
    sent = []

    def put(route):
        if route.request.method != "PUT":
            route.fallback()
            return
        sent.append(route.request.post_data_json)
        stored["role"] = sent[-1].get("role", stored["role"])
        route.fulfill(status=200, content_type="application/json", body=json.dumps(theirs()))

    phone_path = re.compile(r"/api/v1/users/" + INTEGRATION_UUID + r"(%3A|:)" + "a" * 32 + r"$")
    put_routed = safe_route(page, phone_path, put)
    stub_integration_users(page)
    try:
        show_view(page, "system")
        phone = page.locator(f".user-panel[data-name='{PHONE_USER}']")
        phone.wait_for()
        phone.locator("> summary").click()
        assert role_choice(phone) == within + ["owner"], f"the stored owner kept: {role_choice(phone)}"
        phone.locator("select[name='role']").select_option("guest")
        phone.locator("form button[type=submit]").click()
        assert wait_until(page, "document.getElementById('users-msg').classList.contains('ok')", 5), "saved"
        assert sent == [{"role": "guest"}], f"guest sent: {sent}"
        assert wait_until(page, f"[...document.querySelectorAll(\"[id='user-{PHONE_USER}-role'] option\")].map((o) => o.value).join() === 'guest,integration'", 5), \
            f"owner offered no more: {role_choice(phone)}"
        assert phone.locator("select[name='role']").input_value() == "guest", "guest chosen, as stored"
        assert phone.locator(f"[id='user-{PHONE_USER}-role-hint']").count() == 0, "no line"
    finally:
        page.unroute(phone_path, put_routed)
        reads.clear("**/api/v1/users")
    show_view(page, "tiles")


def test_profile_of_an_integrations_user(page, case, reads):
    """My profile of an integration's user, in with a key it holds from
    before (/me stubbed), says it has no sign-in of its own in place of
    the password, lists its keys with Revoke and without a new one, and
    offers no Link; the regular owner first shows what is looked for
    (AP LooseEnds, D1)."""
    def as_integration(body):
        if body.get("user"):
            body["user"]["integration"] = {"key": INTEGRATION_UUID, "uuid": INTEGRATION_UUID, "id": "b" * 32, "name": "Anna"}
        return body

    reads.change("**/api/v1/login/providers", lambda body: PROVIDERS)
    # a key of the owner's beside the suite's, which is the settings
    # file's and has no Revoke (test_settings_file_key_has_no_revoke)
    other = api_call("POST", "api/v1/users/owner/tokens", {"label": f"ui-test-integration-profile-{case.width}-{case.lang}"})
    try:
        page.evaluate("history.replaceState(null, '', location.pathname)")
        page.reload()
        wait_rooms(page)
        show_view(page, "profile")
        page.locator("#profile-identities .profile-link-buttons button[data-provider]").first.wait_for()
        assert page.locator("#me-password").count() == 1, "the regular owner: the password offered"
        assert page.locator("#profile-tokens .create-key").count() == 1, "the regular owner: a new key offered"
        assert page.locator("#profile-tokens .group-title .help-btn").count() == 1, "the regular owner: the ⓘ of Sessions and keys in its title"
        reads.change("**/api/v1/me", as_integration)
        page.evaluate("history.replaceState(null, '', location.pathname)")
        page.reload()
        wait_rooms(page)
        show_view(page, "profile")
        said = page.locator("#me-no-sign-in")
        said.wait_for()
        assert said.inner_text() == page.evaluate("t('users.integrationNoSignIn')"), "the line"
        assert page.locator("#me-password").count() == 0, "no password offered"
        page.locator(f"#profile-tokens .user-tokens li[data-id='{other['id']}']").wait_for()
        assert page.locator(f"#profile-tokens .user-tokens li[data-id='{other['id']}'] .revoke-token").count() == 1, "its keys with Revoke"
        assert page.locator("#profile-tokens .create-key").count() == 0, "no new key offered"
        assert page.locator("#profile-tokens .group-title").count() == 1 and page.locator("#profile-tokens .help-btn, #profile-tokens .help-text").count() == 0, \
            "no ⓘ of Sessions and keys, which explains what is not offered"
        assert page.locator("#profile-identities .profile-link-buttons button[data-provider]").count() == 0, "no Link offered"
    finally:
        api_call("DELETE", "api/v1/users/owner/tokens/%d" % other["id"])
        reads.clear("**/api/v1/me")
        reads.clear("**/api/v1/login/providers")
        page.evaluate("history.replaceState(null, '', location.pathname)")
        page.reload()
        wait_rooms(page)
    show_view(page, "tiles")


def test_profile_failure_in_the_toast(page, case, watch):
    """A request under My profile that fails, a Revoke the server does not
    take, says so in an error at the page's foot as well as on the card's
    line (AP MobileApp, D104-A, F45): the line is at the card's foot, out
    of view where the card is long. The two close as one, by the card's ×
    or the line's (AP UiCleanup); a later failure is said by the same card,
    and a change taken after it takes the card away with what it said.
    Fails on the page before: the line alone."""
    other = api_call("POST", "api/v1/users/owner/tokens", {"label": f"ui-test-profile-toast-{case.width}-{case.lang}"})
    taken = api_call("POST", "api/v1/users/owner/tokens", {"label": f"ui-test-profile-taken-{case.width}-{case.lang}"})
    path = f"**/api/v1/me/profile/tokens/{other['id']}"
    watch.expected.append((f"/api/v1/me/profile/tokens/{other['id']}", 503))  # the refusal is the test's
    routed = safe_route(page, path, lambda route: route.fulfill(status=503, content_type="application/json", body='{"error": "the store is busy"}')
                        if route.request.method == "DELETE" else route.fallback())
    try:
        show_view(page, "profile")
        row = page.locator(f"#profile-tokens .user-tokens li[data-id='{other['id']}']")
        row.wait_for()
        line = page.locator("#profile-msg")
        closed = "document.getElementById('profile-msg').classList.contains('hidden')"
        for by in ("card", "line"):
            # the second time the revoke fails twice: the same card, which the line's × takes away
            for _ in range(2 if by == "line" else 1):
                choose_dots(row, ".revoke-token")
                row.locator(".confirm-box .confirm-yes").click()
            assert wait_until(page, f"!({closed}) && document.getElementById('profile-msg').classList.contains('bad')", 5), \
                "the card's line says it, in red"
            said = wait_toast(page, "the store is busy", bad=True)
            assert line.locator(".result-text").inner_text() == said.text, f"the same words on the line: {said.text!r}, {line.inner_text()!r}"
            assert page.locator(TOAST).count() == 1, "one card for the line"
            (page.locator(TOAST + " .toast-close") if by == "card" else line.locator(".result-x")).click()
            assert toast_gone(page), f"closed by the {by}'s ×, the card gone"
            assert wait_until(page, closed, 3), f"closed by the {by}'s ×, the line gone"
        assert row.is_visible(), "the key still listed"

        choose_dots(row, ".revoke-token")
        row.locator(".confirm-box .confirm-yes").click()
        wait_toast(page, "the store is busy", bad=True)
        another = page.locator(f"#profile-tokens .user-tokens li[data-id='{taken['id']}']")
        choose_dots(another, ".revoke-token")
        another.locator(".confirm-box .confirm-yes").click()
        another.wait_for(state="detached")
        assert toast_gone(page), "a change taken: the card with the failure goes"
    finally:
        page.unroute(path, routed)
        kept = {tk["id"] for tk in api_call("GET", "api/v1/users/owner/tokens") or []}
        for tk in (other, taken):
            if tk["id"] in kept:
                api_call("DELETE", "api/v1/users/owner/tokens/%d" % tk["id"])
    show_view(page, "tiles")


# The password of the owners the key tests make, who sign in by it.
KEEPER_PASSWORD = "pass-word-kp-83"


def keeper(name):
    """An owner of the test's own, name, made anew with a password, and the
    token of a session it signs in with by that password (POST
    /api/v1/login): made from no key, the bearer that keeps a key from the
    idle limit, which the suite's token, an API key, and a session made
    from a key no longer are (AP KeyLife, D15-A). The test removes it."""
    undo(f"the user {name}", lambda: api_call("DELETE", "api/v1/users/" + name))
    api_call("POST", "api/v1/users", {"name": name, "role": "owner", "password": KEEPER_PASSWORD})
    return api_call("POST", "api/v1/login", {"user": name, "password": KEEPER_PASSWORD, "label": "ui-test"})["token"]


def test_new_key_shown_once(page, case):
    """In an open user panel, Create key shows the new key, which the
    server shows only once, lists every token once, and sends one POST
    per click: the panel loads its tokens through one path, not through
    the toggle of a panel built open and a direct call both. The key
    shown copies as the page's other texts do (AP KeyLife, D1-A): a
    button to the keyboard named Copy the key, not by the key, with its
    copy icon right after the key's last line; a click, Enter, Space and
    the icon each copy it. Fails on the page before: the key a paragraph
    alone."""
    prefix = f"ui-test-key-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    grant_clipboard(page)
    posts, loads = [], []
    page.on("request", lambda r: posts.append(r.url) if r.method == "POST" and r.url.endswith("/users/operator/tokens") else None)
    page.on("request", lambda r: loads.append(r.url) if r.method == "GET" and r.url.endswith("/users/operator/tokens") else None)
    show_view(page, "system")
    panel = page.locator(".user-panel[data-name='operator']")
    panel.wait_for()
    panel.locator("> summary").click()
    tokens = ".user-panel[data-name='operator'] .user-tokens li"
    assert wait_until(page, "document.querySelectorAll(%r).length >= 1" % tokens, 5), "the operator's tokens are listed"
    try:
        for n in (1, 2):
            before = len(loads)
            open_fold(page, OPERATOR_KEY_FOLD)
            panel.locator("input[name=label]").fill(prefix + str(n))
            panel.locator(".create-key").click()
            assert wait_until(page, "document.querySelectorAll('.user-panel[data-name=\"operator\"] li[data-id]').length > 0 && "
                                    "[...document.querySelectorAll(%r)].some((li) => li.textContent.includes(%r))" % (tokens, prefix + str(n)), 5), \
                f"key {n} is listed"
            # listed, the panel built open has drawn its load's answer; a second
            # load, the toggle's of the panel built open, would have been asked
            # for before it: counted, not waited for
            assert len(loads) - before == 1, f"one load of the tokens for key {n}, not {len(loads) - before}"
            key = panel.locator(".user-key-box")
            shown = panel.locator(".user-key").inner_text().strip()
            assert key.is_visible() and shown, f"key {n} is shown, once"
            sel = ".user-panel[data-name='operator'] .user-key"
            placed, m = icon_after_last_line(page, sel)
            assert placed, f"key {n}: its copy icon right after its last line: {m}"
            copies(page, sel, shown, KEY_COPY[case.lang])
            ids = page.evaluate("[...document.querySelectorAll(%r)].map((li) => li.dataset.id).filter((id) => id)" % tokens)
            assert len(ids) == len(set(ids)), f"every token once after key {n}: {ids}"
            assert len(posts) == n, f"one POST per click, {len(posts)} after {n}"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_a_key_session_names_its_key(page, case):
    """A session made from a key (POST /api/v1/login/key, the apps' login
    by fingerprint) says in the user's token list which key made it, by
    the key's label; revoking the key ends the session with it."""
    prefix = f"ui-test-keysession-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "phone"})
    session = api_call("POST", "api/v1/login/key", {"label": prefix + "session"}, token=key["token"])
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = panel.locator(".user-tokens li", has_text=prefix + "session")
        row.wait_for()
        named = row.locator(".token-key")
        assert named.is_visible() and prefix + "phone" in named.inner_text(), "the session names the key that made it"
        assert panel.locator(".user-tokens li[data-id='%d'] .token-key" % key["id"]).is_hidden(), "the key itself names none"
    finally:
        # the key alone: its session goes with it
        api_call("DELETE", "api/v1/users/operator/tokens/%d" % key["id"])
        left = [tk for tk in api_call("GET", "api/v1/users/operator/tokens") or [] if (tk.get("label") or "").startswith(prefix)]
        revoke_keys(prefix)
    assert session["token"] and not left, f"revoking the key ended its session: {left}"
    show_view(page, "tiles")


MADE_BY = {"en": "made by the API key {label}", "de": "erstellt mit dem API-Schlüssel {label}"}
REVOKED_WITH_HEIRS = {"en": "Token {id} revoked, with the keys it made: {ids}.",
                      "de": "Token {id} widerrufen, mit den Schlüsseln, die damit erstellt wurden: {ids}."}


def test_a_key_made_by_a_key_names_its_maker(page, case):
    """A key made with another API key as the bearer (AP KeyLife, Block 2,
    D5-A) says in its row which key made it, by the maker's label where
    the list holds the maker, else by its id: the maker itself was made
    with the suite's token, the owner's settings-file key, which the
    operator's list does not hold. Revoking the maker says which keys
    went with it, and they are listed no more."""
    prefix = f"ui-test-heirs-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    file_key = api_call("GET", "api/v1/me")["token"]["id"]
    maker = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "maker"})
    heir = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "heir"}, token=maker["token"])
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        heir_row = panel.locator(f".user-tokens li[data-id='{heir['id']}']")
        heir_row.wait_for()
        maker_row = panel.locator(f".user-tokens li[data-id='{maker['id']}']")
        assert heir_row.locator(".token-maker").inner_text() == MADE_BY[case.lang].format(label=prefix + "maker"), "the heir names its maker by its label"
        assert maker_row.locator(".token-maker").inner_text() == MADE_BY[case.lang].format(label="#%d" % file_key), "the maker names its own by its id"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        choose_dots(maker_row, ".revoke-token")
        asked = page.evaluate("(l) => t('users.revokeAsk', { label: l }) + ' ' + t('users.revokeAskHeirs', { n: 1 })", prefix + "maker")
        assert maker_row.locator(".confirm-box .confirm-text").inner_text() == asked, "Revoke asks, naming how many keys end with it"
        maker_row.locator(".confirm-box .confirm-yes").click()
        said = REVOKED_WITH_HEIRS[case.lang].format(id=maker["id"], ids=heir["id"])
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % said, 5), \
            f"the users' line names the heirs: {page.locator('#users-msg').text_content()}"
        assert wait_until(page, "!document.querySelector(%r)" % f".user-panel[data-name='operator'] .user-tokens li[data-id='{heir['id']}']", 5), \
            "the heir is listed no more"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


TOKEN_ID = {"en": "id {id}", "de": "ID {id}"}


def test_token_rows_show_their_ids(page, case):
    """Every row of a user's sessions and keys shows its id (AP MobileApp,
    D66-A), in System settings → Users as in My profile, the row one part;
    at 390 px in all six languages each row stays inside its list and the
    page has no horizontal scroll, the id making the row longer."""
    prefix = f"ui-test-ids-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "a label to fill the row at 390 px"})
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        panel.locator(f".user-tokens li[data-id='{key['id']}']").wait_for()
        ids = "(sel) => [...document.querySelectorAll(sel)].map((li) => [li.dataset.id, (li.querySelector('.token-id') || {}).textContent])"
        rows = page.evaluate(ids, ".user-panel[data-name='operator'] .user-tokens li[data-id]")
        assert rows and all(text == TOKEN_ID[case.lang].format(id=i) for i, text in rows), f"every row its id: {rows}"
        langs = ("en", "de", "fr", "it", "nl", "pl") if case.width == 390 else (case.lang,)
        for lang in langs:
            page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", lang)
            frames(page)
            m = page.evaluate("""() => [...document.querySelectorAll(".user-panel[data-name='operator'] .user-tokens li[data-id]")].map((li) => {
              const r = li.getBoundingClientRect(), list = li.parentElement.getBoundingClientRect();
              const id = li.querySelector('.token-id').getBoundingClientRect();
              return {id: li.dataset.id, inside: r.left >= list.left - 0.5 && r.right <= list.right + 0.5 && id.right <= list.right + 0.5};
            })""")
            assert m and all(x["inside"] for x in m), f"{lang}: every row and its id inside the list: {m}"
            assert scroll_width(page) <= case.width, f"no horizontal scroll in {lang}"
        page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", case.lang)
        show_view(page, "profile")
        page.locator("#profile-tokens li[data-id]").first.wait_for()
        mine = page.evaluate(ids, "#profile-tokens li[data-id]")
        assert mine and all(text == TOKEN_ID[case.lang].format(id=i) for i, text in mine), f"My profile's rows their ids: {mine}"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


FROM_SETTINGS = {"en": "from the settings file: change or remove it there",
                 "de": "aus der Einstellungsdatei: dort ändern oder entfernen"}


def test_settings_file_key_has_no_revoke(page, case):
    """The settings file's key, the suite's token, says in its row that it
    comes from the settings file and offers no Revoke, in the owner's
    panel of System settings → Users as in My profile, where it is this
    device; another key of the owner's offers Revoke. The list's answer
    marks it (AP MobileApp v1.4, D86-A); the server's refusal of its
    revoke is TestSettingsFileKey's, so that a regression there does not
    revoke the suite's token."""
    prefix = f"ui-test-file-key-{case.width}-{case.lang}-"
    file_key = api_call("GET", "api/v1/me")["token"]["id"]
    other = api_call("POST", "api/v1/users/owner/tokens", {"label": prefix + "other"})
    try:
        marked = [tk["id"] for tk in api_call("GET", "api/v1/users/owner/tokens") or [] if tk.get("from_settings")]
        assert marked == [file_key], f"the list marks the settings file's key {file_key} alone: {marked}"
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='owner']")
        panel.wait_for()
        panel.locator("> summary").click()
        for where, rows in (("System settings → Users", ".user-panel[data-name='owner'] .user-tokens"), ("My profile", "#profile-tokens .user-tokens")):
            if where == "My profile":
                show_view(page, "profile")
            row = page.locator(f"{rows} li[data-id='{file_key}']")
            row.wait_for()
            page.locator(f"{rows} li[data-id='{other['id']}']").wait_for()
            assert row.locator(".revoke-token").count() == 0, f"{where}: no Revoke on the settings file's key"
            assert row.locator(".new-secret").count() == 0, f"{where}: no New secret on the settings file's key (AP KeyLife, Block 5)"
            assert page.locator(f"{rows} li[data-id='{other['id']}'] .new-secret").count() == 1, f"{where}: another key offers New secret"
            assert row.locator(".token-settings").inner_text() == FROM_SETTINGS[case.lang], f"{where}: it says where it comes from"
            assert page.locator(f"{rows} li[data-id='{other['id']}'] .revoke-token").count() == 1, f"{where}: another key offers Revoke"
            assert page.locator(f"{rows} .token-settings").count() == 1, f"{where}: that row alone says so"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        api_call("DELETE", "api/v1/users/owner/tokens/%d" % other["id"])
    show_view(page, "tiles")


KEY_IDLE_SAVED = {"en": "API keys now end after 30 days unused.", "de": "API-Schlüssel enden jetzt nach 30 Tagen ohne Nutzung."}


@pytest.mark.fresh_session
def test_key_idle_setting(page, case):
    """System settings → Users: API keys end unused after, the setting
    auth.key_idle_days (AP KeyLife, Block 3, D2-A), 0 by default, in days,
    with its line; a value typed is saved as the field is left, one PUT,
    the users' line saying so, and the next showing of the page reads it
    again; one out of 0 to 3650 is refused in the field, its limit saying
    so, and sends nothing; emptied, the field goes back to the value
    stored. The setting goes back to its default at the end. The page
    holds a session of the owner's, its password just entered
    (fresh_session), so that nothing is asked (AP KeyLife v1.3, Block 9)."""
    puts = []
    page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and r.url.endswith("/api/v1/settings") else None)
    sel = "#key-idle-days"
    try:
        show_view(page, "system")
        field = page.locator(sel)
        field.wait_for()
        assert wait_until(page, "document.querySelector(%r).value === '0'" % sel, 5), f"0 by default: {field.input_value()}"
        row = page.locator(".field.key-idle")
        assert row.locator("label").inner_text() == page.evaluate("t('users.keyIdleDays')"), "its label"
        assert row.locator(".field-hint").inner_text() == page.evaluate("t('users.keyIdleHint')"), "its line"
        assert page.evaluate("t('users.keyIdleUnit')") in row.inner_text(), "in days"
        field.fill("4000")
        field.press("Tab")
        limit = page.locator(sel + "-limit")
        assert limit.is_visible() and field.get_attribute("aria-invalid") == "true", "out of 0 to 3650: refused in the field"
        field.fill("")
        field.press("Tab")
        assert wait_until(page, "document.querySelector(%r).value === '0'" % sel, 5), "emptied: back to the value stored"
        assert limit.is_hidden() and puts == [], f"nothing sent: {puts}"
        field.fill("30")
        with page.expect_request(lambda r: r.method == "PUT" and r.url.endswith("/api/v1/settings")):
            field.press("Tab")
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % KEY_IDLE_SAVED[case.lang], 5), \
            f"the users' line: {page.locator('#users-msg').text_content()}"
        assert puts == [{"auth.key_idle_days": 30}], f"one PUT: {puts}"
        assert api_call("GET", "api/v1/settings")["auth.key_idle_days"]["value"] == "30", "stored"
        api_call("PUT", "api/v1/settings", {"auth.key_idle_days": 45})
        show_view(page, "tiles")
        show_view(page, "system")
        assert wait_until(page, "document.querySelector(%r).value === '45'" % sel, 5), "read again at the next showing"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        api_call("PUT", "api/v1/settings", {"auth.key_idle_days": None})
    show_view(page, "tiles")


# the page's own form of an API time, fmtWhen of shared/time.ts
WHEN = """(iso) => new Intl.DateTimeFormat(i18n.lang, { year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit",
  hour12: false }).format(new Date(iso))"""


def test_a_keys_life_line(page, case, reads):
    """Under the idle limit (AP KeyLife, Block 3; the list stubbed), a
    key's line says when it ends unless used, that it is kept while
    unused, or, ended, the badge Ended and since when it was unused; a key
    with none of them says nothing of its life; at 390 px in every
    language each row stays inside its list."""
    prefix = f"ui-test-life-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    keys = {what: api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + what}) for what in ("ends", "kept", "ended", "plain")}
    future, past = "2026-12-24T09:30:00Z", "2026-11-01T08:00:00Z"

    def life(body):
        for tk in body or []:
            if tk["id"] == keys["ends"]["id"]:
                tk["idle_ends_at"] = future
            elif tk["id"] == keys["kept"]["id"]:
                tk["idle_exempt"] = True
            elif tk["id"] == keys["ended"]["id"]:
                tk.update(ended="idle", idle_ends_at=past, last_used_at=past, last_used_from="192.0.2.7")
        return body
    pattern = "**/api/v1/users/operator/tokens"
    reads.change(pattern, life)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = lambda what: panel.locator(f".user-tokens li[data-id='{keys[what]['id']}']")
        row("ended").wait_for()
        want = page.evaluate("""([future, past]) => {
          const at = """ + WHEN + """;
          return { ends: t('users.idleEnds', { date: at(future) }), kept: t('users.idleKept'), ended: t('users.ended'), since: t('users.endedIdle', { date: at(past) }) };
        }""", [future, past])
        assert row("ends").locator(".token-life").inner_text() == want["ends"], "ends unless used"
        assert row("kept").locator(".token-life").inner_text() == want["kept"], "kept while unused"
        assert row("ended").locator(".flag.bad").inner_text().strip() == want["ended"], "the badge Ended"
        assert row("ended").locator(".token-life").inner_text() == want["since"], "unused since"
        assert row("plain").locator(".token-life").count() == 0, "a key with none of them"
        langs = ("en", "de", "fr", "it", "nl", "pl") if case.width == 390 else (case.lang,)
        for lang in langs:
            page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", lang)
            frames(page)
            m = page.evaluate("""() => [...document.querySelectorAll(".user-panel[data-name='operator'] .user-tokens li[data-id]")].map((li) => {
              const r = li.getBoundingClientRect(), list = li.parentElement.getBoundingClientRect();
              return {id: li.dataset.id, inside: r.left >= list.left - 0.5 && r.right <= list.right + 0.5};
            })""")
            assert m and all(x["inside"] for x in m), f"{lang}: every row inside the list: {m}"
            assert scroll_width(page) <= case.width, f"no horizontal scroll in {lang}"
        page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", case.lang)
    finally:
        reads.clear(pattern)
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_keep_while_unused(new_context, case, watch, guard, after_pages):
    """For who manages the user, an owner of the operator signed in by its
    password (AP KeyLife, Block 3, D7-A), the password just entered, so
    that nothing is asked (v1.3, Block 9; a page signed in by a key:
    test_a_key_page_keeps_a_key_with_the_password): a key's Change… opens
    a small form, the focus on its switch Keep while unused, which shows
    the key's state, Save off until it is changed; Cancel sends nothing
    and gives the focus back to Change…; Save sends one PUT with
    idle_exempt, the line follows and the focus is back on Change….
    Create key's switch sends idle_exempt, and the key made says it is
    kept. No line of a key's sign-in anywhere. No Change… on the settings
    file's key in the owner's panel."""
    name = f"keeper-{case.width}-{case.lang}"
    prefix = f"ui-test-keep-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    plain = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "plain"})
    puts, posts = [], []
    focused = "document.activeElement && document.activeElement.matches(%r)"
    try:
        page = own_page(new_context, guard, watch, token=keeper(name), ready="started")
        page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and "/users/operator/tokens/" in r.url else None)
        page.on("request", lambda r: posts.append(r.post_data_json) if r.method == "POST" and r.url.endswith("/users/operator/tokens") else None)
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = panel.locator(f".user-tokens li[data-id='{plain['id']}']")
        row.wait_for()
        change = row.locator(".change-key")
        dots_button(row).click()
        assert change.is_visible() and change.get_attribute("aria-label") == page.evaluate("(l) => t('users.changeKeyLabel', { label: l })", prefix + "plain"), \
            "Change…, named by the key"
        change.click()
        form = row.locator("form.token-change")
        form.wait_for()
        switch = form.locator("input[name=idle_exempt]")
        assert not switch.is_checked(), "the switch shows the key held to the limit"
        assert wait_until(page, focused % ".token-change input[name=idle_exempt]", 3), "the focus on the switch"
        save = form.locator("button[type=submit]")
        assert save.is_disabled(), "Save off until it is changed"
        form.locator(".form-cancel").click()
        form.wait_for(state="hidden")  # Cancel closes it
        assert wait_until(page, focused % f"li[data-id='{plain['id']}'] .dots > summary", 3), "the focus back on ⋯"
        assert puts == [], f"Cancel sends nothing: {puts}"
        choose_dots(row, ".change-key")
        form.wait_for()
        form.locator("label.switch .slider").click()
        with page.expect_request(lambda r: r.method == "PUT" and "/users/operator/tokens/" in r.url):
            save.click()
        assert puts == [{"idle_exempt": True}], f"one PUT with idle_exempt: {puts}"
        kept = page.evaluate("t('users.idleKept')")
        assert wait_until(page, "(document.querySelector(%r) || {}).textContent === %r" % (f"li[data-id='{plain['id']}'] .token-life", kept), 5), "the line follows"
        assert wait_until(page, focused % f"li[data-id='{plain['id']}'] .dots > summary", 3), "the focus back on ⋯ after Save"
        assert api_call("GET", "api/v1/users/operator/tokens") and \
            [tk for tk in api_call("GET", "api/v1/users/operator/tokens") if tk["id"] == plain["id"]][0].get("idle_exempt"), "stored"
        # Create key's switch
        open_fold(page, OPERATOR_KEY_FOLD)
        panel.locator("label.switch.key-keep .slider").click()
        panel.locator("input[name=label]").fill(prefix + "made kept")
        with page.expect_request(lambda r: r.method == "POST" and r.url.endswith("/users/operator/tokens")):
            panel.locator(".create-key").click()
        assert posts == [{"label": prefix + "made kept", "idle_exempt": True}], f"the switch sends idle_exempt: {posts}"
        made = panel.locator(".user-tokens li", has_text=prefix + "made kept")
        made.wait_for()
        assert made.locator(".token-life").inner_text() == kept, "the key made is kept"
        assert not panel.locator("label.switch.key-keep input").is_checked(), "the switch off again for the next key"
        assert page.locator(".key-sign-in").count() == 0, "no line of a key's sign-in for a password's"
        named_buttons(page, "System settings → Users, a key's Change…")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        # the settings file's key: no Change… in the owner's panel
        file_key = api_call("GET", "api/v1/me")["token"]["id"]
        owner = page.locator(".user-panel[data-name='owner']")
        owner.locator("> summary").click()
        owner.locator(f".user-tokens li[data-id='{file_key}']").wait_for()
        assert owner.locator(f".user-tokens li[data-id='{file_key}'] .change-key").count() == 0, "none on the settings file's key"
    finally:
        revoke_keys(prefix)
        after_pages(lambda: remove_user(name))


def test_a_key_page_keeps_a_key_with_the_password(page, case, watch):
    """A page signed in by a key, the suite's (AP KeyLife v1.3, Block 9,
    D21-A): Create key's Keep while unused and a key's Change… are drawn
    as for a password's sign-in, the switch on offer and no line of a
    sign-in; Save of Keep while unused is refused 403 password_needed and
    asks for the owner's password in its dialog, which, given, sends the
    PUT once more with its proof, and the key is kept. Fails on the page
    before: the switch was off, with a line to sign in with a password
    or provider."""
    prefix = f"ui-test-keepkey-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    plain = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "plain"})
    watch.expected.append((f"/api/v1/users/operator/tokens/{plain['id']}", 403))  # the ask is the test's
    puts = proofs_of(page, "/users/operator/tokens/")
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = panel.locator(f".user-tokens li[data-id='{plain['id']}']")
        row.wait_for()
        assert panel.locator("label.switch.key-keep input").is_enabled(), "Create key's switch on offer"
        choose_dots(row, ".change-key")
        form = row.locator("form.token-change")
        form.wait_for()
        switch = form.locator("input[name=idle_exempt]")
        assert switch.is_enabled() and not switch.is_checked(), "Change…'s switch on offer, off"
        assert page.locator(".key-sign-in").count() == 0, "no line of a sign-in"
        form.locator("label.switch .slider").click()
        form.locator("button[type=submit]").click()
        with page.expect_response(lambda r: r.request.method == "PUT" and "/users/operator/tokens/" in r.url and r.status == 200):
            answer_ask(page, "owner", OWNER_PASSWORD)
        assert puts == [({"idle_exempt": True}, False), ({"idle_exempt": True}, True)], f"asked, then sent with the proof: {puts}"
        stored = [tk for tk in api_call("GET", "api/v1/users/operator/tokens") or [] if tk["id"] == plain["id"]]
        assert stored and stored[0].get("idle_exempt"), f"kept while unused: {stored}"
        named_buttons(page, "System settings → Users, the password asked")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.parametrize("how", ["session", "key"])
def test_change_on_the_key_the_page_holds(new_context, case, watch, guard, how, after_pages):
    """On the key a page is signed in with, pasted (key), or its session
    was made from, as the app's login by fingerprint makes it (session; AP
    KeyLife, D9-A, v1.2): My profile's Change… opens the key's form, as on
    another key, Keep while unused on offer (AP KeyLife v1.3, Block 9);
    its Save asks for the user's password in the dialog, and the
    password given saves the end date, the PUT sent once more with its
    proof. Fails on the page before: the line "Sign in with your password
    or provider to change this key." in place of the form."""
    name = f"holder-{case.width}-{case.lang}-{how}"
    try:
        keeper(name)
        made = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "phone"})
        token = made["token"] if how == "key" else api_call("POST", "api/v1/login/key", {"label": "ui-test"}, token=made["token"])["token"]
        page = own_page(new_context, guard, watch, token=token, ready="started")
        puts = proofs_of(page, "/tokens/")
        show_view(page, "profile")
        held = f"#profile-tokens li[data-id='{made['id']}']"
        row = page.locator(held)
        row.wait_for()
        choose_dots(row, ".change-key")
        form = row.locator("form.token-change")
        form.wait_for()
        assert row.locator(".token-held").count() == 0 and page.locator(".key-sign-in").count() == 0, "the form, no line of a sign-in"
        assert form.locator("input[name=idle_exempt]").is_enabled(), "Keep while unused on offer"
        form.locator(".token-end-input").fill("2031-02-03T12:30")
        form.locator("button[type=submit]").click()
        with page.expect_response(lambda r: r.request.method == "PUT" and f"/tokens/{made['id']}" in r.url and r.status == 200):
            answer_ask(page, name, KEEPER_PASSWORD)
        end = page.evaluate("(l) => new Date(l).toISOString()", "2031-02-03T12:30")
        assert puts == [({"expires_at": end}, False), ({"expires_at": end}, True)], f"asked, then sent with the proof: {puts}"
        assert wait_until(page, "!!document.querySelector(%r)" % f"{held} .token-end", 5), "the line says when it ends"
        named_buttons(page, "My profile, Change… on the key the page holds")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        after_pages(lambda: remove_user(name))


def test_no_keep_for_who_manages_nobody(new_context, case, watch, guard, after_pages):
    """A user who manages nobody, a viewer, keeps the idle limit on its own
    keys (AP KeyLife, D7-A): My profile lists its key with Revoke, but
    offers no Keep while unused, at Create key nor in Change…, which has
    the key's end date alone, the user's own to move (Block 4, D4-A); on
    a key with an end date Change… offers no No end and no date after it,
    and a key kept while unused, by who manages the viewer, offers no New
    secret (D10-A)."""
    name = f"idle-{case.width}-{case.lang}"
    owner = f"idle-owner-{case.width}-{case.lang}"
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "pass-word-kv-71"})
    try:
        key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "a key of the viewer's"})
        dated = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "a dated key", "expires_at": "2031-02-03T11:30:00Z"})
        kept = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "a kept key", "idle_exempt": True}, token=keeper(owner))
        page = own_page(new_context, guard, watch)
        page.goto(URL)
        sign_in(page, name, "pass-word-kv-71")
        show_view(page, "profile")
        row = page.locator(f"#profile-tokens li[data-id='{key['id']}']")
        row.wait_for()
        assert row.locator(".revoke-token").count() == 1, "its Revoke"
        assert row.locator(".new-secret").count() == 1, "New secret on its own key (AP KeyLife, Block 5)"
        assert page.locator("#profile-tokens .create-key").count() == 1, "Create key"
        assert page.locator("#profile-tokens .key-keep").count() == 0, "no Keep while unused"
        choose_dots(row, ".change-key")
        form = row.locator("form.token-change")
        form.wait_for()
        assert form.locator(".token-end-input").count() == 1, "Change…: the key's end date"
        assert form.locator("input[name=idle_exempt]").count() == 0, "Change…: no Keep while unused"
        # the user's own end date, moved signed in, is taken (D4-A)
        form.locator(".token-end-input").fill("2031-02-03T12:30")
        with page.expect_response(lambda r: r.request.method == "PUT" and "/me/profile/tokens/" in r.url and r.status == 200):
            form.locator("button[type=submit]").click()
        row.locator(".token-end").wait_for()
        # a key with an end date: no No end, no date after it (D10-A)
        drow = page.locator(f"#profile-tokens li[data-id='{dated['id']}']")
        choose_dots(drow, ".change-key")
        dform = drow.locator("form.token-change")
        dform.wait_for()
        end = dform.locator(".token-end-input")
        assert dform.locator(".token-no-end").count() == 0, "no No end on a key with an end date"
        assert end.get_attribute("max") == end.input_value() != "", "no date after its end"
        dform.locator(".form-cancel").click()
        # a key kept while unused: no New secret (D10-A)
        krow = page.locator(f"#profile-tokens li[data-id='{kept['id']}']")
        assert krow.locator(".new-secret").count() == 0, "no New secret on a kept key"
        assert row.locator(".new-secret").count() == 1, "New secret on a key held to the limit"
        sign_out(page)
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_user(owner))


@pytest.mark.fresh_session
def test_a_keys_end_date(page, case, watch):
    """A key's end date (AP KeyLife, Block 4): Create key's field Ends, with
    its label and its line, sends expires_at, the browser's time as an API
    time, the key made saying when it ends and the field empty again; a
    key made with the field empty sends none. Change… shows the date, Save
    off until it is changed; a new date is one PUT and the line follows;
    one that has passed is refused by the server, the form staying open
    and the users' line saying why in the page's language, by the
    refusal's code (key_end_passed, AP ErrorCodes); No end empties the
    field and Save sends null, the line gone, and the key stored without
    an end. The page holds a session of the owner's, its password just
    entered (fresh_session), so that nothing is asked (AP KeyLife v1.3,
    Block 9)."""
    prefix = f"ui-test-end-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    puts, posts = [], []
    page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and "/users/operator/tokens/" in r.url else None)
    page.on("request", lambda r: posts.append(r.post_data_json) if r.method == "POST" and r.url.endswith("/users/operator/tokens") else None)
    iso = lambda local: page.evaluate("(l) => new Date(l).toISOString()", local)
    ends = lambda at: page.evaluate("(iso) => t('users.keyEnds', { date: (" + WHEN + ")(iso) })", at)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        open_fold(page, OPERATOR_KEY_FOLD)
        field = panel.locator("#user-key-label-operator-end")
        field.wait_for()
        row_of = panel.locator(".field.key-end")
        assert row_of.locator("label").inner_text() == page.evaluate("t('users.keyEndsField')"), "the field's label"
        assert row_of.locator(".field-hint").inner_text() == page.evaluate("t('users.keyEndsHint')"), "its line"
        field.fill("2031-02-03T12:30")
        panel.locator("input[name=label]").fill(prefix + "dated")
        with page.expect_request(lambda r: r.method == "POST" and r.url.endswith("/users/operator/tokens")):
            panel.locator(".create-key").click()
        first = iso("2031-02-03T12:30")
        assert posts == [{"label": prefix + "dated", "expires_at": first}], f"Create key sends expires_at: {posts}"
        made = panel.locator(".user-tokens li", has_text=prefix + "dated")
        made.wait_for()
        assert made.locator(".token-end").inner_text() == ends(first), "the key made says when it ends"
        assert wait_until(page, "document.querySelector('#user-key-label-operator-end').value === ''", 3), "the field empty again"
        open_fold(page, OPERATOR_KEY_FOLD)  # closed again once the key was made
        panel.locator("input[name=label]").fill(prefix + "plain")
        with page.expect_request(lambda r: r.method == "POST" and r.url.endswith("/users/operator/tokens")):
            panel.locator(".create-key").click()
        assert posts[-1] == {"label": prefix + "plain"}, f"a key made with the field empty sends no end: {posts}"

        # Change… shows the date and moves it
        choose_dots(made, ".change-key")
        form = made.locator("form.token-change")
        form.wait_for()
        end = form.locator(".token-end-input")
        assert end.input_value() == "2031-02-03T12:30", "Change… shows the key's end"
        assert form.locator("label", has_text=page.evaluate("t('users.keyEndsField')")).count() == 1, "the field's label"
        save = form.locator("button[type=submit]")
        assert save.is_disabled(), "Save off until it is changed"
        end.fill("2032-03-04T13:00")
        with page.expect_request(lambda r: r.method == "PUT" and "/users/operator/tokens/" in r.url):
            save.click()
        second = iso("2032-03-04T13:00")
        assert puts == [{"expires_at": second}], f"one PUT with expires_at: {puts}"
        assert wait_until(page, "(document.querySelector(%r) || {}).textContent === %r" % (f"li[data-id='{made.get_attribute('data-id')}'] .token-end", ends(second)), 5), \
            "the line follows"

        # a date that has passed: refused, the form left open; the refusal is on purpose
        watch.expected.append((f"/api/v1/users/operator/tokens/{made.get_attribute('data-id')}", 400))
        choose_dots(made, ".change-key")
        form.wait_for()
        end.fill("2020-01-01T00:00")
        with page.expect_response(lambda r: r.request.method == "PUT" and "/users/operator/tokens/" in r.url and r.status == 400) as refused:
            save.click()
        body = refused.value.json()
        assert body.get("code") == "key_end_passed" and body.get("params", {}).get("expires_at"), f"the refusal's code: {body}"
        said = page.evaluate("(p) => t('err.key_end_passed', p)", body["params"])
        assert body["params"]["expires_at"] in said and said != body["error"], f"the page's own text of the code: {said!r}"
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % said, 5), \
            f"the users' line says why in the page's language: {page.locator('#users-msg').text_content()}"
        assert form.is_visible(), "the form left open"

        # No end: the field emptied, null sent, the line gone
        form.locator(".token-no-end").click()
        assert end.input_value() == "", "No end empties the field"
        with page.expect_request(lambda r: r.method == "PUT" and "/users/operator/tokens/" in r.url):
            save.click()
        assert puts[-1] == {"expires_at": None}, f"No end sends null: {puts}"
        assert wait_until(page, "!document.querySelector(%r)" % f"li[data-id='{made.get_attribute('data-id')}'] .token-end", 5), "the line gone"
        stored = [tk for tk in api_call("GET", "api/v1/users/operator/tokens") if (tk.get("label") or "") == prefix + "dated"]
        assert stored and "expires_at" not in stored[0], f"stored without an end: {stored}"
        named_buttons(page, "System settings → Users, a key's Change… with its end")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_key_bound_to_its_phone_and_refused(page, case):
    """A key row says "bound to its phone" where the server shows the key
    bound, and "last refused <time>, from <address>" where a request of it
    or of its session was refused (AP MobileApp v1.7, Block 22; D147-E,
    D150-F), and has no New secret, which a bound key does not take
    (D156-C); a key not bound has none of the two lines and keeps its New
    secret. The list's answer is given the three fields (the suite makes
    no key of a phone's); nothing is stored."""
    prefix = f"ui-test-bound-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    listed = re.compile(r".*/api/v1/users/operator/tokens$")
    try:
        bound = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "bound"})
        api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "plain"})

        def decorate(route):
            resp = route.fetch()
            rows = resp.json()
            for tk in rows:
                if tk.get("id") == bound["id"]:
                    tk.update({"bound": True, "refused_from": "192.0.2.77", "refused_at": "2026-12-09T10:00:00Z"})
            route.fulfill(response=resp, body=json.dumps(rows))

        safe_route(page, listed, decorate)
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row_b = panel.locator(".user-tokens li", has_text=prefix + "bound")
        row_b.wait_for()
        assert row_b.locator(".token-bound").inner_text() == page.evaluate("t('users.keyBound')"), "bound to its phone"
        refused = row_b.locator(".token-refused").inner_text()
        lead = page.evaluate("t('users.keyRefused', { date: '|', from: 'x' }).split('|')[0]")
        assert refused.startswith(lead) and "192.0.2.77" in refused, f"when and from where: {refused!r}"
        assert row_b.locator(".new-secret").count() == 0, "no New secret for a bound key"
        row_p = panel.locator(".user-tokens li", has_text=prefix + "plain")
        assert row_p.locator(".token-bound").count() == 0 and row_p.locator(".token-refused").count() == 0, "a key not bound has neither line"
        assert row_p.locator(".new-secret").count() == 1, "and keeps its New secret"
        named_buttons(page, "System settings → Users, a key bound to its phone")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        page.unroute(listed)
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_keys_addresses(page, case):
    """A key held to addresses (AP KeyLife v1.3, Block 11; D44-A): Create
    key's field Only from, with its label and its line, sends
    allowed_from as a list, the key made saying "only from …" with the
    ranges the server keeps and the field empty again; a key made with the
    field empty sends none and has no such line. Change… shows the list; a
    new one is one PUT and the line follows; emptied, it sends [] and the
    line is gone. The page holds a session of the owner's, its password
    just entered (fresh_session), so that nothing is asked (Block 9)."""
    prefix = f"ui-test-from-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    puts, posts = [], []
    page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and "/users/operator/tokens/" in r.url else None)
    page.on("request", lambda r: posts.append(r.post_data_json) if r.method == "POST" and r.url.endswith("/users/operator/tokens") else None)
    only = lambda ranges: page.evaluate("(l) => t('users.keyOnlyFrom', { list: l })", ranges)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        open_fold(page, OPERATOR_KEY_FOLD)
        field = panel.locator("#user-key-label-operator-addresses")
        field.wait_for()
        row_of = panel.locator(".field.key-addresses")
        assert row_of.locator("label").inner_text() == page.evaluate("t('users.onlyFrom')"), "the field's label"
        assert row_of.locator(".field-hint").inner_text() == page.evaluate("t('users.onlyFromHint')"), "its line"
        field.fill("192.0.2.10, 2001:db8::/64")
        panel.locator("input[name=label]").fill(prefix + "held")
        with page.expect_request(lambda r: r.method == "POST" and r.url.endswith("/users/operator/tokens")):
            panel.locator(".create-key").click()
        assert posts == [{"label": prefix + "held", "allowed_from": ["192.0.2.10", "2001:db8::/64"]}], f"Create key sends allowed_from: {posts}"
        made = panel.locator(".user-tokens li", has_text=prefix + "held")
        made.wait_for()
        assert made.locator(".token-from-line").inner_text() == only("192.0.2.10/32, 2001:db8::/64"), "the key made says where from"
        assert wait_until(page, "document.querySelector('#user-key-label-operator-addresses').value === ''", 3), "the field empty again"
        open_fold(page, OPERATOR_KEY_FOLD)  # closed again once the key was made
        panel.locator("input[name=label]").fill(prefix + "anywhere")
        with page.expect_request(lambda r: r.method == "POST" and r.url.endswith("/users/operator/tokens")):
            panel.locator(".create-key").click()
        assert posts[-1] == {"label": prefix + "anywhere"}, f"a key made with the field empty sends no list: {posts}"
        anywhere = panel.locator(".user-tokens li", has_text=prefix + "anywhere")
        anywhere.wait_for()
        assert anywhere.locator(".token-from-line").count() == 0, "a key from anywhere has no such line"

        # Change… shows the list and sets another
        choose_dots(made, ".change-key")
        form = made.locator("form.token-change")
        form.wait_for()
        listed = form.locator(".token-from-input")
        assert listed.input_value() == "192.0.2.10/32, 2001:db8::/64", "Change… shows the key's list"
        save = form.locator("button[type=submit]")
        assert save.is_disabled(), "Save off until it is changed"
        listed.fill("192.0.2.0/24")
        with page.expect_request(lambda r: r.method == "PUT" and "/users/operator/tokens/" in r.url):
            save.click()
        assert puts == [{"allowed_from": ["192.0.2.0/24"]}], f"one PUT with allowed_from: {puts}"
        line = f"li[data-id='{made.get_attribute('data-id')}'] .token-from-line"
        assert wait_until(page, "(document.querySelector(%r) || {}).textContent === %r" % (line, only("192.0.2.0/24")), 5), "the line follows"

        # emptied: [] sent, the line gone
        choose_dots(made, ".change-key")
        form.wait_for()
        listed.fill("")
        with page.expect_request(lambda r: r.method == "PUT" and "/users/operator/tokens/" in r.url):
            save.click()
        assert puts[-1] == {"allowed_from": []}, f"an empty list sends []: {puts}"
        assert wait_until(page, "!document.querySelector(%r)" % line, 5), "the line gone"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_keys_switch(page, case):
    """A key switched to manage users (AP KeyLife v1.3, Block 12; D26-A,
    D45-A): Create key's switch Manages other users without the password
    is drawn only while Only from is filled, its line in the warn tone
    under it; on, Create key sends manages_users true with the list, and
    the key made shows the badge manages users; Change… has the switch on,
    and turned off sends manages_users false, the badge gone. The page
    holds a session of the owner's, its password just entered
    (fresh_session), so that nothing is asked (Block 9)."""
    prefix = f"ui-test-switch-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    puts, posts = [], []
    page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and "/users/operator/tokens/" in r.url else None)
    page.on("request", lambda r: posts.append(r.post_data_json) if r.method == "POST" and r.url.endswith("/users/operator/tokens") else None)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        open_fold(page, OPERATOR_KEY_FOLD)
        field = panel.locator("#user-key-label-operator-addresses")
        field.wait_for()
        switch = panel.locator("#user-key-label-operator-manages")
        assert switch.count() == 0, "no switch while Only from is empty"
        field.fill("192.0.2.10")
        switch.wait_for(state="attached")
        row = panel.locator(".field.key-manages-row")
        assert row.locator(".switch-label").inner_text() == page.evaluate("t('users.keyManages')"), "the switch's label"
        hint = row.locator(".field-hint.warn-text")
        assert hint.inner_text() == page.evaluate("t('users.keyManagesHint')"), "its line, in the warn tone"
        switch.check(force=True)
        panel.locator("input[name=label]").fill(prefix + "script")
        with page.expect_request(lambda r: r.method == "POST" and r.url.endswith("/users/operator/tokens")):
            panel.locator(".create-key").click()
        assert posts == [{"label": prefix + "script", "allowed_from": ["192.0.2.10"], "manages_users": True}], f"Create key sends the switch: {posts}"
        made = panel.locator(".user-tokens li", has_text=prefix + "script")
        made.wait_for()
        made.locator(".token-manages").wait_for()
        assert page.evaluate("t('users.keyManagesBadge')") in made.locator(".token-manages").inner_text(), "the badge manages users"
        assert wait_until(page, "!document.querySelector('#user-key-label-operator-manages')", 3), "the switch gone with the field emptied"

        choose_dots(made, ".change-key")
        form = made.locator("form.token-change")
        form.wait_for()
        on = form.locator(".token-manages-switch input")
        assert on.is_checked(), "Change…: the switch on"
        on.uncheck(force=True)
        with page.expect_request(lambda r: r.method == "PUT" and "/users/operator/tokens/" in r.url):
            form.locator("button[type=submit]").click()
        assert puts == [{"manages_users": False}], f"one PUT with the switch off: {puts}"
        line = f"li[data-id='{made.get_attribute('data-id')}'] .token-manages"
        assert wait_until(page, "!document.querySelector(%r)" % line, 5), "the badge gone"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_a_keys_end_line(page, case, reads):
    """A key's line of its end date (AP KeyLife, Block 4; the list
    stubbed): ends … where it has one, beside ends … unless used only
    where that comes first, and kept while unused as before; past it, the
    badge Ended and ended …; at 390 px in every language each row, its
    Change… form open, stays inside its list."""
    prefix = f"ui-test-endline-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    keys = {what: api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + what}) for what in ("dated", "idle first", "kept", "expired")}
    end, sooner, later, past = "2026-12-24T09:30:00Z", "2026-12-10T08:00:00Z", "2027-01-15T08:00:00Z", "2026-11-01T08:00:00Z"

    def life(body):
        for tk in body or []:
            if tk["id"] == keys["dated"]["id"]:
                tk.update(expires_at=end, idle_ends_at=later)
            elif tk["id"] == keys["idle first"]["id"]:
                tk.update(expires_at=end, idle_ends_at=sooner)
            elif tk["id"] == keys["kept"]["id"]:
                tk.update(expires_at=end, idle_exempt=True)
            elif tk["id"] == keys["expired"]["id"]:
                tk.update(ended="expired", expires_at=past)
        return body
    pattern = "**/api/v1/users/operator/tokens"
    reads.change(pattern, life)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = lambda what: panel.locator(f".user-tokens li[data-id='{keys[what]['id']}']")
        row("expired").wait_for()
        want = page.evaluate("""([end, sooner, past]) => {
          const at = """ + WHEN + """;
          return { ends: t('users.keyEnds', { date: at(end) }), idle: t('users.idleEnds', { date: at(sooner) }), kept: t('users.idleKept'),
                   ended: t('users.ended'), past: t('users.endedExpired', { date: at(past) }) };
        }""", [end, sooner, past])
        assert row("dated").locator(".token-end").inner_text() == want["ends"], "ends …"
        assert row("dated").locator(".token-life").count() == 0, "no idle end after the end date"
        assert row("idle first").locator(".token-end").inner_text() == want["ends"], "ends …, the idle end first"
        assert row("idle first").locator(".token-life").inner_text() == want["idle"], "ends … unless used, before the end date"
        assert row("kept").locator(".token-end").inner_text() == want["ends"], "ends …, kept while unused"
        assert row("kept").locator(".token-life").inner_text() == want["kept"], "kept while unused"
        assert row("expired").locator(".flag.bad").inner_text().strip() == want["ended"], "the badge Ended"
        assert row("expired").locator(".token-life").inner_text() == want["past"], "ended …"
        assert row("expired").locator(".token-end").count() == 0, "no ends … past it"
        assert row("expired").locator(".new-secret").count() == 0, "no New secret on a key that ended (AP KeyLife, Block 5)"
        assert row("dated").locator(".new-secret").count() == 1, "New secret on a live key"
        choose_dots(row("dated"), ".change-key")
        row("dated").locator("form.token-change").wait_for()
        langs = ("en", "de", "fr", "it", "nl", "pl") if case.width == 390 else (case.lang,)
        for lang in langs:
            page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", lang)
            frames(page)
            m = page.evaluate("""() => [...document.querySelectorAll(".user-panel[data-name='operator'] .user-tokens li[data-id]")].map((li) => {
              const r = li.getBoundingClientRect(), list = li.parentElement.getBoundingClientRect();
              return {id: li.dataset.id, inside: r.left >= list.left - 0.5 && r.right <= list.right + 0.5};
            })""")
            assert m and all(x["inside"] for x in m), f"{lang}: every row inside the list: {m}"
            assert scroll_width(page) <= case.width, f"no horizontal scroll in {lang}"
        page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", case.lang)
    finally:
        reads.clear(pattern)
        revoke_keys(prefix)
    show_view(page, "tiles")


# a datetime field half typed: it reads as empty, as one emptied on purpose does
HALF = "(el) => el.validity.badInput && el.value === ''"
FOCUSED = "document.activeElement && document.activeElement.matches(%r)"


def test_a_half_typed_end_makes_no_key(page, case):
    """At Create key, a date half typed in Ends, which reads as empty, makes
    no key (AP KeyLife, Block 4): the users' line says that the date is not
    complete and the focus goes back into the field. On the page before, it
    made a key without an end date."""
    prefix = f"ui-test-halfmake-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    posts = []
    page.on("request", lambda r: posts.append(r.post_data_json) if r.method == "POST" and r.url.endswith("/users/operator/tokens") else None)
    said = "document.getElementById('users-msg').textContent.includes(%r)" % page.evaluate("t('users.keyEndBad')")
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        open_fold(page, OPERATOR_KEY_FOLD)
        field = panel.locator("#user-key-label-operator-end")
        field.wait_for()
        field.focus()
        page.keyboard.type("02")
        assert field.evaluate(HALF), "Create key's date half typed"
        panel.locator("input[name=label]").fill(prefix + "half")
        panel.locator(".create-key").click()
        assert wait_until(page, said, 5), f"the users' line: {page.locator('#users-msg').text_content()}"
        assert wait_until(page, FOCUSED % "#user-key-label-operator-end", 3), "the focus in Create key's field"
        assert posts == [], f"a date half typed makes no key: {posts}"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_half_typed_end_is_refused(page, case):
    """In Change… of a key with an end date, a date half typed, which reads
    as empty as No end does, is no choice of none (AP KeyLife, Block 4):
    Save sends nothing, the users' line says that the date is not complete
    and the focus goes back into the field, the key's end kept; No end
    then empties the field, and Save sends null. On the page before, the
    browser's own check of the form held the save, with its bubble alone.
    The page holds a session of the owner's, its password just entered
    (fresh_session), so that nothing is asked (AP KeyLife v1.3, Block 9)."""
    prefix = f"ui-test-halfend-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    dated = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "dated", "expires_at": "2031-02-03T11:30:00Z"})
    puts = []
    page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and "/users/operator/tokens/" in r.url else None)
    said = "document.getElementById('users-msg').textContent.includes(%r)" % page.evaluate("t('users.keyEndBad')")
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = panel.locator(f".user-tokens li[data-id='{dated['id']}']")
        row.wait_for()
        choose_dots(row, ".change-key")
        form = row.locator("form.token-change")
        form.wait_for()
        end = form.locator(".token-end-input")
        assert end.input_value() != "", "Change… shows the key's end"
        end.focus()
        page.keyboard.press("Backspace")
        assert end.evaluate(HALF), "a part of the date cleared: half typed, reading as empty"
        save = form.locator("button[type=submit]")
        save.click()
        assert wait_until(page, said, 5), f"the users' line: {page.locator('#users-msg').text_content()}"
        assert wait_until(page, FOCUSED % f"li[data-id='{dated['id']}'] .token-end-input", 3), "the focus back in the field"
        assert puts == [], f"a date half typed sends nothing: {puts}"
        stored = [tk for tk in api_call("GET", "api/v1/users/operator/tokens") if tk["id"] == dated["id"]]
        assert stored and stored[0].get("expires_at") == "2031-02-03T11:30:00Z", f"the key's end kept: {stored}"
        form.locator(".token-no-end").click()
        assert end.evaluate("(el) => !el.validity.badInput && el.value === ''"), "No end empties the field whole"
        with page.expect_request(lambda r: r.method == "PUT" and "/users/operator/tokens/" in r.url):
            save.click()
        assert puts == [{"expires_at": None}], f"No end sends null: {puts}"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


NEW_SECRET_SHOWN = {"en": "The new secret of key {id}, shown once:", "de": "Das neue Geheimnis von Schlüssel {id}, einmal gezeigt:"}
NEW_SECRET_MADE = {"en": "Key {id} has a new secret; it is shown in the panel once.",
                   "de": "Schlüssel {id} hat ein neues Geheimnis; es wird einmal im Panel gezeigt."}


@pytest.mark.fresh_session
def test_new_secret(page, case):
    """New secret on a key's row (AP KeyLife, Block 5; MobileApp.D76-A):
    named by the key, it asks first, in place of the row's buttons, and No
    takes the question back with nothing sent and the focus back on New
    secret; Yes sends one POST …/rekey and shows the new secret in the box
    of the key just made, under "The new secret of key {id}", copied as
    the key just made is, the users' line saying so; the row keeps its id
    and label, the key's session is listed no more, the focus is back on
    New secret, and the old secret is refused, counted toward no lockout,
    while the new one lets in. The question says that the keys made with
    the key stay, and how many the list holds: one here, which stays after
    the new secret. A session has none. Fails on the page before: no New
    secret, then a question that did not say the keys made with it stay.
    The page holds a session of the owner's, its password just entered
    (fresh_session), so that nothing is asked (AP KeyLife v1.3, Block 9)."""
    prefix = f"ui-test-rekey-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    grant_clipboard(page)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "phone"})
    # the session's label out of the prefix: it goes with its key, which revoke_keys revokes
    session_label = f"ui-test-rekey-session-{case.width}-{case.lang}"
    api_call("POST", "api/v1/login/key", {"label": session_label}, token=key["token"])
    # a key made with the key, its heir, which stays; out of the prefix too, it goes with its maker
    heir = api_call("POST", "api/v1/users/operator/tokens", {"label": f"ui-test-rekey-heir-{case.width}-{case.lang}"}, token=key["token"])
    posts = []
    page.on("request", lambda r: posts.append(r.url) if r.method == "POST" and r.url.endswith("/rekey") else None)
    rows = ".user-panel[data-name='operator'] .user-tokens"
    button = f"{rows} li[data-id='{key['id']}'] .new-secret"
    dots = f"{rows} li[data-id='{key['id']}'] .dots > summary"
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = panel.locator(f".user-tokens li[data-id='{key['id']}']")
        row.wait_for()
        session = panel.locator(".user-tokens li", has_text=session_label)
        session.wait_for()
        assert session.locator(".new-secret").count() == 0, "a session has no New secret"
        dots_button(row).click()
        assert page.locator(button).inner_text() == page.evaluate("t('users.newSecret')"), "New secret"
        assert page.locator(button).get_attribute("aria-label") == page.evaluate("(l) => t('users.newSecretLabel', { label: l })", prefix + "phone"), \
            "named by the key"

        # asked first, under ⋯; No sends nothing and gives the focus back
        page.locator(button).click()
        box = row.locator(".confirm-box")
        box.wait_for()
        panel.locator(f".user-tokens li[data-id='{heir['id']}']").wait_for()
        asked = page.evaluate("(l) => t('users.newSecretAskHeirs', { label: l, n: 1 })", prefix + "phone")
        assert "{n}" not in asked and "(1 " in asked, f"the question's text: {asked!r}"
        assert box.locator(".confirm-text").inner_text() == asked, "the question names the one key made with the key, which stays"
        assert dots_button(row).is_visible(), "the row's ⋯ stays"
        assert wait_until(page, FOCUSED % f"li[data-id='{key['id']}'] .confirm-yes", 3), "the focus on the question's Yes"
        named_buttons(page, "System settings → Users, New secret asked")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        box.locator(".confirm-no").click()
        assert wait_until(page, "!document.querySelector(%r)" % f"{rows} li[data-id='{key['id']}'] .confirm-box", 3), "Cancel takes the question back"
        assert wait_until(page, FOCUSED % dots, 3), "the focus back on ⋯"
        assert posts == [], f"Cancel sends nothing: {posts}"

        # Yes: one POST, the new secret shown once and copied
        choose_dots(row, ".new-secret")
        with page.expect_response(lambda r: r.request.method == "POST" and r.url.endswith("/rekey")) as answer:
            box.locator(".confirm-yes").click()
        assert answer.value.status == 200, f"the new secret: {answer.value.status}"
        what = NEW_SECRET_SHOWN[case.lang].format(id=key["id"])
        assert wait_until(page, "(document.querySelector(%r) || {}).textContent === %r" % (".user-panel[data-name='operator'] .user-key-what", what), 5), \
            f"shown under its words: {panel.locator('.user-key-what').text_content()!r}"
        secret = panel.locator(".user-key").inner_text().strip()
        assert panel.locator(".user-key-box").is_visible() and secret and secret != key["token"], "the new secret shown"
        assert wait_until(page, FOCUSED % dots, 3), "the focus back on ⋯ once it is taken"
        copies(page, ".user-panel[data-name='operator'] .user-key", secret, KEY_COPY[case.lang])
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % NEW_SECRET_MADE[case.lang].format(id=key["id"]), 5), \
            f"the users' line: {page.locator('#users-msg').text_content()}"
        assert len(posts) == 1, f"one POST: {posts}"
        assert row.locator(".token-label").inner_text() == prefix + "phone", "the row keeps its id and label"
        assert wait_until(page, "![...document.querySelectorAll(%r)].some((li) => li.textContent.includes(%r))" % (f"{rows} li", session_label), 5), \
            "the key's session is listed no more"
        assert panel.locator(f".user-tokens li[data-id='{heir['id']}']").count() == 1, "the key made with the key stays"

        # the old secret refused, not counted; the new one lets in
        assert status_with(key["token"]) == 401, "the old secret is refused"
        assert not address_failures(), "and counts toward no lockout"
        me = api_call("GET", "api/v1/me", token=secret)
        assert me["token"]["id"] == key["id"], f"the new secret is the same key's: {me['token']}"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_an_address_removed_stays_removed_though_the_read_after_it_fails(page, case, watch):
    """An address taken off a key's Only from and the read of the users that
    follows refused (503): the row and Change\u2026 show the list as saved,
    and the next change, adding an address, does not bring the removed one
    back. The page holds a session of the owner's, its password just entered
    (fresh_session)."""
    prefix = f"ui-test-fromunread-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "a", "allowed_from": ["192.0.2.1", "192.0.2.2"]})
    stored = lambda: next(tk for tk in api_call("GET", "api/v1/users/operator/tokens") if tk["id"] == key["id"])["allowed_from"]
    words = "the users are not to be read now"
    path = "**/api/v1/users"
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = panel.locator(f".user-tokens li[data-id='{key['id']}']")
        choose_dots(row, ".change-key")
        field = row.locator("input[name=allowed_from]")
        save = row.locator("form.token-change button[type=submit]")
        field.fill("192.0.2.1")
        refused = refuse_the_read(page, watch, path, "/api/v1/users", words)
        save.click()
        assert wait_held(page, refused), "the users are read again after the change"
        assert_saved_but_not_read(page, "users-msg", page.evaluate("(i) => t('users.keyChanged', {id: i})", key["id"]), words)
        row.locator("form.token-change").wait_for(state="hidden")
        assert row.locator(".token-from-line").inner_text() == page_text(page, "users.keyOnlyFrom", list="192.0.2.1/32"), "the row as saved"
        page.unroute(path)
        choose_dots(row, ".change-key")
        assert field.input_value() == "192.0.2.1/32", "Change\u2026 shows the list as saved"
        field.fill(field.input_value() + ", 192.0.2.3")
        save.click()
        row.locator("form.token-change").wait_for(state="hidden")
        assert stored() == ["192.0.2.1/32", "192.0.2.3/32"], "the removed address stays removed"
    finally:
        page.unroute(path)
        revoke_keys(prefix)
    show_view(page, "tiles")


NO_ANSWER = {"en": "no answer from the server; it may have been done all the same",
             "de": "keine Antwort vom Server; es wurde vielleicht trotzdem ausgeführt"}


@pytest.mark.clock
def test_revoke_ends_after_the_limit(page, case, watch):
    """A Revoke the server never answers, as over a link that stalls (AP
    MobileApp, F32, D82-A): its question's Yes turns until the page's limit
    of about 20 seconds, Playwright's clock run forward to it, and then no
    longer, the users' line saying that no answer came and that it may
    have been done all the same. The routes that wait longer by design
    have limits a little above the server's own (waitOf)."""
    limits = page.evaluate("""() => [
      ["PUT", "api/v1/cubes/KEQ0000100/devices/0a0101"], ["DELETE", "api/v1/cubes/KEQ0000100/devices/0a0101"],
      ["PUT", "api/v1/cubes/KEQ0000100/rooms/1/config"], ["PUT", "api/v1/cubes/KEQ0000100/rooms/1/program"],
      ["PUT", "api/v1/cubes/KEQ0000100/rooms/1/setpoint"], ["POST", "api/v1/cubes"],
      ["POST", "api/v1/cubes/KEQ0000100/rooms/1/repair/reset?plan=1"], ["POST", "api/v1/cubes/KEQ0000100/repair/reset?plan=1"],
      ["POST", "api/v1/events/ticket"], ["POST", "api/v1/cubes/KEQ0000100/events/ticket"], ["POST", "api/v1/cubes/discover"],
      ["GET", "api/v1/update?refresh=1"], ["POST", "api/v1/update"], ["GET", "api/v1/integrations/found?refresh=1"],
      ["POST", "api/v1/login/oidc/finish"], ["GET", "api/v1/cubes"], ["GET", "api/v1/cubes/KEQ0000100/rooms?devices=all"],
      ["DELETE", "api/v1/users/operator/tokens/3"],
      ["PUT", "api/v1/apartments/a1/rooms/r1/setpoint"], ["PUT", "api/v1/apartments/a1/rooms/r1/config"],
      ["PUT", "api/v1/apartments/a1/rooms/r1/program"], ["PUT", "api/v1/apartments/a1/devices/d1/lock"],
      ["POST", "api/v1/apartments/a1/events/ticket"], ["GET", "api/v1/apartments/a1/rooms?devices=all"],
    ].map(([m, p]) => waitOf(m, p))""")
    assert limits == [330000, 330000, 330000, 330000, 330000, 330000, 630000, 630000, 20000, 20000, 90000, 75000, 75000, 45000, 45000,
                      20000, 20000, 20000, 330000, 330000, 330000, 330000, 20000, 20000], f"the limits: {limits}"
    prefix = f"ui-test-limit-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "key"})
    path = "**/api/v1/users/operator/tokens/%d" % key["id"]
    held, sent = [], []
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = f".user-panel[data-name='operator'] .user-tokens li[data-id='{key['id']}']"
        button, yes = row + " .revoke-token", row + " .confirm-box .confirm-yes"
        page.locator(row).wait_for()
        hold(page, path, "DELETE", held, sent)
        choose_dots(page.locator(row), ".revoke-token")
        page.locator(yes).click()
        assert wait_held(page, held), "the revoke is sent"
        assert_busy(page, yes, "the question's Revoke")
        assert page.locator(button).is_disabled(), "the row's Revoke off meanwhile"
        page.clock.run_for(19_000)
        assert_busy(page, yes, "the question's Revoke before the limit")
        page.clock.run_for(2_000)
        assert wait_until(page, "!document.querySelector(%r)" % (row + " .confirm-box"), 5), "the question gone after the limit"
        assert not page.locator(button).is_disabled(), "and Revoke on again"
        line = page.locator("#users-msg")
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % NO_ANSWER[case.lang], 5), \
            f"the users' line says why: {line.text_content()}"
    finally:
        unhold(page, path, held)
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_an_unchanged_end_date_is_not_sent(page, case, after_pages):
    """A user with an end date whose display name alone changes is saved
    without the end date: the form's minute and the server's time with
    its seconds and offset are the same end; Save is off while nothing
    differs, so nothing is sent. The test makes the guest and removes it."""
    name = f"end-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "guest", "password": "end-pass", "expires_at": "2099-01-02T10:20:30+01:00"})
    puts = []
    page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and r.url.endswith("/users/" + name) else None)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("> summary").click()
        save = panel.locator("form button[type=submit]")
        assert save.is_disabled(), "Save is off while nothing differs from the user"
        panel.locator("input[name=display_name]").fill("Guest")
        assert save.is_enabled(), "a change turns Save on"
        panel.locator("input[name=display_name]").fill("")
        assert save.is_disabled(), "Save is off again once the change is undone"
        page.wait_for_timeout(300)
        assert not puts, f"nothing is sent without a change: {puts}"
        panel.locator("input[name=display_name]").fill("Guest with an end")
        save.click()
        assert wait_until(page, "document.querySelector(\".user-panel[data-name='%s'] .panel-name\").textContent === 'Guest with an end'" % name, 5), \
            "the display name is saved"
        assert puts == [{"display_name": "Guest with an end"}], f"the display name alone is sent: {puts}"
    finally:
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def test_a_double_click_on_yes_removes_once(page, case, after_pages):
    """Remove asks first, and a double click on its Yes sends one
    DELETE: Yes is off while the removal runs, so the message says the
    user is removed, not that a second DELETE found nobody. The test
    makes the user."""
    name = f"rm-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "rm-password"})
    deletes = []
    page.on("request", lambda r: deletes.append(r.url) if r.method == "DELETE" and r.url.endswith("/users/" + name) else None)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("> summary").click()
        choose_dots(panel, ".remove-user", own=True)
        box = panel.locator(".confirm-box")
        assert box.is_visible() and dots_button(panel, own=True).is_visible(), "Remove asks, its ⋯ staying"
        box.locator(".confirm-no").click()
        assert panel.locator(".confirm-box").count() == 0 and \
            has_focus(page, ".user-panel[data-name='%s'] > summary > details.dots > summary" % name, 3), \
            "Cancel takes the question back and the focus to ⋯"
        choose_dots(panel, ".remove-user", own=True)
        panel.locator(".confirm-box .confirm-yes").dblclick()
        assert wait_until(page, "!document.querySelector(\".user-panel[data-name='%s']\")" % name, 5), "the user is removed"
        page.wait_for_timeout(300)
        assert len(deletes) == 1, f"one DELETE for a double click: {len(deletes)}"
        assert "ok" in page.locator("#users-msg").get_attribute("class"), "the message says it worked"
        assert wait_until(page, "!!document.activeElement && document.activeElement.classList.contains('user-menu-sum')", 5), \
            "the focus handed on to another user's ⋯"
    finally:
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def test_a_refused_removal_says_the_servers_words(page, case, watch, after_pages):
    """A removal the server refuses (409) says the refusal in the users'
    line, in the page's language from its code (AP ErrorCodes), as a
    failure, and the user's panel stays, the question gone: here the words for the user that holds the settings file's key
    (AP MobileApp v1.4, D89-A). The test makes the user and answers its
    DELETE itself, with the server's body, so that nothing is removed and
    the suite's own owner, which holds that key, is never asked for; the
    server's refusal is TestSettingsFileKeyHolder's and
    TestUserRefusalCodes'."""
    name = f"held-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "kept-pass"})
    words = f"user {name} holds the settings file's MASSIMO_API_TOKEN: change or remove it in the settings file first"
    path = "**/api/v1/users/" + name
    deletes = []

    def refuse(route):
        if route.request.method == "DELETE":
            deletes.append(route.request.url)
            route.fulfill(status=409, content_type="application/json",
                          body=json.dumps({"error": words, "code": "user_holds_settings_key", "params": {"user": name}}))
        else:
            route.continue_()

    watch.expected.append(("/api/v1/users/" + name, 409))
    safe_route(page, path, refuse)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("> summary").click()
        choose_dots(panel, ".remove-user", own=True)
        panel.locator(".confirm-box .confirm-yes").click()
        line = page.locator("#users-msg")
        said = page.evaluate("(n) => t('err.user_holds_settings_key', { user: n })", name)
        assert said != words, "the page's own text, not the server's English"
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % said, 5), \
            f"the users' line says the refusal: {line.text_content()}"
        assert line.text_content() == f"{name}: {said}", f"after the user's name, as the page's other failures: {line.text_content()}"
        assert "bad" in line.get_attribute("class").split(), "as a failure"
        assert len(deletes) == 1, f"one DELETE: {deletes}"
        assert panel.count() == 1 and panel.locator(".confirm-box").count() == 0 and dots_button(panel, own=True).is_visible(), \
            "the user's panel stays, with its ⋯ and no question"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the long words"
    finally:
        page.unroute(path)
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def test_a_user_saved_is_not_failed_by_the_read_after_it(page, case, watch, after_pages):
    """A user's display name saved and the read of the users that follows
    refused (503): the line says saved and why the list cannot be loaded,
    as a success, and the form is left as after a save, Save off. The
    test makes the user; the server takes the save."""
    name = f"kept-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "viewer-pass"})
    words = "the users are not to be read now"
    path = "**/api/v1/users"
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("> summary").click()
        panel.locator("input[name=display_name]").fill("Kept")
        save = panel.locator("form button[type=submit]")
        assert save.is_enabled(), "a change turns Save on"
        refused = refuse_the_read(page, watch, path, "/api/v1/users", words)
        save.click()
        assert wait_held(page, refused), "the users are read again after the save"
        saved = page.evaluate("(n) => t('users.saved', {name: n})", name)
        assert_saved_but_not_read(page, "users-msg", saved, words)
        assert wait_until(page, "document.querySelector(\".user-panel[data-name='%s'] form button[type=submit]\").disabled" % name, 5), \
            "Save is off, as after a save"
        assert panel.locator("input[name=display_name]").input_value() == "Kept", "the field keeps what was saved"
        got = [u for u in api_call("GET", "api/v1/users") if u["name"] == name]
        assert got and got[0]["display_name"] == "Kept", f"the server took the save: {got}"
    finally:
        page.unroute(path)
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def assert_key_shown(box, page):
    """The box of the key just made is in sight, with the key in it and the
    focus on its Copy, the fold New API key closed."""
    assert box.locator(".user-key-box").is_visible(), "the key's box is shown"
    assert len(box.locator(".user-key").inner_text().strip()) > 20, "with the key in it"
    assert box.locator("input[name=label]").input_value() == "", "and the label's field empty"
    assert wait_until(page, "!!document.activeElement && document.activeElement.classList.contains('user-key')", 5), "the focus on the key's Copy"
    assert not box.locator(".key-new").evaluate("(d) => d.open"), "the fold closed"


def test_a_key_made_is_shown_though_the_users_read_fails(page, case, watch, after_pages):
    """A key made in a user's panel and in My profile, the read of the
    users that follows refused (503): no read of the keys follows then,
    and the key is shown all the same, as the line says. The test makes
    the user and revokes the owner's key."""
    name = f"keyed-{case.width}-{case.lang}"
    prefix = f"ui-test-unread-{case.width}-{case.lang}"
    me = None
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "viewer-pass"})
    words = "the users are not to be read now"
    path = "**/api/v1/users"
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("> summary").click()
        open_fold(page, ".user-panel[data-name='%s'] .key-new" % name)
        panel.locator("input[name=label]").fill(prefix)
        refused = refuse_the_read(page, watch, path, "/api/v1/users", words)
        panel.locator(".create-key").click()
        assert wait_held(page, refused), "the users are read again after the key"
        created = page.evaluate("(l) => t('users.keyCreated', {label: l})", prefix)
        assert_saved_but_not_read(page, "users-msg", created, words)
        assert_key_shown(panel, page)
        page.unroute(path)

        show_view(page, "profile")
        me = page.evaluate("state.me.user.name")
        own = page.locator("#profile-tokens")
        open_fold(page, "#profile-tokens .key-new")
        own.locator("input[name=label]").fill(prefix)
        refused = refuse_the_read(page, watch, path, "/api/v1/users", words)
        own.locator(".create-key").click()
        assert wait_held(page, refused), "the users are read again after the own key"
        assert_saved_but_not_read(page, "profile-msg", created, words)
        assert_key_shown(own, page)
    finally:
        page.unroute(path)
        if me:
            for tk in api_call("GET", f"api/v1/users/{me}/tokens") or []:
                if tk.get("label") == prefix:
                    api_call("DELETE", f"api/v1/users/{me}/tokens/{tk['id']}")
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def test_a_second_key_made_stays_shown(page, case, after_pages):
    """Two keys made quickly, the reads held: the first key's read of the
    keys answers only after the second is made, and the second stays shown
    once its own read has answered too. The test makes the user."""
    name = f"twice-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "viewer-pass"})
    tokens, users = f"**/api/v1/users/{name}/tokens", "**/api/v1/users"
    key_reads, user_reads = [], []
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("> summary").click()
        assert wait_until(page, "!!document.querySelector(\".user-panel[data-name='%s'] .user-tokens li\")" % name, 5), \
            "the keys are read"
        fold = ".user-panel[data-name='%s'] .key-new" % name
        label, box, key = panel.locator("input[name=label]"), panel.locator(".user-key-box"), panel.locator(".user-key")
        open_fold(page, fold)
        hold(page, tokens, "GET", key_reads, [])
        label.fill("first")
        panel.locator(".create-key").click()
        assert wait_held(page, key_reads), "the keys are read after the first key, and the read is held"
        box.wait_for()
        first = key.inner_text()
        hold(page, users, "GET", user_reads, [])
        open_fold(page, fold)
        label.fill("second")
        panel.locator(".create-key").click()
        assert wait_held(page, user_reads), "the users are read after the second key, and the read is held"
        key_reads[0].continue_()
        shows_second = "(() => { const k = document.querySelector(\".user-panel[data-name='%s'] .user-key\").textContent; " \
            "return !!k && k !== %s; })()" % (name, json.dumps(first))
        assert wait_until(page, shows_second, 5), "the first key's read shows the second key"
        second = key.inner_text()
        user_reads[0].continue_()
        assert wait_held(page, key_reads, n=2), "the keys are read after the second key"
        with page.expect_response(lambda r: r.request.method == "GET" and r.url.endswith(f"/users/{name}/tokens")):
            key_reads[1].continue_()
        frames(page)
        assert box.is_visible() and key.inner_text() == second, "the second key stays shown"
    finally:
        unhold(page, tokens, key_reads)
        unhold(page, users, user_reads)
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def test_an_own_name_saved_is_not_failed_by_the_read_after_it(page, case, watch):
    """The own display name saved in My profile and the read of the own
    user that follows refused (503): the line says saved and why it could
    not be read, and the field keeps what was saved. The test puts the
    name back."""
    show_view(page, "profile")
    field = page.locator("#profile-name input[name=display_name]")
    field.wait_for()
    me = page.evaluate("state.me.user.name")
    old = page.evaluate("state.me.user.display_name || ''")
    words = "the own user is not to be read now"
    path = "**/api/v1/me/profile"  # the own account's path (shared/account.ts accountPath)
    try:
        field.fill(f"Own {case.width} {case.lang}")
        refused = refuse_the_read(page, watch, path, "/api/v1/me/profile", words)
        page.locator("#profile-name button[type=submit]").click()
        assert wait_held(page, refused), "the own user is read again after the save"
        assert_saved_but_not_read(page, "profile-msg", page.evaluate("(n) => t('users.saved', {name: n})", me), words)
        assert field.input_value() == f"Own {case.width} {case.lang}", "the field keeps what was saved"
    finally:
        page.unroute(path)
        api_call("PUT", "api/v1/users/" + me, {"display_name": old})
    show_view(page, "tiles")


def test_a_role_saved_is_not_undone_by_the_next_save(page, case, watch):
    """A role's capability taken away with the read of the roles that
    follows refused (503): the switch stays off, so that the next save,
    which sends the whole set, does not give the capability back; then the
    role disabled with the read refused again: its ⋯ offers Enable.
    The test makes the role."""
    key = f"caps-{case.width}-{case.lang}"
    remove = lambda: undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key))
    remove()
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read", "setpoint", "lock"]})
    stored = lambda: next(r for r in api_call("GET", "api/v1/roles")["roles"] if r["key"] == key)
    words = "the roles are not to be read now"
    path = "**/api/v1/roles"
    try:
        show_view(page, "system")
        panel = page.locator(".role-panel[data-key='%s']" % key)
        panel.wait_for()
        panel.locator("> summary").click()
        open_fold(page, ".role-panel[data-key='%s'] .role-caps-fold" % key)
        save = panel.locator("form button[type=submit]")
        capability_switch(page, panel, "lock").click()
        refused = refuse_the_read(page, watch, path, "/api/v1/roles", words, times=1)
        save.click()
        assert wait_held(page, refused), "the roles are read again after the save"
        saved = page.evaluate("(k) => t('roles.saved', {role: k})", key)
        assert_saved_but_not_read(page, "roles-msg", saved, words)
        assert not capability_switch(page, panel, "lock").locator("input").is_checked(), "the capability taken away stays off"
        capability_switch(page, panel, "setpoint").click()
        with page.expect_response(lambda r: r.request.method == "GET" and r.url.endswith("/api/v1/roles")):
            save.click()
        assert stored()["capabilities"] == ["read"], f"both are taken away: {stored()['capabilities']}"
        page.unroute(path)
        refused = refuse_the_read(page, watch, path, "/api/v1/roles", words, times=1)
        choose_dots(panel, ".disable-role", own=True)
        assert wait_held(page, refused), "the roles are read again after the disabling"
        assert wait_until(page, "document.querySelector(\".role-panel[data-key='%s'] .disable-role\").textContent === t('roles.enable')" % key, 5), \
            "⋯ offers Enable"
    finally:
        page.unroute(path)
        remove()
    show_view(page, "tiles")


def test_a_removal_closes_its_question_though_the_read_after_it_fails(page, case, watch, after_pages):
    """A user removed and the read of the users that follows refused
    (503): the panel stays with the list not read again, its question
    closed and the focus back on ⋯, and the line says removed and
    why the list cannot be loaded, as a success. The test makes the user;
    the server takes the removal."""
    name = f"gone-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "viewer-pass"})
    words = "the users are not to be read now"
    path = "**/api/v1/users"
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("> summary").click()
        choose_dots(panel, ".remove-user", own=True)
        refused = refuse_the_read(page, watch, path, "/api/v1/users", words)
        panel.locator(".confirm-box .confirm-yes").click()
        assert wait_held(page, refused), "the users are read again after the removal"
        removed = page.evaluate("(n) => t('users.removed', {name: n})", name)
        assert_saved_but_not_read(page, "users-msg", removed, words)
        assert wait_until(page, "!document.querySelector(\".user-panel[data-name='%s'] .confirm-box\")" % name, 5), \
            "the question is closed"
        assert wait_until(page, "document.activeElement === document.querySelector(\".user-panel[data-name='%s'] > summary .dots > summary\")" % name, 5), \
            "the focus back on ⋯"
        assert not [u for u in api_call("GET", "api/v1/users") if u["name"] == name], "the server removed the user"
    finally:
        page.unroute(path)
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_role_created_is_not_failed_by_the_read_after_it(page, case, watch):
    """A role created and the read of the roles that follows refused
    (503): the line says created and why the list cannot be loaded, as a
    success, and the form that adds one closes. The server takes the
    creation; the test removes the role. The page holds a session of the
    owner's, its password just entered (fresh_session), so that nothing is
    asked (AP KeyLife v1.3, Block 9)."""
    key = f"kept-{case.width}-{case.lang}"
    remove = lambda: undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key))
    remove()
    words = "the roles are not to be read now"
    path = "**/api/v1/roles"
    try:
        show_view(page, "system")
        card_dots(page, "sys-roles", "#role-add")
        form = page.locator("#role-new form")
        form.locator("input[name=key]").fill(key)
        refused = refuse_the_read(page, watch, path, "/api/v1/roles", words)
        form.locator("button[type=submit]").click()
        assert wait_held(page, refused), "the roles are read again after the creation"
        created = page.evaluate("(k) => t('roles.created', {role: k})", key)
        assert_saved_but_not_read(page, "roles-msg", created, words)
        assert wait_until(page, "!document.querySelector('#role-new form')", 5), "the form closes, as after a creation"
        assert any(r["key"] == key for r in api_call("GET", "api/v1/roles")["roles"]), "the server has the role"
    finally:
        page.unroute(path)
        remove()
    show_view(page, "tiles")


def code_with_the_change(page, watch, path, answer):
    """A PUT of path stubbed as a change that makes its caller need a second
    factor: refused until the one-time code is chosen (2fa_choose_first),
    then answered with answer and the code, as withOwnCode builds it
    (server/second_affected.go). The read of the own user after it is the
    server's."""
    def stub(route):
        if route.request.method != "PUT":
            route.fallback()
        elif "own_code=1" not in route.request.url:
            route.fulfill(status=409, content_type="application/json",
                          body=json.dumps({"error": "choose first", "code": "2fa_choose_first"}))
        else:
            route.fulfill(status=200, content_type="application/json",
                          body=json.dumps(dict(answer, setup_code=OWN_CODE, setup_code_expires_at="2099-01-01T00:00:00Z")))

    watch.expected.append((path.strip("*"), 409))
    safe_route(page, path, stub)


# The one-time code a stubbed change answers with.
OWN_CODE = "abcde-fghij"


def take_own_code(page):
    """"Later, with a code" chosen, and the code shown once and kept."""
    page.locator("dialog.unlock-ask[open] .unlock-later").click()
    assert new_code_shown(page) == OWN_CODE, "the code is shown to whoever made the change"
    page.locator("dialog.unlock-ask[open]").wait_for(state="detached")


@pytest.mark.fresh_session
def test_a_code_of_ones_own_is_not_kept_with_the_entry(page, case, watch, after_pages):
    """A user, a role and a capability each changed with a one-time code for
    whoever makes the change, the read that follows refused (503): the code
    is shown once, the change is in the list, and no entry the parts are
    drawn from holds the code, nor, for a role or a capability, its end; a
    user's entry has the end, as the list gives it. The writes are stubbed,
    and the server changes nothing of them. The test makes the user and the
    role."""
    name, key = f"own-{case.width}-{case.lang}", f"own{case.width}{case.lang}"
    remove_user(name)
    remove_role(key)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "viewer-pass"})
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read"]})
    user = next(u for u in api_call("GET", "api/v1/users") if u["name"] == name)
    got = api_call("GET", "api/v1/roles")
    role = next(r for r in got["roles"] if r["key"] == key)
    cap = next(c for c in got["capabilities"] if c["key"] == "lock")
    words = "not to be read now"
    users, roles = "**/api/v1/users", "**/api/v1/roles"
    ends = lambda: [n for n, _ in drawn_from(page, "setup_code_expires_at")]
    try:
        show_view(page, "system")
        code_with_the_change(page, watch, f"**/api/v1/users/{name}*", dict(user, display_name="Coded", ended=[], end_failed=True))
        code_with_the_change(page, watch, f"**/api/v1/roles/{key}*", dict(role, name="Coded"))
        code_with_the_change(page, watch, "**/api/v1/capabilities/lock/second-factor*", dict(cap, second_factor=True))
        code_with_the_change(page, watch, "**/api/v1/capabilities/lock*", dict(cap, second_factor=True, disabled=True))

        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("> summary").click()
        panel.locator("input[name=display_name]").fill("Coded")
        refused = refuse_the_read(page, watch, users, "/api/v1/users", words)
        panel.locator("form.user-form button[type=submit]").click()
        take_own_code(page)
        assert wait_held(page, refused), "the users are read again after the save"
        assert_saved_but_not_read(page, "users-msg", page.evaluate("(n) => t('users.saved', {name: n})", name), words)
        assert name in ends(), f"the user's code's end is in the entry: {ends()}"
        assert not drawn_from(page, "setup_code"), "no entry holds the code"
        assert not drawn_from(page, "ended") and not drawn_from(page, "end_failed"), "nor what ending the sessions left"
        page.unroute(users)

        panel = page.locator(".role-panel[data-key='%s']" % key)
        panel.locator("> summary").click()
        panel.locator("input[name=name]").fill("Coded")
        refused = refuse_the_read(page, watch, roles, "/api/v1/roles", words)
        panel.locator("form.role-form button[type=submit]").click()
        take_own_code(page)
        assert wait_held(page, refused), "the roles are read again after the save"
        assert wait_until(page, "document.querySelector(\".role-panel[data-key='%s'] > summary .panel-name\").textContent === 'Coded'" % key, 5), \
            "the role saved is in the list"
        assert not drawn_from(page, "setup_code") and key not in ends(), f"no entry holds the code or its end: {ends()}"

        for switch in ("cap-needs", "cap-on"):
            before = len(refused)
            page.locator(f"#caps-list .cap-row[data-key='lock'] .{switch} .slider, #caps-list .cap-row[data-key='lock'] .switch.{switch} .slider").first.click()
            take_own_code(page)
            assert wait_held(page, refused, n=before + 1), f"the roles are read again after {switch}"
            assert not drawn_from(page, "setup_code") and "lock" not in ends(), f"no capability holds the code or its end: {ends()}"
        assert ["lock", True] in drawn_from(page, "disabled"), "the capability as the write answered it"
    finally:
        page.unroute(users)
        page.unroute(roles)
        after_pages(lambda: remove_user(name), lambda: remove_role(key))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_cancelled_confirmation_stores_and_says_nothing(page, case, watch, after_pages):
    """Enable of a disabled role, refused with those it would affect
    (2fa_affects, stubbed), and Cancel: no line says anything, the role
    stays disabled in the list, and the change was not sent again. The test
    makes the role."""
    key = f"off{case.width}{case.lang}"
    remove_role(key)
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read"]})
    api_call("PUT", f"api/v1/roles/{key}/disabled", {"disabled": True})
    path, puts = f"**/api/v1/roles/{key}/disabled*", []

    def refuse(route):
        puts.append(route.request.url)
        route.fulfill(status=409, content_type="application/json", body=json.dumps(
            {"error": "needs a factor", "code": "2fa_affects", "others": 0, "affected": [{"name": "stub-user", "display": "Stub User"}]}))

    watch.expected.append((f"/roles/{key}/disabled", 409))
    safe_route(page, path, refuse)
    try:
        show_view(page, "system")
        panel = page.locator(".role-panel[data-key='%s']" % key)
        panel.wait_for()
        choose_dots(panel, ".disable-role", own=True)
        panel.locator(".affected-ask .confirm-no").click()
        panel.locator(".affected-ask").wait_for(state="detached")
        assert wait_until(page, "!document.querySelector(\".role-panel[data-key='%s'] > summary .dots.busy\")" % key, 5), "⋯ is at rest"
        frames(page)
        assert page.locator("#roles-msg").text_content() == "", "nothing is said"
        assert [key, True] in drawn_from(page, "disabled"), "the role stays disabled in the list"
        assert len(puts) == 1, f"not sent again: {puts}"
    finally:
        page.unroute(path)
        after_pages(lambda: remove_role(key))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_new_secret_is_shown_though_the_users_read_fails(page, case, watch):
    """A key's new secret and the read of the users that follows refused
    (503): no read of the keys follows then, and the secret, shown once, is
    shown all the same under its words; it is the key's. The test makes the
    key and revokes it."""
    prefix = f"ui-test-rekeyfail-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "phone"})
    words = "the users are not to be read now"
    path = "**/api/v1/users"
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='operator']")
        panel.wait_for()
        panel.locator("> summary").click()
        row = panel.locator(f".user-tokens li[data-id='{key['id']}']")
        row.wait_for()
        choose_dots(row, ".new-secret")
        box = row.locator(".confirm-box")
        box.wait_for()
        refused = refuse_the_read(page, watch, path, "/api/v1/users", words)
        box.locator(".confirm-yes").click()
        assert wait_held(page, refused), "the users are read again after the new secret"
        assert_saved_but_not_read(page, "users-msg", NEW_SECRET_MADE[case.lang].format(id=key["id"]), words)
        what = NEW_SECRET_SHOWN[case.lang].format(id=key["id"])
        sel = json.dumps(".user-panel[data-name='operator'] .user-key-what")
        assert wait_until(page, f"document.querySelector({sel}).textContent === {json.dumps(what)}", 5), \
            f"shown under its words: {panel.locator('.user-key-what').text_content()!r}"
        secret = panel.locator(".user-key").inner_text().strip()
        assert panel.locator(".user-key-box").is_visible() and secret and secret != key["token"], "the new secret shown"
        assert api_call("GET", "api/v1/me", token=secret)["token"]["id"] == key["id"], "the secret shown is the key's new one"
    finally:
        page.unroute(path)
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_factor_reset_leaves_the_list_though_the_read_fails(page, case, watch, after_pages):
    """A user's second factor reset and the read of the users that follows
    refused (503): the entry is as the list would give it, without the
    factor and with the end of the code just shown, never the code, so that
    ⋯ offers no second reset and Prepare 2FA… asks before it replaces that
    code; the focus is on ⋯ once the code is kept. The test makes the user."""
    name = f"unreset-{case.width}-{case.lang}"
    factor_user(name)
    words = "the users are not to be read now"
    path = "**/api/v1/users"
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        choose_dots(panel, ".reset-second", own=True)
        refused = refuse_the_read(page, watch, path, "/api/v1/users", words)
        panel.locator(".confirm-box .confirm-yes").click()
        new_code_shown(page)
        assert wait_held(page, refused), "the users are read again after the reset"
        assert_saved_but_not_read(page, "users-msg", page.evaluate("(n) => t('users.secondReset', {name: n})", name), words)
        assert wait_until(page, "!document.querySelector(\".user-panel[data-name='%s'] .reset-second\")" % name, 5), \
            "no second reset offered"
        assert [name, False] in drawn_from(page, "second_factor"), "the entry without the factor"
        assert_focus_on_dots(page, name)
        assert_code_in_the_entry(page, name)
        assert_replacing_asked(page, panel, name)
    finally:
        page.unroute(path)
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def assert_focus_on_dots(page, name):
    """The focus is on ⋯ of the user name's panel."""
    assert has_focus(page, f".user-panel[data-name='{name}'] > summary > details.dots > summary", 5), \
        f"the focus on ⋯: {page.evaluate('document.activeElement && document.activeElement.outerHTML.slice(0, 120)')}"


def assert_code_in_the_entry(page, name):
    """The entry of the user name has its OTP badge and the code's end as
    the server has it, and no code."""
    end = next(u for u in api_call("GET", "api/v1/users") if u["name"] == name)["setup_code_expires_at"]
    assert wait_until(page, "!!document.querySelector(\".user-panel[data-name='%s'] summary .flag.warn\")" % name, 5), "the OTP badge"
    assert [name, end] in drawn_from(page, "setup_code_expires_at"), "the code's end in the entry"
    assert not [n for n, _ in drawn_from(page, "setup_code") if n == name], "no code in the entry"


def assert_replacing_asked(page, panel, name):
    """Prepare 2FA… asks before it replaces the good code; answered no."""
    choose_dots(panel, ".make-code", own=True)
    text = panel.locator(".confirm-box .confirm-text")
    assert text.inner_text() == page.evaluate("(n) => t('users.replaceCodeConfirm', {name: n})", name), "asked before it is replaced"
    panel.locator(".confirm-box .confirm-no").click()
    panel.locator(".confirm-box").wait_for(state="detached")


@pytest.mark.fresh_session
def test_a_code_made_is_in_the_entry_though_the_read_fails(page, case, watch, after_pages):
    """A one-time code made for a user, first with Prepare 2FA…, then in
    place of its password with Reset password…, the read of the users that
    follows refused (503) each time: the entry has the new code's end, never
    the code, so that the next Prepare 2FA… asks first, and no password once
    the code has taken its place. The test makes the user."""
    name = f"codeunread-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "viewer-pass"})
    words = "the users are not to be read now"
    path = "**/api/v1/users"
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        said = page.evaluate("(n) => t('users.codeMade', {name: n})", name)

        refused = refuse_the_read(page, watch, path, "/api/v1/users", words)
        choose_dots(panel, ".make-code", own=True)
        new_code_shown(page)
        assert wait_held(page, refused), "the users are read again after the code"
        assert_saved_but_not_read(page, "users-msg", said, words)
        assert_code_in_the_entry(page, name)
        assert [name, True] in drawn_from(page, "has_password"), "the password stays"
        assert_replacing_asked(page, panel, name)
        page.unroute(path)

        choose_dots(panel, ".reset-password", own=True)
        page.locator(f"#user-{name}-how").select_option("code")
        refused = refuse_the_read(page, watch, path, "/api/v1/users", words)
        panel.locator("form.reset-password button[type=submit]").click()
        new_code_shown(page)
        assert wait_held(page, refused), "the users are read again after the code in the password's place"
        assert_saved_but_not_read(page, "users-msg", said, words)
        panel.locator("form.reset-password").wait_for(state="hidden")
        assert [name, False] in drawn_from(page, "has_password"), "no password in the entry"
        assert_code_in_the_entry(page, name)
    finally:
        page.unroute(path)
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_create_is_busy_until_answered(page, case, after_pages):
    """Create is off with a spinner from its click until the server
    answers, so that a second click or Enter sends nothing: on the Pi 1
    the hashing took 4.6 s and a second click was refused as "user
    exists". The test holds the POST, then lets it go. The page holds a
    session of the owner's, its password just entered (fresh_session), so
    that nothing is asked (AP KeyLife v1.3, Block 10)."""
    name = f"busy-{case.width}-{case.lang}"
    remove_user(name)
    held, posts = [], []
    hold(page, "**/api/v1/users", "POST", held, posts)
    try:
        show_view(page, "system")
        open_add_user(page)
        form = page.locator("#user-new form")
        form.locator("input[name=name]").fill(name)
        fill_pair(page, "user-new-password", "slow-pass-1")
        form.locator("button[type=submit]").click()
        assert wait_held(page, held), "the POST is sent"
        assert_busy(page, "#user-new button[type=submit]", "Create")
        form.locator("button[type=submit]").click(force=True)
        form.locator("input[name=name]").press("Enter")
        page.wait_for_timeout(300)
        assert len(posts) == 1, f"one POST while the first is unanswered: {len(posts)}"
        for route in held:
            route.continue_()
        assert wait_until(page, "!document.querySelector('#user-new form') && document.getElementById('users-msg').classList.contains('ok')", 5), \
            "the user is created and the form closed"
        assert page.locator(".user-panel[data-name='%s']" % name).count() == 1, "the user is listed once"
        assert len(posts) == 1, f"one POST in all: {len(posts)}"
    finally:
        unhold(page, "**/api/v1/users", held)
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def test_a_user_added_with_a_password_is_asked(page, case, watch, after_pages):
    """With the suite's key, a user added with a password in System
    settings → Users' form is a new way in, which the server asks the
    owner's password for (AP KeyLife v1.3, Block 10): Create opens the
    page's dialog, naming the owner; the password given, the POST is sent
    once more, that one alone with the proof, and the user is created with
    its password, the form closed. The test removes the user."""
    name = f"asked-{case.width}-{case.lang}"
    remove_user(name)
    watch.expected.append(("/api/v1/users", 403))  # the ask is the test's
    posts = proofs_of(page, "/api/v1/users", "POST")
    try:
        show_view(page, "system")
        open_add_user(page)
        form = page.locator("#user-new form")
        form.locator("input[name=name]").fill(name)
        fill_pair(page, "user-new-password", "qzvtrwkp-41")
        form.locator("button[type=submit]").click()
        answer_ask(page, "owner", OWNER_PASSWORD)
        assert wait_until(page, "!document.querySelector('#user-new form') && document.getElementById('users-msg').classList.contains('ok')", 5), \
            "the user is created and the form closed"
        # the record's registration (POST …/register) goes before, without the name
        sent = [proof for body, proof in posts if body and body.get("name") == name]
        assert sent == [False, True], f"the POST sent once more, that one alone with the proof: {sent}"
        user = api_call("GET", "api/v1/users/" + name)
        assert user["name"] == name and user["has_password"], f"the user created with its password: {user}"
    finally:
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def test_role_save_is_off_until_a_change(page, case):
    """A role's Save is off while its name and set are as stored; a
    capability switched turns it on, switched back off again. Nothing
    is sent."""
    show_view(page, "system")
    panel = page.locator(".role-panel[data-key='operator']")
    assert wait_until(page, "!!document.querySelector(\".role-panel[data-key='operator']\")", 5), "the roles are listed"
    panel.locator("> summary").click()
    save = panel.locator("form button[type=submit]")
    assert save.is_disabled(), "Save is off with the role as stored"
    open_fold(page, ".role-panel[data-key='operator'] .role-caps-fold")
    switch = panel.locator(".cap-grid .switch").first
    switch.click()
    assert save.is_enabled(), "a capability switched turns Save on"
    switch.click()
    assert save.is_disabled(), "switched back, nothing differs"
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_restart_held_with_update_or_reboot(page, case):
    """In a role's set, and in a new role's form, restart shows on, off
    and with why while update or reboot is on, since each includes it,
    and free again, as stored, with them off; Save sends the set as
    switched, without what is held alone, and the role is stored so. The
    page holds a session of the owner's, its password just entered
    (fresh_session), so that nothing is asked (AP KeyLife v1.3, Block 10)."""
    key = f"inc{case.width}{case.lang}"
    undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key))
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read"]})
    try:
        show_view(page, "system")
        sel = f".role-panel[data-key='{key}']"
        assert wait_until(page, f"!!document.querySelector(\"{sel}\")", 5), "the role is listed"
        panel = page.locator(sel)
        panel.locator("> summary").click()
        open_fold(page, sel + " .role-caps-fold")
        why = page.evaluate("t('cap.included')")

        def held(form, holder):
            """restart's switch while holder's is on, and once it is off again."""
            restart = form.locator(".cap-grid .switch[title='restart']")
            box = restart.locator("input")
            assert not box.is_checked() and box.is_enabled() and restart.locator(".flag").count() == 0, "restart off and free, as stored"
            form.locator(f".cap-grid .switch[title='{holder}']").click()
            assert box.is_checked() and box.is_disabled(), f"restart on and off with {holder} on"
            assert restart.locator(".flag").inner_text() == why, f"with why: {restart.inner_text()!r}"
            form.locator(f".cap-grid .switch[title='{holder}']").click()
            assert not box.is_checked() and box.is_enabled() and restart.locator(".flag").count() == 0, f"restart free again with {holder} off"

        for holder in ("update", "reboot"):
            held(panel, holder)
        puts = []
        page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and r.url.endswith("/api/v1/roles/" + key) else None)
        panel.locator(".cap-grid .switch[title='update']").click()
        panel.locator("form button[type=submit]").click()
        assert wait_until(page, "document.getElementById('roles-msg').classList.contains('ok')", 5), "the role saved"
        assert [p.get("capabilities") for p in puts] == [["read", "update"]], f"sent {puts}"
        stored = [r for r in api_call("GET", "api/v1/roles")["roles"] if r["key"] == key]
        assert stored and stored[0]["capabilities"] == ["read", "update"], f"stored {stored}"
        restart = panel.locator(".cap-grid .switch[title='restart'] input")
        assert restart.is_checked() and restart.is_disabled(), "the role as saved: restart held with update"

        card_dots(page, "sys-roles", "#role-add")
        form = page.locator("#role-new")
        form.wait_for()
        for holder in ("update", "reboot"):
            held(form, holder)
        form.locator(".form-cancel").click()
    finally:
        undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_guest_role_switch(page, case, after_pages):
    """A role's Guest role switch turns the capabilities a guest may not
    hold off; Save asks first where the role has users, naming how many,
    Cancel sends nothing, and Yes saves the flag with those left out; off
    again it saves unasked by the page, and the new role's form makes a
    guest role. The page holds a session of the owner's, its password just
    entered (fresh_session), so that the server asks nothing."""
    key, name, made = f"gst{case.width}{case.lang}", f"gsu{case.width}{case.lang}", f"gnw{case.width}{case.lang}"
    undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key))
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read", "configure"]})
    api_call("POST", "api/v1/users", {"name": name, "role": key})
    try:
        show_view(page, "system")
        sel = f".role-panel[data-key='{key}']"
        assert wait_until(page, f"!!document.querySelector(\"{sel}\")", 5), "the role is listed"
        panel = page.locator(sel)
        panel.locator("> summary").click()
        open_fold(page, sel + " .role-caps-fold")
        flag = panel.locator(".role-guest input")
        configure = panel.locator(".cap-grid .switch[title^='configure'] input")
        assert not flag.is_checked() and configure.is_checked(), "no guest role, configure on"
        puts = []
        page.on("request", lambda r: puts.append(r.post_data_json) if r.method == "PUT" and r.url.endswith("/api/v1/roles/" + key) else None)
        panel.locator(".role-guest").click()
        assert not configure.is_checked() and configure.is_disabled(), "configure off and unchangeable"
        assert panel.locator(".role-guest-note").inner_text().strip() == page.evaluate("() => t('roles.guestNote')"), "with why"
        panel.locator("form button[type=submit]").click()
        question = page.locator(".confirm-box")
        question.wait_for()
        assert page.evaluate("(n) => tn('roles.guestAsk', 1, { role: n })", key) in question.inner_text(), f"asked: {question.inner_text()!r}"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        question.locator(".confirm-no").click()
        assert question.count() == 0 and puts == [], f"Cancel sends nothing: {puts}"
        panel.locator("form button[type=submit]").click()
        page.locator(".confirm-box .confirm-yes").click()
        assert wait_until(page, "document.getElementById('roles-msg').classList.contains('ok')", 5), "the role saved"
        assert puts == [{"guest": True, "capabilities": ["read"]}], f"sent {puts}"
        stored = [r for r in api_call("GET", "api/v1/roles")["roles"] if r["key"] == key][0]
        assert stored["guest"] and stored["capabilities"] == ["read"], f"stored {stored}"
        assert wait_until(page, f"document.querySelector(\"{sel} form button[type=submit]\").disabled", 5), "Save off as stored"
        puts.clear()
        panel.locator(".role-guest").click()
        panel.locator("form button[type=submit]").click()
        assert wait_until(page, f"!document.querySelector(\"{sel} .role-guest input\").checked && document.querySelector(\"{sel} form button[type=submit]\").disabled", 5), "saved off"
        assert puts == [{"guest": False}] and page.locator(".confirm-box").count() == 0, f"sent unasked {puts}"

        card_dots(page, "sys-roles", "#role-add")
        form = page.locator("#role-new")
        form.wait_for()
        undo(f"the role {made}", lambda: api_call("DELETE", "api/v1/roles/" + made))
        form.locator("#role-new-key").fill(made)
        form.locator(".role-guest").click()
        assert form.locator(".cap-grid .switch[title^='configure'] input").is_disabled(), "a new guest role takes no configure"
        form.locator("button[type=submit]").click()
        assert wait_until(page, f"!!document.querySelector(\".role-panel[data-key='{made}']\")", 5), "the role made"
        assert [r["guest"] for r in api_call("GET", "api/v1/roles")["roles"] if r["key"] == made] == [True], "made a guest role"
    finally:
        after_pages(lambda: remove_user(name))
        for role in (key, made):
            after_pages(lambda role=role: undo(f"the role {role}", lambda: api_call("DELETE", "api/v1/roles/" + role)))
    show_view(page, "tiles")


def test_guest_role_lacks_hint(page, case, after_pages):
    """A role with guests that lacks a capability the built-in guest role
    holds is told so under its switches, by the capability's label, in its
    panel and in a new role's form; with the capability on, or without
    guests, it is not (D29-D). Nothing is saved."""
    key = f"lck{case.width}{case.lang}"
    roles = api_call("GET", "api/v1/roles")["roles"]
    guest = [r for r in roles if r["key"] == "guest"][0]["capabilities"]
    assert "units.read" in guest, "the built-in guest sees the heating units"
    undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key))
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": sorted(set(guest) - {"units.read"} | {"guests"})})
    try:
        show_view(page, "system")
        sel = f".role-panel[data-key='{key}']"
        assert wait_until(page, f"!!document.querySelector(\"{sel}\")", 5), "the role is listed"
        panel = page.locator(sel)
        panel.locator("> summary").click()
        open_fold(page, sel + " .role-caps-fold")
        hint = panel.locator(".role-guest-lacks")
        said = page.evaluate("(n) => t('roles.guestRoleLacks', { role: n, capabilities: t('cap.units.read') })",
                             page.evaluate("() => roleLabel('guest')"))
        assert hint.inner_text().strip() == said, f"the hint: {hint.inner_text()!r}"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        units = panel.locator(".cap-grid .switch[title='units.read']")
        units.click()
        assert hint.count() == 0, "gone with units.read on"
        units.click()
        assert hint.count() == 1, "back with units.read off"
        panel.locator(".cap-grid .switch[title='guests']").click()
        assert hint.count() == 0, "none without guests"

        card_dots(page, "sys-roles", "#role-add")
        form = page.locator("#role-new")
        form.wait_for()
        lacks = form.locator(".role-guest-lacks")
        assert lacks.count() == 0, "a new role without guests is told nothing"
        form.locator(".cap-grid .switch[title='guests']").click()
        assert page.evaluate("() => t('cap.units.read')") in lacks.inner_text(), f"told: {lacks.inner_text()!r}"
        form.locator(".form-cancel").click()
    finally:
        after_pages(lambda: undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key)))
    show_view(page, "tiles")


def test_a_role_beyond_yours_is_named(page, case, watch, after_pages):
    """A role_beyond_yours is said with the labels of the capabilities the
    caller lacks (D29-D), and without the parameter as the sentence alone.
    The test answers the removal itself, with the server's body; the server's
    refusal is TestBeyondYoursNamesWhatIsLacked's."""
    name = f"byd-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "kept-pass"})
    path = "**/api/v1/users/" + name
    sentence = "the role guest has capabilities yours lacks"
    answers = [{"error": sentence + ": lock, units.read", "code": "role_beyond_yours",
                "params": {"role": "guest", "capability": ["lock", "units.read"]}},
               {"error": sentence, "code": "role_beyond_yours", "params": {"role": "guest"}}]

    def refuse(route):
        if route.request.method == "DELETE":
            route.fulfill(status=403, content_type="application/json", body=json.dumps(answers.pop(0)))
        else:
            route.continue_()

    watch.expected.append(("/api/v1/users/" + name, 403))
    safe_route(page, path, refuse)
    try:
        show_view(page, "system")
        panel = page.locator(".user-panel[data-name='%s']" % name)
        panel.wait_for()
        panel.locator("> summary").click()
        choose_dots(panel, ".remove-user", own=True)
        panel.locator(".confirm-box .confirm-yes").click()
        said = page.evaluate("() => t('err.role_beyond_yours', { role: 'guest', capability: t('cap.lock') + '; ' + t('cap.units.read') })")
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % said, 5), \
            f"the users' line names them: {page.locator('#users-msg').text_content()}"
        line = page.locator("#users-msg")
        for label in page.evaluate("() => [t('cap.lock'), t('cap.units.read')]"):
            assert label in line.text_content(), f"the label {label!r}: {line.text_content()}"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the long words"
        choose_dots(panel, ".remove-user", own=True)
        panel.locator(".confirm-box .confirm-yes").click()
        unnamed = page.evaluate("() => t('err.role_beyond_yours.unnamed', { role: 'guest' })")
        assert unnamed != "err.role_beyond_yours.unnamed" and "{" not in unnamed, f"the page has the text: {unnamed!r}"
        assert wait_until(page, "document.getElementById('users-msg').textContent === %r" % f"{name}: {unnamed}", 5), \
            f"the sentence alone: {line.text_content()}"
    finally:
        page.unroute(path)
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


def name_msg(page, selector):
    """The name check's message under a field: its text, or None while
    hidden."""
    return page.evaluate("(() => { const p = document.querySelector(%r); return p && !p.classList.contains('hidden') ? p.textContent : null; })()"
                         % selector)


@pytest.mark.fresh_session
def test_new_user_name_checked_while_typed(page, case, watch, after_pages):
    """A new user's name is checked 2 s after the last keystroke and when
    the field is left, with the page's own words; a fixed name clears the
    message at once; a name in use is reported; Create with a bad name
    sends nothing, and a name the server finds in use is worded alike. The
    page holds a session of the owner's, its password just entered
    (fresh_session), so that nothing is asked (AP KeyLife v1.3, Block 10):
    the server asks for a user with a password before it looks for the
    name."""
    msg = "#user-new-name-msg"
    posts = []
    page.on("request", lambda r: posts.append(r.url) if r.method == "POST" and r.url.endswith("/api/v1/users") else None)
    show_view(page, "system")
    open_add_user(page)
    name = page.locator("#user-new-name")
    name.fill("test manager")
    page.wait_for_timeout(500)
    assert name_msg(page, msg) is None, "nothing is said while the name is being typed"
    assert wait_until(page, "!document.querySelector(%r).classList.contains('hidden')" % msg, 4), "the name is checked after 2 s"
    assert name_msg(page, msg) == NAME_BAD[case.lang], f"the page's words, without store: {name_msg(page, msg)}"
    assert name.get_attribute("aria-invalid") == "true" and name.get_attribute("aria-describedby") == "user-new-name-msg", \
        "the field is marked and described by the message"
    name.fill("test-manager")
    assert name_msg(page, msg) is None and name.get_attribute("aria-invalid") is None, "a fixed name clears the message at once"
    name.fill("x y")
    name.press("Tab")
    assert name_msg(page, msg) == NAME_BAD[case.lang], "leaving the field checks at once"
    name.fill("Operator")
    name.press("Tab")
    assert name_msg(page, msg) == NAME_TAKEN[case.lang].format(name="operator"), "a listed name is in use, in lower case"
    name.fill("bad name")
    fill_pair(page, "user-new-password", "own-secret-1")
    page.locator("#user-new button[type=submit]").click()
    page.wait_for_timeout(300)
    assert name_msg(page, msg) == NAME_BAD[case.lang] and not posts, f"Create with a bad name sends nothing: {posts}"
    late = f"late-{case.width}-{case.lang}"
    remove_user(late)
    watch.expected.append(("/api/v1/users", 409))
    api_call("POST", "api/v1/users", {"name": late, "role": "viewer"})  # after the list was read
    try:
        name.fill(late)
        page.locator("#user-new button[type=submit]").click()
        assert wait_until(page, "!document.querySelector(%r).classList.contains('hidden')" % msg, 5), "the server's 409 is said"
        assert name_msg(page, msg) == NAME_TAKEN[case.lang].format(name=late), "worded as the page's check words it"
        assert "store:" not in page.locator("#users-msg").inner_text(), "no store: in the list's message"
    finally:
        after_pages(lambda: remove_user(late))
    page.locator("#user-new .form-cancel").click()
    show_view(page, "tiles")


def test_first_owner_name_checked(page, case):
    """The first owner's form, in the sign-in card (AP FirstOwner), checks
    its name the same way; with a bad name, Create the owner sends
    nothing; in a browser it has no Cancel, which is the app's
    (test_connect.py). /api/v1/me is stubbed as an open server without
    users, which opens the card, and put back; Skip for now closes it."""
    posts = []
    page.on("request", lambda r: posts.append(r.url) if r.method == "POST" and r.url.endswith("/api/v1/users") else None)
    safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=200, content_type="application/json", body='{"mode": "open", "setup": true}'))
    try:
        page.evaluate("loadMe()")
        assert wait_until(page, "document.getElementById('login-dialog').open && "
                                "!document.getElementById('setup').classList.contains('hidden')", 5), "the first owner's form shows in the card"
        assert page.locator("#setup-cancel").is_hidden(), "no Cancel in a browser"
        name = page.locator("#setup-user")
        name.fill("test manager")
        name.press("Tab")
        assert name_msg(page, "#setup-name-msg") == NAME_BAD[case.lang], "leaving the field checks it"
        page.locator("#setup-password").fill("own-secret-1")
        page.locator("#setup-again").fill("own-secret-1")
        page.locator("#setup-form button[type=submit]").click()
        page.wait_for_timeout(300)
        assert not posts, f"Create the owner with a bad name sends nothing: {posts}"
        name.fill("owner")
        assert name_msg(page, "#setup-name-msg") is None, "a good name clears the message"
        page.locator("#setup-skip").click()
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    assert wait_until(page, "!document.getElementById('login-dialog').open", 5), "the card goes again"


def test_manager_sets_passwords_but_not_the_owners(new_context, case, watch, guard, after_pages):
    """A manager (guests and passwords) sees every user under System
    settings → Users: the owner's panel says that only an owner changes an
    owner and offers nothing, an operator's offers its password alone,
    and the role choice offers no owner."""
    name = f"mgr-{case.width}-{case.lang}"
    api_call("POST", "api/v1/users", {"name": name, "role": "manager", "password": "mgr-pass-1"})
    try:
        page = own_page(new_context, guard, watch)
        page.goto(URL)
        sign_in(page, name, "mgr-pass-1")
        show_view(page, "system")
        owner = page.locator(".user-panel[data-name='owner']")
        owner.wait_for()
        owner.locator("> summary").click()
        want = page.evaluate("t('users.ownerOnly')")
        assert owner.locator("form").is_hidden() and want in owner.inner_text(), "only an owner changes an owner"
        op = page.locator(".user-panel[data-name='operator']")
        op.locator("> summary").click()
        assert op.locator("form.user-form").is_hidden(), "no settings of the operator's to change"
        choose_dots(op, ".reset-password", own=True)
        form = op.locator("form.reset-password")
        assert form.locator("input[name=password]").is_visible(), "the operator's password offered, in Reset password…"
        assert form.locator("option[value=keys]").count() == 0, "no Key only for a manager, which holds no users (AP Dropdowns v1.6, D56-D)"
        assert op.locator("input[name=display_name]").is_hidden() and op.locator("select[name=role]").is_hidden(), \
            "nothing else of it"
        page.keyboard.press("Escape")  # the box, which at 390 px lies over Add a user
        assert op.locator(".user-tokens-box").is_hidden(), "nor its keys"
        open_add_user(page)
        options = page.locator("#user-new select[name=role] option").evaluate_all("(os) => os.map((o) => o.value)")
        assert options and "owner" not in options, f"no owner role to give ({options})"
        sign_out(page)
    finally:
        after_pages(lambda: remove_user(name))


def test_an_integrations_holder_manages_its_users(new_context, case, watch, guard, after_pages):
    """A user of a role of read and integrations alone, signed in:
    System settings shows Users, which lists an integration's users and
    the user itself, no regular user; an integration's user's panel
    disables it and Save is answered 200, with no line under its role,
    integration, which lies within the maximum; the integration's own
    user and its system user offer no Remove; there is no Add a user, and
    the Integrations card offers no Link; every button is named and
    nothing overflows (AP AccessEnds, D46-A). The manager, which does not
    outrank integration either, sees no line under that role. Fails on
    the tree before, where Users was drawn for a holder of users, guests
    or passwords alone."""
    tag = f"{case.width}{case.lang}"
    key, name, manager = f"igs{tag}", f"igs-{tag}", f"igm-{tag}"
    # of this run's own: its next repeat on the server would join this one's integration, disabled
    instance, subject = own_id(f"b9{tag}"), own_id(f"b9u{tag}")
    status, req = raw_call("POST", "api/v1/integrations/requests",
                           {"kind": "homeassistant", "name": f"Home {tag}", "instance_id": instance, "url": "http://192.0.2.21:8123", "version": "2026.11.1"})
    assert status == 201, "the request is taken"
    uuid = req["id"]
    theirs = [uuid + ":", uuid + ":system", uuid + ":" + subject]
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read", "integrations"]})
    api_call("POST", "api/v1/users", {"name": name, "role": key, "password": "holder-pass-1"})
    api_call("POST", "api/v1/users", {"name": manager, "role": "manager", "password": "manager-pass-1"})
    try:
        api_call("POST", f"api/v1/integrations/{uuid}/approve", {"max_caps": ["read", "preferences", "setpoint"]})
        status, got = raw_call("GET", f"api/v1/integrations/requests/{uuid}?code={req['code']}")
        assert status == 200 and got["key"], "the key collected"
        on_behalf = f"id={subject}; level=view; name=Anna; instance={instance}"
        status, me = raw_call("GET", "api/v1/me", headers={"Authorization": "Bearer " + got["key"], ON_BEHALF_HEADER: on_behalf})
        assert status == 200 and me["acts_for"]["id"] == subject, "the integration's user made by its first call"
        page = own_page(new_context, guard, watch)
        page.goto(URL)
        sign_in(page, name, "holder-pass-1")
        show_view(page, "system")
        assert page.locator(".users-settings").is_visible(), "Users shown to a holder of integrations"
        for user in theirs + [name]:
            page.locator(f".user-panel[data-name='{user}']").wait_for()
        listed = page.locator(".user-panel").evaluate_all("(ps) => ps.map((p) => p.dataset.name)")
        assert all(u == name or ":" in u for u in listed), f"an integration's users and itself alone: {listed}"
        assert page.locator("#user-add").count() == 0 and page.locator("#sys-users .section-menu details.dots").count() == 0, "no Add a user, and no ⋯ without it"
        for user in theirs[:2]:
            own = f".user-panel[data-name='{user}']"
            open_fold(page, own)
            assert page.locator(f"{own} .remove-user").count() == 0, f"{user}: no Remove for the integration's own users"
            close_fold(page, own)
        sel = f".user-panel[data-name='{theirs[2]}']"
        panel = page.locator(sel)
        open_fold(page, sel)
        assert panel.locator("select[name='role']").is_visible() and panel.locator(".remove-user").count() == 1, "its role and Remove offered"
        assert page.locator(f"[id='user-{theirs[2]}-role-hint']").count() == 0, "no line under integration, which lies within the maximum"
        disabled = panel.locator("input[name='disabled']")
        panel.locator("label.switch:has(input[name='disabled'])").click()
        assert disabled.is_checked(), "Disabled switched on"
        path = re.compile(r"/api/v1/users/" + uuid + r"(%3A|:)" + subject + r"$")
        with page.expect_response(lambda r: r.request.method == "PUT" and path.search(r.url)) as answer:
            panel.locator("form button[type=submit]").click()
        assert answer.value.status == 200, f"Save answered {answer.value.status}"
        assert wait_until(page, f"!!document.querySelector(\"{sel} > summary .flag.bad\")", 5), "the user marked disabled"
        named_buttons(page, "System settings → Users, a holder of integrations")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        ig = f".integration-panel[data-uuid='{uuid}']"
        page.locator(ig).wait_for()
        open_fold(page, ig)
        page.locator(f"{ig} .integration-user[data-id='{subject}']").wait_for()
        assert page.locator(f"{ig} .link-integration-user").count() == 0, "no Link in Integrations for a holder of integrations alone"
        sign_out(page)
        sign_in(page, manager, "manager-pass-1")
        show_view(page, "system")
        own = f".user-panel[data-name='{theirs[0]}']"
        page.locator(own).wait_for()
        open_fold(page, own)
        assert page.locator(f"{own} select[name='role']").is_visible(), "the manager offered its role"
        assert page.locator(f"[id='user-{theirs[0]}-role-hint']").count() == 0, "no line under integration for the manager"
        assert page.locator(f"{own} .remove-user").count() == 0, "no Remove for the integration's own user"
        sign_out(page)
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_user(manager), lambda: remove_role(key), lambda: case_ended(uuid),
                    lambda: remove_user(theirs[2]))


def test_remove_the_password_follows_may_password(page, case, reads):
    """An integration's user holding a password from before (the list
    stubbed) whom the signed-in user may manage and whose password it may
    not set (may.password false, as for a holder of integrations): its
    panel offers Remove, and not Remove the password, which the server
    would refuse. Fails where Remove the password followed may.manage."""
    stubbed = [dict(INTEGRATION_USERS[1], has_password=True, may={"manage": True, "password": False, "roles": [], "beyond": False})]
    reads.change("**/api/v1/users", lambda body: body + stubbed)
    stub_integration_users(page)
    try:
        show_view(page, "system")
        sel = f".user-panel[data-name='{PHONE_USER}']"
        page.locator(sel).wait_for()
        open_fold(page, sel)
        assert page.locator(f"{sel} .remove-user").count() == 1, "Remove offered"
        assert page.locator(f"{sel} .remove-password").count() == 0, "no Remove the password"
        close_fold(page, sel)
    finally:
        reads.clear("**/api/v1/users")
    show_view(page, "tiles")


def test_add_a_user_for_users_or_guests_alone(page, case):
    """Add a user, an item of the Users card's ⋯, is drawn for who may add
    a user, a holder of users or guests, and goes for a holder of
    passwords or integrations alone, whom the server refuses a new user
    (who is in read again as each, the server's answer stubbed by
    stub_me); the card has no ⋯ then. Fails where it was drawn for every
    reader of Users."""
    show_view(page, "system")
    add = page.locator("#user-add")
    add.wait_for(state="attached")
    try:
        for caps, drawn in ((["read", "passwords"], False), (["read", "integrations"], False), (["read", "guests"], True), (["read", "users"], True)):
            stub_me(page, caps)
            assert wait_until(page, f"document.querySelectorAll('#user-add').length === {1 if drawn else 0}", 5), f"Add a user {'drawn' if drawn else 'gone'} with {caps}"
            assert wait_until(page, f"document.querySelectorAll('#sys-users .section-menu > details.dots').length === {1 if drawn else 0}", 5), \
                f"the card's ⋯ {'drawn' if drawn else 'gone'} with {caps}"
            page.unroute("**/api/v1/me")
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    show_view(page, "tiles")


def test_profile_offers_a_first_password(new_context, case, watch, guard, after_pages):
    """My profile of a user with keys only (keys_only_page) offers Set a
    password, says what it adds, and asks for no current password, which
    the user has not."""
    name = f"keysonly-{case.width}-{case.lang}"
    try:
        page = keys_only_page(new_context, guard, watch, name)
        assert page.evaluate("state.me.user && !state.me.user.has_password"), "the user has keys only"
        show_view(page, "profile")
        box = page.locator("#me-password")
        assert box.is_visible(), "the own password offered"
        assert page.locator("#me-password-title").inner_text() == page.evaluate("t('me.setPassword')"), "as Set a password"
        box.locator("summary").click()
        assert page.locator("#me-password-hint").is_visible(), "what a password adds"
        assert page.locator("#me-current").is_hidden() and page.locator("#me-new").is_visible(), "no current password asked"
    finally:
        after_pages(lambda: remove_user(name))


def test_second_factor_badges(new_context, case, watch, guard, after_pages):
    """A user's head in Users says what the user has of a second factor
    (AP SecondFactor v1.14, Block 19): 2FA with a factor, OTP with a good
    one-time code, both where the code stands for the password, and the
    factor's sign in red where the user needs one, or the sign-in asks for
    a code, and has neither; an expired code counts as none, and a user of
    keys alone has none of them; one who signs in through a provider alone
    has the red sign where the user needs a factor. Each says in its tooltip what it stands
    for. The users are the owner's copies, the list's read rewritten by the
    test."""
    soon, past = "2999-01-01T00:00:00Z", "2000-01-01T00:00:00Z"
    plain = {"second_factor": False, "second_factor_required": False, "has_password": True}
    # name: what the list says of it, and the badges it then has
    users = {
        "b-factor": ({"second_factor": True}, ["2FA"]),
        "b-code": ({"setup_code_expires_at": soon}, ["OTP"]),
        "b-both": ({"second_factor": True, "setup_code_expires_at": soon, "has_password": False}, ["2FA", "OTP"]),
        "b-missing": ({"second_factor_required": True}, ["sign"]),
        "b-expired": ({"second_factor_required": True, "setup_code_expires_at": past}, ["sign"]),
        "b-reset": ({"setup_code_at_sign_in": True}, ["sign"]),
        "b-keys": ({"second_factor_required": True, "has_password": False}, []),
        "b-provider": ({"second_factor_required": True, "has_password": False, "has_provider": True}, ["sign"]),
        "b-provider-ok": ({"has_password": False, "has_provider": True}, []),
        "b-none": ({}, []),
    }

    def listed(route):
        if route.request.method != "GET":
            return route.fallback()
        answer = route.fetch()
        real = answer.json()
        owner = next(u for u in real if u["name"] == "owner")
        base = {k: v for k, v in owner.items() if k not in ("setup_code_expires_at", "setup_code_at_sign_in", "links", "may")}
        route.fulfill(response=answer, json=real + [{**base, **plain, **more, "name": name, "display": name, "display_name": ""}
                                                    for name, (more, _) in users.items()])

    page = own_page(new_context, guard, watch, token=TOKEN, ready="started")
    safe_route(page, "**/api/v1/users", listed)
    show_view(page, "system")
    page.locator(".user-panel[data-name='b-none']").wait_for(state="attached")
    for name, (_, want) in users.items():
        head = page.locator(f".user-panel[data-name='{name}'] summary").first
        got = []
        for text in ("2FA", "OTP"):
            if head.locator(".flag", has_text=text).count():
                got.append(text)
        if head.locator(".flag-sign").count():
            got.append("sign")
        assert got == want, f"{name}: {got}"
    keys = page.evaluate("t('users.keysOnly')")
    assert page.locator(".user-panel[data-name='b-keys'] summary .flag", has_text=keys).count(), "keys only"
    assert not page.locator(".user-panel[data-name='b-both'] summary .flag", has_text=keys).count(), "not with a code in place of a password"
    assert not page.locator(".user-panel[data-name='b-provider'] summary .flag", has_text=keys).count(), "not for one who signs in through a provider"
    head = page.locator(".user-panel[data-name='b-both'] summary").first
    assert head.locator(".flag", has_text="2FA").get_attribute("title") == page.evaluate("t('users.has2fa')")
    until = page.evaluate("(at) => t('users.hasCode', { time: MassimoParts.fmtShortTime(Date.parse(at)) })", soon)
    assert head.locator(".flag", has_text="OTP").get_attribute("title") == until
    sign = page.locator(".user-panel[data-name='b-missing'] summary .flag-sign")
    needs = page.evaluate("t('users.needs2fa')")
    assert (sign.get_attribute("title"), sign.get_attribute("aria-label"), sign.get_attribute("role")) == (needs, needs, "img"), "named"
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def test_one_time_codes(new_context, case, watch, guard, after_pages):
    """A new user is given a one-time code, chosen at first, shown once
    after Create, and the code signs in; or a password. For a user with a
    password Prepare 2FA… makes one, asking first where a good one would be
    replaced, and Reset password… with One-time code chosen takes the
    password away, saying so as the choice is made (AP Dropdowns v1.4,
    Block 17)."""
    new, boss = f"otpnew-{case.width}-{case.lang}", f"otpboss-{case.width}-{case.lang}"
    old = f"otpold-{case.width}-{case.lang}"
    try:
        remove_user(new)
        remove_user(old)
        remove_user(boss)
        api_call("POST", "api/v1/users", {"name": boss, "role": "owner", "password": FACTOR_PASSWORD})
        api_call("POST", "api/v1/users", {"name": old, "role": "viewer", "password": FACTOR_PASSWORD})
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, boss, FACTOR_PASSWORD)
        show_view(page, "system")
        card_dots(page, "sys-users", "#user-add")
        how = page.locator("#user-new-how")
        assert how.input_value() == "code", "a one-time code at first"
        assert page.locator("#user-new-password").is_hidden(), "no password then"
        how.select_option("password")
        page.locator("#user-new-password").wait_for(state="visible")
        how.select_option("code")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        page.locator("#user-new-name").fill(new)
        page.locator(".user-new button[type=submit]").click()

        def shown():
            value = page.locator(".new-code-value")
            value.wait_for()
            code = value.inner_text()
            page.locator(".new-code-kept").click()
            value.wait_for(state="detached")
            return code

        first = shown()
        assert api_call("POST", "api/v1/login/code", {"user": new, "code": first})["second"] == "password", "the code signs in"

        panel = page.locator(f".user-panel[data-name='{old}']")
        panel.locator("summary").first.click()
        choose_dots(panel, ".make-code", own=True)
        made = shown()
        panel.locator("summary .flag", has_text="OTP").wait_for()
        choose_dots(panel, ".make-code", own=True)
        text = panel.locator(".confirm-box .confirm-text")
        assert text.inner_text() == page.evaluate("(name) => t('users.replaceCodeConfirm', { name })", old), "a good one is asked about"
        panel.locator(".confirm-box .confirm-yes").click()
        assert shown() != made, "another"

        choose_dots(panel, ".reset-password", own=True)
        how = page.locator(f"#user-{old}-how")
        how.wait_for(state="visible")
        assert how.input_value() == "password", "the box starts at Password"
        how.select_option("code")
        hint = page.locator(f"#user-{old}-how-hint")
        assert hint.inner_text() == page.evaluate("(name) => t('users.resetCodeHint', { name })", old), "the choice says what happens"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the box"
        panel.locator("form.reset-password button[type=submit]").click()
        instead = shown()
        assert not api_call("GET", "api/v1/users/" + old)["has_password"], "the password gone"
        assert api_call("POST", "api/v1/login/code", {"user": old, "code": instead})["second"] == "password"
    finally:
        after_pages(lambda: remove_user(new), lambda: remove_user(old), lambda: remove_user(boss))


def test_reset_second_factor(new_context, case, watch, guard, after_pages):
    """A user with a second factor has a badge in Users, and who manages
    it Reset 2FA…, which asks first, saying the user's sessions
    end: Cancel leaves it, and Yes takes it away, badge and button with it,
    the focus on ⋯ once the new code's dialog is closed. A
    page signed in with an API key shows the badge and no button, since the
    server resets for a session alone."""
    name, boss = f"sfreset-{case.width}-{case.lang}", f"sfboss-{case.width}-{case.lang}"
    try:
        factor_user(name, role="viewer")
        api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui-test-wall-panel"})
        remove_user(boss)
        api_call("POST", "api/v1/users", {"name": boss, "role": "owner", "password": FACTOR_PASSWORD})
        key = api_call("POST", f"api/v1/users/{boss}/tokens", {"label": "ui-test"})["token"]
        keyed = own_page(new_context, guard, watch, token=key, ready="started")
        show_view(keyed, "system")
        panel = keyed.locator(f".user-panel[data-name='{name}']")
        panel.locator("summary .flag", has_text="2FA").wait_for()
        panel.locator("summary").first.click()
        panel.locator(".remove-user").wait_for(state="attached")
        assert not panel.locator(".reset-second").count(), "no Reset for a page signed in with a key"
        keyed.close()
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, boss, FACTOR_PASSWORD)
        show_view(page, "system")
        panel = page.locator(f".user-panel[data-name='{name}']")
        badge = panel.locator("summary .flag", has_text="2FA")
        badge.wait_for()
        panel.locator("summary").first.click()
        reset = panel.locator(".reset-second")
        choose_dots(panel, ".reset-second", own=True)
        text = panel.locator(".confirm-box .confirm-text")
        assert text.inner_text() == page.evaluate("(name) => t('users.resetSecondConfirm', { name })", name), "it asks, saying what ends"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        panel.locator(".confirm-box .reset-keys li", has_text="ui-test-wall-panel").wait_for()
        too = panel.locator(".confirm-box .reset-keys-too input")
        assert not too.is_checked(), "the keys stay unless said"
        panel.locator(".confirm-box .confirm-no").click()
        reset.wait_for(state="attached")
        assert api_call("GET", f"api/v1/users/{name}/second-factor")["enabled"], "kept"

        choose_dots(panel, ".reset-second", own=True)
        panel.locator(".confirm-box .reset-keys-too .slider").click()
        panel.locator(".confirm-box .confirm-yes").click()
        code = page.locator(".new-code-value")
        code.wait_for()
        says = page.evaluate("(name) => t('users.codeFor', { name })", name)
        assert page.locator(".new-code-text").inner_text() == says, "whose code it is"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the code"
        given = code.inner_text()
        assert page.evaluate("!!document.activeElement.closest('.unlock-ask')"), "the focus in the code's dialog while it is open"
        page.locator(".new-code-kept").click()
        badge.wait_for(state="detached")
        assert not reset.count(), "no button without a factor"
        assert_focus_on_dots(page, name)
        assert not [k for k in api_call("GET", f"api/v1/users/{name}/tokens") if k["label"] == "ui-test-wall-panel"], "the key removed"
        step = api_call("POST", "api/v1/login", {"user": name, "password": FACTOR_PASSWORD})
        assert step["second"] == "setup_code", "the password alone no longer signs in"
        assert api_call("POST", "api/v1/login/second", {"pending": step["pending"], "code": given})["second"] == "enrol", "the code does"
        assert not api_call("GET", f"api/v1/users/{name}/second-factor")["enabled"], "reset at the server"
        want = page.evaluate("(name) => t('users.secondReset', { name })", name)
        assert wait_until(page, f"document.getElementById('users-msg').textContent === {json.dumps(want)}", 5), "the list says so"
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_user(boss))



def test_a_holder_of_passwords_resets_second_factors(new_context, case, watch, guard, after_pages):
    """A holder of passwords, signed in with a session, has Reset 2FA… for a
    user with a factor and Prepare 2FA… for one without, whose role holds no
    more than its own, as it has Reset password… (AP SecondFactor v1.20,
    Block 31); Remove the password, Key only, stays with users. Fails where
    the page offers them to a holder of users alone."""
    role = f"pwkeeper-{case.width}-{case.lang}"
    lowly = f"pwlow-{case.width}-{case.lang}"
    keeper, with_factor, without = (f"pwk-{case.width}-{case.lang}", f"pwf-{case.width}-{case.lang}", f"pwn-{case.width}-{case.lang}")
    try:
        for n in (keeper, with_factor, without):
            remove_user(n)
        remove_role(role)
        remove_role(lowly)
        api_call("POST", "api/v1/roles", {"key": lowly, "capabilities": ["read"]})
        api_call("POST", "api/v1/roles", {"key": role, "capabilities": ["read", "passwords"]})
        factor_user(with_factor, role=lowly)
        api_call("POST", "api/v1/users", {"name": without, "role": lowly, "password": FACTOR_PASSWORD})
        api_call("POST", "api/v1/users", {"name": keeper, "role": role, "password": FACTOR_PASSWORD})
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, keeper, FACTOR_PASSWORD)
        show_view(page, "system")
        has, none = (page.locator(f".user-panel[data-name='{n}']") for n in (with_factor, without))
        has.locator("summary").first.click()
        none.locator("summary").first.click()
        choose_dots(has, ".reset-second", own=True)
        assert has.locator(".confirm-box .confirm-text").inner_text() == page.evaluate("(name) => t('users.resetSecondConfirm', { name })", with_factor), \
            "Reset 2FA… asks"
        has.locator(".confirm-box .confirm-no").click()
        assert not has.locator(".make-code").count(), "no Prepare 2FA… where there is a factor"
        dots_button(none, own=True).click()
        assert none.locator(".make-code").is_visible(), "Prepare 2FA… for the user without a factor"
        assert not none.locator(".reset-second").count(), "no Reset 2FA… without one"
        page.keyboard.press("Escape")
        choose_dots(none, ".reset-password", own=True)
        assert none.locator("form.reset-password input[name=password]").is_visible(), "Reset password… too"
        assert none.locator("form.reset-password option[value=keys]").count() == 0, "no Key only for a holder of passwords"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        after_pages(lambda: remove_user(keeper), lambda: remove_user(with_factor), lambda: remove_user(without),
                    lambda: remove_role(role), lambda: remove_role(lowly))


# the longest login name, with the signs a name may hold, and a second
# factor's push that names it
def long_name(case, at):
    head = f"o'b+{case.width}{case.lang}."
    return head + "a" * (254 - len(head) - len(at)) + at


@pytest.mark.fresh_session
def test_long_login_names(page, case, after_pages):
    """A login name of 254 characters with + and ' (AP Apartments v1.6,
    Block 14) at every width: the users list and its open panel, the log
    under user= of the address, which keeps it, with its sign-in line, and
    a notification that names it; nothing overflows."""
    name = long_name(case, "@example.invalid")
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "own-secret-1"})
    try:
        raw_call("POST", "api/v1/login", {"user": name, "password": "own-secret-1"})
        panel = open_system_panel(page, f'.user-panel[data-name="{name}"]')
        assert panel.locator("> summary .mono").inner_text() == name, "the whole name in the panel's head"
        assert scroll_width(page) <= case.width, f"no horizontal scroll in the users list: {scroll_width(page)}"
        address = page.evaluate("(n) => '#log?user=' + encodeURIComponent(n)", name)
        page.evaluate("(h) => { location.hash = h; }", address)
        assert wait_until(page, "MassimoParts.log.state.user === %s && !MassimoParts.log.state.loading" % json.dumps(name), 5), \
            "the log takes the name from its address"
        assert wait_until(page, "document.body.innerText.includes(%s)" % json.dumps(name), 5), "a line names the user"
        kept = page.evaluate("new URLSearchParams(location.hash.slice(location.hash.indexOf('?'))).get('user')")
        assert kept == name, "the address keeps the name"
        assert scroll_width(page) <= case.width, f"no horizontal scroll in the log: {scroll_width(page)}"
        n = {"kind": "second_factor", "values": {"event": "code", "by": name}, "time": "2026-11-09T06:42:00Z", "url": "/"}
        with held_timers(page, "toast"):
            page.evaluate("""(n) => state.events.dispatchEvent(new MessageEvent("notification", { data: JSON.stringify({ kind: "notification", notification: n }) }))""", n)
            want = page_text(page, "notify.second_factor.code", by=name)
            assert wait_toast(page, want).text == want, "the notification names the whole name"
            assert scroll_width(page) <= case.width, f"no horizontal scroll with the notification: {scroll_width(page)}"
            page.locator(TOAST).locator(".toast-close").click()
            assert toast_gone(page)
    finally:
        after_pages(lambda: remove_user(name))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_login_names_setting(page, case, watch, after_pages):
    """System settings → Users, Login names of new users (auth.user_names,
    AP Apartments v1.6, Block 14): Any name by default, saved at once; with
    an e-mail address asked, a user whose name is none carries a badge, and
    Add a user says the server's refusal under the name."""
    old = f"plain-{case.width}-{case.lang}"
    api_call("POST", "api/v1/users", {"name": old, "role": "viewer"})
    select = "#user-names"
    badge = f'.user-panel[data-name="{old}"] > summary .panel-badges'
    try:
        show_view(page, "system")
        assert wait_until(page, "document.querySelector(%r)?.value === 'any' && !document.querySelector(%r).disabled" % (select, select), 5), "any by default"
        marked = page.evaluate("t('users.nameNoAddress')")
        assert marked not in page.locator(badge).inner_text()
        page.locator(select).select_option("email")
        assert wait_until(page, "document.querySelector(%r)?.textContent.includes(t('users.nameNoAddress'))" % badge, 5), "the name is marked"
        assert api_call("GET", "api/v1/settings")["auth.user_names"]["value"] == "email", "stored"
        assert scroll_width(page) <= case.width, f"no horizontal scroll: {scroll_width(page)}"
        open_add_user(page)
        watch.expected.append(("/api/v1/users", 400))
        page.locator("#user-new-name").fill("another")
        fill_pair(page, "user-new-password", "own-secret-1")
        page.locator("#user-new button[type=submit]").click()
        msg = "#user-new-name-msg"
        assert wait_until(page, "!document.querySelector(%r).classList.contains('hidden')" % msg, 5), "the refusal is said"
        assert name_msg(page, msg) == page.evaluate("t('err.user_name_not_email')"), "in the page's words"
        page.locator("#user-new .form-cancel").click()
    finally:
        after_pages(lambda: api_call("PUT", "api/v1/settings", {"auth.user_names": None}))
        after_pages(lambda: remove_user(old))


def test_a_failed_read_of_the_settings_is_said(page, case, watch):
    """System settings → Users where the settings cannot be read: the card's
    line says why, and the switch stays disabled, so that nothing is changed
    from a position the server did not give (AP PageLeftovers, Block 6)."""
    Refusal(page, "**/api/v1/settings", "GET", armed=1000, status=500, error="disk full", watch=watch)
    show_view(page, "system")
    want = page.evaluate("t('maint.cannotAsk', {error: 'disk full'})")
    assert wait_until(page, f"document.querySelector('#users-msg')?.textContent === {json.dumps(want)}", 5), \
        f"the users' line says why: {page.locator('#users-msg').text_content()!r}"
    assert page.locator("#password-login").is_disabled(), "the switch stays disabled until read"
    show_view(page, "tiles")


def test_the_settings_are_read_where_the_users_cannot_be(page, case, watch):
    """System settings → Users where the users cannot be read: their line
    stands, and the card's settings are read all the same, so that the switch
    is as stored and can be used (AP PageLeftovers, Block 6)."""
    stored = api_call("GET", "api/v1/settings").get("auth.password_login", {}).get("value") != "false"
    Refusal(page, "**/api/v1/users", "GET", armed=1000, status=500, error="disk full", watch=watch)
    show_view(page, "system")
    want = page.evaluate("t('users.failed', {name: '', error: 'disk full'})")
    switch = page.locator("#password-login")
    assert wait_until(page, "!document.querySelector('#password-login')?.disabled", 5), "the switch is read and enabled"
    assert switch.is_checked() == stored, "as stored"
    assert page.locator("#users-msg").text_content() == want, "the users' line stands"
    show_view(page, "tiles")


def test_a_late_failed_read_of_an_earlier_showing_says_nothing(page, case, watch):
    """System settings shown twice, the second showing's read of the settings
    answered and the first's failing after it: no line, under switches that
    work (AP PageLeftovers, Block 6)."""
    watch.expected.append(("/api/v1/settings", 500))
    held = []
    hold(page, "**/api/v1/settings", "GET", held, [])
    show_view(page, "system")
    assert wait_held(page, held, n=3), "the first showing's reads held: the users' card's, the integrations' and the proxy switch's"
    show_view(page, "tiles")
    show_view(page, "system")
    assert wait_held(page, held, n=6), "the second showing's reads held"
    for route in held[3:]:
        released(page, route)
    assert wait_until(page, "!document.querySelector('#password-login')?.disabled", 5), "read by the second showing"
    for route in held[:3]:
        released(page, route, status=500, content_type="application/json", body='{"error": "disk full"}')
    frames(page)
    assert page.locator("#users-msg").text_content() == "", "the first showing's failure says nothing"
    show_view(page, "tiles")


def test_a_late_failed_read_leaves_a_changes_line(page, case, watch):
    """A change made while the settings are read again, then the read failing:
    the change's line stays (AP PageLeftovers, Block 6)."""
    watch.expected.append(("/api/v1/settings", 500))
    held = []
    try:
        show_view(page, "system")
        assert wait_until(page, "!document.querySelector('#password-reveal')?.disabled", 5), "read at the first showing"
        show_view(page, "tiles")
        hold(page, "**/api/v1/settings", "GET", held, [])
        show_view(page, "system")
        assert wait_held(page, held, n=2), "the second showing's reads held"
        page.locator("#password-reveal").uncheck(force=True)
        want = page.evaluate("t('users.passwordRevealOff')")
        assert wait_until(page, f"document.querySelector('#users-msg').textContent === {json.dumps(want)}", 5), "the change said"
        for route in held:
            released(page, route, status=500, content_type="application/json", body='{"error": "disk full"}')
        frames(page)
        assert page.locator("#users-msg").text_content() == want, "the change's line stays"
    finally:
        page.unroute("**/api/v1/settings")
        api_call("PUT", "api/v1/settings", {"auth.password_reveal": None})
    show_view(page, "tiles")
