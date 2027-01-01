# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""Home without a connected Cube: the notice inside its card, or above where
none is configured, against
run.sh's second server, whose Cube sits at a closed port, and with the
Cube list stubbed for no Cube and for a Cube that dropped after its rooms
loaded."""
import os

import pytest

from conftest import TOKEN
from helpers import CUBES, safe_route, wait_until

DOWN_URL = os.environ.get("UI_TEST_DOWN_URL", "")
# the Cube named by its name, its serial in the detail (D5-B)
NOT_CONNECTED = {"en": "Cube Cellar Cube is not connected.", "de": "Cube Cellar Cube ist nicht verbunden."}
SERIAL = {"en": "Serial number KEQ0000200.", "de": "Seriennummer KEQ0000200."}
NO_CUBE = {"en": "No Cube is configured.", "de": "Es ist kein Cube eingerichtet."}
NO_DATA = {"en": "No data has come from it", "de": "keine Daten von ihm"}
LAST_DATA = {"en": "Its last data came at", "de": "Seine letzten Daten kamen um"}
OTHER_NETWORK = {"en": "lies outside the networks of this machine", "de": "liegt außerhalb der Netze dieses Rechners"}

NOTICE_SHOWN = "!document.getElementById('home-notice').classList.contains('hidden')"
# the notice inside the card of a Cube that is not connected
CARD_NOTICE = "!!document.querySelector('.card-notice')"
# the first room shown, and below the notice
ROOMS_UNDER_NOTICE = """(() => {
  const room = document.querySelector('#rooms .room');
  const notice = document.querySelector('.card-notice');
  if (!room || !room.getClientRects().length) return false;
  return room.getBoundingClientRect().top > notice.getBoundingClientRect().top;
})()"""


def notice_text(page, part):
    return page.locator("#home-notice .home-notice-" + part).inner_text()


def card_text(page, part):
    return page.locator(".card-notice .home-notice-" + part).inner_text()


def test_a_cube_not_connected_says_why_rooms_are_empty(context, case, watch, guard):
    """On the second server Rooms says that its Cube is not connected,
    the address the server tries, that no data has come, and what to
    check; its button opens System settings."""
    if not DOWN_URL:
        pytest.skip("run.sh starts the second server")
    if TOKEN:
        context.add_init_script(f"localStorage.setItem('massimo.token', {TOKEN!r})")
    page = context.new_page()
    # not own_page: the page is made in the context fixture the second server's case shares, not in a context of its own
    guard.page = page
    page.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
    page.goto(DOWN_URL)
    assert wait_until(page, CARD_NOTICE, 10), "the notice shows"
    assert card_text(page, "title") == NOT_CONNECTED[case.lang], "it names the Cube"
    detail = card_text(page, "detail")
    assert "127.0.0.1:9" in detail and NO_DATA[case.lang] in detail, f"the address, and no data yet: {detail}"
    assert SERIAL[case.lang] in detail, f"the serial of the Cube named: {detail}"
    assert card_text(page, "check"), "what to check"
    assert page.locator("#rooms .room").count() == 0, "no rooms"
    page.locator(".card-notice-cubes").click()
    page.locator("#system .cubes-settings").wait_for(state="visible")
    assert page.locator(".card-notice").is_hidden(), "the notice belongs to Rooms"


def test_no_cube_configured(page, case):
    """With no Cube in the list (stubbed), Rooms says so, and for the
    owner where to add one; the notice goes once the Cube is back."""
    safe_route(page, "**/api/v1/cubes", lambda route: route.fulfill(status=200, content_type="application/json", body="[]"))
    try:
        page.evaluate("loadCubes()")
        assert wait_until(page, NOTICE_SHOWN, 5), "the notice shows"
        assert notice_text(page, "title") == NO_CUBE[case.lang], "no Cube"
        assert page.locator("#home-notice-cubes").is_visible(), "the way to System settings → Cubes"
    finally:
        page.unroute("**/api/v1/cubes")
    page.evaluate("loadCubes()")
    assert wait_until(page, "document.getElementById('home-notice').classList.contains('hidden')", 5), "gone with the Cube back"


def test_a_cube_that_dropped_keeps_its_rooms_under_the_notice(page, case, reads):
    """A Cube that dropped after its rooms loaded (the list stubbed with
    connected false): the notice above the rooms, which stay, with when
    its last data came."""
    def dropped(cubes):
        for c in cubes:
            c["connected"] = False
        return cubes

    reads.change(CUBES, dropped)
    try:
        page.evaluate("loadCubes()")
        assert wait_until(page, CARD_NOTICE, 5), "the notice shows"
        # its name, or its serial without one; the serial in the detail when named
        name = page.evaluate("state.cubes.find((c) => c.serial === 'KEQ0000100').name") or "KEQ0000100"
        assert name in card_text(page, "title"), "it names the Cube"
        assert "KEQ0000100" in card_text(page, "title") + card_text(page, "detail"), "with its serial"
        assert LAST_DATA[case.lang] in card_text(page, "detail"), "with when its last data came"
        # Measured in one evaluation: every load of the rooms renders them
        # anew, and a room a locator found may be gone by the time it
        # measures it (a bounding box of None).
        assert wait_until(page, ROOMS_UNDER_NOTICE, 5), "the rooms stay, under the notice"
    finally:
        reads.clear(CUBES)
    page.evaluate("loadCubes()")
    assert wait_until(page, "!document.querySelector('.card-notice')", 5), "gone once connected"


def test_a_cube_in_another_network_says_how_to_reach_it(page, case, reads):
    """A Cube not connected whose address lies outside this machine's
    networks (the list stubbed with other_network): the notice's check
    says so, with the address a Cube without a DHCP lease uses and the
    network line with its serial, in place of the usual checks, kept
    across polls; the usual checks come back without it."""
    reads.cube("KEQ0000100", connected=False, other_network=True)
    try:
        page.evaluate("loadCubes()")
        assert wait_until(page, CARD_NOTICE, 5), "the notice shows"
        check = card_text(page, "check")
        assert OTHER_NETWORK[case.lang] in check and "192.168.0.222" in check, f"why, and the fallback address: {check}"
        line = page.locator(".card-notice .netconfig-line")
        assert line.inner_text().startswith("massimo cube network -sn KEQ0000100 -broadcast -static"), "the cube network line"
        page.evaluate("document.querySelector('.card-notice .netconfig-line').dataset.mark = '1'")
        page.evaluate("loadCubes()")
        page.wait_for_timeout(300)
        assert page.evaluate("document.querySelector('.card-notice .netconfig-line').dataset.mark") == "1", "kept across a poll"
    finally:
        reads.clear(CUBES)
    page.evaluate("loadCubes()")
    assert wait_until(page, "!document.querySelector('.card-notice')", 5), "gone once connected"
