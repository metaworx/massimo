# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""No Cube is chosen in the header: Cube settings and the log each choose
their own (AP HomePage, Block 8). Two Cubes, their reads and writes answered
by the test (the fixture cubes, conftest.py); nothing reaches a Cube."""
from helpers import TWO_FIRST as FIRST, TWO_SECOND as SECOND, pick_page_cube, show_view, wait_held, wait_until

FORM = "#cube-page .cube-panel[data-serial='%s'] form.cube-form"


def name_field(page, serial):
    return page.locator(FORM % serial + " input[name=name]")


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
    cubes.release()
    cubes.holding = False
    page.evaluate("loadCubes()")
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
