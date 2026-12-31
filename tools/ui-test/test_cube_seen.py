# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""No Cube is chosen in the header: Cube settings and the log each choose
their own (AP HomePage, Block 8). Two Cubes, their reads and writes answered
by the test (the fixture cubes, conftest.py); nothing reaches a Cube."""
from conftest import api_call
from helpers import (NO_READ, TWO_FIRST as FIRST, TWO_SECOND as SECOND, answered, cube_card, frames, open_by_key, pick_page_cube, safe_route, sent_requests, show_view,
                     wait_held, wait_until)

FORM = "#cube-page .cube-panel[data-serial='%s'] form.cube-form"


def name_field(page, serial):
    return page.locator(FORM % serial + " input[name=name]")


def count(asked, end):
    return len([r for r in asked if r.url.endswith(end)])


def rooms_of(serial):
    return f"/cubes/{serial}/rooms?devices=all"


def quiet(page, serial):
    assert wait_until(page, f"cubeFresh('{serial}') && {NO_READ}", 10), "read"
    answered(page)
    frames(page)


def fold(page, serial):
    return cube_card(page, serial).locator(".card-fold")


def set_card(page, serial, open_):
    if (fold(page, serial).get_attribute("aria-expanded") == "true") != open_:
        fold(page, serial).click()


def open_cube_settings(page):
    """Cube settings with the first Cube shown."""
    show_view(page, "cube")
    pick_page_cube(page, FIRST)
    name_field(page, FIRST).wait_for(state="visible")


def save(page, serial):
    page.locator(FORM % serial + " button[type=submit]").click()


def test_a_write_goes_to_the_cube_shown_and_typed_text_stays_with_its_cube(page, cubes):
    """A name typed for the first Cube, then the second chosen: the second's
    form shows none of it, its save writes to the second alone; chosen
    again, the first still holds what was typed, and its save writes to it."""
    open_cube_settings(page)
    name_field(page, FIRST).fill("Typed for the first")
    pick_page_cube(page, SECOND)
    name_field(page, SECOND).wait_for(state="visible")
    assert name_field(page, SECOND).input_value() != "Typed for the first", "nothing carried over"
    name_field(page, SECOND).fill("Typed for the second")
    save(page, SECOND)
    cubes.wrote(1)
    assert [path for _, path in cubes.writes] == [f"cubes/{SECOND}"], cubes.writes
    pick_page_cube(page, FIRST)
    assert name_field(page, FIRST).input_value() == "Typed for the first", "kept with its Cube"
    save(page, FIRST)
    cubes.wrote(2)
    assert [path for _, path in cubes.writes] == [f"cubes/{SECOND}", f"cubes/{FIRST}"], cubes.writes
    assert cubes.bodies[1]["name"] == "Typed for the first", cubes.bodies


def test_a_save_under_way_keeps_its_cube(page, cubes):
    """The first Cube's save held while the second is chosen: it goes to the
    first alone, and the second's form is as it was."""
    open_cube_settings(page)
    name_field(page, FIRST).fill("Held")
    cubes.holding = True
    save(page, FIRST)
    cubes.wrote(1)
    pick_page_cube(page, SECOND)
    name_field(page, SECOND).wait_for(state="visible")
    before = name_field(page, SECOND).input_value()
    with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith(f"/cubes/{FIRST}")):
        cubes.release()
    cubes.holding = False
    page.evaluate("loadCubes()")
    answered(page)  # what the save's answer has read
    frames(page)
    assert [path for _, path in cubes.writes] == [f"cubes/{FIRST}"], cubes.writes
    assert name_field(page, SECOND).input_value() == before != "Held", "the second's form untouched"


def test_the_log_lists_the_cubes_by_name(page, cubes):
    """The log's Cubes choice names each Cube, in the cards' order, then all
    Cubes; choosing one reads that Cube's log and marks it seen."""
    show_view(page, "log")
    choice = page.locator("#log-cubes")
    choice.wait_for(state="visible")
    names = page.evaluate("state.cubes.map((c) => c.name || c.serial)")
    texts = choice.locator("option").all_inner_texts()
    assert sorted(texts[:-1]) == sorted(names) and texts[-1] == page.evaluate("t('log.allCubes')"), texts
    assert choice.input_value() == FIRST, "the Cube seen last chosen"
    with page.expect_request(lambda r: f"/cubes/{SECOND}/log" in r.url):
        choice.select_option(SECOND)
    assert wait_until(page, f"localStorage.getItem('massimo.serial') === '{SECOND}'", 5), "marked seen"


def test_opening_a_closed_card_reads_it_once_under_all(page, cubes):
    """A closed card opened by its fold, and by an entry that leads to it,
    asks for its rooms once, whether its Cube was the one seen or not."""
    for serial in (FIRST, SECOND):
        set_card(page, serial, False)
    set_card(page, FIRST, True)
    quiet(page, FIRST)
    asked = sent_requests(page, "GET", "**/api/v1/**")
    for what, act in (("fold", lambda: set_card(page, SECOND, True)), ("entry", lambda: page.evaluate(f"MassimoParts.rooms.showCard('{SECOND}', true)")),
                      ("fold of the Cube seen", lambda: set_card(page, SECOND, True))):
        set_card(page, SECOND, False)
        if what != "fold of the Cube seen":
            page.evaluate(f"seeCube('{FIRST}')")
        quiet(page, SECOND)
        asked.clear()
        act()
        quiet(page, SECOND)
        assert count(asked, rooms_of(SECOND)) == 1, f"{what}: {[r.url for r in asked]}"


def test_the_card_worked_in_is_the_cube_cube_settings_shows(page, cubes):
    """Both cards open: the second's ⋯ opened, and an entry that leads into
    the first, make each the Cube seen last with nothing read for it, and
    Cube settings shows the second after its ⋯."""
    for serial in (SECOND, FIRST):
        set_card(page, serial, False)
        set_card(page, serial, True)
    quiet(page, FIRST)
    asked = sent_requests(page, "GET", "**/api/v1/**")
    menu = cube_card(page, SECOND).locator(".card-dots > summary")
    menu.click()
    assert wait_until(page, f"state.serial === '{SECOND}' && localStorage.getItem('massimo.serial') === '{SECOND}'", 5), "the second by its ⋯"
    page.keyboard.press("Escape")
    page.evaluate(f"MassimoParts.rooms.showCard('{FIRST}', true)")
    assert page.evaluate("state.serial") == FIRST, "the first by the entry"
    menu.click()
    assert wait_until(page, f"state.serial === '{SECOND}'", 5), "the second again"
    page.keyboard.press("Escape")
    answered(page)
    frames(page)
    assert not [r.url for r in asked if "/rooms?" in r.url], "rooms read"
    show_view(page, "cube")
    name_field(page, SECOND).wait_for(state="visible")


def test_a_choice_gives_the_focus_back_to_the_choice(page, cubes):
    """A Cube chosen on Cube settings, by mouse or by key, leaves the focus
    on the choice, not on the page."""
    open_cube_settings(page)
    back = "document.activeElement === document.querySelector('.page-cube > summary')"
    pick_page_cube(page, SECOND)
    assert wait_until(page, back, 3), "by mouse"
    open_by_key(page, ".page-cube", "F4", ".page-cube .menu-items > button[data-value='%s']" % SECOND)
    page.keyboard.press("ArrowUp" if page.evaluate(f"state.cubes[1].serial === '{SECOND}'") else "ArrowDown")
    page.keyboard.press("Enter")
    assert wait_until(page, f"state.serial === '{FIRST}'", 3), "chosen by key"
    assert wait_until(page, back, 3), "by key"


def test_the_message_of_the_cube_left_goes(page, cubes):
    """What Cube settings' message line says of one Cube is not left under
    another's panel."""
    open_cube_settings(page)
    hide = page.locator(FORM % FIRST + " input[name=hide]")
    hide.fill("not an address")
    hide.press("Enter")
    line = page.locator("#cube-page-msg")
    line.wait_for(state="visible")
    pick_page_cube(page, SECOND)
    name_field(page, SECOND).wait_for(state="visible")
    assert line.is_hidden(), line.inner_text()


def test_what_is_typed_for_a_radio_address_goes_with_the_user_and_the_cube(page, cubes, watch):
    """The radio address typed to hide, not yet hidden, is forgotten at a
    sign-out and with a Cube removed; another client's removal of the Cube
    shown is said with its name."""
    open_cube_settings(page)
    hide = page.locator(FORM % FIRST + " input[name=hide]")
    hide.fill("0abc12")
    page.evaluate("MassimoParts.signedOut()")
    assert wait_until(page, "document.querySelector(\"%s input[name=hide]\").value === ''" % (FORM % FIRST), 5), "forgotten at a sign-out"
    pick_page_cube(page, SECOND)
    other = page.locator(FORM % SECOND + " input[name=hide]")
    other.fill("0abc12")
    answered(page)  # the reads of the Cube chosen, before it goes behind the page
    # what a poll may still ask of it until the page has read the list again
    watch.expected.extend((f"cubes/{SECOND}{read}", 404) for read in ("", "/proxy/reset-window", "/pairing"))
    api_call("DELETE", "api/v1/cubes/" + SECOND)
    cubes.removed = True
    try:
        page.evaluate("loadCubes()")
        name_field(page, FIRST).wait_for(state="visible")
        assert wait_until(page, "document.getElementById('cube-page-msg').textContent === t('cubes.removed', {serial: 'Second'})", 5), "said"
    finally:
        api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
        cubes.removed = False
        page.evaluate("loadCubes()")
    pick_page_cube(page, SECOND)
    assert other.input_value() == "", "forgotten with the Cube"


def test_a_fresh_page_reads_the_log_once(page, cubes):
    """A browser that has seen no Cube, opened on the log, reads it once."""
    page.evaluate("() => { localStorage.removeItem('massimo.serial'); history.replaceState(null, '', '#log'); }")
    asked = sent_requests(page, "GET", "**/api/v1/**")
    page.reload()
    assert wait_until(page, "typeof MassimoParts === 'object' && MassimoParts.log.state.lines.length > 0 && !MassimoParts.log.state.loading", 20), "loaded"
    assert wait_until(page, "state.eventsOpen", 10), "the stream"
    answered(page)
    assert len([r for r in asked if f"/cubes/{FIRST}/log?" in r.url and "after=" not in r.url]) == 1, [r.url for r in asked]


def test_a_refusal_for_the_cube_left_names_it(page, cubes, watch):
    """The first Cube's save refused after the second was chosen: the line
    under the second's panel names the first, and choosing the first keeps
    it; chosen away from then, it goes."""
    watch.expected.append((f"cubes/{FIRST}", 409))
    open_cube_settings(page)
    name_field(page, FIRST).fill("Refused")
    cubes.holding = True
    save(page, FIRST)
    cubes.wrote(1)
    pick_page_cube(page, SECOND)
    name_field(page, SECOND).wait_for(state="visible")
    cubes.holding = False
    cubes.refuse()
    line = page.locator("#cube-page-msg")
    line.wait_for(state="visible")
    named = page.evaluate("(s) => t('result.elsewhereCube', {cube: state.cubes.find((c) => c.serial === s).name || s, text: ''})", FIRST)
    said = line.text_content()
    assert said.startswith(named) and "refused by the test" in said, said
    pick_page_cube(page, FIRST)
    name_field(page, FIRST).wait_for(state="visible")
    frames(page)
    assert line.is_visible() and line.text_content() == said, "kept under its own Cube"
    pick_page_cube(page, SECOND)
    name_field(page, SECOND).wait_for(state="visible")
    assert line.is_hidden(), line.text_content()
