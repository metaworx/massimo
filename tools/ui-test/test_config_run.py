# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The settings run a room's Copy tab starts (AP HouseSettings, Block 5):
the review with its cost, the progress closed and opened again, Abort,
Retry and Undo, and the lock of the Cube's settings, seen in another page
too. The runs are the server's, against the fake Cube, its radio budget
set through its control."""
import json
import time

import pytest

from conftest import CONTROL, TOKEN, api_call
from helpers import (answered, budget_of, focus_awaited, choose_dots, config_tab, control, first_thermostat_room, in_tile, own_page, plan_of, safe_route,
                     run_over, settled, stream_event, wait_until)

SERIAL = "KEQ0000100"
CUBE = f"api/v1/cubes/{SERIAL}"
DIALOG = "dialog.house-dialog[open]"
ROOMS = DIALOG + " .house-rooms li"

pytestmark = pytest.mark.skipif(not (CONTROL and TOKEN), reason="no control of the fake Cube")


def run_of_server():
    return api_call("GET", CUBE + "/config/run")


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
    run_over(page, SERIAL)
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
    assert focus_awaited(page, ".copy-result"), "the focus is on what opens the run again"


def test_a_run_waits_locks_and_is_aborted_and_retried(page, case, new_context, watch, guard):
    run_over(page, SERIAL)
    watch.expected.append(("/config/plan", 400))  # nothing sent: the server plans no Undo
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
        run_over(page, SERIAL)
        control("POST", "/drop")


class Stub:
    """The Cube's settings run as the test answers it: what GET says of it,
    the plans asked, the starts and the aborts, held while holding."""

    def __init__(self, page):
        self.run = {"state": "none"}
        self.plans = []
        self.starts = []
        self.aborts = []
        self.reads = 0
        self.refuse_plans = 0
        self.refuse_starts = 0
        self.plan = None
        self.hold_starts = False
        self.held = []
        safe_route(page, f"**/api/v1/cubes/{SERIAL}/config/**", self.handle)

    def handle(self, route):
        request = route.request
        if request.url.endswith("/config/plan"):
            self.plans.append(request.post_data_json)
            if self.refuse_plans:
                self.refuse_plans -= 1
                answer(route, 503, {"error": "the store is busy", "code": "store_failed"})
            else:
                plan = self.plan(request.post_data_json) if callable(self.plan) else self.plan
                if plan is None:
                    answer(route, 400, {"error": "nothing to send", "code": "config_nothing_to_send"})
                else:
                    answer(route, 200, plan)
        elif request.method == "POST":
            self.starts.append(request.post_data_json)
            if self.hold_starts:
                self.held.append(route)
            elif self.refuse_starts:
                self.refuse_starts -= 1
                answer(route, 409, {"error": "the plan has changed", "code": "config_plan_changed"})
            else:
                self.run = {**self.run, "state": "running"}
                answer(route, 202, {"id": "stubbed", "rooms": 1})
        elif request.method == "DELETE":
            self.aborts.append(route)
        elif request.url.endswith("/config/run"):
            self.reads += 1
            answer(route, 200, self.run)
        else:
            route.fallback()


def answer(route, status, body):
    route.fulfill(status=status, content_type="application/json", body=json.dumps(body))


def stubbed_run(state, *rooms, kind="send"):
    """A run of (room, state) pairs, each thermostat's eco temperature in it."""
    return {"id": "stubbed", "kind": kind, "state": state, "by": "owner", "started": "2026-01-01T00:00:00Z", "ceiling_pct": 70,
            "budget": {"duty_cycle_pct": 3, "free_memory_slots": 50, "updated_at": "2026-01-01T00:00:00Z"},
            "rooms": [{"room_id": room["id"], "state": room_state,
                       "devices": [{"rf_address": room["devices"][0]["rf_address"], "state": room_state,
                                    "changes": [{"field": "eco_temp", "old": 17, "new": 16, "state": room_state}]}]}
                      for room, room_state in rooms]}


def copy_tab(page, room):
    return config_tab(page.locator(in_tile(room)), "copy")


@pytest.mark.parametrize("kind, states, key", (
    ("send", ("confirmed", "confirmed"), "done"),
    ("send", ("confirmed", "unconfirmed"), "sent"),
    ("send", ("failed", "sent"), "sent"),
    ("send", ("confirmed", "failed"), "ended"),
    ("undo", ("confirmed", "confirmed"), "undone"),
    ("undo", ("confirmed", "unconfirmed"), "undoSent"),
    ("undo", ("confirmed", "skipped"), "undoEnded"),
))
def test_a_run_is_finished_only_once_every_room_is_confirmed(page, case, kind, states, key):
    """The foot's line of a run that is over: its first word says no more
    than the rooms' states do."""
    run_over(page, SERIAL)
    stub = Stub(page)
    stub.run = stubbed_run("done", *zip(rooms_of_server(), states), kind=kind)
    page.evaluate("MassimoParts.pages.showView('programmes')")
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)  # not the line of the run the test before left
    line = page.locator("#programmes .house-job [role=status]")
    line.wait_for()
    said = line.inner_text()
    assert page.evaluate("(k) => t('house.head.' + k)", key) in said, said
    waits = page.evaluate("t('house.tally.unconfirmed', {n: 1})")
    assert (waits in said) == any(s in ("sent", "unconfirmed") for s in states), said


def test_the_result_stays_in_reach_and_the_focus_is_kept(page, case, watch):
    """A run over is opened from the Copy tab; after Retry and Undo the
    focus is on the run's line, after a refused Undo on Undo, after a
    lock's box on the control pressed. A plan that cannot be made is said
    and asked again; a change of a room's state plans anew."""
    run_over(page, SERIAL)
    source, one, two, three = rooms_of_server()[:4]
    stub = Stub(page)
    stub.plan = plan_of(one)
    stub.run = stubbed_run("done", (one, "sent"), (two, "partial"), (three, "skipped"))
    stub.refuse_plans = 10
    watch.expected.append(("/config/plan", 503))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    button = copy_tab(page, source).locator(".copy-result")
    button.click()
    dialog = page.locator(DIALOG)
    head = dialog.locator(".house-head").inner_text()
    assert dialog.locator(".house-result-dismiss").count() == 0, "no page's foot to put the result away from"
    assert page.evaluate("t('house.head.sent')") in head, f"sent, not finished, while a room is not confirmed: {head}"
    for word in ("unconfirmed", "partial", "skipped"):
        assert page.evaluate("(k) => t(k, {n: 1})", "house.tally." + word) in head, f"the result line names the {word} room: {head}"
    assert dialog.inner_text().count("Fake Cube") == 1, "the Cube's name once"
    ask_again = dialog.locator(".house-undo, .house-replan").last
    assert wait_until(page, f"!!document.querySelector({DIALOG!r} + ' .house-replan')", 10), dialog.inner_text()
    assert "busy" in dialog.inner_text(), "why there is no plan is said"
    stub.refuse_plans = 0
    page.evaluate("document.querySelectorAll('.house-replan').forEach((b) => b.click())")
    ask_again = dialog.locator(".house-undo")
    ask_again.wait_for()

    # a room confirmed meanwhile: planned anew, the button stays
    plans = len(stub.plans)
    stub.run = stubbed_run("done", (one, "confirmed"), (two, "partial"), (three, "skipped"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    held, last = settled(page, lambda: len(stub.plans), lambda n: n > plans, 10)
    assert held, "planned anew once a room's state changed"

    stub.refuse_starts = 1
    watch.expected.append(("/config/run?plan=stubbed", 409))
    dialog.locator(".house-undo").click()
    assert focus_awaited(page, ".house-undo"), "refused, Undo keeps the focus"
    dialog.locator(".house-undo").click()
    assert focus_awaited(page, ".house-head"), "after Undo the focus is on the run's line"

    stub.run = stubbed_run("done", (one, "unsent"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    retry = dialog.locator(".house-retry")
    retry.wait_for()
    assert retry.inner_text().startswith("Retry") or case.lang == "de", retry.inner_text()
    assert one["name"] in retry.get_attribute("aria-label"), "its name says the room"
    assert len(retry.inner_text()) < 40, "a short button: " + retry.inner_text()
    retry.click()
    assert focus_awaited(page, ".house-head"), "after Retry the focus is on the run's line"

    # running again: the lock's box, Show progress, Close: back on the control
    dialog.locator(".house-close").click()
    form = config_tab(page.locator(in_tile(one)), "temps")
    form.locator("input[name=eco_temp]").fill("17.5")
    send = form.locator("button[type=submit]")
    send.click(force=True)
    page.locator(".float.house-lock .confirm-yes").click()
    page.locator(DIALOG + " .house-close").click()
    assert focus_awaited(page, ".config-body button[type=submit]"), "the focus is back on the control pressed"
    form.locator(".form-cancel").click()


def test_nothing_sent_offers_no_undo(page, case, watch):
    """The server plans nothing to undo of a run that sent nothing: no
    button, and no word of it."""
    run_over(page, SERIAL)
    source, one = rooms_of_server()[:2]
    stub = Stub(page)
    stub.plan = lambda asked: None if asked.get("action") == "undo" else plan_of(one)
    watch.expected.append(("/config/plan", 400))
    stub.run = stubbed_run("aborted", (one, "unsent"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    copy_tab(page, source).locator(".copy-result").click()
    page.locator(DIALOG + " .house-retry").wait_for()
    held, last = settled(page, lambda: [p.get("action") for p in stub.plans], lambda got: "undo" in got, 5)
    assert held, f"the server is asked: {last}"
    assert page.locator(DIALOG + " .house-undo").count() == 0, "nothing to undo: no button"
    assert page.locator(DIALOG + " .house-replan").count() == 0, "and no error"


def test_an_aborted_retry_can_be_undone(page, case):
    """A retry aborted before it sent leaves its room not sent, though the
    first send may have arrived: Undo is offered and starts."""
    run_over(page, SERIAL)
    source, one = rooms_of_server()[:2]
    stub = Stub(page)
    stub.plan = plan_of(one)
    stub.run = stubbed_run("aborted", (one, "unsent"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    copy_tab(page, source).locator(".copy-result").click()
    page.locator(DIALOG + " .house-undo").click()
    held, last = settled(page, lambda: len(stub.starts), lambda n: n == 1, 5)
    assert held, "the Undo is started"
    assert stub.starts[0] == {"of": "stubbed", "action": "undo"}, stub.starts


def test_retry_lists_only_what_it_sends(page, case, watch):
    """The values above Retry are its plan's, under each device where they
    differ; a room with nothing to send shows neither."""
    run_over(page, SERIAL)
    source, one, two = rooms_of_server()[:3]
    stub = Stub(page)
    rf = next(d["rf_address"] for d in one["devices"] if d["type"].startswith("radiator"))
    sent = plan_of(one)
    sent["rooms"][0]["devices"] = [{"rf_address": rf, "changes": [{"field": "eco_temp", "old": 17, "new": 16}]},
                                   {"rf_address": "0a0999", "changes": [{"field": "eco_temp", "old": 17, "new": 14}]}]
    stub.plan = lambda asked: sent if asked.get("room_id") == one["id"] else None
    watch.expected.append(("/config/plan", 400))
    stub.run = stubbed_run("done", (one, "failed"), (two, "skipped"))
    stub.run["rooms"][0]["devices"][0]["changes"] += [{"field": f, "old": 1, "new": 2, "state": "confirmed"}
                                                      for f in ("comfort_temp", "min_temp", "max_temp", "window_open_temp", "temp_offset")]
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    copy_tab(page, source).locator(".copy-result").click()
    dialog = page.locator(DIALOG)
    row = dialog.locator(f".house-rooms > li[data-room='{one['id']}']")
    row.locator(".house-retry").wait_for()
    assert row.locator(".house-changes li").count() == 2, "what the plan sends, once per device: " + row.inner_text()
    assert row.locator(".house-values").count() == 0, "two lines are not folded"
    assert row.locator("h6").count() == 2, "the devices named where their values differ: " + row.inner_text()
    held, last = settled(page, lambda: len(stub.plans), lambda n: n >= 3, 5)
    assert held, f"each room's retry and the undo are planned: {last}"
    left = dialog.locator(f".house-rooms > li[data-room='{two['id']}']")
    assert left.locator(".house-changes, .house-retry").count() == 0, "nothing to send: " + left.inner_text()


def test_a_retry_answered_late_is_read_again(page, case):
    """A read answered while the Retry's start is on its way knows the run
    as it was; the run keeps its id, so it is read once more."""
    run_over(page, SERIAL)
    source, one = rooms_of_server()[:2]
    stub = Stub(page)
    stub.plan = plan_of(one)
    stub.run = stubbed_run("done", (one, "failed"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    copy_tab(page, source).locator(".copy-result").click()
    stub.hold_starts = True
    page.locator(DIALOG + " .house-retry").click()
    held, _ = settled(page, lambda: len(stub.held), lambda n: n == 1, 5)
    assert held, "the start is on its way"
    reads = stub.reads
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    held, _ = settled(page, lambda: stub.reads, lambda n: n > reads, 5)
    assert held, "a read meanwhile"
    wait_until(page, "false", 1)  # its answer is taken
    stub.run = {**stub.run, "state": "running"}
    reads = stub.reads
    answer(stub.held[0], 202, {"id": "stubbed", "rooms": 1})
    held, last = settled(page, lambda: stub.reads, lambda n: n > reads, 5)
    assert held, f"read again once the start is answered: {last - reads} reads"
    page.locator(DIALOG + " .house-abort").wait_for()


@pytest.mark.parametrize("lang, until", [("fr", "jusqu’à 06:30"), ("it", "fino alle 06:30")])
def test_a_days_times_read_as_times(page, case, lang, until):
    run_over(page, SERIAL)
    source, one = rooms_of_server()[:2]
    stub = Stub(page)
    stub.plan = plan_of(one)
    stub.plan["rooms"][0]["devices"][0]["changes"] = [{"field": "program.monday", "old": [{"temp": 17, "until": "24:00"}],
                                                       "new": [{"temp": 12, "until": "06:30"}, {"temp": 17, "until": "24:00"}]}]
    form = choose_copy(page, source, (one,))
    page.evaluate("(l) => setLanguage(l)", lang)
    try:
        form.locator("button[type=submit]").click()
        line = page.locator(DIALOG + " .house-days .house-new")
        line.wait_for()
        assert until in line.inner_text(), line.inner_text()
    finally:
        page.evaluate("(l) => setLanguage(l)", case.lang)


def test_a_lost_week_programme_is_named_by_its_days(page, case):
    """A device that loses a programme of its own: the notice names the
    days, their times are in the changes below."""
    run_over(page, SERIAL)
    source, one = rooms_of_server()[:2]
    stub = Stub(page)
    stub.plan = plan_of(one)
    own = [{"temp": 5, "until": "03:45"}, {"temp": 6, "until": "24:00"}]
    days = ("monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday")
    stub.plan["rooms"][0]["devices"][0]["changes"] = [{"field": "program." + d, "old": own, "new": [{"temp": 17, "until": "24:00"}]}
                                                      for d in days]
    choose_copy(page, source, (one,)).locator("button[type=submit]").click()
    notice = page.locator(DIALOG + " .house-loses")
    notice.wait_for()
    short = page.evaluate("[t('dayShort.monday'), t('dayShort.sunday')]")
    assert "–".join(short) in notice.inner_text() and "03:45" not in notice.inner_text(), notice.inner_text()


def test_a_late_abort_answer_does_not_bring_the_lock_back(page, case, watch):
    run_over(page, SERIAL)
    watch.expected.append(("/config/plan", 400))  # the Undo asked of the ended run: nothing to send
    source, one = rooms_of_server()[:2]
    stub = Stub(page)
    stub.run = stubbed_run("running", (one, "sending"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    copy_tab(page, source).locator(".copy-result").click()
    page.locator(DIALOG + " .house-abort").click()
    page.locator(".float.confirm-box .confirm-yes").click()
    held, _ = settled(page, lambda: len(stub.aborts), lambda n: n == 1, 5)
    assert held, "the abort is on its way"
    late = stub.run
    stub.run = stubbed_run("aborted", (one, "unsent"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    ended = f"!document.querySelector({DIALOG!r} + ' .house-abort') && !!document.querySelector({DIALOG!r} + ' .flag.warn')"
    assert wait_until(page, ended, 5), "the run read as aborted"
    reads = stub.reads
    answer(stub.aborts[0], 200, late)  # says running still
    held, _ = settled(page, lambda: stub.reads, lambda n: n > reads, 5)
    assert held, "read once more after the abort"
    assert page.evaluate(ended.join(("!!(", ")"))), page.locator(DIALOG).inner_text()


def test_the_review_reads_as_a_list(page, case):
    """Days that change alike are joined, a day's times carry no arrow, the
    present and the new programme are named, a room of one thermostat names
    none, and Send stays in view."""
    run_over(page, SERIAL)
    source, one = rooms_of_server()[:2]
    stub = Stub(page)
    days = [f"program.{d}" for d in ("monday", "tuesday", "wednesday", "thursday", "friday")]
    old = [{"temp": 17, "until": "06:30"}, {"temp": 21, "until": "24:00"}]
    new = [{"temp": 12, "until": "18:20"}, {"temp": 17, "until": "24:00"}]
    stub.plan = plan_of(one)
    stub.plan["rooms"][0]["devices"][0]["changes"] = [{"field": "eco_temp", "old": 15, "new": 15.5}] + [{"field": f, "old": old, "new": new} for f in days]
    page.set_viewport_size({"width": page.viewport_size["width"], "height": 420})
    choose_copy(page, source, (one,)).locator("button[type=submit]").click()
    dialog = page.locator(DIALOG)
    dialog.locator(".house-days").wait_for()
    assert dialog.locator(".house-days").count() == 1, "five days in one"
    short = page.evaluate("[t('dayShort.monday'), t('dayShort.friday')]")
    assert dialog.locator(".house-day-names").inner_text() == "–".join(short)
    assert "→" not in dialog.locator(".house-days").inner_text(), "no arrow in a day's times"
    for key, points in (("house.now", old), ("house.new", new)):
        word = page.evaluate("(k) => t(k, {value: ''})", key).strip()
        line = dialog.locator(".house-days ." + key.replace(".", "-")).inner_text()
        assert line.startswith(word) and points[0]["until"] in line, line
    assert dialog.locator(".house-device h6").count() == 0, "one thermostat: no name over its changes"
    foot = dialog.locator(".house-send").bounding_box()
    assert foot["y"] + foot["height"] <= 420, f"Send in view without scrolling: {foot}"
    dialog.locator(".house-cancel").click()


def test_the_copy_to_a_room_of_wall_thermostats_and_an_unknown_budget(page, case):
    def unreported(route):
        got = route.fetch().json()
        for cube in got:
            cube["budget"] = {**(cube.get("budget") or {}), "updated_at": "0001-01-01T00:00:00Z"}
        route.fulfill(status=200, content_type="application/json", body=json.dumps(got))

    safe_route(page, "**/api/v1/cubes", unreported)
    stub = Stub(page)  # no run, whose budget would be a report
    page.reload()
    page.locator("#rooms .room").first.wait_for()
    run_over(page, SERIAL)
    source, one = rooms_of_server()[:2]
    stub.plan = plan_of(one)
    page.evaluate("(id) => { const r = state.rooms.find((x) => x.id === id);"
                  " r.devices = [{...r.devices[0], type: 'wall_thermostat'}]; }", one["id"])
    form = choose_copy(page, source, (one,))
    form.locator(".choices").nth(1).locator(".switch").nth(2).click()  # the radiator settings too
    form.locator("button[type=submit]").click()
    dialog = page.locator(DIALOG)
    dialog.locator(".house-cost").wait_for()
    sent = stub.plans[0]["changes"][0]["set"]
    assert {"boost_minutes", "boost_valve_pct"} <= sent.keys(), f"a WT takes the boost: {sent}"
    assert not {"window_open_minutes", "max_valve_pct", "decalc_day"} & sent.keys(), sent
    budget = dialog.locator(".budget-words").inner_text()
    assert budget.startswith(page.evaluate("t('house.budget.unknown')")), f"an unknown budget is not 0 %: {budget}"
    dialog.locator(".house-cancel").click()


def test_review_is_off_with_a_reason_where_nothing_is_stored(page, case):
    run_over(page, SERIAL)
    source, one = rooms_of_server()[:2]

    def empty(route):
        got = route.fetch().json()
        for name, value in got.items():
            if isinstance(value, (int, float)) and name != "id":
                got[name] = None
        answer(route, 200, got)

    safe_route(page, f"**/api/v1/cubes/{SERIAL}/rooms/{source['id']}/config", empty)
    form = config_tab(page.locator(in_tile(source)), "copy")
    form.locator(".choices").first.locator(".choices-list .switch").filter(has_text=one["name"]).first.click()
    what = form.locator(".choices").nth(1).locator("input[type=checkbox]")
    for i in (1, 2):
        if what.nth(i).is_checked():
            what.nth(i).locator("xpath=..").click()
    form.locator(".copy-nothing").wait_for()
    assert form.locator("button[type=submit]").is_disabled(), "Review… is off"


def test_a_held_cube_holds_the_key_lock_and_the_configuration_again(page, case):
    run_over(page, SERIAL)
    first = first_thermostat_room(page)["id"]
    one = next(r for r in rooms_of_server() if r["id"] == first)
    stub = Stub(page)
    stub.run = stubbed_run("running", (one, "sending"))
    preview = {"plan": "stubbed", "cost_pct": 1, "notes": [], "steps": [], "warnings": []}
    safe_route(page, "**/repair/config*", lambda route: answer(route, 200, preview))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    tile = page.locator(in_tile(one))
    tile.locator(".tile-info").click()
    row = tile.locator(".devices .device:not(.virtual)").filter(has=page.locator(".device-lock")).first
    row.locator(".device-menu-sum").click()
    lock = row.locator(".device-lock")
    assert wait_until(page, "!!document.querySelector('.device-lock[aria-disabled=true]')", 10), "the key lock is held"
    lock.click(force=True)
    page.locator(".float.house-lock").wait_for()
    page.locator(".float.house-lock .confirm-no").click()
    choose_dots(row, ".repair-open")
    again = row.locator("[data-repair=config] .repair-run")
    again.wait_for()
    assert again.get_attribute("aria-disabled") == "true", "Send configuration again is held"
    again.click(force=True)
    page.locator(".float.house-lock").wait_for()
    assert page.locator(".float.confirm-box .confirm-text").count() == 1, "the hold alone, no question"


def test_the_tabs_choices_are_their_users(page, case):
    """The selection kept in the tab is dropped for another user, and at a
    sign-out."""
    run_over(page, SERIAL)
    kept = "sessionStorage.getItem('massimo.house.selection')"
    choice = {"serial": SERIAL, "room": 1, "rf": "0a0101", "field": "eco_temp", "value": 15}
    user = page.evaluate("state.me.user.name")

    def kept_for(owner):
        page.evaluate("(v) => sessionStorage.setItem('massimo.house.selection', JSON.stringify(v))", {"user": owner, "choices": [choice]})
        page.reload()
        page.locator("#rooms .room").first.wait_for()

    kept_for(user)
    assert wait_until(page, f"!!{kept}", 5), "one's own stay"
    kept_for("someone-else")
    assert wait_until(page, f"!{kept}", 10), "another's are dropped"
    kept_for(user)
    page.evaluate("MassimoParts.signedOut()")
    assert page.evaluate(f"!{kept}"), "a sign-out drops them"


def test_the_page_behind_the_result_does_not_scroll(page, case):
    """A wheel over the dialog, at its end too, and over the dim beside it
    leaves the page where it is; what is sticky keeps its place, and closed,
    the page scrolls again. The browser's own pull to refresh is off
    meanwhile: no headless browser has one, so the rule is read."""
    run_over(page, SERIAL)
    stub = Stub(page)
    stub.plan = plan_of(rooms_of_server()[0])
    stub.run = stubbed_run("done", *((room, "unconfirmed") for room in rooms_of_server()[:4]))
    page.evaluate("MassimoParts.pages.showView('programmes')")
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    show = page.locator("#programmes .house-job .house-show")
    show.wait_for()
    # as tall as a house of many rooms makes it
    page.evaluate("document.querySelector('#programmes').style.minHeight = '300vh'; window.scrollTo(0, 200)")
    pull = "[document.documentElement, document.body].map((e) => getComputedStyle(e).overscrollBehaviorY)"
    assert page.evaluate(pull) == ["auto", "auto"]
    show.click()
    dialog = page.locator(DIALOG)
    dialog.locator(".house-close").wait_for()
    assert page.evaluate(pull) == ["none", "none"]
    where = page.evaluate("[window.scrollY, document.querySelector('.top').getBoundingClientRect().top]")
    box = dialog.bounding_box()
    for x, y in ((box["x"] + box["width"] / 2, box["y"] + box["height"] / 2), (3, 3)):
        page.mouse.move(x, y)
        for delta in (2000, 2000, -4000, 2000):
            page.mouse.wheel(0, delta)
            page.evaluate("new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))")
    assert page.evaluate("[window.scrollY, document.querySelector('.top').getBoundingClientRect().top]") == where, "the page held still"
    dialog.locator(".house-close").click()
    before = page.evaluate("window.scrollY")
    page.mouse.move(150, 300)
    page.mouse.wheel(0, 150)
    assert wait_until(page, f"window.scrollY !== {before}", 5), "closed, it scrolls again"
    assert page.evaluate(pull) == ["auto", "auto"]


def test_retry_sends_every_room_not_confirmed_at_once(page, case):
    """One button for all of a Cube's rooms that can be retried, none where
    there is one alone."""
    run_over(page, SERIAL)
    source, one, two, three = rooms_of_server()[:4]
    stub = Stub(page)
    stub.plan = plan_of(one)
    stub.run = stubbed_run("done", (one, "unconfirmed"), (two, "failed"), (three, "confirmed"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    copy_tab(page, source).locator(".copy-result").click()
    dialog = page.locator(DIALOG)
    button = dialog.locator(".house-retry-all")
    button.wait_for()
    assert " 2 " in " " + button.inner_text(), button.inner_text()
    assert {"of": "stubbed", "action": "retry"} in stub.plans, f"planned for all rooms: {stub.plans}"
    button.click()
    assert focus_awaited(page, ".house-head"), "the focus is on the run's line"
    stub.run = stubbed_run("done", (one, "unconfirmed"), (three, "confirmed"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    button.wait_for(state="detached")
    dialog.locator(".house-retry").wait_for()


def test_a_stuck_cube_is_said_and_rebooted(page, case):
    """The review says that the Cube may send nothing on and offers its
    reboot, which asks first with the radiograms it drops; a run that waits
    for it says so and offers it too."""
    run_over(page, SERIAL)
    asked = []

    def reboot(route):
        asked.append(route.request.post_data_json)
        answer(route, 202, {"sent": True, "answered": True, "status": 0})

    safe_route(page, f"**/api/v1/cubes/{SERIAL}/reboot", reboot)
    source, one = rooms_of_server()[:2]
    stub = Stub(page)
    stub.plan = {**plan_of(one), "duty_cycle_pct": 0, "stuck": {"held_slots": 32, "max_slots": 50}}
    form = choose_copy(page, source, (one,))
    form.locator("button[type=submit]").click()
    dialog = page.locator(DIALOG)
    notice = dialog.locator(".house-stuck")
    notice.wait_for()
    assert "32" in notice.inner_text(), notice.inner_text()
    assert dialog.evaluate("(d) => d.scrollWidth <= d.clientWidth"), "the dialog does not scroll sideways"
    notice.locator(".house-reboot").click()
    box = page.locator(".float.confirm-box")
    box.wait_for()
    assert not asked, "it asks first"
    assert "32" in box.inner_text(), f"what the reboot drops: {box.inner_text()}"
    box.locator(".confirm-yes").click()
    assert wait_until(page, "!document.querySelector('.house-stuck .house-reboot')", 10), notice.inner_text()
    assert asked == [{"pending": 32}], asked
    assert dialog.locator(".house-send").get_attribute("aria-disabled") != "true", "it can be sent all the same"
    dialog.locator(".house-cancel").click()

    stub.run = {**stubbed_run("waiting", (one, "waiting")), "why": "stuck"}
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    copy_tab(page, source).locator(".copy-result").click()
    dialog.locator(".house-stuck .house-reboot").wait_for()
    stub.run = stubbed_run("running", (one, "sending"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    dialog.locator(".house-stuck").wait_for(state="detached")
