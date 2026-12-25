# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Reset password… in a user's menu ⋯, and Add a user's pair (AP
Dropdowns v1.4, Block 17; ui/src/admin/Users.tsx, ui/src/shared/
createpassword.tsx): another user's password is reset in a box that floats
from the user's ⋯, a form of the "Change" kind (D7-C) with Cancel and
Save, where a password is typed twice (one eye for both, the rule's line
and the line of the two that differ) or, in its place, a one-time code or
Key only is chosen; the user's own form has no password (D41-D). The item
is offered for another user, from a session: never for oneself, never for
an integration's user, never on a page signed in with a key. The box
starts at Password, whose Save is off until the pair is acceptable; with
the one-time code or Key only chosen, the select's hint says what
happens, the user's password stops working and its sessions end; Save
sends the code at once (D53-A, D52-C), and with Key only it asks first, in
a warning that names what the user has and loses (AP Dropdowns v1.7, Block
21, D63-B). A press of the pair's dice shows the pair as the eye does
(D62-A). Key only is offered to a holder of users for
a user who has a password, and takes the user's second factor and a
pending one-time code with the password (AP Dropdowns v1.6, D56-D); the
focus goes to the choice where the box is opened again with the code or
Key only chosen. A password is asked of the signed-in user once, and not
again for five minutes. Add a user takes the same pair, its
select starting at One-time code where the page holds a session, with Key
only a choice of its own. Test_password_rule.py, test_password_eye.py,
test_password_suggest.py and test_password_names.py hold the pair's
rule, eye, dice and names in these forms."""
import urllib.error

import pytest

from conftest import URL, api_call, status_with
from helpers import (ASK_OPEN, EYE_STATE, FACTOR_PASSWORD, INTEGRATION_USERS, INTEGRATION_UUID, OWNER_PASSWORD, PHONE_USER, answer_ask, card_dots, choose_dots,
                     boxes, enrol_factor, eye_of, fill_pair, frames, has_focus, named_buttons, new_code_shown, one_time_code_for, open_fold, own_page, page_text, proofs_of,
                     remove_user, scroll_width, settled, show_view, sign_in, sign_out, toggle_fold, wait_until)

FINE = "mxtqvzlp"
OTHER = "qzvtrwkp-41"
SHORT = "mxtqvzl"


def made(name, password=FACTOR_PASSWORD, **more):
    """A viewer of the test's own, with a password (none with password=None)."""
    remove_user(name)
    body = dict({"name": name, "role": "viewer"}, **more)
    if password:
        body["password"] = password
    api_call("POST", "api/v1/users", body)


def panel_of(name):
    return f".user-panel[data-name='{name}']"


def open_box(page, name):
    """Reset password… chosen in the ⋯ of name's panel: the panel's locator and the box's, the password in view."""
    show_view(page, "system")
    panel = page.locator(panel_of(name))
    panel.wait_for()
    choose_dots(panel, ".reset-password", own=True)
    page.locator(f"#user-{name}-password").wait_for(state="visible")
    return panel, page.locator(f"{panel_of(name)} .float.reset-password-box")


def key_only_question(page):
    """The question Save asks with Key only chosen, waited for."""
    ask = page.locator(".confirm-box.key-only-ask")
    ask.wait_for()
    return ask


def dots_of(name):
    return f"{panel_of(name)} > summary > details.dots > summary"


def box_closed(page, name):
    """The box gone from view, as Cancel, Escape or a save leave it."""
    page.locator(f"{panel_of(name)} .float.reset-password-box").wait_for(state="hidden")


@pytest.mark.fresh_session
def test_reset_password_is_offered_for_another_user_from_a_session(page, case, after_pages, reads):
    """The ⋯ of another user's panel holds Reset password… on a page signed
    in with a session; never the signed-in user's own, never an
    integration's (the list stubbed). The box floats from ⋯, below it and
    inside the window at 390 px too, with no horizontal scroll, the focus
    in its password; Escape and Cancel close it and give the focus back to
    ⋯, and what was typed is kept by Escape and gone by Cancel."""
    name = f"rp-offer-{case.width}-{case.lang}"
    made(name)
    after_pages(lambda: remove_user(name))
    reads.change("**/api/v1/users", lambda body: body + INTEGRATION_USERS)
    try:
        show_view(page, "system")
        mine = page.evaluate("state.me.user.name")
        for who, offered in ((name, 1), (mine, 0), (PHONE_USER, 0), (INTEGRATION_UUID + ":", 0)):
            at = page.locator(panel_of(who))
            at.wait_for()
            assert at.locator("> summary .reset-password").count() == offered, f"{who}: Reset password… offered: {offered}"
        panel, box = open_box(page, name)
        field = f"user-{name}-password"
        assert has_focus(page, "#" + field, 3), "the focus in the password"
        held, got = settled(page, lambda: boxes(page, box, dots_of(name)), lambda g: g[0]["y"] >= g[1]["y"] + g[1]["height"] - 1)
        assert held, f"the box floats under ⋯: {got}"
        b = got[0]
        assert b["x"] >= -0.5 and b["x"] + b["width"] <= case.width + 0.5, f"the box inside the window: {b}"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        assert panel.locator(f"form.user-form #user-{name}-password").count() == 0, "the user's own form holds no password"
        named_buttons(page, "Reset password…")
        fill_pair(page, field, FINE)
        page.keyboard.press("Escape")
        box_closed(page, name)
        assert has_focus(page, dots_of(name), 3), "Escape gives the focus back to ⋯"
        choose_dots(panel, ".reset-password", own=True)
        page.locator("#" + field).wait_for(state="visible")
        assert page.locator("#" + field).input_value() == FINE, "what was typed is kept"
        assert has_focus(page, "#" + field, 3), "the focus in the password as the box opens again"
        panel.locator("form.reset-password .form-cancel").click()
        box_closed(page, name)
        assert has_focus(page, dots_of(name), 3), "Cancel gives the focus back to ⋯"
        choose_dots(panel, ".reset-password", own=True)
        assert page.locator("#" + field).input_value() == "", "Cancel took what was typed away"
        page.keyboard.press("Escape")
    finally:
        reads.clear("**/api/v1/users")
    show_view(page, "tiles")


def test_a_page_signed_in_with_a_key_has_no_reset_password(new_context, case, watch, guard, after_pages):
    """A page signed in with a key (the server asks the password of a way
    in a key may not give, and a one-time code is a session's to make) is
    offered no Reset password… for another user."""
    name, boss = f"rp-keyed-{case.width}-{case.lang}", f"rp-keyboss-{case.width}-{case.lang}"
    made(name)
    made(boss, role="owner")
    after_pages(lambda: remove_user(name), lambda: remove_user(boss))
    key = api_call("POST", f"api/v1/users/{boss}/tokens", {"label": "ui-test"})["token"]
    page = own_page(new_context, guard, watch, token=key, ready="started")
    show_view(page, "system")
    panel = page.locator(panel_of(name))
    panel.wait_for()
    panel.locator("> summary").first.click()
    panel.locator(".remove-user").wait_for(state="attached")
    assert panel.locator(".reset-password").count() == 0, "no Reset password… on a page signed in with a key"
    page.close()


@pytest.mark.fresh_session
def test_the_pair_and_its_save(page, case, after_pages):
    """The box starts at Password with Save off; the options are One-time
    code, Password and Key only; a first field alone, or a pair that
    differs, keeps Save off, the line under the repetition saying that they
    differ; one eye, the first field's, shows both and hides the
    repetition; the rule's line is the first field's; an acceptable pair
    turns Save on, and Save registers it and sends one PUT, the page
    asking nothing (the session's password just entered); the box closes."""
    name = f"rp-pair-{case.width}-{case.lang}"
    made(name)
    after_pages(lambda: remove_user(name))
    puts = proofs_of(page, f"/users/{name}")
    panel, box = open_box(page, name)
    field = f"user-{name}-password"
    save = panel.locator("form.reset-password button[type=submit]")
    how = page.locator(f"#user-{name}-how")
    assert how.input_value() == "password", "the box starts at Password"
    assert how.locator("option").evaluate_all("(os) => os.map((o) => o.value)") == ["code", "password", "keys"], "its options"
    assert save.is_disabled(), "Save is off while nothing is typed"
    page.locator("#" + field).fill(SHORT)
    assert wait_until(page, f"document.getElementById('{field}-rule').textContent === t('password.tooShort')", 5), "the rule's line, under the first field"
    page.locator("#" + field).fill(FINE)
    assert save.is_disabled(), "Save is off with the repetition empty"
    page.locator(f"#{field}-again").fill(FINE + "x")
    assert wait_until(page, f"document.getElementById('{field}-again-problem').textContent === t('setup.mismatch')", 5), "the two differ: said under the repetition"
    assert save.is_disabled(), "Save is off while they differ"
    assert panel.locator("form.reset-password .pw-eye").count() == 1, "one eye for both"
    eye_of(page, field).click()
    assert page.evaluate(EYE_STATE, field)["type"] == "text", "the eye shows the password"
    assert page.locator(f"#{field}-again").is_hidden(), "and hides the repetition, which holds the same"
    eye_of(page, field).click()
    assert page.locator(f"#{field}-again").is_visible(), "the repetition is back as the password is hidden"
    fill_pair(page, field, FINE)
    assert wait_until(page, f"!document.querySelector(\"{panel_of(name)} form.reset-password button[type=submit]\").disabled", 5), "Save is on"
    assert not puts, f"nothing sent before Save: {puts}"
    save.click()
    box_closed(page, name)
    assert wait_until(page, "!document.querySelector('dialog.password-ask[open]')", 5) and [proof for _, proof in puts] == [False], \
        f"one PUT, nothing asked: {puts}"
    user = api_call("GET", f"api/v1/users/{name}")
    assert user["has_password"] and user["auth_version"] == 2, f"the password registered by OPAQUE: {user}"
    assert has_focus(page, dots_of(name), 3), "the focus back on ⋯"
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_the_password_is_asked_once(page, case, watch, after_pages):
    """The session's password mark forgotten, a save of a password in the
    box asks the signed-in user's own password in the page's dialog, the
    PUT sent once more with the proof; a second save within five minutes
    is not asked."""
    name = f"rp-asked-{case.width}-{case.lang}"
    made(name)
    after_pages(lambda: remove_user(name))
    watch.expected.append((f"/api/v1/users/{name}", 403))  # the ask is the test's
    puts = proofs_of(page, f"/users/{name}")
    page.evaluate("() => api('DELETE', '/api/v1/me/password-mark')")
    panel, box = open_box(page, name)
    field = f"user-{name}-password"
    fill_pair(page, field, FINE)
    panel.locator("form.reset-password button[type=submit]").click()
    answer_ask(page, "owner", OWNER_PASSWORD)
    box_closed(page, name)
    assert [proof for _, proof in puts] == [False, True], f"asked once, the PUT sent once more with the proof: {puts}"
    panel, box = open_box(page, name)
    fill_pair(page, field, OTHER)
    panel.locator("form.reset-password button[type=submit]").click()
    box_closed(page, name)
    frames(page)
    assert not page.evaluate(ASK_OPEN), "not asked again"
    assert [proof for _, proof in puts] == [False, True, False], f"the second PUT is sent without a proof, and taken: {puts}"
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_one_time_code_instead_of_the_password(page, case, after_pages):
    """One-time code chosen: the hint says that the password stops working,
    the sessions end and the user signs in with the code shown next; the
    pair is hidden, Save on at once and sends at once; the code is shown
    once and signs the user in; the password is gone and the user's
    session has ended. For a user without a password the hint does not say
    that the password stops working."""
    name, bare = f"rp-code-{case.width}-{case.lang}", f"rp-codebare-{case.width}-{case.lang}"
    made(name)
    made(bare, password=None)
    after_pages(lambda: remove_user(name), lambda: remove_user(bare))
    session = api_call("POST", "api/v1/login", {"user": name, "password": FACTOR_PASSWORD})["token"]
    assert status_with(session) == 200, "the user's session"
    panel, box = open_box(page, name)
    save = panel.locator("form.reset-password button[type=submit]")
    assert save.is_disabled(), "Save is off at first"
    page.locator(f"#user-{name}-how").select_option("code")
    hint = page.locator(f"#user-{name}-how-hint")
    assert hint.inner_text() == page.evaluate("(name) => t('users.resetCodeHint', { name })", name), "the choice says what happens"
    assert page.locator(f"#user-{name}-password").is_hidden(), "no password to type"
    assert save.is_enabled(), "Save is on at once"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    save.click()
    code = new_code_shown(page)
    assert not api_call("GET", f"api/v1/users/{name}")["has_password"], "the password is gone"
    try:
        api_call("POST", "api/v1/login", {"user": name, "password": FACTOR_PASSWORD})
        raise AssertionError("the old password still signs in")
    except urllib.error.HTTPError as e:
        assert e.code in (401, 403), f"the old password is refused: {e.code}"
    assert status_with(session) == 401, "the user's session has ended"
    assert api_call("POST", "api/v1/login/code", {"user": name, "code": code})["second"] == "password", "the code signs in"
    panel, box = open_box(page, bare)
    page.locator(f"#user-{bare}-how").select_option("code")
    hint = page.locator(f"#user-{bare}-how-hint")
    assert hint.inner_text() == page.evaluate("(name) => t('users.resetCodeHintNoPassword', { name })", bare), "no password to stop working: not said"
    assert hint.inner_text() != page.evaluate("(name) => t('users.resetCodeHint', { name })", bare), "the other words"
    page.keyboard.press("Escape")
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_key_only_removes_the_password_and_the_second_factor(page, case, after_pages):
    """Key only is offered to a holder of users for a user who has a
    password, named so, its hint saying that the password, the second factor
    and a pending one-time code are removed, the sessions end and the API
    keys stay; Save asks first, and its Yes sends an empty password, no
    password asked of the signed-in user (a removal is not), and the user
    keeps its key and loses its password, its second factor and its session
    (AP Dropdowns v1.6, D56-D; v1.7, D63-B). The box opened again
    after Escape with Key only chosen puts the focus in the choice, the
    password being hidden. It is not offered for a user without a password."""
    name, bare = f"rp-keys-{case.width}-{case.lang}", f"rp-bare-{case.width}-{case.lang}"
    made(name)
    made(bare, password=None)
    after_pages(lambda: remove_user(name), lambda: remove_user(bare))
    session = api_call("POST", "api/v1/login", {"user": name, "password": FACTOR_PASSWORD})["token"]
    enrol_factor(name, session, password=FACTOR_PASSWORD)
    key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui-test-keep"})["token"]
    assert api_call("GET", f"api/v1/users/{name}")["second_factor"], "the user has a second factor"
    puts = proofs_of(page, f"/users/{name}")
    panel, box = open_box(page, name)
    how = page.locator(f"#user-{name}-how")
    option = how.locator("option[value=keys]")
    assert option.inner_text() == page.evaluate("t('users.keyOnlyRemoveOption')"), "named so"
    how.select_option("keys")
    hint = page.locator(f"#user-{name}-how-hint")
    assert hint.inner_text() == page.evaluate("(name) => t('users.keyOnlyRemoveHint', { name })", name), "the hint says what happens"
    assert page.locator(f"#user-{name}-password").is_hidden(), "no password to type"
    save = panel.locator("form.reset-password button[type=submit]")
    assert save.is_enabled(), "Save is on at once"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    page.keyboard.press("Escape")
    box_closed(page, name)
    choose_dots(panel, ".reset-password", own=True)
    how.wait_for(state="visible")
    assert has_focus(page, f"#user-{name}-how", 3), "the focus in the choice as the box opens again, the password hidden"
    assert how.input_value() == "keys", "the choice is kept"
    save.click()
    key_only_question(page).locator(".confirm-yes").click()
    box_closed(page, name)
    user = api_call("GET", f"api/v1/users/{name}")
    assert not user["has_password"], f"the password removed: {user}"
    assert not user.get("second_factor"), f"the second factor removed with it: {user}"
    assert puts and puts[-1] == ({"password": ""}, False), f"an empty password sent, no proof asked: {puts}"
    assert status_with(session) == 401, "the session has ended"
    assert status_with(key) == 200, "the API key stays"
    panel, box = open_box(page, bare)
    values = page.locator(f"#user-{bare}-how option").evaluate_all("(os) => os.map((o) => o.value)")
    assert values == ["code", "password"], f"no Key only for a user without a password: {values}"
    page.keyboard.press("Escape")
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_key_only_takes_a_pending_one_time_code_too(page, case, after_pages):
    """A user with a password and a one-time code made for it (Prepare
    2FA…) that has not been used: Key only removes the password and the
    code, the user's record afterwards holding neither (AP Dropdowns v1.6,
    D56-D)."""
    name = f"rp-keycode-{case.width}-{case.lang}"
    made(name)
    after_pages(lambda: remove_user(name))
    one_time_code_for(name)
    assert api_call("GET", f"api/v1/users/{name}").get("setup_code_expires_at"), "a code is pending"
    panel, box = open_box(page, name)
    page.locator(f"#user-{name}-how").select_option("keys")
    panel.locator("form.reset-password button[type=submit]").click()
    key_only_question(page).locator(".confirm-yes").click()
    box_closed(page, name)
    user = api_call("GET", f"api/v1/users/{name}")
    assert not user["has_password"], f"the password removed: {user}"
    assert not user.get("setup_code_expires_at"), f"the pending code removed with it: {user}"
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_key_only_asks_first_naming_what_goes(page, case, reads, after_pages):
    """Save with Key only chosen asks first (AP Dropdowns v1.7, Block 21,
    D63-B): a warning that floats from Save, inside the window at 390 px
    too, whose text names what the user has and loses, the password alone,
    or with it the second factor, a pending one-time code or both (the
    last read from a stubbed list), and says that the sessions end and the
    API keys stay, and whose Yes names the act; Cancel and Escape send
    nothing and give Save the focus back, the box still open; Yes sends an
    empty password once. Fails on the page before, whose Save sent at once."""
    texts = {"pw": "users.keyOnlyConfirm", "fa": "users.keyOnlyConfirmFactor", "code": "users.keyOnlyConfirmCode", "both": "users.keyOnlyConfirmBoth"}
    names = {kind: f"rp-ask{kind}-{case.width}-{case.lang}" for kind in texts}
    for name in names.values():
        made(name)
    after_pages(*[lambda name=name: remove_user(name) for name in names.values()])
    session = api_call("POST", "api/v1/login", {"user": names["fa"], "password": FACTOR_PASSWORD})["token"]
    enrol_factor(names["fa"], session, password=FACTOR_PASSWORD)
    one_time_code_for(names["code"])
    reads.change("**/api/v1/users", lambda body: [dict(u, second_factor=True, setup_code_expires_at="2099-01-01T00:00:00Z")
                                                  if u.get("name") == names["both"] else u for u in body])
    try:
        for kind, name in names.items():
            puts = proofs_of(page, f"/users/{name}")
            panel, box = open_box(page, name)
            page.locator(f"#user-{name}-how").select_option("keys")
            save = panel.locator("form.reset-password button[type=submit]")
            save_is = f"{panel_of(name)} form.reset-password button[type=submit]"
            save.click()
            ask = key_only_question(page)
            assert ask.locator(".confirm-text").inner_text().strip() == page.evaluate("([key, name]) => t(key, { name })", [texts[kind], name]), \
                f"{kind}: what goes is named"
            assert ask.locator(".confirm-yes").inner_text() == page_text(page, "users.removePassword"), "the Yes names the act"
            assert "confirm-warning" in ask.get_attribute("class"), "a warning"
            b = ask.bounding_box()
            assert b["x"] >= -0.5 and b["x"] + b["width"] <= case.width + 0.5, f"{kind}: inside the window: {b}"
            assert scroll_width(page) <= case.width, f"{kind}: no horizontal scroll"
            ask.locator(".confirm-no").click()
            ask.wait_for(state="hidden")
            assert has_focus(page, save_is, 3), f"{kind}: Cancel gives Save the focus back"
            save.click()
            key_only_question(page)
            page.keyboard.press("Escape")
            ask.wait_for(state="hidden")
            assert has_focus(page, save_is, 3), f"{kind}: Escape gives Save the focus back"
            assert box.is_visible(), f"{kind}: the box stays"
            assert not puts, f"{kind}: nothing sent: {puts}"
            if kind == "pw":
                save.click()
                key_only_question(page).locator(".confirm-yes").click()
                box_closed(page, name)
                assert puts == [({"password": ""}, False)], f"sent once, an empty password: {puts}"
                assert not api_call("GET", f"api/v1/users/{name}")["has_password"], "the password removed"
            else:
                page.keyboard.press("Escape")
                box_closed(page, name)
    finally:
        reads.clear("**/api/v1/users")
    show_view(page, "tiles")


def dice_shows_the_pair(page, field, again, save=None):
    """The dice beside field, the pair's first, pressed: the suggestion shown
    as text in field, the eye pressed, the repetition again hidden and
    holding it, and save, where given, on; a key typed in field keeps the
    pair shown, the repetition following; the eye then hides both and empties
    the repetition (AP Dropdowns v1.7, Block 21, D62-A)."""
    repetition = page.locator("#" + again)
    page.locator(f".pw-box:has(> #{field}) > .pw-dice").click()
    assert wait_until(page, f"document.getElementById('{field}').type === 'text' && document.getElementById('{field}').value !== ''", 5), \
        f"{field}: the suggestion shown as text"
    frames(page)
    suggestion = page.locator("#" + field).input_value()
    assert page.evaluate(EYE_STATE, field)["pressed"] == "true", f"{field}: the eye pressed"
    assert repetition.is_hidden() and repetition.input_value() == suggestion, f"{field}: the repetition hidden, holding the same"
    if save:
        assert save.is_enabled(), f"{field}: Save is on"
    page.locator("#" + field).press("End")
    page.locator("#" + field).press_sequentially("x")
    frames(page)
    assert page.evaluate(EYE_STATE, field)["type"] == "text" and repetition.is_hidden() and repetition.input_value() == suggestion + "x", \
        f"{field}: a key keeps the pair shown, the repetition following"
    eye_of(page, field).click()
    frames(page)
    assert page.evaluate(EYE_STATE, field)["type"] == "password" and repetition.is_visible() and repetition.input_value() == "", \
        f"{field}: the eye hides both and empties the repetition"


@pytest.mark.fresh_session
def test_the_dice_shows_the_pair_as_the_eye_does(page, case, after_pages):
    """In a user's Reset password… box and in My profile's Change password
    a press of the dice shows the pair as the eye's press does
    (dice_shows_the_pair). Fails on the page before, whose repetition stayed
    in view after a press, and whose first key hid the suggestion."""
    name = f"rp-dice-{case.width}-{case.lang}"
    made(name)
    after_pages(lambda: remove_user(name))
    panel, box = open_box(page, name)
    field = f"user-{name}-password"
    save = panel.locator("form.reset-password button[type=submit]")
    dice_shows_the_pair(page, field, field + "-again", save)
    assert save.is_disabled(), "Save is off with the repetition emptied"
    panel.locator("form.reset-password .form-cancel").click()
    box_closed(page, name)
    show_view(page, "profile")
    open_fold(page, "#me-password")
    page.locator("#me-new").wait_for(state="visible")
    dice_shows_the_pair(page, "me-new", "me-again")
    page.locator("#me-password-form .form-reset").click()
    toggle_fold(page, "#me-password")
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_key_only_says_that_a_provider_sign_in_stays(page, case, reads, after_pages):
    """For a user that signs in through a provider too (the list stubbed:
    the page reads has_provider) the hint of Key only adds that a sign-in
    through a provider stays (D56-D)."""
    name = f"rp-prov-{case.width}-{case.lang}"
    made(name)
    after_pages(lambda: remove_user(name))
    reads.change("**/api/v1/users", lambda body: [dict(u, has_provider=True) if u.get("name") == name else u for u in body])
    try:
        show_view(page, "system")
        panel, box = open_box(page, name)
        page.locator(f"#user-{name}-how").select_option("keys")
        hint = " ".join(page.locator(f"#user-{name}-how-hint").inner_text().split())
        want = page.evaluate("(name) => t('users.keyOnlyRemoveHint', { name }) + ' ' + t('users.keyOnlyRemoveProvider')", name)
        assert hint == want, f"the hint says that a provider sign-in stays: {hint!r}"
        page.keyboard.press("Escape")
    finally:
        reads.clear("**/api/v1/users")
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_key_only_is_for_a_holder_of_users_alone(page, new_context, case, watch, guard, after_pages):
    """A manager (guests and passwords, no users) is offered Reset password…
    for a user with a password, the password and the code in its box and no
    Key only, which takes more than a password (the server refuses it,
    capability users); the owner is offered it for the same user (AP
    Dropdowns v1.6, D56-D)."""
    name, mgr = f"rp-solo-{case.width}-{case.lang}", f"rp-mgr-{case.width}-{case.lang}"
    made(name)
    made(mgr, "mgr-pass-1", role="manager")
    after_pages(lambda: remove_user(name), lambda: remove_user(mgr))
    panel, box = open_box(page, name)
    values = page.locator(f"#user-{name}-how option").evaluate_all("(os) => os.map((o) => o.value)")
    assert "keys" in values, f"the owner holds users: Key only offered: {values}"
    page.keyboard.press("Escape")
    other = own_page(new_context, guard, watch)
    other.goto(URL)
    sign_in(other, mgr, "mgr-pass-1")
    panel, box = open_box(other, name)
    values = other.locator(f"#user-{name}-how option").evaluate_all("(os) => os.map((o) => o.value)")
    assert "password" in values and "keys" not in values, f"the manager's box offers no Key only: {values}"
    assert other.locator(f"#user-{name}-how option[value=keys]").count() == 0, "no option of Key only at all"
    other.keyboard.press("Escape")
    sign_out(other)
    other.close()


@pytest.mark.fresh_session
def test_add_a_user_takes_the_pair_and_its_form_has_no_password(page, case, after_pages):
    """Add a user: the select starts at One-time code (the page holds a
    session) with Password and Key only beside it; Password shows the pair
    with one eye, a repetition that differs refused, nothing sent, the
    focus in it; both fields empty refused as missing; a pair made alike
    creates the user with its password; the new user's own form has no
    password and its Save and Reset work; Key only creates a user without
    a password, its hint saying so."""
    names = [f"rp-new-{case.width}-{case.lang}", f"rp-newkeys-{case.width}-{case.lang}"]
    for n in names:
        remove_user(n)
    after_pages(*[lambda n=n: remove_user(n) for n in names])
    posts = proofs_of(page, "/api/v1/users", "POST")
    show_view(page, "system")
    card_dots(page, "sys-users", "#user-add")
    how = page.locator("#user-new-how")
    how.wait_for()
    assert how.input_value() == "code", "a one-time code at first"
    assert how.locator("option").evaluate_all("(os) => os.map((o) => o.value)") == ["code", "password", "keys"], "Password and Key only beside it"
    how.select_option("password")
    page.locator("#user-new-password-again").wait_for(state="visible")
    assert page.locator("#user-new .pw-eye").count() == 1, "one eye for the pair"
    page.locator("#user-new-name").fill(names[0])
    page.locator("#user-new button[type=submit]").click()
    assert wait_until(page, "document.getElementById('users-msg').textContent === t('login.missing')", 5), "both fields empty: refused as missing"
    page.locator("#user-new-password").fill(FINE)
    page.locator("#user-new-password-again").fill(FINE + "x")
    page.locator("#user-new button[type=submit]").click()
    assert wait_until(page, "document.getElementById('user-new-password-again-problem').textContent === t('setup.mismatch')", 5), "the two differ: said"
    assert page.evaluate("document.activeElement.id") == "user-new-password-again", "the focus in the repetition"
    assert not posts, f"nothing sent: {posts}"
    fill_pair(page, "user-new-password", FINE)
    page.locator("#user-new button[type=submit]").click()
    assert wait_until(page, "!document.querySelector('#user-new form')", 10), "the user is added"
    user = api_call("GET", f"api/v1/users/{names[0]}")
    assert user["has_password"] and user["auth_version"] == 2, f"with its password: {user}"
    panel = page.locator(panel_of(names[0]))
    panel.wait_for()
    panel.locator("> summary").first.click()
    assert panel.locator("form.user-form input[type=password]").count() == 0, "its form holds no password"
    display = panel.locator("form.user-form input[name=display_name]")
    display.fill("Ruled")
    panel.locator("form.user-form .form-reset").click()
    assert display.input_value() == "", "Reset takes the change back"
    display.fill("Ruled")
    panel.locator("form.user-form button[type=submit]").click()
    assert wait_until(page, f"document.querySelector(\"{panel_of(names[0])} input[name=display_name]\").value === 'Ruled'", 5)
    assert api_call("GET", f"api/v1/users/{names[0]}")["display_name"] == "Ruled", "Save works"
    card_dots(page, "sys-users", "#user-add")
    page.locator("#user-new-how").select_option("keys")
    hint = page.locator("#user-new-how-hint")
    assert hint.inner_text() == page_text(page, "users.keyOnlyHint"), "Key only says what it makes"
    assert page.locator("#user-new-password").is_hidden(), "no pair then"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    page.locator("#user-new-name").fill(names[1])
    page.locator("#user-new button[type=submit]").click()
    assert wait_until(page, "!document.querySelector('#user-new form')", 10), "a user with keys only is added, asked nothing (D58-A)"
    assert not api_call("GET", f"api/v1/users/{names[1]}")["has_password"], "without a password"
    show_view(page, "tiles")
