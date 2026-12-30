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

import pytest

from conftest import CONTROL, TOKEN, api_call
from helpers import (answered, ax_name, axe_results, budget_of, control, focus_awaited, hold, load_cubes, own_page, plan_of, released,
                     run_over, safe_route, settled, sign_in, sign_off, sign_out_asked, stream_event, wait_held, wait_until)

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


def with_wall(page, room, week=None, serial=SERIAL, gone=None):
    """The reads of the rooms and their values answered with a wall
    thermostat beside the room's radiator thermostat, its week the given
    one (another Monday by default), until gone is set."""
    gone = gone if gone is not None else {}

    def values(route):
        body = api_call("GET", f"api/v1/cubes/{serial}/config")
        r = next(x for x in body["rooms"] if x["id"] == room["id"])
        wall = copy.deepcopy(r["devices"][0])
        wall.update(rf_address=WALL, name="Wall", type="wall_thermostat", pending=[], unconfirmed=[])
        wall["program"] = week or dict(wall["program"], monday=[{"temp": 9.5, "until": "24:00"}])
        if not gone.get("now"):
            r["devices"].append(wall)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    def rooms(route):
        body = api_call("GET", route.request.url.split("/", 3)[3])
        r = next(x for x in body if x["id"] == room["id"])
        r["devices"] = [d for d in r["devices"] if not d.get("virtual")]  # no virtual wall thermostat to hold back
        if not gone.get("now"):
            r["devices"].append(dict(copy.deepcopy(r["devices"][0]), rf_address=WALL, name="Wall", type="wall_thermostat"))
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    safe_route(page, f"**/api/v1/cubes/{serial}/config", values)
    safe_route(page, f"**/api/v1/cubes/{serial}/rooms?devices=all", rooms)
    page.evaluate("async () => { await loadRooms(); }")
    return gone


def stub_plan(page, rooms, asked):
    def plan(route):
        asked.append(route.request.post_data_json)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(plan_of(*rooms)))
    safe_route(page, "**/api/v1/cubes/*/config/plan", plan)


def planning(page):
    """The answer of the next plan the page asks."""
    return page.expect_response(lambda r: r.url.endswith("/config/plan"))


def test_the_table_shows_the_servers_weeks_and_letters(page, case, watch):
    """A row per room, each day with its temperatures in words, equal weeks
    under one letter which the legend explains."""
    one, two = shown_rooms()[:2]
    before = two["value"]["program"]
    api_call("PUT", f"{CUBE}/rooms/{two['id']}/program", one["value"]["program"], seconds=60)
    try:
        opened(page)
        assert page.locator(ROOMS).count() == len(shown_rooms()), "every room with a thermostat"
        name = cell(page, one, "monday").get_attribute("aria-label")
        assert one["name"] in name and one["value"]["program"]["monday"][0]["until"] in name, name
        letters = [room_at(page, r).locator(".week-letter").inner_text() for r in (one, two)]
        assert wait_until(page, "true", 1) and letters[0] == letters[1], f"equal weeks, one letter: {letters}"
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
        assert t(page, "programmes.notSent") in row.inner_text(), "in words"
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
        held, last = settled(page, lambda: cell(page, one, "monday").get_attribute("aria-label"),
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


def test_a_thermostat_that_differs_has_its_own_row(page, case):
    """Take the room's chooses the room's week for it, Give it to the room
    its week for the others, Take back neither; the focus stays on the row,
    and Only differences leaves this room."""
    one = shown_rooms()[0]
    rf = one["devices"][0]["rf_address"]
    asked = []
    stub_plan(page, (one,), asked)
    with_wall(page, one)
    opened(page)
    row = page.locator(f"{ROOMS}[data-room='{one['id']}'] .week-device[data-rf='{WALL}']")
    row.wait_for()
    assert "WT Wall" in row.inner_text() and t(page, "dayShort.monday") in row.inner_text(), row.inner_text()

    for press, chosen_for in ((".week-take", WALL), (".week-give", rf)):
        with planning(page):
            row.locator(press).click()
        assert focus_awaited(page, f".week-device[data-rf='{WALL}'] .week-back"), "the focus is on the row's Take back"
        assert [(c["room_id"], c.get("rf_address"), sorted(c["set"]["program"])) for c in asked[-1]["changes"]] == [(one["id"], chosen_for, ["monday"])], asked[-1]
        assert page.locator(PAGE + " .house-draft").count() == 1
        row.locator(".week-back").click()
        assert page.locator(PAGE + " .house-draft").count() == 0, "taken back"
        assert focus_awaited(page, f".week-device[data-rf='{WALL}'] .week-take"), "the focus stays in the row"

    page.locator(PAGE + " .house-filters input[name=differing]").check()
    assert page.locator(ROOMS).count() == 1, "only the room that differs"


def test_a_week_for_a_room_is_written_once_and_a_gone_device_named(page, case):
    """A day chosen alike for both thermostats of a room is one change for
    the room; a chosen thermostat that left its room is named and its
    choice taken away."""
    one = shown_rooms()[0]
    asked = []
    stub_plan(page, (one,), asked)
    gone = with_wall(page, one, week=one["value"]["program"])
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
    name = lambda: cell(page, one, "monday").get_attribute("aria-label").replace(",", ".")
    held_newer, last = settled(page, name, lambda got: "28.5" in got, 20)
    assert held_newer, f"the newer answer stays: {last}"
    answered(page)
    assert "28.5" in name(), name()


def test_nothing_is_read_while_the_page_is_not_shown(page, case):
    opened(page)
    answered(page)
    page.evaluate("MassimoParts.pages.showView('tiles')")
    reads = []
    page.on("request", lambda r: reads.append(r.url) if r.url.split("?")[0].endswith("/config") else None)
    stream_event(page, "config", {"cube_serial": SERIAL})
    stream_event(page, "metadata", {"cube_serial": SERIAL})
    answered(page)
    assert not reads, reads
    opened(page)
    answered(page)
    assert len(reads) == 1, f"read as it is shown: {reads}"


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


@pytest.fixture
def two_cubes(page, after_pages):
    """A second Cube with the same room numbers, its rooms, values and run the test's: its Monday is 9.5 all day."""
    first = api_call("GET", CUBE + "/rooms?devices=all")
    second = copy.deepcopy(first)
    values = overview()
    for r in values["rooms"]:
        r["name"] = "Second " + r["name"]
        for d in r["devices"]:
            d["program"]["monday"] = [{"temp": 9.5, "until": "24:00"}]
        if r.get("value"):
            r["value"]["program"]["monday"] = [{"temp": 9.5, "until": "24:00"}]
    for r in second:
        r["name"] = "Second " + r["name"]

    def answer(body):
        return lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    base = f"**/api/v1/cubes/{SECOND}"
    safe_route(page, base + "/rooms?devices=all", answer(second))
    safe_route(page, base + "/devices?devices=real", answer([]))
    safe_route(page, base + "/config/run", answer({"state": "none"}))
    safe_route(page, base + "/config", answer(values))
    api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
    after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + SECOND))
    load_cubes(page)
    assert wait_until(page, f"roomsOfCube('{SECOND}').length > 0", 20), "the second Cube's rooms"
    return values


def test_two_cubes_with_the_same_rooms_never_mix(page, case, two_cubes):
    one = shown_rooms()[0]
    asked = []
    stub_plan(page, (one,), asked)
    opened(page)
    page.locator(f"{ROOMS}[data-cube='{SECOND}']").first.wait_for()
    assert "9.5" not in cell(page, one, "monday").get_attribute("aria-label").replace(",", ".")
    assert "9.5" in cell(page, one, "monday", SECOND).get_attribute("aria-label").replace(",", ".")
    choose_day(page, one, "monday", 14.5)
    assert room_at(page, one).locator(".week-pending").count() == 1
    assert room_at(page, one, SECOND).locator(".week-pending").count() == 0, "the other Cube's room of that number has no choice"

    cube = page.locator(PAGE + " .house-filters select[name=cube]")
    cube.select_option(SECOND)
    assert page.locator(f"{ROOMS}[data-cube='{SERIAL}']").count() == 0
    assert page.evaluate("location.hash") == "#programmes?cube=" + SECOND
    assert page.evaluate("tn('house.tray.hidden', 1)") in page.locator(PAGE + " .house-tray").inner_text(), "what the filter hides is counted"
    assert page.locator(PAGE + " .budget-line").count() == 2, "a Cube with a choice keeps its line"


def test_a_page_that_follows_one_cube_shows_the_headers(page, case, two_cubes):
    """With cubes_loaded "one" (GET /healthz, stubbed) the page shows the
    Cube of the header alone, the one its address names, and offers none."""
    health = dict(api_call("GET", "healthz"), cubes_loaded="one")
    safe_route(page, "**/healthz", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(health)))
    page.evaluate("async () => { await checkVersion(); }")
    opened(page)
    assert page.locator(PAGE + " .week-cube").count() == 1
    assert page.locator(PAGE + " .house-filters select[name=cube]").count() == 0
    assert page.evaluate("location.hash") == "#programmes?cube=" + SERIAL
    page.evaluate(f"selectCube('{SECOND}')")
    page.locator(f"{ROOMS}[data-cube='{SECOND}']").first.wait_for()
    assert page.locator(f"{ROOMS}[data-cube='{SERIAL}']").count() == 0
    assert page.evaluate("location.hash") == "#programmes?cube=" + SECOND
    page.evaluate(f"selectCube('{SERIAL}')")


def chosen(page):
    """The changes the tab's selection holds, as (room, radio address, day)."""
    kept = page.evaluate("JSON.parse(sessionStorage.getItem('massimo.house.selection') || '{}').choices || []")
    return {(c["room"], c["rf"], c["field"].split(".")[1]) for c in kept}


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
    assert t(page, "programmes.notSent") in room_at(page, two).inner_text()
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
