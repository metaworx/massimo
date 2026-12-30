# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A write of a room's tile goes to the Cube the tile is of, whichever
Cube the header has chosen meanwhile (AP HomePage, Block 1). The second
Cube never connects, so its rooms are stubbed with the first Cube's room
numbers, and the read is held where the first Cube's tiles are to stay.
Every write is answered by the test: nothing reaches a Cube."""
import copy
import json

import pytest

from conftest import api_call
from helpers import (StubLog, choose_apartment, choose_cube, choose_dots, expert, frames, has_focus, held_poll, hold, log_event, offer_languages, pause_clock, plan_of,
                     question_box, apartment_with_rooms, run_of, safe_route, stream_event, stub_me, settled, show_view, unhold, wait_held, wait_until)

FIRST = "KEQ0000100"
SECOND = "KEQ0000710"
EMPTY = 90  # a room without devices, which the menu offers to delete
OTHER = "B "  # what the second Cube's rooms are named with
# No read of a Cube's rooms is under way or waiting (app.js).
QUIET = "!roomsRuns.size && !turn"
# The virtual thermostat's method as its row shows it.
METHOD = "(document.querySelector('.room .device.virtual select[name=temp_method]') || {})"


class Cubes:
    """The two Cubes as the test answers them: every write is noted in
    writes as (method, path after api/v1/), answered ok, or kept in held
    while holding; the first Cube's next room read is kept in first_held
    where holding_first, the second's in reads while holding_read, and
    details notes the devices whose detail was read of
    it."""

    def __init__(self, page):
        self.page = page
        self.writes = []
        self.bodies = []
        self.held = []
        self.reads = []
        self.details = []
        self.holding = False
        self.holding_read = False
        self.first_held = []
        self.holding_first = False
        self.second_loose = []  # the second Cube's devices without a room
        self.failing_first = 0  # the first Cube's room reads to refuse
        self.removed = False  # the second Cube removed by the test
        self.first_loose = []  # the first Cube's devices without a room, beside its own
        self.differing = []  # the days a room of the first Cube is told to differ on
        self.gets = []  # the reads of a room's settings and programme
        self.first = api_call("GET", f"api/v1/cubes/{FIRST}/rooms?devices=all")
        self.first.append({"id": EMPTY, "name": "Empty", "ready": True, "devices": []})
        self.second = copy.deepcopy(self.first)
        for room in self.second:
            room["name"] = OTHER + room["name"]

    def handle(self, route):
        request = route.request
        path = request.url.split("/api/v1/", 1)[1]
        if request.method != "GET":
            if path.endswith("/events/ticket"):
                route.fallback()
                return
            self.writes.append((request.method, path))
            self.bodies.append(request.post_data_json if request.post_data else None)
            if self.holding:
                self.held.append(route)
            else:
                self.answer(route)
        elif "/rooms/" in path:
            self.gets.append(path)
            if self.differing and path.startswith(f"cubes/{FIRST}/") and path.endswith("/program"):
                self.json(route, {**api_call("GET", "api/v1/" + path), "differing_days": self.differing})
            else:
                route.fallback()
        elif path == f"cubes/{FIRST}/rooms?devices=all" and self.failing_first:
            self.failing_first -= 1
            self.refuse_route(route, 503)
        elif path == f"cubes/{FIRST}/rooms?devices=all" and self.holding_first:
            self.holding_first = False  # that read alone
            self.first_held.append(route)
        elif path == f"cubes/{FIRST}/rooms?devices=all":
            self.json(route, self.first)
        elif path == f"cubes/{SECOND}/rooms?devices=all":
            if self.holding_read:
                self.reads.append(route)
            else:
                self.json(route, self.second)
        elif path == f"cubes/{FIRST}/devices?devices=real" and self.first_loose:
            self.json(route, api_call("GET", "api/v1/" + path) + self.first_loose)
        elif path == f"cubes/{SECOND}/devices?devices=real":
            self.json(route, self.second_loose)
        elif path.startswith(f"cubes/{SECOND}/devices/"):
            serial = path.rsplit("/", 1)[1]
            self.details.append(serial)
            detail = api_call("GET", f"api/v1/cubes/{FIRST}/devices/{serial}")
            detail["settings"] = {**(detail.get("settings") or {}), "temp_method": "mean"}
            self.json(route, detail)
        else:
            route.fallback()

    @staticmethod
    def json(route, body):
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    def answer(self, route):
        self.json(route, {"ok": True, "devices": []})

    def release(self):
        """Lets the oldest held write be answered."""
        self.answer(self.held.pop(0))

    def refuse(self, status=409):
        """Refuses the oldest held write."""
        self.refuse_route(self.held.pop(0), status)

    @staticmethod
    def refuse_route(route, status):
        route.fulfill(status=status, content_type="application/json", body=json.dumps({"error": "refused by the test"}))

    def fail_read_of_second(self, watch):
        """The second Cube chosen, its first room read refused: the rooms
        drawn stay the first Cube's. Later reads stay held."""
        watch.expected.append(("devices=all", 503))
        self.choose_second()
        self.refuse_route(self.reads.pop(0), 503)
        assert wait_until(self.page, "!document.getElementById('message').classList.contains('hidden')", 10), "the failed read said"
        assert self.page.evaluate("state.roomsOf") == FIRST, "the first Cube's tiles stay"

    def event(self, kind, data):
        """An event of the open stream, as the server would send it."""
        stream_event(self.page, kind, data)

    def release_first(self):
        """Lets the held read of the first Cube's rooms be answered."""
        self.json(self.first_held.pop(0), self.first)

    def release_reads(self):
        self.holding_read = False
        while self.reads:
            self.json(self.reads.pop(0), self.second)

    def rooms(self):
        """The first Cube's rooms with a radiator thermostat."""
        return [r for r in self.first if any(d["type"].startswith("radiator") for d in r["devices"])]

    def name(self):
        """The first Cube's name."""
        return self.page.evaluate(f"state.cubes.find((c) => c.serial === '{FIRST}').name")

    def choose_second(self, held=True):
        """The second Cube chosen in the header, what the page holds of its
        rooms (it follows every Cube) forgotten first, so that they are read
        as the test answers them now; held, they do not come, so that the
        first Cube's tiles stay drawn."""
        assert wait_until(self.page, f"!roomsRuns.has('{SECOND}') && !wanted.has('{SECOND}')", 20), "the second Cube not being read"
        self.holding_read = held
        self.page.evaluate(f"forgetCubeData('{SECOND}')")
        choose_cube(self.page, SECOND)
        if held:
            assert wait_held(self.page, self.reads), "the second Cube's rooms asked for"
        else:
            assert wait_until(self.page, f"state.roomsOf === '{SECOND}'", 5), "the second Cube's rooms shown"

    def wrote(self, n):
        assert wait_held(self.page, self.writes, seconds=8, n=n), f"{n} writes: {self.writes}"

    def all_first(self):
        other = [w for w in self.writes if not w[1].startswith(f"cubes/{FIRST}/")]
        assert not other, f"written to another Cube than the tile's: {other}"


@pytest.fixture
def cubes(page, after_pages):
    """The second Cube added, both Cubes' rooms answered by the test."""
    two = Cubes(page)
    api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
    routed = safe_route(page, "**/api/v1/cubes/**", two.handle)
    try:
        page.evaluate("async () => { await loadCubes(); await loadRooms(); }")
        assert wait_until(page, f"state.rooms.some((r) => r.id === {EMPTY})", 5), "the rooms as the test answers them"
        # the stream ends as a Cube is added; the next one brings every Cube's rooms
        assert wait_until(page, f"cubeFresh('{SECOND}') && roomsOfCube('{SECOND}').length > 0 && {QUIET}", 20), "the second Cube's rooms held"
        yield two
    finally:
        two.holding = False
        for route in two.held:
            route.abort("aborted")
        two.held.clear()
        while two.first_held:
            two.release_first()
        two.release_reads()
        page.evaluate(f"() => {{ if (state.serial !== '{FIRST}') selectCube('{FIRST}'); }}")
        wait_until(page, f"state.roomsOf === '{FIRST}'", 5)
        page.unroute("**/api/v1/cubes/**", routed)
        expert(page, False)
        if not two.removed:
            after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + SECOND))


def tile(page, room, sel=""):
    return page.locator(f"#rooms .room[data-id='{room if isinstance(room, int) else room['id']}'] {sel}".strip())


def open_tab(page, room, tab):
    tile(page, room, ".tile-cog").click()
    tile(page, room, f".config-tabs [role=tab][data-tab={tab}]").click()
    tile(page, room, ".config-body form").first.wait_for()


def menu_item(page, room, item):
    tile(page, room, ".tile-head > details.menu > summary").click()
    tile(page, room, f".tile-head .{item}").click()


def new_batteries(page, room, device):
    """New batteries, in the menu of the device's row."""
    choose_dots(tile(page, room, f".devices .device[data-rf='{device['rf_address']}']"), ".device-batteries")


def remove_loose(page):
    """Remove from the Cube of the device without a room, and Yes."""
    choose_dots(page.locator("#unlisted-devices .device[data-rf='0a0ff3']"), ".remove-device")
    question_box(page).locator(".confirm-yes").click()


def leave_field(page):
    """The focus taken out of the field just typed into: left by the next
    click itself, the form's mark of changes not saved would move the
    page between the click's press and its release."""
    page.evaluate("document.activeElement.blur()")


def says(page, start):
    """Waits until the page's message line starts with start."""
    return wait_until(page, f"document.getElementById('message').textContent.startsWith({json.dumps(start)})", 5)


def test_forms_opened_before_the_choice_write_to_their_cube(page, case, cubes):
    """Settings, week programme and device form opened on the first
    Cube's tiles, then the second Cube chosen: each save, MANU, SET, lock
    and Delete room name the first Cube. The deletion is asked after the
    choice: its question closes at a click outside it, as the choice is."""
    temps, program, device, plain = cubes.rooms()[:4]
    open_tab(page, temps, "temps")
    field = tile(page, temps, ".config-body input[name=comfort_temp]")
    field.fill("23" if field.input_value() != "23" else "24")
    leave_field(page)
    open_tab(page, program, "program")
    tile(page, program, ".prog-point input[type=time]").first.focus()
    page.keyboard.type("0115A")
    leave_field(page)
    open_tab(page, device, "devices")
    tile(page, device, "form.cfg-device input[type=text]").first.fill("Renamed")
    leave_field(page)
    cubes.choose_second()

    tile(page, temps, ".config-body button[type=submit]").click()
    cubes.wrote(1)
    tile(page, program, ".config-body button[type=submit]").click()
    cubes.wrote(2)
    tile(page, device, "form.cfg-device button[type=submit]").first.click()
    cubes.wrote(3)
    tile(page, plain, ".mode-manual").click()
    cubes.wrote(4)
    tile(page, temps, ".set-open").click()
    tile(page, temps, ".set-item:not([aria-current])").first.click()
    cubes.wrote(5)
    locks = len([d for d in program["devices"] if d["type"].endswith("thermostat") and not d.get("virtual")])
    menu_item(page, program, "menu-lock")
    cubes.wrote(5 + locks)
    menu_item(page, EMPTY, "menu-delete")
    question_box(page).locator(".confirm-yes").click()
    cubes.wrote(6 + locks)
    cubes.all_first()
    paths = [p.split(f"cubes/{FIRST}/", 1)[1] for _, p in cubes.writes]
    for want in (f"rooms/{temps['id']}/config", f"rooms/{program['id']}/program", f"rooms/{plain['id']}/setpoint",
                 f"rooms/{temps['id']}/setpoint", f"rooms/{EMPTY}"):
        assert want in paths, f"{want} written: {paths}"
    assert any(p.startswith("devices/") and p.endswith("/lock") for p in paths), f"the locks: {paths}"


@pytest.mark.clock
def test_stepped_values_go_to_their_cube(page, case, cubes):
    """A value stepped before the choice, and one stepped after it while
    the first Cube's tiles stay, are both sent to the first Cube."""
    before, after = cubes.rooms()[:2]
    pause_clock(page)  # so that no value is sent before the choice, however slow it is
    tile(page, before, ".step-plus").click()
    cubes.choose_second()
    tile(page, after, ".step-plus").click()
    assert cubes.writes == [], f"both still waiting: {cubes.writes}"
    page.clock.run_for(2500)
    cubes.wrote(2)
    cubes.all_first()
    assert sorted(p for _, p in cubes.writes) == sorted(f"cubes/{FIRST}/rooms/{r['id']}/setpoint" for r in (before, after)), cubes.writes


def test_house_tile_keeps_its_cube(page, case, cubes):
    """The House tile's Send, its first write held while the second Cube
    is chosen and shown, names the first Cube to the end."""
    n = len(cubes.rooms())
    page.locator("#house-manu").click()
    cubes.holding = True
    page.locator("#house-panel button[type=submit]").click()
    cubes.wrote(1)
    cubes.choose_second(held=False)
    cubes.holding = False
    cubes.release()
    cubes.wrote(n)
    cubes.all_first()


def test_no_tile_takes_over_another_cubes_state(page, case, cubes):
    """With the second Cube's tiles drawn, none takes over a value waiting,
    a wait for the thermostats or a result of the first Cube's, and a late
    answer is said on the message line with the Cube and the room, where
    a later read leaves it. Back on the first Cube, the wait is there."""
    waiting, held, stepped = cubes.rooms()[:3]
    wait = "(id) => !!roomUI(state.rooms.find((r) => r.id === id)).awaiting"
    tile(page, waiting, ".mode-manual").click()
    cubes.wrote(1)
    assert wait_until(page, f"({wait})({waiting['id']})", 5), "MANU waits for the thermostats"
    cubes.holding = True
    tile(page, held, ".mode-auto").click()
    cubes.wrote(2)
    tile(page, stepped, ".step-plus").click()
    cubes.choose_second(held=False)
    for room in (waiting, held, stepped):
        assert page.evaluate("(id) => { const u = roomUI(state.rooms.find((r) => r.id === id));"
                             " return u.pending === null && !u.sending && !u.awaiting && !u.result; }", room["id"]), \
            f"the second Cube's tile of room {room['id']} is its own"
        assert tile(page, room, ".pending-row").is_hidden(), "no value waiting"
        assert tile(page, room, ".tile-result").first.is_hidden(), "no result"
    cubes.wrote(3)  # the value stepped on the first Cube, after its time
    cubes.all_first()
    cubes.release()
    message = page.locator("#message")
    assert says(page, f"{cubes.name()}, {held['name']}: "), f"said with the Cube and the room: {message.text_content()!r}"
    assert tile(page, held, ".tile-result").first.is_hidden(), "not on the second Cube's tile"
    text = message.text_content()
    page.evaluate("async () => { await refresh(); }")
    assert message.is_visible() and message.text_content() == text, "a later read leaves it"
    cubes.holding = False
    cubes.release()
    page.evaluate(f"() => selectCube('{FIRST}')")
    assert wait_until(page, f"state.roomsOf === '{FIRST}'", 5), "back on the first Cube"
    assert page.evaluate(f"({wait})({waiting['id']})"), "its wait is there"


@pytest.mark.clock
def test_a_value_waiting_on_another_cube_is_dropped_at_a_sign_in(page, case, cubes):
    """dropPendingSetpoints, as the sign-in opens, drops a value stepped
    on a Cube no longer shown, and says so with the Cube and the room."""
    room = cubes.rooms()[0]
    pause_clock(page)
    tile(page, room, ".step-plus").click()
    cubes.choose_second(held=False)
    page.evaluate("dropPendingSetpoints()")
    assert says(page, f"{cubes.name()}, {room['name']}: "), "said not sent"
    page.clock.run_for(2500)  # past the value's time
    idle = "Object.values(state.ui).every((u) => !u.timer && !u.sending && u.pending === null)"
    assert page.evaluate(idle), "nothing waits and nothing is on its way"
    assert cubes.writes == [], f"nothing sent: {cubes.writes}"


def test_a_virtual_thermostat_of_each_cube_has_its_own_settings(page, case, cubes):
    """Both Cubes have a virtual wall thermostat at one radio address:
    each shows its own settings and saves them to its own Cube, the first
    Cube's also while the second is chosen and not yet shown."""
    room = next(r for r in cubes.rooms() if any(d.get("virtual") for d in r["devices"]))
    expert(page)

    def form():
        if tile(page, room, ".devices .device.virtual").count() == 0:
            tile(page, room, ".tile-info").click()
        return tile(page, room, ".devices .device.virtual form.vwt-settings")

    def save(address):
        was = len(cubes.writes)
        form().locator("input[name=rf_address]").fill(address)
        form().locator("button[type=submit]").click()
        cubes.wrote(was + 1)
        return cubes.writes[-1][1]

    cubes.choose_second()
    method = form().locator("select[name=temp_method]")
    assert wait_until(page, f"{METHOD}.disabled === false", 5), "loaded"
    assert method.input_value() == "median", "the first Cube's settings on its tile"
    assert cubes.details == [], f"nothing read of the second Cube for the first's row: {cubes.details}"
    assert save("0a0101").startswith(f"cubes/{FIRST}/devices/"), cubes.writes
    cubes.release_reads()
    assert wait_until(page, f"state.roomsOf === '{SECOND}'", 5), "the second Cube shown"
    form()
    assert wait_until(page, f"{METHOD}.value === 'mean'", 5), "the second Cube's own settings"
    assert save("0a0102").startswith(f"cubes/{SECOND}/devices/"), cubes.writes


# --- the events of a Cube whose rooms are not drawn ------------------------

SHOWN = """(id) => { const r = state.rooms.find((x) => x.id === id);
  return JSON.stringify([r.vwt && r.vwt.state, r.devices.map((d) => [d.rf_address, d.state, d.battery])]); }"""


def thermostats(room):
    return [d for d in room["devices"] if d["type"].endswith("thermostat") and not d.get("virtual")]


def with_state(device, **state):
    return {**device, "state": {**(device.get("state") or {}), **state}}


# The second Cube's copy of a device of a room, as the page holds it.
HELD = """([cube, id, rf]) => { const r = roomOfCube(cube, id);
  const d = r && r.devices.concat(r.vwt ? [r.vwt] : []).find((x) => x.rf_address === rf); return d && d.state; }"""


@pytest.mark.parametrize("button", [".step-plus", ".mode-manual"])
def test_another_cubes_events_change_no_tile(page, case, cubes, button):
    """The second Cube's state, config and battery events for radio
    addresses the first Cube lists too change nothing on the first Cube's
    tiles, which are shown, but the second Cube's rooms held; a write of
    the tile sends the first Cube's value."""
    room = next(r for r in cubes.rooms() if thermostats(r)[0].get("state", {}).get("setpoint") is not None)
    was = page.evaluate(SHOWN, room["id"])
    setpoint = page.evaluate("(id) => roomState(state.rooms.find((r) => r.id === id)).setpoint", room["id"])
    for d in thermostats(room):
        cubes.event("state", {"cube_serial": SECOND, "state": with_state(d, setpoint=25.5)})
        cubes.event("config", {"cube_serial": SECOND, "device": d["rf_address"], "state": with_state(d, setpoint=26.0), "changed": []})
        cubes.event("battery", {"cube_serial": SECOND, "device": d["rf_address"], "summary": {"level": "low"}})
        assert page.evaluate(HELD, [SECOND, room["id"], d["rf_address"]])["setpoint"] == 26.0, "the second Cube's own"
    assert page.evaluate(SHOWN, room["id"]) == was, "the first Cube's tile is as it was"
    tile(page, room, button).click()
    cubes.wrote(1)
    cubes.all_first()
    want = setpoint + 0.5 if button == ".step-plus" else setpoint
    assert cubes.bodies[-1]["temp"] == want, f"from the tile's own value: {cubes.bodies}"


def test_another_cubes_virtual_thermostat_changes_no_tile(page, case, cubes):
    """A virtual wall thermostat is matched by its Cube and room number."""
    room = next(r for r in cubes.rooms() if any(d.get("virtual") for d in r["devices"]))
    virtual = next(d for d in room["devices"] if d.get("virtual"))
    was = tile(page, room, ".temp-is").text_content()
    cubes.event("state", {"cube_serial": SECOND, "state": with_state(virtual, actual_temp=5.5)})
    assert page.evaluate(HELD, [SECOND, room["id"], virtual["rf_address"]])["actual_temp"] == 5.5, "the second Cube's own"
    assert page.evaluate("(id) => state.rooms.find((r) => r.id === id).vwt.state.actual_temp", room["id"]) != 5.5
    assert tile(page, room, ".temp-is").text_content() == was


def test_the_poll_reads_rooms_that_are_not_the_chosen_cubes(page, case, cubes, watch):
    """After a failed read the next poll brings the chosen Cube's rooms,
    with the stream connected."""
    cubes.fail_read_of_second(watch)
    cubes.release_reads()
    page.evaluate("async () => { await poll(false); }")
    assert wait_until(page, f"state.roomsOf === '{SECOND}'", 5), "the second Cube's rooms drawn"


# --- outcomes for a Cube not shown -----------------------------------------


def message_is(page, expr):
    return wait_until(page, f"((el) => !el.classList.contains('hidden') && ({expr})(el.textContent))(document.getElementById('message'))", 5)


def test_failures_of_another_cube_all_stay(page, case, cubes, watch):
    """Two refusals and then a success for a Cube not shown: both
    refusals stay, a line each, over a read; a sign-out takes them."""
    watch.expected.append(("/setpoint", 409))
    one, two, three = cubes.rooms()[:3]
    cubes.holding = True
    for i, room in enumerate((one, two, three)):
        tile(page, room, ".mode-manual").click()
        cubes.wrote(i + 1)
    cubes.choose_second(held=False)
    cubes.refuse()
    cubes.refuse()
    cubes.release()
    want = [f"{cubes.name()}, {r['name']}: " for r in (one, two, three)]
    assert message_is(page, f"(t) => {json.dumps(want)}.every((w) => t.includes(w))"), page.locator("#message").text_content()
    lines = page.locator("#message").text_content().split("\n")
    assert [l.split(": ")[0] + ": " for l in lines] == want, lines
    assert "bad" in page.locator("#message").get_attribute("class"), "a failure's line"
    page.evaluate("() => { window.redrawn = 0; new MutationObserver(() => { window.redrawn++; })"
                  ".observe(document.getElementById('message'), {childList: true, characterData: true, subtree: true}); }")
    page.evaluate("async () => { await refresh(); }")
    assert page.locator("#message").text_content().split("\n") == lines
    assert page.evaluate("window.redrawn") == 0, "a read that changes nothing does not write the line again"
    page.evaluate("clearCubeData()")
    assert page.locator("#message").is_hidden(), "nothing of it after a sign-out"
    page.evaluate("async () => { await refresh(); startPolling(); }")


@pytest.mark.clock
def test_a_success_of_another_cube_fades(page, case, cubes):
    room = cubes.rooms()[0]
    cubes.holding = True
    tile(page, room, ".mode-manual").click()
    cubes.wrote(1)
    cubes.choose_second(held=False)
    cubes.holding = False
    cubes.release()
    assert says(page, f"{cubes.name()}, {room['name']}: "), "said"
    page.clock.run_for(5500)
    assert wait_until(page, "document.getElementById('message').classList.contains('hidden')", 5), "faded"


def test_house_run_is_not_shown_under_another_cube(page, case, cubes, watch):
    """The House tile's Send refused for one room after the second Cube
    is shown: nothing of the run is in the panel under the second Cube's
    name, and the message line names the first Cube and the room."""
    watch.expected.append(("/setpoint", 409))
    n = len(cubes.rooms())
    room = cubes.rooms()[0]
    name = cubes.name()
    page.locator("#house-manu").click()
    cubes.holding = True
    page.locator("#house-panel button[type=submit]").click()
    cubes.wrote(1)
    cubes.choose_second(held=False)
    page.locator("#house-manu").click()
    cubes.holding = False
    cubes.refuse()
    cubes.wrote(n)
    assert message_is(page, f"(t) => t.startsWith({json.dumps(name + ': ' + room['name'] + ': ')})"), \
        page.locator("#message").text_content()
    assert "\n" not in page.locator("#message").text_content(), "the failure alone"
    result = page.locator("#house-panel .tile-result")
    assert result.is_hidden() and result.text_content() == "", result.text_content()


@pytest.mark.parametrize("held", [True, False])
def test_delete_room_refused_after_the_choice_is_said(page, case, cubes, watch, held):
    """Delete room refused after the second Cube is chosen, its rooms
    come or not: said with the first Cube's name, over the read."""
    watch.expected.append((f"/rooms/{EMPTY}", 409))
    name = cubes.name()
    menu_item(page, EMPTY, "menu-delete")
    cubes.holding = True
    question_box(page).locator(".confirm-yes").click()
    cubes.wrote(1)
    cubes.choose_second(held=held)
    cubes.refuse()
    cubes.holding = False
    assert says(page, f"{name}: "), page.locator("#message").text_content()
    cubes.release_reads()
    assert wait_until(page, f"state.roomsOf === '{SECOND}'", 5)
    page.evaluate("async () => { await refresh(); }")
    assert page.locator("#message").is_visible() and page.locator("#message").text_content().startswith(f"{name}: ")


def test_lock_of_a_device_without_a_room_names_its_cube(page, case, cubes, watch):
    watch.expected.append(("/lock", 409))
    name = cubes.name()
    cubes.holding = True
    page.evaluate("() => { lockDevice(state.drawn, {rf_address: '0a0ff1', serial: 'KEQ0000999', type: 'radiator_thermostat', room_id: 0, name: 'Loose'},"
                  " true, document.createElement('button')); }")
    cubes.wrote(1)
    cubes.choose_second(held=False)
    cubes.refuse()
    cubes.holding = False
    assert says(page, f"{name}: "), page.locator("#message").text_content()


class Run:
    """The first Cube's settings run as the test answers it: its plan, its
    start, kept in held while holding, and what GET says of it."""

    def __init__(self, page, rooms):
        self.page = page
        self.rooms = rooms
        self.plans = []
        self.starts = []
        self.held = []
        self.run = {"state": "none"}
        self.reads = 0
        safe_route(page, f"**/api/v1/cubes/{FIRST}/config/**", self.handle)

    def handle(self, route):
        request = route.request
        if request.url.endswith("/config/plan"):
            self.plans.append(request.post_data_json)
            Cubes.json(route, plan_of(*self.rooms))
        elif request.method == "POST":
            self.starts.append(request.url.split("/api/v1/", 1)[1])
            self.held.append(route)
        else:
            self.reads += 1
            Cubes.json(route, self.run)

    def start(self):
        """Lets the held start be answered, the run going."""
        self.run = run_of("running", self.rooms, "sending")
        self.held.pop(0).fulfill(status=202, content_type="application/json", body=json.dumps({"id": "stubbed", "rooms": len(self.rooms)}))


def held_eco(page, room):
    """Whether the Temperatures tab's Send of the room is held, its field changed."""
    open_tab(page, room, "temps")
    tile(page, room, ".config-body input[name=eco_temp]").fill("14.5")
    held = tile(page, room, ".config-body button[type=submit]").get_attribute("aria-disabled") == "true"
    tile(page, room, ".config-body .form-cancel").click()
    return held


def test_a_copy_its_lock_and_its_failure_stay_with_their_cube(page, case, cubes):
    """A copy planned and started on the first Cube, the second chosen while
    the start is on its way: the run is the first Cube's, the second's rooms
    of the same numbers stay free, and its failure is said naming the first
    Cube. Back on it, its settings are held while it runs."""
    source, one, two = cubes.rooms()[:3]
    name = cubes.name()
    run = Run(page, (one, two))
    # the second Cube never connects: its room of the same number is answered as the first's
    for part in ("config", "program"):
        answer = api_call("GET", f"api/v1/cubes/{FIRST}/rooms/{one['id']}/{part}")
        safe_route(page, f"**/api/v1/cubes/{SECOND}/rooms/{one['id']}/{part}", lambda route, body=answer: Cubes.json(route, body))
    open_tab(page, source, "copy")
    for room in (one, two):
        tile(page, source, ".config-body form").get_by_text(room["name"], exact=True).click()
    tile(page, source, ".config-body button[type=submit]").click()
    page.locator("dialog.house-dialog[open] .house-send:enabled").click()
    assert wait_held(page, run.held), "the run's start is on its way"
    assert [c["room_id"] for c in run.plans[0]["changes"]] == [one["id"], two["id"]], run.plans
    page.locator("dialog.house-dialog[open] .house-cancel").click()
    cubes.choose_second(held=False)
    run.start()
    assert run.starts == [f"cubes/{FIRST}/config/run?plan=stubbed"], run.starts
    assert not held_eco(page, one), "the second Cube's settings are free"
    assert page.locator("dialog.house-dialog[open]").count() == 0, "a dialog closed stays closed"
    choose_cube(page, FIRST)
    assert wait_until(page, f"state.roomsOf === '{FIRST}'", 5)
    assert held_eco(page, one), "the first Cube's settings are held"
    cubes.choose_second(held=False)
    run.run = run_of("done", (one, two), "failed")
    cubes.event("config_run", {"cube_serial": FIRST, "id": "stubbed", "state": "done"})
    assert says(page, f"{name}: "), page.locator("#message").text_content()
    cubes.all_first()


def test_one_cube_followed_reads_another_cubes_run_on_a_timer(page, case, cubes):
    """With cubes_loaded "one" (GET /healthz, stubbed: the server has no such
    field yet), the first Cube's run, seen going while the second is shown, is
    read again without any event, and its end is said."""
    one = cubes.rooms()[1]
    name = cubes.name()
    health = api_call("GET", "healthz")
    stub = {**health, "cubes_loaded": "one"}
    safe_route(page, "**/healthz", lambda route: Cubes.json(route, stub))
    run = Run(page, (one,))
    run.run = run_of("running", (one,), "sending")
    cubes.choose_second(held=False)
    page.evaluate("async () => { await checkVersion(); }")
    cubes.event("config_run", {"cube_serial": FIRST})
    assert wait_until(page, "!!document.querySelector('.room')", 5)
    run.run = run_of("done", (one,), "failed")
    assert wait_until(page, f"document.getElementById('message').textContent.startsWith({json.dumps(name + ': ')})", 30), \
        page.locator("#message").text_content()
    # over, a room still sent: its confirmation cannot come as an event, so the run is read again
    seen = run.reads
    run.run = run_of("done", (one,), "sent")
    cubes.event("config_run", {"cube_serial": FIRST})
    assert wait_until(page, "true", 1)
    held, last = settled(page, lambda: run.reads, lambda n: n >= seen + 3, 40)
    assert held, f"read again without an event while a room is sent: {last - seen} reads"


def test_new_batteries_refused_after_the_choice_is_said(page, case, cubes, watch):
    watch.expected.append(("/battery", 409))
    room = cubes.rooms()[0]
    device = thermostats(room)[0]
    device["battery"] = "low"
    name = cubes.name()
    page.evaluate("async () => { await loadRooms(); }")
    tile(page, room, ".tile-info").click()
    cubes.holding = True
    new_batteries(page, room, device)
    cubes.wrote(1)
    cubes.choose_second(held=False)
    cubes.refuse()
    cubes.holding = False
    assert says(page, f"{name}, "), page.locator("#message").text_content()


def test_a_refusal_ends_the_tiles_waiting(page, case, cubes, watch):
    """Refused while the second Cube is chosen and not yet drawn, then
    back on the first: the tile no longer says that the write waits."""
    watch.expected.append(("/setpoint", 409))
    room = cubes.rooms()[0]
    cubes.holding = True
    tile(page, room, ".mode-manual").click()
    cubes.wrote(1)
    assert tile(page, room, ".tile-result").first.is_visible(), "waiting"
    cubes.choose_second()
    cubes.refuse()
    cubes.holding = False
    assert says(page, f"{cubes.name()}, {room['name']}: ")
    page.evaluate(f"() => selectCube('{FIRST}')")
    cubes.release_reads()
    assert wait_until(page, f"state.roomsOf === '{FIRST}'", 5)
    assert tile(page, room, ".tile-result").first.is_hidden(), tile(page, room, ".tile-result").first.text_content()


# --- the House panel, the failed read and the devices without a room -------


def test_house_panel_does_not_cross_to_another_cube(page, case, cubes):
    """The panel, opened on the first Cube with its value prefilled and an
    end typed, is closed where the second Cube's rooms are drawn: nothing
    of it can be sent there, and it opens with its own defaults."""
    for room in cubes.second:
        for d in thermostats(room):
            if d.get("state", {}).get("setpoint") is not None:
                d["state"]["setpoint"] = 8.0
    panel = page.locator("#house-panel")
    page.locator("#house-holiday").click()
    until = page.locator("#house-until")
    default = until.input_value()
    until.fill("2099-01-02T03:30")
    page.locator("#house-manu").click()
    cubes.choose_second()
    assert panel.is_visible(), "the first Cube's rooms still drawn, the panel stays"
    cubes.release_reads()
    assert wait_until(page, f"state.roomsOf === '{SECOND}'", 5)
    assert panel.is_hidden(), "closed with the first Cube's values"
    page.locator("#house-manu").click()
    assert float(page.locator("#house-temp").input_value()) == 8.0, "the second Cube's setpoint"
    page.locator("#house-holiday").click()
    assert until.input_value() == default, "no end typed for the first Cube"
    assert cubes.writes == [], cubes.writes


def cannot(page):
    """What the line says of a read that failed, without its error."""
    return page.evaluate("t('msg.cannotLoad', {error: ''})")


@pytest.mark.clock
def test_a_failed_read_stays_beside_outcomes(page, case, cubes, watch):
    """Outcomes first, then the chosen Cube's read fails: a success fading
    later leaves the read's text."""
    watch.expected += [("devices=all", 503), ("/setpoint", 409)]
    one, two = cubes.rooms()[:2]
    cubes.holding = True
    tile(page, one, ".mode-manual").click()
    cubes.wrote(1)
    tile(page, two, ".mode-manual").click()
    cubes.wrote(2)
    cubes.choose_second()
    cubes.refuse()
    cubes.release()
    cubes.holding = False
    cubes.refuse_route(cubes.reads.pop(0), 503)
    text = cannot(page)
    assert message_is(page, f"(t) => t.includes({json.dumps(text)})"), page.locator("#message").text_content()
    page.clock.run_for(5500)
    said = page.locator("#message").text_content()
    assert text in said and f"{cubes.name()}, {one['name']}: " in said and len(said.split("\n")) == 2, said


@pytest.mark.clock
def test_a_failed_read_stays_under_a_later_success(page, case, cubes, watch):
    cubes.fail_read_of_second(watch)
    text = cannot(page)
    assert message_is(page, f"(t) => t.includes({json.dumps(text)})"), "said"
    room = cubes.rooms()[0]
    tile(page, room, ".mode-manual").click()
    cubes.wrote(1)
    assert message_is(page, f"(t) => t.includes({json.dumps(room['name'])}) && t.includes({json.dumps(text)})"), \
        page.locator("#message").text_content()
    page.clock.run_for(5500)
    said = page.locator("#message").text_content()
    assert page.locator("#message").is_visible() and said.startswith(text), said


@pytest.mark.parametrize("cube", [SECOND, FIRST])
def test_a_failed_read_is_taken_back_when_the_poll_reads(page, case, cubes, watch, cube):
    """After a choice of another Cube, whose rooms the poll then reads, and
    for the Cube drawn, whose read failed. The page's own poll is held
    meanwhile: its read would take the line back before the test looks at
    it, and the poll the test makes by hand is the one that does."""
    with held_poll(page):
        if cube == SECOND:
            cubes.fail_read_of_second(watch)
            cubes.release_reads()
        else:
            watch.expected.append(("devices=all", 503))
            cubes.failing_first = 1
            page.evaluate("async () => { await refresh(); }")
        text = cannot(page)
        assert message_is(page, f"(t) => t.includes({json.dumps(text)})"), "said"
        page.evaluate("async () => { await poll(false); }")
        assert wait_until(page, f"state.roomsOf === '{cube}'", 5), "read"
        assert page.locator("#message").is_hidden(), page.locator("#message").text_content()


def loose(page, cubes):
    """The first Cube read to have a device without a room, Loose."""
    cubes.first_loose = [{"rf_address": "0a0ff3", "serial": "KEQ0000999", "type": "radiator_thermostat", "room_id": 0, "name": "Loose",
                          "unlisted": True}]
    page.evaluate("async () => { await loadRooms(); }")
    page.locator("#unlisted-devices .device[data-rf='0a0ff3']").wait_for()


@pytest.mark.parametrize("action", ["remove", "put"])
def test_a_device_without_a_room_refused_is_said(page, case, cubes, watch, action):
    """Remove, and Put into a room, refused after the second Cube is
    chosen: said with the first Cube's name, not under the second's list."""
    watch.expected.append(("/devices/KEQ0000999", 409))
    watch.expected.append(("/devices/KEQ0000999", 404))  # the row's menu reads the detail of a device the stub alone lists
    name = cubes.name()
    loose(page, cubes)
    cubes.holding = True
    if action == "remove":
        remove_loose(page)
    else:
        choose_dots(page.locator("#unlisted-devices .device[data-rf='0a0ff3']"), ".put-open")
        # a name of its own: the one offered is too long for the Cube in German
        page.locator("#unlisted-devices .pair-device-form input[name=name]").fill("Loose")
        page.locator("#unlisted-devices .pair-device-form button[type=submit]").click()
    cubes.wrote(1)
    cubes.choose_second()
    cubes.refuse()
    cubes.holding = False
    cubes.release_reads()
    assert wait_until(page, f"state.roomsOf === '{SECOND}'", 5)
    assert says(page, f"{name}: "), page.locator("#message").text_content()
    assert "Loose: refused by the test" in page.locator("#message").text_content()
    assert page.locator("#unlisted-msg").is_hidden(), page.locator("#unlisted-msg").text_content()


def test_a_removal_is_not_refused_by_another_cubes_failed_read(page, case, cubes, watch):
    watch.expected.append(("devices=all", 503))
    watch.expected.append(("/devices/KEQ0000999", 404))  # the row's menu reads the detail of a device the stub alone lists
    name = cubes.name()
    loose(page, cubes)
    cubes.holding = True
    remove_loose(page)
    cubes.wrote(1)
    with held_poll(page):  # a poll's read of the chosen Cube would be held beside the choice's
        cubes.choose_second()
        cubes.failing_first = 1
        cubes.release()
        cubes.holding = False
        cubes.refuse_route(cubes.reads.pop(0), 503)  # the choice's read, of the second Cube
        assert wait_until(page, f"cubeData('{FIRST}').stale", 5), "the removal reads its Cube"
        removed = page.evaluate("t('device.removed', {device: 'Loose'})")
        assert message_is(page, f"(t) => t.includes({json.dumps(name + ': ' + removed)})"), page.locator("#message").text_content()


def test_the_line_under_the_devices_without_a_room_goes_with_its_cube(page, case, cubes, watch):
    watch.expected.append(("/devices/KEQ0000999", 409))
    watch.expected.append(("/devices/KEQ0000999", 404))  # the row's menu reads the detail of a device the stub alone lists
    cubes.second_loose = [{"rf_address": "0a0ff2", "serial": "KEQ0000998", "type": "radiator_thermostat", "room_id": 0, "name": "Other", "unlisted": True}]
    loose(page, cubes)
    cubes.holding = True
    remove_loose(page)
    cubes.wrote(1)
    cubes.refuse()
    cubes.holding = False
    page.locator("#unlisted-msg").wait_for()  # said under the list
    cubes.choose_second(held=False)
    assert page.locator("#unlisted").is_visible(), "the second Cube has such devices too"
    assert page.locator("#unlisted-msg").is_hidden(), page.locator("#unlisted-msg").text_content()


# --- what writes a room's mode and week programme (AP SetpointModes) -------


def test_make_them_match_and_its_reads_name_the_tiles_cube(page, case, cubes):
    """Make them match and a Send of the week programme, pressed on the
    first Cube's tile after the second is chosen, write to the first Cube,
    and read what differs from it."""
    room = cubes.rooms()[0]
    cubes.differing = ["monday"]
    open_tab(page, room, "program")
    match = tile(page, room, ".config-body .prog-differs .prog-match")
    match.wait_for()
    cubes.choose_second()
    before = len(cubes.gets)
    match.click()
    cubes.wrote(1)
    assert wait_held(page, cubes.gets, n=before + 1), "what differs read again"
    tile(page, room, ".prog-point input[type=time]").first.focus()
    page.keyboard.type("0115A")
    leave_field(page)
    tile(page, room, ".config-body .cfg-form button[type=submit]").click()
    cubes.wrote(2)
    assert wait_held(page, cubes.gets, n=before + 2), f"read again after the Send: {cubes.gets}"
    cubes.all_first()
    program = f"cubes/{FIRST}/rooms/{room['id']}/program"
    assert [p for _, p in cubes.writes] == [program, program], cubes.writes
    assert cubes.gets[before:] == [program, program], cubes.gets


def test_the_presets_switch_point_is_read_of_the_tiles_cube(page, case, cubes):
    """More opened on the first Cube's tile after the second is chosen:
    the next switch point, which Eco's and Comfort's box names, is read
    of the first Cube."""
    room = cubes.rooms()[0]
    cubes.choose_second()
    before = len(cubes.gets)
    tile(page, room, ".more-sum").click()
    program = f"/rooms/{room['id']}/program"
    assert wait_held(page, cubes.gets, n=before + 1), "More reads as it opens"
    assert [p for p in cubes.gets[before:] if p.endswith(program)] == [f"cubes/{FIRST}{program}"], cubes.gets[before:]


@pytest.mark.parametrize("of", ["room", "device"])
def test_the_setpoint_changes_are_read_of_the_tiles_cube(page, case, cubes, of):
    """Setpoint changes in a room's ⋯ and in an RT's reads the log of the
    Cube the tile is of, whose devices name the source; More … chooses
    that Cube again and opens its view of the room or RT."""
    room = cubes.rooms()[0]
    device = next(d for d in room["devices"] if d["type"].startswith("radiator"))
    if of == "device":
        tile(page, room, ".tile-info").click()
    cubes.choose_second()
    log = StubLog(page, [log_event(1, "state", time="2026-01-01T10:00:00Z", device=device["rf_address"], serial=device["serial"],
                                   set_by="device", changes={"setpoint": {"from": 17.0, "to": 21.0}})])
    menu = tile(page, room, ".tile-head" if of == "room" else f".devices .device[data-rf='{device['rf_address']}']")
    try:
        choose_dots(menu, ".menu-setpoints")
        menu.locator(".sp-list[aria-busy=false] .sp-entry").wait_for()
        named = "room=" + room["room_uid"] if of == "room" else "device=" + device["serial"]
        assert log.asked and all(f"/cubes/{FIRST}/log?" in url and named in url for url in log.asked), log.asked
        assert device["name"] in menu.locator(".sp-source").inner_text(), "the RT by its name"
        log.asked.clear()
        menu.locator(".sp-more").click()
        assert wait_until(page, "location.hash === '#log?setpoints=all&%s'" % named, 5), page.evaluate("location.hash")
        assert page.evaluate("state.serial") == FIRST, "the tile's Cube is chosen again"
        page.locator("#logview .sp-entry").first.wait_for()
        assert has_focus(page, "#logview h2", 5), "the focus on the view's title"
        assert log.asked and all(f"/cubes/{FIRST}/log?" in url for url in log.asked), log.asked
    finally:
        log.off()
        show_view(page, "tiles")


@pytest.mark.parametrize("status", [409, 412])
def test_make_them_match_refused_is_said_for_a_cube_not_shown(page, case, cubes, watch, status):
    """Make them match, refused after the second Cube's rooms are drawn: the
    page's message line says it, with the first Cube's and the room's name;
    for a programme changed since it was loaded (412), that nothing was
    sent."""
    room = cubes.rooms()[0]
    watch.expected.append((f"/rooms/{room['id']}/program", status))
    cubes.differing = ["monday"]
    name = cubes.name()
    open_tab(page, room, "program")
    match = tile(page, room, ".config-body .prog-differs .prog-match")
    match.wait_for()
    cubes.holding = True
    match.click()
    cubes.wrote(1)
    cubes.choose_second(held=False)
    cubes.refuse(status)
    assert says(page, f"{name}, {room['name']}: "), page.locator("#message").text_content()
    if status == 412:
        outdated = page.evaluate("t('prog.outdated')")
        assert page.locator("#message").text_content() == f"{name}, {room['name']}: {outdated}"


@pytest.mark.clock
@pytest.mark.parametrize("end", ["sent", "dropped"])
def test_a_stepped_value_keeps_its_rooms_mode(page, case, cubes, end):
    """A value stepped in a room in Auto, the second Cube, whose room of
    that number is in Manual, shown before it is sent: it goes in Auto to
    the first Cube, and dropped at a sign-in it is named so."""
    room = cubes.rooms()[0]
    for rooms, mode in ((cubes.first, "auto"), (cubes.second, "manual")):
        for r in rooms:
            for d in thermostats(r):
                d["state"] = {**d["state"], "mode": mode}
    page.evaluate("async () => { await loadRooms(); }")
    pause_clock(page)
    tile(page, room, ".step-plus").click()
    value = page.evaluate("(id) => roomUI(state.rooms.find((r) => r.id === id)).pending", room["id"])
    cubes.choose_second(held=False)
    if end == "sent":
        page.clock.run_for(2500)
        cubes.wrote(1)
        cubes.all_first()
        assert cubes.bodies[-1] == {"mode": "auto", "temp": value}, cubes.bodies
    else:
        page.evaluate("dropPendingSetpoints()")
        label = page.evaluate("(temp) => stepperLabel({mode: 'auto', temp})", value)
        assert says(page, f"{cubes.name()}, {room['name']}: ") and label in page.locator("#message").text_content(), \
            page.locator("#message").text_content()


# --- Wake up, and the page's message line ----------------------------------


@pytest.mark.parametrize("refused", [False, True])
def test_wake_up_names_the_tiles_cube(page, case, cubes, watch, refused):
    """Wake up pressed on the first Cube's tile after the second is chosen
    wakes the first Cube's room; a refusal that comes once the second's
    rooms are drawn is said with the first Cube's name."""
    room = cubes.rooms()[0]
    name = cubes.name()
    cubes.choose_second()
    cubes.holding = True
    if refused:
        watch.expected.append(("/wakeup", 409))
    menu_item(page, room, "menu-wakeup")
    cubes.wrote(1)
    assert cubes.writes == [("POST", f"cubes/{FIRST}/rooms/{room['id']}/wakeup")], cubes.writes
    cubes.release_reads()
    assert wait_until(page, f"state.roomsOf === '{SECOND}'", 5)
    cubes.holding = False
    if refused:
        cubes.refuse()
    else:
        cubes.release()
    assert says(page, f"{name}, {room['name']}: "), page.locator("#message").text_content()
    assert tile(page, room, ".tile-result").first.is_hidden(), "nothing on the second Cube's tile"


def test_new_batteries_name_the_devices_cube(page, case, cubes):
    """New batteries, pressed after the second Cube is chosen while the
    first Cube's tiles stay, tells the first Cube's device."""
    room = cubes.rooms()[0]
    device = thermostats(room)[0]
    device["battery"] = "low"
    page.evaluate("async () => { await loadRooms(); }")
    tile(page, room, ".tile-info").click()
    cubes.choose_second()
    new_batteries(page, room, device)
    cubes.wrote(1)
    path = f"cubes/{FIRST}/devices/{device['serial']}/battery"
    assert cubes.writes == [("POST", path)], cubes.writes


def lock_refused(page, cubes, watch):
    """A lock of a device of the first Cube refused after the second is
    chosen and drawn: the text the message line keeps of it."""
    watch.expected.append(("/lock", 409))
    cubes.holding = True
    page.evaluate("() => { lockDevice(state.drawn, {rf_address: '0a0ff1', serial: 'KEQ0000999', type: 'radiator_thermostat', room_id: 0, name: 'Loose'},"
                  " true, document.createElement('button')); }")
    cubes.wrote(1)
    cubes.choose_second(held=False)
    cubes.refuse()
    cubes.holding = False
    assert says(page, f"{cubes.name()}: "), page.locator("#message").text_content()
    return page.locator("#message").text_content()


def test_a_kept_failure_stays_through_a_choice_a_read_and_a_not_sent_line(page, case, cubes, watch):
    """A failure kept for another Cube stays when a Cube is chosen, when a
    read works, and when lines of writes not sent are taken back."""
    said = lock_refused(page, cubes, watch)
    for serial in (FIRST, SECOND):
        choose_cube(page, serial)
        assert wait_until(page, f"state.roomsOf === '{serial}'", 5), "read"
        assert page.locator("#message").is_visible() and page.locator("#message").text_content() == said
    page.evaluate("async () => { sayElsewhere('Second: ' + notSentText(), false); await refresh(); }")
    both = said + "\nSecond: " + page.evaluate("t('api.notSent')")
    assert page.locator("#message").is_visible() and page.locator("#message").text_content() == both, page.locator("#message").text_content()


@pytest.mark.clock
@pytest.mark.parametrize("beside", ["alone", "failure"])
def test_a_success_of_another_cube_goes_after_its_one_time(page, case, cubes, watch, beside):
    """A success said for a Cube not shown goes by one time: alone, its
    line's, which stands while the pointer is on it; beside a failure,
    which stays, its own."""
    before = lock_refused(page, cubes, watch) if beside == "failure" else ""
    pause_clock(page)
    page.evaluate("() => { sayElsewhere('Second: done', true); }")
    message = page.locator("#message")
    assert message.is_visible() and "Second: done" in message.text_content()
    if beside == "alone":
        message.hover()
        page.clock.run_for(60000)
        assert message.is_visible() and "Second: done" in message.text_content(), "it stands under the pointer"
        page.mouse.move(0, 0)
    page.clock.run_for(60000)
    if beside == "alone":
        assert message.is_hidden(), message.text_content()
    else:
        assert message.is_visible() and message.text_content().rstrip() == before.rstrip(), message.text_content()


def test_a_cube_chosen_takes_a_failed_read_back_at_once(page, case, cubes, watch):
    """"Cannot load" of one Cube goes as the other is chosen, before its
    read answers."""
    watch.expected.append(("devices=all", 503))
    cubes.failing_first = 1
    page.evaluate("async () => { await refresh(); }")
    text = cannot(page)
    assert message_is(page, f"(t) => t.includes({json.dumps(text)})"), "said"
    cubes.choose_second()  # its read held
    assert page.locator("#message").is_hidden(), page.locator("#message").text_content()


@pytest.mark.clock
def test_the_same_success_again_has_its_whole_time(page, case, cubes):
    """A success of a Cube not shown said twice is a new line the second
    time, which stays its whole time from then."""
    pause_clock(page)
    say = "() => { sayElsewhere('Second: done', true); }"
    message = page.locator("#message")
    page.evaluate(say)
    assert message.is_visible()
    page.clock.run_for(1500)  # of its 2 s, the least a line stays
    page.evaluate(say)
    page.clock.run_for(1500)
    assert message.is_visible() and "Second: done" in message.text_content(), "the second has its whole time"


# --- a write that went through, its reload refused ------------------------


def reload_refused(page, cubes, watch):
    """The write held, the second Cube chosen, the write then answered ok
    and both reads after it refused: the choice's, of the second Cube, and
    the write's own reload, of the Cube written. Returns once the write is
    over."""
    watch.expected.append(("devices=all", 503))
    cubes.wrote(1)
    with held_poll(page):  # the poll reads the rooms too
        cubes.choose_second()
        cubes.failing_first = 1
        cubes.release()
        cubes.holding = False
        cubes.refuse_route(cubes.reads.pop(0), 503)
        assert wait_until(page, f"cubeData('{FIRST}').stale", 5), "the write reads its Cube"
        assert wait_until(page, "!document.querySelector('#rooms [aria-busy=true]')", 5), "the write is over"


@pytest.mark.clock
@pytest.mark.parametrize("form", ["room", "device"])
def test_a_rename_is_not_refused_by_another_cubes_failed_read(page, case, cubes, watch, form):
    """A room's and a device's Send of a new name, gone through, say so
    though the rooms fail to load after it. The clock is
    paused from before the write is sent: a success line goes by itself
    after its reading time, which a slow run would take before the test
    looks."""
    room = cubes.rooms()[0]
    open_tab(page, room, "room" if form == "room" else "devices")
    sel = ".config-body form" + (".cfg-device" if form == "device" else "")
    field = tile(page, room, f"{sel} input[type=text]").first
    label = field.input_value()
    field.fill("Renamed")
    leave_field(page)
    pause_clock(page)
    cubes.holding = True
    tile(page, room, f"{sel} button[type=submit]").first.click()
    reload_refused(page, cubes, watch)
    said = page.evaluate("([key, name]) => t(key, {name})", ["cfg.renamed", "Renamed"] if form == "room" else ["cfg.devRenamed", label])
    result = tile(page, room, ".config-body .tile-result").first
    assert said in result.text_content() and "bad" not in result.get_attribute("class").split(), result.text_content()
    assert tile(page, room, f"{sel} button[type=submit] .mark-sign.tone-bad").count() == 0, "no failed save"


@pytest.mark.clock
def test_a_deletions_question_closes_though_the_read_after_it_fails(page, case, cubes, watch):
    """Delete room, gone through, closes its question and says so though
    the chosen Cube's rooms fail to load after it. The clock is paused
    from before the write is sent: the message line fades after its time,
    which a slow run would take before the test looks."""
    name = cubes.name()
    menu_item(page, EMPTY, "menu-delete")
    pause_clock(page)
    cubes.holding = True
    question_box(page).locator(".confirm-yes").click()
    reload_refused(page, cubes, watch)
    assert question_box(page).count() == 0, "the question is closed"
    deleted = page.evaluate("t('room.deleted', {name: 'Empty'})")
    assert message_is(page, f"(t) => t.includes({json.dumps(name + ': ' + deleted)})"), page.locator("#message").text_content()


def test_a_rooms_translated_name_goes_to_its_cube(page, case, cubes, after_pages):
    """A translation of a room's name, typed on the first Cube's tile and
    sent after the second Cube was chosen, its rooms not read yet, is
    written to the first Cube's room."""
    after_pages(offer_languages(page, "de", "en"))
    room = cubes.rooms()[0]
    open_tab(page, room, "room")
    form = tile(page, room, ".config-body form")
    form.locator(".name-globe").click()
    de = form.locator("input[name=label-de]")
    assert wait_until(page, "!!document.querySelector(\"#rooms input[name=label-de]:enabled\")", 5), "the labels read"
    de.fill("Küche")
    leave_field(page)
    cubes.choose_second()
    form.locator("button[type=submit]").click()
    cubes.wrote(1)
    assert cubes.writes == [("PUT", f"cubes/{FIRST}/rooms/{room['id']}/labels/de")], cubes.writes


def test_a_new_lifes_retry_is_offered_under_the_cube_it_was_moved_on(page, case, cubes):
    """A move answered that the new life was not started, the answer coming
    once the second Cube is shown: the offer to start it is the first
    Cube's device's."""
    source, other = cubes.rooms()[:2]
    open_tab(page, source, "devices")
    form = tile(page, source, ".config-body form.cfg-device").first
    form.locator("[name=room_id]").select_option(str(other["id"]))
    form.locator("[name=life]").select_option("new")
    cubes.holding = True
    form.locator("button[type=submit]").click()
    question_box(page).locator(".confirm-yes").click()
    cubes.wrote(1)
    cubes.choose_second(held=False)
    cubes.holding = False
    with page.expect_response(lambda r: f"cubes/{FIRST}/devices/" in r.url and r.request.method == "GET"):  # the life the offer goes with
        cubes.json(cubes.held.pop(0), {"ok": True, "life_error": {"error": "the new life was not started", "params": {"reason": "store"}}})
    frames(page)
    choose_cube(page, FIRST)
    assert wait_until(page, f"state.roomsOf === '{FIRST}'", 5), "the first Cube again"
    open_tab(page, source, "devices")
    tile(page, source, ".device-life-retry").wait_for()


# The House panel's next switch point, holidays and Send, by each room's own
# Cube (AP SetpointModes v1.3, Block 6): the two Cubes' rooms have the same
# numbers, and each Cube tells them by a clock of its own.

# (next_switch, cube_now) of every room's programme, by Cube: by the second
# Cube's clock a holiday that ends at 18:00 that day is over.
CLOCKS = {FIRST: ("2031-03-05 17:00", "2031-03-05 12:00:00"), SECOND: ("2031-03-05 21:00", "2031-03-05 20:00:00")}
SEND = "#house-panel button[type=submit]"
SEND_IDLE = f"!document.querySelector('{SEND}').classList.contains('busy')"


class Programmes:
    """The reads of the rooms' week programmes, answered by the Cube asked
    (CLOCKS): their paths after api/v1/ in asked, the routes kept in held
    while holding."""

    def __init__(self, page):
        self.asked, self.held, self.holding = [], [], False
        self.routed = safe_route(page, "**/rooms/*/program", self.handle)

    def handle(self, route):
        self.asked.append(route.request.url.split("/api/v1/", 1)[1])
        if self.holding:
            self.held.append(route)
        else:
            self.answer(route)

    @staticmethod
    def answer(route):
        nxt, now = CLOCKS[route.request.url.split("/cubes/")[1].split("/")[0]]
        Cubes.json(route, {"next_switch": nxt, "cube_now": now})

    def release(self):
        self.holding = False
        while self.held:
            self.answer(self.held.pop(0))


@pytest.fixture
def programmes(page, cubes):
    """Both Cubes' week programmes as the test answers them."""
    read = Programmes(page)
    try:
        yield read
    finally:
        read.release()
        page.unroute("**/rooms/*/program", read.routed)


def on_holiday(rooms, i, until):
    """The thermostats of the i-th of rooms that has one told on holiday
    until until; the room's name."""
    room = [r for r in rooms if thermostats(r)][i]
    room["devices"] = [with_state(d, mode="vacation", until=until) if d in thermostats(room) else d for d in room["devices"]]
    return room["name"]


def switch_reads(page, time):
    """Waits until the choice until the next switch point names time."""
    want = page.evaluate("(time) => t('room.presetUntilTime', {time})", time)
    label = page.locator("#house-panel label:has(input[name=house-duration][value=switch]) span")
    ok, got = settled(page, label.text_content, lambda g: g == want)
    assert ok, f"the choice reads {want!r}: {got!r}"


def holiday_reads(page, room, key, value):
    """Waits until the panel's line names room's holiday alone, its end as
    key ("time" or "date") of value."""
    want = page.evaluate("""([room, key, value]) => t("house.endsHoliday", { rooms: key === "time"
      ? t("house.holidayRoomTime", { room, time: value }) : t("house.holidayRoomDate", { room, date: fmtUntil(value) }) })""",
                         [room, key, value])
    line = page.locator("#house-panel .house-holidays")
    ok, got = settled(page, line.text_content, lambda g: g == want)
    assert ok, f"the line reads {want!r}: {got!r}"


def of_first(paths):
    """Asserts that programmes were read, and of the first Cube alone."""
    assert paths and all(p.startswith(f"cubes/{FIRST}/") for p in paths), f"read of the first Cube: {paths}"


def test_house_goes_by_each_cubes_programmes_and_clock(page, case, cubes, programmes):
    """The House panel reads the programmes of the Cube whose rooms are
    drawn, though the other is chosen, and judges by that Cube's clock the
    switch point it names and whether a holiday is over; with the second
    Cube's rooms drawn it goes by the second's."""
    first = on_holiday(cubes.first, 0, "2031-03-05 18:00")
    second = on_holiday(cubes.second, 1, "2031-03-05 23:00")
    page.evaluate("loadRooms()")
    cubes.choose_second()  # the first Cube's tiles stay
    page.locator("#house-eco").click()
    switch_reads(page, "17:00")
    holiday_reads(page, first, "time", "18:00")
    of_first(programmes.asked)
    cubes.release_reads()
    assert wait_until(page, f"state.roomsOf === '{SECOND}'", 5)
    assert page.locator("#house-panel").is_hidden(), "closed with the first Cube's rooms"
    page.locator("#house-eco").click()
    switch_reads(page, "21:00")
    holiday_reads(page, second, "time", "23:00")


def test_house_send_goes_by_the_drawn_cube_whichever_is_chosen(page, case, cubes, programmes):
    """Send until the next switch point, pressed with the second Cube
    chosen and the first's rooms still drawn: the programmes and the rooms
    read again are the first's, every room of it is written to, and each
    result line names the first's switch point."""
    page.locator("#house-eco").click()
    page.locator("#house-panel input[name=house-duration][value=switch]").check()
    switch_reads(page, "17:00")
    n = page.evaluate("state.rooms.filter(roomThermostat).length")
    cubes.choose_second()
    del programmes.asked[:]
    page.locator(SEND).click()
    cubes.wrote(n)
    cubes.all_first()
    of_first(programmes.asked)
    assert [b["mode"] for b in cubes.bodies] == ["auto"] * n, cubes.bodies
    result = page.locator("#house-panel .tile-result")
    ok, got = settled(page, lambda: result.inner_text().splitlines(), lambda g: len(g) == n)
    assert ok and all("17:00" in line for line in got), got


@pytest.mark.clock
def test_house_send_reads_the_drawn_cubes_holidays(page, case, cubes, programmes):
    """A room of the first Cube set on holiday elsewhere, then Send with the
    second Cube chosen and the first's rooms still drawn: the first Cube's
    rooms are read, the panel names the room and nothing is sent; pressed
    again half a second later, the first Cube is written to."""
    page.locator("#house-manu").click()
    n = page.evaluate("state.rooms.filter(roomThermostat).length")
    cubes.choose_second()
    room = on_holiday(cubes.first, 0, "2031-04-01 12:00")  # elsewhere: the page has not read it
    page.locator(SEND).click()
    holiday_reads(page, room, "date", "2031-04-01 12:00")
    nothing = page.evaluate("t('house.changed')")
    result = page.locator("#house-panel .tile-result")
    ok, got = settled(page, lambda: result.inner_text(), lambda g: nothing in g)
    assert ok, got
    assert wait_until(page, SEND_IDLE, 5) and cubes.writes == [], cubes.writes
    assert says(page, f"{cubes.name()}: {nothing}"), page.locator("#message").text_content()  # the second Cube is chosen
    page.clock.run_for(600)
    page.locator(SEND).click()
    cubes.wrote(n)
    cubes.all_first()


def press_switch(page):
    """ECO until the next switch point, the first Cube's read."""
    page.locator("#house-eco").click()
    page.locator("#house-panel input[name=house-duration][value=switch]").check()
    switch_reads(page, "17:00")


def press_with_programmes_out(page, programmes):
    """Send pressed, its read of the first Cube's rooms answered and its
    reads of the programmes held."""
    programmes.holding = True
    with page.expect_response(lambda r: r.url.endswith(f"/cubes/{FIRST}/rooms?devices=all")), \
            page.expect_response(lambda r: r.url.endswith(f"/cubes/{FIRST}/devices?devices=real")):
        page.locator(SEND).click()
    assert wait_held(page, programmes.held), "the press reads the programmes"
    frames(page)


@pytest.mark.parametrize("chosen, brought", [("first", "holiday"), ("second", "holiday"), ("first", "room gone")])
def test_house_send_judges_the_rooms_drawn_as_its_reads_are_in(page, case, cubes, programmes, chosen, brought):
    """The first Cube's rooms changed after Send's read of them is answered,
    its programmes' reads still out, and brought to the page: a holiday by a
    newer load where the first Cube is chosen, by its stream's state events
    where the second is and the first's rooms are still drawn; a room gone
    by a newer load. Send judges what is drawn: nothing is sent, and the
    panel says so."""
    press_switch(page)
    if chosen == "second":
        cubes.choose_second()  # the first Cube's tiles and stream stay
    press_with_programmes_out(page, programmes)
    if brought == "room gone":
        gone = cubes.rooms()[0]
        cubes.first.remove(gone)
        page.evaluate("async () => { await loadRooms(); }")
        assert wait_until(page, f"!state.rooms.some((r) => r.id === {gone['id']})", 5), "the room is gone"
    else:
        name = on_holiday(cubes.first, 0, "2031-04-01 12:00")
        if chosen == "first":
            page.evaluate("async () => { await loadRooms(); }")
        else:
            for device in thermostats(next(r for r in cubes.first if r["name"] == name)):
                cubes.event("state", {"kind": "state", "device": device["rf_address"], "state": device})
        holiday_reads(page, name, "date", "2031-04-01 12:00")
    programmes.release()
    nothing = page.evaluate("t('house.changed')")
    result = page.locator("#house-panel .tile-result")
    ok, got = settled(page, lambda: result.inner_text() if result.count() else "", lambda g: nothing in g)
    assert ok, f"the panel says nothing was sent: {got!r}, written {cubes.writes}"
    assert wait_until(page, SEND_IDLE, 5) and cubes.writes == [], cubes.writes


@pytest.mark.parametrize("choice, way", [("switch", "drawn"), ("manual", "drawn"), ("switch", "held"), ("switch", "back")])
def test_house_send_goes_on_to_its_cube_where_another_is_chosen_while_it_reads(page, case, cubes, programmes, choice, way):
    """The second Cube chosen while Send's read of the rooms is out, its
    rooms drawn, which closes and resets the panel, or still on the way, or
    the first chosen again after them: the first Cube's rooms are written to,
    each as the press asked, and where the first Cube is not the one chosen
    the message line says so with its name."""
    if choice == "manual":
        page.locator("#house-manu").click()
        page.locator("#house-temp").fill("22.5")
    else:
        press_switch(page)
    n = page.evaluate("state.rooms.filter(roomThermostat).length")
    name = cubes.name()
    cubes.holding_first = True
    page.locator(SEND).click()
    assert wait_held(page, cubes.first_held), "the press reads the rooms"
    cubes.choose_second(held=way == "held")
    if way == "back":
        choose_cube(page, FIRST)
        assert wait_until(page, f"state.roomsOf === '{FIRST}'", 5), "the first Cube's rooms shown again"
    cubes.release_first()
    cubes.wrote(n)
    assert wait_until(page, SEND_IDLE, 8), "the run is done"
    cubes.all_first()
    assert len(cubes.writes) == n, cubes.writes
    if choice == "manual":
        assert cubes.bodies == [{"mode": "manual", "temp": 22.5}] * n, cubes.bodies
    else:
        assert [(b["mode"], "temp" in b) for b in cubes.bodies] == [("auto", True)] * n, cubes.bodies
    if way != "back":
        assert says(page, f"{name}: "), page.locator("#message").text_content()
        lines = page.locator("#message").text_content().split("\n")
        assert len(lines) == n and all(line.startswith(f"{name}: ") for line in lines), lines


@pytest.mark.parametrize("why", ["differs", "fails"])
def test_house_send_says_what_it_did_not_send_to_a_cube_left(page, case, cubes, programmes, watch, why):
    """The second Cube's rooms drawn while Send's reads are out, then the
    first Cube's rooms found otherwise, a room set on holiday since, or not
    read at all: nothing is sent, and the message line says so with the first
    Cube's name."""
    press_switch(page)
    name = cubes.name()
    press_with_programmes_out(page, programmes)
    cubes.choose_second(held=False)
    if why == "differs":
        on_holiday(cubes.first, 0, "2031-04-01 12:00")
        want = page.evaluate("t('house.changed')")
    else:
        watch.expected.append(("devices=all", 503))
        cubes.failing_first = 1
        want = page.evaluate("t('house.notSent', { error: 'refused by the test' })")
    programmes.release()
    message = page.locator("#message")
    ok, got = settled(page, message.text_content, lambda g: g == f"{name}: {want}")
    assert ok, f"the message line says nothing was sent: {got!r}, written {cubes.writes}"
    assert message.is_visible()
    assert wait_until(page, SEND_IDLE, 5) and cubes.writes == [], cubes.writes


def test_house_send_keeps_the_newer_rooms_where_its_cube_is_chosen_again(page, case, cubes, programmes):
    """The second Cube chosen, its rooms not yet there, Send pressed and its
    read of the first Cube's rooms held; a room then set on holiday and the
    first Cube chosen again. Its reads are one at a time, so that the older
    answer is drawn first; the press reads once more and judges by that:
    the panel names the room and nothing is sent."""
    press_switch(page)
    cubes.choose_second()
    older = copy.deepcopy(cubes.first)
    cubes.holding_first = True
    page.locator(SEND).click()
    assert wait_held(page, cubes.first_held), "the press reads the rooms"
    name = on_holiday(cubes.first, 0, "2031-04-01 12:00")
    choose_cube(page, FIRST)
    cubes.json(cubes.first_held.pop(0), older)
    assert wait_until(page, SEND_IDLE, 8), "the reads are answered"
    assert cubes.writes == [], cubes.writes
    holiday_reads(page, name, "date", "2031-04-01 12:00")
    nothing = page.evaluate("t('house.changed')")
    result = page.locator("#house-panel .tile-result")
    ok, got = settled(page, lambda: result.inner_text() if result.count() else "", lambda g: nothing in g)
    assert ok, got


@pytest.mark.parametrize("way", ["cancel", "there and back"])
def test_house_send_with_its_panel_closed_says_its_failures(page, case, cubes, watch, way):
    """A House send whose panel is closed when its rooms are refused, by
    Cancel while it writes, or by the other Cube's rooms drawn while it still
    reads, the first chosen again after them: the message line names the
    rooms that failed, with the Cube's name."""
    watch.expected.append(("/setpoint", 409))
    page.locator("#house-auto").click()
    rooms = page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.name)")
    name = cubes.name()
    cubes.holding = True
    cubes.holding_first = way == "there and back"
    page.locator(SEND).click()
    if way == "cancel":
        cubes.wrote(1)
        page.locator("#house-panel .form-cancel").click()
    else:
        assert wait_held(page, cubes.first_held), "the press reads the rooms"
        cubes.choose_second(held=False)
        choose_cube(page, FIRST)
        assert wait_until(page, f"state.roomsOf === '{FIRST}'", 5), "the first Cube's rooms shown again"
        cubes.release_first()
    for i in range(len(rooms)):
        cubes.wrote(i + 1)
        cubes.refuse()
    assert page.locator("#house-panel").is_hidden(), "the panel stays closed"
    want = "\n".join([f"{name}: {room}: refused by the test" for room in rooms][-5:])  # the latest five stay
    message = page.locator("#message")
    ok, got = settled(page, message.text_content, lambda g: g == want)
    assert ok, f"the message line names the failures: {got!r}"
    assert message.is_visible()


# --- the data of each Cube (AP HomePage v1.1, Block 6a) --------------------


def first_box(page):
    """The first room's box in the House panel's rooms."""
    return page.locator("#house-rooms .check:not(.check-all) input").first


def test_a_cube_held_is_shown_before_its_read_is_answered(page, case, cubes):
    """The page holds every Cube's rooms: the second Cube chosen is drawn
    at once, and read all the same, since what is out of date is worked out
    by the server as it answers."""
    for room in cubes.second:
        room["name"] = "Read " + room["name"]
    cubes.holding_read = True
    choose_cube(page, SECOND)
    assert wait_until(page, f"state.roomsOf === '{SECOND}'", 5), "the second Cube's rooms drawn from what is held"
    name = page.locator("#rooms .room-name").first
    assert name.text_content().startswith(OTHER), name.text_content()
    assert wait_held(page, cubes.reads), "the second Cube's rooms read"
    cubes.release_reads()
    assert wait_until(page, "document.querySelector('#rooms .room-name').textContent.startsWith('Read ')", 5), "what the read brought"


def test_the_house_panels_ticks_and_send_are_their_cubes(page, case, cubes):
    """A room unticked and a Send under way on the first Cube's House panel:
    the second Cube's panel has every room ticked and a Send of its own to
    press; back on the first, the room is still unticked and its Send still
    under way."""
    page.locator("#house-manu").click()
    first_box(page).uncheck()
    cubes.holding = True
    page.locator(SEND).click()
    cubes.wrote(1)
    cubes.choose_second(held=False)
    page.locator("#house-manu").click()
    assert first_box(page).is_checked(), "the second Cube's room of the same number is ticked"
    assert wait_until(page, SEND_IDLE, 5), "the second Cube's Send is not under way"
    choose_cube(page, FIRST)
    assert wait_until(page, f"state.roomsOf === '{FIRST}'", 5)
    page.locator("#house-manu").click()
    assert not first_box(page).is_checked(), "the first Cube's room is as unticked"
    assert not wait_until(page, SEND_IDLE, 0.5), "the first Cube's Send is still under way"
    cubes.holding = False
    while cubes.held:
        cubes.release()
    cubes.all_first()


def test_a_tile_open_on_one_cube_is_not_the_others(page, case, cubes):
    """A room's configuration open and a write under way on the first
    Cube's tile: the second Cube's room of the same number has no
    configuration open and no button busy."""
    room = cubes.rooms()[0]
    tile(page, room, ".tile-cog").click()
    tile(page, room, ".config-tabs").wait_for()
    cubes.holding = True
    tile(page, room, ".mode-manual").click()
    cubes.wrote(1)
    assert tile(page, room, "[aria-busy=true]").count() == 1, "the first Cube's write under way"
    cubes.choose_second(held=False)
    assert tile(page, room, ".config-tabs").count() == 0, "no configuration open on the second Cube's tile"
    assert tile(page, room, "[aria-busy=true]").count() == 0, "no write under way on the second Cube's tile"
    cubes.holding = False
    cubes.release()
    cubes.all_first()


def test_a_cube_removed_while_shown_is_forgotten(page, case, cubes):
    """The second Cube removed while it is shown: the first Cube's tiles are
    drawn, and nothing is held of the second."""
    cubes.choose_second(held=False)
    api_call("DELETE", "api/v1/cubes/" + SECOND)
    cubes.removed = True
    page.evaluate("loadCubes()")
    assert wait_until(page, f"state.roomsOf === '{FIRST}' && !('{SECOND}' in state.data)", 10), \
        page.evaluate("[state.serial, state.roomsOf, Object.keys(state.data)]")
    assert tile(page, cubes.rooms()[0], ".room-name").text_content() == cubes.rooms()[0]["name"]


def test_a_failed_read_of_one_cube_leaves_the_others(page, case, cubes, watch):
    """A read of the second Cube refused: its rooms stay held and count as
    behind, and the first Cube's tiles are as they were."""
    watch.expected.append(("devices=all", 503))
    n = len(cubes.first)
    names = page.locator("#rooms .room-name").all_text_contents()
    cubes.holding_read = True
    page.evaluate(f"() => {{ loadRooms('{SECOND}').catch(() => {{}}); }}")
    assert wait_held(page, cubes.reads), "the second Cube's rooms asked for"
    cubes.refuse_route(cubes.reads.pop(0), 503)
    assert wait_until(page, f"state.data['{SECOND}'].stale", 5), "the read failed"
    held = page.evaluate(f"[roomsOfCube('{FIRST}').length, roomsOfCube('{SECOND}').length]")
    assert held == [n, n], f"both Cubes' rooms held: {held}"
    assert page.locator("#rooms .room-name").all_text_contents() == names


# A device as held of a Cube, its state and its battery.
DEVICE = """([cube, id, rf]) => { const r = roomOfCube(cube, id);
  const d = r && r.devices.find((x) => x.rf_address === rf); return d && [d.state && d.state.setpoint, d.battery]; }"""


def with_a_thermostat(cubes, n=0):
    """A room of the second Cube with a thermostat that has a setpoint, and
    that thermostat; the n-th such room."""
    room = [r for r in cubes.second if thermostats(r) and thermostats(r)[0].get("state", {}).get("setpoint") is not None][n]
    return room, thermostats(room)[0]


def read_second(page, cubes):
    """A read of the second Cube's rooms asked for and held."""
    assert wait_until(page, QUIET, 20), "no read under way"
    cubes.holding_read = True
    page.evaluate(f"() => {{ loadRooms('{SECOND}'); }}")
    assert wait_held(page, cubes.reads), "the second Cube's rooms asked for"


@pytest.mark.parametrize("held", [True, False], ids=["held", "first"])
def test_events_during_a_read_are_kept(page, case, cubes, held):
    """A state and a battery event of a Cube that come while its rooms are
    read, the answer from before them: the Cube's data have them, at its
    first read too, and beside a battery level what the answer brought."""
    room, device = with_a_thermostat(cubes)
    changed, other = with_a_thermostat(cubes, 1)
    assert wait_until(page, QUIET, 20), "no read under way"
    if not held:
        page.evaluate(f"forgetCubeData('{SECOND}')")
    read_second(page, cubes)
    cubes.event("state", {"cube_serial": SECOND, "state": with_state(other, setpoint=25.5)})
    cubes.event("battery", {"cube_serial": SECOND, "device": device["rf_address"], "summary": {"level": "low"}})
    device["state"]["setpoint"] = 19.5  # the answer's own, which no event names
    cubes.release_reads()
    assert wait_until(page, QUIET, 5), "the read done"
    assert page.evaluate(DEVICE, [SECOND, room["id"], device["rf_address"]]) == [19.5, "low"]
    assert page.evaluate(DEVICE, [SECOND, changed["id"], other["rf_address"]])[0] == 25.5


def test_a_thermostat_reported_during_the_first_read_is_read_again(page, case, cubes):
    """A state with a thermostat reported anew while a Cube's rooms are read
    for the first time, when the page does not know its rooms yet: they are
    read once more."""
    _, device = with_a_thermostat(cubes)
    assert wait_until(page, QUIET, 20), "no read under way"
    page.evaluate(f"forgetCubeData('{SECOND}')")
    read_second(page, cubes)
    cubes.event("state", {"cube_serial": SECOND, "device": device["rf_address"], "state": device, "changes": {"reported": True}})
    cubes.json(cubes.reads.pop(0), cubes.second)
    assert wait_held(page, cubes.reads), "read once more"
    cubes.release_reads()


def test_events_lost_during_a_read_leave_the_cube_behind(page, case, cubes):
    """A resync of a Cube while its rooms are read: the answer may be from
    before the events lost, so the data do not count as current until the
    read after it."""
    read_second(page, cubes)
    cubes.event("resync", {"cube_serial": SECOND})
    cubes.json(cubes.reads.pop(0), cubes.second)
    assert wait_held(page, cubes.reads), "read again"
    assert not page.evaluate(f"cubeFresh('{SECOND}')"), "behind until the second read"
    cubes.release_reads()
    assert wait_until(page, f"cubeFresh('{SECOND}')", 5)


def first_reads(page):
    """The reads of the first Cube's rooms from here on, noted as they are
    asked."""
    asked = []
    page.on("request", lambda r: asked.append(r.url) if r.url.endswith(f"/cubes/{FIRST}/rooms?devices=all") else None)
    return asked


@pytest.mark.parametrize("lost", ["resync", "stream"])
def test_another_cube_is_read_again_where_events_of_it_were_lost(page, case, cubes, lost):
    """A resync of a Cube not chosen, and a stream that resumes nothing:
    its rooms are read again and do not count as current until then; for a
    resync, the chosen Cube is not read."""
    with held_poll(page):
        assert wait_until(page, QUIET, 20), "no read under way"
        asked = first_reads(page)
        cubes.holding_read = True
        if lost == "resync":
            cubes.event("resync", {"cube_serial": SECOND})
        else:
            page.evaluate("() => { eventsLast = ''; connectEvents(); }")
        assert wait_held(page, cubes.reads, seconds=10), "the other Cube read again"
        assert not page.evaluate(f"cubeFresh('{SECOND}')"), "not current until read"
        cubes.release_reads()
        assert wait_until(page, f"cubeFresh('{SECOND}') && {QUIET}", 10)
        if lost == "resync":
            assert asked == [], "the chosen Cube is not read"


# What a part of the page takes of an event, noted in window.taken.
SPY = """() => { window.taken = [];
  const spy = (part, name) => { const f = part[name]; part[name] = (...a) => { window.taken.push([name, a[0]]); return f.apply(part, a); }; };
  spy(MassimoParts.log, "event"); spy(MassimoParts.cubes, "pairingEvent"); spy(MassimoParts.backups, "restoreEvent"); }"""


@pytest.mark.parametrize("kind", ["config", "pairing_started", "restore_done"])
def test_another_cubes_event_is_not_the_pages(page, case, cubes, kind):
    """A config, pairing_started and restore_done event of a Cube not chosen
    reach neither the log nor a panel; the chosen Cube's do."""
    page.evaluate(SPY)
    cubes.event(kind, {"kind": kind, "cube_serial": SECOND, "changed": [], "mark": "other"})
    assert page.evaluate("window.taken") == [], "nothing of another Cube's"
    cubes.event(kind, {"kind": kind, "cube_serial": FIRST, "changed": [], "mark": "own"})
    assert page.evaluate("window.taken.length") > 0, "the chosen Cube's is taken"


def test_an_event_without_a_serial_is_the_servers_by_its_kind(page, case, cubes):
    """A Cube whose serial the server does not know yet sends events without
    cube_serial: they are not the chosen Cube's, and its connected does not
    refresh the page; an event of the server's own kinds is taken."""
    assert wait_until(page, QUIET, 20), "no read under way"
    page.evaluate(SPY)
    asked = first_reads(page)
    cubes.event("connected", {"kind": "connected", "cube_serial": ""})
    assert page.evaluate("window.taken") == [], "not in the log"
    page.evaluate("() => poll()")
    assert asked == [], "no refresh"
    cubes.event("change", {"kind": "change", "cube_serial": ""})
    assert page.evaluate("window.taken.map((t) => t[0])") == ["event"], "the server's own"


def test_what_is_typed_for_another_cubes_room_outlives_a_restart(page, case, cubes):
    """A name typed for a room of the second Cube, the first chosen, and the
    server restarted: the second Cube, not greeted yet, answers no rooms,
    and the page reads the Cubes' list before them, so the text is kept."""
    # the second Cube is not connected: a room's settings and programme of it are answered with the first's
    safe_route(page, f"**/api/v1/cubes/{SECOND}/rooms/*/*",
               lambda route: cubes.json(route, api_call("GET", "api/v1/" + route.request.url.split("/api/v1/", 1)[1].replace(SECOND, FIRST))))
    with held_poll(page):
        greeted = [True]  # whether the server has the second Cube's greeting, which it lists as connected

        def listed(route):
            answer = route.fetch()
            route.fulfill(response=answer, json=[dict(c, connected=greeted[0]) if c["serial"] == SECOND else c for c in answer.json()])

        safe_route(page, "**/api/v1/cubes", listed)
        page.evaluate("loadCubes()")
        cubes.choose_second(held=False)
        room = cubes.second[2]
        open_tab(page, room, "devices")
        field = tile(page, room, "form.cfg-device input[type=text]").first
        field.fill("Typed here")
        leave_field(page)
        choose_cube(page, FIRST)
        assert wait_until(page, f"state.roomsOf === '{FIRST}' && {QUIET}", 10)

        kept, cubes.second = cubes.second, []
        greeted[0] = False
        cubes.event("resync", {"cube_serial": SECOND})
        assert wait_until(page, f"roomsOfCube('{SECOND}').length === 0 && {QUIET}", 10), "the Cube answers no rooms"
        greeted[0] = True
        cubes.second = kept
        page.evaluate(f"async () => {{ await loadCubes(); await loadRooms('{SECOND}'); }}")
        choose_cube(page, SECOND)
        assert wait_until(page, f"state.roomsOf === '{SECOND}'", 5)
        if not field.is_visible():
            open_tab(page, room, "devices")
        assert field.input_value() == "Typed here"


def test_nothing_is_read_where_the_cubes_list_fails(page, case, cubes, watch):
    """A resync of a Cube not chosen, and the one read of the Cubes' list
    that goes before its rooms fails: its rooms are not read, so that what
    is typed for them is kept, and its data count as behind."""
    watch.expected.append(("/api/v1/cubes", 503))
    with held_poll(page):
        assert wait_until(page, QUIET, 20), "no read under way"
        refused, asked = [], []

        def once(route):
            if refused:
                route.fallback()
                return
            refused.append(route)
            cubes.refuse_route(route, 503)

        safe_route(page, "**/api/v1/cubes", once)
        page.on("request", lambda r: asked.append(r.url) if r.url.endswith(f"/cubes/{SECOND}/rooms?devices=all") else None)
        cubes.event("resync", {"cube_serial": SECOND})
        assert wait_held(page, refused), "the list asked for"
        assert wait_until(page, QUIET, 10)
        frames(page)
        assert asked == [], "no rooms read without the list"
        assert not page.evaluate(f"cubeFresh('{SECOND}')"), "behind"
        page.evaluate("() => poll()")
        assert wait_until(page, f"cubeFresh('{SECOND}') && {QUIET}", 10), "the poll reads it"


def test_a_connected_of_another_cube_reads_it(page, case, cubes):
    """A connected event of a Cube not chosen reads its rooms."""
    with held_poll(page):
        assert wait_until(page, QUIET, 20), "no read under way"
        cubes.holding_read = True
        cubes.event("connected", {"kind": "connected", "cube_serial": SECOND})
        assert wait_held(page, cubes.reads), "the other Cube read"
        cubes.release_reads()


def test_a_cube_behind_is_among_the_missing(page, case, cubes):
    """readMissing reads a Cube whose data may be behind, not only one not
    read yet."""
    with held_poll(page):
        assert wait_until(page, QUIET, 20), "no read under way"
        cubes.holding_read = True
        page.evaluate(f"() => {{ markStale('{SECOND}'); readMissing(); }}")
        assert wait_held(page, cubes.reads), "read again"
        cubes.release_reads()


def test_a_read_asked_again_leaves_the_data_behind_until_it_is_in(page, case, cubes):
    """A read of a Cube asked for while one is under way, as after a change:
    the first answer does not count as current."""
    with held_poll(page):
        read_second(page, cubes)
        page.evaluate(f"() => {{ loadRooms('{SECOND}'); }}")
        cubes.json(cubes.reads.pop(0), cubes.second)
        assert wait_held(page, cubes.reads), "read again"
        assert not page.evaluate(f"cubeFresh('{SECOND}')"), "behind until the second read"
        cubes.release_reads()
        assert wait_until(page, f"cubeFresh('{SECOND}')", 5)


def test_a_stream_opened_again_ends_the_waits(page, case, cubes):
    """The waits after failed reads end as the stream opens again."""
    assert wait_until(page, QUIET, 20), "no read under way"
    # of a Cube no read takes the wait of, so that the opening alone can
    page.evaluate("() => { readFailed.set('KEQ0000999', { tries: 5, until: Date.now() + 600000 }); connectEvents(); }")
    assert wait_until(page, "state.eventsOpen && !readFailed.size", 10)


def test_a_sign_out_forgets_the_reads_waiting(page, case, cubes):
    """What signs out forgets the Cubes waiting to be read, the waits after
    failed reads and the loop that reads them."""
    assert wait_until(page, QUIET, 20), "no read under way"
    left = page.evaluate(f"""() => {{
      wanted.add('{SECOND}'); readFailed.set('{SECOND}', {{ tries: 1, until: 0 }}); turn = {{}};
      clearCubeData();
      return [wanted.size, readFailed.size, turn === null]; }}""")
    assert left == [0, 0, True]
    page.evaluate("async () => { await refresh(); }")


def test_a_failed_read_is_tried_again_after_a_wait(page, case, cubes, watch):
    """A Cube not chosen whose read failed is not read again at every poll:
    the wait doubles with each failure."""
    watch.expected.append(("devices=all", 503))
    assert wait_until(page, QUIET, 20), "no read under way"
    page.evaluate(f"forgetCubeData('{SECOND}')")
    cubes.holding_read = True
    page.evaluate("() => { readMissing(); }")
    waits = []
    for failed in (1, 2):
        assert wait_held(page, cubes.reads), "read"
        cubes.refuse_route(cubes.reads.pop(0), 503)
        assert wait_until(page, QUIET, 5)
        waits.append(page.evaluate(f"readFailed.get('{SECOND}').until - Date.now()"))
        page.evaluate("() => poll()")
        frames(page)
        assert cubes.reads == [] and page.evaluate(QUIET), "not read while it waits"
        if failed == 1:
            page.evaluate(f"() => {{ readFailed.get('{SECOND}').until = 0; readMissing(); }}")
    assert waits[1] > waits[0] * 1.5, f"longer each time: {waits}"
    cubes.release_reads()


def test_the_shown_cube_is_read_at_the_poll_where_it_is_behind(page, case, cubes, watch):
    """The read of the Cube shown after a resync fails: the next poll reads
    it again, though the stream is open."""
    watch.expected.append(("devices=all", 503))
    assert wait_until(page, QUIET, 20), "no read under way"
    cubes.failing_first = 1
    cubes.event("resync", {"cube_serial": FIRST})
    # (the refresh's read is over once the message line says that it failed)
    assert wait_until(page, f"!document.getElementById('message').classList.contains('hidden') && state.data['{FIRST}'].stale && {QUIET}", 10), \
        "the read failed"
    assert cubes.failing_first == 0, "the refused read was the refresh's"
    with held_poll(page):
        asked = first_reads(page)
        page.evaluate("() => { poll(); }")
        assert wait_until(page, f"!state.data['{FIRST}'].stale && {QUIET}", 10), "read again by the poll"
        assert len(asked) == 1, asked


def test_the_other_cubes_are_read_in_turn(page, case, cubes, after_pages):
    """The other Cubes are read after the chosen one, one after another, an
    added Cube once; a Cube a person chooses is not kept waiting."""
    third = "KEQ0000720"
    reads = {third: [], "hold": True}

    def of_third(route):
        reads[third].append(route)
        if not reads["hold"]:
            cubes.json(route, [])

    safe_route(page, f"**/api/v1/cubes/{third}/rooms?devices=all", of_third)
    safe_route(page, f"**/api/v1/cubes/{third}/devices?devices=real", lambda route: cubes.json(route, []))
    seen = []
    page.on("request", lambda r: seen.append(r.url.split("/")[-2]) if r.url.endswith("/rooms?devices=all") else None)
    reads["hold"] = False
    api_call("POST", "api/v1/cubes", {"serial": third, "address": "127.0.0.1:9", "name": "Third"})
    after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + third))
    page.evaluate("loadCubes()")
    assert wait_until(page, f"cubeFresh('{third}') && {QUIET}", 20), "the added Cube read"
    frames(page)
    # (the second Cube, which never sent an event, is no part of the stream's cursor: the server sends it a resync)
    assert seen.count(third) == 1 and seen.count(FIRST) == 0, f"the added Cube once, the chosen one not: {seen}"

    del reads[third][:]
    cubes.holding_first = True
    page.evaluate("() => { loadAllRooms(); }")
    assert wait_held(page, cubes.first_held), "the chosen Cube asked for"
    frames(page)
    cubes.holding_read = True
    assert cubes.reads == [] and reads[third] == [], "none beside the chosen one"
    reads["hold"] = True
    cubes.release_first()
    assert wait_held(page, cubes.reads), "then the second"
    frames(page)
    assert reads[third] == [], "one after another"
    choose_cube(page, third)
    assert wait_held(page, reads[third]), "a chosen Cube is read at once"
    reads["hold"] = False
    for route in reads[third]:
        cubes.json(route, [])
    cubes.release_reads()


# --- a user limited meanwhile holds no Cube's rooms (AP Apartments v1.6) ----


def limited(page):
    """The page's user limited to no apartment, as a read of who is in says."""
    stub_me(page, ["read"], scope={"apartments": []})
    assert wait_until(page, "cubeless() && !!document.querySelector('#stay-none')", 15), "limited"


def holds_nothing(page, cubes):
    held = page.evaluate("[Object.keys(state.data), state.drawn, Object.keys(state.ui), Object.keys(state.tz), !!state.events]")
    assert held == [[], None, [], [], False], f"held of the Cubes: {held}"
    said = page.evaluate("document.body.innerText")
    assert not [r["name"] for r in cubes.second + cubes.first if r["id"] != EMPTY and r["name"] in said], "no room's name stays"


def test_a_user_limited_meanwhile_holds_nothing_of_any_cube(page, case, cubes):
    """Two Cubes held, a room's configuration open on the one shown: a user
    limited meanwhile keeps neither Cube's rooms, nothing of their tiles and
    no stream of them, and reads no Cube route."""
    room = cubes.rooms()[0]
    tile(page, room, ".tile-cog").click()
    tile(page, room, ".config-tabs").wait_for()
    assert page.evaluate(f"roomsOfCube('{FIRST}').length > 0 && roomsOfCube('{SECOND}').length > 0"), "both held"
    limited(page)
    holds_nothing(page, cubes)
    asked = []
    page.on("request", lambda r: asked.append(r.url) if "/api/v1/cubes" in r.url else None)
    page.evaluate(f"async () => {{ await loadRooms('{SECOND}'); await poll(true); }}")
    frames(page)
    assert asked == [], f"no Cube route: {asked}"


def test_a_read_on_its_way_as_a_user_is_limited_is_dropped(page, case, cubes):
    """A Cube not shown is being read as the user is limited: the answer
    keeps nothing."""
    read_second(page, cubes)
    limited(page)
    with page.expect_response(f"**/api/v1/cubes/{SECOND}/rooms?devices=all"):
        cubes.release_reads()
    assert wait_until(page, QUIET, 5)
    frames(page)
    holds_nothing(page, cubes)


def test_a_cube_list_on_its_way_as_a_user_is_limited_is_dropped(page, case, cubes):
    """A poll's read of the Cubes' list answered once the user is limited:
    no Cube is listed, chosen or named."""
    assert wait_until(page, QUIET, 20), "no read under way"
    held, sent = [], []
    url = "**/api/v1/cubes"
    hold(page, url, "GET", held, sent)
    try:
        page.evaluate("() => { loadCubes(); }")
        assert wait_held(page, held), "the list asked for"
        limited(page)
        answers = [route.fetch() for route in held]
        with page.expect_response(url):
            for answer in answers:
                held.pop(0).fulfill(response=answer)
        frames(page)
        listed = page.evaluate("[state.cubes, state.serial]")
        assert listed == [[], None], f"nothing of the list is kept: {listed}"
        holds_nothing(page, cubes)
    finally:
        unhold(page, url, held)


def test_a_restore_and_a_detail_on_their_way_as_a_user_is_limited_are_dropped(page, case, cubes):
    """A Cube's restore with a device in no room, and a device's
    configuration, answered once the user is limited: no devices are asked
    for and nothing of the detail is kept."""
    assert wait_until(page, QUIET, 20), "no read under way"
    device = cubes.rooms()[0]["devices"][0]
    restore, detail, sent = [], [], []
    restores = "**/api/v1/cubes/%s/restore" % FIRST
    details = "**/api/v1/cubes/%s/devices/%s" % (FIRST, device["serial"])
    hold(page, restores, "GET", restore, sent)
    hold(page, details, "GET", detail, sent)
    try:
        page.evaluate("([sn, d]) => { deviceDetail(sn, d); }", [FIRST, device])
        show_view(page, "cube")
        assert wait_held(page, restore) and wait_held(page, detail), "both asked for"
        limited(page)
        asked = []
        page.on("request", lambda r: asked.append(r.url) if "/api/v1/cubes" in r.url else None)
        step = {"kind": "move", "what": "move", "state": "failed", "no_room": True, "device": device["rf_address"]}
        with page.expect_response(restores):
            while restore:
                restore.pop(0).fulfill(status=200, content_type="application/json",
                                       body=json.dumps({"id": "r1", "state": "done", "steps": [step]}))
        with page.expect_response(details):
            detail.pop(0).fulfill(status=200, content_type="application/json", body="{}")
        frames(page)
        assert asked == [], f"no Cube route: {asked}"
        assert page.evaluate("Object.keys(state.details)") == [], "no detail is kept"
    finally:
        unhold(page, restores, restore)
        unhold(page, details, detail)
