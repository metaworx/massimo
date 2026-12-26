# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A user's e-mail address (AP Mail v1.0, Block 6; ui/src/shared/email.tsx):
My profile's fold E-mail address, with the address, the current password,
Save, Send again and Remove address, and its badge, not confirmed and
confirmed; the same fold in a user's panel of System settings → Users,
without a password; and a provider's switch for its verified address.
The suite's server mails nothing and has no public address, so the address
set here waits: the confirmed state is the server's answer stubbed, read
again at the event the mailed link's dialog raises."""
import json

import pytest

from conftest import api_call, keys_only_page
from helpers import (FACTOR_PASSWORD, has_focus, open_fold, open_system_panel, own_page, page_text, password_user, remove_user, safe_route, scroll_width,
                     settled, show_view, sign_in, undo, wait_until)

FOLD = "#me-email"
# What a change taken says, whichever way the server's mail stands.
SAVED = ("email.sent", "email.savedOff", "email.savedNoUrl", "email.savedLimited")
# The same of the mail asked again, which saves nothing.
RESENT = ("email.resent", "email.resentOff", "email.resentNoUrl")


def line_says(page, sel, keys, address="", seconds=10):
    """Waits until the message line sel says the text of one of keys, about address."""
    return wait_until(page, f"{json.dumps(list(keys))}.some((k) => (document.querySelector({sel!r})?.textContent || '')"
                            f".includes(t(k, {{ address: {address!r} }})))", seconds)


def badge(page, title):
    """The text of the badge in a fold's summary, "" for none."""
    return page.evaluate("(sel) => document.querySelector(sel + ' .flag')?.textContent || ''", title)


def test_own_address_set_sent_again_and_removed(new_context, case, watch, guard, after_pages):
    """No badge at first and Save off; a Save without the current password
    sends nothing and puts the focus in it; with it the address waits, the
    badge says so, the line with Send again shows; the confirmed address
    shows with its badge once the user is read again; Remove address takes
    the password too, and leaves no address."""
    name = f"email-{case.width}-{case.lang}"
    address = f"{name}@example.org"
    password_user(name)
    try:
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        upgraded, _ = settled(page, lambda: api_call("GET", f"api/v1/users/{name}")["auth_version"], lambda v: v == 2)
        assert upgraded, "the sign-in moved the password to version 2"
        show_view(page, "profile")
        page.locator(FOLD + "-title").wait_for()
        assert badge(page, FOLD + "-title") == "", "no address, no badge"
        open_fold(page, FOLD)
        save = page.locator(FOLD + "-form button[type=submit]")
        assert save.is_disabled(), "nothing typed, nothing to save"
        assert page.locator(FOLD + " .email-remove").count() == 0, "nothing to remove"

        page.locator(FOLD + "-address").fill(address)
        save.click()
        assert has_focus(page, FOLD + "-current", 5), "the current password is asked for, the focus in it"
        assert line_says(page, "#profile-msg", ["email.currentNeeded"]), "and the line says so"
        assert "email_pending" not in api_call("GET", f"api/v1/users/{name}"), "nothing was sent"

        page.locator(FOLD + "-current").fill(FACTOR_PASSWORD)
        save.click()
        assert wait_until(page, f"document.querySelector('{FOLD}-title .flag')?.textContent === t('email.pending')", 10), "the badge: not confirmed"
        assert line_says(page, "#profile-msg", SAVED, address), "the line says how the mail went"
        assert api_call("GET", f"api/v1/users/{name}").get("email_pending") == address, "the address waits on the server"
        # the suite's server has its e-mail off: the line says why no mail goes
        assert page.locator(FOLD + " .email-pending-line").inner_text() == page_text(page, "email.pendingOff", address=address)
        assert page.locator(FOLD + "-current").input_value() == "", "the password typed is gone"
        assert save.is_disabled(), "saved: nothing to save"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the fold open"

        page.locator(FOLD + " .email-resend").click()
        assert line_says(page, "#profile-msg", RESENT, address), "Send again says how the mail went"

        # what is typed and not saved stays over closing the fold
        page.locator(FOLD + "-address").fill("typed@example.org")
        page.locator(FOLD + "-title").click()
        assert wait_until(page, f"!document.querySelector('{FOLD}').open", 5), "closed"
        open_fold(page, FOLD)
        assert page.locator(FOLD + "-address").input_value() == "typed@example.org", "the draft survived"
        page.locator(FOLD + "-address").fill(address)

        # confirmed: the server's answer as it is once the link is redeemed, read at the dialog's event
        user = api_call("GET", f"api/v1/users/{name}")
        user.pop("email_pending")
        user.update(email=address, email_verified=True)

        def confirmed(route):
            if route.request.method != "GET":
                return route.continue_()
            route.fulfill(status=200, content_type="application/json", body=json.dumps(user))

        safe_route(page, "**/api/v1/me/profile", confirmed)
        page.evaluate("document.dispatchEvent(new Event('emailverified'))")
        assert wait_until(page, f"document.querySelector('{FOLD}-title .flag')?.textContent === t('email.verified')", 10), "the badge: confirmed"
        assert page.locator(FOLD + " .email-in-effect").inner_text() == page_text(page, "email.inEffect", address=address)
        assert page.locator(FOLD + " .email-pending").count() == 0, "nothing waits"
        page.unroute("**/api/v1/me/profile")

        remove = page.locator(FOLD + " .email-remove")
        remove.click()
        assert has_focus(page, FOLD + "-current", 5), "a removal takes the password too"
        page.locator(FOLD + "-current").fill(FACTOR_PASSWORD)
        remove.click()
        assert line_says(page, "#profile-msg", ["email.removed"]), "removed"
        assert wait_until(page, f"!document.querySelector('{FOLD}-title .flag')", 10), "no badge"
        got = api_call("GET", f"api/v1/users/{name}")
        assert "email_pending" not in got and "email" not in got, f"no address on the server: {got}"

        # a confirmed address removed: the server's answer as it is within its seven days, shown with its end
        until = "2026-12-08T10:00:00Z"
        kept = dict(got, email_kept=address, email_kept_until=until)

        def removed(route):
            if route.request.method != "GET":
                return route.continue_()
            route.fulfill(status=200, content_type="application/json", body=json.dumps(kept))

        safe_route(page, "**/api/v1/me/profile", removed)
        page.evaluate("document.dispatchEvent(new Event('emailverified'))")
        assert wait_until(page, f"!!document.querySelector('{FOLD} .email-kept')", 10), "the address still in effect"
        line = page.locator(FOLD + " .email-kept").inner_text()
        assert address in line and "2026" in line and "{" not in line, line
        assert page.locator(FOLD + " .email-in-effect").count() == 0, "not as the confirmed one"
        page.unroute("**/api/v1/me/profile")
    finally:
        after_pages(lambda: remove_user(name))


def test_a_waiting_address_beside_the_confirmed_one(new_context, case, watch, guard, after_pages):
    """With a confirmed address and another that waits, the waiting one is
    dropped by itself, by setting the confirmed one again, and Remove address
    asks first, naming both. A page whose addresses another page changed
    meanwhile drops nothing: it sends nothing and shows what holds. The two
    are the server's answer stubbed."""
    name = f"email-both-{case.width}-{case.lang}"
    address, waiting = f"{name}@example.org", f"new-{name}@example.org"
    password_user(name)
    try:
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        upgraded, _ = settled(page, lambda: api_call("GET", f"api/v1/users/{name}")["auth_version"], lambda v: v == 2)
        assert upgraded, "the sign-in moved the password to version 2"
        user = api_call("GET", f"api/v1/users/{name}")
        user.update(email=address, email_verified=True, email_pending=waiting)
        sent = []

        def profile(route):
            if route.request.method == "PUT":
                sent.append(route.request.post_data_json)
            route.fulfill(status=200, content_type="application/json", body=json.dumps(user))

        safe_route(page, "**/api/v1/me/profile", profile)
        show_view(page, "profile")
        page.locator(FOLD + "-title").wait_for()
        open_fold(page, FOLD)
        current = page.locator(FOLD + "-current")

        # confirmed elsewhere since the page was drawn: the one it holds is stale
        address = f"elsewhere-{name}@example.org"
        user.update(email=address)
        current.fill(FACTOR_PASSWORD)
        page.locator(FOLD + " .email-drop").click()
        assert line_says(page, "#profile-msg", ["email.stale"]), "the line says nothing was done"
        assert wait_until(page, f"document.querySelector('{FOLD} .email-in-effect')?.textContent.includes('{address}')", 10), "what holds is shown"
        assert sent == [], f"nothing sent: {[s['email'] for s in sent]}"

        assert wait_until(page, f"document.querySelector('{FOLD}-current').value === ''", 10), "the form is reset"
        current.fill(FACTOR_PASSWORD)
        page.locator(FOLD + " .email-drop").click()
        assert settled(page, lambda: len(sent), lambda n: n == 1)[0], "one write"
        assert sent[0]["email"] == address, f"the confirmed address set again: {sent[0]['email']!r}"

        assert wait_until(page, f"document.querySelector('{FOLD}-current').value === ''", 10), "the form is reset"
        current.fill(FACTOR_PASSWORD)
        page.locator(FOLD + " .email-remove").click()
        ask = page.locator(".email-remove-ask")
        ask.locator(".confirm-yes").wait_for()
        assert page_text(page, "email.removeBoth", address=address, pending=waiting) in ask.inner_text(), "both named"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        ask.locator(".confirm-no").click()
        assert len(sent) == 1, "nothing sent by Cancel"
        page.locator(FOLD + " .email-remove").click()
        ask.locator(".confirm-yes").click()
        assert settled(page, lambda: len(sent), lambda n: n == 2)[0], "one write by Yes"
        assert sent[1]["email"] == "", f"removed: {sent[1]['email']!r}"
        page.unroute("**/api/v1/me/profile")
    finally:
        after_pages(lambda: remove_user(name))


def test_without_a_password_no_form(new_context, case, watch, guard, after_pages):
    """A user with keys only gets a line in place of the form: its own
    address is changed with the password alone."""
    name = f"email-keys-{case.width}-{case.lang}"
    try:
        page = keys_only_page(new_context, guard, watch, name)
        show_view(page, "profile")
        page.locator(FOLD + "-title").wait_for()
        open_fold(page, FOLD)
        assert page.locator(FOLD + " .email-needs-password").inner_text() == page_text(page, "email.needsPassword")
        assert page.locator(FOLD + "-form").count() == 0, "no form"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        after_pages(lambda: remove_user(name))


@pytest.mark.fresh_session
def test_another_users_address_in_its_panel(page, case, after_pages):
    """The owner sets another user's address in the user's panel, with no
    password field: it waits, and the panel says not confirmed."""
    name = f"email-of-{case.width}-{case.lang}"
    address = f"{name}@example.org"
    password_user(name)
    try:
        fold = f"[id='user-email-{name}']"
        panel = open_system_panel(page, f".user-panel[data-name='{name}']")
        panel.locator(fold).wait_for()
        open_fold(page, fold)
        assert panel.locator("input[name=current_password]").count() == 0, "no password in the form: the page's dialog asks"
        assert panel.locator(fold + " input[name=email]").get_attribute("autocomplete") == "off", "not the viewer's own address"
        panel.locator(fold + " input[name=email]").fill(address)
        panel.locator(fold + " form button[type=submit]").click()
        assert wait_until(page, f"document.querySelector(\"{fold} summary .flag\")?.textContent === t('email.pending')", 10), "the badge: not confirmed"
        assert api_call("GET", f"api/v1/users/{name}").get("email_pending") == address, "the address waits on the server"
        assert "email" not in api_call("GET", f"api/v1/users/{name}"), "set by another, it is not confirmed"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the fold open"
    finally:
        after_pages(lambda: remove_user(name))


def test_providers_switch(page, case):
    """A provider's form has the switch for its verified address, on for a
    provider that never set it; Save sends it."""
    key = f"email-{case.width}-{case.lang}"
    undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    api_call("POST", "api/v1/providers", {"key": key, "name": "Mail", "issuer": "https://cloud.example.com", "client_id": "massimo", "enabled": False})
    try:
        sent = []

        def put(route):
            if route.request.method != "PUT":
                return route.continue_()
            sent.append(route.request.post_data_json)
            route.fulfill(status=200, content_type="application/json", body=json.dumps(next(p for p in api_call("GET", "api/v1/providers") if p["key"] == key)))

        safe_route(page, f"**/api/v1/providers/{key}", put)
        panel = open_system_panel(page, f".provider-panel[data-key='{key}']")
        switch = panel.locator("input[name=email_counts]")
        switch.wait_for(state="attached")
        assert switch.is_checked(), "on by default"
        assert panel.get_by_text(page_text(page, "providers.emailCounts"), exact=True).count() == 1, "the switch is named"
        switch.evaluate("(e) => e.click()")
        panel.locator("form button[type=submit]").click()
        assert settled(page, lambda: len(sent), lambda n: n == 1)[0], "one Save"
        assert sent[0]["email_counts"] is False, f"the switch is sent: {sent[0]}"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        api_call("DELETE", f"api/v1/providers/{key}")
