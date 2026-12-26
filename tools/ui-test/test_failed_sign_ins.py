# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The notice of the failed sign-ins on one's own name (AP FailedSignIns
v1.0, Block 2), at the top of the page: each attempt with its time and
address, the newest five listed and the older ones counted; That was me
settles one, for everyone; Hide takes those shown off this person's page,
kept as the preference signins.hidden or, without preferences, in the
browser, and a newer one shows alone; Change password opens My
profile's. Each test makes a user of its own, refuses sign-ins on its
name with a wrong password and removes it; what is left open is settled
after the test (conftest.py, failed_sign_ins_settled)."""
import json
import urllib.error
import urllib.request

import pytest

from conftest import URL, api_call, api_open
from helpers import (answered, api_reads, boxes, frames, me_route, message_line, named_buttons, own_id, Refusal, scroll_width, settled, sign_out, wait_started,
                     wait_until, sign_in, remove_user, own_page, request_taken)

PASSWORD = "quiet-harbour-attempt"

NOTICE = "#failed-sign-ins"
HIDE = "#failed-sign-ins-hide"
# The notice hidden in its place, as it is while there is nothing to tell.
HIDDEN = "document.getElementById('failed-sign-ins').classList.contains('hidden')"
# The lines' ids as the notice lists them, newest first.
LINE_IDS = "[...document.querySelectorAll('#failed-sign-ins li')].map((e) => Number(e.dataset.id))"
# A script run before the page's own at each load: whether the notice has
# been shown at any moment since, so that one drawn and taken back again,
# a hidden attempt flashing before the hiding is read, is seen too.
WATCH_NOTICE = """new MutationObserver(() => {
  const n = document.getElementById('failed-sign-ins');
  if (n && !n.classList.contains('hidden')) window.__noticeShown = true;
}).observe(document, { subtree: true, childList: true, attributes: true });"""
# An API time as the page writes a date and time (fmtWhen of shared/time.ts).
WHEN = """(iso) => new Intl.DateTimeFormat(i18n.lang, { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit',
  minute: '2-digit', hour12: false }).format(new Date(iso))"""


def made_user(role="viewer"):
    """A user of this test's own with PASSWORD; its name, new at each
    call, so that no attempt or lockout of an earlier run is its."""
    name = "fsi-" + own_id()[:16]
    api_call("POST", "api/v1/users", {"name": name, "role": role, "password": PASSWORD})
    return name


def password_sign_in(name, password):
    """The password sign-in (POST api/v1/login) without a token: its status
    and, where it signed in, its answer."""
    req = urllib.request.Request(URL.rstrip("/") + "/api/v1/login", method="POST", headers={"Content-Type": "application/json"},
                                 data=json.dumps({"user": name, "password": password, "label": "ui-test"}).encode())
    try:
        with api_open(req, 10) as resp:
            return resp.status, json.loads(resp.read())
    except urllib.error.HTTPError as e:
        return e.code, None


def fail_sign_ins(name, n=1):
    """n sign-ins on name with a wrong password, each refused and logged as
    a failed sign-in; after each a request with the token, which forgets
    the failed check counted against the address."""
    for _ in range(n):
        status, _ = password_sign_in(name, "not-" + PASSWORD)
        assert status == 401, f"a wrong password of {name} refused: {status}"
        api_call("GET", "api/v1/me")


def session_of(name):
    """A session of name's, by the password sign-in."""
    status, answer = password_sign_in(name, PASSWORD)
    assert status == 200, f"{name} signs in: {status}"
    return answer["token"]


def open_ids(token):
    """The ids of the failed sign-ins the server lists to token's user (GET
    /api/v1/me), newest first."""
    return [a["id"] for a in api_call("GET", "api/v1/me", token=token).get("failed_sign_ins") or []]


def lists(page, ids, what):
    """The notice lists the attempts of the ids, in their order."""
    ok, got = settled(page, lambda: page.evaluate(LINE_IDS), lambda got: got == ids)
    assert ok, f"{what}: the notice lists {ids}, not {got}"


def older(page):
    """The notice's line that counts the older attempts, "" where it has
    none."""
    return page.evaluate("document.querySelector('#failed-sign-ins .failed-sign-ins-older')?.textContent || ''")


def mine(page, line):
    """The That was me of the attempt of the line."""
    return page.locator(f"{NOTICE} li[data-id='{line}'] button")


def focused_line(page):
    """The attempt's id whose button has the focus, 0 for none."""
    return page.evaluate("Number(document.activeElement?.closest('#failed-sign-ins li')?.dataset.id || 0)")


def loaded_anew(page, selector=".room"):
    """The page reloaded and its start over: its tiles drawn and every read
    answered."""
    page.reload()
    wait_started(page, api_reads(page), selector=selector)
    answered(page)
    frames(page)


def test_the_notice_lists_ones_attempts(new_context, case, watch, guard, after_pages):
    """After a sign-in the page tells the user of the failed sign-ins on its
    name, at the top, over the rooms: a title, each attempt with its time
    and the address it came from, newest first, That was me for each, Hide
    and Change password; signed out, the notice is gone."""
    name = made_user()
    try:
        fail_sign_ins(name, 2)
        page = own_page(new_context, guard, watch)
        page.goto(URL)
        sign_in(page, name, PASSWORD)
        listed = api_call("GET", "api/v1/me", token=page.evaluate("state.token"))["failed_sign_ins"]
        assert len(listed) == 2, f"two attempts open: {listed}"
        lists(page, [a["id"] for a in listed], "after the sign-in")
        notice = page.locator(NOTICE)
        assert notice.is_visible(), "the notice shows"
        assert page.locator("#failed-sign-ins-title").inner_text() == page.evaluate("t('signins.title')"), "its title"
        assert notice.get_attribute("aria-labelledby") == "failed-sign-ins-title", "which names it"
        for a in listed:
            row = page.locator(f"{NOTICE} li[data-id='{a['id']}']")
            text = row.locator(".failed-sign-in-what").inner_text()
            assert a["remote"] == "127.0.0.1", f"the address it came from: {a}"
            assert page.evaluate(WHEN, a["time"]) in text, f"its time: {text!r}"
            assert page.evaluate("(a) => t('signins.from', { address: a })", a["remote"]) in text, f"its address: {text!r}"
            button = row.locator("button")
            assert button.inner_text() == page.evaluate("t('signins.mine')"), "That was me"
            assert button.get_attribute("aria-describedby") == row.locator(".failed-sign-in-what").get_attribute("id"), "described by its line"
        assert older(page) == "", "none older to count"
        assert page.locator(HIDE).inner_text() == page.evaluate("t('signins.hide')"), "Hide"
        assert page.locator("#failed-sign-ins-password").inner_text() == page.evaluate("t('me.changePassword')"), "Change password"
        ok, got = settled(page, lambda: boxes(page, notice, page.locator(".room").first), lambda g: g[0]["y"] < g[1]["y"])  # at one moment: the page may draw between two reads
        assert ok, f"the notice over the rooms: {got}"
        named_buttons(page, "the notice of failed sign-ins")
        assert scroll_width(page) <= case.width, f"no sideways scroll with the notice: {scroll_width(page)} px"
        sign_out(page)
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "signed out"
        assert wait_until(page, HIDDEN, 5) and page.evaluate(LINE_IDS) == [], "nothing of the notice left"
    finally:
        after_pages(lambda: remove_user(name))


def test_that_was_me_settles_one(new_context, case, watch, guard, after_pages):
    """Of seven attempts the newest five are listed and two counted. That was
    me settles its attempt at the server, takes it off the notice, the next
    older one appearing, and the focus goes to the one in its place. One
    settled elsewhere meanwhile is refused, which the message line says,
    and leaves the notice too."""
    name = made_user()
    try:
        fail_sign_ins(name, 7)
        token = session_of(name)
        ids = open_ids(token)
        assert len(ids) == 7, f"seven attempts open: {ids}"
        page = own_page(new_context, guard, watch, token=token, ready="started")
        lists(page, ids[:5], "seven open")
        assert older(page) == page.evaluate("tn('signins.older', 2)"), f"two older counted: {older(page)!r}"
        mine(page, ids[0]).click()
        lists(page, ids[1:6], "the newest settled")
        assert older(page) == page.evaluate("tn('signins.older', 1)"), f"one older: {older(page)!r}"
        assert wait_until(page, f"Number(document.activeElement?.closest('#failed-sign-ins li')?.dataset.id || 0) === {ids[1]}", 5), \
            f"the focus on the attempt in its place, not on {focused_line(page)}"
        assert open_ids(token) == ids[1:], "settled at the server, for everyone"
        assert message_line(page) == "", "nothing refused"
        api_call("POST", f"api/v1/log/alerts/{ids[1]}/settle")  # settled by an admin meanwhile, which the page has not read
        said = page.evaluate("t('log.settleFailed', { error: '' })")
        mine(page, ids[1]).click()
        ok, got = settled(page, lambda: message_line(page), lambda got: got.startswith(said) and len(got) > len(said))
        assert ok, f"the refusal said, with the server's reason: {got!r}"
        lists(page, ids[2:7], "settled elsewhere")
        assert older(page) == "", "none older left"
        assert open_ids(token) == ids[2:], "the others open"
    finally:
        after_pages(lambda: remove_user(name))


@pytest.mark.parametrize("role", ["viewer", "guest"])
def test_hide_hides_those_shown_and_a_newer_one_shows_alone(new_context, case, watch, guard, role, after_pages):
    """Hide takes the attempts off this person's page, the focus going to
    ☰; they stay open. Kept as the preference signins.hidden for a viewer,
    and in the browser for a guest, who has no preferences: loaded anew the
    page shows no notice, not even for a moment, and a newer attempt shows
    alone, after another load too."""
    name = made_user(role)
    try:
        fail_sign_ins(name, 2)
        token = session_of(name)
        ids = open_ids(token)
        # a guest without a stay is scoped (Apartments v1.5, Block 10, part 10a): its page has no room tile, ☰ is its start
        page = own_page(new_context, guard, watch, token=token, ready="started" if role == "viewer" else "scoped")
        start = ".room" if role == "viewer" else "#nav-menu > summary"
        page.context.add_init_script(WATCH_NOTICE)
        saved = []
        page.on("request", lambda r: saved.append(r.url) if r.method == "PUT" and r.url.endswith("/signins.hidden") else None)
        lists(page, ids, "two open")
        if role == "viewer":
            with request_taken(page, "/signins.hidden", "PUT"):
                page.locator(HIDE).click()
            assert api_call("GET", "api/v1/me/preferences/signins.hidden", token=token) == {"all": ids[0]}, "kept as the preference"
        else:
            page.locator(HIDE).click()
            kept = page.evaluate("(k) => localStorage.getItem(k)", "massimo.signins.hidden." + name)
            assert json.loads(kept or "null") == {"all": ids[0]}, f"kept in the browser: {kept!r}"
        assert wait_until(page, HIDDEN, 5), "the notice gone"
        assert page.evaluate("document.activeElement === document.querySelector('#nav-menu > summary')"), "the focus on ☰"
        assert open_ids(token) == ids, "they stay open"
        loaded_anew(page, start)
        assert page.evaluate(HIDDEN) and not page.evaluate("!!window.__noticeShown"), "loaded anew, no notice, not even for a moment"
        fail_sign_ins(name)
        newer = open_ids(token)[0]
        page.evaluate("() => { loadMe(); }")
        lists(page, [newer], "a newer attempt")
        loaded_anew(page, start)
        lists(page, [newer], "loaded anew")
        assert len(saved) == (1 if role == "viewer" else 0), f"the preference written by who has preferences alone: {saved}"
    finally:
        after_pages(lambda: remove_user(name))


def test_a_hide_not_kept_is_said(new_context, case, watch, guard, after_pages):
    """A Hide the server does not take is said on the message line; the page
    keeps the attempts hidden all the same."""
    name = made_user()
    try:
        fail_sign_ins(name)
        token = session_of(name)
        page = own_page(new_context, guard, watch, token=token, ready="started")
        lists(page, open_ids(token), "one open")

        Refusal(page, "**/api/v1/me/preferences/signins.hidden", "PUT", status=500, error="disk full", watch=watch)
        page.locator(HIDE).click()
        said = page.evaluate("t('signins.hideFailed', { error: 'disk full' })")
        ok, got = settled(page, lambda: message_line(page), lambda got: got == said)
        assert ok, f"the failed save said: {got!r}, not {said!r}"
        assert page.evaluate(HIDDEN), "hidden on this page all the same"
    finally:
        after_pages(lambda: remove_user(name))


def refused_save(page, watch, pref, press):
    """press presses a button whose save of the preference pref the server
    refuses, once; the line the failed save is said on."""
    Refusal(page, "**/api/v1/me/preferences/" + pref, "PUT", status=500, error="disk full", watch=watch)
    press.click()
    said = page.evaluate("t('signins.hideFailed', { error: 'disk full' })")
    ok, got = settled(page, lambda: message_line(page), lambda got: got == said)
    assert ok, f"the failed save said: {got!r}, not {said!r}"
    return said


def test_a_hide_that_works_takes_the_failed_ones_line_back(new_context, case, watch, guard, after_pages):
    """The line of a Hide the server did not take goes once a later Hide is
    saved."""
    name = made_user()
    try:
        fail_sign_ins(name)
        token = session_of(name)
        page = own_page(new_context, guard, watch, token=token, ready="started")
        lists(page, open_ids(token), "one open")
        said = refused_save(page, watch, "signins.hidden", page.locator(HIDE))
        fail_sign_ins(name)
        page.evaluate("() => { loadMe(); }")
        lists(page, [open_ids(token)[0]], "a newer attempt")
        assert message_line(page) == said, "the line stands until a save works"
        with request_taken(page, "/signins.hidden", "PUT"):
            page.locator(HIDE).click()
        ok, got = settled(page, lambda: message_line(page), lambda got: got == "")
        assert ok, f"the line taken back: {got!r}"
    finally:
        after_pages(lambda: remove_user(name))


def test_a_dismiss_that_works_takes_the_failed_ones_line_back(new_context, case, watch, guard, after_pages):
    """The line of a reset's Dismiss the server did not take goes once a
    later Dismiss is saved."""
    name = made_user()
    try:
        token = session_of(name)
        page = own_page(new_context, guard, watch, token=token, ready="started")
        me = api_call("GET", "api/v1/me", token=token)
        me_route(page, lambda: dict(me, factor_resets=[{"id": i, "time": "2026-11-15T10:01:00Z", "by": "olga"} for i in (990302, 990301)]))
        page.evaluate("() => { loadMe(); }")
        buttons = page.locator("#factor-reset li button")
        said = refused_save(page, watch, "factor_resets.hidden", buttons.first)
        assert message_line(page) == said and buttons.count() == 1, "the other reset left to dismiss"
        with request_taken(page, "/factor_resets.hidden", "PUT"):
            buttons.click()
        ok, got = settled(page, lambda: message_line(page), lambda got: got == "")
        assert ok, f"the line taken back: {got!r}"
    finally:
        after_pages(lambda: remove_user(name))


def test_no_notice_without_attempts(new_context, case, watch, guard, after_pages):
    """A user whose name no sign-in failed on has no notice, at no moment of
    the page's load."""
    name = made_user()
    try:
        token = session_of(name)
        page = own_page(new_context, guard, watch, token=token, ready="started")
        page.context.add_init_script(WATCH_NOTICE)
        loaded_anew(page)
        assert page.evaluate("state.me.user.name") == name, "signed in as the user"
        assert page.evaluate(HIDDEN) and page.evaluate(LINE_IDS) == [], "no notice"
        assert not page.evaluate("!!window.__noticeShown"), "at no moment"
    finally:
        after_pages(lambda: remove_user(name))


def test_change_password_opens_my_profile(new_context, case, watch, guard, after_pages):
    """The notice's Change password opens Personal settings at My profile
    with Change password open and the focus in the current password."""
    name = made_user()
    try:
        fail_sign_ins(name)
        token = session_of(name)
        page = own_page(new_context, guard, watch, token=token, ready="started")
        page.locator("#failed-sign-ins-password").click()
        assert wait_until(page, "document.activeElement?.id === 'me-current'", 5), \
            f"the focus in the current password, not on {page.evaluate('document.activeElement?.id')!r}"
        assert page.evaluate("MassimoParts.pages.shown()") == "me", "Personal settings"
        assert page.locator("#profile-sec").is_visible() and page.locator("#me-password").get_attribute("open") is not None, \
            "My profile's Change password open"
        assert page.evaluate("location.hash") == "#profile", "at the card's address"
    finally:
        after_pages(lambda: remove_user(name))
