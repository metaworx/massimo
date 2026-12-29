# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The settings run a room's Copy tab starts (AP HouseSettings, Block 5):
the review with its cost, the progress closed and opened again, Abort,
Retry and Undo, and the lock of the Cube's settings, seen in another page
too. The runs are the server's, against the fake Cube, its radio budget
set through its control."""
import time

import pytest

from conftest import CONTROL, TOKEN, api_call
from helpers import budget_of, config_tab, control, in_tile, own_page, settled, wait_until

SERIAL = "KEQ0000100"
CUBE = f"api/v1/cubes/{SERIAL}"
DIALOG = "dialog.house-dialog[open]"
ROOMS = DIALOG + " .house-rooms li"

pytestmark = pytest.mark.skipif(not (CONTROL and TOKEN), reason="no control of the fake Cube")


def run_of_server():
    return api_call("GET", CUBE + "/config/run")


def over(page):
    """No run goes: one left by a failed test is aborted."""
    if run_of_server().get("state") in ("running", "waiting"):
        api_call("DELETE", CUBE + "/config/run")
    held, last = settled(page, run_of_server, lambda r: r.get("state") not in ("running", "waiting"), 60)
    assert held, f"the run over: {last}"


def rooms_of_server():
    return [r for r in api_call("GET", CUBE + "/rooms") if any(d["type"].startswith("radiator") for d in r["devices"])]


def differing_eco(source, value=None):
    """The source room given an eco temperature its targets do not have."""
    have = api_call("GET", f"{CUBE}/rooms/{source['id']}/config")["eco_temp"]
    value = value or (15.5 if have != 15.5 else 16.5)
    api_call("PUT", f"{CUBE}/rooms/{source['id']}/config", {"eco_temp": value}, seconds=60)
    return value


def choose_copy(page, source, targets):
    """The source room's Copy tab with the targets ticked, temperatures alone."""
    form = config_tab(page.locator(in_tile(source)), "copy")
    switches = form.locator(".choices").first.locator(".choices-list .switch")
    for target in targets:
        switches.filter(has_text=target["name"]).first.click()
    radiator = form.locator(".choices").nth(1).locator("input[type=checkbox]").nth(2)
    if radiator.is_checked():
        radiator.locator("xpath=..").click()
    return form


def reaches(page, state, seconds=90, kind="send"):
    """Waits until the run of the kind is in the state. A run to be done may
    wait for the budget all the same: the server counts against the ceiling
    what was sent within two minutes before the Cube's greeting, by an
    earlier case too, so the connection is dropped now and then."""
    dropped = [time.monotonic()]

    def look():
        r = run_of_server()
        if state == "done" and r.get("why") == "budget" and time.monotonic() - dropped[0] > 20:
            control("POST", "/drop")
            dropped[0] = time.monotonic()
        return r
    held, last = settled(page, look, lambda r: r.get("kind") == kind and r.get("state") == state, max(seconds, 240 if state == "done" else 0))
    assert held, f"the {kind} run is {state}: {last}"
    return last


def test_copy_review_send_and_undo(page, case):
    over(page)
    source, one, two = rooms_of_server()[:3]
    before = api_call("GET", f"{CUBE}/rooms/{one['id']}/config")["eco_temp"]
    value = differing_eco(source)
    choose_copy(page, source, (one, two)).locator("button[type=submit]").click()
    dialog = page.locator(DIALOG)
    dialog.locator(".house-cost").wait_for()
    assert dialog.evaluate("(d) => d.scrollWidth <= d.clientWidth"), "the dialog does not scroll sideways"
    assert dialog.locator(".house-room").count() == 2, dialog.inner_text()
    assert dialog.locator(".budget-line").count() == 1, "the Cube's budget"
    for room in (one, two):
        assert room["name"] in dialog.inner_text(), "each room of the run is listed"
    assert run_of_server().get("state") != "running", "the review sends nothing"
    dialog.locator(".house-send").click()
    reaches(page, "done")
    assert wait_until(page, f"document.querySelectorAll({ROOMS!r} + ' .flag.ok').length === 2", 30), dialog.inner_text()
    assert api_call("GET", f"{CUBE}/rooms/{one['id']}/config")["eco_temp"] == value, "the value was sent"
    assert dialog.locator(".house-abort").count() == 0, "nothing to abort"
    dialog.locator(".house-undo").click()
    reaches(page, "done", kind="undo")
    assert api_call("GET", f"{CUBE}/rooms/{one['id']}/config")["eco_temp"] == before, "the old value is back"
    assert dialog.locator(".house-undo").count() == 0, "an undo is not undone"
    dialog.locator(".house-close").click()
    assert page.locator(DIALOG).count() == 0, "closed"


def test_a_run_waits_locks_and_is_aborted_and_retried(page, case, new_context, watch, guard):
    over(page)
    source, one, two = rooms_of_server()[:3]
    value = differing_eco(source)
    other = own_page(new_context, guard, watch, token=True, ready="started")
    try:
        budget_of(page, 80)
        choose_copy(page, source, (one, two)).locator("button[type=submit]").click()
        dialog = page.locator(DIALOG)
        dialog.locator(".house-waits").wait_for()  # past the ceiling, said before it is sent
        dialog.locator(".house-send").click()
        reaches(page, "waiting", 30)
        assert wait_until(page, f"!!document.querySelector({DIALOG!r} + ' .house-why')", 20), dialog.inner_text()
        dialog.locator(".house-close").click()

        # the run goes on closed; its settings are locked, here and in another page
        for where in (page, other):
            form = config_tab(where.locator(in_tile(one)), "temps")
            field = form.locator("input[name=eco_temp]")
            field.fill("17")
            send = form.locator("button[type=submit]")
            assert wait_until(where, "document.querySelector(%r).getAttribute('aria-disabled') === 'true'"
                              % in_tile(one, ".config-body form button[type=submit]"), 20), "Send is held"
            send.click(force=True)
            box = where.locator(".float.house-lock")
            box.wait_for()
            assert api_call("GET", f"{CUBE}/rooms/{one['id']}/config")["eco_temp"] != 17, "nothing was written"
            box.locator(".confirm-yes").click()
            where.locator(ROOMS).first.wait_for()  # Show progress opens the run again
            if where is page:
                where.locator(DIALOG + " .house-close").click()

        other.locator(DIALOG + " .house-abort").click()
        other.locator(".float.confirm-box .confirm-yes").click()
        aborted = reaches(page, "aborted", 60)
        assert {r["state"] for r in aborted["rooms"]} == {"unsent"}, aborted
        assert wait_until(other, f"document.querySelectorAll({ROOMS!r} + ' .house-retry').length === 2", 30), other.locator(DIALOG).inner_text()
        # the lock ends with the run
        assert wait_until(page, "!document.querySelector(%r).hasAttribute('aria-disabled')"
                          % in_tile(one, ".config-body form button[type=submit]"), 20), "Send is free again"

        budget_of(page, 0)
        retry = other.locator(f"{ROOMS}[data-room='{one['id']}'] .house-retry")
        assert "%" in retry.inner_text(), "Retry says its cost"
        retry.click()
        done = reaches(page, "done", 90)
        states = {r["room_id"]: r["state"] for r in done["rooms"]}
        assert states == {one["id"]: "confirmed", two["id"]: "unsent"}, done
        assert api_call("GET", f"{CUBE}/rooms/{one['id']}/config")["eco_temp"] == value
    finally:
        budget_of(page, 0)
        over(page)
        control("POST", "/drop")
