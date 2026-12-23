# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""My profile says when the password was last set (AP UiCleanup v1.0,
Block 2): a badge in the summary of Change password, the date, its time as
the tooltip, none for a user with keys only. A change taken is said by the
page's message, the section closes with the focus on its title and no line is
left; a change refused stays in the line of the open section, with no
message. The password is changed against the server, by a user of each case's
own, removed at the end.

Change password also has a switch, End my other sessions and API keys, on at
every opening (AP ServerTrust v1.6, Block 18, D70-A): on, the change sends
end_others and the user's other session and key end while the page's session
stays; off, nothing is sent and nothing ends."""
import datetime
import json
import urllib.error

from conftest import api_call, keys_only_page
from helpers import (FACTOR_PASSWORD, TOAST, close_fold, frames, has_focus, open_fold, own_page, page_text, remove_user, safe_route, sent_requests, settled, show_view,
                     sign_in, toast_says, wait_toast, wait_until)

OTHER = "amber-window-kettle"

# What the badge says of an instant, and its tooltip, in the page's language.
SAID = """(iso) => {
  const day = { year: "numeric", month: "2-digit", day: "2-digit" };
  const when = { ...day, hour: "2-digit", minute: "2-digit", hour12: false };
  const at = new Date(iso);
  return [t("me.passwordChangedOn", { date: new Intl.DateTimeFormat(i18n.lang, day).format(at) }),
          new Intl.DateTimeFormat(i18n.lang, when).format(at)];
}"""


def submit(page, current, new):
    """Change password's form filled and saved."""
    page.locator("#me-current").fill(current)
    page.locator("#me-new").fill(new)
    page.locator("#me-again").fill(new)
    page.locator("#me-password-form button[type=submit]").click()


def changed_at(name):
    """When the server says name's password was last set."""
    return api_call("GET", f"api/v1/users/{name}")["password_changed_at"]


def test_no_badge_with_keys_only(new_context, case, watch, guard, after_pages):
    """A user with keys only reads Set a password, without a badge."""
    name = f"nodate-{case.width}-{case.lang}"
    try:
        page = keys_only_page(new_context, guard, watch, name)
        show_view(page, "profile")
        title = page.locator("#me-password-title")
        title.wait_for()
        assert title.inner_text() == page_text(page, "me.setPassword") and title.locator(".flag").count() == 0, \
            f"keys only: Set a password, no badge: {title.inner_text()!r}"
    finally:
        after_pages(lambda: remove_user(name))


def test_the_badge_and_a_change_taken_or_refused(new_context, case, watch, guard, after_pages):
    """The badge says today, and the upgrade of the sign-in leaves the date.
    The password changed: the message, the section closed, the focus on its
    title, its fields empty, no line, the badge with the date the server
    holds. A change with a wrong current password keeps the section open
    with the line, and shows no message."""
    name = f"date-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "operator", "password": FACTOR_PASSWORD})
    try:
        first = changed_at(name)
        at = datetime.datetime.fromisoformat(first.replace("Z", "+00:00"))
        assert abs((datetime.datetime.now(datetime.timezone.utc) - at).total_seconds()) < 300, f"set now: {first}"
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        upgraded, _ = settled(page, lambda: api_call("GET", f"api/v1/users/{name}")["auth_version"], lambda v: v == 2)
        assert upgraded and changed_at(name) == first, "the upgrade at the sign-in leaves the date"

        show_view(page, "profile")
        badge = page.locator("#me-password-title .flag")
        badge.wait_for()
        said, when = page.evaluate(SAID, first)
        assert badge.inner_text() == said, f"the badge: {badge.inner_text()!r}, not {said!r}"
        assert badge.get_attribute("title") == when, f"its tooltip: {badge.get_attribute('title')!r}, not {when!r}"

        open_fold(page, "#me-password")
        submit(page, FACTOR_PASSWORD, OTHER)
        assert toast_says(page, "me.passwordChanged"), "the change taken is said at the page's foot"
        assert wait_until(page, "!document.getElementById('me-password').open", 5), "the section closes"
        assert has_focus(page, "#me-password-title", 5), "the focus on its title"
        line = page.locator("#me-password-msg")
        assert line.is_hidden() and line.text_content() == "", "no line left"
        fields = [page.locator("#" + f).input_value() for f in ("me-current", "me-new", "me-again")]
        assert fields == ["", "", ""], f"the fields empty: {fields}"
        want = page.evaluate(SAID, changed_at(name))
        # the page reads who is in after the message is said, and draws the badge anew
        came, got = settled(page, lambda: [badge.inner_text(), badge.get_attribute("title")], lambda got: got == want)
        assert came, f"the badge after the change: {got}, not {want}"
        said = want[0]

        page.evaluate("clearToasts()")
        watch.expected += [("/api/v1/login", 401), ("/api/v1/login/finish", 401)]
        open_fold(page, "#me-password")
        submit(page, "not-the-password-01", FACTOR_PASSWORD)
        assert wait_until(page, "document.getElementById('me-password-msg').classList.contains('bad')", 10), "the line says why"
        frames(page)
        assert page.locator("#me-password").evaluate("(d) => d.open"), "the section open"
        assert page.locator(TOAST).count() == 0, "no message"
        assert badge.inner_text() == said, "the date as it was"
    finally:
        after_pages(lambda: remove_user(name))


def alive(token):
    """Whether the server lets a token of the test's own in."""
    try:
        api_call("GET", "api/v1/me", token=token)
    except urllib.error.HTTPError as e:
        assert e.code == 401, f"a token ended is 401, not {e.code}"
        return False
    return True


def test_end_others_is_on_and_sent_or_left_off(new_context, case, watch, guard, after_pages):
    """Change password has the switch on at every opening, with a line that
    names the API keys. Saved on, the change carries end_others and the
    user's other session and key end, the page's own session staying; saved
    off, it carries none and nothing ends."""
    name = f"endothers-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "operator", "password": FACTOR_PASSWORD})
    try:
        # made before the page's sign-in moves the password to version 2, which the plain sign-in no longer takes
        session = api_call("POST", "api/v1/login", {"user": name, "password": FACTOR_PASSWORD})["token"]
        key = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "script"})["token"]
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        show_view(page, "profile")
        open_fold(page, "#me-password")
        switch = page.locator("#me-end-others")
        assert switch.is_checked(), "on at the first opening"
        hint = page.locator("#me-password-form .muted.small")
        assert hint.inner_text() == page_text(page, "me.endOthersHint") and "API" in hint.inner_text(), "the line names the keys"
        sent = sent_requests(page, "PUT", f"**/api/v1/users/{name}")
        submit(page, FACTOR_PASSWORD, OTHER)
        assert toast_says(page, "me.passwordChanged"), "the change taken is said"
        came, got = settled(page, lambda: len(sent), lambda n: n >= 1)
        assert came, f"the change was sent: {got} requests"
        body = sent[-1].post_data_json
        assert body.get("end_others") is True and "password" not in body, f"end_others sent, no password in the clear: {sorted(body)}"
        came, got = settled(page, lambda: [alive(session), alive(key)], lambda a: a == [False, False])
        assert came, f"the other session and the key end: alive {got}"

        # the next opening has it on again; saved off, it ends nothing
        other = api_call("POST", f"api/v1/users/{name}/tokens", {"label": "script2"})["token"]
        assert wait_until(page, "!document.getElementById('me-password').open", 5), "the section closed"
        open_fold(page, "#me-password")
        assert page.locator("#me-end-others").is_checked(), "on again at the next opening"
        page.locator("#me-end-others").uncheck(force=True)
        submit(page, OTHER, FACTOR_PASSWORD)
        assert toast_says(page, "me.passwordChanged"), "the second change is said"
        came, got = settled(page, lambda: len(sent), lambda n: n >= 2)
        assert came, f"the second change was sent: {got} requests"
        assert "end_others" not in sent[-1].post_data_json, "nothing asked of the others"
        assert alive(other), "the key stays"
    finally:
        after_pages(lambda: remove_user(name))


def test_end_others_is_on_again_after_a_hand_close(new_context, case, watch, guard, after_pages):
    """The switch unticked and the fold closed by hand: the next opening has
    it ticked again."""
    name = f"endagain-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "operator", "password": FACTOR_PASSWORD})
    try:
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        show_view(page, "profile")
        open_fold(page, "#me-password")
        page.locator("label.switch:has(#me-end-others)").click()  # the visible switch, as a hand does
        assert wait_until(page, "!document.getElementById('me-end-others').checked", 5), "unticked"
        # closed and opened again as a hand does, each with its toggle event taken: the page hears the closing, which does
        # the reset, before the opening (a close and an open in one task make the browser send one toggle event, of the
        # end state, and the page hears no closing)
        close_fold(page, "#me-password")
        open_fold(page, "#me-password")
        assert wait_until(page, "document.getElementById('me-end-others').checked", 5), "ticked again at the next opening"
    finally:
        after_pages(lambda: remove_user(name))


def test_a_failed_ending_stays_as_an_error_message(new_context, case, watch, guard, after_pages):
    """The server answers end_failed: the password is changed, and the message
    says the others are still there, as an error that stays until it is closed
    (the change is real, the answer is the server's with the field added)."""
    name = f"endfailed-{case.width}-{case.lang}"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "operator", "password": FACTOR_PASSWORD})
    try:
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, name, FACTOR_PASSWORD)
        show_view(page, "profile")
        open_fold(page, "#me-password")

        def answer(route):
            got = route.fetch()
            body = got.json()
            body["end_failed"] = True
            route.fulfill(response=got, body=json.dumps(body))
        safe_route(page, f"**/api/v1/users/{name}", answer)
        submit(page, FACTOR_PASSWORD, OTHER)
        said = wait_toast(page, page_text(page, "me.passwordEndFailed"), bad=True)
        assert said.kind == "error", f"the message is an error, not {said.kind}"
    finally:
        after_pages(lambda: remove_user(name))


def test_set_a_password_has_the_switch_too(new_context, case, watch, guard, after_pages):
    """A user with keys only sees the switch in Set a password, on, and the
    first password carries end_others."""
    name = f"endset-{case.width}-{case.lang}"
    try:
        page = keys_only_page(new_context, guard, watch, name)
        show_view(page, "profile")
        open_fold(page, "#me-password")
        assert page.locator("#me-end-others").is_checked(), "on in Set a password"
        sent = []

        def put(route):
            # the first password is asked for in a dialog, which the stub leaves out: it is the body that counts
            if route.request.method != "PUT":
                return route.continue_()
            sent.append(route.request.post_data_json)
            route.fulfill(status=200, content_type="application/json", body="{}")
        safe_route(page, f"**/api/v1/users/{name}", put)
        page.locator("#me-new").fill(OTHER)
        page.locator("#me-again").fill(OTHER)
        page.locator("#me-password-form button[type=submit]").click()
        assert toast_says(page, "me.passwordSet"), "the first password is said"
        came, got = settled(page, lambda: len(sent), lambda n: n >= 1)
        assert came, f"the password was sent: {got} requests"
        assert sent[-1].get("end_others") is True, "end_others sent"
    finally:
        after_pages(lambda: remove_user(name))
