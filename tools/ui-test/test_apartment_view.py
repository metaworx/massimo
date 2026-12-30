# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The apartment's view in the page (AP Apartments v1.4, Block 7c): the
Cube choice lists the apartments after the Cubes, for a holder of the
capability apartments alone; choosing one shows its rooms as tiles, the
one tile of a Cube's view, each kept by its room's uid (the Cubes' room
numbers repeat) and written to the apartment's own paths (room setpoint by
room uid, a device's lock by its uid, configuration and programme by room
uid); what has no route there is not offered (Delete, Wake up, Repair…,
the device rows' batteries, repairs and lives, the Devices, Room and Copy
tabs, the devices without a room); its stream is the apartment's own,
open beside the stream of all Cubes (of which the header's Cube serves
the log, a pairing, the notifications and the Cube-level events, and whose
room events change no tile of an apartment), each dropping the
events of a view no longer shown; the apartment's events find the tile by
their Cube and room, and a resync reads the rooms; the poll reads the
rooms with the stream open; a reload restores the choice and its name; an
apartment that is gone leaves the view for a Cube; a form drawn in one
view opens in that view; a room's requests go to the apartment it was
read through.

The set's Cube is the real one, its rooms put into an apartment as
test_apartments.py does. A second Cube is a stub: the apartment's rooms
read carries one room more with another Cube's keyed part, the number of a
real room and the writes to it answered by the test, nothing of it reaches
a Cube."""
import copy
import json
from datetime import datetime, timedelta, timezone
from urllib.parse import parse_qsl, urlsplit

import pytest

from conftest import CUBE, api_call
from helpers import (show_toast, toast_cards, own_page, TOAST, close_toasts, make_apartment, pause_clock, expert, log_event, OPERATOR_PASSWORD, sign_in, sign_out_asked, answered, apartment_item, apartment_tile, apartment_with_rooms, choose_apartment, choose_cube, choose_dots, config_tab, cube_item, frames,
                     held_poll, hold, unhold, held_stream, in_tile, first_thermostat_room, named_buttons, open_by_key, page_text, safe_route, scroll_width, sent_requests, settled,
                     show_view, stub_me, undo, wait_held, wait_log_live, wait_until, LEAVING_DIALOG)

JSON = "application/json"
SECOND_PART = "5ec0d0000002"
LOFT = "01a9b000-0000-7000-8000-0000000000f1"
LOFT_DEVICES = "01a9b000-0000-7000-8000-0000000d00%02d"


def second_room(rooms, like):
    """A room of a second Cube for the apartment's read: a copy of the room
    the server gave as its entry number like (so that the room number
    repeats), under another uid, its devices under uids and radio addresses
    of their own, carrying the second Cube's keyed part."""
    room = copy.deepcopy(next(r for r in rooms if r["id"] == like))
    room.update(name="Loft", room_uid=LOFT, cube=SECOND_PART)
    for n, d in enumerate(room["devices"]):
        d["rf_address"] = "ee%04x" % (n + 1)
        d["serial"] = "LEQ%07d" % (n + 1)
        if not d.get("virtual"):
            d["uid"] = LOFT_DEVICES % n
        d["cube"] = SECOND_PART
    return room


class View:
    """An apartment's view of the page: the apartment holding the real Cube's rooms, the apartment's read with a second Cube's room added,
    and every write to that room, its configuration and programme and the lock of its devices answered, each recorded as (method, path)."""

    def __init__(self, page, case, after_pages):
        self.page = page
        self.key, self.uid, self.real = apartment_with_rooms(case, after_pages)
        self.like = next(r["id"] for r in self.real if any(d["type"] in ("radiator_thermostat", "wall_thermostat") for d in r["devices"]))
        self.config = api_call("GET", f"api/v1/cubes/{CUBE}/rooms/{self.like}/config")
        self.program = api_call("GET", f"api/v1/cubes/{CUBE}/rooms/{self.like}/program")
        self.sent = []
        self.reads = 0
        base = f"**/api/v1/apartments/{self.uid}"
        safe_route(page, base + "/rooms?devices=all", self._rooms)
        safe_route(page, base + f"/rooms/{LOFT}/*", self._room)
        safe_route(page, base + "/devices/*/*", self._device)

    def _rooms(self, route):
        self.reads += 1
        rooms = route.fetch().json()
        route.fulfill(status=200, content_type=JSON, body=json.dumps(rooms + [second_room(rooms, self.like)]))

    def _room(self, route):
        r = route.request
        what = r.url.rsplit("/", 1)[1]
        self.sent.append((r.method, f"rooms/{LOFT}/{what}", r.post_data_json if r.method == "PUT" else None))
        if r.method == "GET":
            body = self.config if what == "config" else self.program
        else:
            body = {"ok": True} if what == "config" else {}
        route.fulfill(status=200, content_type=JSON, body=json.dumps(body))

    def _device(self, route):
        r = route.request
        parts = r.url.split("/api/v1/apartments/")[1].split("/")
        if not parts[2].startswith("01a9b000"):
            route.fallback()  # a real device's, which the server answers
            return
        self.sent.append((r.method, "devices/%s/%s" % (parts[2], parts[3]), r.post_data_json))
        route.fulfill(status=200, content_type=JSON, body="{}")

    def open(self):
        """The apartment chosen, its tiles drawn."""
        choose_apartment(self.page, self.uid)
        apartment_tile(self.page, LOFT).wait_for()
        return apartment_tile(self.page, LOFT)

    def last_put(self, path):
        """The body of the last PUT to the path: the page may have read the path again since, which is the last request then."""
        return [body for m, p, body in self.sent if (m, p) == ("PUT", path)][-1]

    def wait(self, method, path, seconds=5):
        """Waits until the request (method, the path after the apartment's) was recorded."""
        assert _poll(self.page, lambda: any((m, p) == (method, path) for m, p, _ in self.sent), seconds), \
            f"{method} {path} was sent; sent so far: {[(m, p) for m, p, _ in self.sent]}"


def test_the_choice_lists_apartments_for_a_holder_of_apartments(page, case, after_pages):
    """The choice lists the apartments after the Cubes, under a group of
    their own, each with the house and its name and its key under it; the
    apartment chosen is what the closed choice shows; a user without the
    capability apartments is offered none."""
    key, uid, _ = apartment_with_rooms(case, after_pages)
    item = apartment_item(page, uid)
    assert item.count() == 0, "the choice has not read the apartments yet: the poll does not"
    page.locator("#cube-menu summary").click()  # the choice reads them as it opens
    item.wait_for(state="attached")
    order = page.evaluate("""() => [...document.querySelectorAll('#cube-menu .menu-items > *')].map((e) =>
      e.classList.contains('menu-group') ? 'group:' + e.textContent : e.dataset.value || e.tagName)""")
    group = f"group:{page_text(page, 'header.apartments')}"
    assert group in order, f"the group of the apartments: {order}"
    cubes = [v for v in order[:order.index(group)] if not v.startswith("group:")]
    assert CUBE in cubes, f"the Cubes first: {order}"
    assert f"apt:{uid}" in order[order.index(group):], f"the apartment after the Cubes: {order}"
    assert item.inner_text().splitlines()[0] == "Casa" and key in item.inner_text(), "its name, its key under it"
    item.click()
    assert wait_until(page, f"state.apt && state.apt.uid === '{uid}' && state.apt.name === 'Casa'", 5), "chosen"
    assert page.locator("#cube-choice .picker-label").inner_text() == "Casa", "the closed choice shows the apartment"
    assert page.locator("#cube-choice").get_attribute("aria-label") == page_text(page, "header.apartmentChoice", name="Casa"), "named for a screen reader"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    named_buttons(page, "the Cube choice with an apartment")
    choose_cube(page, CUBE)
    assert wait_until(page, "state.apt === null && state.roomsOf === state.serial", 5), "a Cube chosen again"
    # without the capability the choice lists none and asks for none: the server refuses a viewer the list (403, a line in the console), which the page never asks for
    asked = sent_requests(page, "GET", "**/api/v1/apartments")
    try:
        stub_me(page, ["read"])
        assert wait_until(page, "document.body.classList.contains('no-apartments')", 5), "without apartments"
        page.evaluate("MassimoParts.header.loadApartments()")
        assert wait_until(page, "document.querySelectorAll(\"#cube-menu .menu-items button[data-value^='apt:']\").length === 0 && "
                                "![...document.querySelectorAll('#cube-menu .menu-group')].some((g) => g.textContent === %s)" % json.dumps(page_text(page, "header.apartments")),
                          5), "no apartment is listed"
        assert not asked, f"a user without apartments does not ask for the list: {[r.url for r in asked]}"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_the_choice_is_used_by_keyboard(page, case, after_pages):
    """ArrowDown on the closed choice opens it with the focus on the Cube
    chosen, the arrow keys move down to the apartment, Enter chooses it."""
    _, uid, _ = apartment_with_rooms(case, after_pages)
    page.evaluate("MassimoParts.header.loadApartments()")
    apartment_item(page, uid).wait_for(state="attached")
    open_by_key(page, "#cube-menu", "ArrowDown", f"#cube-menu .menu-items button[data-value='{CUBE}']")
    for _ in range(30):
        at = page.evaluate("document.activeElement.dataset.value")
        if at == "apt:" + uid:
            break
        page.keyboard.press("ArrowDown")
        assert wait_until(page, f"document.activeElement.dataset.value !== {json.dumps(at)}", 5), f"the focus moves on from {at}"
    assert page.evaluate("document.activeElement.dataset.value") == "apt:" + uid, "the arrow keys reach the apartment"
    page.keyboard.press("Enter")
    assert wait_until(page, f"state.apt && state.apt.uid === '{uid}' && state.roomsOf === 'apt:{uid}' && state.rooms.length > 0", 10), "Enter chooses it"
    assert page.evaluate("document.querySelector('#cube-menu').open") is False, "the choice closes"


def test_an_apartment_shows_a_tile_per_room_by_its_uid(page, case, after_pages):
    """The apartment's rooms are the tiles of a Cube's view, kept by the
    room's uid: the real Cube's rooms and the second Cube's room, which
    has the number of a real room, each its own tile; the House tile
    follows; what has no route is not offered; a Cube's view still offers
    it."""
    view = View(page, case, after_pages)
    loft = view.open()
    uids = page.evaluate("[...document.querySelectorAll('#rooms .room')].map((t) => t.dataset.id)")
    assert sorted(uids) == sorted([r["room_uid"] for r in view.real] + [LOFT]), f"a tile per room, by its uid: {uids}"
    same = page.evaluate("state.rooms.filter((r) => r.id === %d).map((r) => r.cube || '-')" % view.like)
    assert len(same) == 2 and SECOND_PART in same, f"two rooms of the number {view.like}, one of each Cube: {same}"
    assert page.evaluate("state.rooms.every((r) => !!r.cube)"), "every room carries its Cube's part"
    assert page.locator("#house").is_visible(), "the House tile"
    assert page.locator("#house .house-name").inner_text() == "Casa", "which names the apartment"
    assert page.locator("#unlisted").is_hidden(), "no devices without a room"
    assert loft.locator(".room-name").inner_text() == "Loft", "the second Cube's room by its name"
    # the ⋯ menu offers what the apartment's routes serve
    for tile in (loft, apartment_tile(page, view.real[0]["room_uid"])):
        tile.locator("details.dots > summary").first.click()
        assert tile.locator(".menu-boost").count() == 1 and tile.locator(".menu-lock").count() == 1, "Boost, Lock"
        for gone in (".menu-delete", ".menu-wakeup", ".menu-repair"):
            assert tile.locator(gone).count() == 0, f"{gone} is not offered"
        tile.locator("details.dots > summary").first.click()
    # its device list: Lock or Unlock beside nothing of the Cube's own
    loft.locator(".room-name-btn").click()
    loft.locator(".device").first.wait_for()
    assert loft.locator(".device-lock").count() >= 1, "a thermostat's Lock"
    for gone in (".device-batteries", ".repair-open", ".life-replace-open", ".life-restore-open", ".life-history-open"):
        assert loft.locator(gone).count() == 0, f"{gone} is not offered in a device row"
    assert loft.locator(".vwt-settings").count() == 0, "no virtual thermostat's settings"
    loft.locator(".room-name-btn").click()
    # the configuration has the temperatures and the programme
    loft.locator(".tile-cog").click()
    loft.locator(".config-body").wait_for()
    tabs = loft.locator(".config-tabs [role=tab]").evaluate_all("(e) => e.map((x) => x.dataset.tab)")
    assert tabs == ["temps", "program"], f"the tabs of an apartment's room: {tabs}"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    named_buttons(page, "an apartment's tiles")
    loft.locator(".config-tabs .close").click()
    # a Cube's view has them all again
    choose_cube(page, CUBE)
    assert wait_until(page, "state.apt === null && state.roomsOf === state.serial && state.rooms.every((r) => !r.cube)", 10), "the Cube's rooms"
    tile = page.locator("#rooms .room").first
    tile.locator("details.dots > summary").first.click()
    assert tile.locator(".menu-repair").count() == 1, "a Cube's tile offers Repair…"
    tile.locator("details.dots > summary").first.click()


def test_the_writes_go_to_the_apartments_paths(page, case, after_pages):
    """A tile's setpoint goes to …/apartments/{id}/rooms/{room_uid}/setpoint,
    a lock to …/devices/{uid}/lock of each thermostat, the configuration and
    the programme to …/rooms/{room_uid}/config and …/program, and the
    configuration and programme are read from there; the real room's too."""
    view = View(page, case, after_pages)
    loft = view.open()
    loft.locator(".mode-auto").click()
    view.wait("PUT", f"rooms/{LOFT}/setpoint")
    assert view.last_put(f"rooms/{LOFT}/setpoint") == {"mode": "auto"}, f"AUTO: {view.sent}"
    assert loft.locator(".tile-result").inner_text(), "the tile says how it went"
    # a lock of the room: its thermostats, by their uids
    thermostats = [d["uid"] for d in loft_devices(page) if d["type"] in ("radiator_thermostat", "wall_thermostat")]
    choose_dots(loft, ".menu-lock")
    for uid in thermostats:
        view.wait("PUT", f"devices/{uid}/lock")
    assert [s[2] for s in view.sent if s[1].startswith("devices/")] == [{"locked": True}] * len(thermostats), "locked, each by its uid"
    # the configuration: read from the apartment's path, sent to it
    loft.locator(".tile-cog").click()
    loft.locator(".config-body").wait_for()
    view.wait("GET", f"rooms/{LOFT}/config")
    view.wait("GET", f"rooms/{LOFT}/program")
    loft.locator(".config-tabs [role=tab][data-tab=temps]").click()
    field = loft.locator(f"#cfg-{LOFT}-comfort_temp")
    field.wait_for()
    field.fill("22.5")
    loft.locator(".config-body button[type=submit]").click()
    view.wait("PUT", f"rooms/{LOFT}/config")
    assert view.last_put(f"rooms/{LOFT}/config") == {"comfort_temp": 22.5}, f"the temperature sent: {view.sent}"
    loft.locator(".config-tabs [role=tab][data-tab=program]").click()
    time_input = loft.locator(".prog-point input[type=time]").first
    time_input.wait_for()
    time_input.focus()
    page.keyboard.type("0115A")
    loft.locator(".config-body button[type=submit]").click()
    view.wait("PUT", f"rooms/{LOFT}/program")
    assert next(iter(view.last_put(f"rooms/{LOFT}/program").values()))[0]["until"] == "01:15", f"the programme sent: {view.sent}"
    loft.locator(".config-tabs .close").click()
    # a real room's configuration is the server's, read by its uid
    real = view.real[0]["room_uid"]
    reads = sent_requests(page, "GET", f"**/api/v1/apartments/{view.uid}/rooms/{real}/config")
    tile = apartment_tile(page, real)
    tile.locator(".tile-cog").click()
    tile.locator(".config-body form").first.wait_for(state="visible")
    assert len(reads) == 1, "the real room's configuration read from the apartment"
    assert tile.locator(".config-body .tile-result.bad").count() == 0, "and read"
    tile.locator(".config-tabs .close").click()


def loft_devices(page):
    """The devices of the second Cube's room, as the page has them."""
    return page.evaluate(f"state.rooms.find((r) => r.room_uid === '{LOFT}').devices")


def _poll(page, ok, seconds):
    """Whether ok() holds within seconds (scaled), the page's loop running (settled)."""
    came, _ = settled(page, ok, bool, seconds)
    return came


def test_the_stream_and_the_poll_are_the_apartments(page, case, after_pages, watch):
    """The page asks for the apartment's ticket and opens its …/events
    beside the stream of all Cubes, which stays open; an event of the apartment's
    carrying the second Cube's part changes its room alone, though a real
    room has the same number; a resync reads the rooms; the poll reads the
    rooms with the stream open (the page's own poll held while they are
    counted)."""
    view = View(page, case, after_pages)
    tickets = sent_requests(page, "POST", f"**/api/v1/apartments/{view.uid}/events/ticket")
    view.open()
    assert wait_until(page, "state.aptEventsOpen && state.eventsOpen", 10), "both streams are open"
    assert len(tickets) >= 1, "the apartment's ticket asked for"
    assert any(f"/api/v1/apartments/{view.uid}/events?" in u and "ticket=" in u and "devices=all" in u for u in watch.streams), f"its stream opened: {watch.streams}"
    assert page.evaluate("state.aptEvents.url").split("?")[0].endswith(f"/api/v1/apartments/{view.uid}/events"), "the apartment's stream is the page's"
    assert page.evaluate("state.events.url").split("?")[0].endswith("/api/v1/events"), "the stream of all Cubes stays open beside it"
    # the page's own poll and the server's events are held, so that neither a poll's read of Loft (which resets its setpoint) nor an event
    # makes or changes what is checked; the events the test dispatches go through
    with held_poll(page), held_stream(page):
        answered(page)
        # an event of the second Cube changes its room alone
        like = view.like
        before = page.evaluate("state.rooms.filter((r) => r.id === %d).map((r) => [r.cube, r.devices[0].state.setpoint])" % like)
        first = loft_devices(page)[0]
        page.evaluate("""([loft, cube]) => {
          const r = state.rooms.find((x) => x.room_uid === loft);
          const d = JSON.parse(JSON.stringify(r.devices[0]));
          d.state = Object.assign({}, d.state, { setpoint: 25.5 });
          state.aptEvents.dispatchEvent(new MessageEvent("state", { data: JSON.stringify({
            kind: "state", device: d.rf_address, state: d, cube, time: new Date().toISOString() }) }));
        }""", [LOFT, SECOND_PART])
        assert wait_until(page, f"state.rooms.find((r) => r.room_uid === '{LOFT}').devices[0].state.setpoint === 25.5", 5), "the second Cube's room took it"
        after = page.evaluate("state.rooms.filter((r) => r.id === %d).map((r) => [r.cube, r.devices[0].state.setpoint])" % like)
        mine = [a for a in after if a[0] != SECOND_PART]
        assert mine == [b for b in before if b[0] != SECOND_PART], f"the other Cube's room of the same number is as it was: {before} -> {after}"
        assert page.evaluate(f"state.rooms.find((r) => r.room_uid === '{LOFT}').devices[0].uid") == first["uid"], "the device kept its uid"
        # the same device of a real room's Cube is not found by the second's part
        page.evaluate("""([rf, view, cube]) => { updateDevice({ rf_address: rf, type: "radiator_thermostat", room_id: 99, state: {} }, view, cube); }""",
                      [first["rf_address"], "apt:" + view.uid, "0000000000aa"])
        assert page.evaluate(f"state.rooms.find((r) => r.room_uid === '{LOFT}').devices[0].state.setpoint") == 25.5, "an event of a Cube that holds no such room changes nothing"
        # the rooms' reads are counted with the page's own poll held, so that its timer makes none of them
        answered(page)
        n = view.reads
        page.evaluate("""(cube) => state.aptEvents.dispatchEvent(new MessageEvent("resync", { data: JSON.stringify({ kind: "resync", cube }) }))""", SECOND_PART)
        assert _poll(page, lambda: view.reads > n, 5), "a resync reads the apartment's rooms"
        answered(page)
        n = view.reads
        assert page.evaluate("state.aptEventsOpen"), "the apartment's stream is open"
        page.evaluate("() => { poll(false); }")
        assert _poll(page, lambda: view.reads > n, 5), "the poll reads the apartment's rooms though the stream is open"
        answered(page)
    assert page.evaluate("state.rooms.length") == len(view.real) + 1, "the tiles stay"


SPY = """() => {
  const calls = { rooms: 0, device: 0, battery: 0, lines: [] };
  window.__spy = { calls, loadRooms, updateDevice, updateBattery, event: MassimoParts.log.event };
  window.loadRooms = function () { calls.rooms++; return window.__spy.loadRooms.apply(this, arguments); };
  window.updateDevice = function () { calls.device++; return window.__spy.updateDevice.apply(this, arguments); };
  window.updateBattery = function () { calls.battery++; return window.__spy.updateBattery.apply(this, arguments); };
  MassimoParts.log.event = function (d) { calls.lines.push(d.kind); return window.__spy.event.apply(this, arguments); };
}"""
UNSPY = """() => {
  const s = window.__spy;
  window.loadRooms = s.loadRooms; window.updateDevice = s.updateDevice; window.updateBattery = s.updateBattery; MassimoParts.log.event = s.event;
}"""
SEND = """([stream, kind, data]) => {
  const es = stream === "cube" ? state.events : stream === "apt" ? state.aptEvents : window.__old;
  es.dispatchEvent(new MessageEvent(kind, { data: JSON.stringify(Object.assign({ kind }, data)) }));
  return JSON.parse(JSON.stringify(window.__spy.calls));
}"""


def real_device(page):
    """A device of a real room, as the page has it: its radio address and entry."""
    return page.evaluate(f"""(() => {{ const r = state.rooms.find((x) => x.room_uid !== '{LOFT}' && x.devices.length);
      const d = JSON.parse(JSON.stringify(r.devices[0])); d.state = Object.assign({{}}, d.state, {{ setpoint: 29.5 }}); return d; }})()""")


def test_the_cube_stream_serves_the_cube_while_an_apartment_is_shown(page, case, after_pages, watch):
    """The stream of all Cubes goes on beside the apartment's: a notification
    shows a toast, a live line of the header's Cube goes to the log, its
    pairing events are followed; its room and device events change what is
    held of the Cube, never the apartment's tiles (which take theirs from
    the apartment's stream alone), and nothing of the apartment's stream
    reaches the log."""
    view = View(page, case, after_pages)
    view.open()
    assert wait_until(page, "state.aptEventsOpen && state.eventsOpen", 10), "both streams are open"
    wait_log_live(page)
    page.evaluate(SPY)
    try:
        # the poll and the server's own events are held: neither a poll's room read nor a server line is counted with the dispatched ones
        with held_poll(page), held_stream(page):
            dev = real_device(page)
            # a room's event of the header's Cube: its line for the log and what is held of the Cube, nothing of the apartment's tiles
            tiles, n = page.evaluate("JSON.stringify(state.rooms)"), view.reads
            calls = page.evaluate(SEND, ["cube", "state", {"device": dev["rf_address"], "state": dev, "time": "2026-12-17T10:00:00Z"}])
            assert calls["lines"] == ["state"], f"the live line goes to the log: {calls}"
            assert page.evaluate("""(rf) => roomsOfCube(state.serial).flatMap((r) => r.devices).find((d) => d.rf_address === rf).state.setpoint""",
                                 dev["rf_address"]) == 29.5, "what is held of the Cube takes it"
            for kind, data in (("metadata", {}), ("battery", {"device": dev["rf_address"], "battery": "low"}), ("config", {"device": dev["rf_address"], "state": dev,
                               "changed": ["temps"]}), ("device_forgotten", {}), ("unconfirmed", {}), ("mismatch", {}), ("clock", {})):
                page.evaluate(SEND, ["cube", kind, data])
                assert page.evaluate("JSON.stringify(state.rooms)") == tiles, f"{kind} of the header's Cube changes no tile of the apartment"
            assert view.reads == n, "and none reads the apartment"
            # the Cube's own: a notification's toast, a pairing followed
            pairing = sent_requests(page, "GET", f"**/api/v1/cubes/{CUBE}/pairing")
            page.evaluate(SEND, ["cube", "pairing_started", {}])
            assert wait_held(page, pairing), "the Cube's pairing is followed while an apartment is shown"
            n = {"kind": "window_open", "cube": CUBE, "device": "0a0102", "serial": "MEQ0000001", "device_name": "Window", "room": 3, "room_name": "Bath",
                 "values": {"minutes": 30}, "time": "2026-12-17T06:42:00Z", "url": "/"}
            page.evaluate(SEND, ["cube", "notification", {"notification": n}])
            page.locator(TOAST).first.wait_for(state="visible")
            close_toasts(page)
            # the apartment's own event changes its tile and is no line of the log
            cube = page.evaluate(f"state.rooms.find((r) => r.room_uid !== '{LOFT}').cube")
            lines, devices = page.evaluate("[window.__spy.calls.lines.length, window.__spy.calls.device]")
            calls = page.evaluate(SEND, ["apt", "state", {"device": dev["rf_address"], "state": dev, "cube": cube, "time": "2026-12-17T10:00:01Z"}])
            assert calls["device"] == devices + 1 and len(calls["lines"]) == lines, f"the apartment's event updates a device, and is no log line: {calls}"
    finally:
        page.evaluate(UNSPY)


def test_an_event_of_the_view_left_is_dropped(page, case, after_pages):
    """The apartment's stream, still handing an event in the moment of the
    switch to the Cube, changes nothing: its event is dropped and no line of
    it reaches the log; back in the apartment, a room event of the Cube
    changes no tile of the apartment's."""
    view = View(page, case, after_pages)
    view.open()
    assert wait_until(page, "state.aptEventsOpen && state.eventsOpen", 10), "both streams are open"
    wait_log_live(page)
    page.evaluate(SPY)
    try:
        with held_poll(page), held_stream(page):
            dev = real_device(page)
            page.evaluate("() => { window.__old = state.aptEvents; }")
            # the switch and an event of the old stream at once (it is closed by the choice's first step)
            calls = page.evaluate("""([dev, cube]) => {
              selectCube(state.serial);
              window.__old.dispatchEvent(new MessageEvent("state", { data: JSON.stringify({ kind: "state", device: dev.rf_address, state: dev, changes: { reported: true }, cube }) }));
              return JSON.parse(JSON.stringify(window.__spy.calls));
            }""", [dev, SECOND_PART])
            assert calls["device"] == 0, f"no event of the stream left changes a device: {calls}"
            assert calls["lines"] == [], f"and none reaches the log: {calls}"
            assert wait_until(page, "state.apt === null && state.roomsOf === state.serial && state.eventsOpen", 10), "the Cube's view"
            # the counters start anew (the switch's own refresh may have met some)
            page.evaluate("() => { const c = window.__spy.calls; c.device = 0; c.rooms = 0; c.battery = 0; c.lines.length = 0; }")
            calls = page.evaluate(SEND, ["cube", "state", {"device": dev["rf_address"], "state": dev, "changes": {"reported": True}}])
            assert calls["device"] == 1 and calls["rooms"] >= 1, f"the Cube's view takes its room event: {calls}"
            choose_apartment(page, view.uid)
            tiles = page.evaluate("JSON.stringify(state.rooms)")
            page.evaluate(SEND, ["cube", "state", {"device": dev["rf_address"], "state": dev, "changes": {"reported": True}}])
            assert page.evaluate("JSON.stringify(state.rooms)") == tiles, "no tile of the apartment takes the Cube's event"
    finally:
        page.evaluate(UNSPY)


def test_the_log_names_the_devices_of_its_cube_not_the_apartments(page, case, after_pages):
    """With an apartment shown the log's device choice lists the devices of
    the Cube the log follows (read for it), not those of the apartment's
    rooms, which another Cube's rooms bring."""
    view = View(page, case, after_pages)
    show_view(page, "log")
    page.locator("#log-device").wait_for()
    cube_view = page.evaluate("[...document.querySelectorAll('#log-device option')].map((o) => o.value).sort()")
    assert len(cube_view) > 1, f"the Cube's devices are listed: {cube_view}"
    choose_apartment(page, view.uid)
    assert wait_until(page, "state.roomsOf === 'apt:' + state.apt.uid", 5), "the apartment's rooms are the page's"
    assert wait_until(page, "[...document.querySelectorAll('#log-device option')].map((o) => o.value).sort().join() === %s" % json.dumps(",".join(cube_view)), 10), \
        f"the Cube's devices: {page.evaluate('[...document.querySelectorAll(' + chr(34) + '#log-device option' + chr(34) + ')].map((o) => o.value)')} not {cube_view}"
    assert not any(v.startswith("LEQ") for v in page.evaluate("[...document.querySelectorAll('#log-device option')].map((o) => o.value)")), "none of the second Cube's"


def test_a_reload_in_an_apartment_without_the_stream_still_names_the_cubes_devices(page, case, after_pages, watch):
    """A reload in an apartment with the Cubes' stream refused a ticket:
    nothing reads the header's Cube behind the apartment, so the log reads
    it for its device choice."""
    view = View(page, case, after_pages)
    options = "[...document.querySelectorAll('#log-device option')].map((o) => o.value).sort()"
    show_view(page, "log")
    page.locator("#log-device").wait_for()
    cube_view = page.evaluate(options)
    assert len(cube_view) > 1, f"the Cube's devices are listed: {cube_view}"
    choose_apartment(page, view.uid)
    watch.expected.append(("/api/v1/events/ticket", 500))
    refused = safe_route(page, "**/api/v1/events/ticket", lambda route: route.fulfill(status=500, content_type="application/json", body='{"error": "refused"}'))
    try:
        page.reload()
        assert wait_until(page, "!!state.apt && state.roomsOf === 'apt:' + state.apt.uid", 10), "the apartment again"
        show_view(page, "log")
        assert wait_until(page, "%s.join() === %s" % (options, json.dumps(",".join(cube_view))), 10), \
            f"the Cube's devices: {page.evaluate(options)} not {cube_view}"
        assert not page.evaluate("state.eventsOpen"), "no stream of the Cubes"
    finally:
        page.unroute("**/api/v1/events/ticket", refused)


def test_a_room_is_routed_by_the_apartment_it_was_read_through(page, case, after_pages):
    """A room and its devices carry the apartment they were read through,
    and their paths are that apartment's, whatever the page has chosen
    when they are used."""
    view = View(page, case, after_pages)
    view.open()
    bare = page.evaluate("state.rooms.filter((r) => r.apt !== %s || r.devices.some((d) => d.apt !== %s)).map((r) => [r.name, r.apt, r.devices.map((d) => d.apt)])"
                         % ((json.dumps(view.uid),) * 2))
    assert not bare, f"each room and device carries its apartment: {bare}"
    paths = page.evaluate("""(loft) => {
      const room = state.rooms.find((r) => r.room_uid === loft);
      const route = MassimoParts.rooms.route;
      const other = { ...room, apt: "someone-else", devices: room.devices.map((d) => ({ ...d, apt: "someone-else" })) };
      return [route.roomRoute(room), route.deviceRoute(room.cubeSerial, room.devices[0]), route.roomRoute(other), route.deviceRoute(other.cubeSerial, other.devices[0])];
    }""", LOFT)
    assert paths[0] == f"api/v1/apartments/{view.uid}/rooms/{LOFT}", f"the room's path: {paths}"
    assert paths[1].startswith(f"api/v1/apartments/{view.uid}/devices/"), f"the device's path: {paths}"
    assert paths[2] == f"api/v1/apartments/someone-else/rooms/{LOFT}" and paths[3].startswith("api/v1/apartments/someone-else/devices/"), \
        f"a room read through another apartment goes to that one, whichever is chosen ({view.uid}): {paths}"


def other_cube(page, after_pages, like_room):
    """A second Cube, which is no Cube that is reached: its rooms read is a stub with a room of the number of like_room."""
    from helpers import safe_route as route
    undo("the Cube " + OTHER, lambda: api_call("DELETE", "api/v1/cubes/" + OTHER))
    after_pages(lambda: undo("the Cube " + OTHER, lambda: api_call("DELETE", "api/v1/cubes/" + OTHER)))
    api_call("POST", "api/v1/cubes", {"serial": OTHER, "address": "127.0.0.1:9", "name": "Other"})
    route(page, f"**/api/v1/cubes/{OTHER}/rooms?devices=all", lambda r: r.fulfill(status=200, content_type=JSON, body=json.dumps(
        [{"id": like_room["id"], "name": "Elsewhere", "room_uid": "01a9b000-0000-7000-8000-0000000000e1", "ready": True, "devices": []}])))
    route(page, f"**/api/v1/cubes/{OTHER}/devices?devices=real", lambda r: r.fulfill(status=200, content_type=JSON, body="[]"))
    page.evaluate("loadCubes()")
    cube_item(page, OTHER).wait_for(state="attached")


OTHER = "KEQ0000800"


def unsaved_form(page, tile_sel):
    """A temperature typed into a tile's configuration and left: unsaved."""
    form = config_tab(page.locator(tile_sel), "temps")
    field = form.locator("input[name=comfort_temp]").first
    stored = field.input_value()
    field.fill("23.5" if stored != "23.5" else "22.5")
    page.locator(tile_sel + " .temp-block").first.click()
    assert wait_until(page, "MassimoParts.leaving.changes()", 5), "the form is listed as changed"
    return field


def open_by_dialog(page):
    """The page's leaving dialog (a sign-out asks first) and its first form's button, which opens the form."""
    page.evaluate("() => { MassimoParts.leaving.signOut(); }")
    assert wait_until(page, "!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG), 5), "the dialog lists the form"
    page.locator(LEAVING_DIALOG + " .dialog-form").first.click()


def test_a_forms_disk_opens_it_in_the_view_it_was_drawn_in(page, case, after_pages):
    """A form unsaved on Cube A's tile, with Cube B shown now (whose room
    has the same number), opens on Cube A again, and the choice stored is
    Cube A; an apartment's form opens with that apartment chosen again,
    and the choice stored is the apartment, never "apt:…" as a Cube."""
    room = first_thermostat_room(page)
    other_cube(page, after_pages, room)
    unsaved_form(page, in_tile(room))
    choose_cube(page, OTHER)
    assert wait_until(page, f"state.serial === '{OTHER}' && state.roomsOf === '{OTHER}'", 10), "Cube B is shown"
    open_by_dialog(page)
    assert wait_until(page, f"state.serial === '{CUBE}' && state.roomsOf === '{CUBE}' && state.apt === null", 10), "Cube A is shown again"
    assert page.evaluate("localStorage.getItem('massimo.serial')") == CUBE, "and is the choice stored"
    sel = json.dumps(in_tile(room, ".config-body form input[name=comfort_temp]"))
    assert wait_until(page, "document.activeElement === document.querySelector(%s)" % sel, 10), "its form is open, the focus in it"
    page.locator(in_tile(room, ".config-body form .form-reset")).click()
    # an apartment's form, from the Cube's view
    view = View(page, case, after_pages)
    view.open()
    tile = in_tile({"id": view.real[0]["room_uid"]})
    field = unsaved_form(page, tile)
    assert field.input_value()
    choose_cube(page, CUBE)
    assert wait_until(page, "state.apt === null && state.roomsOf === state.serial", 10), "the Cube's view"
    open_by_dialog(page)
    assert wait_until(page, f"state.apt && state.apt.uid === '{view.uid}' && state.roomsOf === 'apt:{view.uid}'", 10), "the apartment chosen again"
    assert page.evaluate("localStorage.getItem('massimo.serial')") == CUBE, "no apartment stored as a Cube"
    assert page.evaluate("localStorage.getItem('massimo.apt')") == view.uid, "the apartment is the choice stored"
    sel = json.dumps(tile + " .config-body form input[name=comfort_temp]")
    assert wait_until(page, "document.activeElement === document.querySelector(%s)" % sel, 10), "its form is open, the focus in it"
    assert wait_until(page, "document.querySelector('#cube-choice .picker-label').textContent === 'Casa'", 10), "named by the list, not by its uid"
    assert wait_until(page, "localStorage.getItem('massimo.aptName') === 'Casa'", 5), "and so stored"
    # the same from another apartment: the name is the form's apartment's, not the one shown now's
    _, uid_b = make_apartment(case, after_pages, "b", "Beta")
    page.evaluate("MassimoParts.header.loadApartments()")
    apartment_item(page, uid_b).wait_for(state="attached")
    choose_cube(page, "apt:" + uid_b)
    assert wait_until(page, f"state.apt && state.apt.uid === '{uid_b}' && state.roomsOf === 'apt:{uid_b}'", 10), "the other apartment is shown"
    assert wait_until(page, "document.querySelector('#cube-choice .picker-label').textContent === 'Beta'", 5), "named"
    open_by_dialog(page)
    assert wait_until(page, f"state.apt && state.apt.uid === '{view.uid}' && state.roomsOf === 'apt:{view.uid}'", 10), "the form's apartment chosen again"
    assert wait_until(page, "document.querySelector('#cube-choice .picker-label').textContent === 'Casa'", 10), "with its own name, not Beta"
    assert wait_until(page, "localStorage.getItem('massimo.aptName') === 'Casa'", 5), "and its name stored under its uid"
    assert page.evaluate("document.querySelector('#house .house-name').textContent") == "Casa", "the House tile names it"
    page.locator(tile + " .config-body form .form-reset").click()


def test_a_reload_restores_the_apartment_and_a_gone_one_leaves(page, case, after_pages, watch):
    """A reload shows the apartment chosen last, as it does the Cube; an
    apartment the server no longer has (its rooms read answered 404) leaves
    the page on the Cube chosen before, the choice forgotten."""
    view = View(page, case, after_pages)
    view.open()
    assert page.evaluate("localStorage.getItem('massimo.apt')") == view.uid, "kept"
    page.reload()
    assert wait_until(page, f"state.apt && state.apt.uid === '{view.uid}' && state.roomsOf === 'apt:{view.uid}' && state.rooms.length > 0", 15), "the apartment again"
    assert wait_until(page, "state.apt && state.apt.name === 'Casa'", 10), "its name from the list"
    apartment_tile(page, LOFT).wait_for()
    assert page.evaluate("localStorage.getItem('massimo.aptName')") == "Casa", "its name is kept with it, for the next reload"
    # a 403 that is no lack of the capability (a lock, say) leaves the choice as it is
    watch.expected.append((f"/api/v1/apartments/{view.uid}/rooms?devices=all", 403))
    page.unroute(f"**/api/v1/apartments/{view.uid}/rooms?devices=all")
    safe_route(page, f"**/api/v1/apartments/{view.uid}/rooms?devices=all", lambda r: r.fulfill(
        status=403, content_type=JSON, body=json.dumps({"error": "forbidden", "code": "forbidden"})))
    reads = sent_requests(page, "GET", f"**/api/v1/apartments/{view.uid}/rooms?devices=all")
    page.evaluate("() => { poll(true); }")
    assert _poll(page, lambda: len(reads) >= 1, 5), "the rooms are read"
    answered(page)
    assert page.evaluate("state.apt && state.apt.uid") == view.uid and page.evaluate("localStorage.getItem('massimo.apt')") == view.uid, \
        "a 403 of another kind keeps the apartment chosen"
    # gone: the rooms' read is refused as an unknown apartment's is
    watch.expected.append((f"/api/v1/apartments/{view.uid}/rooms?devices=all", 404))
    page.unroute(f"**/api/v1/apartments/{view.uid}/rooms?devices=all")
    safe_route(page, f"**/api/v1/apartments/{view.uid}/rooms?devices=all", lambda r: r.fulfill(
        status=404, content_type=JSON, body=json.dumps({"error": "apartment unknown", "code": "apartment_unknown", "params": {"apartment": view.uid}})))
    page.evaluate("poll(true)")
    assert wait_until(page, "state.apt === null && state.rooms.length > 0 && state.rooms.every((r) => !r.cube) && state.roomsOf === state.serial", 15), \
        "the Cube's rooms again"
    assert page.evaluate("localStorage.getItem('massimo.apt')") is None, "the choice is forgotten"
    assert wait_until(page, "state.eventsOpen", 10), "the Cube's stream opened"
    assert page.locator("#cube-choice .picker-label").inner_text() != "Casa", "the choice shows the Cube"
    cube_item(page, CUBE).wait_for(state="attached")


def test_the_apartment_takes_the_name_the_list_has_now(page, case, after_pages):
    """A rename, read from the list at the Apartments card, is the name the
    choice, the House tile and the stored choice have."""
    view = View(page, case, after_pages)
    view.open()
    api_call("PUT", "api/v1/apartments/" + view.key, {"name": "Casa Nuova"})
    show_view(page, "system")
    assert wait_until(page, "state.apt && state.apt.name === 'Casa Nuova'", 10), "named as the list has it now"
    assert page.evaluate("localStorage.getItem('massimo.aptName')") == "Casa Nuova", "and stored so"
    show_view(page, "tiles")
    assert page.locator("#house .house-name").inner_text() == "Casa Nuova", "the House tile shows it"


def test_the_apartment_is_settled_by_a_sign_in_and_a_sign_out(new_context, case, watch, guard, after_pages):
    """A sign-out forgets the apartment and its stored name, its choice
    (the uid) stays; the sign-in that follows settles it by who is in and
    reads its name from the list: the owner's key has apartments and read,
    the apartment is shown again named, a user without them has none and
    the choice stays stored for the next."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    view = View(page, case, after_pages)
    view.open()
    assert page.evaluate("localStorage.getItem('massimo.aptName')") == "Casa", "stored with the choice"
    sign_out_asked(page)
    assert wait_until(page, "state.apt === null && state.me === null", 5), "signed out, the apartment forgotten with the data"
    assert page.evaluate("localStorage.getItem('massimo.apt')") == view.uid, "its choice stays"
    assert page.evaluate("localStorage.getItem('massimo.aptName')") is None, "its name goes with the user"
    sign_in(page, key=True)
    assert wait_until(page, f"state.apt && state.apt.uid === '{view.uid}' && state.roomsOf === 'apt:{view.uid}' && state.rooms.length > 0", 15), "the apartment again"
    assert wait_until(page, "state.apt.name === 'Casa'", 10), "named by the list the sign-in read"
    sign_out_asked(page)
    assert wait_until(page, "state.apt === null", 5)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert page.evaluate("state.apt") is None, "a user without apartments has none"
    assert page.evaluate("localStorage.getItem('massimo.apt')") == view.uid, "the choice stays stored for the next"
    assert page.locator("#cube-menu .menu-items button[data-value^='apt:']").count() == 0, "and the choice lists none"


def test_the_choice_lists_no_apartment_without_read(page, case, after_pages):
    """The capability apartments without read: the routes need both, so the
    group is not drawn, though the list was read before."""
    _, uid, _ = apartment_with_rooms(case, after_pages)
    page.evaluate("MassimoParts.header.loadApartments()")
    apartment_item(page, uid).wait_for(state="attached")
    try:
        stub_me(page, ["apartments"])
        assert wait_until(page, "!state.me.capabilities.includes('read')", 5), "who is in has no read"
        assert wait_until(page, "document.querySelectorAll(\"#cube-menu .menu-items button[data-value^='apt:']\").length === 0", 5), "no apartment is listed"
        assert page.evaluate("![...document.querySelectorAll('#cube-menu .menu-group')].some((g) => g.textContent === t('header.apartments'))"), "no group"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_a_403_for_the_capability_leaves_the_apartment(page, case, after_pages, watch):
    """The rooms' read refused 403 capability_required (the capability
    taken away) leaves the apartment for the Cube chosen before, the
    choice forgotten."""
    view = View(page, case, after_pages)
    view.open()
    watch.expected.append((f"/api/v1/apartments/{view.uid}/rooms?devices=all", 403))
    page.unroute(f"**/api/v1/apartments/{view.uid}/rooms?devices=all")
    safe_route(page, f"**/api/v1/apartments/{view.uid}/rooms?devices=all", lambda r: r.fulfill(
        status=403, content_type=JSON, body=json.dumps({"error": "capability required", "code": "capability_required", "params": {"capability": "apartments"}})))
    page.evaluate("() => { poll(true); }")
    assert wait_until(page, "state.apt === null && state.rooms.length > 0 && state.rooms.every((r) => !r.cube) && state.roomsOf === state.serial", 15), \
        "the Cube's rooms again"
    assert page.evaluate("localStorage.getItem('massimo.apt')") is None, "the choice is forgotten"


def test_the_home_notice_of_the_cube_is_not_shown_above_an_apartment(page, case, after_pages):
    """A Cube not connected shows the home notice on its own rooms and not
    above an apartment's, whose rooms carry their own rule."""
    view = View(page, case, after_pages)

    def down(route):
        cubes = route.fetch().json()
        for c in cubes:
            if c["serial"] == CUBE:
                c["connected"] = False
        route.fulfill(status=200, content_type=JSON, body=json.dumps(cubes))
    safe_route(page, "**/api/v1/cubes", down)
    try:
        page.evaluate("() => { loadCubes(); }")
        assert wait_until(page, f"state.cubes.some((c) => c.serial === '{CUBE}' && !c.connected)", 5), "the Cube is not connected"
        assert wait_until(page, "!document.getElementById('home-notice').classList.contains('hidden')", 5), "its notice shows on its own rooms"
        choose_apartment(page, view.uid)
        assert wait_until(page, "document.getElementById('home-notice').classList.contains('hidden')", 5), "and not above the apartment's"
        choose_cube(page, CUBE)
        assert wait_until(page, "state.apt === null && !document.getElementById('home-notice').classList.contains('hidden')", 10), "it shows again on the Cube's"
    finally:
        page.unroute("**/api/v1/cubes")
        page.evaluate("() => { loadCubes(); }")


def test_the_setpoint_view_stays_where_an_apartment_is_shown(page, case, after_pages):
    """The log's view of setpoint changes is offered where an apartment is
    shown: its address opened there, at once or after a reload, reads the
    server's log by the apartment's rooms; a Cube chosen ends the view."""
    view = View(page, case, after_pages)
    shown = ("!!MassimoParts.log.state.setpoints && !!document.querySelector('#sp-lines[aria-busy=false]')"
             " && !!state.apt && state.apt.uid === %s" % json.dumps(view.uid))
    choose_apartment(page, view.uid)
    reads = sent_requests(page, "GET", "**/api/v1/log?setpoints=*")
    page.evaluate("() => { location.hash = '#log?setpoints=all'; }")
    assert wait_until(page, shown, 10), "the view, the apartment chosen"
    assert any("&room=" + view.real[0]["room_uid"] in r.url for r in reads), [r.url for r in reads]
    page.reload()
    assert wait_until(page, "typeof state !== 'undefined' && %s" % shown, 15), "and after a reload"
    choose_cube(page, CUBE)
    assert wait_until(page, "location.hash === '#log' && !MassimoParts.log.state.setpoints", 10), "the Cube's plain log"


def test_the_setpoint_changes_item_in_an_apartments_menus(page, case, after_pages):
    """The menu ⋯'s "Setpoint changes" is in an apartment's view as in a
    Cube's: on every room with a thermostat and every RT's and WT's row, for
    a role that only reads too, whose menu it is then drawn for."""
    view = View(page, case, after_pages)
    view.open()
    page.evaluate("document.querySelectorAll('.room .tile-info').forEach((b) => b.click())")
    row = ".room .device[data-rf]:not(.virtual)"
    assert wait_until(page, "document.querySelectorAll(%r).length > 0" % row, 5), "the device lists are open"
    stub_me(page, ["read", "apartments"])  # no lock, no setpoint: nothing else is left for a menu
    every = """(() => {
      const rooms = [...document.querySelectorAll('#rooms .room[data-id]')];
      const of = (r) => state.rooms.find((x) => x.room_uid === r.dataset.id);
      const rows = [...document.querySelectorAll('.room .device[data-rf]:not(.virtual)')];
      const thermostat = (d) => d.type === 'radiator_thermostat' || d.type === 'wall_thermostat';
      const shown = (e) => !!e && getComputedStyle(e).display !== 'none' && !e.classList.contains('hidden');
      return rooms.length > 0 && rooms.every((r) => {
        const menu = r.querySelector('details.apt-menu'), has = of(r).devices.some(thermostat);
        return has ? shown(menu) && shown(menu.querySelector('.menu-setpoints')) && !shown(menu.querySelector('.menu-boost')) && !shown(menu.querySelector('.menu-lock'))
          : !shown(menu);
      }) && rows.every((e) => {
        const d = state.rooms.flatMap((x) => x.devices).find((x) => x.rf_address === e.dataset.rf);
        return !!e.querySelector('details.dots .menu-setpoints') === thermostat(d);
      });
    })()"""
    assert wait_until(page, every, 10), "each room and RT or WT has it, and nothing a reading role may not do"


def test_an_apartments_setpoint_list_reads_the_apartments_log(page, case, after_pages):
    """The list of a room's and of a device's menu reads the apartment's log
    of the room, never a Cube's: the device's own change, another user's as
    "other", a linked one's partner of the same room. More … opens the log's
    view of it, which back and a reload keep."""
    view = View(page, case, after_pages)
    view.open()
    # a room with an RT and another real device: the view keeps a virtual WT apart from them
    room = page.evaluate("state.rooms.find((r) => r.room_uid && r.devices.length > 1 && !r.cube?.startsWith('5ec') && r.devices[0].type === 'radiator_thermostat')")
    uid = room["room_uid"]
    rt, other = room["devices"][:2]
    partner = {"wall_thermostat": "WT ", "radiator_thermostat": "RT "}.get(other["type"], "") + other["name"]

    def change(n, d, to, set_by, **kw):
        return log_event(n, "state", source="device", time=(datetime.now(timezone.utc) - timedelta(days=2) + timedelta(hours=n)).isoformat().replace("+00:00", "Z"),
                         device=d["rf_address"], set_by=set_by, state={"name": d["name"], "type": d["type"], "state": {}},
                         changes={"setpoint": {"from": to - 1, "to": to}}, **kw)

    rows = [change(1, rt, 17.0, "device"), change(2, rt, 18.0, "other"), change(3, rt, 19.0, "linked", summary={"partner": other["rf_address"]})]
    asked, cube_log = [], []
    page.on("request", lambda r: cube_log.append(r.url) if "/api/v1/cubes/" in r.url and urlsplit(r.url).path.endswith("/log") else None)

    def answer(route):
        q = dict(parse_qsl(urlsplit(route.request.url).query))
        asked.append(q)
        got = [e for e in rows if q.get("room") == uid and q.get("device", e["device"]) == e["device"]]
        route.fulfill(status=200, content_type=JSON, body=json.dumps(got))

    safe_route(page, "**/api/v1/log?setpoints=*", answer)
    tile = apartment_tile(page, uid)
    choose_dots(tile.locator(".tile-head"), ".menu-setpoints")
    loaded = ".sp-box:not(.hidden) .sp-list[aria-busy=false]"
    assert wait_until(page, "!!document.querySelector(%r)" % loaded, 5), "the room's list"
    lines = page.locator(loaded + " .sp-source").all_inner_texts()
    assert lines == [page_text(page, "setpoints.by.linked", device=partner), page_text(page, "setpoints.by.other"),
                     page_text(page, "setpoints.by.device", device="RT " + rt["name"])], lines
    assert [(q.get("room"), q.get("device")) for q in asked] == [(uid, None)], asked
    page.keyboard.press("Escape")
    page.keyboard.press("Escape")

    if not tile.locator(".devices:not(.hidden)").count():
        tile.locator(".tile-info").click()
    del asked[:]
    choose_dots(tile.locator('.device[data-rf="%s"]' % rt["rf_address"]), ".menu-setpoints")
    assert wait_until(page, "!!document.querySelector(%r)" % loaded, 5), "the device's list"
    assert page.locator(loaded + " .sp-entry").count() == 3
    assert (uid, rt["rf_address"]) in [(q.get("room"), q.get("device")) for q in asked], asked
    assert {q.get("device") for q in asked} == {rt["rf_address"]}, asked

    address = "#log?setpoints=all&device=" + rt["rf_address"]
    page.locator(".sp-box:not(.hidden) .sp-more").click()
    there = "location.hash === %s && document.querySelectorAll('#sp-lines .sp-entry').length === 3" % json.dumps(address)
    assert wait_until(page, there, 10), "the log's view of the device"
    assert page.evaluate("state.apt && state.apt.uid") == view.uid, "no Cube chosen by it"
    page.go_back()
    assert wait_until(page, "!location.hash.includes('setpoints') && !!document.querySelector('#rooms .room')", 10), "back to the rooms"
    page.go_forward()
    assert wait_until(page, there, 10), "and forward to the view"
    page.reload()
    assert wait_until(page, "typeof state !== 'undefined' && state.apt && %s" % there, 15), "kept by a reload"
    assert not cube_log, "no log of a Cube is asked for: %s" % cube_log


def one_change(page, uid):
    """The apartment's log stubbed to one change of the room with the uid; the queries asked of it, and every read of a Cube's log."""
    asked, cube_log = [], []
    page.on("request", lambda r: cube_log.append(r.url) if "/api/v1/cubes/" in r.url and urlsplit(r.url).path.endswith("/log") else None)
    row = log_event(1, "state", source="device", time=(datetime.now(timezone.utc) - timedelta(days=2)).isoformat().replace("+00:00", "Z"),
                    device="0a0101", set_by="device", state={"name": "one", "type": "radiator_thermostat", "state": {}},
                    changes={"setpoint": {"from": 17.0, "to": 18.0}})

    def answer(route):
        q = dict(parse_qsl(urlsplit(route.request.url).query))
        asked.append(q)
        route.fulfill(status=200, content_type=JSON, body=json.dumps([row] if q.get("room") == uid else []))

    safe_route(page, "**/api/v1/log?setpoints=*", answer)
    return asked, cube_log


@pytest.mark.parametrize("chosen", ["cube", "apartment"])
def test_an_apartments_tile_reads_its_own_log_whatever_is_chosen(page, case, after_pages, chosen):
    """A room's list and More … of an apartment's tile go by the tile's
    apartment, not by what is chosen at the tap: a Cube or another apartment
    whose rooms are not read yet."""
    view = View(page, case, after_pages)
    room = room_of(view)
    second = baita(case, after_pages, room)
    view.open()
    asked, cube_log = one_change(page, room)
    held, sent = [], []
    url = "**/api/v1/apartments/%s/rooms*" % second if chosen == "apartment" else "**/api/v1/cubes/*/rooms*"
    hold(page, url, "GET", held, sent)
    try:
        if chosen == "cube":
            page.evaluate("(sn) => { forgetCubeData(sn); }", CUBE)  # else the Cube held current is drawn at once
            page.evaluate("(sn) => { selectCube(sn); }", CUBE)
        else:
            page.evaluate("(uid) => { selectApartment(uid, 'Baita'); }", second)
        choose_dots(apartment_tile(page, room).locator(".tile-head"), ".menu-setpoints")
        loaded = ".sp-box:not(.hidden) .sp-list[aria-busy=false]"
        assert wait_until(page, "!!document.querySelector(%r)" % loaded, 5), "the list"
        assert page.locator(loaded + " .sp-entry").count() == 1, page.locator(loaded).inner_text()
        assert [q.get("room") for q in asked] == [room] and not cube_log, (asked, cube_log)
        page.locator(".sp-box:not(.hidden) .sp-more").click()
        assert wait_until(page, "state.apt && state.apt.uid === %s && location.hash.includes('setpoints=all&room=')" % json.dumps(view.uid), 5), \
            "More … opens the tile's apartment: " + page.evaluate("JSON.stringify([state.apt, location.hash])")
    finally:
        unhold(page, url, held)


def test_a_cubes_tile_opens_its_cubes_view_after_an_apartment_is_chosen(page, case, after_pages):
    """More … of a Cube's tile opens the Cube's view, an apartment chosen
    meanwhile whose rooms are not read yet."""
    view = View(page, case, after_pages)
    wait_until(page, "state.roomsOf === state.serial && state.rooms.length > 0", 10)
    number = view.like
    held, sent = [], []
    url = "**/api/v1/apartments/%s/rooms*" % view.uid
    hold(page, url, "GET", held, sent)
    try:
        page.evaluate("(uid) => { selectApartment(uid, 'Casa'); }", view.uid)
        choose_dots(page.locator('.room[data-id="%s"] .tile-head' % number), ".menu-setpoints")
        page.locator(".sp-box:not(.hidden) .sp-more").click()
        assert wait_until(page, "!state.apt && state.serial === %s && location.hash.includes('setpoints=all&room=')" % json.dumps(CUBE), 5), \
            page.evaluate("JSON.stringify([state.apt, state.serial, location.hash])")
    finally:
        unhold(page, url, held)


def test_a_deleted_apartment_leaves_a_managers_messages(page, case, after_pages, watch):
    """Who reads the Cubes keeps every message as the apartment shown is
    deleted, and is told of its write that fails afterwards."""
    view = View(page, case, after_pages)
    view.open()
    room = room_of(view)
    held, sent = [], []
    watch.expected += [("/setpoint", 500), ("/rooms?devices=all", 404), ("/events/ticket", 404)]
    url = "**/api/v1/apartments/*/rooms/*/setpoint"
    hold(page, url, "PUT", held, sent)
    try:
        apartment_tile(page, room).locator(".step-plus").click()
        assert wait_held(page, held, 10), "the write is out"
        show_toast(page, "toast-kept", kind="bad", timeout=0)
        page.evaluate("() => { sayElsewhere('other-failed', false); }")
        page.unroute(f"**/api/v1/apartments/{view.uid}/rooms?devices=all")  # View's: it answers as if the apartment were there
        api_call("DELETE", "api/v1/apartments/" + view.key)
        page.evaluate("() => { loadRooms(); }")
        assert wait_until(page, "!state.apt && state.roomsOf === state.serial", 10), "the Cube again"
        kept = page.evaluate("document.body.textContent")
        assert toast_cards(page, "toast-kept").count() == 1 and "other-failed" in kept, "both messages stay"
        held.pop(0).fulfill(status=500, content_type=JSON, body='{"error": "late-failure"}')
        assert wait_until(page, "document.body.textContent.includes('late-failure')", 10), "its own late failure is told"
    finally:
        unhold(page, url, held)


@pytest.mark.clock
def test_a_deleted_apartment_leaves_the_cubes_view_drawn(page, case, after_pages, watch):
    """An apartment chosen that was just deleted takes nothing from the Cube's
    view drawn meanwhile: its open form and its value waiting stay."""
    view = View(page, case, after_pages)
    key, uid = make_apartment(case, after_pages, "g", "Gone")
    wait_until(page, "state.roomsOf === state.serial && state.rooms.length > 0", 10)
    api_call("DELETE", "api/v1/apartments/" + key)
    watch.expected += [("/rooms?devices=all", 404), ("/events/ticket", 404)]
    sent = []
    safe_route(page, f"**/api/v1/cubes/{CUBE}/rooms/{view.like}/setpoint", lambda route: (sent.append(1), route.fulfill(status=200, content_type=JSON, body="{}")))
    tile = page.locator('.room[data-id="%s"]' % view.like)
    tile.locator(".tile-cog").click()
    tile.locator(".config-body form").first.wait_for()
    typed = tile.locator(".config-body form input:visible").first
    typed.fill("17.5")
    pause_clock(page)
    tile.locator(".step-plus").click()
    page.evaluate("(uid) => { selectApartment(uid, 'Gone'); }", uid)
    assert wait_until(page, "!state.apt && state.roomsOf === state.serial", 10), "the Cube again"
    page.clock.run_for(2500)
    assert settled(page, lambda: len(sent), lambda n: n > 0, 5)[0], "the value waiting is sent"
    assert typed.input_value() == "17.5", "the form as typed"


def baita(case, after_pages, room_uid):
    """A second apartment, Baita, holding the room as well; its uid."""
    key, uid = make_apartment(case, after_pages, "b", "Baita")
    api_call("PUT", f"api/v1/apartments/{key}/rooms/{room_uid}")
    return uid


def room_of(view):
    """The uid of the apartment's room with a thermostat."""
    return next(r["room_uid"] for r in view.real if r["id"] == view.like)


def test_a_change_of_apartment_closes_a_room_of_both(page, case, after_pages):
    """A room two apartments hold, its configuration open in the one, is
    shown closed once the other is chosen."""
    view = View(page, case, after_pages)
    room = room_of(view)
    second = baita(case, after_pages, room)
    view.open()
    apartment_tile(page, room).locator(".tile-cog").click()
    apartment_tile(page, room).locator(".config-body form").first.wait_for()
    choose_apartment(page, second)
    assert wait_until(page, "!(state.ui[%s] || {}).config && !document.querySelector('#rooms .config-body form')" % json.dumps(room), 5), \
        "the configuration is closed"


@pytest.mark.clock
def test_an_outcome_names_the_apartment_written(page, case, after_pages):
    """A value stepped in one apartment and sent once another is chosen is
    said with the name of the apartment it was written to."""
    view = View(page, case, after_pages)
    room = room_of(view)
    second = baita(case, after_pages, room)
    name = next(r["name"] for r in view.real if r["id"] == view.like)
    safe_route(page, f"**/api/v1/apartments/{view.uid}/rooms/{room}/setpoint", lambda route: route.fulfill(status=200, content_type=JSON, body="{}"))
    view.open()
    pause_clock(page)  # so that the value is not sent before the choice
    apartment_tile(page, room).locator(".step-plus").click()
    choose_apartment(page, second)
    page.clock.run_for(2500)
    start = json.dumps(f"Casa, {name}: ")
    assert wait_until(page, f"document.getElementById('message').textContent.startsWith({start})", 5), page.locator("#message").text_content()


@pytest.mark.parametrize("capabilities, held", [
    (["repair"], False), (["structure", "configure"], False), (["setpoint"], True), (["lock"], True)],
    ids=["repair", "structure", "setpoint", "lock"])
def test_an_apartments_tile_menu_holds_what_the_role_may(page, case, after_pages, capabilities, held):
    """A room's ⋯ in an apartment's view, which offers Boost, Lock, Unlock
    and Setpoint changes alone, holds the first three where the role holds
    their capability, and Setpoint changes for every role."""
    view = View(page, case, after_pages)
    view.open()
    stub_me(page, ["read", "apartments", *capabilities])
    room = apartment_tile(page, room_of(view))
    menu = room.locator("details.dots:has(.menu-boost)")
    assert wait_until(page, "document.body.classList.contains(%s)" % json.dumps("no-setpoint" if "setpoint" not in capabilities else "no-lock"), 10), "who is in is read"
    menu.locator("summary").click()
    menu.locator(".menu-items button:visible").first.wait_for()
    named = [b.get_attribute("class") for b in menu.locator(".menu-items button:visible").all()]
    assert any("menu-setpoints" in c for c in named), named
    assert (len(named) > 1) == held, named


def test_a_linked_change_of_an_apartments_room_names_its_partner(page, case, after_pages):
    """The apartment's view of setpoint changes names the other device of a
    linked change by the room's devices, and says a linked one where the
    line names none, as a scoped reader's may not."""
    view = View(page, case, after_pages)
    view.open()
    # a room with two real devices: the view keeps a virtual WT apart from them
    room = page.evaluate("state.rooms.find((r) => r.room_uid && r.devices.length > 1 && !r.cube?.startsWith('5ec'))")
    thermostat, other = room["devices"][:2]
    now = datetime.now(timezone.utc)
    lines = [log_event(n, "state", source="device", time=(now - timedelta(minutes=10 - n * 5)).isoformat().replace("+00:00", "Z"),
                       device=thermostat["rf_address"], set_by="linked", summary=summary,
                       changes={"setpoint": {"from": 17.0, "to": 21.0 + n}},
                       state={"name": thermostat["name"], "type": thermostat["type"], "state": {"setpoint": 21.0 + n, "mode": "auto"}})
             for n, summary in ((0, {"partner": other["rf_address"]}), (1, None))]
    safe_route(page, "**/api/v1/log?setpoints=*", lambda route: route.fulfill(
        status=200, content_type=JSON, body=json.dumps([] if "before=" in route.request.url else lines)))
    page.evaluate("(uid) => { location.hash = '#log?setpoints=all&room=' + uid; }", room["room_uid"])
    assert wait_until(page, "document.querySelectorAll('#sp-lines .sp-entry').length === 2", 10), "the two changes"
    kind = {"wall_thermostat": "WT ", "radiator_thermostat": "RT "}.get(other["type"], "")
    said = page.locator("#sp-lines .sp-entry").all_inner_texts()
    assert page_text(page, "setpoints.by.linkedUnknown") in said[0], said
    assert page_text(page, "setpoints.by.linked", device=kind + other["name"]) in said[1], said


def test_an_apartment_offers_no_factory_reset(page, case, after_pages):
    """A factory reset is a Cube's: with an apartment chosen neither
    Maintenance's reset nor the Cube panel's window is drawn, and a Cube
    chosen has both again."""
    view = View(page, case, after_pages)
    view.open()
    row, window = "#sys-maint .factory-reset", "#cube-page .cube-reset"
    try:
        show_view(page, "maint")
        page.locator("#sys-maint-body .action-title").first.wait_for()
        assert page.locator(row).count() == 0, "no reset on Maintenance"
        expert(page)
        show_view(page, "cube")
        page.locator("#cube-page .cube-panel").wait_for(state="visible")
        assert page.locator(window).count() == 0, "no window on the Cube's panel"
        choose_cube(page, CUBE)
        page.locator(window).wait_for(state="attached")
        show_view(page, "maint")
        page.locator(row).wait_for(state="attached")
    finally:
        expert(page, False)
