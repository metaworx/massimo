# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The password reset by mail on the page (AP Mail v1.0, Block 10): the
sign-in card's "Forgot password?" where the server offers the reset, the form
of the mailed link, and the settings on the E-mail card. The suite's server
has no public address, so it offers no reset and mails no link: those routes
are stubbed, the registration answered by the server's own route of a user's
password."""
import json

from conftest import OWNER_PASSWORD, api_call
from helpers import answer_ask, own_page, remove_user, safe_route, scroll_width, show_view, wait_until

OFFERED = "**/api/v1/password-reset"
OPEN = "**/api/v1/mail-links/open"
REGISTER = "**/api/v1/mail-links/register"
REDEEM = "**/api/v1/mail-links/redeem"
ASK = "#mail-link dialog[open]"
TOKEN = "stubbed-token-of-the-ui-test"
NEW = "a fresh password of the ui test 7"


def test_forgot_password_asks_for_the_mail(new_context, case, watch, guard):
    """Where the server offers the reset, "Forgot password?" takes the name
    typed and says one line; the one-time code's way stays beside it."""
    asked = []

    def answer(route):
        if route.request.method == "GET":
            route.fulfill(status=200, content_type="application/json", body='{"offered": true}')
        else:
            asked.append(route.request.post_data_json)
            route.fulfill(status=202, content_type="application/json", body='{"ok": true}')

    page = own_page(new_context, guard, watch, ready="card")
    safe_route(page, OFFERED, answer)
    with page.expect_response(OFFERED):
        page.reload()
    page.locator("#login-user").fill("anna")
    page.locator("#login-forgot").click()
    name = page.locator("#login-reset-name")
    name.wait_for()
    assert name.input_value() == "anna", "the name typed is taken along"
    assert wait_until(page, "document.activeElement?.id === 'login-reset-name'", 5), "and the field has the focus"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    name.press("Enter")
    line = page.locator("#login-reset-said")
    line.wait_for()
    assert line.inner_text() == page.evaluate("t('login.resetSent')")
    assert asked == [{"name": "anna"}], "asked once, and no sign-in sent"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    page.locator("#login-reset-code").click()
    page.locator("#login-one-time").wait_for()


def test_reset_link_sets_the_password(page, case, watch, after_pages):
    """The link's form refuses two passwords that differ, sends the record of
    an OPAQUE registration and the factor's code, never the password, says a
    refused code and then that the password is set."""
    name = f"mr-{case.width}-{case.lang}"
    registered, redeemed = [], []

    def answer_register(route):
        body = route.request.post_data_json
        registered.append(body["token"])
        answer = api_call("POST", f"api/v1/users/{name}/register", {"request": body["request"]})
        route.fulfill(status=200, content_type="application/json", body=json.dumps(answer))

    def answer_redeem(route):
        redeemed.append(route.request.post_data_json)
        if len(redeemed) == 1:
            route.fulfill(status=403, content_type="application/json",
                          body=json.dumps({"error": "wrong code", "code": "2fa_code_wrong"}))
        else:
            route.fulfill(status=204)

    try:
        api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": "placeholder-pass-1"})
        watch.expected.append(("/api/v1/mail-links/redeem", 403))  # the refusal is the test's
        safe_route(page, OPEN, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(
            {"purpose": "reset", "user": name, "name": name, "sign_in": False, "code": True})))
        safe_route(page, REGISTER, answer_register)
        safe_route(page, REDEEM, answer_redeem)
        page.goto(page.url.split("#")[0] + "#mail=" + TOKEN)
        dialog = page.locator(ASK)
        form = dialog.locator(".mail-link-reset")
        form.wait_for()
        assert form.locator(".mail-link-text").inner_text() == page.evaluate(
            "(n) => t('mailLink.reset', {name: n, user: n})", name)
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        form.locator("#mail-link-password").fill(NEW)
        form.locator("#mail-link-again").fill(NEW + "x")
        form.locator("#mail-link-code").fill("123456")
        form.locator(".mail-link-go").click()
        assert wait_until(page, "document.querySelector('.mail-link-error').textContent !== ''"
                          " || document.querySelector('#mail-link-again').getAttribute('aria-invalid') === 'true'"
                          " || document.activeElement?.id === 'mail-link-again'", 5), "the two differ"
        assert registered == [] and redeemed == [], "nothing sent"
        form.locator("#mail-link-again").fill(NEW)
        form.locator(".mail-link-go").click()
        assert wait_until(page, "document.querySelector('.mail-link-error').textContent === t('err.2fa_code_wrong')", 10), "said"
        assert form.locator("#mail-link-code").input_value() == "", "the code emptied"
        form.locator("#mail-link-code").fill("654321")
        form.locator(".mail-link-go").click()
        done = dialog.locator(".mail-link-done")
        done.wait_for()
        assert done.inner_text() == page.evaluate("t('mailLink.resetDone')")
        assert registered == [TOKEN], "one registration, whatever codes were refused"
        assert redeemed[-1]["code"] == "654321" and redeemed[-1]["record"] and redeemed[-1]["ksf"]
        assert redeemed[-1]["token"] == TOKEN and redeemed[-1]["purpose"] == "reset"
        assert not any(NEW in json.dumps(r) for r in redeemed), "the password crosses nowhere"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        after_pages(lambda: remove_user(name))


def test_reset_settings_on_the_mail_card(page, case, watch):
    """The switch is off at first; on, it shows the warning and the roles,
    those never reset checked and fixed, and Save keeps both."""
    try:
        show_view(page, "system")
        card = page.locator("#sys-mail")
        card.locator("#mail-reset").wait_for(state="attached")
        assert card.locator(".mail-reset-roles").count() == 0, "off: no roles to choose"
        card.locator("label.switch:has(#mail-reset)").click()
        roles = card.locator(".mail-reset-roles")
        roles.wait_for()
        assert roles.locator(".mail-reset-warning").inner_text() == page.evaluate("t('mail.resetWarning')")
        owner = roles.locator("input[value='owner']")
        assert owner.is_checked() and owner.is_disabled(), "the owner is never reset"
        viewer = roles.locator("input[value='viewer']")
        assert not viewer.is_checked() and not viewer.is_disabled()
        viewer.check()
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        watch.expected.append(("/api/v1/mail", 403))  # the server asks the password
        card.locator(".mail-form button[type=submit]").click()
        answer_ask(page, "owner", OWNER_PASSWORD)
        assert wait_until(page, "document.querySelector('#mail-msg').textContent.includes(t('mail.saved'))", 5), "saved"
        got = api_call("GET", "api/v1/mail")
        assert got["reset"] is True and got["reset_excluded"] == ["viewer"]
    finally:
        api_call("PUT", "api/v1/mail", {"reset": False, "reset_excluded": []})


def test_reset_needs_a_password(new_context, case, watch, guard, after_pages):
    """An owner without a password turns the reset on for nobody: the card
    says to set one first, and nothing asks for a password."""
    name = f"mrp-{case.width}-{case.lang}"
    try:
        api_call("POST", "api/v1/users", {"name": name, "role": "owner"})
        key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui test"})["token"]
        watch.expected.append(("/api/v1/mail", 403))  # the refusal is the test's
        page = own_page(new_context, guard, watch, token=key, ready="started")
        show_view(page, "system")
        card = page.locator("#sys-mail")
        card.locator("label.switch:has(#mail-reset)").click()
        card.locator(".mail-form button[type=submit]").click()
        assert wait_until(page, "document.querySelector('#mail-msg').textContent.includes(t('err.reset_needs_password'))", 5), \
            "the card says to set a password first"
        assert page.locator("dialog.password-ask[open]").count() == 0, "nothing to type it in"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        assert api_call("GET", "api/v1/mail")["reset"] is False
    finally:
        after_pages(lambda: remove_user(name))
