# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""System settings → E-mail (AP Mail, Block 2), as the owner: the
smarthost and the sender saved, the password never read back, forgotten
when the server changes, and a test mail to a smarthost that does not
answer. No mail leaves the machine: the smarthost is a port of this
computer with nothing behind it."""
import json
import socket

import pytest

from conftest import OWNER_PASSWORD, api_call
from helpers import answer_ask, choose_dots, named_buttons, open_add_user, open_fold, own_page, remove_user, safe_route, scroll_width, show_view, wait_until

PASSWORD = "smtp-password-of-the-ui-test"
DEFAULTS = {"on": False, "host": "", "port": 587, "mode": "starttls", "user": "", "ca": "", "from_name": "", "from": "",
            "reply_to": "", "per_hour": 30, "per_day": 200, "password": ""}


def closed_port():
    """A port of this computer with no listener."""
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


@pytest.mark.fresh_session
def test_settings_and_test_mail(page, case, watch):
    """Saved, the password is said to be set and its field is empty; a new
    port says it will be forgotten, and Save forgets it; the test mail
    says at which step it stopped; nothing overflows."""
    try:
        show_view(page, "system")
        card = page.locator("#sys-mail")
        card.locator("#mail-host").wait_for()
        assert card.locator(".mail-no-url").is_visible(), "the suite's server has no public https address, and the card says so"
        hint = card.locator("#mail-password").locator("xpath=..").locator(".field-hint")
        said = lambda key: page.evaluate("(k) => t(k)", key)
        assert hint.inner_text() == said("mail.passwordNone")
        card.locator("#mail-host").fill("127.0.0.1")
        card.locator("#mail-port").fill(str(closed_port()))
        card.locator("#mail-mode").select_option("plain")
        card.locator("#mail-user").fill("massimo")
        card.locator("#mail-password").fill(PASSWORD)
        card.locator("#mail-from").fill("massimo@example.org")
        watch.expected.append(("/api/v1/mail", 403))  # where mail goes asks the password, every time
        card.locator(".mail-form button[type=submit]").click()
        answer_ask(page, "owner", OWNER_PASSWORD)
        assert wait_until(page, "document.querySelector('#mail-msg').textContent.includes(t('mail.saved'))", 5), "saved"
        assert card.locator("#mail-password").input_value() == "", "the password field empty again"
        assert hint.inner_text() == said("mail.passwordSet")
        assert api_call("GET", "api/v1/mail")["password"] == "set"

        card.locator("#mail-test-to").fill("user@example.org")
        card.locator(".mail-test button[type=submit]").click()
        want = page.evaluate("t('mail.testNoReply', {step: 'connect'})")
        assert wait_until(page, f"(document.querySelector('#mail-test-msg')?.textContent || '').includes({want!r})", 20), "the step it stopped at"

        # a refusal by the server's bounds is said on the card (the 21st of
        # a day and a used-up limit are the server's tests)
        for code in ("mail_test_day", "mail_test_budget"):
            routed = safe_route(page, "**/api/v1/mail/test", lambda r, c=code: r.fulfill(
                status=429, content_type="application/json", body=json.dumps({"error": "refused", "code": c})))
            watch.expected.append(("/api/v1/mail/test", 429))
            card.locator(".mail-test button[type=submit]").click()
            want = page.evaluate("(k) => t(k)", "err." + code)
            assert wait_until(page, f"(document.querySelector('#mail-test-msg')?.textContent || '').includes({want!r})", 10), code
            page.unroute("**/api/v1/mail/test", routed)

        card.locator("#mail-port").fill(str(closed_port()))
        assert hint.inner_text() == said("mail.passwordForgotten"), "a new server forgets the password"
        named_buttons(page, "System settings → E-mail")
        assert scroll_width(page) <= case.width, "no horizontal scroll in System settings → E-mail"
        watch.expected.append(("/api/v1/mail", 403))
        card.locator(".mail-form button[type=submit]").click()
        answer_ask(page, "owner", OWNER_PASSWORD)
        assert wait_until(page, "(() => { const h = document.querySelector('#mail-password').parentElement.querySelector('.field-hint');"
                                " return h.textContent === t('mail.passwordNone'); })()", 5), "no password stored"
        assert api_call("GET", "api/v1/mail")["password"] == "none"
        assert wait_until(page, "!(document.querySelector('#mail-test-msg')?.textContent || '').trim()", 5), \
            "a test mail's result goes with the settings it was about"
        assert page.locator("#caps-list .cap-row[data-key='auth']").count() == 1 and page.locator("#caps-list .cap-row[data-key='mail']").count() == 0, \
            "no switch for every role on mail, the owner's alone"
    finally:
        api_call("PUT", "api/v1/mail", DEFAULTS)


@pytest.mark.fresh_session
def test_security_notices_switch(page, case, watch):
    """The security notices have a switch of their own: off, saved, the card
    says so in a standing line, also after it is shown anew; on again the
    line goes."""
    try:
        show_view(page, "system")
        card = page.locator("#sys-mail")
        switch = card.locator("#mail-security-notices")
        card.locator("#mail-host").wait_for()
        assert switch.is_checked() and card.locator(".mail-notices-off").count() == 0, "on by default"
        card.locator("label.switch:has(#mail-security-notices)").click()
        watch.expected.append(("/api/v1/mail", 403))  # switching them off asks the password
        card.locator(".mail-form button[type=submit]").click()
        answer_ask(page, "owner", OWNER_PASSWORD)
        card.locator(".mail-notices-off").wait_for()
        assert card.locator(".mail-notices-off").inner_text() == page.evaluate("t('mail.noticesOffWarning')")
        assert api_call("GET", "api/v1/mail")["security_notices"] is False
        named_buttons(page, "System settings → E-mail")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the warning"
        card.locator("label.switch:has(#mail-security-notices)").click()
        card.locator(".mail-form button[type=submit]").click()
        assert wait_until(page, "!document.querySelector('#sys-mail .mail-notices-off')", 5), "on again"
        assert api_call("GET", "api/v1/mail")["security_notices"] is True
    finally:
        api_call("PUT", "api/v1/mail", {**DEFAULTS, "security_notices": True})


@pytest.mark.fresh_session
def test_mail_off_by_a_restore(page, case):
    """After a restore the card says why mail is off and how much waits, its
    switch off; Dismiss takes the notice away. The server's answer is made
    up: the suite restores nothing."""
    stored = api_call("GET", "api/v1/mail")
    held = {**stored, "on": False, "off_by_restore": True, "waiting": 3}
    safe_route(page, "**/api/v1/mail", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(held)))
    safe_route(page, "**/api/v1/mail/dismiss", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(stored)))
    show_view(page, "system")
    card = page.locator("#sys-mail")
    banner = card.locator(".mail-restored")
    banner.wait_for()
    said = page.evaluate("t('mail.restoredOff') + ' ' + t('mail.restoredWaiting', {n: 3})")
    assert banner.locator("p").inner_text() == said
    assert not card.locator("#mail-on").is_checked(), "the switch off"
    named_buttons(page, "System settings → E-mail")
    assert scroll_width(page) <= case.width, "no horizontal scroll with the notice"
    banner.locator("button").click()
    assert wait_until(page, "!document.querySelector('#sys-mail .mail-restored')", 5), "dismissed"


def test_mail_dismiss_asks_for_the_password(page, watch):
    """Dismiss ends the hold, so the server asks for the password: the
    dialog opens, and with the password the notice goes. The server's
    answers are made up: the suite restores nothing."""
    stored = api_call("GET", "api/v1/mail")
    held = {**stored, "on": False, "off_by_restore": True, "waiting": 0}
    asked = []

    def dismiss(route):
        asked.append(route.request.headers)
        if len(asked) == 1:
            route.fulfill(status=403, content_type="application/json", body=json.dumps(
                {"error": "the password is needed", "code": "password_needed", "params": {"user": "owner", "way": "password"}}))
        else:
            route.fulfill(status=200, content_type="application/json", body=json.dumps(stored))

    safe_route(page, "**/api/v1/mail", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(held)))
    watch.expected.append(("/api/v1/mail/dismiss", 403))  # the ask is the test's
    safe_route(page, "**/api/v1/mail/dismiss", dismiss)
    show_view(page, "system")
    banner = page.locator("#sys-mail .mail-restored")
    banner.locator("button").click()
    answer_ask(page, "owner", OWNER_PASSWORD)
    assert wait_until(page, "!document.querySelector('#sys-mail .mail-restored')", 5), "dismissed"
    assert len(asked) == 2, "sent again once the password was taken"


@pytest.mark.fresh_session
def test_a_first_password_waits(page, new_context, case, watch, guard, after_pages):
    """A first password, one another sets and a role raised to owner count
    for the mail settings only 24 hours later: each form says so before,
    and the card then says from when the password counts."""
    name, viewer = f"mfp-{case.width}-{case.lang}", f"mfv-{case.width}-{case.lang}"
    try:
        api_call("POST", "api/v1/users", {"name": name, "role": "owner"})
        api_call("POST", "api/v1/users", {"name": viewer, "role": "viewer"})
        key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui test"})["token"]

        show_view(page, "system")
        panel = page.locator(f".user-panel[data-name='{name}']")
        panel.wait_for()
        choose_dots(panel, ".reset-password", own=True)
        told = panel.locator("form.reset-password .mail-waits")
        told.wait_for()
        assert told.inner_text() == page.evaluate("t('users.mailWaits')"), "another owner's dialog says it"

        raised = page.locator(f".user-panel[data-name='{viewer}']")
        raised.wait_for()
        raised.locator("> summary").click()
        assert raised.locator(".user-form .mail-waits").count() == 0, "a viewer as it is: nothing said"
        raised.locator(f"[id='user-{viewer}-role']").select_option("owner")
        raised.locator(".user-form .mail-waits").wait_for()

        open_add_user(page)
        page.locator("#user-new-role").select_option("viewer")
        assert page.locator("#user-new .mail-waits").count() == 0, "a new viewer: nothing said"
        page.locator("#user-new-role").select_option("owner")
        page.locator("#user-new .mail-waits").wait_for()
        assert scroll_width(page) <= case.width, "no horizontal scroll in Users"
        page.locator("#user-new .form-cancel").click()

        own = own_page(new_context, guard, watch, token=key, ready="started")
        show_view(own, "profile")
        open_fold(own, "#me-password")
        told = own.locator("#me-password .first-password-waits")
        told.wait_for()
        assert told.inner_text() == own.evaluate("t('users.firstPasswordMail')"), "its own form says it"
        assert scroll_width(own) <= case.width, "no horizontal scroll in My profile"

        api_call("PUT", f"api/v1/users/{name}", {"password": "a first password of the ui test"})
        show_view(own, "system")
        card = own.locator("#sys-mail")
        card.locator("label.switch:has(#mail-reset)").click()
        watch.expected.append(("/api/v1/mail", 403))  # the refusal is the test's
        with own.expect_response(lambda r: r.url.endswith("/api/v1/mail") and r.request.method == "PUT") as sent:
            card.locator(".mail-form button[type=submit]").click()
        until = sent.value.json()["params"]["until"]
        want = own.evaluate("(u) => t('err.mail_password_too_new', {until: MassimoParts.fmtWhen(u)})", until)
        assert until not in want, "the time is named as the page names one"
        assert wait_until(own, f"(document.querySelector('#mail-msg')?.textContent || '').includes({want!r})", 10), "from when it counts"
        assert own.locator("dialog.password-ask[open]").count() == 0, "no password asked"
        assert scroll_width(own) <= case.width, "no horizontal scroll"
    finally:
        after_pages(lambda: remove_user(name))
        after_pages(lambda: remove_user(viewer))
