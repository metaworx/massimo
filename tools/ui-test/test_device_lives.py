# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A device's lives in the page (AP Apartments v1.4, Block 3;
ui/src/shared/lives.tsx, shared/preview.tsx): the move form's choice to
keep the device's life or start a new one in its new room; Replaces… and
Restore settings in the device's menu ⋯, each under the capability of its
route (structure, configure) and greyed, with its reason in a tip, where
the Cube or the device lacks what it needs; the replacement's two choices,
none preselected, then its preview and a warning for both; and the alert of
a replaced device that is back, which leads to its move form. The radio
routes are stubbed (LifeStub, a GET with a preview, a POST with a run), so
that nothing reaches the fake Cube; they have their Go tests
(internal/server/devicelife_*_test.go)."""
import json
from urllib.parse import urlparse

import pytest

from helpers import AlertsStub, LifeStub, LivesStub, answered, choose_dots, confirm_settled, dots_button, focus_in_turn, life_candidate, named_buttons, safe_route, scaled_ms, scroll_width, sent_requests, show_view, stub_life_detail, stub_me, wait_held, wait_until

# Two devices of one type, A the one that replaces and B the one replaced,
# and a device that is the only one of its type on the Cube, each with its
# room, as the page holds them: A and B among the thermostats first.
PICK = """() => {
  const all = state.rooms.flatMap((r) => r.devices.filter((d) => !d.virtual).map((d) => ({ rf: d.rf_address, serial: d.serial, name: deviceName(d),
    type: d.type, room: r.id, roomName: r.name, thermostat: isThermostat(d) })));
  const of = (type) => all.filter((d) => d.type === type);
  const pair = all.map((d) => of(d.type)).find((g) => g.length >= 2 && g[0].thermostat);
  const single = all.find((d) => !d.thermostat && of(d.type).length === 1);
  return { a: pair[0], b: pair[1], single };
}"""
# The life of a device the server keeps, from its detail.
LIFE = "async (rf) => (await api('GET', devicePath(state.roomsOf, state.rooms.flatMap((r) => r.devices).find((d) => d.rf_address === rf)))).life"

DEV = "0abcde"  # the fake Cube's device that joins two seconds after n: (run.sh, -pair)
PANEL = ".cube-panel[data-serial='KEQ0000100']"
LEFT = {"en": "s left", "de": "noch"}  # the pairing's countdown, "<n> s left"

CAPS = ["read", "preferences", "setpoint", "lock"]
# What a replacement's and a restore's preview say, as the routes answer them.
PLAN = {"action": "replace", "plan": "plan-replace", "radiograms": 9, "duty_cost_pct": 11.25, "slots": 12, "held_slots": 3, "resets": 0, "wakeups": 2,
        "metadata": False, "notes": ["not yet run on hardware"], "budget": {"duty_cycle_pct": 3, "free_memory_slots": 50, "updated_at": "2026-11-15T10:00:00Z"},
        "steps": [{"what": "park", "device": "0a0101", "room": 1, "lines": ["s:AAAA"]}, {"what": "move", "device": "0a0102", "lines": ["s:BBBB"]}],
        "details": {"state": "active", "offer": {"name": "Radiator Büro", "room": {"room_id": 1}}}}
RESTORE = dict(PLAN, action="life_restore", plan="plan-restore", details={})


def open_row(page, dev):
    """The tile of dev's room with its device list open, and dev's row."""
    tile = page.locator(".room", has=page.locator(".room-name", has_text=dev["roomName"])).first
    row = tile.locator(".device[data-rf='%s']" % dev["rf"])
    if row.count() == 0:
        tile.locator(".room-name-btn").click()
    row.wait_for(state="visible")
    return row


def menu_items(row):
    """The classes of the items of the row's menu ⋯, in their order."""
    return row.evaluate("(r) => [...r.querySelectorAll('.device-menu .menu-items > button')].map((b) => b.className.split(' ')[0])")


def test_the_device_menu_offers_the_lives(page, case):
    """Replaces… and Restore settings stand in the device's menu ⋯ beside
    Repair…, each for the capability of its route and not for repair: a
    role with structure sees the first and not Repair…, one with
    configure the second. A device that is the only one of its type has
    Replaces… greyed, and a device that is no thermostat has Restore
    settings greyed, each saying why in a tip that opens at the item, the
    menu staying open; both are in the menu, not hidden."""
    devs = page.evaluate(PICK)
    row = open_row(page, devs["a"])
    dots_button(row).click()
    items = menu_items(row)
    assert items[-4:] == ["repair-open", "life-replace-open", "life-restore-open", "life-history-open"] or items[-3:] == ["life-replace-open", "life-restore-open", "life-history-open"], \
        f"the lives' items beside Repair…, after it, the history last: {items}"
    assert row.locator(".life-history-open").inner_text() == page.evaluate("t('life.historyOpen')"), "the life history"
    assert row.locator(".life-replace-open").inner_text() == page.evaluate("t('life.replaceOpen')"), "Replaces…"
    assert row.locator(".life-restore-open").inner_text() == page.evaluate("t('life.restoreOpen')"), "Restore settings"
    assert row.locator(".life-replace-open").get_attribute("aria-disabled") is None, "a device with another of its type may replace it"
    named_buttons(page, "a device row with the lives' items")
    assert scroll_width(page) <= case.width, "no horizontal scroll with the menu"
    page.keyboard.press("Escape")
    try:
        stub_me(page, CAPS + ["structure"])
        assert wait_until(page, "!document.querySelector('.device[data-rf=\"%s\"] .repair-open')" % devs["a"]["rf"], 5), "no Repair… without repair"
        dots_button(row).click()
        assert "life-replace-open" in menu_items(row) and "life-restore-open" not in menu_items(row), f"structure: Replaces… alone: {menu_items(row)}"
        page.keyboard.press("Escape")
        page.unroute("**/api/v1/me")
        stub_me(page, CAPS + ["configure"])
        assert wait_until(page, "!document.querySelector('.device[data-rf=\"%s\"] .life-replace-open')" % devs["a"]["rf"], 5), "no Replaces… without structure"
        dots_button(row).click()
        assert "life-restore-open" in menu_items(row) and "life-replace-open" not in menu_items(row), f"configure: Restore settings alone: {menu_items(row)}"
        page.keyboard.press("Escape")
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    one = devs["single"]
    row = open_row(page, one)
    dots_button(row).click()
    replace = row.locator(".life-replace-open")
    assert wait_until(page, "document.querySelector('.device[data-rf=\"%s\"] .life-replace-open')?.getAttribute('aria-disabled') === 'true'" % one["rf"], 5), \
        "Replaces… greyed once the server has said it offers none"
    assert replace.count() == 1, "Replaces… greyed, not hidden"
    replace.dispatch_event("click")  # aria-disabled: Playwright would wait for it to be enabled
    tip = page.locator(".tip-text.tip-on:not(.hidden)")
    tip.wait_for(state="visible")
    assert tip.inner_text() == page.evaluate("t('life.replaceNone')"), "the reason in a tip"
    assert row.locator(".device-menu").get_attribute("open") is not None, "the menu stays open"
    assert row.locator(".life-replace-open").get_attribute("aria-describedby") == tip.get_attribute("id"), "the item described by the tip"
    page.keyboard.press("Escape")  # closes the tip alone, the menu stays open
    assert one and not one["thermostat"], f"the fixture's device of a type alone is no thermostat: {one}"
    row.locator(".life-restore-open").dispatch_event("click")
    tip.wait_for(state="visible")
    assert tip.inner_text() == page.evaluate("t('life.restoreNone')"), "a device without settings: the reason in a tip"
    assert row.locator(".life-restore-open").get_attribute("aria-disabled") == "true", "Restore settings greyed"
    page.keyboard.press("Escape")
    # greyed as the other greyed controls are: faint, a default cursor, no hover accent
    look = "(e) => { const c = getComputedStyle(e); return [c.opacity, c.cursor, c.backgroundColor]; }"
    greyed = row.locator(".life-restore-open")
    greyed.hover(force=True)
    assert greyed.evaluate(look) == ["0.5", "default", "rgba(0, 0, 0, 0)"], f"a greyed item looks greyed, with no hover accent: {greyed.evaluate(look)}"
    assert row.locator(".menu-items button:not([aria-disabled])").first.evaluate("(e) => getComputedStyle(e).opacity") == "1", "a usable item is not"
    page.keyboard.press("Escape")


@pytest.mark.parametrize("state", ["active", "hidden_in_room"])
def test_replacement_asks_a_warning_for_both_choices(page, case, state):
    """Replaces…, for a role with structure and without repair, opens a
    box that asks which device the new one replaces and what happens to
    it, neither chosen and nothing read until both are; then the preview
    names what the new device takes, and Run… asks a warning (amber, the
    word Warning: for a screen reader, Enter on Replace, Cancel white)
    for "out of its room" and for "off the Cube". A changed choice reads
    the preview again, and the question is gone with the one it asked
    about. Replace runs the plan shown, with the predecessor's life and
    the choice. A life on the Cube's hidden list that is still in its room
    (hidden_in_room, D50-D) is asked and replaced just so."""
    devs = page.evaluate(PICK)
    a, b = devs["a"], devs["b"]
    uuid = page.evaluate(LIFE, b["rf"])["uuid"]
    seen = []

    def preview(query):
        seen.append({k: v[0] for k, v in query.items()})
        return PLAN

    stub = LifeStub(page, {"replace": preview})
    lives = LivesStub(page, [life_candidate(uuid, b["name"], state)])
    try:
        stub_me(page, CAPS + ["structure"])
        row = open_row(page, a)
        assert wait_until(page, "!document.querySelector('.device[data-rf=\"%s\"] .repair-open')" % a["rf"], 5), "a role with structure and no repair"
        choose_dots(row, ".life-replace-open")
        box = row.locator(".life-box[data-life=replace]")
        box.wait_for(state="visible")
        pick = box.locator("select[name=replaces]")
        assert pick.input_value() == "" and box.locator("input[type=radio]:checked").count() == 0, "none preselected"
        assert box.locator(".repair-run").count() == 0 and not seen, "no preview before both are chosen"
        names = pick.locator("option").all_inner_texts()
        assert any(b["name"] in n for n in names) and not any(a["rf"] in n for n in names), f"the candidates the server offers, with their state: {names}"
        assert any(page.evaluate("t('life.state.%s')" % state) in n for n in names), f"each with its state: {names}"
        named_buttons(page, "a device's replacement")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the replacement's box"
        pick.select_option(uuid)
        assert wait_until(page, "!!document.querySelector('.life-box select[name=replaces]') && document.querySelector('.life-box select[name=replaces]').value === %s"
                          % json.dumps(uuid), 5)
        box.locator(".repair-run").wait_for(state="hidden")
        assert not seen, f"with one choice made, nothing is read yet: {seen}"
        box.locator("input[type=radio][value=room0]").check()
        box.locator(".repair-run").wait_for(state="visible")
        assert seen == [{"replaces": uuid, "predecessor": "room0"}], f"the preview read for the life and the choice: {seen}"
        takes = page.evaluate("""(device) => t('life.takesRoom', {device, name: 'Radiator Büro', room: (state.rooms.find((r) => r.id === 1) || {}).name || t('log.room', {id: 1})})""", a["name"])
        assert box.locator(".life-takes").inner_text() == takes, f"what the new device takes of the old: {box.locator('.life-takes').inner_text()}"
        want = page.evaluate("""(c) => t('repair.costRadio', {radiograms: c.radiograms, duty: fmtNum(c.duty_cost_pct, 1), slots: c.slots, held: c.held_slots, wakeups: c.wakeups})""", PLAN)
        assert box.locator(".repair-cost").inner_text() == want, "the cost"
        box.locator(".repair-run").click()
        question = box.locator(".confirm-box")
        question.wait_for(state="visible")
        assert "confirm-warning" in (question.get_attribute("class") or ""), "a warning, in the amber's class"
        old = b["name"]
        assert question.locator(".confirm-text").inner_text() == page.evaluate(
            "t('life.askRoom0', {old: %s, device: %s, cost: %s})" % (json.dumps(old), json.dumps(a["name"]), json.dumps(want))), "asks what happens to it: out of its room"
        assert question.locator("#" + question.get_attribute("aria-labelledby").split()[0]).evaluate("(e) => e.textContent") == page.evaluate("t('question.kindWarning')"), \
            "a screen reader hears Warning:"
        yes, no = question.locator(".confirm-yes"), question.locator(".confirm-no")
        assert "amber" in (yes.get_attribute("class") or "") and "amber" not in (no.get_attribute("class") or ""), "Replace amber, Cancel white"
        assert page.evaluate("document.activeElement === document.querySelector('.life-box .confirm-yes')"), "Enter is on Replace"
        assert yes.inner_text() == page.evaluate("t('life.replaceNow')"), "the button's word"
        assert focus_in_turn(page, ".life-box .confirm-no", ".life-box .repair-run"), "Cancel gives the focus back to Run…"
        assert not stub.runs, "Cancel sends nothing"
        box.locator(".repair-run").click()
        box.locator(".confirm-box").wait_for(state="visible")
        box.locator("input[type=radio][value=remove]").check()
        assert wait_until(page, "!document.querySelector('.life-box .confirm-box')", 5), "the question goes with the preview it asked about"
        assert wait_until(page, "document.querySelector('.life-box .repair-run') !== null", 5)
        assert seen[-1] == {"replaces": uuid, "predecessor": "remove"} and len(seen) == 2, f"the preview read again for the new choice: {seen}"
        box.locator(".repair-run").click()
        question = box.locator(".confirm-box")
        question.wait_for(state="visible")
        assert "confirm-warning" in (question.get_attribute("class") or ""), "a warning for the second choice too"
        assert question.locator(".confirm-text").inner_text() == page.evaluate(
            "t('life.askRemove', {old: %s, device: %s, cost: %s})" % (json.dumps(old), json.dumps(a["name"]), json.dumps(want))), "asks: off the Cube"
        question.locator(".confirm-yes").click()
        assert wait_until(page, "!!document.querySelector('.life-box .repair-result')", 5), "its outcome"
        assert len(stub.runs) == 1, f"one run: {stub.runs}"
        path, query = stub.runs[0]
        assert path.endswith("/life/replace") and query == {"replaces": [uuid], "predecessor": ["remove"], "plan": ["plan-replace"]}, f"the run's plan: {stub.runs}"
    finally:
        lives.close()
        stub.close()
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_restore_asks_and_runs_the_plan_shown(page, case):
    """Restore settings, for a role with configure and without repair,
    opens its box under the row with the preview's cost; Run… asks a
    warning, as a repair that overwrites settings does, and runs the plan shown. A
    preview with nothing to restore says why, with no Run…."""
    devs = page.evaluate(PICK)
    a = devs["a"]
    stub = LifeStub(page, {"restore": RESTORE})
    detail = stub_life_detail(page, a, restorable=True)
    try:
        stub_me(page, CAPS + ["configure"])
        row = open_row(page, a)
        choose_dots(row, ".life-restore-open")
        box = row.locator(".life-box[data-life=restore]")
        box.wait_for(state="visible")
        want = page.evaluate("""(c) => t('repair.costRadio', {radiograms: c.radiograms, duty: fmtNum(c.duty_cost_pct, 1), slots: c.slots, held: c.held_slots, wakeups: c.wakeups})""", RESTORE)
        assert wait_until(page, "document.querySelector('.life-box .repair-cost')?.textContent === %s" % json.dumps(want), 5), "the cost"
        assert box.locator(".group-title-text").inner_text() == page.evaluate("t('life.restoreTitle', {device: %s})" % json.dumps(a["name"])), "named with the device"
        named_buttons(page, "a device's restore")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the restore's box"
        box.locator(".repair-run").click()
        question = box.locator(".confirm-box")
        question.wait_for(state="visible")
        assert "confirm-warning" in (question.get_attribute("class") or ""), "a restore overwrites the device's settings: a warning"
        question.locator(".confirm-yes").click()
        assert wait_until(page, "!!document.querySelector('.life-box .repair-result')", 5), "its outcome"
        assert len(stub.runs) == 1 and stub.runs[0][0].endswith("/life/restore") and stub.runs[0][1] == {"plan": ["plan-restore"]}, f"the plan shown: {stub.runs}"
        box.locator(".repair-close").click()
        assert box.count() == 0, "Close closes the box"
        stub.previews["restore"] = dict(RESTORE, nothing="device %s has its predecessor's settings already" % a["serial"], code="life_restore_same",
                                        params={"device": a["serial"]})
        choose_dots(row, ".life-restore-open")
        box = row.locator(".life-box[data-life=restore]")
        box.locator(".repair-none").wait_for(state="visible")
        assert box.locator(".repair-run").count() == 0, "nothing to restore: no Run…"
    finally:
        stub.close()
        page.unroute("**/api/v1/cubes/*/devices/*", detail)
        page.evaluate("forgetDetails()")
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_restore_is_greyed_where_there_is_no_source(page, case):
    """Restore settings is greyed, with its reason in a tip, for a
    thermostat whose life says restorable false (it neither replaces
    another device nor continues an earlier life), and usable where it
    says true."""
    a = page.evaluate(PICK)["a"]
    detail = stub_life_detail(page, a, restorable=False)
    try:
        row = open_row(page, a)
        dots_button(row).click()
        item = row.locator(".life-restore-open")
        assert wait_until(page, "document.querySelector('.device[data-rf=\"%s\"] .life-restore-open')?.getAttribute('aria-disabled') === 'true'" % a["rf"], 5), \
            "greyed for restorable false"
        item.dispatch_event("click")
        tip = page.locator(".tip-text.tip-on:not(.hidden)")
        tip.wait_for(state="visible")
        assert tip.inner_text() == page.evaluate("t('life.restoreNoSource')"), "the reason in a tip"
        page.keyboard.press("Escape")
        page.keyboard.press("Escape")
        page.unroute("**/api/v1/cubes/*/devices/*", detail)
        detail = stub_life_detail(page, a, restorable=True)
        dots_button(row).click()
        assert wait_until(page, "!document.querySelector('.device[data-rf=\"%s\"] .life-restore-open')?.hasAttribute('aria-disabled')" % a["rf"], 5), "usable for restorable true"
        page.keyboard.press("Escape")
    finally:
        page.unroute("**/api/v1/cubes/*/devices/*", detail)
        page.evaluate("forgetDetails()")


def test_move_form_asks_the_life(page, case, watch):
    """The Devices tab's move form has a life choice once another room is
    chosen, Keep its life preselected; the move's question names the
    choice and Send sends life new only where it was chosen. A move that
    went through without starting its new life (life_error) says why in
    the result and offers to start it, which sends {"new": true} to
    …/life and no second move, until the device's life is another."""
    devs = page.evaluate(PICK)
    a = devs["a"]
    other = page.evaluate("(room) => state.rooms.find((r) => r.id !== room).id", a["room"])
    puts, posts = [], []
    watch.expected.append(("/devices/%s/life" % a["serial"], 409))  # the stubbed refusal of a retry
    # what the next PUT with life new answers, and what the next POST …/life: a reason of life_error or none, a status
    answers = {"reason": None, "post": 200}

    def put(route):
        req = route.request
        if req.method == "PUT" and urlparse(req.url).path.endswith("/devices/" + a["serial"]):
            puts.append(req.post_data_json)
            body = {"ok": True, "life": "00000000-0000-8000-8000-000000000001"}
            if answers["reason"]:
                body = {"ok": True, "life_error": {"code": "device_life_not_started", "error": "x", "params": {"device": a["rf"], "reason": answers["reason"]}}}
            route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
            return
        route.fallback()

    def life(route):
        req = route.request
        if req.method == "POST":
            posts.append(req.post_data_json)
            if answers["post"] == 409:
                route.fulfill(status=409, content_type="application/json", body=json.dumps(
                    {"error": "x", "code": "device_life_answered", "params": {"device": a["rf"]}}))
                return
            route.fulfill(status=200, content_type="application/json", body=json.dumps({"ok": True, "life": {"uuid": "x", "life": 1, "started_at": "2026-12-14T10:00:00Z"}}))
            return
        route.fallback()

    routed_put = safe_route(page, "**/api/v1/cubes/*/devices/*", put)
    routed_life = safe_route(page, "**/api/v1/cubes/*/devices/*/life", life)
    try:
        tile = page.locator(".room", has=page.locator(".room-name", has_text=a["roomName"])).first
        tile.locator(".tile-cog").click()
        page.wait_for_selector(".room .config-body")
        tile.locator(".config-tabs [data-tab=devices]").click()
        form = tile.locator(".cfg-device", has=page.locator(".device-name", has_text=a["name"])).first
        form.wait_for(state="visible")
        assert form.locator("select[name=life]").count() == 0, "no life choice while the device stays in its room"
        form.locator("select[name=room_id]").select_option(str(other))
        choice = form.locator("select[name=life]")
        choice.wait_for(state="visible")
        assert choice.input_value() == "keep", "Keep its life preselected"
        assert choice.locator("option").all_inner_texts() == [page.evaluate("t('cfg.lifeKeep')"), page.evaluate("t('cfg.lifeNew')")], "its two choices"
        named_buttons(page, "the move form's life choice")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the life choice"
        room = page.evaluate("(id) => state.rooms.find((r) => r.id === id).name", other)
        form.locator("button[type=submit]").click()
        question = tile.locator(".confirm-box")
        question.wait_for(state="visible")
        assert question.locator(".confirm-text").inner_text() == page.evaluate("t('cfg.moveConfirm', {device: %s, room: %s})" % (json.dumps(a["name"]), json.dumps(room))), \
            "the question names the choice: its life continues"
        assert "confirm-warning" not in (question.get_attribute("class") or ""), "a move that keeps the life asks as normal"
        question.locator(".confirm-no").click()
        choice.select_option("new")
        form.locator("button[type=submit]").click()
        question.wait_for(state="visible")
        assert question.locator(".confirm-text").inner_text() == page.evaluate("t('cfg.moveConfirmNew', {device: %s, room: %s})" % (json.dumps(a["name"]), json.dumps(room))), \
            "the question names the choice: a new life"
        assert "confirm-warning" in (question.get_attribute("class") or ""), "a move that ends a life asks a warning"
        confirm_settled(question)
        assert wait_until(page, "!!document.querySelector('.room .config-body .tile-result, .room .config-body .result-line')", 5)
        assert puts == [{"room_id": other, "life": "new"}], f"the move sent with life new: {puts}"
        assert form.locator(".life-start").count() == 0, "a new life that started offers nothing"

        def move_new():
            """A second move of the device, answered new, as the stub answers it."""
            f = tile.locator(".cfg-device", has=page.locator(".device-name", has_text=a["name"])).first
            f.locator("select[name=room_id]").select_option(str(other))
            f.locator("select[name=life]").select_option("new")
            f.locator("button[type=submit]").click()
            question.wait_for(state="visible")
            confirm_settled(question)
            return f

        def said(reason):
            return page.evaluate("(p) => refusalText({code: 'device_life_not_started', params: p}, state.roomsOf)", {"device": a["rf"], "reason": reason})

        # a reason that a second try would not change: no offer, and the result says why
        answers["reason"] = "ended"
        move_new()
        assert wait_until(page, "document.querySelector('.room .config-body').textContent.includes(%s)" % json.dumps(said("ended")), 5), \
            "the result says why the new life did not start"
        assert tile.locator(".life-start").count() == 0, "its life ended meanwhile: nothing to try again"
        # the store did not take it: the offer, and a refused second try takes it away
        answers["reason"] = "store"
        # what the page keeps of the device is read first, as the page reads it
        page.evaluate("(rf) => deviceDetail(state.roomsOf, state.rooms.flatMap((r) => r.devices).find((d) => d.rf_address === rf))", a["rf"])
        kept = page.evaluate("(rf) => devicePath(state.roomsOf, state.rooms.flatMap((r) => r.devices).find((d) => d.rf_address === rf))", a["rf"])
        assert page.evaluate("(p) => p in state.details", kept), "the device's details are kept"
        move_new()
        assert wait_until(page, "!!document.querySelector('.life-start')", 5), "the store did not take it: the new life is offered"
        assert said("store") in tile.locator(".config-body").inner_text(), "the result says why"
        answers["post"] = 409
        tile.locator(".life-start").click()
        assert wait_until(page, "!document.querySelector('.life-start')", 5), "a retry answered 409: the offer goes"
        gone = page.evaluate("t('life.retryGone', {device: %s})" % json.dumps(a["name"]))
        assert gone in tile.locator(".config-body").inner_text(), "the result says the server no longer knows the move, and the way out"
        assert posts == [{"new": True}], f"one try: {posts}"
        # offered again, taken: the offer goes and what the page kept of the device's life with it
        answers["post"] = 200
        move_new()
        assert wait_until(page, "!!document.querySelector('.life-start')", 5), "offered again"
        tile.locator(".life-start").click()
        assert wait_until(page, "!document.querySelector('.life-start')", 5), "the offer goes once it is taken"
        assert posts == [{"new": True}, {"new": True}] and len(puts) == 4, f"new lives and no extra move: {posts}, {puts}"
        assert page.evaluate("(p) => !(p in state.details)", kept), "the details the page kept of the device are forgotten"
        # offered once more, then the device's life is another (a new life started elsewhere, a replacement): the offer goes with it
        move_new()
        assert wait_until(page, "!!document.querySelector('.life-start')", 5), "offered again"
        changed = stub_life_detail(page, a, uuid="00000000-0000-8000-8000-0000000000ff")
        try:
            assert wait_until(page, "!document.querySelector('.life-start')", 5), "the device has another life: nothing to start"
        finally:
            page.unroute("**/api/v1/cubes/*/devices/*", changed)
            page.evaluate("forgetDetails()")
    finally:
        page.unroute("**/api/v1/cubes/*/devices/*", routed_put)
        page.unroute("**/api/v1/cubes/*/devices/*/life", routed_life)
        page.evaluate("loadRooms()")


def test_returned_device_alert_leads_to_its_move_form(page, case):
    """The alert of a replaced device that is back says how it was
    replaced and the room its successor took, and has a button that opens
    the device's move form in its room's configuration, its Cube chosen
    and the form open: it stays open while the log updates, as the form
    follows the page's data."""
    devs = page.evaluate(PICK)
    a = devs["a"]
    cube = page.evaluate("state.serial")
    at = "2026-12-14T09:00:00Z"
    line = {"id": 960001, "kind": "device_returned", "source": "device", "level": "warn", "time": at, "device": a["rf"], "serial": a["serial"],
            "cube_serial": cube, "summary": {"uuid": "u", "replaced": "r", "successor": "s", "replaced_as": "room0", "room": a["room"], "room_uid": "x"}}
    alert = {"id": line["id"], "kind": "device_returned", "level": "warn", "time": at, "seen": False, "settle": True, "line": line, "cube_serial": cube}
    stub = AlertsStub(page, [alert])
    try:
        show_view(page, "log")
        page.locator("#log-level").select_option("open")
        assert wait_until(page, "MassimoParts.log.state.level === 'open' && !MassimoParts.log.state.loading", 5), "Open alerts chosen"
        row = page.locator("#log-lines .log-line[data-id='%d']" % line["id"])
        row.wait_for(state="visible")
        how = page.evaluate("t('log.returnedAs.room0')")
        room = page.evaluate("(id) => (state.rooms.find((r) => r.id === id) || {}).name || t('log.room', {id})", a["room"])
        assert row.locator(".log-text").inner_text() == page.evaluate("t('log.sum.deviceReturned', {how: %s, room: %s})" % (json.dumps(how), json.dumps(room))), \
            f"its text: {row.locator('.log-text').inner_text()}"
        assert row.locator(".log-kind").inner_text().strip() == page.evaluate("t('log.kind.device_returned')"), "its kind"
        assert row.locator(".log-settle").count() == 1, "settled by hand, the log's own button"
        move = row.locator(".log-move")
        assert move.inner_text() == page.evaluate("t('log.moveReturned')"), "a way to its move form"
        named_buttons(page, "the log's alert of a returned device")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the alert"
        move.click()
        form = page.locator(".room .cfg-device", has=page.locator(".device-name", has_text=a["name"])).first
        form.wait_for(state="visible")
        assert form.locator("select[name=room_id]").is_visible(), "the device's move form, open"
        assert page.evaluate("MassimoParts.rooms && state.serial === %s" % json.dumps(cube)), "its Cube chosen"
        # the log takes a line, which draws the log again and reads no rooms: the form is where it was
        page.evaluate("""() => MassimoParts.log.event({ kind: 'restart', source: 'system', level: 'info', time: new Date().toISOString(), summary: {} })""")
        assert wait_until(page, "!!document.querySelector('.room .config-body .cfg-device')", 5), "it stays open while the log updates"
        assert form.is_visible() and form.locator("select[name=room_id]").is_visible(), "the form stays"
    finally:
        stub.off()
        page.evaluate("MassimoParts.log.loadAlerts()")
        show_view(page, "tiles")


def test_the_boxes_are_forgotten_at_a_sign_out(page, case):
    """A sign-out (MassimoParts.signedOut) closes the open boxes of the
    lives, so that the next user finds nothing of the last one's."""
    devs = page.evaluate(PICK)
    a = devs["a"]
    row = open_row(page, a)
    choose_dots(row, ".life-replace-open")
    row.locator(".life-box[data-life=replace]").wait_for(state="visible")
    page.evaluate("MassimoParts.signedOut()")
    assert wait_until(page, "document.querySelectorAll('.life-box').length === 0", 5), "no box is left"


def test_the_pairing_card_asks_the_two_questions(page, case, pairing_clean):
    """A device that has joined asks, on the pairing card, whether it was
    here before (continue its life or keep it new, with pair) and then
    whether it replaces one (with structure, where the Cube has another of
    its type). An answer forgets what the page kept of the device, and
    the replacement's box is drawn once: under the card, or, opened from
    the device's row, under the row and no longer under the card, its ids
    and its radio group one."""
    life = {"state": "provisional", "uuid": "00000000-0000-8000-8000-0000000000aa", "life": 2, "provisional": True,
            "revivable": {"life": 1, "name": "Radiator Büro", "ended_at": "2026-12-01T10:00:00Z"}}
    posts = []
    answered = {"yes": False}

    def device(route):
        req = route.request
        path = urlparse(req.url).path
        if req.method == "GET" and path.endswith("/devices/TEQ0000001"):
            res = route.fetch()
            body = res.json()
            body["life"] = dict(life, provisional=not answered["yes"])
            route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
            return
        if req.method == "POST" and path.endswith("/devices/TEQ0000001/life"):
            posts.append(req.post_data_json)
            answered["yes"] = True
            route.fulfill(status=200, content_type="application/json", body=json.dumps({"ok": True}))
            return
        route.fallback()

    lives = LivesStub(page, [life_candidate("00000000-0000-8000-8000-0000000000bb", "Radiator Büro", "active")])
    routed = safe_route(page, "**/api/v1/cubes/*/devices/TEQ0000001", device)
    routed_life = safe_route(page, "**/api/v1/cubes/*/devices/TEQ0000001/life", device)
    try:
        show_view(page, "system")
        panel = page.locator(PANEL)
        panel.locator(":scope > summary .cube-head-who").click()
        pairing = panel.locator(".cube-pairing")
        choose_dots(panel, ".pair-open", own=True)
        pairing.locator("input[name=seconds]").fill("5")
        pairing.locator(".pairing-form button[type=submit]").click()
        countdown = "(document.querySelector(\"%s .pairing-countdown\") || {}).textContent || ''" % PANEL
        assert wait_until(page, "(%s).includes(%s)" % (countdown, json.dumps(LEFT[case.lang])), 5), "the countdown"
        row = pairing.locator(".pair-device[data-rf='%s']" % DEV)
        row.wait_for(timeout=scaled_ms(10))
        before = row.locator(".life-before")
        before.wait_for(state="visible")
        assert "Radiator Büro" in before.inner_text(), f"the question names the life it would continue: {before.inner_text()}"
        assert row.locator(".life-replaces").count() == 0, "the replacement is asked once the first question is answered"
        assert before.locator(".life-continue").count() == 1 and before.locator(".life-new").count() == 1, "its two answers"
        named_buttons(page, "the pairing card's questions")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the questions"
        # the page keeps the device's details, as it reads them
        page.evaluate("deviceDetail(state.roomsOf, {rf_address: %s, serial: 'TEQ0000001'})" % json.dumps(DEV))
        kept = page.evaluate("devicePath(state.roomsOf, {rf_address: %s, serial: 'TEQ0000001'})" % json.dumps(DEV))
        assert page.evaluate("(p) => p in state.details", kept), "the device's details are kept"
        before.locator(".life-new").click()
        assert wait_until(page, "!document.querySelector('.life-before')", 5), "answered: the question goes"
        assert posts == [{"new": True}], f"the answer sent: {posts}"
        assert page.evaluate("(p) => !(p in state.details)", kept), "the answer forgets the details the page kept of the device"
        opener = row.locator(".life-replaces-open")
        opener.wait_for(state="visible")
        assert opener.inner_text() == page.evaluate("t('life.replacesYes')"), "the second question"
        opener.click()
        card_box = row.locator(".life-box[data-life=replace]")
        card_box.wait_for(state="visible")
        # the same box opened from the device's row moves there: one box, one set of ids
        page.evaluate("loadRooms()")
        assert wait_until(page, "state.unlisted.some((d) => d.rf_address === %s)" % json.dumps(DEV), 10), "the device without a room, in the page"
        show_view(page, "tiles")
        unlisted = page.locator(".unlisted .device[data-rf='%s']" % DEV)
        choose_dots(unlisted, ".life-replace-open")
        unlisted.locator(".life-box[data-life=replace]").wait_for(state="visible")
        counts = page.evaluate("""() => [document.querySelectorAll('.life-box[data-life=replace]').length,
          document.querySelectorAll('select[name=replaces]').length,
          new Set([...document.querySelectorAll('[id]')].map((e) => e.id)).size === document.querySelectorAll('[id]').length]""")
        assert counts == [1, 1, True], f"one box, one picker, every id once: {counts}"
    finally:
        lives.close()
        page.unroute("**/api/v1/cubes/*/devices/TEQ0000001", routed)
        page.unroute("**/api/v1/cubes/*/devices/TEQ0000001/life", routed_life)
        show_view(page, "tiles")


def test_the_candidates_are_the_servers_with_their_state(page, case):
    """The choice of Replaces… lists what the server offers, each with its
    state, and not the page's own pick of devices of the same type: with
    the server's own answer, only devices of the device's type family (no
    wall thermostat for a radiator thermostat). An unpaired one, whose
    removal stopped halfway, has "off the Cube" alone."""
    a = page.evaluate(PICK)["a"]
    walls = page.evaluate("state.rooms.flatMap((r) => r.devices).filter((d) => !d.virtual && !d.type.startsWith('radiator_thermostat')).map((d) => deviceName(d))")
    assert walls, "the fixture has a device of another type family"
    stub_me(page, CAPS + ["structure"])
    try:
        row = open_row(page, a)
        choose_dots(row, ".life-replace-open")
        pick = row.locator(".life-box[data-life=replace] select[name=replaces]")
        pick.wait_for(state="visible")
        assert wait_until(page, "document.querySelectorAll('.life-box select[name=replaces] option').length > 1", 5), "the candidates are read"
        names = pick.locator("option").all_inner_texts()[1:]
        assert not [n for n in names if any(w in n for w in walls)], f"no device of another type family for a radiator thermostat: {names}"
        active = page.evaluate("t('life.state.active')")
        assert all(active in n for n in names), f"the other radiator thermostats of the Cube, each active: {names}"
        choose_dots(row, ".life-replace-open")  # closes the box
        states = [life_candidate("00000000-0000-8000-8000-0000000000%02d" % i, "Dev %s" % st, st, ended_at="2026-12-01T10:00:00Z" if st == "ended" else None)
                  for i, st in enumerate(["active", "unpaired", "hidden", "ended"], 1)]
        lives = LivesStub(page, states)
        try:
            choose_dots(row, ".life-replace-open")
            pick.wait_for(state="visible")
            assert wait_until(page, "document.querySelectorAll('.life-box select[name=replaces] option').length === 5", 5)
            texts = pick.locator("option").all_inner_texts()[1:]
            want = [page.evaluate("t('life.state.%s')" % st) for st in ("active", "unpaired", "hidden", "ended")]
            assert [w in t for w, t in zip(want, texts)] == [True] * 4, f"each with its state: {texts}"
            assert page.evaluate("MassimoParts.fmtShortTime(Date.parse('2026-12-01T10:00:00Z'))") in texts[3], f"an ended one with its end: {texts[3]}"
            box = row.locator(".life-box[data-life=replace]")
            pick.select_option(states[1]["uuid"])
            assert box.locator("input[type=radio][value=room0]").is_disabled() and not box.locator("input[type=radio][value=remove]").is_disabled(), "an unpaired one: off the Cube alone"
            assert box.locator(".life-unpaired").count() == 1, "and says why"
            named_buttons(page, "the replacement's candidates")
            assert scroll_width(page) <= case.width, "no horizontal scroll with the candidates"
        finally:
            lives.close()
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_an_ended_or_a_hidden_predecessor_goes_through_the_replacement(page, case):
    """An ended or a hidden candidate has nothing to choose: picking it
    reads the replacement's preview at once, without a choice, which shows
    the name and the room the new device takes and what it costs; Run…
    asks, a normal question for an ended life and a warning for a hidden
    one, whose life ends with the link; Cancel sends nothing, Replace runs
    the plan shown, to the replacement's route and not to …/life."""
    a = page.evaluate(PICK)["a"]
    ended = life_candidate("00000000-0000-8000-8000-000000000011", "Radiator Alt", "ended", ended_at="2026-12-01T10:00:00Z")
    hidden = life_candidate("00000000-0000-8000-8000-000000000012", "Radiator Versteckt", "hidden")
    # the same name on another Cube: told apart by its Cube, which the page does not know by a name, so by its serial
    other = life_candidate("00000000-0000-8000-8000-000000000013", "Radiator Versteckt", "hidden", cube="KEQ0000200")
    seen = []

    def preview(query):
        seen.append({k: v[0] for k, v in query.items()})
        uuid = query["replaces"][0]
        state = "ended" if uuid == ended["uuid"] else "hidden"
        return dict(PLAN, details={"state": state, "offer": {"name": "Radiator Büro", "room": {"room_id": 1}}}, notes=[])

    stub = LifeStub(page, {"replace": preview})
    lives = LivesStub(page, [ended, hidden, other])
    stub_me(page, CAPS + ["structure"])
    try:
        row = open_row(page, a)
        choose_dots(row, ".life-replace-open")
        box = row.locator(".life-box[data-life=replace]")
        pick = box.locator("select[name=replaces]")
        assert wait_until(page, "document.querySelectorAll('.life-box select[name=replaces] option').length === 4", 5)
        names = pick.locator("option").all_inner_texts()[1:]
        assert "KEQ0000200" not in names[1] and "KEQ0000200" in names[2], f"a life of another Cube shows its Cube, one of the device's own does not: {names}"
        pick.select_option(ended["uuid"])
        box.locator(".repair-run").wait_for(state="visible")
        assert box.locator("input[type=radio]").count() == 0, "nothing to choose for an ended life"
        assert seen == [{"replaces": ended["uuid"]}], f"the preview read at once, without a choice: {seen}"
        assert box.locator(".life-link-help").inner_text() == page.evaluate("t('life.linkHelp.ended')"), "what the replacement does"
        takes = page.evaluate("""(device) => t('life.takesRoom', {device, name: 'Radiator Büro', room: (state.rooms.find((r) => r.id === 1) || {}).name || t('log.room', {id: 1})})""", a["name"])
        assert box.locator(".life-takes").inner_text() == takes, "the name and the room it takes"
        want = page.evaluate("""(c) => t('repair.costRadio', {radiograms: c.radiograms, duty: fmtNum(c.duty_cost_pct, 1), slots: c.slots, held: c.held_slots, wakeups: c.wakeups})""", PLAN)
        box.locator(".repair-run").click()
        question = box.locator(".confirm-box")
        question.wait_for(state="visible")
        assert "confirm-warning" not in (question.get_attribute("class") or ""), "an ended life is no loss: a normal question"
        assert question.locator(".confirm-text").inner_text() == page.evaluate(
            "t('life.ask.ended', {old: 'Radiator Alt', device: %s, cost: %s})" % (json.dumps(a["name"]), json.dumps(want))), "its text"
        question.locator(".confirm-no").click()
        assert not stub.runs, "Cancel sends nothing"
        pick.select_option(other["uuid"])
        box.locator(".repair-run").wait_for(state="visible")
        assert seen[-1] == {"replaces": other["uuid"]}, f"the preview of the other Cube's life: {seen}"
        box.locator(".repair-run").click()
        question = box.locator(".confirm-box")
        question.wait_for(state="visible")
        assert "Radiator Versteckt (KEQ0000200)" in question.locator(".confirm-text").inner_text(), "the question names the Cube of the life it replaces"
        question.locator(".confirm-no").click()
        assert not stub.runs, "Cancel sends nothing"
        pick.select_option(hidden["uuid"])
        assert wait_until(page, "document.querySelector('.life-box .life-link-help')?.textContent === %s" % json.dumps(page.evaluate("t('life.linkHelp.hidden')")), 5)
        box.locator(".repair-run").wait_for(state="visible")
        assert seen[-1] == {"replaces": hidden["uuid"]}, f"the preview of the hidden one: {seen}"
        box.locator(".repair-run").click()
        question = box.locator(".confirm-box")
        question.wait_for(state="visible")
        assert "confirm-warning" in (question.get_attribute("class") or ""), "a hidden life ends with the link: a warning"
        assert question.locator(".confirm-text").inner_text() == page.evaluate(
            "t('life.ask.hidden', {old: 'Radiator Versteckt', device: %s, cost: %s})" % (json.dumps(a["name"]), json.dumps(want))), "its text"
        named_buttons(page, "the replacement's question for a hidden life")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        question.locator(".confirm-yes").click()
        assert wait_until(page, "!!document.querySelector('.life-box .repair-result.ok')", 5), "its outcome"
        assert len(stub.runs) == 1, f"one run: {stub.runs}"
        path, query = stub.runs[0]
        assert path.endswith("/life/replace") and query == {"replaces": [hidden["uuid"]], "plan": ["plan-replace"]}, f"the plan shown, no choice sent: {stub.runs}"
    finally:
        lives.close()
        stub.close()
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_a_device_without_a_life_has_its_life_items_greyed(page, case):
    """A device the store keeps no life of (the detail has none: a device in
    no room, as one just paired and not put anywhere) has Replaces…,
    Restore settings and Life history greyed, each saying why in a tip,
    and not boxes that answer 409 device_life_unknown."""
    a = page.evaluate(PICK)["a"]
    detail = stub_life_detail(page, a, lost=True)
    stub_me(page, CAPS + ["structure", "configure"])
    try:
        row = open_row(page, a)
        dots_button(row).click()
        for item in ("life-replace-open", "life-restore-open", "life-history-open"):
            assert wait_until(page, "document.querySelector('.device[data-rf=\"%s\"] .%s')?.getAttribute('aria-disabled') === 'true'" % (a["rf"], item), 5), f"{item} greyed"
        said = page.evaluate("(d) => t('life.noLife', {device: d})", a["name"])
        for item in ("life-replace-open", "life-restore-open", "life-history-open"):
            row.locator("." + item).dispatch_event("click")
            tip = page.locator(".tip-text.tip-on:not(.hidden)")
            tip.wait_for(state="visible")
            assert tip.inner_text() == said, f"{item}: the reason in a tip"
            assert row.locator(".device-menu").get_attribute("open") is not None, "the menu stays open"
            page.keyboard.press("Escape")
        assert page.locator(".life-box").count() == 0, "no box opened"
        named_buttons(page, "a device without a life")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the greyed items"
        page.keyboard.press("Escape")
    finally:
        page.unroute("**/api/v1/cubes/*/devices/*", detail)
        page.evaluate("forgetDetails()")
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_the_lives_are_read_as_the_menu_opens(page, case):
    """A row reads what its menu's greyed items need, the lives it may
    replace and its detail's life, only as its ⋯ opens: none for a row
    whose menu stays shut."""
    devs = page.evaluate(PICK)
    a, one = devs["a"], devs["single"]
    lives = LivesStub(page, [life_candidate("00000000-0000-8000-8000-0000000000cc", "Radiator Alt", "ended", ended_at="2026-12-01T10:00:00Z")])
    details = sent_requests(page, "GET", "**/api/v1/cubes/*/devices/%s" % one["serial"])
    stub_me(page, CAPS + ["structure", "configure"])
    try:
        page.evaluate("forgetDetails()")
        row_one = open_row(page, one)
        answered(page)
        assert not lives.asked and not details, f"no read while every menu is shut: {lives.asked} {details}"
        dots_button(row_one).click()
        assert wait_held(page, lives.asked), "its candidates read as the menu opened"
        assert wait_held(page, details), "its detail read as the menu opened"
        page.keyboard.press("Escape")
        assert all(p.split("/")[-2] in (one["serial"], one["rf"]) for p in lives.asked), f"only this row's candidates were read: {lives.asked}"
        open_row(page, a)
        answered(page)
        assert all(p.split("/")[-2] in (one["serial"], one["rf"]) for p in lives.asked), f"a row whose menu stays shut reads nothing: {lives.asked}"
    finally:
        lives.close()
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")


def test_the_life_history_lists_the_lives(page, case):
    """Life history, in the menu ⋯ for every role, opens a box under the
    row with every life the server lists, oldest first: its number, its
    Cube, its start and end, its room, and what links it to another life."""
    a = page.evaluate(PICK)["a"]
    cube = page.evaluate("state.serial")
    room = {"cube": cube, "room_id": a["room"], "room_uid": "x"}
    lives = LivesStub(page, lives=[
        {"uuid": "00000000-0000-8000-8000-000000000021", "life": 0, "cube": "KEQ0000999", "started_at": "2026-11-01T10:00:00Z", "ended_at": "2026-11-20T10:00:00Z",
         "room": None, "replaced_by": "00000000-0000-8000-8000-000000000099", "replaced_as": "room0"},
        {"uuid": "00000000-0000-8000-8000-000000000022", "life": 1, "cube": cube, "started_at": "2026-12-01T10:00:00Z", "room": room,
         "replaces": "00000000-0000-8000-8000-000000000098"}])
    try:
        row = open_row(page, a)
        choose_dots(row, ".life-history-open")
        box = row.locator(".life-box[data-life=history]")
        box.wait_for(state="visible")
        assert box.locator(".group-title-text").inner_text() == page.evaluate("t('life.historyTitle', {device: %s})" % json.dumps(a["name"])), "named with the device"
        entries = box.locator(".life-entry")
        assert wait_until(page, "document.querySelectorAll('.life-box .life-entry').length === 2", 5), "its two lives"
        first, second = entries.nth(0), entries.nth(1)
        assert "KEQ0000999" in first.inner_text() and page.evaluate("t('life.replacedAs.room0')") in first.inner_text(), f"the first: Cube and how it was replaced: {first.inner_text()}"
        assert cube in second.inner_text() and page.evaluate("t('life.historyNow')") in second.inner_text(), f"the second is live, on this Cube: {second.inner_text()}"
        assert page.evaluate("t('life.historyReplaces')") in second.inner_text(), "it replaces another"
        assert page.evaluate("(id) => (state.rooms.find((r) => r.id === id) || {}).name", a["room"]) in second.inner_text(), "its room"
        assert not row.locator(".life-box.needs-structure, .life-box.needs-configure").count(), "no capability but read"
        named_buttons(page, "the life history")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the history"
        box.locator(".repair-close").click()
        assert box.count() == 0, "Close closes the box"
    finally:
        lives.close()
