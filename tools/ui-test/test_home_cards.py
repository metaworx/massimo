# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Home shows a card per Cube (AP HomePage v1.1, Block 6). The two Cubes of
test_room_cube.py, whose rooms carry the same numbers: the second never
connects, so its card shows what the test answers for it, greyed. Every
write is answered by the test: nothing reaches a Cube."""
import copy
import json
from datetime import datetime, timedelta, timezone
from email.utils import format_datetime

import pytest

from conftest import api_call
from helpers import (StubLog, isolate_log, log_event, pick_page_cube, look_at_cube, answered, CUBES,
                     NO_READ as QUIET, TWO_FIRST as FIRST, TWO_OTHER as OTHER, TWO_SECOND as SECOND, VIEWER,
                     choose_dots, config_tab, connect_second, cube_card as card, dots_button, expert, frames,
                     has_focus, held_poll, sign_off, press_house, safe_route, shown_order, scroll_settled,
                     sent_requests, show_view, stub_me, wait_held, wait_rooms, wait_until, run_of, stream_event, house_choices, stub_config_plan)


def fold(page, serial):
    return card(page, serial).locator(".card-fold")


def is_open(page, serial):
    return fold(page, serial).get_attribute("aria-expanded") == "true"


def open_card(page, serial):
    if not is_open(page, serial):
        fold(page, serial).click()
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{serial}\"] .card-rooms .room')", 10), "its tiles"


def room_of(cubes):
    return cubes.rooms()[0]["id"]


def tile_of(page, serial, room):
    return card(page, serial).locator(f'.room[data-id="{room}"]')


def set_modes(cubes, serial, *modes):
    """The rooms of a Cube answered with these modes, one after another, and read."""
    rooms = cubes.first if serial == FIRST else cubes.second
    n = 0
    for room in rooms:
        ths = [d for d in room["devices"] if "thermostat" in d["type"] and d.get("state")]
        if not ths:
            continue
        for d in ths:
            d["state"]["mode"] = modes[min(n, len(modes) - 1)]
        n += 1
    cubes.page.evaluate(f"loadRooms('{serial}')")


def mode_shown(page, serial, case):
    """What the card's head says of the mode: the badge's word below 900 px, else the classes of the buttons in effect."""
    if case.width < 900:
        return card(page, serial).locator(".mode-badge").inner_text().strip()
    return page.evaluate("""(serial) => [...document.querySelectorAll(`.cube-card[data-cube="${serial}"] .mode-btn`)]
      .map((b) => (b.classList.contains('in-effect') ? '+' : b.classList.contains('mixed') ? '~' : '-') + [...b.classList].find((c) => c.startsWith('mode-') && c !== 'mode-btn').slice(5).toUpperCase()).join(' ')""", serial)


def panel(page, serial):
    return card(page, serial).locator(".house-panel")


def test_single_card_open_several_closed_and_kept(page, cubes):
    assert is_open(page, FIRST), "the one card the page started with stays open as a Cube is added"
    assert not is_open(page, SECOND), "the added one is closed"
    page.evaluate("localStorage.removeItem('massimo.cards')")
    page.reload()
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, "document.querySelectorAll('.cube-card .cube-lines li').length > 1", 10), "the lines"
    assert not is_open(page, FIRST) and not is_open(page, SECOND), "several start closed"
    open_card(page, SECOND)
    page.reload()
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{SECOND}\"].open')", 10), "the browser keeps it open"
    assert not is_open(page, FIRST)


def test_closed_card_has_a_line_per_room(page, cubes):
    lines = card(page, SECOND).locator(".cube-lines li")
    assert wait_until(page, f"document.querySelectorAll('.cube-card[data-cube=\"{SECOND}\"] .cube-lines li').length === {len(cubes.second)}", 5)
    assert lines.first.locator("h4").inner_text().startswith(OTHER), "its own Cube's room"
    assert card(page, SECOND).locator(".cube-lines .flame-on, .cube-lines .flame-off").count() == 0, "not connected: heating not known"
    assert card(page, SECOND).locator(".card-offline").is_visible(), "said on the closed card"
    assert card(page, SECOND).locator(".room").count() == 0, "no tile before the card was opened"
    open_card(page, FIRST)
    assert card(page, FIRST).locator(".card-rooms .room h4.room-name").count() == len(cubes.first)
    assert card(page, FIRST).locator(".card-rooms .flame-on, .card-rooms .flame-off").count() > 0, "connected: the tiles' flames"


def test_a_write_from_a_card_reaches_its_cube_alone(page, cubes, case):
    room = room_of(cubes)
    open_card(page, FIRST)
    open_card(page, SECOND)
    assert card(page, SECOND).locator(".card-notice").is_visible(), "the notice inside its card"
    connect_second(page)
    cubes.holding = True
    tile_of(page, SECOND, room).locator(".mode-manual").click()
    cubes.wrote(1)
    # the Cube seen last changes while the write is under way
    look_at_cube(page, FIRST)
    cubes.release()
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{SECOND}\"] .room[data-id=\"{room}\"] .tile-result')"
                      f" && document.querySelector('.cube-card[data-cube=\"{SECOND}\"] .room[data-id=\"{room}\"] .tile-result').textContent !== ''", 5), \
        "said on the tile the write was made on"
    assert tile_of(page, FIRST, room).locator(".tile-result").inner_text() == "", "not on the other Cube's tile of the same number"
    assert [w[1].split("/")[1] for w in cubes.writes] == [SECOND]
    cubes.holding = False
    # the panel of the second card, its ticks and its Send
    press_house(card(page, SECOND), "manu")
    assert panel(page, SECOND).is_visible()
    assert panel(page, FIRST).is_hidden()
    assert len(cubes.writes) == 1, "nothing is sent before Send"
    panel(page, SECOND).locator(".checks label.check-all input").uncheck()
    panel(page, SECOND).locator(f".checks input[value='{room}']").check()
    panel(page, SECOND).locator("button[type=submit]").click()
    cubes.wrote(2)
    assert cubes.writes[1][1] == f"cubes/{SECOND}/rooms/{room}/setpoint"


def test_what_is_typed_and_ticked_stays_while_another_cube_updates(page, cubes, case):
    room = room_of(cubes)
    # as a browser without moveBefore, which drops the focus of what Preact moves: the page gives it back
    page.evaluate("() => { Element.prototype.moveBefore = undefined; }")
    open_card(page, FIRST)
    press_house(card(page, FIRST), "manu")
    field = panel(page, FIRST).locator("input[type=number]")
    field.fill("22.5")
    panel(page, FIRST).locator(f".checks input[value='{room}']").uncheck()
    set_modes(cubes, SECOND, "manual")
    assert wait_until(page, f"{QUIET} && roomsOfCube('{SECOND}').length > 0", 10)
    cubes.event("state", {"cube_serial": SECOND, "device": "0a0a01", "state": cubes.second[0]["devices"][0]})
    assert panel(page, FIRST).is_visible(), "the panel stays open"
    assert field.input_value() == "22.5"
    assert not panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked()


def test_the_mode_in_effect(page, cubes, case, watch):
    watch.expected.append(("/program", 503))  # the panel reads the programmes of a Cube that is not connected
    connect_second(page)
    set_modes(cubes, SECOND, "auto")
    want = "AUTO" if case.width < 900 else "-ECO +AUTO -COMFORT -MANU -HOLIDAY"
    assert wait_until(page, f"{QUIET}", 10)
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{SECOND}\"] .mode-badge.in-effect')", 5)
    assert mode_shown(page, SECOND, case) == want
    set_modes(cubes, SECOND, "boost")
    assert wait_until(page, f"document.querySelector('.cube-card[data-cube=\"{SECOND}\"] .mode-badge').textContent.startsWith('MANU')", 5), "a boost counts as MANU"
    set_modes(cubes, SECOND, "auto", "manual")
    mixed = page.evaluate("t('card.mixed')") if case.width < 900 else "-ECO ~AUTO -COMFORT ~MANU -HOLIDAY"
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{SECOND}\"] .mode-badge.mixed')", 5)
    assert mode_shown(page, SECOND, case) == mixed
    # a choice of a closed card opens the panel over it and sends nothing
    press_house(card(page, SECOND), "eco")
    assert panel(page, SECOND).is_visible() and not is_open(page, SECOND)
    assert panel(page, SECOND).locator("input[value=eco]").is_checked()
    panel(page, SECOND).locator(".form-cancel").click()
    assert panel(page, SECOND).is_hidden()
    control = ".mode-menu > summary" if case.width < 900 else ".mode-buttons .mode-eco"
    assert has_focus(page, f'.cube-card[data-cube="{SECOND}"] {control}'), "the focus back to what opened it"
    assert not cubes.writes


def test_the_menu_of_a_card(page, cubes, case):
    assert card(page, FIRST).locator(".card-dots .card-search").count() == 0, "connected: no search"
    dots_button(card(page, SECOND).locator(".cube-card-head")).click()
    assert card(page, SECOND).locator(".card-updated").is_visible()
    assert card(page, SECOND).locator(".card-search").is_visible()
    dots_button(card(page, SECOND).locator(".cube-card-head")).click()
    choose_dots(card(page, SECOND).locator(".cube-card-head"), ".card-settings")
    assert wait_until(page, f"MassimoParts.pages.isShown('cube') && state.serial === '{SECOND}'", 5), "Cube settings of this Cube"


def test_search_again_of_an_operator_and_where_the_focus_goes(page, cubes, reads):
    stub_me(page, VIEWER["capabilities"] + ["discover"])
    head = card(page, SECOND).locator(".cube-card-head")
    assert card(page, FIRST).locator(".card-dots .menu-items button:not(.card-up, .card-down)").count() == 0, "nothing to do for the connected Cube but to move its card"
    dots_button(head).click()
    assert head.locator(".card-settings").count() == 0 and head.locator(".card-search").is_visible()
    head.locator(".card-search").focus()
    reads.cube(SECOND, connected=True)
    page.evaluate("loadCubes()")
    assert wait_until(page, f"!document.querySelector('.cube-card[data-cube=\"{SECOND}\"] .card-search')", 5), "Search again gone"
    assert has_focus(page, f'.cube-card[data-cube="{SECOND}"] .card-dots > summary'), "the focus on ⋯"
    page.unroute("**/api/v1/me")


def test_a_viewer_sees_the_summary_without_commands(page, cubes):
    stub_me(page, VIEWER["capabilities"])
    open_card(page, FIRST)
    assert wait_until(page, "!document.querySelector('.mode-menu, .mode-btn')", 5), "no commands"
    assert card(page, FIRST).locator(".house-range").is_visible(), "the summary"
    assert card(page, FIRST).locator(".mode-sign").is_visible(), "a plain sign"
    head = card(page, FIRST).locator(".cube-card-head")
    dots_button(head).click()
    assert head.locator(".card-updated").is_visible(), "when the Cube was read, which a viewer may see"
    assert head.locator(".card-dots .menu-items button:not(.card-up, .card-down)").count() == 0, "nothing to do but to move its card"
    page.unroute("**/api/v1/me")


def test_figures_for_an_expert_only(page, cubes):
    open_card(page, FIRST)
    assert card(page, FIRST).locator(".card-figures").is_hidden()
    expert(page, True)
    assert card(page, FIRST).locator(".card-figures").is_visible()


def test_a_card_brought_into_view_empties_nothing(page, cubes, case):
    press_house(card(page, FIRST), "manu")
    field = panel(page, FIRST).locator("input[type=number]")
    field.fill("23")
    assert not is_open(page, SECOND)
    look_at_cube(page, SECOND)
    assert wait_until(page, f"state.serial === '{SECOND}'", 5)
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{SECOND}\"].open .card-rooms .room')", 10), "its card open"
    assert is_open(page, FIRST), "the other stays open"
    assert wait_until(page, f"(() => {{ const r = document.querySelector('.cube-card[data-cube=\"{SECOND}\"]').getBoundingClientRect(); "
                      "return r.top >= -1 && r.top < innerHeight / 2; })()", 5), "scrolled to it"
    assert panel(page, FIRST).is_visible() and field.input_value() == "23", "what was typed stays"


def sign_uses(page, serial):
    """The symbols the signs beside a card's name draw."""
    return page.evaluate("""(serial) => [...document.querySelectorAll(`.cube-card[data-cube="${serial}"] .card-signs svg use`)]
      .map((u) => u.getAttribute('href').slice(1))""", serial)


def test_the_flame_says_whether_a_room_heats(page, cubes):
    open_card(page, FIRST)
    rooms = cubes.rooms()
    for n, room in enumerate(rooms):
        for d in room["devices"]:
            if d["type"].startswith("radiator") and d.get("state"):
                d["state"]["valve_pct"] = 40 if n == 0 else 0
    page.evaluate(f"loadRooms('{FIRST}')")
    for n, room in enumerate(rooms):
        kind = "flame-on" if n == 0 else "flame-off"
        flame = tile_of(page, FIRST, room["id"]).locator(".flame")
        assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{FIRST}\"] .room[data-id=\"{room['id']}\"] .{kind}')", 5), kind
        assert flame.locator("use[href='#icon-flame']").count() == 1
    filled = card(page, FIRST).locator(".card-rooms .flame-on .ni").first.evaluate("(e) => getComputedStyle(e).fill")
    outline = card(page, FIRST).locator(".card-rooms .flame-off .ni").first.evaluate("(e) => getComputedStyle(e).fill")
    assert filled != "none" and outline == "none", f"filled while heating, else an outline: {filled} {outline}"
    assert card(page, SECOND).locator(".cube-lines .flame-unknown").first.inner_text() == "–", "not connected: a dash"


def test_the_signs_of_a_cube_beside_its_name(page, cubes, reads):
    far = "2099-01-01T00:00:00Z"
    device = next(d for r in cubes.first for d in r["devices"] if d.get("state"))
    problem = {**device, "room": "Kitchen", "window": {"warn_at": far, "alert_at": far},
               "state": {**device["state"], "window_open": True, "battery_low": True, "link_error": True}}
    reads.cube(FIRST, problems=[])
    reads.cube(SECOND, problems=[problem], connected=True)
    page.evaluate("loadCubes()")
    assert wait_until(page, f"document.querySelectorAll('.cube-card[data-cube=\"{SECOND}\"] .card-signs svg').length >= 4", 5), sign_uses(page, SECOND)
    uses = " ".join(sign_uses(page, SECOND))
    for word in ("net", "window", "battery", "radio"):
        assert word in uses, f"the {word} sign: {uses}"
    others = " ".join(sign_uses(page, FIRST))
    assert not any(word in others for word in ("window", "battery", "radio")), f"of its own Cube alone: {others}"


def test_the_disk_is_on_its_own_cubes_card(page, cubes):
    """A room's form of the first Cube left unsaved: one disk, on the cube
    of its own card, none on the other's (AP HomePage, D20-A)."""
    open_card(page, FIRST)
    tile = tile_of(page, FIRST, room_of(cubes))
    tile.locator(".tile-cog").click()
    field = tile.locator(".config-body form input:visible").first
    field.fill("19.5" if field.get_attribute("type") == "number" else "Typed")
    page.evaluate("document.activeElement.blur()")
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{FIRST}\"] header .card-disk')", 5), "its disk"
    assert card(page, FIRST).locator("header .card-disk").count() == 1
    assert card(page, SECOND).locator("header .card-disk").count() == 0, "none on the other Cube's card"


def test_a_cube_not_connected_shows_what_was_last_read_greyed(page, cubes, case, reads, watch):
    reads.cube(SECOND, updated="2026-12-28T17:42:00Z")
    page.evaluate("loadCubes()")
    set_modes(cubes, SECOND, "manual")
    head = card(page, SECOND).locator(".cube-card-head")
    control = head.locator(".mode-menu > summary" if case.width < 900 else ".mode-buttons .mode-manu")
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{SECOND}\"] .mode-badge.in-effect')", 5), "the last mode"
    assert control.get_attribute("aria-disabled") == "true", "greyed"
    assert control.inner_text().strip() == page.evaluate("t('mode.manu')")
    if case.width >= 900:
        assert head.locator(".mode-btn:not([aria-disabled=true])").count() == 0, "every button"
    control.click(force=True)  # greyed, not disabled: the click says why
    assert head.locator(".tip-text.tip-on").inner_text() == page.evaluate("t('card.offline')"), "why"
    assert head.locator(".mode-menu[open]").count() == 0 and panel(page, SECOND).is_hidden(), "nothing opens"
    said = card(page, SECOND).locator(".card-offline").inner_text()
    assert said.startswith(page.evaluate("t('card.offlineRead', { time: '' })").rstrip()), said
    lines = card(page, SECOND).locator(".cube-lines li")
    assert lines.count() == len(cubes.second), "its room lines"
    assert card(page, SECOND).locator(".cube-lines .flame-unknown").count() == len(cubes.second), "dashes"
    assert not cubes.writes


def test_a_radiator_thermostat_plus_heats_too(page, cubes):
    open_card(page, FIRST)
    room = cubes.rooms()[0]
    for d in room["devices"]:
        if d["type"].startswith("radiator") and d.get("state"):
            d.update(type="radiator_thermostat_plus")
            d["state"]["valve_pct"] = 40
    page.evaluate(f"loadRooms('{FIRST}')")
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{FIRST}\"] .room[data-id=\"{room['id']}\"] .flame-on')", 5), "an RT+ heats"


def test_the_summary_counts_every_room_with_an_rt(page, cubes):
    open_card(page, FIRST)
    rooms = cubes.rooms()
    for d in rooms[0]["devices"]:
        if d["type"].startswith("radiator"):
            d["stale"] = True  # its heating is not known, the room has its RT all the same
    page.evaluate(f"loadRooms('{FIRST}')")
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{FIRST}\"] .room[data-id=\"{rooms[0]['id']}\"] .flame-unknown')", 5)
    heating = card(page, FIRST).locator(".card-rooms .room .flame-on").count()
    want = page.evaluate("([n, heating]) => tn('card.heatingRooms', n, { heating })", [len(rooms), heating])
    assert card(page, FIRST).locator(".range-heat > span:last-child").inner_text() == want


def test_the_certificate_line_goes_while_scrolled(page, cubes):
    page.evaluate("document.getElementById('tls-notice').classList.remove('hidden'); document.body.classList.add('scrolled')")
    assert page.locator("#tls-notice").is_hidden()


def test_the_cube_chosen_by_the_page_keeps_the_cards_as_they_are(page, cubes):
    kept = page.evaluate("localStorage.getItem('massimo.cards')")
    dots_button(card(page, SECOND).locator(".cube-card-head")).click()
    choose_dots(card(page, SECOND).locator(".cube-card-head"), ".card-settings")
    assert wait_until(page, f"MassimoParts.pages.isShown('cube') && state.serial === '{SECOND}'", 5)
    page.locator("#view-tiles").click()
    assert not is_open(page, SECOND), "Cube settings opens no card"
    assert page.evaluate("localStorage.getItem('massimo.cards')") == kept, "and the browser keeps what it had"


def test_a_form_opened_of_another_cube_is_in_sight(page, cubes, case):
    """A form opened from the pile for a room of a Cube not chosen: its card
    opens and the field with the focus is in the window."""
    page.set_viewport_size({"width": case.width, "height": 420})  # so low that the card's head and the tile do not both fit
    room = cubes.rooms()[-1]["id"]  # the lowest tile, far below its card's head
    # the second Cube's room settings answered with the first's, which the test's server can read
    safe_route(page, f"**/api/v1/cubes/{SECOND}/rooms/**", lambda route: route.fulfill(
        status=200, content_type="application/json", body=json.dumps(api_call("GET", "api/v1/" + route.request.url.split("/api/v1/", 1)[1].replace(SECOND, FIRST)))))
    connect_second(page)
    open_card(page, SECOND)
    tile_of(page, SECOND, room).locator(".tile-cog").click()
    tile_of(page, SECOND, room).locator(".config-body form").first.wait_for()
    config_tab(tile_of(page, SECOND, room), "temps")
    field = tile_of(page, SECOND, room).locator(".config-body input[name=comfort_temp]")
    field.fill("23.5" if field.input_value() != "23.5" else "24.0")
    fold(page, SECOND).click()
    open_card(page, FIRST)
    look_at_cube(page, FIRST)
    page.locator("#cube-problems .problems-sum").click()
    page.locator("#cube-problems .problems-list .problem-action").first.click()
    assert wait_until(page, "document.activeElement && document.activeElement.name === 'comfort_temp'", 5), "the focus in the form"
    scroll_settled(page)  # nothing scrolls it away afterwards
    box = page.evaluate("(() => { const r = document.activeElement.getBoundingClientRect(); return [r.top, r.bottom, innerHeight]; })()")
    assert box[0] >= 0 and box[1] <= box[2], f"in sight: {box}"


def test_a_load_reads_each_cube_once(page, cubes):
    asked = []
    page.on("request", lambda r: asked.append(r.url))
    page.reload()
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, f"state.eventsOpen && cubeFresh('{SECOND}') && {QUIET}", 20)
    frames(page)
    for serial in (FIRST, SECOND):
        reads = [u for u in asked if u.endswith(f"/cubes/{serial}/rooms?devices=all")]
        assert len(reads) == 1, f"{serial}: {len(reads)} reads"


def test_hovering_a_card_shows_no_other_tiles_steppers(page, cubes):
    open_card(page, FIRST)
    if not page.evaluate("matchMedia('(hover: hover) and (pointer: fine)').matches"):
        pytest.skip("steppers hide where there is a mouse alone")
    shown = lambda: card(page, FIRST).locator(".room .step-plus").evaluate_all("(all) => all.map((e) => getComputedStyle(e).opacity)")
    fold(page, FIRST).hover()
    fold(page, FIRST).focus()
    assert wait_until(page, f"[...document.querySelectorAll('.cube-card[data-cube=\"{FIRST}\"] .room .step-plus')].every((e) => getComputedStyle(e).opacity === '0')", 5), shown()
    card(page, FIRST).locator(".room .tile-head").first.hover()
    assert wait_until(page, f"getComputedStyle(document.querySelector('.cube-card[data-cube=\"{FIRST}\"] .room .step-plus')).opacity === '1'", 5), shown()
    assert shown().count("1") == 1, shown()


def test_the_focus_of_a_card_that_goes(page, cubes, reads):
    card(page, SECOND).locator(".card-fold").focus()
    reads.change(CUBES, without_second)
    page.evaluate("loadCubes()")
    assert wait_until(page, f"!document.querySelector('.cube-card[data-cube=\"{SECOND}\"]')", 5)
    assert has_focus(page, f'.cube-card[data-cube="{FIRST}"] .card-fold', 5), "the next card's name"
    reads.change(CUBES, lambda listed: [])
    page.evaluate("loadCubes()")
    assert has_focus(page, "#rooms-title", 5), "no card left: the page's title"


def without_second(listed):
    return [c for c in listed if c["serial"] != SECOND]


def test_an_open_panel_stays_with_its_card_across_the_widths(page, cubes, case):
    press_house(card(page, FIRST), "manu")
    other = 390 if case.width >= 900 else 1100
    size = page.viewport_size
    try:
        page.set_viewport_size({"width": other, "height": size["height"]})
        assert wait_until(page, f"""(() => {{ const p = document.querySelector('.cube-card[data-cube="{FIRST}"] .house-panel').getBoundingClientRect();
          const h = document.querySelector('.cube-card[data-cube="{FIRST}"] .head-end').getBoundingClientRect(); return Math.abs(p.top - h.bottom) < 40; }})()""", 5), "under the head"
        panel(page, FIRST).locator("input[type=number]").focus()
        page.keyboard.press("Escape")
        assert panel(page, FIRST).is_hidden()
        assert wait_until(page, f"!!document.activeElement.closest('.cube-card[data-cube=\"{FIRST}\"] .head-end') && document.activeElement.getClientRects().length > 0", 5), \
            page.evaluate("document.activeElement.outerHTML.slice(0, 80)")
    finally:
        page.set_viewport_size(size)


def test_a_long_name_takes_a_second_line(page, cubes, reads):
    reads.cube(FIRST, name="The grandparents' annexe behind the garden wall")
    page.evaluate("loadCubes()")
    assert wait_until(page, f"document.querySelector('.cube-card[data-cube=\"{FIRST}\"] .card-name').textContent.startsWith('The grand')", 5)
    cut = card(page, FIRST).locator("h3.card-title").evaluate("(h) => [h.scrollWidth - h.clientWidth, getComputedStyle(h).whiteSpace]")
    assert cut[0] <= 0 and cut[1] == "normal", cut


def test_a_failed_read_is_said_on_its_card(page, cubes, watch):
    watch.expected.append(("devices=all", 503))
    unread = card(page, FIRST).locator(".card-unread")
    assert unread.count() == 0
    cubes.failing_first = 1
    page.evaluate(f"loadRooms('{FIRST}').catch(() => {{}})")
    unread.wait_for(state="visible")
    assert unread.inner_text().startswith(page.evaluate("t('msg.cannotLoad', { error: '' })").rstrip())
    page.evaluate(f"loadRooms('{FIRST}')")
    unread.wait_for(state="detached")
    # rooms on their way are said only where they take long
    cubes.holding_read = True
    page.evaluate(f"forgetCubeData('{SECOND}'); loadRooms('{SECOND}'); 0")
    assert card(page, SECOND).locator(".card-unread").count() == 0, "a read is short"
    card(page, SECOND).locator(".card-unread").wait_for(state="visible")
    cubes.release_reads()
    card(page, SECOND).locator(".card-unread").wait_for(state="detached")


def test_the_rules_of_a_cube_are_asked_again_once_it_has_connected(page, cubes, reads):
    asked = []
    page.on("request", lambda r: asked.append(r.url) if r.url.endswith(f"/api/v1/cubes/{SECOND}") else None)
    again = "async () => { await loadCubes(); await loadCubes(); await loadCubes(); }"
    assert page.evaluate(f"state.tz['{SECOND}']") is None, "none of a Cube that never connected"
    page.evaluate(again)
    assert asked == [], "not at every load"
    connect_second(page)
    assert wait_held(page, asked), "asked as it has connected"
    page.evaluate(again)
    frames(page)
    assert len(asked) == 1, f"once: a connected Cube's failed read is not asked again at every load: {asked}"


def test_without_the_stream_a_failed_cube_waits(page, cubes, watch):
    watch.expected.append(("devices=all", 503))
    cubes.choose_second(held=False, fold=False)
    cubes.failing_first = 99
    page.evaluate(f"loadRooms('{FIRST}').catch(() => {{}})")
    card(page, FIRST).locator(".card-unread").wait_for()
    page.evaluate("closeEvents()")
    asked = []
    page.on("request", lambda r: asked.append(r.url) if r.url.endswith(f"/cubes/{FIRST}/rooms?devices=all") else None)
    page.evaluate("async () => { await poll(); await new Promise((r) => setTimeout(r, 500)); }")
    assert asked == [], "left alone"
    page.evaluate("async () => { await poll(true); await new Promise((r) => setTimeout(r, 500)); }")
    assert len(asked) == 1, f"asked for by a person: {asked}"
    cubes.failing_first = 0


def test_a_device_list_in_a_closed_card_is_not_open(page, cubes):
    open_card(page, SECOND)
    assert not page.evaluate("somethingOpen()")
    tile_of(page, SECOND, room_of(cubes)).locator(".tile-info").click()
    assert page.evaluate("somethingOpen()"), "a list that is seen"
    fold(page, SECOND).click()
    assert not page.evaluate("somethingOpen()"), "one in a closed card is not"


def test_a_cube_not_connected_is_greyed_without_a_filter(page, cubes):
    open_card(page, SECOND)
    filters = card(page, SECOND).locator(".cube-card-head ~ *, .cube-card-head ~ * *").evaluate_all("(all) => [...new Set(all.map((e) => getComputedStyle(e).filter))]")
    assert filters == ["none"], filters


def test_the_panel_closes_outside_only_while_nothing_was_changed(page, cubes, case):
    room = room_of(cubes)
    outside = page.locator("#rooms-title")
    press_house(card(page, FIRST), "manu")
    field = panel(page, FIRST).locator("input[type=number]")
    default = field.input_value()
    outside.click()
    assert panel(page, FIRST).is_hidden(), "nothing changed: closed"
    press_house(card(page, FIRST), "manu")
    field.fill("23.5")
    panel(page, FIRST).locator(f".checks input[value='{room}']").uncheck()
    outside.click()
    assert panel(page, FIRST).is_visible(), "changed: it stays"
    panel(page, FIRST).locator("input[type=number]").focus()
    page.keyboard.press("Escape")
    assert panel(page, FIRST).is_hidden(), "Escape closes"
    press_house(card(page, FIRST), "manu")
    assert field.input_value() == default, "the temperature forgotten"
    assert panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked(), "and the room's tick"
    panel(page, FIRST).locator(f".checks input[value='{room}']").uncheck()
    panel(page, FIRST).locator(".form-cancel").click()
    press_house(card(page, FIRST), "manu")
    assert panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked(), "Cancel forgets alike"
    assert not cubes.writes


ONE_SETTING = "page.cubes_loaded"


@pytest.fixture
def one(page, cubes):
    """The server told to load one Cube at a time, the page loaded anew, both cards closed."""
    api_call("PUT", "api/v1/settings", {ONE_SETTING: "one"})
    try:
        page.evaluate("() => { localStorage.removeItem('massimo.cards'); localStorage.removeItem('massimo.card.one'); }")
        page.reload()
        wait_rooms(page, selector=".cube-card", state="attached")
        assert wait_until(page, f"state.cubesLoaded === 'one' && state.eventsOpen && {QUIET}", 20), "one Cube at a time"
        yield cubes
    finally:
        api_call("PUT", "api/v1/settings", {ONE_SETTING: None})


def asked_of(page):
    """The URLs the page asks for from now on."""
    asked = []
    page.on("request", lambda r: asked.append(r.url))
    return asked


def room_reads(asked, serial):
    return len([u for u in asked if u.endswith(f"/cubes/{serial}/rooms?devices=all")])


def streams(asked):
    """The Cube of each event stream opened, "" for the stream of every Cube."""
    found = []
    for u in asked:
        path = u.split("/api/v1/", 1)[-1].split("?")[0]
        if path == "events":
            found.append("")
        elif path.startswith("cubes/") and path.endswith("/events"):
            found.append(path.split("/")[1])
    return found


def followed(page, serial):
    assert wait_until(page, f"state.eventsOpen && state.eventsCube === '{serial}' && cubeFresh('{serial}') && {QUIET}", 20), f"{serial} read and followed"
    frames(page)


def switch_to(page, serial):
    fold(page, serial).click()
    followed(page, serial)


def test_one_cube_reads_and_follows_the_open_card_alone(page, one):
    asked = asked_of(page)
    page.reload()
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, f"state.eventsOpen && state.eventsCube === '{FIRST}' && {QUIET}", 20), "every card closed: the stream of the Cube seen last"
    frames(page)
    assert card(page, FIRST).is_visible() and card(page, SECOND).is_visible(), "a card per Cube all the same"
    assert not is_open(page, FIRST) and not is_open(page, SECOND)
    for serial in (FIRST, SECOND):
        assert card(page, serial).locator(".cube-lines, .mode-badge, .mode-buttons").count() == 0, f"{serial} closed: no lines and no mode"
    assert card(page, SECOND).locator(".card-offline").is_visible(), "not connected is said"
    assert room_reads(asked, FIRST) == 0 and room_reads(asked, SECOND) == 0, asked
    assert streams(asked) == [FIRST], streams(asked)

    del asked[:]
    switch_to(page, SECOND)
    assert card(page, SECOND).locator(".card-rooms .room").first.is_visible(), "its tiles"
    assert room_reads(asked, SECOND) == 1 and room_reads(asked, FIRST) == 0, asked
    assert streams(asked) == [SECOND], streams(asked)

    del asked[:]
    switch_to(page, FIRST)
    assert is_open(page, FIRST) and not is_open(page, SECOND), "one card open at a time"
    assert room_reads(asked, FIRST) == 1 and room_reads(asked, SECOND) == 0, asked
    assert streams(asked) == [FIRST], streams(asked)
    assert card(page, SECOND).locator(".cube-lines").count() == 0

    del asked[:]
    fold(page, FIRST).click()
    page.evaluate("async () => { await poll(); await poll(true); }")
    assert wait_until(page, QUIET, 10)
    frames(page)
    assert not is_open(page, FIRST)
    assert room_reads(asked, FIRST) == 0 and room_reads(asked, SECOND) == 0, f"nothing read with every card closed: {asked}"
    assert streams(asked) == [] and page.evaluate("state.eventsCube") == FIRST, "the stream stays"


def test_one_cube_keeps_what_was_typed_and_shows_nothing_old(page, one):
    room = room_of(one)
    switch_to(page, FIRST)
    press_house(card(page, FIRST), "manu")
    field = panel(page, FIRST).locator("input[type=number]")
    field.fill("22.5")
    panel(page, FIRST).locator(f".checks input[value='{room}']").uncheck()
    switch_to(page, SECOND)
    assert panel(page, FIRST).is_hidden(), "hidden with its card"
    one.holding_first = True
    fold(page, FIRST).click()
    assert wait_held(page, one.first_held), "read again"
    card(page, FIRST).locator(".card-unread").wait_for()
    assert card(page, FIRST).locator(".card-rooms").is_hidden(), "nothing of before shown as current"
    assert panel(page, FIRST).is_hidden()
    one.release_first()
    followed(page, FIRST)
    assert card(page, FIRST).locator(".card-rooms").is_visible()
    assert panel(page, FIRST).is_visible(), "the panel as it was left"
    assert field.input_value() == "22.5"
    assert not panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked()
    assert not one.writes


def test_one_cube_a_write_of_a_closed_card_ends_on_its_cube(page, one, case):
    room = room_of(one)
    switch_to(page, SECOND)
    connect_second(page)
    one.holding = True
    tile_of(page, SECOND, room).locator(".mode-manual").click()
    one.wrote(1)
    switch_to(page, FIRST)
    one.release()
    name = page.evaluate(f"state.cubes.find((c) => c.serial === '{SECOND}').name")
    assert wait_until(page, "document.getElementById('message').textContent.includes(%s)" % json.dumps(name), 5), "said on the message line, with its Cube"
    assert [w[1].split("/")[1] for w in one.writes] == [SECOND]
    assert tile_of(page, FIRST, room).locator(".tile-result").inner_text() == ""


def test_the_setting_changes_over_while_the_page_is_open(page, cubes):
    room = room_of(cubes)
    open_card(page, FIRST)
    open_card(page, SECOND)
    look_at_cube(page, FIRST)
    press_house(card(page, FIRST), "manu")
    field = panel(page, FIRST).locator("input[type=number]")
    field.fill("22.5")
    panel(page, FIRST).locator(f".checks input[value='{room}']").uncheck()
    api_call("PUT", "api/v1/settings", {ONE_SETTING: "one"})
    try:
        asked = asked_of(page)
        page.evaluate("checkVersion()")
        followed(page, FIRST)
        assert is_open(page, FIRST) and not is_open(page, SECOND), "the Cube seen last's card stays open"
        assert field.input_value() == "22.5" and panel(page, FIRST).is_visible()
        assert streams(asked) == [FIRST], streams(asked)
        api_call("PUT", "api/v1/settings", {ONE_SETTING: None})
        del asked[:]
        page.evaluate("checkVersion()")
        assert wait_until(page, f"state.cubesLoaded === 'all' && state.eventsOpen && state.eventsCube === null && cubeFresh('{SECOND}') && {QUIET}", 20), "all again"
        frames(page)
        assert is_open(page, FIRST) and is_open(page, SECOND), "the cards as the browser keeps them"
        assert room_reads(asked, SECOND) >= 1 and streams(asked) == [""], asked
        assert field.input_value() == "22.5"
        assert not panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked()
    finally:
        api_call("PUT", "api/v1/settings", {ONE_SETTING: None})


def held_send(page, cubes, choice="manu"):
    """The first card's panel with its first RT room unticked, sent, the write (or with AUTO the check's read) held."""
    room = room_of(cubes)
    press_house(card(page, FIRST), choice)
    panel(page, FIRST).locator(f".checks input[value='{room}']").uncheck()
    cubes.holding, cubes.holding_first = True, choice == "auto"
    panel(page, FIRST).locator("button[type=submit]").click()
    if choice == "auto":
        assert wait_held(page, cubes.first_held), "the check's read"
    else:
        cubes.wrote(1)
    return room


@pytest.mark.parametrize("end", ["sent", "refused", "checking"])
def test_a_panel_closed_while_it_sends_forgets_once_the_send_ends(page, cubes, case, watch, end):
    room = held_send(page, cubes, "auto" if end == "checking" else "manu")
    panel(page, FIRST).locator(".form-cancel").click()
    assert panel(page, FIRST).is_hidden()
    cubes.holding = False
    if end == "checking":
        cubes.release_first()
    elif end == "refused":
        watch.expected.append(("/setpoint", 409))
        cubes.refuse()
    while cubes.held:
        cubes.release()
    assert wait_until(page, f"{QUIET} && !MassimoParts.rooms.houseOpen()", 10)
    for _ in range(20):
        while cubes.held:
            cubes.release()
        frames(page)
    press_house(card(page, FIRST), "manu")
    assert panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked(), "no room left out of the next command"
    if end == "checking":
        assert not cubes.writes, "nothing was sent"


def test_all_sent_a_click_outside_closes_again(page, cubes):
    press_house(card(page, FIRST), "manu")
    panel(page, FIRST).locator("input[type=number]").fill("23.5")
    panel(page, FIRST).locator("button[type=submit]").click()
    assert wait_until(page, "!!document.querySelector('.house-panel .tile-result.ok .result-x')", 10), "all sent"
    page.locator("#rooms-title").click()
    assert panel(page, FIRST).is_hidden()


def test_a_change_made_while_it_sends_is_not_sent(page, cubes):
    held_send(page, cubes)
    panel(page, FIRST).locator("input[type=number]").fill("24.5")
    cubes.holding = False
    for _ in range(20):
        while cubes.held:
            cubes.release()
        frames(page)
    assert wait_until(page, "!!document.querySelector('.house-panel .tile-result.ok .result-x')", 10), "all sent"
    page.locator("#rooms-title").click()
    assert panel(page, FIRST).is_visible(), "what was changed meanwhile keeps the panel"
    panel(page, FIRST).locator(".form-cancel").click()


def on_top(item):
    """Whether nothing lies over the middle of the element."""
    item.scroll_into_view_if_needed()
    return item.evaluate("(e) => { const b = e.getBoundingClientRect(); return e.contains(document.elementFromPoint(b.x + b.width / 2, b.y + b.height / 2)); }")


def test_the_menus_of_a_head_open_above_a_changed_panel(page, cubes, case):
    press_house(card(page, FIRST), "manu")
    panel(page, FIRST).locator("input[type=number]").fill("23.5")
    card(page, FIRST).locator(".card-dots > summary").click()
    assert on_top(card(page, FIRST).locator(".card-dots .card-settings")), "⋯ above the panel"
    page.keyboard.press("Escape")
    if case.width < 900:
        card(page, FIRST).locator(".mode-menu > summary").click()
        assert on_top(card(page, FIRST).locator(".mode-menu .choice-manu")), "the mode's menu above the panel"
        card(page, FIRST).locator(".mode-menu .choice-manu").click()
    else:
        card(page, FIRST).locator(".mode-btn.mode-manu").click()
    assert panel(page, FIRST).locator("input[type=number]").input_value() == "23.5", "the mode pressed again keeps what was typed"
    panel(page, FIRST).locator(".form-cancel").click()


def test_escape_on_another_page_leaves_the_panel_of_cubes(page, cubes):
    press_house(card(page, FIRST), "manu")
    field = panel(page, FIRST).locator("input[type=number]")
    field.fill("23.5")
    show_view(page, "log")
    assert page.evaluate("MassimoParts.rooms.houseOpen()"), "changed: it counts while out of sight"
    page.keyboard.press("Escape")
    show_view(page, "tiles")
    assert panel(page, FIRST).is_visible() and field.input_value() == "23.5", "as it was left"
    panel(page, FIRST).locator(".form-cancel").click()


def test_a_failed_read_of_a_connected_cubes_rules_is_asked_again(page, cubes, watch):
    watch.expected.append((f"/cubes/{SECOND}", 503))
    asked = []

    def answer(route):
        asked.append(1)
        if len(asked) == 1:
            route.fulfill(status=503, content_type="application/json", body='{"error": "no"}')
        else:
            route.fulfill(status=200, content_type="application/json", body=json.dumps({**api_call("GET", f"api/v1/cubes/{FIRST}"), "serial": SECOND}))

    routed = safe_route(page, f"**/api/v1/cubes/{SECOND}", answer)
    connect_second(page)
    assert wait_until(page, f"{QUIET} && state.tz['{SECOND}'] === undefined", 10) and asked, "the first read failed"
    again = "async () => { await loadCubes(); await loadCubes(); await loadCubes(); }"
    page.evaluate(again)
    assert len(asked) == 1, f"left alone for a minute: {len(asked)}"
    # a minute later
    page.evaluate("() => { const now = Date.now; Date.now = () => now() + 61000; }")
    page.evaluate("loadCubes()")
    assert wait_until(page, f"state.tz['{SECOND}'] !== undefined", 10) and len(asked) == 2, f"asked again: {len(asked)}"
    page.unroute(f"**/api/v1/cubes/{SECOND}", routed)


def test_a_reconnect_asks_for_the_rules_at_once(page, cubes, reads, watch):
    watch.expected.append((f"/cubes/{SECOND}", 503))
    asked = []

    def answer(route):
        asked.append(1)
        route.fulfill(status=503, content_type="application/json", body='{"error": "no"}')

    routed = safe_route(page, f"**/api/v1/cubes/{SECOND}", answer)
    reads.cube(SECOND, connected=True)
    page.evaluate("async () => { await loadCubes(); await loadCubes(); }")
    assert wait_until(page, QUIET, 10) and len(asked) == 1, asked
    reads.cube(SECOND, connected=False)
    page.evaluate("async () => { await loadCubes(); }")
    reads.cube(SECOND, connected=True)
    page.evaluate("async () => { await loadCubes(); await loadCubes(); }")
    assert wait_until(page, QUIET, 10) and len(asked) == 2, f"at once as it connects again, then left alone: {asked}"
    page.unroute(f"**/api/v1/cubes/{SECOND}", routed)


def test_the_rules_are_asked_no_further_after_a_sign_out(page, cubes, reads, watch):
    watch.expected.append((f"/cubes/{SECOND}", 503))
    third = "KEQ0000720"
    asked, held = [], []

    def with_third(body):
        return body + [{**body[-1], "serial": third, "name": "Third", "connected": True}]

    def answer(route):
        path = route.request.url.split("/api/v1/", 1)[1]
        if "/" in path[len("cubes/"):]:  # its rooms and devices
            route.fulfill(status=200, content_type="application/json", body="[]")
            return
        asked.append(path)
        held.append(route)

    second = safe_route(page, f"**/api/v1/cubes/{SECOND}", answer)
    last = safe_route(page, f"**/api/v1/cubes/{third}**", answer)
    reads.change("**/api/v1/cubes", with_third)
    reads.cube(SECOND, connected=True)
    page.evaluate("loadCubes()")
    assert wait_held(page, held), "the second Cube's rules asked for"
    page.evaluate("MassimoParts.signedOut()")
    held.pop().fulfill(status=503, content_type="application/json", body='{"error": "no"}')
    frames(page)
    frames(page)
    assert asked == [f"cubes/{SECOND}"], f"no further Cube asked: {asked}"
    page.unroute(f"**/api/v1/cubes/{SECOND}", second)
    page.unroute(f"**/api/v1/cubes/{third}**", last)


def test_without_the_stream_the_other_cubes_are_read_soon(page, cubes):
    held, asked = [], asked_of(page)
    routed = safe_route(page, "**/api/v1/events?*", held.append)
    page.reload()
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, f"cubeLoaded('{SECOND}')", 6), "read without the stream"
    assert not page.evaluate("state.eventsOpen") and room_reads(asked, SECOND) == 1
    for route in held:
        route.continue_()
    page.unroute("**/api/v1/events?*", routed)
    assert wait_until(page, "state.eventsOpen", 20)


def test_a_viewers_mode_is_greyed_for_a_cube_not_connected(page, cubes):
    stub_me(page, VIEWER["capabilities"])
    page.evaluate("loadMeAndPreferences()")
    sign = card(page, SECOND).locator(".mode-sign")
    sign.wait_for()
    colour = "(e) => getComputedStyle(e).color"
    assert sign.evaluate(colour) != card(page, FIRST).locator(".mode-sign").evaluate(colour), "greyed"


NEW_ROOM = 77


def add_room(cubes):
    """A room added to the first Cube, a copy of its first one."""
    new = copy.deepcopy(cubes.first[0])
    new.update(id=NEW_ROOM, name="New room")
    cubes.first.append(new)


def held_ticket(page, path):
    """The stream's tickets of the path held back: the routes, and what lets them go."""
    held = []
    routed = safe_route(page, f"**/api/v1/{path}/ticket", held.append)

    def release():
        for route in held:
            route.continue_()
        page.unroute(f"**/api/v1/{path}/ticket", routed)

    return held, release


def shows_the_new_room_and_holiday_reaches_it(page, cubes):
    assert wait_until(page, f"roomsOfCube('{FIRST}').some((r) => r.id === {NEW_ROOM})", 5), "added before the stream opened: read as it opens"
    open_card(page, FIRST)
    assert wait_until(page, f"!!document.querySelector('.cube-card[data-cube=\"{FIRST}\"] .room[data-id=\"{NEW_ROOM}\"]')", 5)
    press_house(card(page, FIRST), "holiday")
    panel(page, FIRST).locator("button[type=submit]").click()
    path = f"cubes/{FIRST}/rooms/{NEW_ROOM}/setpoint"
    for _ in range(100):
        if path in [w[1] for w in cubes.writes]:
            break
        frames(page)
    assert path in [w[1] for w in cubes.writes], "the whole Cube"


def test_one_cube_what_changes_before_the_stream_is_not_lost(page, one):
    switch_to(page, SECOND)
    held, release = held_ticket(page, f"cubes/{FIRST}/events")
    fold(page, FIRST).click()
    assert wait_until(page, f"cubeLoaded('{FIRST}') && !state.data['{FIRST}'].old && {QUIET}", 10), "read without the stream"
    assert held
    add_room(one)
    release()
    shows_the_new_room_and_holiday_reaches_it(page, one)


def test_what_changes_before_the_stream_is_not_lost(page, cubes):
    held, release = held_ticket(page, "events")
    page.reload()
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, f"cubeLoaded('{FIRST}') && {QUIET}", 10), "read without the stream"
    assert held
    add_room(cubes)
    release()
    shows_the_new_room_and_holiday_reaches_it(page, cubes)


@pytest.mark.parametrize("view", ["log", "cube"])
def test_one_cube_what_changes_while_the_card_is_closed_is_read(page, one, view):
    page.reload()  # every card closed: nothing of the Cube's rooms read yet
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, f"state.eventsOpen && {QUIET}", 20)
    assert not page.evaluate(f"cubeLoaded('{FIRST}')")
    show_view(page, view)
    assert wait_until(page, f"cubeFresh('{FIRST}')", 4), "read as the page that shows it is, before any poll"
    show_view(page, "tiles")
    switch_to(page, FIRST)
    fold(page, FIRST).click()
    one.first[0]["name"] = "Renamed"
    one.event("metadata", {"kind": "metadata", "cube_serial": FIRST})
    frames(page)
    show_view(page, view)
    assert wait_until(page, f"roomsOfCube('{FIRST}')[0].name === 'Renamed'", 10), "read as the page that names it is shown"
    show_view(page, "tiles")


def test_the_setting_and_back_while_a_ticket_is_out(page, cubes):
    held, release = held_ticket(page, "cubes/*/events")
    asked = asked_of(page)
    page.evaluate("takeCubesLoaded('one')")
    assert wait_held(page, held), "the one Cube's ticket"
    page.evaluate("takeCubesLoaded('all')")
    release()
    assert wait_until(page, "state.eventsOpen && state.eventsCube === null", 5), "every Cube's stream, not the one asked for before"
    assert streams(asked) == [""], streams(asked)


def test_one_cube_the_chosen_cube_goes(page, one, reads):
    switch_to(page, FIRST)
    reads.change("**/api/v1/cubes", lambda listed: [c for c in listed if c["serial"] != FIRST])
    now = page.evaluate(f"async () => {{ await loadCubes(); await loadRooms('{SECOND}'); return [state.serial, state.eventsCube, cubeFresh('{SECOND}')]; }}")
    assert now == [SECOND, FIRST, False], "the stream is another Cube's: nothing counts as current"
    page.evaluate("async () => { await poll(); }")
    assert wait_until(page, f"state.eventsOpen && state.eventsCube === '{SECOND}'", 10), "the poll moves the stream"


def test_one_cube_a_ticket_of_a_cube_no_longer_chosen_is_dropped(page, one, reads):
    switch_to(page, SECOND)
    held, release = held_ticket(page, f"cubes/{FIRST}/events")
    fold(page, FIRST).click()
    assert wait_held(page, held)
    reads.change("**/api/v1/cubes", lambda listed: [c for c in listed if c["serial"] != FIRST])
    page.evaluate("async () => { await loadCubes(); }")
    asked = asked_of(page)
    release()
    assert wait_until(page, f"state.eventsOpen && state.eventsCube === '{SECOND}'", 10)
    assert FIRST not in streams(asked), streams(asked)


def test_one_cube_the_stream_names_its_events_cube(page, one):
    switch_to(page, FIRST)
    room = one.first[0]
    rt = next(d for d in room["devices"] if "thermostat" in d["type"] and d.get("state") and not d.get("virtual"))
    was = rt["state"]["setpoint"]
    rt["state"]["setpoint"] = 29.5
    page.evaluate(f"loadRooms('{FIRST}')")
    setpoint = f"roomsOfCube('{FIRST}')[0].devices.find((d) => d.rf_address === '{rt['rf_address']}').state.setpoint"
    assert page.evaluate(setpoint) == 29.5
    one.holding_first = True  # the read at the stream's opening: the burst alone can put it right
    page.evaluate("() => { eventsLast = null; connectEvents(); }")
    assert wait_until(page, f"{setpoint} !== 29.5", 10), f"the server's burst, of this Cube: {was}"
    assert wait_held(page, one.first_held)
    rt["state"]["setpoint"] = was
    one.release_first()


def test_one_cube_all_again_shows_nothing_old(page, one):
    switch_to(page, FIRST)
    switch_to(page, SECOND)
    api_call("PUT", "api/v1/settings", {ONE_SETTING: None})
    one.holding_first = True
    page.evaluate("checkVersion()")
    assert wait_held(page, one.first_held), "the Cube not followed until now is read"
    assert card(page, FIRST).locator(".cube-lines").count() == 0, "nothing of before shown as current"
    one.release_first()
    assert wait_until(page, f"cubeFresh('{FIRST}')", 10)
    assert card(page, FIRST).locator(".cube-lines").count() == 1


def test_the_setting_on_cube_settings_keeps_the_cube(page, cubes):
    open_card(page, SECOND)
    look_at_cube(page, FIRST)
    fold(page, FIRST).click()  # seen last, its card closed: the other's is the open one
    assert not is_open(page, FIRST) and page.evaluate("state.serial") == FIRST
    show_view(page, "cube")
    try:
        api_call("PUT", "api/v1/settings", {ONE_SETTING: "one"})
        page.evaluate("checkVersion()")
        assert wait_until(page, "state.cubesLoaded === 'one'", 10)
        assert page.evaluate("state.serial") == FIRST, "the Cube whose settings are shown"
        show_view(page, "tiles")
        assert not is_open(page, SECOND), "the other card closed"
    finally:
        api_call("PUT", "api/v1/settings", {ONE_SETTING: None})


def test_a_room_unticked_before_cancel_is_ticked_again_while_it_sends(page, cubes):
    room = held_send(page, cubes)
    panel(page, FIRST).locator(".form-cancel").click()
    press_house(card(page, FIRST), "manu")
    assert panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked(), "no room left out of the next command"
    cubes.holding = False
    for _ in range(20):
        while cubes.held:
            cubes.release()
        frames(page)
    assert wait_until(page, "!!document.querySelector('.house-panel .tile-result.ok .result-x')", 10), "the send under way ends"
    assert panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked()
    assert f"cubes/{FIRST}/rooms/{room}/setpoint" not in [w[1] for w in cubes.writes], "sent as it was asked"


def test_a_sign_out_while_it_sends_leaves_no_ticks_to_the_next(page, cubes, watch):
    watch.expected.append(("/api/v1/me", 401))
    room = held_send(page, cubes)
    sign_off(page, "sign-out")
    cubes.holding = False
    wait_rooms(page, selector=".cube-card", state="attached")
    open_card(page, FIRST)
    press_house(card(page, FIRST), "manu")
    assert panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked(), "the next user's panel starts anew"
    while cubes.held:
        cubes.release()
    frames(page)


def test_sent_while_on_another_page_holds_nothing_back(page, cubes):
    held_send(page, cubes)
    show_view(page, "log")
    assert page.evaluate("MassimoParts.rooms.houseOpen()"), "a send under way counts"
    cubes.holding = False
    for _ in range(20):
        while cubes.held:
            cubes.release()
        frames(page)
    assert wait_until(page, f"!MassimoParts.rooms.houseOpen() && !somethingOpen() && {QUIET}", 10), "the page may load a new version"
    show_view(page, "tiles")


def test_one_cube_a_second_cube_added_leaves_the_card_open(page, one, reads):
    reads.change("**/api/v1/cubes", without_second)
    page.reload()
    wait_rooms(page)
    assert is_open(page, FIRST), "the one card starts open"
    reads.clear("**/api/v1/cubes")
    page.evaluate("loadCubes()")
    card(page, SECOND).wait_for()
    frames(page)
    assert is_open(page, FIRST) and not is_open(page, SECOND)


def test_a_late_healthz_does_not_hold_the_page_back(page, cubes):
    held = []
    api_call("PUT", "api/v1/settings", {ONE_SETTING: "one"})
    try:
        page.evaluate("() => { localStorage.removeItem('massimo.cards'); localStorage.setItem('massimo.card.one', 'open'); }")
        routed = safe_route(page, "**/healthz", held.append)
        page.reload()
        wait_rooms(page, selector=".cube-card", state="attached")
        assert wait_until(page, f"cubeLoaded('{SECOND}')", 8), "loaded as all"
        assert held
        for route in held:
            route.continue_()
        page.unroute("**/healthz", routed)
        assert wait_until(page, f"state.cubesLoaded === 'one' && state.eventsCube === '{FIRST}' && {QUIET}", 20), "moved over"
        assert is_open(page, FIRST), "the one card as the browser keeps it"
    finally:
        api_call("PUT", "api/v1/settings", {ONE_SETTING: None})


def expect_no_programme(watch):
    """ECO and COMFORT read the programmes: the added room is none of the server's, the second Cube not connected."""
    watch.expected.append(("/program", 404))
    watch.expected.append(("/program", 503))


def with_an_end(page, serial, choice):
    """The panel of a card with a choice that has an end: Holiday, or ECO or COMFORT until a date."""
    press_house(card(page, serial), "holiday" if choice == "holiday" else "eco" if choice == "eco" else "comfort")
    if choice != "holiday":
        panel(page, serial).locator(".seg label:has(input[value=until])").click()


def rooms_written(cubes, serial):
    return sorted(w[1].split("/")[3] for w in cubes.writes if w[1].startswith(f"cubes/{serial}/") and w[1].endswith("/setpoint"))


def says(page, serial, key):
    return wait_until(page, f"(document.querySelector('.cube-card[data-cube=\"{serial}\"] .house-panel .tile-result') || {{}}).textContent === t('{key}')", 10)


def refused_then_reaches_all(page, cubes, serial, choice):
    """A room the page has not heard of: the first press sends nothing and shows it, the second reaches every room."""
    rooms = cubes.first if serial == FIRST else cubes.second
    with_an_end(page, serial, choice)
    new = copy.deepcopy(rooms[0])
    new.update(id=NEW_ROOM, name="New room")
    rooms.append(new)
    panel(page, serial).locator("button[type=submit]").click()
    assert says(page, serial, "house.changed"), "what the panel showed has changed"
    assert not cubes.writes, f"nothing sent: {cubes.writes}"
    assert panel(page, serial).locator(f".checks input[value='{NEW_ROOM}']").is_checked(), "the room listed and ticked"
    ticked = sorted(panel(page, serial).locator(".checks .check:not(.check-all) input:checked").evaluate_all("(all) => all.map((i) => i.value)"))
    panel(page, serial).locator("button[type=submit]").click()
    for _ in range(200):
        if rooms_written(cubes, serial) == ticked:
            break
        frames(page)
    assert str(NEW_ROOM) in ticked and rooms_written(cubes, serial) == ticked, f"all rooms: {ticked} {rooms_written(cubes, serial)}"


@pytest.mark.parametrize("serial", [FIRST, SECOND], ids=["chosen", "other"])
@pytest.mark.parametrize("choice", ["holiday", "eco"])
def test_a_choice_with_an_end_is_checked_before_it_is_sent(page, cubes, watch, serial, choice):
    expect_no_programme(watch)
    connect_second(page)
    open_card(page, serial)
    refused_then_reaches_all(page, cubes, serial, choice)


@pytest.mark.parametrize("choice", ["holiday", "comfort"])
def test_one_cube_a_choice_with_an_end_is_checked(page, one, watch, choice):
    expect_no_programme(watch)
    switch_to(page, FIRST)
    refused_then_reaches_all(page, one, FIRST, choice)


def test_a_holiday_is_not_sent_where_the_rooms_cannot_be_read(page, cubes, watch):
    watch.expected.append(("devices=all", 503))
    with_an_end(page, FIRST, "holiday")
    cubes.failing_first = 1
    panel(page, FIRST).locator("button[type=submit]").click()
    result = panel(page, FIRST).locator(".tile-result")
    assert wait_until(page, "!!document.querySelector('.house-panel .tile-result.bad')", 10), result.inner_text()
    assert not cubes.writes, cubes.writes


def test_an_end_that_passes_while_the_rooms_are_read_is_refused(page, cubes):
    with_an_end(page, FIRST, "holiday")
    cubes.holding_first = True
    panel(page, FIRST).locator("button[type=submit]").click()
    assert wait_held(page, cubes.first_held), "the check's read"
    page.evaluate("() => { const now = Date.now; Date.now = () => now() + 30 * 86400000; }")
    cubes.release_first()
    past = page.evaluate("t('house.untilPast')")
    assert wait_until(page, f"document.querySelector('.house-panel').textContent.includes({json.dumps(past)})", 10), "said at the field"
    frames(page)
    assert not cubes.writes, cubes.writes


def test_one_cube_a_stream_without_a_resume_leaves_a_closed_card_behind(page, one):
    switch_to(page, FIRST)
    fold(page, FIRST).click()
    page.evaluate("() => { closeEvents(); eventsLast = null; }")
    add_room(one)
    page.evaluate("connectEvents()")
    assert wait_until(page, f"state.eventsOpen && {QUIET}", 10)
    show_view(page, "log")
    assert wait_until(page, f"roomsOfCube('{FIRST}').some((r) => r.id === {NEW_ROOM})", 4), "read for the log"
    show_view(page, "tiles")


def test_one_cube_connected_with_the_card_closed_is_read_where_shown(page, one):
    switch_to(page, FIRST)
    fold(page, FIRST).click()
    one.first[0]["name"] = "Renamed"
    one.event("connected", {"kind": "connected", "cube_serial": FIRST})
    frames(page)
    show_view(page, "log")
    assert wait_until(page, f"roomsOfCube('{FIRST}')[0].name === 'Renamed'", 4), "read as the log is shown"
    show_view(page, "tiles")


def test_one_cube_a_card_opened_again_reads_its_cube_once(page, one):
    switch_to(page, SECOND)
    switch_to(page, FIRST)
    asked = asked_of(page)
    switch_to(page, SECOND)
    assert room_reads(asked, SECOND) == 1, f"read by the load that waits for the stream, not again as it opens: {asked}"


def test_a_stream_that_never_opens_is_waited_for_once(page, cubes):
    held = []
    wait = ("async () => { const t = performance.now(); const w = openStream(); if (!w) return -1; await w; "
            "return performance.now() - t; }")

    def held_back():
        return safe_route(page, "**/api/v1/events?*", held.append)

    def let_open(routed):
        page.unroute("**/api/v1/events?*", routed)
        for route in held:
            route.continue_()
        held.clear()
        page.evaluate("connectEvents()")
        assert wait_until(page, "state.eventsOpen", 20)

    routed = held_back()
    page.evaluate("connectEvents()")
    first = page.evaluate(wait)
    assert 500 < first < 1900, f"the first load waits, a second at most: {first} ms"
    assert page.evaluate(wait) == -1, "the next does not"
    let_open(routed)
    routed = held_back()
    page.evaluate("connectEvents()")
    assert page.evaluate(wait) != -1, "a stream has opened since: it is waited for again"
    let_open(routed)


def test_a_room_on_holiday_does_not_hold_a_new_holiday_back(page, cubes):
    for d in cubes.first[0]["devices"]:
        if d.get("state"):
            d["state"].update(mode="vacation", until="2031-03-05 19:00")
    page.evaluate(f"loadRooms('{FIRST}')")
    with_an_end(page, FIRST, "holiday")
    panel(page, FIRST).locator("button[type=submit]").click()
    for _ in range(100):
        if str(room_of(cubes)) in rooms_written(cubes, FIRST):
            break
        frames(page)
    assert str(room_of(cubes)) in rooms_written(cubes, FIRST), "a choice with an end names no holiday: it is sent"


def test_an_end_changed_while_the_rooms_are_read_drops_the_press(page, cubes):
    with_an_end(page, FIRST, "holiday")
    ticked = sorted(panel(page, FIRST).locator(".checks .check:not(.check-all) input:checked").evaluate_all("(all) => all.map((i) => i.value)"))
    cubes.holding_first = True
    panel(page, FIRST).locator("button[type=submit]").click()
    assert wait_held(page, cubes.first_held), "the check's read"
    end = panel(page, FIRST).locator("input[type=datetime-local]")
    new = f"{int(end.input_value()[:4]) + 1}-03-05T19:00"
    end.fill(new)
    frames(page)
    cubes.release_first()
    for _ in range(30):
        frames(page)
    assert not cubes.writes, f"nothing sent with the old end: {cubes.writes}"
    panel(page, FIRST).locator("button[type=submit]").click()
    for _ in range(200):
        if rooms_written(cubes, FIRST) == ticked:
            break
        frames(page)
    assert rooms_written(cubes, FIRST) == ticked, f"all rooms: {ticked} {rooms_written(cubes, FIRST)}"
    ends = {body["until"] for (_, path), body in zip(cubes.writes, cubes.bodies) if path.endswith("/setpoint")}
    assert len(ends) == 1 and ends.pop().startswith(new[:10]), f"the new end: {cubes.bodies}"


# --- the row of entries and the order of the cards (AP HomePage v1.1, Block 7)

EXTRA = ["KEQ0000801", "KEQ0000802", "KEQ0000803"]  # Cubes the test puts into the list, with no rooms
ROW_NAMES = ["Ground floor of the old farmhouse", "Upper floor under the roof", "Grandparents' annexe", "Workshop building", "Garage and garden shed"]
ORDER = [FIRST, SECOND]


def five_cubes(page, reads):
    """Five Cubes with long names in the list, the three added with no rooms."""
    for serial in EXTRA:
        safe_route(page, f"**/api/v1/cubes/{serial}**", lambda route: route.fulfill(
            status=200, content_type="application/json", body="[]" if "/rooms" in route.request.url or "/devices" in route.request.url else "{}"))

    def add(listed):
        names = dict(zip([FIRST, SECOND, *EXTRA], ROW_NAMES))
        others = [dict(copy.deepcopy(listed[0]), serial=serial, connected=False, problems=[]) for serial in EXTRA]
        return [dict(c, name=names[c["serial"]]) for c in listed + others]

    reads.change(CUBES, add)
    page.evaluate("loadCubes()")
    assert wait_until(page, "document.querySelectorAll('.cube-card').length === 5", 10), "five cards"


def current_entry(page):
    return page.evaluate("[...document.querySelectorAll('.cube-toc[aria-current=true]')].map((e) => e.dataset.cube).join()")


def entry(page, serial):
    """A card's entry in the sections menu, which lists every card at every width, the menu opened."""
    menu = page.locator("#rooms-bar .sec-menu")
    if menu.get_attribute("open") is None:
        menu.locator("summary").click()
    return menu.locator(f".cube-toc[data-cube='{serial}']")


def scroll_to(page, y):
    page.evaluate("(y) => window.scrollTo(0, y)", y)
    assert scroll_settled(page)
    frames(page)


def card_top(page, serial):
    """How far down the page a card begins, less what stays at the top."""
    return page.evaluate("""(serial) => document.querySelector(`.cube-card[data-cube="${serial}"]`).getBoundingClientRect().top + scrollY
      - document.querySelector('header.top').getBoundingClientRect().height - document.querySelector('#rooms-bar .page-bar').getBoundingClientRect().height""", serial)


def test_one_cube_alone_has_the_title_and_no_entries(page):
    bar = page.locator("#rooms-bar .page-bar")
    assert bar.locator("h2#rooms-title").is_visible()
    assert page.locator("#rooms-bar .cube-entry, #rooms-bar .sec-menu").count() == 0
    assert bar.evaluate("(b) => getComputedStyle(b).position") == "static", "the title alone is not kept at the top"
    dots_button(card(page, FIRST).locator(".cube-card-head")).click()
    assert card(page, FIRST).locator(".card-up, .card-down").count() == 0, "no place to move to"


def test_the_row_holds_the_entries_that_fit_and_the_menu_all(page, cubes, reads):
    five_cubes(page, reads)
    size = page.viewport_size
    try:
        for width in (320, 390, 1100):
            page.set_viewport_size({"width": width, "height": 800})
            frames(page)
            assert page.evaluate("document.documentElement.scrollWidth") <= width, f"{width}: nothing sticks out"
            entries = page.locator("#rooms-bar .cube-entry")
            seen = [entries.nth(i).is_visible() for i in range(entries.count())]
            if width < 600:
                assert not any(seen), f"{width}: the title and the menu alone"
            else:
                assert wait_until(page, """(() => { const b = [...document.querySelectorAll('#rooms-bar .cube-entry')];
                  const top = document.querySelector('#rooms-bar .bar-strut').offsetTop;
                  return b.some((x) => x.offsetTop > top) && b.every((x) => (getComputedStyle(x).visibility === 'hidden') === (x.offsetTop > top)); })()""", 5), \
                    "what wrapped is hidden, and something did wrap"
                seen = [entries.nth(i).is_visible() for i in range(entries.count())]
                assert seen[0] and not seen[-1] and seen == sorted(seen, reverse=True), f"the first ones: {seen}"
                # the Tab key goes from the last entry that is seen to the menu
                entries.nth(sum(seen) - 1).focus()
                page.keyboard.press("Tab")
                assert has_focus(page, "#rooms-bar .sec-menu > summary"), "a hidden entry takes no focus"
            entry(page, FIRST).wait_for()
            listed = page.locator("#rooms-bar .cube-toc").evaluate_all("(e) => e.map((x) => x.textContent.trim())")
            assert listed == ROW_NAMES, f"{width}: {listed}"
            box = page.locator("#rooms-bar .sec-menu .menu-items").bounding_box()
            assert box["x"] >= 0 and box["x"] + box["width"] <= width, f"{width}: the list in the window ({box})"
            page.keyboard.press("Escape")
            menu = page.locator("#rooms-bar .sec-menu")
            assert menu.locator("summary").get_attribute("aria-label") == page.evaluate("t('home.title')"), "the list of the Cubes, not of sections"
            # the card in view without an entry: the list's button says it, but not on a phone, where no card has one
            for serial, filled in ((EXTRA[-1], width >= 600), (FIRST, False)):
                entry(page, serial).click()
                assert wait_until(page, f"document.querySelector('.cube-toc[data-cube=\"{serial}\"]').getAttribute('aria-current') === 'true'", 10)
                assert wait_until(page, f"document.querySelector('#rooms-bar .sec-menu').classList.contains('marked') === {str(filled).lower()}", 5), \
                    f"{width}: {serial}, the list's button filled: {filled}"
    finally:
        page.set_viewport_size(size)


def test_an_entry_opens_its_card_and_brings_it_into_view(page, cubes, case):
    assert not is_open(page, SECOND)
    read = sent_requests(page, "GET", f"**/api/v1/cubes/{SECOND}/rooms*")
    if case.width >= 900:
        page.locator(f"#rooms-bar .cube-entry[data-cube='{SECOND}']").click()
    else:
        entry(page, SECOND).click()
    assert is_open(page, SECOND)
    assert has_focus(page, f'.cube-card[data-cube="{SECOND}"] .card-fold', 5), "its head has the focus"
    assert wait_held(page, read, n=1), "what the card opens with is read, as at its own head"
    assert wait_until(page, f"""(() => {{ const c = document.querySelector('.cube-card[data-cube="{SECOND}"]').getBoundingClientRect();
      const b = document.querySelector('#rooms-bar .page-bar').getBoundingClientRect(); return c.top >= b.bottom - 1 && c.top < innerHeight / 2; }})()""", 10), "under the row"
    assert wait_until(page, f"document.querySelector('.cube-toc[data-cube=\"{SECOND}\"]').getAttribute('aria-current') === 'true'", 5), "marked"
    if case.width >= 900:
        assert page.locator(f"#rooms-bar .cube-entry[data-cube='{SECOND}']").get_attribute("aria-current") == "true", "filled"
        assert page.locator(f"#rooms-bar .cube-entry[data-cube='{FIRST}']").get_attribute("aria-current") is None


def test_the_filled_entry_follows_the_scrolling(page, cubes):
    size = page.viewport_size
    open_card(page, FIRST)
    open_card(page, SECOND)
    try:
        page.set_viewport_size({"width": size["width"], "height": 500})  # the first card longer than the screen
        frames(page)
        assert page.evaluate(f"document.querySelector('.cube-card[data-cube=\"{FIRST}\"]').getBoundingClientRect().height > innerHeight")
        scroll_to(page, 0)
        assert wait_until(page, f"document.querySelector('.cube-toc[data-cube=\"{FIRST}\"]').getAttribute('aria-current') === 'true'", 5)
        scroll_to(page, card_top(page, SECOND) / 2)
        assert current_entry(page) == FIRST, "inside a long card its entry stays"
        scroll_to(page, card_top(page, SECOND))
        assert wait_until(page, f"document.querySelector('.cube-toc[data-cube=\"{SECOND}\"]').getAttribute('aria-current') === 'true'", 5)
        at = page.evaluate("scrollY")
        frames(page)
        assert page.evaluate("scrollY") == at, "marking scrolls nothing"
        # the last card, short, never reaches the row: at the page's end the one above it stays marked
        tall = page.evaluate(f"document.querySelector('.cube-card[data-cube=\"{SECOND}\"]').getBoundingClientRect().height")
        page.set_viewport_size({"width": size["width"], "height": int(tall) + 300})
        frames(page)
        assert page.evaluate("document.documentElement.scrollHeight > innerHeight + 200"), "the page scrolls"
        scroll_to(page, 100000)
        assert page.evaluate(f"document.querySelector('.cube-card[data-cube=\"{SECOND}\"]').getBoundingClientRect().top"
                             " > document.querySelector('#rooms-bar .page-bar').getBoundingClientRect().bottom + 24"), "it did not reach the row"
        assert current_entry(page) == FIRST
        # asked for, a card stays marked while it is in sight, until the person scrolls
        entry(page, SECOND).click()
        assert wait_until(page, f"document.querySelector('.cube-toc[data-cube=\"{SECOND}\"]').getAttribute('aria-current') === 'true'", 5)
        page.mouse.wheel(0, -20)
        assert wait_until(page, f"document.querySelector('.cube-toc[data-cube=\"{FIRST}\"]').getAttribute('aria-current') === 'true'", 5), "scrolled by hand"
    finally:
        page.set_viewport_size(size)


def test_a_card_that_changes_size_is_marked_anew_without_a_scroll(page, cubes):
    open_card(page, FIRST)
    scroll_to(page, 0)
    assert wait_until(page, f"document.querySelector('.cube-toc[data-cube=\"{FIRST}\"]').getAttribute('aria-current') === 'true'", 5)
    page.evaluate(f"""() => {{ const c = document.querySelector('.cube-card[data-cube="{FIRST}"]');
      c.style.height = '0px'; c.style.overflow = 'hidden'; c.style.border = '0'; }}""")
    assert wait_until(page, f"document.querySelector('.cube-toc[data-cube=\"{SECOND}\"]').getAttribute('aria-current') === 'true'", 5), \
        "the next card stands where it was"
    assert page.evaluate("scrollY") == 0


def test_a_card_moved_out_of_sight_is_brought_into_view(page, cubes):
    open_card(page, FIRST)
    size = page.viewport_size
    try:
        page.set_viewport_size({"width": size["width"], "height": 500})
        scroll_to(page, 0)
        head = card(page, SECOND).locator(".cube-card-head")
        dots_button(card(page, FIRST).locator(".cube-card-head")).click()
        card(page, FIRST).locator(".card-down").click()  # the second card to the top, the tall one below
        assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{SECOND}'", 5)
        scroll_to(page, 0)
        dots_button(head).click()
        head.locator(".card-down").click()  # and below the tall one again, out of the window
        assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{FIRST}'", 5)
        assert wait_until(page, f"""(() => {{ const h = document.querySelector('.cube-card[data-cube="{SECOND}"] > header').getBoundingClientRect();
          return h.top >= document.querySelector('#rooms-bar .page-bar').getBoundingClientRect().bottom - 1 && h.bottom <= innerHeight + 1; }})()""", 5), \
            "its head is in view"
    finally:
        page.set_viewport_size(size)


def test_move_up_and_down_moves_the_card_and_keeps_what_it_holds(page, cubes, case):
    room = room_of(cubes)
    # as a browser without moveBefore, which drops the focus of what Preact moves: the page gives it back
    page.evaluate("() => { Element.prototype.moveBefore = undefined; }")
    open_card(page, FIRST)
    press_house(card(page, FIRST), "manu")
    field = panel(page, FIRST).locator("input[type=number]")
    field.fill("22.5")
    panel(page, FIRST).locator(f".checks input[value='{room}']").uncheck()
    page.evaluate(f"window.__card = document.querySelector('.cube-card[data-cube=\"{FIRST}\"]')")
    head = card(page, SECOND).locator(".cube-card-head")
    dots_button(head).click()
    assert head.locator(".card-down").count() == 0, "the last has no Move down"
    head.locator(".card-up").click()
    assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{SECOND}'", 5), "moved"
    assert shown_order(page) == [SECOND, FIRST]
    assert has_focus(page, f'.cube-card[data-cube="{SECOND}"] .card-dots > summary', 5), "the focus stays with the card"
    assert page.locator("#rooms .order-moved").inner_text() == page.evaluate("t('order.moved', {name: 'Second', n: 1, total: 2})")
    assert panel(page, FIRST).is_visible() and field.input_value() == "22.5", "the panel as it was"
    assert not panel(page, FIRST).locator(f".checks input[value='{room}']").is_checked()
    assert page.evaluate(f"window.__card === document.querySelector('.cube-card[data-cube=\"{FIRST}\"]')"), "the card moved, not drawn anew"
    assert [e.strip() for e in page.locator("#rooms-bar .cube-toc").all_text_contents()][0] == "Second", "the menu in the same order"
    assert wait_until(page, f"document.querySelector('#log-cubes option')?.value === '{SECOND}'", 5), "and the log's choice"
    dots_button(card(page, SECOND).locator(".cube-card-head")).click()
    assert card(page, SECOND).locator(".card-up").count() == 0 and card(page, SECOND).locator(".card-down").count() == 1, "the first has no Move up"
    dots_button(card(page, SECOND).locator(".cube-card-head")).click()  # closed again
    # an order that arrives from elsewhere leaves the focus where it is, in either card and either way
    for serial, at in ((FIRST, ".house-panel input[type=number]"), (SECOND, ".card-fold")):
        selector = f'.cube-card[data-cube="{serial}"] {at}'
        for order in ([FIRST, SECOND], [SECOND, FIRST]):
            page.locator(selector).focus()
            assert has_focus(page, selector, 5)
            page.evaluate("(o) => setSetting('order', o)", order)
            assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{order[0]}'", 5)
            frames(page)
            assert page.evaluate("(s) => document.activeElement === document.querySelector(s)", selector), \
                f"{at} of {serial} keeps the focus as the cards change places ({order})"
    head = card(page, FIRST).locator(".cube-card-head")
    dots_button(head).press("Enter")  # below 900 px the panel floats over this ⋯
    assert head.locator(".card-down").count() == 0 and head.locator(".card-up").count() == 1
    head.locator(".card-up").click()
    assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{FIRST}'", 5)
    assert has_focus(page, f'.cube-card[data-cube="{FIRST}"] .card-dots > summary', 5)
    assert field.input_value() == "22.5"


def test_a_send_under_way_ends_on_its_card_after_a_move(page, cubes):
    room = room_of(cubes)
    open_card(page, FIRST)
    cubes.holding = True
    tile_of(page, FIRST, room).locator(".mode-manual").click()
    cubes.wrote(1)
    head = card(page, FIRST).locator(".cube-card-head")
    dots_button(head).click()
    head.locator(".card-down").click()
    assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{SECOND}'", 5)
    cubes.release()
    assert wait_until(page, f"(document.querySelector('.cube-card[data-cube=\"{FIRST}\"] .room[data-id=\"{room}\"] .tile-result') || {{}}).textContent", 5), "said on its tile"
    assert [w[1].split("/")[1] for w in cubes.writes] == [FIRST]


def test_the_order_passes_over_unknown_serials_and_keeps_them(page, cubes, reads):
    page.evaluate(f"setSetting('order', ['KEQ0000999', '{SECOND}', '{FIRST}'])")
    assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{SECOND}'", 5)
    five_cubes(page, reads)
    assert shown_order(page) == [SECOND, FIRST, *EXTRA], "a Cube it does not name comes last, as the server lists it"
    head = card(page, SECOND).locator(".cube-card-head")
    dots_button(head).click()
    head.locator(".card-down").click()
    assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{FIRST}'", 5)
    assert page.evaluate("state.settings.order") == ["KEQ0000999", FIRST, SECOND, *EXTRA], "the unknown one where it was"


def test_one_cube_an_entry_closes_the_other_card_and_the_order_moves(page, one):
    switch_to(page, FIRST)
    reads = sent_requests(page, "GET", f"**/api/v1/cubes/{SECOND}/rooms*")
    entry(page, SECOND).click()
    followed(page, SECOND)
    assert len(reads) == 1, f"opening reads the Cube itself, once: {[r.url for r in reads]}"
    assert is_open(page, SECOND) and not is_open(page, FIRST)
    head = card(page, SECOND).locator(".cube-card-head")
    dots_button(head).click()
    head.locator(".card-up").click()
    assert wait_until(page, f"document.querySelector('#rooms .cube-card').dataset.cube === '{SECOND}'", 5)
    assert is_open(page, SECOND) and not is_open(page, FIRST)


def test_to_top_gives_the_list_of_the_cards_the_focus(page, cubes):
    size = page.viewport_size
    open_card(page, FIRST)
    try:
        page.set_viewport_size({"width": size["width"], "height": 400})
        scroll_to(page, 100000)
        page.locator("#to-top").click()
        assert has_focus(page, "#rooms-bar .sec-menu > summary", 5), "as on the settings pages"
    finally:
        page.set_viewport_size(size)


def test_opening_a_closed_card_reads_it_once(page, one):
    """With one Cube read at a time, a closed card opened asks for its rooms
    once (AP HomePage, Block 8): nothing else reads them a second time."""
    asked = []
    page.on("request", lambda r: asked.append(r.url) if r.url.endswith(f"/cubes/{SECOND}/rooms?devices=all") else None)
    open_card(page, SECOND)
    assert wait_until(page, f"cubeFresh('{SECOND}') && {QUIET}", 10), "read"
    answered(page)
    frames(page)
    assert len(asked) == 1, asked


def test_a_cards_read_time_is_on_the_servers_clock(page):
    """A card's ⋯ says when its Cube was read, by the server's clock: with
    the server a minute ahead, 90 s ago by its time is "1 min", not the
    seconds the browser's clock would make of it."""
    def ahead(route):
        answer = route.fetch()
        now = datetime.now(timezone.utc)
        cubes = [dict(c, updated=(now - timedelta(seconds=30)).isoformat().replace("+00:00", "Z")) for c in answer.json()]
        route.fulfill(response=answer, json=cubes, headers={**answer.headers, "date": format_datetime(now + timedelta(seconds=60), usegmt=True)})

    with held_poll(page):
        route = safe_route(page, "**/api/v1/cubes", ahead)
        page.evaluate("loadCubes()")
        card(page, FIRST).locator(".card-dots > summary").click()
        said = card(page, FIRST).locator(".card-updated .age-text")
        assert wait_until(page, "document.querySelector('.cube-card .card-updated .age-text').textContent.toLowerCase().startsWith('1 min')", 5), said.inner_text()
        page.keyboard.press("Escape")
        page.unroute("**/api/v1/cubes", route)
    page.evaluate("poll(true)")  # the Cube's own time back


def test_a_choice_under_one_reads_the_cube_once(page, one):
    """With one Cube read at a time, a choice on Cube settings asks for the
    chosen Cube's rooms once, and for its devices once."""
    show_view(page, "cube")
    pick_page_cube(page, FIRST)
    page.locator(f"#cube-page .cube-panel[data-serial='{FIRST}']").wait_for(state="visible")
    assert wait_until(page, f"cubeFresh('{FIRST}') && {QUIET}", 10), "read"
    answered(page)
    # both read before, so that the page holds the second's rooms as old ones
    for serial in (SECOND, FIRST):
        pick_page_cube(page, serial)
        page.locator(f"#cube-page .cube-panel[data-serial='{serial}']").wait_for(state="visible")
        assert wait_until(page, f"cubeFresh('{serial}') && {QUIET}", 10), "read"
        answered(page)
    asked = asked_of(page)
    pick_page_cube(page, SECOND)
    page.locator(f"#cube-page .cube-panel[data-serial='{SECOND}']").wait_for(state="visible")
    assert wait_until(page, f"cubeFresh('{SECOND}') && {QUIET}", 10), "read"
    answered(page)
    frames(page)
    assert room_reads(asked, SECOND) == 1, asked
    # its devices once, with those rooms; the panel has its own list from before
    assert len([u for u in asked if u.endswith(f"/cubes/{SECOND}/devices?devices=real")]) == 1, asked


def test_a_line_written_while_the_stream_moves_is_read(page, one):
    """With one Cube read at a time, another Cube chosen in the log: a line
    written after the log's read and before that Cube's stream opens is read
    once the stream is open."""
    show_view(page, "log")
    isolate_log(page)
    stub = StubLog(page, [log_event(1)])
    held = []
    safe_route(page, f"**/api/v1/cubes/{SECOND}/events/ticket", lambda route: held.append(route))
    asked = asked_of(page)
    page.locator("#log-cubes").select_option(SECOND)
    assert wait_held(page, held), "the stream asked for and held"
    assert wait_until(page, "MassimoParts.log.state.lines.length === 1 && !MassimoParts.log.state.loading", 5), "the log read"
    stub.lines.append(log_event(2))
    held[0].continue_()
    assert wait_until(page, "MassimoParts.log.state.lines.length === 2", 10), "the line written meanwhile"
    answered(page)
    assert len([u for u in asked if f"/cubes/{SECOND}/log?" in u]) == 2, asked


def test_the_cube_seen_is_read_where_nothing_else_reads_it(page, one):
    """With one Cube read at a time and its card closed, System settings'
    panel of the Cube seen reads its rooms, so that a room made elsewhere is
    offered."""
    open_card(page, FIRST)
    assert wait_until(page, f"cubeFresh('{FIRST}') && {QUIET}", 10), "read"
    fold(page, FIRST).click()
    assert wait_until(page, f"!cubeFresh('{FIRST}') && {QUIET}", 10), "closed, no longer followed"
    one.first.append({"id": 77, "name": "Made elsewhere", "ready": True, "devices": []})
    show_view(page, "system")
    asked = asked_of(page)
    page.locator(f"#cubes-list .cube-panel[data-serial='{FIRST}'] > summary .cube-head-who").click()
    assert wait_until(page, f"roomsOfCube('{FIRST}').some((r) => r.id === 77)", 5), "the room made elsewhere"
    answered(page)
    assert room_reads(asked, FIRST) == 1, asked


def values_of_second(page):
    """The second Cube's rooms with their values, which it never read: the first's."""
    values = api_call("GET", f"api/v1/cubes/{FIRST}/config")
    safe_route(page, f"**/api/v1/cubes/{SECOND}/config", lambda route: route.fulfill(json=values))


def test_one_cube_week_programmes_read_the_chosen_cubes_rooms(page, one):
    values_of_second(page)
    asked = asked_of(page)
    page.reload()
    wait_rooms(page, selector=".cube-card", state="attached")
    assert wait_until(page, f"state.eventsOpen && state.eventsCube === '{FIRST}' && {QUIET}", 20)
    assert room_reads(asked, FIRST) == 0, "every card closed: no rooms read"
    page.evaluate("MassimoParts.pages.showView('programmes')")
    followed(page, FIRST)
    assert page.locator(f"#programmes .week-cube[data-cube='{FIRST}']").count() == 1
    assert page.locator("#programmes .week-cube").count() == 1, "the chosen Cube alone"
    del asked[:]
    # the address names the other Cube, which is then the chosen one
    page.evaluate(f"location.hash = '#programmes?cube={SECOND}'")
    followed(page, SECOND)
    assert page.evaluate("state.serial") == SECOND
    assert room_reads(asked, SECOND) >= 1 and streams(asked) == [SECOND], asked
    assert wait_until(page, f"!!document.querySelector('#programmes .week-cube[data-cube=\"{SECOND}\"]')", 10)
    # and the page's own choice of the Cube, its card closed: read and followed
    del asked[:]
    page.locator("#programmes .house-filters select[name=cube]").select_option(FIRST)
    followed(page, FIRST)
    assert page.evaluate("state.serial") == FIRST and streams(asked) == [FIRST], asked
    assert room_reads(asked, FIRST) >= 1, asked
    page.locator("#programmes .house-filters select[name=cube]").select_option(SECOND)
    followed(page, SECOND)
    show_view(page, "tiles")
    assert card(page, SECOND).is_visible() and not is_open(page, SECOND) and not is_open(page, FIRST), "home as it was left: the cards closed"


def test_one_cube_another_cubes_run_names_its_rooms(page, one):
    values_of_second(page)
    room = next(r for r in one.second if r["devices"])
    run = run_of("done", (room,), "confirmed")
    safe_route(page, f"**/api/v1/cubes/{SECOND}/config/run", lambda route: route.fulfill(json=run))
    assert page.evaluate(f"cubeLoaded('{SECOND}')") is False, "the second Cube never read"
    page.evaluate("MassimoParts.pages.showView('programmes')")
    followed(page, FIRST)
    stream_event(page, "config_run", {"cube_serial": SECOND, "id": "stubbed", "state": "done"})
    page.locator(f"#programmes .house-run[data-cube='{SECOND}'] .house-show, #programmes .house-show").first.click()
    name = page.locator("dialog.house-dialog[open] .house-room-name")
    assert wait_until(page, "document.querySelector('dialog.house-dialog[open] .house-room-name')?.textContent === %s" % json.dumps(room["name"]), 10), name.all_text_contents()


SETTINGS_PAGE = "#roomsettings"


def settings_blocks(page):
    """The Cubes whose rooms the open card of the page Room settings shows."""
    return page.locator(SETTINGS_PAGE + " .sd-cube-block").evaluate_all("(els) => els.map((e) => e.dataset.cube)")


def settings_shows(page, serial):
    """The page Room settings follows serial and its open card shows that Cube alone."""
    followed(page, serial)
    assert wait_until(page, f"[...document.querySelectorAll('#roomsettings .sd-cube-block')].map((e) => e.dataset.cube).join() === '{serial}'", 10), settings_blocks(page)


def comfort_temp(page):
    """The page's card of the comfort temperature, opened; the value of the
    first Cube's first thermostat and the key of its head's badge."""
    overview = api_call("GET", f"api/v1/cubes/{FIRST}/config")
    value = next(d for r in overview["rooms"] for d in r["devices"] if d["rf_address"] != "0a0999")["config"]["comfort_temp"]
    fold = page.locator(SETTINGS_PAGE + " [data-card='comfort_temp'] .section-fold")
    fold.wait_for()
    if fold.get_attribute("aria-expanded") != "true":
        fold.click()
    return f"h|comfort_temp|{json.dumps(int(value) if value == int(value) else value)}"


def test_one_cube_settings_page_reads_and_follows_the_cube_it_shows(page, one):
    """With one Cube read at a time and every card closed, the page Room settings
    reads and follows the Cube it shows: the one seen last, the one its
    address names, on a page opened by it too, and the one its choice has."""
    values_of_second(page)
    asked = asked_of(page)
    page.evaluate("MassimoParts.pages.showView('roomsettings')")
    followed(page, FIRST)
    comfort_temp(page)
    settings_shows(page, FIRST)
    del asked[:]
    page.evaluate(f"location.hash = '#roomsettings?cube={SECOND}'")
    settings_shows(page, SECOND)
    assert room_reads(asked, SECOND) >= 1 and streams(asked) == [SECOND], asked
    page.locator(SETTINGS_PAGE + " .house-filters select[name=cube]").select_option(FIRST)
    settings_shows(page, FIRST)
    answered(page)  # no read of before the reload is counted after it
    page.evaluate(f"history.replaceState(null, '', '#roomsettings?cube={SECOND}')")
    del asked[:]
    page.reload()
    wait_rooms(page, selector=".cube-card", state="attached")
    followed(page, SECOND)
    comfort_temp(page)
    settings_shows(page, SECOND)
    assert streams(asked)[-1] == SECOND and room_reads(asked, SECOND) >= 1, asked
    # nothing of the Cube seen last before is read first
    assert streams(asked) == [SECOND] and room_reads(asked, FIRST) == 0, asked
    assert not [u for u in asked if u.endswith(f"/cubes/{FIRST}/config")], asked


def test_one_cube_a_menu_and_a_choice_stay_with_the_cube_shown(page, one):
    """A menu of the page Room settings, and the week for all rooms of Week
    programmes, opened for one Cube, are closed by another Cube shown, and
    what is chosen then is of that Cube alone."""
    values_of_second(page)
    stub_config_plan(page, [r for r in one.second if r["devices"]][:1], [])
    page.evaluate("MassimoParts.pages.showView('roomsettings')")
    followed(page, FIRST)
    head = comfort_temp(page)
    page.locator(f"{SETTINGS_PAGE} [data-key='{head}'] summary").click()
    page.locator(SETTINGS_PAGE + " .sd-set-all").wait_for()
    page.evaluate(f"location.hash = '#roomsettings?cube={SECOND}'")
    settings_shows(page, SECOND)
    assert wait_until(page, "!document.querySelector('#roomsettings .sd-set-all')", 5), "the first Cube's menu is gone"
    room = next(r for r in api_call("GET", f"api/v1/cubes/{FIRST}/config")["rooms"] if r["devices"])
    key = f"e|comfort_temp|{SECOND}-{room['id']}"
    page.locator(f"{SETTINGS_PAGE} [data-key='{key}'] summary").click()
    number = page.locator(f"{SETTINGS_PAGE} [data-key='{key}'] .sd-number")
    number.locator("input").fill("25")
    number.locator(".sd-set").click()
    assert wait_until(page, "!!sessionStorage.getItem('massimo.house.selection')", 5), "chosen"
    assert {c["serial"] for c in house_choices(page)} == {SECOND}, house_choices(page)
    page.evaluate("MassimoParts.pages.showView('programmes')")
    followed(page, SECOND)
    page.locator("#programmes .week-set-all-open").click()
    page.locator("dialog.house-dialog[open]").wait_for()
    page.evaluate(f"location.hash = '#programmes?cube={FIRST}'")
    followed(page, FIRST)
    assert wait_until(page, "!document.querySelector('dialog.house-dialog[open]')", 5), "the dialog of the second Cube is gone"


def test_one_cube_another_cubes_run_locks_its_settings(page, one):
    """With one Cube read at a time, the page Room settings shows the run of the
    Cube chosen, read as the stream of that Cube opens, and holds its
    settings."""
    values_of_second(page)
    run = run_of("running", [r for r in one.second if r["devices"]][:1], "sent")
    safe_route(page, f"**/api/v1/cubes/{SECOND}/config/run", lambda route: route.fulfill(json=run))
    page.evaluate("MassimoParts.pages.showView('roomsettings')")
    followed(page, FIRST)
    head = comfort_temp(page)
    stream_event(page, "config_run", {"cube_serial": SECOND, "id": "stubbed", "state": "running"})
    page.locator(SETTINGS_PAGE + " .house-filters select[name=cube]").select_option(SECOND)
    settings_shows(page, SECOND)
    page.locator(f"{SETTINGS_PAGE} .house-job[data-cube='{SECOND}']").wait_for()
    page.locator(f"{SETTINGS_PAGE} [data-key='{head}'] summary").click()
    items = page.locator(f"{SETTINGS_PAGE} [data-key='{head}']")
    value = items.locator(".sd-set-all, .sd-number .sd-set").first
    value.wait_for()
    assert value.get_attribute("aria-disabled") == "true", value.inner_text()


@pytest.mark.parametrize("view", ("programmes", "roomsettings"))
def test_one_cube_a_cards_menu_opens_the_page_at_its_cube(page, one, view):
    """Under "one" the card's ⋯ of the other Cube makes it the one the page
    shows; an address of a Cube nobody has leaves the page at the one shown,
    whose address then still follows the page's own choice."""
    values_of_second(page)
    choose_dots(card(page, SECOND).locator(".cube-card-head"), ".card-" + view)
    followed(page, SECOND)
    assert wait_until(page, f"location.hash === '#{view}?cube={SECOND}'", 5), page.evaluate("location.hash")
    assert page.evaluate("state.serial") == SECOND
    page.evaluate(f"location.hash = '#{view}?cube=KEQ0000999'")
    assert wait_until(page, f"location.hash === '#{view}?cube={SECOND}'", 5), page.evaluate("location.hash")
    page.locator(f"#{view} .house-filters select[name=cube]").select_option(FIRST)
    assert wait_until(page, f"location.hash === '#{view}?cube={FIRST}'", 10), page.evaluate("location.hash")
