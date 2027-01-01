# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Pairing and removal: in System settings → Cubes a device is paired, named
(the form offers "<room> <type> <n>" for the room chosen, D200-A, one
too long for the Cube marked and not sent until shortened, D201),
put into a room with the room's state and settings, which the form's
outcome names, and removed from the Cube again in the room's Devices tab; a device paired while the page was not
looking is put into a room from Devices without a room, where it takes
the room's setpoint, and another removed from there. The fake Cube's device joins two seconds after n:
(run.sh, -pair) and again after it was removed, so every case pairs it;
each test stops pairing and removes the device again at its end, as the
four cases share the server. The fake Cube's lines are the Go tests'
(internal/server); here the server's log says what was sent.
"New room…" of the put form and of a device's move form makes the room
with the device (AP NewRoom, Block 2): the request names it by room_name,
and a Cube with no rooms offers it at once. A test that made a room puts
the fake Cube back after itself, as nothing removes a room."""
import json
import os
import urllib.error
import urllib.request

import pytest

from conftest import CONTROL, api_open, reset_cube, writes_shown
from helpers import (ROOMS, answered, boxes, choose_dots, cleanup, config_tab, dots_button, first_thermostat_room, frames, has_focus, head_problem_icons, in_tile, named_buttons, question_box,
                     reads_of, safe_route, scaled_ms, scroll_width, sent_requests, settled, show_view, stub_me, unlisted_row, wait_rooms, wait_until)

URL = os.environ.get("UI_TEST_URL", "http://127.0.0.1:8119/").rstrip("/")
TOKEN = os.environ.get("UI_TEST_TOKEN", "")
SERVE_LOG = os.environ.get("UI_TEST_SERVE_LOG", "")
CUBE = "/api/v1/cubes/KEQ0000100"
DEV = "0abcde"
PANEL = ".cube-panel[data-serial='KEQ0000100']"
ENDED = {"en": "Pairing ended; 1 device joined.", "de": "Anlernen beendet; 1 Gerät hat sich gemeldet."}
LEFT = {"en": "s left", "de": "noch"}
RANGE = {"en": "only 1 to 255", "de": "nur 1 bis 255"}
# The name offered for the fake's radiator thermostat (D200-A): the
# room's name, the type in the page's language, the lowest free n. The
# German "Wohnzimmer Heizkörperthermostat 1" is 34 bytes, past the 32 the
# Cube keeps: it is offered as it is, marked, and not sent until it is
# shortened (D201), to SHORT; the English is 32.
OFFERED = {"en": {1: "Wohnzimmer radiator thermostat 1", 3: "Küche radiator thermostat 1"},
           "de": {1: "Wohnzimmer Heizkörperthermostat 1", 3: "Küche Heizkörperthermostat 1"}}
TOO_LONG = {"en": False, "de": True}
LONG = {"en": "longer than 32 bytes", "de": "länger als 32 Bytes"}
SHORT = "Wohnzimmer Heizkörper 1"
# A new room's name, short enough that the device name offered in it fits in
# both languages, and the type's word in that name.
NEW_ROOM = "Büro"
THERMOSTAT = {"en": "radiator thermostat", "de": "Heizkörperthermostat"}
IN_NEW_ROOM = "state.rooms.some((r) => r.name === " + json.dumps(NEW_ROOM) + " && r.devices.some((d) => d.rf_address === %s))"
IN_ROOM = "state.rooms.some((r) => r.id === %d && r.devices.some((d) => d.rf_address === '" + DEV + "'))"
# A device's mode and setpoint in a room of the page, null for none.
SHOWS = "(((state.rooms.find((r) => r.id === %d) || {devices: []}).devices.find((d) => d.rf_address === %s) || {}).state || null)"
GONE = "!state.rooms.some((r) => r.devices.some((d) => d.rf_address === '" + DEV + "')) && !state.unlisted.some((d) => d.rf_address === '" + DEV + "')"


def api(method, path, body=None):
    """The API with the suite's token; the status and the answer, within
    a minute, scaled (api_open): a removal and a read of the Cube wait for
    the Cube."""
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(URL + path, data=data, method=method,
                                 headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"})
    try:
        with api_open(req, 60) as resp:
            return resp.status, json.loads(resp.read() or b"null")
    except urllib.error.HTTPError as e:
        return e.code, None


def settle():
    """No pairing running and the fake's device not on the server."""
    api("DELETE", CUBE + "/pairing")
    if api("GET", CUBE + "/devices/" + DEV)[0] == 200:
        assert api("DELETE", CUBE + "/devices/" + DEV)[0] == 200, "the paired device removed"
        # what the server read of it, its room among it, goes with the Cube read again (serve -poll 0)
        assert api("POST", CUBE + "/refresh", {})[0] == 200, "the Cube read again"


@pytest.fixture
def clean():
    settle()
    yield
    settle()


@pytest.fixture
def rooms_as_recorded():
    """The fake Cube's recorded rooms again after a test that made one,
    for the cases that follow (known_cube resets once a file). Without
    the fake Cube's control or the token nothing could put them back, and
    the test is skipped."""
    if not (CONTROL and TOKEN):
        pytest.skip("no control of the fake Cube (UI_TEST_CONTROL_URL): the room made would stay")
    yield
    cleanup(writes_shown, reset_cube)


def serve_log():
    """What the server logged so far, empty without UI_TEST_SERVE_LOG."""
    if not SERVE_LOG:
        return ""
    with open(SERVE_LOG, encoding="utf-8", errors="replace") as f:
        return f.read()


def reconnected(start):
    """For a failure's message: the server's `cube reconnecting` lines
    after start, a length of its log. A reconnect reads the fake Cube's
    greeting again, and the server drops what the greeting does not
    carry."""
    lines = [line for line in serve_log()[start:].splitlines() if "cube reconnecting" in line]
    return "; the server reconnected meanwhile: " + " | ".join(lines) if lines else ""


def pair_by_api(page):
    """Pairing through the API until the fake's device is on the server,
    then stopped: a device that joined while the page was not looking
    (page waits between the looks)."""
    assert api("POST", CUBE + "/pairing", {"seconds": 30})[0] == 200, "pairing started"
    settled(page, lambda: api("GET", CUBE + "/devices/" + DEV)[0], lambda status: status == 200, 10)
    assert api("DELETE", CUBE + "/pairing")[0] == 200, "pairing stopped"
    assert api("GET", CUBE + "/devices/" + DEV)[0] == 200, "the device joined"


def first_room(page):
    return page.evaluate("(() => { const r = state.rooms[0]; return { id: r.id, name: r.name, n: r.devices.length }; })()")


def name_in(page, room):
    """The name the device has in a room of the page."""
    return page.evaluate("((state.rooms.find((r) => r.id === %d) || {devices: []}).devices.find((d) => d.rf_address === '%s') || {}).name"
                         % (room, DEV))


def check_name_mark(page, case, form, long, submit=False):
    """The form's name field marked as too long for the Cube (D201), as
    the pairing time's field is out of range: the box red, the limit in
    amber before it, above the box on its own line, the field's
    description; or neither. With submit, a too long name puts nothing
    into a room: the submit goes back to the field."""
    name, hint = form.locator("input[name=name]"), form.locator(".pair-name-long")
    if not long:
        assert hint.is_hidden() and name.get_attribute("aria-invalid") is None, "a name that fits is not marked"
        return
    assert hint.is_visible() and hint.inner_text() == LONG[case.lang], "the limit, before the box"
    assert name.get_attribute("aria-invalid") == "true", "the field marked"
    assert name.get_attribute("aria-describedby") == hint.get_attribute("id"), "the limit is the field's description"
    assert hint.evaluate("(el) => getComputedStyle(el).color") == colour_of(page, "--warn"), "the limit in amber"
    assert name.evaluate("(el) => getComputedStyle(el).borderTopColor") == colour_of(page, "--bad"), "the box in red"
    box, before = boxes(page, name, hint)  # at one moment: the page may draw between two reads
    assert before["y"] + before["height"] <= box["y"] + 1, f"the limit above the box: {before} over {box}"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the limit"
    if not submit:
        return
    form.locator("button[type=submit]").click()
    page.wait_for_timeout(500)
    assert name.evaluate("(el) => el === document.activeElement"), "the submit goes back to the field"
    assert (api("GET", CUBE + "/devices/" + DEV)[1] or {}).get("room_id") == 0, "the device put into no room"


def allow_read_of_the_removed(watch):
    """A row reads its device's detail again whenever its entry changes
    (useDetail of src/rooms/Devices.tsx), so a read between the server's
    removal and the page dropping the row is answered 404: the page takes it."""
    watch.expected.append((CUBE + "/devices/TEQ0000001", 404))


def test_pair_put_into_a_room_and_remove(page, case, pairing_clean, watch):
    room = first_room(page)
    before = serve_log()
    show_view(page, "system")
    panel = page.locator(PANEL)
    panel.locator(":scope > summary .cube-head-who").click()
    pairing = panel.locator(".cube-pairing")
    # The countdown lasts the run's 5 s and "Pairing ended" its reading time,
    # both of which a slow host spends elsewhere: what each said is kept.
    page.evaluate("""(p) => {
      const panel = document.querySelector(p);
      window.__pairSaid = [];
      new MutationObserver(() => {
        for (const sel of [".pairing-countdown", ".pairing-msg"]) {
          const text = panel.querySelector(sel)?.textContent;
          if (text && !window.__pairSaid.includes(text)) window.__pairSaid.push(text);
        }
      }).observe(panel, { subtree: true, childList: true, characterData: true });
    }""", PANEL)
    choose_dots(panel, ".pair-open", own=True)
    pairing.locator("input[name=seconds]").fill("5")
    pairing.locator(".pairing-form button[type=submit]").click()
    counted = "window.__pairSaid.some((s) => s.includes(%s))" % json.dumps(LEFT[case.lang])
    assert wait_until(page, counted, 5), "the countdown"
    row = pairing.locator(".pair-device[data-rf='%s']" % DEV)
    row.wait_for(timeout=scaled_ms(10))
    assert "TEQ0000001" in row.inner_text(), "the device's serial"
    named_buttons(page, "the pairing")
    assert scroll_width(page) <= case.width, "no horizontal scroll with the joined device"
    form = row.locator("form")
    name = form.locator("input[name=name]")
    assert room["id"] == 1 and form.locator("select[name=room]").input_value() == "1", "the first room chosen, Wohnzimmer"
    assert name.input_value() == OFFERED[case.lang][1], "the name offered for the room, as it is"
    check_name_mark(page, case, form, TOO_LONG[case.lang])
    form.locator("select[name=room]").select_option("3")
    assert name.input_value() == OFFERED[case.lang][3], "the name offered follows the room"
    check_name_mark(page, case, form, False)
    name.fill("Pair test")
    form.locator("select[name=room]").select_option(str(room["id"]))
    assert name.input_value() == "Pair test", "a name typed stays when the room changes"
    assert form.locator("input[name=copy]").is_checked(), "the copy is on by default"
    with page.expect_response(lambda r: r.request.method == "PUT" and CUBE + "/devices/" in r.url, timeout=scaled_ms(60)) as put:
        form.locator("button[type=submit]").click()
    answer = put.value.json()
    assert "copied" in answer, f"the PUT's answer: {answer}{reconnected(len(before))}"
    copied = answer["copied"]
    assert wait_until(page, IN_ROOM % room["id"], 30), "the device is in the room" + reconnected(len(before))
    done = "(() => { const r = document.querySelector(\"%s .pair-device[data-rf='%s']\"); return !!r && !r.querySelector('form'); })()" % (PANEL, DEV)
    assert wait_until(page, done, 30), "the row says how it went once the copy is done" + reconnected(len(before))
    outcome = row.locator(".pair-result").inner_text()
    assert room["name"] in outcome, "the outcome names the room" + reconnected(len(before))
    # The state the copy's 0x40 carried, the room's from before (AP
    # RoomMajority, Block 2), worded as the form words it, and what of the
    # week programme was sent: none where the device's already was the
    # room's, the days that differed, or all seven (AP CopiedDays).
    said = page.evaluate("""(c) => {
      const s = c.state, temp = s.setpoint === undefined ? "" : fmtNum(s.setpoint, 1) + " °C";
      const state = s.mode === "manual" ? t("put.stateManual", { temp }) : s.mode === "vacation" ? t("put.stateVacation", { temp, until: fmtUntil(s.until) })
        : s.setpoint === undefined ? t("put.stateAuto") : t("put.stateAutoTemp", { temp });
      const head = c.state_from === "default" ? t(c.mode_not_set ? "put.modeNotSetDefault" : "put.stateDefault")
        : t(c.mode_not_set ? (c.room_mode ? "put.roomMode" : "put.modeNotSet") : "put.state", { state });
      const days = c.days === 0 ? t("put.copiedNone") : c.days === 7 ? t("put.copiedAll") : tn("put.copiedDays", c.days);
      return [head, days];
    }""", copied)
    assert "state" in copied and copied.get("state_from") == "room" and not copied.get("config_skipped"), f"the copy's answer: {copied}{reconnected(len(before))}"
    assert said[0] in outcome and said[1] in outcome, f"the outcome names the state and the days: {outcome!r}, want {said}{reconnected(len(before))}"
    assert wait_until(page, "window.__pairSaid.includes(%s)" % json.dumps(ENDED[case.lang]), 15), \
        f"the end of pairing said: {page.evaluate('window.__pairSaid')}"
    assert pairing.locator(".pairing-running").is_hidden(), "the run is over"
    dots_button(panel, own=True).click()
    assert panel.locator(".pair-open").is_enabled(), "Pair a device again, in ⋯"
    page.keyboard.press("Escape")
    if SERVE_LOG:
        new = serve_log()[len(before):]
        assert "device paired" in new and "settings copied" in new and "device=0abcde" in new, "the server paired, put and copied" + reconnected(len(before))

    show_view(page, "tiles")
    tile = page.locator(".room[data-id='%d']" % room["id"])
    tile.locator(".tile-cog").click()
    tile.locator(".config-tabs [data-tab=devices]").click()
    dev = tile.locator(".cfg-device", has_text="Pair test")
    choose_dots(dev, ".remove-device")
    answered(page)  # what the menu read of the device as it opened: 404 once the device is gone
    allow_read_of_the_removed(watch)
    dev.locator(".confirm-box .confirm-yes").click()
    assert wait_until(page, GONE, 15), "the device is gone" + reconnected(len(before))
    assert page.evaluate("state.rooms.find((r) => r.id === %d).devices.length" % room["id"]) == room["n"], \
        "the room as before" + reconnected(len(before))
    assert tile.locator(".config-body").is_visible(), "the configuration stays open"
    if SERVE_LOG:
        assert "device removed" in serve_log()[len(before):], "the server removed it" + reconnected(len(before))
    assert scroll_width(page) <= case.width, "no horizontal scroll in the Devices tab"
    tile.locator(".config-tabs .close").click()


def test_put_into_a_room_from_devices_without_a_room(page, case, pairing_clean):
    pair_by_api(page)
    page.reload()
    wait_rooms(page)
    room = first_room(page)
    before = serve_log()
    row = page.locator(".unlisted .device[data-rf='%s']" % DEV)
    assert row.is_visible(), "the device among the devices without a room"
    named_buttons(page, "the devices without a room")
    choose_dots(row, ".remove-device")
    assert row.locator(".confirm-box").is_visible(), "Remove asks, under ⋯"
    row.locator(".confirm-box .confirm-no").click()
    assert row.locator(".confirm-box").count() == 0 and has_focus(page, ".unlisted .device[data-rf='%s'] details.dots > summary" % DEV, 3), \
        "Cancel takes the question back, the focus on ⋯"
    choose_dots(row, ".put-open")
    form = row.locator("form.pair-device-form")
    form.locator("select[name=room]").select_option(str(room["id"]))
    name = form.locator("input[name=name]")
    assert name.input_value() == OFFERED[case.lang][room["id"]], "the name offered for the room, as it is"
    form.locator(".pair-copy .switch").click()
    assert not form.locator("input[name=copy]").is_checked(), "the copy switched off"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the form"
    check_name_mark(page, case, form, TOO_LONG[case.lang], submit=True)
    want = OFFERED[case.lang][room["id"]]
    if TOO_LONG[case.lang]:
        name.fill(SHORT)
        check_name_mark(page, case, form, False)
        want = SHORT
    form.locator("button[type=submit]").click()
    assert wait_until(page, IN_ROOM % room["id"], 20), "the device is in the room"
    assert name_in(page, room["id"]) == want, "under the name offered, or the one shortened"
    assert page.locator(".unlisted .device[data-rf='%s']" % DEV).count() == 0, "no longer without a room"
    if SERVE_LOG:
        new = serve_log()[len(before):]
        assert "settings copied" not in new, "nothing copied with the switch off"
    takes_the_rooms_setpoint(page, room["id"], before)


def takes_the_rooms_setpoint(page, room, before):
    """A room setpoint reaches the device put into the room, which the
    Cube's room command reaches once the set group radiogram (0x22) named
    the room in its C line, as the fake Cube takes it (AP FakeGroup,
    Block 3). The room's state, its other thermostat's, is put back. The
    UI run's server has no poll (serve -poll 0), so after each write the
    test asks for the read that shows it (POST …/refresh, docs/ui-
    testing.md, section 1)."""
    other = page.evaluate("(state.rooms.find((r) => r.id === %d).devices.find((d) => d.rf_address !== '%s' && d.state) || {}).rf_address"
                          % (room, DEV))
    assert other, "another thermostat in the room, whose state is put back"
    was = page.evaluate(SHOWS % (room, json.dumps(other)))
    temp = 22.5 if was.get("setpoint") != 22.5 else 23.0
    try:
        status, answer = api("PUT", CUBE + "/rooms/%d/setpoint" % room, {"mode": "manual", "temp": temp})
        assert status == 200, f"the room's setpoint: {status} {answer}"
        # without its poll (serve -poll 0) the server reads a device's state at a connect alone: the test asks for it
        assert api("POST", CUBE + "/refresh", {})[0] == 200, "the Cube read again"
        shows ="(() => { const s = %s; return !!s && s.mode === 'manual' && s.setpoint === %s; })()" % (SHOWS % (room, json.dumps(DEV)), temp)
        assert wait_until(page, shows, 30), \
            f"the room's manual {temp} °C reached the device: {page.evaluate(SHOWS % (room, json.dumps(DEV)))}{reconnected(len(before))}"
    finally:
        back = {"mode": was["mode"] if was.get("mode") in ("auto", "manual") else "auto", "temp": was["setpoint"]}
        status, answer = api("PUT", CUBE + "/rooms/%d/setpoint" % room, back)
        assert status == 200, f"the room's state put back: {status} {answer}"
        assert api("POST", CUBE + "/refresh", {})[0] == 200, "the Cube read again"
    shows = "(() => { const s = %s; return !!s && s.mode === %s && s.setpoint === %s; })()" % (SHOWS % (room, json.dumps(other)), json.dumps(back["mode"]), back["temp"])
    assert wait_until(page, shows, 30), f"the room's state back at {back}: {page.evaluate(SHOWS % (room, json.dumps(other)))}"


def test_remove_from_devices_without_a_room(page, case, pairing_clean, watch):
    pair_by_api(page)
    page.reload()
    wait_rooms(page)
    row = page.locator(".unlisted .device[data-rf='%s']" % DEV)
    choose_dots(row, ".remove-device")
    answered(page)  # what the menu read of the device as it opened: 404 once the device is gone
    allow_read_of_the_removed(watch)
    row.locator(".confirm-box .confirm-yes").click()
    assert wait_until(page, GONE, 15), "the device is gone"
    assert api("GET", CUBE + "/devices/" + DEV)[0] == 404, "the server forgot it"
    assert page.locator(".unlisted").is_hidden(), "no devices without a room left"


def test_the_card_asks_of_a_joined_device_once_the_cube_lists_it(page, case, pairing_clean):
    """The server says `paired` before it has read the device's
    configuration, and answers a read of the device 404 until then: the
    card reads it, and asks its questions, once the Cube's device list
    names it; the form is there meanwhile. The list is held back here, and
    the device answered 404 as long."""
    held, lists, asked = [True], [], []
    life = {"state": "provisional", "uuid": "00000000-0000-8000-8000-0000000000aa", "life": 2, "provisional": True,
            "revivable": {"life": 1, "name": "Radiator Büro", "ended_at": "2026-12-01T10:00:00Z"}}

    def listing(route):
        res = route.fetch()
        body = res.json()
        if held[0]:
            lists.append(1)
            body = [d for d in body if d["rf_address"] != DEV]
        route.fulfill(response=res, json=body)

    def device(route):
        if route.request.method != "GET":
            route.fallback()
            return
        asked.append(held[0])
        if held[0]:
            route.fulfill(status=404, content_type="application/json", body="{}")
            return
        res = route.fetch()
        route.fulfill(response=res, json=dict(res.json(), life=life))

    devices, one = "**%s/devices?devices=real" % CUBE, "**%s/devices/TEQ0000001" % CUBE
    routed_list = safe_route(page, devices, listing)
    routed_device = safe_route(page, one, device)
    try:
        show_view(page, "system")
        panel = page.locator(PANEL)
        panel.locator(":scope > summary .cube-head-who").click()
        pairing = panel.locator(".cube-pairing")
        choose_dots(panel, ".pair-open", own=True)
        pairing.locator("input[name=seconds]").fill("5")
        pairing.locator(".pairing-form button[type=submit]").click()
        row = pairing.locator(".pair-device[data-rf='%s']" % DEV)
        row.wait_for(timeout=scaled_ms(10))
        seen = len(lists)
        settled(page, lambda: len(lists), lambda n: n >= seen + 3, 15)
        assert asked == [], f"the device not asked for before the Cube lists it: {asked}"
        assert row.locator(".life-before").count() == 0, "no question yet"
        assert row.locator("form select[name=room]").is_enabled() and row.locator("form button[type=submit]").is_enabled(), "the form is usable"
        held[0] = False
        row.locator(".life-before").wait_for(timeout=scaled_ms(10))
        assert asked == [False], f"asked once, after: {asked}"
    finally:
        page.unroute(devices, routed_list)
        page.unroute(one, routed_device)


def test_pairing_without_the_capability_cubes(page, case):
    """A role with pair but without cubes, the default manager's, as
    login.js marks it on the body: the Cube's panel holds the pairing
    alone; without pair either, System settings → Cubes is gone."""
    stub_me(page, ["read", "preferences", "pair"])
    try:
        assert wait_until(page, "document.body.classList.contains('no-cubes') && !document.body.classList.contains('no-pair')", 5), "pair without cubes"
        show_view(page, "system")
        panel = page.locator(PANEL)
        assert panel.is_visible(), "the Cube's panel with pair alone"
        panel.locator(":scope > summary .cube-head-who").click()
        dots_button(panel, own=True).click()
        assert panel.locator(".pair-open").is_visible(), "Pair a device, in ⋯"
        assert panel.locator(".menu-items > button").count() == 1, "alone there"
        page.keyboard.press("Escape")
        assert panel.locator("form.cube-form").is_hidden(), "not the Cube's settings"
        assert page.locator(".cube-found-list").count() == 0 or page.locator(".cube-found-list").is_hidden(), "not the found Cubes"
        page.evaluate("document.body.classList.add('no-pair')")
        assert page.locator("#system .cubes-settings").is_hidden(), "no System settings → Cubes without either"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    show_view(page, "tiles")


def new_room_field(form):
    """"New room…" chosen in form's room select, which keeps the focus:
    the name field it shows is the next control."""
    # a move's form has a second select with "new", the device's life
    select = form.locator("select:has(option[value=new]):not([name=life])")
    select.focus()
    select.select_option("new")
    field = form.locator("input[name=room_name]")
    field.wait_for(state="visible")
    frames(form.page)
    assert select.evaluate("(e) => e === document.activeElement"), "the focus stays on the select"
    form.page.keyboard.press("Tab")
    assert field.evaluate("(e) => e === document.activeElement"), "the name field is the next control"
    return field


def test_put_into_a_new_room(page, case, rooms_as_recorded, clean):
    pair_by_api(page)
    page.reload()
    wait_rooms(page)
    written = sent_requests(page, "PUT", "**/devices/**")
    row = page.locator(".unlisted .device[data-rf='%s']" % DEV)
    choose_dots(row, ".put-open")
    form = row.locator("form.pair-device-form")
    field = new_room_field(form)
    send = form.locator("button[type=submit]")
    assert send.is_disabled(), "held while the new room has no name"
    assert form.locator("input[name=copy]").count() == 0, "nothing to copy into a new room"
    field.fill("ü" * 17)
    assert form.locator(".room-name-long").inner_text() == LONG[case.lang] and send.is_disabled(), "a name of 34 bytes is marked and held"
    field.fill(NEW_ROOM)
    offered = "%s %s 1" % (NEW_ROOM, THERMOSTAT[case.lang])
    assert form.locator("input[name=name]").input_value() == offered, "the device's name offered follows the new room's"
    assert send.is_enabled() and scroll_width(page) <= case.width, "Send on, no horizontal scroll"
    with page.expect_response(lambda r: r.request.method == "PUT" and CUBE + "/devices/" in r.url, timeout=scaled_ms(60)) as put:
        send.click()
    assert put.value.status == 200, f"the PUT: {put.value.status} {put.value.text()}"
    assert [r.post_data_json for r in written] == [{"room_name": NEW_ROOM, "name": offered}], "the room by its name, no room_id, no copy"
    assert wait_until(page, IN_NEW_ROOM % json.dumps(DEV), 20), "the device is in the new room"
    said = page.evaluate("(a) => t('put.done', a)", {"device": offered, "room": NEW_ROOM})
    assert wait_until(page, "document.body.textContent.includes(%s)" % json.dumps(said), 10), "the outcome names the new room"


def test_a_cube_with_no_rooms_offers_a_new_one(page, case):
    """With no room to choose, the put form shows the new room's name at
    once; nothing is sent."""
    written = sent_requests(page, "PUT", "**/devices/**")
    reads_of(page).change(ROOMS, lambda rooms: [])
    row = unlisted_row(page)
    assert wait_until(page, "state.rooms.length === 0", 10), "a Cube with no rooms"
    choose_dots(row, ".put-open")
    form = row.locator("form.pair-device-form")
    field = form.locator("input[name=room_name]")
    field.wait_for(state="visible")
    assert form.locator("select[name=room] option").count() == 1, "the new room alone to choose"
    send = form.locator("button[type=submit]")
    assert send.is_disabled(), "held until the room has a name"
    field.fill(NEW_ROOM)
    assert send.is_enabled(), "Send on with a name"
    assert form.locator("input[name=name]").input_value() == "%s %s 1" % (NEW_ROOM, THERMOSTAT[case.lang]), "the device's name offered"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    frames(page)
    assert written == [], "nothing sent"


def test_move_into_a_new_room(page, case, rooms_as_recorded):
    """A device's move form offers a new room: Send is held while it has
    no name, Reset takes the choice and the name back, the question names
    the room, the request names it by room_name, the device is shown in it,
    and no change is left of the form it was sent from."""
    room = first_thermostat_room(page)
    rf = page.evaluate("(id) => state.rooms.find((r) => r.id === id).devices[0].rf_address", room["id"])
    written = sent_requests(page, "PUT", "**/devices/**")
    config_tab(page.locator(in_tile(room)), "devices")
    form = page.locator(in_tile(room, ".config-body .cfg-device")).first
    field = new_room_field(form)
    send = form.locator("button[type=submit]")
    assert send.is_disabled(), "held while the new room has no name"
    field.fill("ü" * 17)
    assert send.is_disabled() and form.locator(".room-name-long").is_visible(), "a name of 34 bytes is marked and held"
    field.fill(NEW_ROOM)
    select = form.locator("select[name=room_id]")
    form.locator(".form-reset").click()
    ok, got = settled(page, select.input_value, lambda v: v == str(room["id"]))
    assert ok and field.count() == 0, f"Reset takes the new room back: {got}"
    field = new_room_field(form)
    assert field.input_value() == "" and send.is_disabled(), "and the name typed with it"
    field.fill(NEW_ROOM)
    assert wait_until(page, "MassimoParts.leaving.changes()", 5), "the form listed as changed"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the field"
    send.click()
    question = question_box(page)
    question.wait_for(state="visible")
    assert NEW_ROOM in question.inner_text(), "the question names the new room"
    assert written == [], "a move is asked first"
    with page.expect_response(lambda r: r.request.method == "PUT" and CUBE + "/devices/" in r.url, timeout=scaled_ms(60)) as put:
        question.locator(".confirm-yes").click()
    assert put.value.status == 200, f"the PUT: {put.value.status} {put.value.text()}"
    assert [r.post_data_json for r in written] == [{"room_name": NEW_ROOM}], "the room by its name alone, no room_id"
    assert wait_until(page, IN_NEW_ROOM % json.dumps(rf), 20), "the new room among the rooms, the device in it"
    new = put.value.json()["room_id"]
    tile = page.locator(".room[data-id='%d']" % new)
    tile.wait_for(state="visible", timeout=scaled_ms(10))
    moved = page.evaluate("(a) => t('cfg.devMovedNew', a)", {"name": "", "room": NEW_ROOM}).strip()
    assert wait_until(page, "document.querySelector(%s).textContent.includes(%s)" % (json.dumps(in_tile(room)), json.dumps(moved)), 10), \
        "the result names the new room"
    assert wait_until(page, "!MassimoParts.leaving.changes()", 10), "no change left of the form it was sent from"
    icons = head_problem_icons(page.locator(in_tile(room)))
    assert not any("#icon-disk" in i for i in icons), f"no disk in the room it left: {icons}"


def test_move_into_a_new_room_with_a_new_life(page, case, rooms_as_recorded):
    """A move into a new room offers the device's new life too: the question
    says both, and that the history stays with the room it leaves."""
    room = first_thermostat_room(page)
    written = sent_requests(page, "PUT", "**/devices/**")
    config_tab(page.locator(in_tile(room)), "devices")
    form = page.locator(in_tile(room, ".config-body .cfg-device")).first
    new_room_field(form).fill(NEW_ROOM)
    form.locator("select[name=life]").select_option("new")
    form.locator("button[type=submit]").click()
    question = question_box(page)
    question.wait_for(state="visible")
    asked = page.evaluate("(a) => t('cfg.moveNewConfirmNew', a)", {"device": "\x01", "room": NEW_ROOM})
    for part in asked.split("\x01"):
        assert part.strip() in question.inner_text(), f"the question of a new room and a new life: {question.inner_text()}"
    question.locator(".confirm-no").click()
    question.wait_for(state="hidden")
    assert written == [], "nothing sent"
    form.locator(".form-reset").click()


def colour_of(page, var):
    """The colour a CSS variable holds, as getComputedStyle gives it."""
    return page.evaluate("""(v) => {
        const probe = document.createElement("span");
        probe.style.color = "var(" + v + ")";
        document.body.append(probe);
        const c = getComputedStyle(probe).color;
        probe.remove();
        return c;
    }""", var)


def test_pairing_time_at_most_255(page, case, pairing_clean):
    """The pairing time is 1 to 255 seconds, 255 the longest a Cube keeps
    the mode: a time out of range outlines the field in red and shows the
    range in amber before it as it is typed, without the browser's bubble;
    Start then starts nothing and goes back to the field; a time in range
    clears both."""
    show_view(page, "system")
    panel = page.locator(PANEL)
    panel.locator(":scope > summary .cube-head-who").click()
    pairing = panel.locator(".cube-pairing")
    choose_dots(panel, ".pair-open", own=True)
    secs = pairing.locator("input[name=seconds]")
    hint = pairing.locator(".pairing-range")
    assert secs.get_attribute("max") == "255", "the field's limit"
    assert pairing.locator(".pairing-form").evaluate("(f) => f.noValidate"), "not the browser's bubble"
    assert hint.is_hidden() and secs.get_attribute("aria-invalid") is None, "60 is in range"
    secs.fill("660")
    assert hint.is_visible() and hint.inner_text() == RANGE[case.lang], "the range, as it is typed"
    assert secs.get_attribute("aria-invalid") == "true", "the field marked"
    assert secs.get_attribute("aria-describedby") == hint.get_attribute("id"), "the range is the field's description"
    assert hint.evaluate("(el) => getComputedStyle(el).color") == colour_of(page, "--warn"), "the range in amber"
    assert secs.evaluate("(el) => getComputedStyle(el).borderTopColor") == colour_of(page, "--bad"), "the box in red"
    box, before = boxes(page, secs, hint)  # at one moment: the page may draw between two reads
    assert before["x"] + before["width"] <= box["x"] + 1, "the range before the box"
    assert before["y"] < box["y"] + box["height"] and box["y"] < before["y"] + before["height"], "on the box's line"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the range"
    pairing.locator(".pairing-form button[type=submit]").click()
    page.wait_for_timeout(500)
    assert secs.evaluate("(el) => el === document.activeElement"), "Start goes back to the field"
    assert pairing.locator(".pairing-running").is_hidden(), "no countdown"
    assert api("GET", CUBE + "/pairing")[1]["active"] is False, "no pairing started"
    secs.fill("")
    assert hint.is_visible() and secs.get_attribute("aria-invalid") == "true", "an empty field marked"
    secs.fill("255")
    assert hint.is_hidden(), "255 hides the range"
    assert secs.get_attribute("aria-invalid") is None and secs.get_attribute("aria-describedby") is None, "255 clears the mark"
    show_view(page, "tiles")
