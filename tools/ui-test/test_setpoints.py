# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The log's view of setpoint changes (AP SetpointHistory v1.3, Block 6):
its rows folded into entries, by its address the room's changes, twenty
entries over more rows, Older, the week programme's switch, reload and
back, live lines, a room without a change and a load that fails; and one
room command of the server's as one entry. The view's reads of the log
are answered by the test (SetpointLog) but in that last one."""
import json
from datetime import datetime, timedelta, timezone
from urllib.parse import parse_qs, urlparse

import pytest

from conftest import api_call
from helpers import StubLog, isolate_log, log_event, page_text, scroll_width, settled, show_view, wait_log_live, wait_until

# Noon two days back: the rows are in the past and every one within "all".
BASE = datetime.now(timezone.utc).replace(hour=10, minute=0, second=0, microsecond=0) - timedelta(days=2)
# A room of two devices or more, its first two thermostats or contacts.
ROOM = """() => { const r = state.rooms.find((x) => x.devices.length >= 2);
  return { id: r.id, uid: r.room_uid, name: r.name, devices: r.devices.map((d) => ({ rf: d.rf_address, serial: d.serial, name: d.name, type: d.type })) }; }"""
# Each room with a radiator thermostat, and that one.
RADIATORS = """() => state.rooms.map((r) => [r, r.devices.find((d) => d.type.startsWith('radiator_thermostat'))]).filter(([, d]) => d)
  .map(([r, d]) => ({ id: r.id, uid: r.room_uid, rf: d.rf_address, serial: d.serial, name: d.name }))"""
ENTRIES = "[...document.querySelectorAll('#sp-lines .sp-entry')]"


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
    week programme's changes under setpoints=no_program."""

    def __init__(self, page, rows):
        self.all = rows
        super().__init__(page, rows)

    def answer(self, route):
        quiet = parse_qs(urlparse(route.request.url).query).get("setpoints") == ["no_program"]
        self.lines = [x for x in self.all if not (quiet and x["set_by"] == "program")]
        super().answer(route)


def changes(a, b):
    """A room's day: a command to both, a switch of the programme, a turn at
    the first that the second follows, and a boost whose mode comes later."""
    anna = {"name": "anna", "display_name": "Anna"}
    return [
        row(1, a, 0, 21.0, "user", by=anna), row(2, b, 2, 21.0, "user", by=anna),
        row(3, a, 3600, 17.0, "program", frm=21.0), row(4, b, 3610, 17.0, "program", frm=21.0),
        row(5, a, 7200, 22.5, "device"), row(6, b, 7380, 22.5, "device"),
        row(7, a, 10800, 30.5, "user", frm=22.5), row(8, a, 10845, 30.5, "user", frm=None, mode="boost"),
    ]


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
    assert folded(row(1, a, 0, 21, "device"), row(2, a, 45, 21, "device", frm=None, mode="boost")) == [[2, 17, 21, "boost"]], \
        "the mode's row of the device"
    assert folded(row(1, a, 0, 21, "device"), row(2, a, 60, 19, "device", frm=21), row(3, a, 120, 21, "device", frm=19)) == \
        [[1, 19, 21, ""], [1, 21, 19, ""], [1, 17, 21, ""]], "a change undone is three"
    done = """([evs, ended]) => { const s = MassimoParts.log.setpoints; const rows = evs.map(s.row);
      return s.complete(s.fold(rows, () => ''), Math.min(...rows.map((r) => r.time)), ended).map((e) => e.to); }"""
    held = [row(1, a, 0, 19, "device"), row(2, a, 200, 20, "device"), row(3, a, 400, 21, "device")]
    assert page.evaluate(done, [held, False]) == [21], "only what no unread row can join"
    assert page.evaluate(done, [held, True]) == [21, 20, 19], "every one once the log ended"
    assert page.evaluate("(e) => MassimoParts.log.setpoints.row(e)", log_event(1, "state")) is None, "a row without a source"


def test_a_rooms_changes_by_the_address(page, case):
    """The view of a room by its address: one entry for the command to both,
    the programme's switch, the followed turn and the boost, each with from,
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
        [num("22.5 → 30.5 °C"), page_text(page, "log.mode.boost"), page_text(page, "setpoints.byMassimo")],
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
    page.go_back()
    assert wait_until(page, "location.hash.includes('setpoints=no_program') && !!document.querySelector('#sp-lines')", 5), "Back"
    assert entries(page, 3) == [seen[0], seen[1], seen[3]], "the view again"
    show_view(page, "tiles")
    show_view(page, "log")
    assert wait_until(page, "location.hash === '#log' && !!document.querySelector('#log-kind')", 5), "from another page: the plain log"
    log.off()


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
    now = int((datetime.now(timezone.utc) - BASE).total_seconds())

    def send(line):
        del line["id"]
        page.evaluate("(e) => state.events.dispatchEvent(new MessageEvent('state', { data: JSON.stringify(e) }))", line)

    send(row(20, other, now, 24.0, "device"))
    send(row(21, a, now, 16.0, "program"))
    send(row(22, a, now, 23.0, "window"))
    top = entries(page, 4)[0]
    assert top[-1] == page_text(page, "setpoints.by.window"), top
    send(row(23, a, now + 45, 23.0, "window", frm=None, mode="manual"))
    assert wait_until(page, "!!document.querySelector('#sp-lines .sp-entry .sp-mode')", 5), "the mode's line"
    top = entries(page, 4)[0]
    assert page_text(page, "log.mode.manual") in top and top[-1] == page_text(page, "setpoints.by.window"), top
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
    log.off()
    show_view(page, "tiles")


def test_a_room_command_is_one_entry(page, case):
    """On the server: a setpoint sent to a room of two thermostats is one
    entry of its view, and of one of its devices' view."""
    room, other = page.evaluate(RADIATORS)[:2]
    temp = 22.5 + (case.width < 500) + 2 * (case.lang == "de")  # a new one for each case: the file's cases share the server
    api_call("PUT", "/api/v1/cubes/KEQ0000100/devices/" + other["rf"], {"room_id": room["id"]})
    api_call("PUT", "/api/v1/cubes/KEQ0000100/rooms/%d/setpoint" % room["id"], {"mode": "manual", "temp": temp})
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
