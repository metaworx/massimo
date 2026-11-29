# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Maintenance, the Cube intervals (AP CubePoll v1.0,
Block 2), as the owner: the test server runs without -refresh, so the
refresh can be chosen, and with -poll 0 and -discover-interval 0, so the
poll and the search are read-only and name their flags (AP SteadyTests,
Block 5). A choice is stored and waits for the next restart, counted in
the card's head. Each is the shared list of steps (AP ServerLimits v1.1,
Block 4): Default first, named with its value and sent as null, so that
the store holds none (D15-A), the line under it named by the list as its
description, a save's line naming the value. Each case puts the
settings back."""
import json

from conftest import api_call
from helpers import cleanup, hold, named_buttons, scroll_width, show_view, taken, undo, wait_held, wait_until
from test_limits import saved, top

# The intervals' lists, their ids, and their texts' keys of what they do.
INTERVALS = [("#interval-poll", "maint.pollHint"), ("#interval-refresh", "maint.refreshHint"), ("#interval-discover", "maint.discoverHint"),
             ("#interval-duty", "maint.dutyWaitHint")]


def setting(key):
    return (api_call("GET", "api/v1/settings") or {}).get(key) or {}


def badges(page):
    return page.locator("#sys-maint .section-badges").inner_text()


def read(page, sel):
    """Waits until an interval's list is read: its choices drawn."""
    return wait_until(page, "document.querySelector(%s).options.length > 0" % json.dumps(sel), 5)


def test_poll_interval_set_by_its_flag(page, case):
    """-poll 0 decides the poll for this run: Default, 10 s, chosen,
    read-only, the line saying what a poll does, naming the flag and the
    run's value, Off."""
    api_call("PUT", "api/v1/settings", {"poll_interval": None})
    try:
        show_view(page, "maint")
        sel = page.locator("#interval-poll")
        assert read(page, "#interval-poll"), "the list is read"
        assert wait_until(page, "document.querySelector('#interval-poll-text').textContent.includes('-poll')", 5), "the line is filled"
        assert sel.is_disabled() and sel.input_value() == "default", "Default, read-only where the flag decides"
        text = page.locator("#interval-poll-text").inner_text()
        assert text.startswith(page.evaluate("t('maint.pollHint')")), "the line says what a poll does"
        assert "-poll" in text and page.evaluate("t('maint.off')") in text, "the line names the flag and Off"
        assert not text.endswith(".."), "one full stop after a unit that has one"
        stored = setting("poll_interval")
        assert stored.get("fixed_by") == "-poll" and stored.get("in_effect") == "0", f"never polled in this run: {stored}"
    finally:
        api_call("PUT", "api/v1/settings", {"poll_interval": None})
        show_view(page, "tiles")


def test_refresh_interval_choice(page, case):
    """Default, 6 h, at first, the line saying what a refresh does and
    this run's value; 1 h is stored, its line naming it, waits for the
    restart and is counted; Default again clears the store's value."""
    api_call("PUT", "api/v1/settings", {"refresh_interval": None})
    try:
        show_view(page, "maint")
        sel = page.locator("#interval-refresh")
        assert read(page, "#interval-refresh"), "the list is read"
        assert sel.is_enabled() and sel.input_value() == "default", "Default, and the choice open"
        before, head = page.locator("#interval-refresh-text").inner_text(), badges(page)
        assert before.startswith(page.evaluate("t('maint.refreshHint')")), "the line says what a refresh does"
        assert not before.endswith(".."), "one full stop after a unit that has one"
        sel.select_option("3600")
        said = saved(page, page.evaluate("fmtUnit(1, 'hour')"))
        assert wait_until(page, "document.querySelector('#interval-refresh-msg').textContent === %s" % json.dumps(said), 5), \
            "the change says it saved 1 h"
        assert "ok" in (page.locator("#interval-refresh-msg").get_attribute("class") or ""), "saved"
        stored = setting("refresh_interval")
        assert stored.get("value") == "1h" and stored.get("set") is True, "1 h stored"
        assert stored.get("in_effect") == "6h", "in effect only at the next start"
        assert page.locator("#interval-refresh-text").inner_text() != before, "the line says the change waits for the restart"
        assert wait_until(page, "document.querySelector('#sys-maint .section-badges').textContent.length > 0", 5), "counted in the card's head"
        assert wait_until(page, "document.querySelector('#sys-maint .section-badges').innerText !== %r" % head, 5), "the head counts one more"
        sel.select_option("default")
        # the line drawn from the PUT's answer: the save has answered
        assert wait_until(page, "document.querySelector('#interval-refresh-text').textContent === %r" % before, 5), "the line as at first"
        assert setting("refresh_interval").get("set") is False, "the default stored as none"
        assert wait_until(page, "document.querySelector('#sys-maint .section-badges').innerText === %r" % head, 5), "the head as at first"
        named_buttons(page, "Maintenance")
        assert scroll_width(page) <= case.width, "no horizontal scroll on Maintenance"
    finally:
        api_call("PUT", "api/v1/settings", {"refresh_interval": None})
        show_view(page, "tiles")


def test_the_default_comes_first_and_is_sent_as_null(page, case):
    """Each interval's list opens with Default named with its value, then
    the steps, the refresh's 24 h read in hours (D13-A); its line, saying
    what it does, is the list's description. 6 h, the refresh's default's
    step, chosen sends 6 h, which the store then holds (D15-A); Default
    sends null, its line naming it, and the store holds none. The poll's
    row below the refresh's line stays where it was while the save runs
    and once its line shows: the line keeps its place while it is empty.
    Fails on the page before, which had no Default and sent the default's
    step as null."""
    api_call("PUT", "api/v1/settings", {"refresh_interval": None})
    held, sent = [], []
    try:
        show_view(page, "maint")
        for sel, hint in INTERVALS:
            assert read(page, sel), f"{sel} read"
            first = page.evaluate("(s) => [...document.querySelector(s).options].slice(0, 1).map((o) => [o.value, o.textContent])[0]", sel)
            assert first[0] == "default", f"{sel}: Default first, {first}"
            assert page.locator(sel).get_attribute("aria-describedby") == sel[1:] + "-text", f"{sel} described by its line"
            assert page.locator(sel + "-text").inner_text().startswith(page.evaluate("(k) => t(k)", hint)), f"{sel}'s line says what it does"
        six = page.evaluate("fmtUnit(6, 'hour')")
        default = page.evaluate("(v) => t('steps.default', {value: v})", six)
        texts = page.evaluate("[...document.querySelector('#interval-refresh').options].map((o) => [o.value, o.textContent])")
        assert texts[0] == ["default", default], f"Default named with 6 h: {texts[0]}"
        assert ["86400", page.evaluate("fmtUnit(24, 'hour')")] in texts, f"24 h in hours: {texts}"
        sel = page.locator("#interval-refresh")
        below = top(page, "#interval-discover")
        hold(page, "**/api/v1/settings", "PUT", held, sent)
        sel.select_option("21600")
        assert wait_held(page, held), "6 h sent"
        assert sent == [{"refresh_interval": "6h"}], f"the default's step as itself: {sent}"
        assert top(page, "#interval-discover") == below, "the rows below still while the save runs"
        with taken(page, lambda r: r.request.method == "PUT" and r.url.endswith("/api/v1/settings")):
            held[0].continue_()
        assert wait_until(page, "document.querySelector('#interval-refresh-msg').textContent === %s" % json.dumps(saved(page, six)), 5), \
            "its line names 6 h"
        assert top(page, "#interval-discover") == below, "the rows below still with the line shown"
        assert setting("refresh_interval").get("set") is True, "the store holds 6 h"
        sel.select_option("default")
        assert wait_held(page, held, n=2), "Default sent"
        assert sent[1] == {"refresh_interval": None}, f"Default as null: {sent}"
        with taken(page, lambda r: r.request.method == "PUT" and r.url.endswith("/api/v1/settings")):
            held[1].continue_()
        assert wait_until(page, "document.querySelector('#interval-refresh-msg').textContent === %s" % json.dumps(saved(page, default)), 5), \
            "its line names Default"
        assert setting("refresh_interval").get("set") is False, "the store holds none"
    finally:
        cleanup(lambda: page.unroute("**/api/v1/settings"),
                lambda: undo("the refresh's interval at its default", lambda: api_call("PUT", "api/v1/settings", {"refresh_interval": None}), absent=()))
    show_view(page, "tiles")


def test_interval_outside_the_steps(page, case):
    """A value set through the API that is none of the steps is listed
    and chosen; Off is a step of the refresh."""
    api_call("PUT", "api/v1/settings", {"poll_interval": "45s", "refresh_interval": "0"})
    try:
        show_view(page, "maint")
        assert wait_until(page, "document.querySelector('#interval-poll').value === '45'", 5), "45 s listed and chosen"
        assert wait_until(page, "document.querySelector('#interval-refresh').value === '0'", 5), "Off chosen"
        assert page.locator("#interval-refresh").is_enabled(), "the refresh open without -refresh"
    finally:
        api_call("PUT", "api/v1/settings", {"poll_interval": None, "refresh_interval": None})
        show_view(page, "tiles")


def test_interval_fixed_by_flag(page, case):
    """-discover-interval decides the search for this run: read-only, the
    line naming the flag and the run's value, Off."""
    show_view(page, "maint")
    assert wait_until(page, "document.querySelector('#interval-discover').disabled", 5), "read-only where the flag decides"
    assert wait_until(page, "document.querySelector('#interval-discover-text').textContent.includes('-discover-interval')", 5), "the line names the flag"
    assert setting("discover_interval").get("fixed_by") == "-discover-interval"
    show_view(page, "tiles")


def test_duty_wait_choice(page, case):
    """The duty cycle's hold (AP LegacyLogs v1.0, Block 9): Default, 10
    min, at first, open, the line saying what it does; 30 min is stored
    and waits for the restart; Default again clears the store's value."""
    api_call("PUT", "api/v1/settings", {"duty_wait": None})
    try:
        show_view(page, "maint")
        sel = page.locator("#interval-duty")
        assert read(page, "#interval-duty"), "the list is read"
        assert sel.is_enabled() and sel.input_value() == "default", "Default, and the choice open"
        first = page.locator("#interval-duty-text").inner_text()
        assert page.locator("#interval-duty-text").inner_text().startswith(page.evaluate("t('maint.dutyWaitHint')")), \
            "the line says what the hold does"
        sel.select_option("1800")
        said = saved(page, page.evaluate("fmtUnit(30, 'minute')"))
        assert wait_until(page, "document.querySelector('#interval-duty-msg').textContent === %s" % json.dumps(said), 5), "the change says it saved 30 min"
        stored = setting("duty_wait")
        assert stored.get("value") == "30m" and stored.get("set") is True, "30 min stored"
        assert stored.get("in_effect") == "10m", "in effect only at the next start"
        assert wait_until(page, "document.querySelector('#interval-duty-text').textContent !== %r" % first, 5), "the line says it waits"
        sel.select_option("default")
        # the line drawn from the PUT's answer: the save has answered
        assert wait_until(page, "document.querySelector('#interval-duty-text').textContent === %r" % first, 5), "the line as at first"
        assert setting("duty_wait").get("set") is False, "the default stored as none"
    finally:
        api_call("PUT", "api/v1/settings", {"duty_wait": None})
        show_view(page, "tiles")
