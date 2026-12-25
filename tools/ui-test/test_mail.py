# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""System settings → E-mail (AP Mail, Block 2), as the owner: the
smarthost and the sender saved, the password never read back, forgotten
when the server changes, and a test mail to a smarthost that does not
answer. No mail leaves the machine: the smarthost is a port of this
computer with nothing behind it."""
import socket

import pytest

from conftest import api_call
from helpers import named_buttons, scroll_width, show_view, wait_until

PASSWORD = "smtp-password-of-the-ui-test"
DEFAULTS = {"on": False, "host": "", "port": 587, "mode": "starttls", "user": "", "ca": "", "from_name": "", "from": "",
            "reply_to": "", "per_hour": 30, "per_day": 200, "password": ""}


def closed_port():
    """A port of this computer with no listener."""
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


@pytest.mark.fresh_session
def test_settings_and_test_mail(page, case):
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
        card.locator(".mail-form button[type=submit]").click()
        assert wait_until(page, "document.querySelector('#mail-msg').textContent.includes(t('mail.saved'))", 5), "saved"
        assert card.locator("#mail-password").input_value() == "", "the password field empty again"
        assert hint.inner_text() == said("mail.passwordSet")
        assert api_call("GET", "api/v1/mail")["password"] == "set"

        card.locator("#mail-test-to").fill("user@example.org")
        card.locator(".mail-test button[type=submit]").click()
        want = page.evaluate("t('mail.testNoReply', {step: 'connect'})")
        assert wait_until(page, f"(document.querySelector('#mail-test-msg')?.textContent || '').includes({want!r})", 20), "the step it stopped at"

        card.locator("#mail-port").fill(str(closed_port()))
        assert hint.inner_text() == said("mail.passwordForgotten"), "a new server forgets the password"
        named_buttons(page, "System settings → E-mail")
        assert scroll_width(page) <= case.width, "no horizontal scroll in System settings → E-mail"
        card.locator(".mail-form button[type=submit]").click()
        assert wait_until(page, "(() => { const h = document.querySelector('#mail-password').parentElement.querySelector('.field-hint');"
                                " return h.textContent === t('mail.passwordNone'); })()", 5), "no password stored"
        assert api_call("GET", "api/v1/mail")["password"] == "none"
        assert wait_until(page, "!(document.querySelector('#mail-test-msg')?.textContent || '').trim()", 5), \
            "a test mail's result goes with the settings it was about"
        assert page.locator("#caps-list .cap-row[data-key='auth']").count() == 1 and page.locator("#caps-list .cap-row[data-key='mail']").count() == 0, \
            "no switch for every role on mail, the owner's alone"
    finally:
        api_call("PUT", "api/v1/mail", DEFAULTS)
