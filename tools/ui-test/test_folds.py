# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""New API key and a role's Capabilities are folds (ui/src/shared/tokens.tsx
and admin/Roles.tsx on the foldable of shared/fold.tsx; AP Dropdowns v1.3,
Block 9). New API key is the first thing under the title Sessions and
keys, in My profile and in a user's panel, closed, and none for an
integration's user; the key just made, shown once, is above it and
outside it, and the fold closes again once a key is made, the focus on
the box's Copy, while a refusal leaves it open with what was typed. A
fold's state is the part's own live state, one for each user and place,
and outlives a redraw. A role's Capabilities is a closed fold whose
summary counts what the role holds; it opens by itself where the set
holds a change or the server's differs from the draft, and where the
unsaved dialog or the pill opens the role, a Reset leaving it open; the
new role's form keeps its grid."""
import json

import pytest

from conftest import URL, api_call
from helpers import (card_dots, INTEGRATION_USERS, LEAVING_DIALOG, OPERATOR_PASSWORD, PHONE_USER, animations_done, boxes, choose_dots, close_fold, frames,
                     named_buttons, open_fold, open_system_panel, own_page, remove_role, remove_user, revoke_keys, safe_route, scroll_width, settled, show_view, sign_in, sign_out, stub_integration_users, wait_until)

OPERATOR = ".user-panel[data-name='operator']"
FOCUSED = "document.activeElement && document.activeElement.matches(%r)"

# The order of what a sessions-and-keys box holds, by what each child is: its title, the box of the key just made, the fold New API key, the list.
ORDER = """(sel) => [...document.querySelector(sel).children].map((c) =>
  c.matches('h4.group-title') ? 'title' : c.matches('.user-key-box') ? 'key' : c.matches('details.key-new') ? 'fold' : c.matches('ul.user-tokens') ? 'list' : ''
).filter(Boolean)"""


def new_key_fold(page, box, in_the_box=True):
    """The fold New API key of the sessions-and-keys box at the selector
    box, checked: a closed foldable whose summary is the page's New API
    key, the first thing under the title, the key's box above it and the
    list after it, its fields not shown and the first of them labelled
    Purpose. Returns its locator."""
    fold = page.locator(f"{box} .key-new")
    fold.wait_for()
    assert fold.evaluate("(d) => d.tagName === 'DETAILS' && d.classList.contains('foldable') && !d.open"), f"{box}: a closed foldable"
    assert fold.locator(":scope > summary").inner_text().strip() == page.evaluate("t('users.newKey')"), f"{box}: its summary says New API key"
    assert page.evaluate(ORDER, box) == ["title", "key", "fold", "list"], f"{box}: the title, the key's box, the fold, the list: {page.evaluate(ORDER, box)}"
    assert fold.locator("input[name=label]").is_hidden() and fold.locator(".create-key").is_hidden(), f"{box}: closed, its fields are not shown"
    assert fold.locator("label[for]").first.text_content() == page.evaluate("t('users.keyPurpose')"), f"{box}: the label field is Purpose"
    return fold


def test_new_api_key_is_a_closed_fold_at_the_top(page, case, reads):
    """In My profile and in a user's panel, New API key is a closed fold
    under the title, before the list; an integration's user, offered no new
    key, has none; no horizontal scroll."""
    reads.change("**/api/v1/users", lambda body: body + INTEGRATION_USERS)
    stub_integration_users(page)  # their keys and identities: none, for the page's life
    try:
        show_view(page, "profile")
        new_key_fold(page, "#profile-tokens .user-tokens-box")
        assert scroll_width(page) <= case.width, "no horizontal scroll in My profile"
        named_buttons(page, "My profile, New API key closed")
        open_system_panel(page, ".user-panel[data-name='operator']")
        new_key_fold(page, f"{OPERATOR} .user-tokens-box")
        phone = open_system_panel(page, f".user-panel[data-name='{PHONE_USER}']")
        phone.locator(".user-tokens-box").wait_for()
        assert phone.locator(".key-new").count() == 0 and phone.locator(".user-key-box").count() == 0, "an integration's user: no new key, no fold"
        assert page.evaluate(ORDER, f".user-panel[data-name='{PHONE_USER}'] .user-tokens-box") == ["title", "list"], "its title and its list alone"
        assert scroll_width(page) <= case.width, "no horizontal scroll in a user's panel"
    finally:
        reads.clear("**/api/v1/users")
    show_view(page, "tiles")


def made_key(page, root, label, case):
    """At root (My profile's #profile-tokens, a user's panel) the fold New
    API key opened, a key made by Create key: the key shown once in its box
    above the fold and outside it, the fold closed and its fields empty
    again, the focus on the box's Copy, the box still there as the fold is
    opened again; returns the key's text."""
    fold = f"{root} .key-new"
    key_box = page.locator(f"{root} .user-key-box")
    open_fold(page, fold)
    purpose = page.locator(f"{fold} input[name=label]")
    assert purpose.is_visible(), "open, the fold shows its fields"
    purpose.fill(label)
    page.locator(f"{fold} .create-key").click()
    assert wait_until(page, "!document.querySelector(%r).classList.contains('hidden')" % (root + " .user-key-box"), 5), "the key is shown"
    assert key_box.evaluate("(b) => !b.closest('details.key-new')"), "the key's box is outside the fold"
    key = page.locator(f"{root} .user-key").inner_text().strip()
    assert key, "a key"
    assert page.locator(fold).evaluate("(d) => !d.open"), "the fold closed again"
    assert purpose.input_value() == "", "its field empty again"
    animations_done(page, root)  # the chevron's turn is over before a position is read
    held, got = settled(page, lambda: boxes(page, key_box, fold), lambda g: g[0]["y"] + g[0]["height"] <= g[1]["y"] + 1)
    assert held, f"the box above the fold: {got}"
    assert wait_until(page, FOCUSED % (root + " .user-key"), 3), "the focus on the box's Copy, the button that had it gone with the fold"
    open_fold(page, fold)
    assert key_box.is_visible() and page.locator(f"{root} .user-key").inner_text().strip() == key, "the key stays shown as the fold opens again"
    close_fold(page, fold)
    animations_done(page, root)
    assert key_box.is_visible(), "and as it closes"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    return key


def test_create_key_shows_the_key_above_the_closed_fold(page, case):
    """In a user's panel: Create key makes a key, which shows once above
    the fold and outside it, the fold closes again and the focus goes to
    the box's Copy; the key is listed."""
    prefix = f"ui-test-fold-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    try:
        panel = open_system_panel(page, ".user-panel[data-name='operator']")
        made_key(page, OPERATOR, prefix + "panel", case)
        assert panel.locator(".user-tokens li", has_text=prefix + "panel").count() == 1, "listed"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_create_key_in_my_profile_shows_the_key_above_the_closed_fold(new_context, case, watch, guard):
    """The same in My profile, of the operator signed in: its keys are its
    own."""
    prefix = f"ui-test-fold-me-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    try:
        show_view(page, "profile")
        page.locator("#profile-tokens .key-new").wait_for()
        made_key(page, "#profile-tokens", prefix + "me", case)
        assert page.locator("#profile-tokens .user-tokens li", has_text=prefix + "me").count() == 1, "listed"
    finally:
        revoke_keys(prefix)


def test_a_refused_key_leaves_the_fold_open_with_what_was_typed(page, case, watch):
    """Create key refused by the server (an end that has passed) and Create
    key with no purpose: the fold stays open and its fields hold what was
    typed, no key is shown."""
    prefix = f"ui-test-fold-refused-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    watch.expected.append(("/api/v1/users/operator/tokens", 400))
    try:
        open_system_panel(page, ".user-panel[data-name='operator']")
        fold = f"{OPERATOR} .key-new"
        open_fold(page, fold)
        # no purpose: nothing is sent
        page.locator(f"{fold} .create-key").click()
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % page.evaluate("t('users.keyLabelNeeded')"), 5), \
            "the users' line says what is missing"
        assert page.locator(fold).evaluate("(d) => d.open"), "the fold stays open"
        # a refusal
        page.locator(f"{fold} input[name=label]").fill(prefix + "past")
        page.locator(f"{OPERATOR} .key-end input").fill("2020-01-01T00:00")
        with page.expect_response(lambda r: r.request.method == "POST" and r.url.endswith("/users/operator/tokens")) as answer:
            page.locator(f"{fold} .create-key").click()
        assert answer.value.status == 400, f"the server refuses a time that has passed: {answer.value.status}"
        assert wait_until(page, "document.getElementById('users-msg').classList.contains('bad')", 5), "the users' line says it failed"
        assert page.locator(fold).evaluate("(d) => d.open"), "the fold stays open"
        assert page.locator(f"{fold} input[name=label]").input_value() == prefix + "past", "the purpose typed kept"
        assert page.locator(f"{OPERATOR} .key-end input").input_value() == "2020-01-01T00:00", "the end typed kept"
        assert page.locator(f"{OPERATOR} .user-key-box").is_hidden(), "no key shown"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_new_secret_shows_in_the_key_box_outside_the_fold(page, case):
    """New secret of a key shows the key in the same box, above the fold
    and outside it; the fold, which it never touches, stays as it was."""
    prefix = f"ui-test-fold-secret-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "phone"})
    try:
        panel = open_system_panel(page, ".user-panel[data-name='operator']")
        row = panel.locator(f".user-tokens li[data-id='{key['id']}']")
        row.wait_for()
        choose_dots(row, ".new-secret")
        with page.expect_response(lambda r: r.request.method == "POST" and r.url.endswith("/rekey")) as answer:
            row.locator(".confirm-yes").click()
        assert answer.value.status == 200, f"the new secret: {answer.value.status}"
        box = panel.locator(".user-key-box")
        assert wait_until(page, "!document.querySelector(%r).classList.contains('hidden')" % (OPERATOR + " .user-key-box"), 5), "the new secret is shown"
        assert box.evaluate("(b) => !b.closest('details.key-new')"), "in the key's box, outside the fold"
        assert panel.locator(".user-key").inner_text().strip() not in ("", key["token"]), "the new secret"
        assert panel.locator(".key-new").evaluate("(d) => !d.open"), "the fold as it was, closed"
        assert page.evaluate(ORDER, f"{OPERATOR} .user-tokens-box") == ["title", "key", "fold", "list"], "the box above the fold"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_the_fold_is_one_for_each_user_and_goes_with_a_user_removed(page, case, watch, after_pages):
    """New API key opened in a user's panel stays open as the users are read
    again, and another user's panel has a fold of its own, closed; a user
    removed and made again under the same name starts closed, as its panel
    does (loadUsers forgets the state of a user that is gone)."""
    name = f"fold-redraw-{case.width}-{case.lang}"
    sel = f".user-panel[data-name='{name}']"
    made = {"name": name, "role": "viewer", "password": "fixed-pw-01"}
    for end in ("", "/tokens", "/identities"):
        watch.expected.append((f"/api/v1/users/{name}{end}", 404))
    remove_user(name)
    after_pages(lambda: remove_user(name))
    api_call("POST", "api/v1/users", made)
    mine = open_system_panel(page, sel)
    operator = open_system_panel(page, OPERATOR)
    assert mine.locator(".key-new").evaluate("(d) => !d.open") and operator.locator(".key-new").evaluate("(d) => !d.open"), "both closed at first"
    open_fold(page, f"{sel} .key-new")
    assert operator.locator(".key-new").evaluate("(d) => !d.open"), "the operator's stays closed"
    page.evaluate("() => MassimoParts.users.load()")  # the users read again, every panel given its user anew
    assert mine.locator(".key-new").evaluate("(d) => d.open"), "open still, as the users were read again"
    assert operator.locator(".key-new").evaluate("(d) => !d.open"), "the operator's closed still"
    api_call("DELETE", "api/v1/users/" + name)
    page.evaluate("() => MassimoParts.users.load()")
    assert wait_until(page, "!document.querySelector(%r)" % sel, 5), "the panel goes with the user"
    api_call("POST", "api/v1/users", made)
    page.evaluate("() => MassimoParts.users.load()")
    mine.wait_for()
    assert mine.evaluate("(d) => !d.open") and mine.locator(".key-new").evaluate("(d) => !d.open"), "made again, the user starts closed"
    open_fold(page, f"{OPERATOR} .key-new")
    open_system_panel(page, sel)
    assert mine.locator(".key-new").evaluate("(d) => !d.open") and operator.locator(".key-new").evaluate("(d) => d.open"), "each its own"
    show_view(page, "tiles")


# --- Capabilities --------------------------------------------------------

CAPS = " .role-caps-fold"
UPDATE = ".cap-grid .switch[title='update'] input"


def made_role(key, after_pages, *capabilities):
    """The role key, made with the capabilities and gone with the test's
    pages; the selector of its panel."""
    remove_role(key)
    after_pages(lambda: remove_role(key))
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": list(capabilities)})
    return f".role-panel[data-key='{key}']"


def summary_of(page, fold):
    """The text of the summary of the fold at the locator fold."""
    return fold.locator(":scope > summary").inner_text().strip()


def test_capabilities_is_a_closed_fold_with_its_count(page, case):
    """A role's Capabilities, the owner's too, is a closed foldable whose
    summary counts what the role holds and which opens by a click; the new
    role's form keeps its grid, as it was; Capabilities for every role is
    the list it was."""
    show_view(page, "system")
    assert wait_until(page, "document.querySelectorAll('.role-panel').length >= 6", 5), "the roles are listed"
    held = api_call("GET", "api/v1/roles")
    counts = {"operator": len(next(r for r in held["roles"] if r["key"] == "operator")["capabilities"]), "owner": len(held["capabilities"])}
    for key, n in counts.items():
        sel = f".role-panel[data-key='{key}']"
        panel = open_system_panel(page, sel)
        fold = panel.locator(".role-caps-fold")
        assert fold.evaluate("(d) => d.tagName === 'DETAILS' && d.classList.contains('foldable') && !d.open"), f"{key}: a closed foldable"
        assert summary_of(page, fold) == page.evaluate("(n) => tn('roles.capsSummary', n)", n), f"{key}: the summary counts {n}"
        assert panel.locator(".cap-grid").is_hidden(), f"{key}: closed, the grid is not shown"
        open_fold(page, sel + CAPS)
        assert panel.locator(".cap-grid").is_visible() and panel.locator(".cap-grid input:checked").count() == n, f"{key}: open, {n} switches on"
        close_fold(page, sel + CAPS)
    card_dots(page, "sys-roles", "#role-add")
    form = page.locator("#role-new")
    form.wait_for()
    assert form.locator(".foldable").count() == 0 and form.locator(".cap-grid").is_visible(), "the new role's form keeps its grid"
    named_buttons(page, "System settings → Roles, Capabilities closed")
    assert page.locator("#caps-list .cap-row").count() > 0 and page.locator("#caps-list .foldable").count() == 0, "Capabilities for every role stays a list"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    form.locator(".form-cancel").click()
    show_view(page, "tiles")


def test_a_guest_role_shows_the_capabilities_it_cannot_hold_off(page, case):
    """A role with the guest flag (the built-in guest) holds only the
    capabilities the server lists as a guest's (AP Apartments v1.4, D59-A,
    D60-B): each other switch shows off and cannot be changed, with why in
    its tooltip, and the summary counts only the ones that show on; another
    role's switches are as they were."""
    show_view(page, "system")
    assert wait_until(page, "document.querySelectorAll('.role-panel').length >= 6", 5), "the roles are listed"
    held = api_call("GET", "api/v1/roles")
    guest = next(r for r in held["roles"] if r["key"] == "guest")
    assert guest["guest"] and "configure" not in held["guest_capabilities"] and "configure" not in guest["capabilities"], f"the server's guest set: {held['guest_capabilities']}"
    sel = ".role-panel[data-key='guest']"
    panel = open_system_panel(page, sel)
    open_fold(page, sel + CAPS)
    why = page.evaluate("() => t('roles.guestCannot')")
    assert panel.locator(".cap-grid .switch[title='mail'], .cap-grid .switch[title^='mail:']").count() == 0, "mail is the owner's alone: no switch for another role"
    for cap in held["capabilities"]:
        key = cap["key"]
        if key == "mail":
            continue
        box = panel.locator(f".cap-grid .switch[title='{key}'] input, .cap-grid .switch[title^='{key}:'] input").first
        if key in held["guest_capabilities"]:
            assert box.is_enabled(), f"{key}: a guest role may hold it"
            assert box.is_checked() == (key in guest["capabilities"]), f"{key}: shown as the role holds it"
        else:
            assert box.is_disabled() and not box.is_checked(), f"{key}: off and unchangeable"
            assert why in (panel.locator(f".cap-grid .switch[title^='{key}:']").first.get_attribute("title") or ""), f"{key}: the tooltip says why"
    assert summary_of(page, panel.locator(".role-caps-fold")) == page.evaluate("(n) => tn('roles.capsSummary', n)", len(guest["capabilities"])), "the summary counts what shows on"
    note = panel.locator(".role-guest-note")
    assert note.is_visible() and note.inner_text().strip() == page.evaluate("() => t('roles.guestNote')"), "a visible note says why, not the tooltip alone"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    close_fold(page, sel + CAPS)
    operator = open_system_panel(page, ".role-panel[data-key='operator']")
    open_fold(page, ".role-panel[data-key='operator']" + CAPS)
    configure = operator.locator(".cap-grid .switch[title='configure'] input")
    assert configure.is_enabled() and configure.is_checked(), "operator keeps configure, changeable"
    assert operator.locator(".role-guest-note").count() == 0, "no note on another role"
    close_fold(page, ".role-panel[data-key='operator']" + CAPS)
    show_view(page, "tiles")


def test_a_guest_role_never_sends_what_it_cannot_hold(page, case):
    """A store already at 405 before the rule has configure in the rows of
    the built-in guest: the roles list is answered so (by a stub), and a save
    of the guest role sends its set without it, so that it is not refused
    for good."""
    sent = []

    def handle(route):
        req = route.request
        if req.method == "GET" and req.url.endswith("/api/v1/roles"):
            res = route.fetch()
            body = res.json()
            for r in body["roles"]:
                if r["key"] == "guest":
                    r["capabilities"] = sorted(set(r["capabilities"]) | {"configure"})
            route.fulfill(response=res, body=json.dumps(body))
        elif req.method == "PUT" and req.url.endswith("/api/v1/roles/guest"):
            sent.append(req.post_data_json)
            route.fulfill(status=200, content_type="application/json", body=json.dumps({"key": "guest", "builtin": True, "disabled": False, "guest": True, "capabilities": ["read"], "users": 0,
                                                                                         "second_factor": False, "without_second_factor": 0, "created_at": "2026-01-01T00:00:00Z", "updated_at": "2026-01-01T00:00:00Z"}))
        else:
            route.continue_()

    routed = safe_route(page, "**/api/v1/roles**", handle)
    try:
        show_view(page, "system")
        sel = ".role-panel[data-key='guest']"
        panel = open_system_panel(page, sel)
        open_fold(page, sel + CAPS)
        panel.locator(".cap-grid .switch[title='setpoint'] input").evaluate("(i) => i.click()")
        with page.expect_response(lambda res: res.request.method == "PUT" and res.url.endswith("/api/v1/roles/guest")):
            panel.locator("form button[type=submit]").click()
        assert sent, "the save was sent"
        assert sent[0]["capabilities"] == ["read", "units.read"], f"the set sent: {sent[0]}"
    finally:
        page.unroute("**/api/v1/roles**", routed)
    show_view(page, "tiles")


def test_the_count_includes_a_switch_that_shows_on_by_another(page, case, after_pages):
    """A role holding update shows restart on too, held through it, and the
    summary counts the switches that show on, following the draft: reboot
    holds restart as well, so that taking update away leaves it on."""
    sel = made_role(f"foldf{case.width}{case.lang}", after_pages, "read", "update")
    panel = open_system_panel(page, sel)
    fold = panel.locator(".role-caps-fold")
    open_fold(page, sel + CAPS)
    on = panel.locator(".cap-grid input:checked")

    def counts(n, what):
        assert wait_until(page, "document.querySelectorAll(%r).length === %d" % (sel + " .cap-grid input:checked", n), 3), f"{what}: {n} switches on"
        assert summary_of(page, fold) == page.evaluate("(n) => tn('roles.capsSummary', n)", n), f"{what}: the summary counts {n}"

    counts(3, "read, update and the restart it holds")
    assert panel.locator(".cap-grid .switch[title='restart'] input").is_checked(), "restart shows on, held"
    panel.locator(".cap-grid .switch[title='reboot'] input").evaluate("(i) => i.click()")
    counts(4, "reboot added, restart held by both")
    panel.locator(UPDATE).evaluate("(i) => i.click()")
    counts(3, "update taken away, restart still held by reboot")
    panel.locator(".cap-grid .switch[title='reboot'] input").evaluate("(i) => i.click()")
    counts(1, "reboot taken away too, restart no longer held")
    assert on.count() == 1, "read alone"
    panel.locator(".form-reset").click()
    counts(3, "reset to the stored set")
    show_view(page, "tiles")


def test_a_changed_capability_opens_the_fold_and_reset_does_not_close_it(page, case, after_pages):
    """A switch changed while the fold is closed (by script: no one can
    click into a closed fold) opens it by itself and the summary counts the
    draft; Reset puts the stored set back and leaves it open; the state is
    kept per role, as the page shows System settings again."""
    sel = made_role(f"fold{case.width}{case.lang}", after_pages, "read")
    beside = made_role(f"foldb{case.width}{case.lang}", after_pages, "read")
    panel = open_system_panel(page, sel)
    open_system_panel(page, beside)
    fold = panel.locator(".role-caps-fold")
    assert fold.evaluate("(d) => !d.open"), "closed at first"
    switch = panel.locator(UPDATE)
    switch.evaluate("(i) => i.click()")
    assert wait_until(page, "document.querySelector(%r).open" % (sel + CAPS), 3), "the changed set opens its fold"
    assert summary_of(page, fold) == page.evaluate("(n) => tn('roles.capsSummary', n)", 3), "the summary counts the draft: read, update and the restart it holds"
    assert switch.is_checked() and panel.locator("form button[type=submit]").is_enabled(), "the switch changed, Save on"
    assert page.locator(beside + CAPS).evaluate("(d) => !d.open"), "another role's Capabilities stays closed"
    panel.locator(".form-reset").click()
    assert not switch.is_checked(), "Reset takes the stored set back"
    assert fold.evaluate("(d) => d.open"), "and leaves the fold open"
    assert summary_of(page, fold) == page.evaluate("(n) => tn('roles.capsSummary', n)", 1), "the count as stored"
    show_view(page, "tiles")
    show_view(page, "system")
    panel.wait_for()
    assert page.locator(sel + CAPS).evaluate("(d) => d.open") and page.locator(beside + CAPS).evaluate("(d) => !d.open"), "each role's state kept through the redraw"
    show_view(page, "tiles")


def test_a_change_made_meanwhile_shows_its_notice_in_the_open_fold(page, case, after_pages):
    """The set changed and its fold closed again; the server then stores
    another set, and the roles read again: the fold opens by itself, with
    the notice that the set changed meanwhile inside it."""
    key = f"foldc{case.width}{case.lang}"
    sel = made_role(key, after_pages, "read")
    panel = open_system_panel(page, sel)
    open_fold(page, sel + CAPS)
    panel.locator(UPDATE).evaluate("(i) => i.click()")
    close_fold(page, sel + CAPS)
    assert panel.locator(".field-meanwhile").count() == 0, "no notice yet"
    api_call("PUT", "api/v1/roles/" + key, {"capabilities": ["read", "notifications"]})
    show_view(page, "tiles")
    show_view(page, "system")
    notice = panel.locator(".role-caps-fold .field-meanwhile")
    assert wait_until(page, "!!document.querySelector(%r)" % (sel + CAPS + " .field-meanwhile"), 5), "the notice is drawn inside the fold"
    assert page.locator(sel + CAPS).evaluate("(d) => d.open") and notice.is_visible(), "and shown: the fold opened by itself"
    notice.locator(".take-theirs").click()
    assert panel.locator(".cap-grid .switch[title='notifications'] input").is_checked(), "Take theirs takes the stored set"
    show_view(page, "tiles")


def test_the_pill_opens_the_role_and_its_capabilities(page, case, after_pages):
    """A role's set changed, the fold and the panel closed, the form left:
    the roles' pill names it, and its item opens the panel and the fold
    with the changed switch in sight."""
    sel = made_role(f"foldd{case.width}{case.lang}", after_pages, "read")
    panel = open_system_panel(page, sel)
    open_fold(page, sel + CAPS)
    panel.locator("input[name=name]").focus()  # in the form
    panel.locator(UPDATE).evaluate("(i) => i.click()")
    card_dots(page, "sys-roles").focus()  # the form left
    pill = page.locator("#sys-roles .section-pill .problems")
    assert wait_until(page, "!!document.querySelector('#sys-roles .section-pill .problems')", 5), "the roles' pill shows its disk"
    close_fold(page, sel + CAPS)
    panel.locator("> summary").click()
    assert panel.evaluate("(d) => !d.open"), "the panel closed"
    pill.locator("summary").click()
    pill.locator(".problem-action").click()
    assert wait_until(page, "document.querySelector(%r).open" % sel, 5), "the item opens the panel"
    assert wait_until(page, "document.querySelector(%r).open" % (sel + CAPS), 5), "and its Capabilities"
    assert panel.locator(UPDATE).is_checked(), "the changed switch in sight"
    panel.locator(".form-reset").click()
    show_view(page, "tiles")


def test_the_unsaved_dialog_opens_the_role_and_its_capabilities(new_context, case, watch, guard, after_pages):
    """A role's set changed, the fold and the panel closed, the page left
    for Rooms: Sign out asks first, and the dialog's button of the form
    opens System settings, the panel and its Capabilities."""
    sel = made_role(f"folde{case.width}{case.lang}", after_pages, "read")
    page = own_page(new_context, guard, watch, token=True, ready="started")
    panel = open_system_panel(page, sel)
    open_fold(page, sel + CAPS)
    panel.locator(UPDATE).evaluate("(i) => i.click()")
    close_fold(page, sel + CAPS)
    panel.locator("> summary").click()
    show_view(page, "tiles")
    sign_out(page)
    assert wait_until(page, "!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG), 5), "the dialog asks first"
    page.locator(LEAVING_DIALOG + " .dialog-form").click()
    assert wait_until(page, "document.querySelector(%r).open" % (sel + CAPS), 5), "the form's button opens the role's Capabilities"
    assert panel.evaluate("(d) => d.open"), "and its panel"
    assert panel.locator(UPDATE).is_checked(), "the changed switch in sight"
    panel.locator(".form-reset").click()
    frames(page)
