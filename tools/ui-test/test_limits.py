# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Maintenance → Limits (AP ServerLimits v1.0): a card of its own after
Maintenance, for a holder of settings. Its rows choose how long a window
may stay open before its sign warns and before it alerts (Block 1), how
long a radiator and a wall thermostat may report nothing new before they
count as stale, and how long the log keeps the Cubes' events (Block 2),
each saved at once, its default the first choice and sent as null
(D3-A); the window's steps the server would refuse are off, equal
allowed (D4-A); a refusal shows on its row in the page's language, by its
code; a change of a window limit or a stale threshold, from this page or
another, reads the rooms again, so that the tiles' signs follow at once
(D5-A); a role holding settings alone opens the page (D6-A); a threshold
-stale-after fixes is read-only; a shorter log asks first (D7-A). Every
row is the shared list of steps (AP ServerLimits v1.1, Block 4): its
times read by one rule (D13-A), its line says "Saved:" with the value
and goes after five seconds, a failure staying (D11-C, D12-B). The
days the audit and the finished commands are kept are rows too (Block 6,
D10-A), the audit's for a holder of audit, each asking before a shorter
time, each row's question its own. The window contact of the fake Cube's
greeting is open from the set's start; each test puts the limits back to
their defaults, the window's to the kit's (conftest.py, WINDOW_LIMITS),
so that no window's time comes in a later test that did not set it."""
import json
import sys
from datetime import datetime, timedelta

import pytest

from conftest import CUBE, WINDOW_LIMITS, api_call
from helpers import (ROOMS, answered, cleanup, css_hidden, fixed_read, frames, hold, named_buttons, pause_clock, released, safe_route, scroll_width,
                     sent_requests, settled, show_view, stub_me, taken, undo, unhold, wait_held, wait_until)
from test_maint_updates import settings_change
from test_rooms import change_room, head_shows

WARN, ALERT = "#limit-window-warn", "#limit-window-alert"
STALE, STALE_WALL, KEEP = "#limit-stale", "#limit-stale-wall", "#limit-log-keep"
AUDIT, COMMANDS = "#limit-audit-keep", "#limit-commands-keep"
# The steps of both window rows in seconds: 1 to 45 min, 1 to 24 h (the plan's list).
STEPS = [60, 120, 180, 300, 600, 900, 1200, 1800, 2700, 3600, 7200, 14400, 28800, 43200, 86400]
H, D = 3600, 86400
# The stale thresholds' steps in seconds, and the log's in days, Forever (0) last (the plan's lists).
STALE_STEPS = [12 * H, 24 * H, 36 * H, 50 * H, 3 * D, 4 * D, 5 * D, 7 * D, 14 * D, 30 * D]
STALE_WALL_STEPS = [6 * H, 12 * H, 24 * H, 36 * H, 48 * H, 3 * D, 7 * D]
KEEP_STEPS = [14, 30, 60, 90, 180, 365, 730, 1825, 3650, 0]
# The audit's days, Forever (0) last; the finished commands' are the log's (Block 6).
AUDIT_STEPS = [30, 60, 90, 180, 365, 730, 1825, 3650, 0]
DEFAULTS = {"window_warn_after": None, "window_alert_after": None}
# Every limit of the card at its default.
ALL_DEFAULTS = {**DEFAULTS, "stale_after": None, "stale_after_wall": None, "log.keep_days": None, "audit.keep_days": None, "commands.keep_days": None}
# A row's options as the page has them: value, text and whether it is off.
OPTIONS = "(s) => [...document.querySelector(s).options].map((o) => [o.value, o.textContent, o.disabled])"
# The steps' texts by the one rule of the lists (AP ServerLimits v1.1,
# D13-A), in the page's short units: a duration in seconds under a
# minute, in minutes under an hour, in hours up to and including 48, in
# days up to 366 days, in years beyond, a value not whole in its unit with
# the units below it; the log's days in days up to 366, then in years,
# Forever for 0.
LABELS = """([steps, days]) => steps.map((n) => {
  if (n === 0) return days ? t('limits.forever') : '';
  const units = [['year', 365 * 86400], ['day', 86400], ['hour', 3600], ['minute', 60], ['second', 1]];
  let rest = days ? n * 86400 : n;
  const from = days ? (n <= 366 ? 1 : 0) : rest < 60 ? 4 : rest < 3600 ? 3 : rest <= 48 * 3600 ? 2 : rest <= 366 * 86400 ? 1 : 0;
  const parts = [];
  for (const [unit, size] of units.slice(from)) {
    const k = Math.floor(rest / size);
    if (k) parts.push(fmtUnit(k, unit));
    rest -= k * size;
  }
  return parts.join(', ');
})"""
# The rule's texts as the owner's examples have them, in both languages of
# the suite: 24 and 48 h in hours, 50 h in days and hours, 3 days, 365
# days in days and 730 in years, a value set through the API in its unit
# and the next ones down.
RULE = {
    "en": {"24h": "24 hr", "48h": "48 hr", "50h": "2 days, 2 hr", "3d": "3 days", "1h30m": "1 hr, 30 min", "365": "365 days", "730": "2 yrs",
           "400": "1 yr, 35 days"},
    "de": {"24h": "24 Std.", "48h": "48 Std.", "50h": "2 Tg., 2 Std.", "3d": "3 Tg.", "1h30m": "1 Std., 30 Min.", "365": "365 Tg.", "730": "2 J",
           "400": "1 J, 35 Tg."},
}
# The refusal's params of a PUT of the alert at 15 min under a warning at 30 min: the two durations.
REFUSED = {"alert": "15m", "warning": "30m"}
# The settings' route, which the page reads and writes.
SETTINGS = "**/api/v1/settings"
# The card's rows; with the announcement and the Cube intervals, the rows whose lines a failed read of the settings says it on, in that order.
ROWS = [WARN, ALERT, STALE, STALE_WALL, KEEP, AUDIT, COMMANDS]
LINED = ROWS + ["#announce", "#interval-poll", "#interval-refresh", "#interval-discover", "#interval-duty"]
MESSAGES = "(ids) => ids.map((s) => document.querySelector(s + '-msg').textContent)"


def limit(key):
    """A limit as GET /api/v1/settings gives it."""
    return (api_call("GET", "api/v1/settings") or {}).get(key) or {}


def values_are(page, warn, alert):
    """Waits until the two rows have warn and alert chosen."""
    return wait_until(page, "document.querySelector(%s).value === %s && document.querySelector(%s).value === %s"
                      % (json.dumps(WARN), json.dumps(warn), json.dumps(ALERT), json.dumps(alert)), 5)


def offs(page, sel):
    """Each option's value of a row, with whether it is off."""
    return {v: off for v, _, off in page.evaluate(OPTIONS, sel)}


def reset():
    """A cleanup's step: every limit of the card back at its default, the
    window's at the kit's (WINDOW_LIMITS, AP SteadyTests, Block 37), a
    failure said (undo)."""
    undo("the limits at their defaults, the window's at the kit's",
         lambda: api_call("PUT", "api/v1/settings", {**ALL_DEFAULTS, **WINDOW_LIMITS}), absent=())


def labels(page, steps, days=False):
    """The steps' texts as the part writes them."""
    return page.evaluate(LABELS, [steps, days])


def messages(page):
    """The lines under the card's rows, under the announcement and under the Cube intervals."""
    return page.evaluate(MESSAGES, LINED)


def saved(page, value):
    """The line of a save, naming value as its list names it (D12-B): one
    full stop after a unit that ends in one."""
    return page.evaluate("(v) => t('action.saved', {value: v}).replace(/\\.\\.$/, '.')", value)


def default_of(page, value):
    """A list's first choice, the default, named with its value."""
    return page.evaluate("(v) => t('steps.default', {value: v})", value)


def top(page, sel):
    """The top of the row of a list, from the page's top, in px."""
    return page.evaluate("(s) => document.querySelector(s).closest('.limit-row, .interval-row, .announce-row').getBoundingClientRect().top + scrollY", sel)


def kept_empty(page, sel):
    """Whether the line under a row is there, empty, a status shown: in
    the accessibility tree, so that a screen reader is told of the next
    one (D11-C)."""
    return page.evaluate("""(s) => { const p = document.querySelector(s);
      return !!p && p.textContent === '' && p.getAttribute('role') === 'status' && !p.classList.contains('hidden')
        && getComputedStyle(p).display !== 'none'; }""", sel)


def put_taken(page):
    """taken for this page's PUT of the settings: a block whose end waits until the page has read its answer."""
    return taken(page, lambda r: r.request.method == "PUT" and r.url.endswith("/api/v1/settings"))


def open_contact():
    """The open window contact as the server lists it now, with its window's times."""
    for room in api_call("GET", f"api/v1/cubes/{CUBE}/rooms?devices=all") or []:
        for d in room.get("devices") or []:
            if d.get("type") == "shutter_contact" and (d.get("state") or {}).get("window_open") and d.get("window"):
                return d
    return None


def test_the_rows_show_the_limits_in_effect(page, case):
    """The card after Maintenance, titled Limits with its help: both rows at
    their defaults, Default first and chosen, named with its value, 5 and
    10 min, the steps 1 min to 24 h after it, the line under each saying
    what it does and describing its select; a warning set through the API
    that is no step, 7 min, listed as itself between 5 and 10 min and
    chosen, without a reload."""
    api_call("PUT", "api/v1/settings", DEFAULTS)
    try:
        show_view(page, "maint")
        assert page.evaluate("document.getElementById('sys-maint').nextElementSibling.id") == "sys-limits", "after Maintenance"
        assert page.locator("#sys-limits .section-title").inner_text() == page.evaluate("t('limits.title')"), "titled Limits"
        assert page.locator("#sys-limits .section-head .help-btn").count() == 1, "with its help"
        assert values_are(page, "default", "default"), "both at Default"
        names = labels(page, STEPS)
        for sel, title, hint, minutes in ((WARN, "limits.windowWarn", "limits.windowWarnHint", 5), (ALERT, "limits.windowAlert", "limits.windowAlertHint", 10)):
            first = default_of(page, page.evaluate("(n) => fmtUnit(n, 'minute')", minutes))
            got = page.evaluate(OPTIONS, sel)
            assert [o[:2] for o in got] == [["default", first]] + [[str(s), lab] for s, lab in zip(STEPS, names)], f"{sel}: {got}"
            assert page.locator(f"label[for='{sel[1:]}']").inner_text() == page.evaluate("(k) => t(k)", title), f"{sel}'s title"
            assert page.locator(f"{sel}-text").inner_text() == page.evaluate("(k) => t(k)", hint), f"{sel}'s line"
            assert page.locator(sel).get_attribute("aria-describedby") == sel[1:] + "-text", f"{sel} described by its line"
        api_call("PUT", "api/v1/settings", {"window_warn_after": "7m"})
        assert values_are(page, "420", "default"), "7 min chosen, without a reload"
        values = [o[0] for o in page.evaluate(OPTIONS, WARN)]
        assert values[values.index("300") + 1] == "420" and values[values.index("420") + 1] == "600", f"7 min between 5 and 10: {values}"
        assert page.evaluate(OPTIONS, WARN)[values.index("420")][1] == page.evaluate("fmtUnit(7, 'minute')"), "named as itself"
        named_buttons(page, "Maintenance with the limits")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the limits"
    finally:
        reset()
    show_view(page, "tiles")


def test_a_step_is_sent_as_chosen_and_default_as_null(page, case):
    """3 min chosen for the warning sends exactly that, held at its route,
    the choice on with it and the focus on it while it saves; let go, the
    row says it saved 3 min and the server holds 3 min, applied at once.
    Default sends null, its line naming it, and the server holds none."""
    api_call("PUT", "api/v1/settings", DEFAULTS)
    held, sent = [], []
    try:
        show_view(page, "maint")
        assert values_are(page, "default", "default"), "both at Default"
        hold(page, SETTINGS, "PUT", held, sent)
        sel = page.locator(WARN)
        sel.focus()
        sel.select_option("180")
        assert wait_held(page, held), "the PUT sent"
        assert sent == [{"window_warn_after": "3m"}], f"the step as a duration: {sent}"
        frames(page)
        assert sel.is_enabled() and sel.input_value() == "180", "on, with 3 min, while it saves"
        assert page.evaluate("document.activeElement.id") == WARN[1:], "the focus on it"
        released(page, held[0])
        said = saved(page, page.evaluate("fmtUnit(3, 'minute')"))
        assert wait_until(page, "document.querySelector('%s-msg').textContent === %s" % (WARN, json.dumps(said)), 5), "saved, naming 3 min"
        assert "ok" in (page.locator(WARN + "-msg").get_attribute("class") or ""), "in green"
        frames(page)  # the save ended: the choice takes the next one
        stored = limit("window_warn_after")
        assert stored.get("value") == "3m" and stored.get("set") is True and stored.get("in_effect") == "3m", f"3 min, at once: {stored}"
        sel.select_option("default")
        assert wait_held(page, held, n=2), "the second PUT sent"
        assert sent[1] == {"window_warn_after": None}, f"Default as null: {sent}"
        released(page, held[1])
        said = saved(page, default_of(page, page.evaluate("fmtUnit(5, 'minute')")))
        assert wait_until(page, "document.querySelector('%s').value === 'default' && document.querySelector('%s-msg').textContent === %s"
                          % (WARN, WARN, json.dumps(said)), 5), "Default, saved, naming it"
        assert limit("window_warn_after").get("set") is False, "the server holds none"
    finally:
        cleanup(lambda: unhold(page, SETTINGS, held), reset)
    show_view(page, "tiles")


def test_the_steps_the_server_refuses_are_off(page, case):
    """The warning at 30 min, the alert at 45 min: in the warning's row each
    step above 45 min is off, 45 min itself open, and Default, 5 min,
    open; in the alert's each step under 30 min is off, 30 min itself
    open, and Default, 10 min, off. Both at Default again, from another
    browser: the warning's steps above 10 min off, the alert's under
    5 min."""
    api_call("PUT", "api/v1/settings", {"window_warn_after": "30m", "window_alert_after": "45m"})
    try:
        show_view(page, "maint")
        assert values_are(page, "1800", "2700"), "30 and 45 min chosen"
        assert offs(page, WARN) == {"default": False, **{str(s): s > 2700 for s in STEPS}}, f"the warning's: {offs(page, WARN)}"
        assert offs(page, ALERT) == {"default": True, **{str(s): s < 1800 for s in STEPS}}, f"the alert's: {offs(page, ALERT)}"
        api_call("PUT", "api/v1/settings", DEFAULTS)
        assert values_are(page, "default", "default"), "both at Default, without a reload"
        assert offs(page, WARN) == {"default": False, **{str(s): s > 600 for s in STEPS}}, f"the warning's at Default: {offs(page, WARN)}"
        assert offs(page, ALERT) == {"default": False, **{str(s): s < 300 for s in STEPS}}, f"the alert's at Default: {offs(page, ALERT)}"
    finally:
        reset()
    show_view(page, "tiles")


def test_a_refusal_shows_on_its_row_by_its_code(page, case, watch):
    """The warning set to 30 min and the alert to 45 min from another
    browser while this page's reads of the settings are held, so that it
    still holds the defaults: 15 min, which it offers for the alert, is
    refused by the server with the code setting_alert_under_warning, and
    the alert's row says so in the page's language, its two times named
    as the lists name them, "15 min" and "30 min", not as the API writes
    them, "15m" (AP ServerLimits v1.1, Block 4), its choice back at
    Default; the read that follows the refusal shows what the server
    holds, the alert's steps under 30 min off."""
    watch.expected.append(("/api/v1/settings", 400))
    api_call("PUT", "api/v1/settings", DEFAULTS)
    held, sent = [], []
    try:
        show_view(page, "maint")
        assert values_are(page, "default", "default"), "both at Default"
        hold(page, SETTINGS, "GET", held, sent)
        api_call("PUT", "api/v1/settings", {"window_warn_after": "30m", "window_alert_after": "45m"})
        assert not offs(page, ALERT)["900"], "15 min offered: the page holds the defaults"
        with put_taken(page) as answer:
            page.locator(ALERT).select_option("900")
        body = answer.value.json()
        assert answer.value.status == 400 and body.get("code") == "setting_alert_under_warning" and body.get("params") == REFUSED, \
            f"refused by its code: {answer.value.status} {body}"
        want = page.evaluate("t('limits.failed', {error: t('err.setting_alert_under_warning', {alert: fmtUnit(15, 'minute'), warning: fmtUnit(30, 'minute')})})")
        assert wait_until(page, "document.querySelector('%s-msg').textContent === %s" % (ALERT, json.dumps(want)), 5), \
            f"the row says it in the page's language: {page.locator(ALERT + '-msg').inner_text()!r}"
        assert "bad" in (page.locator(ALERT + "-msg").get_attribute("class") or ""), "in red"
        assert wait_until(page, "document.querySelector(%s).value === 'default'" % json.dumps(ALERT), 5), "the choice back at Default"
        # the change event's read and the one after the refusal, each held
        assert wait_held(page, held, n=2), f"the settings read again after the refusal: {len(held)} held"
        for r in held:
            r.continue_()
        page.unroute(SETTINGS)
        assert values_are(page, "1800", "2700"), "what the server holds"
        assert offs(page, ALERT)["900"] and not offs(page, ALERT)["1800"], "15 min off now, 30 min open"
    finally:
        cleanup(lambda: page.unroute(SETTINGS), reset)
    show_view(page, "tiles")


def test_a_failed_read_says_so_on_the_rows(page, case, watch, stream):
    """The server's settings refused once the card is read (503, its text
    stubbed): 3 min chosen for the warning is not saved, and its row says
    why; the read after it, refused too, says the server could not be
    asked on every other row, the stale thresholds' and the log's among
    them, and under the announcement and the four Cube intervals, which
    said nothing of it before (AP ServerLimits v1.1, Block 4), and leaves
    the warning's own line. Maintenance shown again, its read refused:
    every row says it. The server answering again, a change from another
    browser reads the settings, and that read takes back every line."""
    watch.expected.append(("/api/v1/settings", 503))
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    down = {"error": "the store is closed"}
    try:
        show_view(page, "maint")
        assert values_are(page, "default", "default"), "both at Default"
        safe_route(page, SETTINGS, lambda route: route.fulfill(status=503, content_type="application/json", body=json.dumps(down)))
        page.locator(WARN).select_option("180")
        failed = page.evaluate("(e) => t('limits.failed', e)", down)
        said = page.evaluate("(e) => t('maint.cannotAsk', e)", down)
        rest = len(LINED) - 1
        ok, got = settled(page, lambda: messages(page), lambda g: g == [failed] + [said] * rest)
        assert ok, f"the warning's own line, the read's on the other rows, under the announcement and the intervals: {got}"
        show_view(page, "tiles")
        show_view(page, "maint")
        ok, got = settled(page, lambda: messages(page), lambda g: g == [said] * len(LINED))
        assert ok, f"every row says the read failed, as the announcement's does: {got}"
        page.unroute(SETTINGS)
        mark = stream.mark()
        api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
        stream.wait("the change", "change", match=settings_change(**ALL_DEFAULTS), mark=mark, server=True)
        ok, got = settled(page, lambda: messages(page), lambda g: g == [""] * len(LINED))
        assert ok, f"a read that succeeds takes the lines back: {got}"
    finally:
        cleanup(lambda: page.unroute(SETTINGS), reset)
    show_view(page, "tiles")


def test_the_card_is_a_holder_of_settings(page, case):
    """A role with restart and without settings (/me stubbed) opens
    Maintenance without the card, its sections menu without its entry;
    a role holding settings alone opens Maintenance, which it could not
    before (D6-A), and finds the card with both rows open, at the defaults
    it sets, as every test of the file does: the kit's window limits are
    in effect otherwise (conftest.py, WINDOW_LIMITS)."""
    api_call("PUT", "api/v1/settings", DEFAULTS)
    try:
        stub_me(page, ["read", "preferences", "restart"])
        assert wait_until(page, "document.body.classList.contains('no-settings') && !document.body.classList.contains('no-maint')", 5), \
            "restart without settings"
        show_view(page, "maint")
        assert css_hidden(page, "#sys-limits"), "no Limits without settings"
        assert css_hidden(page, "#maint-page .toc-link[data-target='sys-limits']"), "nor its entry in the sections menu"
        page.unroute("**/api/v1/me")
        show_view(page, "tiles")
        stub_me(page, ["read", "preferences", "settings"])
        assert wait_until(page, "document.body.classList.contains('no-restart') && !document.body.classList.contains('no-settings')", 5), \
            "settings alone"
        show_view(page, "maint")
        assert page.locator("#sys-limits").is_visible(), "the card, with settings alone"
        assert values_are(page, "default", "default") and page.locator(WARN).is_enabled() and page.locator(ALERT).is_enabled(), \
            "both rows, open"
        named_buttons(page, "Maintenance with settings alone")
    finally:
        cleanup(lambda: page.unroute("**/api/v1/me"), lambda: page.evaluate("loadMe()"), reset)
    show_view(page, "tiles")


@pytest.mark.clock
def test_a_window_sign_follows_a_change_of_the_limits(page, case, stream):
    """The page's clock 50 minutes after the contact's window opened: with
    the warning at 1 h its room shows it plain; the warning set to 30 min
    from another browser turns it amber with a triangle, and the alert set
    to 45 min on Maintenance red with a cross, each without a reload: the
    change event reads the rooms again (D5-A). Fails on the page before,
    whose tiles kept the times of the last read of the rooms."""
    api_call("PUT", "api/v1/settings", {"window_warn_after": "1h", "window_alert_after": "2h"})
    try:
        contact = open_contact()
        assert contact, "the open window contact, with its window's times"
        page.clock.set_system_time(datetime.fromisoformat(contact["window"]["open_since"]) + timedelta(minutes=50))
        page.evaluate("loadRooms()")  # the times of 1 h and 2 h, read
        room = page.locator(".room", has=page.locator(".room-name", has_text="Kind 1"))
        head_shows(room, ["#icon-window-sash-open"], "open 50 min, the warning at 1 h: plain")
        mark = stream.mark()
        api_call("PUT", "api/v1/settings", {"window_warn_after": "30m"})
        stream.wait("the warning's change", "change", match=settings_change(window_warn_after="30m"), mark=mark, server=True)
        head_shows(room, ["#icon-window-sash-open+#mark-sash-warn"], "the warning at 30 min: amber, a triangle, without a reload")
        show_view(page, "maint")
        assert values_are(page, "1800", "7200"), "30 min and 2 h"
        mark = stream.mark()
        page.locator(ALERT).select_option("2700")
        stream.wait("the alert's change", "change", match=settings_change(window_alert_after="45m"), mark=mark, server=True)
        show_view(page, "tiles")
        head_shows(room, ["#icon-window-sash-open+#mark-sash-x"], "the alert at 45 min, set on Maintenance: red, a cross")
    finally:
        reset()
    show_view(page, "tiles")


# --- the stale thresholds and the log's days (Block 2) -----------------------

def row_of(page, sel):
    """The row of a limit's select."""
    return page.locator(".limit-row", has=page.locator(sel))


def test_the_new_rows_show_what_is_in_effect(page, case):
    """The stale thresholds and the log's days at their defaults: Default
    first and chosen, named with its value, 50 h, 24 h and 30 days, the
    plan's steps after it, the log's Forever last, the line under each
    saying what it does; a threshold set through the API that is no step,
    40 h, listed as itself between 36 and 50 h, and the log's 45 days
    between 30 and 60, chosen, without a reload."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    try:
        show_view(page, "maint")
        assert wait_until(page, "['%s', '%s', '%s'].every((s) => document.querySelector(s).value === 'default')" % (STALE, STALE_WALL, KEEP), 5), \
            "all three at Default"
        for sel, title, hint, steps, days, first in (
                (STALE, "limits.stale", "limits.staleHint", STALE_STEPS, False, labels(page, [50 * H])[0]),
                (STALE_WALL, "limits.staleWall", "limits.staleWallHint", STALE_WALL_STEPS, False, labels(page, [24 * H])[0]),
                (KEEP, "limits.keepLog", "limits.keepLogHint", KEEP_STEPS, True, labels(page, [30], True)[0])):
            got = page.evaluate(OPTIONS, sel)
            want = [["default", default_of(page, first)]] + [[str(n), lab] for n, lab in zip(steps, labels(page, steps, days))]
            assert [o[:2] for o in got] == want, f"{sel}: {got}"
            assert not any(o[2] for o in got) and page.locator(sel).is_enabled(), f"{sel}: every choice open"
            assert page.locator(f"label[for='{sel[1:]}']").inner_text() == page.evaluate("(k) => t(k)", title), f"{sel}'s title"
            assert page.locator(f"{sel}-text").inner_text() == page.evaluate("(k) => t(k)", hint), f"{sel}'s line"
            assert page.locator(sel).get_attribute("aria-describedby") == sel[1:] + "-text", f"{sel} described by its line"
        assert page.evaluate(OPTIONS, KEEP)[-1][:2] == ["0", page.evaluate("t('limits.forever')")], "Forever last"
        api_call("PUT", "api/v1/settings", {"stale_after": "40h", "log.keep_days": 45})
        assert wait_until(page, "document.querySelector('%s').value === '%d' && document.querySelector('%s').value === '45'" % (STALE, 40 * H, KEEP), 5), \
            "40 h and 45 days chosen, without a reload"
        stale = [o[0] for o in page.evaluate(OPTIONS, STALE)]
        keep = [o[0] for o in page.evaluate(OPTIONS, KEEP)]
        assert stale[stale.index(str(36 * H)) + 1] == str(40 * H) and stale[stale.index(str(40 * H)) + 1] == str(50 * H), f"40 h between 36 and 50: {stale}"
        assert keep[keep.index("30") + 1] == "45" and keep[keep.index("45") + 1] == "60", f"45 days between 30 and 60: {keep}"
        named_buttons(page, "Maintenance with every limit")
        assert scroll_width(page) <= case.width, "no horizontal scroll with every limit"
    finally:
        reset()
    show_view(page, "tiles")


def test_the_new_rows_send_their_steps(page, case):
    """Each choice sends exactly its value, held at its route: 36 h for the
    radiator thermostats, 3 days for the wall thermostats, as durations;
    90 days and Forever for the log, as numbers, at once, being no shorter;
    Default of a threshold as null. Each row's line names the value saved
    as its list names it, Default with its value. The server holds each,
    applied at once."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    held, sent = [], []
    try:
        show_view(page, "maint")
        assert wait_until(page, "document.querySelector('%s').value === 'default'" % KEEP, 5), "read"
        hold(page, SETTINGS, "PUT", held, sent)
        for n, (sel, choice, body, value) in enumerate([(STALE, str(36 * H), {"stale_after": "36h"}, labels(page, [36 * H])[0]),
                                                        (STALE_WALL, str(3 * D), {"stale_after_wall": "72h"}, labels(page, [3 * D])[0]),
                                                        (KEEP, "90", {"log.keep_days": 90}, labels(page, [90], True)[0]),
                                                        (KEEP, "0", {"log.keep_days": 0}, page.evaluate("t('limits.forever')")),
                                                        (STALE, "default", {"stale_after": None}, default_of(page, labels(page, [50 * H])[0]))]):
            page.locator(sel).select_option(choice)
            assert wait_held(page, held, n=n + 1), f"{body} sent"
            assert sent[n] == body, f"exactly {body}: {sent}"
            assert row_of(page, sel).locator(".confirm-box").count() == 0, f"{body}: no question"
            released(page, held[n])
            frames(page)  # the save ended: the choice takes the next one
            want = saved(page, value)
            assert page.locator(sel + "-msg").inner_text() == want, f"{body}: the row's own line, {page.locator(sel + '-msg').inner_text()!r}"
        got = api_call("GET", "api/v1/settings")
        assert got["stale_after"]["set"] is False and got["stale_after"]["in_effect"] == "50h", f"the default again: {got['stale_after']}"
        assert got["stale_after_wall"]["value"] == "72h" and got["stale_after_wall"]["in_effect"] == "72h", f"3 days, at once: {got['stale_after_wall']}"
        assert got["log.keep_days"]["value"] == "0" and got["log.keep_days"]["set"] is True, f"Forever: {got['log.keep_days']}"
    finally:
        cleanup(lambda: unhold(page, SETTINGS, held), reset)
    show_view(page, "tiles")


def test_a_shorter_log_asks_first(page, case):
    """The log at its default, 30 days: 14 days asks in its row, naming 14
    days, the choice shown while it asks and the focus left on it; Cancel
    leaves Default and the focus on the choice. 14 days again and Shorten
    send 14, the row's line saying it saved 14 days, the
    first request of the row: Cancel sent nothing. 60 days then and
    Forever are sent at once; Default from Forever asks too, naming 30
    days, and Shorten sends null (D7-A)."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    held, sent = [], []
    sel, row = page.locator(KEEP), None
    try:
        show_view(page, "maint")
        row = row_of(page, KEEP)
        assert wait_until(page, "document.querySelector('%s').value === 'default'" % KEEP, 5), "30 days, the default"
        hold(page, SETTINGS, "PUT", held, sent)
        sel.focus()  # as a user's choice leaves it, where select_option does not
        sel.select_option("14")
        row.locator(".confirm-box").wait_for()
        want = page.evaluate("t('limits.keepAsk', {value: fmtUnit(14, 'day')})")
        assert row.locator(".confirm-text").inner_text() == want, f"it names 14 days: {row.locator('.confirm-text').inner_text()!r}"
        assert row.locator(".confirm-yes").inner_text() == page.evaluate("t('limits.keepShorten')"), "Shorten"
        assert sel.input_value() == "14", "the choice shown while it asks"
        assert page.evaluate("document.activeElement.id") == KEEP[1:], "the focus left on the list"
        row.locator(".confirm-no").click()
        assert row.locator(".confirm-box").count() == 0, "the question goes"
        assert wait_until(page, "document.querySelector('%s').value === 'default' && document.activeElement === document.querySelector('%s')"
                          % (KEEP, KEEP), 5), "Default again, the focus on the choice"
        sel.select_option("14")
        row.locator(".confirm-box").wait_for()
        row.locator(".confirm-yes").click()
        assert wait_held(page, held), "Shorten sends it"
        assert sent == [{"log.keep_days": 14}], f"14 days, the row's first request: {sent}"
        released(page, held[0])
        frames(page)
        assert page.locator(KEEP + "-msg").inner_text() == saved(page, page.evaluate("fmtUnit(14, 'day')")), "the log's line names 14 days"
        for n, (choice, body) in enumerate([("60", {"log.keep_days": 60}), ("0", {"log.keep_days": 0})], start=1):
            sel.select_option(choice)
            assert wait_held(page, held, n=n + 1), f"{body} sent at once"
            assert sent[n] == body and row.locator(".confirm-box").count() == 0, f"{body}, no question: {sent}"
            released(page, held[n])
            frames(page)
        sel.select_option("default")
        row.locator(".confirm-box").wait_for()
        want = page.evaluate("t('limits.keepAsk', {value: fmtUnit(30, 'day')})")
        assert row.locator(".confirm-text").inner_text() == want, "Default from Forever asks, naming 30 days"
        row.locator(".confirm-yes").click()
        assert wait_held(page, held, n=4), "Shorten sends it"
        assert sent[3] == {"log.keep_days": None}, f"Default as null: {sent}"
        released(page, held[3])
        assert api_call("GET", "api/v1/settings")["log.keep_days"]["set"] is False, "the server holds none"
    finally:
        cleanup(lambda: unhold(page, SETTINGS, held), reset)
    show_view(page, "tiles")


def test_the_question_goes_where_its_choice_shortens_nothing(page, case):
    """14 days asks, the log at its default; another browser shortens the
    log to 7 days meanwhile: the change event's read leaves 14 days
    shortening nothing, and the store takes the question back, the list
    showing the 7 days stored, listed as itself, and the focus on it."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    try:
        show_view(page, "maint")
        row, sel = row_of(page, KEEP), page.locator(KEEP)
        assert wait_until(page, "document.querySelector('%s').value === 'default'" % KEEP, 5), "30 days, the default"
        sel.focus()  # as a user's choice leaves it, where select_option does not
        sel.select_option("14")
        row.locator(".confirm-box").wait_for()
        api_call("PUT", "api/v1/settings", {"log.keep_days": 7})
        assert wait_until(page, "!document.querySelector('.limit-row .confirm-box') && document.querySelector('%s').value === '7'" % KEEP, 5), \
            "the question gone, 7 days shown"
        assert page.evaluate("document.activeElement.id") == KEEP[1:], "the focus on the list"
    finally:
        reset()
    show_view(page, "tiles")


def test_shorten_waits_for_the_rows_save(page, case):
    """60 days chosen, its PUT held; 14 days chosen meanwhile asks, and
    Shorten stays off while the 60 days' save runs, so that it sends
    nothing unsaid; the save let go, 14 days still shortens the 60 now in
    effect, Shorten comes on, and it sends 14 after 60."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    held, sent = [], []
    try:
        show_view(page, "maint")
        row, sel = row_of(page, KEEP), page.locator(KEEP)
        assert wait_until(page, "document.querySelector('%s').value === 'default'" % KEEP, 5), "30 days, the default"
        hold(page, SETTINGS, "PUT", held, sent)
        sel.select_option("60")
        assert wait_held(page, held), "60 days sent"
        sel.select_option("14")
        row.locator(".confirm-box").wait_for()
        assert row.locator(".confirm-yes").is_disabled(), "Shorten off while the row's save runs"
        released(page, held[0])
        assert wait_until(page, "!document.querySelector('.limit-row .confirm-yes').disabled", 5), "Shorten on once it has answered"
        assert row.locator(".confirm-box").count() == 1, "14 days still shortens the 60 in effect"
        row.locator(".confirm-yes").click()
        assert wait_held(page, held, n=2), "Shorten sends it"
        assert sent == [{"log.keep_days": 60}, {"log.keep_days": 14}], f"60, then 14: {sent}"
        released(page, held[1])
    finally:
        cleanup(lambda: unhold(page, SETTINGS, held), reset)
    show_view(page, "tiles")


@pytest.mark.skipif(sys.platform == "darwin", reason="Chromium on the Mac opens a closed list at an arrow key instead of taking its next choice")
def test_the_arrow_keys_move_through_the_log_while_it_asks(page, case):
    """The log's list at its default, the keyboard on it: ArrowDown takes
    14 days, which asks, the focus staying on the list; ArrowDown again
    takes 30 days, which shortens nothing: the question goes and 30 days
    is sent at once. ArrowUp takes 14 days again, which asks, and Escape
    on the list takes it back; ArrowUp asks again, Tab reaches Cancel and
    then Shorten, and Enter sends 14. Chromium off the Mac takes an
    arrow key's choice in a closed list at once, as it does here."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    held, sent = [], []
    try:
        show_view(page, "maint")
        row, sel = row_of(page, KEEP), page.locator(KEEP)
        assert wait_until(page, "document.querySelector('%s').value === 'default'" % KEEP, 5), "30 days, the default"
        hold(page, SETTINGS, "PUT", held, sent)
        sel.focus()
        page.keyboard.press("ArrowDown")
        row.locator(".confirm-box").wait_for()
        assert sel.input_value() == "14" and page.evaluate("document.activeElement.id") == KEEP[1:], "14 days asks, the focus on the list"
        page.keyboard.press("ArrowDown")
        assert wait_held(page, held), "30 days sent at once"
        assert sent == [{"log.keep_days": 30}] and row.locator(".confirm-box").count() == 0, f"30 days, no question: {sent}"
        released(page, held[0])
        frames(page)
        page.keyboard.press("ArrowUp")
        row.locator(".confirm-box").wait_for()
        assert sel.input_value() == "14", "14 days asks again"
        page.keyboard.press("Escape")
        assert wait_until(page, "!document.querySelector('.limit-row .confirm-box') && document.querySelector('%s').value === '30'" % KEEP, 5), \
            "Escape on the list takes the question back"
        assert page.evaluate("document.activeElement.id") == KEEP[1:], "the focus on the list"
        page.keyboard.press("ArrowUp")
        row.locator(".confirm-box").wait_for()
        page.keyboard.press("Tab")
        assert page.evaluate("document.activeElement.classList.contains('confirm-no')"), "Tab reaches Cancel"
        page.keyboard.press("Tab")
        assert page.evaluate("document.activeElement.classList.contains('confirm-yes')"), "and then Shorten"
        page.keyboard.press("Enter")
        assert wait_held(page, held, n=2), "Enter on Shorten sends it"
        assert sent[1] == {"log.keep_days": 14}, f"14 days: {sent}"
        released(page, held[1])
    finally:
        cleanup(lambda: unhold(page, SETTINGS, held), reset)
    show_view(page, "tiles")


def test_a_threshold_a_flag_fixes_is_read_only(page, case):
    """The settings' read as a server started with -stale-after 2m answers
    it (stubbed): both stale thresholds are read-only, their lines naming
    the flag and its 2 min; the window limits and the log stay open."""
    def fixed(route):
        if route.request.method != "GET":
            route.fallback()
            return
        resp = route.fetch()
        body = resp.json()
        for key in ("stale_after", "stale_after_wall"):
            body[key] = dict(body[key], fixed_by="-stale-after", in_effect="2m")
        route.fulfill(response=resp, json=body)
    safe_route(page, SETTINGS, fixed)
    try:
        show_view(page, "maint")
        # disabled before the settings' read too: the lines naming the flag are the read's,
        # which brought the other rows' settings with it
        for sel in (STALE, STALE_WALL):
            assert fixed_read(page, sel, "-stale-after"), f"{sel} read-only, its line naming the flag"
        for sel, hint in ((STALE, "limits.staleHint"), (STALE_WALL, "limits.staleWallHint")):
            want = page.evaluate("""(k) => (t(k) + ' ' + t('maint.intervalFixed', {by: '-stale-after', value: fmtUnit(2, 'minute')}))
              .replace(/\\.\\.$/, '.')""", hint)
            assert page.locator(f"{sel}-text").inner_text() == want, f"{sel}'s line names the flag: {page.locator(sel + '-text').inner_text()!r}"
        for sel in (WARN, ALERT, KEEP):
            assert page.locator(sel).is_enabled(), f"{sel} open"
    finally:
        page.unroute(SETTINGS)
    show_view(page, "tiles")


def test_a_stale_threshold_reads_the_rooms_again(page, case, reads, stream):
    """The server flags a thermostat stale by its threshold at each read of
    the rooms and sends no event for a change of the threshold: a change
    of either threshold from another browser reads the rooms again, without
    a reload, and the tile draws what that read brings. The fake Cube's
    thermostats reported at the set's start, minutes ago, and a threshold
    is an hour at the least, so the server's own flag cannot turn within a
    test: the reads from the change on say the first room's devices 30
    hours old and stale (reads.change), and its tile shows the clock (D5-A).
    Fails on the page before, which read nothing at the change. The limits
    are at their defaults (each test's reset), and the page's own reads
    have all answered before the reads are counted."""
    iso = page.evaluate("new Date(Date.now() - 30 * 3600 * 1000).toISOString()")

    def stale(room):
        room["stale"] = True
        for d in room.get("devices") or []:
            d["stale"] = True
            d["last_seen"] = iso
            for k in d.get("received") or {}:
                d["received"][k] = iso
    clock = ".room-problems .problems-sum use[href='#icon-set-dial']"
    try:
        tile = page.locator(".room").first
        assert tile.locator(clock).count() == 0, "the first room's tile without the clock"
        answered(page)
        rooms = sent_requests(page, "GET", ROOMS)
        reads.change(ROOMS, change_room(page.evaluate("state.rooms[0].id"), stale))
        mark = stream.mark()
        api_call("PUT", "api/v1/settings", {"stale_after": "36h"})
        stream.wait("the threshold's change", "change", match=settings_change(stale_after="36h"), mark=mark, server=True)
        assert wait_held(page, rooms), "the rooms read again at the change"
        tile.locator(clock).wait_for(state="attached")
        mark = stream.mark()
        api_call("PUT", "api/v1/settings", {"stale_after_wall": "12h"})
        stream.wait("the wall threshold's change", "change", match=settings_change(stale_after_wall="12h"), mark=mark, server=True)
        assert wait_held(page, rooms, n=2), "and again at the wall thermostats' threshold's"
    finally:
        reset()
    show_view(page, "tiles")


# --- one list of steps (AP ServerLimits v1.1, Block 4) -----------------------

def option_texts(page, sel):
    """A row's options, value to text."""
    return {v: text for v, text, _ in page.evaluate(OPTIONS, sel)}


def test_the_lists_read_by_one_rule(page, case):
    """Every list names its steps by one rule (D13-A), in the page's
    units, the owner's examples word for word in both languages: 24 h and
    48 h in hours, 50 h in days and hours, its Default too, 3 days and 365
    days in days, 730 days in years; the refresh's 24 h in hours, where it
    read "1 day"; a warning of 1 h 30 min and a log of 400 days set
    through the API in their units and the next ones down."""
    want = RULE[case.lang]
    api_call("PUT", "api/v1/settings", {"window_alert_after": "2h", "window_warn_after": "1h30m", "log.keep_days": 400})
    try:
        show_view(page, "maint")
        assert wait_until(page, "document.querySelector(%s).value === '5400' && document.querySelector(%s).value === '400'"
                          % (json.dumps(WARN), json.dumps(KEEP)), 5), "1 h 30 min and 400 days chosen"
        wall, stale, keep = option_texts(page, STALE_WALL), option_texts(page, STALE), option_texts(page, KEEP)
        got = {"24h": wall[str(24 * H)], "48h": wall[str(48 * H)], "50h": stale[str(50 * H)], "3d": stale[str(3 * D)],
               "1h30m": option_texts(page, WARN)["5400"], "365": keep["365"], "730": keep["730"], "400": keep["400"]}
        assert got == want, f"the rule's texts: {got}"
        assert stale["default"] == default_of(page, want["50h"]), f"the default named by the rule: {stale['default']!r}"
        assert wait_until(page, "document.querySelector('#interval-refresh').options.length > 0", 5), "the refresh's list read"
        assert option_texts(page, "#interval-refresh")[str(D)] == want["24h"], "the refresh's 24 h in hours"
        for sel, steps, days in ((WARN, STEPS, False), (STALE, STALE_STEPS, False), (STALE_WALL, STALE_WALL_STEPS, False), (KEEP, KEEP_STEPS, True),
                                 (AUDIT, AUDIT_STEPS, True), (COMMANDS, KEEP_STEPS, True)):
            texts = option_texts(page, sel)
            assert [texts[str(n)] for n in steps] == labels(page, steps, days), f"{sel}: every step by the rule"
    finally:
        reset()
    show_view(page, "tiles")


@pytest.mark.clock
def test_a_saved_line_names_its_value_and_fades(page, case, watch):
    """The warning's line, empty, is there as a status, in the
    accessibility tree. 3 min chosen, the clock paused before its answer:
    the line says "Saved: 3 min." in green, still 4.9 s later, and is
    empty 5 s after it, there all the same (D11-C, D12-B). 5 min chosen
    then says so anew. A save the server fails (503) says why and stays,
    the clock run on past 5 s, until the next try, 2 min, says it saved
    that. The alert's row below never moves: the line keeps its place
    while it is empty, before the save, while it runs and after its fade;
    shown, it stands 4 px below the hint, apart from it.
    Fails on the page before, whose line said "Saved: the rooms follow at
    once." for every value and never went."""
    watch.expected.append(("/api/v1/settings", 503))
    api_call("PUT", "api/v1/settings", DEFAULTS)
    held, sent = [], []
    msg = WARN + "-msg"
    line = page.locator(msg)
    has = "document.querySelector(%s).textContent === %%s" % json.dumps(msg)
    try:
        show_view(page, "maint")
        assert values_are(page, "default", "default"), "both at Default"
        assert kept_empty(page, msg), "the empty line there, a status in the accessibility tree"
        below = top(page, ALERT)
        hold(page, SETTINGS, "PUT", held, sent)
        page.locator(WARN).select_option("180")
        assert wait_held(page, held), "3 min sent"
        assert top(page, ALERT) == below, f"the alert's row still while the save runs: {top(page, ALERT)} after {below}"
        pause_clock(page)
        released(page, held[0])
        said = saved(page, page.evaluate("fmtUnit(3, 'minute')"))
        assert wait_until(page, has % json.dumps(said), 5), f"it names 3 min: {line.inner_text()!r}"
        assert "ok" in (line.get_attribute("class") or ""), "in green"
        assert top(page, ALERT) == below, f"the alert's row still with the line shown: {top(page, ALERT)} after {below}"
        gap = page.evaluate("""(s) => { const p = document.querySelector(s + '-msg');
          return p.getBoundingClientRect().top + parseFloat(getComputedStyle(p).paddingTop) - document.querySelector(s + '-text').getBoundingClientRect().bottom; }""", WARN)
        assert gap >= 4, f"the line set apart from the hint above it: {gap} px"
        page.clock.run_for(4900)
        assert line.inner_text() == said, "still there 4.9 s on"
        page.clock.run_for(200)
        assert wait_until(page, has % "''", 5), f"gone 5 s on: {line.inner_text()!r}"
        assert kept_empty(page, msg), "the empty line still there, a status"
        assert top(page, ALERT) == below, f"the alert's row still after the fade: {top(page, ALERT)} after {below}"
        page.locator(WARN).select_option("300")
        assert wait_held(page, held, n=2), "5 min sent"
        released(page, held[1])
        said = saved(page, page.evaluate("fmtUnit(5, 'minute')"))
        assert wait_until(page, has % json.dumps(said), 5), f"a second save's line, anew: {line.inner_text()!r}"
        page.unroute(SETTINGS)
        down = {"error": "the store is closed"}
        safe_route(page, SETTINGS, lambda route: route.fulfill(status=503, content_type="application/json", body=json.dumps(down))
                   if route.request.method == "PUT" else route.fallback())
        page.locator(WARN).select_option("600")
        failed = page.evaluate("(e) => t('limits.failed', e)", down)
        assert wait_until(page, has % json.dumps(failed), 5), f"the failure said: {line.inner_text()!r}"
        page.clock.run_for(6000)
        assert line.inner_text() == failed and "bad" in (line.get_attribute("class") or ""), "the failure stays, in red"
        page.unroute(SETTINGS)
        page.locator(WARN).select_option("120")
        said = saved(page, page.evaluate("fmtUnit(2, 'minute')"))
        assert wait_until(page, has % json.dumps(said), 5), f"until the next try: {line.inner_text()!r}"
    finally:
        page.clock.resume()
        cleanup(lambda: unhold(page, SETTINGS, held), reset)
    show_view(page, "tiles")


# --- the audit's and the finished commands' days (Block 6) --------------------

# The card's lists in the page's order.
LISTS = "() => [...document.querySelectorAll('#sys-limits-body .limit-row select')].map((s) => '#' + s.id)"


def asks_in(page, sel, text_key, days):
    """Waits for the question in sel's row and checks that it is the row's
    own, naming days as the list names them."""
    row = row_of(page, sel)
    row.locator(".confirm-box").wait_for()
    want = page.evaluate("([k, v]) => t(k, {value: v})", [text_key, labels(page, [days], True)[0]])
    got = row.locator(".confirm-text").inner_text()
    assert got == want, f"{sel} asks, naming {days} days: {got!r}"
    return row


def test_the_audit_and_commands_rows_show_their_steps(page, case):
    """After Keep the log, Keep the audit and then Keep finished commands,
    at their defaults: Default first and chosen, named with its value, 365
    days and Forever; the plan's steps after it, 30 days to 10 years and
    Forever for the audit, the log's for the commands; the line under each
    saying what it does and describing its list, the line under that kept
    empty, a status (D10-A)."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    try:
        show_view(page, "maint")
        assert wait_until(page, "['%s', '%s'].every((s) => document.querySelector(s).value === 'default')" % (AUDIT, COMMANDS), 5), "both at Default"
        assert page.evaluate(LISTS) == ROWS, f"after the log, the audit's and then the commands': {page.evaluate(LISTS)}"
        forever = page.evaluate("t('limits.forever')")
        for sel, title, hint, steps, first in ((AUDIT, "limits.keepAudit", "limits.keepAuditHint", AUDIT_STEPS, labels(page, [365], True)[0]),
                                               (COMMANDS, "limits.keepCommands", "limits.keepCommandsHint", KEEP_STEPS, forever)):
            got = page.evaluate(OPTIONS, sel)
            want = [["default", default_of(page, first)]] + [[str(n), lab] for n, lab in zip(steps, labels(page, steps, True))]
            assert [o[:2] for o in got] == want, f"{sel}: {got}"
            assert not any(o[2] for o in got) and page.locator(sel).is_enabled(), f"{sel}: every choice open"
            assert page.locator(f"label[for='{sel[1:]}']").inner_text() == page.evaluate("(k) => t(k)", title), f"{sel}'s title"
            assert page.locator(f"{sel}-text").inner_text() == page.evaluate("(k) => t(k)", hint), f"{sel}'s line"
            assert page.locator(sel).get_attribute("aria-describedby") == sel[1:] + "-text", f"{sel} described by its line"
            assert kept_empty(page, sel + "-msg"), f"{sel}'s line of its changes there, empty, a status"
        named_buttons(page, "Maintenance with the audit's and the commands' days")
        assert scroll_width(page) <= case.width, "no horizontal scroll with them"
    finally:
        reset()
    show_view(page, "tiles")


def test_the_audit_and_commands_rows_send_their_steps(page, case):
    """A longer time and Forever are sent at once, held at their route,
    as numbers: the audit's 2 years and Forever, the commands' Forever and
    Default, which is Forever too, as null. Each row's line names the
    value saved as its list names it; the server holds each."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    held, sent = [], []
    forever = page.evaluate("t('limits.forever')")
    try:
        show_view(page, "maint")
        assert wait_until(page, "document.querySelector('%s').value === 'default'" % COMMANDS, 5), "read"
        hold(page, SETTINGS, "PUT", held, sent)
        for n, (sel, choice, body, value) in enumerate([(AUDIT, "730", {"audit.keep_days": 730}, labels(page, [730], True)[0]),
                                                        (AUDIT, "0", {"audit.keep_days": 0}, forever),
                                                        (COMMANDS, "0", {"commands.keep_days": 0}, forever),
                                                        (COMMANDS, "default", {"commands.keep_days": None}, default_of(page, forever))]):
            page.locator(sel).select_option(choice)
            assert wait_held(page, held, n=n + 1), f"{body} sent"
            assert sent[n] == body, f"exactly {body}: {sent}"
            assert row_of(page, sel).locator(".confirm-box").count() == 0, f"{body}: no question"
            released(page, held[n])
            frames(page)  # the save ended: the choice takes the next one
            got = page.locator(sel + "-msg").inner_text()
            assert got == saved(page, value), f"{body}: the row's own line, {got!r}"
        got = api_call("GET", "api/v1/settings")
        assert got["audit.keep_days"]["value"] == "0" and got["audit.keep_days"]["set"] is True, f"the audit's Forever: {got['audit.keep_days']}"
        assert got["commands.keep_days"]["set"] is False, f"the commands' default: {got['commands.keep_days']}"
    finally:
        cleanup(lambda: unhold(page, SETTINGS, held), reset)
    show_view(page, "tiles")


def test_a_shorter_audit_or_commands_time_asks_first(page, case):
    """The audit at its 365 days: 90 days asks in its row, naming 90 days
    and saying that the older entries go at once; Shorten sends 90. The
    commands kept for ever by default: any number of days asks, 10 years
    among them, and Shorten sends 3650; 14 days then asks again, and
    Cancel sends nothing and leaves 10 years (D10-A)."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    held, sent = [], []
    try:
        show_view(page, "maint")
        assert wait_until(page, "['%s', '%s'].every((s) => document.querySelector(s).value === 'default')" % (AUDIT, COMMANDS), 5), "both at Default"
        hold(page, SETTINGS, "PUT", held, sent)
        page.locator(AUDIT).focus()  # as a user's choice leaves it, where select_option does not
        page.locator(AUDIT).select_option("90")
        row = asks_in(page, AUDIT, "limits.keepAuditAsk", 90)
        assert row.locator(".confirm-yes").inner_text() == page.evaluate("t('limits.keepShorten')"), "Shorten"
        assert page.evaluate("document.activeElement.id") == AUDIT[1:], "the focus left on the list"
        assert sent == [], f"nothing sent while it asks: {sent}"
        row.locator(".confirm-yes").click()
        assert wait_held(page, held), "Shorten sends it"
        assert sent == [{"audit.keep_days": 90}], f"90 days: {sent}"
        released(page, held[0])
        frames(page)
        page.locator(COMMANDS).focus()
        page.locator(COMMANDS).select_option("3650")
        row = asks_in(page, COMMANDS, "limits.keepCommandsAsk", 3650)
        row.locator(".confirm-yes").click()
        assert wait_held(page, held, n=2), "Shorten sends it"
        assert sent[1] == {"commands.keep_days": 3650}, f"10 years: {sent}"
        released(page, held[1])
        frames(page)
        page.locator(COMMANDS).select_option("14")
        row = asks_in(page, COMMANDS, "limits.keepCommandsAsk", 14)
        row.locator(".confirm-no").click()
        assert wait_until(page, "!document.querySelector('%s').closest('.limit-row').querySelector('.confirm-box') && document.querySelector('%s').value === '3650'"
                          % (COMMANDS, COMMANDS), 5), "Cancel: the question gone, 10 years again"
        frames(page)
        assert len(sent) == 2, f"Cancel sent nothing: {sent}"
        got = api_call("GET", "api/v1/settings")
        assert got["audit.keep_days"]["value"] == "90" and got["commands.keep_days"]["value"] == "3650", \
            f"the server holds 90 and 3650 days: {got['audit.keep_days']}, {got['commands.keep_days']}"
    finally:
        cleanup(lambda: unhold(page, SETTINGS, held), reset)
    show_view(page, "tiles")


def test_each_row_asks_on_its_own(page, case):
    """The log's 14 days asks, then the audit's 30 days asks too: two
    questions, each in its row naming its own time. Cancel on the audit's
    takes it alone, the log's still naming 14 days with 14 days shown. The
    commands' 90 days asks beside the log's; Shorten on the log's sends
    the log's 14 days alone, and its answer leaves the commands' question,
    whose 90 days still shortens Forever. Fails on the page before, whose
    card held one question for every row."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    held, sent = [], []
    try:
        show_view(page, "maint")
        assert wait_until(page, "['%s', '%s', '%s'].every((s) => document.querySelector(s).value === 'default')" % (KEEP, AUDIT, COMMANDS), 5), \
            "all three at Default"
        hold(page, SETTINGS, "PUT", held, sent)
        page.locator(KEEP).focus()
        page.locator(KEEP).select_option("14")
        log = asks_in(page, KEEP, "limits.keepAsk", 14)
        page.locator(AUDIT).focus()
        page.locator(AUDIT).select_option("30")
        audit = asks_in(page, AUDIT, "limits.keepAuditAsk", 30)
        asks_in(page, KEEP, "limits.keepAsk", 14)
        assert page.locator(".limit-row .confirm-box").count() == 2, "two questions, each in its row"
        assert page.locator(KEEP).input_value() == "14" and page.locator(AUDIT).input_value() == "30", "each list shows its own choice"
        audit.locator(".confirm-no").click()
        assert wait_until(page, "document.querySelector('%s').value === 'default'" % AUDIT, 5), "the audit's Cancel: Default again"
        assert audit.locator(".confirm-box").count() == 0, "the audit's question gone"
        asks_in(page, KEEP, "limits.keepAsk", 14)
        assert page.locator(KEEP).input_value() == "14", "the log's choice still shown"
        page.locator(COMMANDS).focus()
        page.locator(COMMANDS).select_option("90")
        commands = asks_in(page, COMMANDS, "limits.keepCommandsAsk", 90)
        assert sent == [], f"nothing sent while they ask: {sent}"
        log.locator(".confirm-yes").click()
        assert wait_held(page, held), "the log's Shorten sends it"
        assert sent == [{"log.keep_days": 14}], f"the log's 14 days alone: {sent}"
        released(page, held[0])
        frames(page)
        assert log.locator(".confirm-box").count() == 0, "the log's question gone"
        asks_in(page, COMMANDS, "limits.keepCommandsAsk", 90)
        assert page.locator(COMMANDS).input_value() == "90", "the commands' choice still shown"
        commands.locator(".confirm-no").click()
        assert wait_until(page, "document.querySelector('%s').value === 'default'" % COMMANDS, 5), "the commands' Cancel: Default again"
        frames(page)
        assert sent == [{"log.keep_days": 14}], f"nothing else sent: {sent}"
    finally:
        cleanup(lambda: unhold(page, SETTINGS, held), reset)
    show_view(page, "tiles")


def test_the_audit_row_is_for_who_reads_the_audit(page, case):
    """A role holding settings without audit (/me stubbed) finds the card
    without Keep the audit, which the page offers only to who may read the
    audit, and with Keep finished commands, open; with audit too, the
    audit's row is there, open, between the log's and the commands'
    (D10-A)."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    try:
        stub_me(page, ["read", "preferences", "settings"])
        assert wait_until(page, "document.body.classList.contains('no-audit') && !document.body.classList.contains('no-settings')", 5), \
            "settings without audit"
        show_view(page, "maint")
        assert wait_until(page, "document.querySelector('%s').value === 'default'" % COMMANDS, 5), "the commands' row, read"
        assert page.locator(AUDIT).count() == 0, "no audit's row without audit"
        assert page.locator(COMMANDS).is_enabled(), "the commands' row open"
        assert page.evaluate(LISTS) == [s for s in ROWS if s != AUDIT], f"every other row: {page.evaluate(LISTS)}"
        page.unroute("**/api/v1/me")
        show_view(page, "tiles")
        stub_me(page, ["read", "preferences", "settings", "audit"])
        assert wait_until(page, "!document.body.classList.contains('no-audit')", 5), "settings and audit"
        show_view(page, "maint")
        assert wait_until(page, "!!document.querySelector('%s') && document.querySelector('%s').value === 'default'" % (AUDIT, AUDIT), 5), \
            "the audit's row, with audit"
        assert page.locator(AUDIT).is_enabled(), "open"
        assert page.evaluate(LISTS) == ROWS, f"between the log's and the commands': {page.evaluate(LISTS)}"
    finally:
        cleanup(lambda: page.unroute("**/api/v1/me"), lambda: page.evaluate("loadMe()"), reset)
    show_view(page, "tiles")


def test_the_audit_question_goes_with_its_row(page, case):
    """The audit's 30 days asks, for a role holding settings and audit
    (/me stubbed); the role loses audit and the row goes; given audit
    again, the row is back at Default without its question, and nothing
    was sent. Fails on the page before, where the question kept asking
    with its old choice."""
    api_call("PUT", "api/v1/settings", ALL_DEFAULTS)
    held, sent = [], []
    reader = ["read", "preferences", "settings", "audit"]
    try:
        stub_me(page, reader)
        assert wait_until(page, "!document.body.classList.contains('no-audit')", 5), "settings and audit"
        show_view(page, "maint")
        assert wait_until(page, "!!document.querySelector('%s') && document.querySelector('%s').value === 'default'" % (AUDIT, AUDIT), 5), \
            "the audit's row, read"
        hold(page, SETTINGS, "PUT", held, sent)
        page.locator(AUDIT).focus()
        page.locator(AUDIT).select_option("30")
        asks_in(page, AUDIT, "limits.keepAuditAsk", 30)
        page.unroute("**/api/v1/me")
        stub_me(page, ["read", "preferences", "settings"])
        assert wait_until(page, "document.body.classList.contains('no-audit') && !document.querySelector('%s')" % AUDIT, 5), \
            "without audit, the row gone"
        page.unroute("**/api/v1/me")
        stub_me(page, reader)
        assert wait_until(page, "!!document.querySelector('%s') && document.querySelector('%s').value === 'default'" % (AUDIT, AUDIT), 5), \
            "the row back, at Default"
        frames(page)
        assert row_of(page, AUDIT).locator(".confirm-box").count() == 0, "without its question"
        assert sent == [], f"nothing sent: {sent}"
    finally:
        cleanup(lambda: unhold(page, SETTINGS, held), lambda: page.unroute("**/api/v1/me"), lambda: page.evaluate("loadMe()"), reset)
    show_view(page, "tiles")
