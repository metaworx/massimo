# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A room tile's More menu (AP RoomTile): Eco and Comfort, the room's eco
or comfort temperature (AP RoomMajority, D19-A), each opening a box of
its own that says how long (AP SetpointModes v1.0, Block 5): permanently
in Manual, until the next switch point of the week programme in Auto, or
in a holiday until the holiday's end, which keeps the holiday and says so
in a toast; and Holiday…, which opens the holiday form. The arrow keys
move between the menu's items, and between a box's entries, Escape closes
the one opened last, and closed the menu opens at ArrowDown and
Alt+ArrowDown (AP ServerLimits, D16-A). A room on holiday shows the
holiday's end on More, in the room's problem pill and in the device list;
its tile's tools stay level with AUTO where More wraps under it, and the
device list's values end at the row's right edge (AP RoomsPage v1.0,
Block 2).

Every write is held at its route and answered with a stub, so nothing
reaches the fake Cube, which does not change its states. The modes are
told through the page's reads of the rooms (Modes, Reads.device) and
kept (AP ToldData, Block 2): the server's own state events of the
room's thermostats, which an earlier test's write brings, draw the
server's modes, and keep's read of the rooms draws the told ones again,
so each check waits for what it looks at. The keyboard's test takes
the room in Auto as the server has it (SET_MODE)."""
import datetime
import json

import pytest

from helpers import (ROOMS, StubLog, answer_all, change_room, click_aside, has_focus, hold, log_event, open_by_key, open_problem_list,
                     pause_clock, scroll_width, settled, show_view, stub_me, toast_look, unhold, wait_held, wait_toast, wait_until)

UNTIL = {"en": "12/24, 18:00", "de": "24.12., 18:00"}
ON_MORE = {"en": "Holiday until {}", "de": "Urlaub bis {}"}
IN_PILL = {"en": "holiday until {}", "de": "Urlaub bis {}"}

# Sets the thermostats of a room to a mode in the page alone, with until
# for a holiday, the first of them alone with one: the room of the id
# given, else the first room with two thermostats, else the first with
# one; returns the room's id.
SET_MODE = """([mode, until, one, rid]) => {
  const r = rid ? state.rooms.find((r) => r.id === rid)
    : state.rooms.find((r) => r.devices.filter(isThermostat).length >= 2) || state.rooms.find(roomThermostat);
  const ths = r.devices.filter(isThermostat);
  for (const d0 of one ? ths.slice(0, 1) : ths) {
    const d = JSON.parse(JSON.stringify(d0));
    d.state = Object.assign({}, d.state, { mode });
    if (until) d.state.until = until;
    else delete d.state.until;
    updateDevice(d);
  }
  return r.id;
}"""


# The entries of the box of Eco or Comfort that is open, by their texts;
# [] where none is.
ENTRIES = "(sel) => [...document.querySelectorAll(sel + ' .preset-box:not(.hidden) button')].map((b) => b.textContent)"


# The icons of the entries of the box that is open, by their symbols, ""
# for the empty place of an entry without one.
ICONS = "(sel) => [...document.querySelectorAll(sel + ' .preset-box:not(.hidden) button')].map((b) => b.querySelector('use')?.getAttribute('href') || (b.querySelector('.menu-icon-none') ? '' : null))"


# The answer of a write the Cube discarded, which changes nothing.
DISCARDED = '{"ok": true, "discarded": true}'
# The room the tests take, as SET_MODE does: the first with two
# thermostats, else the first with one.
ROOM = "() => (state.rooms.find((r) => r.devices.filter(isThermostat).length >= 2) || state.rooms.find(roomThermostat)).id"
# A twin of a room's first thermostat, which the server does not know.
TWIN = "0a0fff"

# Whether a room's thermostats have the modes told, by radio address
# [mode, until], in the page's data, and its tile shows the mode in the
# same look: AUTO or MANU pressed, or More pressed for a holiday; where
# they differ, nothing more.
SHOWS = """([rid, want]) => {
  const r = state.rooms.find((x) => x.id === rid);
  if (!r) return false;
  const has = Object.entries(want).every(([rf, [mode, until]]) => {
    const d = r.devices.find((x) => x.rf_address === rf);
    return !!d && !!d.state && d.state.mode === mode && (d.state.until || null) === until;
  });
  const modes = new Set(Object.values(want).map(([m]) => m));
  if (!has || modes.size > 1) return has;
  const tile = document.querySelector('.room[data-id="' + rid + '"]');
  const mode = [...modes][0];
  const on = (c) => !!tile && !!tile.querySelector(c) && tile.querySelector(c).classList.contains("active");
  return mode === "auto" ? on(".mode-auto") : mode === "manual" ? on(".mode-manual") : mode === "vacation" ? on(".more-sum") : true;
}"""


class Modes:
    """The modes of the room's thermostats as the test tells them to the
    page's reads of the rooms (Reads.device), a twin of its first
    thermostat beside it where told, the room's thermostats and its
    virtual wall thermostat kept (Reads.room): the server's own state
    events of them, which bring the server's modes, are followed by a
    read that brings the told ones back, as is any read of the page's own
    (AP ToldData, Block 2)."""

    def __init__(self, page, reads):
        self.page, self.reads = page, reads
        self.rid = page.evaluate(ROOM)
        self.rfs = page.evaluate("(rid) => state.rooms.find((r) => r.id === rid).devices.filter(isThermostat).map((d) => d.rf_address)",
                                 self.rid)
        self.told = {}  # radio address: [mode, until]
        reads.room(self.rid)

    def twin(self):
        """A second thermostat for a room of one, a copy of the first, so
        that its thermostats can differ; its list is not opened, the server
        not knowing it."""
        if len(self.rfs) < 2:
            self.reads.device(TWIN, like=self.rfs[0], serial="MEQ0000999", name="Twin")
            self.rfs.append(TWIN)

    def tell(self, mode, until=None, one=False):
        """The room's thermostats, the first alone where one, in mode, with
        until for a holiday, in the reads from now on; read at once, and
        waited for until the page has them and the tile shows them
        (shows)."""
        for rf in self.rfs[:1] if one else self.rfs:
            self.reads.device(rf, state={"mode": mode, "until": until})
            self.told[rf] = [mode, until]
        self.page.evaluate("loadRooms()")
        self.shows()

    def shows(self):
        """Waits until the page has the modes told and the tile shows them
        (SHOWS): a server's event of a thermostat draws its own until
        keep's read is answered."""
        want = {rf: self.told.get(rf, [None, None]) for rf in self.rfs if rf in self.told}
        assert wait_until(self.page, "(%s)(%s)" % (SHOWS, json.dumps([self.rid, want])), 5), f"the room shows the modes told: {want}"


def tile_of(page, rid):
    """The room's tile and its selector for page.evaluate."""
    sel = '.room[data-id="%s"]' % rid
    return page.locator(sel), sel


def presets(page, rid):
    """The room's eco and comfort temperatures, as the page reads them
    (presetTemps: the room's entry's)."""
    return page.evaluate("(rid) => presetTemps(state.rooms.find((r) => r.id === rid))", rid)


def tell_next(page, reads, rid):
    """The room's next switch point and the Cube's clock as the programme's
    read tells them from now on, a list [next_switch, cube_now] that the
    test sets: next_switch "" for none, the Cube's clock at first noon of
    the browser's today."""
    told = ["", page.evaluate("localDateTimeValue(new Date()).slice(0, 10)") + " 12:00:00"]

    def with_next(body):
        body.pop("next_switch", None)
        if told[0]:
            body["next_switch"] = told[0]
        body["cube_now"] = told[1]
        return body
    reads.change("**/rooms/%d/program" % rid, with_next)
    return told


def open_box(tile, which):
    """Opens More, if it is closed, and the box of which, eco or comfort."""
    if tile.locator(".more-menu").get_attribute("open") is None:
        tile.locator(".more-sum").click()
    tile.locator(".more-menu .menu-" + which).click()


def entries(page, sel, want):
    """Waits until the open box has the entries want, texts of the page as
    [key, params]."""
    texts = page.evaluate("(want) => want.map(([k, p]) => t(k, p))", want)
    ok, got = settled(page, lambda: page.evaluate(ENTRIES, sel), lambda g: g == texts)
    assert ok, f"the box's entries {texts}: {got}"


def not_busy(sel):
    return "!document.querySelector(%r).classList.contains('busy')" % (sel + " .more-sum")


def choose(page, tile, which, entry, held, sent):
    """Chooses an entry of the box of which and returns the body it sent,
    More closed by the choice, the focus back on it."""
    open_box(tile, which)
    tile.locator(".preset-box:not(.hidden) .preset-" + entry).click()
    assert wait_held(page, held), f"{which}, {entry}: the room's setpoint sent"
    assert tile.locator(".more-menu").get_attribute("open") is None, "the choice closes the menu"
    assert "more-sum" in page.evaluate("document.activeElement.className").split(), "the focus back on More"
    return sent[-1]


def test_eco_and_comfort_open_their_entries(page, case, reads):
    """Eco and Comfort show their temperatures and open a box each:
    Permanently sends the temperature in Manual, the next one in Auto, until
    the next switch point, which the entry names as the programme's read
    gives it when More opens: the time today, with the day another day, and
    without one where it is unknown. Outside a holiday there is no holiday's
    entry, in Manual too. More turns while the write runs. A second click on
    Eco closes its box, the menu staying open."""
    modes = Modes(page, reads)
    modes.tell("auto")
    rid = modes.rid
    tile, sel = tile_of(page, rid)
    temps = presets(page, rid)
    assert temps.get("eco") is not None and temps.get("comfort") is not None, f"the thermostat has both: {temps}"
    nxt = tell_next(page, reads, rid)
    today = nxt[1][:10]
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        nxt[0] = today + " 17:00"
        tile.locator(".more-sum").click()
        assert wait_until(page, "document.querySelector(%r).textContent !== ''" % (sel + " .menu-eco .more-temp"), 5), \
            "Eco shows its temperature"
        eco_text = page.evaluate("fmtTemp(%r)" % temps["eco"])
        assert tile.locator(".menu-eco .more-temp").inner_text() == eco_text, "the eco temperature"
        eco = tile.locator(".more-menu .menu-eco")
        assert eco.get_attribute("aria-haspopup") == "dialog" and eco.get_attribute("aria-expanded") == "false", "Eco opens a box"
        eco.click()
        both = [["room.presetPermanent", {}], ["room.presetUntilTime", {"time": "17:00"}]]
        entries(page, sel, both)
        assert eco.get_attribute("aria-expanded") == "true", "told open"
        assert tile.locator(".more-menu").get_attribute("open") == "", "the menu stays open for the box"
        assert wait_until(page, "document.activeElement.className === 'preset-manual'", 5), "the focus on the first entry"
        eco.click()
        assert wait_until(page, "!document.querySelector(%r)" % (sel + " .preset-box:not(.hidden)"), 5), "a second click closes the box"
        assert tile.locator(".more-menu").get_attribute("open") == "", "the menu staying open"
        page.keyboard.press("Escape")

        assert choose(page, tile, "eco", "manual", held, sent) == {"mode": "manual", "temp": temps["eco"]}, f"permanently: {sent}"
        assert page.evaluate("document.querySelector(%r).classList.contains('busy')" % (sel + " .more-sum")), "More turns"
        assert tile.locator(".menu-comfort").is_disabled(), "the menu's writes are off meanwhile"
        answer_all(held, DISCARDED, page=page, until=not_busy(sel), why="More stops turning once answered")

        modes.shows()
        assert choose(page, tile, "comfort", "auto", held, sent) == {"mode": "auto", "temp": temps["comfort"]}, f"until the switch point: {sent}"
        answer_all(held, DISCARDED, page=page, until=not_busy(sel), why="More stops turning once answered")

        modes.tell("manual")
        nxt[0] = ""
        open_box(tile, "eco")
        entries(page, sel, [both[0], ["room.presetUntilSwitch", {}]])
        page.keyboard.press("Escape")
        page.keyboard.press("Escape")

        nxt[0] = "2031-01-02 06:00"
        open_box(tile, "comfort")
        entries(page, sel, [both[0], ["room.presetUntilDate", {"date": page.evaluate("fmtUntil(%r)" % nxt[0])}]])
        click_aside(page)
        assert tile.locator(".more-menu").get_attribute("open") is None, "a click outside closes the menu"
        assert len(sent) == 2, f"one PUT a choice: {sent}"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
        reads.clear("**/rooms/%d/program" % rid)


def test_a_holiday_can_be_kept(page, case, reads):
    """In a holiday the box's Until entry is the holiday's end's, which sends
    the temperature with that end; once the Cube took it a message named
    after the room says that holiday mode is still on until then, and none
    where the Cube discarded it. After Permanently, before the thermostats
    show it, the holiday is not offered any more: the entry is the next
    switch point's."""
    until = "%d-01-06 09:30" % (datetime.date.today().year + 1)
    modes = Modes(page, reads)
    modes.tell("vacation", until)
    rid = modes.rid
    tile, sel = tile_of(page, rid)
    temps = presets(page, rid)
    name = page.evaluate("(rid) => state.rooms.find((r) => r.id === rid).name", rid)
    nxt = tell_next(page, reads, rid)
    until_text = page.evaluate("fmtUntil(%r)" % until)
    said = page.evaluate("(u) => t('room.holidayStill', { until: u })", until_text)
    kept = [["room.presetPermanent", {}], ["room.presetUntilDate", {"date": until_text}]]
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        page.evaluate("clearToasts()")
        open_box(tile, "comfort")
        entries(page, sel, kept)
        page.keyboard.press("Escape")
        page.keyboard.press("Escape")
        want = {"mode": "vacation", "temp": temps["comfort"], "until": until}
        assert choose(page, tile, "comfort", "holiday", held, sent) == want, f"the holiday kept: {sent}"
        answer_all(held, DISCARDED, page=page, until=not_busy(sel), why="answered")
        assert not [c for c in toast_look(page)["cards"] if said in c["text"]], "a discarded write says no such thing"

        modes.shows()
        assert choose(page, tile, "comfort", "holiday", held, sent) == want, f"once more: {sent}"
        answer_all(held, page=page, until=not_busy(sel), why="answered")
        assert wait_toast(page, said).heading == name, "said under the room's name"

        modes.shows()
        assert choose(page, tile, "eco", "manual", held, sent) == {"mode": "manual", "temp": temps["eco"]}, f"permanently ends it: {sent}"
        answer_all(held, page=page, until=not_busy(sel), why="answered")
        open_box(tile, "eco")
        entries(page, sel, [["room.presetPermanent", {}], ["room.presetUntilSwitch", {}]])
        page.keyboard.press("Escape")
        page.keyboard.press("Escape")
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
        reads.clear("**/rooms/%d/program" % rid)
        page.evaluate("(rid) => { roomUI(state.rooms.find((r) => r.id === rid)).awaiting = null; clearToasts(); }", rid)


@pytest.mark.clock
def test_the_switch_point_is_read_again(page, case, reads):
    """The entry until the next switch point follows the programme: a press
    reads it again, and where the switch point is another than the entry
    says, the entry follows, the box staying open, and nothing is sent, nor
    by a second press at once; one half a second later sends. From a minute
    before the switch point by the Cube's clock the entry names no time, also
    where a press finds that out; else it is read every minute. Its time of
    day alone is one within 24 hours, whatever the browser's day. A press
    whose box closes before the read is answered sends nothing."""
    modes = Modes(page, reads)
    modes.tell("auto")
    rid = modes.rid
    tile, sel = tile_of(page, rid)
    temps = presets(page, rid)
    nxt = tell_next(page, reads, rid)
    program = "**/rooms/%d/program" % rid
    permanently = ["room.presetPermanent", {}]

    def until(time):
        return [permanently, ["room.presetUntilTime", {"time": time}]]

    def auto():
        tile.locator(".preset-box:not(.hidden) .preset-auto").click()

    held, sent, reading = [], [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        nxt[:] = ["2031-03-05 17:00", "2031-03-05 12:00:00"]
        open_box(tile, "eco")
        entries(page, sel, until("17:00"))
        nxt[:] = ["2031-03-05 22:00", "2031-03-05 17:00:30"]
        pause_clock(page)
        auto()
        entries(page, sel, until("22:00"))
        assert not sent and tile.locator(".more-menu").get_attribute("open") == "", f"the old time sends nothing: {sent}"
        auto()  # at once: the entry's time is new
        page.clock.run_for(600)
        assert not sent and tile.locator(".more-menu").get_attribute("open") == "", f"nor the second press at once: {sent}"
        auto()
        assert wait_held(page, held), "a press half a second later sends"
        assert sent == [{"mode": "auto", "temp": temps["eco"]}], f"until the switch point named: {sent}"
        page.clock.resume()
        answer_all(held, DISCARDED, page=page, until=not_busy(sel), why="answered")

        modes.shows()
        nameless = [permanently, ["room.presetUntilSwitch", {}]]
        # 70 s before the switch point: named, until a minute before it
        nxt[:] = ["2031-03-05 22:00", "2031-03-05 21:58:50"]
        open_box(tile, "eco")
        entries(page, sel, until("22:00"))
        nxt[1] = "2031-03-05 21:59:01"
        page.clock.run_for(10_500)
        entries(page, sel, nameless)
        nxt[:] = ["2031-03-05 23:00", "2031-03-05 22:00:01"]
        page.clock.run_for(60_500)
        entries(page, sel, until("23:00"))
        nxt[:] = ["2031-03-06 06:00", "2031-03-05 22:01:00"]
        page.clock.run_for(60_500)
        entries(page, sel, until("06:00"))
        page.keyboard.press("Escape")
        page.keyboard.press("Escape")

        # a press that finds the switch point come within a minute, no timer run
        nxt[:] = ["2031-03-05 22:00", "2031-03-05 21:58:50"]
        open_box(tile, "eco")
        entries(page, sel, until("22:00"))
        pause_clock(page)
        page.clock.run_for(600)  # past the half second of the last change
        page.clock.set_system_time((page.evaluate("Date.now()") + 11_000) / 1000)
        nxt[1] = "2031-03-05 21:59:01"
        auto()
        entries(page, sel, nameless)
        assert len(sent) == 1, f"a time that has come sends nothing: {sent}"
        page.clock.run_for(600)
        page.clock.resume()
        auto()
        assert wait_held(page, held), "the entry without a time sends"
        assert sent[-1] == {"mode": "auto", "temp": temps["eco"]}, f"until the next switch point: {sent}"
        answer_all(held, DISCARDED, page=page, until=not_busy(sel), why="answered")

        modes.shows()
        nxt[:] = ["2031-03-06 06:00", "2031-03-05 22:01:00"]
        open_box(tile, "eco")
        entries(page, sel, until("06:00"))

        hold(page, program, "GET", reading, [], fallback=True)
        auto()
        assert wait_held(page, reading), "the press reads the programme"
        page.keyboard.press("Escape")
        # the same switch point, more than 24 hours on by the Cube's clock:
        # the answer shows, with its date, and a press not dropped would send
        nxt[1] = "2031-03-05 05:00:00"
        reading[0].fallback()
        tile.locator(".more-menu .menu-eco").click()
        entries(page, sel, [permanently, ["room.presetUntilDate", {"date": page.evaluate("fmtUntil('2031-03-06 06:00')")}]])
        assert tile.locator(".more-menu").get_attribute("open") == "", "the menu still open"
        assert len(sent) == 2, f"a box closed meanwhile sends nothing: {sent}"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
        reads.clear(program)


@pytest.mark.clock
def test_the_box_has_one_until_entry(page, case, reads):
    """The box has Permanently, with an empty place, and one Until entry:
    outside a holiday the next switch point's, with the clock; in a holiday
    the holiday's end's, with the suitcase, also where the holiday comes
    while the box is open, the focus then back on Eco. A press of the switch
    point's entry whose read is out then sends nothing."""
    modes = Modes(page, reads)
    modes.tell("auto")
    rid = modes.rid
    tile, sel = tile_of(page, rid)
    nxt = tell_next(page, reads, rid)
    nxt[:] = ["2031-03-05 22:00", "2031-03-05 20:00:00"]
    permanently = ["room.presetPermanent", {}]
    program = "**/rooms/%d/program" % rid
    held, sent, reading = [], [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        open_box(tile, "eco")
        entries(page, sel, [permanently, ["room.presetUntilTime", {"time": "22:00"}]])
        assert page.evaluate(ICONS, sel) == ["", "#icon-clock"], "the clock"

        hold(page, program, "GET", reading, [], fallback=True)
        tile.locator(".preset-box:not(.hidden) .preset-auto").click()
        assert wait_held(page, reading), "the press reads the programme"
        modes.tell("vacation", "2031-03-06 06:00")
        entries(page, sel, [permanently, ["room.presetUntilTime", {"time": "06:00"}]])
        assert page.evaluate(ICONS, sel) == ["", "#icon-suitcase"], "the suitcase"
        assert wait_until(page, "document.activeElement.classList.contains('menu-eco')", 5), "the focus back on Eco"
        # the same switch point, the holiday's end more than 24 hours on: the
        # answer shows, and a press not dropped would send
        nxt[1] = "2031-03-05 05:00:00"
        reading[0].fallback()
        entries(page, sel, [permanently, ["room.presetUntilDate", {"date": page.evaluate("fmtUntil('2031-03-06 06:00')")}]])
        assert not sent and tile.locator(".more-menu").get_attribute("open") == "", f"nothing sent, the menu open: {sent}"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
        unhold(page, program, reading)
        reads.clear(program)


@pytest.mark.clock
def test_a_holiday_over_by_the_cube_clock_is_not_kept(page, case, reads):
    """From a minute before the holiday's end by the Cube's clock the holiday
    counts as over, and the box has the next switch point's entry, which
    names no time where that point has come too: as the time comes while the
    box is open, as it opens, and on a press that finds it come, which sends
    nothing, leaves the focus on Eco, and lets a second click at the same
    spot do nothing."""
    modes = Modes(page, reads)
    end = "2031-03-05 22:00"
    modes.tell("vacation", end)
    rid = modes.rid
    tile, sel = tile_of(page, rid)
    nxt = tell_next(page, reads, rid)
    permanently = ["room.presetPermanent", {}]
    holiday = [permanently, ["room.presetUntilTime", {"time": "22:00"}]]
    after = [permanently, ["room.presetUntilTime", {"time": "06:00"}]]
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        nxt[:] = ["2031-03-06 06:00", "2031-03-05 21:58:50"]  # 70 s before the end
        open_box(tile, "eco")
        entries(page, sel, holiday)
        nxt[1] = "2031-03-05 21:59:01"
        page.clock.run_for(10_500)
        entries(page, sel, after)
        assert page.evaluate(ICONS, sel) == ["", "#icon-clock"], "the clock"
        page.keyboard.press("Escape")
        page.keyboard.press("Escape")

        nxt[:] = [end, "2031-03-05 21:59:30"]
        open_box(tile, "comfort")
        entries(page, sel, [permanently, ["room.presetUntilSwitch", {}]])
        page.keyboard.press("Escape")
        page.keyboard.press("Escape")

        nxt[:] = ["2031-03-06 06:00", "2031-03-05 21:58:50"]
        open_box(tile, "eco")
        entries(page, sel, holiday)
        spot = tile.locator(".preset-box:not(.hidden) .preset-holiday").bounding_box()
        x, y = spot["x"] + spot["width"] / 2, spot["y"] + spot["height"] / 2
        pause_clock(page)
        page.clock.run_for(600)  # past the half second of the last change
        # eleven seconds on, no timer run
        page.clock.set_system_time((page.evaluate("Date.now()") + 11_000) / 1000)
        nxt[1] = "2031-03-05 21:59:01"
        page.mouse.click(x, y)
        entries(page, sel, after)
        assert not sent and tile.locator(".more-menu").get_attribute("open") == "", f"nothing sent, the menu open: {sent}"
        assert wait_until(page, "document.activeElement.classList.contains('menu-eco')", 5), "the focus back on Eco"
        assert page.evaluate("([x, y]) => document.elementFromPoint(x, y).closest('button').className", [x, y]) == "preset-auto", \
            "the switch point's entry is at the spot"
        page.mouse.click(x, y)  # at once
        page.clock.run_for(600)
        page.clock.resume()
        assert not wait_held(page, held, 2), f"the second click sends nothing: {sent}"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
        reads.clear("**/rooms/%d/program" % rid)


@pytest.mark.clock
@pytest.mark.parametrize("kind", ["holiday", "switch"])
def test_an_end_exactly_a_minute_off_has_come(page, case, reads, kind):
    """The server cuts the Cube's time to the second, so a read often finds
    it exactly a minute before the holiday's end or the switch point: from
    that moment on the end has come, as the box opens and with the read that
    is timed for it, not a minute later."""
    modes = Modes(page, reads)
    rid = modes.rid
    tile, sel = tile_of(page, rid)
    nxt = tell_next(page, reads, rid)
    permanently = ["room.presetPermanent", {}]

    def until(time):
        return [permanently, ["room.presetUntilTime", {"time": time}]]

    # what the box says before the end, and once it has come
    before = until("22:00")
    if kind == "holiday":
        modes.tell("vacation", "2031-03-05 22:00")
        told, after = "2031-03-06 06:00", until("06:00")
    else:
        modes.tell("auto")
        told, after = "2031-03-05 22:00", [permanently, ["room.presetUntilSwitch", {}]]
    try:
        pause_clock(page)  # no time passes between a read and what shows it
        nxt[:] = [told, "2031-03-05 21:59:00"]
        open_box(tile, "eco")
        entries(page, sel, after)
        page.keyboard.press("Escape")
        page.keyboard.press("Escape")

        nxt[1] = "2031-03-05 21:58:59"  # a second earlier: not yet
        open_box(tile, "eco")
        entries(page, sel, before)
        nxt[1] = "2031-03-05 21:59:00"
        page.clock.run_for(1_100)
        entries(page, sel, after)
    finally:
        reads.clear("**/rooms/%d/program" % rid)


def test_a_press_is_dropped_with_its_tile(page, case, reads):
    """A press of the entry until the next switch point whose read is still
    out when the room's tile goes, its box never closed, sends nothing."""
    modes = Modes(page, reads)
    modes.tell("auto")
    rid = modes.rid
    tile, sel = tile_of(page, rid)
    nxt = tell_next(page, reads, rid)
    nxt[0] = nxt[1][:10] + " 17:00"
    program = "**/rooms/%d/program" % rid
    held, sent, reading = [], [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        open_box(tile, "eco")
        entries(page, sel, [["room.presetPermanent", {}], ["room.presetUntilTime", {"time": "17:00"}]])
        hold(page, program, "GET", reading, [], fallback=True)
        tile.locator(".preset-box:not(.hidden) .preset-auto").click()
        assert wait_held(page, reading), "the press reads the programme"
        reads.change(ROOMS, lambda rooms: [r for r in rooms if r["id"] != rid])
        page.evaluate("loadRooms()")
        assert wait_until(page, "!document.querySelector(%r)" % sel, 5), "the tile gone"
        with page.expect_response(lambda r: r.url.endswith("/rooms/%d/program" % rid)):
            reading[0].fallback()
        assert not wait_held(page, held, 2), f"nothing sent: {sent}"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
        unhold(page, program, reading)
        reads.clear(program)
        reads.clear(ROOMS)


# The Cube's clock at the read and an end: whether the entries write the end
# as its time of day alone, the next 24 hours, or with its date.
ENDS = [("2031-03-05 20:00:00", "2031-03-06 06:00", True),
        ("2031-03-05 20:00:00", "2031-03-06 20:00", True),
        ("2031-03-05 20:00:00", "2031-03-06 20:01", False),
        ("2031-03-05 00:00:30", "2031-03-05 23:59", True),
        ("", "2031-03-05 06:00", False)]


def test_an_end_within_24_hours_is_its_time_alone(page, case, reads):
    """The entry until the next switch point or the holiday's end, and the
    message after the holiday was kept, write an end within the next
    24 hours, by the Cube's clock, as its time of day alone, tomorrow's 06:00
    seen at 20:00 so, and a later one with its date, as any end where that
    clock is unknown."""
    modes = Modes(page, reads)
    rid = modes.rid
    tile, sel = tile_of(page, rid)
    name = page.evaluate("(rid) => state.rooms.find((r) => r.id === rid).name", rid)
    nxt = tell_next(page, reads, rid)
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        for now, end, alone in ENDS:
            text = ["room.presetUntilTime", {"time": end[11:]}] if alone else \
                ["room.presetUntilDate", {"date": page.evaluate("fmtUntil(%r)" % end)}]
            # the holiday's end; then the next switch point, outside a holiday
            for mode, holiday, told in (("vacation", end, ""), ("auto", None, end)):
                modes.tell(mode, holiday)
                nxt[:] = [told, now]
                open_box(tile, "eco")
                entries(page, sel, [["room.presetPermanent", {}], text])
                page.keyboard.press("Escape")
                page.keyboard.press("Escape")

        modes.tell("vacation", "2031-03-06 06:00")
        nxt[:] = ["", "2031-03-05 20:00:00"]
        page.evaluate("clearToasts()")
        open_box(tile, "comfort")
        entries(page, sel, [["room.presetPermanent", {}], ["room.presetUntilTime", {"time": "06:00"}]])
        page.keyboard.press("Escape")
        page.keyboard.press("Escape")
        choose(page, tile, "comfort", "holiday", held, sent)
        answer_all(held, page=page, until=not_busy(sel), why="answered")
        assert wait_toast(page, page.evaluate("t('room.holidayStillTime', { time: '06:00' })")).heading == name, "the time alone"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)
        reads.clear("**/rooms/%d/program" % rid)
        page.evaluate("(rid) => { roomUI(state.rooms.find((r) => r.id === rid)).awaiting = null; clearToasts(); }", rid)


def test_the_menu_by_keyboard(page, case):
    """Enter opens More, the arrow keys move between Eco, Comfort and
    Holiday…, round at the ends; Enter on Eco opens its box, the focus on
    its first entry, the arrow keys moving in it alone, round; Escape closes
    the box with the focus back on Eco, then the menu with the focus back on
    More; and Holiday… opens the holiday form."""
    rid = page.evaluate(SET_MODE, ["auto", None, False])
    tile, sel = tile_of(page, rid)
    focused = "(() => { const a = document.activeElement; return !a ? '' : a.className; })()"

    def press(key, times):
        seen = []
        for _ in range(times):
            page.keyboard.press(key)
            seen.append(page.evaluate(focused))
        return seen

    tile.locator(".more-sum").focus()
    page.keyboard.press("Enter")
    assert tile.locator(".more-menu").get_attribute("open") == "", "Enter opens the menu"
    order = press("ArrowDown", 4)
    assert order == ["menu-eco", "menu-comfort", "menu-holiday", "menu-eco"], f"down through the items: {order}"
    page.keyboard.press("Enter")
    assert wait_until(page, "document.activeElement.className === 'preset-manual'", 5), "Enter on Eco: its box, the focus on the first entry"
    order = press("ArrowDown", 2)
    assert order == ["preset-auto", "preset-manual"], f"down through the box, round: {order}"
    order = press("ArrowUp", 2)
    assert order == ["preset-auto", "preset-manual"], f"up through the box, round: {order}"
    page.keyboard.press("Escape")
    assert wait_until(page, "document.activeElement.className === 'menu-eco'", 5), "Escape closes the box, the focus on Eco"
    assert not tile.locator(".preset-box:not(.hidden)").count(), "the box closed"
    assert tile.locator(".more-menu").get_attribute("open") == "", "the menu still open"
    page.keyboard.press("ArrowUp")
    assert page.evaluate(focused) == "menu-holiday", "up from the first to the last"
    page.keyboard.press("Escape")
    assert tile.locator(".more-menu").get_attribute("open") is None, "Escape closes the menu"
    assert "more-sum" in page.evaluate(focused), "the focus back on More"
    page.keyboard.press("Enter")
    page.keyboard.press("ArrowUp")
    page.keyboard.press("Enter")
    assert tile.locator(".vacation-panel").is_visible(), "Holiday… opens the holiday form"
    assert page.evaluate(focused).startswith("vacation-until"), "its end date has the focus"
    tile.locator(".vacation-panel .form-cancel").click()
    assert not tile.locator(".vacation-panel").is_visible(), "Cancel closes it"


def test_more_opens_at_the_arrow_keys(page, case):
    """Closed, More opens at ArrowDown and at Alt+ArrowDown on it, the
    page not scrolling, the focus on Eco, its first item, and on no other
    (AP ServerLimits, D16-A); Escape closes it, the focus back on More,
    and so does a click outside."""
    tile, sel = tile_of(page, page.evaluate(ROOM))
    more = tile.locator(".more-menu")
    eco = sel + " .more-menu .menu-items > .menu-eco"
    focused = "(() => { const a = document.activeElement; return a ? a.className : ''; })()"
    for key in ("ArrowDown", "Alt+ArrowDown"):
        open_by_key(page, sel + " .more-menu", key, eco)
        page.keyboard.press("Escape")
        assert more.get_attribute("open") is None, f"{key}: Escape closes More"
        assert "more-sum" in page.evaluate(focused).split(), f"{key}: the focus back on More"
    open_by_key(page, sel + " .more-menu", "ArrowDown", eco)
    click_aside(page)
    assert more.get_attribute("open") is None, "a click outside closes More"


def test_a_holiday_shows_its_end(page, case, reads):
    """A room on holiday: More pressed, saying until when; the room's
    pill with the suitcase, naming the holiday and its end to a screen
    reader, and listing each thermostat with it in the holiday's colour;
    the device list with the end in the same form; a holiday into
    another year with its year. One thermostat back in Auto: More partly
    pressed, its plain label, the pill with the mixed modes and the
    holiday. All in Auto: no suitcase. Each look waits for what it
    checks, in one look, and the list is opened again where a redraw
    closed it."""
    year = datetime.date.today().year
    modes = Modes(page, reads)
    modes.tell("vacation", "%d-12-24 18:00" % year)
    rid = modes.rid
    tile, sel = tile_of(page, rid)
    want = ON_MORE[case.lang].format(UNTIL[case.lang])
    item = IN_PILL[case.lang].format(UNTIL[case.lang])
    assert wait_until(page, """(([sel, want, item]) => { const m = document.querySelector(sel + ' .more-sum');
      const s = document.querySelector(sel + ' .tile-head .problems-sum');
      return !!m && m.textContent.trim() === want && m.classList.contains('active') && !!s
        && !!s.querySelector("use[href='#icon-suitcase']") && (s.getAttribute('aria-label') || '').includes(item); })(%s)"""
                      % json.dumps([sel, want, item]), 5), "More says until when, pressed; the pill with the suitcase, named to a screen reader"
    open_problem_list(tile, """(d) => { const f = [...d.querySelectorAll('.problem-entry .flag.fill-info')];
      return f.length === %d && f.every((x) => x.innerText.trim() === %s); }""" % (len(modes.rfs), json.dumps(item)),
              "each thermostat listed with the holiday and its end")
    page.keyboard.press("Escape")
    tile.locator(".room-name-btn").click()
    page.wait_for_selector(sel + " .device")
    assert wait_until(page, """(([sel, until]) => { const e = [...document.querySelectorAll(sel + ' .device-vals .cell.wide')].map((c) => c.innerText);
      return e.length > 0 && e.every((x) => x.includes(until)); })(%s)""" % json.dumps([sel, UNTIL[case.lang]]), 5), \
        "the device list's end in the same form"
    tile.locator(".room-name-btn").click()

    modes.tell("vacation", "%d-01-06 09:30" % (year + 1))
    assert wait_until(page, "document.querySelector(%r).textContent.includes(%r)" % (sel + " .more-sum", str(year + 1)), 5), \
        "another year's end with its year"

    modes.twin()
    modes.tell("vacation", "%d-12-24 18:00" % year)
    modes.tell("auto", one=True)
    plain = page.evaluate("t('mode.more')")
    # More's class, its label and the pill's icons, in one look
    look = """(([sel, plain, suitcase]) => { const m = document.querySelector(sel + ' .more-sum');
      const icons = [...document.querySelectorAll(sel + ' .tile-head .problems-sum svg > use:first-child')].map((u) => u.getAttribute('href'));
      return !!m && m.textContent.trim() === plain && (suitcase === null
        ? m.classList.contains('partial') && !m.classList.contains('active') && icons.includes('#icon-shuffle') && icons.includes('#icon-suitcase')
        : icons.includes('#icon-suitcase') === suitcase); })(%s)"""
    assert wait_until(page, look % json.dumps([sel, plain, None]), 5), \
        "More partly pressed, its plain label; the pill with the mixed modes and the holiday"
    modes.tell("auto")
    assert wait_until(page, look % json.dumps([sel, plain, False]), 5), "no suitcase once the holiday is over, More's plain label"


# A room's tile on holiday as it is laid out: the top of its first mode
# button and of its tools, whether More wraps under AUTO, and, for each
# row of its open device list whose right column shows a value, where
# the last value of that column ends and where the row does (a row
# hidden outside expert mode left out), and the ages its values say.
HOLIDAY_ROW = """(sel) => {
  const tile = document.querySelector(sel);
  const box = (el) => el.getBoundingClientRect();
  const first = box(tile.querySelector('.mode-row .mode-group > button'));
  const rows = [...tile.querySelectorAll('.devices .device')].flatMap((row) => {
    const right = [...row.querySelectorAll('.device-vals .cell.end')].filter((c) => c.querySelector('.num').textContent !== '');
    if (!right.length || !box(row).width) return [];
    const ends = [...right[right.length - 1].querySelectorAll('*')].map(box).filter((b) => b.width > 0).map((b) => b.right);
    const cols = row.querySelector('.device-vals').children;
    return [{ beside: Math.abs(box(cols[0]).top - box(cols[1]).top) <= 1, end: Math.round(Math.max(...ends) * 10) / 10, edge: Math.round(box(row).right * 10) / 10 }];
  });
  return { first: first.top, tools: box(tile.querySelector('.tile-tools .tool-btn')).top,
           wrapped: box(tile.querySelector('.mode-row .more-sum')).top >= first.bottom, rows,
           label: tile.querySelector('.mode-row .more-sum').textContent.trim(),
           ages: [...new Set([...tile.querySelectorAll('.devices .device-vals .age-text')].map((a) => a.textContent))] };
}"""


def test_a_holiday_keeps_the_tools_up_and_the_values_at_the_edge(page, case, reads):
    """A room on holiday (AP RoomsPage v1.0, Block 2): in a narrow tile,
    a phone's or one of three columns at 1100 px, More, saying until
    when, wraps under AUTO and MANU, and the tile's tools stay at the top
    of the modes' row, level with AUTO, not centred on its two lines; in
    the open device list, each row's right column, Set and Actual, ends
    at the row's right edge, at 390 px and at 1100 px, where the font
    leaves room for both columns beside each other. Measured in a look
    in which More says the holiday, and the values are as old as a
    server's are all day, two digits (Reads.age), not as old as the run:
    once a run had lasted ten minutes, an age widened its cell (AP
    SteadyTests v1.1, Block 14)."""
    modes = Modes(page, reads)
    modes.tell("vacation", "%d-12-24 18:00" % datetime.date.today().year)
    rid = modes.rid
    age = reads.age(rid, 17.5 * 60, already=True)
    tile, sel = tile_of(page, rid)
    want = ON_MORE[case.lang].format(UNTIL[case.lang])
    tile.locator(".tile-info").click()
    page.wait_for_selector(sel + " .device .device-vals")
    try:
        ok, geo = settled(page, lambda: page.evaluate(HOLIDAY_ROW, sel), lambda g: g["label"] == want and g["ages"] == [age])
        assert ok, f"More says until when ({want!r}), the values {age!r} old: {geo}"
        assert geo["wrapped"] or case.width > 480, f"on a phone More wraps under AUTO: {geo}"
        assert abs(geo["tools"] - geo["first"]) <= 1, f"the tools level with AUTO: {geo}"
        assert geo["rows"], f"a device row with Set and Actual: {geo}"
        assert all(abs(r["edge"] - r["end"]) <= 2 if r["beside"] else r["end"] <= r["edge"] for r in geo["rows"]), \
            f"the values end at the row's edge, inside it where the font puts the right column under the left: {geo['rows']}"
    finally:
        tile.locator(".tile-info").click()


def test_the_rooms_menu_lists_its_setpoint_changes(page, case):
    """The tile's ⋯ has Setpoint changes, which lists the room's last changes
    in a box under it, the menu kept open; More … opens the room's view, the
    focus on its title."""
    rid = page.evaluate(SET_MODE, ["auto", None, False])
    tile, sel = tile_of(page, rid)
    uid, device = page.evaluate("""(rid) => { const r = state.rooms.find((x) => x.id === rid);
      const d = r.devices.find(isThermostat); return [r.room_uid, [d.rf_address, d.serial]]; }""", rid)
    lines = [log_event(n, "state", time="2026-01-0%dT10:00:00Z" % n, device=device[0], serial=device[1], set_by="user",
                       changes={"setpoint": {"from": 16.0 + n, "to": 17.0 + n}}) for n in range(1, 6)]
    log = StubLog(page, lines)
    tile.locator(".tile-head > details.dots > summary").click()
    tile.locator(".tile-head .menu-setpoints").click()
    assert wait_until(page, "!!document.querySelector('.sp-box:not(.hidden) .sp-list[aria-busy=false]')", 5), "the list"
    assert tile.locator(".tile-head .sp-entry").count() == 3, "the last three"
    assert "room=" + uid in log.asked[0], log.asked
    assert tile.locator(".tile-head > details.dots").get_attribute("open") is not None, "the menu stays open"
    assert scroll_width(page) <= case.width, "nothing wider than the window"
    tile.locator(".sp-box .sp-more").click()
    assert wait_until(page, "location.hash === '#log?setpoints=all&room=%s'" % uid, 5), page.evaluate("location.hash")
    assert has_focus(page, "#logview h2", 5), "the focus on the view's title"
    log.off()
    show_view(page, "tiles")


@pytest.mark.parametrize("role", ["viewer", "guest"])
def test_a_role_without_the_menus_writes_keeps_more_and_the_pill(page, reads, role):
    """A role that may not lock, restructure or repair has a room's ⋯ for
    its Setpoint changes alone (test_setpoints.py), and its problems pill,
    which the not ready line's Show opens; a guest, who may set
    temperatures, has More with Eco, Comfort and Holiday…; a viewer has
    neither More nor a button in the pill."""
    rid = page.evaluate(ROOM)
    reads.room(rid)  # the server's own events of its thermostats say it is ready

    reads.change(ROOMS, change_room(rid, lambda r: r.update(ready=False)))
    tile, sel = tile_of(page, rid)
    dots = tile.locator(".tile-head > details.menu")
    assert dots.is_visible(), "the owner has the ⋯"
    stub_me(page, ["read", "preferences"] + (["setpoint"] if role == "guest" else []))
    page.evaluate("() => { loadRooms(); }")
    tile.locator(".tile-notices-show").wait_for(state="visible")
    assert dots.is_visible(), "the ⋯ stays for Setpoint changes"
    assert tile.locator(".room-problems .problems-sum").is_visible(), "the problems pill"
    tile.locator(".tile-notices-show").click()
    not_ready_text = page.evaluate("t('room.notReady')")
    open_problem_list(tile, "(d) => d.querySelector('.problems-list').innerText.includes(%s)" % json.dumps(not_ready_text), "Show opens the pill")
    assert not tile.locator(".problems-list button:visible").count(), "nothing to press in it"
    page.keyboard.press("Escape")
    more = tile.locator(".more-sum")
    if role == "viewer":
        assert not more.is_visible(), "a viewer has no More"
        return
    more.click()
    for item in (".menu-eco", ".menu-comfort", ".menu-holiday"):
        assert tile.locator(".more-menu " + item).is_visible(), f"a guest's {item}"
