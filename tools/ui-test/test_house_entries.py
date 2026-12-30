# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The ways to the pages Week programmes and Settings (AP HouseSettings,
Block 9): a Cube card's ⋯ opens them at its Cube's rooms, and their
addresses hold through a reload, back and forward and the sign-in. ☰'s two
entries are test_main_menu.py's. The second Cube is conftest's two_cubes:
the same room numbers, its rooms named "Second ..."."""
import pytest

from conftest import URL
from helpers import (VIEWER, choose_dots, css_hidden, cube_card, dots_button, own_page, show_view, sign_in, stub_me, wait_rooms,
                     wait_until)

FIRST = "KEQ0000100"
SECOND = "KEQ0000101"
# each page: the card's item, and what shows a Cube's rooms on it
PAGES = {"programmes": (".card-programmes", "#programmes .week-row"),
         "roomsettings": (".card-roomsettings", "#roomsettings .sd-week")}


def shown_cubes(page, view):
    """The Cubes whose rooms the page shows, once it has drawn."""
    if view == "programmes":
        page.locator("#programmes .week-row").first.wait_for()
        return set(page.locator("#programmes .week-cube").evaluate_all("(es) => es.map((e) => e.dataset.cube)"))
    card = page.locator("#roomsettings [data-card='comfort_temp']")
    card.wait_for()
    if not page.locator("#roomsettings [data-card='comfort_temp'] .sd-body").count():
        card.locator(".section-fold").click()
    page.locator("#roomsettings .sd-cube-block .sd-room").first.wait_for()
    return set(page.locator("#roomsettings .sd-cube-block").evaluate_all("(es) => es.map((e) => e.dataset.cube)"))


def address(page):
    return page.evaluate("location.hash")


def at(page, hash_):
    assert wait_until(page, f"location.hash === '{hash_}'", 5), f"the address {hash_}: {address(page)}"


def head(page, serial):
    return cube_card(page, serial).locator(".cube-card-head")


@pytest.mark.parametrize("view", list(PAGES))
def test_a_cards_menu_opens_the_page_at_its_cube(page, case, two_cubes, view):
    """⋯ of a card has both pages for who has configure, each opening at
    that Cube's rooms, also where the page was left filtered to the other
    Cube and to the differences; back returns to Rooms."""
    item, _ = PAGES[view]
    for serial in (SECOND, FIRST):
        choose_dots(head(page, serial), item)
        at(page, f"#{view}?cube={serial}")
        assert shown_cubes(page, view) == {serial}
        assert page.locator(f"#{view} select[name=cube]").input_value() == serial
        # leave the page filtered to the other Cube, and to what differs
        page.locator(f"#{view} select[name=cube]").select_option(FIRST if serial == SECOND else SECOND)
        page.locator(f"#{view} input[name=differing]").check()
        page.go_back()
        page.locator("#rooms").wait_for(state="visible")
        at(page, "")
    choose_dots(head(page, SECOND), item)
    at(page, f"#{view}?cube={SECOND}")
    assert shown_cubes(page, view) == {SECOND}
    assert not page.locator(f"#{view} input[name=differing]").is_checked(), "nothing chosen before hides its rooms"


def test_a_cards_menu_has_the_two_pages_after_the_settings_of_the_cube(page, case, two_cubes):
    dots_button(head(page, SECOND)).click()
    got = head(page, SECOND).locator(".card-dots .menu-items > button").evaluate_all("(es) => es.map((e) => e.className)")
    assert got == ["card-settings", "card-search", "card-programmes", "card-roomsettings", "card-up"], got
    texts = [head(page, SECOND).locator(f".card-{v}").inner_text() for v in PAGES]
    assert texts == [page.evaluate(f"t('{v}.title')") for v in PAGES], "the pages' names, as ☰ has them"
    dots_button(head(page, SECOND)).click()
    stub_me(page, VIEWER["capabilities"])
    assert wait_until(page, "document.body.classList.contains('no-configure')", 5)
    dots_button(head(page, SECOND)).click()
    assert head(page, SECOND).locator(".card-updated").is_visible()
    assert head(page, SECOND).locator(".card-programmes, .card-roomsettings").count() == 0, "not without configure"
    page.unroute("**/api/v1/me")


@pytest.mark.parametrize("view", list(PAGES))
def test_the_address_holds_through_reload_back_and_forward(page, case, two_cubes, view):
    both = {FIRST, SECOND}
    for hash_, cubes in ((f"#{view}", both), (f"#{view}?cube={SECOND}", {SECOND})):
        page.evaluate(f"history.replaceState(null, '', location.pathname + '{hash_}')")
        page.reload()
        assert shown_cubes(page, view) == cubes, hash_
        at(page, hash_)
    show_view(page, "tiles")
    wait_rooms(page, selector=".cube-card", state="attached")
    at(page, "")
    page.go_back()
    assert shown_cubes(page, view) == {SECOND}
    at(page, f"#{view}?cube={SECOND}")
    page.go_forward()
    page.locator("#rooms").wait_for(state="visible")
    at(page, "")


@pytest.mark.parametrize("view", list(PAGES))
def test_an_address_of_a_cube_nobody_has_shows_every_cube(page, case, two_cubes, view):
    page.evaluate(f"history.replaceState(null, '', location.pathname + '#{view}?cube=KEQ0000999')")
    page.reload()
    assert shown_cubes(page, view) == {FIRST, SECOND}
    at(page, f"#{view}")
    assert page.locator(f"#{view} select[name=cube]").input_value() == ""


@pytest.mark.parametrize("view", list(PAGES))
def test_an_address_is_kept_through_the_sign_in(new_context, case, watch, guard, view):
    """A page of its own without a session: the sign-in asked for at the
    page's address, which it then shows."""
    page = own_page(new_context, guard, watch)
    page.goto(URL + f"#{view}?cube={FIRST}")
    sign_in(page, key=True, wait="started")
    assert shown_cubes(page, view) == {FIRST}
    at(page, f"#{view}?cube={FIRST}")


def test_an_address_the_server_has_no_page_for_shows_rooms(page, case):
    """What an app newer than its server opens (AP HouseSettings, Block 9):
    an address of a page this server has not lands on Rooms."""
    page.evaluate("history.replaceState(null, '', location.pathname + '#nosuchpage')")
    page.reload()
    page.locator("#rooms").wait_for(state="visible")
    at(page, "")
    assert css_hidden(page, "#programmes") and css_hidden(page, "#roomsettings")
