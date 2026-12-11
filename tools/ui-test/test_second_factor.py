# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The second factor (AP SecondFactor v1.4; docs/api-v1.md, "The second
factor"; docs/ui.md): a user with one signs in by name and password, and
the sign-in card then asks for the code of the authenticator app, or a
recovery code, in the password form's place, Back returning to it; the
password's dialog asks for it after the password, and My profile's
current password in a dialog of its own. My profile turns it on, with a
QR code and a first code, gives its recovery codes once, renews them and
turns it off. A role that requires it has the sign-in of a user without
one set it up first; Roles has the switch, and My profile and Users say
where it is missing. The tests compute the codes from the user's secret
(totp_code)."""
import email.utils
import json
import time

from conftest import api_call
from helpers import (ASK_OPEN, DIALOG_OPEN, FACTOR_PASSWORD, OWNER_PASSWORD, assert_login_card_centred, each_language, factor_user,
                     frames, grant_clipboard, hold, named_buttons, own_page, released, remove_role, remove_user, reopen, safe_route, scroll_width,
                     sessions_of, settled, show_view, sign_in, totp_code, unhold, wait_held, wait_rooms, wait_until, wrong_totp)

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
        assert (field.get_attribute("autocomplete"), field.get_attribute("inputmode")) == ("one-time-code", "numeric"), "a one-time code's field"
        assert wait_until(page, "document.activeElement && document.activeElement.id === 'login-code'", 5), "the focus in it"
        assert not page.locator("#login-password").is_visible() and not page.locator("#login-ways").is_visible(), "in the password's place"
        assert not page.locator(".second-skew").count(), "the clocks agree: nothing said of them"
        says(page, "#login-second .second-text", "second.text")
        named_buttons(page, "the code step")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        assert not sessions_of(name), "no session from the password alone"

        field.fill(wrong_totp(secret))
        page.locator(SUBMIT).click()
        says(page, "#login-second .second-error", "second.wrong", {"tries": 2})
        assert field.input_value() == "", "the field emptied"

        field.fill(totp_code(secret))
        page.locator(SUBMIT).click()
        signed_in(page, name)
        assert len(sessions_of(name)) == 1, "one session"
    finally:
        after_pages(lambda: remove_user(name))


def test_back_and_a_recovery_code(new_context, case, watch, guard, after_pages):
    """Back returns to the password, which is kept, nothing said; Use a
    recovery code turns the field into one for it, saying how many are
    left, and the code signs in."""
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
        page.locator("#login-code").wait_for()
        page.locator("#login-second .second-switch").click()
        says(page, "#login-second .second-text", "second.recoveryText", {"left": 10})
        field = page.locator("#login-code")
        assert field.get_attribute("name") == "recovery" and field.get_attribute("inputmode") is None, "a field for a recovery code"
        field.fill(codes[0])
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
        row.locator(".change-key").click()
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
        page.locator("#login-second .second-switch").click()  # a recovery code, which leaves both of the app's next codes
        page.locator("#login-code").fill(codes[0])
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
        says(page, "#me-password-msg", "me.passwordChanged")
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
        assert not page.locator("dialog.password-ask .second-switch").count(), "the app's code alone is taken with the current password"
        page.locator("#password-ask-code").fill(totp_code(secret))
        page.locator("dialog.password-ask button[type=submit]").click()
        says(page, "#me-password-msg", "me.passwordChanged")
        assert api_call("GET", "api/v1/users/" + name)["auth_version"] == 2, "the new password is stored"
    finally:
        after_pages(lambda: remove_user(name))


def test_the_code_step_fits_in_every_language(new_context, case, watch, guard, after_pages):
    """The card with the code step, and with the recovery code's, in the
    case's language and in French, Italian, Dutch and Polish: in the
    middle of the window, nothing cut, no horizontal scroll."""
    name = user_name(case, "fit")
    try:
        factor_user(name)
        page = at_the_code(new_context, guard, watch, name)

        def check(lang):
            assert scroll_width(page) <= case.width, f"no horizontal scroll in {lang}"
            assert_login_card_centred(page, f"the code step in {lang}")

        for _ in range(2):  # the app's code, then the recovery code
            check(case.lang)
            each_language(page, case, "login.title", check)
            page.locator("#login-second .second-switch").click()
    finally:
        after_pages(lambda: remove_user(name))


def at_my_factor(new_context, guard, watch, name, recovery=None):
    """A page of its own with name signed in, by a recovery code where one
    is given, at My profile with its Second factor open."""
    page = own_page(new_context, guard, watch, ready="card")
    if recovery:
        password_given(page, name)
        page.locator("#login-second .second-switch").click()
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


def with_password(name):
    """A user made anew with a password and no second factor."""
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "operator", "password": FACTOR_PASSWORD})


def test_my_profile_turns_it_on(new_context, case, watch, guard, after_pages):
    """Turn on shows the new secret as a QR code, as text in groups of
    four and as a link; a wrong first code is said and changes nothing; the
    right one, with the other sessions and keys to be ended, turns it on,
    Cancel off while it is on its way. The ten recovery codes are shown,
    copied, and gone once kept."""
    name = user_name(case, "on")
    try:
        with_password(name)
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
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        named_buttons(page, "setting up a second factor")

        field = page.locator("#me-factor-code")
        field.fill(wrong_totp(secret))
        page.locator(SEND).click()
        says(page, REFUSED, "factor.wrongCode")
        assert field.input_value() == "", "the field emptied"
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
        with_password(name)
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


def signed_in_past_a_reset(name, code):
    """A session of name's, whose factor was reset: the password, the
    one-time code, and the factor put off. Over the API, since the card
    does not ask for the one-time code yet."""
    step = api_call("POST", "api/v1/login", {"user": name, "password": FACTOR_PASSWORD, "label": "ui-test-past-reset"})
    assert step["second"] == "setup_code", f"the one-time code asked: {step}"
    setup = api_call("POST", "api/v1/login/second", {"pending": step["pending"], "code": code})
    assert setup["second"] == "enrol" and setup["reset"]["by"] == "owner", f"the setup, with who reset it: {setup}"
    return api_call("POST", "api/v1/login/second", {"pending": setup["pending"], "skip": True})["token"]


def test_a_reset_is_told_until_dismissed(new_context, case, watch, guard, after_pages):
    """A user whose factor was reset is told at the top of the page once
    signed in with the one-time code, by whom and when, in every language
    without a sideways scroll; Dismiss settles it at the server, and it is
    gone after a reload."""
    name = user_name(case, "reset")
    notice = "#factor-reset"
    try:
        factor_user(name)
        # the reset is a signed-in person's, not a key's
        owner = api_call("POST", "api/v1/login", {"user": "owner", "password": OWNER_PASSWORD, "label": "ui-test-reset"})["token"]
        code = api_call("DELETE", f"api/v1/users/{name}/second-factor", token=owner, password=OWNER_PASSWORD)["setup_code"]
        api_call("POST", "api/v1/logout", token=owner)
        page = own_page(new_context, guard, watch, token=signed_in_past_a_reset(name, code), ready="started")
        page.locator(notice + " li").wait_for()
        reset, = api_call("GET", "api/v1/me", token=page.evaluate("state.token"))["factor_resets"]
        says(page, "#factor-reset-title", "factorReset.title")
        assert reset["by"] == "owner", f"who reset it: {reset}"
        says(page, notice + " .factor-reset-by", "factorReset.by", {"name": "owner"})
        says(page, notice + " .factor-reset-hint", "factorReset.hint")
        says(page, notice + " li button", "factorReset.dismiss")
        assert page.locator(notice).bounding_box()["y"] < page.locator(".room").first.bounding_box()["y"], "over the rooms"
        named_buttons(page, "the notice of a reset")
        for lang in ("en", "de", "fr", "it", "nl", "pl"):
            page.evaluate("(l) => changeLanguage(l).then(applyLanguage)", lang)
            says(page, "#factor-reset-title", "factorReset.title")
            frames(page)
            assert scroll_width(page) <= case.width, f"no sideways scroll in {lang}: {scroll_width(page)} px"
        page.evaluate("() => changeLanguage('auto').then(applyLanguage)")

        page.locator(notice + " li button").click()
        page.locator(notice + " li").wait_for(state="detached")
        assert not page.locator(notice).is_visible(), "the notice gone"
        assert "factor_resets" not in api_call("GET", "api/v1/me", token=page.evaluate("state.token")), "settled at the server"
        page.reload()
        wait_rooms(page)
        frames(page)
        assert not page.locator(notice + " li").count(), "and after a reload"
    finally:
        after_pages(lambda: remove_user(name))


def test_a_secret_that_took_too_long_starts_again(new_context, case, watch, guard, after_pages):
    """A first code for a secret the server no longer holds (ten minutes
    passed) says so and shows Turn on again; Cancel leaves it off too."""
    name = user_name(case, "slow")
    gone = json.dumps({"error": "no second factor is being set up here", "code": "2fa_enrol_not_started"})
    try:
        with_password(name)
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


def one_time_code_for(name):
    """A one-time code the owner makes for name: a signed-in person's, not
    a key's, and made while no capability is marked, which would limit the
    owner's session."""
    owner = api_call("POST", "api/v1/login", {"user": "owner", "password": OWNER_PASSWORD, "label": "ui-test-code"})["token"]
    code = api_call("POST", f"api/v1/users/{name}/second-factor/code", token=owner, password=OWNER_PASSWORD)["setup_code"]
    api_call("POST", "api/v1/logout", token=owner)
    return code


def sending_the_code(page, code):
    """The page's request for a new secret goes with the one-time code,
    which My profile does not ask for yet."""
    safe_route(page, FACTOR, lambda route: route.continue_(post_data=json.dumps({"code": code}))
               if route.request.method == "POST" else route.fallback())


def test_my_profile_says_it_is_missing(new_context, case, watch, guard, after_pages):
    """A user signed in before the role required a factor stays in; My
    profile then says that one is required and missing, until it is on."""
    key, name = role_key(case, "me"), user_name(case, "missing")
    try:
        role_with_user(key, name, False)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        show_view(page, "profile")
        page.locator("#me-factor-title").wait_for()
        assert not page.locator("#me-factor-required").count(), "nothing said while not required"
        sending_the_code(page, one_time_code_for(name))
        require(key, True)
        show_view(page, "tiles")
        show_view(page, "profile")  # My profile reads the user again
        says(page, "#me-factor-required", "factor.required")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        page.locator("#me-factor-title").click()
        page.locator("#me-factor-on").click()
        page.locator(".factor-qr").wait_for()
        page.locator("#me-factor-code").fill(totp_code(page.locator("#me-factor-secret").inner_text()))
        page.locator(SEND).click()
        codes_shown(page)
        page.locator("#me-factor-required").wait_for(state="detached")
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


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


def led_to_it(page):
    """The notice and the pill's sign are there."""
    page.locator(MISSING).wait_for(state="visible")
    says(page, MISSING + " p", "factor.missing")
    says(page, SET_UP, "factor.setUpNow")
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
    item = page.locator("#cube-problems .problems-list button.problem-action", has_text=page.evaluate("t('factor.setUp')"))
    item.wait_for()
    return item


def test_a_running_session_is_led_to_the_setup(new_context, case, watch, guard, after_pages):
    """A session running when its role starts to require a second factor
    shows a notice at the top of the page and an item in the header's pill,
    in every language without a sideways scroll; each opens My profile's
    setup; both go once the factor is on and come back when it is turned
    off. A user without a password is asked for none."""
    key, name = role_key(case, "led"), user_name(case, "led")
    try:
        role_with_user(key, name, False)
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        not_led(page, "while the role requires none")
        sending_the_code(page, one_time_code_for(name))
        require(key, True)
        page.reload()
        wait_rooms(page)
        led_to_it(page)
        assert page.locator(MISSING).bounding_box()["y"] < page.locator(".room").first.bounding_box()["y"], "over the rooms"
        named_buttons(page, "the notice of a missing factor")
        for lang in ("en", "de", "fr", "it", "nl", "pl"):
            page.evaluate("(l) => changeLanguage(l).then(applyLanguage)", lang)
            says(page, MISSING + " p", "factor.missing")
            frames(page)
            assert scroll_width(page) <= case.width, f"no sideways scroll in {lang}: {scroll_width(page)} px"
            item = pill_item(page)
            assert scroll_width(page) <= case.width, f"nor with the pill's list open in {lang}"
            page.keyboard.press("Escape")
            item.wait_for(state="hidden")
        page.evaluate("() => changeLanguage('auto').then(applyLanguage)")

        page.locator(SET_UP).click()
        page.locator(".factor-qr").wait_for()
        page.locator(".factor-cancel").click()
        show_view(page, "tiles")
        pill_item(page).click()
        page.locator(".factor-qr").wait_for()
        page.locator("#me-factor-code").fill(totp_code(page.locator("#me-factor-secret").inner_text()))
        page.locator(SEND).click()
        codes_shown(page)
        page.locator(MISSING).wait_for(state="hidden")
        not_led(page, "with the factor on")
        page.locator(".factor-kept").click()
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
        page.locator(MISSING).wait_for(state="hidden")
        not_led(page, "for a user with no password")
    finally:
        after_pages(lambda: remove_user(name), lambda: remove_role(key), unmark)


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
