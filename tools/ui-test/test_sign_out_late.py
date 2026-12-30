# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""An answer that comes after a sign-out changes nothing on the page
(AP UiParts, D197 and D212): the regions moved to parts before Block 10
take the session's number before a request and drop its answer, and
whatever would follow it, where a sign-out came meanwhile, as the later
blocks' do (ui/src/shared/session.ts), and so do the plain loads, which
take it as MassimoParts.session().

Each test holds a request of one of them on the owner's page (its key),
ends the session one of two ways, a sign-out (Forget key) or an expired
session, signs the operator in, and only then lets the request go with
an answer of its own, so that it comes in the next user's session. It
waits until the page has taken the answer (released: that very answer
and the page's read of its body, then two frames for what a part draws
and sends after it) and asserts that
nothing of it is drawn, said, sent or started: a toast, a line, a next
request, a countdown; and that nothing of the next user's page waits on
it: no control busy, turning or off (nothing_busy).

The other rows of the design's table cannot reach the next user and
have no test here: a room's configuration's lines and data (state.ui is
cleared at the sign-out and openConfig starts the configuration anew;
its second writes can, and have theirs: a device's name or room after
its settings, a copy's further rooms), a device's detail (its row's
gone flag drops a late answer), the repairs (their boxes are cleared at
the sign-out), a Cube's devices and a pairing's rooms (data the next
user's own read replaces)."""
import json
from datetime import datetime, timedelta, timezone

import pytest

from conftest import api_call
from helpers import (press_house, choose_dots, frames, hold, reads_of, released, safe_route, show_view, wait_held,
                     sign_off, config_tab, first_thermostat_room, in_tile, nothing_busy, unlisted_row, own_page,
                     search_for_cubes, answered, sign_in, sign_out_asked, plan_of)

SERIAL = "KEQ0000100"
WAYS = ("sign-out", "expired")


def let_go(page, held, body):
    """The held request answered with body, waited for until the page has
    taken that very answer (released) and two frames drawn, then nothing
    of the next user's page waiting on it (nothing_busy)."""
    released(page, held[0], status=200, content_type="application/json", body=json.dumps(body))
    frames(page)
    nothing_busy(page)


def requests_of(page, method, end):
    """The requests of a method whose path ends with end, from now on."""
    seen = []
    page.on("request", lambda r: seen.append(r.url) if r.method == method and r.url.split("?")[0].endswith(end) else None)
    return seen


@pytest.mark.parametrize("way", WAYS)
def test_the_search_for_cubes(new_context, case, watch, guard, way):
    """The search for Cubes (shared/discover.ts), answered in the next
    user's session, reads the Cubes no more and shows no toast. Fails on
    the page before: it read the Cubes and said "No new Cube found"."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    held, sent = [], []
    hold(page, "**/api/v1/cubes/discover", "POST", held, sent)
    search_for_cubes(page)
    assert wait_held(page, held), "the search is on its way"
    sign_off(page, way)
    cubes = requests_of(page, "GET", "/api/v1/cubes")
    page.evaluate("MassimoParts.toast.hold()")  # a message of the search would be there still
    let_go(page, held, {"found": []})
    assert not cubes, f"the Cubes not read for the search: {cubes}"
    said = page.evaluate("[...document.querySelectorAll('#toasts .toast-text')].map((e) => e.textContent)")
    assert page.evaluate("t('discover.none')") not in said, f"no message of the search: {said}"


@pytest.mark.parametrize("way", WAYS)
def test_the_house_to_every_room(new_context, case, watch, guard, way):
    """The House panel's Auto to every room (rooms/House.tsx), its first
    room's setpoint answered in the next user's session, writes no further
    room, says nothing, and leaves the room's tile waiting for nothing.
    Fails on the page before: it wrote the next room under the next user's
    key and drew the rooms' outcome; and without the session's check after
    the setpoint's answer (AP RoomMajority v1.1, Block 3), the room's tile
    waited for the user before's setpoint (rooms.js awaitMembers), which
    held the next user's members' line on that room for up to five
    minutes."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    press_house(page, "auto")
    page.locator(".house-panel .checks .check-all input").check()
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    page.locator(".house-panel button[type=submit]").click()
    assert wait_held(page, held), "the first room's setpoint is on its way"
    rid = int(held[0].request.url.split("/rooms/")[1].split("/")[0])
    sign_off(page, way)
    line = "(document.querySelector('.house-panel .tile-result') || {textContent: ''}).textContent"
    said = page.evaluate(line)
    let_go(page, held, {})
    assert len(sent) == 1, f"no further room written: {sent}"
    assert page.evaluate(line) == said, "the House says no room's outcome"
    assert page.evaluate("(rid) => roomUI(state.rooms.find((r) => r.id === rid)).awaiting", rid) is None, \
        "the room's tile waits for no setpoint of the user before"


@pytest.mark.parametrize("way", WAYS)
def test_the_house_before_its_rooms_are_read(new_context, case, watch, guard, way):
    """The House panel's Auto (rooms/House.tsx), the read of the rooms it
    makes before it sends answered in the next user's session, writes no
    setpoint and reads the rooms no more."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    press_house(page, "auto")
    page.locator(".house-panel .checks .check-all input").check()
    held = []
    hold_first(page, "**/api/v1/cubes/*/rooms?devices=all", "GET", held)
    written = requests_of(page, "PUT", "/setpoint")
    page.locator(".house-panel button[type=submit]").click()
    assert wait_held(page, held), "the press reads the rooms"
    sign_off(page, way)
    reads = requests_of(page, "GET", "/rooms")
    let_go(page, held, [])
    assert not written and not reads, f"nothing of the press: {written}, {reads}"


def without_presets(rooms):
    """The rooms and their device entries without the eco and comfort
    temperatures, as a server before them sends them (AP RoomMajority
    v1.1, Block 3, and v1.2, Block 4): the House's Eco then reads them
    from the room thermostat's detail (tiles.js presetTemps)."""
    for room in rooms or []:
        room.pop("eco_temp", None)
        room.pop("comfort_temp", None)
        for d in room.get("devices") or []:
            d.pop("eco_temp", None)
            d.pop("comfort_temp", None)
    return rooms


@pytest.mark.parametrize("way", WAYS)
def test_the_house_in_eco(new_context, case, watch, guard, way):
    """The House panel's Eco (rooms/House.tsx), its rooms' entries without
    their eco temperatures as a server before them sends them, reads a
    room's thermostat's detail for it, then sets it: that read answered in
    the next user's session (a read is sent again after any sign-in) sends
    no setpoint. Fails on the page before: the setpoint went out under the
    next user's key, a write that user never made. An entry with them
    reads nothing before the setpoint, whose late answer
    test_the_house_to_every_room holds. Every setpoint is answered by a
    stub, so that none reaches the fake Cube, the rule broken included."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    reads_of(page).change("**/api/v1/cubes/*/rooms?devices=all", without_presets)
    page.evaluate("loadRooms()")
    assert page.evaluate("state.rooms.every((r) => r.eco_temp === undefined && r.devices.every((d) => d.eco_temp === undefined))"), \
        "the entries without their temperatures"
    safe_route(page, "**/rooms/*/setpoint", lambda route: route.fulfill(status=200, content_type="application/json", body="{}")
               if route.request.method == "PUT" else route.continue_())
    press_house(page, "eco")
    page.locator(".house-panel .checks .check-all input").check()
    held = []
    hold_first(page, "**/api/v1/cubes/*/devices/*", "GET", held)
    setpoints = requests_of(page, "PUT", "/setpoint")
    page.locator(".house-panel button[type=submit]").click()
    assert wait_held(page, held), "the thermostat's read is on its way"
    sign_off(page, way)
    let_go(page, held, {"thermostat": {"eco_temp": 17, "comfort_temp": 21}})
    assert not setpoints, f"no setpoint sent in the next user's session: {setpoints}"


@pytest.mark.parametrize("way", WAYS)
def test_the_pairing_started(new_context, case, watch, guard, way):
    """Cube settings' pairing Start (cubes/flow.ts), answered in the next
    user's session as running, starts no countdown: the flow forgotten at
    the sign-out is not made again. Fails on the page before: the Cube's
    pairing showed as running, its countdown ticking, for the next user."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    show_view(page, "cube")
    pairing = page.locator("#cube-page-body .cube-pairing")
    choose_dots(page.locator("#cube-page .cube-panel"), ".pair-open", own=True)
    pairing.locator("input[name=seconds]").fill("60")
    held, sent = [], []
    hold(page, "**/api/v1/cubes/%s/pairing" % SERIAL, "POST", held, sent)
    pairing.locator(".pairing-form button[type=submit]").click()
    assert wait_held(page, held), "Start is on its way"
    sign_off(page, way)
    until = (datetime.now(timezone.utc) + timedelta(minutes=5)).isoformat()
    let_go(page, held, {"active": True, "until": until, "paired": []})
    running = page.evaluate("[...document.querySelectorAll('.cube-pairing .pairing-running')].some((e) => !e.classList.contains('hidden'))")
    assert not running, "no pairing running for the next user"


@pytest.mark.parametrize("way", WAYS)
def test_the_cubes_save(new_context, case, watch, guard, way):
    """Cube settings' Save (cubes/send.ts, the Cubes' runner), answered in
    the next user's session, reloads nothing and says nothing on the
    plain line under the panel. Fails on the page before: it read the
    Cubes again and said the Cube was saved."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    show_view(page, "cube")
    form = page.locator("#cube-page-body form.cube-form")
    form.wait_for(state="visible")
    form.locator("input[name=name]").fill("Renamed late")
    held, sent = [], []
    hold(page, "**/api/v1/cubes/%s" % SERIAL, "PUT", held, sent)
    form.locator("button[type=submit]").click()
    assert wait_held(page, held), "the save is on its way"
    sign_off(page, way)
    cubes = requests_of(page, "GET", "/api/v1/cubes")
    let_go(page, held, {})
    assert not cubes, f"the Cubes not read for the save: {cubes}"
    for line in ("cube-page-msg", "cubes-msg"):
        assert page.evaluate(f"document.getElementById('{line}').classList.contains('hidden')"), f"#{line} says nothing"


LINES = "['#message', '.unlisted-msg'].map((id) => { const el = document.querySelector(id); return el.classList.contains('hidden') ? '' : el.textContent; })"


@pytest.mark.parametrize("way", WAYS)
def test_the_device_removed(new_context, case, watch, guard, way):
    """A device without a room removed from the Cube (rooms/Unlisted.tsx,
    rooms/send.ts), answered in the next user's session, reads the rooms
    no more and says nothing on the page's plain lines. Fails on the page
    before: it said the device was removed, and before UiParts D233 the
    plain removal read the rooms under the next user's key."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    row = unlisted_row(page)
    held, sent = [], []
    hold(page, "**/api/v1/cubes/*/devices/0a0f01", "DELETE", held, sent)
    hold(page, "**/api/v1/cubes/*/devices/MEQ0000901", "DELETE", held, sent)
    choose_dots(row, ".remove-device")
    row.locator(".confirm-yes").click()
    assert wait_held(page, held), "the removal is on its way"
    sign_off(page, way)
    rooms = requests_of(page, "GET", "/rooms")
    lines = page.evaluate(LINES)
    let_go(page, held, {})
    assert not rooms, f"the rooms not read for the removal: {rooms}"
    assert page.evaluate(LINES) == lines, "nothing said of the removal"


@pytest.mark.parametrize("way", WAYS)
def test_the_device_put_into_a_room(new_context, case, watch, guard, way):
    """A device without a room put into a room (shared/put.tsx, through the
    devices without a room), answered in the next user's session, reloads
    nothing and says nothing on the page's plain lines. Fails on the page
    before: it read the rooms again and said the device was put."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    row = unlisted_row(page)
    choose_dots(row, ".put-open")
    form = row.locator("form.pair-device-form")
    form.wait_for(state="visible")
    form.locator("select").first.select_option(index=1)
    held, sent = [], []
    hold(page, "**/api/v1/cubes/*/devices/*", "PUT", held, sent)
    form.locator("button[type=submit]").click()
    assert wait_held(page, held), "the put is on its way"
    sign_off(page, way)
    rooms = requests_of(page, "GET", "/rooms")
    lines = page.evaluate(LINES)
    let_go(page, held, {})
    assert not rooms, f"the rooms not read for the put: {rooms}"
    assert page.evaluate(LINES) == lines, "nothing said of the put"


@pytest.mark.parametrize("way", WAYS)
def test_the_copy_to_rooms(new_context, case, watch, guard, way):
    """A copy's run started (ui/src/house/), its start answered in the next
    user's session, opens no progress and reads no run. Fails without the
    check after the start. A session that expires with the review open
    closes it, so that the sign-in can be used."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    room = first_thermostat_room(page)
    rooms = page.evaluate("state.rooms.filter((r) => roomThermostat(r)).map((r) => ({id: r.id, name: r.name, devices: r.devices}))")
    target = next(r for r in rooms if r["id"] != room["id"])
    safe_route(page, "**/api/v1/cubes/*/config/plan",
               lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(plan_of(target))))
    config_tab(page.locator(in_tile(room)), "copy")
    page.locator(in_tile(room, ".config-body .choices")).first.get_by_text(target["name"], exact=True).click()
    page.locator(in_tile(room, ".config-body form button[type=submit]")).click()
    held, sent = [], []
    hold(page, "**/api/v1/cubes/*/config/run?plan=*", "POST", held, sent)
    page.locator("dialog.house-dialog[open] .house-send:enabled").click()
    assert wait_held(page, held), "the run's start is on its way"
    if way == "sign-out":  # the ☰ is behind the dialog
        page.locator("dialog.house-dialog[open] .house-cancel").click()
    sign_off(page, way)
    reads = requests_of(page, "GET", "/config/run")
    let_go(page, held, {"id": "stubbed", "rooms": 1})
    assert page.locator("dialog.house-dialog[open]").count() == 0, "no progress shown"
    assert not reads, f"no run read: {reads}"
    assert len(sent) == 1, f"one start: {sent}"


@pytest.mark.parametrize("way", WAYS)
def test_the_device_put_during_its_reload(new_context, case, watch, guard, way):
    """A device without a room put into a room (shared/put.tsx), its write
    answered at once and the rooms' read that follows it answered in the
    next user's session, says nothing on the page's plain lines. Fails on
    the page before: it said the device was put once the read had come."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    row = unlisted_row(page)
    choose_dots(row, ".put-open")
    form = row.locator("form.pair-device-form")
    form.wait_for(state="visible")
    form.locator("select").first.select_option(index=1)
    safe_route(page, "**/api/v1/cubes/*/devices/*", lambda route: route.fulfill(status=200, content_type="application/json", body="{}")
               if route.request.method == "PUT" else route.continue_())
    held = []

    def first_read(route):
        if not held and route.request.method == "GET":
            held.append(route)  # the put's reload; every read after it goes
        else:
            route.continue_()

    safe_route(page, "**/api/v1/cubes/*/rooms?devices=all", first_read)
    form.locator("button[type=submit]").click()
    assert wait_held(page, held), "the put's reload is on its way"
    sign_off(page, way)
    lines = page.evaluate(LINES)
    released(page, held[0])
    frames(page)
    assert page.evaluate(LINES) == lines, "nothing said of the put"


@pytest.mark.parametrize("way", WAYS)
def test_the_device_settings_then_its_name(new_context, case, watch, guard, way):
    """A device's settings and its name saved together in its room's
    configuration (rooms/configuration.ts sendDevice), the settings' write
    answered in the next user's session, sends the name's write no more.
    Fails on the page before: the name went out after it under the next
    user's key."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    room = first_thermostat_room(page)
    config_tab(page.locator(in_tile(room)), "devices")
    device = page.locator(in_tile(room, ".config-body .cfg-device")).first
    offset = device.locator("input[name=temp_offset]")
    offset.fill("1" if offset.input_value() not in ("1", "1.0") else "1.5")
    device.locator("input[name=name]").fill("Renamed late")
    held, sent = [], []
    hold(page, "**/api/v1/cubes/*/devices/*/config", "PUT", held, sent)
    names = []
    page.on("request", lambda r: names.append(r.url) if r.method == "PUT" and "/devices/" in r.url and not r.url.endswith("/config") else None)
    device.locator("button[type=submit]").click()
    assert wait_held(page, held), "the settings' write is on its way"
    sign_off(page, way)
    let_go(page, held, {"ok": True, "devices": []})
    assert not names, f"no name's write after the settings' answer: {names}"


def hold_first(page, pattern, method, held):
    """Holds the first request of a method to pattern until the test lets
    it go, and lets every later one through: the next user's own loads go
    on as the sign-in starts them."""

    def handle(route):
        if route.request.method == method and not held:
            held.append(route)
        else:
            route.continue_()

    safe_route(page, pattern, handle)


@pytest.mark.parametrize("way", WAYS)
def test_the_rooms_load(new_context, case, watch, guard, way):
    """The page's own load of the rooms (app.js loadRooms), answered in
    the next user's session, writes no room: the next user's load has read
    theirs. Fails on the page before: the user before's rooms took their
    place on the tiles."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    held = []
    hold_first(page, "**/api/v1/cubes/*/rooms?devices=all", "GET", held)
    page.evaluate("() => { loadRooms().catch(() => {}); }")
    assert wait_held(page, held), "the rooms' read is on its way"
    sign_off(page, way)
    let_go(page, held, [{"id": 99, "name": "Late room", "devices": []}])
    names = page.evaluate("state.rooms.map((r) => r.name)")
    assert "Late room" not in names, f"no room of the user before: {names}"
    assert page.locator(".room[data-id='99']").count() == 0, "no tile of the user before"


@pytest.mark.parametrize("way", WAYS)
def test_the_cubes_load(new_context, case, watch, guard, way):
    """The page's own load of the Cubes (app.js loadCubes), answered in
    the next user's session, writes no Cube. Fails on the page before: the
    user before's Cubes took the place of the next user's, in the header's
    choice and in System settings."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    late = page.evaluate("({ ...state.cubes[0], serial: 'KEQ0000990', name: 'Late Cube' })")
    held = []
    hold_first(page, "**/api/v1/cubes", "GET", held)
    page.evaluate("() => { loadCubes().catch(() => {}); }")
    assert wait_held(page, held), "the Cubes' read is on its way"
    sign_off(page, way)
    let_go(page, held, [late])
    serials = page.evaluate("state.cubes.map((c) => c.serial)")
    assert "KEQ0000990" not in serials, f"no Cube of the user before: {serials}"


@pytest.mark.parametrize("way", WAYS)
def test_the_tiles_setpoint(new_context, case, watch, guard, way):
    """A tile's setpoint (rooms.js setpointRequest), answered in the next
    user's session, says nothing on the next user's tile of the same room.
    Fails on the page before: its outcome stood on that tile."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    room = page.evaluate("state.rooms[0].id")
    held = []
    hold_first(page, "**/rooms/*/setpoint", "PUT", held)
    page.evaluate("(id) => { const r = state.rooms.find((x) => x.id === id); sendRoomSetpoint(r, { mode: 'manual', temp: 21 }, 'Late write', 'manual'); }", room)
    assert wait_held(page, held), "the setpoint is on its way"
    sign_off(page, way)
    let_go(page, held, {})
    tile = page.locator(".room[data-id='%d']" % room)
    assert "Late write" not in tile.inner_text(), "no line of the user before on the tile"


@pytest.mark.parametrize("way", WAYS)
def test_refresh_now_after_a_late_poll(new_context, case, watch, guard, way):
    """Refresh now (the header's pile), its read of the Cubes answered
    after the session ended: the next user's Refresh now turns no more and
    takes a click."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    page.evaluate("clearInterval(state.pollTimer)")
    held = []
    hold_first(page, "**/api/v1/cubes", "GET", held)
    page.locator("#cube-problems .problems-sum").click()
    page.locator("#cube-problems .refresh-now").click()
    assert wait_held(page, held), "the poll's read is on its way"
    sign_off(page, way)
    let_go(page, held, [])


@pytest.mark.parametrize("way", WAYS)
def test_the_search_for_cubes_reload(new_context, case, watch, guard, way):
    """The search for Cubes answered in the session, its reload of the
    Cubes (app.js loadCubes) answered after it ended: the next user's search
    button does not stay "Searching…", and the search can run again."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    page.evaluate("clearInterval(state.pollTimer)")
    safe_route(page, "**/api/v1/cubes/discover", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps({"found": []})))
    held = []
    hold_first(page, "**/api/v1/cubes", "GET", held)
    search_for_cubes(page)
    assert wait_held(page, held), "the search's reload is on its way"
    sign_off(page, way)
    let_go(page, held, [])


@pytest.mark.parametrize("view, shown", (("programmes", "#programmes .week-row"), ("roomsettings", "#roomsettings .sd-card[data-card]")))
@pytest.mark.parametrize("way", WAYS)
def test_the_house_pages_values(new_context, case, watch, guard, way, view, shown):
    """The values the pages Week programmes and Settings read
    (house/overview.ts), answered in the next user's session, are not kept:
    the page the first user opens again draws what it reads anew."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    stale = api_call("GET", f"api/v1/cubes/{SERIAL}/config")
    stale["rooms"][0]["devices"][0]["program"]["monday"] = [{"temp": 29.5, "until": "24:00"}]
    stale["rooms"][0]["devices"][0]["config"]["comfort_temp"] = 29.5
    held = []
    hold_first(page, f"**/api/v1/cubes/{SERIAL}/config", "GET", held)
    page.evaluate(f"MassimoParts.pages.showView('{view}')")
    assert wait_held(page, held), "the values are on their way"
    sign_off(page, way)
    let_go(page, held, stale)
    sign_out_asked(page)
    sign_in(page, key=True)
    page.evaluate(f"MassimoParts.pages.showView('{view}')")
    page.locator(shown).first.wait_for()
    answered(page)
    assert "29.5" not in page.locator("#" + view).text_content().replace(",", "."), "nothing of the user before's read"
