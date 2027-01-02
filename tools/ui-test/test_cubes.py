# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""System settings → Cubes: a new name is saved and shown in the Cube's card, the
settings file's differing name is offered and taken back; hiding the
devices of a room makes its tile go, showing them again brings it back;
a Cube found on the LAN is added and removed again, and is then listed
as found, with its removed row to restore; Cube settings' choice of the
Cube, by the mouse and by the keys. Each test puts the server's store back as it was, since every
case uses the same server; nothing is sent to the fake Cube."""
import json

import pytest

from helpers import (answered, ends_by_menu, frames, pick_page_cube, search_done, search_for_cubes, CUBES, answer_invented_cube, assert_busy, boxes, busy_state, choose_dots, click_aside, configured_only, dots_button, has_focus, hold,
                     named_buttons, open_by_key, open_cube_panel, open_found, press_prevented, released, safe_route, scroll_width, show_view, unhold,
                     wait_held, wait_until)

PANEL = ".cube-panel[data-serial='KEQ0000100']"


def test_name_saved_and_taken_back(page, case):
    show_view(page, "system")
    panel = page.locator(PANEL)
    assert panel.count() == 1, "the Cube in System settings → Cubes"
    panel.locator(":scope > summary").click()
    form = panel.locator("form.cube-form")
    assert form.is_visible(), "the Cube's panel opens"
    named_buttons(page, "a Cube's panel")
    form.locator("input[name=name]").fill("Renamed")
    form.locator("button[type=submit]").click()
    assert wait_until(page, "state.cubes.some((c) => c.serial === 'KEQ0000100' && c.name === 'Renamed')", 5), "the new name is saved"
    assert wait_until(page, "document.querySelector(\".cube-card[data-cube='KEQ0000100'] .card-title\").textContent.includes('Renamed')", 5), \
        "its card shows the new name"
    # The panel is drawn again after the state changed: waited for.
    take = panel.locator(".take-file[data-field=name]")
    assert wait_until(page, f"!!document.querySelector(\"{PANEL} .take-file[data-field=name]\")", 5) and \
        "MASSIMO_CUBE_KEQ0000100_NAME" in panel.locator(".cube-differs").inner_text(), "the settings file's name is offered"
    take.click()
    assert wait_until(page, "state.cubes.some((c) => c.serial === 'KEQ0000100' && c.name === 'Fake Cube')", 5), "the file's value taken"
    assert wait_until(page, f"!document.querySelector(\"{PANEL} .cube-differs\")", 5), "no difference left"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the Cube's panel"


def test_hidden_devices(page, case):
    """The last room's devices hidden take its tile away, shown again
    bring it back."""
    panel, form = open_cube_panel(page)
    room = page.evaluate("(() => { const r = state.rooms[state.rooms.length - 1];"
                         " return { name: r.name, rfs: r.devices.map((d) => d.rf_address) }; })()")
    for rf in room["rfs"]:
        form.locator("input[name=hide]").fill(rf)
        form.locator(".cube-hide-add button").click()
    assert form.locator(".cube-hidden-list li").count() == len(room["rfs"]), "devices listed to hide"
    form.locator("button[type=submit]").click()
    gone = "!state.rooms.some((r) => r.name === %s)" % json.dumps(room["name"])
    assert wait_until(page, gone, 5), "hiding the devices removes their room"
    show_view(page, "tiles")
    assert page.evaluate("![...document.querySelectorAll('.room .room-name')].some((e) => e.textContent.trim() === %s)" % json.dumps(room["name"])), \
        "the room's tile is gone"
    show_view(page, "system")
    for _ in room["rfs"]:
        form.locator(".cube-hidden-list button").first.click()
    form.locator("button[type=submit]").click()
    assert wait_until(page, "!(" + gone + ")", 5), "showing them again brings the room back"
    assert wait_until(page, "state.cubes.some((c) => c.serial === 'KEQ0000100' && c.hidden.length === 0)", 5), "nothing hidden any more"
    assert scroll_width(page) <= case.width, "no horizontal scroll in System settings → Cubes"
    show_view(page, "tiles")


def test_found_cube_added_and_removed(page):
    """The Cube the fake Cube announces, its DHCP flag shown, is added and
    served, and Remove,
    asking first, lists it as found again, with a Restore for its
    removed row. It is restored where an earlier case removed it, else
    added as new, so that the server's store keeps one removed row of it.
    The server keeps what a search found; where nothing was searched yet,
    this test searches."""
    if not page.evaluate("state.found.some((c) => c.serial === 'KEQ0000000')"):
        with page.expect_response("**/api/v1/cubes/discover"):
            search_for_cubes(page)
        search_done(page)
        answered(page)  # the Cubes, read again with the found one
    show_view(page, "system")
    open_found(page)
    found = page.locator(".cube-found-row[data-serial='KEQ0000000']")
    found.wait_for()
    assert found.count() == 1, "the found Cube in System settings → Cubes"
    assert " · DHCP · " in found.locator(".found-facts").inner_text(), "the found Cube's DHCP flag in System settings → Cubes"
    restore = found.locator(".restore-cube")
    (restore.first if restore.count() else found.locator(".add-cube")).click()
    assert wait_until(page, "state.cubes.some((c) => c.serial === 'KEQ0000000')", 5), "Add or Restore serves the found Cube"
    assert page.evaluate("state.serial") == "KEQ0000100", "the Cube seen last stays"
    other = page.locator(".cube-panel[data-serial='KEQ0000000']")
    choose_dots(other, ".remove-cube", own=True)
    confirm = other.locator(".confirm-box")
    assert confirm.is_visible() and dots_button(other, own=True).is_visible(), "Remove asks, its ⋯ staying"
    confirm.locator(".confirm-no").click()
    assert other.locator(".confirm-box").count() == 0 and has_focus(page, ".cube-panel[data-serial='KEQ0000000'] > summary > details.dots > summary"), \
        "Cancel takes the question back, the focus on ⋯"
    choose_dots(other, ".remove-cube", own=True)
    other.locator(".confirm-box .confirm-yes").click()
    assert wait_until(page, "!state.cubes.some((c) => c.serial === 'KEQ0000000') && state.found.some((c) => c.serial === 'KEQ0000000')", 5), \
        "Remove lists it as found again"
    assert wait_until(page, "!!document.activeElement && document.activeElement.classList.contains('cube-dots-sum')", 5), \
        "the focus handed on to another Cube's ⋯"
    assert wait_until(page, "state.found.some((c) => c.serial === 'KEQ0000000' && (c.removed || []).length === 1)", 5), "with its removed row"
    open_found(page)
    assert found.locator(".restore-cube").count() == 1 and found.locator(".add-cube").is_visible(), "Restore beside Add as new"
    show_view(page, "tiles")


def test_a_removal_on_cube_settings_asks_nothing_about_the_next_cube(page, watch):
    """The found Cube served, chosen and removed on Cube settings, whose
    panel then shows the other Cube: no question is left there, for that
    Cube was not asked about, and the focus is handed to the sections menu,
    one Cube leaving no choice there. It is restored where an earlier case removed it, else
    added, as above."""
    if not page.evaluate("state.found.some((c) => c.serial === 'KEQ0000000')"):
        with page.expect_response("**/api/v1/cubes/discover"):
            search_for_cubes(page)
        search_done(page)
        answered(page)  # the Cubes, read again with the found one
    show_view(page, "system")
    open_found(page)
    found = page.locator(".cube-found-row[data-serial='KEQ0000000']")
    restore = found.locator(".restore-cube")
    (restore.first if restore.count() else found.locator(".add-cube")).click()
    assert wait_until(page, "state.cubes.some((c) => c.serial === 'KEQ0000000')", 5), "the found Cube is served"
    show_view(page, "cube")
    pick_page_cube(page, "KEQ0000000")
    body = page.locator("#cube-page-body")
    choose_dots(body.locator(".cube-panel[data-serial='KEQ0000000']"), ".remove-cube", own=True)
    answered(page)  # the reads of the panel's Cube, before it goes
    # what may still be asked of it until the page has read the list again
    watch.expected.extend((f"cubes/KEQ0000000{read}", 404) for read in ("", "/proxy/reset-window", "/pairing", "/rooms?devices=all", "/devices?devices=real"))
    body.locator(".confirm-box .confirm-yes").click()
    assert wait_until(page, "!state.cubes.some((c) => c.serial === 'KEQ0000000')", 5), "removed"
    assert wait_until(page, "!!document.querySelector(\"#cube-page-body .cube-panel[data-serial='KEQ0000100'] .remove-cube\")", 5), \
        "the next Cube's panel, with Remove in place"
    assert body.locator(".confirm-box").count() == 0, "no question about the next Cube"
    assert has_focus(page, "[data-bar=cube] .sec-menu > summary", 5), "the focus handed on to the page's sections menu"
    assert wait_until(page, "!document.querySelector('.page-cube')", 5), "one Cube: no choice"
    show_view(page, "tiles")


def test_redraw_of_an_open_panel_loads_nothing(page, case):
    """A redraw of System settings → Cubes, as after a save, keeps the open
    panel and asks for nothing again, so that no answer arriving later
    draws the pairing again under the user's typing; the test holds such
    a request until it has typed."""
    panel, form = open_cube_panel(page)
    assert wait_until(page, "!!document.querySelector(%r)" % (PANEL + " .pair-open"), 5), "the pairing is drawn"
    page.wait_for_timeout(500)  # the panel's own loads are in
    held = []
    safe_route(page, "**/api/v1/cubes/KEQ0000100/pairing", lambda route: held.append(route))
    try:
        page.evaluate("MassimoParts.cubes.render()")
        choose_dots(panel, ".pair-open", own=True)
        seconds = "pair-seconds-KEQ0000100"
        assert wait_until(page, "document.activeElement && document.activeElement.id === %r" % seconds, 5), "the time has the focus"
        page.keyboard.press("End")
        page.keyboard.type("5")
        asked = len(held)
        for route in held:
            released(page, route)
        assert page.evaluate("document.activeElement && document.activeElement.id") == seconds, "the focus stays in the time"
        page.keyboard.type("0")
        assert page.locator("#" + seconds).input_value() == "6050", "every key typed is in the time"
        assert asked == 0, f"a redraw asks for the pairing again: {asked} request(s)"
    finally:
        page.unroute("**/api/v1/cubes/KEQ0000100/pairing")
    show_view(page, "tiles")


def test_hide_and_show_keep_what_is_typed(page, case):
    """Hide and Show again change the list of hidden devices in place:
    the name and the proxy address typed in the same form stay. Nothing
    is saved."""
    panel, form = open_cube_panel(page)
    rf = page.evaluate("state.rooms[0].devices[0].rf_address")
    form.locator("input[name=name]").fill("Typed, not saved")
    form.locator("input[name=proxy]").fill("127.0.0.1:62999")
    form.locator("input[name=hide]").fill(rf)
    form.locator(".cube-hide-add button").click()
    assert form.locator(".cube-hidden-list li").count() == 1 and rf in form.locator(".cube-hidden-list").inner_text(), "the device listed to hide"
    assert form.locator("input[name=name]").input_value() == "Typed, not saved", "the name typed stays after Hide"
    assert form.locator("input[name=proxy]").input_value() == "127.0.0.1:62999", "the proxy typed stays after Hide"
    form.locator(".cube-hidden-list button").first.click()
    assert wait_until(page, "!document.querySelector(%r)" % (PANEL + " .cube-hidden-list button"), 5), "Show again takes it off the list"
    assert form.locator("input[name=name]").input_value() == "Typed, not saved", "the name typed stays after Show again"
    assert form.locator("input[name=proxy]").input_value() == "127.0.0.1:62999", "the proxy typed stays after Show again"
    assert page.evaluate("state.cubes.find((c) => c.serial === 'KEQ0000100').name") == "Fake Cube", "nothing saved"
    show_view(page, "tiles")


def test_save_is_off_until_a_change_and_turns(page, case):
    """A Cube's Save is off while nothing differs from the Cube's
    settings, and also once a hidden device is added and shown again;
    held, it turns and a second click sends nothing. The PUT is answered
    with a stub, so the store keeps its name."""
    panel, form = open_cube_panel(page)
    save = form.locator("button[type=submit]")
    assert save.is_disabled(), "Save is off while nothing differs"
    form.locator("input[name=hide]").fill("0abcde")
    form.locator(".cube-hide-add button").click()
    assert save.is_enabled(), "a device to hide turns Save on"
    form.locator(".cube-hidden-list button").first.click()
    assert save.is_disabled(), "shown again, nothing differs"
    held, sent = [], []
    hold(page, "**/api/v1/cubes/KEQ0000100", "PUT", held, sent)
    try:
        form.locator("input[name=name]").fill("Held name")
        assert save.is_enabled(), "a changed name turns Save on"
        save.click()
        assert wait_held(page, held), "the PUT is sent"
        assert_busy(page, PANEL + " form.cube-form button[type=submit]", "Save")
        save.click(force=True)
        page.wait_for_timeout(300)
        assert sent == [{"name": "Held name"}], f"one PUT, with the name: {sent}"
        for route in held:
            route.fulfill(status=200, content_type="application/json", body="{}")
        assert wait_until(page, "(() => { const b = document.querySelector(%r); return b && !b.classList.contains('busy'); })()"
                          % (PANEL + " form.cube-form button[type=submit]"), 5), "Save stops turning once answered"
    finally:
        unhold(page, "**/api/v1/cubes/KEQ0000100", held)
    assert busy_state(page, PANEL + " form.cube-form button[type=submit]")[0], "the Cube's name as it was: nothing differs"
    show_view(page, "tiles")


def cube_before(cubes):
    """The Cubes with another served Cube listed before the page's own,
    so that the Cube seen last is not the choice's first entry."""
    return [dict(configured_only(cubes)[0], serial="KEQ0000200", name="Cube before")] + cubes


# Cube settings' choice of the Cube, in the page's title row, and the
# entry of the page's own Cube in it.
CHOICE = "#cube-page .page-cube, .page-bar .page-cube"
CHOSEN = ".page-cube .menu-items > button[data-value='KEQ0000100']"


@pytest.fixture
def two_listed(page, reads):
    """Cube settings with a second Cube in the page's reads of the Cubes
    (helpers.Reads), listed before the page's own."""
    answer_invented_cube(page, "KEQ0000200")
    show_view(page, "cube")
    assert page.locator(".page-cube").count() == 0, "one Cube: no choice"
    reads.change(CUBES, cube_before)
    try:
        page.evaluate("loadCubes()")
        page.locator(".page-cube").wait_for(state="visible")
        yield
    finally:
        reads.clear(CUBES)
        page.evaluate("loadCubes()")


def test_the_choice_on_cube_settings(page, case, two_listed):
    """Cube settings' choice, with two Cubes, in the title row: closed the
    cube and the shown Cube's name (below 600 px the cube alone), its
    tooltip the serial, address and link, its name for a screen reader the
    link too; open, each Cube with its name, its sign and under it the
    serial and address, the shown one marked and focused, the arrow keys
    moving between the entries; choosing the Cube shown closes it and keeps
    it. The row fits."""
    summary = page.locator(".page-cube > summary")
    assert summary.locator(".picker-icon .cube-icon").count() == 1
    assert summary.locator(".picker-label").is_visible() == (case.width >= 600), "the name where there is room"
    link = page.evaluate("linkWord(state.cubes.find((c) => c.serial === 'KEQ0000100'))")
    assert link in (summary.get_attribute("aria-label") or ""), "the link named for a screen reader"
    title = summary.get_attribute("data-tip") or ""
    assert "KEQ0000100" in title and "127.0.0.1" in title, f"the tooltip has the serial and the address ({title!r})"
    assert scroll_width(page) <= case.width, "the title row fits"
    summary.click()
    item = page.locator(CHOSEN)
    assert item.get_attribute("aria-current") == "true", "the shown Cube marked"
    assert wait_until(page, "document.activeElement === document.querySelector(\"%s\")" % CHOSEN, 3), "the focus on it"
    assert "KEQ0000100" in item.locator(".menu-item-sub").inner_text(), "under the name, the serial and the address"
    assert item.locator(".conn-sign").count() == 1, "and its link's sign"
    left, right = page.locator(".page-cube .menu-items").evaluate("(e) => { const r = e.getBoundingClientRect(); return [r.left, r.right]; }")
    assert left >= 0 and right <= case.width, f"the list in the window: {left}, {right}"
    page.keyboard.press("ArrowDown")
    assert page.evaluate("document.activeElement.closest('.page-cube') !== null && document.activeElement.tagName === 'BUTTON'"), \
        "ArrowDown moves within the list"
    item.click()
    assert page.locator(".page-cube").get_attribute("open") is None, "a choice closes the menu"
    assert page.evaluate("state.serial") == "KEQ0000100", "the Cube stays shown"


# What is cut off in the title row: each page button that reaches out of the
# row or the window, or whose shown name ends in "…", and the choice's width.
TITLE_ROW = """() => {
  const bar = document.querySelector('#cube-page .page-bar, .page-bar:has(> .page-cube)');
  const box = bar.getBoundingClientRect();
  const links = [...bar.querySelectorAll('.page-link')].filter((l) => l.offsetParent);
  return {
    cut: links.filter((l) => { const r = l.getBoundingClientRect(); const n = l.querySelector('.page-link-label');
      return r.left < box.left - 1 || r.right > box.right + 1 || (n.offsetWidth > 1 && n.scrollWidth > n.clientWidth); }).map((l) => l.dataset.view),
    over: links.some((l) => l.getBoundingClientRect().right > document.querySelector('.page-cube').getBoundingClientRect().left + 1),
    name: bar.querySelector('.page-cube .picker-label').getBoundingClientRect().width,
    row: box.height,
    menu: bar.querySelector('.sec-menu').getBoundingClientRect().right - box.right,
  };
}"""

LONG_NAME = "The upper floor of the old farmhouse under the long roof, north wing"


@pytest.mark.parametrize("name", ["Ground floor", LONG_NAME], ids=["ordinary", "long"])
def test_the_title_row_keeps_its_page_buttons_beside_the_choice(page, case, two_listed, reads, name):
    """At 600, 900, 910, 950 and 1000 px, in each language, the choice shows the
    shown Cube's name, shortened where need be, and cuts no page button of
    the title row, a very long name neither."""
    size = page.viewport_size
    reads.cube("KEQ0000100", name=name)
    try:
        page.evaluate("loadCubes()")
        assert wait_until(page, "document.querySelector('.page-cube .picker-label').textContent === %s" % json.dumps(name), 5), "named"
        for lang in ("en", "de", "fr", "it", "nl", "pl"):
            page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", lang)
            for width in (600, 900, 910, 950, 1000):
                page.set_viewport_size({"width": width, "height": size["height"]})
                frames(page)
                row = page.evaluate(TITLE_ROW)
                at = f"{lang} at {width} px: {row}"
                assert not row["cut"] and not row["over"] and row["row"] < 60 and row["menu"] <= 1, at
                assert row["name"] >= 40, f"the name shown: {at}"
                assert scroll_width(page) <= width, at
    finally:
        page.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", case.lang)
        page.set_viewport_size(size)


def test_the_choice_list_shows_each_cubes_problems(page, case, two_listed, reads):
    """Open, the choice's list shows after each Cube's name its link's sign,
    first and always, then its problems as icons, its link not again: here
    its settings file differing, the cog."""
    reads.cube("KEQ0000100", file_differs=["MASSIMO_CUBE_KEQ0000100_NAME"], connected=False)
    page.evaluate("loadCubes()")
    page.locator(".page-cube > summary").click()
    item = page.locator(CHOSEN)
    icons = item.locator(".menu-item-icons > svg")
    assert wait_until(page, "document.querySelectorAll(\"%s .menu-item-icons > svg\").length > 1" % CHOSEN, 3), "icons"
    hrefs = icons.evaluate_all("(es) => es.map((e) => [...e.querySelectorAll('use')].map((u) => u.getAttribute('href')).join(' '))")
    assert any("cog" in h for h in hrefs), f"the settings' cog after the name: {hrefs}"
    assert "#icon-net" in hrefs[0], f"its link's sign first: {hrefs}"
    assert sum("#icon-net" in h for h in hrefs) == 1, f"its link once: {hrefs}"
    page.keyboard.press("Escape")


def test_the_choice_list_stays_inside_the_window(page, case, two_listed, reads):
    """With more Cubes than the window holds, the choice's list ends above
    the window's bottom edge."""
    size = page.viewport_size
    serials = ["KEQ00003%02d" % n for n in range(14)]
    for serial in serials:
        answer_invented_cube(page, serial)
    reads.change(CUBES, lambda cubes: cubes + [dict(configured_only(cubes)[-1], serial=s, name="Cube " + s[-2:]) for s in serials])
    try:
        page.set_viewport_size({"width": size["width"], "height": 420})
        page.evaluate("loadCubes()")
        assert wait_until(page, "state.cubes.length > 14", 5), "many Cubes"
        page.locator(".page-cube > summary").click()
        box = "document.querySelector('.page-cube .menu-items').getBoundingClientRect()"
        assert wait_until(page, f"{box}.height > 0 && {box}.bottom <= window.innerHeight", 3), page.evaluate(f"({box}).bottom")
        page.keyboard.press("Escape")
    finally:
        page.set_viewport_size(size)


# The keys that open the closed Cube choice (AP ServerLimits, D16-A):
# ArrowDown and Alt+ArrowDown as every menu, Alt+ArrowUp and F4 as a
# select opens its list, the choice being one.
CHOICE_KEYS = ("ArrowDown", "Alt+ArrowDown", "Alt+ArrowUp", "F4")


def test_cube_choice_by_keyboard(page, case, two_listed, watch):
    """The closed Cube choice opens at ArrowDown, Alt+ArrowDown,
    Alt+ArrowUp and F4 on it, the page not scrolling, the focus on the
    shown Cube at once, and neither first nor after on the entry before
    it (AP ServerLimits, D16-A); Escape closes it, the focus back on the choice, and so does a click
    outside. ArrowUp alone and a key with Shift or Ctrl leave it closed."""
    menu = page.locator(".page-cube")
    assert page.locator(".page-cube .menu-items button").first.get_attribute("data-value") == "KEQ0000200", "another Cube the first entry"
    for key in CHOICE_KEYS:
        open_by_key(page, ".page-cube", key, CHOSEN)
        page.keyboard.press("Escape")
        assert menu.get_attribute("open") is None, f"{key}: Escape closes the choice"
        assert page.evaluate("document.activeElement === document.querySelector('.page-cube > summary')"), f"{key}: the focus back on the choice"
    for key in ("ArrowUp", "Shift+ArrowDown", "Control+ArrowDown", "Shift+F4"):
        press_prevented(page, key)
        assert menu.get_attribute("open") is None, f"{key} leaves the choice closed"
    open_by_key(page, ".page-cube", "F4", CHOSEN)
    click_aside(page)
    assert menu.get_attribute("open") is None, "a click outside closes the choice"


DUTY = {"en": "Duty cycle", "de": "Duty Cycle"}


def test_cube_facts(page, case, reads):
    """A Cube's panel: its head names the host without the port and shows
    duty cycle, free slots and pending; open, a table of its facts, which a
    load of the list refreshes in place, what is typed in the form staying."""
    show_view(page, "system")
    cube = page.evaluate("state.cubes.find((c) => c.serial === 'KEQ0000100')")
    host, port = cube["address"].rsplit(":", 1)
    panel = page.locator(PANEL)
    head = panel.locator(":scope > summary")
    # the head's own serial: the pill's list beside it has the serials of
    # the devices with a problem, the window contact's once its window has
    # been open five minutes into the run (docs/ui-testing.md, section 1)
    assert head.locator(".cube-head-who > .mono").inner_text() == "KEQ0000100 · " + host, "the serial and the host, without the port"
    stats = head.locator(".cube-head-stats").inner_text()
    assert stats.startswith(DUTY[case.lang] + " ") and stats.count(" · ") == 2, f"duty cycle, free slots and pending in the head ({stats!r})"
    head.click()
    info = panel.locator(".cube-info")
    assert info.is_visible(), "the facts, at the top of the open panel"

    def fact(name):
        return info.locator(f"[data-fact={name}]").inner_text().strip()

    assert fact("host") == host and fact("port") == port, "the address and the port"
    assert fact("firmware") == cube["firmware"] and fact("radio") == cube["rf_address"], "the firmware and the radio address"
    assert fact("clock") not in ("", "–"), "the Cube's clock"
    assert fact("duty").endswith(" %") and fact("slots") != "–" and fact("pending") != "–" and fact("queued") != "–", "the radio budget"
    form = panel.locator("form.cube-form")
    form.locator("input[name=name]").fill("Typing")
    reads.cube("KEQ0000100", budget=dict(cube.get("budget") or {}, duty_cycle_pct=42), pending_radiograms=3)
    page.evaluate("loadCubes()")
    assert fact("duty") == "42 %" and fact("pending") == "3", "a load of the list refreshes the open panel's facts"
    assert "42 %" in head.locator(".cube-head-stats").inner_text(), "and its head"
    assert form.locator("input[name=name]").input_value() == "Typing", "what is typed stays"
    assert scroll_width(page) <= case.width, "no horizontal scroll with the Cube's facts"
    form.locator("input[name=name]").fill(cube.get("name") or "")
    head.click()
    show_view(page, "tiles")


FAILING = {"addr": "192.0.2.10:62910", "error": "listen tcp 192.0.2.10:62910: bind: cannot assign requested address",
           "since": "2026-11-13T08:00:00+01:00", "next_try": "2026-11-13T08:02:30+01:00", "tries": 9}
PROXY_BADGE = {"en": "1 proxy not listening", "de": "1 Proxy horcht nicht"}
IN_USE = "listen tcp 192.0.2.10:62910: bind: address already in use"
HELD = dict(FAILING, error=IN_USE, error_code="address_in_use", error_params={"address": "192.0.2.10:62910", "detail": IN_USE})
HELD_SAID = {"en": "The proxy does not listen on 192.0.2.10:62910: the address 192.0.2.10:62910 is in use already (%s). "
                   "It is tried again until it does." % IN_USE,
             "de": "Der Proxy horcht nicht auf 192.0.2.10:62910: die Adresse 192.0.2.10:62910 ist schon belegt (%s). "
                   "Er wird erneut versucht, bis er horcht." % IN_USE}


def test_proxy_not_listening(page, case, reads):
    """A proxy listener that does not listen (proxy_failing, stubbed):
    the Cubes card and the Cube's panel say so in a badge (the panel's
    top line), the panel
    under the proxy address with the error and since when, an error of a
    known cause (error_code) in the page's language; an open panel drops
    the notice once the listener listens."""
    reads.cube("KEQ0000100", proxy_failing=[FAILING])
    try:
        show_view(page, "system")
        page.evaluate("loadCubes()")
        assert wait_until(page, "!!document.querySelector(\"%s .cube-top-line\") && "
                          "document.querySelector(\"%s .cube-top-line\").textContent.includes(%s)"
                          % (PANEL, PANEL, json.dumps(PROXY_BADGE[case.lang])), 5), "the panel's badge"
        assert PROXY_BADGE[case.lang] in page.locator("#sys-cubes .section-badges").inner_text(), "the card's badge"
        panel, form = open_cube_panel(page)
        notice = form.locator(".cube-proxy-state .notice")
        assert notice.count() == 1, "the notice under the proxy address"
        text = notice.inner_text()
        assert "192.0.2.10:62910" in text and "cannot assign requested address" in text, "its address and its error"
        assert notice.locator(".notice-since").count() == 1 and notice.get_attribute("title"), "since when, the next try"
        assert scroll_width(page) <= case.width, "no horizontal scroll with a long error"
        reads.cube("KEQ0000100", proxy_failing=[HELD])
        page.evaluate("loadCubes()")
        assert wait_until(page, "!!document.querySelector(\"%s .cube-proxy-state .notice\")?.textContent.includes(%s)"
                          % (PANEL, json.dumps(HELD_SAID[case.lang])), 5), "the error by its cause, in the page's language"
        assert scroll_width(page) <= case.width, "no horizontal scroll with an error by its cause"
    finally:
        reads.clear(CUBES)
    page.evaluate("loadCubes()")
    assert wait_until(page, "!document.querySelector(\"%s .cube-proxy-state .notice\")" % PANEL, 5), \
        "the notice gone once the listener listens, the panel open"


ELSEWHERE = {"address": "192.0.2.24:62910", "configured": "192.0.2.23:62910", "since": "2026-11-14T08:00:00+01:00"}
ELSEWHERE_BADGE = {"en": "found elsewhere", "de": "anderswo gefunden"}
ELSEWHERE_COUNT = {"en": "1 found elsewhere", "de": "1 anderswo gefunden"}
ELSEWHERE_ITEM = {"en": "found at 192.0.2.24:62910", "de": "gefunden auf 192.0.2.24:62910"}


def test_cube_found_elsewhere(page, case, reads):
    """A Cube with a fixed address that discovery finds at another one
    (found_elsewhere, stubbed): a badge on the panel's top line and in
    the Cubes card, an item in the Cube's pill, a notice above its facts
    with since when, and two buttons that PUT the found address and
    follow_discovery (the PUT stubbed, nothing changes); the notice goes
    once the Cube answers at its address, the panel open."""
    puts = []

    def put(route):
        if route.request.method != "PUT":
            route.fallback()
            return
        puts.append(route.request.post_data_json)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(route.fetch(method="GET").json()))
    reads.cube("KEQ0000100", found_elsewhere=ELSEWHERE)
    safe_route(page, "**/api/v1/cubes/KEQ0000100", put)
    try:
        show_view(page, "system")
        page.evaluate("loadCubes()")
        assert wait_until(page, "!!document.querySelector(\"%s .cube-top-line\") && "
                          "document.querySelector(\"%s .cube-top-line\").textContent.includes(%s)"
                          % (PANEL, PANEL, json.dumps(ELSEWHERE_BADGE[case.lang])), 5), "the panel's badge"
        assert ELSEWHERE_COUNT[case.lang] in page.locator("#sys-cubes .section-badges").inner_text(), "the card's badge"
        assert ELSEWHERE_ITEM[case.lang] in page.locator(PANEL + " .cube-pill").text_content(), "the item in the Cube's pill"
        panel, _ = open_cube_panel(page)
        notice = panel.locator(".cube-address-state .notice")
        assert notice.count() == 1, "the notice above the facts"
        text = notice.inner_text()
        assert "192.0.2.24:62910" in text and "192.0.2.23:62910" in text, "the found and the configured address"
        assert notice.locator(".notice-since").count() == 1, "since when"
        named_buttons(page, "the found address's buttons")
        for name, n in ((".use-found", 1), (".follow-found", 2)):
            panel.locator(".cube-address-state " + name).click()
            assert wait_held(page, puts, n=n), "%s sends a PUT" % name
        assert {"address": "192.0.2.24:62910"} in puts and {"follow_discovery": True} in puts, "the two PUTs' bodies: %r" % puts
        assert scroll_width(page) <= case.width, "no horizontal scroll with the notice"
    finally:
        page.unroute("**/api/v1/cubes/KEQ0000100")
        reads.clear(CUBES)
    page.evaluate("loadCubes()")
    assert wait_until(page, "!document.querySelector(\"%s .cube-address-state .notice\")" % PANEL, 5), \
        "the notice gone once the Cube answers at its address, the panel open"


SLOTS_LOW = {
    "warn": {"level": "warn", "since": "2026-11-14T07:00:00+01:00", "free_slots": 4, "logged": "2026-11-14T08:00:00+01:00"},
    "error": {"level": "error", "since": "2026-11-14T07:00:00+01:00", "full_since": "2026-11-14T08:00:00+01:00", "free_slots": 1,
              "logged": "2026-11-14T09:00:00+01:00"},
}
SLOTS_BADGE = {"warn": {"en": "few memory slots free", "de": "wenige Speicherplätze frei"},
               "error": {"en": "memory slots full", "de": "Speicherplätze voll"}}
SLOTS_TEXT = {"warn": {"en": "Few of the Cube's memory slots are free (4)", "de": "Nur wenige Speicherplätze des Cubes sind frei (4)"},
              "error": {"en": "memory slots stay full (1 free)", "de": "Speicherplätze des Cubes bleiben voll (1 frei)"}}
SLOTS_TONE = {"warn": "warn", "error": "bad"}
SLOTS_REBOOT = {"en": "Reboot the Cube, in the menu ⋯ above", "de": "Ein Neustart des Cubes, im Menü ⋯ oben"}


def test_cube_slots_low(page, case, reads):
    """A Cube whose memory slots stayed held (slots_low, stubbed), with
    fewer than 5 free a warning, with fewer than 2 an error (D192-A): a
    badge on the panel's top line, amber and red, and a notice above its
    facts with the free slots and since when that points to the Reboot
    in ⋯ above; both go once the slots are free, the panel open."""
    try:
        show_view(page, "system")
        for lv in ("warn", "error"):
            reads.cube("KEQ0000100", slots_low=SLOTS_LOW[lv])
            page.evaluate("loadCubes()")
            badge = SLOTS_BADGE[lv][case.lang]
            assert wait_until(page, "!!document.querySelector(\"%s .cube-top-line\") && "
                              "document.querySelector(\"%s .cube-top-line\").textContent.includes(%s)"
                              % (PANEL, PANEL, json.dumps(badge)), 5), f"the panel's badge at {lv}"
            flag = page.locator(PANEL + " .cube-top-line .flag", has_text=badge).first
            assert SLOTS_TONE[lv] in (flag.get_attribute("class") or ""), f"the badge's tone at {lv}"
            if lv == "warn":
                panel, _ = open_cube_panel(page)
            assert wait_until(page, "(document.querySelector(\"%s .cube-slots-state .notice\") || {}).textContent?.includes(%s)"
                              % (PANEL, json.dumps(SLOTS_TEXT[lv][case.lang])), 5), f"the notice at {lv}"
            notice = panel.locator(".cube-slots-state .notice")
            assert notice.count() == 1, "the notice above the facts"
            assert SLOTS_REBOOT[case.lang] in notice.inner_text(), "the Reboot: %r" % notice.inner_text()
            assert notice.locator(".notice-since").count() == 1, "since when"
            assert panel.locator(".cube-reboot-btn").count() == 1, "the Reboot, in ⋯, it points to"
            assert scroll_width(page) <= case.width, "no horizontal scroll with the notice"
    finally:
        reads.clear(CUBES)
    page.evaluate("loadCubes()")
    assert wait_until(page, "!document.querySelector(\"%s .cube-slots-state .notice\")" % PANEL, 5), \
        "the notice gone once the slots are free, the panel open"
    assert SLOTS_BADGE["error"][case.lang] not in page.locator(PANEL + " .cube-top-line").inner_text(), "the badge gone"


STALE = {"en": "it still holds the server's old connection", "de": "Er hält noch dessen alte Verbindung"}
STALE_BADGE = {"en": "old connection", "de": "alte Verbindung"}


def test_cube_link_stale(page, case, reads):
    """A Cube that refuses the server while it holds the server's old
    connection (link stale, stubbed): the panel's badge says so, the open
    panel a notice above its facts with since when, and its card's notice
    the same first; the notice goes once the Cube is connected again."""
    reads.cube("KEQ0000100", connected=False, link={"state": "stale", "since": "2026-11-13T21:41:24+01:00"})
    try:
        show_view(page, "system")
        page.evaluate("loadCubes()")
        assert wait_until(page, "!!document.querySelector(\"%s .cube-top-line\") && "
                          "document.querySelector(\"%s .cube-top-line\").textContent.includes(%s)"
                          % (PANEL, PANEL, json.dumps(STALE_BADGE[case.lang])), 5), "the panel's badge"
        panel, _ = open_cube_panel(page)
        notice = panel.locator(".cube-link-state .notice")
        assert notice.count() == 1 and STALE[case.lang] in notice.inner_text(), "the notice above the facts"
        assert notice.locator(".notice-since").count() == 1, "since when"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the notice"
        panel.locator(":scope > summary").click()
        show_view(page, "tiles")
        assert wait_until(page, "document.querySelector('.card-notice .home-notice-detail').textContent.includes(%s)"
                          % json.dumps(STALE[case.lang]), 5), "the card's notice says it"
    finally:
        reads.clear(CUBES)
    page.evaluate("loadCubes()")
    show_view(page, "system")
    assert wait_until(page, "!document.querySelector(\"%s .cube-link-state .notice\")" % PANEL, 5), \
        "the notice gone once the Cube is connected"
    show_view(page, "tiles")


OTHER_NETWORK = {"en": "lies outside the networks of this machine", "de": "liegt außerhalb der Netze dieses Rechners"}


def test_cube_in_another_network(page, case, reads):
    """A served Cube not connected whose address lies outside this
    machine's networks (other_network, stubbed): its open panel says so
    above its facts, with the cube network line of its serial, which copies;
    the notice goes once the Cube is connected."""
    reads.cube("KEQ0000100", connected=False, other_network=True)
    try:
        show_view(page, "system")
        page.evaluate("loadCubes()")
        panel, _ = open_cube_panel(page)
        note = panel.locator(".cube-link-state .other-network")
        note.wait_for(state="visible")
        assert OTHER_NETWORK[case.lang] in note.inner_text() and "192.168.0.222" in note.inner_text(), "why, and the fallback address"
        assert note.locator(".netconfig-line").inner_text().startswith("massimo cube network -sn KEQ0000100 -broadcast"), "the line"
        assert note.locator("button.copy-icon").count() == 1, "which copies"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the line"
        panel.locator(":scope > summary").click()
    finally:
        reads.clear(CUBES)
    page.evaluate("loadCubes()")
    assert wait_until(page, "!document.querySelector(\"%s .cube-link-state .other-network\")" % PANEL, 5), \
        "the notice gone once the Cube is connected"
    show_view(page, "tiles")


REBOOT_PENDING = {"en": "that 2 radiograms are not delivered yet", "de": "dass 2 Funktelegramme noch nicht zugestellt sind"}
REBOOTED = {"en": "Cube KEQ0000100 is rebooting", "de": "Cube KEQ0000100 startet neu"}


def test_cube_reboot(page, case, reads):
    """Reboot the Cube (the request stubbed, so that the fake Cube is left
    alone), from ⋯: it asks under it, naming the serial and the
    radiograms pending as the Cube last said; No gives ⋯ the focus and
    sends nothing, Yes sends the reboot with the count it showed."""
    def pending(cubes):
        for c in cubes:
            if c.get("serial") == "KEQ0000100":
                c["pending_radiograms"] = 2
                c["budget"] = dict(c.get("budget") or {}, updated_at="2026-11-13T21:40:00+01:00")
        return cubes
    sent = []

    def reboot(route):
        sent.append(route.request.post_data_json)
        route.fulfill(status=202, content_type="application/json", body='{"sent": true, "answered": true, "status": 2}')
    reads.change(CUBES, pending)
    safe_route(page, "**/api/v1/cubes/KEQ0000100/reboot", reboot)
    try:
        show_view(page, "system")
        page.evaluate("loadCubes()")
        panel, _ = open_cube_panel(page)
        dots_button(panel, own=True).click()
        assert panel.locator(".cube-reboot-btn").is_visible(), "the Reboot in ⋯"
        page.keyboard.press("Escape")
        choose_dots(panel, ".cube-reboot-btn", own=True)
        box = panel.locator(".confirm-box")
        text = box.locator(".confirm-text").inner_text()
        assert "KEQ0000100" in text and REBOOT_PENDING[case.lang] in text, f"the question names the serial and the pending radiograms ({text!r})"
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        box.locator(".confirm-no").click()
        assert has_focus(page, PANEL + " > summary > details.dots > summary") and not sent, "No gives ⋯ the focus and sends nothing"
        choose_dots(panel, ".cube-reboot-btn", own=True)
        panel.locator(".confirm-box .confirm-yes").click()
        assert wait_until(page, "document.getElementById('cubes-msg').textContent.includes(%s)" % json.dumps(REBOOTED[case.lang]), 5), \
            "the message says it reboots"
        assert sent == [{"pending": 2}], f"the reboot with the count shown ({sent!r})"
    finally:
        reads.clear(CUBES)
        page.unroute("**/api/v1/cubes/KEQ0000100/reboot")
    page.evaluate("loadCubes()")
    show_view(page, "tiles")


def test_cube_head_pill_ends_the_names_box(page, case, reads):
    """A Cube's head with a long name: the cube, its name, serial and radio
    budget wrap at the left, its pill is the last item of the same box,
    beside the menu ⋯ or, where it does not fit beside the rest, under it
    and ending where it does (AP HomePage v1.0, Block 2), led by the green
    sign where nothing is wrong, and the source badge takes a line of its
    own under them."""
    reads.cube("KEQ0000100", name="A Cube with a name long enough to wrap its head on a phone", problems=[])
    try:
        show_view(page, "system")
        page.evaluate("loadCubes()")
        assert wait_until(page, "!!document.querySelector(\"%s > summary .cube-pill .problems-sum .conn-sign.tone-ok\")" % PANEL, 5), \
            "the green sign leads the pill"
        b = page.evaluate("""(sel) => {
          const s = document.querySelector(sel + " > summary");
          const r = (q) => s.querySelector(q).getBoundingClientRect().toJSON();
          return { who: r(".cube-head-who"), pill: r(".cube-head-who > .cube-pill:last-child"), badges: r(".panel-badges"), dots: r(":scope > details.dots") };
        }""", PANEL)
        assert b["pill"]["top"] >= b["who"]["top"] - 1 and b["pill"]["bottom"] <= b["who"]["bottom"] + 1 and b["pill"]["left"] >= b["who"]["left"] - 1, \
            f"the pill in the name's box: {b}"
        ends_by_menu(page, page.locator(PANEL + " > summary .cube-head-who"), "the pill", under=True if case.width == 390 else None)
        assert b["badges"]["top"] >= b["who"]["bottom"] - 1, f"the source badge a line of its own under them: {b}"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
        show_view(page, "tiles")


def test_cube_panel_pill(page, case, reads):
    """A closed Cube's head: the cube before the name, one pill led by its
    network sign, in the green check's place where nothing else is wrong,
    its list the link in words first, with every problem; the neutral
    source badge, no "connected" badge; a click on the pill opens its list
    and leaves the panel closed; the open panel shows the Cube's own badges
    as its top line (AP GlobalMenu, D190-A, D196-A, D197-A)."""
    def clean(cubes):
        # nothing wrong: the fake's window, open since the server started,
        # counts as a problem once it has been open five minutes
        for c in cubes:
            c["problems"] = []
        return cubes
    show_view(page, "system")
    head = page.locator(PANEL).locator(":scope > summary")
    reads.change(CUBES, clean)
    page.evaluate("loadCubes()")
    sum_sel = ".cube-pill .problems-sum"
    assert wait_until(page, "(() => { const s = document.querySelector(\"%s > summary %s\");"
                      " return !!s && s.querySelectorAll('svg').length === 1 && !!s.querySelector('.conn-sign.tone-ok'); })()" % (PANEL, sum_sel), 5), \
        "nothing wrong: the pill the green sign alone, no check"
    assert head.locator(".cube-pill .ok-check").count() == 0, "no check beside the sign"
    assert head.locator(".cube-pill .problems-list > .cube-link .problem-name").text_content() == page.evaluate(
        "linkWord(state.cubes.find((c) => c.serial === 'KEQ0000100'))"), "the list's first row the link in words"
    assert head.locator(".panel-badges .flag").count() == 1, "connected: the source badge alone, no connected badge"
    reads.clear(CUBES)
    reads.cube("KEQ0000100", connected=False, link={"state": "stale", "since": "2026-11-13T21:41:24+01:00"},
               problems=[{"rf_address": "0a0101", "type": "radiator_thermostat", "name": "Radiator", "room": "Kitchen",
                          "serial": "MEQ0000101", "reported": True, "state": {"error": False, "battery_low": True, "link_error": False}}])
    try:
        page.evaluate("loadCubes()")
        assert wait_until(page, "!!document.querySelector(\"%s > summary .cube-pill .problems-sum .conn-sign.tone-bad\")" % PANEL, 5), \
            "the pill led by the red sign"
        uses = head.locator(".cube-pill .problems-sum .conn-sign use").evaluate_all("(us) => us.map((u) => u.getAttribute('href'))")
        assert uses == ["#icon-net-base", "#mark-net-x"], f"the network sign with its cross ({uses})"
        box = boxes(page, head.locator(".cube-head-who .cube-icon"), head.locator(".panel-name, .mono").first)
        assert box[0]["x"] < box[1]["x"], f"the cube before the name: {box}"
        head.locator(".cube-pill .problems-sum").click()
        assert head.locator(".cube-pill details").get_attribute("open") is not None, "the pill's list open"
        assert page.locator(PANEL).get_attribute("open") is None, "the panel still closed"
        listed = head.locator(".cube-pill .problems-list").inner_text()
        assert "Kitchen › Radiator" in listed, f"the devices in the pill's list ({listed!r})"
        head.locator(".cube-pill .problems-list .problem-name").first.click()
        assert page.locator(PANEL).get_attribute("open") is None, "a click in the list leaves the panel closed"
        page.keyboard.press("Escape")
        head.locator(".cube-head-stats").click()
        top = page.locator(PANEL).locator(".cube-top-line")
        assert top.is_visible() and top.locator(".flag.bad").count() == 1, "the open panel's top line: the link, failed"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
        head.locator(".cube-head-stats").click()
    finally:
        reads.clear(CUBES)
    page.evaluate("loadCubes()")


CHANGED = {"en": "Changed meanwhile on the server", "de": "Inzwischen auf dem Server geändert"}


def test_cube_drafts_across_polls(page, case):
    """An open Cube's form across the polls: a field not touched follows a
    name stored meanwhile by another client; a field being edited keeps
    the draft and says under it that the stored value changed, Take
    theirs taking it, Save then having nothing to send."""
    panel, form = open_cube_panel(page)
    name = form.locator("input[name=name]")
    proxy_serial = form.locator("input[name=proxy_serial]")
    before = page.evaluate("state.cubes.find((c) => c.serial === 'KEQ0000100').name || ''")
    put = "(body) => api('PUT', 'api/v1/cubes/KEQ0000100', body)"
    try:
        page.evaluate(put, {"name": "Stored meanwhile"})
        page.evaluate("loadCubes()")
        assert wait_until(page, "document.querySelector(\"%s input[name=name]\").value === 'Stored meanwhile'" % PANEL, 5), \
            "an untouched field follows"
        assert form.locator(".field-meanwhile").count() == 0, "without a word"
        proxy_serial.fill("KEQ0000555")
        page.evaluate(put, {"proxy_serial": "KEQ0000777"})
        page.evaluate("loadCubes()")
        conflict = form.locator(".field-meanwhile")
        assert wait_until(page, "!!document.querySelector(\"%s .field-meanwhile\")" % PANEL, 5), "the change said"
        assert proxy_serial.input_value() == "KEQ0000555", "the draft kept"
        assert CHANGED[case.lang] in conflict.inner_text() and "KEQ0000777" in conflict.inner_text(), "with the stored value"
        conflict.locator(".take-theirs").click()
        assert proxy_serial.input_value() == "KEQ0000777" and form.locator(".field-meanwhile").count() == 0, "Take theirs takes it"
        assert form.locator("button[type=submit]").is_disabled(), "nothing left to save"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        page.evaluate(put, {"name": before, "proxy_serial": ""})
        page.evaluate("loadCubes()")
        panel.locator(":scope > summary").click()


HELD_BADGE = {"en": "1 connection held", "de": "1 Verbindung gehalten"}
LOST_BADGE = {"en": "1 not connected", "de": "1 nicht verbunden"}


def test_card_badges_follow_the_poll(page, case, reads):
    """The Cubes card's badges follow every poll, a Cube's panel open or
    not, one per link state: a held connection amber, an old connection
    (stale) red, nothing once the Cube is back (D92-A, D93-A)."""
    def link(state):
        return {"state": state, "since": "2026-11-14T20:00:00+01:00", "until": "2026-11-14T20:45:00+01:00"}
    badges = page.locator("#sys-cubes .section-badges")
    panel, _ = open_cube_panel(page)
    try:
        reads.cube("KEQ0000100", connected=False, link=link("held"))
        page.evaluate("loadCubes()")
        assert wait_until(page, "document.querySelector('#sys-cubes .section-badges').textContent.includes(%s)" % json.dumps(HELD_BADGE[case.lang]), 5), \
            "held: the card says so, the panel open"
        held = badges.locator(".flag.warn", has_text=HELD_BADGE[case.lang])
        assert held.count() == 1 and held.locator("svg.mark-sign use").get_attribute("href") == "#mark-warn", "amber, a triangle"
        assert badges.locator(".flag.bad").count() == 0, "not red"
        reads.cube("KEQ0000100", connected=False, link=link("stale"))
        page.evaluate("loadCubes()")
        assert wait_until(page, "document.querySelector('#sys-cubes .section-badges .flag.bad') !== null", 5), "stale: red"
        assert LOST_BADGE[case.lang] in badges.locator(".flag.bad").inner_text(), "not connected"
        reads.cube("KEQ0000100")
        page.evaluate("loadCubes()")
        assert wait_until(page, "!document.querySelector('#sys-cubes .section-badges .flag.bad') && "
                          "!document.querySelector('#sys-cubes .section-badges').textContent.includes(%s)" % json.dumps(HELD_BADGE[case.lang]), 5), \
            "back: no badge of the link, the panel still open"
        assert panel.get_attribute("open") is not None, "the panel stayed open"
    finally:
        reads.clear(CUBES)
        page.evaluate("loadCubes()")
        panel.locator(":scope > summary").click()


def test_cube_facts_copy(page, case):
    """A Cube's facts: its serial, address and radio address each with a
    copy icon; the serial copies (D97-A, AP CopyFacts' component)."""
    page.context.grant_permissions(["clipboard-read", "clipboard-write"], origin=page.evaluate("location.origin"))
    panel, _ = open_cube_panel(page)
    for fact in ("serial", "host", "radio"):
        assert panel.locator(f".cube-info [data-fact={fact}] .copy-icon").count() == 1, f"{fact} with its copy icon"
    page.evaluate("navigator.clipboard.writeText('')")
    panel.locator(".cube-info [data-fact=serial] .copy-icon").click()
    assert wait_until(page, "navigator.clipboard.readText().then((t) => t === 'KEQ0000100')", 3), "the serial copies"
    panel.locator(":scope > summary").click()
