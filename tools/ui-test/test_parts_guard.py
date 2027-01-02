# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The guard of the page's parts (AP UiParts, Block 3): data that comes
in with nothing changed takes nothing away from what the user holds.

REGIONS is the page cut into its regions, each with the containers it
lives in and its views: how a user brings it on screen and opens what it
has to open (a menu, a panel, a form). Every region of the page is a
part since AP UiParts' Block 15, and every one is checked.

For a region, in each of its views and around each data
source of SOURCES and of its own (Region.sources: the page shown again,
or the stream's server events of the kinds named, each dispatched on the
page's stream, whose reads the guard waits for until their requests have
answered, or the settings applied again, as when the user's arrive from
the server, applyStoredSettings()), applied with the data as it was (GUARD_JS, round):

1. identity: every element a user can hold (a button, a field, a
   summary, a link, a details, anything with a tabindex) shown in the
   region is the same element afterwards, still in the document;
2. open: every details that was open is open;
3. typed: every field shown that takes text, a number, a date or a
   time holds the value typed into it;
4. focus: the element of the region that had the focus has it;

and checks 1 to 3 once more after the focus has left the region, where
a redraw put off while the user was in it comes. Typing sets the value
and sends an input event, as a key does, never a change event, Enter or
a click on a button: nothing is saved. Every request other than a GET
is refused and counted during the whole test, and the test fails on
one: the guard sends nothing to the Cube and changes nothing in the
server's store (Writes says the one exception, outside the rounds).

The parts mounted with nothing a user can hold are no region: the
expert's reads' times, the certificate's line under the header, the open
server's banner; nor is the leaving dialog, modal and drawn by no data
source while it is open.

The guard runs in two of the suite's four cases, 1100 px in English and
390 px in German (GUARD_CASES, D176-D): each width once and each
language once, since a width changes what is shown and a language
changes no element. In the other two its tests are deselected as the
suite is collected (the mark cases, conftest.py), so that none loads a
page only to be skipped (AP TestSpeed, D9-A). In CI that is in the jobs
of 1100-en and 390-de, its tests dealt to the case's three shards one by
one, by the region's index modulo 3 (conftest.py, SHARDED_BY_TEST; AP
SteadyTests, Block 22), each shard's on a worker beside the other files.
"""
import json
import os
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
from typing import Callable

import pytest

from helpers import (CUBES, answer_invented_cube, configured_only, card_dots, LOG_ALERT_A, LOG_ALERT_B, LOG_CMD, LOG_CMD_LINE, QUIET_JS, STATE_EVENTS_JS, RepairStub, StubLog, answered, choose_dots, dots_button, log_lines,
                     open_fold, open_main_menu, reads_of, safe_route, scaled_ms, scrolled_to, show_view, stub_log_command, wait_until, expert, GUARD_IG,
                     IG_STUB, IG_USER, INTEGRATION_USERS, REQ_STUB, long_page, open_house, stub_unstored_detail)

# The cases the guard runs in (D176-D); in the others its tests are
# deselected at collection (D9-A).
GUARD_CASES = ("1100-en", "390-de")
pytestmark = pytest.mark.cases(*GUARD_CASES)


@dataclass(frozen=True)
class View:
    """One state of a region: a name for the messages, the function that
    brings it about from wherever the page is, and, where the default
    does not fit, the element given the focus (a CSS selector within the
    region)."""

    name: str
    show: Callable
    focus: str = ""


@dataclass(frozen=True)
class Region:
    """A region of the page: the CSS selectors of its containers, the
    elements inside them that belong to another region (exclude), its
    views, and
    the data sources of its own beside SOURCES (sources), by their
    names in GUARD_JS's run, and what is undone once its views are done
    (after: a stub's routes)."""

    name: str
    containers: tuple
    views: tuple = ()
    exclude: str = ""
    sources: tuple = ()
    after: Callable | None = None


# --- how the regions are shown ------------------------------------------
#
# A view's loads come back before the guard marks it: answered of
# helpers.py, after the last step of its showing.

def tile(page, n=0):
    return page.locator("#rooms .room").nth(n)


def on_rooms(page):
    """Rooms shown, with what the view before opened there closed: an
    open menu would lie over the next one's summary (Escape closes the
    menus, the holiday form and the House panel)."""
    if not page.locator("#rooms").is_visible():
        show_view(page, "tiles")
    page.keyboard.press("Escape")


def rooms_menu(page):
    on_rooms(page)
    tile(page).locator(".tile-head > details.menu > summary").click()


def rooms_more(page):
    on_rooms(page)
    tile(page).locator(".more-sum").click()


def rooms_problems(page):
    on_rooms(page)
    room = page.locator("#rooms .room", has=page.locator(".room-problems details.problems")).first
    room.locator(".room-problems .problems-sum").click()


def rooms_set_list(page):
    """A tile's SET list open (AP RoomsPage v1.0, Block 6), its field and
    its entries."""
    on_rooms(page)
    tile(page).locator(".set-open").click()
    tile(page).locator(".set-pop .set-item").first.wait_for(state="visible")


def rooms_holiday_and_devices(page):
    on_rooms(page)
    tile(page).locator(".more-sum").click()
    tile(page).locator(".more-menu .menu-holiday").click()
    tile(page).locator(".vacation-panel").wait_for(state="visible")
    tile(page, 1).locator(".tile-info").click()
    tile(page, 1).locator(".devices .device").first.wait_for(state="visible")


def rooms_device_menu(page):
    """A tile's device list open and its first device's menu ⋯ open (AP
    Dropdowns v1.3, Block 13): New batteries where offered, Lock, Repair…."""
    on_rooms(page)
    room = tile(page, 1)
    if not room.locator(".devices .device").first.is_visible():
        room.locator(".tile-info").click()
    device = room.locator(".devices .device:not(.virtual)").first
    device.wait_for(state="visible")
    if device.locator("details.dots").get_attribute("open") is None:
        dots_button(device).click()
    device.locator(".repair-open").wait_for(state="visible")


def rooms_virtual(page):
    on_rooms(page)
    expert(page)
    room = tile(page, 2)
    room.locator(".tile-info").click()
    room.locator(".devices .device.virtual form.vwt-settings").wait_for(state="visible")
    answered(page)  # the virtual thermostat's settings load and fill the form


def room_config(tab):
    def show(page):
        on_rooms(page)
        room = tile(page)
        if room.locator(".config-area .config-tabs").count() == 0:
            room.locator(".tile-cog").click()
            room.locator(".config-area .config-tabs").wait_for(state="visible")
        room.locator(f".config-tabs [role=tab][data-tab={tab}]").click()
        answered(page)
    return show


def config_devices_menu(page):
    """A tile's configuration, tab Devices, the first device's menu ⋯ open
    (AP Dropdowns v1.3, Block 13): Remove from the Cube."""
    room_config("devices")(page)
    device = tile(page).locator(".config-area .cfg-device").first
    device.wait_for(state="visible")
    if device.locator("details.dots").get_attribute("open") is None:
        dots_button(device).click()
    device.locator(".remove-device").wait_for(state="visible")
    answered(page)


# A device without a room, as GET …/devices gives one the original
# software paired and never put into a room: the fixture has none, and one
# joins only through pairing, a write to the fake Cube.
UNLISTED_STUB = {"rf_address": "0a0f01", "type": "radiator_thermostat", "name": "", "room_id": 0, "serial": "MEQ0000901",
                 "unlisted": True, "reported": False}


def with_unlisted(devices):
    """GET …/devices as the server answers it, and UNLISTED_STUB."""
    return (devices or []) + [UNLISTED_STUB]


def unlisted_form(page):
    """The devices without a room with UNLISTED_STUB, GET …/devices
    answered with the server's answer and it at every load, and its form
    that puts it into a room open."""
    on_rooms(page)
    reads_of(page).change("**/api/v1/cubes/*/devices?devices=real", with_unlisted)
    stub_unstored_detail(page, UNLISTED_STUB["serial"])
    page.evaluate("loadRooms()")
    row = page.locator(".unlisted .device[data-rf='0a0f01']")
    row.wait_for(state="visible")
    choose_dots(row, ".put-open")
    row.locator("form input[name=name]").wait_for(state="visible")
    answered(page)


def unlisted_menu(page):
    """The devices without a room with UNLISTED_STUB, its row's menu ⋯ open
    (AP Dropdowns v1.3, Block 13), the form closed."""
    on_rooms(page)
    reads_of(page).change("**/api/v1/cubes/*/devices?devices=real", with_unlisted)
    stub_unstored_detail(page, UNLISTED_STUB["serial"])
    page.evaluate("loadRooms()")
    row = page.locator(".unlisted .device[data-rf='0a0f01']")
    row.wait_for(state="visible")
    if row.locator("form").count() > 0:  # the view before left the form open
        row.locator("form .form-cancel").click()
    if row.locator("details.dots").get_attribute("open") is None:
        dots_button(row).click()
    row.locator(".remove-device").wait_for(state="visible")
    answered(page)


def unlisted_question(page):
    """The device without a room, its Remove from the Cube asking under ⋯."""
    on_rooms(page)
    reads_of(page).change("**/api/v1/cubes/*/devices?devices=real", with_unlisted)
    stub_unstored_detail(page, UNLISTED_STUB["serial"])
    page.evaluate("loadRooms()")
    row = page.locator(".unlisted .device[data-rf='0a0f01']")
    row.wait_for(state="visible")
    if row.locator("form").count() > 0:
        row.locator("form .form-cancel").click()
    choose_dots(row, ".remove-device")
    row.locator(".confirm-box").wait_for(state="visible")
    answered(page)


# A repair's preview, as GET …/repair/… answers one with something to
# send: the fixture's previews mostly have nothing to do, and a listing
# asks for a name only for a device the Cube's list lacks. A run is a
# POST, which Writes refuses.
REPAIR_STUB = {"plan": "plan-guard", "radiograms": 2, "duty_cost_pct": 2.5, "slots": 2, "held_slots": 0, "resets": 0, "wakeups": 1,
               "metadata": False, "notes": [], "budget": {"duty_cycle_pct": 3, "free_memory_slots": 50, "updated_at": "2026-11-15T10:00:00Z"},
               "steps": [{"what": "link", "device": "0a0101", "room": 1, "lines": ["s:AAAA", "s:BBBB"]}]}
LISTING_STUB = {"from": 0, "to": 1, "listed": False, "new_room": False, "name": "Bath radiator thermostat 1", "room_name": "Bath",
                "type": "radiator_thermostat"}


def stub_repairs(page):
    """Answers every GET of a repair's preview with REPAIR_STUB, a
    listing's as of a device the Cube's list lacks, once per page
    (RepairStub); the other methods go on to Writes."""
    if getattr(page, "_guard_repairs", False):
        return
    previews = {key: dict(REPAIR_STUB, action=key, details={}) for key in ("reset", "master", "relink", "unlink-relink", "config", "place")}
    previews["list"] = dict(REPAIR_STUB, action="list", details=LISTING_STUB)
    RepairStub(page, previews, runs=False)
    page._guard_repairs = True


def ask_run(item):
    """Run… of a repair's item clicked: its question open in its place."""
    item.locator(".repair-run").wait_for(state="visible")
    item.locator(".repair-run").click()
    item.locator(".confirm-box").wait_for(state="visible")


def rooms_repair_tile(page):
    """A room's repairs open under its tile from ⋯ (stub_repairs), the
    re-link's question open."""
    stub_repairs(page)
    on_rooms(page)
    room = tile(page)
    if room.locator(".repair-box:not(.hidden)").count() == 0:
        room.locator(".tile-head > details.menu > summary").click()
        room.locator(".menu-repair").click()
    ask_run(room.locator(".repair-box .repair-item[data-repair=relink]"))
    answered(page)


def rooms_repair_device(page):
    """A device's repairs open under its row in its tile's device list
    (stub_repairs), its listing's name there for the guard to type and its
    question open."""
    stub_repairs(page)
    on_rooms(page)
    room = tile(page)
    if not room.locator(".devices .device").first.is_visible():
        room.locator(".tile-info").click()
    device = room.locator(".devices .device:not(.virtual)").first
    device.wait_for(state="visible")
    if device.locator(".repair-box:not(.hidden)").count() == 0:
        choose_dots(device, ".repair-open")
    item = device.locator(".repair-item[data-repair=list]")
    item.locator("input[name=name]").wait_for(state="visible")
    ask_run(item)
    answered(page)


def house_panel(page):
    on_rooms(page)
    open_house(page)


def cube_choice(page):
    """Cube settings' choice of the Cube open: a second Cube listed in the
    page's reads, the choice being there with several."""
    if not getattr(page, "_guard_two", False):
        answer_invented_cube(page, "KEQ0000200")
        reads_of(page).change(CUBES, lambda cubes: cubes + [dict(configured_only(cubes)[0], serial="KEQ0000200", name="Second")])
        page._guard_two = True
        page.evaluate("loadCubes()")
    if not page.locator("#cube-page").is_visible():
        show_view(page, "cube")
    answered(page)
    if page.locator(".page-cube").get_attribute("open") is None:
        page.locator(".page-cube > summary").click()
    page.locator(".page-cube .menu-items").wait_for(state="visible")


def header_problems(page):
    """Every Cube's problem list open in the header's pile, with a
    device, the settings and the Cubes found in it (stub_cubes): the fault
    of AP UiParts Block 6."""
    stub_cubes(page)
    on_rooms(page)
    page.locator("#cube-problems .problems-sum").click()
    page.locator("#cube-problems .problems-list").wait_for(state="visible")


def pile_refreshed(page):
    """The pile's list open after its Refresh now, which polls and leaves
    it open (AP GlobalMenu, Block 12), the poll come back."""
    header_problems(page)
    page.locator("#cube-problems .refresh-now").click()
    assert wait_until(page, "!document.querySelector('#cube-problems .refresh-now').disabled", 5), "the poll came back"
    page.locator("#cube-problems .problems-list").wait_for(state="visible")


def main_menu(page):
    on_rooms(page)
    open_main_menu(page)


KEPT_OPEN = json.dumps({"mode": "open", "user": None, "role": None, "capabilities": [], "setup": True, "kept_open": True})


def kept_open(page):
    """GET /api/v1/me stubbed as an open server kept open for the rest of
    the test (AP FirstOwner): no card asks, the banner and ☰ offer the
    owner; who is in read again (the regions' source loadMe()) reads the
    stub again."""
    safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=200, content_type="application/json", body=KEPT_OPEN))
    page.evaluate("() => loadMe()")


def main_menu_open_server(page):
    """☰ open on an open server kept open, the focus on Create the owner…."""
    kept_open(page)
    main_menu(page)
    page.locator("#menu-owner").focus()


def open_banner(page):
    """The open server's warning on a server kept open, the focus on its
    Create the owner…."""
    kept_open(page)
    on_rooms(page)
    page.locator("#open-banner-create").focus()


def told_failed_sign_ins(me):
    """GET /api/v1/me as the server answers it, with two failed sign-ins
    on the user's name."""
    return dict(me, failed_sign_ins=[{"id": 990102, "time": "2026-11-15T10:01:00Z", "remote": "192.0.2.10"},
                                     {"id": 990101, "time": "2026-11-15T10:00:00Z", "remote": "192.0.2.11"}])


def failed_sign_ins_notice(page):
    """The notice of the failed sign-ins on the token's user's name (AP
    FailedSignIns v1.0), two told (told_failed_sign_ins), which who is in
    read again (loadMe(), one of SOURCES) tells too."""
    reads_of(page).change("**/api/v1/me", told_failed_sign_ins)
    on_rooms(page)
    page.evaluate("() => { loadMe(); }")
    page.locator("#failed-sign-ins li button").first.wait_for(state="visible")


def told_factor_resets(me):
    """GET /api/v1/me as the server answers it, with two resets of the
    user's second factor."""
    return dict(me, factor_resets=[{"id": 990202, "time": "2026-11-15T10:01:00Z", "by": "olga"},
                                   {"id": 990201, "time": "2026-11-15T10:00:00Z"}])


def factor_reset_notice(page):
    """The notice of a reset of the token's user's second factor (AP
    SecondFactor v1.8), two told (told_factor_resets), which who is in
    read again (loadMe(), one of SOURCES) tells too."""
    reads_of(page).change("**/api/v1/me", told_factor_resets)
    on_rooms(page)
    page.evaluate("() => { loadMe(); }")
    page.locator("#factor-reset li button").first.wait_for(state="visible")


def told_factor_missing(me):
    """GET /api/v1/me as the server answers it, the user's role requiring
    a second factor that it has not."""
    return dict(me, user=dict(me["user"], second_factor_required=True, second_factor=False, has_password=True))


def factor_missing_notice(page):
    """The notice of a second factor still to set up (AP SecondFactor
    v1.8), told by who is in (told_factor_missing), which a read of it
    again (loadMe(), one of SOURCES) tells too."""
    reads_of(page).change("**/api/v1/me", told_factor_missing)
    on_rooms(page)
    page.evaluate("() => { loadMe(); }")
    page.locator("#factor-missing-setup").wait_for(state="visible")


def kept_changes_notice(page):
    """The notice of the changes a sign-in did not save (AP SteadyTests
    v2.5, Block 18), two told for the token's user as the settings' read
    after a sign-in tells them (MassimoParts.signIn.keptNotice), which
    writes the browser's storage alone."""
    on_rooms(page)
    page.evaluate("""() => MassimoParts.signIn.keptNotice('user:' + state.me.user.name, [
      { what: 'setting', name: 'lang', value: 'de', why: 'superseded' },
      { what: 'rule', name: 'window_open', value: { on: true, after_min: 30 }, why: 'dropped' },
    ])""")
    page.locator("#kept-changes-hide").wait_for(state="visible")


def users_open_server(page):
    """System settings → Users on an open server kept open (AP FirstOwner,
    Block 4): the section of its own instead of the list, the focus on
    Create the owner…. Who is in read again (loadMe(), one of SOURCES)
    reads the stub of a server kept open, which asks for no owner: no card
    opens over the view, as in the other views of an open server."""
    kept_open(page)
    system(page)
    page.locator("#users-create-owner").wait_for(state="visible")
    page.locator("#users-create-owner").focus()


def users_keep_open_switch(page):
    """The same section, the focus on the switch that undoes keep open,
    shown while the server is kept open."""
    page.locator("#keep-open-switch").wait_for(state="attached")  # the switch's input, drawn under its slider
    page.locator("#keep-open-switch").focus()


def users_open_listed(page):
    """The same section with an integration's users listed (AP
    AccessEnds, D7), the users' read answered with them from now on and
    read again, the focus on Open Integrations under them."""
    reads_of(page).change("**/api/v1/users", lambda body: INTEGRATION_USERS)
    page.evaluate("() => MassimoParts.users.load()")
    page.locator("#users-open-integrations").wait_for(state="visible")
    page.locator("#users-open-integrations").focus()


def main_menu_item(page):
    """☰ open, the focus moved onto System settings' entry."""
    main_menu(page)
    page.locator("#menu-system").focus()


def home_notice(page):
    """The page where the server lists no Cube: the one state the notice
    shows in, a Cube that is not connected saying so in its card."""
    safe_route(page, "**/api/v1/cubes", lambda route: route.fulfill(status=200, content_type="application/json", body="[]"))
    page.evaluate("loadCubes()")
    assert wait_until(page, "!document.getElementById('home-notice').classList.contains('hidden')", 10), "the notice shows"
    loaded(page)
    answered(page)


def system(page):
    if not page.locator("#system").is_visible():
        show_view(page, "system")
    answered(page)


# The fake Cube's fixture lists nothing in a Cube's problem list until
# its open window is five minutes old, and finds no Cube until a search,
# which is a POST. The Cubes' views and the header's therefore answer
# GET /api/v1/cubes with the server's answer and, from the start, a
# device with a low battery, a line of the settings file that differs,
# an address found elsewhere and a proxy that does not listen on the
# fake Cube, and a Cube and a Massimo proxy found on the network, the
# Cube outside this machine's networks: the same answer at every load,
# so that the data stay as they were.
CUBES_STUB = {
    "problems": [{"rf_address": "0a0101", "type": "radiator_thermostat", "name": "Radiator", "room": "Kitchen", "serial": "MEQ0000101",
                  "reported": True, "state": {"error": False, "battery_low": True, "link_error": False}}],
    "file_differs": [{"field": "name", "variable": "MASSIMO_CUBE_KEQ0000100_NAME", "file": "File name", "store": "Fake Cube"}],
    "found_elsewhere": {"address": "192.0.2.24:62910", "configured": "192.0.2.23:62910", "since": "2026-11-14T08:00:00+01:00"},
    "proxy_failing": [{"addr": "192.0.2.10:62910", "error": "bind: cannot assign requested address", "since": "2026-11-13T08:00:00+01:00",
                       "next_try": "2026-11-13T08:02:30+01:00", "tries": 9}],
}
FOUND_STUB = [
    {"serial": "KEQ0000300", "kind": "cube", "configured": False, "address": "192.168.0.222", "rf_address": "0a0301", "firmware": "1.1.3",
     "dhcp": False, "other_network": True, "found_at": "2026-11-14T08:00:00+01:00", "last_seen": "2026-11-14T08:00:00+01:00"},
    {"serial": "KEQ0000400", "kind": "proxy", "configured": False, "address": "192.0.2.40", "rf_address": "0a0401", "firmware": "",
     "serves": "KEQ0000300", "host": {"name": "other", "url": "http://192.0.2.40:8080"},
     "found_at": "2026-11-14T08:00:00+01:00", "last_seen": "2026-11-14T08:00:00+01:00"},
]


def stub_cubes(page):
    """Answers GET /api/v1/cubes with CUBES_STUB and FOUND_STUB, once per
    page, and loads the list."""
    if getattr(page, "_guard_cubes", False):
        return
    reads = reads_of(page)
    reads.cube("KEQ0000100", **CUBES_STUB)
    for found in FOUND_STUB:
        reads.found(found)
    # The Apartments card reads the rooms of every Cube listed: the Cubes found
    # are not served here, and their rooms would answer 404 (a console error).
    safe_route(page, "**/api/v1/cubes/{KEQ0000300,KEQ0000400}/rooms", lambda route: route.fulfill(status=200, content_type="application/json", body="[]"))
    page._guard_cubes = True
    page.evaluate("loadCubes()")
    answered(page)


def cubes_closed(page):
    stub_cubes(page)
    system(page)
    page.locator("#cubes-list .cube-panel").first.wait_for()


def cubes_open(page):
    cubes_closed(page)
    page.keyboard.press("Escape")  # an open problem list lies over the head at 390 px
    panel = page.locator("#cubes-list .cube-panel").first
    if panel.get_attribute("open") is None:
        panel.locator(":scope > summary .cube-head-who").click()
    panel.locator(".cube-form").wait_for(state="visible")
    answered(page)


def cubes_problems(page):
    """A closed Cube's problem list open: the fault the owner reported."""
    cubes_closed(page)
    panel = page.locator("#cubes-list .cube-panel").first
    if panel.get_attribute("open") is not None:
        panel.locator(":scope > summary .cube-head-who").click()
    panel.locator(":scope > summary .cube-pill .problems-sum").click()
    panel.locator(":scope > summary .cube-pill .problems-list").wait_for(state="visible")


def cubes_repair(page):
    """A Cube's panel open with its repairs open (stub_repairs), the
    reset's question open."""
    stub_repairs(page)
    cubes_open(page)
    panel = page.locator("#cubes-list .cube-panel").first
    if panel.locator(".repair-box:not(.hidden)").count() == 0:
        choose_dots(panel, ".repair-open", own=True)
    ask_run(panel.locator(".repair-box .repair-item[data-repair=reset]"))
    answered(page)


def cube_page_repair(page):
    """Cube settings with the Cube's repairs open (stub_repairs), the
    reset's question open."""
    stub_repairs(page)
    cube_page(page)
    panel = page.locator("#cube-page-body .cube-panel")
    if panel.locator(".repair-box:not(.hidden)").count() == 0:
        choose_dots(panel, ".repair-open", own=True)
    ask_run(panel.locator(".repair-box .repair-item[data-repair=reset]"))
    answered(page)


def cubes_menu(page):
    """A Cube's ⋯ in its head open (AP Dropdowns v1.3, Block 12), the panel closed: the box of its items among what the guard holds."""
    cubes_closed(page)
    page.keyboard.press("Escape")
    dots_button(page.locator("#cubes-list .cube-panel").first, own=True).click()


def cubes_reboot(page):
    """The Cube's Reboot asking from ⋯, the panel closed: the question is drawn in the head beside ⋯ (`.cube-asks`), as the panel's fold keeps no body."""
    cubes_closed(page)
    page.keyboard.press("Escape")
    panel = page.locator("#cubes-list .cube-panel").first
    choose_dots(panel, ".cube-reboot-btn", own=True)
    panel.locator(":scope > summary .confirm-box").wait_for()


def cubes_remove(page):
    """The Cube's Remove asking from ⋯, in place of Reboot's: one question shows at a time, the other kind drawn in the same place."""
    cubes_closed(page)
    page.keyboard.press("Escape")
    panel = page.locator("#cubes-list .cube-panel").first
    choose_dots(panel, ".remove-cube", own=True)
    panel.locator(":scope > summary .confirm-box").wait_for()


def cubes_found(page):
    cubes_closed(page)
    page.keyboard.press("Escape")
    fold = page.locator("#cubes-list .found-panel")
    if fold.get_attribute("open") is None:
        fold.locator(":scope > summary").click()
    lines = fold.locator(".found-lines")
    if lines.get_attribute("open") is None:
        lines.locator(":scope > summary").click()
    fold.locator(".cube-found-row").first.wait_for(state="visible")


def cube_page(page):
    stub_cubes(page)
    if not page.locator("#cube-page").is_visible():
        show_view(page, "cube")
    page.locator("#cube-page-body .cube-panel .cube-form").wait_for(state="visible")
    answered(page)


def cube_page_problems(page):
    cube_page(page)
    page.locator("#cube-page-body .cube-pill .problems-sum").click()
    page.locator("#cube-page-body .cube-pill .problems-list").wait_for(state="visible")


def cube_page_menu(page):
    """The Cube seen last's ⋯ in its head open on Cube settings."""
    cube_page(page)
    page.keyboard.press("Escape")
    dots_button(page.locator("#cube-page-body .cube-panel"), own=True).click()


def cube_page_reboot(page):
    """The Cube's Reboot asking from ⋯ on Cube settings."""
    cube_page(page)
    page.keyboard.press("Escape")
    panel = page.locator("#cube-page-body .cube-panel")
    choose_dots(panel, ".cube-reboot-btn", own=True)
    panel.locator(":scope > summary .confirm-box").wait_for()


def cube_page_remove(page):
    """The Cube's Remove asking from ⋯ on Cube settings."""
    cube_page(page)
    page.keyboard.press("Escape")
    panel = page.locator("#cube-page-body .cube-panel")
    choose_dots(panel, ".remove-cube", own=True)
    panel.locator(":scope > summary .confirm-box").wait_for()


def pairing_form(page):
    cube_page(page)
    choose_dots(page.locator("#cube-page-body .cube-panel"), ".pair-open", own=True)
    page.locator("#cube-page-body .cube-pairing .pairing-form").wait_for(state="visible")


# A device that joins while the Cube pairs, as GET …/pairing gives one:
# pairing starts only by a POST, a write to the fake Cube.
JOINED_STUB = {"type": "radiator_thermostat", "rf_address": "0a0f02", "serial": "MEQ0000902"}


def pairing_running(page):
    """The Cube seen last pairing on Cube settings, GET …/pairing answered as
    running for ten minutes more with JOINED_STUB at every load, its form
    there with a room chosen; the name the guard types."""
    until = (datetime.now(timezone.utc) + timedelta(minutes=10)).isoformat()
    reads_of(page).change("**/api/v1/cubes/*/pairing", lambda st: dict(st or {}, active=True, until=until, paired=[JOINED_STUB]))
    stub_unstored_detail(page, JOINED_STUB["serial"])
    cube_page(page)
    page.evaluate("MassimoParts.cubes.pairingEvent(state.serial)")
    form = page.locator("#cube-page-body .cube-pairing .pair-device[data-rf='0a0f02'] form")
    form.wait_for(state="visible")
    assert wait_until(page, "document.querySelectorAll(\"#cube-page-body .pair-device select[name=room] option\").length > 1", 5), "the rooms offered"
    form.locator("select[name=room]").select_option(index=1)
    answered(page)


def users(page):
    system(page)
    panel = page.locator(".user-panel[data-name='operator']")
    if not panel.evaluate("(d) => d.open"):  # open already in a view before
        panel.locator("> summary").click()
    assert wait_until(page, "document.querySelectorAll(\".user-panel[data-name='operator'] .user-tokens li\").length >= 1", 5), \
        "the operator's tokens are listed"
    # New API key's fold open, so that its fields are among those the guard types into (AP Dropdowns v1.3, Block 9)
    open_fold(page, ".user-panel[data-name='operator'] .key-new")
    if page.locator("#user-new input").count() == 0:  # shown already in a view before
        card_dots(page, "sys-users", "#user-add")
    page.locator("#user-new input").first.wait_for(state="visible")


def roles(page):
    system(page)
    page.locator(".role-panel[data-key='operator'] > summary").click()
    # the role's Capabilities open, its switches among what the guard holds
    open_fold(page, ".role-panel[data-key='operator'] .role-caps-fold")
    card_dots(page, "sys-roles", "#role-add")
    page.locator("#role-new input").first.wait_for(state="visible")


def roles_menu(page):
    """A role's ⋯ in its head open (AP Dropdowns v1.3, Block 10), the operator role's, whose Disable and Remove it holds."""
    system(page)
    page.keyboard.press("Escape")
    dots_button(page.locator(".role-panel[data-key='operator']"), own=True).click()


def roles_question(page):
    """The operator role's Disable asking in its panel: the role has users, so Disable asks, from ⋯."""
    system(page)
    page.keyboard.press("Escape")
    panel = page.locator(".role-panel[data-key='operator']")
    choose_dots(panel, ".disable-role", own=True)
    panel.locator(".confirm-box").wait_for()


def users_menu(page):
    """A user's ⋯ in its head open (AP Dropdowns v1.3, Block 13), the operator's."""
    users(page)
    page.keyboard.press("Escape")
    dots_button(page.locator(".user-panel[data-name='operator']"), own=True).click()


def users_question(page):
    """A user's Remove asking in its panel, the operator's, from ⋯."""
    users(page)
    page.keyboard.press("Escape")
    panel = page.locator(".user-panel[data-name='operator']")
    choose_dots(panel, ".remove-user", own=True)
    panel.locator(".confirm-box").wait_for()


def apartments(page):
    """The new apartment's form open in the card's body (the fixture has no apartment; one would be a write)."""
    system(page)
    if page.locator("#apartment-new input").count() == 0:  # shown already in a view before
        card_dots(page, "sys-apartments", "#apartment-add")
    page.locator("#apartment-new input").first.wait_for(state="visible")


def providers(page):
    system(page)
    if page.locator("#provider-new input").count() == 0:  # shown already in a view before
        card_dots(page, "sys-providers", "#provider-add")
    page.locator("#provider-new input").first.wait_for(state="visible")


# The fixture has no sign-in provider and no integration: the views of
# their panels answer GET /api/v1/providers and the integrations' reads
# with one constant answer each, so that the data stay as they were.
PROVIDER_STUB = {"key": "guard", "name": "Guard", "issuer": "https://issuer.example.org", "client_id": "guard", "has_secret": True,
                 "secret_lost": False, "scopes": "openid email profile", "auto_create": True, "auto_role": "viewer", "auto_domains": ["example.org"],
                 "groups_claim": "", "allowed_groups": [], "enabled": False, "callback": "api/v1/login/oidc/callback",
                 "created_at": "2026-11-15T10:00:00Z", "updated_at": "2026-11-15T10:00:00Z"}
FOUND_IG = {"found": [{"kind": "homeassistant", "name": "Guard LAN", "instance_id": "a3" * 16, "address": "192.0.2.32"}], "looks": True}


def provider_panel(page):
    """A provider's panel open, its form with every field, the new provider's form beside it."""
    reads_of(page).change("**/api/v1/providers", lambda body: [PROVIDER_STUB])
    show_view(page, "tiles")
    system(page)
    page.locator(".provider-panel[data-key='guard'] > summary").click()
    page.locator(".provider-panel[data-key='guard'] input[name=name]").wait_for(state="visible")
    if page.locator("#provider-new input").count() == 0:
        card_dots(page, "sys-providers", "#provider-add")
    page.locator("#provider-new input").first.wait_for(state="visible")


def provider_question(page):
    """A provider's Remove asking in its panel, from ⋯ in its head (AP Dropdowns v1.3, Block 10), the stubbed provider's, which the view before
    stubbed and opened: the item opens a closed panel as well."""
    system(page)
    page.keyboard.press("Escape")
    panel = page.locator(".provider-panel[data-key='guard']")
    choose_dots(panel, ".remove-provider", own=True)
    panel.locator(".confirm-box").wait_for()


def integrations(page):
    """A request waiting, an integration's panel open with a user and its
    choice of whom it acts as, and an installation seen on the LAN with
    Register's address asked for."""
    reads_of(page).change("**/api/v1/integrations", lambda body: [REQ_STUB, IG_STUB])
    safe_route(page, f"**/api/v1/integrations/{GUARD_IG}", lambda route: route.fulfill(
        status=200, content_type="application/json", body=json.dumps(dict(IG_STUB, users=[IG_USER]))))
    reads_of(page).change("**/api/v1/integrations/found*", lambda body: FOUND_IG)
    show_view(page, "tiles")
    system(page)
    panel = page.locator(f".integration-panel[data-uuid='{GUARD_IG}']")
    panel.locator("> summary").click()
    panel.locator(".integration-user select").wait_for(state="visible")
    page.locator("#integrations-found .register-integration").click()
    page.locator("#integrations-found .register-address input").wait_for(state="visible")


def integration_question(page):
    """An integration's Revoke asking in its panel, from ⋯ in its head (AP Dropdowns v1.3, Block 10), the stubbed one, which the view before
    stubbed and opened: the item opens a closed panel as well."""
    system(page)
    page.keyboard.press("Escape")
    panel = page.locator(f".integration-panel[data-uuid='{GUARD_IG}']")
    choose_dots(panel, ".revoke-integration", own=True)
    panel.locator(".confirm-box").wait_for()


def backups_maint(page):
    maint(page)
    page.locator("#backups-cubes .backup-fold[open] .backup-take").wait_for(state="visible")


def backups_cube(page):
    cube_page(page)
    page.locator("#cube-backup-body .backup-take").wait_for(state="visible")


def backups_question(page):
    """Cube settings, a kept backup's Delete asking in its row (run.sh took one by hand)."""
    backups_cube(page)
    row = page.locator("#cube-backup-body .backup-row").first
    row.wait_for(timeout=scaled_ms(10))
    choose_dots(row, ".backup-row-delete")
    row.locator(".confirm-box").wait_for()


def log(page):
    """The log, the search empty again: a view's round types into it."""
    show_view(page, "log")
    page.locator("#log-filter").fill("")
    page.locator("#log-lines .log-line").first.wait_for()
    answered(page)


def stub_log(page):
    """The log's reads of the Cube answered with the log's lines of
    helpers.py (StubLog), a command's line among them, its detail, and two
    of them problems not yet seen, once per page, each route taken away
    once the region's views are done (Region.after); the other methods go
    on to Writes."""
    if getattr(page, "_guard_log", False):
        return
    stub = StubLog(page, log_lines())
    command = stub_log_command(page)
    alerts = [{"id": LOG_ALERT_A, "kind": "hello", "level": "warn", "time": "2026-11-20T08:00:17Z"},
              {"id": LOG_ALERT_B, "kind": "hello", "level": "error", "time": "2026-11-20T08:00:16Z"}]
    problems = safe_route(page, "**/api/v1/log/alerts*", lambda r: r.fulfill(status=200, content_type="application/json",
                                                                               body=json.dumps({"level": "error", "alerts": alerts})))

    def off():
        stub.off()
        page.unroute(f"**/api/v1/commands/{LOG_CMD}", command)
        page.unroute("**/api/v1/log/alerts*", problems)
        page._guard_log = False

    page._guard_log_off = off
    page._guard_log = True


def unstub_log(page):
    """stub_log's routes taken away, once the region's views are done."""
    off = getattr(page, "_guard_log_off", None)
    if off and not page.is_closed():
        off()
        page.evaluate("MassimoParts.log.loadAlerts()")  # ☰'s mark as the server has it again


def log_stubbed(page):
    """The log with the stubbed lines (stub_log), its problems read."""
    stub_log(page)
    show_view(page, "log")
    page.evaluate("MassimoParts.log.load().then(() => MassimoParts.log.loadAlerts())")
    page.locator(f"#log-lines .log-line[data-id='{LOG_ALERT_A}'] .log-mark").wait_for()
    answered(page)


def log_command(page):
    """The log with a command's detail open (stub_log)."""
    log_stubbed(page)
    btn = page.locator(f"#log-lines .log-line[data-id='{LOG_CMD_LINE}'] .log-cmd")
    if btn.get_attribute("aria-expanded") != "true":
        btn.click()
    page.locator(f"#log-lines .log-line[data-id='{LOG_CMD_LINE}'] .log-cmd-head").wait_for()
    answered(page)


def maint(page):
    if not page.locator("#maint-page").is_visible():
        show_view(page, "maint")
    answered(page)


# The test server runs in a terminal and offers no update, no restart and
# no reboot: the views of Software update and Maintenance answer their
# reads with one constant answer each, so that the data stay as they
# were; the other methods go on to Writes, which refuses them.
UPDATE_STUB = {"current": "v0.0.0-test", "flavour": "alpha", "channel": "alpha", "latest": "v0.0.1-test", "available": True, "can_update": True,
               "checked_at": "2026-11-15T10:00:00Z", "helper": {"state": "up-to-date", "time": "2026-11-15T10:00:00Z"},
               "history": [{"at": "2026-11-14T18:00:00Z", "by": {"name": "anna"}, "from": "v0.0.0", "to": "v0.0.1-test"}]}
RESTART_STUB = {"available": True, "by": "systemd", "pending": ["MASSIMO_LISTEN"], "file": "/etc/massimo/env", "read_at": "2026-11-15T10:00:00Z"}
REBOOT_STUB = {"available": True, "by": "systemd"}


def constant(page, pattern, body):
    """Every GET of pattern answered with body; the other methods go on to Writes."""
    safe_route(page, pattern, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
               if route.request.method == "GET" else route.fallback())


def software_question(page):
    """Maintenance with an update offered and Update asking in the section; the channel's choice above it."""
    constant(page, "**/api/v1/update*", UPDATE_STUB)
    show_view(page, "maint")
    page.locator("#update-btn").click()
    page.locator(".update .confirm-box").wait_for()
    page.locator("#update-channel").wait_for(state="visible")


def limits_question(page):
    """Maintenance with a shorter log chosen, 14 days under the default's
    30, asking in its row before anything is sent (AP ServerLimits, D7-A)."""
    maint(page)
    page.locator("#limit-log-keep").select_option("14")
    page.locator(".limit-row .confirm-box").wait_for()


def maint_question(page):
    """Maintenance with the restart and the reboot offered, the restart
    asking in its row; the guard types a delay into the reboot's."""
    constant(page, "**/api/v1/restart", RESTART_STUB)
    constant(page, "**/api/v1/reboot", REBOOT_STUB)
    show_view(page, "maint")
    page.locator("#restart-btn").click()
    page.locator(".restart .confirm-box").wait_for()
    page.locator("#reboot-delay").wait_for(state="visible")


# Server backups as on a box with a key, a target and a backup: the test
# server has none, and the guard makes none; each GET of the card's
# three lists is answered with one constant answer, so that the data stay
# as they were.
SB_TARGET = "00000000-0000-7000-8000-000000000011"
SB_BACKUP = "00000000-0000-7000-8000-000000000021"
SB_TARGET_STUB = {"uuid": SB_TARGET, "name": "local", "kind": "local", "takes": "every", "enabled": True, "last_success": "2026-11-15T03:30:00Z",
                  "behind": False, "config": {"path": "backups"}, "has_secret": False, "retention": {"daily": 7, "weekly": 4, "monthly": 6},
                  "created_at": "2026-11-01T03:30:00Z", "updated_at": "2026-11-01T03:30:00Z"}
SB_LIST_STUB = {"backups": [{"uuid": SB_BACKUP, "time": "2026-11-15T03:30:00Z", "trigger": "scheduled", "state": "made", "size": 3407872,
                             "this_box": True, "pinned_until": None, "tries": 0, "next_try": None,
                             "copies": [{"target": SB_TARGET, "target_name": "local", "state": "there", "pulled": False,
                                         "pushed_at": "2026-11-15T03:30:00Z", "checked_at": None, "tries": 0, "next_try": None}]}],
                "targets": [{k: SB_TARGET_STUB[k] for k in ("uuid", "name", "kind", "takes", "enabled", "last_success", "behind")}],
                "keys": 1, "time": "03:30", "next_run": "2026-11-16T03:30:00Z"}
SB_KEYS_STUB = [{"uuid": "00000000-0000-7000-8000-000000000031", "label": "laptop", "recipient": "age1" + "q" * 58, "fingerprint": "SHA256:" + "A" * 43,
                 "kind": "x25519", "pending": False, "created_at": "2026-11-01T03:30:00Z", "expires_at": None}]


def server_backups(page):
    """Maintenance's Server backups with its lists stubbed (SB_LIST_STUB):
    the backup's fold and the target's panel open, the new key's form
    shown; the guard types into the target's form and the key's."""
    constant(page, "**/api/v1/server-backups", SB_LIST_STUB)
    constant(page, "**/api/v1/server-backup-targets", [SB_TARGET_STUB])
    constant(page, "**/api/v1/server-backup-keys", SB_KEYS_STUB)
    show_view(page, "maint")
    fold = page.locator(f".sb-backup[data-uuid='{SB_BACKUP}']")
    fold.wait_for(timeout=scaled_ms(10))
    fold.locator(":scope > summary").click()
    page.locator(f".sb-target[data-uuid='{SB_TARGET}'] > summary").click()
    page.locator(f".sb-target[data-uuid='{SB_TARGET}'] form input[name=name]").wait_for(state="visible")
    page.locator("#sb-key-add").click()
    page.locator("#sb-key-label").wait_for(state="visible")
    answered(page)


def server_backups_shown(page):
    """Maintenance's Server backups as server_backups stubs them, its fold
    and the target's panel and the key's row shown."""
    constant(page, "**/api/v1/server-backups", SB_LIST_STUB)
    constant(page, "**/api/v1/server-backup-targets", [SB_TARGET_STUB])
    constant(page, "**/api/v1/server-backup-keys", SB_KEYS_STUB)
    show_view(page, "maint")
    page.keyboard.press("Escape")
    fold = page.locator(f".sb-backup[data-uuid='{SB_BACKUP}']")
    fold.wait_for(timeout=scaled_ms(10))
    target = page.locator(f".sb-target[data-uuid='{SB_TARGET}']")
    if target.get_attribute("open") is None:
        target.locator(":scope > summary .panel-name").click()
    answered(page)
    return target


def server_target_menu(page):
    """The target's ⋯ in its head open (AP Dropdowns v1.3, Block 13): Test and Remove."""
    target = server_backups_shown(page)
    dots_button(target, own=True).click()
    target.locator(".sb-target-test").wait_for(state="visible")


def server_target_question(page):
    """The target's Remove asking in its panel, from ⋯."""
    target = server_backups_shown(page)
    choose_dots(target, ".sb-target-remove", own=True)
    target.locator(".confirm-box").wait_for(state="visible")
    answered(page)


def server_key_menu(page):
    """The key's ⋯ at the end of its first line open, the owner's Remove in it."""
    server_backups_shown(page)
    key = page.locator(".sb-key").first
    key.wait_for(state="visible")
    dots_button(key).click()
    key.locator(".sb-key-remove").wait_for(state="visible")


def server_key_question(page):
    """The key's Remove asking under its first line, from ⋯."""
    server_backups_shown(page)
    key = page.locator(".sb-key").first
    key.wait_for(state="visible")
    choose_dots(key, ".sb-key-remove")
    key.locator(".confirm-box").wait_for(state="visible")
    answered(page)


def server_backup_menu(page):
    """Server backups as server_backups stubs them, the backup's fold open
    and its copy's menu (AP ServerBackup, Block 13): the guard holds the
    focus on the menu's Delete."""
    constant(page, "**/api/v1/server-backups", SB_LIST_STUB)
    constant(page, "**/api/v1/server-backup-targets", [SB_TARGET_STUB])
    constant(page, "**/api/v1/server-backup-keys", SB_KEYS_STUB)
    show_view(page, "maint")
    fold = page.locator(f".sb-backup[data-uuid='{SB_BACKUP}']")
    fold.wait_for(timeout=scaled_ms(10))
    if fold.get_attribute("open") is None:  # the view before may have left it open
        fold.locator(":scope > summary .panel-name").click()
    fold.locator(f".sb-copy[data-target='{SB_TARGET}'] .sb-copy-sum").click()
    fold.locator(f".sb-copy[data-target='{SB_TARGET}'] .sb-copy-delete").wait_for(state="visible")
    answered(page)


def info(page):
    show_view(page, "info")
    page.locator("#store-info-sum").click()
    page.locator("#config-info-sum").click()
    page.locator("#credits-info > summary").click()
    page.locator("#credits-info .credit[data-name='preact'] > summary").click()
    page.locator("#credits-info .credit[data-name='preact'] pre").wait_for()
    answered(page)


def personal(view):
    def show(page):
        show_view(page, view)
        answered(page)
    return show


def profile(page):
    personal("profile")(page)
    if page.locator("#me-password").is_visible():
        page.locator("#me-password-title").click()
    open_fold(page, "#profile-tokens .key-new")  # its fields are among those the guard types into


FACTOR_STUB = {"enabled": True, "kind": "totp", "since": "2026-11-15T10:00:00Z", "recovery_left": 10}


def factor_off(page):
    """My profile's second factor on (its reads stubbed, so that nothing is
    stored), Turn off chosen, its question open."""
    reads_of(page).change("**/api/v1/me/profile", lambda body: dict(body, has_password=True, second_factor=True))
    safe_route(page, "**/second-factor", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(FACTOR_STUB)))
    show_view(page, "tiles")
    personal("profile")(page)
    if not page.locator(".factor-off").is_visible():  # chosen already in a view before
        if not page.locator("#me-factor-off").is_visible():
            page.locator("#me-factor-title").click()
        page.locator("#me-factor-off").click()
    page.locator(".factor-off .confirm-no").focus()


def scheme_editor(page):
    personal("prefs")(page)
    choose_dots(page.locator("#appearance .dev-group"), "#scheme-customise")
    page.locator("#scheme-editor input").first.wait_for(state="visible")


def appearance_menu(page):
    """Appearance's menu ⋯ open in the title's row (AP Dropdowns v1.3, Block 11), the
    focus on Export; the scheme editor, which Customise… opens, closed first."""
    personal("prefs")(page)
    if page.locator("#scheme-customise").get_attribute("aria-current") == "true":
        choose_dots(page.locator("#appearance .dev-group"), "#scheme-customise")
    page.locator("#appearance .dev-group details.dots > summary").click()
    page.locator("#scheme-export").wait_for(state="visible")


# A device of the user's other than this browser, and an identity at a provider no sign-in used
# yet, as the card's reads give them: the guard holds the focus on the menu ⋯ of each row.
DEVICE_STUB = [{"id": 990002, "endpoint": "http://127.0.0.1:9/push/ui-test/guard", "label": "Guard phone",
                "created_at": "2026-11-20T08:00:00Z", "failures": 0, "current": False}]
IDENTITY_STUB = [{"id": 990003, "provider": "cloud", "email": "guard@example.org", "subject": "", "bound": False, "name": "", "username": "",
                  "created_at": "2026-11-20T08:00:00Z"}]


def device_menu(page):
    """Notifications with a device of the user's stubbed, its menu ⋯ open
    (AP Dropdowns v1.3, Block 11), the focus on Remove."""
    constant(page, "**/api/v1/me/push", DEVICE_STUB)
    personal("notify")(page)
    row = page.locator(".notify-device", has_text="Guard phone")
    row.wait_for(timeout=scaled_ms(10))
    if row.locator("details.dots").get_attribute("open") is None:
        row.locator("details.dots > summary").click()
    row.locator(".remove-device").wait_for(state="visible")
    answered(page)


def identity_menu(page):
    """My profile with a linked account stubbed, its menu ⋯ open
    (AP Dropdowns v1.3, Block 11), the focus on Remove."""
    constant(page, "**/api/v1/me/profile/identities", IDENTITY_STUB)
    show_view(page, "tiles")
    personal("profile")(page)
    row = page.locator("#profile-identities .user-identities li[data-id='990003']")
    row.wait_for(timeout=scaled_ms(10))
    if row.locator("details.dots").get_attribute("open") is None:
        row.locator("details.dots > summary").click()
    row.locator(".remove-identity").wait_for(state="visible")
    answered(page)


def sections_menu(page):
    system(page)
    page.locator("#system .sec-menu > summary").click()
    page.locator("#system .sec-menu .menu-items").wait_for(state="visible")


def personal_sections(page):
    """The personal page's sections menu open, the focus on My settings'
    item."""
    personal("me")(page)
    page.keyboard.press("Escape")
    page.locator("#me .sec-menu > summary").click()
    page.locator("#me .sec-menu .toc-link[data-target='prefs']").focus()


def scrolled_down(page):
    """Rooms made long and scrolled a screen down, where ↑ shows."""
    on_rooms(page)
    long_page(page, "rooms")
    scrolled_to(page, page.evaluate("window.innerHeight") + 40)
    assert wait_until(page, "!document.getElementById('to-top').classList.contains('hidden')", 3), "↑ shown"


def first_owner(page):
    """The first owner's form in the sign-in card (AP FirstOwner), GET
    /api/v1/me stubbed as an open server without users for a caller on
    the local network for the rest of the test, which opens the card on
    the running page (loadMe(), one of SOURCES, reads the stub again and
    hands out the same opening); the focus moved onto Again by the view."""
    body = json.dumps({"mode": "open", "user": None, "role": None, "capabilities": [], "setup": True})
    safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=200, content_type="application/json", body=body))
    on_rooms(page)
    page.evaluate("() => { loadMe(); }")
    page.locator("#login-dialog[open] #setup-form").wait_for(state="visible")
    answered(page)


def keep_open_step(page):
    """The confirmation that keeps the server open (AP FirstOwner, Block
    3), shown from the first owner's form in the card, an address typed."""
    if not page.locator("#login-dialog[open] #setup").is_visible():
        first_owner(page)
    page.locator("#setup-keep-open").click()
    page.locator("#keep-open-address").fill("http://example.invalid")
    answered(page)


def sign_in_card(page):
    """The sign-in's card on the signed-in page, opened as a 401 opens it
    (askLogin), the password's way chosen."""
    page.evaluate("askLogin(); null")
    page.locator("#login-dialog[open] #login-user").wait_for(state="visible")
    answered(page)


def key_way_chosen(page):
    """The card's API key's way chosen."""
    page.locator("#login-ways .login-way[data-way='key']").click()
    page.locator("#login-token").wait_for(state="visible")


def sign_in_menu(page):
    """The card's ☰ open, back on the password's way."""
    page.locator("#login-ways .login-way[data-way='password']").click()
    page.locator("#login-menu > summary").click()
    page.locator("#login-lang").wait_for(state="visible")


def code_step(page):
    """The card's code step (AP SecondFactor), the sign-in stubbed in the
    page to answer a pending step, so that nothing is sent; a code typed."""
    page.keyboard.press("Escape")  # the ☰ of the view before
    page.evaluate("""() => { window.signIn = (user, password, purpose, second) =>
      second({ second: 'totp', pending: 'guard', expires_at: '2031-01-01T00:00:00Z', recovery_left: 10 }); }""")
    page.locator("#login-user").fill("operator")
    page.locator("#login-password").fill("typed-password")
    page.locator("#login-form button[type=submit]").click()
    page.locator("#login-code").fill("123456")


def users_fold(folded):
    """System settings, the Users card folded (or opened again) by its
    button, the focus on it; the fold kept in the browser is taken back by
    the view that opens it again, the next of the region's."""
    def show(page):
        system(page)
        page.keyboard.press("Escape")
        fold = page.locator("#sys-users .section-fold")
        if (fold.get_attribute("aria-expanded") == "true") == folded:
            fold.click()
        fold.focus()
    return show


def card_menu(page):
    """The Users card's ⋯ in its head open (AP Dropdowns v1.4, Block 18), the one that holds Add a user."""
    system(page)
    page.keyboard.press("Escape")
    card_dots(page, "sys-users").click()


# The fixture has no heating unit, and one is an integration's alone to put:
# the card's view answers GET /api/v1/units with one constant unit, so that
# the data stay as they were. The units' stream, the server's, says nothing
# of it.
UNIT_STUB = {"id": "0f8c2d4e-0000-4000-8000-000000000001", "kind": "heating", "label": "Guard unit", "available": True, "connected": True,
             "updated_at": "2030-01-01T00:00:00Z", "groups": [],
             "fields": [{"key": "target", "label": "Target", "type": "number", "min": 10, "max": 65, "step": 0.5, "writable": True,
                         "control": True},
                        {"key": "note", "label": "Note", "type": "text", "writable": True, "control": True},
                        {"key": "away_until", "label": "Away until", "type": "date", "writable": True, "control": True},
                        {"key": "mode", "label": "Mode", "type": "enum", "writable": True, "control": True,
                         "options": [{"value": "a", "label": "A"}, {"value": "b", "label": "B"}]},
                        {"key": "eco", "label": "Eco", "type": "bool", "writable": True, "control": True}],
             "actions": [{"key": "boost", "label": "Boost", "confirm": False, "control": True,
                          "params": [{"key": "temperature", "label": "Temperature", "type": "number", "min": 10, "max": 65, "step": 0.5}]}],
             "values": {"target": 48, "note": "test", "away_until": "2030-01-31", "mode": "a", "eco": False}}


def units_card(page):
    """The heating card with UNIT_STUB, its action's form open."""
    on_rooms(page)
    reads_of(page).change("**/api/v1/units", lambda body: [UNIT_STUB])
    page.evaluate("syncUnits()")
    action = page.locator("#units-slot .unit-action")
    action.wait_for(state="visible")
    if not action.locator("form").count():
        action.locator("> button").click()
    action.locator("form input").wait_for(state="visible")
    answered(page)


def unit_names(page):
    """The card's Names with the unit's own row open, its labels' GET
    answered with none (the server knows no such unit)."""
    units_card(page)
    safe_route(page, "**/api/v1/units/*/labels", lambda route: route.fulfill(status=200, content_type="application/json", body='{"labels": {}}'))
    choose_dots(page.locator("#units-slot .tile-head"), ".unit-names-open")
    unit = page.locator("#units-slot .unit-names-unit")
    unit.locator("> summary").click()
    unit.locator(".unit-names-row[data-item=''] .unit-names-head button").click()
    unit.locator(".unit-names-form input:not([disabled])").first.wait_for(state="visible")
    answered(page)


# --- the regions ----------------------------------------------------------

# Every region of the page, the header first, then Rooms, the settings
# pages, the personal page, the page's chrome and the sign-in. A region's
# views run one after the other in one page, each from where the one
# before left it.
REGIONS = (
    Region("cube-choice", (".page-cube",), (
        View("Cube settings' Cube choice open", cube_choice),
    )),
    Region("pile", (".pile",), (
        View("every Cube's problem list open", header_problems),
        View("the pile's list open after Refresh now", pile_refreshed),
    )),
    # ☰ and the page buttons are parts (AP UiParts, Block 14), drawn from
    # who is in as well: who is in read again (loadMe) is a source of
    # theirs; both views passed on the page before the move, where nothing
    # drew ☰ again.
    Region("main-menu", ("header.top nav.nav",), (
        View("☰ open", main_menu),
        View("☰ open, the focus on an entry", main_menu_item, "#menu-system"),
        View("☰ open on an open server, the focus on Create the owner…", main_menu_open_server, "#menu-owner"),
    )),
    # The open server's warning with its buttons (AP FirstOwner, Block 4),
    # drawn from who is in: who is in read again (one of SOURCES) and the
    # language applied again are its sources.
    Region("open-banner", ("#open-banner",), (View("the warning on a server kept open, the focus on Create the owner…", open_banner,
                                                    "#open-banner-create"),), sources=("applyLanguage()",)),
    # The notice of the failed sign-ins on one's own name (AP FailedSignIns
    # v1.0), drawn from who is in and the person's hiding: who is in read
    # again (one of SOURCES) and the language applied again are its sources.
    Region("failed-sign-ins", ("#failed-sign-ins",), (View("two failed sign-ins on the user's name, the focus on That was me",
                                                          failed_sign_ins_notice, "#failed-sign-ins li button"),),
           sources=("applyLanguage()",)),
    # The notice of a reset of one's second factor (AP SecondFactor v1.8,
    # Block 11), drawn as the failed sign-ins' is.
    Region("factor-reset", ("#factor-reset",), (View("two resets of the second factor, the focus on Dismiss",
                                                    factor_reset_notice, "#factor-reset li button"),),
           sources=("applyLanguage()",)),
    # The notice of a second factor still to set up (AP SecondFactor v1.8,
    # Block 12), drawn from who is in.
    Region("factor-missing", ("#factor-missing",), (View("the user's second factor to set up, the focus on Set it up",
                                                        factor_missing_notice, "#factor-missing-setup"),), sources=("applyLanguage()",)),
    # The notice of the changes a sign-in did not save (AP SteadyTests
    # v2.5, Block 18), drawn from who is in and what it was told: who is
    # in read again (one of SOURCES) and the language applied again are
    # its sources.
    Region("kept-changes", ("#kept-changes",), (View("two changes not saved, the focus on Hide", kept_changes_notice, "#kept-changes-hide"),),
           sources=("applyLanguage()",)),
    Region("home-notice", ("#home-notice",), (View("where no Cube is listed", home_notice),)),
    Region("units", ("#units-slot",), (
        View("a typed field and an open action form", units_card),
        View("Names with a row open", unit_names),
    ), sources=("applyLanguage()",)),
    Region("rooms", ("#rooms",), (
        View("a tile's ⋯ menu open", rooms_menu),
        View("a tile's More menu open", rooms_more),
        View("a tile's SET list open", rooms_set_list),
        View("a tile's problems list open", rooms_problems),
        View("a tile's holiday form, another's device list", rooms_holiday_and_devices),
        View("the virtual thermostat's settings, expert mode", rooms_virtual),
        # Passed on the page before the move as well: repair.js drew a box
        # again at its own reads alone, and the islands around it at a
        # rename, none of SOURCES. From now on it guards that a box, its
        # question open, stays through the data; the renames and the
        # reads again are test_repair_updates.py's and test_repair.py's.
        View("a room's repairs open, the re-link's question open", rooms_repair_tile),
        # Passed on the page before the move as well: repair.js drew a box
        # again at its own reads alone, and the islands around it at a
        # rename, none of SOURCES. From now on it guards that a box, its
        # question open and its listing's name typed, stays through the data; the renames and the
        # reads again are test_repair_updates.py's and test_repair.py's.
        View("a device's repairs open, its listing's name and question", rooms_repair_device),
        View("a device's ⋯ menu open", rooms_device_menu),
    ), exclude=".config-area"),
    Region("room-config", ("#rooms .room .config-area",),
           tuple(View(f"a tile's configuration, tab {tab}", room_config(tab)) for tab in ("room", "temps", "devices", "program", "copy"))
           + (View("a tile's configuration, a device's ⋯ menu open", config_devices_menu),)),
    Region("house", (".house",), (View("the House panel open", house_panel),)),
    Region("unlisted", (".unlisted",), (
        View("a device without a room, its form that puts it into a room open", unlisted_form),
        View("a device without a room, its ⋯ menu open", unlisted_menu),
        View("a device without a room, its Remove from the Cube asking", unlisted_question),
    )),
    Region("cubes-list", ("#cubes-list", "#cubes-msg"), (
        View("every panel closed", cubes_closed, focus=".cube-panel > summary"),
        View("a closed Cube's problem list open", cubes_problems),
        View("a Cube's panel open", cubes_open),
        View("the found Cubes' fold and its lines open", cubes_found),
        # Passed on the page before the move as well: repair.js drew a box
        # again at its own reads alone, and the islands around it at a
        # rename, none of SOURCES. From now on it guards that a box, its
        # question open, stays through the data; the renames and the
        # reads again are test_repair_updates.py's and test_repair.py's.
        View("a Cube's repairs open, the reset's question open", cubes_repair),
        View("a Cube's ⋯ in its head open", cubes_menu),
        View("a Cube's Reboot asking from ⋯", cubes_reboot),
        View("a Cube's Remove asking from ⋯", cubes_remove),
    ), exclude=".cube-pairing"),
    Region("cube-settings", ("#cube-page-body", "#cube-page-msg"), (
        View("the Cube seen last's panel", cube_page),
        View("its problem list open", cube_page_problems),
        # Passed on the page before the move as well: repair.js drew a box
        # again at its own reads alone, and the islands around it at a
        # rename, none of SOURCES. From now on it guards that a box, its
        # question open, stays through the data; the renames and the
        # reads again are test_repair_updates.py's and test_repair.py's.
        View("the Cube's repairs open, the reset's question open", cube_page_repair),
        View("the Cube's ⋯ in its head open", cube_page_menu),
        View("the Cube's Reboot asking from ⋯", cube_page_reboot),
        View("the Cube's Remove asking from ⋯", cube_page_remove),
    ), exclude=".cube-pairing"),
    Region("pairing", ("#cube-page-body .cube-pairing",), (
        View("the pairing form on Cube settings", pairing_form),
        # Passed on the page before the move as well: the plain pairing was
        # drawn again by its own reads and events, none of SOURCES. From now
        # on it guards that a running pairing, its countdown moving on in its
        # line, keeps a joined device's form through the data; the pairing's
        # own events are test_pairing_updates.py's.
        View("a pairing running, a device joined with its room chosen", pairing_running),
    )),
    Region("users", ("#sys-users-body",), (
        View("the operator's panel and the new user's form", users),
        # Passed on the page before the move as well: none of SOURCES drew
        # the users again, where since AP UiParts' Block 15 who is in read again
        # (loadMe) does, which this view holds too. From now on it guards that the question stays through the data;
        # the list's own reads (an action in another panel, the list read
        # again, the page shown again) are test_admin_updates.py's.
        View("the operator's Remove asking", users_question),
        View("the operator's ⋯ in its head open", users_menu),
    )),
    # Users on a server without users is a section of its own (AP
    # FirstOwner, Block 4), drawn from who is in and the users: who is in
    # read again (loadMe, one of SOURCES) and the users read again (System
    # settings shown again) draw it again, with the stub of a server kept
    # open, so that no card asks for the owner over it.
    Region("users-open", ("#sys-users-body",), (
        View("Users on a server kept open, the focus on Create the owner…", users_open_server, "#users-create-owner"),
        View("the switch that undoes keep open, in focus", users_keep_open_switch, "#keep-open-switch"),
        # Fails on the page before: no list. From now on it guards that
        # Open Integrations and Create the owner… beside an integration's
        # users stay through the data, the users read again among it; the
        # rows themselves hold nothing a user can hold.
        View("an integration's users listed, the focus on Open Integrations", users_open_listed, "#users-open-integrations"),
    ), sources=("the page shown again: system",)),
    Region("roles", ("#sys-roles-body",), (
        View("the operator role's panel and the new role's form", roles),
        View("the operator role's ⋯ in its head open", roles_menu),
        View("the operator role's Disable asking", roles_question),
    )),
    Region("capabilities", ("#sys-caps-body",), (View("System settings", system),)),
    Region("providers", ("#sys-providers-body",), (
        View("the new provider's form", providers),
        # Passed on the page before the move as well: none of SOURCES draws
        # the providers again. From now on it guards that a provider's panel with its form typed stays through the data;
        # the list's own reads (an action in another panel, the list read
        # again, the page shown again) are test_admin_updates.py's.
        View("a provider's panel open and the new provider's form", provider_panel),
        View("a provider's Remove asking", provider_question),
    )),
    Region("integrations", ("#sys-integrations-body",), (
        View("System settings", system),
        # Passed on the page before the move as well: none of SOURCES drew
        # the integrations again, where since AP UiParts' Block 15 who is in read again
        # (loadMe) does, which this view holds too. From now on it guards that a request, an integration's panel and Register's address stays through the data;
        # the list's own reads (an action in another panel, the list read
        # again, the page shown again) are test_admin_updates.py's.
        View("a request, an integration's panel with a user, Register's address", integrations),
        View("an integration's Revoke asking", integration_question),
    )),
    Region("apartments", ("#sys-apartments-body",), (View("the new apartment's form", apartments),)),
    Region("backups", ("#sys-backup-body", "#cube-backup-body"), (
        View("Maintenance, the Cube's fold open", backups_maint),
        View("Cube settings", backups_cube),
        # Passed on the page before the move as well: none of SOURCES drew
        # a Cube's backups again, where since AP UiParts' Block 15 a load of
        # the Cubes does (their folds follow the list), which this view holds too. From now on it guards that the question stays through the data;
        # the list's own reads (an action in another panel, the list read
        # again, the page shown again) are test_admin_updates.py's.
        View("Cube settings, a backup's Delete asking", backups_question),
    )),
    # The log is a part (AP UiParts, Block 11). Its head passed on the
    # plain page too, which never built it again. Its lines are a region
    # of their own here, so that the round's typing into the search, which
    # filters them all out, leaves them: their views fail on the plain
    # page, where loadRooms and MassimoParts.log.loadAlerts built every line again.
    Region("log", ("#logview",), (
        View("the log", log),
        View("the kind's choice in focus", log, "#log-kind"),
    )),
    Region("log-lines", ("#log-lines",), (
        View("a problem's Mark seen in focus", log_stubbed, f"#log-lines .log-line[data-id='{LOG_ALERT_A}'] .log-mark"),
        View("a command's detail open, the focus on its button", log_command, f"#log-lines .log-line[data-id='{LOG_CMD_LINE}'] .log-cmd"),
    ), after=unstub_log),
    # Software update's and Maintenance's views pass on the page before
    # the move too (AP UiParts, Block 12): update.js and maintenance.js
    # filled their elements in place but for the options of a select and
    # the last updates' lines, which nobody holds; what they lost is in
    # test_maint_updates.py (a line selected, a select's focus while it
    # saved, a question about a release gone). System info's fails there:
    # system-info.js made the copy icons and the link anew at each read.
    # The stream's events (UiParts D198) are a source of the regions that
    # follow the server while shown, a forward guard: the plain page read
    # nothing for them, so that their views passed there too;
    # test_maint_updates.py shows the reads they now make, one per burst,
    # for the page shown alone. An update event starts the reading of the
    # helper (C3), a flow, and is left out here.
    Region("software-update", ("#sys-software-body",), (
        View("Maintenance", maint),
        View("Update asking, the channel's choice above it", software_question, "#update-channel"),
    ), sources=("MassimoParts.software.load(false)", "the page shown again: maint", "the stream's events: resync change")),
    # Maintenance's card and the Limits card beside it, one region (AP ServerLimits, Block 1)
    Region("maintenance", ("#sys-maint-body", "#sys-limits-body"), (
        View("Maintenance", maint),
        View("the restart asking, a delay typed for the reboot", maint_question),
        View("a window limit's choice in focus", maint, "#limit-window-warn"),
        View("the log's shorter days asking in its row", limits_question),
    ), sources=("the page shown again: maint", "the stream's events: resync change reboot reboot_cancelled settings_read")),
    # Server backups (AP ServerBackup, Block 4), a part from the start: a
    # forward guard that a backup's fold, a target's panel with its form
    # typed and the new key's form stay through its reads.
    Region("server-backups", ("#sys-server-backups-body",), (
        View("a backup's fold, a target's panel and the new key's form open", server_backups),
        View("a backup's copy's menu open, its Delete in focus", server_backup_menu, ".sb-copy-menu .sb-copy-delete"),
        View("a target's ⋯ in its head open", server_target_menu),
        View("a target's Remove asking", server_target_question),
        View("a key's ⋯ open", server_key_menu),
        View("a key's Remove asking", server_key_question),
    ), sources=("the page shown again: maint", "the stream's events: resync server_backup")),
    Region("system-info", ("#sys-info-body",), (View("System info, its folds open, a licence among them", info),), sources=("the page shown again: info", "the stream's events: resync settings_read change.cube")),
    # the settings applied again, as when the user's arrive from the server at a sign-in, are one of SOURCES
    Region("my-settings", ("#prefs-rows", "#prefs-sec > p"), (View("My settings", personal("prefs")),)),
    Region("appearance", ("#prefs-sec .appearance",), (
        View("My settings", personal("prefs")),
        View("the scheme editor open", scheme_editor),
        View("its menu ⋯ open, the focus on Export", appearance_menu, "#scheme-export"),
    )),
    Region("notifications", ("#notify-sec",), (
        View("Notifications", personal("notify")),
        View("a device's menu ⋯ open, the focus on Remove", device_menu, ".notify-device .remove-device"),
    ), sources=("the page shown again: me",)),
    Region("my-profile", ("#profile-sec",), (
        View("My profile", profile),
        View("its second factor being turned off, the focus on Cancel", factor_off, ".factor-off .confirm-no"),
        View("a linked account's menu ⋯ open, the focus on Remove", identity_menu, ".user-identities .remove-identity"),
    ), sources=("the page shown again: me",)),
    # The pages' rows are parts (AP UiParts, Block 14), drawn from who is
    # in as well, and the cards' folds are the skeleton's, their badges and
    # pills parts: a card folded, the focus on its fold, passed on the page
    # before the move as well, where nothing drew a head again; the personal
    # page's sections menu failed there around who is in read again, which
    # emptied it (pageBar).
    Region("page-chrome", ("#system .page-bar", "#system .section-head", "#me .page-bar"), (
        View("System settings, its sections menu open", sections_menu),
        View("the Users card folded, the focus on its fold", users_fold(True), "#sys-users .section-fold"),
        View("the Users card opened again, the focus on its fold", users_fold(False), "#sys-users .section-fold"),
        # the card's ⋯ is made once with the card and its items updated in place (cardMenu, chrome/Cards.tsx), the box open on Add a user
        View("the Users card's ⋯ open, the focus on Add a user", card_menu, "#user-add"),
        View("the personal page's sections menu open, the focus on an item", personal_sections, "#me .sec-menu .toc-link[data-target='prefs']"),
    )),
    # The first owner's form is a part (AP UiParts, Block 14), in the
    # sign-in card since AP FirstOwner, opened from who is in: who is in
    # read again (one of SOURCES, the same opening), the page's language
    # drawn again and the app's status read again are its sources; the view
    # passed on the page before the move as well, where nothing drew the
    # plain form again.
    Region("first-owner", ("#setup",), (View("the first owner's form in the card, the focus in Again", first_owner, "#setup-again"),
                                        View("the confirmation that keeps the server open, an address typed", keep_open_step, "#keep-open-address")),
           sources=("applyLanguage()", "MassimoParts.signIn.readApp()")),
    # The sign-in's card is a part (AP UiParts, Block 14), shown here as a
    # 401 opens it on a page signed in: its sources are a second askLogin
    # (another request's 401, which hands out the same opening), the
    # providers' list read again, the page's language drawn again and who
    # is in read again. The plain card passed these views as well: nothing
    # drew it again but at an opening.
    Region("sign-in", ("#login-dialog",), (
        View("the sign-in's card, a name and a password typed", sign_in_card),
        View("its API key's way chosen, a key typed", key_way_chosen, "#login-token"),
        View("its ☰ open", sign_in_menu, "#login-lang"),
        View("its code step, a code typed", code_step, "#login-code"),
    ), sources=("askLogin()", "renderLoginProviders()", "applyLanguage()")),
    # ↑, the way back to the top a screen down (ui/src/chrome/ToTop.tsx,
    # UiParts D221): a part since Block 14, drawn from the page's scroll
    # alone, which no data source moves; a forward guard.
    Region("to-top", ("#to-top",), (View("Rooms a screen down, ↑ shown", scrolled_down),)),
)

# The data sources, each applied with the data as it was, by its name in
# GUARD_JS's run: the poll the timer runs (poll(false)), the Cubes' list
# (loadCubes, also the stream's hello and disconnected), the rooms
# (loadRooms, also metadata, paired and device_forgotten), the whole
# reload (refresh, the stream's connected and resync), a state event of
# the stream for every device of the Cube, as the server sends it, the
# log button's sign (MassimoParts.log.loadAlerts), the page's minute (MassimoParts.minute), which the ages follow, the
# log's poll under All Cubes (MassimoParts.log.poll), the settings applied again, as
# when the user's arrive from the server (applyStoredSettings), and who is
# in read again (loadMe), which every part follows as signals since AP
# UiParts' Block 15 (UiParts D221).
SOURCES = ("poll(false)", "loadCubes()", "loadRooms()", "refresh()", "a state event per device", "MassimoParts.log.loadAlerts()",
           "MassimoParts.minute()", "MassimoParts.log.poll()", "applyStoredSettings()", "loadMe()")

# The guard in the page, window.__guard: marks what the user can hold in
# a region, types into its fields, gives it the focus, applies a data
# source and reads it all again. A path is the element's way from the
# nearest ancestor with an id, readable in a message and found again by
# querySelector once the element itself is replaced.
GUARD_JS = r"""() => {
  if (window.__guard) return;
  const HOLD = "button, input, select, textarea, summary, a[href], [tabindex], details";
  const VALUES = {
    text: ["guard text", "guard text 2"], search: ["guard text", "guard text 2"], email: ["guard@example.org", "guard2@example.org"],
    url: ["https://example.org/", "https://example.org/2"], tel: ["0123456789", "0123456780"], password: ["guard-pass", "guard-pass-2"],
    date: ["2031-02-03", "2031-03-04"], time: ["12:30", "13:00"], "datetime-local": ["2031-02-03T12:30", "2031-03-04T13:00"],
    month: ["2031-02", "2031-03"], week: ["2031-W05", "2031-W06"],
  };
  const STATE_CLASSES = new Set(["hidden", "busy", "active", "open", "selected", "changed", "invalid", "pending"]);
  const ATTRS = ["data-id", "data-name", "data-key", "data-serial", "data-rf", "data-tab", "data-target", "name", "type", "value"];
  const frames = () => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(done, 150))));
  // shown: rendered, and not in a closed details, whose content keeps
  // its boxes (content-visibility) and would count by getClientRects.
  const shown = (el) => el.getClientRects().length > 0 && el.checkVisibility();

  function step(el) {
    if (el.id) return "#" + CSS.escape(el.id);
    let s = el.tagName.toLowerCase();
    for (const c of [...el.classList].filter((c) => !STATE_CLASSES.has(c)).slice(0, 2)) s += "." + CSS.escape(c);
    for (const a of ATTRS) if (el.hasAttribute(a)) s += "[" + a + '="' + CSS.escape(el.getAttribute(a)) + '"]';
    const p = el.parentElement;
    if (p) {
      const same = [...p.children].filter((x) => x.tagName === el.tagName);
      if (same.length > 1) s += ":nth-of-type(" + (same.indexOf(el) + 1) + ")";
    }
    return s;
  }
  function path(el) {
    const parts = [];
    for (let e = el; e && e !== document.body && e !== document.documentElement; e = e.parentElement) {
      parts.unshift(step(e));
      if (e.id) break;
    }
    return parts.join(" > ") || el.tagName.toLowerCase();
  }
  function find(p) {
    try {
      return document.querySelector(p);
    } catch (e) {
      return null;
    }
  }
  function describe(el) {
    return !el || el === document.body ? "the page's body" : path(el);
  }
  function holdables(roots, exclude) {
    const out = new Set();
    for (const sel of roots) {
      for (const root of document.querySelectorAll(sel)) {
        for (const el of [root, ...root.querySelectorAll(HOLD)]) {
          if (!el.matches(HOLD) || !shown(el)) continue;
          if (el.tagName === "INPUT" && el.type === "hidden") continue;
          if (exclude && el.closest(exclude)) continue;
          out.add(el);
        }
      }
    }
    return [...out];
  }
  // valueFor is a value valid for the field's type, other than the one
  // it holds; null for a field that takes no text (a checkbox, a radio,
  // a file, a colour, a range).
  function valueFor(el) {
    const type = el.tagName === "TEXTAREA" ? "text" : (el.getAttribute("type") || "text").toLowerCase();
    if (type === "number") {
      const min = parseFloat(el.min), max = parseFloat(el.max);
      const st = el.step === "any" || !(parseFloat(el.step) > 0) ? 1 : parseFloat(el.step);
      const base = isNaN(min) ? 0 : min;
      for (const k of [1, 2, 0, 3]) {
        const v = String(Number((base + k * st).toFixed(6)));
        if ((isNaN(max) || base + k * st <= max) && v !== el.value) return v;
      }
      return null;
    }
    if (!(type in VALUES)) return null;
    const cut = (v) => (el.maxLength > 0 ? v.slice(0, el.maxLength) : v);
    const [a, b] = VALUES[type].map(cut);
    return el.value === a ? b : a;
  }
  // typeAll types into every field of the region that takes text: the
  // value set and an input event sent, as a key does; no change event,
  // so that nothing is saved.
  function typeAll(roots, exclude) {
    const typed = [];
    for (const el of holdables(roots, exclude)) {
      if (!(el.tagName === "INPUT" || el.tagName === "TEXTAREA") || el.disabled || el.readOnly) continue;
      const v = valueFor(el);
      if (v === null) continue;
      el.value = v;
      if (el.value !== v) continue; // a value the field refuses
      el.dispatchEvent(new Event("input", { bubbles: true }));
      typed.push({ el, value: v, path: path(el) });
    }
    return typed;
  }
  const stateEvents = """ + STATE_EVENTS_JS + r""";
  // the page's requests in flight, so that a source that only starts
  // its reads (the page shown again) is waited for until they answered
  let inflight = 0;
  const realFetch = window.fetch;
  window.fetch = function (...args) {
    inflight++;
    return realFetch.apply(this, args).finally(() => { inflight--; });
  };
  // settled says whether they did within settleMs, the round's settle; a round that did not fails with that as its reason
  const quietFor = """ + QUIET_JS + r""";
  let settleMs = 0;
  const settled = () => quietFor(() => inflight, 2, settleMs);
  async function run(source) {
    if (source.startsWith("the page shown again: ")) {
      // what showing the page again does: the viewshown event its loaders take (MassimoParts.pages.showView)
      document.dispatchEvent(new CustomEvent("viewshown", { detail: source.slice("the page shown again: ".length) }));
      return settled();
    }
    if (source.startsWith("the stream's events: ")) {
      // what the server sends when what the region shows changed; a change sets every setting the regions show
      const set = { "update.channel": null, announce: null, poll_interval: null, refresh_interval: null, discover_interval: null, duty_wait: null,
        window_warn_after: null, window_alert_after: null, stale_after: null, stale_after_wall: null, "log.keep_days": null };
      // change.cube is a change of a Cube, whose proxy System info lists
      const summary = { change: { action: "settings.update", set }, "change.cube": { action: "cube.update", target: "cube:KEQ0000100" },
        settings_read: { why: "SIGHUP", changed: [], at_next_start: [] } };
      for (const name of source.slice("the stream's events: ".length).split(" ")) {
        const kind = name.split(".")[0];
        state.events.dispatchEvent(new MessageEvent(kind, { data: JSON.stringify({ kind, source: "system", time: new Date().toISOString(),
          summary: summary[name] || {} }) }));
      }
      return settled();
    }
    switch (source) {
      case "MassimoParts.software.load(false)": return MassimoParts.software.load(false);
      case "poll(false)": return poll(false);
      case "loadCubes()": return loadCubes();
      case "loadRooms()": return loadRooms();
      case "refresh()": return refresh();
      case "a state event per device": return stateEvents();
      case "MassimoParts.log.loadAlerts()": return MassimoParts.log.loadAlerts();
      case "MassimoParts.minute()": return MassimoParts.minute();
      case "MassimoParts.log.poll()": return MassimoParts.log.poll();
      case "applyStoredSettings()": return applyStoredSettings();
      case "loadMe()": return loadMe();
      case "askLogin()": askLogin(); return settled(); // the opening it hands out is the one open
      case "renderLoginProviders()": return renderLoginProviders();
      case "applyLanguage()": applyLanguage(); return settled();
      case "MassimoParts.signIn.readApp()": return MassimoParts.signIn.readApp().then(settled); // the app's status read again, as at an opening
    }
    throw new Error("the guard knows no data source " + source);
  }
  function check(out, when, marked, open, typed, focused) {
    for (const m of marked) {
      if (!m.el.isConnected) out.push({ check: "identity" + when, path: m.path, detail: find(m.path) ? "replaced by a new element" : "gone" });
    }
    for (const m of open) {
      const el = m.el.isConnected ? m.el : find(m.path);
      if (!el || !el.open) out.push({ check: "open" + when, path: m.path, detail: el ? "closed" : "gone" });
    }
    for (const m of typed) {
      const el = m.el.isConnected ? m.el : find(m.path);
      if (!el) out.push({ check: "typed" + when, path: m.path, detail: "gone with " + JSON.stringify(m.value) });
      else if (el.value !== m.value) out.push({ check: "typed" + when, path: m.path, detail: "holds " + JSON.stringify(el.value) + ", not " + JSON.stringify(m.value) });
    }
    if (focused && document.activeElement !== focused.el) {
      out.push({ check: "focus" + when, path: focused.path, detail: "the focus is on " + describe(document.activeElement) });
    }
  }
  window.__guard = {
    // count is how many elements a user can hold the region shows.
    count({ roots, exclude }) {
      return holdables(roots, exclude).length;
    },
    // round is the guard around one data source.
    async round({ roots, exclude, focus, source, settle }) {
      settleMs = settle;
      if (state.pollTimer) { // the timer's own poll would come at any time
        clearInterval(state.pollTimer);
        state.pollTimer = null;
      }
      const out = [];
      const typing = typeAll(roots, exclude);
      await frames();
      // the typing alone, before any data: a field it replaced or set back
      check(out, " (by the typing, before the data)", [], [], typing, null);
      const marked = holdables(roots, exclude).map((el) => ({ el, path: path(el) }));
      const typed = typing.filter((m) => m.el.isConnected && m.el.value === m.value);
      const open = marked.filter((m) => m.el.tagName === "DETAILS" && m.el.open);
      const inOpen = (m) => m.el.tagName !== "SUMMARY" && open.some((o) => o.el !== m.el && o.el.contains(m.el));
      const pick = (focus && marked.find((m) => m.el.matches(focus))) || typed[0] || marked.find(inOpen) || marked[0];
      let focused = null;
      if (pick) {
        pick.el.focus();
        if (document.activeElement === pick.el) focused = { el: pick.el, path: pick.path };
      }
      const ran = await run(source);
      await frames();
      if (ran === false) {
        out.push({ check: "settled", path: "the page's requests",
          detail: "still under way after " + settle / 1000 + " s: the round would check a page that still reads" });
      }
      check(out, "", marked, open, typed, focused);
      const active = document.activeElement;
      if (active && active !== document.body && marked.some((m) => m.el === active)) {
        active.blur();
        await frames();
        check(out, " once the focus left", marked, open, typed, null);
      }
      return { marked: marked.length, typed: typed.length, open: open.length, focused: focused ? focused.path : "", failures: out };
    },
  };
}"""


class Writes:
    """Refuses every request to the API other than a GET, and lists it
    in sent: the guard sends nothing to the Cube and changes nothing in
    the server's store. The refusal shows in the console as well, which
    conftest's guard reports too. One exception, outside the rounds
    only: the event stream's ticket that a page asks for as it loads
    (the home notice's view loads the second server's page), which the
    server keeps in memory, not in its store, and which reaches no
    Cube; it is let through and listed in let. During the rounds
    (rounds true) nothing but a GET goes."""

    TICKET = "/events/ticket"

    def __init__(self, page):
        self.sent, self.let, self.rounds = [], [], False
        safe_route(page, "**/api/**", self.handle)

    def handle(self, route):
        req = route.request
        if req.method == "GET":
            route.continue_()
        elif not self.rounds and req.method == "POST" and req.url.endswith(self.TICKET):
            self.let.append(f"{req.method} {req.url}")
            route.continue_()
        else:
            self.sent.append(f"{req.method} {req.url}{' (during the rounds)' if self.rounds else ''}")
            route.abort()


def loaded(page):
    """A page just loaded: its first sync of the settings to the server,
    which it schedules for a second later because conftest removed them
    there, is dropped (login.js takeScheduled), so that the store stays
    as conftest left it."""
    page.evaluate("() => { takeScheduled(); }")


def guard_view(page, writes, region, view):
    """The guard around every data source in one view of a region; the
    failures as lines that name the region, the view, the source, the
    check and the element, and what was held, per source."""
    args = {"roots": list(region.containers), "exclude": region.exclude, "focus": view.focus}
    lines, held = [], []
    for source in SOURCES + region.sources:
        page.evaluate(GUARD_JS)
        writes.rounds = True
        try:
            res = page.evaluate("(a) => window.__guard.round(a)", {**args, "source": source, "settle": scaled_ms(5)})
        finally:
            writes.rounds = False
        held.append(f"{source}: {res['marked']} held, {res['typed']} typed, {res['open']} open, focus {res['focused'] or 'none'}")
        groups = {}
        for f in res["failures"]:
            groups.setdefault(f["check"], []).append(f)
        for check, fs in groups.items():
            shown = "; ".join(f"{f['path']} ({f['detail']})" for f in fs[:3])
            more = f"; and {len(fs) - 3} more" if len(fs) > 3 else ""
            lines.append(f"{region.name} [{view.name}] after {source}: {check}: {len(fs)} element(s): {shown}{more}")
    return lines, held


@pytest.mark.parametrize("region", REGIONS, ids=lambda r: r.name)
def test_guard(page, case, region):
    """A region keeps, in every view and around every data source, what
    the user holds. Nothing but GETs is sent."""
    loaded(page)
    writes = Writes(page)
    failures, held = [], []
    try:
        for view in region.views:
            view.show(page)
            page.evaluate(GUARD_JS)
            n = page.evaluate("(a) => window.__guard.count(a)", {"roots": list(region.containers), "exclude": region.exclude})
            assert n > 0, f"{region.name} [{view.name}]: the region shows nothing a user can hold ({', '.join(region.containers)})"
            lines, h = guard_view(page, writes, region, view)
            failures += lines
            held += [f"[{view.name}] {x}" for x in h]
    finally:
        if region.after:
            region.after(page)
    assert not writes.sent, f"{region.name}: the guard sent requests other than GET: {writes.sent}"
    let = f", let through as the page loaded: {'; '.join(writes.let)}" if writes.let else ""
    print(f"{region.name}: checked, {len(SOURCES) + len(region.sources)} data sources in {len(region.views)} view(s); requests other than GET: 0{let}")
    assert not failures, f"{region.name}: {len(failures)} failure(s) of the guard:\n" + "\n".join(failures) + \
        "\nwhat was held:\n" + "\n".join(held)


def test_every_region_has_a_name_of_its_own(case):
    """Every region of the table has a name of its own, by which its test
    is named."""
    assert len({r.name for r in REGIONS}) == len(REGIONS), "every region has a name of its own"
