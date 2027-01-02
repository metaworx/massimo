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
open beside the stream of all Cubes (of which the Cube seen last serves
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
from helpers import (CUBES_ITEM, GUEST_PASSWORD, GuestSet, open_vwt, vwt_room, loads_one, pick_page_cube, LEAVING_DIALOG, OPERATOR_PASSWORD, TOAST, TWO_FIRST, TWO_SECOND, answered, apartment_item, apartment_tile, apartment_with_rooms, choose_apartment,
                     choose_dots, close_toasts, config_tab, cube_card, days_ahead, expert, first_thermostat_room, frames, held_poll,
                     held_stream, hold, in_tile, log_event, look_at_cube, make_apartment, named_buttons, open_by_key, own_page, page_text, pause_clock, press_house,
                     safe_route, scroll_width, sent_requests, settled, show_cubes, show_toast, show_view, sign_in, sign_out_asked, stub_me, toast_cards, undo, unhold,
                     wait_held, wait_log_live, wait_until, scaled_ms, stream_tickets)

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
    """The apartments' choice lists the entry that leads back to the Cubes and
    then the apartments, each with the house, its name and its key under it,
    and no Cube; the apartment chosen is what the closed choice shows; a user
    without the capability apartments is offered no choice."""
    key, uid, _ = apartment_with_rooms(case, after_pages)
    page.evaluate("MassimoParts.header.loadApartments()")
    item = apartment_item(page, uid)
    item.wait_for(state="attached")
    entries = page.evaluate("[...document.querySelectorAll('#apartment-menu .menu-items button[data-value]')].map((b) => b.dataset.value)")
    assert not entries[0].startswith("apt:") and page.locator(CUBES_ITEM).count() == 1, f"one entry for the Cubes, the first: {entries}"
    assert page.locator(CUBES_ITEM).text_content().strip() == page_text(page, "home.title")
    assert all(v.startswith("apt:") for v in entries[1:]) and f"apt:{uid}" in entries, f"then the apartments: {entries}"
    assert CUBE not in entries, "no Cube"
    assert page.locator("#apartment-choice .picker-label").inner_text() == page_text(page, "header.apartments"), "while the Cubes show"
    page.locator("#apartment-menu > summary").click()
    assert page.locator(CUBES_ITEM).inner_text().strip() == page_text(page, "home.title"), "read as it shows"
    assert item.inner_text().splitlines()[0] == "Casa" and key in item.inner_text(), "its name, its key under it"
    item.click()
    assert wait_until(page, f"state.apt && state.apt.uid === '{uid}' && state.apt.name === 'Casa'", 5), "chosen"
    assert page.locator("#apartment-choice .picker-label").inner_text() == "Casa", "the closed choice shows the apartment"
    assert page.locator("#apartment-choice").get_attribute("aria-label") == page_text(page, "header.apartmentChoice", name="Casa"), "named for a screen reader"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    named_buttons(page, "the apartments' choice with an apartment")
    show_cubes(page, CUBE)
    # without the capability there is no choice and no read of the list: the server refuses a viewer the list (403, a line in the console), which the page never asks for
    asked = sent_requests(page, "GET", "**/api/v1/apartments")
    try:
        stub_me(page, ["read"])
        assert wait_until(page, "document.body.classList.contains('no-apartments')", 5), "without apartments"
        page.evaluate("MassimoParts.header.loadApartments()")
        assert wait_until(page, "!document.querySelector('#apartment-menu')", 5), "no choice"
        assert not asked, f"a user without apartments does not ask for the list: {[r.url for r in asked]}"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_the_choice_is_used_by_keyboard(page, case, after_pages):
    """ArrowDown on the closed choice opens it with the focus on the entry of
    what is shown, the arrow keys move down to the apartment, Enter chooses
    it."""
    _, uid, _ = apartment_with_rooms(case, after_pages)
    page.evaluate("MassimoParts.header.loadApartments()")
    apartment_item(page, uid).wait_for(state="attached")
    open_by_key(page, "#apartment-menu", "ArrowDown", CUBES_ITEM)
    for _ in range(30):
        at = page.evaluate("document.activeElement.dataset.value")
        if at == "apt:" + uid:
            break
        page.keyboard.press("ArrowDown")
        assert wait_until(page, f"document.activeElement.dataset.value !== {json.dumps(at)}", 5), f"the focus moves on from {at}"
    assert page.evaluate("document.activeElement.dataset.value") == "apt:" + uid, "the arrow keys reach the apartment"
    page.keyboard.press("Enter")
    assert wait_until(page, f"state.apt && state.apt.uid === '{uid}' && state.roomsOf === 'apt:{uid}' && state.rooms.length > 0", 10), "Enter chooses it"
    assert page.evaluate("document.querySelector('#apartment-menu').open") is False, "the choice closes"


def test_an_apartment_shows_a_tile_per_room_by_its_uid(page, case, after_pages):
    """The apartment's rooms are the tiles of a Cube's view, kept by the
    room's uid: the real Cube's rooms and the second Cube's room, which
    has the number of a real room, each its own tile; its card
    follows; what has no route is not offered; a Cube's view still offers
    it."""
    view = View(page, case, after_pages)
    loft = view.open()
    uids = page.evaluate("[...document.querySelectorAll('#rooms .apt-card .room')].map((t) => t.dataset.id)")
    assert sorted(uids) == sorted([r["room_uid"] for r in view.real] + [LOFT]), f"a tile per room, by its uid: {uids}"
    same = page.evaluate("state.rooms.filter((r) => r.id === %d).map((r) => r.cube || '-')" % view.like)
    assert len(same) == 2 and SECOND_PART in same, f"two rooms of the number {view.like}, one of each Cube: {same}"
    assert page.evaluate("state.rooms.every((r) => !!r.cube)"), "every room carries its Cube's part"
    assert page.locator("#rooms section.apt-card").is_visible(), "the apartment's card"
    assert page.locator("#rooms .apt-card .card-title .card-name").inner_text() == "Casa", "which names the apartment"
    assert page.locator("#rooms section.cube-card:not(.apt-card):not(.hidden)").count() == 0, "no visible Cube's card"
    assert page.locator(".apt-card .unlisted").count() == 0 and page.locator(".unlisted:visible").count() == 0, "no devices without a room"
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
    show_cubes(page, CUBE)
    assert wait_until(page, "state.apt === null && state.roomsOf === state.serial && state.rooms.every((r) => !r.cube)", 10), "the Cube's rooms"
    tile = page.locator("#rooms .cube-card:not(.hidden) .room").first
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
    shows a toast, a live line of the Cube seen last goes to the log, its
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
            # a room's event of the Cube seen last: its line for the log and what is held of the Cube, nothing of the apartment's tiles
            tiles, n = page.evaluate("JSON.stringify(state.rooms)"), view.reads
            calls = page.evaluate(SEND, ["cube", "state", {"device": dev["rf_address"], "state": dev, "time": "2026-12-17T10:00:00Z"}])
            assert calls["lines"] == ["state"], f"the live line goes to the log: {calls}"
            assert page.evaluate("""(rf) => roomsOfCube(state.serial).flatMap((r) => r.devices).find((d) => d.rf_address === rf).state.setpoint""",
                                 dev["rf_address"]) == 29.5, "what is held of the Cube takes it"
            for kind, data in (("metadata", {}), ("battery", {"device": dev["rf_address"], "battery": "low"}), ("config", {"device": dev["rf_address"], "state": dev,
                               "changed": ["temps"]}), ("device_forgotten", {}), ("unconfirmed", {}), ("mismatch", {}), ("clock", {})):
                page.evaluate(SEND, ["cube", kind, data])
                assert page.evaluate("JSON.stringify(state.rooms)") == tiles, f"{kind} of the Cube seen last changes no tile of the apartment"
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
              showCubes();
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
    nothing reads the Cube seen last behind the apartment, so the log reads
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
    assert wait_until(page, f"state.cubes.some((c) => c.serial === '{OTHER}')", 10), "the second Cube is listed"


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
    look_at_cube(page, OTHER)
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
    show_cubes(page, CUBE)
    assert wait_until(page, "state.apt === null && state.roomsOf === state.serial", 10), "the Cube's view"
    open_by_dialog(page)
    assert wait_until(page, f"state.apt && state.apt.uid === '{view.uid}' && state.roomsOf === 'apt:{view.uid}'", 10), "the apartment chosen again"
    assert page.evaluate("localStorage.getItem('massimo.serial')") == CUBE, "no apartment stored as a Cube"
    assert page.evaluate("localStorage.getItem('massimo.apt')") == view.uid, "the apartment is the choice stored"
    sel = json.dumps(tile + " .config-body form input[name=comfort_temp]")
    assert wait_until(page, "document.activeElement === document.querySelector(%s)" % sel, 10), "its form is open, the focus in it"
    assert wait_until(page, "document.querySelector('#apartment-choice .picker-label').textContent === 'Casa'", 10), "named by the list, not by its uid"
    assert wait_until(page, "localStorage.getItem('massimo.aptName') === 'Casa'", 5), "and so stored"
    # the same from another apartment: the name is the form's apartment's, not the one shown now's
    _, uid_b = make_apartment(case, after_pages, "b", "Beta")
    page.evaluate("MassimoParts.header.loadApartments()")
    apartment_item(page, uid_b).wait_for(state="attached")
    page.locator("#apartment-menu > summary").click()  # an apartment without a room: choose_apartment waits for one
    apartment_item(page, uid_b).click()
    assert wait_until(page, f"state.apt && state.apt.uid === '{uid_b}' && state.roomsOf === 'apt:{uid_b}'", 10), "the other apartment is shown"
    assert wait_until(page, "document.querySelector('#apartment-choice .picker-label').textContent === 'Beta'", 5), "named"
    open_by_dialog(page)
    assert wait_until(page, f"state.apt && state.apt.uid === '{view.uid}' && state.roomsOf === 'apt:{view.uid}'", 10), "the form's apartment chosen again"
    assert wait_until(page, "document.querySelector('#apartment-choice .picker-label').textContent === 'Casa'", 10), "with its own name, not Beta"
    assert wait_until(page, "localStorage.getItem('massimo.aptName') === 'Casa'", 5), "and its name stored under its uid"
    assert page.evaluate("document.querySelector('#rooms .apt-card .card-title .card-name').textContent") == "Casa", "its card names it"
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
    assert page.locator("#apartment-choice .picker-label").inner_text() != "Casa", "the choice shows the Cube"


def test_the_apartment_takes_the_name_the_list_has_now(page, case, after_pages):
    """A rename, read from the list at the Apartments card, is the name the
    choice, its card and the stored choice have."""
    view = View(page, case, after_pages)
    view.open()
    api_call("PUT", "api/v1/apartments/" + view.key, {"name": "Casa Nuova"})
    show_view(page, "system")
    assert wait_until(page, "state.apt && state.apt.name === 'Casa Nuova'", 10), "named as the list has it now"
    assert page.evaluate("localStorage.getItem('massimo.aptName')") == "Casa Nuova", "and stored so"
    show_view(page, "tiles")
    assert page.locator("#rooms .apt-card .card-title .card-name").inner_text() == "Casa Nuova", "its card shows it"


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
    assert page.locator("#apartment-menu").count() == 0, "and there is no choice"


def test_the_choice_lists_no_apartment_without_read(page, case, after_pages):
    """The capability apartments without read: the routes need both, so the
    choice is not drawn, though the list was read before."""
    _, uid, _ = apartment_with_rooms(case, after_pages)
    page.evaluate("MassimoParts.header.loadApartments()")
    apartment_item(page, uid).wait_for(state="attached")
    try:
        stub_me(page, ["apartments"])
        assert wait_until(page, "!state.me.capabilities.includes('read')", 5), "who is in has no read"
        assert wait_until(page, "!document.querySelector('#apartment-menu')", 5), "no choice"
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
    """A Cube not connected says so on its own card and not on an
    apartment's, whose rooms carry their own rule; the home notice, for a
    house with no Cube, shows on neither."""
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
        notice = ".card-offline, .card-notice, .home-notice-check"  # a card folded, open, and open with no other network
        said = page.locator(f".cube-card.offline[data-cube='{CUBE}']").locator(notice).first
        hidden = "document.getElementById('home-notice').classList.contains('hidden')"
        said.wait_for(state="visible")
        assert page.evaluate(hidden), "no home notice with a Cube configured"
        choose_apartment(page, view.uid)
        assert not page.locator(notice).filter(visible=True).count() and page.evaluate(hidden), "nothing of it above or on the apartment's card"
        assert not apartment_card(page).locator(notice).count() and "offline" not in apartment_card(page).get_attribute("class")
        show_cubes(page, CUBE)
        said.wait_for(state="visible")
        assert page.evaluate(hidden), "nor there"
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
    show_cubes(page, CUBE)
    assert wait_until(page, "location.hash === '#log' && !MassimoParts.log.state.setpoints", 10), "the Cube's plain log"


def test_the_setpoint_changes_item_in_an_apartments_menus(page, case, after_pages):
    """The menu ⋯'s "Setpoint changes" is in an apartment's view as in a
    Cube's: on every room with a thermostat and every RT's and WT's row, for
    a role that only reads too, whose menu it is then drawn for."""
    view = View(page, case, after_pages)
    view.open()
    page.evaluate("document.querySelectorAll('.apt-card .room .tile-info').forEach((b) => b.click())")
    row = ".room .device[data-rf]:not(.virtual)"
    assert wait_until(page, "document.querySelectorAll(%r).length > 0" % row, 5), "the device lists are open"
    stub_me(page, ["read", "apartments"])  # no lock, no setpoint: nothing else is left for a menu
    every = """(() => {
      const rooms = [...document.querySelectorAll('#rooms .apt-card .room[data-id]')];
      const of = (r) => state.rooms.find((x) => x.room_uid === r.dataset.id);
      const rows = [...document.querySelectorAll('.apt-card .room .device[data-rf]:not(.virtual)')];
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
    assert wait_until(page, "!location.hash.includes('setpoints') && !!document.querySelector('#rooms .apt-card .room')", 10), "back to the rooms"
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
    """The setpoint changes of an apartment's tile are read from that
    apartment's log; once another view is chosen, its rooms not read yet, the
    tile and its list are gone with its card, and no other log is asked."""
    view = View(page, case, after_pages)
    room = room_of(view)
    second = baita(case, after_pages, room)
    view.open()
    asked, cube_log = one_change(page, room)
    choose_dots(apartment_tile(page, room).locator(".tile-head"), ".menu-setpoints")
    loaded = ".sp-box:not(.hidden) .sp-list[aria-busy=false]"
    assert wait_until(page, "!!document.querySelector(%r)" % loaded, 5), "the list"
    assert page.locator(loaded + " .sp-entry").count() == 1, page.locator(loaded).inner_text()
    assert [q.get("room") for q in asked] == [room] and not cube_log, (asked, cube_log)
    held, sent = [], []
    url = "**/api/v1/apartments/%s/rooms*" % second if chosen == "apartment" else "**/api/v1/cubes/*/rooms*"
    hold(page, url, "GET", held, sent)
    try:
        if chosen == "cube":
            page.evaluate("(sn) => { forgetCubeData(sn); }", CUBE)  # else the Cube held current is drawn at once
            page.evaluate("(sn) => { showCubes(); seeCube(sn); }", CUBE)
        else:
            page.evaluate("(uid) => { selectApartment(uid, 'Baita'); }", second)
        assert wait_until(page, "!document.querySelector('.sp-box:not(.hidden)')", 5), "the list goes with the view"
        assert not apartment_tile(page, room).count(), "and the tile"
        frames(page)
        assert [q.get("room") for q in asked] == [room] and not cube_log, (asked, cube_log)
    finally:
        unhold(page, url, held)


def test_a_cubes_tile_opens_its_cubes_view_after_an_apartment_is_chosen(page, case, after_pages):
    """An apartment chosen, its rooms not read yet: the Cube's tiles and
    their open list are not there to be used; back at the Cube, More … of a
    tile opens the Cube's view."""
    view = View(page, case, after_pages)
    wait_until(page, "state.roomsOf === state.serial && state.rooms.length > 0", 10)
    tile = page.locator('.cube-card[data-cube="%s"] .room[data-id="%s"]' % (CUBE, view.like))
    held, sent = [], []
    url = "**/api/v1/apartments/%s/rooms*" % view.uid
    hold(page, url, "GET", held, sent)
    try:
        choose_dots(tile.locator(".tile-head"), ".menu-setpoints")
        page.locator(".sp-box:not(.hidden)").wait_for()
        page.evaluate("(uid) => { selectApartment(uid, 'Casa'); }", view.uid)
        assert wait_until(page, "![...document.querySelectorAll('.sp-box:not(.hidden)')].some((b) => b.checkVisibility())", 5), "the list is not shown"
        assert not tile.is_visible(), "the Cube's tile is not shown beside the apartment"
    finally:
        unhold(page, url, held)
    show_cubes(page, CUBE)
    if not page.locator(".sp-box:not(.hidden) .sp-more").is_visible():  # the Cube's card keeps what was open on it
        choose_dots(tile.locator(".tile-head"), ".menu-setpoints")
    page.locator(".sp-box:not(.hidden) .sp-more").click()
    assert wait_until(page, "!state.apt && state.serial === %s && location.hash.includes('setpoints=all&room=')" % json.dumps(CUBE), 5), \
        page.evaluate("JSON.stringify([state.apt, state.serial, location.hash])")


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


def test_a_factory_reset_is_no_apartments(page, case, after_pages):
    """A factory reset is a Cube's: with an apartment shown, Cube settings
    and System maintenance, which have their own Cube, offer it for who reads
    Cubes, and the apartment's card does not."""
    view = View(page, case, after_pages)
    view.open()
    try:
        expert(page)
        show_view(page, "cube")
        page.locator("#cube-page .cube-panel").wait_for(state="visible")
        page.locator("#cube-page .cube-reset").wait_for(state="attached")
        show_view(page, "maint")
        page.locator("#sys-maint .factory-reset").wait_for(state="attached")
        show_view(page, "tiles")
        assert page.locator("#rooms .cube-reset, #rooms .factory-reset").count() == 0, "none on the apartment's card"
    finally:
        expert(page, False)


# --- the apartment's card (AP Apartments v1.6, over AP HomePage's cards) ---

ALL_IDS = "[...document.querySelectorAll('[id]')].map((e) => e.id)"


def apartment_card(page):
    """The one card of the apartment shown."""
    return page.locator("#rooms section.cube-card.apt-card")


def stub_setpoints(page, uid):
    """Every setpoint written through the apartment answered by the test; the
    rooms' uids in the order written."""
    written = []

    def answer(route):
        written.append(route.request.url.split("/rooms/", 1)[1].split("/", 1)[0])
        route.fulfill(status=200, content_type=JSON, body="{}")

    safe_route(page, f"**/api/v1/apartments/{uid}/rooms/*/setpoint", answer)
    return written


def heated(rooms):
    """The uids of the rooms with a thermostat."""
    return {r["room_uid"] for r in rooms if any(d["type"].endswith("thermostat") or d["type"].endswith("plus") for d in r["devices"])}


def send_auto(page):
    press_house(apartment_card(page), "auto")
    panel = apartment_card(page).locator(".house-panel")
    panel.wait_for()
    return panel


def test_an_apartment_shows_its_card_alone_and_the_cubes_cards_come_back(page, case, after_pages, cubes):
    """One card with the apartment's name and no Cube's; AUTO for all of it
    goes to the apartment's route for each of its rooms and nowhere else;
    back at a Cube, the cards are as they were left, with the value typed."""
    view = View(page, case, after_pages)
    room = cubes.rooms()[0]
    tile = page.locator(f".cube-card[data-cube='{TWO_FIRST}'] .room[data-id='{room['id']}']")
    form = config_tab(tile, "temps")
    field = form.locator("input[name=eco_temp]")
    typed = str(float(field.input_value()) + 0.5)
    field.fill(typed)
    field.press("Tab")
    view.open()
    assert page.locator("#rooms section.cube-card:not(.hidden)").count() == 1, "the apartment's card alone"
    assert apartment_card(page).locator(".card-title .card-name").inner_text() == "Casa"
    written = stub_setpoints(page, view.uid)
    send_auto(page).locator("button[type=submit]").click()
    wanted = heated(view.real) | {LOFT}
    assert settled(page, lambda: set(written), lambda got: got == wanted)[0], f"a write per room: {written}"
    frames(page)
    assert len(written) == len(wanted), written
    assert not cubes.writes, f"nothing to a Cube's route: {cubes.writes}"
    show_cubes(page, TWO_FIRST)
    tile.wait_for()
    assert apartment_card(page).count() == 0, "the apartment's card is gone"
    assert page.locator("#rooms section.cube-card[data-cube]").count() == 2, "a card per Cube again"
    assert tile.locator("input[name=eco_temp]").input_value() == typed, "what was typed is still there"


def test_two_rooms_of_one_number_stay_apart_on_the_apartments_card(page, case, after_pages):
    """Rooms of two Cubes with the same number: a tick taken off one leaves
    the other's, its write and result are the other room's alone, and no id
    is on the page twice, with both rooms' settings open."""
    view = View(page, case, after_pages)
    view.open()
    like = next(r for r in view.real if r["id"] == view.like)
    written = stub_setpoints(page, view.uid)
    panel = send_auto(page)
    box = lambda name: panel.locator(".checks label", has_text=name).locator("input")  # noqa: E731
    box(like["name"]).uncheck()
    assert box("Loft").is_checked(), "the other room of that number is ticked still"
    panel.locator("button[type=submit]").click()
    wanted = (heated(view.real) - {like["room_uid"]}) | {LOFT}
    assert settled(page, lambda: set(written), lambda got: got == wanted)[0], f"written: {written}"
    frames(page)
    assert like["room_uid"] not in written, "the unticked room is not written"
    loft = apartment_tile(page, LOFT)
    other = apartment_tile(page, like["room_uid"])
    ok, said = settled(page, panel.locator(".tile-result").inner_text, lambda got: "Loft" in got)
    assert ok, f"the written room's outcome: {said!r}"
    assert like["name"] not in said, f"none for the unticked room: {said!r}"
    for tile in (loft, other):
        config_tab(tile, "temps")
    ids = page.evaluate(ALL_IDS)
    assert not sorted({i for i in ids if ids.count(i) > 1}), "no id twice"


def test_one_cube_an_apartment_keeps_the_cubes_stream_and_reads_no_rooms(page, case, after_pages, cubes):
    """With one Cube loaded at once, an apartment's view of a user who has
    the Cubes keeps the chosen Cube's stream, opens the apartment's and
    reads no Cube's rooms; the log then reads the chosen Cube's."""
    view = View(page, case, after_pages)
    asked = []
    api_call("PUT", "api/v1/settings", {"page.cubes_loaded": "one"})
    try:
        view.open()
        page.on("request", lambda r: asked.append(r.url) if r.url.endswith("/rooms?devices=all") and "/cubes/" in r.url else None)
        page.reload()
        apartment_tile(page, LOFT).wait_for()
        assert wait_until(page, f"state.eventsOpen && state.eventsCube === '{TWO_FIRST}' && state.aptEventsOpen", 20), "both streams"
        answered(page)
        assert not asked, f"no Cube's rooms read: {asked}"
        show_view(page, "log")
        assert wait_until(page, f"roomsOfCube('{TWO_FIRST}').length > 0", 20), "the log reads the chosen Cube's"
        answered(page)
        assert asked and all(f"/cubes/{TWO_FIRST}/" in u for u in asked), asked
    finally:
        api_call("PUT", "api/v1/settings", {"page.cubes_loaded": None})


NEXT_SWITCH = {"next_switch": "2031-03-05 17:00", "cube_now": "2031-03-05 12:00:00"}


def test_an_open_holiday_form_keeps_what_was_typed_over_an_apartment_and_back(page, case, after_pages):
    """A tile's holiday form open with a temperature and an end typed: an
    apartment shown and the Cube chosen again, the form is open with them."""
    view = View(page, case, after_pages)
    room = first_thermostat_room(page)
    tile = page.locator(in_tile(room))
    tile.locator(".more-sum").click()
    tile.locator(".menu-holiday").click()
    temp, until = tile.locator(".vacation-temp"), tile.locator("input.vacation-until")
    temp.fill("23.5")
    until.fill(days_ahead(page, 3, "11:30"))
    typed = (temp.input_value(), until.input_value())
    view.open()
    show_cubes(page, CUBE)
    assert wait_until(page, "state.apt === null && state.roomsOf === state.serial", 10), "the Cube's view"
    tile.locator(".vacation-panel").wait_for()
    assert (temp.input_value(), until.input_value()) == typed, "what was typed is there"


def send_until_switch(page, card, held_programs):
    """The card's panel on Eco until the next switch, Send pressed, the
    programmes it then reads (held_programs, a pattern) held; returns what
    lets them be answered."""
    press_house(card, "eco")
    panel = card.locator(".house-panel")
    panel.locator("input[name^=house-duration][value=switch]").check()
    label = panel.locator("label:has(input[name^=house-duration][value=switch]) span")
    want = page.evaluate("t('room.presetUntilTime', {time: '17:00'})")
    assert settled(page, label.text_content, lambda got: got == want)[0], "the choice names the switch point"
    held, holding = [], [True]

    def program(route):
        if holding[0]:
            held.append(route)
        else:
            route.fulfill(status=200, content_type=JSON, body=json.dumps(NEXT_SWITCH))

    safe_route(page, held_programs, program)
    panel.locator("button[type=submit]").click()
    assert wait_held(page, held, 10), "the programmes are being read"

    def release():
        holding[0] = False
        while held:
            held.pop(0).fulfill(status=200, content_type=JSON, body=json.dumps(NEXT_SWITCH))
    return release


def stub_house_answers(page):
    """Programmes answered and every setpoint write, a Cube's and an
    apartment's, answered by the test; the paths written after api/v1/."""
    written = []

    def write(route):
        written.append(route.request.url.split("/api/v1/", 1)[1].split("?")[0])
        route.fulfill(status=200, content_type=JSON, body="{}")

    safe_route(page, "**/rooms/*/program", lambda r: r.fulfill(status=200, content_type=JSON, body=json.dumps(NEXT_SWITCH)))
    safe_route(page, "**/rooms/*/setpoint", write)
    return written


def test_a_send_in_a_cubes_panel_goes_to_its_rooms_though_an_apartment_is_chosen(page, case, after_pages):
    """Send in the Cube's panel, an apartment chosen before the programmes
    it reads are answered: the writes go to that Cube's rooms."""
    view = View(page, case, after_pages)
    want = {f"cubes/{CUBE}/rooms/{i}/setpoint" for i in page.evaluate("state.rooms.filter(roomThermostat).map((r) => r.id)")}
    written = stub_house_answers(page)
    release = send_until_switch(page, cube_card(page, CUBE), f"**/api/v1/cubes/{CUBE}/rooms/*/program")
    page.evaluate("(a) => { selectApartment(a, 'Casa'); }", view.uid)
    apartment_tile(page, LOFT).wait_for()
    release()
    assert settled(page, lambda: set(written), lambda got: got == want)[0], f"each of the Cube's rooms, and nothing else: {written}"


def test_a_send_in_an_apartments_panel_left_for_a_cube_is_never_silent(page, case, after_pages):
    """Send in the apartment's panel, a Cube chosen before the programmes it
    reads are answered: the apartment's rooms are written, or the page says
    that nothing was sent."""
    view = View(page, case, after_pages)
    view.open()
    written = stub_house_answers(page)
    release = send_until_switch(page, apartment_card(page), f"**/api/v1/apartments/{view.uid}/rooms/*/program")
    show_cubes(page, CUBE)
    assert wait_until(page, "state.apt === null && state.roomsOf === state.serial", 10), "the Cube's view"
    release()
    want = {f"apartments/{view.uid}/rooms/{uid}/setpoint" for uid in heated(view.real) | {LOFT}}
    said = page.locator(TOAST)
    ok = settled(page, lambda: (set(written), said.count()), lambda got: got[0] == want or (not got[0] and got[1]), 15)[0]
    assert ok, f"sent to the apartment's rooms or said as not sent: {written}, {said.all_inner_texts()}"
    assert not [w for w in written if not w.startswith("apartments/")], f"nothing to a Cube's room: {written}"


def test_an_apartments_open_window_warns_at_its_time(page, case, after_pages):
    """An open window in an apartment's view whose warning falls due turns
    into one by the clock, with no read of the rooms (planWindows)."""
    view = View(page, case, after_pages)
    at = datetime.now(timezone.utc)
    window = {"since": at.isoformat(), "warn_at": (at + timedelta(seconds=25)).isoformat(), "alert_at": (at + timedelta(hours=1)).isoformat()}
    reads = []

    def rooms(route):
        reads.append(route.request.url)
        got = route.fetch().json()
        loft = second_room(got, view.like)
        contact = dict(copy.deepcopy(loft["devices"][0]), uid=LOFT_DEVICES % 91, rf_address="0a01f1", serial="LEQ0000091", type="shutter_contact", name="Window",
                       reported=True, state={"window_open": True}, window=window, virtual=False)
        loft["devices"] = loft["devices"] + [contact]
        route.fulfill(status=200, content_type=JSON, body=json.dumps(got + [loft]))

    safe_route(page, f"**/api/v1/apartments/{view.uid}/rooms?devices=all", rooms)
    tile = view.open()
    tile.locator(".tile-info").click()
    tile.locator(".flag.fill-open").filter(visible=True).first.wait_for()
    assert wait_until(page, "state.aptEventsOpen && state.eventsOpen", 10), "both streams are open"
    answered(page)  # what an opened stream reads again is in
    assert not tile.locator(".flag.warn").filter(visible=True).count(), "not warning yet"
    with held_poll(page), held_stream(page):  # neither reads meanwhile: the clock alone is left
        before = len(reads)
        tile.locator(".flag.warn", has_text=page_text(page, "badge.open")).filter(visible=True).first.wait_for(timeout=scaled_ms(40))
        assert len(reads) == before, "by the clock alone, not by a read"


def test_leaving_an_apartment_opens_no_second_stream_of_the_cube(page, case, after_pages):
    """The Cube's stream goes on while an apartment is shown: choosing the
    Cube again asks for no stream ticket."""
    view = View(page, case, after_pages)
    view.open()
    assert wait_until(page, "state.eventsOpen && state.aptEventsOpen", 20), "both streams"
    answered(page)
    tickets = stream_tickets(page)
    show_cubes(page, CUBE)
    assert wait_until(page, "state.apt === null && state.roomsOf === state.serial && state.eventsOpen", 10), "the Cube's view"
    answered(page)
    frames(page)
    assert not tickets, f"no ticket asked for: {tickets}"


def test_a_read_of_the_cubes_leaves_the_apartment_drawn(page, case, after_pages):
    """loadCubes(), with an apartment shown, a tile's settings open and its
    result standing: the same elements stand there after it, and the
    apartment's rooms are not read again."""
    view = View(page, case, after_pages)
    loft = view.open()
    assert wait_until(page, "state.aptEventsOpen && state.eventsOpen", 10), "both streams are open"
    with held_poll(page), held_stream(page):
        loft.locator(".mode-auto").click()
        view.wait("PUT", f"rooms/{LOFT}/setpoint")
        loft.locator(".tile-result").wait_for()
        config_tab(loft, "temps")
        answered(page)
        stood = page.evaluate_handle("[...document.querySelectorAll('.apt-card, .apt-card .room, .apt-card .tile-result, .apt-card .config-body form')]")
        reads = view.reads
        page.evaluate("loadCubes()")
        answered(page)
        frames(page)
        assert page.evaluate("""(els) => { const now = [...document.querySelectorAll('.apt-card, .apt-card .room, .apt-card .tile-result, .apt-card .config-body form')];
            return now.length === els.length && els.every((e, i) => e === now[i]); }""", stood), "the same elements stand there"
        assert view.reads == reads, "and nothing is read again"



def the_row(page):
    """What Home's row holds: its entries, its menu's and the Cubes' cards shown, by serial, in order."""
    return page.evaluate("""() => {
      const of = (sel) => [...document.querySelectorAll(sel)].map((e) => e.dataset.cube);
      return { entries: of('#rooms-bar .cube-entry'), menu: of('#rooms-bar .cube-toc'), cards: of('#rooms .cube-card[data-cube]:not(.hidden)') };
    }""")


def test_an_apartment_has_the_title_alone_and_the_cubes_row_comes_back(page, case, after_pages, cubes):
    """With an apartment shown the row is the title "Apartments" alone, with
    no entry and no list, not kept at the top; back at a Cube the entries, the
    list and the cards are in the order they had."""
    view = View(page, case, after_pages)
    page.evaluate(f"setSetting('order', ['{TWO_SECOND}', '{TWO_FIRST}'])")
    ordered = [TWO_SECOND, TWO_FIRST]
    ok, before = settled(page, lambda: the_row(page), lambda r: r["cards"] == ordered and r["menu"] == ordered)
    assert ok, f"the order the user set: {before}"
    title = page.locator("#rooms-title")
    assert title.inner_text() == page_text(page, "home.title")
    view.open()
    assert settled(page, lambda: title.inner_text(), lambda got: got == page_text(page, "apartments.title"))[0], title.inner_text()
    assert page.locator("#rooms-bar .cube-entry, #rooms-bar .sec-menu").count() == 0, "no entry, no list"
    assert page.locator("#rooms-bar .page-bar").evaluate("(b) => getComputedStyle(b).position") == "static", "not kept at the top"
    show_cubes(page, TWO_FIRST)
    ok, after = settled(page, lambda: the_row(page), lambda r: r == before)
    assert ok, f"as before: {before} {after}"
    assert title.inner_text() == page_text(page, "home.title")


def choice_values(page):
    """The values of the apartments' choice's entries, in order."""
    return page.evaluate("[...document.querySelectorAll('#apartment-menu .menu-items button[data-value]')].map((b) => b.dataset.value)")


def test_a_limited_users_choice_holds_its_apartments_and_no_cube(new_context, guard, watch, case, after_pages):
    """A guest with two current stays is offered its two apartments and no
    other entry: no Cube, no way to the Cubes, no search and no server."""
    s = GuestSet(case, after_pages)
    s.stay(0)
    s.stay(1)
    page = s.page(new_context, guard, watch)
    page.locator("#stay-choice").wait_for()
    asked = sent_requests(page, "GET", "**/api/v1/apartments")
    page.reload()
    page.locator("#stay-choice").wait_for()
    apartment_item(page, s.uid(1)).wait_for(state="attached")
    sign_out_asked(page)
    sign_in(page, s.name, GUEST_PASSWORD, wait="scoped")
    apartment_item(page, s.uid(1)).wait_for(state="attached")
    expert(page)
    assert page.locator(".cube-reset, .factory-reset").count() == 0, "no factory reset for a limited user"
    expert(page, False)
    assert sorted(choice_values(page)) == sorted("apt:" + s.uid(i) for i in (0, 1)), choice_values(page)
    assert page.locator("#apartment-menu .menu-items button").count() == 2, "nothing else to press"
    choose_apartment(page, s.uid(1))
    assert page.locator("#apartment-choice .picker-label").inner_text() == "Stay1"
    assert not asked, f"a limited user asks for no list of apartments: {[r.url for r in asked]}"


def test_there_is_no_choice_without_an_apartment(page, case):
    """A holder of apartments with none in the list has no choice in the
    header."""
    safe_route(page, "**/api/v1/apartments", lambda route: route.fulfill(status=200, content_type=JSON, body="[]"))
    with page.expect_response(lambda r: r.url.endswith("/api/v1/apartments")):
        page.evaluate("MassimoParts.header.loadApartments()")
    frames(page)
    assert page.locator("#apartment-menu").count() == 0


@pytest.mark.parametrize("loads", ["all", "one"])
def test_a_cubes_pages_left_show_the_apartment_again(page, case, after_pages, cubes, loads):
    """With an apartment shown, Cube settings, the log with a Cube chosen and
    the page Room settings of a Cube are opened and left: Home shows the
    apartment again, its stream open, and no Cube's card."""
    view = View(page, case, after_pages)
    if loads == "one":
        loads_one(page)
    view.open()

    def shown(after):
        show_view(page, "tiles")
        apartment_tile(page, LOFT).wait_for()
        assert wait_until(page, f"state.apt && state.apt.uid === '{view.uid}' && state.roomsOf === 'apt:{view.uid}' && state.aptEventsOpen", 10), after
        assert page.locator("#rooms .cube-card[data-cube]:not(.hidden)").count() == 0, f"{after}: no Cube's card"
        assert page.locator("#apartment-choice .picker-label").inner_text() == "Casa", after

    show_view(page, "cube")
    pick_page_cube(page, TWO_SECOND)
    assert wait_until(page, f"state.serial === '{TWO_SECOND}'", 10), "Cube settings has that Cube"
    shown("after Cube settings")
    show_view(page, "log")
    page.evaluate("(s) => { chooseCube(s); }", TWO_FIRST)
    assert wait_until(page, f"state.serial === '{TWO_FIRST}'", 10), "chosen on the log"
    shown("after the log's choice")
    page.evaluate(f"location.hash = '#roomsettings?cube={TWO_FIRST}'")
    page.locator("#roomsettings [data-card]").first.wait_for()
    shown("after Room settings")


def test_a_cubes_card_asked_for_leaves_the_apartment(page, case, after_pages, cubes):
    """A Cube's card asked for with an apartment shown, as the problem list, a
    room opened from the log or a message does: the Cubes' cards are back,
    that card in view."""
    view = View(page, case, after_pages)
    view.open()
    page.evaluate("(s) => { MassimoParts.rooms.showCard(s); }", TWO_SECOND)
    assert wait_until(page, "!state.apt && state.roomsOf === state.serial", 10), "the apartment is left"
    card = page.locator(f".cube-card[data-cube='{TWO_SECOND}']")
    card.wait_for(state="visible")
    assert apartment_card(page).count() == 0
    assert wait_until(page, f"(() => {{ const b = document.querySelector('.cube-card[data-cube=\"{TWO_SECOND}\"]').getBoundingClientRect(); "
                            "return b.top < innerHeight && b.bottom > 0; })()", 10), "that card in view"


def test_a_rooms_disk_in_the_problem_list_leaves_the_apartment(page, case, after_pages):
    """A problem chosen in the header's list with an apartment shown, here the
    disk of a Cube's room with an unsaved form: the Cubes' cards are back and
    the focus is in that form, with what was typed."""
    view = View(page, case, after_pages)
    expert(page)
    try:
        room = vwt_room(page)
        form = open_vwt(page, room)
        assert wait_until(page, "!!state.details[devicePath(state.roomsOf, state.rooms.find((x) => x.vwt).vwt)]", 5), "the virtual thermostat's detail loads"
        frames(page)
        form.locator("input[name=rf_address]").fill("0a0101")
        page.locator(in_tile(room, ".temp-block")).first.click()
        view.open()
        page.locator("#cube-problems .problems-sum").click()
        disk = page.locator("#cube-problems .problems-list .problem-action")
        assert disk.count() == 1, f"the room's disk: {disk.all_text_contents()}"
        disk.click()
        assert wait_until(page, "!state.apt && state.roomsOf === state.serial", 10), "the apartment is left"
        field = json.dumps(in_tile(room, ".device.virtual form.vwt-settings input[name=rf_address]"))
        assert wait_until(page, f"document.activeElement?.closest('form.vwt-settings') === document.querySelector({field})?.closest('form') "
                                f"&& !!document.activeElement.closest('form.vwt-settings')", 5), "the focus in that form"
        assert page.evaluate(f"document.querySelector({field}).value") == "0a0101", "with what was typed"
        assert page.locator(in_tile(room)).is_visible() and apartment_card(page).count() == 0
        open_vwt(page, room).locator(".form-reset").click()
    finally:
        expert(page, False)


def test_a_holder_of_apartments_has_the_choice_from_the_start(page, case, watch, after_pages):
    """The apartments' list is read at a start of the page and at a sign-in,
    without the choice having been opened."""
    View(page, case, after_pages)
    watch.expected.append(("/api/v1/me", 401))
    with page.expect_request("**/api/v1/apartments"):
        page.reload()
    page.locator("#apartment-menu").wait_for(state="attached")
    sign_out_asked(page)
    with page.expect_request("**/api/v1/apartments"):
        sign_in(page, key=True)
    page.locator("#apartment-menu").wait_for(state="attached")
