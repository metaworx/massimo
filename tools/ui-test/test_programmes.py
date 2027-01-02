# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page Week programmes (AP HouseSettings, Block 6): the table and its
letters, a choice with its foot, review and run, a thermostat that differs
from its room, the keyboard, the lock, two Cubes, a page that follows one
Cube, late answers, and the foot, head and budget strip the page is the
first to show. The values are the server's, of the fake Cube; a second
Cube, a wall thermostat beside a room's radiator thermostat and refusals
are the test's stubs, on placeholder numbers."""
import copy
import json
import re

import pytest

from conftest import (CONTROL, TOKEN, api_call, URL)
from helpers import (GuestSet, answered, apartment_tile, apartment_with_rooms, ax_name, axe_results, budget_of, choose_apartment, config_tab, control,
                     focus_awaited, hold, house_choices, load_cubes, look_at_cube, own_id, own_page, plan_of, planning, released, remove_role, reread, run_of, run_over,
                     safe_route, settled, sign_in, sign_off, sign_out_asked, stream_event, stub_config_plan, wait_held, wait_until, with_wall, frames,
                     loads_one, open_main_menu, said_n, unserved)

SERIAL = "KEQ0000100"
SECOND = "KEQ0000101"
CUBE = f"api/v1/cubes/{SERIAL}"
PAGE = "#programmes"
ROOMS = PAGE + " .week-room"
DIALOG = "dialog.week-dialog[open]"
RUN = "dialog.house-dialog[open]:not(.week-dialog)"
WALL = "0a0999"
DAYS = ("monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday")

pytestmark = pytest.mark.skipif(not (CONTROL and TOKEN), reason="no control of the fake Cube")


def overview():
    return api_call("GET", CUBE + "/config")


def shown_rooms():
    """The server's rooms with a thermostat and a week."""
    return [r for r in overview()["rooms"] if r["devices"] and r.get("value")]


def opened(page):
    page.evaluate("MassimoParts.pages.showView('programmes')")
    page.locator(ROOMS).first.wait_for()


def room_at(page, room, serial=SERIAL):
    return page.locator(f"{ROOMS}[data-cube='{serial}'][data-room='{room['id']}']")


def narrow(page):
    return page.viewport_size["width"] <= 900


def show_day(page, day):
    """A narrow window shows one day: that one chosen."""
    if narrow(page):
        page.locator(f"{PAGE} .week-days button[data-day='{day}']").click()


def cell(page, room, day, serial=SERIAL):
    show_day(page, day)
    return room_at(page, room, serial).locator(f".week-row td[data-day='{day}'] button.week-cell")


def told(day):
    """What a day's cell tells a screen reader: its hidden text."""
    return day.locator(".visually-hidden").text_content()


def t(page, key, **values):
    return page.evaluate("([k, v]) => t(k, v)", [key, values])


def choose_day(page, room, day, temp):
    """The room's week opened at day, its first temperature changed and added to the selection."""
    cell(page, room, day).click()
    dialog = page.locator(DIALOG)
    field = dialog.locator(".prog-point input[type=number]").first
    field.fill(str(temp))
    field.press("Tab")
    dialog.locator(".prog-days .day.dirty").first.wait_for()
    dialog.locator(".week-choose").click()
    assert page.locator(DIALOG).count() == 0, "the editor is closed"


def other_temp(points):
    return 14.5 if points[0]["temp"] != 14.5 else 15.5


def values(page, change, serial=SERIAL):
    """The read of the Cube's values answered with the server's, changed by change(rooms by id)."""
    def answer(route):
        body = api_call("GET", f"api/v1/cubes/{serial}/config")
        change({r["id"]: r for r in body["rooms"]}, body)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    safe_route(page, f"**/api/v1/cubes/{serial}/config", answer)


def test_the_table_shows_the_servers_weeks_and_letters(page, case, watch):
    """A row per room, each day with its temperatures in words, equal weeks
    under one letter which the legend explains."""
    one, two = shown_rooms()[:2]
    before = two["value"]["program"]
    api_call("PUT", f"{CUBE}/rooms/{two['id']}/program", one["value"]["program"], seconds=60)
    try:
        opened(page)
        assert page.locator(ROOMS).count() == len(shown_rooms()), "every room with a thermostat"
        name = told(cell(page, one, "monday"))
        assert one["name"] in name and one["value"]["program"]["monday"][0]["until"] in name, name
        letters = [room_at(page, r).locator(".week-letter").inner_text() for r in (one, two)]
        assert letters[0] == letters[1], f"equal weeks, one letter: {letters}"
        assert two["name"] in room_at(page, one).locator(".week-same").inner_text(), "and named"
        other = shown_rooms()[2]
        assert room_at(page, other).locator(".week-letter").inner_text() != letters[0], "another week, another letter"
        page.locator(PAGE + " .week-legend summary").click()
        entry = page.locator(f"{PAGE} .week-legend li[data-letter='{letters[0].split()[-1]}']")
        entry.wait_for()
        assert one["value"]["program"]["monday"][0]["until"] in entry.inner_text(), entry.inner_text()
        results = axe_results(page, context=PAGE)
        assert not results.response["violations"], [(v["id"], [n["target"] for n in v["nodes"]][:3]) for v in results.response["violations"]]
    finally:
        api_call("PUT", f"{CUBE}/rooms/{two['id']}/program", before, seconds=60)


def test_a_choice_is_reviewed_sent_and_read_back(page, case):
    """A day chosen in the editor is marked as not sent, counted in the foot
    with its share of the budget, sent by the review's run, and then read
    back as what the room has; the result is put away for good."""
    run_over(page, SERIAL)
    one = shown_rooms()[0]
    before = one["value"]["program"]
    temp = other_temp(before["monday"])
    try:
        opened(page)
        choose_day(page, one, "monday", temp)
        row = room_at(page, one).locator(".week-row")
        assert cell(page, one, "monday").evaluate("(e) => e.classList.contains('changed')"), "the day is marked"
        assert t(page, "programmes.notSent") in row.locator(".week-pending").inner_text(), "in words"
        assert "\u2192" in row.locator(".week-letter").inner_text(), "the letter it has and the one it gets"
        assert overview()["rooms"][0]["devices"][0]["program"]["monday"][0]["temp"] != temp, "nothing is sent yet"
        tray = page.locator(PAGE + " .house-tray")
        assert t(page, "house.tray.selected", devices=page.evaluate("tn('house.devices', 1)"), rooms=page.evaluate("tn('house.inRooms', 1)")) in tray.inner_text()
        assert wait_until(page, f"/\\d %/.test(document.querySelector('{PAGE} .house-draft')?.textContent || '')", 20), tray.inner_text()
        tray.locator(".house-review-open").click()
        dialog = page.locator(RUN)
        dialog.locator(".house-send:not([aria-disabled=true]):enabled").click()
        dialog.locator(".house-rooms").wait_for()
        held, last = settled(page, lambda: api_call("GET", CUBE + "/config/run"), lambda r: r.get("state") == "done", 240)
        assert held, f"the run is done: {last}"
        dialog.locator(".house-close").click()
        assert focus_awaited(page, "#programmes [data-nav], #programmes [data-nav] *, #programmes button, #programmes h2"), "the focus stays on the page"
        held, last = settled(page, lambda: told(cell(page, one, "monday")),
                             lambda name: f"{temp:.1f}".replace(".", "," if case.lang == "de" else ".") in name
                             and t(page, "programmes.notSent") not in name, 30)
        assert held, f"the page reads what the run set: {last}"
        assert wait_until(page, f"!document.querySelector('{PAGE} .week-pending') && !document.querySelector('{PAGE} .house-draft')", 20)
        tray.locator(".house-dismiss").click()
        assert page.locator(PAGE + " .house-job").count() == 0, "the result is put away"
        page.reload()
        opened(page)
        assert page.locator(PAGE + " .house-job").count() == 0, "for good, in this browser"
    finally:
        run_over(page, SERIAL)
        api_call("PUT", f"{CUBE}/rooms/{one['id']}/program", before, seconds=60)


def test_texts_that_come_after_the_page_leave_no_key(page, case):
    """The language's table arrives once the page is drawn: every part of it
    is drawn again, the choice of the day in a narrow window too, and no
    key stands in place of its text."""
    opened(page)
    held, sent = [], []
    hold(page, "**/ui/i18n/*.json", "GET", held, sent)
    try:
        page.reload()
        assert wait_held(page, held), "the page asks for its texts"
        page.evaluate("MassimoParts.pages.showView('programmes')")
        # drawn, though hidden until the texts are there
        page.locator(PAGE + (" .week-days" if narrow(page) else " h2")).wait_for(state="attached")
    finally:
        for route in held:
            route.continue_()
        page.unroute("**/ui/i18n/*.json")
    page.locator(ROOMS).first.wait_for()
    key = "/(programmes|house|day|dayShort)\\.[a-z]/i"
    assert wait_until(page, f"!{key}.test(document.querySelector('{PAGE}').innerHTML)", 5), page.locator(PAGE).inner_text()


def test_a_thermostat_that_differs_has_its_own_row(page, case):
    """Take the room's chooses the room's week for it, Give it to the room
    its week for the others, Take back neither; the focus stays on the row,
    and Only differences leaves this room."""
    one = shown_rooms()[0]
    rf = one["devices"][0]["rf_address"]
    asked = []
    stub_config_plan(page, (one,), asked)
    with_wall(page, one)
    opened(page)
    row = page.locator(f"{ROOMS}[data-room='{one['id']}'] .week-device[data-rf='{WALL}']")
    row.wait_for()
    assert "WT Wall" in row.inner_text() and t(page, "dayShort.monday") in row.inner_text(), row.inner_text()

    for press, chosen_for in ((".week-take", WALL), (".week-give", rf)):
        with planning(page):
            row.locator(press).click()
        back = row.locator(".week-back") if chosen_for == WALL else room_at(page, one).locator(".week-row .week-back")
        assert wait_until(page, "!!document.activeElement && document.activeElement !== document.body", 5), "the focus stays on the page"
        assert [(c["room_id"], c.get("rf_address"), sorted(c["set"]["program"])) for c in asked[-1]["changes"]] == [(one["id"], chosen_for, ["monday"])], asked[-1]
        assert page.locator(PAGE + " .house-draft").count() == 1
        words = page.locator(PAGE + " .budget-strip .budget-words")
        held, last = settled(page, words.inner_text, lambda got: got.startswith(t(page, "house.budget.used", n=3)), 5)
        assert held, f"the strip shows the used share the review will show: {last}"
        back.click()
        assert page.locator(PAGE + " .house-draft").count() == 0, "taken back"
        held, last = settled(page, lambda: page.evaluate("document.activeElement.closest('[data-row]')?.dataset.row || ''"),
                             lambda got: got.startswith(f"{SERIAL}-{one['id']}"), 5)
        assert held, f"the focus stays with the room: {last}"

    page.locator(PAGE + " .house-filters input[name=differing]").check()
    assert page.locator(ROOMS).count() == 1, "only the room that differs"


def test_a_week_for_a_room_is_written_once_and_a_gone_device_named(page, case):
    """A day chosen alike for both thermostats of a room is one change for
    the room; a chosen thermostat that left its room is named and its
    choice taken away."""
    one = shown_rooms()[0]
    asked = []
    stub_config_plan(page, (one,), asked)
    gone = with_wall(page, one, week=one["value"]["program"], virtual=True)
    opened(page)
    with planning(page):
        choose_day(page, one, "tuesday", other_temp(one["value"]["program"]["tuesday"]))
    assert [sorted(c) for c in asked[-1]["changes"]] == [["room_id", "set"]], f"one change for the room: {asked}"

    gone["now"] = True
    page.evaluate("async () => { await loadRooms(); }")
    left = page.locator(PAGE + " .house-left")
    left.wait_for()
    assert left.count() == 1, "one line for the device, its days together"
    assert WALL in left.inner_text() and one["name"] in left.inner_text(), left.inner_text()
    left.locator(".house-left-remove").click()
    assert page.locator(PAGE + " .house-left").count() == 0, "its choice is gone"
    assert focus_awaited(page, "#programmes button, #programmes [data-nav], #programmes h2"), "and the focus is on the page"


def test_the_foot_asks_again_and_says_a_refused_abort(page, case, watch):
    """A plan that cannot be made is said and asked again; an Abort refused
    says why and keeps the focus; the strip stays at the top."""
    run_over(page, SERIAL)
    one = shown_rooms()[0]
    refuse = {"plan": True}
    run = {"id": "stubbed", "kind": "send", "state": "running", "ceiling_pct": 70,
           "rooms": [{"room_id": one["id"], "state": "sending", "devices": []}]}

    def config(route):
        request = route.request
        if request.url.endswith("/config/plan"):
            if refuse["plan"]:
                route.fulfill(status=503, content_type="application/json", body='{"error": "the store is busy", "code": "store_failed"}')
            else:
                route.fulfill(status=200, content_type="application/json", body=json.dumps(plan_of(one)))
        elif request.method == "DELETE":
            route.fulfill(status=503, content_type="application/json", body='{"error": "the store is busy", "code": "store_failed"}')
        elif request.url.endswith("/config/run"):
            route.fulfill(status=200, content_type="application/json", body=json.dumps(run if run else {"state": "none"}))
        else:
            route.fallback()

    watch.expected += [("/config/plan", 503), ("/config/run", 503)]
    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config/**", config)
    opened(page)
    run.update(state="done")
    run["rooms"][0]["state"] = "confirmed"
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    choose_day(page, one, "monday", other_temp(one["value"]["program"]["monday"]))
    again = page.locator(PAGE + " .house-replan")
    again.wait_for()
    assert "busy" in page.locator(PAGE + " .house-cost-error").inner_text()
    refuse["plan"] = False
    again.click()
    assert wait_until(page, f"!document.querySelector('{PAGE} .house-replan')", 20), "asked again"

    run.update(state="running")
    run["rooms"][0]["state"] = "sending"
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    page.locator(PAGE + " .house-job .house-abort").click()
    page.locator(".float.confirm-box .confirm-yes").click()
    assert wait_until(page, f"(document.querySelector('{PAGE} .house-job [role=alert]')?.textContent || '').includes('busy')", 20)
    assert focus_awaited(page, ".house-job .house-abort"), "refused, Abort keeps the focus"

    page.evaluate("window.scrollTo(0, document.body.scrollHeight)")
    held, last = settled(page, lambda: page.evaluate(
        "[document.querySelector('.top').getBoundingClientRect().bottom, document.querySelector('#programmes .budget-strip').getBoundingClientRect().top, window.scrollY]"),
        lambda v: v[2] == 0 or v[1] >= v[0] - 1)
    assert held, f"the strip stays under the header: {last}"
    run.clear()


def test_the_grid_is_one_stop_of_tab_and_the_arrows_move(page, case):
    one, two = shown_rooms()[:2]
    opened(page)
    assert page.evaluate("[...document.querySelectorAll('#programmes .week-grid [tabindex=\"0\"]')].length") == 1, "one stop"
    assert page.evaluate("document.querySelector('#programmes .week-grid').getAttribute('role')") == "grid"
    name = room_at(page, one).locator(".week-name")
    name.focus()
    where = """(() => { const e = document.activeElement;
      return [e.closest('[data-row]')?.dataset.row, e.dataset.nav || 'menu', Number(e.dataset.col || 0)]; })()"""
    row = f"{SERIAL}-{one['id']}"
    page.keyboard.press("ArrowRight")
    assert page.evaluate(where) == [row, "menu", 0]
    page.keyboard.press("ArrowRight")
    assert page.evaluate(where)[:2] == [row, "day"]
    col = page.evaluate(where)[2]
    page.keyboard.press("ArrowDown")
    assert page.evaluate(where) == [f"{SERIAL}-{two['id']}", "day", col], "down in its column"
    assert two["name"] in ax_name(page, f"{ROOMS}[data-room='{two['id']}'] .week-row [data-col='{col}']"), "a cell says its room"
    page.keyboard.press("ArrowUp")
    page.keyboard.press("Home")
    assert page.evaluate(where) == [row, "name", 0]
    page.keyboard.press("End")
    assert page.evaluate(where)[:2] == [row, "day"]
    page.keyboard.press("Control+End")
    assert page.evaluate(where)[0] == f"{SERIAL}-{shown_rooms()[-1]['id']}", "the grid's end"
    page.keyboard.press("Control+Home")
    assert page.evaluate(where) == [row, "name", 0]
    assert page.evaluate("(() => getComputedStyle(document.activeElement).outlineStyle)()") != "none", "a focus that shows"
    page.keyboard.press("Tab")
    assert not page.evaluate("!!document.activeElement.closest('.week-grid')"), "Tab leaves the grid"
    page.keyboard.press("Shift+Tab")
    page.keyboard.press("Enter")
    page.locator(DIALOG).wait_for()
    page.keyboard.press("Escape")
    assert focus_awaited(page, ".week-name"), "closed, the focus is back on the room"


@pytest.mark.cases("390-en", "390-de")
def test_a_phone_shows_a_card_per_room_without_sideways_scrolling(page, case):
    one = shown_rooms()[0]
    opened(page)
    assert page.locator(f"{ROOMS}[data-room='{one['id']}'] .week-row td[data-day]").count() == 1, "one day"
    page.locator(f"{PAGE} .week-days button[data-day='friday']").click()
    assert page.locator(f"{ROOMS}[data-room='{one['id']}'] td[data-day='friday']").count() == 1
    page.locator(PAGE + " .week-all").click()
    days = page.locator(f"{ROOMS}[data-room='{one['id']}'] .week-row td[data-day]")
    assert days.count() == 7 and t(page, "dayShort.sunday") in days.nth(6).inner_text(), "the week, its days named"
    assert page.evaluate("document.documentElement.scrollWidth") <= page.viewport_size["width"], "no sideways scrolling"


def test_a_cube_being_sent_to_is_held(page, case, new_context, watch, guard):
    """A run started elsewhere: the cells and actions are aria-disabled and
    say why, here as in another page, until it is aborted."""
    run_over(page, SERIAL)
    one = shown_rooms()[0]
    other = own_page(new_context, guard, watch, token=True, ready="started")
    try:
        opened(page)
        opened(other)
        budget_of(page, 80)
        change = {"changes": [{"room_id": one["id"], "set": {"program": {"monday": [{"temp": other_temp(one["value"]["program"]["monday"]), "until": "24:00"}]}}}]}
        plan = api_call("POST", CUBE + "/config/plan", change)
        api_call("POST", CUBE + "/config/run?plan=" + plan["plan"], change)
        for where in (page, other):
            monday = cell(where, one, "monday")
            assert wait_until(where, f"document.querySelector(\"{ROOMS}[data-room='{one['id']}'] .week-name\").getAttribute('aria-disabled') === 'true'", 30)
            monday.click(force=True)
            box = where.locator(".float.house-lock")
            box.wait_for()
            assert "Fake Cube" in box.inner_text()
            assert where.locator(DIALOG).count() == 0, "no editor"
            box.locator(".confirm-no").click()
        api_call("DELETE", CUBE + "/config/run")
        assert wait_until(other, f"!document.querySelector('{PAGE} .week-name[aria-disabled]')", 30), "free again"
    finally:
        budget_of(page, 0)
        run_over(page, SERIAL)
        control("POST", "/drop")


def test_an_older_answer_never_draws_over_a_newer(page, case):
    one = shown_rooms()[0]
    opened(page)

    def values(temp):
        body = overview()
        room = next(r for r in body["rooms"] if r["id"] == one["id"])
        for week in [room["value"]["program"]] + [d["program"] for d in room["devices"]]:
            week["monday"] = [{"temp": temp, "until": "24:00"}]
        return json.dumps(body)

    old, new = values(29.5), values(28.5)
    held, sent = [], []

    def answer(route):
        sent.append(route)
        if len(sent) == 1:
            held.append(route)
        else:
            route.fulfill(status=200, content_type="application/json", body=new)

    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config", answer)
    stream_event(page, "config", {"cube_serial": SERIAL})
    assert wait_held(page, held), "the first read is on its way"
    stream_event(page, "config", {"cube_serial": SERIAL})
    released(page, held[0], status=200, content_type="application/json", body=old)
    name = lambda: told(cell(page, one, "monday")).replace(",", ".")
    held_newer, last = settled(page, name, lambda got: "28.5" in got, 20)
    assert held_newer, f"the newer answer stays: {last}"
    answered(page)
    assert "28.5" in name(), name()


def test_nothing_is_read_while_the_page_is_not_shown(page, case):
    """Events read nothing while another page is shown; the showing reads
    once, and once more at most for each event the server itself sent
    meanwhile (a test before may have changed a value)."""
    opened(page)
    answered(page)
    page.evaluate("MassimoParts.pages.showView('tiles')")
    reads = []
    page.on("request", lambda r: reads.append(r.url) if r.url.split("?")[0].endswith("/config") else None)
    stream_event(page, "config", {"cube_serial": SERIAL})
    stream_event(page, "metadata", {"cube_serial": SERIAL})
    answered(page)
    assert not reads, reads
    page.evaluate("""() => {
        const house = MassimoParts.house;
        window.__told = 0;
        for (const f of ["valuesChanged", "resynced"]) {
            const was = house[f];
            house[f] = (...a) => { window.__told++; return was(...a); };
        }
    }""")
    opened(page)
    answered(page)
    assert 1 <= len(reads) <= 1 + page.evaluate("window.__told"), f"read as it is shown: {reads}"


@pytest.mark.parametrize("way", ("sign-out", "expired"))
def test_another_user_sees_nothing_of_what_was_chosen(new_context, case, watch, guard, way):
    """After a sign-out or an expired session another user signs in: the
    choice, the filter and the open editor are gone, also for the first
    user afterwards."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    one = shown_rooms()[0]
    opened(page)
    choose_day(page, one, "monday", other_temp(one["value"]["program"]["monday"]))
    page.locator(PAGE + " .house-filters input[name=differing]").check()
    if way == "expired":  # the dialog is modal: signed out only with it closed
        cell(page, one, "monday").click()
        page.locator(DIALOG).wait_for()
    sign_off(page, way)
    assert page.locator(DIALOG).count() == 0, "the editor is closed"
    assert page.evaluate("sessionStorage.getItem('massimo.house.selection')") is None
    assert not page.locator(PAGE).is_visible(), "no page for who may not set up"
    sign_out_asked(page)
    sign_in(page, key=True)
    opened(page)
    assert not page.locator(PAGE + " .house-filters input[name=differing]").is_checked(), "the filter is forgotten"
    assert page.locator(PAGE + " .week-pending, " + PAGE + " .house-draft").count() == 0, "nothing chosen"


def test_the_address_names_the_cube(page, case):
    opened(page)
    assert page.evaluate("location.hash") == "#programmes"
    page.goto(page.url.split("#")[0] + "#programmes?cube=" + SERIAL)
    page.locator(ROOMS).first.wait_for()
    assert page.evaluate("location.hash") == "#programmes?cube=" + SERIAL, "read and written"


def test_two_cubes_with_the_same_rooms_never_mix(page, case, two_cubes):
    one = shown_rooms()[0]
    asked = []
    stub_config_plan(page, (one,), asked)
    opened(page)
    page.locator(f"{ROOMS}[data-cube='{SECOND}']").first.wait_for()
    assert "9.5" not in told(cell(page, one, "monday")).replace(",", ".")
    assert "9.5" in told(cell(page, one, "monday", SECOND)).replace(",", ".")
    choose_day(page, one, "monday", 14.5)
    assert room_at(page, one).locator(".week-pending").count() == 1
    assert room_at(page, one, SECOND).locator(".week-pending").count() == 0, "the other Cube's room of that number has no choice"

    cube = page.locator(PAGE + " .house-filters select[name=cube]")
    cube.select_option(SECOND)
    assert page.locator(f"{ROOMS}[data-cube='{SERIAL}']").count() == 0
    assert wait_until(page, f"location.hash === '#programmes?cube={SECOND}'", 5), "the address follows the filter"
    assert page.evaluate("tn('house.tray.hidden', 1)") in page.locator(PAGE + " .house-tray").inner_text(), "what the filter hides is counted"
    assert page.locator(PAGE + " .budget-line").count() == 2, "a Cube with a choice keeps its line"


def test_a_page_that_follows_one_cube_shows_the_cube_seen(page, case, two_cubes):
    """With cubes_loaded "one" (GET /healthz, stubbed) the page shows one
    Cube alone, the one seen last or its address names, and its choice has
    the Cubes and no all Cubes."""
    health = dict(api_call("GET", "healthz"), cubes_loaded="one")
    safe_route(page, "**/healthz", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(health)))
    page.evaluate("async () => { await checkVersion(); }")
    opened(page)
    assert page.locator(PAGE + " .week-cube").count() == 1
    choice = page.locator(PAGE + " .house-filters select[name=cube]")
    assert choice.input_value() == SERIAL
    assert choice.locator("option").evaluate_all("(os) => os.map((o) => o.value)") == [SERIAL, SECOND]
    assert wait_until(page, f"location.hash === '#programmes?cube={SERIAL}'", 5), page.evaluate("location.hash")
    choice.select_option(SECOND)
    page.locator(f"{ROOMS}[data-cube='{SECOND}']").first.wait_for()
    assert page.evaluate("state.serial") == SECOND and choice.input_value() == SECOND
    assert page.locator(f"{ROOMS}[data-cube='{SERIAL}']").count() == 0
    assert wait_until(page, f"location.hash === '#programmes?cube={SECOND}'", 5), page.evaluate("location.hash")
    page.evaluate(f"chooseCube('{SERIAL}')")


def chosen(page):
    """The changes the tab's selection holds, as (room, radio address, day)."""
    return {(c["room"], c["rf"], c["field"].split(".")[1]) for c in house_choices(page)}


def test_copy_to_chooses_the_ticked_days_for_the_ticked_rooms(page, case):
    """Copy to… from a room's menu puts its week, of the days ticked, into
    the selection of the rooms ticked, sends nothing, and gives the focus
    back to the room."""
    one, two = shown_rooms()[:2]
    opened(page)
    room_at(page, one).locator("details.week-menu summary").click()
    room_at(page, one).locator(".week-copy").click()
    dialog = page.locator(DIALOG)
    add = dialog.locator(".week-choose")
    assert add.get_attribute("aria-disabled") == "true", "no room ticked"
    assert one["name"] not in dialog.locator(".week-pick-rooms").inner_text(), "not onto itself"
    dialog.locator(".week-days-none").click()
    dialog.locator(f"input[name=room][value='{SERIAL}-{two['id']}']").check()
    assert add.get_attribute("aria-disabled") == "true", "no day ticked"
    dialog.locator("input[name=day][value=monday]").check()
    add.click()
    assert page.locator(DIALOG).count() == 0
    assert chosen(page) == {(two["id"], two["devices"][0]["rf_address"], "monday")}
    assert t(page, "programmes.notSent") in room_at(page, two).locator(".week-pending").first.inner_text()
    assert focus_awaited(page, f".week-room[data-room='{one['id']}'] *"), "back at the room"
    assert api_call("GET", CUBE + "/config/run").get("state") not in ("running", "waiting"), "nothing sent"


def test_set_for_all_takes_a_present_week_or_a_new_one(page, case):
    """Set for all rooms shown: a present week for every other room, or a
    new one, every day of it, for all."""
    rooms = shown_rooms()
    opened(page)
    button = page.locator(PAGE + " .week-set-all-open")
    assert button.inner_text() == page.evaluate("([n]) => tn('programmes.setAll', n)", [len(rooms)])
    button.click()
    dialog = page.locator(DIALOG)
    assert dialog.locator(".week-count").inner_text() == page.evaluate("([n]) => tn('programmes.all.count', n)", [len(rooms)])
    assert dialog.locator("select[name=week] option").first.inner_text().startswith("A"), "the weeks by their letters"
    dialog.locator(".week-choose").click()
    got = chosen(page)
    assert {room for room, _, _ in got} == {r["id"] for r in rooms[1:]}, "all but the room that has it"
    assert focus_awaited(page, ".week-set-all-open"), "back at the button"

    page.locator(PAGE + " .house-reset").click()
    button.click()
    dialog.locator("select[name=week]").select_option("")
    dialog.locator(".prog-point").first.wait_for()
    dialog.locator(".week-choose").click()
    dialog.locator(".week-choose").click()  # nothing edited: asked first
    assert {(r, day) for r, _, day in chosen(page)} >= {(r["id"], "sunday") for r in rooms}, chosen(page)


def test_set_for_all_leaves_out_a_cube_being_sent_to(page, case, two_cubes):
    """A Cube being sent to (its run stubbed) gets nothing from Set for all
    and Copy to, which say so."""
    run = {"id": "stubbed", "kind": "send", "state": "running", "ceiling_pct": 70, "rooms": []}
    safe_route(page, f"**/api/v1/cubes/{SECOND}/config/run",
               lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(run)))
    stream_event(page, "config_run", {"cube_serial": SECOND})
    rooms = shown_rooms()
    opened(page)
    held_name = page.locator(f"{ROOMS}[data-cube='{SECOND}'] .week-name").first
    held_name.wait_for()
    assert wait_until(page, f"document.querySelector(\"{ROOMS}[data-cube='{SECOND}'] .week-name\").getAttribute('aria-disabled') === 'true'", 20)
    page.locator(PAGE + " .week-set-all-open").click()
    dialog = page.locator(DIALOG)
    assert "Second" in dialog.locator(".week-left-out").inner_text()
    assert dialog.locator(".week-count").inner_text() == page.evaluate("([n]) => tn('programmes.all.count', n)", [len(rooms)])
    dialog.locator(".week-cancel").click()
    room_at(page, rooms[0]).locator("details.week-menu summary").click()
    room_at(page, rooms[0]).locator(".week-copy").click()
    assert dialog.locator(f".week-pick-cube[data-cube='{SECOND}'] input:not([disabled])").count() == 0
    dialog.locator(".week-rooms-all").click()
    dialog.locator(".week-choose").click()
    assert page.locator(f"{ROOMS}[data-cube='{SECOND}'] .week-pending").count() == 0, "nothing chosen for it"


def test_copy_to_adds_nothing_to_a_cube_locked_meanwhile(page, case, two_cubes):
    """The Cube of the only room ticked gets a run while the dialog is open:
    Add is off, the dialog says why and stays."""
    one = shown_rooms()[0]
    opened(page)
    page.locator(f"{ROOMS}[data-cube='{SECOND}']").first.wait_for()
    room_at(page, one).locator("details.week-menu summary").click()
    room_at(page, one).locator(".week-copy").click()
    dialog = page.locator(DIALOG)
    box = dialog.locator(f".week-pick-cube[data-cube='{SECOND}'] input[name=room]").first
    box.check()
    assert dialog.locator(".week-choose").get_attribute("aria-disabled") is None
    run = {"id": "stubbed", "kind": "send", "state": "running", "ceiling_pct": 70, "rooms": []}
    safe_route(page, f"**/api/v1/cubes/{SECOND}/config/run",
               lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(run)))
    stream_event(page, "config_run", {"cube_serial": SECOND})
    dialog.locator(".week-choose[aria-disabled=true]").wait_for()
    assert t(page, "programmes.copy.locked") in dialog.locator(f".week-pick-cube[data-cube='{SECOND}']").inner_text()
    dialog.locator(".week-choose").click(force=True)
    assert page.locator(DIALOG).count() == 1 and not chosen(page)


# --- after the review of the block ---------------------------------------

WALL2 = "0a0998"


def losing_plan(page, room):
    """A plan in which the wall thermostat's own Monday is overwritten."""
    body = dict(plan_of(room), rooms=[{"room_id": room["id"], "wakeups": 1, "radiograms": 1, "cost_pct": 2, "warnings": [], "devices": [
        {"rf_address": WALL, "changes": [{"field": "program.monday", "old": [{"temp": 9.5, "until": "24:00"}],
                                           "new": room["value"]["program"]["monday"]}]}]}])
    safe_route(page, "**/api/v1/cubes/*/config/plan", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(body)))


def review_losses(page):
    page.locator(PAGE + " .house-review-open").click()
    dialog = page.locator(RUN)
    dialog.locator(".house-send:not([aria-disabled=true]):enabled").wait_for()
    found = dialog.locator(".house-loses").count()
    dialog.locator(".house-cancel").click()
    return found


def test_the_review_says_what_a_thermostat_loses_unless_chosen_for_it(page, case):
    """A week chosen for the room overwrites the wall thermostat's own, which
    the review says; Take the room's, pressed on it, is its own choice and
    the review says nothing."""
    run_over(page, SERIAL)
    one = shown_rooms()[0]
    with_wall(page, one)
    losing_plan(page, one)
    opened(page)
    row = page.locator(f"{ROOMS}[data-room='{one['id']}'] .week-device[data-rf='{WALL}']")
    row.locator(".week-take").click()
    assert review_losses(page) == 0, "chosen for it"
    page.locator(PAGE + " .house-reset").click()
    choose_day(page, one, "monday", other_temp(one["value"]["program"]["monday"]))
    assert review_losses(page) == 1, "chosen for the room"


def dialog_gone(page):
    """The page's dialog closed, which may come after the table is drawn."""
    assert wait_until(page, f"!document.querySelector('{DIALOG}')", 5), "the dialog is closed"


def shown_cube(page, serial):
    """The table shows the rooms of the Cube serial and of no other."""
    assert wait_until(page, f"[...document.querySelectorAll('{ROOMS}')].map((e) => e.dataset.cube)"
                            f".filter((c, i, all) => all.indexOf(c) === i).join() === '{serial}'", 10), f"{serial} shown"


@pytest.mark.parametrize("how", ("unserved", "address"))
def test_a_week_for_all_is_closed_by_another_cube(page, case, two_cubes, how):
    """A week for all the rooms of the Cube filtered to goes to no other once
    that Cube is served no more, or the address names another."""
    opened(page)
    page.locator(PAGE + " .house-filters select[name=cube]").select_option(SECOND if how == "unserved" else SERIAL)
    page.locator(PAGE + " .week-set-all-open").click()
    page.locator(DIALOG).wait_for()
    other = SERIAL if how == "unserved" else SECOND
    # no frame draws the other Cube's rooms under the dialog, where a press would choose for them
    page.evaluate("""([rooms, dialog]) => {
      window.drawnTogether = false;
      const look = () => {
        window.drawnTogether ||= !!document.querySelector(rooms) && !!document.querySelector(dialog);
        requestAnimationFrame(look);
      };
      look();
    }""", [f"{ROOMS}[data-cube='{other}']", DIALOG])
    if how == "unserved":
        unserved(page, SECOND)
    else:
        page.evaluate(f"location.hash = '#programmes?cube={SECOND}'")
    shown_cube(page, other)
    dialog_gone(page)
    assert not page.evaluate("window.drawnTogether"), "drawn together"


def test_under_one_another_cube_closes_copy_to_and_keeps_the_edit(page, case, two_cubes):
    """With one Cube at a time, another Cube shown closes Copy to…; the week
    editor stays, its edit is chosen for its own Cube, and the foot names that
    Cube."""
    room = shown_rooms()[0]
    loads_one(page)
    opened(page)
    shown_cube(page, SERIAL)
    room_at(page, room).locator("details.week-menu summary").click()
    room_at(page, room).locator(".week-copy").click()
    page.locator(DIALOG).wait_for()
    page.evaluate(f"location.hash = '#programmes?cube={SECOND}'")
    shown_cube(page, SECOND)
    dialog_gone(page)  # Copy to…
    page.evaluate(f"location.hash = '#programmes?cube={SERIAL}'")
    shown_cube(page, SERIAL)
    cell(page, room, "monday").click()
    dialog = page.locator(DIALOG)
    field = dialog.locator(".prog-point input[type=number]").first
    field.fill(str(other_temp(room["value"]["program"]["monday"])))
    field.press("Tab")
    dialog.locator(".prog-days .day.dirty").first.wait_for()
    page.evaluate(f"location.hash = '#programmes?cube={SECOND}'")
    shown_cube(page, SECOND)
    dialog.locator(".week-choose").click()
    dialog_gone(page)
    assert wait_until(page, "!!sessionStorage.getItem('massimo.house.selection')", 5), "chosen"
    assert {c["serial"] for c in house_choices(page)} == {SERIAL}, house_choices(page)
    name = page.evaluate(f"cubeName('{SERIAL}')")
    said = said_n(page, "house.tray.otherCube", 1, cubes=name)
    assert wait_until(page, f"document.querySelector('{PAGE} .house-elsewhere')?.innerText === {json.dumps(said)}", 5), \
        page.locator(PAGE + " .house-elsewhere").all_inner_texts()


def test_the_filtered_cube_is_the_one_shown_once_the_page_follows_one(page, case, two_cubes):
    """A change to one Cube at a time while the filter names a Cube shows
    that Cube, not the one seen last."""
    opened(page)
    assert page.evaluate("state.serial") == SERIAL
    page.locator(PAGE + " .house-filters select[name=cube]").select_option(SECOND)
    shown_cube(page, SECOND)
    loads_one(page)
    assert wait_until(page, f"state.serial === '{SECOND}'", 10), page.evaluate("state.serial")
    shown_cube(page, SECOND)


def test_a_filter_set_by_hand_ends_the_wait_for_an_addresss_cube(page, case, two_cubes):
    """Under all Cubes, an address' Cube is forgotten once the filter is set
    by hand: a later change to one Cube does not go back to it."""
    opened(page)
    page.evaluate(f"location.hash = '#programmes?cube={SECOND}'")
    shown_cube(page, SECOND)
    page.locator(PAGE + " .house-filters select[name=cube]").select_option("")
    assert wait_until(page, "location.hash === '#programmes'", 5), page.evaluate("location.hash")
    loads_one(page)
    shown_cube(page, SERIAL)
    answered(page)
    assert page.evaluate("state.serial") == SERIAL


@pytest.mark.parametrize("mode", ("all", "one"))
def test_another_tabs_settings_close_nothing_and_move_no_cube(page, case, two_cubes, mode):
    """What another tab stores, the Cubes' order, the mode and the language,
    is drawn where it differs: a week for all rooms stays open, ☰ stays open,
    and the Cube chosen and shown stays; the other tab's Cube seen last is
    not followed."""
    if mode == "one":
        loads_one(page)
    opened(page)
    choice = page.locator(PAGE + " .house-filters select[name=cube]")
    choice.select_option("" if mode == "all" else SERIAL)
    seen = page.evaluate("state.serial")
    other = page.context.new_page()
    other.goto(URL + "ui/style.css")  # any file of the page's origin: the tab only stores
    page.locator(PAGE + " .week-set-all-open").click()
    page.locator(DIALOG).wait_for()
    other.evaluate("""([first, second]) => {
      localStorage.setItem('massimo.serial', second);
      localStorage.setItem('massimo.order', JSON.stringify([second, first]));
      localStorage.setItem('massimo.theme', 'dark');
    }""", [SERIAL, SECOND])
    assert wait_until(page, f"state.settings.order[0] === '{SECOND}' && document.documentElement.dataset.theme === 'dark'", 5), "taken"
    frames(page)
    assert page.locator(DIALOG).count() == 1, "the dialog stays"
    assert page.evaluate("state.serial") == seen and choice.input_value() == ("" if mode == "all" else SERIAL)
    page.locator(DIALOG + " .week-cancel").click()
    open_main_menu(page)
    other.evaluate("localStorage.setItem('massimo.lang', 'fr')")
    assert wait_until(page, "document.documentElement.lang === 'fr' && document.querySelector('#programmes h2').textContent === t('programmes.title')", 5), "drawn anew"
    frames(page)
    assert page.locator("#nav-menu .menu-items").is_visible(), "☰ stays open"
    assert page.evaluate("state.serial") == seen and choice.input_value() == ("" if mode == "all" else SERIAL)
    shown = page.locator(PAGE + " .week-cube").evaluate_all("(els) => els.map((e) => e.dataset.cube)")
    assert shown == ([SECOND, SERIAL] if mode == "all" else [SERIAL]), shown


def test_copy_to_and_set_for_all_count_what_thermostats_lose(page, case):
    one, two = shown_rooms()[:2]
    with_wall(page, two)
    opened(page)
    room_at(page, one).locator("details.week-menu summary").click()
    room_at(page, one).locator(".week-copy").click()
    dialog = page.locator(DIALOG)
    assert dialog.locator(".week-loses").count() == 0, "nothing ticked"
    dialog.locator(f"input[name=room][value='{SERIAL}-{two['id']}']").check()
    assert dialog.locator(".week-loses").inner_text() == page.evaluate("tn('programmes.loses', 1)")
    dialog.locator(".week-cancel").click()
    page.locator(PAGE + " .week-set-all-open").click()
    assert dialog.locator(".week-loses").inner_text() == page.evaluate("tn('programmes.loses', 1)")


def test_set_for_all_keeps_the_week_picked(page, case):
    """The week picked stays the one added when no room has it any more."""
    rooms = shown_rooms()
    one = rooms[0]
    picked = one["value"]["program"]["monday"]
    opened(page)
    page.locator(PAGE + " .week-set-all-open").click()
    dialog = page.locator(DIALOG)
    preview = dialog.locator(".week-preview").inner_text()

    def change(by_id, _):
        week = [{"temp": 29.5, "until": "24:00"}]
        by_id[one["id"]]["value"]["program"]["monday"] = week
        by_id[one["id"]]["devices"][0]["program"]["monday"] = week

    values(page, change)
    reread(page)
    assert dialog.locator("select[name=week]").input_value() == "kept"
    assert dialog.locator(".week-preview").inner_text() == preview, "the same week, not a new one"
    dialog.locator(".week-choose").click()
    kept = page.evaluate("JSON.parse(sessionStorage.getItem('massimo.house.selection')).choices")
    mine = [c["value"] for c in kept if c["room"] == one["id"] and c["field"] == "program.monday"]
    assert mine == [picked], mine


def test_a_new_week_nobody_edited_takes_a_second_press(page, case):
    opened(page)
    page.locator(PAGE + " .week-set-all-open").click()
    dialog = page.locator(DIALOG)
    dialog.locator("select[name=week]").select_option("")
    dialog.locator(".prog-point").first.wait_for()
    dialog.locator(".week-choose").click()
    assert dialog.locator(".week-again").is_visible() and not chosen(page), "asked first"
    point = dialog.locator(".prog-point input[type=number]").first
    point.fill("14.5")
    point.press("Tab")
    dialog.locator(".week-again").wait_for(state="detached")
    dialog.locator(".prog-reset-all").click()
    dialog.locator(".week-choose").click()
    assert dialog.locator(".week-again").is_visible() and not chosen(page), "asked again"
    dialog.locator(".week-choose").click()
    assert page.locator(DIALOG).count() == 0 and chosen(page)


def test_two_thermostats_of_a_room_are_chosen_and_taken_back_apart(page, case):
    one = shown_rooms()[0]
    stub_config_plan(page, (one,), [])
    with_wall(page, one, walls=(WALL, WALL2))
    opened(page)
    first, second = (page.locator(f"{ROOMS}[data-room='{one['id']}'] .week-device[data-rf='{rf}']") for rf in (WALL, WALL2))
    first.locator(".week-take").click()
    assert second.locator(".week-take").count() == 1 and second.locator(".week-give").count() == 1, "the other keeps its buttons"
    second.locator(".week-take").click()
    first.locator(".week-back").click()
    assert {rf for _, rf, _ in chosen(page)} == {WALL2}, "its own alone"
    first.locator(".week-take").click()
    room_at(page, one).locator(".week-row .week-back").click()
    assert not chosen(page), "all of the room"


def test_a_choice_the_device_has_goes_once_a_read_shows_it(page, case):
    """A chosen value that arrived from elsewhere leaves the selection,
    never one on a value that is old, unread or on its way."""
    one = shown_rooms()[0]
    temp = other_temp(one["value"]["program"]["monday"])
    opened(page)
    choose_day(page, one, "monday", temp)
    flags = {"out_of_date": False}

    def change(by_id, _):
        for d in by_id[one["id"]]["devices"]:
            d["program"]["monday"] = [dict(p, temp=temp) if i == 0 else p for i, p in enumerate(d["program"]["monday"])]
            d.update(flags)

    values(page, change)
    for flags in ({"out_of_date": True, "silent": True}, {"silent": True}, {"pending": ["program.monday"]},
                  {"unconfirmed": ["program.monday"]}, {"pending": ["program.monday.2"]}, {"unconfirmed": ["program.monday.2"]}):
        flags = dict({"out_of_date": False, "silent": False, "pending": [], "unconfirmed": []}, **flags)
        reread(page)
        assert "monday" in {day for _, _, day in chosen(page)}, f"kept: {flags}"
    flags = {"out_of_date": False, "silent": False, "pending": [], "unconfirmed": []}
    reread(page)
    held, last = settled(page, lambda: {day for _, _, day in chosen(page)}, lambda days: "monday" not in days, 5)
    assert held, f"the device has Monday's: {last}"


def test_a_thermostat_moved_to_another_room_is_not_drawn_chosen_there(page, case):
    one, two = shown_rooms()[:2]
    stub_config_plan(page, (one,), [])
    at = with_wall(page, one)
    opened(page)
    page.locator(f"{ROOMS}[data-room='{one['id']}'] .week-device[data-rf='{WALL}'] .week-take").click()
    at["to"] = two["id"]
    page.evaluate("async () => { await loadRooms(); }")
    reread(page)
    page.locator(PAGE + " .house-left").wait_for()
    assert page.locator(f"{ROOMS}[data-room='{two['id']}'] .week-device[data-rf='{WALL}']").count() == 1
    assert room_at(page, two).locator(".week-pending, .week-back, .week-cell.changed, .week-new").count() == 0


def test_set_for_all_names_a_cube_not_read(page, case, two_cubes, watch):
    watch.expected.append((f"/cubes/{SECOND}/config", 503))
    safe_route(page, f"**/api/v1/cubes/{SECOND}/config", lambda route: route.fulfill(
        status=503, content_type="application/json", body='{"error": "the store is busy", "code": "store_failed"}'))
    opened(page)
    page.locator(f"{PAGE} .week-cube[data-cube='{SECOND}'] .week-error").wait_for()
    page.locator(PAGE + " .week-set-all-open").click()
    assert "Second" in page.locator(DIALOG + " .week-unread").inner_text()


def test_a_cube_without_a_serial_is_neither_drawn_nor_read(page, case):
    def cubes(route):
        body = api_call("GET", "api/v1/cubes")
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body + [dict(body[0], serial="", name="")]))

    safe_route(page, "**/api/v1/cubes", cubes)
    load_cubes(page)
    reads = []
    page.on("request", lambda r: reads.append(r.url) if "/cubes//" in r.url else None)
    opened(page)
    answered(page)
    assert page.locator(PAGE + " .week-cube").count() == 1
    assert page.locator(PAGE + " .house-filters select[name=cube]").count() == 0, "one Cube, no choice"
    assert not reads, reads


def test_a_run_over_leaves_a_mark_until_the_values_are_read(page, case, watch):
    """Between a run's end and the next answer the old week is marked, and
    a read that fails keeps the mark."""
    run_over(page, SERIAL)
    one = shown_rooms()[0]
    run = run_of("running", (one,), "sending")
    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config/run",
               lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(run)))
    opened(page)
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    page.locator(PAGE + " .house-job .house-abort").wait_for()
    held = []
    watch.expected.append((f"/cubes/{SERIAL}/config", 503))
    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config", lambda route: held.append(route))
    stream_event(page, "config", {"cube_serial": SERIAL})
    assert wait_held(page, held), "a read asked before the end"
    run.update(run_of("done", (one,), "confirmed"))
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    mark = t(page, "programmes.mark.notReread")
    row = room_at(page, one)
    assert wait_until(page, f"document.querySelector('{PAGE} .week-room').textContent.includes({json.dumps(mark)})", 20)
    released(page, held[0], status=200, content_type="application/json", body=json.dumps(api_call("GET", CUBE + "/config")))
    assert wait_held(page, held, n=2), "the read of after the end is on its way"
    assert mark in row.inner_text(), "an answer asked for before the end keeps it"
    released(page, held[1], status=503, content_type="application/json", body='{"error": "busy", "code": "store_failed"}')
    page.locator(PAGE + " .week-error").wait_for()
    assert mark in row.inner_text(), "a failed read keeps it"
    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config",
               lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(api_call("GET", CUBE + "/config"))))
    reread(page)
    assert mark not in row.inner_text()
    run.clear()


@pytest.mark.parametrize("flags, mark, others", (
    ({"unconfirmed": ["program.monday"]}, "unconfirmed", ("outOfDate", "notReported", "onItsWay")),
    ({"pending": ["program.monday"]}, "onItsWay", ("outOfDate", "notReported", "unconfirmed")),
    ({"out_of_date": True, "silent": True}, "outOfDate", ("notReported", "onItsWay", "unconfirmed")),
    ({"silent": True}, "notReported", ("outOfDate", "onItsWay", "unconfirmed")),
))
def test_a_week_is_marked_with_what_the_server_says(page, case, flags, mark, others):
    """The server's words for a value, on the week it shows: never failed,
    never the week asked for where it is not confirmed."""
    one = shown_rooms()[0]
    shown = [{"temp": 26.5 if mark == "onItsWay" else 11.5, "until": "24:00"}]

    def change(by_id, _):
        by_id[one["id"]]["value"]["program"]["monday"] = shown
        for d in by_id[one["id"]]["devices"]:
            d["program"]["monday"] = shown
            d.update(flags)

    values(page, change)
    opened(page)
    words = room_at(page, one).inner_text()
    assert t(page, "programmes.mark." + mark) in words, words
    assert not [o for o in others if t(page, "programmes.mark." + o) in words], words
    assert t(page, "house.state.failed") not in words
    name = told(cell(page, one, "monday")).replace(",", ".")
    assert str(shown[0]["temp"]) in name, name


def test_a_day_off_reads_off_on_its_bar_and_in_words(page, case):
    one = shown_rooms()[0]

    def change(by_id, _):
        by_id[one["id"]]["value"]["program"]["monday"] = [{"temp": 4.5, "until": "24:00"}]
        by_id[one["id"]]["devices"][0]["program"]["monday"] = [{"temp": 4.5, "until": "24:00"}]

    values(page, change)
    opened(page)
    off = t(page, "temp.off")
    day = cell(page, one, "monday")
    assert day.locator("text").text_content() == off
    assert off in told(day) and "4" not in told(day).split(":", 1)[1].split("24")[0]


def test_a_room_gone_at_add_keeps_the_dialog_and_says_so(page, case):
    one, two = shown_rooms()[:2]
    gone = set()

    def change(_, body):
        body["rooms"] = [r for r in body["rooms"] if r["id"] not in gone]

    values(page, change)
    opened(page)
    room_at(page, one).locator("details.week-menu summary").click()
    room_at(page, one).locator(".week-copy").click()
    dialog = page.locator(DIALOG)
    dialog.locator(f"input[name=room][value='{SERIAL}-{two['id']}']").check()
    gone.add(two["id"])
    reread(page)
    dialog.locator(".week-choose").click()
    assert two["name"] in dialog.locator("[role=alert]").inner_text() and not chosen(page)
    dialog.locator(".week-cancel").click()

    cell(page, one, "monday").click()
    field = dialog.locator(".prog-point input[type=number]").first
    field.fill("14.5")
    field.press("Tab")
    dialog.locator(".prog-days .day.dirty").first.wait_for()
    gone.add(one["id"])
    reread(page)
    dialog.locator(".week-choose").click()
    assert one["name"] in dialog.locator("[role=alert]").inner_text()
    assert field.input_value() == "14.5" and not chosen(page), "the edit is kept"


def test_set_for_all_with_only_differences_leaves_the_hidden_rooms(page, case):
    one = shown_rooms()[0]
    with_wall(page, one)
    opened(page)
    page.locator(PAGE + " .house-filters input[name=differing]").check()
    page.locator(PAGE + " .week-set-all-open").click()
    page.locator(DIALOG + " select[name=week]").select_option(index=1)
    page.locator(DIALOG + " .week-choose").click()
    assert {room for room, _, _ in chosen(page)} == {one["id"]}


def test_a_resync_reads_the_values_again(page, case):
    opened(page)
    answered(page)
    with page.expect_response(lambda r: r.url.endswith(f"/cubes/{SERIAL}/config")):
        stream_event(page, "resync", {"cube_serial": SERIAL})


def test_the_same_user_signed_in_again_has_no_choices(page, case, new_context, watch, guard):
    page = own_page(new_context, guard, watch, token=True, ready="started")
    one = shown_rooms()[0]
    opened(page)
    choose_day(page, one, "monday", other_temp(one["value"]["program"]["monday"]))
    sign_out_asked(page)
    sign_in(page, key=True)
    opened(page)
    assert not chosen(page) and page.locator(PAGE + " .house-draft").count() == 0


@pytest.mark.cases("390-en", "390-de")
def test_on_a_phone_a_result_is_one_line_while_something_is_chosen(page, case):
    run_over(page, SERIAL)
    one = shown_rooms()[0]
    run = run_of("done", (one,), "confirmed")
    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config/run",
               lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(run)))
    stub_config_plan(page, (one,), [])
    opened(page)
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    job = page.locator(PAGE + " .house-job")
    job.locator(".house-dismiss").wait_for()
    tall = job.bounding_box()["height"]
    choose_day(page, one, "monday", other_temp(one["value"]["program"]["monday"]))
    assert job.locator("button").count() == 1, "one button"
    assert job.bounding_box()["height"] < min(tall, 60), "one line"
    job.locator(".house-show").click()
    dialog = page.locator(RUN)
    dialog.locator(".house-result-dismiss").click()
    assert page.locator(PAGE + " .house-job").count() == 0
    assert wait_until(page, "!!document.activeElement && document.activeElement !== document.body", 5), "the focus stays"
    run.clear()


@pytest.mark.cases("390-en", "390-de")
@pytest.mark.parametrize("state, room_state, key", (
    ("done", "failed", "house.state.failed"),
    ("done", "unconfirmed", "programmes.mark.unconfirmed"),
    ("aborted", "unsent", "house.head.aborted"),
    ("interrupted", "unsent", "house.head.interrupted"),
    ("done", "confirmed", None),
))
def test_a_phones_short_line_says_that_a_run_did_not_end_well(page, case, state, room_state, key):
    run_over(page, SERIAL)
    one = shown_rooms()[0]
    run = run_of(state, (one,), room_state)
    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config/run",
               lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(run)))
    stub_config_plan(page, (one,), [])
    opened(page)
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    job = page.locator(PAGE + " .house-job")
    job.locator(".house-dismiss").wait_for()
    choose_day(page, one, "monday", other_temp(one["value"]["program"]["monday"]))
    words = job.locator("[role=status]").inner_text()
    short = page.evaluate("([ok]) => t('house.tray.short', {cube: cubeName('%s'), ok, n: 1})" % SERIAL, [int(room_state == "confirmed")])
    said = t(page, key).rstrip(" :\u00a0\u202f") if key else ""
    assert words == short + (" · " + said if said else ""), words
    run.clear()


def test_dismiss_in_the_dialog_leaves_a_running_cubes_progress_open(page, case, two_cubes):
    run_over(page, SERIAL)
    one = shown_rooms()[0]
    ended = run_of("done", (one,), "confirmed")
    going = dict(run_of("running", (one,), "sending"), id="going")
    for serial, run in ((SERIAL, ended), (SECOND, going)):
        safe_route(page, f"**/api/v1/cubes/{serial}/config/run",
                   lambda route, run=run: route.fulfill(status=200, content_type="application/json", body=json.dumps(run)))
    stub_config_plan(page, (one,), [])
    opened(page)
    for serial in (SERIAL, SECOND):
        stream_event(page, "config_run", {"cube_serial": serial})
    page.locator(f"{PAGE} .house-job[data-cube='{SECOND}'] .house-abort").wait_for()
    page.locator(f"{PAGE} .house-job[data-cube='{SERIAL}'] .house-show").click()
    dialog = page.locator(RUN)
    dialog.locator(".house-abort").wait_for()
    dialog.locator(".house-result-dismiss").click()
    dialog.locator(".house-result-dismiss").wait_for(state="detached")
    assert dialog.locator(".house-abort").count() == 1, "the run going stays in view"
    assert wait_until(page, "!!document.activeElement && document.activeElement !== document.body", 5), "the focus stays"
    assert page.locator(f"{PAGE} .house-job[data-cube='{SERIAL}']").count() == 0
    going.clear()
    ended.clear()


def mondays(page, rf):
    """The first temperature of the Monday chosen for the thermostat, None without a choice."""
    kept = page.evaluate("JSON.parse(sessionStorage.getItem('massimo.house.selection') || '{}').choices || []")
    return next((c["value"][0]["temp"] for c in kept if c["rf"] == rf and c["field"] == "program.monday"), None)


def radiator(room):
    return next(d["rf_address"] for d in room["devices"] if d["type"].startswith("radiator"))


def thermostat(page, room, rf):
    return page.locator(f"{ROOMS}[data-room='{room['id']}'] .week-device[data-rf='{rf}']")


def letter(page, room):
    return room_at(page, room).locator(".week-letter").inner_text()


def test_a_week_chosen_for_the_room_stays_the_rooms_with_one_taken_out(page, case):
    one = shown_rooms()[0]
    temp = other_temp(one["value"]["program"]["monday"])
    with_wall(page, one)
    opened(page)
    choose_day(page, one, "monday", temp)
    thermostat(page, one, WALL).locator(".week-back").click()
    assert mondays(page, WALL) is None and mondays(page, radiator(one)) == temp
    assert "→" in letter(page, one), "the room still gets the new week"
    cell(page, one, "monday").click()
    assert float(page.locator(DIALOG + " .prog-point input[type=number]").first.input_value()) == temp, "the editor starts from it"
    page.locator(DIALOG + " .week-cancel").click()
    assert thermostat(page, one, radiator(one)).count() == 0
    thermostat(page, one, WALL).locator(".week-take").click()
    assert mondays(page, WALL) == temp, "the new Monday"
    assert "→" in letter(page, one)
    assert thermostat(page, one, WALL).count() == 1 and thermostat(page, one, radiator(one)).count() == 0


def two_walls(change):
    """change of two wall thermostats' values: the second's Monday its own."""
    change[WALL2]["program"]["monday"] = [{"temp": 11.5, "until": "24:00"}]


def test_a_week_given_to_the_room_stays_it_with_one_taken_back(page, case):
    one = shown_rooms()[0]
    rt = radiator(one)
    stub_config_plan(page, (one,), [])
    with_wall(page, one, walls=(WALL, WALL2), change=two_walls)
    opened(page)
    thermostat(page, one, WALL).locator(".week-give").click()
    thermostat(page, one, rt).wait_for(state="detached")
    assert mondays(page, rt) == 9.5 and mondays(page, WALL2) == 9.5
    cell(page, one, "monday").wait_for()
    thermostat(page, one, WALL2).locator(".week-back").click()
    assert "→" in letter(page, one)
    thermostat(page, one, WALL2).locator(".week-take").click()
    assert mondays(page, WALL2) == 9.5


def test_one_thermostats_own_choice_is_not_the_rooms(page, case):
    one = shown_rooms()[0]
    stub_config_plan(page, (one,), [])
    with_wall(page, one, walls=(WALL, WALL2), change=two_walls)
    opened(page)
    for rf in (WALL, WALL2):
        thermostat(page, one, rf).locator(".week-take").click()
        assert "→" not in letter(page, one), "the room keeps its week"
    assert thermostat(page, one, radiator(one)).count() == 0


def sunday_of_the_radiator(rt):
    def change(by_rf):
        by_rf[rt]["program"]["sunday"] = [{"temp": 7.5, "until": "24:00"}]
    return change


def test_the_rooms_only_radiator_taken_back_gets_the_rooms_new_week(page, case):
    one = shown_rooms()[0]
    rt = radiator(one)
    temp = other_temp(one["value"]["program"]["monday"])
    stub_config_plan(page, (one,), [])
    with_wall(page, one, change=sunday_of_the_radiator(rt))
    opened(page)
    choose_day(page, one, "monday", temp)
    thermostat(page, one, rt).locator(".week-back").click()
    assert mondays(page, rt) is None and mondays(page, WALL) == temp
    assert "→" in letter(page, one)
    thermostat(page, one, rt).locator(".week-take").click()
    assert mondays(page, rt) == temp


def test_without_a_choice_for_the_room_left_its_week_is_the_present_one(page, case):
    """The wall thermostat takes the new week for itself; with the radiator
    thermostat taken back too, the room keeps its week."""
    one = shown_rooms()[0]
    rt = radiator(one)
    temp = other_temp(one["value"]["program"]["monday"])
    stub_config_plan(page, (one,), [])
    with_wall(page, one, change=sunday_of_the_radiator(rt))
    opened(page)
    choose_day(page, one, "monday", temp)
    thermostat(page, one, WALL).locator(".week-back").click()
    thermostat(page, one, WALL).locator(".week-take").click()
    thermostat(page, one, rt).locator(".week-back").click()
    assert mondays(page, WALL) == temp and mondays(page, rt) is None
    assert "→" not in letter(page, one)


# --- who is limited to apartments (AP Apartments D73-A) ------------------

HOUSE_ROUTE = re.compile(r"/api/v1/cubes/[^/]+/config(?:/|\?|$)")


@pytest.mark.parametrize("role", ("guest", "resident"))
def test_a_user_limited_to_apartments_has_no_week_programmes(new_context, guard, watch, case, after_pages, role):
    """A guest and a limited resident: the page's address shows the rooms,
    and no read of the Cube's values or runs is asked for at all."""
    if role == "resident":  # one who may set its rooms up
        role = "res-" + own_id()[:12]
        api_call("POST", "api/v1/roles", {"key": role, "capabilities": ["read", "setpoint", "configure"]})
    s = GuestSet(case, after_pages, 1, role=role)
    if role != "guest":
        after_pages(lambda: remove_role(role))  # once its user is gone
    s.stay(0)
    page = s.page(new_context, guard, watch)
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    page.evaluate("() => { location.hash = '#programmes'; }")
    answered(page)
    assert not page.locator(PAGE).is_visible(), "no page"
    page.reload()
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    answered(page)
    assert not page.locator(PAGE).is_visible(), "no page after a load either"
    assert page.locator(ROOMS).count() == 0
    asked = [u for _, u in page.requests if HOUSE_ROUTE.search(u)]
    assert not asked, asked


def test_a_user_limited_meanwhile_loses_the_week_programmes(page, case):
    """Limited while the page is shown with a choice made, a run going and its
    progress open: all of it goes at once, and an answer on its way is
    dropped, also once the limit is lifted."""
    one = shown_rooms()[0]
    me = api_call("GET", "api/v1/me")
    going = run_of("running", [one], "pending")
    run = [{"state": "none"}]
    held = {"/config/run": [], "/config": []}
    holding = []

    def answer(tail, body):
        def handle(route):
            if holding:
                held[tail].append(route)
            else:
                route.fulfill(status=200, content_type="application/json", body=json.dumps(body()))
        return handle

    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config/run", answer("/config/run", lambda: run[0]))
    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config", answer("/config", overview))
    opened(page)
    choose_day(page, one, "monday", other_temp(one["value"]["program"]["monday"]))
    assert chosen(page), "a choice"
    run[0] = going
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    page.locator(PAGE + " .house-job").wait_for()
    page.locator(PAGE + " .house-show").click()
    page.locator(RUN).wait_for()

    holding.append(True)
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    stream_event(page, "config", {"cube_serial": SERIAL})
    assert wait_held(page, held["/config/run"]) and wait_held(page, held["/config"]), "both reads are on their way"
    limited = dict(me, scope={"apartments": []})
    routed = safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(limited)))
    page.evaluate("loadMe()")
    assert wait_until(page, "location.hash !== '#programmes' && !!document.querySelector('#stay-none')", 15), "the page is left"
    assert page.locator(RUN).count() == 0 and page.locator(ROOMS).count() == 0 and page.locator(PAGE + " .house-job").count() == 0
    assert page.evaluate("sessionStorage.getItem('massimo.house.selection')") is None, "nothing chosen is kept"
    late = [(held["/config/run"].pop(), going), (held["/config"].pop(), overview())]
    for route, body in late:
        released(page, route, status=200, content_type="application/json", body=json.dumps(body))
    answered(page, held=held["/config/run"] + held["/config"])

    # the limit lifted, the run's read not answered yet: nothing of before is there
    page.unroute("**/api/v1/me", routed)
    page.evaluate("loadMe()")
    assert wait_until(page, "!state.me.scope && state.cubes.length > 0", 15), "the Cubes again"
    opened_now = "() => { MassimoParts.pages.showView('programmes'); }"
    page.evaluate(opened_now)
    page.locator(PAGE + " .week-cube").first.wait_for()
    assert page.locator(ROOMS).count() == 0, "no rooms kept from the late answer"
    assert page.locator(PAGE + " .house-job").count() == 0, "no run kept from the late answer"
    assert page.locator(PAGE + " .week-pending").count() == 0 and page.locator(RUN).count() == 0
    holding.clear()
    for tail, routes in held.items():
        for route in routes:
            route.fulfill(status=200, content_type="application/json", body=json.dumps(overview() if tail == "/config" else {"state": "none"}))


def test_a_run_holds_the_tiles_of_its_cube_in_an_apartments_view(page, case, two_cubes, after_pages):
    """In an apartment's view a room's settings are held by a run of the Cube
    the room is on, never by one of the Cube seen last."""
    _, uid, rooms = apartment_with_rooms(case, after_pages, "run", "Casa")
    going = {SERIAL: {"state": "none"}, SECOND: {"state": "none"}}
    for serial in going:
        safe_route(page, f"**/api/v1/cubes/{serial}/config/run",
                   lambda route, sn=serial: route.fulfill(status=200, content_type="application/json", body=json.dumps(going[sn])))
    look_at_cube(page, SECOND)
    choose_apartment(page, uid)
    room = rooms[0]
    tile = apartment_tile(page, room["room_uid"])
    tile.wait_for()
    form = config_tab(tile, "temps")
    send = form.locator("button[type=submit]")

    def runs(serial):
        going[serial] = run_of("running", [], "pending")
        stream_event(page, "config_run", {"cube_serial": serial})

    field = form.locator("input[name=eco_temp]")
    field.fill(str(float(field.input_value()) + 0.5))
    field.press("Tab")
    runs(SECOND)
    answered(page)
    assert send.get_attribute("aria-disabled") is None, "a run of the Cube seen last does not hold it"
    runs(SERIAL)
    assert wait_until(page, "!!document.querySelector('.config-body button[type=submit][aria-disabled=true]')", 20), "its own Cube's does"
    writes = []
    page.on("request", lambda r: writes.append(r.url) if r.method == "PUT" else None)
    send.click(force=True)
    page.locator(".float.house-lock").wait_for()
    assert not writes, writes


@pytest.mark.parametrize("view", ("programmes", "roomsettings"))
def test_the_budgets_bars_stand_in_one_column(page, case, two_cubes, view):
    page.evaluate(f"MassimoParts.pages.showView('{view}')")
    lines = page.locator(f"#{view} .budget-line")
    lines.nth(1).wait_for(state="attached")
    edges = lines.evaluate_all("""(ls) => ls.map((l) => [".budget-name", ".budget-bar", ".budget-words"].map((c) => {
      const r = l.querySelector(c).getBoundingClientRect(); return [Math.round(r.left), Math.round(r.right)]; }))""")
    names, bars, words = zip(*edges)
    assert len({tuple(b) for b in bars}) == 1 and len({n[0] for n in names}) == 1 and len({w[1] for w in words}) == 1, f"three columns: {edges}"
    assert all(n[1] <= b[0] and b[1] <= w[0] for n, b, w in edges), f"side by side: {edges}"


def test_the_filter_says_that_no_thermostat_differs_from_its_room(page, case):
    opened(page)
    box = page.locator(PAGE + " .house-filters label", has=page.locator("input[name=differing]"))
    assert box.inner_text().strip() == t(page, "programmes.onlyDiffering")
    box.locator("input").check()
    assert t(page, "programmes.noDifference") in page.locator(PAGE + " .week-cube").inner_text()


def results_of(page, *runs):
    """The page with a stubbed result for each (Cube, run)."""
    for serial, run in runs:
        safe_route(page, f"**/api/v1/cubes/{serial}/config/run",
                   lambda route, run=run: route.fulfill(status=200, content_type="application/json", body=json.dumps(run)))
    opened(page)
    for serial, _ in runs:
        stream_event(page, "config_run", {"cube_serial": serial})
    answered(page)


@pytest.mark.clock
def test_a_confirmed_result_leaves_by_itself_and_no_other(page, case, two_cubes):
    """Ten minutes, on its Dismiss; the time runs on over a reload, a focus
    elsewhere stays, and a result with a room not confirmed stays."""
    run_over(page, SERIAL)
    one = shown_rooms()[0]
    results_of(page, (SERIAL, dict(run_of("done", (one,), "confirmed"), id="all")), (SECOND, dict(run_of("done", (one,), "unconfirmed"), id="not")))
    leaves = page.locator(f"{PAGE} .house-job[data-cube='{SERIAL}']")
    stays = page.locator(f"{PAGE} .house-job[data-cube='{SECOND}']")
    leaves.locator(".house-left-time").wait_for()
    stays.wait_for()
    assert re.fullmatch(r"(10:00|9:\d\d)", leaves.locator(".house-left-time").inner_text().strip())
    assert stays.locator(".house-left-time").count() == 0, "a room not confirmed: it stays"
    page.clock.fast_forward(5 * 60 * 1000)
    page.reload()
    opened(page)
    for serial in (SERIAL, SECOND):
        stream_event(page, "config_run", {"cube_serial": serial})
    assert re.fullmatch(r"[45]:\d\d", leaves.locator(".house-left-time").inner_text().strip()), "the time ran on"
    page.locator(PAGE + " input[name=differing]").focus()
    page.clock.fast_forward(6 * 60 * 1000)
    leaves.wait_for(state="detached")
    assert page.evaluate("document.activeElement.name") == "differing", "the focus stays"
    assert stays.count() == 1


@pytest.mark.cases("1100-en", "1100-de")
def test_the_results_stand_in_columns_with_their_start(page, case, two_cubes):
    run_over(page, SERIAL)
    rooms = shown_rooms()
    results_of(page, (SERIAL, dict(run_of("done", rooms[:3], "unconfirmed"), id="a")), (SECOND, dict(run_of("done", rooms[:1], "confirmed"), id="b")))
    jobs = page.locator(PAGE + " .house-job")
    page.locator(PAGE + " .house-dismiss").nth(1).wait_for()
    lefts = jobs.evaluate_all("""(js) => js.map((j) => [".house-job-name", ".house-job-words", ".house-job-started", ".house-show", ".house-tray-undo", ".house-dismiss"]
      .map((c) => Math.round(j.querySelector(c).getBoundingClientRect().left)))""")
    assert lefts[0] == lefts[1] and lefts[0] == sorted(lefts[0]), f"six columns: {lefts}"
    when = page.evaluate("t('house.tray.started', {when: MassimoParts.fmtShortTime(Date.parse('2026-01-01T00:00:00Z'))})")
    assert jobs.first.locator(".house-job-started").inner_text() == when
