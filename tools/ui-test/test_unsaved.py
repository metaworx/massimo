# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Cube settings keep what is typed until it is saved or reset, and say
where it is unsaved (AP UnsavedMarks, Block 1): Save plain and off while
nothing is changed, primary once something is, with the warning mark
before its text once the focus has left the form or a minute has passed,
turning while it saves, with the check for a while after a save and the
cross after a failed one, whether the server was not reached or refused
the value; Reset beside it. While a Cube's settings are unsaved, the
Cube's problem lists, in its panel's head and in the header, show the
disk, amber, red after a failed save, and a click on it opens the form
with the focus in it. What is typed goes with the page from System
settings to Cube settings and back, and is forgotten when the Cube is no
longer served.

A room's configuration (Block 4): each tab is a form of its own, kept
when the tab or the configuration closes, its disk in the tile's pill
naming the tab, which a click opens from any page; Cancel resets and
closes.

Leaving the page (Block 3): while a form has changes, also one still
being typed in, an attempt to close or reload the page asks with the
browser's prompt; staying, the page's dialog lists the forms, each
opening its form, and the form is unsaved; leaving drops the draft. Sign
out asks with the same dialog; moving inside the page asks nothing.
Playwright answers the browser's prompt (page.on("dialog")): dismissed,
the page stays, as a user's Stay; page.close(run_before_unload=True)
asks it without waiting for a navigation.

The page runs under Playwright's clock (the marker clock), which the
tests move on for the minute and for the check's five seconds. No PUT
reaches the server: each is held, answered or refused by a route, so the
store and the fake Cube keep their settings."""
import json
import re
import time

import pytest

from conftest import URL, api_call
from helpers import (safe_route, CLOCK, CUBES, OPERATOR_PASSWORD, answered, look_at_cube, describe_event, focus_in_turn, found_only, held_poll,
                     held_stream, frames, held_timers, hold, settled, open_cube_panel, open_personal_page, show_view, sign_out, unhold, wait_held, wait_until,
                     sign_in, expire, expert, LEAVING_DIALOG, config_tab, first_thermostat_room, in_tile, save_state, wait_save, own_page,
                     open_vwt, vwt_room, plan_of, boxes, css_colour)

pytestmark = pytest.mark.clock

PANEL = "#cubes-list .cube-panel[data-serial='KEQ0000100']"
PAGE_PANEL = "#cube-page-body .cube-panel[data-serial='KEQ0000100']"
CUBE_PATH = "**/api/v1/cubes/KEQ0000100"
UNSAVED = {"en": "Cube settings: not saved", "de": "Cube-Einstellungen: nicht gespeichert"}
FAILED = {"en": "Cube settings: saving failed", "de": "Cube-Einstellungen: Speichern fehlgeschlagen"}
REFUSED = "address: not a host:port"


def leave(page):
    """The focus taken out of the form, by a click beside it in the
    panel, on the Cube's facts' corner, which takes no focus."""
    page.locator(PANEL + " .cube-info").click(position={"x": 1, "y": 1})


def item(page, where):
    """The unsaved item, a button, in a problem list; where its place."""
    return page.locator(where + " .problems-list .problem-action")


def test_save_shows_the_state(page, case):
    """Clean, changed, unsaved once the focus left, changed again at the
    next key, saving, then saved with the check, which goes after five
    seconds; Reset off while clean."""
    panel, form = open_cube_panel(page)
    name = form.locator("input[name=name]")
    reset = form.locator(".form-reset")
    assert save_state(form) == [True, False, False, ""], "clean: off, plain, no sign"
    assert reset.is_disabled(), "Reset off while clean"
    name.fill("Typed name")
    wait_save(page, form, [False, True, False, ""], "changed: on, primary, no sign")
    assert reset.is_enabled(), "Reset on once changed"
    assert item(page, PANEL + " > summary .cube-pill").count() == 0, "no disk while the user is in the form"
    leave(page)
    wait_save(page, form, [False, True, False, "warn"], "left")
    assert form.locator("button[type=submit] > .mark-sign").count() == 1, "the sign a child of the button, before its text"
    pill = item(page, PANEL + " > summary .cube-pill")
    assert pill.count() == 1 and pill.text_content().strip() == UNSAVED[case.lang], f"the disk in the panel's pill: {pill.all_text_contents()}"
    assert page.locator(PANEL + " > summary .cube-pill .problems-sum use[href='#icon-disk-small']").count() == 1, "the disk in its summary"
    name.press("End")
    name.type("!")
    assert save_state(form) == [False, True, False, ""], "a key in the form: changed again"
    held, sent = [], []
    hold(page, CUBE_PATH, "PUT", held, sent)
    try:
        form.locator("button[type=submit]").click()
        assert wait_held(page, held), "the PUT is sent"
        assert save_state(form)[:3] == [True, True, True], "saving: off and turning"
        assert sent == [{"name": "Typed name!"}], f"the name: {sent}"
        for route in held:
            route.fulfill(status=200, content_type="application/json", body="{}")
        wait_save(page, form, [True, False, False, "ok"], "saved")
        assert name.input_value() == "Fake Cube", "the form shows the Cube as the server has it"
        assert item(page, PANEL + " > summary .cube-pill").count() == 0, "no disk once saved"
        page.clock.fast_forward(5100)
        wait_save(page, form, [True, False, False, ""], "five seconds after the save")
    finally:
        unhold(page, CUBE_PATH, held)


def test_unsaved_a_minute_after_the_last_change(page, case):
    """The focus kept in the form: amber a minute after the last change,
    not before; Reset takes the stored value back."""
    panel, form = open_cube_panel(page)
    name = form.locator("input[name=name]")
    name.fill("Slow typist")
    page.clock.fast_forward(30_000)
    page.wait_for_timeout(300)
    assert save_state(form)[3] == "", "half a minute: still changed"
    name.type("s")
    page.clock.fast_forward(45_000)
    page.wait_for_timeout(300)
    assert save_state(form)[3] == "", "the minute starts again at each change"
    page.clock.fast_forward(16_000)
    wait_save(page, form, [False, True, False, "warn"], "a minute after the last change")
    assert name.evaluate("(e) => document.activeElement === e"), "the focus stayed in the field"
    form.locator(".form-reset").click()
    assert name.input_value() == "Fake Cube", "Reset takes the stored value"
    wait_save(page, form, [True, False, False, ""], "reset")


@pytest.mark.parametrize("how", ["not reached", "refused"])
def test_failed_save_turns_red(page, case, watch, how):
    """A save the server does not answer, and one it refuses: the cross on
    Save, the message line red with the error, the disk red; no field
    outlined; Reset takes the stored values and clears it."""
    panel, form = open_cube_panel(page)
    address = form.locator("input[name=address]")

    def handle(route):
        if route.request.method != "PUT":
            route.continue_()
        elif how == "not reached":
            route.abort()
        else:
            route.fulfill(status=400, content_type="application/json", body=json.dumps({"error": REFUSED}))

    watch.expected.append(("/cubes/KEQ0000100", "ERR_FAILED" if how == "not reached" else 400))
    safe_route(page, CUBE_PATH, handle)
    try:
        address.fill("not an address")
        form.locator("button[type=submit]").click()
        wait_save(page, form, [False, True, False, "bad"], "failed")
        line = page.locator("#cubes-msg")
        assert line.is_visible() and "KEQ0000100" in line.inner_text(), f"the message line says it: {line.inner_text()}"
        if how == "refused":
            assert REFUSED in line.inner_text(), "with the server's error"
        assert form.locator("[aria-invalid=true]").count() == 0, "no field outlined"
        assert address.input_value() == "not an address", "the draft kept"
        leave(page)
        pill = item(page, PANEL + " > summary .cube-pill")
        assert pill.count() == 1 and pill.text_content().strip() == FAILED[case.lang], f"the disk says it: {pill.all_text_contents()}"
        assert pill.locator(".flag.bad").count() == 1, "red"
        address.type("x")
        assert save_state(form)[3] == "bad", "a key keeps it red"
        form.locator(".form-reset").click()
        wait_save(page, form, [True, False, False, ""], "reset")
        assert address.input_value() == page.evaluate("state.cubes.find((c) => c.serial === 'KEQ0000100').configured_address || ''"), \
            "Reset takes the stored address"
        assert item(page, PANEL + " > summary .cube-pill").count() == 0, "no disk after Reset"
    finally:
        page.unroute(CUBE_PATH)


def test_typing_kept_and_the_disk_opens_it(page, case):
    """What is typed in System settings stays on Cube settings and back;
    from Rooms, the header's problem list shows the disk under the Cube,
    and a click on it opens Cube settings with the focus in the form."""
    panel, form = open_cube_panel(page)
    form.locator("input[name=name]").fill("Kept across pages")
    form.locator("input[name=proxy]").fill("127.0.0.1:62999")
    show_view(page, "cube")
    page_form = page.locator(PAGE_PANEL + " form.cube-form")
    page_form.wait_for(state="visible")
    assert page_form.locator("input[name=name]").input_value() == "Kept across pages", "the name typed, on Cube settings"
    assert page_form.locator("input[name=proxy]").input_value() == "127.0.0.1:62999", "the proxy typed, on Cube settings"
    assert save_state(page_form)[3] == "warn", "the form taken away while changed: unsaved"
    show_view(page, "tiles")
    page.locator("#cube-problems .problems-sum").click()
    disk = item(page, "#cube-problems")
    assert disk.count() == 1 and disk.inner_text().strip() == UNSAVED[case.lang], f"the header's list shows the disk: {disk.all_inner_texts()}"
    # the focus in the form's first field in the drawing that shows it, not a frame later
    assert focus_in_turn(page, "#cube-problems .problems-list .problem-action", PAGE_PANEL + " form.cube-form input[name=name]"), \
        "the focus in the form's first field"
    page.locator("#cube-page").wait_for(state="visible")
    name = page.locator(PAGE_PANEL + " form.cube-form input[name=name]")
    assert name.input_value() == "Kept across pages", "with what was typed"
    show_view(page, "system")
    _, form = open_cube_panel(page)
    assert form.locator("input[name=name]").input_value() == "Kept across pages", "and back in System settings"
    form.locator(".form-reset").click()
    assert page.locator("#cube-problems .problems-list .problem-action").count() == 0, "Reset takes the disk away"


def test_forgotten_when_the_cube_goes(page, case, reads):
    """A Cube the list no longer gives takes what was typed for it: back
    in the list, its form shows the stored values and no disk."""
    panel, form = open_cube_panel(page)
    form.locator("input[name=name]").fill("Typed for a Cube that goes")
    leave(page)
    wait_save(page, form, [False, True, False, "warn"], "left")

    reads.change(CUBES, found_only)
    try:
        page.evaluate("loadCubes()")
        assert wait_until(page, "!state.cubes.length", 5), "the list gives no Cube"
    finally:
        reads.clear(CUBES)
    page.evaluate("loadCubes()")
    assert wait_until(page, "state.cubes.some((c) => c.serial === 'KEQ0000100')", 5), "the Cube back"
    panel, form = open_cube_panel(page)
    assert form.locator("input[name=name]").input_value() == "Fake Cube", "its stored name"
    assert save_state(form) == [True, False, False, ""], "clean"
    assert item(page, PANEL + " > summary .cube-pill").count() == 0, "no disk"


@pytest.mark.parametrize("how", ["reset", "saved"])
def test_taken_away_after_reset_or_save(page, case, how):
    """A form reset and at once taken away, as a Cancel that resets and
    closes does (Cube settings shown in the same task as the click, so
    that the form is not drawn again before it goes), or one saved and
    then taken away: nothing is left unsaved, no disk anywhere, and the
    form shows the stored values where it is drawn next."""
    panel, form = open_cube_panel(page)
    form.locator("input[name=name]").fill("Typed, then " + how)
    leave(page)
    wait_save(page, form, [False, True, False, "warn"], "left")
    safe_route(page, CUBE_PATH, lambda route: route.fulfill(status=200, content_type="application/json", body="{}")
               if route.request.method == "PUT" else route.continue_())
    try:
        if how == "reset":
            page.evaluate("(sel) => { document.querySelector(sel).click(); MassimoParts.pages.showView('cube'); }", PANEL + " form.cube-form .form-reset")
        else:
            form.locator("button[type=submit]").click()
            wait_save(page, form, [True, False, False, "ok"], "saved")
            page.evaluate("() => MassimoParts.pages.showView('cube')")
        page_form = page.locator(PAGE_PANEL + " form.cube-form")
        page_form.wait_for(state="visible")
        page.wait_for_timeout(300)
        assert page_form.locator("input[name=name]").input_value() == "Fake Cube", "the stored name"
        assert save_state(page_form)[3] in ("", "ok"), f"no warning on Save: {save_state(page_form)}"
        assert page.locator(PAGE_PANEL + " > summary .cube-pill .problem-action").count() == 0, "no disk in the panel's pill"
        assert page.locator("#cube-problems .problem-action").count() == 0, "no disk in the header's list"
    finally:
        page.unroute(CUBE_PATH)


# --- the virtual wall thermostat's settings (AP UnsavedMarks, Block 2) ---

VWT_UNSAVED = {"en": "{room}, virtual thermostat: not saved", "de": "{room}, virtueller Thermostat: nicht gespeichert"}
VWT_FAILED = {"en": "{room}, virtual thermostat: saving failed", "de": "{room}, virtueller Thermostat: Speichern fehlgeschlagen"}
OTHER_ADDRESS = "0a0101"
STORED_ELSEWHERE = "0a0102"  # the virtual thermostat's address as another client saved it meanwhile
SECOND = "KEQ0000700"


def loaded(page):
    """Waits until the virtual thermostat's detail has come."""
    assert wait_until(page, "!!state.details[devicePath(state.roomsOf, state.rooms.find((x) => x.vwt).vwt)]", 5), "the virtual thermostat's detail loads"
    page.wait_for_timeout(200)


def value(page, room, name):
    """A field's value in the room's virtual thermostat's form, read in the page."""
    return page.evaluate("(sel) => document.querySelector(sel).value", in_tile(room, f".device.virtual [name={name}]"))


def leave_tile(page, room):
    """The focus taken out of the form, by a click on the tile's measured
    temperature, which takes no focus."""
    page.locator(in_tile(room, ".temp-block")).first.click()


def row_disk(page, room):
    return item(page, in_tile(room, ".device.virtual .device-badges"))


def tile_disk(page, room):
    return item(page, in_tile(room, ".tile-head .room-problems"))


def unsaved(page, room):
    """The virtual thermostat's settings typed into and left: unsaved; the
    stored values [method, address] before."""
    expert(page)
    form = open_vwt(page, room)
    loaded(page)
    stored = [value(page, room, "temp_method"), value(page, room, "rf_address")]
    form.locator("input[name=rf_address]").fill(OTHER_ADDRESS)
    leave_tile(page, room)
    wait_save(page, form, [False, True, False, "warn"], "left")
    return form, stored


def drawings(page, ms, poll=False):
    """How often the virtual thermostat's form (its key vwt.method) and
    the pills that name it (vwt.formName) were drawn, by the calls of t()
    with those keys, as {key: count}: with poll, while a poll of the
    page's own (poll(false)) runs, awaited; then in ms."""
    return page.evaluate("""async ([ms, polled]) => {
      const orig = window.t;
      const n = {};
      window.t = function (key, params) {
        if (key === "vwt.method" || key === "vwt.formName") n[key] = (n[key] || 0) + 1;
        return orig.call(this, key, params);
      };
      try {
        if (polled) await poll(false);
        await new Promise((done) => setTimeout(done, ms));
      } finally {
        window.t = orig;
      }
      return n;
    }""", [ms, poll])


def came(stream, mark):
    """The events the page's stream brought since mark, in a few words
    each, for a failure's message: a stray event of the server's can then
    be told from a fault."""
    seen = stream.since(mark)
    return f"{len(seen)} events on the stream meanwhile" + (": " + ", ".join(describe_event(e) for e in seen[-20:]) if seen else "")


def stored_elsewhere(detail):
    """The virtual thermostat's detail with the address another client
    saved meanwhile."""
    detail.setdefault("settings", {})["rf_address"] = STORED_ELSEWHERE
    return detail


def hold_detail(page, room, method):
    """Holds the GETs of the virtual thermostat's detail; release() lets
    them go, the method stored set to method."""
    held = []

    def handle(route):
        if route.request.method == "GET":
            held.append(route)
        else:
            route.continue_()

    def release():
        assert wait_held(page, held), "the detail is asked for"
        for route in list(held):
            res = route.fetch()
            body = res.json()
            body.setdefault("settings", {})["temp_method"] = method
            route.fulfill(response=res, body=json.dumps(body))
        held.clear()

    safe_route(page, room["path"], handle)
    return release


def test_vwt_settings_kept_and_the_disk_opens_them(page, case, reads, stream):
    """The virtual thermostat's settings: Save off while clean, Reset
    beside it; changed, then unsaved once the focus left, with the disk in
    the row's pill and the tile's; the page settles while it shows, the
    page's poll, its clock and the server's events held: nothing draws
    them with nothing changed, a poll a few times and then nothing; what
    is typed stays when a device reports
    and the rooms load again with the address stored elsewhere meanwhile,
    which the form then says under the field, and when the device list
    closes and opens; a click on the tile's disk opens the list with the
    focus in the form; Reset takes the stored values back."""
    room = vwt_room(page)
    expert(page)
    try:
        form = open_vwt(page, room)
        loaded(page)
        method = form.locator("select[name=temp_method]")
        address = form.locator("input[name=rf_address]")
        stored = [method.input_value(), address.input_value()]
        assert save_state(form) == [True, False, False, ""], "clean: off, plain, no sign"
        assert form.locator(".form-reset").is_disabled(), "Reset off while clean"
        method.select_option("mean" if stored[0] != "mean" else "median")
        address.fill(OTHER_ADDRESS)
        wait_save(page, form, [False, True, False, ""], "changed")
        assert tile_disk(page, room).count() == 0, "no disk while the user is in the form"
        leave_tile(page, room)
        wait_save(page, form, [False, True, False, "warn"], "left")
        want = VWT_UNSAVED[case.lang].format(room=room["name"])
        for where, disk in (("row", row_disk(page, room)), ("tile", tile_disk(page, room))):
            assert disk.count() == 1 and disk.text_content().strip() == want, f"the disk in the {where}'s pill: {disk.all_text_contents()}"
        # the page's poll held while the drawings are counted, so that the
        # count does not depend on its period: a poll draws the pills again;
        # the parts' clock, whose window time, 5 and 10 min after the
        # set's start, draws every problem list that names the open window;
        # and the server's events, such as a follow-up's re-read of a
        # thermostat of the room after an earlier file's write, whose config
        # event draws the room's tile, the form with it
        with held_poll(page), held_timers(page, *CLOCK), held_stream(page):
            mark = stream.mark()
            n = drawings(page, 2000)
            assert not n, f"the page settles while the form is unsaved: drawn {n} in 2 s with nothing changed; {came(stream, mark)}"
            n = drawings(page, 0, poll=True)
            answered(page)  # the reads the poll did not await too, its check of the version and its log alerts
            assert sum(n.values()) < 10, f"a poll draws the pills a few times: {n}"
            mark = stream.mark()
            n = drawings(page, 1000)
            assert not n, f"and then nothing: drawn {n} in the second after the poll; {came(stream, mark)}"
        # the address stored elsewhere meanwhile, as another client's save
        # does: the load reads the detail anew, the details forgotten as a
        # save of another form forgets them (config.js)
        meanwhile = page.evaluate("(v) => t('field.changedMeanwhile', {value: v})", STORED_ELSEWHERE)
        field_meanwhile = in_tile(room, ".device.virtual form.vwt-settings .field-meanwhile")
        reads.change(room["path"], stored_elsewhere)
        try:
            page.evaluate("state.details = {}")
            page.evaluate("(id) => { const r = state.rooms.find((x) => x.id === id); updateDevice(JSON.parse(JSON.stringify(r.vwt)), state.serial); return loadRooms(); }", room["id"])  # a device reports, the rooms load
            assert wait_until(page, "[...document.querySelectorAll(%s)].some((e) => e.textContent.includes(%s))"
                              % (json.dumps(field_meanwhile), json.dumps(meanwhile)), 5), "the form says the address stored meanwhile"
            assert value(page, room, "rf_address") == OTHER_ADDRESS, "the draft kept at a device's report and a load of the rooms"
            assert save_state(form)[3] == "warn", "still unsaved"
        finally:
            reads.clear(room["path"])
            page.evaluate("state.details = {}")
            page.evaluate("loadRooms()")
        assert wait_until(page, "!document.querySelector(%s)" % json.dumps(field_meanwhile), 5), "the address stored back, nothing said"
        page.locator(in_tile(room, ".tile-info")).click()
        assert page.locator(in_tile(room, ".device.virtual")).count() == 0, "the device list closed"
        assert tile_disk(page, room).count() == 1, "the tile's disk stays while the list is closed"
        form = open_vwt(page, room)
        assert value(page, room, "temp_method") != stored[0], "the method chosen, kept"
        assert value(page, room, "rf_address") == OTHER_ADDRESS, "the address typed, kept"
        assert save_state(form)[3] == "warn", "still unsaved"
        page.locator(in_tile(room, ".tile-info")).click()
        page.locator(in_tile(room, ".tile-head .room-problems .problems-sum")).click()
        tile_disk(page, room).click()
        sel = in_tile(room, ".device.virtual form.vwt-settings select[name=temp_method]")
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(sel), 5), "the focus in the form's first field"
        form = open_vwt(page, room)
        assert value(page, room, "rf_address") == OTHER_ADDRESS, "with what was typed"
        form.locator(".form-reset").click()
        wait_save(page, form, [True, False, False, ""], "reset")
        assert [value(page, room, "temp_method"), value(page, room, "rf_address")] == stored, "Reset takes the stored values"
        assert row_disk(page, room).count() == 0 and tile_disk(page, room).count() == 0, "no disk after Reset"
    finally:
        expert(page, False)


def test_vwt_settings_outside_expert_mode(page, case):
    """Outside expert mode, the row and the disk show while the settings
    are unsaved; reset, the row is an expert's again."""
    room = vwt_room(page)
    try:
        form, _ = unsaved(page, room)
        expert(page, False)
        row = page.locator(in_tile(room, ".device.virtual"))
        assert row.is_visible(), "the row shown while unsaved"
        assert tile_disk(page, room).count() == 1, "the tile's disk"
        form.locator(".form-reset").click()
        assert wait_until(page, "!document.querySelector(%s).checkVisibility()" % json.dumps(in_tile(room, ".device.virtual")), 5), \
            "the row hidden again after Reset"
        assert tile_disk(page, room).count() == 0, "no disk"
    finally:
        expert(page, False)


def test_vwt_settings_saved_and_failed(page, case, watch):
    """A save sends both settings, shows the check and the stored values as
    the server gives them again, with no "changed meanwhile"; one taken
    whose detail cannot be had again shows what was sent; one not reached
    turns Save and the disks red, and Reset clears it."""
    room = vwt_room(page)
    expert(page)
    held, sent = [], []
    config = room["path"] + "/config"
    try:
        form = open_vwt(page, room)
        loaded(page)
        method = form.locator("select[name=temp_method]")
        stored = method.input_value()
        other = "mean" if stored != "mean" else "median"
        method.select_option(other)
        hold(page, config, "PUT", held, sent)
        form.locator("button[type=submit]").click()
        assert wait_held(page, held), "the PUT is sent"
        assert save_state(form)[:3] == [True, True, True], "saving: off and turning"
        assert sent == [{"temp_method": other, "rf_address": form.locator("input[name=rf_address]").input_value()}], f"both settings: {sent}"
        for route in held:
            route.fulfill(status=200, content_type="application/json", body="{}")
        wait_save(page, form, [True, False, False, "ok"], "saved")
        assert method.input_value() == stored, "the form shows the settings as the server has them"
        assert form.locator(".field-meanwhile").count() == 0, "no \"changed meanwhile\" for the detail asked for again"
        page.unroute(config)
        # taken, its detail not had again: what was sent
        watch.expected.append(("/" + room["path"].rsplit("/", 1)[1], "ERR_FAILED"))
        safe_route(page, config, lambda route: route.fulfill(status=200, content_type="application/json", body="{}"))
        safe_route(page, room["path"], lambda route: route.abort() if route.request.method == "GET" else route.continue_())
        page.clock.fast_forward(5100)
        method.select_option(other)
        form.locator("button[type=submit]").click()
        wait_save(page, form, [True, False, False, "ok"], "saved, the detail not had")
        assert method.input_value() == other, "the form shows what was sent"
        assert form.locator(".field-meanwhile").count() == 0, "no \"changed meanwhile\""
        page.unroute(room["path"])
        page.unroute(config)
        watch.expected.append(("/config", "ERR_FAILED"))
        safe_route(page, config, lambda route: route.abort() if route.request.method == "PUT" else route.continue_())
        form.locator("input[name=rf_address]").fill(OTHER_ADDRESS)
        form.locator("button[type=submit]").click()
        wait_save(page, form, [False, True, False, "bad"], "failed")
        leave_tile(page, room)
        disk = tile_disk(page, room)
        assert disk.count() == 1 and disk.text_content().strip() == VWT_FAILED[case.lang].format(room=room["name"]), \
            f"the tile's disk says it: {disk.all_text_contents()}"
        assert disk.locator(".flag.bad").count() == 1, "red"
        form.locator(".form-reset").click()
        wait_save(page, form, [True, False, False, ""], "reset")
        assert tile_disk(page, room).count() == 0, "no disk after Reset"
    finally:
        unhold(page, config, held)
        page.unroute(room["path"])
        expert(page, False)


def test_vwt_settings_wait_for_their_values(page, case):
    """Before the first detail the fields and Save are off, and a draft
    starts from the stored values, not from what is shown meanwhile; typed
    after it, kept. A list opened again shows the draft at once, before
    the detail comes again, its marks with it."""
    room = vwt_room(page)
    expert(page)
    release = hold_detail(page, room, method="mean")
    try:
        page.evaluate("() => { state.details = {}; }")
        form = open_vwt(page, room)
        page.wait_for_timeout(300)
        assert form.locator("select[name=temp_method]").is_disabled() and form.locator("input[name=rf_address]").is_disabled(), \
            "the fields off before the settings came"
        assert save_state(form)[0], "Save off"
        release()
        assert wait_until(page, "document.querySelector(%s).value === 'mean'" % json.dumps(in_tile(room, ".device.virtual select[name=temp_method]")), 5), \
            "the stored method shown"
        assert form.locator("input[name=rf_address]").is_enabled(), "the fields on"
        assert save_state(form) == [True, False, False, ""], "clean once the settings came"
        assert form.locator(".field-meanwhile").count() == 0, "no \"changed meanwhile\" for the value shown meanwhile"
        form.locator("input[name=rf_address]").fill(OTHER_ADDRESS)
        leave_tile(page, room)
        wait_save(page, form, [False, True, False, "warn"], "left")
        page.locator(in_tile(room, ".tile-info")).click()
        page.evaluate("() => { state.details = {}; }")
        form = open_vwt(page, room)
        assert value(page, room, "rf_address") == OTHER_ADDRESS, "the draft at once, before the detail came again"
        assert value(page, room, "temp_method") == "mean", "the method stored, not the placeholder"
        assert save_state(form)[3] == "warn", "still unsaved"
        assert tile_disk(page, room).count() == 1, "the disk stays"
        release()
        page.wait_for_timeout(300)
        assert value(page, room, "rf_address") == OTHER_ADDRESS, "kept once it came"
        form.locator(".form-reset").click()
        wait_save(page, form, [True, False, False, ""], "reset")
    finally:
        page.unroute(room["path"])
        expert(page, False)


def test_vwt_disk_under_its_cube(page, case, after_pages):
    """From System settings, the Cube's problem lists, in its panel's head
    and in the header, show the room's disk; a click on the header's shows
    the rooms, opens the device list and puts the focus into the form.
    With another Cube chosen (a second Cube added to the server, which
    never connects and answers no rooms), the click chooses the room's
    Cube first."""
    room = vwt_room(page)
    want = VWT_UNSAVED[case.lang].format(room=room["name"])
    sel = json.dumps(in_tile(room, ".device.virtual form.vwt-settings select[name=temp_method]"))
    added = False
    try:
        unsaved(page, room)
        expert(page, False)
        page.locator(in_tile(room, ".tile-info")).click()
        show_view(page, "system")
        panel_disk = item(page, PANEL + " > summary .cube-pill")
        assert want in panel_disk.all_text_contents(), f"the panel head's disk: {panel_disk.all_text_contents()}"
        page.locator("#cube-problems .problems-sum").click()
        disk = page.locator("#cube-problems .problems-list .problem-action", has_text=want)
        assert disk.count() == 1, f"the header's disk: {item(page, '#cube-problems').all_text_contents()}"
        disk.click()
        page.locator("#rooms").wait_for(state="visible")
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % sel, 5), "the rooms, the list, the focus in the form"
        assert value(page, room, "rf_address") == OTHER_ADDRESS, "with what was typed"

        api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
        added = True
        page.evaluate("loadCubes()")
        assert wait_until(page, "state.cubes.some((c) => c.serial === %s)" % json.dumps(SECOND), 5), "the second Cube listed"
        page.evaluate("(s) => seeCube(s)", SECOND)
        assert wait_until(page, "state.roomsOf === %s" % json.dumps(SECOND), 5), "the second Cube's rooms shown"
        show_view(page, "system")
        page.locator("#cube-problems .problems-sum").click()
        disk = page.locator("#cube-problems .problems-list .problem-action", has_text=want)
        assert disk.count() == 1, "the disk under its Cube while another is chosen"
        disk.click()
        assert wait_until(page, "state.serial === 'KEQ0000100' && state.roomsOf === 'KEQ0000100'", 5), "its Cube chosen"
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % sel, 5), "the list opened, the focus in the form"
        assert value(page, room, "rf_address") == OTHER_ADDRESS, "the draft kept across the choice"
        open_vwt(page, room).locator(".form-reset").click()
    finally:
        page.evaluate("() => { if (state.serial !== 'KEQ0000100') seeCube('KEQ0000100'); }")
        if added:
            after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + SECOND))
        expert(page, False)


@pytest.mark.parametrize("gone", ["vwt", "room", "cube", "disconnected"])
def test_vwt_settings_forgotten(page, case, gone, reads):
    """What is typed is forgotten once a load no longer gives the virtual
    thermostat, its room or its Cube: back, its form shows the stored
    values, clean, and no disk. A load from a Cube that is not connected
    (one not greeted answers no rooms) forgets nothing."""
    room = vwt_room(page)
    try:
        form, stored = unsaved(page, room)
        rooms = re.compile(r"/api/v1/cubes/[^/]+/rooms\?devices=all$")

        def without(all_):
            if gone in ("room", "disconnected"):
                return [] if gone == "disconnected" else [r for r in all_ if r["id"] != room["id"]]
            for r in all_:
                if r["id"] == room["id"]:
                    r["devices"] = [d for d in r["devices"] if not d.get("virtual")]
            return all_

        if gone == "cube":
            reads.change(CUBES, found_only)
            try:
                page.evaluate("loadCubes()")
                assert wait_until(page, "!state.cubes.length", 5), "the list gives no Cube"
            finally:
                reads.clear(CUBES)
            page.evaluate("refresh()")
            assert wait_until(page, "state.roomsOf && state.rooms.some((r) => r.vwt)", 5), "the Cube and its rooms back"
        else:
            if gone == "disconnected":
                reads.cube(page.evaluate("state.roomsOf"), connected=False)
                page.evaluate("loadCubes()")
            reads.change(rooms, without)
            try:
                page.evaluate("loadRooms()")
                assert wait_until(page, "!state.rooms.some((r) => r.id === %d && r.vwt)" % room["id"], 5), "the load gives it no more"
            finally:
                reads.clear(rooms)
                reads.clear(CUBES)
            page.evaluate("refresh()")
            assert wait_until(page, "state.rooms.some((r) => r.id === %d && r.vwt)" % room["id"], 5), "back"
        expert(page)
        form = open_vwt(page, room)
        loaded(page)
        if gone == "disconnected":
            assert value(page, room, "rf_address") == OTHER_ADDRESS, "the draft kept"
            assert save_state(form)[3] == "warn", "still unsaved"
            form.locator(".form-reset").click()
            return
        assert value(page, room, "rf_address") == stored[1], "the stored address"
        assert save_state(form) == [True, False, False, ""], "clean"
        assert row_disk(page, room).count() == 0 and tile_disk(page, room).count() == 0, "no disk"
    finally:
        expert(page, False)


# --- leaving the page (AP UnsavedMarks, Block 3) ---

SIGN_OUT = {"en": "Sign out", "de": "Abmelden"}
FORGET_KEY = {"en": "Forget key", "de": "Schlüssel vergessen"}


class Prompts(list):
    """The types of the browser's prompts on leaving the page, in order;
    accept says how the next is answered."""
    accept = False


# A room's configuration (Block 4): each tab a form of its own, under the
# room's key, kept when the tab or the configuration closes.

CFG_UNSAVED = {"en": "{room}, {tab}: not saved", "de": "{room}, {tab}: nicht gespeichert"}
CFG_FAILED = {"en": "{room}, {tab}: saving failed", "de": "{room}, {tab}: Speichern fehlgeschlagen"}
CFG_PATH = "**/api/v1/cubes/*/rooms/*/config"


def cfg_close(page, room):
    page.locator(in_tile(room, ".config-tabs .close")).click()


def cfg_shown(page, room):
    """The tab the room's configuration shows, None while it is closed."""
    tab = page.locator(in_tile(room, ".config-tabs [role=tab][aria-selected=true]"))
    return tab.get_attribute("data-tab") if tab.count() else None


def tab_name(page, tab):
    return page.evaluate("(k) => t(k)", "cfg.tab." + tab)


def other_temp(value):
    """A temperature half a degree from value, within the thermostats' range."""
    v = float(value)
    return "%g" % (v + 0.5 if v < 30 else v - 0.5)


def test_config_tab_kept_and_the_disk_opens_it(page, case):
    """A tab of a room's configuration: Save off and plain while clean,
    Reset off; changed, then unsaved once the focus left, with the disk in
    the tile's pill naming the room and the tab; what is typed stays on
    another tab and back, and when the configuration closes and opens
    again, on the tab it was on; from another page the disk under the
    room's Cube opens the tab with the focus in its form; Cancel resets
    and closes."""
    room = first_thermostat_room(page)
    form = config_tab(page.locator(in_tile(room)), "temps")
    comfort = form.locator("input[name=comfort_temp]")
    stored = comfort.input_value()
    other = other_temp(stored)
    want = CFG_UNSAVED[case.lang].format(room=room["name"], tab=tab_name(page, "temps"))
    assert save_state(form) == [True, False, False, ""], "clean: off, plain, no sign"
    assert form.locator(".form-reset").is_disabled(), "Reset off while clean"
    comfort.fill(other)
    wait_save(page, form, [False, True, False, ""], "changed")
    assert tile_disk(page, room).count() == 0, "no disk while the user is in the form"
    leave_tile(page, room)
    wait_save(page, form, [False, True, False, "warn"], "left")
    disk = tile_disk(page, room)
    assert disk.count() == 1 and disk.text_content().strip() == want, f"the disk in the tile's pill: {disk.all_text_contents()}"
    config_tab(page.locator(in_tile(room)), "room")
    form = config_tab(page.locator(in_tile(room)), "temps")
    assert form.locator("input[name=comfort_temp]").input_value() == other, "kept on another tab and back"
    cfg_close(page, room)
    assert cfg_shown(page, room) is None, "closed"
    assert tile_disk(page, room).count() == 1, "the disk stays while the configuration is closed"
    page.locator(in_tile(room, ".tile-cog")).click()
    page.locator(in_tile(room, ".config-body form")).first.wait_for(state="visible")
    assert cfg_shown(page, room) == "temps", "opened again on the tab it was on"
    form = page.locator(in_tile(room, ".config-body form")).first
    assert form.locator("input[name=comfort_temp]").input_value() == other, "with what was typed"
    assert save_state(form)[3] == "warn", "still unsaved"
    cfg_close(page, room)
    show_view(page, "system")
    page.locator("#cube-problems .problems-sum").click()
    disk = page.locator("#cube-problems .problems-list .problem-action", has_text=want)
    assert disk.count() == 1, f"the disk under the room's Cube: {item(page, '#cube-problems').all_text_contents()}"
    disk.click()
    page.locator("#rooms").wait_for(state="visible")
    sel = json.dumps(in_tile(room, ".config-body form input[name=comfort_temp]"))
    assert wait_until(page, "document.activeElement === document.querySelector(%s)" % sel, 5), "the tab opened, the focus in its form"
    form = page.locator(in_tile(room, ".config-body form")).first
    assert form.locator("input[name=comfort_temp]").input_value() == other, "with what was typed"
    form.locator(".form-cancel").click()
    assert cfg_shown(page, room) is None, "Cancel closes"
    assert tile_disk(page, room).count() == 0, "and leaves no disk"
    form = config_tab(page.locator(in_tile(room)), "temps")
    assert form.locator("input[name=comfort_temp]").input_value() == stored, "Cancel took the stored value"
    assert save_state(form) == [True, False, False, ""], "clean"
    cfg_close(page, room)


def test_config_tab_saved_and_failed(page, case, watch):
    """A tab's save sends the field changed, turns, then shows the check,
    the field as the server has it now; one not reached turns Save and the
    tile's disk red, and Reset takes the stored value and clears it."""
    room = first_thermostat_room(page)
    form = config_tab(page.locator(in_tile(room)), "temps")
    comfort = form.locator("input[name=comfort_temp]")
    stored = comfort.input_value()
    other = other_temp(stored)
    held, sent = [], []
    hold(page, CFG_PATH, "PUT", held, sent)
    try:
        comfort.fill(other)
        form.locator("button[type=submit]").click()
        assert wait_held(page, held), "the PUT is sent"
        assert save_state(form)[:3] == [True, True, True], "saving: off and turning"
        assert sent == [{"comfort_temp": float(other)}], f"the field changed alone: {sent}"
        for route in held:
            route.fulfill(status=200, content_type="application/json", body='{"ok": true, "devices": []}')
        held.clear()
        wait_save(page, form, [True, False, False, "ok"], "saved")
        assert comfort.input_value() == other, "the field as the server has it now"
        assert tile_disk(page, room).count() == 0, "no disk once saved"
    finally:
        unhold(page, CFG_PATH, held)
    watch.expected.append(("/config", "ERR_FAILED"))
    safe_route(page, CFG_PATH, lambda route: route.abort() if route.request.method == "PUT" else route.continue_())
    try:
        comfort.fill(stored)
        form.locator("button[type=submit]").click()
        wait_save(page, form, [False, True, False, "bad"], "failed")
        leave_tile(page, room)
        disk = tile_disk(page, room)
        want = CFG_FAILED[case.lang].format(room=room["name"], tab=tab_name(page, "temps"))
        assert disk.count() == 1 and disk.text_content().strip() == want, f"the disk says it: {disk.all_text_contents()}"
        assert disk.locator(".flag.bad").count() == 1, "red"
        form.locator(".form-reset").click()
        wait_save(page, form, [True, False, False, ""], "reset")
        assert comfort.input_value() == other, "Reset takes the value stored"
        assert tile_disk(page, room).count() == 0, "no disk after Reset"
    finally:
        page.unroute(CFG_PATH)
    cfg_close(page, room)


def test_config_programme_kept_and_cancelled(page, case):
    """The week programme's edit stays when the configuration closes and
    opens again, the day marked changed, with the disk in the tile's pill;
    its Cancel puts every day back and closes."""
    room = first_thermostat_room(page)
    form = config_tab(page.locator(in_tile(room)), "program")
    temp = form.locator(".prog-point input[type=number]").first
    was = temp.input_value()
    temp.fill(other_temp(was))
    temp.press("Tab")
    assert wait_until(page, "!!document.querySelector(%s)" % json.dumps(in_tile(room, ".prog-days .day.dirty")), 5), "a day changed"
    cfg_close(page, room)
    want = CFG_UNSAVED[case.lang].format(room=room["name"], tab=tab_name(page, "program"))
    disk = tile_disk(page, room)
    disk.first.wait_for(state="attached")  # the form taken away is unsaved at its next drawing
    assert disk.count() == 1 and disk.text_content().strip() == want, f"the disk in the tile's pill: {disk.all_text_contents()}"
    page.locator(in_tile(room, ".tile-cog")).click()
    page.locator(in_tile(room, ".prog-days")).wait_for(state="visible")
    assert cfg_shown(page, room) == "program", "opened again on the programme"
    assert page.locator(in_tile(room, ".prog-days .day.dirty")).count() > 0, "the day still marked changed"
    assert page.locator(in_tile(room, ".prog-point input[type=number]")).first.input_value() == other_temp(was), "the edit kept"
    page.locator(in_tile(room, ".config-body form .form-cancel")).click()
    assert cfg_shown(page, room) is None, "Cancel closes"
    assert tile_disk(page, room).count() == 0, "and leaves no disk"
    config_tab(page.locator(in_tile(room)), "program")
    assert page.locator(in_tile(room, ".prog-days .day.dirty")).count() == 0, "every day back"
    cfg_close(page, room)


def test_config_discarded_save_stays_failed(page, case):
    """A write the Cube discarded on a device is a failed save: Save shows
    the cross, the field keeps what was typed, the tile's disk is red; Reset
    takes the value stored before, which the write did not change."""
    room = first_thermostat_room(page)
    form = config_tab(page.locator(in_tile(room)), "temps")
    comfort = form.locator("input[name=comfort_temp]")
    stored = comfort.input_value()
    other = other_temp(stored)
    sent = []

    def discard(route):
        if route.request.method != "PUT":
            route.continue_()
            return
        sent.append(route.request.post_data_json)
        route.fulfill(status=200, content_type="application/json",
                      body=json.dumps({"ok": False, "devices": [{"rf_address": "0a0101", "discarded": True}]}))

    safe_route(page, CFG_PATH, discard)
    try:
        comfort.fill(other)
        form.locator("button[type=submit]").click()
        wait_save(page, form, [False, True, False, "bad"], "discarded")
        assert sent == [{"comfort_temp": float(other)}], f"the field sent: {sent}"
        assert comfort.input_value() == other, "the draft kept"
        leave_tile(page, room)
        wait_save(page, form, [False, True, False, "bad"], "still failed once left")
        disk = tile_disk(page, room)
        want = CFG_FAILED[case.lang].format(room=room["name"], tab=tab_name(page, "temps"))
        assert disk.count() == 1 and disk.text_content().strip() == want, f"the disk says it: {disk.all_text_contents()}"
        assert disk.locator(".flag.bad").count() == 1, "red"
        form.locator(".form-reset").click()
        wait_save(page, form, [True, False, False, ""], "reset")
        assert comfort.input_value() == stored, "Reset takes the value stored before"
    finally:
        page.unroute(CFG_PATH)
    cfg_close(page, room)


def test_config_copy_takes_the_programme_sent(page, case):
    """The programme edited, the configuration closed and opened again,
    then sent: a copy with the week programme copies the days sent, not the
    programme loaded at the opening. A copy that went through clears the
    rooms chosen and keeps what is copied. Nothing reaches the fake Cube:
    every write is answered by a route."""
    room = first_thermostat_room(page)
    target = page.evaluate("(id) => { const r = state.rooms.find((x) => x.id !== id && roomThermostat(x)); return r ? {id: r.id, name: r.name} : null; }",
                           room["id"])
    assert target, "the fixture has a second room with a thermostat"
    form = config_tab(page.locator(in_tile(room)), "program")
    temp = form.locator(".prog-point input[type=number]").first
    new = other_temp(temp.input_value())
    temp.fill(new)
    temp.press("Tab")
    assert wait_until(page, "!!document.querySelector(%s)" % json.dumps(in_tile(room, ".prog-days .day.dirty")), 5), "a day changed"
    cfg_close(page, room)
    page.locator(in_tile(room, ".tile-cog")).click()
    page.locator(in_tile(room, ".prog-days .day.dirty")).first.wait_for(state="attached")
    sent = []

    def answer(route):
        if route.request.method != "PUT":
            route.continue_()
            return
        sent.append((route.request.url, route.request.post_data_json))
        body = {"etag": "psent"} if route.request.url.endswith("/program") else {"ok": True, "devices": []}
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    safe_route(page, "**/api/v1/cubes/*/rooms/*/*", answer)
    try:
        page.locator(in_tile(room, ".config-body form button[type=submit]")).first.click()
        assert wait_until(page, "!document.querySelector(%s)" % json.dumps(in_tile(room, ".prog-days .day.dirty")), 5), "the days sent"
        assert len(sent) == 1 and sent[0][0].endswith("/rooms/%d/program" % room["id"]), f"the programme sent: {sent}"
        days = sent[0][1]
        config_tab(page.locator(in_tile(room)), "copy")
        choices = page.locator(in_tile(room, ".config-body .choices"))
        choices.first.locator(".switch", has_text=target["name"]).click()
        program = choices.nth(1).locator(".switch").nth(1)
        program.click()
        assert program.locator("input").is_checked(), "the week programme ticked"
        planned = []

        def run(route):
            request = route.request
            if request.url.endswith("/config/plan"):
                planned.append(request.post_data_json)
                body, status = plan_of(target_room), 200
            elif request.method == "POST":
                body, status = {"id": "stubbed", "rooms": 1}, 202
            else:
                body, status = {"state": "none"}, 200
            route.fulfill(status=status, content_type="application/json", body=json.dumps(body))

        target_room = page.evaluate("(id) => { const r = state.rooms.find((x) => x.id === id); return {id: r.id, devices: r.devices}; }", target["id"])
        safe_route(page, "**/api/v1/cubes/*/config/**", run)
        page.locator(in_tile(room, ".config-body form button[type=submit]")).click()
        page.locator("dialog.house-dialog[open] .house-send:enabled").click()
        page.locator("dialog.house-dialog[open] .house-close").click()
        assert [c["room_id"] for c in planned[0]["changes"]] == [target["id"]], f"the programme planned: {planned}"
        copied = planned[0]["changes"][0]["set"]["program"]
        for day, points in days.items():
            assert copied[day] == points, f"{day}: the days sent are copied, not the programme loaded at the opening: {copied[day]} != {points}"
        assert choices.first.locator("input:checked").count() == 0, "the rooms chosen cleared after the copy"
        assert program.locator("input").is_checked(), "what is copied kept"
    finally:
        page.unroute("**/api/v1/cubes/*/rooms/*/*")
        page.unroute("**/api/v1/cubes/*/config/**")
    cfg_close(page, room)


def test_config_copy_is_a_command(page, case):
    """A room ticked on the Copy tab marks nothing unsaved: no disk, no sign
    on its button, nothing the page asks about on leaving; it stays ticked
    when the configuration closes and opens again."""
    room = first_thermostat_room(page)
    form = config_tab(page.locator(in_tile(room)), "copy")
    first = form.locator(".choices").first.locator(".switch").first
    first.click()
    leave_tile(page, room)
    button = form.locator("button[type=submit]")
    assert button.is_enabled() and button.locator(".mark-sign").count() == 0, "on, without a sign"
    cfg_close(page, room)
    page.evaluate("new Promise((done) => requestAnimationFrame(() => setTimeout(done)))")
    assert tile_disk(page, room).count() == 0, "no disk"
    assert page.evaluate("MassimoParts.leaving.changes()") is False, "nothing to ask about on leaving"
    page.locator(in_tile(room, ".tile-cog")).click()
    page.locator(in_tile(room, ".config-body .choices")).first.wait_for(state="visible")
    assert cfg_shown(page, room) == "copy", "opened again on Copy"
    assert page.locator(in_tile(room, ".config-body .choices")).first.locator("input:checked").count() == 1, "the room still ticked"
    cfg_close(page, room)


def test_config_move_waits_for_another_write(page, case):
    """A device's move asked while the radiator settings' write runs: Yes
    sends nothing and is no failed save, the question stays; Cancel leaves
    the new room chosen, the focus back on Send, and Reset puts the room
    back (AP Dropdowns v1.0, Block 3). Nothing reaches the fake Cube."""
    room = first_thermostat_room(page)
    config_tab(page.locator(in_tile(room)), "devices")
    device = page.locator(in_tile(room, ".config-body .cfg-device")).first
    select = device.locator("select[name=room_id]")
    others = [v for v in select.locator("option").evaluate_all("(os) => os.map((o) => o.value)") if v != str(room["id"])]
    assert others, "another room to move to"
    select.select_option(others[0])
    send = device.locator("button[type=submit]")
    send.click()
    question = device.locator(".confirm-box")
    question.wait_for(state="visible")
    moved = []
    safe_route(page, "**/api/v1/cubes/*/devices/**", lambda route: (moved.append(route.request.url), route.abort())
               if route.request.method == "PUT" else route.continue_())
    held, sent = [], []
    hold(page, CFG_PATH, "PUT", held, sent)
    try:
        valves = page.locator(in_tile(room, ".config-body form")).first
        boost = valves.locator("input[name=boost_minutes]")
        boost.fill("25" if boost.input_value() != "25" else "30")
        valves.evaluate("(f) => { f.requestSubmit(); }")  # without a click, which would close the question
        assert wait_held(page, held), "the radiator settings' write runs"
        question.locator(".confirm-yes").click()
        page.evaluate("new Promise((done) => requestAnimationFrame(() => setTimeout(done)))")
        assert not moved, f"Yes sent nothing while the other write runs: {moved}"
        assert question.is_visible(), "the question stays"
        assert save_state(device)[3] != "bad", "no failed save"
        for route in held:
            route.fulfill(status=200, content_type="application/json", body='{"ok": true, "devices": []}')
        held.clear()
        assert wait_until(page, "!document.querySelector(%s).disabled" % json.dumps(in_tile(room, ".config-body .cfg-device button[type=submit]")), 5), \
            "Send on once the other write is done"
        question.locator(".confirm-no").click()
        assert wait_until(page, "document.activeElement === document.querySelector(%s)"
                          % json.dumps(in_tile(room, ".config-body .cfg-device button[type=submit]")), 3), "Cancel gives the focus back to Send"
        assert select.input_value() == others[0], "Cancel leaves the new room chosen"
        device.locator(".form-reset").click()
        assert wait_until(page, "document.querySelector(%s).value === %s"
                          % (json.dumps(in_tile(room, ".config-body .cfg-device select[name=room_id]")), json.dumps(str(room["id"]))), 3), "Reset puts the room back"
        assert not moved, f"nothing moved: {moved}"
    finally:
        unhold(page, CFG_PATH, held)
        page.unroute("**/api/v1/cubes/*/devices/**")
    cfg_close(page, room)


def prompts(page, accept=False):
    """Records the browser's prompts on leaving the page, each answered:
    accepted, the page left, or dismissed, the user staying, as the list's
    accept says. Playwright dismisses a prompt nobody listens for."""
    seen = Prompts()
    seen.accept = accept

    def answer(d):
        seen.append(d.type)
        if seen.accept:
            d.accept()
        else:
            d.dismiss()

    page.on("dialog", answer)
    return seen


def dialog_open(page):
    return page.evaluate("(sel) => !!document.querySelector(sel)?.open", LEAVING_DIALOG)


def dialog_forms(page):
    """The texts of the forms the page's dialog lists."""
    return [s.strip() for s in page.locator(LEAVING_DIALOG + " .dialog-form").all_text_contents()]


def stay_after_prompt(page, seen):
    """An attempt to close the page, its prompt dismissed: the user stays,
    and the page's dialog shows."""
    n = len(seen)
    page.close(run_before_unload=True)
    wait_held(page, seen, n=n + 1)
    assert seen[n:] == ["beforeunload"], f"the browser's prompt asks: {seen}"
    assert not dialog_open(page), "not at once: a moment after the prompt"
    assert wait_until(page, "!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG), 5), "the page's dialog shows where the user stays"


def listed(page):
    """Waits until the page lists a form with changes: a form drawn again
    after the key that changed it, a frame or two."""
    assert wait_until(page, "MassimoParts.leaving.changes()", 5), "the form listed as changed"


def reloaded(page):
    """Waits until the page loaded again has its Cubes and its stream."""
    assert wait_until(page, "typeof state === 'object' && state.cubes.length > 0 && state.eventsOpen", 10), "the page loads again"


def focused(page, sel):
    return wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(sel), 5)


def activated(page):
    """A click on the page's name in the header, which does nothing: the
    page has had a click, without which a browser shows no prompt on
    leaving, whatever the page asks."""
    page.locator(".brand h1").click()
    assert page.evaluate("navigator.userActivation.hasBeenActive"), "the page has had a click"


@pytest.mark.parametrize("how", ["untouched", "reset"])
def test_leaving_without_changes_asks_nothing(page, case, how):
    """With no form changed, or one changed and reset, a reload of a page
    that has had a click asks nothing: no prompt, no dialog."""
    seen = prompts(page)
    activated(page)
    if how == "reset":
        _, form = open_cube_panel(page)
        form.locator("input[name=name]").fill("Typed, then reset")
        form.locator(".form-reset").click()
        wait_save(page, form, [True, False, False, ""], "reset")
    page.reload()
    reloaded(page)
    assert seen == [], f"no prompt without changes: {seen}"
    assert not dialog_open(page), "and no dialog"


def test_leaving_with_a_changed_form_asks(page, case):
    """A form changed and still focused: an attempt to close the page asks
    through the browser's prompt; staying, the page's dialog lists it,
    the focus on its Close, and the form is unsaved now, with its sign and
    its disk. Close gives the focus back. From Rooms, the dialog's button
    of the form closes it and opens Cube settings with the focus in the
    form and what was typed."""
    seen = prompts(page)
    _, form = open_cube_panel(page)
    name = form.locator("input[name=name]")
    name.click()
    name.press("End")
    page.keyboard.type(" typed")
    wait_save(page, form, [False, True, False, ""], "changed, the focus in the form")
    stay_after_prompt(page, seen)
    assert dialog_forms(page) == [UNSAVED[case.lang]], f"the form in the dialog: {dialog_forms(page)}"
    assert focused(page, LEAVING_DIALOG + " .dialog-stay"), "the focus on Close"
    assert page.evaluate("(sel) => document.querySelector(sel).matches(':modal')", LEAVING_DIALOG), "a modal dialog"
    assert page.locator(LEAVING_DIALOG + " .dialog-go").count() == 0, "nothing to go on to"
    wait_save(page, form, [False, True, False, "warn"], "unsaved after the attempt")
    assert item(page, PANEL + " > summary .cube-pill").count() == 1, "with its disk"
    page.locator(LEAVING_DIALOG + " .dialog-stay").click()
    assert not dialog_open(page), "Close closes it"
    assert focused(page, PANEL + " form.cube-form input[name=name]"), "and gives the focus back"

    show_view(page, "tiles")
    stay_after_prompt(page, seen)
    page.keyboard.press("Escape")
    assert not dialog_open(page), "Escape closes it"
    stay_after_prompt(page, seen)
    page.locator(LEAVING_DIALOG + " .dialog-form").click()
    assert not dialog_open(page), "the form's button closes it"
    page.locator("#cube-page").wait_for(state="visible")
    assert focused(page, PAGE_PANEL + " form.cube-form input[name=name]"), "Cube settings, the focus in the form"
    assert page.locator(PAGE_PANEL + " form.cube-form input[name=name]").input_value() == "Fake Cube typed", "with what was typed"
    page.locator(PAGE_PANEL + " form.cube-form .form-reset").click()
    assert not page.evaluate("MassimoParts.leaving.changes()"), "reset: nothing to ask about"


def test_leaving_accepted_drops_the_draft(page, case):
    """The prompt accepted, the page reloads, and what was typed is gone."""
    seen = prompts(page, accept=True)
    _, form = open_cube_panel(page)
    form.locator("input[name=name]").click()
    page.keyboard.type("Dropped")
    listed(page)
    page.reload()
    reloaded(page)
    assert seen == ["beforeunload"], f"the browser's prompt asked: {seen}"
    assert not dialog_open(page), "no dialog on the page that comes back"
    _, form = open_cube_panel(page)
    assert form.locator("input[name=name]").input_value() == "Fake Cube", "the stored name"
    assert save_state(form) == [True, False, False, ""], "clean"


def test_moving_inside_asks_nothing(page, case, after_pages):
    """With a form changed, another page of the app and another Cube
    (a second Cube added to the server, which never connects) ask
    nothing: no prompt, no dialog, and the draft stays."""
    seen = prompts(page)
    added = False
    try:
        _, form = open_cube_panel(page)
        form.locator("input[name=name]").click()
        page.keyboard.type("Kept")
        for view in ("tiles", "cube", "log", "me", "system"):
            show_view(page, view)
        api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
        added = True
        page.evaluate("loadCubes()")
        assert wait_until(page, "state.cubes.some((c) => c.serial === %s)" % json.dumps(SECOND), 5), "the second Cube listed"
        show_view(page, "tiles")
        look_at_cube(page, SECOND)
        assert wait_until(page, "state.serial === %s" % json.dumps(SECOND), 5), "the second Cube chosen"
        page.wait_for_timeout(300)
        assert seen == [] and not dialog_open(page), f"nothing asked: {seen}"
        assert page.evaluate("MassimoParts.leaving.changes()"), "the draft kept"
    finally:
        page.evaluate("() => { if (state.serial !== 'KEQ0000100') seeCube('KEQ0000100'); }")
        if added:
            after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + SECOND))


def changed_cube_form(page, text):
    """Cube settings in System settings with the name typed into; the form."""
    _, form = open_cube_panel(page)
    name = form.locator("input[name=name]")
    name.click()
    name.press("End")
    page.keyboard.type(text)
    listed(page)
    return form


def test_leaving_dialog_waits_for_a_page_that_goes(page, case):
    """The dialog of a stay comes a moment after the prompt, not at once:
    accepted, with the next page held for half a second, the page that
    goes never shows it. Where the page stays, the dialog that comes is
    taken back as the page is hidden for the browser's back button."""
    seen = prompts(page, accept=True)
    changed_cube_form(page, " slow")
    page.evaluate("""(sel) => setInterval(() => {
      if (document.querySelector(sel)?.open) localStorage.setItem('ui-test.leavingShown', '1');
    }, 20)""", LEAVING_DIALOG)

    def slow(route):
        time.sleep(0.5)
        route.continue_()

    safe_route(page, re.compile(r"/(#.*)?$"), slow)
    try:
        page.reload()
        reloaded(page)
    finally:
        page.unroute(re.compile(r"/(#.*)?$"))
    assert seen == ["beforeunload"], f"the prompt asked: {seen}"
    assert page.evaluate("localStorage.getItem('ui-test.leavingShown')") is None, "no dialog on the page that went"
    page.evaluate("localStorage.removeItem('ui-test.leavingShown')")

    seen.accept = False
    changed_cube_form(page, " kept")
    stay_after_prompt(page, seen)
    page.evaluate("dispatchEvent(new PageTransitionEvent('pagehide', {persisted: true}))")
    assert wait_until(page, "!document.querySelector(%s).open" % json.dumps(LEAVING_DIALOG), 5), "taken back as the page is hidden"
    assert page.evaluate("MassimoParts.leaving.changes()"), "the draft kept"


# The dialog of a stay taken back and a sign-out asking before the browser
# has sent the close event, which Chromium sends with the next frame: drawn
# closed, asked again, drawn open. The drawings are waited for in microtasks
# alone, between which no event comes, and no timer of the page's clock.
# It returns whether the dialog closed and opened that way; window.__signOut
# says whether the sign-out still waits.
SIGN_OUT_AT_ONCE = """async (sel) => {
  const d = document.querySelector(sel);
  const drawn = async (open) => {
    for (let i = 0; i < 1000 && d.open !== open; i++) await null;
    return d.open === open;
  };
  dispatchEvent(new PageTransitionEvent('pagehide', {persisted: true}));
  const closed = await drawn(false);
  window.__signOut = 'waiting';
  MassimoParts.leaving.signOut().then((go) => { window.__signOut = go ? 'go' : 'stay'; });
  return closed && await drawn(true);
}"""


def test_a_sign_out_right_after_the_dialog_closed_still_asks(page, case):
    """The dialog taken back and a sign-out asking before the browser has
    told of the close: the sign-out's dialog opens and stays, its button
    that stays answering it. Fails on the page before: the first dialog's
    late close event answered the sign-out with a stay."""
    seen = prompts(page)
    form = changed_cube_form(page, " twice")
    stay_after_prompt(page, seen)
    assert page.evaluate(SIGN_OUT_AT_ONCE, LEAVING_DIALOG), "closed and opened again within one task"
    frames(page)
    assert page.evaluate("window.__signOut") == "waiting" and dialog_open(page), \
        f"the sign-out's dialog stays open: {page.evaluate('window.__signOut')}"
    page.locator(LEAVING_DIALOG + " .dialog-stay").click()
    assert wait_until(page, "window.__signOut === 'stay'", 5), "its button answers it"
    assert not dialog_open(page), "and closes it"
    form.locator(".form-reset").click()


def test_leaving_dialog_shows_a_failed_form_and_closes_itself(page, case, watch):
    """A form whose save failed is listed in red; a save that goes through
    while the dialog is open closes it, and so does a Reset."""
    seen = prompts(page)
    watch.expected.append(("/cubes/KEQ0000100", "ERR_FAILED"))
    safe_route(page, CUBE_PATH, lambda route: route.abort() if route.request.method == "PUT" else route.continue_())
    try:
        form = changed_cube_form(page, " failed")
        form.locator("button[type=submit]").click()
        wait_save(page, form, [False, True, False, "bad"], "failed")
    finally:
        page.unroute(CUBE_PATH)
    stay_after_prompt(page, seen)
    assert dialog_forms(page) == [FAILED[case.lang]], f"the failed form: {dialog_forms(page)}"
    assert page.locator(LEAVING_DIALOG + " .dialog-form .sign.tone-bad").count() == 1, "in red"
    page.evaluate("(sel) => document.querySelector(sel).click()", PANEL + " form.cube-form .form-reset")
    assert wait_until(page, "!document.querySelector(%s).open" % json.dumps(LEAVING_DIALOG), 5), "a Reset closes it"

    held, sent = [], []
    hold(page, CUBE_PATH, "PUT", held, sent)
    try:
        form = changed_cube_form(page, " saving")
        form.locator("button[type=submit]").click()
        assert wait_held(page, held), "the PUT is sent"
        stay_after_prompt(page, seen)
        assert dialog_forms(page) == [UNSAVED[case.lang]], f"the form saving is listed: {dialog_forms(page)}"
        for route in held:
            route.fulfill(status=200, content_type="application/json", body="{}")
        assert wait_until(page, "!document.querySelector(%s).open" % json.dumps(LEAVING_DIALOG), 5), "a save that went through closes it"
    finally:
        unhold(page, CUBE_PATH, held)


def test_sign_out_with_a_key_says_forget_key(page, case):
    """With the owner's key, the dialog's button says Forget key, as the
    page's own; Stay keeps the key."""
    changed_cube_form(page, " key")
    sign_out(page)
    assert wait_until(page, "!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG), 5), "the dialog asks"
    assert page.locator(LEAVING_DIALOG + " .dialog-go").inner_text().strip() == FORGET_KEY[case.lang], "Forget key"
    page.locator(LEAVING_DIALOG + " .dialog-stay").click()
    assert not dialog_open(page), "Stay closes it"
    assert page.evaluate("!!state.token && !!state.me"), "the key kept"
    show_view(page, "system")
    _, form = open_cube_panel(page)
    form.locator(".form-reset").click()


def test_sign_in_after_a_401_keeps_drafts_for_the_same_user(new_context, case, watch, guard):
    """A 401 asks for a sign-in and asks nothing about the drafts: the same
    user signed in again finds them, another user does not."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    room = vwt_room(page)
    unsaved(page, room)
    expire(page)
    sign_in(page, "operator", OPERATOR_PASSWORD)  # the page's start is over (started_again): who is in and the settings read and applied, before its ticket
    assert page.evaluate("MassimoParts.leaving.changes()"), "the same user: the drafts kept"
    expire(page)
    sign_in(page, "viewer1", "still-pane-3")  # seeded by run.sh; another user with rooms (a guest has none since part 10a)
    assert page.evaluate("state.me.user.name") == "viewer1", "another user"
    assert not page.evaluate("MassimoParts.leaving.changes()"), "the first user's drafts forgotten"


def test_sign_out_asks_first(new_context, case, watch, guard):
    """The operator, signed in, with the virtual thermostat's settings
    changed: Sign out asks with the page's dialog, which lists them;
    Stay keeps the session and the draft; Sign out there signs out and
    the draft is gone. Signed in again, without changes, Sign out asks
    nothing; with a save under way, it asks, and once the save has gone
    through the sign-out goes on. A page of its own, without the test's token, as
    test_login.py's."""
    page = own_page(new_context, guard, watch)
    seen = prompts(page)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    room = vwt_room(page)
    form, stored = unsaved(page, room)
    want = VWT_UNSAVED[case.lang].format(room=room["name"])
    open_personal_page(page)
    # the dialog shows with the focus on Stay in the drawing that opens it, not a frame later
    assert focus_in_turn(page, "#logout-btn", LEAVING_DIALOG + " .dialog-stay"), "Stay takes the focus as the dialog opens"
    assert wait_until(page, "!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG), 5), "the dialog asks"
    assert dialog_forms(page) == [want], f"listing the form: {dialog_forms(page)}"
    assert page.locator(LEAVING_DIALOG + " .dialog-go").inner_text().strip() == SIGN_OUT[case.lang], "its Sign out"
    assert focused(page, LEAVING_DIALOG + " .dialog-stay"), "the focus on Stay"
    page.locator(LEAVING_DIALOG + " .dialog-stay").click()
    assert not dialog_open(page), "Stay closes it"
    page.wait_for_timeout(300)
    assert page.evaluate("state.me && state.me.user && state.me.user.name") == "operator", "still signed in"
    assert not page.evaluate("document.getElementById('login-dialog').open"), "no sign-in asked"
    show_view(page, "tiles")
    form = open_vwt(page, room)
    assert value(page, room, "rf_address") == OTHER_ADDRESS, "the draft kept"

    sign_out(page)
    assert wait_until(page, "!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG), 5), "the dialog asks again"
    page.locator(LEAVING_DIALOG + " .dialog-go").click()
    assert wait_until(page, "document.getElementById('login-dialog').open", 5), "signed out"
    assert not dialog_open(page), "the dialog gone"
    assert not page.evaluate("MassimoParts.leaving.changes()"), "the draft dropped"

    sign_in(page, "operator", OPERATOR_PASSWORD)
    expert(page)
    open_vwt(page, room)
    loaded(page)
    assert value(page, room, "rf_address") == stored[1], "the stored address, signed in again"
    sign_out(page)
    assert wait_until(page, "document.getElementById('login-dialog').open", 5), "without changes, Sign out at once"
    assert not dialog_open(page), "no dialog"

    # a save that goes through while the question is open: nothing is lost
    # any more, and the sign-out goes on
    sign_in(page, "operator", OPERATOR_PASSWORD)
    form, _ = unsaved(page, room)
    held, sent = [], []
    hold(page, room["path"] + "/config", "PUT", held, sent)
    try:
        form.locator("button[type=submit]").click()
        assert wait_held(page, held), "the PUT is sent"
        sign_out(page)
        assert wait_until(page, "!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG), 5), "the dialog asks while it saves"
        for route in held:
            route.fulfill(status=200, content_type="application/json", body="{}")
        assert wait_until(page, "document.getElementById('login-dialog').open", 5), "saved: the sign-out goes on"
        assert not dialog_open(page), "the dialog gone"
    finally:
        unhold(page, room["path"] + "/config", held)
    assert seen == [], f"no browser prompt: {seen}"


def typed_in_a_tile(page):
    """The first room with a thermostat, its configuration open and a value
    typed in it, the focus there; its id and its tile."""
    room = first_thermostat_room(page)["id"]
    tile = page.locator('.room[data-id="%s"]' % room)
    tile.locator(".tile-cog").click()
    field = tile.locator(".config-body form input:visible").first
    # the room's name, or the first temperature where the configuration opens on another tab
    field.fill("19.5" if field.get_attribute("type") == "number" else "Typed")
    return room, tile


# the disk of unsaved changes on the corner of the cube in a Cube card's head
HEAD_DISK = "!!document.querySelector('.cube-card header .card-cube .card-disk')"


def head_drawing(page, serial="KEQ0000100"):
    """What of a Cube card's head and of what follows it the disk must not
    move, and what the head draws: the head's height, the signs' symbols
    and width, and, with an open card, the first room tile's distance from
    the head's top."""
    return page.evaluate("""(serial) => {
      const card = document.querySelector(`.cube-card[data-cube="${serial}"]`);
      const head = card.querySelector(':scope > header').getBoundingClientRect();
      const signs = card.querySelector('.card-signs');
      const room = card.classList.contains('open') ? card.querySelector('.card-rooms .room') : null;
      return {
        head: head.height,
        room: room ? room.getBoundingClientRect().top - head.top : null,
        signs: [...signs.querySelectorAll('use')].map((u) => u.getAttribute('href')),
        width: signs.getBoundingClientRect().width,
      };
    }""", serial)


def disk_on_the_cube(page, tone):
    """The card's disk, in the tone, lies over the lower right corner of the
    cube's icon, drawn over no other part of the head's layout, and is not
    among the signs; hidden from a screen reader as the signs are."""
    disk = page.locator(".cube-card header .card-cube .card-disk")
    assert wait_until(page, "!!document.querySelector('.cube-card header .card-cube .card-disk.tone-%s')" % tone, 5), "the disk, " + tone
    assert disk.count() == 1 and disk.get_attribute("aria-hidden") == "true"
    assert disk.locator("use").get_attribute("href") == "#icon-disk"
    assert disk.evaluate("(e) => getComputedStyle(e).position") == "absolute", "takes no room"
    icon, over = boxes(page, ".cube-card header .card-cube .cube-icon", disk)
    right, bottom = icon["x"] + icon["width"], icon["y"] + icon["height"]
    assert over["x"] < right < over["x"] + over["width"] and over["y"] < bottom < over["y"] + over["height"], f"on the corner: {icon} {over}"
    assert page.locator(".cube-card .card-signs use[href^='#icon-disk']").count() == 0, "not among the signs"


@pytest.mark.cases("390-de", "1100-en")
def test_the_disk_in_a_cards_head_moves_nothing(page, case):
    """A name typed on a tile and left: the disk comes onto the cube's
    corner, amber; the head is as high as before, the first room tile where
    it was and the signs as they were; Reset takes the disk away."""
    assert wait_until(page, "!!document.querySelector('.cube-card.open .card-rooms .room')", 10), "the card open"
    assert wait_until(page, "!!document.querySelector('.cube-card header .mode-sign, .cube-card header .mode-badge')", 10), "the mode"
    _, tile = typed_in_a_tile(page)
    before = head_drawing(page)
    assert not page.evaluate(HEAD_DISK), "no disk while the user is in the form"
    page.evaluate("document.activeElement.blur()")
    assert wait_until(page, "!!document.querySelector('.room .tile-head use[href=\\'#icon-disk-small\\']')", 5), "unsaved: the tile's disk"
    frames(page)
    after = head_drawing(page)
    assert (after["head"], after["room"]) == (before["head"], before["room"]), f"the head's height and the first tile's place: {before} {after}"
    assert after == before, f"the signs as they were: {before} {after}"
    disk_on_the_cube(page, "warn")
    tile.locator(".config-body form .form-reset:visible").click()
    assert wait_until(page, "!" + HEAD_DISK, 5), "reset: gone"
    assert head_drawing(page) == before


@pytest.mark.cases("390-de", "1100-en")
def test_the_disk_on_a_closed_cards_cube(page, case, watch):
    """With the card closed, Cube settings left unsaved: amber on the cube,
    red after a failed save, gone once saved; the head as high and its signs
    as they were all along."""
    assert wait_until(page, "!!document.querySelector('.cube-card.open .card-rooms .room')", 10), "the card open"
    page.locator(".cube-card[data-cube='KEQ0000100'] .card-fold").click()
    assert wait_until(page, "!!document.querySelector('.cube-card:not(.open) .cube-lines li')", 10), "closed"
    assert wait_until(page, "!!document.querySelector('.cube-card header .mode-sign, .cube-card header .mode-badge')", 10), "the mode"
    before = head_drawing(page)

    def closed_with(tone):
        show_view(page, "tiles")
        disk_on_the_cube(page, tone)
        assert head_drawing(page) == before, "the head is drawn as without the disk, " + tone

    panel, form = open_cube_panel(page)
    form.locator("input[name=name]").fill("Typed name")
    leave(page)
    wait_save(page, form, [False, True, False, "warn"], "left")
    closed_with("warn")

    failing = [True]

    def answer(route):
        if route.request.method != "PUT":
            route.continue_()
        elif failing[0]:
            route.fulfill(status=400, content_type="application/json", body=json.dumps({"error": REFUSED}))
        else:
            route.fulfill(status=200, content_type="application/json", body="{}")

    safe_route(page, CUBE_PATH, answer)
    try:
        panel, form = open_cube_panel(page)
        watch.expected.append(("/cubes/KEQ0000100", 400))
        form.locator("button[type=submit]").click()
        wait_save(page, form, [False, True, False, "bad"], "refused")
        closed_with("bad")
        failing[0] = False
        panel, form = open_cube_panel(page)
        form.locator("button[type=submit]").click()
        wait_save(page, form, [True, False, False, "ok"], "saved")
        show_view(page, "tiles")
        assert wait_until(page, "!" + HEAD_DISK, 5), "saved: gone"
        assert head_drawing(page) == before
    finally:
        page.unroute(CUBE_PATH)


@pytest.mark.cases("390-de", "1100-en")
def test_the_cards_disk_while_the_server_is_gone(page, case, watch):
    """The server gone: the card's disk is greyed by its colour and stays
    opaque, so that the cube does not show through its background."""
    assert wait_until(page, "!!document.querySelector('.cube-card.open .card-rooms .room')", 10), "the card open"
    typed_in_a_tile(page)
    page.evaluate("document.activeElement.blur()")
    assert wait_until(page, HEAD_DISK, 5), "unsaved"
    drawn = """(() => { const s = getComputedStyle(document.querySelector('.cube-card header .card-disk'));
      return [s.color, s.opacity, s.filter, s.backgroundColor]; })()"""
    head = css_colour(page, "--card-head")
    assert page.evaluate(drawn) == [css_colour(page, "--warn-mark"), "1", "none", head], "amber"
    watch.expected.append(("/healthz", 503))
    safe_route(page, "**/healthz", lambda route: route.fulfill(status=503, body="gone"))
    try:
        page.evaluate("checkVersion()")
        assert wait_until(page, "document.body.classList.contains('server-down')", 5), "gone"
        assert page.evaluate(drawn) == [css_colour(page, "--muted"), "1", "none", head], "greyed, opaque"
    finally:
        page.unroute("**/healthz")


@pytest.mark.cases("390-de")
def test_the_press_that_leaves_a_form_is_not_lost(page, case):
    """A name typed on a tile, then a press on the tile's plus button: the
    button stays under the pointer until it is let go, and the temperature
    is sent. The card's disk takes no room (D20-A), so the test's own rule
    makes the card's head grow where its disk comes, as a sign that wraps it
    would."""
    # on style.css's sheet: the page's security policy refuses a <style> element
    page.evaluate("""() => { const sheet = [...document.styleSheets].find((s) => s.href && s.href.includes('style.css'));
      sheet.insertRule('.cube-card-head:has(.card-disk) { padding-bottom: 48px; }', sheet.cssRules.length); }""")
    room, tile = typed_in_a_tile(page)
    sent = []
    safe_route(page, f"**/api/v1/cubes/KEQ0000100/rooms/{room}/setpoint", lambda route: (sent.append(1), route.fulfill(status=200, content_type="application/json", body="{}")))
    plus = tile.locator(".step-plus")
    plus.scroll_into_view_if_needed()
    box = plus.bounding_box()
    page.mouse.move(box["x"] + box["width"] / 2, box["y"] + box["height"] / 2)
    page.mouse.down()
    # two frames, in which a form left at once would be drawn with its disks
    frames(page)
    held = plus.bounding_box()
    page.mouse.up()
    assert held["y"] == box["y"], "the button stays where it was pressed"
    page.clock.run_for(2500)
    assert wait_until(page, HEAD_DISK, 5), "then the form is unsaved"
    assert plus.bounding_box()["y"] > box["y"], "the rule moves the button once the disk has come"
    assert settled(page, lambda: len(sent), lambda n: n > 0, 5)[0], "the temperature is sent"


@pytest.mark.cases("390-de")
@pytest.mark.parametrize("how", ["tab", "elsewhere", "disabled", "script"])
def test_a_form_left_is_unsaved_however_it_is_left(page, case, how):
    """The form is unsaved once it is left: by a key; by a middle press,
    which brings no click; by a press on a button that is disabled while it
    is held, which gets neither a mouseup nor a click; and by a script,
    with no press."""
    room, tile = typed_in_a_tile(page)
    assert not page.evaluate(HEAD_DISK), "no disk while the user is in the form"
    if how == "tab":
        for _ in range(12):
            page.keyboard.press("Tab")
            if not page.evaluate("!!document.activeElement.closest('.config-body form')"):
                break
    elif how == "script":
        page.evaluate("document.activeElement.blur()")
    elif how == "elsewhere":
        box = tile.locator(".room-name").bounding_box()
        page.mouse.move(box["x"] + 2, box["y"] + 2)
        page.mouse.down(button="middle")
        page.mouse.up(button="middle")
    else:
        plus = tile.locator(".step-plus")
        plus.scroll_into_view_if_needed()
        box = plus.bounding_box()
        page.mouse.move(box["x"] + box["width"] / 2, box["y"] + box["height"] / 2)
        page.mouse.down()
        plus.evaluate("(b) => { b.disabled = true; }")
        page.mouse.up()
    page.clock.run_for(100)
    assert wait_until(page, HEAD_DISK, 5), "unsaved"


@pytest.mark.parametrize("how", ["link", "sign out"])
def test_a_press_in_the_menu_that_leaves_a_form_is_taken(new_context, case, watch, guard, how):
    """A name typed on a tile, then a press in ☰, open without the focus
    having left the form, so that this press is what leaves it: on a page's
    link the page is shown, and nothing is asked, moving inside the page
    drops nothing; on Sign out the question on unsaved changes comes up."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    _, tile = typed_in_a_tile(page)
    field = tile.locator(".config-body form input:visible").first
    typed = field.input_value()
    page.evaluate("document.getElementById('nav-menu').open = true")
    assert page.evaluate("!!document.activeElement.closest('.config-body form')"), "the focus still in the form"
    page.locator("#menu-me" if how == "link" else "#menu-logout").click()
    if how == "link":
        page.locator("#me").wait_for(state="visible")
        assert not dialog_open(page), "nothing asked"
        show_view(page, "tiles")
        assert field.input_value() == typed, "the draft is there on coming back"
    else:
        assert wait_until(page, "!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG), 5), "the dialog asks"
        assert len(dialog_forms(page)) == 1, f"listing the form: {dialog_forms(page)}"
    assert page.evaluate("MassimoParts.leaving.changes()"), "the draft kept"
