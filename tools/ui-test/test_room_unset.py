# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A room without a radiator or wall thermostat (AP Dropdowns, Block 1):
its card keeps IS – and SET –, with the stepper, SET's list, AUTO, MANU
and More greyed, and its settings grey the tabs that need a device or a
thermostat. A click, Enter or Space on any of them shows why in a tip and
sends nothing. The rooms are the fake Cube's with devices taken out of the
page's read of the rooms (the fixture reads, ROOMS): one left without any
device, one with its window contact alone.

What is open when a room loses its last thermostat closes, nothing sent;
the tip follows its button and goes where a thermostat comes back; a tab
kept for changes not saved sends none of them, and one that gives way
takes its result line along, but for that of the write that emptied the
room.
"""
import pytest

from conftest import CUBE, api_call
from helpers import (ROOMS, choose_dots, cleanup, click_aside, frames, has_focus, in_tile, named_buttons, pause_clock, press_prevented, safe_route,
                     scroll_width, sent_requests, settled, stub_me, wait_until)

REASON = {
    "empty": {"en": "This room has no device yet. Add one to set its temperatures and programme.",
              "de": "Dieser Raum hat noch kein Gerät. Füge eines hinzu, um seine Temperaturen und sein Programm einzustellen."},
    "window": {"en": "This room has no thermostat. Add one to set its temperatures and programme.",
               "de": "Dieser Raum hat kein Thermostat. Füge eines hinzu, um seine Temperaturen und sein Programm einzustellen."},
}
# The card's buttons that a room without a thermostat greys.
CARD = (".step-plus", ".step-minus", ".set-open", ".mode-auto", ".mode-manual", ".more-sum")
TABS = ("room", "temps", "devices", "program", "copy")

# The tip's box against the button it opened from: the gap under it and
# whether it lies inside the window's sides.
PLACE = """([tip, button]) => {
  const t = document.querySelector(tip).getBoundingClientRect(), b = document.querySelector(button).getBoundingClientRect();
  return { gap: t.top - b.bottom, left: t.left, right: t.right, window: document.documentElement.clientWidth };
}"""


def rooms_to_change(page):
    """The rooms the tests change, each as {"id": ...}: one to empty, and
    one with a window contact beside its thermostat, which keeps the
    contact alone."""
    return page.evaluate("""() => {
      const w = state.rooms.find((r) => r.devices.some((d) => d.type === "shutter_contact"));
      return { empty: { id: state.rooms.find((r) => r.id !== w.id).id }, window: { id: w.id } };
    }""")


def without_thermostats(room, keep=lambda d: False):
    """A change of the rooms' read: the room with its virtual wall
    thermostat, which measures nothing then, and the devices keep holds
    for, and nothing of a thermostat's."""
    def change(rooms):
        for r in rooms:
            if r["id"] != room["id"]:
                continue
            r["devices"] = [d for d in r["devices"] if d.get("virtual") or keep(d)]
            for d in r["devices"]:
                if d.get("virtual"):
                    d.pop("state", None)
                    d.pop("sources", None)
            for k in ("thermostat", "eco_temp", "comfort_temp", "confirmation", "mismatches"):
                r.pop(k, None)
        return rooms
    return change


def contact(d):
    return d["type"] == "shutter_contact"


def drawn(page, room, greyed):
    """Waits until the room's tile is drawn with AUTO greyed, or not."""
    want = "'true'" if greyed else "null"
    assert wait_until(page, "document.querySelector(%r).getAttribute('aria-disabled') === %s" % (in_tile(room, ".mode-auto"), want), 5), \
        f"room {room['id']} drawn {'greyed' if greyed else 'as it can be set'}"


def make(page, reads, change, room):
    """The rooms' read changed and read, and the room's tile drawn greyed
    by it."""
    vwt = page.evaluate("(id) => state.rooms.find((r) => r.id === id).vwt.rf_address", room["id"])
    reads.keep(vwt)  # the server's own events of it bring its temperature back
    reads.change(ROOMS, change)
    page.evaluate("loadRooms()")
    drawn(page, room, True)


def give_back(page, reads, room):
    """The rooms read as the server has them again: the thermostat back."""
    reads.clear(ROOMS)
    page.evaluate("loadRooms()")
    drawn(page, room, False)


def card_tip(room):
    return in_tile(room, "> .tip-on")


def tab_tip(room):
    return in_tile(room, ".config-tabs > .tip-on")


def tab(room, key):
    return in_tile(room, f".config-tabs [role=tab][data-tab={key}]")


def shows(page, tip, button, text, what):
    """The tip open under button, saying text, inside the window."""
    box = page.locator(tip)
    box.wait_for(state="visible")
    assert box.text_content() == text, f"{what}: the reason, not {box.text_content()!r}"
    at = page.evaluate(PLACE, [tip, button])
    assert -1 <= at["gap"] <= 8, f"{what}: the tip under its button: {at}"
    assert at["left"] >= 0 and at["right"] <= at["window"], f"{what}: the tip inside the window: {at}"


def writes(page):
    """The writes the page sends from now on, to any Cube's API."""
    sent = []
    for method in ("PUT", "POST", "DELETE"):
        sent.append(sent_requests(page, method, "**/api/v1/cubes/**"))
    return lambda: [r.url for one in sent for r in one]


def open_settings(page, room):
    page.locator(in_tile(room, ".tile-cog")).click()
    page.locator(in_tile(room, ".config-body form")).wait_for()


def selected(page, room):
    return page.locator(in_tile(room, ".config-tabs [role=tab][aria-selected=true]")).get_attribute("data-tab")


def shown(page, room, key):
    """Waits until the configuration shows the tab key."""
    assert wait_until(page, "document.querySelector(%r).getAttribute('aria-selected') === 'true'" % tab(room, key), 5), f"the tab {key} shown"


def greyed_tabs(page, room):
    return [k for k in TABS if page.locator(tab(room, k)).get_attribute("aria-disabled") == "true"]


def result_line(page, room):
    """The result line under the configuration's tab."""
    return page.locator(in_tile(room, ".config-body > .tile-result"))


def test_empty_rooms_delete_asks_with_the_focus_on_it(page, case, reads):
    """Delete, chosen in an empty room's ⋯, asks first, the focus on the
    question's action; Escape closes it, the focus back on ⋯, nothing sent."""
    room = rooms_to_change(page)["empty"]
    make(page, reads, without_thermostats(room), room)
    sent = sent_requests(page, "DELETE", "**/api/v1/cubes/*/rooms/*")
    choose_dots(page.locator(in_tile(room)), ".menu-delete")
    box = page.locator(".float.confirm-box")
    box.wait_for(state="visible")
    assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the focus on the question's Delete"
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    assert has_focus(page, in_tile(room, ".tile-head > details.dots > summary")), "the focus back on ⋯"
    assert sent == [], f"nothing sent: {sent}"


def test_empty_room_card(page, case, reads):
    """IS – and SET –, every control of the card greyed, not disabled,
    and each saying why; nothing is sent, and More's menu stays closed.
    The ⋯ menu is as before."""
    room = rooms_to_change(page)["empty"]
    make(page, reads, without_thermostats(room), room)
    tile = page.locator(in_tile(room))
    assert tile.locator(".setpoint-row").is_visible() and tile.locator(".mode-group").is_visible(), "the rows are there"
    assert tile.locator(".temp-is").text_content() == "–", "IS –"
    assert tile.locator(".setpoint-big").text_content() == "–", "SET –"
    for button in CARD:
        b = tile.locator(button)
        assert b.get_attribute("aria-disabled") == "true", f"{button} greyed"
        assert b.evaluate("(e) => !e.disabled"), f"{button} not disabled, which would swallow the tap"
    named_buttons(page, "a room without any device")
    sent = writes(page)
    reason = REASON["empty"][case.lang]
    tip = page.locator(card_tip(room))
    for button in CARD:
        tile.locator(button).click(force=True)  # aria-disabled: Playwright would wait for it to be enabled
        shows(page, card_tip(room), in_tile(room, button), reason, f"a click on {button}")
        assert tile.locator("details.more-menu").get_attribute("open") is None, f"{button}: More stays closed"
        assert tile.locator(".set-pop").is_hidden(), f"{button}: SET's list stays closed"
        tile.locator(button).click(force=True)
        tip.wait_for(state="hidden")
    for button in CARD:
        tile.locator(button).focus()
        for key in ("Enter", " "):
            page.keyboard.press(key)
            shows(page, card_tip(room), in_tile(room, button), reason, f"{key!r} on {button}")
            page.keyboard.press("Escape")
            tip.wait_for(state="hidden")
            assert tile.locator(button).evaluate("(e) => e === document.activeElement"), f"Escape leaves the focus on {button}"
    tile.locator(".more-sum").focus()
    for key in ("ArrowDown", "Alt+ArrowDown"):
        assert press_prevented(page, key), f"{key} does not scroll the page"
        assert tile.locator("details.more-menu").get_attribute("open") is None, f"{key} does not open More"
    tile.locator(".mode-auto").click(force=True)
    tip.wait_for(state="visible")
    click_aside(page)
    tip.wait_for(state="hidden")
    tile.locator(".mode-auto").click(force=True)
    tile.locator(".tile-head > details.menu > summary").click()
    tip.wait_for(state="hidden")
    assert tile.locator(".menu-delete").is_visible(), "the ⋯ menu offers the deletion"
    page.keyboard.press("Escape")
    assert page.evaluate("(id) => roomUI(state.rooms.find((r) => r.id === id)).pending", room["id"]) is None, "no stepped value waits"
    assert tile.locator(".pending-row").is_hidden(), "no Save and Cancel"
    assert sent() == [], f"nothing sent: {sent()}"
    chevron = tile.locator(".set-open")
    click_aside(page)
    page.mouse.move(0, 0)
    colour = chevron.evaluate("(e) => getComputedStyle(e).color")
    chevron.hover(force=True)
    frames(page)
    assert chevron.evaluate("(e) => getComputedStyle(e).color") == colour, "the greyed chevron does not light up under the pointer"
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def test_empty_room_settings(page, case, reads):
    """Room alone is available: the other tabs greyed, each saying why by
    click and by keyboard; a rename works."""
    room = rooms_to_change(page)["empty"]
    make(page, reads, without_thermostats(room), room)
    open_settings(page, room)
    assert selected(page, room) == "room", "the Room tab shown"
    assert greyed_tabs(page, room) == ["temps", "devices", "program", "copy"], "all but Room greyed"
    reason = REASON["empty"][case.lang]
    tip = page.locator(tab_tip(room))
    for key in ("temps", "devices", "program", "copy"):
        b = page.locator(tab(room, key))
        assert b.evaluate("(e) => !e.disabled"), f"{key} not disabled"
        b.click(force=True)
        shows(page, tab_tip(room), tab(room, key), reason, f"a click on {key}")
        assert selected(page, room) == "room", f"{key} is not picked"
        b.click(force=True)
        tip.wait_for(state="hidden")
        b.focus()
        for press in ("Enter", " "):
            page.keyboard.press(press)
            shows(page, tab_tip(room), tab(room, key), reason, f"{press!r} on {key}")
            page.keyboard.press("Escape")
            tip.wait_for(state="hidden")
            assert b.evaluate("(e) => e === document.activeElement"), f"Escape leaves the focus on {key}"
    # from a later tab to an earlier one, which the tip under it never covers
    page.locator(tab(room, "program")).click(force=True)
    page.locator(tab(room, "temps")).click(force=True)
    shows(page, tab_tip(room), tab(room, "temps"), reason, "the tip moves to the tab pressed")
    click_aside(page)
    tip.wait_for(state="hidden")
    named_buttons(page, "the settings of a room without any device")

    old = page.locator(in_tile(room, ".room-name")).text_content()
    new = old[:20] + " 2"
    try:
        page.locator(in_tile(room, ".config-body input[name=name]")).fill(new)
        page.locator(in_tile(room, ".config-body button[type=submit]")).click()
        assert wait_until(page, "document.querySelector(%r).textContent === %r" % (in_tile(room, ".room-name"), new), 20), "the room renamed"
    finally:
        cleanup(lambda: api_call("PUT", f"api/v1/cubes/{CUBE}/rooms/{room['id']}", {"name": old}))
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def test_a_labelled_room_renames_by_its_stored_name(page, case):
    """With a label set for the room (by the API), its card shows the
    label, and the Room tab's form holds the name the Cube has and sends
    that one: unchanged, there is nothing to save, and a rename writes the
    new name to the Cube, not the label's text (AP Apartments v1.4, Block 5)."""
    room = rooms_to_change(page)["empty"]
    old = page.locator(in_tile(room, ".room-name")).text_content()
    label = "Label " + old[:20]
    new = old[:20] + " 2"
    path = f"api/v1/cubes/{CUBE}/rooms/{room['id']}"
    api_call("PUT", f"{path}/labels/default", {"label": label})
    try:
        page.evaluate("loadRooms()")
        assert wait_until(page, "document.querySelector(%r).textContent === %r" % (in_tile(room, ".room-name"), label), 20), "the card shows the label"
        open_settings(page, room)
        field = page.locator(in_tile(room, ".config-body input[name=name]"))
        assert field.input_value() == old, "the form holds the stored name, not the label"
        assert page.locator(in_tile(room, ".config-body button[type=submit]")).is_disabled(), "nothing to save while the name is as stored"
        field.fill(new)
        page.locator(in_tile(room, ".config-body button[type=submit]")).click()
        assert wait_until(page, "state.rooms.find((r) => r.id === %d).stored_name === %r" % (room["id"], new), 20), "the Cube's name is the new one"
        assert page.locator(in_tile(room, ".room-name")).text_content() == label, "the card still shows the label"
    finally:
        cleanup(lambda: api_call("PUT", path, {"name": old}), lambda: api_call("DELETE", f"{path}/labels/default"))


def test_room_with_a_window_contact_alone(page, case, reads):
    """A room with devices but no RT or WT greys Temperatures, Week
    programme and Copy only, and its card, with its own reason."""
    room = rooms_to_change(page)["window"]
    make(page, reads, without_thermostats(room, contact), room)
    tile = page.locator(in_tile(room))
    reason = REASON["window"][case.lang]
    tile.locator(".mode-manual").click(force=True)
    shows(page, card_tip(room), in_tile(room, ".mode-manual"), reason, "MANU")
    click_aside(page)
    assert tile.locator(".tile-head > details.menu").is_hidden(), "the ⋯ menu hidden, as before"
    open_settings(page, room)
    assert selected(page, room) == "room", "the Room tab shown"
    assert greyed_tabs(page, room) == ["temps", "program", "copy"], "Devices stays"
    page.locator(tab(room, "copy")).click(force=True)
    shows(page, tab_tip(room), tab(room, "copy"), reason, "Copy")
    page.locator(tab(room, "devices")).click()
    assert selected(page, room) == "devices", "Devices is picked"
    assert page.locator(in_tile(room, ".config-body form")).count() >= 1, "the window contact's form"
    page.locator(tab_tip(room)).wait_for(state="hidden")
    named_buttons(page, "the settings of a room with a window contact alone")
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def test_a_role_that_may_not_rename(page, case, reads):
    """Where no tab is left for such a role, the reason stands in their
    place; a room with a window contact opens on Devices."""
    rooms = rooms_to_change(page)
    make(page, reads, without_thermostats(rooms["empty"]), rooms["empty"])
    make(page, reads, without_thermostats(rooms["window"], contact), rooms["window"])
    stub_me(page, ["read", "setpoint", "configure", "preferences", "notifications"])
    assert wait_until(page, "document.body.classList.contains('no-rename')", 5), "the role applied"
    room = rooms["empty"]
    page.locator(in_tile(room, ".tile-cog")).click()
    why = page.locator(in_tile(room, ".config-why"))
    why.wait_for()
    assert why.text_content() == REASON["empty"][case.lang], "the reason in the tabs' place"
    assert page.locator(in_tile(room, ".config-tabs [role=tab]")).count() == 0, "no tabs"
    assert page.locator(in_tile(room, ".config-body form")).count() == 0, "no form"
    named_buttons(page, "the settings without a tab")
    page.locator(in_tile(room, ".config-tabs .close")).click()
    assert page.locator(in_tile(room, ".config-body")).count() == 0, "it closes"
    room = rooms["window"]
    open_settings(page, room)
    assert selected(page, room) == "devices", "the first tab the role can use"
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def test_the_tab_left_gives_way(page, case, reads):
    """The settings show the first tab available where the one they were
    left on, or the one shown, no longer is, and the result line of a
    write on the tab shown goes with it."""
    room = rooms_to_change(page)["empty"]
    open_settings(page, room)
    page.locator(tab(room, "program")).click()
    page.locator(in_tile(room, ".config-tabs .close")).click()
    make(page, reads, without_thermostats(room), room)
    open_settings(page, room)
    assert selected(page, room) == "room", "the tab it was left on is not available"
    give_back(page, reads, room)
    page.locator(tab(room, "temps")).click()

    def written_ok(route):
        if route.request.method != "PUT":
            route.fallback()
            return
        route.fulfill(json={"ok": True, "devices": []})  # nothing reaches the Cube

    safe_route(page, f"**/api/v1/cubes/*/rooms/{room['id']}/config", written_ok)
    page.locator(in_tile(room, ".config-body input[name=comfort_temp]")).fill("23.5")
    page.locator(in_tile(room, ".config-body button[type=submit]")).click()
    result_line(page, room).wait_for(state="visible")
    ok, got = settled(page, lambda: page.locator(in_tile(room, ".config-body button[type=submit]")).is_disabled(), lambda off: off)
    assert ok, "the write went through, nothing left to send"
    make(page, reads, without_thermostats(room), room)
    shown(page, room, "room")  # the tab shown gives way while the settings are open
    result_line(page, room).wait_for(state="hidden")


def test_removing_the_last_device_still_says_so(page, case, reads):
    """Where the Devices tab's own write takes the room's last device, the
    tab gives way and what the write says stays to be read."""
    room = rooms_to_change(page)["window"]
    make(page, reads, without_thermostats(room, contact), room)
    open_settings(page, room)
    page.locator(tab(room, "devices")).click()
    form = page.locator(in_tile(room, ".config-body .cfg-device"))
    name = form.locator(".device-name").text_content()

    def removed(route):
        if route.request.method != "DELETE":
            route.fallback()
            return
        reads.change(ROOMS, without_thermostats(room))  # the rooms the page reads after it
        route.fulfill(json={})  # nothing reaches the Cube

    safe_route(page, "**/api/v1/cubes/*/devices/*", removed)
    choose_dots(form, ".remove-device")
    form.locator(".confirm-box .confirm-yes").click()
    shown(page, room, "room")
    ok, got = settled(page, lambda: result_line(page, room).text_content(), lambda text: name in text)
    assert ok and result_line(page, room).is_visible(), f"the removal's result stays: {got!r}"


# A field of each tab that a room without a thermostat greys, and a value
# the fake Cube's rooms do not hold.
UNSAVED = {"temps": ("input[name=comfort_temp]", "23.5"), "devices": ("input[name=boost_minutes]", "35"),
           "program": (".prog-point input[type=number]", "23.5")}


@pytest.mark.parametrize("key", UNSAVED)
def test_a_tab_with_unsaved_changes_stays(page, case, reads, key):
    """A tab that holds changes not saved stays available, so that they can
    be reset, but sends none of them: its Send is off, and a submit does
    nothing. Reset, it is greyed and gives way."""
    room = rooms_to_change(page)["empty"]
    open_settings(page, room)
    page.locator(tab(room, key)).click()
    selector, value = UNSAVED[key]
    field = page.locator(in_tile(room, ".config-body " + selector)).first
    field.wait_for()
    field.fill(value)
    field.press("Tab")
    send = page.locator(in_tile(room, f".config-body form:has({selector}) button[type=submit]"))  # the field's form
    assert send.is_enabled(), "Send on while the room has its thermostat"
    sent = writes(page)
    make(page, reads, without_thermostats(room), room)
    others = [k for k in TABS[1:] if k != key]
    ok, got = settled(page, lambda: greyed_tabs(page, room), lambda g: g == others)
    assert ok, f"{key} stays available: {got}"
    assert selected(page, room) == key, "and shown"
    assert field.input_value() == value, "with what was typed"
    ok, got = settled(page, send.is_disabled, lambda off: off)
    assert ok, "Send is off"
    field.press("Enter")
    field.evaluate("(e) => { e.closest('form').requestSubmit(); }")  # past the button that is off
    frames(page)
    assert sent() == [], f"nothing sent: {sent()}"
    assert result_line(page, room).is_hidden(), "no write began"
    page.locator(in_tile(room, ".config-body .prog-reset-all" if key == "program" else ".config-body .form-reset")).click()
    ok, got = settled(page, lambda: greyed_tabs(page, room), lambda g: g == list(TABS[1:]))
    assert ok, f"reset, it is greyed: {got}"
    shown(page, room, "room")
    assert sent() == [], f"nothing sent: {sent()}"


def test_what_is_open_closes_with_the_last_thermostat(page, case, reads):
    """SET's list, More's menu and the holiday form, open as the room loses
    its last thermostat, close, and nothing is sent."""
    room = rooms_to_change(page)["empty"]
    tile = page.locator(in_tile(room))
    menu_open = "document.querySelector(%r).open" % in_tile(room, "details.more-menu")
    sent = writes(page)

    tile.locator(".set-open").click()
    tile.locator(".set-pop").wait_for(state="visible")
    make(page, reads, without_thermostats(room), room)
    tile.locator(".set-pop").wait_for(state="hidden")

    give_back(page, reads, room)
    assert tile.locator(".set-pop").is_hidden(), "SET's list does not come back"
    tile.locator(".more-sum").click()
    assert wait_until(page, menu_open, 5), "More open"
    make(page, reads, without_thermostats(room), room)
    assert wait_until(page, "!" + menu_open, 5), "More closed"

    give_back(page, reads, room)
    tile.locator(".more-sum").click()
    tile.locator(".menu-holiday").click()
    tile.locator(".vacation-panel").wait_for(state="visible")
    make(page, reads, without_thermostats(room), room)
    tile.locator(".vacation-panel").wait_for(state="hidden")
    give_back(page, reads, room)
    assert tile.locator(".vacation-panel").is_hidden(), "the holiday form does not come back"
    assert sent() == [], f"nothing sent: {sent()}"


@pytest.mark.clock
def test_a_stepped_value_is_dropped_with_the_last_thermostat(page, case, reads):
    """A stepped value that waits to be sent is dropped where the room
    loses its last thermostat: nothing goes out once its time has passed."""
    room = rooms_to_change(page)["empty"]
    waits = "!document.querySelector(%r).classList.contains('hidden')" % in_tile(room, ".pending-row")
    sent = writes(page)
    pause_clock(page)
    page.evaluate("(s) => { document.querySelector(s).click(); }", in_tile(room, ".step-plus"))
    assert wait_until(page, waits, 5), "the stepped value waits"
    make(page, reads, without_thermostats(room), room)
    assert wait_until(page, "!(" + waits + ")", 5), "dropped: no Save and Cancel"
    assert page.locator(in_tile(room, ".setpoint-big")).text_content() == "–", "SET –"
    page.clock.run_for(10000)  # the stepper sends after 2 s
    page.evaluate("1")
    assert sent() == [], f"nothing sent: {sent()}"


def test_the_tip_goes_when_a_thermostat_comes_back(page, case, reads):
    """An open tip, the card's or a tab's, goes where the room can be set
    again, and does not come back with the next loss."""
    room = rooms_to_change(page)["empty"]
    make(page, reads, without_thermostats(room), room)
    page.locator(in_tile(room, ".mode-auto")).click(force=True)
    page.locator(card_tip(room)).wait_for(state="visible")
    give_back(page, reads, room)
    page.locator(card_tip(room)).wait_for(state="detached")
    make(page, reads, without_thermostats(room), room)
    assert page.locator(card_tip(room)).is_hidden(), "closed, not merely gone"
    open_settings(page, room)
    page.locator(tab(room, "temps")).click(force=True)
    page.locator(tab_tip(room)).wait_for(state="visible")
    give_back(page, reads, room)
    page.locator(tab_tip(room)).wait_for(state="detached")


def test_the_tip_follows_its_button(page, case, reads):
    """An open tip moves with its button where something above it grows: a
    line of its own tile, and one of a tile before it."""
    room = rooms_to_change(page)["window"]
    first = page.evaluate("state.rooms[0].id")
    assert first != room["id"], "a tile before the room's"
    make(page, reads, without_thermostats(room, contact), room)
    button = in_tile(room, ".mode-auto")
    page.locator(button).click(force=True)
    shows(page, card_tip(room), button, REASON["window"][case.lang], "AUTO")
    top = "document.querySelector(%r).getBoundingClientRect().top + scrollY" % button

    def refused(rid):
        def change(rooms):
            for r in rooms:
                if r["id"] == rid:
                    r["ready"] = False  # the tile's line that its commands are refused
            return rooms
        return change

    for what, rid in (("its own tile's line", room["id"]), ("a line of the first tile", first)):
        before = page.evaluate(top)
        reads.change(ROOMS, refused(rid))
        page.evaluate("loadRooms()")
        assert wait_until(page, "%s > %f + 5" % (top, before), 5), f"{what} moves the button down"
        shows(page, card_tip(room), button, REASON["window"][case.lang], what)


def test_a_room_with_a_thermostat_is_as_before(page, case, reads):
    """A room with an RT, or with a WT alone, greys nothing."""
    room = rooms_to_change(page)["empty"]

    def wall(rooms):
        for r in rooms:
            if r["id"] == room["id"]:
                for d in r["devices"]:
                    if d["type"].startswith("radiator_thermostat"):
                        d["type"] = "wall_thermostat"
        return rooms

    for what in ("RT", "WT"):
        if what == "WT":
            reads.change(ROOMS, wall)
            page.evaluate("loadRooms()")
            assert wait_until(page, "state.rooms.find((r) => r.id === %d).devices.some((d) => d.type === 'wall_thermostat')" % room["id"], 5), "a WT"
        tile = page.locator(in_tile(room))
        for button in CARD:
            assert tile.locator(button).get_attribute("aria-disabled") is None, f"{what}: {button} not greyed"
        assert page.locator(card_tip(room)).count() == 0, f"{what}: no tip"
        chevron = tile.locator(".set-open")
        page.mouse.move(0, 0)
        colour = chevron.evaluate("(e) => getComputedStyle(e).color")
        chevron.hover()
        ok, got = settled(page, lambda: chevron.evaluate("(e) => getComputedStyle(e).color"), lambda c: c != colour)
        assert ok, f"{what}: SET's chevron lights up under the pointer: {got}"
        tile.locator(".more-sum").click()
        assert tile.locator("details.more-menu").get_attribute("open") is not None, f"{what}: More opens"
        page.keyboard.press("Escape")
        open_settings(page, room)
        assert greyed_tabs(page, room) == [], f"{what}: every tab available"
        assert page.locator(tab_tip(room)).count() == 0, f"{what}: no tip on the tabs"
        page.locator(in_tile(room, ".config-tabs .close")).click()
