# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The password asked again (AP KeyLife v1.3, Block 9; docs/api-v1.md,
"The password asked again"; docs/ui.md): a change that gives access, made
on a page signed in by a key, is refused 403 password_needed, and the
page asks for the user's password in its dialog, a wrong one said there,
the right one sending the change once more with its proof; the next
change asks again. A page whose session had its password just entered
(fresh_session) is not asked; in the app, a page leaving the screen
makes the server forget that; a user with keys alone is told who can
give it a password."""
import json
import urllib.error

import pytest

from conftest import URL, address_failures, api_call, fresh_session, password_proof
from helpers import ASK_OPEN, OWNER_PASSWORD, answer_ask, frames, named_buttons, proofs_of, scroll_width, show_view, wait_rooms, wait_until
from test_connect import FAKE_BRIDGE
from test_users import keys_only_page, remove_user, revoke_keys

KEY_TOKENS = "/users/operator/tokens/"


def operator_panel(page):
    """System settings → Users, the operator's panel open; the panel."""
    show_view(page, "system")
    panel = page.locator(".user-panel[data-name='operator']")
    panel.wait_for()
    panel.locator("summary").click()
    return panel


def key_form(panel, key):
    """In the panel, key's Change… form opened; the form."""
    row = panel.locator(f".user-tokens li[data-id='{key['id']}']")
    row.wait_for()
    row.locator(".change-key").click()
    form = row.locator("form.token-change")
    form.wait_for()
    return form


def kept(key):
    """Whether the operator's key is kept while unused, as the server
    stores it."""
    stored = [tk for tk in api_call("GET", "api/v1/users/operator/tokens") or [] if tk["id"] == key["id"]]
    return bool(stored and stored[0].get("idle_exempt"))


def test_a_pasted_key_is_asked_at_every_change(page, case, watch):
    """With the suite's key, a key's Keep while unused saved is asked for
    the owner's password in the dialog, which has the focus in its field
    and names the user; a wrong password is said in the dialog, the
    sign-in's own words, the field emptied; the right one sends the PUT
    once more, the one PUT that carries the proof, and the key is kept,
    the address's failed checks forgotten. The next change asks again:
    Cancel closes the dialog, the users' line says why the change was
    not made, and the key stays as it was."""
    prefix = f"ui-test-ask-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "plain"})
    watch.expected += [(f"{KEY_TOKENS}{key['id']}", 403), ("/api/v1/login", 401)]  # the asks and the wrong password are the test's
    puts = proofs_of(page, KEY_TOKENS)
    try:
        panel = operator_panel(page)
        form = key_form(panel, key)
        form.locator("label.switch .slider").click()
        form.locator("button[type=submit]").click()
        assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
        ask = page.locator("dialog.password-ask")
        assert ask.locator("h3").inner_text() == page.evaluate("t('passwordAsk.title')"), "its title"
        named_buttons(page, "the password asked")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the dialog"
        page.locator("#password-ask-input").fill("not-the-password")
        with page.expect_response(lambda r: r.url.endswith("/api/v1/login") and r.status == 401):
            ask.locator("button[type=submit]").click()
        wrong = page.evaluate("t('login.wrong')")
        assert wait_until(page, "document.querySelector('dialog.password-ask .password-ask-error').textContent === %r" % wrong, 5), \
            f"the wrong password said in the dialog: {ask.locator('.password-ask-error').text_content()!r}"
        assert page.evaluate(ASK_OPEN) and page.locator("#password-ask-input").input_value() == "", "the dialog stays, its field emptied"
        assert puts == [({"idle_exempt": True}, False)], f"nothing sent again for a wrong password: {puts}"
        with page.expect_response(lambda r: r.request.method == "PUT" and KEY_TOKENS in r.url and r.status == 200):
            answer_ask(page, "owner", OWNER_PASSWORD)
        assert puts == [({"idle_exempt": True}, False), ({"idle_exempt": True}, True)], f"the one PUT with the proof: {puts}"
        assert kept(key), "the key kept while unused"
        assert not address_failures(), "the right password forgets the wrong one's failed check"

        # the next change asks again; Cancel makes none
        assert wait_until(page, "!document.querySelector(%r)" % f"li[data-id='{key['id']}'] form.token-change", 5), "the form closed once saved"
        form = key_form(panel, key)
        form.locator("label.switch .slider").click()
        form.locator("button[type=submit]").click()
        assert wait_until(page, ASK_OPEN, 5), "asked again"
        page.locator("dialog.password-ask .form-cancel").click()
        assert wait_until(page, "!" + ASK_OPEN, 5), "Cancel closes the dialog"
        said = page.evaluate("t('err.password_needed', { user: 'owner', way: 'password' })")
        assert wait_until(page, "document.getElementById('users-msg').textContent.includes(%r)" % said, 5), \
            f"the users' line says why: {page.locator('#users-msg').text_content()!r}"
        assert len(puts) == 3 and not puts[2][1], f"no proof sent: {puts}"
        assert kept(key), "the key as it was"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_an_old_password_with_the_sign_in_off_is_said(page, case, watch):
    """With the password sign-in off, the owner's password, of version 1,
    is no longer checked: the dialog says that the password may be of the
    old kind and is to be changed in My profile first, rather than only
    that it is wrong (AP KeyLife v1.3, Block 9). The switch is turned on
    again with a session signed in before it went off."""
    prefix = f"ui-test-old-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "plain"})
    watch.expected += [(f"{KEY_TOKENS}{key['id']}", 403), ("/api/v1/login/finish", 401)]
    session = fresh_session()
    api_call("PUT", "api/v1/settings", {"auth.password_login": False})
    try:
        form = key_form(operator_panel(page), key)
        form.locator("label.switch .slider").click()
        form.locator("button[type=submit]").click()
        assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
        page.locator("#password-ask-input").fill(OWNER_PASSWORD)
        page.locator("dialog.password-ask button[type=submit]").click()
        said = page.evaluate("t('passwordAsk.wrongOrOld')")
        assert wait_until(page, "document.querySelector('dialog.password-ask .password-ask-error').textContent === %r" % said, 10), \
            f"the old kind said: {page.locator('dialog.password-ask .password-ask-error').text_content()!r}"
        page.locator("dialog.password-ask .form-cancel").click()
        assert wait_until(page, "!" + ASK_OPEN, 5), "Cancel closes the dialog"
        assert not kept(key), "the key as it was"
    finally:
        api_call("PUT", "api/v1/settings", {"auth.password_login": None}, token=session)
        password_proof("owner", OWNER_PASSWORD)  # the owner's failed sign-in forgotten
        revoke_keys(prefix)
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_password_just_entered_is_not_asked(page, case):
    """A page whose session had its password entered in the last five
    minutes (fresh_session) saves Keep while unused at once: one PUT,
    without a proof, and no dialog."""
    prefix = f"ui-test-fresh-{case.width}-{case.lang}-"
    revoke_keys(prefix)
    key = api_call("POST", "api/v1/users/operator/tokens", {"label": prefix + "plain"})
    puts = proofs_of(page, KEY_TOKENS)
    try:
        assert page.evaluate("state.me.token.kind") == "session", "the page holds a session"
        form = key_form(operator_panel(page), key)
        form.locator("label.switch .slider").click()
        with page.expect_response(lambda r: r.request.method == "PUT" and KEY_TOKENS in r.url and r.status == 200):
            form.locator("button[type=submit]").click()
        assert puts == [({"idle_exempt": True}, False)], f"one PUT, no proof: {puts}"
        assert not page.evaluate(ASK_OPEN), "nothing asked"
        assert kept(key), "the key kept while unused"
    finally:
        revoke_keys(prefix)
    show_view(page, "tiles")


def test_the_app_forgets_the_password_as_it_leaves_the_screen(new_context, case, watch, guard):
    """In the app (fake_bridge.js), a page whose session had its password
    just entered sends DELETE api/v1/me/password-mark as it is hidden
    (D38-A), and the session's next change that gives access is asked
    for the password."""
    session = fresh_session()
    ctx = new_context()
    ctx.add_init_script(f"window.__fakeBridgeConfig = {json.dumps({'kind': 'server', 'token': session})};")
    ctx.add_init_script(path=FAKE_BRIDGE)
    page = ctx.new_page()
    guard.page = page
    page.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
    page.goto(URL)
    wait_rooms(page)
    assert page.evaluate("!!appBridge()") and page.evaluate("state.me.token.kind") == "session", "the app's page holds the session"
    with page.expect_response(lambda r: r.request.method == "DELETE" and r.url.endswith("/api/v1/me/password-mark")) as forgot:
        page.evaluate("""() => {
          Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true });
          document.dispatchEvent(new Event('visibilitychange'));
        }""")
    assert forgot.value.status == 204, f"forgotten: {forgot.value.status}"
    with pytest.raises(urllib.error.HTTPError) as refused:
        api_call("PUT", "api/v1/settings", {"auth.key_idle_days": 7}, token=session)
    answer = json.loads(refused.value.read() or b"{}")
    assert refused.value.code == 403 and answer.get("code") == "password_needed", f"the next change asked: {refused.value.code} {answer}"
    assert api_call("GET", "api/v1/settings")["auth.key_idle_days"]["value"] == "0", "and not made"


def test_a_user_with_keys_alone_is_told_who_can_help(new_context, case, watch, guard):
    """A user with keys alone, the owner having a password (OWNER_PASSWORD),
    changing its own key's end date in My profile, is told in the dialog
    who can give it a password (way none), with Close alone, which makes
    no change."""
    name = f"askkeys-{case.width}-{case.lang}"
    try:
        page = keys_only_page(new_context, guard, watch, name)
        own = page.evaluate("state.me.token.id")
        puts = proofs_of(page, "/tokens/")
        show_view(page, "profile")
        row = page.locator(f"#profile-tokens li[data-id='{own}']")
        row.wait_for()
        row.locator(".change-key").click()
        form = row.locator("form.token-change")
        form.wait_for()
        form.locator(".token-end-input").fill("2031-02-03T12:30")
        form.locator("button[type=submit]").click()
        assert wait_until(page, ASK_OPEN, 5), "asked in the dialog"
        ask = page.locator("dialog.password-ask")
        assert ask.locator(".password-ask-text").inner_text() == page.evaluate("(user) => t('passwordAsk.noneText', { user })", name), \
            f"who can give it a password: {ask.locator('.password-ask-text').inner_text()!r}"
        assert ask.locator("input").count() == 0 and ask.locator("button[type=submit]").count() == 0, "nothing to enter"
        close = ask.locator(".form-cancel")
        assert close.inner_text().strip() == page.evaluate("t('action.close')"), "Close"
        close.click()
        assert wait_until(page, "!" + ASK_OPEN, 5), "Close closes the dialog"
        assert len(puts) == 1 and not puts[0][1], f"the one PUT, asked: {puts}"
        stored = [tk for tk in api_call("GET", f"api/v1/users/{name}/tokens") or [] if tk["id"] == own]
        assert stored and "expires_at" not in stored[0], f"no end date made: {stored}"
    finally:
        remove_user(name)


# The dialog cancelled and asked for again before the browser has sent the
# first one's close event, which Chromium sends with the next frame: drawn
# closed, a task later, asked again. window.__second says whether the
# second ask still waits.
ASK_AGAIN_AT_ONCE = """async (user) => {
  document.querySelector('dialog.password-ask .actions .form-cancel').click();
  await new Promise((done) => setTimeout(done, 0));
  window.__second = 'waiting';
  MassimoParts.askPassword({ user, way: 'first' }).then(() => { window.__second = 'answered'; });
}"""


def test_an_ask_right_after_a_cancel_stays(page, case):
    """The dialog cancelled and another change asking before the browser has
    told of the close: the second dialog opens and stays, its Cancel
    answering it. Fails on the page before: the first dialog's late close
    event cancelled the second."""
    page.evaluate("() => { MassimoParts.askPassword({ user: 'ask-first', way: 'first' }); }")
    page.locator("#password-ask-new").wait_for(state="visible")
    page.evaluate(ASK_AGAIN_AT_ONCE, "ask-second")
    frames(page)
    assert page.evaluate("window.__second") == "waiting" and page.evaluate(ASK_OPEN), \
        f"the second ask stays open: {page.evaluate('window.__second')}"
    page.locator("dialog.password-ask .actions .form-cancel").click()
    assert wait_until(page, "window.__second === 'answered' && !" + ASK_OPEN, 5), "its Cancel answers it"
