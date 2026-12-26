# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The repairs (ui/src/shared/repair.tsx): a room's from its ⋯ menu, a
device's from its row, the Cube's from its panel. Their routes are
stubbed, a GET with a preview or a refusal, a POST with a run, so that
nothing reaches the fake Cube; the routes have their Go tests
(internal/server/repair_api_test.go)."""
import json
import re
from urllib.parse import parse_qs, urlparse

from helpers import REPAIR_BUDGET, RepairStub, assert_error_colour, assert_error_x, ax_name, close_result, boxes, change_room, choose_dots, focus_in_turn, frames, named_buttons, repair_nothing, safe_route, scroll_width, settled, show_view, wait_until

ROOMS = "**/rooms?devices=all"
PANEL = ".cube-panel[data-serial='KEQ0000100']"

RELINK = {"action": "relink", "plan": "plan-relink", "radiograms": 9, "duty_cost_pct": 11.25, "slots": 12, "held_slots": 3,
          "resets": 0, "wakeups": 2, "metadata": False, "notes": [],
          "budget": REPAIR_BUDGET,
          "steps": [{"what": "link", "device": "0a0101", "room": 1, "lines": ["s:AAAA", "s:BBBB"]},
                    {"what": "link", "device": "0a0102", "room": 1, "lines": ["s:CCCC"]}]}
RESETS = {"action": "reset", "plan": "plan-reset", "radiograms": 0, "duty_cost_pct": 0, "slots": 0, "held_slots": 0, "resets": 2,
          "wakeups": 0, "metadata": False, "notes": [], "budget": RELINK["budget"],
          "steps": [{"what": "reset", "lines": ["r:01,AAAA", "r:01,BBBB"]}]}
UNLINK = dict(RELINK, action="unlink_relink", plan="plan-unlink", radiograms=25, duty_cost_pct=31.25, slots=37, held_slots=12,
              wakeups=6, untested=True, notes=["not yet run on hardware"])
LIST = dict(RESETS, action="list", plan="plan-list", resets=0, metadata=True, steps=[{"what": "list", "lines": ["m:00,AAAA"]}])
NONE = "no device of room 1 has a communication error"


# What a preview costs, in the page's language, as the box says it: its
# radiograms with their duty cycle, slots and wakeups, else a list write,
# else its resets.
COST_JS = """(p) => p.radiograms > 0
  ? t('repair.costRadio', {radiograms: p.radiograms, duty: fmtNum(p.duty_cost_pct, 1), slots: p.slots, held: p.held_slots, wakeups: p.wakeups})
  : p.metadata ? t('repair.costMetadata') : t('repair.costResets', {n: p.resets})"""


def cost(page, p):
    return page.evaluate(COST_JS, p)


def test_room_repairs(page, case):
    """The ⋯ menu's Repair… opens the room's repairs under the tile: each
    named and explained, a preview's cost, a refusal's reason. Run… asks
    with the cost, Cancel sends nothing, Run now sends the run with the
    preview's plan and says how it went."""
    stub = RepairStub(page, {"reset": NONE, "master": "room 1's master is a thermostat of the room already", "relink": RELINK})
    try:
        tile = page.locator(".room").first
        tile.locator(".tile-head .menu > summary").click()
        tile.locator(".menu-repair").click()
        box = tile.locator(".repair-box:not(.hidden)")
        box.wait_for(state="visible")
        relink = box.locator(".repair-item[data-repair=relink]")
        want = cost(page, RELINK)
        assert wait_until(page, "[...document.querySelectorAll('.repair-item[data-repair=relink] .repair-cost')].some((e) => e.textContent === %s)"
                          % json.dumps(want), 5), "the re-link's cost"
        assert relink.locator(".repair-name").inner_text() == page.evaluate("t('repair.relink')"), "the re-link named"
        reset = box.locator(".repair-item[data-repair=roomReset]")
        assert reset.locator(".repair-none").inner_text() == NONE, "the reset says why it has nothing to do"
        assert reset.locator(".repair-run").count() == 0, "and offers no Run…"
        named_buttons(page, "a room's repairs")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the repairs"
        relink.locator(".repair-run").click()
        question = relink.locator(".confirm-box .confirm-text")
        assert question.inner_text() == page.evaluate("t('repair.confirm', {what: t('repair.relink'), cost: %s})" % json.dumps(want)), \
            "Run… asks, naming the cost"
        assert relink.locator(".confirm-warning, .confirm-mark").count() == 0, "a re-link, which only adds, asks as normal"
        assert focus_in_turn(page, ".room .repair-item[data-repair=relink] .confirm-no", ".room .repair-item[data-repair=relink] .repair-run"), \
            "Cancel gives the focus back to Run… in the drawing that shows it"
        assert not stub.runs and relink.locator(".repair-run").is_visible(), "Cancel sends nothing"
        relink.locator(".repair-run").click()
        relink.locator(".confirm-yes").click()
        done = page.evaluate("t('repair.done', {accepted: 3, lines: 3}) + ' ' + t('result.structurePending')")
        assert wait_until(page, "[...document.querySelectorAll('.repair-item[data-repair=relink] .repair-result')].some((e) => e.textContent === %s)"
                          % json.dumps(done), 5), "the outcome"
        assert len(stub.runs) == 1 and stub.runs[0][1].get("plan") == ["plan-relink"], f"one run with the preview's plan: {stub.runs}"
        outcome = ".repair-item[data-repair=relink] .repair-result"
        assert page.locator(outcome).get_attribute("class").split() == ["repair-result", "ok", "result-closable"], "the outcome is a result line, green, with a ×"
        assert page.locator(outcome + " .result-x").is_visible(), "a success has a × (and a time, which test_result_line.py runs)"
        tile = page.locator(".room").first
        tile.locator(".repair-close").click()
        assert tile.locator(".repair-box:not(.hidden)").count() == 0, "Close closes the box"
    finally:
        stub.close()


def test_a_preview_refused_for_now_says_so_with_a_x(page, case):
    """A preview the Cube would refuse now says why in a result line in the
    place of Run…, in the page's language, with a × that moves nothing and
    closes it; the cost above it stays, and Run… does not come back."""
    why = "the Cube is busy with another radio command"
    stub = RepairStub(page, {"reset": NONE, "master": "room 1's master is a thermostat of the room already", "relink": dict(RELINK, refused=why)})
    try:
        tile = page.locator(".room").first
        tile.locator(".tile-head .menu > summary").click()
        tile.locator(".menu-repair").click()
        relink = tile.locator(".repair-box:not(.hidden) .repair-item[data-repair=relink]")
        line = ".repair-item[data-repair=relink] .repair-refused"
        want = page.evaluate("(r) => t('repair.refusedNow', {reason: r})", why)
        assert wait_until(page, f"document.querySelector({json.dumps(line)})?.textContent === {json.dumps(want)}", 5), \
            f"the refusal, in the page's language: {relink.inner_text()!r}"
        assert page.locator(line).get_attribute("class").split() == ["repair-refused", "bad", "result-closable"], "a result line, red, with a ×"
        assert relink.locator(".repair-run").count() == 0 and relink.locator(".repair-cost").is_visible(), "the cost, and no Run…"
        assert_error_x(page, line)  # the last thing in its item: only its own height is compared
        close_result(page, line)
        assert relink.locator(".repair-run").count() == 0 and relink.locator(".repair-cost").is_visible(), "the cost stays, and no Run…"
    finally:
        stub.close()


def test_device_repairs(page, case):
    """A device's Repair… opens its repairs under its row; a listing into
    a room the Cube's list lacks asks for the room's name first and then
    shows what it would write."""
    stub = RepairStub(page, {"config": "room 1 has no other thermostat to take the configuration from",
                             "place": "the Cube has the device in room 1 already, as its list", "list": LIST, "list-name": True})
    try:
        tile = page.locator(".room").first
        tile.locator(".room-name-btn").click()
        device = tile.locator(".device").first
        device.wait_for(state="visible")
        choose_dots(device, ".repair-open")
        box = page.locator(".device .repair-box:not(.hidden)").first
        box.wait_for(state="visible")
        listing = box.locator(".repair-item[data-repair=list]")
        listing.locator("input[name=room_name]").wait_for(state="visible")
        assert listing.locator("label").inner_text() == page.evaluate("t('repair.roomName', {room: 7})"), "the name asked for"
        listing.locator("input[name=room_name]").fill("Attic")
        listing.locator("button[type=submit]").click()
        want = page.evaluate("t('repair.costMetadata')")
        assert wait_until(page, "[...document.querySelectorAll('.repair-item[data-repair=list] .repair-cost')].some((e) => e.textContent === %s)"
                          % json.dumps(want), 5), "the listing's cost: none"
        named_buttons(page, "a device's repairs")
        assert scroll_width(page) <= case.width, "no horizontal scroll with a device's repairs"
        page.locator(".repair-item[data-repair=list] .repair-run").click()
        page.locator(".repair-item[data-repair=list] .confirm-yes").click()
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=list] .repair-result.ok') !== null", 5), "the listing ran"
        assert stub.runs and stub.runs[0][1] == {"room_name": ["Attic"], "plan": ["plan-list"]}, f"with the name and the plan: {stub.runs}"
    finally:
        stub.close()


def test_a_repair_names_what_it_copies_from(page, case):
    """A configuration repair that copies one other thermostat's (the
    preview's details.source) says which, by its name, and which
    thermostats have not confirmed their last change (details.unconfirmed);
    one decided over the room's, all confirmed, says neither."""
    tile = page.locator(".room").first
    tile.locator(".room-name-btn").click()
    device = tile.locator(".device").first
    device.wait_for(state="visible")
    other = page.evaluate("""() => { const d = state.rooms[0].devices.find((d) => isThermostat(d));
      return { rf: d.rf_address, name: deviceName(d) }; }""")
    preview = dict(RESETS, action="config", plan="plan-config", resets=0, radiograms=1, duty_cost_pct=1.25,
                   details={"source": other["rf"], "unconfirmed": [other["rf"]]})
    stub = RepairStub(page, {"config": preview, "place": "the Cube has the device in room 1 already, as its list",
                             "list": "the Cube's list has the device in room 1 already, as the Cube"})
    try:
        choose_dots(device, ".repair-open")
        config = page.locator(".device .repair-box:not(.hidden) .repair-item[data-repair=config]")
        source = config.locator(".repair-source")
        source.wait_for(state="visible")
        assert source.inner_text() == page.evaluate("(n) => t('repair.source', {device: n})", other["name"]), "the device copied from"
        unconfirmed = config.locator(".repair-unconfirmed")
        assert unconfirmed.inner_text() == page.evaluate("(n) => t('repair.unconfirmed', {device: n})", other["name"]), "the unconfirmed one"
        assert scroll_width(page) <= case.width, "no horizontal scroll with it"
        page.locator(".device .repair-box:not(.hidden) .repair-close").click()
        stub.previews["config"] = dict(preview, details={})
        choose_dots(device, ".repair-open")
        config.locator(".repair-cost").wait_for(state="visible")
        assert config.locator(".repair-source, .repair-unconfirmed").count() == 0, "neither where the preview names none"
    finally:
        stub.close()


def test_listing_names_the_device(page, case, reads):
    """A listing of a device the Cube's list lacks offers its name (D185):
    the room's, the type in the page's language and the lowest free
    number, whatever the case of the names the room's devices have, reads
    the preview with it and runs with it; a name changed reads the preview
    again, one too long is marked on its field and not read (D201)."""
    unlisted = dict(LIST, details={"from": 0, "to": 1, "listed": False, "new_room": False, "name": "Bath radiator thermostat 1",
                                   "room_name": "Bath", "type": "radiator_thermostat"})
    stub = RepairStub(page, {"config": "room 1 has no other thermostat to take the configuration from",
                             "place": "the Cube's list does not list device 0a0101: list it instead", "list": unlisted})
    names = []

    def seen(req):
        if req.method == "GET" and "/repair/list" in req.url:
            names.append(parse_qs(urlparse(req.url).query).get("name"))

    page.on("request", seen)
    try:
        word = page.evaluate("t('type.radiator_thermostat')")
        # Room 1's devices named, as far as it has them, "bath <TYPE> 1",
        # "Bath <type> 3" and "Bath <type> x" (GET …/rooms answered so):
        # the lowest free number is 2, whatever the case.
        rename_room_devices(page, reads, 1, ["bath " + word.upper() + " 1", "Bath " + word + " 3", "Bath " + word + " x"])
        want = "Bath " + word + " 2"
        listing = listing_offering(page, 1, "bath " + word.upper() + " 1", want)
        field = listing.locator("input[name=name]")
        assert listing.locator(".repair-device-name-form label").inner_text() == page.evaluate("t('repair.deviceName')"), "the name asked for"
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=list] .repair-cost') !== null", 5), "the preview shown"
        assert names and names[-1] == [want], f"the preview read with the name offered: {names}"
        asked = len(names)
        # a name of blanks only is no name: said in the form's line, in the error colour, and nothing is read
        field.fill("   ")
        listing.locator(".repair-device-name-form button[type=submit]").click()
        note = listing.locator(".repair-name-note")
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=list] .repair-name-note')?.textContent === t('repair.nameRequired')", 5), \
            f"the name asked for: {note.text_content()!r}"
        assert_error_colour(page, ".repair-item[data-repair=list] .repair-name-note")
        assert len(names) == asked, "and not read"
        field.fill("x" * 33)
        hint = listing.locator(".repair-name-long")
        assert hint.is_visible() and hint.inner_text() == page.evaluate("t('name.long', {n: 32})"), "a name too long marked as it is typed"
        assert field.get_attribute("aria-invalid") == "true" and field.get_attribute("aria-describedby") == hint.get_attribute("id"), \
            "the field marked, the limit its description"
        listing.locator(".repair-device-name-form button[type=submit]").click()
        page.wait_for_timeout(300)
        assert field.evaluate("(el) => el === document.activeElement") and len(names) == asked, "and not read: back to the field"
        field.fill("Sofa side")
        assert hint.is_hidden() and field.get_attribute("aria-invalid") is None, "a name that fits clears the mark"
        listing.locator(".repair-device-name-form button[type=submit]").click()
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=list] input[name=name]') && "
                          "document.querySelector('.repair-item[data-repair=list] input[name=name]').value === 'Sofa side' && "
                          "document.querySelector('.repair-item[data-repair=list] .repair-cost') !== null", 5), "the preview read again"
        assert names[-1] == ["Sofa side"], f"with the name changed: {names}"
        named_buttons(page, "a listing's name")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the listing's name"
        page.locator(".repair-item[data-repair=list] .repair-run").click()
        page.locator(".repair-item[data-repair=list] .confirm-yes").click()
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=list] .repair-result.ok') !== null", 5), "the listing ran"
        assert stub.runs and stub.runs[0][1] == {"name": ["Sofa side"], "plan": ["plan-list"]}, f"with the name and the plan: {stub.runs}"
    finally:
        page.remove_listener("request", seen)
        stub.close()


def rename_room_devices(page, reads, room, names):
    """The room's real devices named names, in their order, as far as it
    has them (GET …/rooms answered so, Reads.device), and the rooms loaded
    again; the devices kept, since the server's own events of them bring
    their names back (AP ToldData, Block 4): listing_offering waits for
    them."""
    rfs = page.evaluate("(room) => state.rooms.find((r) => r.id === room).devices.map((d) => d.rf_address)", room)
    for rf, name in zip(rfs, names):
        reads.device(rf, name=name)
    page.evaluate("loadRooms()")
    assert wait_until(page, "state.rooms.find((r) => r.id === %d).devices.some((d) => d.name === %s)" % (room, json.dumps(names[0])), 5), \
        "the room's devices renamed"


# The name a device's listing offers, once its preview has come: "" before.
OFFERED = """() => { const f = document.querySelector('.device .repair-box:not(.hidden) .repair-item[data-repair=list] input[name=name]');
  return f ? f.value : ""; }"""


def listing_offering(page, room, name, want):
    """The first tile's device list open, its first device's repairs open
    until their listing offers want: its item. The name is offered once,
    from the names of the room's devices as the page has them when the
    preview comes, and a server's event of a device renamed (Reads.device,
    kept) draws the server's name until keep's read brings the told one
    back; so where the name offered is not want, the repairs are closed
    and opened again once the page has the told name (name, of the room
    room) again."""
    tile = page.locator(".room").first
    tile.locator(".room-name-btn").click()
    device = tile.locator(".device").first
    device.wait_for(state="visible")

    def offer():
        assert wait_until(page, "state.rooms.find((r) => r.id === %d).devices.some((d) => d.name === %s)" % (room, json.dumps(name)), 5), \
            "the room's devices as renamed"
        choose_dots(device, ".repair-open")
        assert wait_until(page, "(%s)() !== ''" % OFFERED, 5), "a name offered"
        got = page.evaluate(OFFERED)
        if got != want:
            choose_dots(device, ".repair-open")  # closed, to be opened anew
            assert wait_until(page, "(%s)() === ''" % OFFERED, 5), "the repairs closed"
        return got

    ok, got = settled(page, offer, lambda got: got == want, 15)
    assert ok, f"the name offered: {got!r}, want {want!r}"
    return page.locator(".device .repair-box:not(.hidden) .repair-item[data-repair=list]").first


def open_device_listing(page):
    """The first tile's device list open, its first device's repairs open:
    their listing's item."""
    tile = page.locator(".room").first
    tile.locator(".room-name-btn").click()
    device = tile.locator(".device").first
    device.wait_for(state="visible")
    choose_dots(device, ".repair-open")
    return page.locator(".device .repair-box .repair-item[data-repair=list]").first


def test_listing_without_a_room_name(page, case, reads):
    """A listing into a room whose name the Cube's list does not give
    offers the type alone with the lowest free number: "wall thermostat
    2" where the room has a "wall thermostat 1"."""
    word = page.evaluate("t('type.wall_thermostat')")
    rename_room_devices(page, reads, 1, [word + " 1"])
    unlisted = dict(LIST, details={"from": 0, "to": 1, "listed": False, "new_room": False, "name": "wall thermostat 2", "room_name": "",
                                   "type": "wall_thermostat"})
    stub = RepairStub(page, {"place": "the Cube's list does not list device 0a0101: list it instead", "list": unlisted})
    try:
        listing_offering(page, 1, word + " 1", word + " 2")  # the type alone, the lowest free number
        assert not stub.runs, "nothing run"
    finally:
        stub.close()


def test_a_question_goes_with_its_preview(page, case):
    """A question never outlives the preview it asked about: a question
    open in a room's box is gone once another repair of the box has run
    and the previews are read again; a listing's question is gone once a
    name is given, and the run after a new Yes sends the new preview's
    plan."""
    master = dict(RELINK, action="master", plan="plan-master")
    stub = RepairStub(page, {"reset": NONE, "master": master, "relink": RELINK})
    try:
        tile = page.locator(".room").first
        tile.locator(".tile-head .menu > summary").click()
        tile.locator(".menu-repair").click()
        relink = tile.locator(".repair-item[data-repair=relink]")
        relink.locator(".repair-run").click()
        assert relink.locator(".confirm-box").is_visible(), "the re-link asks"
        other = tile.locator(".repair-item[data-repair=master]")
        other.locator(".repair-run").click()
        other.locator(".confirm-yes").click()
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=master] .repair-result.ok') !== null", 5), "the master ran"
        assert wait_until(page, "!!document.querySelector('.repair-item[data-repair=relink] .repair-run')", 5), "the re-link read again"
        assert relink.locator(".confirm-box").count() == 0, "its question gone with its preview"
        assert len(stub.runs) == 1, f"one run: {stub.runs}"
        tile.locator(".repair-close").click()
    finally:
        stub.close()

    def listing(query):
        name = (query.get("name") or ["offered"])[0]
        return dict(LIST, plan="plan-" + name, details={"from": 0, "to": 1, "listed": False, "new_room": False, "name": name,
                                                         "room_name": "Bath", "type": "radiator_thermostat"})

    stub = RepairStub(page, {"place": "the Cube's list does not list device 0a0101: list it instead", "list": listing})
    try:
        item = open_device_listing(page)
        item.locator(".repair-run").click()
        assert item.locator(".confirm-box").is_visible(), "the listing asks"
        item.locator("input[name=name]").fill("Sofa side")
        item.locator(".repair-device-name-form button[type=submit]").click()
        assert wait_until(page, "!!document.querySelector('.repair-item[data-repair=list] .repair-run')", 5), "the preview read with the name"
        assert item.locator(".confirm-box").count() == 0, "its question gone with its preview"
        item.locator(".repair-run").click()
        item.locator(".confirm-yes").click()
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=list] .repair-result.ok') !== null", 5), "the listing ran"
        assert [q.get("plan") for _, q in stub.runs] == [["plan-Sofa side"]], f"the new preview's plan: {stub.runs}"
    finally:
        stub.close()


# The name a listing into Wohnzimmer offers a radiator thermostat: the
# German "Wohnzimmer Heizkörperthermostat 1" is 34 bytes, past the 32 the
# Cube keeps; the English 32.
WOHNZIMMER = {"en": "Wohnzimmer radiator thermostat 1", "de": "Wohnzimmer Heizkörperthermostat 1"}


def test_listing_name_too_long(page, case):
    """A name offered past the Cube's 32 bytes stays in its field as it
    is, marked (D201): no preview is read with it and nothing runs until
    it is shortened; then the preview is read with the shorter name and
    runs with it. The English name fits and is read at once."""
    unlisted = dict(LIST, details={"from": 0, "to": 1, "listed": False, "new_room": False, "name": "Wohnzimmer radiator thermostat 1",
                                   "room_name": "Wohnzimmer", "type": "radiator_thermostat"})
    stub = RepairStub(page, {"config": "room 1 has no other thermostat to take the configuration from",
                             "place": "the Cube's list does not list device 0a0101: list it instead", "list": unlisted})
    names = []

    def seen(req):
        if req.method == "GET" and "/repair/list" in req.url:
            names.append(parse_qs(urlparse(req.url).query).get("name"))

    page.on("request", seen)
    try:
        offered = WOHNZIMMER[case.lang]
        tile = page.locator(".room").first
        tile.locator(".room-name-btn").click()
        device = tile.locator(".device").first
        device.wait_for(state="visible")
        choose_dots(device, ".repair-open")
        listing = page.locator(".device .repair-box:not(.hidden) .repair-item[data-repair=list]").first
        field = listing.locator("input[name=name]")
        field.wait_for(state="visible")
        assert field.input_value() == offered, "the name offered, as it is"
        hint = listing.locator(".repair-name-long")
        name = offered
        if case.lang == "de":
            assert hint.is_visible() and hint.inner_text() == "länger als 32 Bytes", "the limit, on the field"
            assert field.get_attribute("aria-invalid") == "true", "the field marked"
            box, before = boxes(page, field, hint)  # at one moment: the page may draw between two reads
            assert before["y"] + before["height"] <= box["y"] + 1, f"the limit above the box: {before} over {box}"
            assert listing.locator(".repair-run").count() == 0 and listing.locator(".repair-cost").count() == 0, "nothing to run"
            assert names == [None], f"no preview read with it: {names}"
            assert scroll_width(page) <= case.width, "no horizontal scroll with the limit"
            listing.locator(".repair-device-name-form button[type=submit]").click()
            page.wait_for_timeout(300)
            assert field.evaluate("(el) => el === document.activeElement") and names == [None], "Show what it sends goes back to the field"
            name = "Wohnzimmer Heizkörper 1"
            field.fill(name)
            assert hint.is_hidden() and field.get_attribute("aria-invalid") is None, "the shorter name clears the mark"
            listing.locator(".repair-device-name-form button[type=submit]").click()
        else:
            assert hint.is_hidden() and field.get_attribute("aria-invalid") is None, "a name of 32 bytes fits"
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=list] .repair-run') !== null", 5), "Run… once it fits"
        assert names[-1] == [name], f"the preview read with the name: {names}"
        page.locator(".repair-item[data-repair=list] .repair-run").click()
        page.locator(".repair-item[data-repair=list] .confirm-yes").click()
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=list] .repair-result.ok') !== null", 5), "the listing ran"
        assert stub.runs and stub.runs[0][1] == {"name": [name], "plan": ["plan-list"]}, f"with the name and the plan: {stub.runs}"
    finally:
        page.remove_listener("request", seen)
        stub.close()


def test_cube_repairs(page, case):
    """The Cube's panel has Repair…, in its menu ⋯, with the reset of every
    communication error, free; its run says the device list shows no flag
    any more."""
    stub = RepairStub(page, {"reset": RESETS})
    try:
        show_view(page, "system")
        panel = page.locator(PANEL)
        panel.locator(":scope > summary .cube-head-who").click()
        choose_dots(panel, ".repair-open", own=True)
        item = panel.locator(".repair-item[data-repair=reset]")
        want = cost(page, RESETS)
        assert wait_until(page, "[...document.querySelectorAll(%s)].some((e) => e.textContent === %s)"
                          % (json.dumps(PANEL + " .repair-item[data-repair=reset] .repair-cost"), json.dumps(want)), 5), "the resets cost no radio time"
        named_buttons(page, "the Cube's repairs")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the Cube's repairs"
        item.locator(".repair-run").click()
        item.locator(".confirm-yes").click()
        done = page.evaluate("t('repair.done', {accepted: 3, lines: 3}) + ' ' + t('repair.cleared')")
        assert wait_until(page, "[...document.querySelectorAll('.repair-item[data-repair=reset] .repair-result')].some((e) => e.textContent === %s)"
                          % json.dumps(done), 5), "the outcome"
    finally:
        stub.close()
    show_view(page, "tiles")


def test_unlink_relink_warns_and_asks_twice(page, case):
    """"Unlink all and re-link" warns first, naming its cost and what a
    run that stops halfway leaves; Continue asks once more, a warning too,
    and only its Yes sends the run; Cancel at either step sends nothing. At
    each step the answer that goes on has the focus (AP Dropdowns v1.2,
    Block 4), and an Enter held down on Continue answers nothing."""
    stub = RepairStub(page, {"reset": NONE, "master": NONE, "relink": RELINK, "unlink-relink": UNLINK})
    try:
        tile = page.locator(".room").first
        tile.locator(".tile-head .menu > summary").click()
        tile.locator(".menu-repair").click()
        item = tile.locator(".repair-item[data-repair=unlinkRelink]")
        item.locator(".repair-run").wait_for(state="visible")
        assert focus_in_turn(page, ".room .repair-item[data-repair=unlinkRelink] .repair-run", ".room .repair-item[data-repair=unlinkRelink] .repair-warning .confirm-yes"), \
            "the warning's Continue takes the focus in the drawing that shows it"
        warning = item.locator(".repair-warning")
        assert item.locator(".repair-warning.confirm-warning .confirm-mark").count() == 1, "a warning, with its mark"
        want = page.evaluate("(c) => t('repair.unlinkRelinkWarning', {cost: c})", cost(page, UNLINK))
        assert warning.locator(".confirm-text").inner_text() == want, "the warning names the cost and the risk"
        said = page.evaluate("t('question.kindWarning')")
        name = " ".join(ax_name(page, ".repair-item[data-repair=unlinkRelink] .repair-warning").split())
        assert name == said + " " + want, f"the warning's name is its kind and its text: {name!r}"
        assert not re.match(r"[^\W\d_]+( [^\W\d_]+)? ?:", want), f"the text does not say its kind again, as the word before it does: {want[:40]!r}"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the warning"
        named_buttons(page, "the warning")
        warning.locator(".confirm-no").click()
        assert item.locator(".repair-warning").count() == 0 and not stub.runs, "Cancel sends nothing"
        item.locator(".repair-run").click()
        item.locator(".repair-warning .confirm-yes").click()
        box = item.locator(".confirm-box")
        assert box.locator(".confirm-text").inner_text() == page.evaluate("t('repair.unlinkRelinkConfirm')"), "the second question"
        assert item.locator(".confirm-box.confirm-warning").count() == 1, "a warning too"
        second_yes = "document.activeElement === document.querySelector('.repair-item[data-repair=unlinkRelink] .confirm-box:not(.repair-warning) .confirm-yes')"
        assert wait_until(page, second_yes, 5), "its Yes has the focus"
        box.locator(".confirm-no").click()
        assert not stub.runs and item.locator(".repair-run").is_visible(), "Cancel at the second question sends nothing"
        item.locator(".repair-run").click()
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "Continue has the focus"
        page.keyboard.down("Enter")  # Continue, and held
        assert wait_until(page, second_yes, 5), "the second question, its Yes in focus"
        for _ in range(3):
            page.keyboard.down("Enter")  # the key repeats
        page.keyboard.up("Enter")
        frames(page)
        assert not stub.runs and box.is_visible(), f"the held Enter answers nothing more: {stub.runs}"
        page.keyboard.press("Enter")
        assert wait_until(page, "document.querySelector('.repair-item[data-repair=unlinkRelink] .repair-result.ok') !== null", 5), "it ran"
        assert len(stub.runs) == 1 and stub.runs[0][1].get("plan") == ["plan-unlink"], f"one run with its plan: {stub.runs}"
    finally:
        stub.close()


# Room 2 of greeting.txt, "Büro", and its only thermostat 0a0109,
# "Radiator Büro", which the stub has in room 1, "Wohnzimmer", by the
# Cube and in room 2 by its list: the preview of its configuration says
# so with a code, and its placement's run is stopped by a discard.
DIFFER = dict(repair_nothing("config", "the Cube has device 0a0109 in room 1 and its list in room 2: place or list it first"),
              code="repair_rooms_differ", params={"device": "0a0109", "room": 1, "list_room": 2})
PLACE = dict(RELINK, action="move", plan="plan-place", radiograms=4, steps=[{"what": "link", "device": "0a0109", "room": 2, "lines": ["s:AAAA"]},
                                                                            {"what": "link", "device": "0a0109", "room": 2, "lines": ["s:BBBB"]}])
STOPPED = {"action": "move", "error": "move: stopped at step 1 of 2: engine: command discarded by the cube", "code": "repair_stopped",
           "params": {"step": 1, "steps": 2, "reason": {"code": "command_discarded", "error": "engine: command discarded by the cube"}},
           "steps": [{"what": "link", "lines": 1, "accepted": 0, "discarded": True}], "budget": REPAIR_BUDGET}
SAID = {
    "en": ("the Cube has Radiator Büro in the room Wohnzimmer and its list in the room Büro: "
           "first “Place in its listed room” or “List where the Cube has it”",
           "stopped at step 1 of 2: discarded by the Cube"),
    "de": ("der Cube hat Radiator Büro im Raum Wohnzimmer, seine Liste im Raum Büro: "
           "zuerst „In den gelisteten Raum setzen“ oder „Dort listen, wo der Cube es hat“",
           "bei Schritt 1 von 2 angehalten: vom Cube verworfen"),
}


def test_repair_refusals_in_the_page_language(page, case, watch):
    """Why a repair has nothing to send, and why its run stopped, are said
    in the page's language from their codes (AP ErrorCodes, Block 2): the
    device and the rooms by their names, the repairs by their labels; the
    discard that stopped the run by its own text, its reason; as text."""
    def stopped(route):
        if route.request.method != "POST":
            route.fallback()
            return
        route.fulfill(status=502, content_type="application/json", body=json.dumps(STOPPED))

    watch.expected.append(("plan=plan-place", 502))
    place_run = re.compile(r"/repair/place\?plan=plan-place$")  # the device by its serial (devicePath)
    routed = safe_route(page, place_run, stopped)
    stub = RepairStub(page, {"config": DIFFER, "place": PLACE}, runs=False)
    try:
        tile = page.locator('.room[data-id="2"]')
        tile.locator(".room-name-btn").click()
        device = tile.locator('.device[data-rf="0a0109"]')
        device.wait_for(state="visible")
        choose_dots(device, ".repair-open")
        box = page.locator(".device .repair-box:not(.hidden)").first
        box.wait_for(state="visible")
        none = box.locator(".repair-item[data-repair=config] .repair-none")
        none.wait_for(state="visible")
        assert none.inner_text() == SAID[case.lang][0], f"why there is nothing to send: {none.inner_text()!r}"
        assert none.evaluate("(e) => e.children.length") == 0, "as text"
        place = box.locator(".repair-item[data-repair=place]")
        place.locator(".repair-run").click()
        place.locator(".confirm-yes").click()
        result = place.locator(".repair-result.bad")
        result.wait_for(state="visible")
        assert result.inner_text() == SAID[case.lang][1], f"why the run stopped: {result.inner_text()!r}"
        assert_error_x(page, ".repair-item[data-repair=place] .repair-result.bad", [".repair-item[data-repair=place] .repair-run"])
        close_result(page, ".repair-item[data-repair=place] .repair-result")
    finally:
        stub.close()
        page.unroute(place_run, routed)


def test_menu_of_a_room_without_thermostats(page, case, reads):
    """A room with devices but no RT or WT, a window sensor or eco button
    alone, hides its ⋯ menu; while its master is warned of (a master
    finding, as the server sends it; AP FakeGroup v1.2, Block 7, D50-A)
    the menu shows with Wake up and Repair… alone, and Repair… opens the room's repairs."""
    stub = RepairStub(page, {"master": "room 1's master is a thermostat of the room already"})
    try:
        room_id, thermostats = page.evaluate("""() => {
          const r = state.rooms.find((r) => r.devices.some((d) => !isThermostat(d)));
          return [r.id, r.devices.filter(isThermostat).map((d) => d.rf_address)];
        }""")

        def only_sensors(room):
            room["devices"] = [d for d in room["devices"] if d.get("rf_address") not in thermostats]
            room["mismatches"] = []

        def master(room):
            only_sensors(room)
            room["mismatches"] = [{"finding": "master", "device": "0a0101", "room": room["id"], "reason": "no_device", "since": "2026-12-10T08:00:00Z"}]

        tile = page.locator(".room[data-id='%d']" % room_id)
        menu = tile.locator(".tile-head .menu", has=page.locator(".menu-repair"))
        reads.change(ROOMS, change_room(room_id, only_sensors))
        page.evaluate("loadRooms()")
        menu.wait_for(state="hidden")  # without a master finding the menu stays hidden
        reads.clear(ROOMS)
        reads.change(ROOMS, change_room(room_id, master))
        page.evaluate("loadRooms()")
        menu.wait_for(state="visible")
        menu.locator("summary").click()
        for hidden in ("menu-boost", "menu-lock", "menu-unlock", "menu-delete"):
            assert menu.locator("." + hidden).is_hidden(), hidden + " stays hidden in a room without RT or WT"
        assert menu.locator(".menu-wakeup").is_visible(), "Wake up is shown (D52-B)"
        repair = menu.locator(".menu-repair")
        assert repair.is_visible(), "Repair… is shown"
        repair.click()
        tile.locator(".repair-box:not(.hidden)").wait_for(state="visible")
    finally:
        reads.clear(ROOMS)
        stub.close()
