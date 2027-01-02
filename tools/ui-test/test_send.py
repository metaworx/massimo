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
from helpers import assert_busy, busy_state, hold, safe_route, scroll_settled, unhold, wait_held, wait_until

TILE = ".room:has(.mode-auto:not(.hidden))"
OK = '{"ok": true, "devices": []}'


def answer(held, body="{}"):
    """Answers the held writes with a stub."""
    for route in held:
        route.fulfill(status=200, content_type="application/json", body=body)
    held.clear()


def first_tile(page):
    """The first tile with a thermostat; its selector for page.evaluate."""
    tile = page.locator(TILE).first
    tile.wait_for()
    rid = tile.get_attribute("data-id")
    return tile, '.room[data-id="%s"]' % rid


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
        answer(held)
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
        tile.locator(".step-plus").click()
        tile.locator(".pending-save").click()
        assert wait_held(page, held), "the setpoint PUT is sent"
        assert_busy(page, sel + " .pending-save", "Save")
        assert tile.locator(".pending-row").is_visible(), "the value waits, shown, until the answer"
        assert tile.locator(".pending-cancel").is_disabled() and tile.locator(".step-minus").is_disabled(), "Cancel and the stepper are off"
        assert sent[0]["mode"] == "manual", f"the stepper sends manual: {sent}"
        answer(held)
        assert wait_until(page, "document.querySelector(%r).classList.contains('hidden')" % (sel + " .pending-row"), 5), \
            "the value goes once answered"
        page.wait_for_timeout(2500)  # the stepper's own timer would have sent by now
        assert len(sent) == 1, f"one PUT: {sent}"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)


def open_tab(tile, tab):
    """The tile's configuration, on a tab."""
    if not tile.locator(".config-body").count():
        tile.locator(".tile-cog").click()
    tile.locator(".config-body").wait_for()
    tile.locator(".config-tabs [role=tab][data-tab=%s]" % tab).click()
    tile.locator(".config-body form").first.wait_for()


def test_configuration_send_is_off_until_a_change(page, case):
    """The Room tab's and the Temperatures tab's Send are off while
    nothing differs; a keystroke turns Send on, a value put back turns
    it off; a held Send turns, a second click sends nothing, and once
    the Cube took the value nothing differs again."""
    tile, sel = first_tile(page)
    send = tile.locator(".config-body form button[type=submit]").first
    open_tab(tile, "room")
    assert send.is_disabled(), "the Room tab's Send is off with the name as it is"
    name = tile.locator(".config-body input[type=text]").first
    was_name = name.input_value()
    name.fill(was_name + "x")
    assert send.is_enabled(), "a changed name turns Send on"
    name.fill(was_name)
    assert send.is_disabled(), "the name put back turns Send off"
    open_tab(tile, "temps")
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
        answer(held, OK)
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
    open_tab(tile, "program")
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
    open_tab(tile, "program")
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
    open_tab(tile, "copy")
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
    page.locator("#house-auto").click()
    send = page.locator("#house-panel button[type=submit]")
    page.locator("#house-rooms .check-all input").uncheck()
    assert send.is_disabled(), "Send is off with no room ticked"
    page.locator("#house-rooms .check-all input").check()
    assert send.is_enabled(), "All rooms turns Send on"
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        send.click()
        assert wait_held(page, held), "the first room's PUT is sent"
        assert_busy(page, "#house-panel button[type=submit]", "the House panel's Send")
        send.click(force=True)
        page.wait_for_timeout(300)
        assert len(sent) == 1, f"one PUT at a time, the second click sending nothing: {sent}"
        for _ in range(20):
            answer(held)
            if busy_state(page, "#house-panel button[type=submit]")[1] is False:
                break
            page.wait_for_timeout(200)
        assert busy_state(page, "#house-panel button[type=submit]") == [False, False, None], "Send is back once every room answered"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
    page.locator("#house-panel .form-cancel").click()


def test_house_holiday_sends_vacation_to_each_room(page, case):
    """The House tile's Holiday sends a room command to each room ticked,
    one after another, and to none unticked: holiday at OFF until a week
    ahead at 06:00, as the form's defaults are (AP RoomsPage v1.0, Block
    7, D6-A, D7-A); each room's outcome in the result line. Every PUT is
    held at its route and answered with a stub. Fails on the page before,
    which had no Holiday."""
    page.locator("#house-holiday").click()
    page.locator("#house-panel").wait_for(state="visible")
    rooms = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")
    assert len(rooms) >= 3, f"the fake Cube's rooms with a thermostat: {rooms}"
    page.locator("#house-rooms .check-all input").check()
    page.locator("#house-rooms .check:not(.check-all) input").first.uncheck()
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
        page.locator("#house-panel button[type=submit]").click()
        for n in range(1, len(ticked) + 1):
            assert wait_held(page, held), f"room {n} of {len(ticked)} is sent"
            assert len(bodies) == n, f"one room after another: {bodies}"
            answer(held)
        assert wait_until(page, "!document.querySelector('#house-panel button[type=submit]').classList.contains('busy')", 5), "every room answered"
        page.wait_for_timeout(300)
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
    want = [(rid, {"mode": "vacation", "temp": 4.5, "until": until}) for rid in ticked]
    assert bodies == want, f"holiday at OFF until a week ahead to each room ticked: {bodies}"
    result = page.locator("#house-panel .tile-result").inner_text()
    assert len(result.strip().splitlines()) == len(ticked), f"each room's outcome: {result!r}"
    page.locator("#house-panel .form-cancel").click()


LINE_COLOURS = """() => {
  const line = document.querySelector('#house-panel .tile-result');
  const colour = (name) => { const e = document.createElement('i'); e.style.color = 'var(' + name + ')'; line.after(e); const c = getComputedStyle(e).color; e.remove(); return c; };
  const ok = colour('--ok'), bad = colour('--bad'), out = [];
  const walk = document.createTreeWalker(line, NodeFilter.SHOW_TEXT);
  for (let node = walk.nextNode(); node; node = walk.nextNode()) {
    const c = getComputedStyle(node.parentElement).color;
    for (const text of node.data.split('\\n')) if (text) out.push([text, c === ok ? 'ok' : c === bad ? 'bad' : c]);
  }
  return out;
}"""


def test_house_colours_each_rooms_line_by_its_outcome(page, case, watch):
    """The House panel's result says each room's line in the colour of its
    own outcome: green where the room was set, red where its command was
    refused or discarded, during the run as after it. The PUTs are held and
    answered with stubs. Fails on the page before, which gave the whole
    text one colour: every line green during the run, and red after it."""
    watch.expected.append(("/setpoint", 409))
    page.locator("#house-auto").click()
    page.locator("#house-rooms .check-all input").check()
    names = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.name)")
    assert len(names) >= 3, f"the fake Cube's rooms with a thermostat: {names}"
    answers = [(200, "{}"), (409, '{"error": "refused by the test"}'), (200, '{"discarded": true}')]
    answers += [(200, "{}")] * (len(names) - len(answers))
    want = ["ok", "bad", "bad"] + ["ok"] * (len(names) - 3)
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        page.locator("#house-panel button[type=submit]").click()
        for n, (status, body) in enumerate(answers):
            assert wait_held(page, held), f"room {n + 1} of {len(names)} is sent"
            if n:  # the lines of the rooms answered, while the run goes on
                assert wait_until(page, f"({LINE_COLOURS})().length === {n}", 5), page.evaluate(LINE_COLOURS)
                during = page.evaluate(LINE_COLOURS)
                assert [c for _, c in during] == want[:n], f"during the run: {during}"
            held.pop().fulfill(status=status, content_type="application/json", body=body)
        assert wait_until(page, "!document.querySelector('#house-panel button[type=submit]').classList.contains('busy')", 5), \
            "every room answered"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
    done = page.evaluate(LINE_COLOURS)
    assert [c for _, c in done] == want, f"after the run: {done}"
    assert all(line.startswith(name + ": ") for (line, _), name in zip(done, names)), f"a line per room: {done}"
    result = page.locator("#house-panel .tile-result")
    assert result.text_content() == "\n".join(line for line, _ in done), f"the text, a line each: {result.text_content()!r}"
    assert "bad" in result.get_attribute("class").split(), "the result as a whole: not all went well"
    page.locator("#house-panel .form-cancel").click()


def tomorrow_at(page, hhmm):
    """Tomorrow at a time, as a date and time field holds it."""
    return page.evaluate("""(hhmm) => {
      const d = new Date(), p = (n) => String(n).padStart(2, "0");
      const w = new Date(d.getFullYear(), d.getMonth(), d.getDate() + 1);
      return w.getFullYear() + "-" + p(w.getMonth() + 1) + "-" + p(w.getDate()) + "T" + hhmm;
    }""", hhmm)


def one_room_ticked(page):
    """The House form's first room alone ticked; its id."""
    page.locator("#house-rooms .check-all input").uncheck()
    page.locator("#house-rooms .check:not(.check-all) input").first.check()
    return page.evaluate("state.rooms.filter(roomThermostat)[0].id")


def send_held(page):
    """Sends the House form, its PUTs held at their route and answered
    with a stub; the bodies sent, once Send is back or after a while."""
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        page.locator("#house-panel button[type=submit]").click()
        wait_held(page, held, seconds=3)
        answer(held)
        wait_until(page, "!document.querySelector('#house-panel button[type=submit]').classList.contains('busy')", 5)
        page.wait_for_timeout(300)
        answer(held)
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
    return sent


def test_house_sends_with_a_hidden_date_off_its_step(page, case):
    """A date and time between the field's steps (18:15), then Permanently:
    the hidden date is no part of the form, and Send sends MANU at the
    first room's setpoint. Fails on the page before, where the hidden field
    was checked all the same and Send did nothing."""
    page.locator("#house-manu").click()
    page.locator("#house-panel").wait_for(state="visible")
    one_room_ticked(page)
    page.locator("#house-panel input[name=house-duration][value=until]").check()
    page.locator("#house-until").fill(tomorrow_at(page, "18:15"))
    page.locator("#house-panel input[name=house-duration][value=permanent]").check()
    setpoint = page.evaluate("roomState(state.rooms.find(roomThermostat)).setpoint")
    sent = send_held(page)
    assert sent == [{"mode": "manual", "temp": setpoint}], f"MANU sent, the hidden date no hindrance: {sent}"
    page.locator("#house-panel .form-cancel").click()


def test_house_sends_with_a_hidden_temperature_off_its_step(page, case):
    """A temperature between the field's steps (21.3) and a date between
    its steps typed for MANU, then AUTO: neither hidden field is part of the
    form, and Send sends AUTO. Fails on the page before, where the hidden
    fields were checked all the same and Send did nothing."""
    page.locator("#house-manu").click()
    page.locator("#house-panel").wait_for(state="visible")
    one_room_ticked(page)
    page.locator("#house-temp").fill("21.3")
    page.locator("#house-panel input[name=house-duration][value=until]").check()
    page.locator("#house-until").fill(tomorrow_at(page, "18:15"))
    page.locator("#house-panel input[name=house-mode][value=auto]").check()
    sent = send_held(page)
    assert sent == [{"mode": "auto"}], f"AUTO sent, the hidden fields no hindrance: {sent}"
    page.locator("#house-panel .form-cancel").click()


def test_house_refuses_a_past_end(page, case):
    """A holiday whose end has passed is refused at Send: nothing is sent,
    the field is marked and says why, the focus on it; a later end clears
    the mark. Fails on the page before, which sent it to every room."""
    page.locator("#house-holiday").click()
    page.locator("#house-panel").wait_for(state="visible")
    one_room_ticked(page)
    until = page.locator("#house-until")
    until.fill("2020-01-02T18:00")
    sent = send_held(page)
    assert sent == [], f"nothing sent: {sent}"
    assert until.get_attribute("aria-invalid") == "true", "the field marked"
    limit = page.locator("#house-until-limit")
    assert limit.is_visible() and limit.inner_text().strip() == page.evaluate("t('house.untilPast')"), f"why: {limit.inner_text()!r}"
    assert until.get_attribute("aria-describedby") == "house-until-limit", "the field described by why"
    assert page.evaluate("document.activeElement === document.getElementById('house-until')"), "the focus on the field"
    until.fill(tomorrow_at(page, "18:00"))
    assert until.get_attribute("aria-invalid") is None and not limit.is_visible(), "a later end clears the mark"
    page.locator("#house-panel .form-cancel").click()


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
        answer(held)
        assert wait_until(page, "!document.querySelector(%r).disabled" % (sel + " .mode-auto"), 5), "the tile's buttons are back"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
