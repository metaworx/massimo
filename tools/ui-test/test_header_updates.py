# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The header follows the data in place (AP UiParts, Block 6): every
Cube's problem list, opened beside the Cube choice, stays open through a
poll and lists what the poll brought (the fault: it was left as it was
while open, and stopped following the data); and the Cube choice, open,
stays open with the focus where it was and shows what the poll brought.
The Cubes' list is the server's with what the test puts in (the fixture
reads), at the test's loads and the page's polls alike; nothing is sent
to the fake Cube."""
import json

from helpers import answer_invented_cube, configured_only, show_view, CUBES, load_cubes, mark, same_and_open, wait_until

# A radiator thermostat with a low battery, as the Cubes' list gives a
# device with a problem: the header's pill has its list from the start.
LOW = {"rf_address": "0a0101", "type": "radiator_thermostat", "name": "Radiator", "room": "Kitchen",
       "serial": "MEQ0000101", "reported": True, "state": {"error": False, "battery_low": True, "link_error": False}}

# A second device with a problem, which a later poll brings: a wall
# thermostat whose radio link is disturbed.
LINK = {"rf_address": "0a0102", "type": "wall_thermostat", "name": "Wall", "room": "Hall",
        "serial": "MEQ0000102", "reported": True, "state": {"error": False, "battery_low": False, "link_error": True}}

PILL = "#cube-problems details.problems"
ITEM = ".page-cube .menu-items button[data-value='KEQ0000100']"


def test_problem_list_follows_while_open(page, case, reads):
    """The header's pill opened on a Cube's device with a low battery, a
    poll brings a second device with a problem: the list is the same
    element, stays open, and lists the second device."""
    reads.cube("KEQ0000100", problems=[LOW])
    try:
        load_cubes(page)
        assert wait_until(page, "!!document.querySelector(%s)" % json.dumps(PILL), 5), "the header's pill with its list"
        page.locator(PILL + " > summary").click()
        page.locator(PILL + " .problems-list").wait_for(state="visible")
        assert "Kitchen › Radiator" in page.locator(PILL + " .problems-list").inner_text(), "the first device listed"
        mark(page, [PILL])
        reads.cube("KEQ0000100", problems=[LOW, LINK])
        load_cubes(page)
        assert wait_until(page, "document.querySelector(%s).innerText.includes('Hall › Wall')" % json.dumps(PILL + " .problems-list"), 3), \
            "the open list follows the poll: the second device is listed"
        assert same_and_open(page, PILL), "the list is the same element and still open"
        page.keyboard.press("Escape")
    finally:
        reads.clear(CUBES)


def test_cube_choice_follows_while_open(page, case, reads):
    """Cube settings' choice of the Cube opened, the focus on the shown
    Cube, a poll brings that Cube's new name: the menu is the same element,
    stays open, the focus stays on the Cube's entry, and the entry shows the
    name. A second Cube is in the page's reads of the Cubes, the choice
    being there with several."""
    answer_invented_cube(page, "KEQ0000200")
    reads.change(CUBES, lambda cubes: cubes + [dict(configured_only(cubes)[0], serial="KEQ0000200", name="Other")])
    try:
        load_cubes(page)
        show_view(page, "cube")
        page.locator(".page-cube > summary").click()
        page.locator(ITEM).wait_for(state="visible")
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(ITEM), 3), \
            "the focus on the shown Cube"
        mark(page, [".page-cube"])
        page.evaluate("(s) => { document.querySelector(s).__mark = true; }", ITEM)
        reads.cube("KEQ0000100", name="Renamed Cube")
        load_cubes(page)
        assert wait_until(page, "document.querySelector(%s).innerText.includes('Renamed Cube')" % json.dumps(ITEM), 3), \
            "the open choice follows the poll: the Cube's new name"
        assert same_and_open(page, ".page-cube"), "the menu is the same element and still open"
        assert page.evaluate("(s) => { const b = document.querySelector(s); return !!b.__mark && document.activeElement === b; }", ITEM), \
            "the focus stays on the Cube's entry, the same element"
        page.keyboard.press("Escape")
    finally:
        reads.clear(CUBES)
        load_cubes(page)

