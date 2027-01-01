# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page of a link from a mail (AP Mail v1.0, Block 5): #mail=<token>
leaves the address at once, the server says what the link does (which
consumes nothing) and only the button does it (boot.js readMailLink,
ui/src/signin/MailLink.tsx). No link can be made on the suite's server, which
has no public address, so the routes are stubbed; the server's own refusal of
a token it does not know is met unstubbed."""
import json

from conftest import URL
from helpers import own_page, safe_route, scroll_width, wait_held, wait_until

ASK = "#mail-link dialog[open]"
OPEN = "**/api/v1/mail-links/open"
REDEEM = "**/api/v1/mail-links/redeem"
TOKEN = "stubbed-token-of-the-ui-test"


def test_link_shown_then_done_by_the_button(page, case):
    """The token leaves the address, opening redeems nothing, the button
    redeems once with the token and the purpose, and the dialog says done."""
    opened, redeemed = [], []

    def answer_open(route):
        opened.append(route.request.post_data_json)
        route.fulfill(status=200, content_type="application/json",
                      body=json.dumps({"purpose": "invite", "user": "anna", "name": "Anna", "sign_in": False}))

    def answer_redeem(route):
        redeemed.append(route.request.post_data_json)
        route.fulfill(status=204)

    safe_route(page, OPEN, answer_open)
    safe_route(page, REDEEM, answer_redeem)
    page.goto(URL + "#mail=" + TOKEN)  # followed in the page already loaded
    dialog = page.locator(ASK)
    dialog.locator(".mail-link-go").wait_for()
    assert "mail=" not in page.url and TOKEN not in page.url, "the token left the address"
    assert dialog.locator(".mail-link-text").inner_text() == page.evaluate("t('mailLink.invite', {name: 'Anna', user: 'anna'})")
    assert opened == [{"token": TOKEN}] and redeemed == [], "opening does nothing"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    assert page.evaluate("somethingOpen()"), "a new server version does not reload an open link away"
    dialog.locator(".mail-link-go").click()
    dialog.locator(".mail-link-done").wait_for()
    assert redeemed == [{"token": TOKEN, "purpose": "invite"}], "one redeem, by the button"
    dialog.locator(".mail-link-close").click()
    assert wait_until(page, f"!document.querySelector({ASK!r})", 5), "closed"
    assert page.evaluate("!somethingOpen()"), "closed, it holds no reload back"


def test_verification_link_names_the_address(page, case):
    """A verification link says which address its button confirms."""
    safe_route(page, OPEN, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(
        {"purpose": "verify", "user": "anna", "name": "Anna", "sign_in": False, "address": "anna@example.org"})))
    page.goto(URL + "#mail=" + TOKEN)
    text = page.locator(ASK + " .mail-link-text")
    text.wait_for()
    assert text.inner_text() == page.evaluate("t('mailLink.verify', {name: 'Anna', user: 'anna', address: 'anna@example.org'})")
    assert "anna@example.org" in text.inner_text(), "the address is named"
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def test_unknown_link_is_refused(page, watch):
    """A token the server does not know: the refusal in the page's words, no
    button to act, and the token gone from the address."""
    watch.expected.append(("/api/v1/mail-links/open", 404))  # the refusal is the test's
    page.evaluate("(h) => history.replaceState(null, '', h)", "#mail=" + TOKEN)
    page.reload()  # the page loaded with the link, as opened from a mail
    dialog = page.locator(ASK)
    dialog.locator(".mail-link-close").wait_for()
    assert dialog.locator(".mail-link-error").inner_text() == page.evaluate("t('err.mail_link_gone')")
    assert dialog.locator(".mail-link-go").count() == 0, "nothing to do"
    assert "mail=" not in page.url, "the token left the address"


def test_token_out_before_the_apps_scripts(new_context, case, watch, guard):
    """boot.js, in <head>, takes the token out of the address: it is gone
    while the page's scripts, held, have not run yet."""
    page = own_page(new_context, guard, watch)
    held = []
    safe_route(page, "**/ui/i18n.js", lambda route: held.append(route))
    page.goto(URL + "#mail=" + TOKEN, wait_until="commit")
    try:
        assert wait_held(page, held), "the first script of the page is held"
        # the browser asks for the held script ahead, while boot.js may not
        # have run yet: what boot.js declares says that it has
        assert wait_until(page, "typeof bootError === 'function'", 5), "boot.js ran"
        assert page.evaluate("typeof t") == "undefined", "the page's scripts have not run"
        assert page.evaluate("location.href").endswith("/"), "the token left the address"
        assert page.evaluate("location.hash") == ""
    finally:
        for route in held:
            route.continue_()


def test_token_out_where_the_app_does_not_start(new_context, case, watch, guard):
    """A page whose app.js does not run, so that it never starts, holds no
    token in its address."""
    page = own_page(new_context, guard, watch)
    safe_route(page, "**/ui/app.js", lambda route: route.fulfill(status=200, content_type="text/javascript", body=""))
    page.goto(URL + "#mail=" + TOKEN)
    assert page.evaluate("document.body.classList.contains('loading')"), "the page did not start"
    assert page.evaluate("location.hash") == "" and TOKEN not in page.url, "the token left the address"
    # the scripts after app.js miss what it defines: the failed start is the test's
    assert all(p.startswith("page error: ") and p.endswith("is not defined") for p in watch.problems), watch.problems
    watch.problems.clear()


def test_a_late_answer_leaves_the_newer_link(page):
    """The answer of a link followed earlier, which comes after that of a
    later one, is not shown in its place."""
    held = []
    safe_route(page, OPEN, lambda route: held.append(route))

    def answer(route, name):
        route.fulfill(status=200, content_type="application/json",
                      body=json.dumps({"purpose": "reset", "user": name, "name": name, "sign_in": False}))

    page.goto(URL + "#mail=" + TOKEN + "-old")
    assert wait_held(page, held), "the first is asked"
    page.goto(URL + "#mail=" + TOKEN + "-new")
    assert wait_held(page, held, n=2), "the second is asked"
    answer(held[1], "newer")
    text = page.locator(ASK + " .mail-link-text")
    text.wait_for()
    with page.expect_response("**/api/v1/mail-links/open"):
        answer(held[0], "older")
    page.evaluate("new Promise((done) => setTimeout(done, 0))")
    assert "newer" in text.inner_text(), "the later link stays"


def test_release_link_cancel_is_the_default(page, case):
    """A link that drops the old address names it alone; Cancel is the
    default button, and only the other one redeems."""
    redeemed = []
    old = "old@example.org"
    safe_route(page, OPEN, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(
        {"purpose": "release", "user": "anna", "name": "Anna", "sign_in": False, "address": old})))

    def answer_redeem(route):
        redeemed.append(route.request.post_data_json)
        route.fulfill(status=204)

    safe_route(page, REDEEM, answer_redeem)
    page.goto(URL + "#mail=" + TOKEN)
    dialog = page.locator(ASK)
    go = dialog.locator(".mail-link-go")
    go.wait_for()
    assert dialog.locator(".mail-link-text").inner_text() == page.evaluate("t('mailLink.release', {address: 'old@example.org'})")
    assert go.inner_text() == page.evaluate("t('mailLink.releaseAct')")
    assert "primary" in dialog.locator(".mail-link-cancel").get_attribute("class"), "Cancel is the default"
    assert "primary" not in go.get_attribute("class")
    assert wait_until(page, "document.activeElement?.classList.contains('mail-link-cancel')", 5), "and has the focus"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    page.keyboard.press("Enter")
    assert wait_until(page, f"!document.querySelector({ASK!r})", 5), "cancelled"
    assert redeemed == [], "Enter drops nothing"
    page.goto(URL + "#mail=" + TOKEN + "-again")
    go.wait_for()
    go.click()
    dialog.locator(".mail-link-done").wait_for()
    assert redeemed == [{"token": TOKEN + "-again", "purpose": "release"}]
