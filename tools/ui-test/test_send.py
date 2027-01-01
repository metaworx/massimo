# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The Send buttons of the Rooms page: a write of a tile, of the House
panel or of a room's configuration keeps its buttons off, the one sent
turning, until the answer, so that a double click sends one radio
command; a configuration form's Send is off while nothing differs from
what the Cube has.

Every write is held at its route and then answered with a stub, so
nothing reaches the fake Cube and its state stays as the other tests
expect it."""
import pytest

from conftest import CUBE
from helpers import (press_house, ROOMS, sent_requests, assert_busy, busy_state, hold, safe_route, scroll_settled, settled,
                     unhold, wait_held, wait_until, answer_all, first_tile, pause_clock, days_ahead,
                     config_tab, tell_next)

OK = '{"ok": true, "devices": []}'


def test_a_mode_click_sends_once(page, case):
    """AUTO turns from its click until the answer, the tile's other write
    buttons are off meanwhile, and a second click sends nothing; once
    the answer is in, the buttons are back."""
    tile, sel = first_tile(page)
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        tile.locator(".mode-auto").click()
        assert wait_held(page, held), "the setpoint PUT is sent"
        assert_busy(page, sel + " .mode-auto", "AUTO")
        assert busy_state(page, sel + " .mode-manual")[:2] == [True, False], "MANU is off, without a spinner"
        assert busy_state(page, sel + " .step-plus")[:2] == [True, False], "the stepper is off"
        tile.locator(".mode-auto").click(force=True)
        page.wait_for_timeout(300)
        assert len(sent) == 1, f"one PUT for two clicks: {sent}"
        answer_all(held)
        assert wait_until(page, "!document.querySelector(%r).disabled" % (sel + " .mode-auto"), 5), "AUTO is back once answered"
        assert busy_state(page, sel + " .mode-auto") == [False, False, None], "AUTO stops turning"
        assert not page.locator(sel + " .mode-manual").is_disabled(), "MANU is back"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)


def test_a_stepper_value_stays_with_save_turning(page, case):
    """Save of a stepper value turns until the answer, the value shown
    meanwhile, and Cancel and the stepper are off; then the value goes."""
    tile, sel = first_tile(page)
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        mode = page.evaluate("""(s) => {
          const id = Number(document.querySelector(s).dataset.id);
          return roomState(state.rooms.find((r) => r.id === id)).mode === "auto" ? "auto" : "manual";
        }""", sel)
        tile.locator(".step-plus").click()
        tile.locator(".pending-save").click()
        assert wait_held(page, held), "the setpoint PUT is sent"
        assert_busy(page, sel + " .pending-save", "Save")
        assert tile.locator(".pending-row").is_visible(), "the value waits, shown, until the answer"
        assert tile.locator(".pending-cancel").is_disabled() and tile.locator(".step-minus").is_disabled(), "Cancel and the stepper are off"
        assert sent[0]["mode"] == mode, f"the stepper keeps the room's mode, {mode}: {sent}"
        answer_all(held)
        assert wait_until(page, "document.querySelector(%r).classList.contains('hidden')" % (sel + " .pending-row"), 5), \
            "the value goes once answered"
        page.wait_for_timeout(2500)  # the stepper's own timer would have sent by now
        assert len(sent) == 1, f"one PUT: {sent}"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)


def test_configuration_send_is_off_until_a_change(page, case):
    """The Room tab's and the Temperatures tab's Send are off while
    nothing differs; a keystroke turns Send on, a value put back turns
    it off; a held Send turns, a second click sends nothing, and once
    the Cube took the value nothing differs again."""
    tile, sel = first_tile(page)
    send = tile.locator(".config-body form button[type=submit]").first
    config_tab(tile, "room")
    assert send.is_disabled(), "the Room tab's Send is off with the name as it is"
    name = tile.locator(".config-body input[type=text]").first
    was_name = name.input_value()
    name.fill(was_name + "x")
    assert send.is_enabled(), "a changed name turns Send on"
    name.fill(was_name)
    assert send.is_disabled(), "the name put back turns Send off"
    config_tab(tile, "temps")
    assert send.is_disabled(), "the Temperatures tab's Send is off while nothing differs"
    comfort = tile.locator(".config-body input[type=number]").first
    was = comfort.input_value()
    other = "%g" % (float(was) + 0.5 if float(was) < 30 else float(was) - 0.5)
    comfort.fill(other)
    assert send.is_enabled(), "a keystroke turns Send on"
    comfort.press("Tab")
    assert send.is_enabled(), "a changed value keeps it on"
    comfort.fill(was)
    comfort.press("Tab")
    assert send.is_disabled(), "the value put back turns Send off"
    held, sent = [], []
    hold(page, "**/rooms/*/config", "PUT", held, sent)
    try:
        comfort.fill(other)
        comfort.press("Tab")
        send.click()
        assert wait_held(page, held), "the config PUT is sent"
        assert_busy(page, sel + " .config-body form button[type=submit]", "Send")
        send.click(force=True)
        page.wait_for_timeout(300)
        assert len(sent) == 1, f"one PUT for two clicks: {sent}"
        assert list(sent[0].keys()) == ["comfort_temp"], f"the changed field alone is sent: {sent}"
        answer_all(held, OK)
        assert wait_until(page, "(() => { const b = document.querySelector(%r); return b && !b.classList.contains('busy'); })()"
                          % (sel + " .config-body form button[type=submit]"), 5), "Send stops turning once answered"
        assert send.is_disabled(), "once the Cube took the value, nothing differs"
    finally:
        unhold(page, "**/rooms/*/config", held)
    tile.locator(".config-tabs .close").click()


def reset_all_in_view(page, tile):
    """Reset all, scrolled into view with the page at rest: at 390 px the
    scroll compacts the header a frame later (ui/src/chrome/scroll.ts stickyHeader),
    and the page then moves by 53 px, so a click aimed before that lands
    on the note above the button."""
    reset = tile.locator(".prog-reset-all")
    reset.scroll_into_view_if_needed()
    assert scroll_settled(page), "the page comes to rest"
    return reset


def test_week_programme_send_is_off_until_a_point_changes(page, case):
    """The week programme's Send is off until a switch point changes, and
    off again after Reset all."""
    tile, _ = first_tile(page)
    config_tab(tile, "program")
    send = tile.locator(".config-body form button[type=submit]")
    assert send.is_disabled(), "Send is off with the programme as loaded"
    temp = tile.locator(".prog-point input[type=number]").first
    was = float(temp.input_value())
    temp.fill("%g" % (was + 0.5 if was < 30 else was - 0.5))
    temp.press("Tab")
    assert wait_until(page, "!!document.querySelector('.prog-days .day.dirty')", 5), "the day is marked as changed"
    assert send.is_enabled(), "a changed point turns Send on"
    reset_all_in_view(page, tile).click()
    assert send.is_disabled(), "Reset all turns Send off"
    tile.locator(".config-tabs .close").click()


def test_a_redraw_of_the_rooms_keeps_a_click_in_the_configuration(page, case):
    """A redraw of every tile, as a metadata event's reload makes, between
    the press and the release of a click on Reset all leaves the tile with
    the focus as it is, so that the click counts; the tile is the one it
    was, also once the configuration is closed."""
    tile, sel = first_tile(page)
    config_tab(tile, "program")
    send = tile.locator(".config-body form button[type=submit]")
    temp = tile.locator(".prog-point input[type=number]").first
    was = float(temp.input_value())
    temp.fill("%g" % (was + 0.5 if was < 30 else was - 0.5))
    temp.press("Tab")
    assert wait_until(page, "!!document.querySelector('.prog-days .day.dirty')", 5), "the day is marked as changed"
    box = reset_all_in_view(page, tile).bounding_box()
    page.mouse.move(box["x"] + box["width"] / 2, box["y"] + box["height"] / 2)
    page.mouse.down()
    assert page.evaluate("document.activeElement === document.querySelector(%r)" % (sel + " .prog-reset-all")), "the press is on Reset all"
    page.evaluate("document.querySelector(%r).dataset.before = '1'; renderRooms()" % sel)
    page.mouse.up()
    assert send.is_disabled(), "Reset all counts with a redraw in the click"
    tile.locator(".config-tabs .close").click()
    assert page.evaluate("document.querySelector(%r).dataset.before" % sel) == "1", "the tile is the one it was"


def test_copy_send_is_off_until_a_room_is_ticked(page, case):
    """Copy's Send is off until a room to copy to is ticked, and again
    once it is unticked."""
    tile, _ = first_tile(page)
    config_tab(tile, "copy")
    send = tile.locator(".config-body form button[type=submit]")
    assert send.is_disabled(), "Send is off with no room ticked"
    room = tile.locator(".choices").first.locator(".choices-list .switch").first
    room.wait_for()
    room.click()
    assert send.is_enabled(), "a room ticked turns Send on"
    tile.locator(".choices").first.locator(".choices-list .switch").first.click()
    assert send.is_disabled(), "the room unticked turns Send off"
    tile.locator(".config-tabs .close").click()


def test_house_send_turns_and_needs_a_room(page, case):
    """The House panel's Send is off while no room is ticked; held, it
    turns, and a second click sends nothing."""
    press_house(page, "auto")
    send = page.locator(".house-panel button[type=submit]")
    page.locator(".house-panel .checks .check-all input").uncheck()
    assert send.is_disabled(), "Send is off with no room ticked"
    page.locator(".house-panel .checks .check-all input").check()
    assert send.is_enabled(), "All rooms turns Send on"
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        send.click()
        assert wait_held(page, held), "the first room's PUT is sent"
        assert_busy(page, ".house-panel button[type=submit]", "the House panel's Send")
        send.click(force=True)
        page.wait_for_timeout(300)
        assert len(sent) == 1, f"one PUT at a time, the second click sending nothing: {sent}"
        def answered_all():
            answer_all(held)
            return busy_state(page, ".house-panel button[type=submit]")[1]

        settled(page, answered_all, lambda busy: busy is False)
        assert busy_state(page, ".house-panel button[type=submit]") == [False, False, None], "Send is back once every room answered"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
    page.locator(".house-panel .form-cancel").click()


def test_house_holiday_sends_vacation_to_each_room(page, case):
    """The House tile's Holiday sends a room command to each room ticked,
    one after another, and to none unticked: holiday at OFF until a week
    ahead at 06:00, as the form's defaults are (AP RoomsPage v1.0, Block
    7, D6-A, D7-A); each room's outcome in the result line. Every PUT is
    held at its route and answered with a stub. Fails on the page before,
    which had no Holiday."""
    press_house(page, "holiday")
    page.locator(".house-panel").wait_for(state="visible")
    rooms = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    assert len(rooms) >= 3, f"the fake Cube's rooms with a thermostat: {rooms}"
    page.locator(".house-panel .checks .check-all input").check()
    page.locator(".house-panel .checks .check:not(.check-all) input").first.uncheck()
    ticked = rooms[1:]
    until = page.evaluate("""(() => {
      const d = new Date(), p = (n) => String(n).padStart(2, "0");
      const w = new Date(d.getFullYear(), d.getMonth(), d.getDate() + 7, 6, 0);
      return w.getFullYear() + "-" + p(w.getMonth() + 1) + "-" + p(w.getDate()) + " 06:00";
    })()""")
    held, bodies = [], []

    def handle(route):
        if route.request.method != "PUT":
            route.continue_()
            return
        rid = int(route.request.url.split("/rooms/")[1].split("/")[0])
        bodies.append((rid, route.request.post_data_json))
        held.append(route)

    safe_route(page, "**/rooms/*/setpoint", handle)
    try:
        page.locator(".house-panel button[type=submit]").click()
        for n in range(1, len(ticked) + 1):
            assert wait_held(page, held), f"room {n} of {len(ticked)} is sent"
            assert len(bodies) == n, f"one room after another: {bodies}"
            answer_all(held)
        assert wait_until(page, "!document.querySelector('.house-panel button[type=submit]').classList.contains('busy')", 5), "every room answered"
        page.wait_for_timeout(300)
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
    want = [(rid, {"mode": "vacation", "temp": 4.5, "until": until}) for rid in ticked]
    assert bodies == want, f"holiday at OFF until a week ahead to each room ticked: {bodies}"
    result = page.locator(".house-panel .tile-result").inner_text()
    assert len(result.strip().splitlines()) == len(ticked), f"each room's outcome: {result!r}"
    page.locator(".house-panel .form-cancel").click()


def one_room_ticked(page):
    """The House form's first room alone ticked; its id."""
    page.locator(".house-panel .checks .check-all input").uncheck()
    page.locator(".house-panel .checks .check:not(.check-all) input").first.check()
    return page.evaluate("state.rooms.filter(roomThermostat)[0].id")


def send_held(page):
    """Sends the House form, its PUTs held at their route and answered
    with a stub; the bodies sent, once Send is back or after a while."""
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        page.locator(".house-panel button[type=submit]").click()
        wait_held(page, held, seconds=3)
        answer_all(held)
        wait_until(page, "!document.querySelector('.house-panel button[type=submit]').classList.contains('busy')", 5)
        page.wait_for_timeout(300)
        answer_all(held)
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
    return sent


def test_house_sends_with_a_hidden_date_off_its_step(page, case):
    """A date and time between the field's steps (18:15), then Permanently:
    the hidden date is no part of the form, and Send sends MANU at the
    first room's setpoint. Fails on the page before, where the hidden field
    was checked all the same and Send did nothing."""
    press_house(page, "manu")
    page.locator(".house-panel").wait_for(state="visible")
    one_room_ticked(page)
    page.locator(".house-panel input[name^=house-duration][value=until]").check()
    page.locator(".house-panel input.house-until").fill(days_ahead(page, 1, "18:15"))
    page.locator(".house-panel input[name^=house-duration][value=permanent]").check()
    setpoint = page.evaluate("roomState(state.rooms.find(roomThermostat)).setpoint")
    sent = send_held(page)
    assert sent == [{"mode": "manual", "temp": setpoint}], f"MANU sent, the hidden date no hindrance: {sent}"
    page.locator(".house-panel .form-cancel").click()


def test_house_sends_with_a_hidden_temperature_off_its_step(page, case):
    """A temperature between the field's steps (21.3) and a date between
    its steps typed for MANU, then AUTO: neither hidden field is part of the
    form, and Send sends AUTO. Fails on the page before, where the hidden
    fields were checked all the same and Send did nothing."""
    press_house(page, "manu")
    page.locator(".house-panel").wait_for(state="visible")
    one_room_ticked(page)
    page.locator(".house-panel input[type=number]").fill("21.3")
    page.locator(".house-panel input[name^=house-duration][value=until]").check()
    page.locator(".house-panel input.house-until").fill(days_ahead(page, 1, "18:15"))
    page.locator(".house-panel input[name^=house-mode][value=auto]").check()
    sent = send_held(page)
    assert sent == [{"mode": "auto"}], f"AUTO sent, the hidden fields no hindrance: {sent}"
    page.locator(".house-panel .form-cancel").click()


def test_house_refuses_a_past_end(page, case):
    """A holiday whose end has passed is refused at Send: nothing is sent,
    the field is marked and says why, the focus on it; a later end clears
    the mark. Fails on the page before, which sent it to every room."""
    press_house(page, "holiday")
    page.locator(".house-panel").wait_for(state="visible")
    one_room_ticked(page)
    until = page.locator(".house-panel input.house-until")
    until.fill("2020-01-02T18:00")
    sent = send_held(page)
    assert sent == [], f"nothing sent: {sent}"
    assert until.get_attribute("aria-invalid") == "true", "the field marked"
    limit = page.locator(".house-panel .field-limit")
    assert limit.is_visible() and limit.inner_text().strip() == page.evaluate("t('house.untilPast')"), f"why: {limit.inner_text()!r}"
    assert until.get_attribute("aria-describedby") == "house-until-%s-limit" % CUBE, "the field described by why"
    assert page.evaluate("document.activeElement === document.querySelector('.house-panel input.house-until')"), "the focus on the field"
    until.fill(days_ahead(page, 1, "18:00"))
    assert until.get_attribute("aria-invalid") is None and not limit.is_visible(), "a later end clears the mark"
    page.locator(".house-panel .form-cancel").click()


# The text of the House panel's duration until the next switch point.
SWITCH_TEXT = ".house-panel label:has(input[name^=house-duration][value=switch]) span"


def switch_says(page, key, params=None):
    """Waits until the House panel's choice until the next switch point says
    the page's text of key with params."""
    want = page.evaluate("([k, p]) => t(k, p)", [key, params or {}])
    ok, got = settled(page, lambda: page.locator(SWITCH_TEXT).text_content(), lambda g: g == want)
    assert ok, f"the choice until the next switch point says {want!r}: {got!r}"


def send_each(page, rooms):
    """Sends the House form, one room after another, each PUT held and
    answered with a stub; the bodies sent, by room."""
    held, bodies = [], []

    def handle(route):
        if route.request.method != "PUT":
            route.continue_()
            return
        bodies.append((int(route.request.url.split("/rooms/")[1].split("/")[0]), route.request.post_data_json))
        held.append(route)

    safe_route(page, "**/rooms/*/setpoint", handle)
    try:
        page.locator(".house-panel button[type=submit]").click()
        for n in range(1, rooms + 1):
            assert wait_held(page, held), f"room {n} of {rooms} is sent"
            answer_all(held)
        assert wait_until(page, "!document.querySelector('.house-panel button[type=submit]').classList.contains('busy')", 5), "every room answered"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
    return bodies


def test_house_until_the_next_switch(page, case, reads):
    """ECO with "until the next switch point" (AP SetpointModes v1.0, Block
    6): the choice names the ticked rooms' next switch point, one time where
    they share it, else the first and the last, none where no ticked room
    has one, and follows the ticks; a time within the next 24 hours by the
    Cube's clock is written alone, a later one with its date. Send sends
    auto with each room's eco temperature, each result line naming that
    room's time; COMFORT sends the comfort one; MANU chosen then sends
    permanently."""
    rooms = page.evaluate("state.rooms.filter(roomThermostat).map((r) => ({id: r.id, name: r.name}))")
    assert len(rooms) >= 3, f"the fake Cube's rooms with a thermostat: {rooms}"
    ids = [r["id"] for r in rooms]
    temps = {rid: page.evaluate("(rid) => presetTemps(state.rooms.find((r) => r.id === rid))", rid) for rid in ids}
    at = "2031-03-05 17:00"
    later = "2031-03-07 06:00"
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}
    boxes = page.locator(".house-panel .checks .check:not(.check-all) input")
    try:
        for rid in ids:
            nxt[rid][:] = [at, "2031-03-05 12:00:00"]
        press_house(page, "eco")
        page.locator(".house-panel .checks .check-all input").check()
        switch_says(page, "room.presetUntilTime", {"time": "17:00"})
        page.locator(".house-panel .form-cancel").click()

        nxt[ids[1]][0] = later
        nxt[ids[2]][0] = ""
        press_house(page, "eco")
        later_text = page.evaluate("fmtUntil(%r)" % later)
        switch_says(page, "room.presetUntilTime", {"time": "17:00–" + later_text})
        for i in range(boxes.count()):
            if i != 1:
                boxes.nth(i).uncheck()
        switch_says(page, "room.presetUntilDate", {"date": later_text})
        boxes.nth(2).check()
        boxes.nth(1).uncheck()
        switch_says(page, "room.presetUntilSwitch")
        page.locator(".house-panel .checks .check-all input").check()
        switch_says(page, "room.presetUntilTime", {"time": "17:00–" + later_text})

        page.locator(".house-panel input[name^=house-duration][value=switch]").check()
        bodies = send_each(page, len(ids))
        assert bodies == [(rid, {"mode": "auto", "temp": temps[rid]["eco"]}) for rid in ids], f"auto with each room's eco: {bodies}"

        def said(rid, temp, key, params):
            return page.evaluate("""([rid, temp, key, params]) => {
              const temps = { temp: fmtSetpoint(temp), label: fmtSetpoint(temp) };
              return t("house.roomOk", { room: state.rooms.find((r) => r.id === rid).name, what: t(key, Object.assign(temps, params)) });
            }""", [rid, temp, key, params])

        lines = page.locator(".house-panel .tile-result").inner_text().strip().splitlines()
        want = [said(rid, temps[rid]["eco"], "house.tempUntilTime", {"time": "17:00"}) for rid in ids]
        want[1] = said(ids[1], temps[ids[1]]["eco"], "house.tempUntil", {"until": later_text})
        want[2] = said(ids[2], temps[ids[2]]["eco"], "label.presetAuto", {})
        assert lines == want, f"each room's time: {lines}"

        page.locator(".house-panel input[name^=house-mode][value=comfort]").check()
        bodies = send_each(page, len(ids))
        assert bodies == [(rid, {"mode": "auto", "temp": temps[rid]["comfort"]}) for rid in ids], f"auto with each room's comfort: {bodies}"

        page.locator(".house-panel input[name^=house-mode][value=manual]").check()
        temp = float(page.locator(".house-panel input[type=number]").input_value())
        bodies = send_each(page, len(ids))
        assert bodies == [(rid, {"mode": "manual", "temp": temp}) for rid in ids], f"MANU permanently: {bodies}"
        page.locator(".house-panel .form-cancel").click()
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)
        page.evaluate("state.rooms.forEach((r) => { roomUI(r).awaiting = null; })")


def test_house_without_the_switch_points(page, case, watch):
    """Where the programmes cannot be read, the choice until the next
    switch point names no time, and it can still be sent."""
    watch.expected.append(("/program", 500))  # the failed reads' answer, on purpose
    asked = []

    def failed(route):
        asked.append(route.request.url)
        route.fulfill(status=500, content_type="application/json", body='{"error": "no"}')

    safe_route(page, "**/rooms/*/program", failed)
    press_house(page, "eco")
    assert wait_held(page, asked, n=page.evaluate("state.rooms.filter(roomThermostat).length")), "each room's programme is asked for"
    one_room_ticked(page)
    switch_says(page, "room.presetUntilSwitch")
    page.locator(".house-panel input[name^=house-duration][value=switch]").check()
    bodies = send_each(page, 1)
    assert [b["mode"] for _, b in bodies] == ["auto"] and "temp" in bodies[0][1], f"auto with the room's eco: {bodies}"
    page.locator(".house-panel .form-cancel").click()


# The Cube's clock at the read and a switch point: whether the House panel
# writes it as its time of day alone, within the next 24 hours, or with its
# date.
HOUSE_ENDS = [("2031-03-05 20:00:00", "2031-03-06 06:00", True),
              ("2031-03-05 20:00:00", "2031-03-06 20:00", True),
              ("2031-03-05 20:00:00", "2031-03-06 20:01", False),
              ("2031-03-05 00:00:30", "2031-03-05 23:59", True),
              ("", "2031-03-05 06:00", False)]


def test_house_writes_an_end_within_24_hours_as_its_time(page, case, reads):
    """The House panel's choice until the next switch point, its range and
    the result lines write an end within the next 24 hours, by the Cube's
    clock, as its time of day alone, tomorrow's 06:00 seen at 20:00 so and
    one exactly 24 hours on, a later one with its date, as any end where
    that clock is unknown."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}
    result = page.locator(".house-panel .tile-result")

    def written(end, alone):
        return end[11:] if alone else page.evaluate("fmtUntil(%r)" % end)

    def said(end, alone):
        """The first room's result line for a switch point."""
        key, name = ("house.tempUntilTime", "time") if alone else ("house.tempUntil", "until")
        return page.evaluate("""([key, params]) => {
          const r = state.rooms.find(roomThermostat);
          return presetTemps(r).then((p) => t("house.roomOk", { room: r.name, what: t(key, Object.assign({ temp: fmtSetpoint(p.eco) }, params)) }));
        }""", [key, {name: written(end, alone)}])

    def choice(end, alone):
        return ("room.presetUntilTime", {"time": written(end, alone)}) if alone else ("room.presetUntilDate", {"date": written(end, alone)})

    try:
        for now, end, alone in HOUSE_ENDS:
            for rid in ids:
                nxt[rid][:] = [end, now]
            press_house(page, "eco")
            one_room_ticked(page)
            switch_says(page, *choice(end, alone))
            page.locator(".house-panel input[name^=house-duration][value=switch]").check()
            send_each(page, 1)
            want = said(end, alone)
            assert result.inner_text().strip() == want, f"the clock {now!r}, {end}: {want!r}, not {result.inner_text()!r}"
            page.locator(".house-panel .form-cancel").click()

        # a range: each end by the rule, the words by its first
        now = "2031-03-05 20:00:00"
        near, far, farther = "2031-03-06 06:00", "2031-03-07 06:00", "2031-03-08 06:00"
        for first, last, alone in ((near, far, True), (far, farther, False)):
            for rid in ids:
                nxt[rid][:] = [last, now]
            nxt[ids[0]][0] = first
            press_house(page, "eco")
            page.locator(".house-panel .checks .check-all input").check()
            time = written(first, alone) + "–" + written(last, False)
            switch_says(page, "room.presetUntilTime" if alone else "room.presetUntilDate", {"time" if alone else "date": time})
            page.locator(".house-panel .form-cancel").click()
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)
        page.evaluate("state.rooms.forEach((r) => { roomUI(r).awaiting = null; })")


@pytest.mark.clock
def test_house_reads_the_switch_points_again(page, case, reads):
    """While the panel is open the programmes are read again: a minute before
    a switch point by the Cube's clock, a second after it, and every minute.
    From a minute before it neither the choice nor its room's result line
    names it, and the choice does not name the other rooms' times alone."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}

    def tell(first, others, now):
        for rid in ids:
            nxt[rid][:] = [first if rid == ids[0] else others, now]

    def said(rid, key, params):
        return page.evaluate("""([rid, key, params]) => {
          const r = state.rooms.find((r) => r.id === rid);
          return presetTemps(r).then((p) => t("house.roomOk",
            { room: r.name, what: t(key, Object.assign({ temp: fmtSetpoint(p.eco), label: fmtSetpoint(p.eco) }, params)) }));
        }""", [rid, key, params])

    later = "2031-03-06 06:00"
    try:
        # 90 s before the first room's switch point: named, until a minute before it
        tell("2031-03-05 22:00", later, "2031-03-05 21:58:30")
        press_house(page, "eco")
        page.locator(".house-panel .checks .check-all input").check()
        switch_says(page, "room.presetUntilTime", {"time": "22:00\u201306:00"})
        tell("2031-03-05 22:00", later, "2031-03-05 21:59:01")
        page.clock.run_for(30_500)
        switch_says(page, "room.presetUntilSwitch")
        page.locator(".house-panel input[name^=house-duration][value=switch]").check()
        page.clock.run_for(600)  # past the half second of the choice's change
        send_each(page, len(ids))
        lines = page.locator(".house-panel .tile-result").inner_text().strip().splitlines()
        want = [said(ids[0], "label.presetAuto", {})] + [said(rid, "house.tempUntilTime", {"time": "06:00"}) for rid in ids[1:]]
        assert lines == want, f"a time that has come is not named: {lines}"

        tell("2031-03-05 23:00", later, "2031-03-05 22:00:01")
        page.clock.run_for(60_500)
        switch_says(page, "room.presetUntilTime", {"time": "23:00\u201306:00"})
        tell(later, later, "2031-03-05 22:01:00")
        page.clock.run_for(60_500)
        switch_says(page, "room.presetUntilTime", {"time": "06:00"})
        page.locator(".house-panel .form-cancel").click()
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)
        page.evaluate("state.rooms.forEach((r) => { roomUI(r).awaiting = null; })")


@pytest.mark.clock
def test_house_takes_a_switch_point_a_minute_off_as_come(page, case, reads):
    """The server cuts the Cube's time to the second, so a read often finds it
    exactly a minute before a switch point: from that moment on the House
    panel's choice names it no more, as the form opens and with the read that
    is timed for it."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}
    first = page.locator(".house-panel .checks .check:not(.check-all) input").first
    both = {"time": "22:00\u201306:00"}

    def tell(now):
        for rid in ids:
            nxt[rid][:] = ["2031-03-05 22:00" if rid == ids[0] else "2031-03-06 06:00", now]

    try:
        pause_clock(page)  # no time passes between a read and what shows it
        tell("2031-03-05 21:59:00")
        press_house(page, "eco")
        page.locator(".house-panel .checks .check-all input").check()
        first.uncheck()
        switch_says(page, "room.presetUntilTime", {"time": "06:00"})  # the reads are in
        first.check()
        switch_says(page, "room.presetUntilSwitch")
        page.locator(".house-panel .form-cancel").click()

        tell("2031-03-05 21:58:59")  # a second earlier: not yet
        press_house(page, "eco")
        switch_says(page, "room.presetUntilTime", both)
        tell("2031-03-05 21:59:00")
        page.clock.run_for(1_100)
        switch_says(page, "room.presetUntilSwitch")
        page.locator(".house-panel .form-cancel").click()
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)


def record_setpoints(page):
    """Each setpoint PUT from now on answered with a stub; the list of
    (room, body) it fills."""
    sent = []

    def handle(route):
        if route.request.method != "PUT":
            route.continue_()
            return
        sent.append((int(route.request.url.split("/rooms/")[1].split("/")[0]), route.request.post_data_json))
        route.fulfill(status=200, content_type="application/json", body=OK)

    safe_route(page, "**/rooms/*/setpoint", handle)
    return sent


SEND_IDLE = "!document.querySelector('.house-panel button[type=submit]').classList.contains('busy')"


def room_lines(page, times):
    """The result lines of ECO until each room's next switch point, times
    the time of day each names, by room id."""
    return page.evaluate("""(times) => Promise.all(state.rooms.filter(roomThermostat).map((r) => presetTemps(r).then((p) =>
      t("house.roomOk", { room: r.name, what: t("house.tempUntilTime", { temp: fmtSetpoint(p.eco), time: times[r.id] }) }))))""",
                         {str(rid): time for rid, time in times.items()})


def result_says(page, want):
    """Waits until the House panel's result line reads want."""
    result = page.locator(".house-panel .tile-result")
    ok, got = settled(page, lambda: result.inner_text().strip() if result.count() else "", lambda g: g == want)
    assert ok, f"the result line says {want!r}: {got!r}"


@pytest.mark.clock
def test_house_send_after_a_sleep_sends_nothing_unread(page, case, reads):
    """Send until the next switch point reads the programmes again first: in
    a tab that slept, its clock moved on and no timer run, the choice follows
    the read, nothing is sent and the result line says so. A second press at
    once does nothing; one half a second later sends, the result lines
    naming what was just read."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}

    def tell(end, now):
        for rid in ids:
            nxt[rid][:] = [end, now]

    send = page.locator(".house-panel button[type=submit]")
    sent = record_setpoints(page)
    try:
        tell("2031-03-05 17:00", "2031-03-05 12:00:00")
        press_house(page, "eco")
        page.locator(".house-panel .checks .check-all input").check()
        switch_says(page, "room.presetUntilTime", {"time": "17:00"})
        page.locator(".house-panel input[name^=house-duration][value=switch]").check()
        pause_clock(page)
        tell("2031-03-05 22:00", "2031-03-05 17:05:00")
        page.clock.set_system_time((page.evaluate("Date.now()") + 5 * 3_600_000 + 300_000) / 1000)
        nothing = page.evaluate("t('house.changed')")
        send.click()
        switch_says(page, "room.presetUntilTime", {"time": "22:00"})
        result_says(page, nothing)
        assert wait_until(page, SEND_IDLE, 5), "Send is back"
        assert not sent, f"a choice not read sends nothing: {sent}"
        send.click()  # at once: the choice's time is new
        assert wait_until(page, SEND_IDLE, 5), "Send is back"
        assert not sent, f"nor the second press at once: {sent}"
        result_says(page, nothing)
        page.clock.run_for(600)
        send.click()
        assert wait_held(page, sent, n=len(ids)), f"a press half a second later sends: {sent}"
        result_says(page, "\n".join(room_lines(page, {rid: "22:00" for rid in ids})))
        assert [rid for rid, _ in sent] == ids, f"each room once: {sent}"
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)
        page.evaluate("state.rooms.forEach((r) => { roomUI(r).awaiting = null; })")


def test_house_send_names_what_it_has_just_read(page, case, reads):
    """A programme changed elsewhere: where the choice would then say another
    time, Send sends nothing; where it says the same, as with a change
    between the first and the last time, Send sends and each result line
    names its room's time as just read."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    assert len(ids) >= 3, ids
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}
    times = {rid: "22:00" for rid in ids}
    times[ids[0]], times[ids[1]] = "18:00", "19:00"
    for rid in ids:
        nxt[rid][:] = ["2031-03-05 " + times[rid], "2031-03-05 12:00:00"]
    send = page.locator(".house-panel button[type=submit]")
    sent = record_setpoints(page)
    try:
        press_house(page, "eco")
        page.locator(".house-panel .checks .check-all input").check()
        switch_says(page, "room.presetUntilTime", {"time": "18:00\u201322:00"})
        page.locator(".house-panel input[name^=house-duration][value=switch]").check()
        times[ids[1]] = "20:00"  # between the first and the last
        nxt[ids[1]][0] = "2031-03-05 20:00"
        send.click()
        assert wait_held(page, sent, n=len(ids)), f"the same choice sends: {sent}"
        result_says(page, "\n".join(room_lines(page, times)))

        del sent[:]
        nxt[ids[0]][0] = "2031-03-05 14:00"
        send.click()
        switch_says(page, "room.presetUntilTime", {"time": "14:00\u201322:00"})
        result_says(page, page.evaluate("t('house.changed')"))
        assert wait_until(page, SEND_IDLE, 5), "Send is back"
        assert not sent, f"another choice sends nothing: {sent}"
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)
        page.evaluate("state.rooms.forEach((r) => { roomUI(r).awaiting = null; })")


@pytest.mark.parametrize("change", ["closed", "rooms", "mode", "duration"])
def test_house_drops_a_send_whose_read_is_out(page, case, reads, change):
    """A press of Send until the next switch point whose read is still out
    when the panel is closed, or the ticks, the mode or the duration change,
    sends nothing."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}
    for rid in ids:
        nxt[rid][:] = ["2031-03-05 17:00", "2031-03-05 12:00:00"]
    sent = record_setpoints(page)
    reading = []
    try:
        press_house(page, "eco")
        page.locator(".house-panel .checks .check-all input").check()
        switch_says(page, "room.presetUntilTime", {"time": "17:00"})
        page.locator(".house-panel input[name^=house-duration][value=switch]").check()
        hold(page, "**/rooms/*/program", "GET", reading, [], fallback=True)
        page.locator(".house-panel button[type=submit]").click()
        assert wait_held(page, reading, n=len(ids)), "the press reads the programmes"
        if change == "closed":
            page.locator(".house-panel .form-cancel").click()
        elif change == "rooms":
            page.locator(".house-panel .checks .check:not(.check-all) input").first.uncheck()
        elif change == "mode":
            page.locator(".house-panel input[name^=house-mode][value=comfort]").check()
        else:
            page.locator(".house-panel input[name^=house-duration][value=permanent]").check()
        for route in reading:
            route.fallback()
        assert wait_until(page, SEND_IDLE, 5), "the read is answered"
        assert not sent, f"the press is dropped: {sent}"
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)
        page.evaluate("state.rooms.forEach((r) => { roomUI(r).awaiting = null; })")


def test_house_drops_a_send_where_the_temperature_changes_while_it_reads(page, case):
    """MANU's temperature is part of what a press is made for: typed anew
    while Send's read of the rooms is out, it drops the press, where half a
    value would else be sent; the next press sends what the field then
    holds."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    sent = record_setpoints(page)
    reading = []
    try:
        press_house(page, "manu")
        page.locator(".house-panel .checks .check-all input").check()
        temp = page.locator(".house-panel input[type=number]")
        temp.fill("20")
        hold(page, ROOMS, "GET", reading, [])
        page.locator(".house-panel button[type=submit]").click()
        assert wait_held(page, reading), "the press reads the rooms"
        temp.fill("2")  # on the way to 21
        for route in reading:
            route.continue_()
        assert wait_until(page, SEND_IDLE, 5), "the read is answered"
        assert not sent, f"the press is dropped: {sent}"
        page.unroute(ROOMS)
        temp.fill("21")
        page.locator(".house-panel button[type=submit]").click()
        assert wait_held(page, sent, n=len(ids)), f"the next press sends: {sent}"
        assert sent == [(rid, {"mode": "manual", "temp": 21}) for rid in ids], f"what the field holds: {sent}"
    finally:
        unhold(page, ROOMS, [])
        page.evaluate("state.rooms.forEach((r) => { roomUI(r).awaiting = null; })")


def test_house_names_no_time_where_a_room_cannot_be_read(page, case, reads, watch):
    """Where a ticked room's programme cannot be read, the choice until the
    next switch point names no time, not the other rooms' times alone."""
    watch.expected.append(("/program", 500))  # the failed read's answer, on purpose
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}
    for rid in ids:
        nxt[rid][:] = ["2031-03-05 17:00", "2031-03-05 12:00:00"]
    program = "**/rooms/%d/program" % ids[0]

    def failed(route):
        route.fulfill(status=500, content_type="application/json", body='{"error": "no"}')

    safe_route(page, program, failed)
    first = page.locator(".house-panel .checks .check:not(.check-all) input").first
    try:
        press_house(page, "eco")
        page.locator(".house-panel .checks .check-all input").check()
        first.uncheck()
        switch_says(page, "room.presetUntilTime", {"time": "17:00"})  # the reads are in
        first.check()
        switch_says(page, "room.presetUntilSwitch")
        page.locator(".house-panel .form-cancel").click()
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)


def test_house_reads_the_programmes_it_needs(page, case, reads):
    """Every room's programme is read while ECO or COMFORT is chosen, which
    offer the next switch point; for AUTO and MANU those of the rooms on
    holiday alone, for the Cube's clock, and none where no room is; for
    Holiday none."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    asked = []
    page.on("request", lambda r: asked.append(r.url) if r.url.endswith("/program") else None)
    press_house(page, "auto")
    for mode in ("manual", "vacation", "auto"):
        page.locator(".house-panel input[name^=house-mode][value=%s]" % mode).check()
    page.evaluate("api('GET', 'api/v1/cubes/' + state.serial + '/rooms')")  # a round trip: a request made before it has been noted
    assert not asked, f"no programme is read without a holiday: {asked}"
    page.locator(".house-panel input[name^=house-mode][value=eco]").check()
    assert wait_held(page, asked, n=len(ids)), f"ECO reads each room's: {asked}"
    page.locator(".house-panel .form-cancel").click()

    try:
        tell_holiday(page, reads, ids[1], "2031-04-01 12:00")
        page.evaluate("loadRooms()")
        del asked[:]
        press_house(page, "auto")
        assert wait_held(page, asked), "AUTO reads the room on holiday"
        page.evaluate("api('GET', 'api/v1/cubes/' + state.serial + '/rooms')")
        assert [url.split("/rooms/")[1] for url in asked] == ["%d/program" % ids[1]], f"that room's alone: {asked}"
        page.locator(".house-panel .form-cancel").click()
    finally:
        reads.clear(ROOMS)


def tell_holiday(page, reads, rid, until):
    """The room rid's thermostats told on holiday until until (None: with no
    end) from the page's next read of the rooms on."""
    reads.room(rid)
    for rf in page.evaluate("(rid) => state.rooms.find((r) => r.id === rid).devices.filter(isThermostat).map((d) => d.rf_address)", rid):
        reads.device(rf, state={"mode": "vacation", "until": until})


def holiday_line(page, rooms):
    """The House panel's line of the holidays a send ends, rooms (room id,
    "time", "date" or None for no end, the end)."""
    return page.evaluate("""(rooms) => t("house.endsHoliday", { rooms: rooms.map(([rid, form, end]) => {
      const room = state.rooms.find((r) => r.id === rid).name;
      if (form === "time") return t("house.holidayRoomTime", { room, time: end.slice(11) });
      return form === "date" ? t("house.holidayRoomDate", { room, date: fmtUntil(end) }) : room;
    }).join(", ") })""", rooms)


def line_says(page, want):
    """Waits until the House panel's line of the holidays reads want, "" for none."""
    line = page.locator(".house-panel .house-holidays")
    ok, got = settled(page, lambda: line.text_content(), lambda g: g == want)
    assert ok, f"the line of the holidays says {want!r}: {got!r}"


@pytest.mark.clock
def test_house_names_the_holidays_a_send_ends(page, case, reads):
    """The House panel names each ticked room on holiday wherever Send sends
    auto or manual, which ends the holiday (D19-B): AUTO, MANU, ECO and
    COMFORT permanently and until the next switch point; not with an end,
    which sends a holiday. Each end is written by the rule of the next 24
    hours, none where unknown; a holiday that counts as over, from a minute
    before its end by the Cube's clock, is not named; a room of which one
    thermostat alone is on holiday is. A screen reader is told of the line,
    the ticks take rooms out of it, without waiting for the programmes to
    be read again, and what is sent stays the same."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    near, far, none, over, mixed = ids[:5]
    held = []
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}
    for rid in ids:
        nxt[rid][:] = ["2031-03-05 17:00", "2031-03-05 12:00:00"]
    tell_holiday(page, reads, near, "2031-03-05 18:00")
    tell_holiday(page, reads, far, "2031-04-01 12:00")
    tell_holiday(page, reads, none, None)
    tell_holiday(page, reads, over, "2031-03-05 12:01")
    # a second thermostat in a room of the fake Cube's, it alone on holiday
    like = page.evaluate("(rid) => roomThermostat(state.rooms.find((r) => r.id === rid)).rf_address", mixed)
    reads.device("0fffff", like=like, state={"mode": "vacation", "until": "2031-03-05 19:00"})
    page.evaluate("loadRooms()")
    named = {near: [near, "time", "2031-03-05 18:00"], far: [far, "date", "2031-04-01 12:00"], none: [none, None, ""],
             mixed: [mixed, "time", "2031-03-05 19:00"]}

    def line(without=()):
        rows = [named[rid] for rid in ids if rid in named and rid not in without]
        return holiday_line(page, rows) if rows else ""

    def box(rid):
        return page.locator(".house-panel .checks .check:not(.check-all) input").nth(ids.index(rid))

    def chosen(mode, duration=None):
        page.locator(".house-panel input[name^=house-mode][value=%s]" % mode).check()
        if duration:
            page.locator(".house-panel input[name^=house-duration][value=%s]" % duration).check()

    try:
        press_house(page, "auto")
        page.locator(".house-panel .checks .check-all input").check()
        line_says(page, line())
        assert page.locator(".house-panel .house-holidays [role=status]").text_content() == line(), "a screen reader is told"
        chosen("vacation")
        line_says(page, "")
        for mode in ("manual", "eco", "comfort"):
            chosen(mode, "permanent")
            line_says(page, line())
            chosen(mode, "until")
            line_says(page, "")
        chosen("eco", "switch")
        line_says(page, line())
        box(near).uncheck()
        line_says(page, line(without=[near]))
        for rid in (far, none, mixed):
            box(rid).uncheck()
        line_says(page, "")
        page.locator(".house-panel .checks .check-all input").check()
        chosen("auto")
        line_says(page, line())
        # with AUTO the rooms on holiday alone are read: fewer of them, and the answers in stand while the new reads are out
        hold(page, "**/rooms/*/program", "GET", held, [], fallback=True)
        box(near).uncheck()
        assert wait_held(page, held, n=4), "the programmes are read again"
        line_says(page, line(without=[near]))
        for route in held:
            route.fallback()  # to what the test tells of the programmes
        held.clear()
        page.unroute("**/rooms/*/program")
        box(near).check()
        line_says(page, line())
        page.clock.run_for(600)  # past the half second a changed line ignores Send for
        bodies = send_each(page, len(ids))
        assert bodies == [(rid, {"mode": "auto"}) for rid in ids], f"each room as ever: {bodies}"
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)
        reads.clear(ROOMS)
        page.evaluate("state.rooms.forEach((r) => { roomUI(r).awaiting = null; })")


@pytest.mark.clock
@pytest.mark.parametrize("choice", ["switch", "eco", "auto", "manual"])
def test_house_send_after_a_holiday_set_elsewhere_sends_nothing(page, case, reads, choice):
    """Send reads the rooms again wherever it sends auto or manual: where
    others are on holiday than the panel named, the line follows, nothing is
    sent and the result line says so; a second press at once does nothing,
    one half a second later sends."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}
    for rid in ids:
        nxt[rid][:] = ["2031-03-05 17:00", "2031-03-05 12:00:00"]
    send = page.locator(".house-panel button[type=submit]")
    sent = record_setpoints(page)
    try:
        press_house(page, {"auto": "auto", "manual": "manu"}.get(choice, "eco"))
        page.locator(".house-panel .checks .check-all input").check()
        if choice in ("switch", "eco"):
            switch_says(page, "room.presetUntilTime", {"time": "17:00"})  # the reads are in
        if choice == "switch":
            page.locator(".house-panel input[name^=house-duration][value=switch]").check()
        line_says(page, "")
        pause_clock(page)
        tell_holiday(page, reads, ids[1], "2031-04-01 12:00")  # set elsewhere: the page has not read it
        send.click()
        line_says(page, holiday_line(page, [[ids[1], "date", "2031-04-01 12:00"]]))
        nothing = page.evaluate("t('house.changed')")
        result_says(page, nothing)
        assert wait_until(page, SEND_IDLE, 5), "Send is back"
        assert not sent, f"a holiday not named sends nothing: {sent}"
        send.click()  # at once: the line is new
        assert wait_until(page, SEND_IDLE, 5), "Send is back"
        assert not sent, f"nor the second press at once: {sent}"
        result_says(page, nothing)
        page.clock.run_for(600)
        send.click()
        assert wait_held(page, sent, n=len(ids)), f"a press half a second later sends: {sent}"
        want = {"switch": "auto", "auto": "auto"}.get(choice, "manual")
        assert [(rid, body["mode"]) for rid, body in sent] == [(rid, want) for rid in ids], f"each room once: {sent}"
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)
        reads.clear(ROOMS)
        page.evaluate("state.rooms.forEach((r) => { roomUI(r).awaiting = null; })")


def test_house_names_a_holiday_whose_programme_cannot_be_read(page, case, reads, watch):
    """A room on holiday whose programme, with the Cube's clock, cannot be
    read is named all the same, and the line says that it could not be
    checked whether that holiday is still on."""
    watch.expected.append(("/program", 500))  # the failed read's answer, on purpose
    rid = page.evaluate("state.rooms.filter(roomThermostat)[0].id")

    def failed(route):
        route.fulfill(status=500, content_type="application/json", body='{"error": "no"}')

    try:
        tell_holiday(page, reads, rid, "2031-04-01 12:00")
        page.evaluate("loadRooms()")
        safe_route(page, "**/rooms/%d/program" % rid, failed)
        press_house(page, "auto")
        page.locator(".house-panel .checks .check-all input").check()
        unread = page.evaluate("(rid) => t('house.holidayUnchecked', { rooms: state.rooms.find((r) => r.id === rid).name })", rid)
        line_says(page, holiday_line(page, [[rid, "date", "2031-04-01 12:00"]]) + " " + unread)
        page.locator(".house-panel .form-cancel").click()
    finally:
        reads.clear(ROOMS)


def test_house_sends_nothing_where_the_rooms_cannot_be_read(page, case, watch):
    """Where Send cannot read the rooms, and so not who is on holiday, it
    sends nothing and the result line says why."""
    watch.expected.append(("/rooms?devices=all", 500))  # the failed read's answer, on purpose
    sent = record_setpoints(page)
    asked = []

    def failed(route):
        asked.append(route.request.url)
        route.fulfill(status=500, content_type="application/json", body='{"error": "the rooms are not to be had"}')

    press_house(page, "auto")
    page.locator(".house-panel .checks .check-all input").check()
    safe_route(page, ROOMS, failed)
    page.locator(".house-panel button[type=submit]").click()
    assert wait_held(page, asked), "Send reads the rooms"
    result = page.locator(".house-panel .tile-result")
    ok, got = settled(page, lambda: result.inner_text() if result.count() else "", lambda g: "not to be had" in g)
    assert ok, f"the result line says why: {got!r}"
    assert wait_until(page, SEND_IDLE, 5), "Send is back"
    assert not sent, f"nothing is sent: {sent}"
    page.locator(".house-panel .form-cancel").click()


@pytest.mark.clock
def test_house_holiday_leaves_the_line_as_its_end_comes(page, case, reads):
    """While the panel is open the programmes are read again a minute before
    a named holiday's end by the Cube's clock, and the line drops it then."""
    ids = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    nxt = {rid: tell_next(page, reads, rid) for rid in ids}

    def tell(now):
        for rid in ids:
            nxt[rid][:] = ["2031-03-07 06:00", now]

    tell("2031-03-05 11:58:30")
    tell_holiday(page, reads, ids[0], "2031-03-05 12:00")
    page.evaluate("loadRooms()")
    try:
        press_house(page, "eco")
        page.locator(".house-panel .checks .check-all input").check()
        switch_says(page, "room.presetUntilDate", {"date": page.evaluate("fmtUntil('2031-03-07 06:00')")})
        page.locator(".house-panel input[name^=house-duration][value=switch]").check()
        line_says(page, holiday_line(page, [[ids[0], "time", "2031-03-05 12:00"]]))
        pause_clock(page)  # from here on 30.5 s alone run: short of the minute after which the programmes are read anyway
        tell("2031-03-05 11:59:01")
        asked = sent_requests(page, "GET", "**/rooms/%d/program" % ids[0])
        page.clock.run_for(30_500)
        assert wait_held(page, asked), "the programme is read again a minute before the holiday's end"
        line_says(page, "")
        page.locator(".house-panel .form-cancel").click()
    finally:
        for rid in ids:
            reads.clear("**/rooms/%d/program" % rid)
        reads.clear(ROOMS)


def test_boost_from_the_room_menu(page, case):
    """The room's ⋯ has Boost: it sends the room's setpoint with mode
    boost, the menu closing, the item turning until the answer."""
    tile, sel = first_tile(page)
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        tile.locator(".tile-head > details.menu summary").click()
        tile.locator(".menu-boost").click()
        assert wait_held(page, held), "the setpoint PUT is sent"
        assert sent == [{"mode": "boost"}], f"the body names the boost alone: {sent}"
        assert tile.locator(".tile-head > details.menu").get_attribute("open") is None, "the menu closes"
        answer_all(held)
        assert wait_until(page, "!document.querySelector(%r).disabled" % (sel + " .mode-auto"), 5), "the tile's buttons are back"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
