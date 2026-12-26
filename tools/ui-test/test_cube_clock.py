# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The Cube's clock (AP ClockWakeup v1.1, Block 3): Set the clocks in the
menu ⋯ of a Cube's panel (AP Dropdowns v1.3, Block 12), for a role with
cubes, asks first, in a box under ⋯, with what the Cube's
sending the time to its devices costs of the duty cycle, from the devices
that answer (1 point each) and the silent ones (3 points each), next to the
room left (AP ClockWakeup v1.3, D19-D), and where that is used up, says that other radio commands then
wait (v1.2, ClockWakeup.D16-A); a Cube whose
clock was off at its greeting (clock_off, stubbed) has a badge and a
notice. POST …/clock is held and answered by the test, so that nothing
reaches the fake Cube; the route has its Go tests
(internal/server/cube_clock_test.go)."""
import json

from helpers import (CUBES, answer_all, assert_busy, choose_dots, dots_button, has_focus, hold, named_buttons, open_cube_panel, scroll_width, show_view,
                     stub_me, unhold, wait_held, wait_until)

CLOCK = "**/api/v1/cubes/*/clock"
PANEL = ".cube-panel[data-serial='KEQ0000100']"
PAGE_PANEL = "#cube-page " + PANEL
DOTS = PAGE_PANEL + " > summary > details.dots > summary"
BUDGET = {"duty_cycle_pct": 4, "free_memory_slots": 50, "updated_at": "2026-11-03T19:51:00Z"}
DONE = {"ok": True, "accepted": True, "line": "v:R01UAAAKAAMAAAAAQlNUAAADAAIAAA4Q,327cf7b8",
        "time": "2026-11-03T19:51:20Z", "devices": 3, "devices_answering": 2, "devices_silent": 1, "estimate_pct": 5,
        "budget": BUDGET}
OFF = {"ahead": {"offset_s": 420, "cube_time": "2026-11-03 19:58", "server_time": "2026-11-03 19:51:20",
                 "since": "2026-11-03T20:51:20+01:00", "logged": "2026-11-03T20:51:21+01:00"},
       "behind": {"offset_s": -360, "cube_time": "2026-11-03 19:45", "server_time": "2026-11-03 19:51:20",
                  "since": "2026-11-03T20:51:20+01:00", "logged": "2026-11-03T20:51:21+01:00"}}


def question(page, devices, answering, silent, estimate, room):
    """The question of Set the clocks as the page words it: the Cube and its
    devices, the estimate, the two counts, the room left."""
    return page.evaluate(
        "([n, a, s, e, r]) => [tn('cubes.clockConfirm', n, {serial: 'KEQ0000100', estimate: e}),"
        " tn('cubes.clockAnswering', a) + ', ' + tn('cubes.clockSilent', s) + '.', t('cubes.clockRoom', {room: r})].join(' ')",
        [devices, answering, silent, estimate, room])


def msg_is(page, want):
    """Whether the Cube page's message line says want, waited for."""
    return wait_until(page, "document.getElementById('cube-page-msg').textContent === %s" % json.dumps(want), 5)


def test_set_the_clocks_asks_with_its_cost(page, case, reads):
    """Set the clocks comes before Refresh in ⋯, and Reboot after the
    separator; it asks under ⋯, naming the Cube, its devices, the points
    of the duty cycle the push to them costs, how many devices answer (1
    point each) and how many do not (3 points each), and the room left,
    enough here, so nothing more; Cancel takes it back with nothing sent, the
    focus on ⋯; Yes
    sends POST …/clock with no body, turning until the answer, and the
    message line says the Cube took the time, with the estimate and the
    budget."""
    reads.cube("KEQ0000100", devices=3, clock_devices_answering=2, clock_devices_silent=1, clock_estimate_pct=5, clock_room_pct=60)
    held, sent = [], []
    hold(page, CLOCK, "POST", held, sent)
    try:
        show_view(page, "cube")
        page.evaluate("loadCubes()")
        panel = page.locator(PAGE_PANEL)
        panel.wait_for(state="visible")
        btn = panel.locator(".cube-clock-btn")
        dots_button(panel, own=True).click()
        assert btn.is_visible() and btn.inner_text() == page.evaluate("t('cubes.setClocks')"), "Set the clocks"
        assert btn.evaluate("(e) => e.nextElementSibling.classList.contains('cube-refresh-btn')"), "before Refresh"
        assert panel.locator(".cube-refresh-btn").evaluate("(e) => e.nextElementSibling.classList.contains('repair-open')"), "Refresh, then Repair…"
        assert panel.locator(".repair-open").evaluate("(e) => e.nextElementSibling.tagName === 'HR' && e.nextElementSibling.nextElementSibling.classList.contains('cube-reboot-btn')"), \
            "a separator, then Reboot"
        page.keyboard.press("Escape")
        assert wait_until(page, "state.cubes.some((c) => c.serial === 'KEQ0000100' && c.clock_room_pct === 60)", 5), "the stub read"
        choose_dots(panel, ".cube-clock-btn", own=True)
        box = panel.locator(".confirm-box")
        want = question(page, 3, 2, 1, 5, 60)
        assert box.locator(".confirm-text").inner_text() == want, "the question names the Cube, its devices, the points, both counts and the room left"
        assert "KEQ0000100" in want and " 5 " in want and "60" in want, f"with the serial, the points and the room: {want!r}"
        counts = page.evaluate("[tn('cubes.clockAnswering', 2), tn('cubes.clockSilent', 1)]")
        assert all(c.startswith(str(n)) and c in want for c, n in zip(counts, (2, 1))), f"and both counts, in the page's language: {counts} in {want!r}"
        assert box.locator(".confirm-yes").inner_text() == page.evaluate("t('cubes.setClocks')"), "Yes says what it does"
        named_buttons(page, "Set the clocks' question")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        box.locator(".confirm-no").click()
        assert panel.locator(".confirm-box").count() == 0 and has_focus(page, DOTS), "Cancel takes the question back, the focus on ⋯"
        assert not sent, "and sends nothing (the one request below is Yes's)"
        choose_dots(panel, ".cube-clock-btn", own=True)
        panel.locator(".confirm-box .confirm-yes").click()
        assert wait_held(page, held), "Yes sends the POST"
        assert held[0].request.url.endswith("/api/v1/cubes/KEQ0000100/clock"), f"to the Cube's clock: {held[0].request.url}"
        assert sent == [{}], f"one request, nothing in its body: {sent}"
        assert_busy(page, PAGE_PANEL + " .confirm-box .confirm-yes", "Yes")
        answer_all(held, DONE)
        want = page.evaluate("([b]) => t('result.budget', {text: t('cubes.clocksSet', {serial: 'KEQ0000100', estimate: 5}),"
                             " duty: b.duty_cycle_pct, slots: b.free_memory_slots})", [BUDGET])
        assert msg_is(page, want), "the line says the Cube took the time, with the estimate and the budget"
        assert "ok" in (page.locator("#cube-page-msg").get_attribute("class") or ""), "in green"
        assert wait_until(page, "!document.querySelector(%s)" % json.dumps(PAGE_PANEL + " .confirm-box"), 5), "the question gone"
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(DOTS), 5), "the focus on ⋯"
    finally:
        unhold(page, CLOCK, held)
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
    show_view(page, "tiles")


def test_set_the_clocks_with_too_little_room(page, case, reads):
    """Where the estimate uses up the room left, the question says so in
    one sentence after the rest: other radio commands then wait until the
    duty cycle falls again; Yes still sends it, and Cancel takes it back
    with nothing sent."""
    reads.cube("KEQ0000100", devices=3, clock_devices_answering=0, clock_devices_silent=3, clock_estimate_pct=9, clock_room_pct=5)
    held, sent = [], []
    hold(page, CLOCK, "POST", held, sent)
    try:
        show_view(page, "cube")
        page.evaluate("loadCubes()")
        panel = page.locator(PAGE_PANEL)
        panel.wait_for(state="visible")
        assert wait_until(page, "state.cubes.some((c) => c.serial === 'KEQ0000100' && c.clock_room_pct === 5)", 5), "the stub read"
        choose_dots(panel, ".cube-clock-btn", own=True)
        box = panel.locator(".confirm-box")
        want = question(page, 3, 0, 3, 9, 5) + " " + page.evaluate("t('cubes.clockUsesUp')")
        assert box.locator(".confirm-text").inner_text() == want, f"the question says the room is used up: {want!r}"
        assert box.locator(".confirm-yes").inner_text() == page.evaluate("t('cubes.setClocks')"), "Yes still sends it"
        named_buttons(page, "Set the clocks' question with too little room")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the longer question"
        box.locator(".confirm-no").click()
        assert panel.locator(".confirm-box").count() == 0 and has_focus(page, DOTS), "Cancel takes the question back, the focus on ⋯"
        assert not sent, "and sends nothing"
    finally:
        unhold(page, CLOCK, held)
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
    show_view(page, "tiles")


def test_set_the_clocks_not_taken(page, case):
    """A line the Cube did not answer with A: is a failure: the message
    line says so, in red."""
    held, sent = [], []
    hold(page, CLOCK, "POST", held, sent)
    try:
        show_view(page, "cube")
        panel = page.locator(PAGE_PANEL)
        panel.wait_for(state="visible")
        choose_dots(panel, ".cube-clock-btn", own=True)
        panel.locator(".confirm-box .confirm-yes").click()
        assert wait_held(page, held), "the POST sent"
        answer_all(held, dict(DONE, accepted=False))
        want = page.evaluate("t('cubes.failed', {serial: 'KEQ0000100', error: t('cubes.clockNotTaken')})")
        assert msg_is(page, want), "the line says the Cube did not take the time"
        assert "bad" in (page.locator("#cube-page-msg").get_attribute("class") or ""), "in red"
    finally:
        unhold(page, CLOCK, held)
    show_view(page, "tiles")


def test_set_the_clocks_needs_cubes(page, case):
    """A role without cubes, with restart, sees Refresh in ⋯ and no Set the
    clocks."""
    stub_me(page, ["read", "preferences", "restart", "pair"])
    try:
        assert wait_until(page, "document.body.classList.contains('no-cubes')", 5), "no cubes"
        show_view(page, "cube")
        panel = page.locator(PAGE_PANEL)
        panel.wait_for(state="visible")
        dots_button(panel, own=True).click()
        assert panel.locator(".cube-refresh-btn").is_visible(), "Refresh, for restart"
        assert panel.locator(".cube-clock-btn").count() == 0, "no Set the clocks without cubes"
        page.keyboard.press("Escape")
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
        assert wait_until(page, "!document.body.classList.contains('no-cubes')", 5), "the owner's again"
    show_view(page, "tiles")


def test_cube_clock_off(page, case, reads):
    """A Cube whose clock was more than 5 minutes off at its greeting: an
    amber badge on the panel's top line, and a notice above its facts
    with about how many minutes ahead or behind, what the Cube and the
    server said, and since when; both go once the clock is right, the
    panel open."""
    try:
        show_view(page, "system")
        for way, minutes in (("ahead", 7), ("behind", 6)):
            reads.cube("KEQ0000100", clock_off=OFF[way])
            page.evaluate("loadCubes()")
            badge = page.evaluate("t('cubes.clockBadge')")
            assert wait_until(page, "(document.querySelector(\"%s .cube-top-line\") || {}).textContent?.includes(%s)"
                              % (PANEL, json.dumps(badge)), 5), f"the panel's badge, {way}"
            flag = page.locator(PANEL + " .cube-top-line .flag", has_text=badge).first
            assert "warn" in (flag.get_attribute("class") or ""), "amber"
            if way == "ahead":
                panel, _ = open_cube_panel(page)
            f = OFF[way]
            want = page.evaluate("([k, p]) => t(k, Object.assign(p, {by: fmtUnit(p.min, 'minute')}))",
                                 ["cubes.clock" + way.capitalize(), {"min": minutes, "cube": f["cube_time"], "server": f["server_time"][:16]}])
            assert wait_until(page, "(document.querySelector(\"%s .cube-clock-state .notice\") || {}).textContent?.startsWith(%s)"
                              % (PANEL, json.dumps(want)), 5), f"the notice, {way}: {want!r}"
            notice = panel.locator(".cube-clock-state .notice")
            assert notice.count() == 1 and notice.locator(".notice-since").count() == 1, "one notice, with since when"
            assert panel.locator(".cube-clock-btn").count() == 1, "the Set the clocks it points to"
            assert scroll_width(page) <= case.width, "no horizontal scroll with the notice"
    finally:
        reads.clear(CUBES)
    page.evaluate("loadCubes()")
    assert wait_until(page, "!document.querySelector(\"%s .cube-clock-state .notice\")" % PANEL, 5), "the notice gone, the panel open"
    assert page.evaluate("t('cubes.clockBadge')") not in page.locator(PANEL + " .cube-top-line").inner_text(), "the badge gone"
    show_view(page, "tiles")
