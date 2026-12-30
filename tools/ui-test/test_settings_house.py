# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page Settings (AP HouseSettings, Block 7): a card per setting with a
badge per value and a line per Cube, room and device; Set all, Set others
like this and Reset, the refusals, the filter, the offset of each device,
a wall thermostat's display, the key lock's capability, the selection it
shares with Week programmes, a run to the fake Cube, the lock, two Cubes, a
page that follows one Cube, a phone, the keyboard, another user and a late
answer. The values are the server's, of the fake Cube; a second Cube and
wall thermostats are the test's stubs, on placeholder numbers."""
import copy
import json

import pytest

from conftest import CONTROL, TOKEN, api_call
from helpers import (answered, axe_results, budget_of, control, focus_awaited, hold, house_choices, own_page, page_text, plan_of, planning, released,
                     run_over, safe_route, said_n, settled, sign_in, sign_off, sign_out_asked, stream_event, stub_me, stub_config_plan, unhold, wait_held,
                     wait_until, with_wall)

SERIAL = "KEQ0000100"
SECOND = "KEQ0000101"
CUBE = f"api/v1/cubes/{SERIAL}"
WALL = "0a0999"
PAGE = "#roomsettings"
RUN = "dialog.house-dialog[open]"

pytestmark = pytest.mark.skipif(not (CONTROL and TOKEN), reason="no control of the fake Cube")


def rooms():
    """The server's rooms with a thermostat."""
    return [r for r in api_call("GET", CUBE + "/config")["rooms"] if r["devices"]]


def rt(room):
    return room["devices"][0]["rf_address"]


def opened(page, card=None):
    page.evaluate("MassimoParts.pages.showView('roomsettings')")
    page.locator(PAGE + " [data-card='comfort_temp']").wait_for()
    if card:
        unfold(page, card)


def the_card(page, card):
    return page.locator(f"{PAGE} [data-card='{card}']")


def unfold(page, card):
    the_card(page, card).locator(".section-fold").click()
    the_card(page, card).locator(".sd-body").wait_for()


def key_of(card, room, serial=SERIAL, rf=None):
    return f"e|{card}|{serial}-{room['id']}" + (f"|{rf}" if rf else "")


def box(page, key):
    return page.locator(f"{PAGE} [data-key='{key}']")


def menu(page, key):
    """The menu of the badge or entry of key, opened."""
    box(page, key).locator("summary").click()
    items = box(page, key).locator(".menu-items")
    items.locator("button").first.wait_for()
    return items


def head(card, value):
    return f"h|{card}|{json.dumps(value)}"


def entry_text(page, key):
    return box(page, key).text_content()


def other(items, value):
    items.locator(".sd-number input").fill(str(value))
    items.locator(".sd-number .sd-set").click()


def chosen(page):
    """The tab's selection, as (serial, room, radio address, field, value)."""
    return {(c["serial"], c["room"], c["rf"], c["field"], c["value"]) for c in house_choices(page)}


def fmt(page, value):
    return page.evaluate("(v) => fmtSetpoint(v)", value)


def no_violations(page):
    results = axe_results(page, context=PAGE)
    assert not results.response["violations"], [(v["id"], [n["target"] for n in v["nodes"]][:3]) for v in results.response["violations"]]


def test_the_heads_count_the_values_and_a_mixed_room_is_unfolded(page, case, watch):
    """A badge per comfort temperature with its count; the Cube mixed; a room
    whose wall thermostat differs says mixed, is unfolded and names the one
    that differs; the other room has one badge."""
    all_rooms = rooms()
    one, two = all_rooms[0], all_rooms[1]
    with_wall(page, one, change=lambda by_rf: by_rf[WALL]["config"].update(comfort_temp=17.0, display_actual=False))
    opened(page, "comfort_temp")
    for value in {d["config"]["comfort_temp"] for r in all_rooms for d in r["devices"]}:
        count = sum(d["config"]["comfort_temp"] == value for r in all_rooms for d in r["devices"])
        assert box(page, head("comfort_temp", value)).locator(".sd-hb-count").inner_text() == str(count), value
    assert box(page, head("comfort_temp", 17)).locator(".sd-hb-count").inner_text() == "1", "the wall thermostat's"
    assert page_text(page, "roomsettings.mixed") in entry_text(page, f"e|comfort_temp|{SERIAL}")
    assert page_text(page, "roomsettings.mixed") in entry_text(page, key_of("comfort_temp", one))
    assert page_text(page, "roomsettings.differs") in entry_text(page, key_of("comfort_temp", one, rf=WALL))
    assert page_text(page, "roomsettings.differs") not in entry_text(page, key_of("comfort_temp", one, rf=rt(one)))
    assert the_card(page, "comfort_temp").locator(f".sd-room[data-room='{two['id']}'] .sd-unfold").count() == 0
    fold = the_card(page, "comfort_temp").locator(f".sd-room[data-room='{one['id']}'] .sd-unfold")
    fold.click()
    assert box(page, key_of("comfort_temp", one, rf=WALL)).count() == 0, "folded"
    fold.click()
    menu(page, key_of("comfort_temp", one))
    no_violations(page)


def test_a_wall_thermostat_has_a_display_and_is_left_out_elsewhere(page, case):
    one = rooms()[0]
    with_wall(page, one, change=lambda by_rf: by_rf[WALL]["config"].update(display_actual=False))
    opened(page, "display_actual")
    assert page_text(page, "roomsettings.displaySet") in entry_text(page, key_of("display_actual", one))
    assert the_card(page, "display_actual").locator(".sd-room").count() == 1, "only the room with a WT"
    unfold(page, "window_open_minutes")
    assert said_n(page, "roomsettings.wallsLeftOut", 1) in the_card(page, "window_open_minutes").inner_text()
    assert box(page, f"e|window_open_minutes|{SERIAL}-{one['id']}").count() == 1
    assert box(page, f"e|window_open_minutes|{SERIAL}-{one['id']}|{WALL}").count() == 0


def test_others_are_set_like_this_for_a_room_a_cube_and_all(page, case, two_cubes):
    one = rooms()[0]
    stub_config_plan(page, (rooms()[0],), [])
    last = rooms()[-1]
    value = last["devices"][0]["config"]["comfort_temp"]
    others = [r for r in rooms() if r["devices"][0]["config"]["comfort_temp"] != value]
    assert others, "a room with another comfort temperature"
    opened(page, "comfort_temp")
    box(page, key_of("comfort_temp", last, SECOND)).wait_for()

    items = menu(page, key_of("comfort_temp", last))
    items.locator(".sd-like", has_text=page_text(page, "roomsettings.thisCube")).click()
    assert chosen(page) == {(SERIAL, r["id"], rt(r), "comfort_temp", value) for r in others}
    page.locator(PAGE + " .house-reset").click()
    assert not chosen(page)

    items = menu(page, key_of("comfort_temp", last))
    items.locator(".sd-like", has_text=page_text(page, "house.allCubes")).click()
    assert chosen(page) == {(s, r["id"], rt(r), "comfort_temp", value) for r in others for s in (SERIAL, SECOND)}
    page.locator(PAGE + " .house-reset").click()

    with_wall(page, one, change=lambda by_rf: by_rf[WALL]["config"].update(comfort_temp=17.0))
    stream_event(page, "config", {"cube_serial": SERIAL})
    wall = key_of("comfort_temp", one, rf=WALL)
    box(page, wall).wait_for()
    items = menu(page, wall)
    items.locator(".sd-like", has_text=page_text(page, "roomsettings.thisRoom")).click()
    assert chosen(page) == {(SERIAL, one["id"], rt(one), "comfort_temp", 17)}


def test_set_all_takes_the_rooms_of_the_filter(page, case, two_cubes):
    stub_config_plan(page, (rooms()[0],), [])
    last = rooms()[-1]
    value = last["devices"][0]["config"]["comfort_temp"]
    others = [r for r in rooms() if r["devices"][0]["config"]["comfort_temp"] != value]
    opened(page, "comfort_temp")
    box(page, key_of("comfort_temp", last, SECOND)).wait_for()
    cube = page.locator(PAGE + " .house-filters select[name=cube]")
    cube.select_option(SECOND)
    button = menu(page, head("comfort_temp", value)).locator(".sd-set-all")
    assert said_n(page, "roomsettings.setAll", len(rooms()), value=fmt(page, value)) in button.inner_text()
    assert page_text(page, "roomsettings.onlyShown") in button.inner_text()
    button.click()
    assert chosen(page) == {(SECOND, r["id"], rt(r), "comfort_temp", value) for r in others}
    assert wait_until(page, f"location.hash === '#roomsettings?cube={SECOND}'", 5), "the address follows the filter"
    cube.select_option(SERIAL)
    assert said_n(page, "roomsettings.devicesHidden", len(others)) in the_card(page, "comfort_temp").locator(".sd-pill").inner_text()
    assert said_n(page, "house.tray.hidden", len(others)) in page.locator(PAGE + " .house-tray").inner_text()


def test_a_value_filtered_by_marks_who_has_it(page, case):
    all_rooms = rooms()
    last = all_rooms[-1]
    value = last["devices"][0]["config"]["comfort_temp"]
    opened(page, "comfort_temp")
    menu(page, head("comfort_temp", value)).locator(".sd-filter").click()
    assert page_text(page, "roomsettings.match.full") in entry_text(page, key_of("comfort_temp", last))
    assert page_text(page, "roomsettings.match.none") in entry_text(page, key_of("comfort_temp", all_rooms[0]))
    assert page_text(page, "roomsettings.match.part") in entry_text(page, f"e|comfort_temp|{SERIAL}")
    assert box(page, key_of("comfort_temp", last)).locator(".sd-match-full").count() == 1, "a mark, not the colour alone"
    assert page_text(page, "roomsettings.filtering") in entry_text(page, head("comfort_temp", value))
    no_violations(page)
    menu(page, head("comfort_temp", value)).locator(".sd-filter").click()
    assert page_text(page, "roomsettings.match.none") not in the_card(page, "comfort_temp").text_content()


def test_a_value_is_chosen_and_reset(page, case):
    one = rooms()[0]
    now = one["devices"][0]["config"]["comfort_temp"]
    opened(page, "comfort_temp")
    key = key_of("comfort_temp", one)
    other(menu(page, key), 19)
    assert chosen(page) == {(SERIAL, one["id"], rt(one), "comfort_temp", 19)}
    text = entry_text(page, key)
    assert fmt(page, 19) in text and page_text(page, "roomsettings.now", value=fmt(page, now)) in text and page_text(page, "roomsettings.notSent") in text, text
    assert box(page, head("comfort_temp", 19)).locator(".sd-hb-count").inner_text() == "1", "once sent"
    assert focus_awaited(page, f"{PAGE} [data-key='{key}'] summary"), "back at the opener"
    menu(page, key).locator(".sd-reset").click()
    assert not chosen(page)
    assert page_text(page, "roomsettings.notSent") not in entry_text(page, key)


def test_a_value_out_of_range_or_across_the_other_bound_is_refused(page, case):
    """A range and a minimum above the maximum are refused in the menu, at
    Reset too, and nothing changes."""
    low = next(r for r in rooms() if r["devices"][0]["config"]["max_setpoint"] < 30)
    top = low["devices"][0]["config"]["max_setpoint"]
    opened(page, "min_setpoint")
    key = key_of("min_setpoint", low)
    items = menu(page, key)
    other(items, 31)
    assert "31" in items.locator(".sd-refused").inner_text()
    other(items, top + 1)
    assert page_text(page, "roomsettings.minAbove", value=fmt(page, top + 1), other=fmt(page, top), device=low["devices"][0]["name"]) \
        == items.locator(".sd-refused").inner_text()
    assert not chosen(page), "nothing taken"
    page.keyboard.press("Escape")

    unfold(page, "max_setpoint")
    other(menu(page, key_of("max_setpoint", low)), 30.5)
    unfold(page, "min_setpoint")
    other(menu(page, key), top + 1)
    unfold(page, "max_setpoint")
    items = menu(page, key_of("max_setpoint", low))
    items.locator(".sd-reset").click()
    assert items.locator(".sd-refused").is_visible(), "the maximum may not go below the minimum chosen"
    assert (SERIAL, low["id"], rt(low), "max_setpoint", 30.5) in chosen(page), "the choice stays"


def test_the_offset_is_set_for_a_device_alone(page, case):
    one = rooms()[0]
    stub_config_plan(page, (rooms()[0],), [])
    with_wall(page, one)
    opened(page, "temp_offset")
    items = menu(page, head("temp_offset", 0))
    assert items.locator(".sd-set-all").count() == 0
    page.keyboard.press("Escape")
    the_card(page, "temp_offset").locator(f".sd-room[data-room='{one['id']}'] .sd-unfold").click()
    assert box(page, key_of("temp_offset", one)).locator("summary").count() == 0, "a room's offset is no button"
    items = menu(page, key_of("temp_offset", one, rf=WALL))
    assert items.locator(".sd-like").count() == 0
    other(items, 1.5)
    assert chosen(page) == {(SERIAL, one["id"], WALL, "temp_offset", 1.5)}


def test_without_lock_the_key_lock_shows_values_and_no_choice(page, case):
    one = rooms()[0]
    opened(page, "locked")
    assert box(page, key_of("locked", one)).locator("summary").count() == 1
    stub_me(page, ["read", "preferences", "setpoint", "configure", "notifications"])
    assert box(page, key_of("locked", one)).locator("summary").count() == 0
    assert page_text(page, "roomsettings.lockOff") in entry_text(page, key_of("locked", one))
    items = menu(page, head("locked", False))
    assert items.locator(".sd-filter").count() == 1 and items.locator(".sd-set-all").count() == 0


def test_a_room_of_two_thermostats_is_written_once(page, case):
    one = rooms()[0]
    with_wall(page, one)
    asked = []
    opened(page, "comfort_temp")

    def plan(route):
        asked.append(route.request.post_data_json)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(plan_of(one)))

    safe_route(page, "**/api/v1/cubes/*/config/plan", plan)
    with planning(page):
        other(menu(page, key_of("comfort_temp", one)), 19)
    assert asked[-1] == {"changes": [{"room_id": one["id"], "set": {"comfort_temp": 19}}]}


def test_the_two_pages_share_the_selection(page, case):
    one = rooms()[0]
    opened(page, "comfort_temp")
    other(menu(page, key_of("comfort_temp", one)), 19)
    selected = page_text(page, "house.tray.selected", devices=said_n(page, "house.devices", 1), rooms=said_n(page, "house.inRooms", 1))
    the_card(page, "comfort_temp").page.locator(PAGE + " a.sd-week").click()
    page.locator("#programmes .week-row").first.wait_for()
    assert selected in page.locator("#programmes .house-tray").inner_text()
    opened(page)
    assert selected in page.locator(PAGE + " .house-tray").inner_text()
    assert page.locator(PAGE + " .sd-body").count() == 1, "the card stays open"


def test_comfort_for_a_cube_is_one_command_per_room_and_keeps_each_offset(page, case):
    """The run sends one radiogram per room, each thermostat keeping the
    offset it has."""
    run_over(page, SERIAL)
    before = rooms()
    first = before[0]
    offsets = lambda: {d["rf_address"]: d["config"]["temp_offset"] for r in rooms() for d in r["devices"]}
    api_call("PUT", f"api/v1/cubes/{SERIAL}/devices/{rt(first)}/config", {"temp_offset": 1.0}, seconds=60)
    try:
        had = offsets()
        opened(page, "comfort_temp")
        items = menu(page, f"e|comfort_temp|{SERIAL}")
        other(items, 19)
        assert len(chosen(page)) == len(before)
        with planning(page) as planned:
            page.locator(PAGE + " .house-review-open").click()
        plan = planned.value.json()
        assert [r["radiograms"] for r in plan["rooms"]] == [1] * len(before), plan
        assert len(planned.value.request.post_data_json["changes"]) == len(before)
        dialog = page.locator(RUN)
        dialog.locator(".house-send:not([aria-disabled=true]):enabled").click()
        held, last = settled(page, lambda: api_call("GET", CUBE + "/config/run"), lambda r: r.get("state") == "done", 240)
        assert held, f"the run is done: {last}"
        dialog.locator(".house-close").click()
        assert {d["config"]["comfort_temp"] for r in rooms() for d in r["devices"]} == {19}
        assert offsets() == had
        assert wait_until(page, f"!document.querySelector('{PAGE} .house-draft')", 30)
    finally:
        run_over(page, SERIAL)
        api_call("PUT", f"api/v1/cubes/{SERIAL}/devices/{rt(first)}/config", {"temp_offset": 0.0}, seconds=60)
        for r in before:
            api_call("PUT", f"api/v1/cubes/{SERIAL}/rooms/{r['id']}/config", {"comfort_temp": r["devices"][0]["config"]["comfort_temp"]}, seconds=60)


def test_a_cube_being_sent_to_is_held(page, case, new_context, watch, guard):
    """A run started from another page: an entry's choice says why, Set all
    is held, and nothing is chosen."""
    run_over(page, SERIAL)
    one = rooms()[0]
    value = rooms()[-1]["devices"][0]["config"]["comfort_temp"]
    other_page = own_page(new_context, guard, watch, token=True, ready="started")
    try:
        opened(page, "comfort_temp")
        budget_of(page, 80)
        change = {"changes": [{"room_id": one["id"], "set": {"eco_temp": 14.0}}]}
        opened(other_page)
        plan = api_call("POST", CUBE + "/config/plan", change)
        api_call("POST", CUBE + "/config/run?plan=" + plan["plan"], change)
        assert wait_until(page, f"!!document.querySelector('{PAGE} .house-job')", 30)
        items = menu(page, key_of("comfort_temp", one))
        use = items.locator(".sd-use", has_text=fmt(page, value))
        assert use.get_attribute("aria-disabled") == "true"
        use.click(force=True)
        hint = page.locator(".float.house-lock")
        hint.wait_for()
        assert "Fake Cube" in hint.inner_text()
        hint.locator(".confirm-no").click()
        assert not chosen(page)
        assert menu(page, head("comfort_temp", value)).locator(".sd-set-all").get_attribute("aria-disabled") == "true"
        page.keyboard.press("Escape")
        api_call("DELETE", CUBE + "/config/run")
        assert wait_until(page, f"!!document.querySelector('{PAGE} .house-dismiss')", 30), "free again"
        assert menu(page, head("comfort_temp", value)).locator(".sd-set-all").get_attribute("aria-disabled") is None
    finally:
        budget_of(page, 0)
        run_over(page, SERIAL)
        control("POST", "/drop")


def test_two_cubes_with_the_same_rooms_never_mix(page, case, two_cubes):
    one = rooms()[0]
    stub_config_plan(page, (rooms()[0],), [])
    opened(page, "comfort_temp")
    box(page, key_of("comfort_temp", one, SECOND)).wait_for()
    other(menu(page, key_of("comfort_temp", one)), 19)
    assert chosen(page) == {(SERIAL, one["id"], rt(one), "comfort_temp", 19)}
    assert page_text(page, "roomsettings.notSent") not in entry_text(page, key_of("comfort_temp", one, SECOND))
    assert page.locator(PAGE + " .budget-line").count() == 2


def test_a_page_that_follows_one_cube_shows_the_headers(page, case, two_cubes):
    """With cubes_loaded "one" (GET /healthz, stubbed) the page shows the
    Cube of the header alone."""
    one = rooms()[0]
    health = dict(api_call("GET", "healthz"), cubes_loaded="one")
    safe_route(page, "**/healthz", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(health)))
    page.evaluate("async () => { await checkVersion(); }")
    opened(page, "comfort_temp")
    box(page, key_of("comfort_temp", one)).wait_for()
    assert page.locator(PAGE + " .sd-cube-block").count() == 1
    assert page.locator(PAGE + " .house-filters select[name=cube]").count() == 0
    assert page.evaluate("location.hash") == "#roomsettings?cube=" + SERIAL
    page.evaluate(f"selectCube('{SECOND}')")
    box(page, key_of("comfort_temp", one, SECOND)).wait_for()
    assert box(page, key_of("comfort_temp", one)).count() == 0
    assert page.evaluate("location.hash") == "#roomsettings?cube=" + SECOND
    page.evaluate(f"selectCube('{SERIAL}')")


def thirty(page):
    """The read of the Cube's values answered with thirty rooms of long names."""
    def answer(route):
        body = api_call("GET", CUBE + "/config")
        source = [r for r in body["rooms"] if r["devices"]]
        for n in range(len(source), 30):
            room = copy.deepcopy(source[n % len(source)])
            room.update(id=100 + n, name=f"Room number {n} with a long name")
            for d in room["devices"]:
                d.update(rf_address=f"0a1{n:03d}", name=f"Thermostat {n}")
                d["config"]["comfort_temp"] = 17 + n % 5
            body["rooms"].append(room)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config", answer)


def inside(page, selector):
    """The element is inside the window's sides."""
    r = page.locator(selector).bounding_box()
    assert r["x"] >= 0 and r["x"] + r["width"] <= page.viewport_size["width"] + 0.5, r


@pytest.mark.cases("390-en", "390-de")
def test_320_px_with_thirty_rooms_scrolls_no_side(page, case):
    page.set_viewport_size({"width": 320, "height": 640})
    thirty(page)
    one = rooms()[0]
    opened(page, "comfort_temp")
    assert the_card(page, "comfort_temp").locator(".sd-room").count() == 30
    assert page.evaluate("document.documentElement.scrollWidth") <= 320
    last = the_card(page, "comfort_temp").locator(".sd-room").last.locator("summary")
    last.click()
    inside(page, f"{PAGE} .sd-menu[open] > .menu-items")
    assert last.bounding_box()["height"] >= 44
    page.keyboard.press("Escape")
    menu(page, head("comfort_temp", one["devices"][0]["config"]["comfort_temp"]))
    inside(page, f"{PAGE} .sd-menu[open] > .menu-items")
    assert page.evaluate("document.documentElement.scrollWidth") <= 320


def focused(page):
    return page.evaluate("document.activeElement.textContent.trim()")


def test_the_keyboard_opens_moves_and_closes_a_menu(page, case):
    one = rooms()[0]
    opened(page, "comfort_temp")
    key = key_of("comfort_temp", one)
    button = box(page, key).locator("summary")
    button.focus()
    page.keyboard.press("ArrowDown")
    items = box(page, key).locator(".menu-items button")
    items.first.wait_for()
    assert focus_awaited(page, f"{PAGE} [data-key='{key}'] .menu-items button")
    first = focused(page)
    page.keyboard.press("End")
    assert focused(page) == page_text(page, "roomsettings.set")
    page.keyboard.press("Home")
    assert focused(page) == first
    page.keyboard.press("ArrowDown")
    assert focused(page) != first
    page.keyboard.press("ArrowUp")
    assert focused(page) == first
    page.keyboard.press("Escape")
    assert focus_awaited(page, f"{PAGE} [data-key='{key}'] summary"), "back at the opener"

    # a choice made by the keyboard: the menu closed, the focus back on the entry
    page.keyboard.press("ArrowDown")
    items.first.wait_for()
    box(page, key).locator(".sd-use:not([aria-current])").first.press("Enter")
    assert items.count() == 0, "closed"
    assert chosen(page)
    assert focus_awaited(page, f"{PAGE} [data-key='{key}'] summary")


def test_the_focus_returns_to_a_value_badge_that_moved(page, case):
    """Set all from a value's badge changes the badges' counts and takes one
    away: the focus is on the badge pressed."""
    last = rooms()[-1]
    value = last["devices"][0]["config"]["comfort_temp"]
    opened(page, "comfort_temp")
    menu(page, head("comfort_temp", value)).locator(".sd-set-all").click()
    assert chosen(page)
    assert focus_awaited(page, f"{PAGE} [data-key='{head('comfort_temp', value)}'] summary")


@pytest.mark.parametrize("way", ("sign-out", "expired"))
def test_another_user_sees_nothing_of_the_one_before(new_context, case, watch, guard, way):
    page = own_page(new_context, guard, watch, token=True, ready="started")
    one = rooms()[0]
    value = one["devices"][0]["config"]["comfort_temp"]
    opened(page, "comfort_temp")
    other(menu(page, key_of("comfort_temp", one)), 19)
    menu(page, head("comfort_temp", value)).locator(".sd-filter").click()
    page.locator(PAGE + " .house-filters input[name=differing]").check()
    sign_off(page, way)
    assert page.evaluate("sessionStorage.getItem('massimo.house.selection')") is None
    assert not page.locator(PAGE).is_visible()
    sign_out_asked(page)
    sign_in(page, key=True)
    opened(page)
    assert page.locator(PAGE + " .sd-body").count() == 0, "no card open"
    assert not page.locator(PAGE + " .house-filters input[name=differing]").is_checked()
    assert page.locator(PAGE + " .active, " + PAGE + " .house-draft").count() == 0, "no filter, nothing chosen"


def test_an_older_answer_never_draws_over_a_newer(page, case):
    one = rooms()[0]
    opened(page, "comfort_temp")

    def values(temp):
        body = api_call("GET", CUBE + "/config")
        for d in next(r for r in body["rooms"] if r["id"] == one["id"])["devices"]:
            d["config"]["comfort_temp"] = temp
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
    text = lambda: entry_text(page, key_of("comfort_temp", one)).replace(",", ".")
    held_newer, last = settled(page, text, lambda got: "28.5" in got, 20)
    assert held_newer, f"the newer answer stays: {last}"
    answered(page)
    assert "28.5" in text()


def test_nothing_is_read_while_the_page_is_not_shown(page, case):
    opened(page)
    answered(page)
    page.evaluate("MassimoParts.pages.showView('tiles')")
    reads = []
    page.on("request", lambda r: reads.append(r.url) if r.url.split("?")[0].endswith("/config") else None)
    stream_event(page, "config", {"cube_serial": SERIAL})
    answered(page)
    assert not reads, reads


def test_texts_that_arrive_after_the_page_is_drawn_reach_every_part(page, case):
    """The language changed on the drawn page with a menu open, its table
    held: once it has come, the page and the menu say what parts drawn anew
    say, and no key is left."""
    one = rooms()[0]
    with_wall(page, one, change=lambda by_rf: by_rf[WALL]["config"].update(comfort_temp=17.0))
    stub_config_plan(page, (one,), [])
    opened(page, "comfort_temp")
    other(menu(page, key_of("comfort_temp", one, rf=WALL)), 19)
    key = key_of("comfort_temp", one)
    menu(page, key)
    held, sent = [], []
    hold(page, "**/ui/i18n/fr.json", "GET", held, sent)
    said = lambda selector: page.locator(selector).text_content()
    # this page's own parts: the head, the budget strip and the foot are Week programmes' too
    own = lambda: page.locator(PAGE + " .sd-summary, " + PAGE + " .sd-card").all_text_contents()
    try:
        page.evaluate("() => { changeLanguage('fr').then(applyLanguage); }")
        assert wait_held(page, held), "French's table is asked for"
        held[0].continue_()
        french = lambda: [page_text(page, "roomsettings." + k) for k in ("mixed", "differs", "notSent")]
        assert wait_until(page, "i18n.lang === 'fr'", 10), "French applies"
        answered(page)
        late_menu = said(f"{PAGE} [data-key='{key}']")
        page.keyboard.press("Escape")
        late = own()  # the menu closed: its items are drawn only while it is open
        assert all(w in "".join(late) for w in french()), f"in French: {french()} in {late}"
        assert not [k for k in ("roomsettings.", "programmes.", "house.") if k in "".join(late) + late_menu], f"no key is left: {late} {late_menu}"
        menu(page, key)
        assert said(f"{PAGE} [data-key='{key}']") == late_menu, "the open menu as one opened anew"
        page.keyboard.press("Escape")
        page.evaluate("MassimoParts.pages.showView('tiles')")
        opened(page)
        assert own() == late, "the page as one drawn anew"
    finally:
        unhold(page, "**/ui/i18n/fr.json", held)
        page.evaluate("() => changeLanguage('auto').then(applyLanguage)")


def test_the_address_names_the_cube(page, case):
    opened(page)
    assert page.evaluate("location.hash") == "#roomsettings"
    page.goto(page.url.split("#")[0] + "#roomsettings?cube=" + SERIAL)
    page.locator(PAGE + " [data-card='comfort_temp']").wait_for()
    assert page.evaluate("location.hash") == "#roomsettings?cube=" + SERIAL, "read and written"
    assert page.locator(PAGE + " a.sd-week").get_attribute("href") == "#programmes?cube=" + SERIAL
