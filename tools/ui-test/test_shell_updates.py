# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page's chrome as parts (AP UiParts, Block 14): the pages, ☰ and
the settings pages' rows follow what the page holds without taking from
the user what it holds, and without reading more than the plain page
read.

The pages shown are a signal (ui/src/shared/pages.ts): a part that read
the page shown in a drawing or an effect would follow it and could read
again at each change of page. The regions ask MassimoParts.pages.isShown, which follows
nothing; the first test counts every read of each showing of every page
against what the page before the store read. Rooms shown from another
page polls, its rooms with it, and starts the poll anew, so that its
next run comes a whole interval later; Rooms shown again, and the
page's start, read nothing more (AP ServerLimits, D17-A). The rows (ui/src/chrome/
Bar.tsx) keep their sections menu through who is in read again, and the
row of the page shown alone gives the cards' scroll margin its height."""
from collections import Counter

import pytest

from conftest import URL, api_call, server_holds_settings, clear_user, operator_key
from helpers import (open_add_user, OPERATOR_PASSWORD, QUIET_JS, Device, answered, api_reads, choose_dots, config_tab, frames, held_poll, held_stream, hold, load_cubes,
                     open_personal_page, pause_clock, released, request_taken, route_matches, safe_route, scaled_ms, scroll_settled,
                     sent_requests, settled, show_view, unhold, wait_held, wait_rooms, wait_started, wait_until, sign_in, own_page,
                     expert, in_tile, open_vwt, vwt_room)

# The walk: every page with a row and Rooms, twice.
WALK = ("system", "maint", "info", "me", "cube", "tiles") * 2

# What each showing of WALK reads under /api/v1/, path by path with its
# count, on a page just loaded with the test's fixture, the poll held:
# taken from the page before the pages' store (the tree of AP UiParts'
# Block 13, an export of it, 2026-11-21), the same in 1100-en and 390-de
# and in each of three walks of a page but for the Cube's devices, read
# at the first showing of Cube settings alone; since UiParts D216 Cube
# settings' pairing takes the Cube seen last's rooms from the page's own,
# state.rooms, where it read them again at each showing; since AP
# BackupWatch D6-A System settings also reads the Cubes not served
# that keep backups, backups/unserved, at each showing; since AP
# ServerBackup's Block 3 Maintenance reads the Cubes' backups,
# Cube backups being its card; since its Block 4 the server's backups,
# their targets and their keys, Server backups being its card, and at
# its first showing the kinds of target, which change only with the
# server; since AP IncidentTools v1.1's Block 11 (D24-A) that card reads
# the log's alerts too, once at each showing, for its warning of a removal
# of all passwords (for a holder of audit, as the walk's owner is);
# since AP ServerLimits D17-A Rooms shown from another page
# polls, the Cubes, the log's alerts and the Cube's rooms and devices
# (ROOMS_SHOWN; its version read, /healthz, is not under /api/v1/), and
# starts the poll anew; since AP Apartments' Block 4 System settings
# reads the apartments, and for the Apartments card's room picker the
# Cubes and each added Cube's rooms, at each showing; since its Block 8
# the Cubes card's proxy switch reads the settings once more, for
# proxy.enabled and its fixed_by, at each showing of System settings.
# AP HouseSettings' Block 8 has a Cube's backups read with its restore,
# the one that runs or ran last. Since AP HeatSource's Block 6 Rooms' poll
# reads the heating units too while the server holds none, as here.
SERVER_BACKUPS = {"server-backups": 1, "server-backup-keys": 1, "server-backup-targets": 1}
ROOMS_SHOWN = {"cubes": 1, "cubes/KEQ0000100/devices": 1, "cubes/KEQ0000100/rooms": 1, "log/alerts": 1, "units": 1}
READS = (
    ("system", {"apartments": 1, "cubes": 1, "cubes/KEQ0000100/rooms": 1, "integrations": 1, "integrations/found": 1, "login/providers": 1, "providers": 1, "roles": 1, "settings": 3,
                "users": 2}),
    ("maint", {"backups/unserved": 1, "cubes/KEQ0000100/backups": 1, "cubes/KEQ0000100/restore": 1, "log/alerts": 1, "reboot": 1, "restart": 1, "settings": 2, "update": 1, **SERVER_BACKUPS,
               "server-backup-targets/kinds": 1}),
    ("info", {"config": 1, "store": 1, "system": 1}),
    ("me", {"login/providers": 1, "me/preferences": 1, "me/push": 1, "me/profile": 1, "me/profile/identities": 1, "me/profile/tokens": 1}),
    ("cube", {"cubes/KEQ0000100/backups": 1, "cubes/KEQ0000100/restore": 1, "cubes/KEQ0000100/devices": 1, "cubes/KEQ0000100/pairing": 1, "cubes/KEQ0000100/proxy/reset-window": 1}),
    ("tiles", ROOMS_SHOWN),
    ("system", {"apartments": 1, "cubes": 1, "cubes/KEQ0000100/rooms": 1, "integrations": 1, "integrations/found": 1, "login/providers": 1, "providers": 1, "roles": 1, "settings": 3,
                "users": 2}),
    ("maint", {"backups/unserved": 1, "cubes/KEQ0000100/backups": 1, "cubes/KEQ0000100/restore": 1, "log/alerts": 1, "reboot": 1, "restart": 1, "settings": 2, "update": 1, **SERVER_BACKUPS}),
    ("info", {"config": 1, "store": 1, "system": 1}),
    ("me", {"login/providers": 1, "me/preferences": 1, "me/push": 1, "me/profile": 1, "me/profile/identities": 1, "me/profile/tokens": 1}),
    ("cube", {"cubes/KEQ0000100/backups": 1, "cubes/KEQ0000100/restore": 1, "cubes/KEQ0000100/pairing": 1, "cubes/KEQ0000100/proxy/reset-window": 1}),
    ("tiles", ROOMS_SHOWN),
)

# The page's own requests counted while they run: fetch wrapped once.
INFLIGHT = """() => { if (window.__shellInflight !== undefined) return; window.__shellInflight = 0; const f = window.fetch;
  window.fetch = function (...a) { window.__shellInflight++; return f.apply(this, a).finally(() => { window.__shellInflight--; }); }; }"""
# Settled: no request of the page's own running for 200 ms, within the
# milliseconds given (helpers.QUIET_JS).
SETTLED = "(ms) => (%s)(() => window.__shellInflight, 4, ms)" % QUIET_JS


def test_pages_read_at_each_showing_what_they_read(page, case):
    """Every page with a row and Rooms shown in turn, twice, the poll
    and the server's events held: each showing reads under /api/v1/ what
    the page before the pages' store read, path for path, and nothing
    more at a change of page, but Rooms, which polls, its rooms with it,
    and starts the poll anew, held again after it (AP ServerLimits,
    D17-A); no other page starts it. A forward guard: the page before the store passes it too,
    from which READS was taken, Rooms' poll aside, and the factory reset
    window's read on Cube settings (AP ProxyLimits, Block 3)."""
    page.evaluate(INFLIGHT)
    show_view(page, "tiles")
    assert page.evaluate(SETTLED, scaled_ms(5)), "Rooms comes to rest"
    got, cur = [], []

    def note(r):
        if r.method == "GET" and "/api/v1/" in r.url:
            cur.append(r.url.split("/api/v1/", 1)[1].split("?")[0])

    page.on("request", note)
    try:
        with held_poll(page) as poll, held_stream(page):
            for view in WALK:
                cur.clear()
                show_view(page, view)
                assert page.evaluate(SETTLED, scaled_ms(5)), f"{view} comes to rest"
                got.append((view, dict(Counter(cur)), poll.again()))
    finally:
        page.remove_listener("request", note)
    for (view, want), (_, reads, anew) in zip(READS, got):
        assert reads == want, f"{view}: read {reads}, the page before the store read {want}"
        assert anew == (view == "tiles"), f"{view}: the poll started anew {anew}, as Rooms shown from another page alone starts it"


# The page's reads of the Cube seen last's rooms and of its devices
# (fetchRooms of app.js), and the poll's of the Cubes, the log's alerts
# and the version (poll, checkVersion of header.js).
ROOMS_READ = "**/api/v1/cubes/*/rooms?devices=all"
DEVICES_READ = "**/api/v1/cubes/*/devices?devices=real"
CUBES_READ = "**/api/v1/cubes"
ALERTS_READ = "**/api/v1/log/alerts*"
VERSION_READ = "**/healthz"
# A room's name the rooms' read gives while another page is shown,
# which no event tells the page.
AWAY = "Renamed while away"


def renamed(rid):
    """A change of the rooms' read (Reads.change) that names the room rid
    AWAY."""
    def rename(rooms):
        for r in rooms or []:
            if r.get("id") == rid:
                r["name"] = AWAY
        return rooms
    return rename


def tile_name(page, rid):
    """The name the room rid's tile shows."""
    return page.evaluate("(rid) => document.querySelector(`#rooms .room[data-id=\"${rid}\"] .room-name`)?.textContent ?? null", rid)


@pytest.mark.parametrize("way", ["button", "back"])
def test_rooms_shown_from_another_page_polls(page, case, reads, way):
    """Rooms shown from Maintenance, by its button or the browser's back,
    polls once, the rooms with it, as Refresh now does: the Cubes, the
    log's alerts, the version, the Cube's rooms and its devices, each read
    once, and starts the poll anew (AP ServerLimits, D17-A); a room renamed
    in the rooms' read while Maintenance was shown, which no event tells
    the page, is named so on its tile. Fails on the page before, where
    showing Rooms read nothing and the tile kept the old name until the
    next event or reload, and on the first tree of the block, which read
    the rooms alone and so put the poll's own reads off."""
    rid = page.evaluate("state.rooms[0].id")
    before = tile_name(page, rid)
    assert before and before != AWAY, f"the tile named as the server names it: {before!r}"
    show_view(page, "maint")
    answered(page)
    reads.change(ROOMS_READ, renamed(rid))
    try:
        with held_stream(page):  # the server's own events, which would read the rooms or the Cubes, held while the reads are counted
            sent = {what: sent_requests(page, "GET", pattern) for what, pattern in (
                ("the Cubes", CUBES_READ), ("the alerts", ALERTS_READ), ("the version", VERSION_READ),
                ("the rooms", ROOMS_READ), ("the devices", DEVICES_READ))}
            timer = page.evaluate("state.pollTimer")
            if way == "button":
                show_view(page, "tiles")
            else:
                page.go_back()
                page.locator("#rooms").wait_for(state="visible")
            answered(page)
            counts = {what: len(got) for what, got in sent.items()}
        assert counts == dict.fromkeys(sent, 1), f"one poll, the rooms with it: {counts}"
        assert page.evaluate("state.pollTimer") != timer, "the poll started anew"
        assert settled(page, lambda: tile_name(page, rid), lambda n: n == AWAY)[0], f"the tile named as read: {tile_name(page, rid)!r}"
    finally:
        reads.clear(ROOMS_READ)


def test_rooms_shown_again_reads_nothing(page, case):
    """Rooms' button while Rooms is shown reads no rooms and leaves the
    poll as it runs: the tiles follow the stream while they are shown, and
    Refresh now is the read asked for. The end is a read of the page's own
    through the same route after the click, the one read counted. A
    forward guard: the page before passes it; a page that read at every
    showing of Rooms fails it."""
    answered(page)
    with held_stream(page):  # the server's own events, which would read the rooms, held while the reads are counted
        rooms = sent_requests(page, "GET", ROOMS_READ)
        timer = page.evaluate("state.pollTimer")
        show_view(page, "tiles")
        page.evaluate("loadRooms()")
        answered(page)
        n = len(rooms)  # counted before the held events go
    assert n == 1, f"the page's own read alone: {n}"
    assert page.evaluate("state.pollTimer") == timer, "the poll as it ran"


@pytest.mark.clock
def test_the_poll_comes_an_interval_after_rooms_shown(page, case):
    """Under the paused clock, the poll started on Maintenance, Rooms shown
    half an interval later: a poll at once, none at the interval the poll
    ran at, and the next a whole interval after Rooms was shown (AP
    ServerLimits, D17-A). Fails on the page before, whose poll came at its
    old pace, half an interval after Rooms was shown, and none in the last
    window; and on the first tree of the block, whose Rooms read no Cubes,
    putting the poll off by a whole interval without a poll."""
    show_view(page, "maint")
    answered(page)
    cubes = sent_requests(page, "GET", CUBES_READ)
    pause_clock(page)
    try:
        with held_stream(page):  # the server's own events, which would read the Cubes, held while the reads are counted
            every = page.evaluate("state.settings.poll") * 1000
            page.evaluate("startPolling()")  # the poll's next run an interval from now
            page.clock.run_for(every // 2)
            n = len(cubes)
            show_view(page, "tiles")
            answered(page)
            assert len(cubes) == n + 1, f"a poll as Rooms is shown: {len(cubes) - n}"
            n = len(cubes)
            page.clock.run_for(every // 2 + 1000)  # past the old pace's run
            answered(page)
            with page.expect_request(lambda r: r.method == "GET" and route_matches(CUBES_READ, r.url), timeout=scaled_ms(5)):
                page.clock.run_for(every // 2)  # past a whole interval after Rooms shown
            answered(page)
            assert len(cubes) == n + 1, f"one poll, an interval after Rooms shown, none at the old pace: {len(cubes) - n}"
    finally:
        page.clock.resume()


def test_the_start_reads_the_rooms_once(page, case):
    """The page's start on Rooms reads the rooms once, the Cube's rooms and
    its devices, as before: Rooms shown at the start, from no other page,
    adds no read (AP ServerLimits, D17-A). A forward guard: the page
    before passes it; a page that read at every showing of Rooms fails
    it."""
    rooms, devices = sent_requests(page, "GET", ROOMS_READ), sent_requests(page, "GET", DEVICES_READ)
    page.reload()
    wait_started(page, api_reads(page))
    assert wait_until(page, "state.eventsOpen", 10), "the page started, its stream open"
    answered(page)
    assert (len(rooms), len(devices)) == (1, 1), f"the rooms and the devices read once each: {len(rooms)}, {len(devices)}"


# The reads of the roles, which System settings' roles card and the user
# list's role choice both want, of the kinds of server backup target,
# which Server backups reads once, of the sign-in providers, which My
# profile reads where the page holds none, and of the fake Cube's own
# entry, which has its daylight-saving rules (loadTimeZone of app.js).
ROLES_READ = "**/api/v1/roles"
KINDS_READ = "**/api/v1/server-backup-targets/kinds"
PROVIDERS_READ = "**/api/v1/login/providers"
CUBE_READ = "**/api/v1/cubes/KEQ0000100"


@pytest.mark.parametrize("answer", ["roles", "failure"])
def test_the_roles_that_come_last_are_read_once(page, case, watch, answer):
    """System settings shown with the roles' read held back until the user
    list's own reads, the users and then the sign-in providers, are
    answered: the roles are asked for once, the user list taking the
    roles card's read under way for its role choice (AP SteadyTests v2.11,
    Block 28, D117-A). What that read answers reaches the choice; where it
    fails, the roles card says why, the choice offers the default roles and
    nothing asks again. Fails on the page before, whose user list asked for
    the roles a second time wherever the card's read had not been answered
    by then, as test_pages_read_at_each_showing_what_they_read met it
    once."""
    answered(page)
    held, sent = [], []
    hold(page, ROLES_READ, "GET", held, sent)
    try:
        with request_taken(page, "/api/v1/login/providers"):  # asked for once the users are in
            show_view(page, "system")
        assert wait_held(page, held), "the roles asked for"
        answered(page, held=held)  # whatever the user list asks for after the providers is asked for
        assert len(held) == 1, f"the roles asked for once, the user list taking the read under way: {len(held)}"
        open_add_user(page)
        if answer == "roles":
            got = api_call("GET", "api/v1/roles")
            got["roles"].append(dict(got["roles"][-1], key="onlyhere", name="Only here"))  # a role this answer alone holds
            released(page, held[0], json=got)
            page.locator("#user-new-role option[value='onlyhere']").wait_for(state="attached")
        else:
            watch.expected.append(("/api/v1/roles", 500))
            released(page, held[0], status=500, json={"error": "no roles today"})
            page.locator("#roles-msg", has_text="no roles today").wait_for()
            page.locator("#user-new-role option[value='manager']").wait_for(state="attached")
        page.locator(".user-panel[data-name='operator']").wait_for()
        assert not page.locator("#users-msg").inner_text(), "the user list says no failure of its own"
        answered(page, held=held)
        assert len(held) == 1, f"nothing asked again after the answer: {len(held)}"
        page.locator("#user-new .form-cancel").click()
    finally:
        page.unroute(ROLES_READ)


@pytest.mark.parametrize("view, read", [("maint", KINDS_READ), ("cube", DEVICES_READ), ("me", PROVIDERS_READ)],
                         ids=["kinds", "devices", "providers"])
def test_a_page_shown_again_takes_the_read_under_way(page, case, view, read):
    """A page shown, left for System info and shown again while a read it
    makes only where it holds nothing of it is still unanswered,
    Maintenance's kinds of server backup target, Cube settings' devices
    and My profile's sign-in providers, of which the test's server has
    none, so that the page holds none: the read under way is taken, not
    made again (AP SteadyTests v2.11, Block 28, and v2.12, Block 29;
    sharedReader of ui/src/shared/burst.ts). Fails on the page before,
    which asked at every showing until an answer had come."""
    answered(page)
    held, sent = [], []
    with held_poll(page), held_stream(page):  # neither reads the Cube's devices meanwhile
        hold(page, read, "GET", held, sent)
        try:
            show_view(page, view)
            assert wait_held(page, held), "asked for as the page is shown"
            show_view(page, "info")
            show_view(page, view)
            answered(page, held=held)
            assert len(held) == 1, f"asked for once, the read under way taken: {len(held)}"
            released(page, held[0])
        finally:
            page.unroute(read)


def offset_shown(page, device):
    """The offset the device's row (helpers.Device) shows, "" before the
    device's configuration came, None without the row."""
    return page.evaluate("""(sel) => [...document.querySelectorAll(sel + " .device-vals .cell")]
      .find((c) => c.querySelector(".k")?.textContent === t("val.offset"))?.querySelector(".num").textContent ?? null""", device.selector)


def test_a_row_drawn_again_takes_the_read_under_way(page, case, reads):
    """A thermostat's row asks for the device's configuration, and the
    rooms are read again while that read is unanswered, which draws the
    row with its device anew, as a report of the device does: the read
    under way is taken, not made again, and the row shows the offset once
    it is answered (AP SteadyTests v2.12, Block 29, D118-B; deviceDetail
    of app.js). Fails on the page before, which asked again at every
    drawing until an answer had come."""
    device = Device(page, reads)
    read = "**/api/v1/cubes/*/devices/" + device.serial
    answered(page)
    held, sent = [], []
    with held_poll(page), held_stream(page):  # neither draws the row again by itself
        hold(page, read, "GET", held, sent)
        try:
            device.open()
            assert wait_held(page, held), "the row asks for the device's configuration"
            page.evaluate("loadRooms()")
            answered(page, held=held)
            assert len(held) == 1, f"asked for once, the read under way taken: {len(held)}"
            released(page, held[0])
            ok, got = settled(page, lambda: offset_shown(page, device), bool)
            assert ok, f"the row shows the offset read: {got!r}"
        finally:
            page.unroute(read)


class OffsetSaved:
    """A thermostat's offset saved in its room's configuration, a write
    that changes a device as
    test_a_configuration_read_before_a_write_is_not_kept takes one. read
    is the address of the device's configuration, which answers before
    until the write and after once it is made; send makes the write, a
    method of the address written, which is answered with answer, so that
    nothing reaches the server; shown is what the device's row says, want
    once it says what after does."""

    method, answer = "PUT", {"ok": True, "devices": []}  # taken, and nothing sent to the Cube

    def __init__(self, page, reads):
        self.page, self.device = page, Device(page, reads)
        self.read = "**/api/v1/cubes/*/devices/" + self.device.serial
        self.written = self.read + "/config"
        self.before = api_call("GET", "api/v1/cubes/KEQ0000100/devices/" + self.device.serial)
        kind = "thermostat" if "thermostat" in self.before else "wall_thermostat"
        old = self.before[kind]["temp_offset"]
        self.offset = old - 0.5 if old > 0 else old + 0.5
        self.after = dict(self.before, **{kind: dict(self.before[kind], temp_offset=self.offset)})
        self.want = page.evaluate("(v) => (v > 0 ? '+' : '') + fmtNum(v, 1)", self.offset)

    def show(self):
        """The device's row drawn, in its tile's device list."""
        self.device.open()

    def ask(self):
        """Has the row ask for the configuration: drawn for the first time."""
        self.show()

    def form(self):
        """The device's form in its room's configuration, and its offset's field."""
        room = self.page.evaluate("(rf) => state.rooms.find((r) => r.devices.some((d) => d.rf_address === rf)).id", self.device.rf)
        config_tab(self.device.tile, "devices")
        field = self.page.locator('[id$="-%s-%s-temp_offset"]' % (room, self.device.rf))
        return self.device.tile.locator(".cfg-device", has=field), field

    def send(self):
        form, field = self.form()
        field.fill(str(self.offset))
        form.locator("button[type=submit]").click()

    def shown(self):
        return offset_shown(self.page, self.device)

    def close(self):
        """The device list closed, its rows gone."""
        self.device.tile.locator(".tile-info").click()
        self.device.row.wait_for(state="detached")


class Removed(OffsetSaved):
    """The thermostat removed in its room's configuration, sent to the
    address its configuration is read at. The rooms the page reads
    afterwards still have it, as they have one paired again at once, whose
    configuration is after."""

    method, answer = "DELETE", {}

    def __init__(self, page, reads):
        super().__init__(page, reads)
        self.written = self.read

    def send(self):
        form, _ = self.form()
        choose_dots(form, ".remove-device")
        form.locator(".confirm-yes").click()


class VirtualSaved(OffsetSaved):
    """A virtual wall thermostat's settings saved in its room's device
    list, its row, which has drawn them once, reading them again meanwhile.
    The method is chosen anew; after has it, and a radio address besides,
    as another client's save would leave it, which the form shows only
    once it has taken what was read after the write."""

    answer = {}

    def __init__(self, page, reads):
        self.page, self.room = page, vwt_room(page)
        self.read = self.room["path"]
        self.written = self.read + "/config"
        self.before = api_call("GET", self.read.removeprefix("**/"))
        settings = self.before.get("settings") or {}
        self.chosen = "median" if settings.get("temp_method") == "mean" else "mean"
        self.want = "0a0101"
        assert settings.get("rf_address") != self.want, f"the address read after the write is another one: {settings}"
        self.after = dict(self.before, settings=dict(settings, temp_method=self.chosen, rf_address=self.want))
        expert(page)
        self.show()
        page.locator(in_tile(self.room, ".device.virtual select[name=temp_method]:enabled")).wait_for()  # read once: the form takes input

    def show(self):
        return open_vwt(self.page, self.room)

    def ask(self):
        """The settings forgotten and the rooms read again, as after a write elsewhere."""
        self.page.evaluate("() => { forgetDetails(); return loadRooms(); }")

    def send(self):
        form = self.show()
        form.locator("select[name=temp_method]").select_option(self.chosen)
        form.locator("button[type=submit]").click()

    def shown(self):
        return self.page.evaluate("(sel) => document.querySelector(sel)?.value ?? null",
                                  in_tile(self.room, ".device.virtual input[name=rf_address]"))

    def close(self):
        self.page.locator(in_tile(self.room, ".tile-info")).click()
        self.page.locator(in_tile(self.room, ".device.virtual")).wait_for(state="detached")


@pytest.mark.parametrize("late", ["first", "last"])
@pytest.mark.parametrize("write", [OffsetSaved, Removed, VirtualSaved], ids=["offset", "removal", "virtual"])
def test_a_configuration_read_before_a_write_is_not_kept(page, case, reads, write, late):
    """A write that changes a device while a read of its configuration that
    its row asked for is still unanswered: a thermostat's offset saved in
    its room's configuration, the thermostat removed there, and a virtual
    wall thermostat's settings saved in its room's device list. The
    configuration is then read anew, and the row shows what that read
    answers, whether the old read is answered before it or only after it;
    what the old read answers is neither shown nor kept (AP SteadyTests
    v2.12, Block 29, D118-B, and v2.14, Block 31, D121-B; deviceDetail and
    forgetDetails of app.js). Each fails where its write has nothing
    forgotten (ui/src/rooms: configuration.ts, send.ts, Devices.tsx): the
    read under way is then taken for one made after the write, and nothing
    is asked anew."""
    w = write(page, reads)
    answered(page)
    held, writes, sent = [], [], []
    with held_poll(page), held_stream(page):  # neither reads the device or draws its row by itself
        hold(page, w.read, "GET", held, sent)
        hold(page, w.written, w.method, writes, sent, fallback=True)
        try:
            w.ask()
            assert wait_held(page, held), "the row asks for the device's configuration"
            w.send()
            assert wait_held(page, writes), "the write is on its way"
            released(page, writes[0], json=w.answer)
            if late == "first":
                released(page, held[0], json=w.before)
            w.show()
            assert wait_held(page, held, n=2), "the configuration asked for anew after the write"
            released(page, held[1], json=w.after)
            if late == "last":
                released(page, held[0], json=w.before)
            ok, got = settled(page, w.shown, lambda v: v == w.want)
            assert ok, f"the row shows what was read after the write, {w.want}: {got!r}"
            w.close()
            w.show()  # drawn anew from what the page keeps
            answered(page, held=held)
            ok, got = settled(page, w.shown, lambda v: v == w.want)
            assert ok, f"and keeps it, {w.want}: {got!r}"
            assert len(held) == 2, f"read once before the write and once after it: {len(held)}"
        finally:
            unhold(page, w.written, writes)
            page.unroute(w.read)


def test_loads_of_the_cubes_that_overlap_read_the_time_zone_once(page, case):
    """The page loaded anew, the read of the Cube seen last's daylight-saving
    rules that its start makes held, and a second load of the Cubes made
    meanwhile, as the poll or an event of the stream makes it: the rules
    are asked for once, the second load taking the read under way (AP
    SteadyTests v2.12, Block 29, D118-B; loadTimeZone of app.js). Fails
    on the page before, whose every load asked until an answer had come."""
    answered(page)
    held, sent = [], []
    hold(page, CUBE_READ, "GET", held, sent)
    try:
        page.reload()
        assert wait_held(page, held), "the page's start asks for the rules"
        page.evaluate("() => { loadCubes(); }")
        answered(page, held=held)
        assert len(held) == 1, f"asked for once, the read under way taken: {len(held)}"
        released(page, held[0])
        wait_started(page, api_reads(page))
        assert wait_until(page, "!!state.tz['KEQ0000100']?.winter", 5), "the rules kept"
    finally:
        page.unroute(CUBE_READ)


@pytest.mark.parametrize("answer", ["none", "failure", "unheard"])
def test_a_cube_without_daylight_saving_rules_is_asked_once(page, case, watch, answer):
    """The page loaded anew while the Cube's own entry gives no
    daylight-saving rules, then three loads of the Cubes, as the poll
    makes them. A connected Cube without a configuration has no rules:
    the start asks, and no load after it. A read that fails, and an entry
    without a configuration while the Cube is not connected, which the
    server has not read yet, say nothing about the rules: every load asks
    again, and the rules are kept once they come (AP SteadyTests v2.12,
    Block 29, D118-B; loadTimeZone of app.js). The first fails on the page
    before, which asked a Cube without rules at every load; the others it
    passes."""
    entry = api_call("GET", "api/v1/cubes/KEQ0000100")
    assert entry["connected"] and entry["config"]["tz_winter"], "the fake Cube connected, with its rules"
    bare = {k: v for k, v in entry.items() if k != "config"}
    answers = {"none": {"json": bare}, "failure": {"status": 500, "json": {"error": "no rules today"}},
               "unheard": {"json": dict(bare, connected=False)}}
    if answer == "failure":
        watch.expected.append(("/api/v1/cubes/KEQ0000100", 500))
    asked = []

    def handle(route):
        asked.append(route.request.url)
        route.fulfill(**answers[answer])

    answered(page)
    safe_route(page, CUBE_READ, handle)
    try:
        page.reload()
        wait_started(page, api_reads(page))
        assert wait_until(page, "state.eventsOpen", 10), "the page started, its stream open"
        with held_poll(page), held_stream(page):  # no load of the Cubes but the test's
            answered(page)
            start = len(asked)
            assert start, "the page's start asks for the rules"
            for _ in range(3):
                load_cubes(page)
            assert len(asked) - start == (0 if answer == "none" else 3), f"{answer}: asked {len(asked) - start} times in three loads"
    finally:
        page.unroute(CUBE_READ)
    if answer != "none":
        load_cubes(page)
        assert wait_until(page, "!!state.tz['KEQ0000100']?.winter", 5), "the rules kept once they come"


def test_sections_menu_kept_through_who_is_in_and_the_language(page, case):
    """The personal page's sections menu open, the focus on My settings'
    item: who is in read again, as at every sign-in and change of the
    user, and the language applied again keep the menu open, the item the
    element it was, with the focus. The plain row emptied the menu and
    filled it anew at both (pageBar), and the item had gone."""
    show_view(page, "me")
    menu = page.locator("#me .sec-menu")
    menu.locator("summary").click()
    item = menu.locator(".toc-link[data-target='prefs']")
    item.focus()
    page.evaluate("window.__shellItem = document.querySelector(\"#me .sec-menu .toc-link[data-target='prefs']\")")
    for read in ("loadMe()", "applyLanguage()"):
        page.evaluate(f"(async () => {{ await {read}; }})()")
        frames(page)  # the row drawn again after the read
        assert page.evaluate("window.__shellItem.isConnected"), f"the item the element it was after {read}"
        assert page.evaluate("document.activeElement === window.__shellItem"), f"with the focus after {read}"
        assert menu.get_attribute("open") is not None, f"the menu open after {read}"
    page.keyboard.press("Escape")
    show_view(page, "tiles")


# Changes of page, each order of the rows on the page among them: from
# the page whose row the page holds later to the one it holds earlier and
# back, as the rows' observers report.
CHANGES = (("info", "system"), ("system", "me"), ("me", "maint"), ("cube", "info"))
SECTIONS = {"system": "#system", "me": "#me", "maint": "#maint-page", "info": "#info-page", "cube": "#cube-page"}


def test_the_cards_come_to_rest_below_the_row_after_a_change_of_page(page, case):
    """After each change of page, the cards' scroll margin (--bar-h) is the
    height of the row of the page shown, and an item of its sections menu
    brings a card with room below it to rest with its head below the row.
    Every row wrote its
    height there, a hidden one 0, in the order they were made, so that
    after some changes the 0 of the page left came last and the card's
    head went under the row: from Personal settings to Maintenance on
    the page before Block 14, from System info to System settings on its
    first tree."""
    for before, after in CHANGES:
        show_view(page, before)
        show_view(page, after)
        frames(page)  # the row of the page shown measured
        bar = SECTIONS[after] + " .page-bar"
        got = page.evaluate("(sel) => [getComputedStyle(document.documentElement).getPropertyValue('--bar-h').trim(),"
                            " document.querySelector(sel).offsetHeight + 'px']", bar)
        assert got[0] == got[1], f"{before} → {after}: --bar-h {got[0]}, the row {got[1]}"
        menu = page.locator(SECTIONS[after] + " .sec-menu")
        if not menu.count():
            continue  # System info has no sections menu
        # room below every card, so that the one chosen can come to the top
        page.evaluate("(sel) => { const d = document.createElement('div'); d.className = 'test-spacer'; d.style.height = '3000px';"
                      " document.querySelector(sel).appendChild(d); }", SECTIONS[after])
        menu.locator("summary").click()
        item = menu.locator(".toc-link:visible").nth(1)  # the second: the first is at the top already
        target = item.get_attribute("data-target")
        item.click()
        assert scroll_settled(page), f"{before} → {after}: the menu's scroll comes to rest"
        rest = page.evaluate("([sel, id]) => [document.getElementById(id).getBoundingClientRect().top,"
                             " document.querySelector(sel).getBoundingClientRect().bottom]", [bar, target])
        page.evaluate("document.querySelectorAll('.test-spacer').forEach((e) => e.remove()); window.scrollTo({top: 0, behavior: 'instant'})")
        assert rest[0] >= rest[1] - 1, f"{before} → {after}: {target}'s head at {rest[0]}, under the row ending at {rest[1]}"
    show_view(page, "tiles")


@pytest.mark.cases("1100-de", "390-de")
def test_no_read_of_my_profile_while_signing_out(new_context, case, watch, guard):
    """A sign-out clears who is in for the plain code and the parts in one
    turn, then waits for the signed-out language where it differs from
    the user's (UiParts D211): Personal settings shown in that wait reads
    nothing of My profile, which the parts would read with no name and no
    token (GET api/v1/users/), and the page ends signed out.
    The operator's language is French on a page loaded in German, which
    therefore has not loaded German's table: its file is held through the
    wait. A forward guard on the page before the pages' store, whose
    plain check read state.me."""
    op, op_id = operator_key()
    try:
        clear_user(op)
        page = own_page(new_context, guard, watch)
        page.goto(URL)
        sign_in(page, "operator", OPERATOR_PASSWORD)
        page.evaluate("setSetting('lang', 'fr')")
        # the reload takes the settings the server holds: the operator's French, not the defaults the sign-in pushed,
        # whichever of the reload's read and the push of the change, sent as the page is left, comes first
        server_holds_settings(True, token=op, lang="fr")
        page.reload()  # the operator's French alone loaded, German not
        wait_rooms(page)
        assert wait_until(page, "i18n.lang === 'fr' && !I18N.de", 5), "the page in French, German not loaded"
        users = []
        page.on("request", lambda r: users.append(r.url) if "/api/v1/users/" in r.url or "/api/v1/me/profile" in r.url else None)
        held, sent = [], []
        hold(page, "**/ui/i18n/de.json", "GET", held, sent)
        try:
            page.locator("#nav-menu > summary").click()
            page.locator("#menu-logout").click()
            assert wait_held(page, held), "the sign-out waits for German's table"
            open_personal_page(page)  # in the wait
            page.locator("#me").wait_for(state="visible")
            held[0].continue_()
        finally:
            page.unroute("**/ui/i18n/de.json")
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "the page ends signed out, the sign-in asked for"
        assert not users, f"nothing of My profile read during the sign-out: {users}"
    finally:
        clear_user(op)
        api_call("DELETE", "api/v1/users/operator/tokens/%d" % op_id)


# The chrome's names checked on a page just loaded: an element, the
# attribute or "text" read of it, and the key of its text.
FIRST_NAMES = (
    ("#view-tiles", "aria-label", "nav.rooms"),
    ("#view-tiles", "data-tip", "nav.roomsTitle"),
    ("#top-btn", "aria-label", "page.toTop"),
    ("#menu-log .menu-item-label", "text", "nav.logTitle"),
    ("#menu-cube .menu-item-label", "text", "nav.cubeTitle"),
    ("#menu-system .menu-item-label", "text", "nav.settingsTitle"),
    ("#menu-maint .menu-item-label", "text", "nav.maintTitle"),
    ("#menu-info .menu-item-label", "text", "nav.infoTitle"),
    ("#menu-me .menu-item-label", "text", "nav.userTitle"),
    ("#menu-servers .menu-item-label", "text", "app.selectServer"),
    ("#system .page-switch", "aria-label", "page.switch"),
    ("#system .sec-menu > summary", "aria-label", "page.sections"),
    ("#system .sec-menu > summary", "data-tip", "page.sectionsTitle"),
)


def test_the_chrome_speaks_the_page_language_from_the_start(page, case):
    """On a page just loaded, with no change of page and no change of
    language, the header's buttons, ☰'s entries and a settings page's row
    are named in the page's language: the parts drawn as parts.js loads,
    before any table has come, were not drawn again when the page's
    language had loaded, so that a part drawn again by nothing else kept
    its first drawing: the header's Rooms and back to top were named by
    their texts' keys until a change of page, in English as in German (AP
    UiParts v1.0, Block 14: the first half's fault, found by the second).
    Fails on the page before."""
    wait_rooms(page)
    assert page.evaluate("i18n.lang") == case.lang, "the page in the case's language"
    wrong = page.evaluate("""(names) => names.map(([sel, attr, key]) => {
      const el = document.querySelector(sel);
      const got = !el ? null : attr === "text" ? el.textContent : el.getAttribute(attr);
      return [sel, attr, key, got, t(key)];
    }).filter(([, , key, got, want]) => got !== want || want === key || /\\b(nav|page|app)\\.[A-Za-z]/.test(got || ""))""", [list(n) for n in FIRST_NAMES])
    assert not wrong, "named in the page's language from the start: " + "; ".join(
        f"{sel} {attr} {got!r}, not {want!r}" for sel, attr, key, got, want in wrong) + " (a text, never its key)"


@pytest.mark.cases("1100-de", "390-de")
def test_the_chrome_follows_english_on_a_german_page(page, case):
    """On a page loaded in German, English chosen draws the chrome's names
    in English: the parts took English for the page's language until the
    first change of language, so that a change to English changed nothing
    they read. Fails on the page before."""
    assert wait_until(page, "i18n.lang === 'de'", 5), "the page in German"
    page.evaluate("() => { setSetting('lang', 'en'); changeLanguage('en').then(applyLanguage); }")
    try:
        assert wait_until(page, "i18n.lang === 'en'", 5), "English chosen"
        frames(page)
        assert page.evaluate("document.querySelector('#menu-system .menu-item-label').textContent === t('nav.settingsTitle')"), \
            page.evaluate("document.querySelector('#menu-system .menu-item-label').textContent")
    finally:
        page.evaluate("() => { setSetting('lang', 'auto'); changeLanguage('auto').then(applyLanguage); }")


@pytest.mark.cases("1100-de", "390-de")
def test_a_sign_out_forgets_before_the_language(new_context, case, watch, guard):
    """A sign-out forgets everything of the user who leaves before it waits
    for the signed-out language's table (UiParts D211): in that wait the
    rooms are no longer drawn, the stream is closed, the poll stopped,
    the personal row says nobody and the page shows the tiles; the page
    ends signed out. The operator's language is French on a page loaded
    in German, whose table is held through the wait, as in the test
    above, with System info shown when Sign out is chosen. Fails on
    the page before, which drew the rooms, kept the stream and the poll,
    named the operator and showed System info until the table had
    come."""
    op, op_id = operator_key()
    try:
        clear_user(op)
        page = own_page(new_context, guard, watch)
        page.goto(URL)
        sign_in(page, "operator", OPERATOR_PASSWORD)
        page.evaluate("setSetting('lang', 'fr')")
        # the reload takes the settings the server holds: the operator's French, not the defaults the sign-in pushed,
        # whichever of the reload's read and the push of the change, sent as the page is left, comes first
        server_holds_settings(True, token=op, lang="fr")
        page.reload()  # the operator's French alone loaded, German not
        wait_rooms(page)
        assert wait_until(page, "i18n.lang === 'fr' && !I18N.de && state.eventsOpen", 5), "the page in French, German not loaded, the stream open"
        held, sent = [], []
        hold(page, "**/ui/i18n/de.json", "GET", held, sent)
        try:
            show_view(page, "info")
            page.locator("#nav-menu > summary").click()
            page.locator("#menu-logout").click()
            assert wait_held(page, held), "the sign-out waits for German's table"
            frames(page)
            got = page.evaluate("""() => ({ rooms: document.querySelectorAll('#rooms .room').length, events: !!state.events,
              poll: !!state.pollTimer, signedOut: !document.getElementById('me-line') || !document.getElementById('me-line').textContent,
              tiles: MassimoParts.pages.isShown('tiles') })""")
            assert got == {"rooms": 0, "events": False, "poll": False, "signedOut": True, "tiles": True}, f"in the wait, nothing of the user who left: {got}"
            held[0].continue_()
        finally:
            page.unroute("**/ui/i18n/de.json")
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "the page ends signed out, the sign-in asked for"
    finally:
        clear_user(op)
        api_call("DELETE", "api/v1/users/operator/tokens/%d" % op_id)
