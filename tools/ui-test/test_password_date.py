# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""My profile says when the password was last set (AP UiCleanup v1.0,
Block 2): a badge in the summary of Change password, the date, its time as
the tooltip, none for a user with keys only. A change taken is said by the
page's toast, the section closes with the focus on its title and no line is
left; a change refused stays in the line of the open section, with no
toast. The password is changed against the server, by a user of each case's
own, removed at the end."""
import datetime

from conftest import api_call, keys_only_page
from helpers import (FACTOR_PASSWORD, frames, has_focus, open_fold, own_page, page_text, remove_user, settled, show_view, sign_in, toast_says,
                     wait_until)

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
    The password changed: the toast, the section closed, the focus on its
    title, its fields empty, no line, the badge with the date the server
    holds. A change with a wrong current password keeps the section open
    with the line, and shows no toast."""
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
        assert toast_says(page, "me.passwordChanged"), "the change taken is said by the toast"
        assert wait_until(page, "!document.getElementById('me-password').open", 5), "the section closes"
        assert has_focus(page, "#me-password-title", 5), "the focus on its title"
        line = page.locator("#me-password-msg")
        assert line.is_hidden() and line.text_content() == "", "no line left"
        fields = [page.locator("#" + f).input_value() for f in ("me-current", "me-new", "me-again")]
        assert fields == ["", "", ""], f"the fields empty: {fields}"
        want = page.evaluate(SAID, changed_at(name))
        # the page reads who is in after the toast is said, and draws the badge anew
        came, got = settled(page, lambda: [badge.inner_text(), badge.get_attribute("title")], lambda got: got == want)
        assert came, f"the badge after the change: {got}, not {want}"
        said = want[0]

        page.evaluate("hideToast()")
        watch.expected += [("/api/v1/login", 401), ("/api/v1/login/finish", 401)]
        open_fold(page, "#me-password")
        submit(page, "not-the-password-01", FACTOR_PASSWORD)
        assert wait_until(page, "document.getElementById('me-password-msg').classList.contains('bad')", 10), "the line says why"
        frames(page)
        assert page.locator("#me-password").evaluate("(d) => d.open"), "the section open"
        assert page.locator("#toast").evaluate("(e) => e.classList.contains('hidden')"), "no toast"
        assert badge.inner_text() == said, "the date as it was"
    finally:
        after_pages(lambda: remove_user(name))
