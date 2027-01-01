# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page Room settings (AP HouseSettings, Block 7): a card per setting with a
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
from helpers import (answered, axe_results, budget_of, control, focus_awaited, hold, house_choices, loads_one,
                     own_page, page_text, plan_of, planning, released, reread, run_of, run_over, safe_route, said_n,
                     settled, sign_in, sign_off, sign_out_asked, stream_event, stub_config_plan, stub_me, unhold,
                     unserved, wait_held, wait_until, with_wall)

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


def entry_key(card, room, serial=SERIAL, rf=None):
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
    whose wall thermostat differs says mixed, is unfolded and, neither value
    being the more common, says it of both; the other room has one badge."""
    all_rooms = rooms()
    one, two = all_rooms[0], all_rooms[1]
    with_wall(page, one, change=lambda by_rf: by_rf[WALL]["config"].update(comfort_temp=17.0, display_actual=False))
    opened(page, "comfort_temp")
    for value in {d["config"]["comfort_temp"] for r in all_rooms for d in r["devices"]}:
        count = sum(d["config"]["comfort_temp"] == value for r in all_rooms for d in r["devices"])
        assert box(page, head("comfort_temp", value)).locator(".sd-hb-count").inner_text() == str(count), value
    assert box(page, head("comfort_temp", 17)).locator(".sd-hb-count").inner_text() == "1", "the wall thermostat's"
    assert page_text(page, "roomsettings.mixed") in entry_text(page, f"e|comfort_temp|{SERIAL}")
    assert page_text(page, "roomsettings.mixed") in entry_text(page, entry_key("comfort_temp", one))
    assert page_text(page, "roomsettings.differs") in entry_text(page, entry_key("comfort_temp", one, rf=WALL))
    assert page_text(page, "roomsettings.differs") in entry_text(page, entry_key("comfort_temp", one, rf=rt(one))), "no value is the most common"
    assert the_card(page, "comfort_temp").locator(f".sd-room[data-room='{two['id']}'] .sd-unfold").count() == 0
    fold = the_card(page, "comfort_temp").locator(f".sd-room[data-room='{one['id']}'] .sd-unfold")
    fold.click()
    assert box(page, entry_key("comfort_temp", one, rf=WALL)).count() == 0, "folded"
    fold.click()
    menu(page, entry_key("comfort_temp", one))
    no_violations(page)


def test_a_wall_thermostat_has_a_display_and_is_left_out_elsewhere(page, case):
    one = rooms()[0]
    with_wall(page, one, change=lambda by_rf: by_rf[WALL]["config"].update(display_actual=False))
    opened(page, "display_actual")
    assert page_text(page, "roomsettings.displaySet") in entry_text(page, entry_key("display_actual", one))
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
    box(page, entry_key("comfort_temp", last, SECOND)).wait_for()

    items = menu(page, entry_key("comfort_temp", last))
    items.locator(".sd-like", has_text=page_text(page, "roomsettings.thisCube")).click()
    assert chosen(page) == {(SERIAL, r["id"], rt(r), "comfort_temp", value) for r in others}
    page.locator(PAGE + " .house-reset").click()
    assert not chosen(page)

    items = menu(page, entry_key("comfort_temp", last))
    items.locator(".sd-like", has_text=page_text(page, "house.allCubes")).click()
    assert chosen(page) == {(s, r["id"], rt(r), "comfort_temp", value) for r in others for s in (SERIAL, SECOND)}
    page.locator(PAGE + " .house-reset").click()

    with_wall(page, one, change=lambda by_rf: by_rf[WALL]["config"].update(comfort_temp=17.0))
    stream_event(page, "config", {"cube_serial": SERIAL})
    wall = entry_key("comfort_temp", one, rf=WALL)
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
    box(page, entry_key("comfort_temp", last, SECOND)).wait_for()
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
    assert page_text(page, "roomsettings.match.full") in entry_text(page, entry_key("comfort_temp", last))
    assert page_text(page, "roomsettings.match.none") in entry_text(page, entry_key("comfort_temp", all_rooms[0]))
    assert page_text(page, "roomsettings.match.part") in entry_text(page, f"e|comfort_temp|{SERIAL}")
    assert box(page, entry_key("comfort_temp", last)).locator(".sd-match-full").count() == 1, "a mark, not the colour alone"
    assert page_text(page, "roomsettings.filtering") in entry_text(page, head("comfort_temp", value))
    no_violations(page)
    menu(page, head("comfort_temp", value)).locator(".sd-filter").click()
    assert page_text(page, "roomsettings.match.none") not in the_card(page, "comfort_temp").text_content()


def test_a_value_is_chosen_and_reset(page, case):
    one = rooms()[0]
    now = one["devices"][0]["config"]["comfort_temp"]
    opened(page, "comfort_temp")
    key = entry_key("comfort_temp", one)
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
    key = entry_key("min_setpoint", low)
    items = menu(page, key)
    other(items, 31)
    assert "31" in items.locator(".sd-refused").inner_text()
    other(items, top + 1)
    assert page_text(page, "roomsettings.minAbove", value=fmt(page, top + 1), other=fmt(page, top), device=low["devices"][0]["name"]) \
        == items.locator(".sd-refused").inner_text()
    assert not chosen(page), "nothing taken"
    page.keyboard.press("Escape")

    unfold(page, "max_setpoint")
    other(menu(page, entry_key("max_setpoint", low)), 30.5)
    unfold(page, "min_setpoint")
    other(menu(page, key), top + 1)
    unfold(page, "max_setpoint")
    items = menu(page, entry_key("max_setpoint", low))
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
    assert box(page, entry_key("temp_offset", one)).locator("summary").count() == 0, "a room's offset is no button"
    items = menu(page, entry_key("temp_offset", one, rf=WALL))
    assert items.locator(".sd-like").count() == 0
    other(items, 1.5)
    assert chosen(page) == {(SERIAL, one["id"], WALL, "temp_offset", 1.5)}


def test_without_lock_the_key_lock_shows_values_and_no_choice(page, case):
    one = rooms()[0]
    opened(page, "locked")
    assert box(page, entry_key("locked", one)).locator("summary").count() == 1
    stub_me(page, ["read", "preferences", "setpoint", "configure", "notifications"])
    assert box(page, entry_key("locked", one)).locator("summary").count() == 0
    assert page_text(page, "roomsettings.lockOff") in entry_text(page, entry_key("locked", one))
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
        other(menu(page, entry_key("comfort_temp", one)), 19)
    assert asked[-1] == {"changes": [{"room_id": one["id"], "set": {"comfort_temp": 19}}]}


def test_the_two_pages_share_the_selection(page, case):
    one = rooms()[0]
    opened(page, "comfort_temp")
    other(menu(page, entry_key("comfort_temp", one)), 19)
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
        items = menu(page, entry_key("comfort_temp", one))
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
    asked = plans(page, one)
    opened(page, "comfort_temp")
    box(page, entry_key("comfort_temp", one, SECOND)).wait_for()
    with planning(page):
        other(menu(page, entry_key("comfort_temp", one)), 19)
    first = (SERIAL, {"changes": [{"room_id": one["id"], "rf_address": rt(one), "set": {"comfort_temp": 19}}]})
    # a stream opened late has every Cube planned again
    assert asked and all(a == first for a in asked), asked
    two = rooms()[1]
    # the second Cube's own plan is waited for: one of the first's, asked late, is not it
    with page.expect_response(lambda r: r.url.endswith(f"/cubes/{SECOND}/config/plan")):
        other(menu(page, entry_key("comfort_temp", two, SECOND)), 18)
    second = (SECOND, {"changes": [{"room_id": two["id"], "rf_address": rt(two), "set": {"comfort_temp": 18}}]})
    seconds = [a for a in asked if a[0] == SECOND]
    assert seconds and all(a == second for a in seconds), asked
    page.locator(PAGE + " .house-reset").click()
    other(menu(page, entry_key("comfort_temp", one)), 19)
    assert chosen(page) == {(SERIAL, one["id"], rt(one), "comfort_temp", 19)}
    assert page_text(page, "roomsettings.notSent") not in entry_text(page, entry_key("comfort_temp", one, SECOND))
    assert page.locator(PAGE + " .budget-line").count() == 2


def test_a_page_that_follows_one_cube_shows_the_cube_seen(page, case, two_cubes):
    """With cubes_loaded "one" (GET /healthz, stubbed) the page shows one
    Cube alone, the one seen last, and its choice has the Cubes and no all
    Cubes."""
    one = rooms()[0]
    loads_one(page)
    opened(page, "comfort_temp")
    box(page, entry_key("comfort_temp", one)).wait_for()
    assert page.locator(PAGE + " .sd-cube-block").count() == 1
    choice = page.locator(PAGE + " .house-filters select[name=cube]")
    assert choice.input_value() == SERIAL
    assert choice.locator("option").evaluate_all("(os) => os.map((o) => o.value)") == [SERIAL, SECOND]
    assert wait_until(page, f"location.hash === '#roomsettings?cube={SERIAL}' && "
                            f"document.querySelector('{PAGE} a.sd-week').getAttribute('href') === '#programmes?cube={SERIAL}'", 5), page.evaluate("location.hash")
    choice.select_option(SECOND)
    box(page, entry_key("comfort_temp", one, SECOND)).wait_for()
    assert box(page, entry_key("comfort_temp", one)).count() == 0
    assert wait_until(page, f"location.hash === '#roomsettings?cube={SECOND}' && "
                            f"document.querySelector('{PAGE} a.sd-week').getAttribute('href') === '#programmes?cube={SECOND}'", 5), page.evaluate("location.hash")
    page.evaluate(f"chooseCube('{SERIAL}')")


@pytest.mark.parametrize("how", ("unserved", "address"))
def test_a_menu_is_closed_by_another_cube_under_all(page, case, two_cubes, how):
    """A badge's menu over the rooms of the Cube filtered to acts on no
    other once that Cube is served no more, or the address names another."""
    opened(page, "comfort_temp")
    choice = page.locator(PAGE + " .house-filters select[name=cube]")
    choice.select_option(SECOND if how == "unserved" else SERIAL)
    badge = the_card(page, "comfort_temp").locator(".sd-values [data-key]").first
    badge.locator("summary").click()
    badge.locator(".menu-items button").first.wait_for()
    if how == "unserved":
        unserved(page, SECOND)
    else:
        page.evaluate(f"location.hash = '#roomsettings?cube={SECOND}'")
        assert wait_until(page, f"document.querySelector('#roomsettings select[name=cube]').value === '{SECOND}'", 5)
    assert wait_until(page, "!document.querySelector('#roomsettings .sd-values .menu-items button')", 5), "the menu is gone"


def test_under_one_what_is_chosen_for_another_cube_is_said_to_be_there(page, case, two_cubes):
    """With one Cube at a time no filter hides the other's choices: the card
    and the foot name its Cube, the foot that Reset drops them too, and a
    card with nothing of the Cube shown says where what is chosen is."""
    one = rooms()[0]
    loads_one(page)
    stub_config_plan(page, [one], [])
    opened(page, "comfort_temp")
    choice = page.locator(PAGE + " .house-filters select[name=cube]")
    choice.select_option(SECOND)
    other(menu(page, entry_key("comfort_temp", one, SECOND)), 19)
    choice.select_option(SERIAL)
    box(page, entry_key("comfort_temp", one)).wait_for()
    name = page.evaluate(f"cubeName('{SECOND}')")
    pill = the_card(page, "comfort_temp").locator(".sd-pill")
    assert said_n(page, "roomsettings.devicesElsewhere", 1, cubes=name) in pill.inner_text(), pill.inner_text()
    foot = page.locator(PAGE + " .house-draft")
    assert foot.locator(".house-elsewhere").inner_text() == said_n(page, "house.tray.otherCube", 1, cubes=name)
    assert said_n(page, "house.tray.hidden", 1) not in foot.inner_text(), "no filter hides it"

    def bare(route):
        body = api_call("GET", CUBE + "/config")
        for r in body["rooms"]:
            r["devices"] = []
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    safe_route(page, f"**/{CUBE}/config", bare)
    reread(page)
    body = the_card(page, "comfort_temp").locator(".sd-body")
    body.get_by_text(page_text(page, "roomsettings.onlyElsewhere", cubes=name)).first.wait_for()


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
    key = entry_key("comfort_temp", one)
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
    items.first.wait_for(state="detached")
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
    other(menu(page, entry_key("comfort_temp", one)), 19)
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
    text = lambda: entry_text(page, entry_key("comfort_temp", one)).replace(",", ".")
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
    other(menu(page, entry_key("comfort_temp", one, rf=WALL)), 19)
    key = entry_key("comfort_temp", one)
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


def plans(page, room):
    """The plan's requests from now on, each with its Cube, answered for the room."""
    asked = []

    def plan(route):
        asked.append((route.request.url.split("/cubes/")[1].split("/")[0], route.request.post_data_json))
        route.fulfill(status=200, content_type="application/json", body=json.dumps(plan_of(room)))

    safe_route(page, "**/api/v1/cubes/*/config/plan", plan)
    return asked


def running(page, serial):
    """A run of the Cube goes, as the page reads it from now on."""
    run = run_of("running", [], "sending")
    safe_route(page, f"**/api/v1/cubes/{serial}/config/run", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(run)))
    with page.expect_response(lambda r: r.url.endswith(f"/cubes/{serial}/config/run")):
        stream_event(page, "config_run", {"cube_serial": serial})
    answered(page)


def test_the_descaling_hour_is_checked_and_prefilled(page, case):
    """The hour as the day is prefilled; empty or out of range it is refused
    in words, and nothing is chosen."""
    one = rooms()[0]
    had = one["devices"][0]["config"]["decalc_hour"]
    opened(page, "decalc")
    items = menu(page, entry_key("decalc", one))
    assert items.locator(".sd-number input").input_value() == str(had)
    assert items.locator(".sd-number select").input_value() == one["devices"][0]["config"]["decalc_day"]
    for typed, key in (("", "enter"), ("24", "refused")):
        other(items, typed)
        said = items.locator(".sd-refused").inner_text()
        rng = page_text(page, "roomsettings.range", min="0", max="23", step="1")
        assert said == page_text(page, "roomsettings." + key, range=rng, value="24"), said
        assert items.locator(".sd-refused").evaluate("""(e) => { const r = e.getBoundingClientRect();
            return e.contains(document.elementFromPoint(r.left + r.width / 2, r.bottom - 2)); }"""), "in sight"
        assert not chosen(page)
    page.keyboard.press("Escape")
    unfold(page, "comfort_temp")
    items = menu(page, entry_key("comfort_temp", one))
    other(items, "")
    assert "NaN" not in items.text_content()
    bounds = page.evaluate("t('roomsettings.range', {min: fmtNum(4.5, 1), max: fmtNum(30.5, 1), step: fmtNum(0.5, 1)})")
    assert items.locator(".sd-refused").inner_text() == page_text(page, "roomsettings.enter", range=bounds)


def test_a_descaling_day_without_its_hour_is_run_and_leaves_no_choice(page, case):
    """Only what differs from the present value is chosen; the server takes
    either half alone, and a run leaves nothing chosen."""
    run_over(page, SERIAL)
    one = rooms()[0]
    day, hour = one["devices"][0]["config"]["decalc_day"], one["devices"][0]["config"]["decalc_hour"]
    other_day = "tuesday" if day != "tuesday" else "friday"
    try:
        for chosen_day, chosen_hour, field, value in ((other_day, hour, "decalc_day", other_day), (other_day, (hour + 1) % 24, "decalc_hour", (hour + 1) % 24)):
            opened(page)
            if not page.locator(PAGE + " [data-card='decalc'] .sd-body").count():
                unfold(page, "decalc")
            items = menu(page, entry_key("decalc", one))
            items.locator(".sd-number select").select_option(chosen_day)
            other(items, chosen_hour)
            assert chosen(page) == {(SERIAL, one["id"], rt(one), field, value)}
            page.locator(PAGE + " .house-review-open").click()
            dialog = page.locator(RUN)
            dialog.locator(".house-send:not([aria-disabled=true]):enabled").click()
            held, last = settled(page, lambda: api_call("GET", CUBE + "/config/run"), lambda r: r.get("state") == "done", 240)
            assert held, f"the run is done: {last}"
            dialog.locator(".house-close").click()
            held, last = settled(page, lambda: chosen(page), lambda c: not c, 60)
            assert held, f"the run leaves no choice behind: {last}"
    finally:
        run_over(page, SERIAL)
        api_call("PUT", f"api/v1/cubes/{SERIAL}/rooms/{one['id']}/config", {"decalc_day": day, "decalc_hour": hour}, seconds=60)


def test_a_cube_not_read_is_named_and_nothing_says_all(page, case, two_cubes):
    held, sent = [], []
    hold(page, f"**/api/v1/cubes/{SECOND}/config", "GET", held, sent)
    last = rooms()[-1]
    value = last["devices"][0]["config"]["comfort_temp"]
    left = page_text(page, "roomsettings.notRead", cubes="Second")
    try:
        opened(page, "comfort_temp")
        assert wait_held(page, held), "the second Cube's values are on their way"
        assert left in page.locator(PAGE + " .sd-summary").inner_text()
        items = menu(page, head("comfort_temp", value))
        assert left in items.locator(".menu-group").first.inner_text(), "the counts"
        button = items.locator(".sd-set-all")
        others = len([r for r in rooms() if r["devices"][0]["config"]["comfort_temp"] != value])
        assert said_n(page, "roomsettings.setRooms", len(rooms()), value=fmt(page, value)) in button.inner_text() and left in button.inner_text()
        assert said_n(page, "roomsettings.roomsChange", others) in button.inner_text()
        page.keyboard.press("Escape")
        fifteen = rooms()[0]["devices"][0]["config"]["window_open_minutes"]
        unfold(page, "window_open_minutes")
        assert page_text(page, "roomsettings.readHave") in menu(page, head("window_open_minutes", fifteen)).text_content()
    finally:
        for route in held:
            route.fulfill(status=200, content_type="application/json", body=json.dumps(two_cubes))


def test_a_held_item_says_why_at_the_cube_that_holds_it(page, case, two_cubes):
    """"All Cubes" from an entry of the first Cube would change the second
    alone, which is being sent to."""
    for r in two_cubes["rooms"]:
        for d in r["devices"]:
            d["config"]["boost_minutes"] = 10
    one = rooms()[0]
    opened(page, "boost_minutes")
    box(page, entry_key("boost_minutes", one, SECOND)).wait_for()
    running(page, SECOND)
    items = menu(page, entry_key("boost_minutes", one))
    like = items.locator(".sd-like", has_text=page_text(page, "house.allCubes"))
    assert like.get_attribute("aria-disabled") == "true"
    assert page_text(page, "roomsettings.heldBy", cubes="Second") in like.inner_text()
    like.click(force=True)
    hint = page.locator(".float.house-lock")
    hint.wait_for()
    assert "Second" in hint.inner_text()
    assert focus_awaited(page, ".float.house-lock button")
    hint.locator(".confirm-no").click()
    assert focus_awaited(page, f"{PAGE} [data-key='{entry_key('boost_minutes', one)}'] summary")
    assert not chosen(page)


def test_an_unknown_value_is_named_and_can_be_set(page, case):
    one = rooms()[0]
    had = one["devices"][0]["config"]["comfort_temp"]
    stub_config_plan(page, (one,), [])
    with_wall(page, one, change=lambda by_rf: by_rf[WALL]["config"].pop("comfort_temp"))
    opened(page, "comfort_temp")
    unknown = page_text(page, "roomsettings.unknown")
    room = entry_key("comfort_temp", one)
    assert box(page, entry_key("comfort_temp", one, rf=WALL)).count() == 1, "unfolded"
    assert page_text(page, "roomsettings.differs") not in the_card(page, "comfort_temp").text_content(), "whether it differs, nobody knows"
    items = menu(page, room)
    assert unknown in items.locator(".sd-note").inner_text()
    use = items.locator(".sd-use", has_text=fmt(page, had))
    assert use.get_attribute("aria-current") is None
    use.click()
    assert chosen(page) == {(SERIAL, one["id"], WALL, "comfort_temp", had)}
    assert page_text(page, "roomsettings.now", value=unknown) in entry_text(page, entry_key("comfort_temp", one, rf=WALL))
    assert page_text(page, "roomsettings.resetTo", value=unknown) in menu(page, entry_key("comfort_temp", one, rf=WALL)).locator(".sd-reset").inner_text()


def test_a_value_not_settled_is_marked_on_the_closed_card(page, case):
    one = rooms()[0]
    value = one["devices"][0]["config"]["comfort_temp"]

    def amiss(by_rf):
        by_rf[rt(one)].update(pending=["comfort_temp"])
        by_rf[WALL].update(out_of_date=True, unconfirmed=["comfort_temp"])
        by_rf[WALL]["config"]["comfort_temp"] = 17.0

    with_wall(page, one, change=amiss)
    opened(page)
    for shown, marks in ((value, ["onItsWay"]), (17, ["unconfirmed", "outOfDate"])):
        badge = box(page, head("comfort_temp", shown)).locator("summary")
        assert badge.locator(".sd-flag use").count() == 1
        words = [page_text(page, "roomsettings.markCount", devices=said_n(page, "house.devices", 1), mark=page_text(page, "programmes.mark." + m)) for m in marks]
        assert all(w in badge.locator(".sd-flag").text_content() for w in words), words
        items = menu(page, head("comfort_temp", shown))
        assert all(w in items.text_content() for w in words)
        page.keyboard.press("Escape")


def test_a_badge_or_entry_gone_with_its_menu_open_leaves_the_focus_on_the_card(page, case):
    one = rooms()[0]
    now = {"wall": 17.0}
    at = with_wall(page, one, change=lambda by_rf: by_rf.get(WALL, {"config": {}})["config"].update(comfort_temp=now["wall"]))
    fold = f"{PAGE} [data-card='comfort_temp'] .section-fold"
    opened(page, "comfort_temp")
    menu(page, head("comfort_temp", 17))
    box(page, head("comfort_temp", 17)).locator(".menu-items button").first.focus()
    now["wall"] = 18.0
    reread(page)
    assert box(page, head("comfort_temp", 17)).count() == 0
    assert focus_awaited(page, fold)
    menu(page, entry_key("comfort_temp", one, rf=WALL))
    at["now"] = True
    page.evaluate("async () => { await loadRooms(); }")
    reread(page)
    assert box(page, entry_key("comfort_temp", one, rf=WALL)).count() == 0
    assert focus_awaited(page, fold)


def test_the_one_that_differs_is_told_by_the_values_once_sent(page, case):
    one = rooms()[0]
    had = one["devices"][0]["config"]["comfort_temp"]
    stub_config_plan(page, (one,), [])
    # the radiator is the one that differs, so that no device's place in the list can tell
    with_wall(page, one, walls=(WALL, "0a0998"), change=lambda by_rf: by_rf[rt(one)]["config"].update(comfort_temp=17.0))
    opened(page, "comfort_temp")
    differs = page_text(page, "roomsettings.differs")
    said = [differs in entry_text(page, entry_key("comfort_temp", one, rf=rf)) for rf in (rt(one), WALL, "0a0998")]
    assert said == [True, False, False], said
    other(menu(page, entry_key("comfort_temp", one, rf=rt(one))), had)
    assert differs not in the_card(page, "comfort_temp").text_content()


def test_the_filter_matches_the_value_once_sent_only(page, case):
    one = rooms()[0]
    had = one["devices"][0]["config"]["comfort_temp"]
    opened(page, "comfort_temp")
    menu(page, head("comfort_temp", had)).locator(".sd-filter").click()
    assert page_text(page, "roomsettings.match.full") in entry_text(page, entry_key("comfort_temp", one))
    other(menu(page, entry_key("comfort_temp", one)), 19)
    assert page_text(page, "roomsettings.match.none") in entry_text(page, entry_key("comfort_temp", one))


def test_a_choice_for_a_device_gone_from_its_room_is_neither_counted_nor_called_hidden(page, case):
    one = rooms()[0]
    stub_config_plan(page, (one,), [])
    at = with_wall(page, one, change=lambda by_rf: by_rf.get(WALL, {"config": {}})["config"].update(display_actual=False))
    opened(page, "display_actual")
    menu(page, entry_key("display_actual", one)).locator(".sd-use, .sd-other").last.click()
    assert the_card(page, "display_actual").locator(".sd-pill").count() == 1
    at["now"] = True
    page.evaluate("async () => { await loadRooms(); }")
    reread(page)
    assert page.locator(PAGE + " .house-left").count() == 1, "the foot names it"
    assert the_card(page, "display_actual").locator(".sd-pill").count() == 0
    assert page_text(page, "roomsettings.onlyHidden") not in the_card(page, "display_actual").text_content()


def test_a_change_from_elsewhere_across_the_bound_is_said_at_the_entry(page, case):
    one = rooms()[0]
    top = {"max": one["devices"][0]["config"]["max_setpoint"]}
    with_wall(page, one, walls=(), change=lambda by_rf: by_rf[rt(one)]["config"].update(max_setpoint=top["max"]))
    opened(page, "min_setpoint")
    key = entry_key("min_setpoint", one)
    other(menu(page, key), 20)
    assert box(page, key).locator(".sd-across").count() == 0
    top["max"] = 18.0
    reread(page)
    assert box(page, key).locator(".sd-across").inner_text().strip() == page_text(
        page, "roomsettings.aboveMax", value=fmt(page, 20), other=fmt(page, 18), device=one["devices"][0]["name"])


def test_the_review_says_a_value_in_the_pages_words(page, case):
    run_over(page, SERIAL)
    one = rooms()[0]
    reviewed = plan_of(one)
    reviewed["rooms"][0]["devices"][0]["changes"] = [
        {"field": "temp_offset", "old": 0, "new": 1.5}, {"field": "min_setpoint", "old": 4.5, "new": 10},
        {"field": "locked", "old": False, "new": True}, {"field": "display_actual", "old": False, "new": True}]
    safe_route(page, "**/api/v1/cubes/*/config/plan", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(reviewed)))
    opened(page, "comfort_temp")
    other(menu(page, entry_key("comfort_temp", one)), 19)
    page.locator(PAGE + " .house-review-open").click()
    said = page.locator(RUN + " .house-changes")
    said.wait_for()
    text = said.inner_text()
    offset = page.evaluate("'+' + fmtTemp(1.5)")
    for words in (offset, fmt(page, 4.5), page_text(page, "roomsettings.lockOn"), page_text(page, "roomsettings.displayMeasured"), page_text(page, "roomsettings.displaySet")):
        assert words in text, f"{words} in {text}"
    page.locator(RUN + " .house-cancel").click()


def test_the_descaling_values_are_in_the_weeks_order(page, case):
    one = rooms()[0]
    with_wall(page, one, walls=(), change=lambda by_rf: by_rf[rt(one)]["config"].update(decalc_day="tuesday"))
    opened(page)
    values = the_card(page, "decalc").locator(".sd-hb-value").all_inner_texts()
    assert values[0].startswith(page_text(page, "dayShort.tuesday")) and values[1].startswith(page_text(page, "dayShort.saturday")), values


@pytest.mark.cases("390-en", "390-de")
def test_no_caret_stands_alone_on_a_line(page, case):
    thirty(page)
    opened(page, "comfort_temp")
    for width in (390, 320):
        page.set_viewport_size({"width": width, "height": 800})
        alone = page.evaluate("""() => [...document.querySelectorAll('#roomsettings .sd-menu > summary')].filter((s) => {
            const c = s.querySelector('.caret').getBoundingClientRect();
            const middle = c.top + c.height / 2;
            // the text left of the caret, however many lines it has
            const left = [...s.querySelectorAll('.sd-value, .sd-name, .sd-hb-value, .sd-hb-count, .sd-old, .sd-kind')]
              .map((e) => e.getBoundingClientRect()).filter((r) => r.width && r.right <= c.left + 1);
            return !left.length || middle < Math.min(...left.map((r) => r.top)) || middle > Math.max(...left.map((r) => r.bottom));
          }).map((s) => s.textContent)""")
        assert not alone, f"at {width} px: {alone}"


def test_a_lock_that_comes_under_an_open_menu_takes_nothing(page, case):
    one = rooms()[0]
    value = rooms()[-1]["devices"][0]["config"]["comfort_temp"]
    opened(page, "comfort_temp")
    items = menu(page, entry_key("comfort_temp", one))
    running(page, SERIAL)
    use = items.locator(".sd-use", has_text=fmt(page, value))
    use.click(force=True)
    page.locator(".float.house-lock").wait_for()
    assert not chosen(page)


def test_a_key_lock_chosen_is_not_sent_once_the_right_is_gone(page, case):
    one = rooms()[0]
    asked = plans(page, one)
    opened(page, "locked")
    menu(page, entry_key("locked", one)).locator(".sd-other, .sd-use").last.click()
    assert chosen(page) == {(SERIAL, one["id"], rt(one), "locked", True)}
    me = api_call("GET", "api/v1/me")
    me["capabilities"] = [c for c in me["capabilities"] if c != "lock"]
    safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(me)))
    page.evaluate("async () => { await loadMe(); }")
    assert said_n(page, "house.lockNotSent", 1) in page.locator(PAGE + " .house-tray").inner_text()
    assert page_text(page, "roomsettings.noLockRight") in entry_text(page, entry_key("locked", one))
    assert page.locator(PAGE + " .house-review-open").count() == 0, "nothing to send"
    assert the_card(page, "locked").locator(".sd-pill").count() == 0
    assert box(page, head("locked", True)).count() == 0, "not counted once sent"
    assert box(page, head("locked", False)).locator(".sd-old").count() == 0, "no change on the badge"
    assert page_text(page, "roomsettings.notSent") not in entry_text(page, entry_key("locked", one))
    del asked[:]
    unfold(page, "comfort_temp")
    with planning(page):
        other(menu(page, entry_key("comfort_temp", one)), 19)
    assert "locked" not in json.dumps(asked), asked
    unfold(page, "locked")
    items = menu(page, entry_key("locked", one))
    assert items.locator("button").count() == 1, "Reset alone"
    items.locator(".sd-reset").click()
    assert not {c for c in chosen(page) if c[3] == "locked"}


def timers_run(page):
    """The timers the page set until now have run."""
    page.evaluate("new Promise((r) => setTimeout(r))")


def badge_menu_of_the_wall(page):
    """A wall thermostat alone at 17 degrees, its value's badge open with the focus in the menu; the value, as a dict."""
    now = {"wall": 17.0}
    with_wall(page, rooms()[0], change=lambda by_rf: by_rf[WALL]["config"].update(comfort_temp=now["wall"]))
    opened(page, "comfort_temp")
    menu(page, head("comfort_temp", 17)).locator("button").first.focus()
    return now


ECO = PAGE + " [data-card='eco_temp'] .section-fold"


def test_another_cards_head_pressed_keeps_the_focus(page, case):
    """The card with the open menu folds as the other one opens."""
    opened(page, "comfort_temp")
    menu(page, entry_key("comfort_temp", rooms()[0])).locator("button").first.focus()
    page.locator(ECO).press("Enter")  # the menu lies over it, so that a pointer cannot reach it
    the_card(page, "comfort_temp").locator(".sd-body").wait_for(state="detached")
    timers_run(page)
    assert focus_awaited(page, ECO)


def test_the_cube_chosen_in_the_filter_keeps_the_focus(page, case, two_cubes):
    one = rooms()[0]
    opened(page, "comfort_temp")
    menu(page, entry_key("comfort_temp", one))
    cubes = page.locator(PAGE + " select[name=cube]")
    cubes.focus()
    cubes.select_option(SECOND)
    box(page, entry_key("comfort_temp", one)).wait_for(state="detached")
    timers_run(page)
    assert focus_awaited(page, PAGE + " select[name=cube]")


def test_a_badge_that_a_read_takes_away_leaves_the_focus_on_another_card(page, case):
    now = badge_menu_of_the_wall(page)
    page.locator(ECO).focus()
    now["wall"] = 18.0
    reread(page)
    box(page, head("comfort_temp", 17)).wait_for(state="detached")
    timers_run(page)
    assert focus_awaited(page, ECO)


@pytest.mark.cases("390-en", "390-de")
def test_a_refusal_is_scrolled_into_sight_once(page, case):
    one = rooms()[0]
    now = {"comfort": one["devices"][0]["config"]["comfort_temp"]}
    with_wall(page, one, walls=(), change=lambda by_rf: by_rf[rt(one)]["config"].update(comfort_temp=now["comfort"]))
    opened(page, "comfort_temp")
    items = menu(page, entry_key("comfort_temp", one))
    other(items, "")
    items.locator(".sd-refused").wait_for()
    place = "(e) => [e.scrollTop, window.scrollY]"
    away = items.evaluate("(e) => { e.scrollTop = 0; window.scrollTo(0, 0); return [e.scrollTop, window.scrollY]; }")
    now["comfort"] = 18.0
    reread(page)
    assert fmt(page, 18) in entry_text(page, entry_key("comfort_temp", one))
    assert items.evaluate(place) == away


def test_the_cubes_stand_in_the_users_order(page, case, two_cubes):
    """The page's blocks, filter, budget and foot, and Week programmes."""
    one = rooms()[0]
    order = [SECOND, SERIAL]
    page.evaluate("(o) => setSetting('order', o)", order)
    plans(page, one)
    opened(page, "comfort_temp")
    box(page, entry_key("comfort_temp", one, SECOND)).wait_for()
    blocks = lambda at: page.evaluate("(q) => [...document.querySelectorAll(q)].map((e) => e.dataset.cube)", at)
    options = lambda at: page.locator(at + " select[name=cube] option").evaluate_all("(all) => all.map((o) => o.value)")
    names = page.evaluate("(o) => o.map(cubeName)", order)
    assert blocks(PAGE + " .sd-cube-block") == order
    assert options(PAGE) == ["", *order]
    assert page.locator(PAGE + " .budget-name").all_inner_texts() == names
    for serial in (SERIAL, SECOND):
        other(menu(page, entry_key("comfort_temp", one, serial)), 19)
    costs = page.locator(PAGE + " .house-draft")
    wait_until(page, f"document.querySelector('{PAGE} .house-draft').textContent.includes('{names[0]}')", 10)
    said = costs.inner_text()
    assert 0 <= said.find(names[0]) < said.find(names[1]), said
    for serial in (SERIAL, SECOND):
        running(page, serial)
    assert blocks(PAGE + " .house-job") == order
    page.evaluate("MassimoParts.pages.showView('programmes')")
    page.locator("#programmes .week-cube").nth(1).wait_for()
    assert blocks("#programmes .week-cube") == order
    assert options("#programmes") == ["", *order]


@pytest.mark.cases("390-en", "390-de")
def test_on_a_phone_a_result_is_put_away_in_its_dialog(page, case):
    run_over(page, SERIAL)
    one = rooms()[0]
    run = run_of("done", (one,), "confirmed")
    safe_route(page, f"**/api/v1/cubes/{SERIAL}/config/run",
               lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(run)))
    stub_config_plan(page, (one,), [])
    opened(page, "comfort_temp")
    stream_event(page, "config_run", {"cube_serial": SERIAL})
    answered(page)
    page.locator(PAGE + " .house-job .house-dismiss").wait_for()
    other(menu(page, entry_key("comfort_temp", one)), 19)
    page.locator(PAGE + " .house-job .house-show").click()
    page.locator(RUN + " .house-result-dismiss").click()
    page.locator(PAGE + " .house-job").wait_for(state="detached")
    run.clear()
