# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A device's clock off (AP ClockWakeup v1.1, Block 5, D10-A): the
server's estimate at the switch points of its week programme, the
device's clock in the rooms' read, which the test tells the page's
reads (reads.device), since the fake Cube switches nothing by a clock.
At warn and error an alarm clock on the device's row and its tile's
head, its badge amber or red with how far ahead or behind, its tooltip
naming Set the clocks; nothing at ok or while the clock is not known.
A device with it in the Cubes' problems is listed under its Cube, the
alarm clock in the header's pill."""
import json

from helpers import CUBES, configured_only, cube_problem_icons, cubes_restored, look_ms, open_details, reads_of, settled, wait_until

# The alarm clock of a device's clock off (index.html).
ICON = "use[href='#icon-clock']"
# The page's read of the chosen Cube's rooms (fetchRooms of app.js).
ROOMS = "**/rooms?devices=all"
# A badge's own words, its first text, without its age after them.
OWN_WORDS = "[...f.childNodes].find((n) => n.nodeType === 3 && n.textContent.trim()).textContent"


def clock_device(page):
    """A reported radiator thermostat of the rooms: its radio address,
    its room's name."""
    return page.evaluate("""() => {
      const r = state.rooms.find((r) => r.devices.some((d) => d.type === "radiator_thermostat" && d.reported));
      const d = r.devices.find((d) => d.type === "radiator_thermostat" && d.reported);
      return { rf: d.rf_address, room: r.name };
    }""")


def told(page, reads, rf, clock):
    """rf's clock in the rooms read from now on, read at once, and waited
    for in the page's data."""
    reads.device(rf, clock=clock)
    page.evaluate("loadRooms()")
    expr = ("(([rf, clock]) => { const d = state.rooms.flatMap((r) => r.devices).find((d) => d.rf_address === rf);"
            " return !!d && JSON.stringify(d.clock || null) === JSON.stringify(clock); })(%s)" % json.dumps([rf, clock]))
    assert wait_until(page, expr, 5), f"the page has the clock {clock}"


def words(page, key, minutes):
    """The badge's words for key, how far its minutes as the lists say a
    duration (MassimoParts.apiDuration), in the page's language."""
    return page.evaluate("([key, by]) => t(key, { by: MassimoParts.apiDuration(by) })", [key, f"{minutes}m"])


def shows(page, problems, key, minutes, tone):
    """The problem list of problems (its details) opened shows the clock's
    badge in its tone with key's words, its tooltip naming Set the clocks,
    the alarm clock among the summary's icons; the list closed again. A
    server's event of the kept device draws the server's clock over the
    told one until keep's read draws it again, so the list is looked at
    until it shows (settled)."""
    want = words(page, key, minutes)
    flag = problems.locator(".problems-list .flag", has_text=want).first
    probe = ("(f) => ({ open: f.closest('details').open, cls: f.className, text: %s, title: f.title,"
             " icon: !!f.closest('details').querySelector(%s) })" % (OWN_WORDS, json.dumps("summary " + ICON)))

    def look():
        open_details(problems)
        return flag.evaluate(probe, timeout=look_ms())

    ok, seen = settled(page, look, lambda s: s["open"] and s["icon"])
    assert ok, f"the list open with the clock's badge and icon ({seen})"
    assert seen["text"] == want, f"the badge says {seen['text']!r}, want {want!r}"
    assert tone in seen["cls"].split(), f"the badge {tone} ({seen['cls']})"
    assert page.evaluate("t('cubes.setClocks')") in seen["title"], f"its tooltip names Set the clocks ({seen['title']!r})"
    page.keyboard.press("Escape")


def no_clock(page, where):
    """No alarm clock in where's problems, waited for."""
    assert wait_until(page, "!document.querySelector(%s)" % json.dumps(where + " " + ICON), 5), f"no alarm clock in {where}"


def test_device_clock_sign(page, case, reads):
    """A clock 20 minutes behind at warn: an amber badge on the device's
    row and its tile's head; 40 minutes ahead at error: a red one; at ok
    and not known: nothing."""
    dev = clock_device(page)
    row = ".room .device[data-rf='%s']" % dev["rf"]
    tile = page.locator(".room", has=page.locator(".room-name", has_text=dev["room"])).first
    try:
        told(page, reads, dev["rf"], {"level": "warn", "offset_s": -1200, "seen": "2026-12-08T22:30:00Z"})
        if page.locator(row).count() == 0:
            tile.locator(".room-name-btn").click()
        page.locator(row).wait_for(state="visible")
        shows(page, page.locator(row + " .device-badges details.problems"), "badge.clockBehind", 20, "warn")
        shows(page, tile.locator(".tile-head details.problems").first, "badge.clockBehind", 20, "warn")
        told(page, reads, dev["rf"], {"level": "error", "offset_s": 2400, "seen": "2026-12-08T22:30:00Z"})
        shows(page, page.locator(row + " .device-badges details.problems"), "badge.clockAhead", 40, "bad")
        told(page, reads, dev["rf"], {"level": "ok", "offset_s": -60, "seen": "2026-12-09T20:16:00Z"})
        no_clock(page, row)
        told(page, reads, dev["rf"], {"level": "unknown", "why": "batteries", "since": "2026-12-09T08:00:00Z"})
        no_clock(page, row)
    finally:
        reads.clear(ROOMS)
        page.evaluate("loadRooms()")


# A radiator thermostat whose clock is off, as the Cubes' list gives a
# device with a problem.
CLOCKED = {"rf_address": "0a0101", "type": "radiator_thermostat", "name": "Radiator", "room": "Kitchen", "serial": "MEQ0000101",
           "reported": True, "state": {"mode": "auto", "error": False, "battery_low": False, "link_error": False},
           "clock": {"level": "error", "offset_s": -2400, "seen": "2026-12-08T22:50:00Z"}}


def test_device_clock_cube_problems(page, case):
    """A device whose clock is off is listed under its Cube in the
    header's problems, the alarm clock in the pill, its badge red."""
    try:
        reads = reads_of(page)
        reads.change(CUBES, configured_only)
        reads.cube("KEQ0000100", problems=[CLOCKED])
        page.evaluate("loadCubes()")
        assert wait_until(page, "!!document.querySelector(%s)" % json.dumps("#cube-problems .problems-sum " + ICON), 5), \
            f"the alarm clock in the pill ({cube_problem_icons(page)})"
        assert "#icon-clock" in cube_problem_icons(page)[1:], f"among the pill's icons ({cube_problem_icons(page)})"
        page.locator("#cube-problems .problems-sum").click()
        sub = page.locator("#cube-problems .problems-list .problem-subs .problem-entry").first
        assert sub.locator(".problem-name").inner_text() == "Kitchen › Radiator", "the device under its Cube"
        want = words(page, "badge.clockBehind", 40)
        text = sub.locator(".flag.bad").first.evaluate("(f) => " + OWN_WORDS)
        assert text == want, f"its red badge says {text!r}, want {want!r}"
        page.keyboard.press("Escape")
    finally:
        cubes_restored(page)
