# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The second factor (AP SecondFactor v1.14; docs/api-v1.md, "The second
factor"; docs/use/web-start.md): a user with one signs in by name and password, and
the sign-in card then asks for the code of the authenticator app, or a
recovery code, in one field in the password form's place, Back returning
to it; the password's dialog asks for it after the password, and My
profile's current password in a dialog of its own. My profile turns it
on, with a QR code and a first code, gives its recovery codes once, renews
them and turns it off. The sign-in asks a reset's one-time code, sets a
factor up or puts it off, and takes a one-time code in place of a
password. A session that has given no factor is warned, and one dialog
unlocks it with a code or sets the factor up. The tests compute the codes
from the user's secret (totp_code)."""
import email.utils
import json
import time

from conftest import TOKEN, URL, api_call
from helpers import (ASK_OPEN, DIALOG_OPEN, bridge_calls, boxes, card_dots, password_user, FACTOR_PASSWORD, answer_ask, assert_error_colour, assert_error_x, assert_login_card_centred, assert_over_rooms, choose_dots, code_user, confirm_factor, each_language,
                     factor_user, frames, grant_clipboard, hold, named_buttons, new_code_shown, one_time_code_for, open_fold, own_page, page_text, released, remove_role, remove_user, reopen, safe_route,
                     scroll_width,
                     sessions_of, settled, show_view, sign_in, sign_out_asked, toast_says, totp_code, unhold, wait_held, wait_rooms, wait_until, wrong_totp)

SECOND = "**/api/v1/login/second"
SUBMIT = "#login-second button[type=submit]"
# My profile's: the factor's route, its form's button and its line of a refused code
FACTOR = "**/second-factor"
SEND = ".factor-form button[type=submit]"
YES = ".factor-ask .confirm-yes"  # the question before Turn off and New recovery codes
REFUSED = ".factor-form .second-error"


def user_name(case, what):
    """A user's name of this test and case."""
    return f"sf-{what}-{case.width}-{case.lang}"


def password_given(page, name):
    """The card's password way sent for name, and the code's field there."""
    sign_in(page, name, FACTOR_PASSWORD, wait=None)
    page.locator("#login-code").wait_for()


def at_the_code(new_context, guard, watch, name):
    """A page of its own at the sign-in card, name's password given: the
    code's form shown."""
    page = own_page(new_context, guard, watch, ready="card")
    password_given(page, name)
    return page


def signed_in(page, name):
    """The card closed, name in, its rooms shown."""
    assert wait_until(page, f"!({DIALOG_OPEN})", 10), "the card closes on the right code"
    assert wait_until(page, f"!!state.me && !!state.me.user && state.me.user.name === {name!r}", 10), f"{name} is in"
    wait_rooms(page)


def says(page, selector, key, params=None):
    """selector's text becomes the page's text of key."""
    want = page.evaluate("([k, p]) => t(k, p || undefined)", [key, params])
    assert wait_until(page, f"document.querySelector({json.dumps(selector)})?.textContent === {json.dumps(want)}", 10), \
        f"{selector} says {want!r}: {page.evaluate(f'document.querySelector({json.dumps(selector)})?.textContent')!r}"


def back_at_the_password(page):
    """The code's form gone, the password's shown."""
    page.locator("#login-code").wait_for(state="detached")
    page.locator("#login-password").wait_for(state="visible")


def end_of(name, key):
    """The end date the server holds for name's key, None for none."""
    return next(tk for tk in api_call("GET", f"api/v1/users/{name}/tokens") if tk["id"] == key).get("expires_at")


def test_the_card_asks_for_the_code(new_context, case, watch, guard, after_pages):
    """After the right password the card asks for the code in the form's
    place, the field in focus, made for a one-time code, the ways to sign
    in hidden; a wrong code is said with the tries left and the field
    emptied; the right one signs in."""
    name = user_name(case, "card")
    try:
        secret, _ = factor_user(name)
        watch.expected += [("/api/v1/login/second", 401)]
        page = at_the_code(new_context, guard, watch, name)
        field = page.locator("#login-code")
        assert (field.get_attribute("autocomplete"), field.get_attribute("inputmode")) == ("one-time-code", "text"), \
            "a one-time code's field, which takes a recovery code too"
        assert wait_until(page, "document.activeElement && document.activeElement.id === 'login-code'", 5), "the focus in it"
        assert not page.locator("#login-password").is_visible() and not page.locator("#login-ways").is_visible(), "in the password's place"
        assert not page.locator(".second-skew").count(), "the clocks agree: nothing said of them"
        says(page, "#login-second .second-text", "second.textOrRecovery", {"left": 10})
        named_buttons(page, "the code step")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        assert not sessions_of(name), "no session from the password alone"

        field.fill(wrong_totp(secret))
        page.locator(SUBMIT).click()
        says(page, "#login-second .second-error", "second.wrong", {"tries": 2})
        assert field.input_value() == "", "the field emptied"
        assert_error_colour(page, "#login-second .second-error", dialog="#login-dialog")
        assert_error_x(page, "#login-second .second-error", ["#login-second .second-cancel", SUBMIT], field="#login-code")

        field.fill(totp_code(secret))
        page.locator(SUBMIT).click()
        signed_in(page, name)
        assert len(sessions_of(name)) == 1, "one session"
    finally:
        after_pages(lambda: remove_user(name))


def test_a_manager_is_asked_where_mail_is_sent(new_context, case, watch, guard, after_pages):
    """The code's form offers to ask a manager only where the server sends
    mail (AP Mail, Block 8); asked, a line says that the request was taken,
    the same whoever is told, the button takes no second request and the
    code still signs in."""
    name = user_name(case, "ask")
    try:
        secret, _ = factor_user(name)
        page = at_the_code(new_context, guard, watch, name)
        assert not page.locator("#login-second .second-ask").count(), "mail off: not offered"
        page.locator("#login-second .second-cancel").click()
        back_at_the_password(page)
        # a smarthost with nothing behind it: nobody here has an address to mail
        api_call("PUT", "api/v1/mail", {"on": True, "host": "127.0.0.1", "port": 9, "mode": "plain", "from": "massimo@example.org"})
        page.locator("#login-form button[type=submit]").click()
        button = page.locator("#login-second .second-ask")
        button.wait_for()
        says(page, "#login-second .second-ask", "second.askManager")
        sent = []
        page.on("request", lambda r: r.url.endswith("/api/v1/login/second/ask") and sent.append(r.url))
        button.click()
        says(page, "#login-second .second-asked", "second.asked")
        assert button.get_attribute("aria-disabled") == "true", "asked once"
        button.click(force=True)
        assert wait_until(page, "!!document.querySelector('#login-second .second-asked')", 5) and len(sent) == 1, f"one request: {sent}"
        named_buttons(page, "the code step with the request")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        page.locator("#login-code").fill(totp_code(secret))
        page.locator(SUBMIT).click()
        signed_in(page, name)
    finally:
        api_call("PUT", "api/v1/mail", {"on": False, "host": "", "port": 587, "mode": "starttls", "from": ""})
        after_pages(lambda: remove_user(name))


def test_back_and_a_recovery_code(new_context, case, watch, guard, after_pages):
    """Back returns to the password, which is kept, nothing said; a
    recovery code goes into the same field as the app's code and signs
    in."""
    name = user_name(case, "back")
    try:
        _, codes = factor_user(name)
        page = at_the_code(new_context, guard, watch, name)
        page.locator("#login-second .second-cancel").click()
        back_at_the_password(page)
        assert wait_until(page, "document.activeElement && document.activeElement.id === 'login-password'", 5), "the focus on the password"
        assert page.locator("#login-password").input_value() == FACTOR_PASSWORD, "the password kept"
        assert page.locator("#login-error").inner_text() == "", "Back says nothing"
        assert page.locator("#login-ways").is_visible(), "the ways again"

        page.locator("#login-form button[type=submit]").click()
        page.locator("#login-code").fill(codes[0])
        page.locator(SUBMIT).click()
        signed_in(page, name)
    finally:
        after_pages(lambda: remove_user(name))


def test_a_step_that_ends_goes_back_to_the_password(new_context, case, watch, guard, after_pages):
    """The third wrong code spends the step, and a step the server no
    longer has (five minutes passed) ends it too: the card returns to the
    password and says why."""
    name = user_name(case, "ends")
    try:
        secret, _ = factor_user(name)
        watch.expected += [("/api/v1/login/second", 401)]
        page = at_the_code(new_context, guard, watch, name)
        for left in (2, 1):
            page.locator("#login-code").fill(wrong_totp(secret))
            page.locator(SUBMIT).click()
            says(page, "#login-second .second-error", "second.wrong", {"tries": left})
        page.locator("#login-code").fill(wrong_totp(secret))
        page.locator(SUBMIT).click()
        back_at_the_password(page)
        says(page, "#login-error", "second.spent")

        page.locator("#login-form button[type=submit]").click()
        page.locator("#login-code").wait_for()
        late = json.dumps({"error": "no sign-in is waiting for this code", "code": "2fa_not_started"})
        safe_route(page, SECOND, lambda route: route.fulfill(status=401, content_type="application/json", body=late))
        page.locator("#login-code").fill("123456")
        page.locator(SUBMIT).click()
        back_at_the_password(page)
        says(page, "#login-error", "second.expired")
        assert not sessions_of(name), "nobody signed in"
    finally:
        after_pages(lambda: remove_user(name))


def test_the_step_says_where_the_clocks_differ(new_context, case, watch, guard, after_pages):
    """Where the server's clock, as its answers give it, is more than 30 s
    from the browser's, the code step says so."""
    name = user_name(case, "skew")

    def ahead(route):
        answer = route.fetch()
        route.fulfill(response=answer, headers={**answer.headers, "date": email.utils.formatdate(time.time() + 120, usegmt=True)})

    try:
        factor_user(name)
        page = own_page(new_context, guard, watch, ready="card")
        safe_route(page, "**/api/v1/login", ahead)  # the answer that brings the step to a user of version 1
        password_given(page, name)
        says(page, "#login-second .second-skew", "second.skew")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        after_pages(lambda: remove_user(name))


def test_a_code_answered_after_the_card_moved_on_signs_nobody_in(new_context, case, watch, guard, after_pages):
    """Back, or the card opened anew, while the code is on its way: the
    session that comes then is ended at the server, and the card stays as
    it is."""
    name = user_name(case, "late")
    try:
        secret, _ = factor_user(name)
        page = at_the_code(new_context, guard, watch, name)
        for offset, move in enumerate((lambda: page.locator("#login-second .second-cancel").click(), lambda: reopen(page))):
            if offset:
                password_given(page, name)
            held, sent = [], []
            hold(page, SECOND, "POST", held, sent)
            try:
                page.locator("#login-code").fill(totp_code(secret, offset))
                page.locator(SUBMIT).click()
                assert wait_held(page, held), "the code on its way"
                move()
                back_at_the_password(page)
                assert released(page, held.pop()).status == 200, "the server took the code"
            finally:
                unhold(page, SECOND, held)
            assert page.evaluate("!state.token") and page.evaluate(DIALOG_OPEN), "nobody is in, the card stays"
            ended, live = settled(page, lambda: sessions_of(name), lambda ids: not ids)
            assert ended, f"the late session ended at the server: {live}"
    finally:
        after_pages(lambda: remove_user(name))


def sign_out_and_back_to_the_code(page, name):
    """The user signed out, the card's password sent again: the code's form shown, a pending step of its own."""
    if page.evaluate("!!appBridge()"):
        # not sign_out_under: its evaluate returns forgetSession's promise, which hangs here; the page forgets the session the bridge held,
        # the card asks again
        page.evaluate("() => { forgetSession(false); askLogin(); }")
        assert wait_until(page, DIALOG_OPEN, 5), "the card asks again"
    else:
        sign_out_asked(page)
    password_given(page, name)


def submit_code(page, code):
    """The card's code field filled with code and sent."""
    page.locator("#login-code").fill(code)
    page.locator(SUBMIT).click()


def test_a_code_this_device_took_is_said_used(new_context, case, watch, guard, after_pages):
    """AP AppPages v1.4, Block 17 (F6, D31-D): a code the server took from
    this page, sent again within its step in a second flow, is refused by the
    server as any wrong code, and the form says that it was used a moment
    ago, one try spent; the next step's code passes."""
    name = user_name(case, "used")
    try:
        secret, _ = factor_user(name)
        watch.expected += [("/api/v1/login/second", 401)]
        page = at_the_code(new_context, guard, watch, name)
        code = totp_code(secret)
        submit_code(page, code)
        signed_in(page, name)
        sign_out_and_back_to_the_code(page, name)
        submit_code(page, code)
        says(page, "#login-second .second-error", "second.used", {"tries": 2})
        assert page.locator("#login-code").input_value() == "", "the field emptied"
        assert not sessions_of(name), "the used code signed nobody in again"
        # the line says used as a wrong code is said (AP UiCleanup, Block 6): a ×, the focus back in the field it was typed in
        assert_error_x(page, "#login-second .second-error", ["#login-second .second-cancel", SUBMIT], field="#login-code")
        submit_code(page, totp_code(secret, 1))
        signed_in(page, name)
    finally:
        after_pages(lambda: remove_user(name))


def test_a_wrong_code_sent_twice_is_said_wrong_both_times(new_context, case, watch, guard, after_pages):
    """A code the server refused is not recorded: typed again it is a wrong
    code, never one used (D31-A's line)."""
    name = user_name(case, "wrongtwice")
    try:
        secret, _ = factor_user(name)
        watch.expected += [("/api/v1/login/second", 401)]
        page = at_the_code(new_context, guard, watch, name)
        wrong = wrong_totp(secret)
        for tries in (2, 1):
            submit_code(page, wrong)
            says(page, "#login-second .second-error", "second.wrong", {"tries": tries})
            assert page.locator("#login-second .second-error").inner_text() != page.evaluate("t('second.used', {tries: %d})" % tries)
    finally:
        after_pages(lambda: remove_user(name))


def test_a_code_taken_is_forgotten_after_90_seconds(new_context, case, watch, guard, after_pages):
    """The record stops counting 90 s after the taking, on the page's own
    clock: the used code sent again after a jump of 90 s is said wrong, and
    the form notes the clocks, which the jump has put apart."""
    name = user_name(case, "expired")
    try:
        secret, _ = factor_user(name)
        watch.expected += [("/api/v1/login/second", 401)]
        page = own_page(new_context, guard, watch, ready="card", clock=True)
        password_given(page, name)
        code = totp_code(secret)
        submit_code(page, code)
        signed_in(page, name)
        sign_out_and_back_to_the_code(page, name)
        page.clock.fast_forward(90000)
        submit_code(page, code)
        says(page, "#login-second .second-error", "second.wrong", {"tries": 2})
        says(page, "#login-second .second-skew", "second.skew")
    finally:
        after_pages(lambda: remove_user(name))


def test_a_recovery_code_taken_is_said_wrong_when_sent_again(new_context, case, watch, guard, after_pages):
    """Only a TOTP code is recorded: a recovery code, which works once for
    good, keeps D31-A's line."""
    name = user_name(case, "recoveryused")
    try:
        _, recovery = factor_user(name)
        watch.expected += [("/api/v1/login/second", 401)]
        page = at_the_code(new_context, guard, watch, name)
        submit_code(page, recovery[0])
        signed_in(page, name)
        sign_out_and_back_to_the_code(page, name)
        submit_code(page, recovery[0])
        says(page, "#login-second .second-error", "second.wrong", {"tries": 2})
    finally:
        after_pages(lambda: remove_user(name))


APP_CARD = {"status": {"can": False, "user": "", "ask": "start", "plain": False}}


def test_a_server_page_in_the_app_asks_the_bridge_about_codes(new_context, case, watch, guard, after_pages):
    """The server's page in the app tells the bridge a code the server took
    (codeTaken) and asks it where the server refuses one (codeWasTaken), and
    says it was used where the bridge answers true; a bridge before the
    two calls leaves it to the page's own memory. The fake bridge's record
    stands for the app's TakenCodes."""
    names = [user_name(case, "appused"), user_name(case, "appolder")]
    try:
        watch.expected += [("/api/v1/login/second", 401)]
        for older, name in zip((False, True), names):
            secret, _ = factor_user(name)
            page = own_page(new_context, guard, watch, app=APP_CARD, bridge_token=None, more={"codeCalls": False} if older else None, ready="card")
            password_given(page, name)
            code = totp_code(secret)
            submit_code(page, code)
            signed_in(page, name)
            if older:
                assert not bridge_calls(page, "codeTaken") and page.evaluate("typeof window.massimo.codeTaken") == "undefined", "no call in the older app"
            else:
                assert bridge_calls(page, "codeTaken") == [["codeTaken"]], "the code the server took told to the app"
            sign_out_and_back_to_the_code(page, name)
            submit_code(page, code)
            says(page, "#login-second .second-error", "second.used", {"tries": 2})
            assert bool(bridge_calls(page, "codeWasTaken")) is not older, "the app asked, an older one not"
            # said late, once the bridge answered, the line has its × and the focus back in the field all the same (AP UiCleanup, Block 6)
            assert_error_x(page, "#login-second .second-error", ["#login-second .second-cancel", SUBMIT], field="#login-code")
            # a code never taken is wrong, whoever remembers
            submit_code(page, wrong_totp(secret))
            says(page, "#login-second .second-error", "second.wrong", {"tries": 1})
    finally:
        for name in names:
            after_pages(lambda name=name: remove_user(name))


def test_the_password_dialog_asks_for_the_code(new_context, case, watch, guard, after_pages):
    """A change that gives access, asked for the password, asks for the
    code after it in the same dialog; Cancel there makes no change, and
    the right code sends it with the proof."""
    name = user_name(case, "ask")
    try:
        secret, _ = factor_user(name)
        key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui-test"})
        page = own_page(new_context, guard, watch, token=key["token"], ready="started")
        own = page.evaluate("state.me.token.id")
        watch.expected += [(f"/tokens/{own}", 403)]
        show_view(page, "profile")
        row = page.locator(f"#profile-tokens li[data-id='{own}']")
        choose_dots(row, ".change-key")
        form = row.locator("form.token-change")
        form.locator(".token-end-input").fill("2031-02-03T12:30")
        ask = page.locator("dialog.password-ask")

        def to_the_code():
            form.locator("button[type=submit]").click()
            assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
            page.locator("#password-ask-input").fill(FACTOR_PASSWORD)
            ask.locator("button[type=submit]").click()
            page.locator("#password-ask-code").wait_for()

        to_the_code()
        assert not page.locator("#password-ask-input").count(), "the code in the password's place"
        assert wait_until(page, "document.activeElement && document.activeElement.id === 'password-ask-code'", 5), "the focus in it"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        ask.locator(".second-cancel").click()
        assert wait_until(page, "!" + ASK_OPEN, 5), "Cancel closes the dialog"
        assert not end_of(name, own), "and nothing is changed"

        to_the_code()
        page.locator("#password-ask-code").fill(totp_code(secret))
        with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith(f"/tokens/{own}") and r.status == 200):
            ask.locator("button[type=submit]").click()
        assert wait_until(page, "!" + ASK_OPEN, 5), "the dialog closes"
        assert end_of(name, own), "the key has its end"
    finally:
        after_pages(lambda: remove_user(name))


def test_the_current_password_asks_for_the_code(new_context, case, watch, guard, after_pages):
    """My profile's Change password asks for the code in a dialog once the
    current password matched: Cancel changes nothing and says why, the
    right code saves the new password."""
    name = user_name(case, "pw")
    try:
        secret, codes = factor_user(name)
        page = at_the_code(new_context, guard, watch, name)
        page.locator("#login-code").fill(codes[0])  # a recovery code, which leaves both of the app's next codes
        page.locator(SUBMIT).click()
        signed_in(page, name)
        show_view(page, "profile")
        page.locator("#me-password-title").click()
        page.locator("#me-current").fill(FACTOR_PASSWORD)
        page.locator("#me-new").fill("amber-window-kettle")
        page.locator("#me-again").fill("amber-window-kettle")
        page.locator("#me-password-form button[type=submit]").click()
        page.locator("#password-ask-code").wait_for()
        says(page, "dialog.password-ask h3", "second.title")
        page.locator("dialog.password-ask .second-cancel").click()
        assert wait_until(page, "!" + ASK_OPEN, 5), "Cancel closes the dialog"
        want = page.evaluate("(name) => t('users.failed', { name, error: t('second.cancelled') })", name)
        assert wait_until(page, f"document.getElementById('me-password-msg').textContent === {json.dumps(want)}", 5), "the form says why"

        page.locator("#me-password-form button[type=submit]").click()
        page.locator("#password-ask-code").fill(totp_code(secret))
        page.locator("dialog.password-ask button[type=submit]").click()
        assert toast_says(page, "me.passwordChanged"), "the password is changed"
    finally:
        after_pages(lambda: remove_user(name))


def test_a_password_of_the_old_kind_changes_with_the_password_sign_in_off(new_context, case, watch, guard, after_pages):
    """With the password sign-in off (the sign-in's start answered so by
    the test), a password of version 1 gets no proof: Change password asks
    for the code and sends it beside the current password, which changes
    it."""
    name = user_name(case, "v1off")

    def off(route):
        answer = route.fetch()
        route.fulfill(response=answer, json={**answer.json(), "v1": False})

    try:
        secret, _ = factor_user(name)
        key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui-test"})
        watch.expected += [("/api/v1/login/finish", 401)]
        page = own_page(new_context, guard, watch, token=key["token"], ready="started")
        safe_route(page, "**/api/v1/login/start", off)
        show_view(page, "profile")
        page.locator("#me-password-title").click()
        page.locator("#me-current").fill(FACTOR_PASSWORD)
        page.locator("#me-new").fill("amber-window-kettle")
        page.locator("#me-again").fill("amber-window-kettle")
        page.locator("#me-password-form button[type=submit]").click()
        page.locator("#password-ask-code").wait_for()
        says(page, "dialog.password-ask .second-text", "second.text")  # the app's code alone is taken with the current password
        page.locator("#password-ask-code").fill(totp_code(secret))
        page.locator("dialog.password-ask button[type=submit]").click()
        assert toast_says(page, "me.passwordChanged"), "the password is changed"
        assert api_call("GET", "api/v1/users/" + name)["auth_version"] == 2, "the new password is stored"
    finally:
        after_pages(lambda: remove_user(name))


def test_the_code_step_fits_in_every_language(new_context, case, watch, guard, after_pages):
    """The card with the code step, and with the sign-in by a one-time
    code, in the case's language and in French, Italian, Dutch and Polish:
    in the middle of the window, nothing cut, no horizontal scroll."""
    name = user_name(case, "fit")
    try:
        factor_user(name)
        page = at_the_code(new_context, guard, watch, name)

        def check(lang):
            assert scroll_width(page) <= case.width, f"no horizontal scroll in {lang}"
            assert_login_card_centred(page, f"the step in {lang}")

        check(case.lang)
        each_language(page, case, "login.title", check)
        page.locator("#login-second .second-cancel").click()
        page.locator("#login-forgot").click()
        page.locator("#login-one-time").wait_for()
        check(case.lang)
        each_language(page, case, "login.title", check)
    finally:
        after_pages(lambda: remove_user(name))


def at_my_factor(new_context, guard, watch, name, recovery=None):
    """A page of its own with name signed in, by a recovery code where one
    is given, at My profile with its Second factor open."""
    page = own_page(new_context, guard, watch, ready="card")
    if recovery:
        password_given(page, name)
        page.locator("#login-code").fill(recovery)
        page.locator(SUBMIT).click()
        signed_in(page, name)
    else:
        sign_in(page, name, FACTOR_PASSWORD)
    show_view(page, "profile")
    page.locator("#me-factor-title").click()
    return page


def codes_shown(page):
    """The recovery codes the fold shows, once they are there."""
    page.locator(".factor-code-list li").first.wait_for()
    codes = page.locator(".factor-code-list li").all_inner_texts()
    assert len(set(codes)) == 10, f"ten codes: {codes}"
    return codes


def factor_of(name):
    """What the server says of name's second factor."""
    return api_call("GET", f"api/v1/users/{name}/second-factor")


def test_my_profile_turns_it_on(new_context, case, watch, guard, after_pages):
    """Turn on shows the new secret as a QR code, as text in groups of
    four and as a link; a wrong first code is said and changes nothing; the
    right one, with the other sessions and keys to be ended, turns it on,
    Cancel off while it is on its way. The ten recovery codes are shown,
    copied, and gone once kept."""
    name = user_name(case, "on")
    try:
        password_user(name)
        key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui-test"})["id"]
        watch.expected += [("/second-factor", 403)]
        page = at_my_factor(new_context, guard, watch, name)
        says(page, "#me-factor .factor-state", "factor.isOff")
        page.locator("#me-factor-on").click()
        qr = page.locator(".factor-qr")
        qr.wait_for()
        assert qr.get_attribute("src").startswith("data:image/svg+xml"), "the QR code as an image"
        assert qr.get_attribute("alt") == page.evaluate("t('factor.qrAlt')"), "with a text for it"
        assert wait_until(page, "document.querySelector('.factor-qr').naturalWidth > 0", 5), "drawn"
        secret = page.locator("#me-factor-secret").inner_text()
        assert all(len(g) == 4 for g in secret.split()[:-1]) and len(secret.split()) > 1, f"in groups of four: {secret}"
        assert page.locator(".factor-link").get_attribute("href").startswith("otpauth://totp/"), "the link"
        assert page.locator(".factor-link").inner_text() == page.evaluate("t('factor.openApp')"), "the link says what it does"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        named_buttons(page, "setting up a second factor")

        field = page.locator("#me-factor-code")
        field.fill(wrong_totp(secret))
        page.locator(SEND).click()
        says(page, REFUSED, "factor.wrongCode")
        assert field.input_value() == "", "the field emptied"
        assert_error_colour(page, REFUSED)
        assert_error_x(page, REFUSED, [".factor-form .factor-cancel", SEND], field="#me-factor-code")
        assert not factor_of(name)["enabled"], "nothing is on"

        page.locator(".factor-form .switch").click()
        assert page.locator("#me-factor-end-others").is_checked(), "the others to be ended"
        field.fill(totp_code(secret))
        held, sent = [], []
        hold(page, FACTOR, "PUT", held, sent)
        try:
            page.locator(SEND).click()
            assert wait_held(page, held), "the first code on its way"
            assert page.locator(".factor-cancel").is_disabled(), "no Cancel while the codes are on their way"
            assert released(page, held.pop()).status == 200, "the server took the code"
        finally:
            unhold(page, FACTOR, held)
        codes = codes_shown(page)
        assert factor_of(name)["enabled"], "it is on"
        assert key not in {tk["id"] for tk in api_call("GET", f"api/v1/users/{name}/tokens") or []}, "the other key ended"
        assert len(sessions_of(name)) == 1, "the page's session stays"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the codes"
        grant_clipboard(page)
        page.locator(".factor-copy").click()
        assert wait_until(page, f"navigator.clipboard.readText().then((v) => v === {json.dumps(chr(10).join(codes))})", 5), "Copy copies them all"

        page.locator(".factor-kept").click()
        page.locator("#me-factor-off").wait_for()
        says(page, "#me-factor .factor-left", "factor.left", {"left": 10})
        assert codes[0] not in page.content() and secret not in page.content(), "neither the codes nor the secret stay in the page"
    finally:
        after_pages(lambda: remove_user(name))


def test_the_codes_stay_when_who_is_in_cannot_be_read(new_context, case, watch, guard, after_pages):
    """The recovery codes, shown once, stay where the read of who is in
    that follows the change fails: the page keeps who was in."""
    name = user_name(case, "me")
    try:
        password_user(name)
        watch.expected += [("/api/v1/me", 503)]
        page = at_my_factor(new_context, guard, watch, name)
        page.locator("#me-factor-on").click()
        page.locator(".factor-qr").wait_for()
        secret = page.locator("#me-factor-secret").inner_text()
        safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=503, content_type="application/json", body='{"error":"test"}'))
        page.locator("#me-factor-code").fill(totp_code(secret))
        page.locator(SEND).click()
        codes = codes_shown(page)
        page.evaluate("() => loadMe().then(() => null)")  # a read that has failed and been taken
        frames(page)
        assert page.locator(".factor-code-list li").all_inner_texts() == codes, "the codes still there"
        assert page.locator(".factor-code-list").is_visible(), "and shown"
    finally:
        after_pages(lambda: remove_user(name))


def test_new_recovery_codes_and_off(new_context, case, watch, guard, after_pages):
    """Right after the sign-in with a code, New recovery codes, confirmed,
    asks for no code and shows ten new ones. Where the server wants a code
    after all (the first request answered so by the test), the confirmation
    gets its field, and sends what is typed. Once the server has forgotten
    the password and the code, Turn off asks for both in the password's
    dialog, and goes on by itself."""
    name = user_name(case, "off")
    sent = []

    def want_code(route):
        if route.request.method != "POST":
            return route.fallback()
        sent.append(route.request.post_data)
        if len(sent) > 1:
            return route.fallback()
        route.fulfill(status=403, content_type="application/json",
                      body=json.dumps({"error": "give a code", "code": "2fa_code_needed"}))

    try:
        secret, old = factor_user(name)
        watch.expected += [("/second-factor", 403)]
        page = at_my_factor(new_context, guard, watch, name, old[0])
        page.locator("#me-factor-renew").click()
        says(page, ".factor-renew .confirm-text", "factor.renewText")
        assert not page.locator(".factor-form input").count(), "no code asked"
        page.locator(YES).click()
        new = codes_shown(page)
        assert not set(new) & set(old), "none of the old ones"
        page.locator(".factor-kept").click()

        safe_route(page, FACTOR + "/recovery", want_code)
        page.locator("#me-factor-renew").click()
        page.locator(YES).click()
        page.locator("#me-factor-again").wait_for()
        says(page, ".factor-renew .second-error", "err.2fa_code_needed")
        assert_error_x(page, ".factor-renew .second-error", [YES], back="#me-factor-again")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        page.locator("#me-factor-again").fill(new[0])
        page.locator(YES).click()
        codes_shown(page)
        assert sent[0] is None and json.loads(sent[1]) == {"code": new[0]}, f"sent: {sent}"
        page.locator(".factor-kept").click()

        page.evaluate("() => api('DELETE', '/api/v1/me/password-mark')")
        page.locator("#me-factor-off").click()
        says(page, ".factor-off .confirm-text", "factor.offText")
        page.locator(YES).click()
        assert wait_until(page, ASK_OPEN, 5), "the password asked"
        page.locator("#password-ask-input").fill(FACTOR_PASSWORD)
        page.locator("dialog.password-ask button[type=submit]").click()
        page.locator("#password-ask-code").fill(totp_code(secret))
        page.locator("dialog.password-ask button[type=submit]").click()
        says(page, "#me-factor-msg", "factor.turnedOff")
        says(page, "#me-factor .factor-state", "factor.isOff")
        assert not factor_of(name)["enabled"], "off at the server"
    finally:
        after_pages(lambda: remove_user(name))


def at_the_one_time_code(page, name):
    """name's password given after a reset: the card asks the one-time
    code."""
    sign_in(page, name, FACTOR_PASSWORD, wait=None)
    page.locator("#login-code[name=setup_code]").wait_for()
    says(page, "#login-title", "second.setupCodeTitle")
    says(page, "#login-second .second-text", "second.setupCodeText")
    says(page, "#login-second .second-hint", "code.ask")


def after_the_one_time_code(page, name, code):
    """The one-time code given: the setup shown, with the reset and who
    made it."""
    page.locator("#login-code").fill(code)
    page.locator(SUBMIT).click()
    page.locator(".factor-qr").wait_for()
    reset = page.locator("#login-second .second-reset").inner_text()
    assert "owner" in reset and page.evaluate("t('second.resetHint')") in reset, f"who reset it, and what to do: {reset!r}"


def test_a_reset_user_puts_the_setup_off_and_is_told(new_context, case, watch, guard, after_pages):
    """After a reset the password is followed by the one-time code, a wrong
    one said; then the setup, with who reset the factor, which "Later, with
    a code" puts off: the next code is shown once and the user is in, told
    of the reset at the top of every page, in every language without a
    sideways scroll, until Dismiss, which hides it from the page and
    settles nothing (AP SecondFactor v1.20, Block 32); My profile keeps
    saying it, which cannot be dismissed. The next sign-in asks the new
    code."""
    name = user_name(case, "reset")
    notice = "#factor-reset"
    try:
        factor_user(name)
        code = one_time_code_for(name, reset=True)
        watch.expected += [("/api/v1/login/second", 403)]
        page = own_page(new_context, guard, watch, ready="card")
        at_the_one_time_code(page, name)
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        page.locator("#login-code").fill("aaaaa-aaaaa")
        page.locator(SUBMIT).click()
        says(page, "#login-second .second-error", "err.2fa_setup_code_wrong")
        assert_error_x(page, "#login-second .second-error", ["#login-second .second-cancel", SUBMIT], field="#login-code")
        after_the_one_time_code(page, name, code)
        assert scroll_width(page) <= case.width, "no horizontal scroll with the setup"
        says(page, "#login-second .second-later", "second.later")
        page.locator("#login-second .second-later").click()
        page.locator(".new-code-value").wait_for()
        assert page.evaluate(DIALOG_OPEN), "the card stays while the code is shown"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the new code"
        named_buttons(page, "a new one-time code")
        next_code = new_code_shown(page)
        assert next_code != code, "another one"
        signed_in(page, name)

        page.locator(notice + " li").wait_for()
        says(page, "#factor-reset-title", "factorReset.title")
        says(page, notice + " .factor-reset-by", "factorReset.by", {"name": "owner"})
        says(page, notice + " .factor-reset-hint", "factorReset.hint")
        says(page, notice + " li button", "factorReset.dismiss")
        assert_over_rooms(page, notice)
        named_buttons(page, "the notice of a reset")
        for lang in ("en", "de", "fr", "it", "nl", "pl"):
            page.evaluate("(l) => changeLanguage(l).then(applyLanguage)", lang)
            says(page, "#factor-reset-title", "factorReset.title")
            frames(page)
            assert scroll_width(page) <= case.width, f"no sideways scroll in {lang}: {scroll_width(page)} px"
        page.evaluate("() => changeLanguage('auto').then(applyLanguage)")
        token = page.evaluate("state.token")
        page.locator(notice + " li button").click()
        page.locator(notice + " li").wait_for(state="detached")
        assert wait_until(page, "!!state.me && !!state.me.last_factor_reset", 5), "the profile's line is of the server's"
        assert api_call("GET", "api/v1/me", token=token).get("factor_resets"), "the dismissal settles nothing at the server"
        assert api_call("GET", "api/v1/me/preferences", token=token).get("factor_resets.hidden", {}).get("lines"), "the hiding is kept"
        open_alerts = [a for a in api_call("GET", "api/v1/log/alerts")["alerts"] if a["kind"] == "second_factor_reset"]
        assert open_alerts and all(a.get("settle") for a in open_alerts), "the finding stays open for the audit"
        show_view(page, "profile")
        line = page.locator("#me-factor-reset")
        line.wait_for()
        want = page.evaluate("() => t('profile.factorReset', { time: '@@', name: 'owner' })")
        before, after = want.split("@@")
        said = line.inner_text()
        assert said.startswith(before) and said.endswith(after), f"the profile says the reset: {said!r}"
        assert not line.locator("button").count(), "no way to close it"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the line"
        page.reload()
        page.locator("#me-factor-reset").wait_for()
        assert not page.locator(notice + " li").count(), "the dismissal is kept over a reload"

        again = own_page(new_context, guard, watch, ready="card")
        at_the_one_time_code(again, name)
        again.locator("#login-code").fill(next_code)
        again.locator(SUBMIT).click()
        again.locator(".factor-qr").wait_for()
        assert again.locator("#login-second .second-reset").count(), "the setup still says who reset it: dismissing settles nothing"
    finally:
        after_pages(lambda: remove_user(name))


def test_a_reset_user_sets_it_up_again(new_context, case, watch, guard, after_pages):
    """After the one-time code the setup's first code turns the factor on;
    the user is in, and no notice of the reset is left."""
    name = user_name(case, "again")
    try:
        factor_user(name)
        code = one_time_code_for(name, reset=True)
        page = own_page(new_context, guard, watch, ready="card")
        at_the_one_time_code(page, name)
        after_the_one_time_code(page, name, code)
        page.locator("#login-code").fill(totp_code(page.locator("#login-code-secret").inner_text()))
        page.locator(SUBMIT).click()
        codes_shown(page)
        page.locator(".factor-kept").click()
        signed_in(page, name)
        frames(page)
        assert not page.locator("#factor-reset li").count(), "the new factor takes the notice away"
        assert factor_of(name)["enabled"], "on"
        token = page.evaluate("state.token")
        assert "last_factor_reset" in api_call("GET", "api/v1/me", token=token), "but not the profile's line: only audit settles it"
        assert any(a["kind"] == "second_factor_reset" for a in api_call("GET", "api/v1/log/alerts")["alerts"]), "the finding stays open: only audit settles it"
    finally:
        after_pages(lambda: remove_user(name))


def at_the_code_sign_in(page, name, code):
    """The card's way OTP, sent for name."""
    page.locator("#login-ways .login-way[data-way='code']").click()
    says(page, "#login-code-form p", "login.codeText")
    page.locator("#login-code-user").fill(name)
    page.locator("#login-one-time").fill(code)
    page.locator("#login-code-form button[type=submit]").click()


def test_forgot_password_leads_to_the_one_time_code(new_context, case, watch, guard, after_pages):
    """The card has the way OTP beside Password and API key; "Forgot
    password?" under the password leads to it with the name typed, and it
    says where a code comes from, in every language without a sideways
    scroll."""
    page = own_page(new_context, guard, watch, ready="card")
    way = page.locator("#login-ways .login-way[data-way='code']")
    says(page, "#login-ways .login-way[data-way='code']", "login.otp")
    says(page, "#login-forgot", "login.forgot")
    page.locator("#login-user").fill("anna")
    page.locator("#login-forgot").click()
    page.locator("#login-one-time").wait_for()
    assert way.get_attribute("aria-pressed") == "true", "the way OTP chosen"
    assert page.locator("#login-code-user").input_value() == "anna", "the name with it"
    says(page, "#login-code-form p.small", "login.codeNone")
    named_buttons(page, "the way by a one-time code")

    def check(lang):
        assert scroll_width(page) <= case.width, f"no horizontal scroll in {lang}"
        assert_login_card_centred(page, f"the way in {lang}")

    check(case.lang)
    each_language(page, case, "login.title", check)
    page.locator("#login-ways .login-way[data-way='password']").click()
    page.locator("#login-password").wait_for(state="visible")


def test_a_one_time_code_signs_in_and_a_password_is_chosen(new_context, case, watch, guard, after_pages):
    """A new user signs in with name and one-time code, a wrong one said;
    the card then asks a new password, twice, and with it the user is in and
    signs in by it from then on."""
    name = user_name(case, "new")
    try:
        code = code_user(name)
        watch.expected += [("/api/v1/login/code", 403)]
        page = own_page(new_context, guard, watch, ready="card")
        at_the_code_sign_in(page, name, "aaaaa-aaaaa")
        says(page, "#login-code-error", "err.2fa_setup_code_wrong")
        assert_error_colour(page, "#login-code-error", dialog="#login-dialog")
        page.locator("#login-one-time").fill(code)
        page.locator("#login-code-form button[type=submit]").click()
        page.locator("#login-code-again").wait_for()
        says(page, "#login-title", "second.passwordTitle")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        named_buttons(page, "choosing a password")
        page.locator("#login-code").fill("amber-window-kettle")
        page.locator("#login-code-again").fill("amber-window-kettle")
        page.locator(SUBMIT).click()
        signed_in(page, name)
        again = own_page(new_context, guard, watch, ready="card")
        sign_in(again, name, "amber-window-kettle")
    finally:
        after_pages(lambda: remove_user(name))


def test_a_user_stays_with_one_time_codes(new_context, case, watch, guard, after_pages):
    """"Use one-time codes instead" shows the next code and signs in; that
    code signs in the next time. A change that asks for the password takes
    the current code, shows the next one, and goes on."""
    name = user_name(case, "codes")
    try:
        code = code_user(name)
        page = own_page(new_context, guard, watch, ready="card")
        at_the_code_sign_in(page, name, code)
        page.locator("#login-second .second-codes").click()
        page.locator(".new-code-value").wait_for()
        says(page, "#login-title", "code.label")  # the card says what it shows now
        second = new_code_shown(page)
        signed_in(page, name)

        again = own_page(new_context, guard, watch, ready="card")
        at_the_code_sign_in(again, name, second)
        again.locator("#login-second .second-codes").click()
        third = new_code_shown(again)
        signed_in(again, name)

        watch.expected += [("/tokens", 403)]
        again.evaluate("() => api('DELETE', '/api/v1/me/password-mark')")
        again.evaluate("(name) => { window.made = api('POST', `api/v1/users/${name}/tokens`, { label: 'ui-test' }); }", name)
        assert wait_until(again, ASK_OPEN, 5), "the dialog asks"
        says(again, "dialog.password-ask .password-ask-text", "passwordAsk.codeText", {"user": name})
        assert scroll_width(again) <= case.width, "no horizontal scroll"
        again.locator("#password-ask-one-time").fill(third)
        again.locator("dialog.password-ask button[type=submit]").click()
        fourth = again.locator(".new-code-value").inner_text()
        assert new_code_shown(again) != third, "the next code"
        assert wait_until(again, "!" + ASK_OPEN, 5), "the dialog closes"
        assert again.evaluate("() => window.made.then((k) => !!k.token)"), "the change made"

        # a sign-out while the next code is shown leaves it on the screen
        again.evaluate("() => api('DELETE', '/api/v1/me/password-mark')")
        again.evaluate("(name) => { api('POST', `api/v1/users/${name}/tokens`, { label: 'ui-test-2' }).catch(() => {}); }", name)
        again.locator("#password-ask-one-time").fill(fourth)
        again.locator("dialog.password-ask button[type=submit]").click()
        again.locator(".new-code-value").wait_for()
        sign_out_under(again)
        assert again.locator(".new-code-value").is_visible(), "the code outlives the sign-out"
        new_code_shown(again)
        assert wait_until(again, "!" + ASK_OPEN, 5), "kept, the dialog goes"
    finally:
        after_pages(lambda: remove_user(name))


def sign_out_under(page):
    """The page forgets who was in, as at another user's sign-in after a
    refused session."""
    page.evaluate("() => forgetSession(false)")
    frames(page)


def test_a_shown_code_waits_for_whoever_keeps_it(new_context, case, watch, guard, after_pages):
    """While a one-time code made for somebody is shown, what else would
    open the dialog waits, and comes once the code is kept; a sign-out
    leaves the code on the screen until then."""
    boss, other = user_name(case, "shows"), user_name(case, "shown")
    try:
        remove_user(boss)
        remove_user(other)
        api_call("POST", "api/v1/users", {"name": boss, "role": "owner", "password": FACTOR_PASSWORD})
        api_call("POST", "api/v1/users", {"name": other, "role": "viewer", "password": FACTOR_PASSWORD})
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, boss, FACTOR_PASSWORD)
        show_view(page, "system")
        panel = page.locator(f".user-panel[data-name='{other}']")
        panel.locator("summary").first.click()
        choose_dots(panel, ".make-code", own=True)
        value = page.locator("dialog.unlock-ask .new-code-value")
        value.wait_for()
        code = value.inner_text()
        page.evaluate("() => { window.asked = MassimoParts.askUnlock(); }")
        frames(page)
        assert value.inner_text() == code, "the code stays"
        page.locator(".new-code-kept").click()
        says(page, "dialog.unlock-ask .unlock-text", "unlock.setupText")  # what waited
        page.locator("dialog.unlock-ask .unlock-later").click()
        assert page.evaluate("() => window.asked") is False, "closed without unlocking"

        choose_dots(panel, ".make-code", own=True)
        page.locator(".confirm-yes").click()  # in place of the good one
        value.wait_for()
        code = value.inner_text()
        page.evaluate("() => { window.asked = MassimoParts.askUnlock(); }")
        sign_out_under(page)
        assert value.is_visible() and value.inner_text() == code, "the code outlives the sign-out"
        page.locator(".new-code-kept").click()
        page.locator("dialog.unlock-ask").wait_for(state="hidden")
        assert page.evaluate("() => window.asked") is False, "nothing asked of whoever left"
    finally:
        after_pages(lambda: remove_user(boss), lambda: remove_user(other))


def test_set_up_takes_the_one_time_code_once(new_context, case, watch, guard, after_pages):
    """A user who signs in with codes alone, a while after the sign-in:
    the code typed once, and Enter, which is "Set up 2FA", shows the next
    code and then the setup, with no dialog asking for the password."""
    key, name = role_key(case, "one"), user_name(case, "onetime")
    try:
        role_with_user(key, name, False)
        code = code_user(name, key)
        require(key, True)
        page = own_page(new_context, guard, watch, ready="card")
        at_the_code_sign_in(page, name, code)
        page.locator("#login-second .second-codes").click()
        page.locator("#login-second .second-later").click()
        mine = new_code_shown(page)
        signed_in(page, name)
        page.evaluate("() => api('DELETE', '/api/v1/me/password-mark').then(() => loadMe())")
        page.locator(SET_UP).click()
        page.locator("#unlock-code").fill(mine)
        page.locator("#unlock-code").press("Enter")
        assert new_code_shown(page) != mine, "the next code first"
        page.locator("dialog.unlock-ask .factor-qr").wait_for()
        assert not page.evaluate(ASK_OPEN), "the code asked once"
        page.locator("#unlock-factor-code").fill(totp_code(page.locator("#unlock-factor-secret").inner_text()))
        page.locator("dialog.unlock-ask .factor-form button[type=submit]").click()
        codes_shown(page)
        page.locator(".factor-kept").click()
        page.locator("dialog.unlock-ask").wait_for(state="hidden")
        assert factor_of(name)["enabled"], "the factor is on"
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def test_a_new_user_who_needs_a_factor_sets_it_up_or_skips(new_context, case, watch, guard, after_pages):
    """A user whose role needs a factor is led to its setup after the
    one-time code, with Skip where they just chose to stay with codes:
    skipped, they are in with the next code, what needs the factor off and
    warned of it (D113-C). The dialog takes that code: "Only this time"
    unlocks the session and shows the one after."""
    key, name = role_key(case, "skip"), user_name(case, "skip")
    try:
        role_with_user(key, name, False)
        code = code_user(name, key)
        require(key, True)
        page = own_page(new_context, guard, watch, ready="card")
        at_the_code_sign_in(page, name, code)
        page.locator("#login-second .second-codes").click()
        page.locator(".factor-qr").wait_for()
        says(page, "#login-second .second-later", "second.skip")
        page.locator("#login-second .second-later").click()
        mine = new_code_shown(page)
        signed_in(page, name)
        led_to_it(page)

        page.locator(SET_UP).click()
        says(page, "dialog.unlock-ask .unlock-text", "unlock.oneTimeText")
        page.locator("#unlock-code").fill(mine)
        page.locator("dialog.unlock-ask .unlock-once").click()
        assert new_code_shown(page) != mine, "the next code"
        assert wait_until(page, "!(state.me.withheld || []).length", 10), "unlocked"
        led_to_it(page, limited=False)  # still no factor
        page.locator(SET_UP).click()
        says(page, "dialog.unlock-ask .unlock-text", "unlock.setupText")
        page.locator("dialog.unlock-ask .unlock-later").click()
        page.locator("dialog.unlock-ask").wait_for(state="hidden")
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def test_a_one_time_code_unlocks_only_this_time(new_context, case, watch, guard, after_pages):
    """A session that has given no factor, of a user who has none, takes
    the one-time code: "Only this time" unlocks it and shows the next code,
    a wrong code said first; the factor is still missing. The dialog fits
    in every language."""
    key, name = role_key(case, "once"), user_name(case, "once")
    try:
        role_with_user(key, name, False)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        code = one_time_code_for(name)
        require(key, True)
        page.reload()
        wait_rooms(page)
        watch.expected += [("/api/v1/me/second-factor", 403)]
        page.locator(SET_UP).click()
        dialog = page.locator("dialog.unlock-ask[open]")
        dialog.wait_for()
        says(page, "dialog.unlock-ask .unlock-text", "unlock.oneTimeText")
        assert dialog.locator(".unlock-once").is_disabled() and dialog.locator(".unlock-setup").is_disabled(), "the code first"
        for lang in ("en", "de", "fr", "it", "nl", "pl"):
            page.evaluate("(l) => changeLanguage(l).then(applyLanguage)", lang)
            says(page, "dialog.unlock-ask .unlock-text", "unlock.oneTimeText")
            frames(page)
            assert scroll_width(page) <= case.width, f"no sideways scroll in {lang}"
        page.evaluate("() => changeLanguage('auto').then(applyLanguage)")
        page.locator("#unlock-code").fill("aaaaa-aaaaa")
        dialog.locator(".unlock-once").click()
        says(page, "dialog.unlock-ask .unlock-error", "err.2fa_setup_code_wrong")
        assert_error_colour(page, "dialog.unlock-ask .unlock-error", dialog="dialog.unlock-ask")
        assert_error_x(page, "dialog.unlock-ask .unlock-error", ["dialog.unlock-ask .unlock-cancel", "dialog.unlock-ask .unlock-once", "dialog.unlock-ask .unlock-setup"],
                       field="#unlock-code")
        page.locator("#unlock-code").fill(code)
        dialog.locator(".unlock-once").click()
        assert new_code_shown(page) != code, "the next code"
        assert wait_until(page, "!document.querySelector('dialog.unlock-ask[open]')", 5), "the dialog closes"
        assert wait_until(page, "!(state.me.withheld || []).length", 5), "the session unlocked"
        led_to_it(page, limited=False)  # still no factor
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def test_a_limited_session_with_a_factor_is_unlocked_by_its_code(new_context, case, watch, guard, after_pages):
    """A session that has given no factor, of a user who has one, is warned
    with Enter code; a wrong code is said, the app's code unlocks it and the
    warning goes. A change refused for want of the factor opens the dialog
    by itself and is sent again."""
    key, name = role_key(case, "lim"), user_name(case, "limited")
    try:
        role_with_user(key, name, False)
        enrol, secret = factor_started(name)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        # turned on from the other session: the page's has given no code
        confirm_factor(name, enrol, secret)
        require(key, True)
        page.reload()
        wait_rooms(page)
        says(page, MISSING + " p", "factor.limited")
        says(page, SET_UP, "factor.enterCode")
        show_view(page, "profile")
        page.locator("#profile-tokens").wait_for()
        page.locator("#profile-name form").wait_for()
        assert page.locator("#me-email").count() == 0, "a limited session's profile has no address part"
        watch.expected += [("/api/v1/me/second-factor", 403), (f"/api/v1/users/{name}", 403)]
        page.locator(SET_UP).click()
        page.locator("#unlock-code").fill(wrong_totp(secret))
        page.locator("dialog.unlock-ask button[type=submit]").click()
        says(page, "dialog.unlock-ask .unlock-error", "factor.wrongCode")
        assert_error_x(page, "dialog.unlock-ask .unlock-error", ["dialog.unlock-ask .form-cancel", "dialog.unlock-ask button[type=submit]"], field="#unlock-code")
        page.locator("dialog.unlock-ask .form-cancel").click()

        refused = []

        def want_factor(route):
            if route.request.method != "PUT" or refused:
                return route.fallback()
            refused.append(1)
            route.fulfill(status=403, content_type="application/json",
                          body=json.dumps({"error": "needs a second factor", "code": "capability_needs_2fa", "params": {"capability": MARKED}}))

        safe_route(page, f"**/api/v1/users/{name}", want_factor)
        page.evaluate("(name) => { window.saved = api('PUT', `api/v1/users/${name}`, { display_name: 'Unlocked' }); }", name)
        page.locator("#unlock-code").fill(totp_code(secret))
        page.locator("dialog.unlock-ask button[type=submit]").click()
        assert page.evaluate("() => window.saved.then((u) => u.display_name)") == "Unlocked", "sent again once unlocked"
        page.locator(MISSING).wait_for(state="hidden")
        not_led(page, "once unlocked")
        page.reload()
        page.locator("#me-email").wait_for()
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def test_a_provider_sign_in_asks_the_step(new_context, case, watch, guard, after_pages):
    """A sign-in through a provider that comes back with a pending step (the
    trade of its code answered by the test with a real step) shows it in the
    card, and the code signs in."""
    name = user_name(case, "oidc")
    try:
        secret, _ = factor_user(name)
        step = api_call("POST", "api/v1/login", {"user": name, "password": FACTOR_PASSWORD})
        page = own_page(new_context, guard, watch)
        safe_route(page, "**/api/v1/login/oidc/finish", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(step)))
        page.goto(URL + "#oidc=ui-test")
        page.locator("#login-code").fill(totp_code(secret))
        page.locator(SUBMIT).click()
        signed_in(page, name)
    finally:
        after_pages(lambda: remove_user(name))


def test_my_profile_has_the_provider_switch(new_context, case, watch, guard, after_pages):
    """A user with an account at a provider (the read of them answered by
    the test) has a switch that has its sign-in ask the factor: greyed
    without a factor; with one off at first, and switching it on asks first
    and then holds."""
    name = user_name(case, "prov")
    account = json.dumps([{"provider": "example", "subject": "ui-test", "created_at": "2026-12-01T10:00:00Z"}])
    switch = "#me-factor-provider"
    try:
        _, codes = factor_user(name)
        page = own_page(new_context, guard, watch, ready="card")
        safe_route(page, "**/api/v1/me/profile/identities", lambda route: route.fulfill(status=200, content_type="application/json", body=account))
        password_given(page, name)
        page.locator("#login-code").fill(codes[0])
        page.locator(SUBMIT).click()
        signed_in(page, name)
        show_view(page, "profile")
        page.locator("#me-factor-title").click()
        box = page.locator(switch)
        box.wait_for(state="attached")
        assert not box.is_checked() and not box.is_disabled(), "off at first"
        says(page, ".factor-provider .switch-label", "factor.provider", {"name": "example"})
        page.locator(".factor-provider .switch").click()
        says(page, ".factor-provider-ask .confirm-text", "factor.providerOnText")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        page.locator("#me-factor-again").fill(codes[1])  # switching it on takes a code, however fresh the sign-in
        page.locator(".factor-provider-ask .confirm-yes").click()
        assert wait_until(page, f"document.querySelector({switch!r}).checked && !document.querySelector('.factor-provider-ask')", 10), "on"
        assert api_call("GET", "api/v1/users/" + name)["provider_2fa"], "stored"

        page.locator("#me-factor-off").click()
        page.locator(YES).click()
        says(page, "#me-factor-msg", "factor.turnedOff")
        assert wait_until(page, f"document.querySelector({switch!r}).disabled", 10), "greyed without a factor"
    finally:
        after_pages(lambda: remove_user(name))


def test_my_profile_keeps_the_factor_for_a_provider_account(new_context, case, watch, guard, after_pages):
    """A user with no password, who needs no factor and does not count as
    one of a provider alone (a password removed, so setup_without_code is
    absent), has the factor's section while they have an account at a
    provider: the server takes their setup (the user, who is in and the
    accounts answered by the test)."""
    name = user_name(case, "linked")
    account = json.dumps([{"provider": "example", "subject": "ui-test", "created_at": "2026-12-01T10:00:00Z"}])
    try:
        remove_user(name)
        api_call("POST", "api/v1/users", {"name": name, "role": "operator", "password": FACTOR_PASSWORD})
        page = own_page(new_context, guard, watch, ready="card")

        def no_password(route):
            answer = route.fetch()
            body = answer.json()
            (body.get("user") or body)["has_password"] = False
            route.fulfill(response=answer, json=body)

        safe_route(page, f"**/api/v1/users/{name}/identities", lambda route: route.fulfill(status=200, content_type="application/json", body=account))
        safe_route(page, f"**/api/v1/users/{name}", no_password)
        safe_route(page, "**/api/v1/me", no_password)
        sign_in(page, name, FACTOR_PASSWORD, wait=None)
        signed_in(page, name)
        show_view(page, "profile")
        page.locator("#me-factor-title").click()
        page.locator("#me-factor-on").wait_for()
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        after_pages(lambda: remove_user(name))


def test_a_secret_that_took_too_long_starts_again(new_context, case, watch, guard, after_pages):
    """A first code for a secret the server no longer holds (ten minutes
    passed) says so and shows Turn on again; Cancel leaves it off too."""
    name = user_name(case, "slow")
    gone = json.dumps({"error": "no second factor is being set up here", "code": "2fa_enrol_not_started"})
    try:
        password_user(name)
        watch.expected += [("/second-factor", 409)]
        page = at_my_factor(new_context, guard, watch, name)
        page.locator("#me-factor-on").click()
        page.locator(".factor-cancel").click()
        page.locator("#me-factor-on").click()
        page.locator(".factor-qr").wait_for()
        safe_route(page, FACTOR, lambda route: route.fulfill(status=409, content_type="application/json", body=gone)
                   if route.request.method == "PUT" else route.fallback())
        page.locator("#me-factor-code").fill("123456")
        page.locator(SEND).click()
        page.locator(".factor-qr").wait_for(state="detached")
        says(page, "#me-factor-msg", "err.2fa_enrol_not_started")
        page.locator("#me-factor-on").wait_for()
    finally:
        after_pages(lambda: remove_user(name))


def role_key(case, what):
    """A role's key of this test and case."""
    return f"sf{what}{case.width}{case.lang}"


def role_with_user(key, name, required):
    """A role made anew with read alone and a user of it with a password
    and no second factor, the role requiring one where required says so.
    The test removes both, the user first."""
    remove_user(name)
    remove_role(key)
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read"]})
    api_call("POST", "api/v1/users", {"name": name, "role": key, "password": FACTOR_PASSWORD})
    if required:
        require(key, True)


# The capability rows whose words run into the column beside them.
SPILLED = """() => [...document.querySelectorAll('#caps-list .col-row')].filter((row) => {
  const edge = row.querySelector('.col-cell').getBoundingClientRect().left;
  const words = document.createRange();
  words.selectNodeContents(row.querySelector('.cap-on .switch-label'));
  return [...words.getClientRects()].some((r) => r.right > edge + 0.5);
}).map((row) => row.dataset.key)"""

# The capability the tests mark as needing a second factor: no role is
# seeded with it, so that only the test's role and the owner hold it.
MARKED = "cubes.reboot"


def require(key, required):
    """The role of key needs a second factor, or no longer: it holds the
    marked capability, or loses it. The test takes the mark away again
    (unmark), since the owner needs a factor while it is there."""
    # both confirmed: they name the users they make need a factor first
    if required:
        api_call("PUT", f"api/v1/capabilities/{MARKED}/second-factor?second_factor=confirmed", {"required": True})
    api_call("PUT", f"api/v1/roles/{key}?second_factor=confirmed", {"capabilities": ["read", MARKED] if required else ["read"]})


def unmark():
    """The mark taken away again, by the suite's API key, which is never
    limited."""
    api_call("PUT", f"api/v1/capabilities/{MARKED}/second-factor", {"required": False})


def at_the_setup(page, name):
    """name's password given at the card, the setup of the factor shown; its
    new secret."""
    sign_in(page, name, FACTOR_PASSWORD, wait=None)
    page.locator(".factor-qr").wait_for()
    return page.locator("#login-code-secret").inner_text()


def test_the_sign_in_sets_it_up(new_context, case, watch, guard, after_pages):
    """A user whose role requires a factor and who has none: after the
    password the card says so and shows a new secret; Back returns to the
    password with nothing set up. A wrong first code is said and the field
    emptied; the right one shows the ten recovery codes, the card staying
    until they are kept, which signs in."""
    key, name = role_key(case, "in"), user_name(case, "setup")
    try:
        role_with_user(key, name, True)
        watch.expected += [("/api/v1/login/second", 403)]
        page = own_page(new_context, guard, watch, ready="card")
        at_the_setup(page, name)
        says(page, "#login-title", "second.setupTitle")
        says(page, "#login-second .second-why", "second.setupText")
        assert not page.locator("#login-password").is_visible() and not page.locator("#login-ways").is_visible(), "in the password's place"
        assert not sessions_of(name), "no session before the factor is set up"
        assert wait_until(page, "document.querySelector('.factor-qr').naturalWidth > 0", 5), "the QR code drawn"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        named_buttons(page, "setting up a factor at the sign-in")
        page.locator("#login-second .second-cancel").click()
        back_at_the_password(page)
        says(page, "#login-title", "login.title")
        assert not factor_of(name)["enabled"], "nothing is set up"

        page.locator("#login-form button[type=submit]").click()
        page.locator(".factor-qr").wait_for()
        secret = page.locator("#login-code-secret").inner_text()
        field = page.locator("#login-code")
        field.fill(wrong_totp(secret))
        page.locator(SUBMIT).click()
        says(page, "#login-second .second-error", "factor.wrongCode")
        assert field.input_value() == "", "the field emptied"
        assert_error_x(page, "#login-second .second-error", ["#login-second .second-cancel", SUBMIT], field="#login-code")

        field.fill(totp_code(secret))
        page.locator(SUBMIT).click()
        codes_shown(page)
        assert factor_of(name)["enabled"], "it is on"
        assert page.evaluate(DIALOG_OPEN), "the card stays while the codes are shown"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the codes"
        page.locator(".factor-kept").click()
        signed_in(page, name)
        assert len(sessions_of(name)) == 1, "one session"
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def test_the_setup_is_not_left_while_the_code_is_on_its_way(new_context, case, watch, guard, after_pages):
    """While the first code is on its way Back is off, since the server
    then stores the factor and gives its recovery codes once: they are
    shown when the answer comes."""
    key, name = role_key(case, "way"), user_name(case, "way")
    try:
        role_with_user(key, name, True)
        page = own_page(new_context, guard, watch, ready="card")
        secret = at_the_setup(page, name)
        page.locator("#login-code").fill(totp_code(secret))
        held, sent = [], []
        hold(page, SECOND, "POST", held, sent)
        try:
            page.locator(SUBMIT).click()
            assert wait_held(page, held), "the first code on its way"
            assert page.locator("#login-second .second-cancel").is_disabled(), "no Back meanwhile"
            assert released(page, held.pop()).status == 200, "the server took the code"
        finally:
            unhold(page, SECOND, held)
        codes_shown(page)
        page.locator(".factor-kept").click()
        signed_in(page, name)
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def test_a_factor_on_without_a_session_is_said(new_context, case, watch, guard, after_pages):
    """Where the server stored the factor and made no session, the card
    returns to the password and says that the factor is on."""
    key, name = role_key(case, "no"), user_name(case, "nosession")
    try:
        role_with_user(key, name, True)
        watch.expected += [("/api/v1/login/second", 500)]
        page = own_page(new_context, guard, watch, ready="card")
        secret = at_the_setup(page, name)
        safe_route(page, SECOND, lambda route: route.fulfill(status=500, content_type="application/json",
                                                             body='{"error":"test","code":"2fa_on_no_session"}'))
        page.locator("#login-code").fill(totp_code(secret))
        page.locator(SUBMIT).click()
        back_at_the_password(page)
        says(page, "#login-error", "err.2fa_on_no_session")
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def factor_started(name):
    """A session of name's own with a setup of a second factor begun and
    not yet turned on, and the secret. Made before the page signs in, which
    ends the password's use by a plain sign-in."""
    session = api_call("POST", "api/v1/login", {"user": name, "password": FACTOR_PASSWORD, "label": "ui-test-enrol"})["token"]
    path = f"api/v1/users/{name}/second-factor"
    return session, api_call("POST", path, token=session, password=FACTOR_PASSWORD)["secret"]


# The badges of the Second factor's summary, each as its kind, its text and the marks that lead it (a warning is led by one).
BADGES = """() => [...document.querySelectorAll('#me-factor-title .flag')].map((b) => [
  [...b.classList].filter((c) => c !== 'flag').join(' '), b.textContent.trim(), b.querySelectorAll('svg.mark-sign').length])"""
LANGUAGES = ("en", "de", "fr", "it", "nl", "pl")


def badge_says(page, kind=None, text=None):
    """The Second factor's summary comes to carry one badge of kind, saying
    text, led by a mark where kind is a warning and by none where it is not;
    or none, for kind None."""
    want = [] if kind is None else [[kind, text, 1 if kind == "warn" else 0]]
    ok, got = settled(page, lambda: page.evaluate(BADGES), lambda got: got == want)
    assert ok, f"the Second factor's badge: {want}, not {got}"


def badge_beside_the_title(page, case):
    """The badge stands inside the summary, right of the chevron and the
    title, which it neither covers nor pushes out of the window."""
    ok, got = settled(page, lambda: boxes(page, "#me-factor-title", "#me-factor-title .flag"),
                      lambda g: g[0]["x"] < g[1]["x"] and g[1]["x"] + g[1]["width"] <= g[0]["x"] + g[0]["width"] + 1
                      and g[0]["y"] <= g[1]["y"] and g[1]["y"] + g[1]["height"] <= g[0]["y"] + g[0]["height"] + 1)
    assert ok, f"inside the summary (its box, the badge's): {got}"
    badge = got[1]
    title = page.evaluate("""() => { const r = document.createRange(), s = document.getElementById('me-factor-title');
        r.selectNodeContents(s.firstChild); const b = r.getBoundingClientRect(); return { left: b.left, right: b.right, top: b.top, bottom: b.bottom }; }""")
    assert title["right"] <= badge["x"] or title["bottom"] <= badge["y"], f"the title {title} and the badge {badge} do not overlap"
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def badge_in_each_language(page, case, kind, key):
    """The badge says the language's own text of key (read from the server's
    file of that language) in each of the six languages, none of them the
    English text where the language has its own; the case's language is
    chosen again after."""
    english = None
    for lang in LANGUAGES:
        page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", lang)
        text = page.evaluate("([l, k]) => fetch('ui/i18n/' + l + '.json').then((r) => r.json()).then((d) => d[k])", [lang, key])
        english = english or text
        assert lang == "en" or text != english, f"{lang} has a text of its own for {key}: {text!r}"
        badge_says(page, kind, text)
    page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", case.lang)
    badge_says(page, kind, page_text(page, key))


def test_my_profile_says_it_is_missing(new_context, case, watch, guard, after_pages):
    """A user signed in before the role required a factor stays in; My
    profile then says that one is needed and missing, until it is on. Turn
    on asks the one-time code first, a wrong one said. The summary of Second
    factor (AP UiCleanup, Block 12) has no badge while none is needed and
    none is set up; says "required", in a warning led by its mark, beside
    the notice, once one is needed, the fold closed; says "active" once it
    is on; and "required" again once it is turned off, none of it by a
    reload."""
    key, name = role_key(case, "me"), user_name(case, "missing")
    try:
        role_with_user(key, name, False)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        show_view(page, "profile")
        title = page.locator("#me-factor-title")
        title.wait_for()
        assert not page.locator("#me-factor-required").count(), "nothing said while not required"
        assert title.inner_text() == page_text(page, "factor.title"), "the title alone"
        badge_says(page)
        code = one_time_code_for(name)
        require(key, True)
        watch.expected += [("/second-factor", 403)]
        show_view(page, "tiles")
        show_view(page, "profile")  # My profile reads the user again
        says(page, "#me-factor-required", "factor.required")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        badge_says(page, "warn", page_text(page, "factor.badgeRequired"))
        assert not page.locator("#me-factor").evaluate("(d) => d.open"), "said with the fold closed"
        badge_beside_the_title(page, case)
        badge_in_each_language(page, case, "warn", "factor.badgeRequired")
        title.click()
        page.locator("#me-factor-on").click()
        page.locator("#me-factor-one-time").fill("aaaaa-aaaaa")
        page.locator(SEND).click()
        says(page, REFUSED, "err.2fa_setup_code_wrong")
        assert_error_x(page, REFUSED, [".factor-form .factor-cancel", SEND], field="#me-factor-one-time")
        badge_says(page, "warn", page_text(page, "factor.badgeRequired"))
        page.locator("#me-factor-one-time").fill(code)
        page.locator(SEND).click()
        page.locator(".factor-qr").wait_for()
        page.locator("#me-factor-code").fill(totp_code(page.locator("#me-factor-secret").inner_text()))
        page.locator(SEND).click()
        codes_shown(page)
        page.locator("#me-factor-required").wait_for(state="detached")
        badge_says(page, "ok", page_text(page, "factor.badgeActive"))
        badge_beside_the_title(page, case)
        page.locator(".factor-kept").click()
        page.locator("#me-factor-off").click()
        page.locator(YES).click()
        says(page, "#me-factor-msg", "factor.turnedOff")
        says(page, "#me-factor-required", "factor.required")
        badge_says(page, "warn", page_text(page, "factor.badgeRequired"))
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def test_the_second_factor_header_says_it_is_active(new_context, case, watch, guard, after_pages):
    """A user with a factor on, who needs none: the summary of Second factor
    says "active", in the colour of what is well and with no mark, from the
    first sight of the card with its fold closed; it says so in each of the
    six languages. Turned off, it has no badge, and on again, "active" again,
    without a reload and with the recovery codes still shown."""
    name = user_name(case, "active")
    try:
        _, codes = factor_user(name)
        page = own_page(new_context, guard, watch, ready="card")
        password_given(page, name)
        page.locator("#login-code").fill(codes[0])
        page.locator(SUBMIT).click()
        signed_in(page, name)
        show_view(page, "profile")
        page.locator("#me-factor-title").wait_for()
        badge_says(page, "ok", page_text(page, "factor.badgeActive"))
        assert not page.locator("#me-factor").evaluate("(d) => d.open"), "said with the fold closed"
        assert not page.locator("#me-factor-required").count(), "no notice where none is needed"
        badge_beside_the_title(page, case)
        badge_in_each_language(page, case, "ok", "factor.badgeActive")

        open_fold(page, "#me-factor")
        page.locator("#me-factor-off").click()
        page.locator(YES).click()
        says(page, "#me-factor-msg", "factor.turnedOff")
        badge_says(page)
        assert page.locator("#me-factor-title").inner_text() == page_text(page, "factor.title"), "the title alone"
        page.locator("#me-factor-on").click()
        page.locator(".factor-qr").wait_for()
        page.locator("#me-factor-code").fill(totp_code(page.locator("#me-factor-secret").inner_text()))
        page.locator(SEND).click()
        codes_shown(page)
        badge_says(page, "ok", page_text(page, "factor.badgeActive"))
        page.locator(".factor-kept").click()
        badge_says(page, "ok", page_text(page, "factor.badgeActive"))
    finally:
        after_pages(lambda: remove_user(name))


# The pill's drawing of a second factor not set up, and the notice and its button.
PILL = "#cube-problems .problems-sum"
MISSING = "#factor-missing"
SET_UP = "#factor-missing-setup"
# The parts of a factor's sign in the pill: each use's symbol and whether it blinks.
PARTS = """() => [...document.querySelectorAll('#cube-problems .problems-sum svg.sign use')]
  .filter((u) => u.getAttribute('href').includes('factor'))
  .map((u) => [u.getAttribute('href'), getComputedStyle(u).animationName])"""


def pill_parts(page, icon, blinks):
    """The pill draws the factor as icon, its still part, and the part that
    blinks, which blinks where blinks says."""
    want = [[f"#icon-factor-{icon}-base", "none"], [f"#mark-factor-{icon}", "markblink" if blinks else "none"]]
    ok, got = settled(page, lambda: page.evaluate(PARTS), lambda got: got == want)
    assert ok, f"the pill's {icon}: {want}, not {got}"


def led_to_it(page, limited=True):
    """The notice and the pill's sign are there: of a session that has
    capabilities off until a one-time code or a factor, or, with limited
    False, of a factor still to set up and nothing off."""
    page.locator(MISSING).wait_for(state="visible")
    says(page, MISSING + " p", "factor.limitedCode" if limited else "factor.missing")
    says(page, SET_UP, "factor.codeOrSetUp" if limited else "factor.setUpNow")
    page.locator(PILL + " use[href='#mark-factor-keys']").wait_for(state="attached")
    assert page.evaluate("document.querySelector('#cube-problems .problems-sum').getAttribute('aria-label').includes(t('problem.factor'))"), \
        "the pill's words name it"


def not_led(page, what):
    frames(page)
    assert not page.locator(MISSING).is_visible(), f"no notice {what}"
    assert not page.locator(PILL + " use[href*='factor']").count(), f"nothing in the pill {what}"


def pill_item(page):
    """The pill's list opened and its item of the factor."""
    page.locator(PILL).click()
    item = page.locator("#cube-problems .problems-list button.problem-action", has_text=page.evaluate("t('factor.codeOrSetUp')"))
    item.wait_for()
    return item


def test_a_running_session_is_led_to_the_setup(new_context, case, watch, guard, after_pages):
    """A session running when its role starts to need a second factor shows
    a warning at the top of the page and an item in the header's pill, in
    every language without a sideways scroll. Each opens the dialog, which
    takes the one-time code and sets the factor up; both go once it is on,
    and come back when it is turned off, then for a user without a password
    too."""
    key, name = role_key(case, "led"), user_name(case, "led")
    try:
        role_with_user(key, name, False)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        not_led(page, "while the role needs none")
        code = one_time_code_for(name)
        require(key, True)
        page.reload()
        wait_rooms(page)
        led_to_it(page)
        assert_over_rooms(page, MISSING)
        named_buttons(page, "the notice of a missing factor")
        for lang in ("en", "de", "fr", "it", "nl", "pl"):
            page.evaluate("(l) => changeLanguage(l).then(applyLanguage)", lang)
            says(page, MISSING + " p", "factor.limitedCode")
            frames(page)
            assert scroll_width(page) <= case.width, f"no sideways scroll in {lang}: {scroll_width(page)} px"
            item = pill_item(page)
            assert scroll_width(page) <= case.width, f"nor with the pill's list open in {lang}"
            page.keyboard.press("Escape")
            item.wait_for(state="hidden")
        page.evaluate("() => changeLanguage('auto').then(applyLanguage)")

        dialog = page.locator("dialog.unlock-ask[open]")
        page.locator(SET_UP).click()
        dialog.wait_for()
        dialog.locator(".unlock-cancel").click()
        dialog.wait_for(state="hidden")
        pill_item(page).click()
        page.locator("#unlock-code").fill(code)
        dialog.locator(".unlock-setup").click()
        page.locator(".factor-qr").wait_for()
        assert scroll_width(page) <= case.width, "no horizontal scroll with the setup"
        page.locator("#unlock-factor-code").fill(totp_code(page.locator("#unlock-factor-secret").inner_text()))
        dialog.locator(".factor-form button[type=submit]").click()
        codes_shown(page)
        page.locator(".factor-kept").click()
        page.locator(MISSING).wait_for(state="hidden")
        not_led(page, "with the factor on")

        show_view(page, "profile")
        page.locator("#me-factor-title").click()
        page.locator("#me-factor-off").click()
        page.locator(YES).click()
        says(page, "#me-factor-msg", "factor.turnedOff")
        led_to_it(page)

        def no_password(route):
            answer = route.fetch()
            body = answer.json()
            body["user"]["has_password"] = False
            route.fulfill(response=answer, json=body)

        safe_route(page, "**/api/v1/me", no_password)
        page.evaluate("() => { loadMe(); }")
        frames(page)
        led_to_it(page)  # a provider's user too, who was given a code

        def never_given(route):
            answer = route.fetch()
            body = answer.json()
            body["user"]["has_password"] = False
            body["setup_without_code"] = True
            route.fulfill(response=answer, json=body)

        page.unroute("**/api/v1/me")
        safe_route(page, "**/api/v1/me", never_given)
        page.evaluate("() => { loadMe(); }")
        frames(page)
        led_to_it(page, limited=False)  # and one who never was, the notice and the pill alike
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def test_roles_show_what_needs_a_factor(new_context, case, watch, guard, after_pages):
    """A role that holds a capability needing a second factor has the
    factor's sign in its head, and the capability has it after its label,
    in the role's list, a new role's and "Capabilities for every role";
    nothing else has it, and each sign says what it stands for."""
    key, plain = role_key(case, "sign"), role_key(case, "nosign")
    try:
        remove_role(key)
        remove_role(plain)
        api_call("POST", "api/v1/roles", {"key": plain, "capabilities": ["read"]})
        api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read"]})
        require(key, True)
        page = own_page(new_context, guard, watch, token=TOKEN, ready="started")
        show_view(page, "system")
        role = page.locator(f".role-panel[data-key='{key}']")
        role.wait_for(state="attached")
        needs = page.evaluate("t('roles.needs2fa')")
        sign = role.locator("summary .flag-sign")
        assert (sign.count(), sign.get_attribute("title"), sign.get_attribute("aria-label")) == (1, needs, needs), "in the role's head"
        assert not page.locator(f".role-panel[data-key='{plain}'] summary .flag-sign").count(), "none where nothing needs it"
        open_fold(page, f".role-panel[data-key='{key}']")
        open_fold(page, f".role-panel[data-key='{key}'] .role-caps-fold")
        card_dots(page, "sys-roles", "#role-add")
        for where in (f".role-panel[data-key='{key}'] .role-caps", ".role-new .role-caps", "#caps-list"):
            signs = page.locator(where + " .flag-sign")
            signs.first.wait_for(state="attached")
            assert signs.count() == 1 and signs.get_attribute("title") == needs, f"one marked capability in {where}"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        after_pages(lambda: remove_role(key), lambda: remove_role(plain), unmark)


AFFECTED = ".affected-ask"
NEEDS = f"#caps-list .cap-row[data-key='{MARKED}'] .cap-needs"


def needs_of(key):
    """Whether the capability key needs a second factor, at the server."""
    return next(c["second_factor"] for c in api_call("GET", "api/v1/roles")["capabilities"] if c["key"] == key)


def at_capabilities(new_context, guard, watch, boss, secret_code=None):
    """boss signed in on a page of its own, with secret_code, a recovery
    code, where it has a factor, at Capabilities for every role."""
    page = own_page(new_context, guard, watch, ready="card")
    if secret_code:
        password_given(page, boss)
        page.locator("#login-code").fill(secret_code)
        page.locator(SUBMIT).click()
        signed_in(page, boss)
    else:
        sign_in(page, boss, FACTOR_PASSWORD)
    show_view(page, "system")
    page.locator(NEEDS).wait_for(state="attached")
    return page


def flip(page, selector):
    """The switch selector pressed."""
    page.locator(selector + " .slider").click()


def stays(page, selector, on):
    """The switch selector comes to be on, or off."""
    assert wait_until(page, f"document.querySelector({json.dumps(selector + ' input')}).checked === {json.dumps(on)}", 10), f"{selector} {on}"


def test_a_mark_names_whom_it_affects(new_context, case, watch, guard, after_pages):
    """The column "needs 2FA" marks a capability: the question names those
    who would need a factor, Cancel changes nothing and the switch goes
    back, "Require it" marks it. Taking the mark away asks nothing. A role's
    Save that gives its users the need asks the same."""
    key, name, boss = role_key(case, "mark"), user_name(case, "marked"), user_name(case, "boss")
    late = role_key(case, "late")
    other = user_name(case, "late")
    try:
        role_with_user(key, name, False)
        api_call("POST", "api/v1/roles", {"key": key + "x", "capabilities": ["read"]})
        api_call("PUT", f"api/v1/roles/{key}", {"capabilities": ["read", MARKED]})
        role_with_user(late, other, False)
        _, codes = factor_user(boss, role="owner")
        page = at_capabilities(new_context, guard, watch, boss, codes[0])
        assert page.evaluate(SPILLED) == [], "each label beside the column"
        says(page, "#caps-list .col-colhead", "roles.needsColumn")
        assert page.locator("#caps-list .col-colhead").get_attribute("title") == page.evaluate("t('roles.needsColumnTitle')")
        assert scroll_width(page) <= case.width, "no horizontal scroll"

        watch.expected += [("/second-factor", 409), (f"/api/v1/roles/{late}", 409)]
        flip(page, NEEDS)
        ask = page.locator(AFFECTED)
        ask.wait_for()
        says(page, AFFECTED + " .confirm-text", "affected.text")
        assert name in ask.locator(".affected-list").inner_text(), "the role's user named"
        assert page.evaluate("t('affected.atFirst')") in ask.locator(".affected-list").inner_text(), "who never signed in"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        named_buttons(page, "the affected")
        ask.locator(".confirm-no").click()
        ask.wait_for(state="detached")
        stays(page, NEEDS, False)
        assert not needs_of(MARKED), "nothing changed"

        flip(page, NEEDS)
        ask.locator(".confirm-yes").click()
        page.locator(f"#caps-list .cap-row[data-key='{MARKED}'] .flag-sign").wait_for()
        stays(page, NEEDS, True)
        assert needs_of(MARKED), "at the server"

        # the other role's user needs one once the role holds the capability
        open_fold(page, f".role-panel[data-key='{late}']")
        open_fold(page, f".role-panel[data-key='{late}'] .role-caps-fold")
        role = page.locator(f".role-panel[data-key='{late}']")
        role.locator(".role-caps label.switch[title='cubes.reboot'] .slider").click()
        role.locator("button[type=submit]").click()
        ask.wait_for()
        assert other in ask.locator(".affected-list").inner_text(), "the user of the role"
        ask.locator(".confirm-yes").click()
        role.locator("summary .flag-sign").wait_for()
        assert MARKED in next(r for r in api_call("GET", "api/v1/roles")["roles"] if r["key"] == late)["capabilities"], "saved"

        flip(page, NEEDS)
        stays(page, NEEDS, False)
        role.locator("summary .flag-sign").wait_for(state="detached")  # the mark gone
        assert not page.locator(AFFECTED).count()
    finally:
        after_pages(unmark, lambda: remove_user(name), lambda: remove_user(other), lambda: remove_user(boss), lambda: remove_role(key),
                    lambda: remove_role(key + "x"), lambda: remove_role(late))


def test_a_mark_asks_whoever_makes_it_first(new_context, case, watch, guard, after_pages):
    """Whoever marks a capability they hold and has no factor chooses first:
    Cancel changes nothing; "Later, with a code" makes the change, shows the
    code once and leaves the session limited, which then changes no mark."""
    boss = user_name(case, "chooser")
    try:
        remove_user(boss)
        api_call("POST", "api/v1/users", {"name": boss, "role": "owner", "password": FACTOR_PASSWORD})
        page = at_capabilities(new_context, guard, watch, boss)
        watch.expected += [("/second-factor", 409)]
        flip(page, NEEDS)
        dialog = page.locator("dialog.unlock-ask[open]")
        dialog.wait_for()
        says(page, "dialog.unlock-ask .unlock-text", "unlock.chooseText")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        named_buttons(page, "the choice")
        dialog.locator(".unlock-cancel").click()
        stays(page, NEEDS, False)
        assert not needs_of(MARKED), "nothing changed"

        flip(page, NEEDS)
        dialog.locator(".unlock-later").click()
        page.locator(AFFECTED + " .confirm-yes").click()
        new_code_shown(page)
        assert wait_until(page, "(state.me.withheld || []).length > 0", 10), "the session limited"
        led_to_it(page)
        assert needs_of(MARKED), "marked"
        show_view(page, "system")
        assert wait_until(page, f"document.querySelector({json.dumps(NEEDS + ' input')})?.disabled !== false", 10), "a limited session changes no mark"
    finally:
        after_pages(unmark, lambda: remove_user(boss))


def test_a_mark_after_setting_the_factor_up(new_context, case, watch, guard, after_pages):
    """"Set up now" turns whoever makes the change a factor on in the dialog;
    the change then goes on to the question about the others."""
    boss = user_name(case, "setsup")
    try:
        remove_user(boss)
        api_call("POST", "api/v1/users", {"name": boss, "role": "owner", "password": FACTOR_PASSWORD})
        page = at_capabilities(new_context, guard, watch, boss)
        watch.expected += [("/second-factor", 409)]
        flip(page, NEEDS)
        dialog = page.locator("dialog.unlock-ask[open]")
        dialog.locator(".unlock-setup").click()
        page.locator(".factor-qr").wait_for()
        page.locator("#unlock-factor-code").fill(totp_code(page.locator("#unlock-factor-secret").inner_text()))
        dialog.locator(".factor-form button[type=submit]").click()
        codes_shown(page)
        page.locator(".factor-kept").click()
        page.locator(AFFECTED + " .confirm-yes").click()
        stays(page, NEEDS, True)
        assert wait_until(page, "!(state.me.withheld || []).length", 10), "not limited"
        assert needs_of(MARKED), "marked"
    finally:
        after_pages(unmark, lambda: remove_user(boss))


def test_the_icon_is_chosen_under_appearance(new_context, case, watch, guard, after_pages):
    """The factor's icon in the pill is two keys, or the shield or the
    phone chosen under Appearance, with a preview; one part of it blinks,
    and none where the device asks for reduced motion."""
    key, name = role_key(case, "icon"), user_name(case, "icon")
    try:
        role_with_user(key, name, False)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        require(key, True)
        page.reload()
        wait_rooms(page)
        page.evaluate("() => chooseBlink('on')")
        pill_parts(page, "keys", True)
        show_view(page, "prefs")
        choice = page.locator("#icon-factor-select")
        assert choice.input_value() == "keys", "two keys by default"
        for icon in ("shield", "phone", "keys"):
            choice.select_option(icon)
            pill_parts(page, icon, True)
            uses = page.evaluate("[...document.querySelectorAll('#icon-factor-preview use')].map((u) => u.getAttribute('href'))")
            assert uses == [f"#icon-factor-{icon}", f"#icon-factor-{icon}-base", f"#mark-factor-{icon}"], f"previewed: {uses}"
            assert scroll_width(page) <= case.width, f"no sideways scroll with {icon}"
        page.emulate_media(reduced_motion="reduce")
        pill_parts(page, "keys", False)
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


def test_reset_settle_switch_is_the_owners(new_context, case, watch, guard, after_pages):
    """System settings → Users has the switch of auth.reset_settle_by_other
    (AP SecondFactor v1.20, Block 32, D125-A): on by default, an owner flips
    it and it is written; a user with settings that is no owner sees it
    greyed."""
    boss, other, role = user_name(case, "settleboss"), user_name(case, "settleother"), f"sf-settle-{case.width}-{case.lang}"
    try:
        remove_user(boss)
        remove_user(other)
        remove_role(role)
        api_call("POST", "api/v1/roles", {"key": role, "capabilities": ["read", "settings", "users"]})
        api_call("POST", "api/v1/users", {"name": boss, "role": "owner", "password": FACTOR_PASSWORD})
        api_call("POST", "api/v1/users", {"name": other, "role": role, "password": FACTOR_PASSWORD})
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, boss, FACTOR_PASSWORD)
        show_view(page, "system")
        switch = page.locator("#reset-settle")
        switch.wait_for(state="attached")
        assert wait_until(page, "!document.getElementById('reset-settle').disabled", 5), "enabled once its setting is read, for an owner"
        assert switch.is_checked(), "on by default"
        says(page, "label.switch:has(#reset-settle)", "users.resetSettle")
        says(page, "#reset-settle-hint", "users.resetSettleHint")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        try:
            page.locator("label.switch", has=switch).locator(".slider").click()
            assert wait_until(page, "!document.getElementById('reset-settle').checked", 5), "off"
            assert api_call("GET", "api/v1/settings")["auth.reset_settle_by_other"]["value"] == "false", "written"
        finally:
            api_call("PUT", "api/v1/settings", {"auth.reset_settle_by_other": None})
        second = own_page(new_context, guard, watch, ready="card")
        sign_in(second, other, FACTOR_PASSWORD)
        show_view(second, "system")
        second.locator("#reset-settle").wait_for(state="attached")
        assert wait_until(second, "document.getElementById('reset-settle').disabled", 5), "greyed for a user who is no owner"
    finally:
        after_pages(lambda: remove_user(boss), lambda: remove_user(other), lambda: remove_role(role))
