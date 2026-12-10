# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The wakeups on demand (AP ClockWakeup v1.1, Block 2): Wake up in a
room's ⋯ menu and in a device's repairs, for a role with repair. Their
POSTs are held and answered by the test, so that nothing reaches the
fake Cube; the routes have their Go tests
(internal/server/wakeup_api_test.go)."""
import json
import re

from helpers import REPAIR_BUDGET, RepairStub, assert_busy, hold, named_buttons, scroll_width, sent_requests, stub_me, unhold, wait_held, wait_until

TILE = ".room:has(.mode-auto:not(.hidden))"


def answer(held, body):
    """Answers the held wakeups with body."""
    for route in held:
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
    held.clear()


def budget_text(page, key, params=None):
    """The text a wakeup's answer gives, in the page's language: key's,
    with the budget of REPAIR_BUDGET."""
    return page.evaluate("([k, p, b]) => t('result.budget', {text: t(k, p), duty: b.duty_cycle_pct, slots: b.free_memory_slots})",
                         [key, params or {}, REPAIR_BUDGET])


def test_wake_up_from_the_room_menu(page, case):
    """The room's ⋯ has Wake up: it sends POST …/rooms/<id>/wakeup, the
    menu closing, the item turning until the answer; the tile's line then
    says that the room's devices listen for about a minute, with the
    budget."""
    tile = page.locator(TILE).first
    tile.wait_for()
    rid, name = tile.get_attribute("data-id"), tile.locator(".room-name-btn").inner_text().strip()
    sel = '.room[data-id="%s"]' % rid
    held, sent = [], []
    hold(page, "**/rooms/*/wakeup", "POST", held, sent)
    try:
        tile.locator(".tile-head > details.menu summary").click()
        item = tile.locator(".menu-wakeup")
        assert item.is_visible() and item.inner_text().strip() == page.evaluate("t('room.wakeup')"), "Wake up in the menu"
        named_buttons(page, "a room's menu with Wake up")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the menu open"
        item.click()
        assert wait_held(page, held), "the wakeup's POST is sent"
        assert len(sent) == 1 and re.search(r"/api/v1/cubes/[^/]+/rooms/%s/wakeup$" % rid, sent[0]), f"to the room's route: {sent}"
        assert tile.locator(".tile-head > details.menu").get_attribute("open") is None, "the menu closes"
        assert_busy(page, sel + " .menu-wakeup", "the menu's Wake up while it is sent")
        answer(held, {"ok": True, "accepted": True, "line": "z:1e,G,%02x" % int(rid), "budget": REPAIR_BUDGET})
        want = budget_text(page, "result.roomAwake", {"name": name})
        assert wait_until(page, "document.querySelector(%r)?.textContent === %s" % (sel + " .tile-result", json.dumps(want)), 5), \
            "the tile says the room listens for about a minute"
        assert wait_until(page, "!document.querySelector(%r).classList.contains('busy')" % (sel + " .menu-wakeup"), 5), "the item is back"
    finally:
        unhold(page, "**/rooms/*/wakeup", held)


def test_wake_up_a_device(page, case):
    """A device's repairs have Wake up, without a preview: its button
    sends POST …/devices/<device>/wakeup at once, turning until the
    answer, and the item says that the device listens for about a minute,
    with the budget; an answer that the Cube did not take the line says
    so. No repair's run is sent."""
    stub = RepairStub(page, {"config": "room 1 has no other thermostat to take the configuration from",
                             "place": "the Cube has the device in room 1 already, as its list",
                             "list": "the Cube's list has the device in room 1 already"})
    held, sent = [], []
    hold(page, "**/devices/*/wakeup", "POST", held, sent)
    reads = sent_requests(page, "GET", "**/wakeup")
    try:
        tile = page.locator(".room").first
        tile.locator(".room-name-btn").click()
        device = tile.locator(".device").first
        device.wait_for(state="visible")
        device.locator(".repair-open").click()
        box = page.locator(".device .repair-box:not(.hidden)").first
        box.wait_for(state="visible")
        wakeup = box.locator(".repair-item[data-repair=wakeup]")
        wakeup.wait_for(state="visible")
        assert wakeup.locator(".repair-name").inner_text() == page.evaluate("t('repair.wakeup')"), "Wake up named"
        assert wakeup.locator(".repair-help").inner_text() == page.evaluate("t('repair.wakeupHelp')"), "and explained"
        button = wakeup.locator(".repair-direct")
        assert button.inner_text().strip() == page.evaluate("t('repair.wakeupRun')"), "its button"
        assert wakeup.locator(".repair-cost, .repair-run").count() == 0, "no preview and no Run…"
        named_buttons(page, "a device's repairs with Wake up")
        assert scroll_width(page) <= case.width, "no horizontal scroll with a device's repairs"

        button.click()
        assert wait_held(page, held), "the wakeup's POST is sent at once"
        assert len(sent) == 1 and re.search(r"/api/v1/cubes/[^/]+/devices/[^/]+/wakeup$", sent[0]), f"to the device's route: {sent}"
        assert_busy(page, ".repair-item[data-repair=wakeup] .repair-direct", "Wake up while it is sent")
        answer(held, {"ok": True, "accepted": True, "line": "z:1e,D,0abcde", "budget": REPAIR_BUDGET})
        want = budget_text(page, "repair.wakeupDone")
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=wakeup] .repair-result.ok')?.textContent === %s"
                          % json.dumps(want), 5), "the device listens for about a minute"

        button.click()
        assert wait_held(page, held), "a second wakeup is sent"
        answer(held, {"ok": True, "accepted": False, "line": "z:1e,D,0abcde", "budget": REPAIR_BUDGET})
        want = page.evaluate("t('repair.wakeupNotTaken')")
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=wakeup] .repair-result.bad')?.textContent === %s"
                          % json.dumps(want), 5), "the Cube did not take it"
        assert not reads, f"no preview read: {[r.url for r in reads]}"
        assert not stub.runs, f"no repair run: {stub.runs}"
    finally:
        unhold(page, "**/devices/*/wakeup", held)
        stub.close()


def test_no_wake_up_without_repair(page, case):
    """A role without repair has no Wake up in a room's ⋯ menu."""
    try:
        stub_me(page, ["read", "setpoint", "lock"])
        assert wait_until(page, "document.body.classList.contains('no-repair')", 5), "the page knows the role has no repair"
        tile = page.locator(TILE).first
        tile.locator(".tile-head > details.menu summary").click()
        tile.locator(".menu-lock").wait_for(state="visible")
        assert tile.locator(".menu-wakeup").is_hidden(), "no Wake up"
        tile.locator(".tile-head > details.menu summary").click()
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
