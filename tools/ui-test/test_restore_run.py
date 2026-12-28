# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A Cube's restore as it goes and as it went, in Backup and restore (AP
HouseSettings, Block 8): what is said before the start, a restore that waits
for the radio budget, its progress closed and opened again, after a reload
and in another user's page, Abort, Retry and the backup from before; a user
without restore; a move that failed. The restores that wait, are aborted
and are retried run on the server against the fake Cube, its radio budget
set through its control; the others are stubbed."""
import json
import time
import urllib.request

import pytest

from conftest import CONTROL, TOKEN, api_call, api_open
from helpers import (frames, open_fold, own_page, released, remove_user, safe_route, scaled_ms, scroll_width, settled, show_view, sign_in, stub_me, wait_held,
                     wait_until)

SERIAL = "KEQ0000100"
BOX = "#cube-backup .backup-box"
PLAN = BOX + " .restore-plan"
RUN = BOX + " .restore-run"
CLOSED = BOX + " .restore-closed"
RESTORE_URL = f"**/cubes/{SERIAL}/restore"
SECOND = "KEQ0000200"
FOLD = f"#backups-cubes > .backup-fold[data-serial='{SERIAL}']"


def control(method, path, body=None):
    req = urllib.request.Request(CONTROL.rstrip("/") + path, data=None if body is None else json.dumps(body).encode(), method=method)
    with api_open(req) as resp:
        assert resp.status == 204, f"the fake Cube's {method} {path}: {resp.status}"


def cube_entry():
    return next(c for c in api_call("GET", "api/v1/cubes") if c["serial"] == SERIAL)


def budget_of(page, pct):
    """The fake Cube reports pct of its radio budget used, and the server,
    connected to it again, has read that."""
    control("PUT", "/duty", {"duty": pct})
    control("POST", "/drop")

    def read(entry):
        return (entry.get("connected") and (entry.get("budget") or {}).get("duty_cycle_pct") == pct
                and (entry.get("link") or {}).get("state") == "connected")
    held, last = settled(page, cube_entry, read, 30)
    assert held, f"the server reads {pct} % used: {last}"


def wait_out_restore(page):
    """Waits until the restore is over. The server counts against the ceiling
    what was sent within two minutes before the Cube's greeting, also by an
    earlier case's restore: where it waits for that, the connection is dropped
    now and then, so that a later greeting leaves those sends behind."""
    dropped = [time.monotonic()]

    def look():
        r = restore_of_server()
        if r.get("waiting") == "budget" and time.monotonic() - dropped[0] > 20:
            control("POST", "/drop")
            dropped[0] = time.monotonic()
        return r
    held, last = settled(page, look, lambda r: r["state"] != "running", 240)
    assert held, f"the restore is over: {last}"


def restore_of_server():
    return api_call("GET", f"api/v1/cubes/{SERIAL}/restore")


def over(page):
    """No restore goes: one left running by a failed test is aborted."""
    if restore_of_server().get("state") == "running":
        api_call("DELETE", f"api/v1/cubes/{SERIAL}/restore")
    held, last = settled(page, restore_of_server, lambda r: r.get("state") != "running", 30)
    assert held, f"the restore over: {last}"


def changed_backup():
    """The Cube's backup with one thermostat in another room and another's
    eco temperature changed, as a file to restore; the moved one's name."""
    f = api_call("GET", f"api/v1/cubes/{SERIAL}/backup?format=json")
    rts = [d for d in f["devices"] if d.get("thermostat") and d.get("room_id")]
    moved = rts[0]
    other = next(d for d in rts if d["room_id"] != moved["room_id"])
    moved["room_id"] = other["room_id"]
    other["thermostat"]["eco_temp"] = 16.5 if other["thermostat"]["eco_temp"] != 16.5 else 15.5
    return f, moved["name"]


def upload(page, f):
    page.locator(BOX + " input[type=file]").set_input_files(files=[{"name": "changed.json", "mimeType": "application/json", "buffer": json.dumps(f).encode()}])
    page.locator(PLAN).wait_for(timeout=scaled_ms(20))


def send(page):
    page.locator(PLAN + " .restore-actions button.primary").click()
    page.locator(PLAN + " .confirm-yes").click()


def text_is(page, sel, key, params=None, seconds=15):
    want = page.evaluate("(a) => t(a[0], a[1])", [key, params or {}])
    return wait_until(page, f"document.querySelector({json.dumps(sel)})?.textContent.trim() === {json.dumps(want)}", seconds)


def fits(page, case):
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def second_page(new_context, guard, watch, after_pages):
    """Another user's page, a manager's, on Cube settings."""
    name = "restorer"
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": "manager", "password": "blue-window-42-cat"})
    after_pages(lambda: remove_user(name))
    page = own_page(new_context, guard, watch, token=False, ready="card")
    sign_in(page, name, "blue-window-42-cat")
    show_view(page, "cube")
    return page


@pytest.mark.skipif(not (CONTROL and TOKEN), reason="no control of the fake Cube")
def test_a_restore_waits_is_aborted_retried_and_undone(page, case, new_context, watch, guard, after_pages):
    over(page)
    f, moved = changed_backup()
    budget_of(page, 80)
    try:
        show_view(page, "cube")
        upload(page, f)
        plan = page.locator(PLAN)
        assert plan.locator(".restore-waits").inner_text() == page.evaluate("t('restore.waits')"), "said to wait"
        assert plan.locator(".restore-locks").inner_text() == page.evaluate("t('restore.locks')"), "said what is locked"
        cost = plan.locator(".restore-cost").inner_text()
        assert "80" in cost and "70" in cost, f"the budget now and the ceiling: {cost}"
        fits(page, case)
        assert page.locator(PLAN).evaluate("(p) => !!(p.compareDocumentPosition(p.closest('.backup-box').querySelector('.backups-list'))"
                                           " & Node.DOCUMENT_POSITION_FOLLOWING)"), "the plan above the list of backups"
        assert wait_until(page, f"document.activeElement === document.querySelector('{PLAN} .restore-title')", 5), "the plan's title has the focus"
        send(page)
        page.locator(RUN).wait_for(timeout=scaled_ms(20))
        assert wait_until(page, f"document.activeElement === document.querySelector('{RUN} .restore-title')", 5), "the title has the focus"
        assert text_is(page, RUN + " .restore-status", "restore.wait.budget"), "waiting for the budget said"
        run = page.locator(RUN)
        assert page.evaluate("t('restore.state.waiting')") in run.locator(".restore-title").inner_text(), "the state in words"
        assert run.locator(".restore-all li .flag").first.inner_text() == page.evaluate("t('restore.step.waiting')"), "each step's state in words"
        assert "80" in run.locator(".restore-budget").inner_text() and "70" in run.locator(".restore-budget").inner_text(), "budget and ceiling"
        assert page.evaluate("(a) => t('restore.startedBy', a).split(' {')[0]", {}).split()[0] in run.locator(".restore-by").inner_text(), "who and when"
        assert page.locator(BOX + " .restore-file").is_disabled(), "no second restore"
        fits(page, case)

        run.locator(".restore-close").click()
        page.locator(CLOSED).wait_for()
        assert page.locator(RUN).count() == 0, "closed"
        assert wait_until(page, f"document.activeElement === document.querySelector('{CLOSED} .restore-open')", 5), "Show has the focus"
        assert page.locator(BOX + " .restore-file").is_disabled(), "still off while closed"
        page.locator(CLOSED + " .restore-open").press("Enter")
        page.locator(RUN).wait_for()

        page.reload()  # on Cube settings again, where the address says so
        page.locator(RUN).wait_for(timeout=scaled_ms(20))
        assert text_is(page, RUN + " .restore-status", "restore.wait.budget"), "after a reload"

        other = second_page(new_context, guard, watch, after_pages)
        other.locator(RUN).wait_for(timeout=scaled_ms(20))
        assert text_is(other, RUN + " .restore-status", "restore.wait.budget"), "another user's view"

        page.locator(RUN + " .restore-abort").click()
        asked = page.locator(RUN + " .confirm-box")
        asked.wait_for()
        assert page.evaluate("t('restore.abortAsk')") in asked.inner_text(), "it says what stays"
        page.keyboard.press("Escape")
        asked.wait_for(state="detached")
        assert restore_of_server()["state"] == "running", "not aborted without a yes"
        page.locator(RUN + " .restore-abort").click()
        asked.locator(".confirm-yes").click()
        assert text_is(page, RUN + " .restore-status", "restore.end.aborted"), "aborted said"
        assert restore_of_server()["code"] == "restore_aborted"
        assert wait_until(page, f"document.activeElement === document.querySelector('{RUN} .restore-title')", 5), "Abort gone, the title has the focus"
        assert wait_until(page, f"(document.querySelector('{RUN} .restore-misplaced')?.textContent || '').includes({json.dumps(moved)})", 15), \
            "the device not in its planned room named"
        assert page.locator(RUN + " .restore-rest li").count() > 0, "the steps not sent"
        assert page.locator(RUN + " .restore-abort").count() == 0
        assert page.locator(BOX + " .restore-file").is_enabled(), "a restore can be planned again"
        fits(page, case)
        # the other user sees the end without a reload
        assert text_is(other, RUN + " .restore-status", "restore.end.aborted", seconds=20), "the other page follows"

        budget_of(page, 0)
        page.locator(RUN + " .restore-retry").click()
        wait_out_restore(page)
        assert text_is(page, RUN + " .restore-status", "restore.end.done", seconds=30), f"retried to the end: {restore_of_server()}"
        assert page.locator(RUN + " .restore-misplaced").count() == 0 and page.locator(RUN + " .restore-retry").count() == 0
        fits(page, case)

        before = restore_of_server()["before_backup_id"]
        with page.expect_request(f"**/restore/plan?backup={before}"):
            page.locator(RUN + " .restore-before").click()
        page.locator(PLAN).wait_for(timeout=scaled_ms(20))
        assert page.locator(PLAN + " .restore-title").inner_text() == page.evaluate("t('restore.planBefore')"), "the plan of the backup from before"
        page.locator(PLAN + " .restore-actions button").first.click()
        page.locator(RUN).wait_for()
    finally:
        over(page)
        budget_of(page, 0)
    show_view(page, "tiles")


def stubbed(state="failed", **more):
    """A restore as GET …/restore says it, with a failed move of a device to
    a room it is not in."""
    devices = api_call("GET", f"api/v1/cubes/{SERIAL}/devices")
    d = next(d for d in devices if d["type"] == "radiator_thermostat" and d.get("room_id"))
    room = d["room_id"] + 1
    answer = {"id": "stub-1", "state": state, "started": "2026-12-28T10:00:00Z", "by": "anna", "before_backup_id": 1, "ceiling_pct": 70,
              "budget": {"duty_cycle_pct": 12, "free_memory_slots": 50, "updated_at": "2026-12-28T10:00:00Z"},
              "steps": [{"what": d["rf_address"] + " move", "kind": "move", "radio": True, "device": d["rf_address"], "room": room, "state": "failed",
                         "result": {"ok": False, "code": "restore_move_failed", "error": "move failed",
                                    "params": {"device": d["rf_address"], "from": d["room_id"], "room": room}}},
                        {"what": d["rf_address"] + " settings", "kind": "device", "radio": True, "device": d["rf_address"], "room": room, "state": "skipped",
                         "why": "move_failed"}]}
    if state == "failed":
        answer.update(code="restore_move_failed", error="move failed", params={"device": d["rf_address"], "from": d["room_id"], "room": room})
    answer.update(more)
    return answer, d


def serve_restore(page, answers):
    """GET …/restore answered with answers[0], which the test may replace."""
    def answer(route):
        if route.request.method != "GET":
            route.fallback()
            return
        route.fulfill(status=200, content_type="application/json", body=json.dumps(answers[0]))
    safe_route(page, RESTORE_URL, answer)


def test_a_failed_move_is_named(page, case):
    answer, d = stubbed()
    serve_restore(page, [answer])
    try:
        show_view(page, "cube")
        # over when first seen: one line, opened by its button
        page.locator(CLOSED + " .restore-open").click()
        run = page.locator(RUN)
        assert wait_until(page, f"(document.querySelector('{RUN} .restore-misplaced')?.textContent || '').includes({json.dumps(d['name'])})", 15), \
            "the device not in its planned room"
        assert d["rf_address"] in run.locator(".restore-rest li").first.inner_text()
        assert run.locator(".restore-settings li").count() == 1 and d["rf_address"] + " settings" in run.locator(".restore-settings li").inner_text(), \
            "the settings not sent, apart"
        assert run.locator(".restore-noroom").count() == 0, "no device in no room"
        assert page.evaluate("t('restore.stepWhy.move_failed')") in run.locator(".restore-rest li").nth(1).inner_text(), "why the settings were not sent"
        assert page.evaluate("t('restore.step.failed')") in run.locator(".restore-rest li").first.inner_text()
        assert run.locator(".restore-retry").count() == 1 and run.locator(".restore-before").count() == 1
        fits(page, case)
    finally:
        page.unroute(RESTORE_URL)
    show_view(page, "tiles")


@pytest.mark.parametrize("state", ["running", "failed"])
def test_without_restore_no_button_acts(page, case, state):
    """A user with backup and without restore sees the restore, in
    Maintenance's Cube backups, and no Abort, Retry or backup from before."""
    answer, _ = stubbed(state, **({"waiting": "budget"} if state == "running" else {}))
    serve_restore(page, [answer])
    try:
        stub_me(page, ["read", "backup"])
        show_view(page, "maint")
        open_fold(page, FOLD)
        if state == "failed":
            page.locator(FOLD + " .restore-open").click()
        run = FOLD + " .restore-run"
        page.locator(run).wait_for()
        frames(page)
        assert page.locator(f"{run} .restore-abort, {run} .restore-retry, {run} .restore-before").count() == 0
        assert page.locator(run + " .restore-close").count() == 1
    finally:
        page.unroute("**/api/v1/me")
        page.unroute(RESTORE_URL)
    show_view(page, "tiles")


def test_an_older_answer_draws_nothing(page, case):
    """A read of the restore answered after a newer one is dropped."""
    answer, _ = stubbed("running")
    done, _ = stubbed()
    held = []

    def hold_first(route):
        if not held:
            held.append(route)
            return
        route.fulfill(status=200, content_type="application/json", body=json.dumps(done))
    safe_route(page, RESTORE_URL, hold_first)
    try:
        show_view(page, "cube")
        assert wait_held(page, held), "the first read held"
        page.evaluate("MassimoParts.backups.resynced()")  # read again while the first read is held
        page.locator(CLOSED).wait_for(timeout=scaled_ms(10))
        released(page, held[0], status=200, content_type="application/json", body=json.dumps(answer))
        frames(page)
        assert page.locator(RUN).count() == 0 and page.locator(CLOSED).count() == 1, "the older answer is not drawn"
        assert page.locator(BOX + " .restore-file").is_enabled()
    finally:
        page.unroute(RESTORE_URL)
    show_view(page, "tiles")


def test_a_device_in_no_room_stands_above_all(page, case):
    """A move that left its device in no room is named first, marked, also
    while the restore is closed; an abort that the code says as a parted
    move is said as both."""
    answer, d = stubbed(why="aborted")
    answer["steps"][0]["no_room"] = True
    serve_restore(page, [answer])
    try:
        show_view(page, "cube")
        line = page.locator(BOX + " .restore-noroom")
        want = page.evaluate("(n) => t('restore.noRoom', { device: n })", d["name"])
        line.wait_for(timeout=scaled_ms(15))
        assert wait_until(page, f"document.querySelector('{BOX} .restore-noroom').textContent.trim() === {json.dumps(want)}", 10), "the device named"
        assert page.locator(CLOSED).count() == 1, "while closed"
        assert line.locator(".mark-sign, svg").count() > 0, "marked, not by colour alone"
        page.locator(CLOSED + " .restore-open").click()
        run = page.locator(RUN)
        assert run.locator(".restore-title + .restore-noroom").count() == 1, "first under the title"
        status = run.locator(".restore-status").inner_text()
        moved = page.evaluate("(a) => refusalText({ code: 'restore_move_failed', params: a[1] }, a[0], '')", [SERIAL, answer["params"]])
        assert page.evaluate("t('restore.end.aborted')") in status and moved[0].upper() + moved[1:] in status, f"aborted, and the move's words: {status}"
        assert run.locator(".restore-misplaced").count() == 0, "said once, as in no room"
        fits(page, case)
    finally:
        page.unroute(RESTORE_URL)
    show_view(page, "tiles")


def test_the_budget_counted_is_said(page, case):
    """Waiting for the budget beside a figure of 0 %: the figure the restore
    counts with is said."""
    answer, _ = stubbed("running", waiting="budget", counted_pct=68,
                        budget={"duty_cycle_pct": 0, "free_memory_slots": 50, "updated_at": "2026-12-28T10:00:00Z"})
    serve_restore(page, [answer])
    try:
        show_view(page, "cube")
        page.locator(RUN).wait_for(timeout=scaled_ms(15))
        assert text_is(page, RUN + " .restore-budget", "restore.budgetCounted", {"counted": 68, "now": "0", "ceiling": 70}), "the counted figure"
        fits(page, case)
    finally:
        page.unroute(RESTORE_URL)
    show_view(page, "tiles")


@pytest.mark.parametrize("why, said", [("idle", "restore.why.cube"), ("away", "restore.why.away")])
def test_an_interrupted_restore_says_why(page, case, why, said):
    answer, _ = stubbed(code="restore_interrupted", error="interrupted", params={}, why=why)
    serve_restore(page, [answer])
    asked = []
    page.on("request", lambda r: asked.append(r.url))
    try:
        show_view(page, "cube")
        page.locator(CLOSED + " .restore-open").click()
        want = page.evaluate("(k) => t('restore.end.interrupted') + ' ' + t(k)", said)
        assert wait_until(page, f"document.querySelector('{RUN} .restore-status')?.textContent.trim() === {json.dumps(want)}", 10), "why it ended"
        assert page.evaluate("t('restore.state.interrupted')") in page.locator(RUN + " .restore-title").inner_text()
        assert not any("/config/run" in url for url in asked), "one request says it"
    finally:
        page.unroute(RESTORE_URL)
    show_view(page, "tiles")


@pytest.mark.parametrize("what", ["retry", "abort"])
def test_a_refused_retry_or_abort_is_said(page, case, watch, what):
    answer, _ = stubbed() if what == "retry" else stubbed("running", waiting="budget")
    refused = []

    def refuse(route):
        if route.request.method == "GET":
            route.fulfill(status=200, content_type="application/json", body=json.dumps(answer))
            return
        refused.append(route.request.method)
        route.fulfill(status=409, content_type="application/json", body=json.dumps({"error": "running", "code": "config_run_running"}))
    watch.expected.append(("/restore?retry=stub-1" if what == "retry" else f"/cubes/{SERIAL}/restore", 409))  # the refusal is the test's
    pattern = f"**/cubes/{SERIAL}/restore*"
    safe_route(page, pattern, refuse)
    try:
        show_view(page, "cube")
        if what == "retry":
            page.locator(CLOSED + " .restore-open").click()
            page.locator(RUN + " .restore-retry").click()
        else:
            page.locator(RUN + " .restore-abort").click()
            page.locator(RUN + " .confirm-yes").click()
        key = "restore.refused" if what == "retry" else "restore.abortFailed"
        want = page.evaluate("(k) => t(k, { error: t('err.config_run_running') })", key)
        assert wait_until(page, f"document.querySelector('{BOX} .restore-msg')?.textContent.includes({json.dumps(want)})", 10), "said by the restore"
        assert refused == ["POST" if what == "retry" else "DELETE"]
        button = RUN + (" .restore-retry" if what == "retry" else " .restore-abort")
        assert wait_until(page, f"document.querySelector('{button}')?.disabled === false", 10), "it can be tried again"
        fits(page, case)
    finally:
        page.unroute(pattern)
    show_view(page, "tiles")


def test_another_cube_shows_nothing_of_this_ones_restore(page, case, after_pages):
    """The chosen Cube changed while its restore is shown: the other's box
    has none of it, also where an answer for the first comes late."""
    answer, _ = stubbed("running", waiting="budget")
    held = []

    def serve(route):
        if held:
            held.append(route)
            return
        route.fulfill(status=200, content_type="application/json", body=json.dumps(answer))
    safe_route(page, RESTORE_URL, serve)
    api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
    after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + SECOND))
    try:
        show_view(page, "cube")
        page.locator(RUN).wait_for(timeout=scaled_ms(15))
        held.append(None)  # from here on the first Cube's reads are held
        page.evaluate("MassimoParts.backups.resynced()")
        assert wait_held(page, held, n=2), "a read of the first Cube on its way"
        page.evaluate("loadCubes()")
        assert wait_until(page, f"state.cubes.some((c) => c.serial === '{SECOND}')", 5), "the second Cube listed"
        page.evaluate(f"selectCube('{SECOND}')")
        other = f"#cube-backup .backup-box[data-serial='{SECOND}']"
        page.locator(other).wait_for(timeout=scaled_ms(10))
        for r in held[1:]:
            released(page, r, status=200, content_type="application/json", body=json.dumps(answer))
        frames(page)
        assert page.locator(f"#cube-backup .restore-run, #cube-backup .restore-closed").count() == 0, "nothing of the first Cube's restore"
        assert page.locator(other + " .restore-file").is_enabled()
        page.evaluate(f"selectCube('{SERIAL}')")
    finally:
        page.unroute(RESTORE_URL)
    show_view(page, "tiles")
