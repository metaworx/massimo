# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The log's view of setpoint changes (AP SetpointHistory v1.3, Block 6):
its rows folded into entries, by its address the room's changes, twenty
entries over more rows, Older, the week programme's switch, reload and
back, live lines, a room without a change and a load that fails; and one
room command of the server's as one entry. Then the list in a device's
menu ⋯ (Block 7): the last three changes and the last hour's, More …,
the keyboard, no change and a load that fails, a viewer, and no item on a
window contact or a virtual wall thermostat. The reads of the log are
answered by the test (SetpointLog) but in the room command's."""
import json
import re
from datetime import datetime, timedelta, timezone
from urllib.parse import parse_qs, urlparse, urlsplit

import pytest

from conftest import (CUBE, api_call)
from helpers import (LOG_FIRST, ROOMS, StubLog, answered, choose_apartment, choose_dots, dots_button, frames, has_focus, isolate_log, log_event, show_cubes,
                     make_apartment, page_text, reads_of, safe_route, scroll_width, settled, show_view, stub_me, undo, wait_log_live, wait_until)

# Noon two days back: the rows are in the past and every one within "all".
BASE = datetime.now(timezone.utc).replace(hour=10, minute=0, second=0, microsecond=0) - timedelta(days=2)
# A room of two devices or more, its first two thermostats or contacts.
ROOM = """() => { const r = state.rooms.find((x) => x.devices.length >= 2);
  return { id: r.id, uid: r.room_uid, name: r.name, devices: r.devices.map((d) => ({ rf: d.rf_address, serial: d.serial, name: d.name, type: d.type })) }; }"""
# Each room with a radiator thermostat, and that one.
RADIATORS = """() => state.rooms.map((r) => [r, r.devices.find((d) => d.type.startsWith('radiator_thermostat'))]).filter(([, d]) => d)
  .map(([r, d]) => ({ id: r.id, uid: r.room_uid, rf: d.rf_address, serial: d.serial, name: d.name }))"""
ENTRIES = "[...document.querySelectorAll('#sp-lines .sp-entry')]"
SECOND = "KEQ0000200"


def row(n, device, seconds, to, set_by, frm=17.0, mode=None, **kw):
    """Row n of the device, seconds after BASE: its setpoint from frm to to,
    with frm None a row of its mode alone."""
    changes = {} if frm is None else {"setpoint": {"from": frm, "to": to}}
    if mode:
        changes["mode"] = {"from": "auto", "to": mode}
    return log_event(n, "state", source="device", time=(BASE + timedelta(seconds=seconds)).isoformat().replace("+00:00", "Z"),
                     device=device["rf"], serial=device["serial"], set_by=set_by, changes=changes, summary=kw.pop("summary", None),
                     state={"name": device["name"], "type": device["type"], "state": {"setpoint": to, "mode": mode or "manual"}}, **kw)


class SetpointLog(StubLog):
    """The view's reads of the log, as the server answers them: without the
    week programme's changes, its own and a linked device's, under
    setpoints=no_program."""

    def __init__(self, page, rows):
        self.all = rows
        self.holding, self.held = False, []
        super().__init__(page, rows)

    def answer(self, route):
        if self.holding:
            self.holding = False
            self.held.append(route)
            return
        quiet = parse_qs(urlparse(route.request.url).query).get("setpoints") == ["no_program"]
        self.lines = [x for x in self.all if not (quiet and x["set_by"] in ("program", "linked"))]
        super().answer(route)


def changes(a, b):
    """A room's day: a command to both, a switch of the programme, a turn at
    the first that the second follows, and a command whose mode comes later."""
    anna = {"name": "anna", "display_name": "Anna"}
    return [
        row(1, a, 0, 21.0, "user", by=anna), row(2, b, 2, 21.0, "user", by=anna),
        row(3, a, 3600, 17.0, "program", frm=21.0), row(4, b, 3610, 17.0, "program", frm=21.0),
        row(5, a, 7200, 22.5, "device"), row(6, b, 7380, 22.5, "device"),
        row(7, a, 10800, 30.5, "user", frm=22.5), row(8, a, 10845, 30.5, "user", frm=None, mode="manual"),
    ]


def send(page, line):
    """A line as the stream brings it: without an id."""
    line = {k: v for k, v in line.items() if k != "id"}
    page.evaluate("(e) => state.events.dispatchEvent(new MessageEvent('state', { data: JSON.stringify(e) }))", line)


def since_base():
    """Now, in the seconds after BASE that row takes."""
    return int((datetime.now(timezone.utc) - BASE).total_seconds())


def open_view(page, query):
    page.evaluate("(h) => { location.hash = h; }", "#log?" + query)
    assert wait_until(page, "!!document.querySelector('#sp-lines[aria-busy=false]')", 5), "the view, loaded"


def entries(page, n):
    """The view's entries, n of them: each as its values after the time."""
    assert wait_until(page, "%s.length === %d" % (ENTRIES, n), 5), "%d entries: %s" % (n, page.locator("#sp-lines").inner_text())
    return page.evaluate("%s.map((e) => [...e.children].slice(1).map((c) => (c.querySelector('.tip-btn') || c).innerText.trim()))" % ENTRIES)


@pytest.mark.cases("1100-en", "390-de")
def test_the_fold(page):
    """The rules by themselves: one entry for a room's rows of one source and
    value within five minutes, counted back from the newest; another value,
    source or asker, or a device that changed in between, parts them; an
    entry is complete once a row older by the window was read."""
    a, b = {"rf": "0a0101", "serial": "KEQ0000101", "name": "A", "type": "radiator_thermostat"}, \
        {"rf": "0a0102", "serial": "KEQ0000102", "name": "B", "type": "wall_thermostat"}
    fold = """(evs) => { const s = MassimoParts.log.setpoints;
      return s.fold(evs.map(s.row), () => 'one room').map((e) => [e.rows.length, e.from, e.to, e.mode]); }"""

    def folded(*rows):
        return page.evaluate(fold, list(rows))

    assert folded(row(1, a, 0, 21, "user"), row(2, b, 299, 21, "user")) == [[2, 17, 21, ""]], "within the window"
    assert folded(row(1, a, 0, 21, "user"), row(2, b, 301, 21, "user")) == [[1, 17, 21, ""], [1, 17, 21, ""]], "past it"
    assert folded(row(1, a, 0, 21, "user"), row(2, b, 1, 20, "user")) == [[1, 17, 20, ""], [1, 17, 21, ""]], "another value"
    assert folded(row(1, a, 0, 21, "user"), row(2, b, 1, 21, "device")) == [[1, 17, 21, ""], [1, 17, 21, ""]], "another source"
    assert folded(row(1, a, 0, 21, "user", by={"name": "anna"}), row(2, b, 1, 21, "user", by={"name": "ben"})) == \
        [[1, 17, 21, ""], [1, 17, 21, ""]], "another asker"
    assert folded(row(1, a, 0, 21, "device"), row(2, a, 45, 21, "device", frm=None, mode="manual")) == [[2, 17, 21, "manual"]], \
        "the mode's row of the device"
    assert folded(row(1, a, 0, 21, "device"), row(2, a, 60, 19, "device", frm=21), row(3, a, 120, 21, "device", frm=19)) == \
        [[1, 19, 21, ""], [1, 21, 19, ""], [1, 17, 21, ""]], "a change undone is three"
    done = """([evs, ended]) => { const s = MassimoParts.log.setpoints; const rows = evs.map(s.row);
      return s.complete(s.fold(rows, () => ''), Math.min(...rows.map((r) => r.time)), ended).map((e) => e.to); }"""
    held = [row(1, a, 0, 19, "device"), row(2, a, 200, 20, "device"), row(3, a, 400, 21, "device")]
    assert page.evaluate(done, [held, False]) == [21], "only what no unread row can join"
    assert page.evaluate(done, [held, True]) == [21, 20, 19], "every one once the log ended"
    assert page.evaluate("(e) => MassimoParts.log.setpoints.row(e)", log_event(1, "state")) is None, "a row without a source"

    def mode(n, device, at, name, set_by="user", to=21):
        return row(n, device, at, to, set_by, frm=None, mode=name)

    for who in ("user", "device"):
        assert folded(mode(1, a, 0, "boost", who), mode(2, a, 120, "auto", who)) == [[1, None, 21, "auto"], [1, None, 21, "boost"]], \
            "a second mode change of a device"
    assert folded(row(1, a, 0, 21, "user", mode="manual"), mode(2, a, 120, "auto")) == [[1, None, 21, "auto"], [1, 17, 21, "manual"]], \
        "a mode after a setpoint with its mode"
    assert folded(mode(1, a, 0, "boost"), mode(2, b, 1, "auto")) == [[1, None, 21, "auto"], [1, None, 21, "boost"]], "two modes in a room"
    assert folded(row(1, a, 0, 21, "user"), row(2, b, 2, 21, "user"), mode(3, a, 45, "manual"), mode(4, b, 47, "manual")) == \
        [[4, 17, 21, "manual"]], "a room's command, its modes later"
    assert folded(row(1, a, 0, 21, "user"), mode(2, a, 180, "boost")) == [[1, None, 21, "boost"], [1, 17, 21, ""]], \
        "a boost after a setpoint"
    assert folded(mode(1, a, 0, "boost"), row(2, b, 180, 21, "user")) == [[1, 17, 21, ""], [1, None, 21, "boost"]], \
        "a setpoint after a boost"
    assert folded(row(1, a, 0, 21, "user", mode="boost"), mode(2, b, 2, "boost")) == [[2, 17, 21, "boost"]], \
        "a boost that moved a setpoint itself"
    # B's mode arrives, its setpoint still the old one, before its own setpoint
    assert folded(row(1, a, 40, 21, "user"), mode(2, b, 42, "manual", to=17), row(3, b, 43, 21, "user")) == \
        [[2, 17, 21, ""], [1, None, 17, "manual"]], "a row of a mode alone leaves no setpoint"
    # A leaves 21 and comes back; B shows 21 once: B stays with A's first
    times = """(evs) => { const s = MassimoParts.log.setpoints;
      return s.fold(evs.map(s.row), () => 'one room').map((e) => e.rows.map((r) => r.id)); }"""
    there = [row(1, a, 0, 21, "device"), row(2, b, 1, 21, "device"), row(3, a, 60, 19, "device", frm=21), row(4, a, 120, 21, "device", frm=19)]
    ids = [x["id"] for x in there]
    assert page.evaluate(times, there) == [[ids[3]], [ids[2]], [ids[0], ids[1]]], "nobody joins over a change of one of the entry's devices"
    assert page.evaluate(times, there[1:]) == [[ids[3]], [ids[2]], [ids[1]]], "older rows read later do not regroup newer ones"

    def holiday(n, at, end):
        line = row(n, a, at, 16, "user", frm=None)
        line["changes"] = {"until": {"from": None, "to": end}}
        return line

    holidays = """(evs) => { const s = MassimoParts.log.setpoints;
      return s.fold(evs.map(s.row), () => '').map((e) => [e.moved, e.until, s.until(e)]); }"""
    got = page.evaluate(holidays, [holiday(1, 0, "2030-01-03 18:00"), holiday(2, 60, "2030-01-05 18:00")])
    assert [x[:2] for x in got] == [[False, "2030-01-05 18:00"], [False, "2030-01-03 18:00"]], got
    assert page_text(page, "setpoints.holidayUntil", until=page.evaluate("fmtUntil('2030-01-05 18:00')")) == got[0][2], got

    def source(*rows):
        return page.evaluate("(evs) => { const s = MassimoParts.log.setpoints; return s.source(s.fold(evs.map(s.row), () => '')[0], ''); }",
                             list(rows))

    linked = {"via": "link"}
    assert source(row(1, a, 0, 21, "user", summary=linked)) == \
        page_text(page, "setpoints.via", source=page_text(page, "setpoints.byMassimo"), via=page_text(page, "setpoints.via.link")), "the via"
    assert source(row(1, a, 0, 21, "user"), row(2, b, 1, 21, "user", summary=linked)) == page_text(page, "setpoints.byMassimo"), \
        "no via where the rows differ"
    stale = """async (ev) => { let asked = 0;
      const got = await MassimoParts.log.setpoints.read({ rows: [], before: undefined, ended: false },
        async () => (++asked < 3 ? [ev] : []), 1, () => false, () => true);
      return [asked, got]; }"""
    assert page.evaluate(stale, row(1, a, 0, 21, "user")) == [1, None], "a read nobody waits for ends at its page"


def test_a_rooms_changes_by_the_address(page, case):
    """The view of a room by its address: one entry for the command to both,
    the programme's switch, the followed turn and the command, each with from,
    to, the mode where it changed and the source; the room in the title; the
    help of "At the device"; a reload shows the same; the programme's switch
    takes its entries out, and the whole log leaves the view, Back returns."""
    room = page.evaluate(ROOM)
    a, b = room["devices"][:2]
    log = SetpointLog(page, changes(a, b))
    open_view(page, "setpoints=all&room=" + room["uid"])
    seen = entries(page, 4)
    kind = "WT " if a["type"] == "wall_thermostat" else "RT "
    at_device = page_text(page, "setpoints.by.device", device=kind + a["name"])
    num = (lambda s: s) if case.lang == "en" else (lambda s: s.replace(".", ","))
    assert seen == [
        [num("22.5 → 30.5 °C"), page_text(page, "log.mode.manual"), page_text(page, "setpoints.byMassimo")],
        [num("17.0 → 22.5 °C"), at_device],
        [num("21.0 → 17.0 °C"), page_text(page, "setpoints.by.program")],
        [num("17.0 → 21.0 °C"), "Anna"],
    ], seen
    assert room["name"] in page.locator("#logview h2").inner_text(), "the room in the title"
    for gone in ("#log-kind", "#log-device", "#log-level"):
        assert page.locator(gone).count() == 0, gone
    assert not page.locator("#sp-older").is_visible(), "the newest twenty have no Older"
    page.locator("#sp-lines .sp-help").click()
    assert wait_until(page, "!!document.querySelector('#sp-lines .tip-text:not(.hidden)')", 5), "the help"
    assert page_text(page, "setpoints.deviceHelp")[:20] in page.locator("#sp-lines .tip-text").inner_text()
    assert scroll_width(page) <= case.width, "nothing wider than the window"
    page.keyboard.press("Escape")

    page.reload()
    assert wait_until(page, "!!document.querySelector('#sp-lines[aria-busy=false]')", 30), "the view after a reload"
    assert entries(page, 4) == seen, "a reload shows the same view"

    page.locator("#logview label.switch").click()
    assert wait_until(page, "location.hash.includes('setpoints=no_program')", 5), "the switch in the address"
    assert entries(page, 3) == [seen[0], seen[1], seen[3]], "without the programme's"
    page.locator("#sp-whole").click()
    assert wait_until(page, "location.hash === '#log' && !!document.querySelector('#log-kind')", 5), "the whole log"
    assert has_focus(page, "#logview h2", 5), "the focus on the log's title"
    page.go_back()
    assert wait_until(page, "location.hash.includes('setpoints=no_program') && !!document.querySelector('#sp-lines')", 5), "Back"
    assert entries(page, 3) == [seen[0], seen[1], seen[3]], "the view again"
    show_view(page, "tiles")
    show_view(page, "log")
    assert wait_until(page, "location.hash === '#log' && !!document.querySelector('#log-kind')", 5), "from another page: the plain log"
    log.off()


def test_a_linked_change(page):
    """A change that another device's week programme made names that device
    by its kind and name, or a linked one where the page does not know it; the
    programme's switch takes it out, a live line's too."""
    room = page.evaluate(ROOM)
    a, b = room["devices"][:2]
    log = SetpointLog(page, [row(1, a, 0, 21.0, "program"), row(2, b, 60, 21.0, "linked", summary={"partner": a["rf"]}),
                             row(3, b, 3600, 17.0, "linked", frm=21.0, summary={"partner": "ffffff"})])
    open_view(page, "setpoints=all&room=" + room["uid"])
    kind = "WT " if a["type"] == "wall_thermostat" else "RT "
    assert [e[-1] for e in entries(page, 3)] == [
        page_text(page, "setpoints.by.linkedUnknown"), page_text(page, "setpoints.by.linked", device=kind + a["name"]),
        page_text(page, "setpoints.by.program")]
    assert page.locator("#sp-lines .sp-help").count() == 0, "no help of \"At the device\""

    page.locator("#logview label.switch").click()
    assert wait_until(page, "location.hash.includes('setpoints=no_program')", 5), "the switch in the address"
    entries(page, 0)
    wait_log_live(page)
    isolate_log(page)
    now = since_base()
    send(page, row(20, b, now, 16.0, "linked", summary={"partner": a["rf"]}))
    send(page, row(21, a, now, 23.0, "user", by={"name": "anna"}))
    assert entries(page, 1)[0][-1] == "anna", "the linked line left out"
    log.off()
    show_view(page, "tiles")


def test_twenty_entries_over_more_rows(page):
    """Thirty changes of fifteen rows each: "newest 20" asks on with before=
    until twenty entries are complete and shows twenty; under all events the
    first page shows its complete entries alone, and Older the rest."""
    room = page.evaluate(ROOM)
    a, b = room["devices"][:2]
    rows = [row(c * 15 + i, a if i % 2 else b, c * 600 + i, 18.0 + c % 2, "user", frm=19.0 - c % 2) for c in range(30) for i in range(15)]
    log = SetpointLog(page, rows)
    open_view(page, "setpoints=all&room=" + room["uid"])
    entries(page, 20)
    assert len(log.asked) == 2 and "before=%d" % rows[-200]["id"] in log.asked[1], log.asked
    log.asked.clear()
    page.locator("#sp-range").select_option("all")
    assert wait_until(page, "location.hash.includes('range=all')", 5), "the range in the address"
    entries(page, 13)  # 200 rows: thirteen whole changes and five rows of one more
    assert len(log.asked) == 1, log.asked
    for n in (14, 26, 27, 30):
        older = page.locator("#sp-older")
        if not older.is_enabled():
            break
        before = page.evaluate(ENTRIES + ".length")
        older.click()
        assert wait_until(page, "%s.length > %d && !!document.querySelector('#sp-lines[aria-busy=false]')" % (ENTRIES, before), 5), "Older, %d" % n
    entries(page, 30)
    assert wait_until(page, "document.querySelector('#sp-older').disabled", 5), "no older events"
    log.off()
    show_view(page, "tiles")


def test_live_lines(page):
    """A live line of a device of the room comes in on top, its mode's line
    joins it; another room's device does not, nor the programme's while the
    switch is off."""
    room = page.evaluate(ROOM)
    a, b = room["devices"][:2]
    log = SetpointLog(page, changes(a, b))
    open_view(page, "setpoints=no_program&room=" + room["uid"])
    entries(page, 3)
    wait_log_live(page)
    isolate_log(page)
    other = page.evaluate("(id) => { const d = state.rooms.find((r) => r.id !== id && r.devices.length).devices[0];"
                          " return { rf: d.rf_address, serial: d.serial, name: d.name, type: d.type }; }", room["id"])
    now = since_base()
    send(page, row(20, other, now, 24.0, "device"))
    send(page, row(21, a, now, 16.0, "program"))
    send(page, row(22, a, now, 23.0, "user", by={"name": "anna"}))
    top = entries(page, 4)[0]
    assert top[-1] == "anna", top
    send(page, row(23, a, now + 45, 23.0, "user", frm=None, mode="manual", by={"name": "anna"}))
    assert wait_until(page, "!!document.querySelector('#sp-lines .sp-entry .sp-mode')", 5), "the mode's line"
    top = entries(page, 4)[0]
    assert page_text(page, "log.mode.manual") in top and top[-1] == "anna", top
    log.off()
    show_view(page, "tiles")


def test_no_change_and_a_load_that_fails(page, watch):
    """A room without a change says so; a load that fails shows as the log
    shows it."""
    room = page.evaluate(ROOM)
    log = SetpointLog(page, [])
    open_view(page, "setpoints=all&room=" + room["uid"])
    assert page.locator("#sp-lines .sp-none").inner_text() == page_text(page, "setpoints.none")
    watch.expected.append(("/log?setpoints=all&limit=200&room=" + room["uid"], 503))  # the load that fails
    log.fail = True
    page.evaluate("MassimoParts.log.load()")
    assert wait_until(page, "!!document.querySelector('#sp-lines .log-line.kind-error')", 5), "the failure"
    assert "the server is starting" in page.locator("#sp-lines .log-line.kind-error").inner_text()
    assert page.locator("#sp-lines .sp-none").count() == 0
    wait_log_live(page)
    isolate_log(page)
    send(page, row(1, room["devices"][0], since_base(), 21.0, "user"))
    entries(page, 1)
    assert page.locator("#sp-lines .log-line.kind-error").count() == 1, "the live line beside the failure"
    log.off()
    show_view(page, "tiles")


def test_live_lines_beside_the_stored(page):
    """A live line the page read too counts once; another device's does not
    come into a device's view; a live entry stays where its device moves
    to another room."""
    room = page.evaluate(ROOM)
    a, b = room["devices"][:2]
    rows = changes(a, b)
    log = SetpointLog(page, rows)
    open_view(page, "setpoints=all&device=" + a["serial"])
    log.all = rows = [x for x in rows if x["device"] == a["rf"]]
    page.evaluate("MassimoParts.log.load()")
    entries(page, 4)
    wait_log_live(page)
    isolate_log(page)
    now = since_base()
    send(page, rows[-1])  # the command's mode, which a second time would be an entry of its own
    send(page, row(20, b, now, 24.0, "device"))
    send(page, row(21, a, now, 23.0, "user"))
    seen = entries(page, 5)
    assert [e for e in seen if page_text(page, "log.mode.manual") in e] == [seen[1]], seen

    log.all = []
    open_view(page, "setpoints=all&room=" + room["uid"])
    entries(page, 0)
    send(page, row(22, b, now, 24.0, "device"))
    entries(page, 1)

    def moved(rooms):
        gone = [d for r in rooms for d in r["devices"] if d["rf_address"] == b["rf"]]
        for r in rooms:
            r["devices"] = [d for d in r["devices"] if d["rf_address"] != b["rf"]]
        next(r for r in rooms if r["room_uid"] != room["uid"])["devices"].extend(gone)
        return rooms

    reads_of(page).change(ROOMS, moved)
    page.evaluate("loadRooms()")
    assert wait_until(page, "!state.rooms.find((r) => r.room_uid === '%s').devices.some((d) => d.rf_address === '%s')"
                      % (room["uid"], b["rf"]), 5), "moved"
    entries(page, 1)
    reads_of(page).clear(ROOMS)
    page.evaluate("loadRooms()")
    log.off()
    show_view(page, "tiles")


def test_a_range_and_an_answer_too_late(page, watch):
    """A time range shows no row from before it; the answer of a load that
    another has overtaken is dropped."""
    room = page.evaluate(ROOM)
    a, b = room["devices"][:2]
    now = since_base()
    log = SetpointLog(page, [row(1, a, now - 3700, 18.0, "user"), row(2, a, now - 3500, 19.0, "user")])
    open_view(page, "setpoints=all&range=1h&room=" + room["uid"])
    assert "19" in entries(page, 1)[0][0]

    log.holding = True
    page.evaluate("() => { MassimoParts.log.load(); }")  # not awaited: its answer is held
    assert wait_until(page, "!!document.querySelector('#sp-lines[aria-busy=true]')", 5), "a load on its way"
    log.all = [row(3, a, now - 60, 25.0, "user")]
    page.evaluate("MassimoParts.log.load()")
    assert "25" in entries(page, 1)[0][0]
    log.all = [row(4, a, now - 60, 12.0, "user")]
    with page.expect_response(lambda r: "setpoints=" in r.url) as late:
        log.answer(log.held.pop())
    late.value.finished()
    frames(page)
    assert "25" in entries(page, 1)[0][0], "the late answer dropped"

    log.holding = True
    page.evaluate("() => { MassimoParts.log.load(); }")
    assert wait_until(page, "!!document.querySelector('#sp-lines[aria-busy=true]')", 5), "a load on its way"
    page.evaluate("MassimoParts.log.load()")
    entries(page, 1)
    watch.expected.append((log.held[0].request.url, 503))
    with page.expect_response(lambda r: "setpoints=" in r.url) as late:
        log.held.pop().fulfill(status=503, body="busy")
    late.value.finished()
    frames(page)
    assert page.locator("#sp-lines .log-line.kind-error").count() == 0, "the late failure dropped"
    log.off()
    show_view(page, "tiles")


def test_a_resync_reads_on(page, watch):
    """At the stream's resync the view reads on from its newest line: what
    Older fetched stays, nothing is loaded anew. Older asks first whether
    the server still has that line."""
    room = page.evaluate(ROOM)
    a, b = room["devices"][:2]
    rows = [row(c, a, c * 600, 18.0 + c % 2, "user", frm=19.0 - c % 2) for c in range(250)]
    log = SetpointLog(page, rows)
    open_view(page, "setpoints=all&range=all&room=" + room["uid"])
    entries(page, 199)
    page.locator("#sp-older").click()
    entries(page, 250)
    log.asked.clear()
    log.all = rows + [row(300, b, 300 * 600, 25.0, "user")]
    page.evaluate("state.events.dispatchEvent(new MessageEvent('resync', { data: '{}' }))")
    assert "25" in entries(page, 251)[0][0], "the line the stream missed"
    assert len(log.asked) == 1 and "after=%d" % rows[-1]["id"] in log.asked[0], log.asked

    log.all = rows
    # Another address loads the view anew, with no calendar range (the month's starts on the 1st, past rows of two days back).
    open_view(page, "setpoints=no_program&range=all&room=" + room["uid"])
    entries(page, 199)
    log.all, log.gone = [row(400, a, 400 * 600, 14.0, "user")], True  # another log, which ends before the newest line read
    watch.expected.append(("after=%d" % rows[-1]["id"], 409))
    page.locator("#sp-older").click()
    assert "14" in entries(page, 1)[0][0], "Older loads the view anew"
    log.off()
    show_view(page, "tiles")


def test_a_room_or_device_that_is_not_here(page):
    """A room or device the Cube does not have, or that no Cube could, says
    so; a room that is gone, its lines kept, shows them."""
    room = page.evaluate(ROOM)
    a = room["devices"][0]
    log = SetpointLog(page, [])
    for query, key in (("room=nothing", "noRoom"), ("room=0b0c0d0e-1111-4222-8333-444455556666", "noRoom"),
                       ("device=KEQ0000999", "noDevice"), ("device=xyz", "noDevice")):
        log.asked.clear()
        open_view(page, "setpoints=all&" + query)
        want = page_text(page, "setpoints." + key)
        assert wait_until(page, "document.querySelector('#sp-lines .sp-none')?.textContent === %s" % json.dumps(want), 5), query
        assert query in page.evaluate("location.hash"), "kept in the address"
        assert bool(log.asked) == (query != "device=xyz"), log.asked
    log.all = [row(1, a, 0, 21.0, "user")]
    open_view(page, "setpoints=all&room=0b0c0d0e-1111-4222-8333-777788889999")
    entries(page, 1)
    log.off()
    show_view(page, "tiles")


def test_the_view_lists_the_cubes_and_shows_the_one_chosen(page, after_pages, watch):
    """The plain log on All Cubes, then a room's view: its head names the
    Cubes, the view's chosen. Another Cube chosen there, the view is that
    Cube's whole, the room dropped with the Cube it was on, read from that
    Cube's log; Whole log goes back to All Cubes. A Cube removed while the
    view shows it ends the view."""
    room = page.evaluate(ROOM)
    log = SetpointLog(page, [])
    api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
    after_pages(lambda: undo("the second Cube", lambda: api_call("DELETE", "api/v1/cubes/" + SECOND)))
    page.evaluate("loadCubes()")
    show_view(page, "log")
    assert wait_until(page, "!document.getElementById('log-cubes').classList.contains('hidden')", 5)
    page.locator("#log-cubes").select_option("all")
    assert wait_until(page, "location.hash.includes('cubes=all')", 5)
    show_view(page, "tiles")
    open_view(page, "setpoints=all&room=" + room["uid"])
    choice = page.locator("#sp-cube")
    assert choice.input_value() == "KEQ0000100", "the Cube the view is of"
    assert choice.locator("option").evaluate_all("(o) => o.map((x) => x.value)") == ["KEQ0000100", SECOND]
    assert scroll_width(page) <= page.viewport_size["width"], "the head with its choice fits"
    with page.expect_response(lambda r: urlparse(r.url).path.endswith("/api/v1/cubes/%s/log" % SECOND)):
        choice.select_option(SECOND)
    assert wait_until(page, "location.hash === '#log?setpoints=all' && state.serial === '%s'" % SECOND, 5), \
        page.evaluate("location.hash")
    assert choice.input_value() == SECOND
    page.locator("#sp-whole").click()
    assert wait_until(page, "location.hash === '#log?cubes=all' && !!document.querySelector('#log-kind')", 5), \
        page.evaluate("location.hash")
    open_view(page, "setpoints=all")
    answered(page)  # nothing of the second Cube's out as it goes behind the page
    # what a poll or the stream may still ask of it until the page has read the list again
    watch.expected.extend((f"cubes/{SECOND}{read}", 404) for read in ("", "/rooms?devices=all", "/devices?devices=real", "/config/run"))
    api_call("DELETE", "api/v1/cubes/" + SECOND)
    page.evaluate("loadCubes()")
    assert wait_until(page, "!MassimoParts.log.state.setpoints && location.hash === '#log?cubes=all'", 5), "the view ended with its Cube"
    assert wait_until(page, "!MassimoParts.log.state.loading", 5)
    log.off()
    answered(page)  # nothing of the second Cube's still being read
    page.locator("#log-clear").click()
    show_view(page, "tiles")


def test_a_room_command_is_one_entry(page, case):
    """On the server: a setpoint sent to a room of two thermostats is one
    entry of its view, and of one of its devices' view."""
    room, other = page.evaluate(RADIATORS)[:2]
    temp = 22.5 + (case.width < 500) + 2 * (case.lang == "de")  # a new one for each case: the file's cases share the server
    # no room of the Cube holds two, so one moves in, without the copy of the room's settings: the server would keep those
    # as written past the fake Cube's reset, and a later file's backup would differ from the Cube by them.
    # A placement takes longer than the usual limit of a request: it sends the link to the device
    api_call("PUT", "/api/v1/cubes/KEQ0000100/devices/" + other["rf"], {"room_id": room["id"], "copy": False}, seconds=60)
    api_call("PUT", "/api/v1/cubes/KEQ0000100/rooms/%d/setpoint" % room["id"], {"mode": "manual", "temp": temp}, seconds=60)
    def moved():
        """Both thermostats' rows of the command, once the server has kept them."""
        kept = api_call("GET", "/api/v1/cubes/KEQ0000100/log?setpoints=all&room=" + room["uid"])
        return {x["device"] for x in kept if (x.get("changes") or {}).get("setpoint", {}).get("to") == temp}

    def read():
        api_call("POST", "/api/v1/cubes/KEQ0000100/refresh")  # no poll: the server reads what the Cube holds
        return moved()

    ok, seen = settled(page, read, lambda got: {room["rf"], other["rf"]} <= got, 20)
    assert ok, seen
    open_view(page, "setpoints=all&room=" + room["uid"])
    mine = "%s.filter((e) => /→ %d[.,]5/.test(e.querySelector('.sp-change').innerText))" % (ENTRIES, int(temp))
    assert wait_until(page, "%s.length === 1" % mine, 10), page.locator("#sp-lines").inner_text()
    assert "owner" in page.evaluate(mine + "[0].innerText"), "the token's user by name"
    open_view(page, "setpoints=all&device=" + other["serial"])
    assert wait_until(page, "%s.length === 1" % mine, 10), page.locator("#sp-lines").inner_text()
    assert other["name"] in page.locator("#logview h2").inner_text(), "the device in the title"
    show_view(page, "tiles")


@pytest.mark.cases("390-en", "1100-de")
def test_an_apartments_changes(page, case, after_pages):
    """With an apartment chosen the view is of its rooms, read from the
    server's log by each room: the server's own change live and after a
    reload, a change by a user it may not name as "Someone else", and a room of
    the Cube that is not in the apartment says so."""
    rooms = page.evaluate(RADIATORS)
    assert len(rooms) >= 2, "two rooms with a radiator thermostat"
    here, there = rooms[0], rooms[1]
    key, uid = make_apartment(case, after_pages, "sp", "Setpoints")
    api_call("PUT", "api/v1/apartments/%s/rooms/%s" % (key, here["uid"]))
    choose_apartment(page, uid)
    open_view(page, "setpoints=all&range=1h&room=" + here["uid"])

    temp = 23.5 + (case.width < 500) + 2 * (case.lang == "de")  # a new one for each case: the file's cases share the server
    api_call("PUT", "api/v1/cubes/%s/rooms/%d/setpoint" % (CUBE, here["id"]), {"temp": temp, "mode": "manual"}, seconds=60)
    top = "%s[0]?.innerText || ''" % ENTRIES
    set_to = "%.1f °C" % temp if case.lang == "en" else ("%.1f °C" % temp).replace(".", ",")

    def read():
        api_call("POST", "api/v1/cubes/%s/refresh" % CUBE)  # no poll: the server reads what the Cube holds
        return page.evaluate(top)

    ok, seen = settled(page, read, lambda got: set_to in got, 30)
    assert ok, "the live line: " + seen
    page.reload()
    assert wait_until(page, "!!document.querySelector('#sp-lines[aria-busy=false]') && (%s).includes(%s)"
                      % (top, json.dumps(set_to)), 30), "after a reload: " + page.evaluate(top)
    room_name = page.evaluate("(uid) => state.rooms.find((r) => r.room_uid === uid).name", here["uid"])
    assert room_name in page.locator("#logview h2").inner_text(), "the room in the title"
    other = {"name": "anna", "display_name": "Anna"}
    assert wait_until(page, "state.aptEventsOpen", 10), "the apartment's stream"
    # a second on: since_base cuts the time to the second, in which the change above may have come
    line = row(1, dict(here, type="radiator_thermostat"), since_base() + 1, 23.0, "other", by=None)
    line.pop("id")
    page.evaluate("(e) => state.aptEvents.dispatchEvent(new MessageEvent('state', { data: JSON.stringify(e) }))", line)
    assert wait_until(page, "(%s).includes(%s)" % (top, json.dumps(page_text(page, "setpoints.by.other"))), 10), "Someone else: " + page.evaluate(top)
    assert other["display_name"] not in page.evaluate(top)
    for query, text in (("room=" + there["uid"], "setpoints.noRoomApartment"), ("device=" + there["serial"], "setpoints.noDeviceApartment")):
        open_view(page, "setpoints=all&" + query)
        assert wait_until(page, "document.querySelector('#sp-lines .sp-none')?.textContent === %s" % json.dumps(page_text(page, text)), 10), query
        assert page.locator("#sp-lines .sp-entry").count() == 0, query
    assert scroll_width(page) <= case.width, "nothing wider than the window"
    show_view(page, "tiles")
    show_cubes(page, CUBE)


class ManyRooms:
    """An apartment the page is told has rooms of its own, listed by the
    test, and whose log by room the test answers: rows of set_by "proxy",
    each naming its id as the client, newest last."""

    def __init__(self, page, rows_of):
        self.rooms, self.rows_of, self.asked, self.template = [], rows_of, [], None
        safe_route(page, re.compile(r"/api/v1/apartments/[^/]+/rooms\?"), self.list_rooms)
        safe_route(page, re.compile(r"/api/v1/log\?"), self.log)

    @staticmethod
    def uid(n):
        return "00000000-0000-4000-8000-%012d" % n

    def room(self, n):
        device = dict(self.template["devices"][0], rf_address="0b%04x" % n, name="T%02d" % n)
        return dict(self.template, id=100 + n, room_uid=self.uid(n), name="R%02d" % n, devices=[device])

    def list_rooms(self, route):
        answer = route.fetch()
        real = answer.json()
        self.template = self.template or next(r for r in real if r["devices"])
        route.fulfill(response=answer, json=[self.room(n) for n in self.rooms])

    def log(self, route):
        q = {k: v[0] for k, v in parse_qs(urlsplit(route.request.url).query).items()}
        if "setpoints" not in q:
            route.fulfill(json=[])  # Older's look whether the log is still the same
            return
        self.asked.append(q)
        n = int(q["room"][-12:])
        before = int(q.get("before", 10**9))
        rows = [i for i in self.rows_of(n) if i < before][-int(q["limit"]):]
        route.fulfill(json=[self.line(n, i) for i in rows])

    def line(self, n, i):
        at = datetime.now(timezone.utc) - timedelta(seconds=(2000 - i) * 600)
        device = {"rf": "0b%04x" % n, "serial": "", "name": "T%02d" % n, "type": "radiator_thermostat"}
        return dict(row(i, device, int((at - BASE).total_seconds()), 20.0, "proxy", summary={"remote": "row%04d." % i}), id=i)


def shown_rows(page):
    return [int(n) for n in re.findall(r"row(\d{4})\.", page.evaluate("document.querySelector('#sp-lines').innerText"))]


def many_rooms_view(page, case, after_pages, rows_of, rooms):
    key, uid = make_apartment(case, after_pages, "mr", "Many")
    room = page.evaluate(RADIATORS)[0]
    api_call("PUT", "api/v1/apartments/%s/rooms/%s" % (key, room["uid"]))
    stub = ManyRooms(page, rows_of)
    stub.rooms = rooms
    choose_apartment(page, uid)
    open_view(page, "setpoints=all&range=all")
    return stub


def test_an_apartment_of_many_rooms(page, case, after_pages):
    """Each of many rooms is asked for its share of a page, the list goes
    down only to where every room is read, and Older reads on the rooms that
    hold it back, from their own oldest row: none missing, none twice."""
    every = range(1, 1001)

    def rows_of(n):  # room 1 is as busy as the 19 others together
        return [i for i in every if (i % 2 == 0 if n == 1 else i % 2 == 1 and (i // 2) % 19 == n - 2)]

    stub = many_rooms_view(page, case, after_pages, rows_of, list(range(1, 21)))
    assert len(stub.asked) == 20 and {q["limit"] for q in stub.asked} == {"20"}, stub.asked
    seen = shown_rows(page)
    assert seen == list(range(1000, 1000 - len(seen), -1)) and len(seen) >= 30, seen
    for older in (1, 2):
        stub.asked.clear()
        page.click("#sp-older")
        assert wait_until(page, "document.querySelectorAll('#sp-lines .sp-entry').length > %d && !!document.querySelector('#sp-lines[aria-busy=false]')" % len(seen), 10), "Older %d" % older
        # the busy room alone holds the list back
        assert [(q["room"], q["limit"]) for q in stub.asked] == [(stub.uid(1), "20")] and "before" in stub.asked[0], stub.asked
        more = shown_rows(page)
        assert more == list(range(1000, 1000 - len(more), -1)), "none missing, none twice: %s" % more
        seen = more


def test_the_view_reads_anew_where_the_apartments_rooms_change(page, case, after_pages):
    """A room added to the apartment while the view is open shows its older
    rows, and a room it loses takes its rows with it."""
    stub = many_rooms_view(page, case, after_pages, lambda n: [n, 10 + n], [1, 2])
    assert sorted(shown_rows(page)) == [1, 2, 11, 12]
    for rooms, want in (([1, 2, 3], [1, 2, 3, 11, 12, 13]), ([2], [2, 12])):
        stub.rooms = rooms
        page.evaluate("() => { loadRooms(); }")
        ok = wait_until(page, "(document.querySelector('#sp-lines[aria-busy=false]')?.innerText.match(/row\\d{4}\\./g) || []).length === %d" % len(want), 10)
        assert ok and sorted(shown_rows(page)) == want, (rooms, shown_rows(page))


LIST = ".sp-box:not(.hidden)"


def device_row(page, rid, rf):
    """The device's row in its room's list, the list opened."""
    tile = page.locator('.room[data-id="%s"]' % rid)
    if not tile.locator(".devices:not(.hidden)").count():
        tile.locator(".tile-info").click()
    return tile.locator('.device[data-rf="%s"]' % rf)


def listed(page, n):
    """The list's changes, n of them once it is loaded: each as its setpoint."""
    loaded = "!!document.querySelector('.sp-box:not(.hidden) .sp-list[aria-busy=false]')"
    assert wait_until(page, loaded, 5), "the list, loaded"
    got = page.locator(LIST + " .sp-entry .sp-change").all_inner_texts()
    assert len(got) == n, got
    return [int(x.split("→")[-1].replace("°C", "").strip().split(",")[0].split(".")[0]) for x in got]


def inside_window(page, sel):
    """Whether the element of sel, and all that it holds, lies between the
    window's sides. The page itself is not asked: a device's row of values is
    wider than its tile in a window of 320 px, with or without the box."""
    return page.evaluate("(s) => { const box = document.querySelector(s), w = document.documentElement.clientWidth;"
                         " return [box, ...box.querySelectorAll('*')].map((e) => e.getBoundingClientRect())"
                         ".every((r) => !r.width || (r.left >= 0 && r.right <= w)); }", sel)


def test_the_list_shows_three_changes_over_more_rows(page, case):
    """A device's menu ⋯ lists the last three changes: five changes of forty
    rows each, the third half in the first page, which is read on with before=
    until it is complete, so that it shows from where its first row came; the box stays in the window; More …
    opens the device's view, the menu closed and the focus on its title; each
    opening reads anew."""
    d = page.evaluate(RADIATORS)[0]
    device = {"rf": d["rf"], "serial": d["serial"], "name": d["name"], "type": "radiator_thermostat"}
    rows = [row(c * 40 + i, device, c * 600 + i, 17.0 + c, "user", frm=16.0 + c if i == 0 else 30.0,
                by={"name": "a-rather-long-name-of-somebody-" * 2}) for c in range(5) for i in range(40)]
    log = SetpointLog(page, rows)
    line = device_row(page, d["id"], d["rf"])
    choose_dots(line, ".menu-setpoints")
    assert listed(page, 3) == [21, 20, 19], "the newest first"
    third = page.locator(LIST + " .sp-change").nth(2).inner_text().replace(",", ".")
    assert third.startswith("18.0"), "complete: from its first row, not from the half read: " + third
    assert len(log.asked) == 2, log.asked
    assert "setpoints=all" in log.asked[0] and "device=" + d["serial"] in log.asked[0] and "before=%d" % rows[-100]["id"] in log.asked[1], log.asked
    assert line.locator("details.dots").get_attribute("open") is not None, "it opens in place"
    assert inside_window(page, LIST), "within the window"
    page.set_viewport_size({"width": 320, "height": 640})
    assert wait_until(page, "document.documentElement.clientWidth <= 320", 5)
    frames(page)
    assert inside_window(page, LIST), "within a window of 320 px"
    page.set_viewport_size({"width": case.width, "height": 900})
    frames(page)

    log.asked.clear()
    dots_button(line).click()
    assert wait_until(page, "!document.querySelector('.device details.dots[open]')", 5), "closed"
    dots_button(line).click()
    assert not page.locator(LIST).count(), "the box went with its menu"
    line.locator(".menu-setpoints").click()
    listed(page, 3)
    assert log.asked, "read again"

    page.locator(LIST + " .sp-more").click()
    assert wait_until(page, "location.hash === '#log?setpoints=all&device=%s'" % d["serial"], 5), page.evaluate("location.hash")
    assert has_focus(page, "#logview h2", 5), "the focus on the view's title"
    assert not page.locator("details.dots[open]").count() and not page.locator(LIST).count(), "the menu closed"
    entries(page, 5)
    log.off()
    show_view(page, "tiles")


def test_the_list_holds_the_last_hour(page):
    """More than three where the last hour holds more: six changes of the hour
    of forty rows each and two older ones, the six listed, read on past the
    page that has three; read after the box was placed, they are all in view,
    the page scrolled for them again."""
    d = page.evaluate(RADIATORS)[0]
    device = {"rf": d["rf"], "serial": d["serial"], "name": d["name"], "type": "radiator_thermostat"}
    now = since_base()
    old = [row(n, device, now - 90000 + n * 600, 10.0 + n, "user") for n in range(2)]
    new = [row(10 + n * 40 + i, device, now - 3000 + n * 500 + i, 20.0 + n, "user") for n in range(6) for i in range(40)]
    log = SetpointLog(page, old + new)
    log.holding = True
    choose_dots(device_row(page, d["id"], d["rf"]), ".menu-setpoints")
    assert wait_until(page, "!!document.querySelector('.sp-box .sp-list[aria-busy=true]')", 5), "loading"
    log.answer(log.held.pop())
    assert listed(page, 6) == [25, 24, 23, 22, 21, 20]
    assert len(log.asked) == 3, log.asked
    hidden = "(() => { const b = document.querySelector('.sp-box:not(.hidden) .float-body'); return b.scrollHeight - b.clientHeight; })()"
    assert wait_until(page, hidden + " <= 1", 5), "no change out of view: %s px" % page.evaluate(hidden)
    log.off()


def test_the_list_names_the_linked_device(page):
    """In a device's list too, a change names the device it follows."""
    a, b = page.evaluate(RADIATORS)[:2]
    device = {"rf": b["rf"], "serial": b["serial"], "name": b["name"], "type": "radiator_thermostat"}
    log = SetpointLog(page, [row(1, device, since_base(), 21.0, "linked", summary={"partner": a["rf"]})])
    choose_dots(device_row(page, b["id"], b["rf"]), ".menu-setpoints")
    assert listed(page, 1) == [21]
    assert page.locator(LIST + " .sp-source").inner_text() == page_text(page, "setpoints.by.linked", device="RT " + a["name"])
    log.off()


def test_the_list_by_keyboard(page):
    """Enter opens the list from its item, the focus on More …, the arrows
    moving between the box's buttons alone; Escape closes the box alone, the focus on the item,
    then the menu, the focus on ⋯; the help of "At the device" opens in the
    box, which stays; Enter on More … opens the view."""
    d = page.evaluate(RADIATORS)[0]
    device = {"rf": d["rf"], "serial": d["serial"], "name": d["name"], "type": "radiator_thermostat"}
    log = SetpointLog(page, [row(1, dict(device, name="Named before"), 0, 21.0, "device")])
    line = device_row(page, d["id"], d["rf"])
    dots_button(line).focus()
    page.keyboard.press("Enter")
    for _ in range(6):
        if "menu-setpoints" in page.evaluate("document.activeElement.className"):
            break
        page.keyboard.press("ArrowDown")
    page.keyboard.press("Enter")
    listed(page, 1)
    assert has_focus(page, LIST + " .sp-more", 5), "the focus on More …"
    for key, want in (("ArrowDown", ".sp-help"), ("ArrowDown", ".sp-more"), ("ArrowUp", ".sp-help"), ("ArrowUp", ".sp-more")):
        page.keyboard.press(key)
        assert has_focus(page, LIST + " " + want), key + " moves in the box, round"
    assert page.locator(LIST).get_attribute("aria-label") == page_text(page, "setpoints.titleOf", name=d["name"]), "the box named"
    assert d["name"] in page.locator(LIST + " .sp-help").inner_text(), "the device by the name the page knows, not the row's"

    page.locator(LIST + " .sp-more").focus()
    page.keyboard.press("Tab")
    assert wait_until(page, "!document.querySelector('.sp-box:not(.hidden)')", 5), "Tab past the box's last button closes it"
    line.locator(".menu-setpoints").focus()
    page.keyboard.down("Enter")
    listed(page, 1)
    page.keyboard.down("Enter")  # held: the key repeats on More …
    frames(page)
    page.keyboard.up("Enter")
    assert page.locator(LIST).count() == 1 and "setpoints" not in page.evaluate("location.hash"), "a held Enter goes no further"

    page.locator(LIST + " .sp-help").click()
    assert wait_until(page, "!!document.querySelector('.sp-box .tip-text:not(.hidden)')", 5), "the help"
    assert page.locator(LIST).count() == 1 and line.locator("details.dots").get_attribute("open") is not None, "list and menu stay"
    page.keyboard.press("Escape")  # the help
    assert wait_until(page, "!document.querySelector('.sp-box .tip-text:not(.hidden)')", 5) and page.locator(LIST).count() == 1
    page.keyboard.press("Escape")
    assert wait_until(page, "!document.querySelector('.sp-box:not(.hidden)')", 5), "Escape closes the box"
    assert has_focus(page, ".device .menu-setpoints"), "the focus on the item"
    assert line.locator("details.dots").get_attribute("open") is not None, "the menu still open"
    page.keyboard.press("Escape")
    assert line.locator("details.dots").get_attribute("open") is None and has_focus(page, ".device details.dots > summary"), "then the menu"

    page.keyboard.press("Enter")
    line.locator(".menu-setpoints").focus()
    page.keyboard.press("Enter")
    listed(page, 1)
    page.keyboard.press("Enter")
    assert has_focus(page, "#logview h2", 5), "More … by the keyboard"
    assert "setpoints=all&device=" in page.evaluate("location.hash")
    log.off()
    show_view(page, "tiles")


def test_the_list_without_a_change_and_one_that_fails(page, watch):
    """While it loads the list says so; a device without a change says that;
    a load that fails says so with Try again, which reads again."""
    d = page.evaluate(RADIATORS)[0]
    device = {"rf": d["rf"], "serial": d["serial"], "name": d["name"], "type": "radiator_thermostat"}
    log = SetpointLog(page, [])
    log.holding = True
    line = device_row(page, d["id"], d["rf"])
    choose_dots(line, ".menu-setpoints")
    assert wait_until(page, "!!document.querySelector('.sp-box .sp-list[aria-busy=true]')", 5), "loading"
    assert page.locator(LIST + " .sp-list").inner_text().strip() == page_text(page, "setpoints.loading")
    assert page.locator(LIST + " .sp-list").get_attribute("aria-live") == "polite", "a screen reader is told what comes into it"
    log.answer(log.held.pop())
    listed(page, 0)
    assert page.locator(LIST + " .sp-none").inner_text() == page_text(page, "setpoints.none")
    dots_button(line).click()

    log.fail = True
    watch.expected.append(("device=" + d["serial"], 503))  # the load that fails
    choose_dots(line, ".menu-setpoints")
    listed(page, 0)
    assert "the server is starting" in page.locator(LIST + " .sp-failed").inner_text()
    assert not page.locator(LIST + " .sp-none").count(), "a failure is not \"no change\""
    log.fail, log.lines = False, [row(1, device, 0, 21.0, "user")]
    log.all = log.lines
    page.locator(LIST + " .sp-retry").click()
    assert wait_until(page, "!!document.querySelector('.sp-box .sp-entry')", 5), "read again"
    assert listed(page, 1) == [21]
    assert has_focus(page, LIST + " .sp-more"), "the focus kept in the box"
    log.off()


def test_the_list_closed_while_it_reads_reads_no_further(page):
    """A box closed with a page on its way asks for no more."""
    d = page.evaluate(RADIATORS)[0]
    device = {"rf": d["rf"], "serial": d["serial"], "name": d["name"], "type": "radiator_thermostat"}
    log = SetpointLog(page, [row(n, device, n, 21.0, "user") for n in range(150)])
    log.holding = True
    line = device_row(page, d["id"], d["rf"])
    choose_dots(line, ".menu-setpoints")
    assert wait_until(page, "!!document.querySelector('.sp-box .sp-list[aria-busy=true]')", 5), "loading"
    page.keyboard.press("Escape")
    assert wait_until(page, "!document.querySelector('.sp-box:not(.hidden)')", 5), "closed"
    with page.expect_response(lambda r: "setpoints=" in r.url) as late:
        log.answer(log.held.pop())
    late.value.finished()
    frames(page)
    frames(page)
    assert len(log.asked) == 1, log.asked
    log.off()


# Whether the open help is in sight: its start, and its end too unless it is higher than the box's text, in the text's box and on top there.
IN_SIGHT = """() => { const text = document.querySelector('.sp-box:not(.hidden) .tip-text:not(.hidden)');
  if (!text) return 'no help';
  const r = text.getBoundingClientRect(), b = text.closest('.float-body').getBoundingClientRect();
  if (r.bottom > text.closest('.sp-entry').getBoundingClientRect().bottom + 1) return 'the help is not in its line';
  const seen = (y) => y > 0 && y < innerHeight && document.elementFromPoint(r.left + r.width / 2, y)?.closest('.tip-text') === text;
  const fits = r.height <= b.height + 1;
  const ok = r.top >= b.top - 1 && seen(r.top + 4) && (!fits || (r.bottom <= b.bottom + 1 && seen(r.bottom - 4)));
  return ok ? 'ok' : `text ${r.top}..${r.bottom}, box ${b.top}..${b.bottom}, window ${innerHeight}`; }"""
SIZES = ((390, 700), (390, 844), (320, 640), (667, 320), (1100, 900))


@pytest.mark.parametrize("changes_listed", [3, 8])
def test_the_help_opens_in_sight(page, case, changes_listed):
    """The help of "At the device" of the last change listed shows whole, or
    from its start where it is higher than the box, on a phone, a phone on its
    side and a desktop, and stays so."""
    d = page.evaluate(RADIATORS)[0]
    device = {"rf": d["rf"], "serial": d["serial"], "name": d["name"], "type": "radiator_thermostat"}
    now = since_base()
    SetpointLog(page, [row(n, device, now - 3000 + n * 360, 18.0 + n, "device" if n == 0 else "user")
                       for n in range(changes_listed)])
    for width, height in SIZES:
        page.set_viewport_size({"width": width, "height": height})
        frames(page)
        line = device_row(page, d["id"], d["rf"])
        choose_dots(line, ".menu-setpoints")
        listed(page, changes_listed)
        page.locator(LIST + " .sp-help").click()
        ok, got = settled(page, lambda: page.evaluate(IN_SIGHT), lambda g: g == "ok")
        assert ok, "%dx%d: %s" % (width, height, got)
        frames(page)
        frames(page)
        assert page.evaluate(IN_SIGHT) == "ok", "%dx%d: it stays" % (width, height)
        for _ in range(3):  # the help, the box, the menu
            page.keyboard.press("Escape")
        assert wait_until(page, "!document.querySelector('.device details.dots[open]')", 5), "closed"
    page.set_viewport_size({"width": case.width, "height": 900})


@pytest.mark.parametrize("role", ["viewer", "guest"])
def test_the_list_for_a_viewer_and_which_rows_have_it(page, role):
    """A role that may only read, and one that may set temperatures, in a
    Cube's view have the item in the ⋯ of an RT's row and see the list; a room's ⋯ holds
    Boost too for the guest; a window contact's row and a virtual WT's have
    none."""
    d = page.evaluate(RADIATORS)[0]
    log = SetpointLog(page, [])
    more = ["setpoint"] if role == "guest" else []
    routed = stub_me(page, ["read", "preferences", "notifications"] + more)
    line = device_row(page, d["id"], d["rf"])
    choose_dots(line, ".menu-setpoints")
    listed(page, 0)
    named = "(bs) => bs.map((b) => b.className.split(' ')[0])"
    shown = line.locator(".menu-items > button:visible").evaluate_all(named)
    assert shown == ["menu-setpoints", "life-history-open"], f"beside the life history, which every role reads: {shown}"
    dots_button(line).click()
    tile = page.locator('.room[data-id="%s"]' % d["id"])
    choose_dots(tile.locator(".tile-head"), ".menu-setpoints")
    listed(page, 0)
    shown = tile.locator(".tile-head .menu-items > button:visible")
    assert shown.count() == (2 if role == "guest" else 1), shown.all_inner_texts()
    none = """() => { const all = state.rooms.flatMap((r) => r.devices.concat(r.vwt ? [r.vwt] : []));
      const rfs = (f) => [...document.querySelectorAll('.room .device')].filter((e) => all.some((d) => d.rf_address === e.dataset.rf && f(d)));
      return [rfs((d) => d.virtual), rfs((d) => d.type === 'shutter_contact')].map((es) => [es.length, es.filter((e) => e.querySelector('.menu-setpoints')).length]); }"""
    page.evaluate("state.rooms.forEach((r) => { const t = document.querySelector('.room[data-id=\"' + r.id + '\"]');"
                  " if (t.querySelector('.devices.hidden')) t.querySelector('.tile-info').click(); })")
    (virtual, contacts) = page.evaluate(none)
    assert virtual[0] and contacts[0], "rows of both kinds"
    assert virtual[1] == 0 and contacts[1] == 0, "no item on them"
    page.unroute("**/api/v1/me", routed)
    log.off()
