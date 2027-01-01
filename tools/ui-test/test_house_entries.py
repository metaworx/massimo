# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The ways to the pages Week programmes and Room settings (AP HouseSettings,
Block 9): a Cube card's ⋯ opens them at its Cube's rooms, and their
addresses hold through a reload, back and forward and the sign-in. ☰'s two
entries are test_main_menu.py's. The second Cube is conftest's two_cubes:
the same room numbers, its rooms named "Second ..."."""
import json

import pytest

from conftest import URL, api_call
from helpers import (VIEWER, choose_dots, css_hidden, cube_card, dots_button, load_cubes, own_page, page_text, safe_route,
                     show_view, sign_in, stub_me, wait_rooms, wait_until)

FIRST = "KEQ0000100"
SECOND = "KEQ0000101"
# each page: the card's item, and what shows a Cube's rooms on it
PAGES = {"programmes": (".card-programmes", "#programmes .week-row"),
         "roomsettings": (".card-roomsettings", "#roomsettings .sd-week")}


def shown_cubes(page, view, want):
    """Waits until the page shows the rooms of exactly the Cubes of want:
    Settings draws a Cube's block only once its values came."""
    if view == "programmes":
        cubes = "#programmes .week-cube"
    else:
        cubes = "#roomsettings .sd-cube-block"
        card = page.locator("#roomsettings [data-card='comfort_temp']")
        card.wait_for()
        if not card.locator(".sd-body").count():
            card.locator(".section-fold").click()
    shown = f"[...new Set([...document.querySelectorAll('{cubes}')].map((e) => e.dataset.cube))].sort().join()"
    assert wait_until(page, f"{shown} === '{','.join(sorted(want))}'", 10), f"the rooms of {sorted(want)}: {page.evaluate(shown)}"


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
        shown_cubes(page, view, {serial})
        assert page.locator(f"#{view} select[name=cube]").input_value() == serial
        # leave the page filtered to the other Cube, and to what differs
        page.locator(f"#{view} select[name=cube]").select_option(FIRST if serial == SECOND else SECOND)
        page.locator(f"#{view} input[name=differing]").check()
        page.go_back()
        page.locator("#rooms").wait_for(state="visible")
        at(page, "")
    choose_dots(head(page, SECOND), item)
    at(page, f"#{view}?cube={SECOND}")
    shown_cubes(page, view, {SECOND})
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
        shown_cubes(page, view, cubes)
        at(page, hash_)
    show_view(page, "tiles")
    wait_rooms(page, selector=".cube-card", state="attached")
    at(page, "")
    page.go_back()
    shown_cubes(page, view, {SECOND})
    at(page, f"#{view}?cube={SECOND}")
    page.go_forward()
    page.locator("#rooms").wait_for(state="visible")
    at(page, "")


@pytest.mark.parametrize("view", list(PAGES))
def test_an_address_of_a_cube_nobody_has_shows_every_cube(page, case, two_cubes, view):
    page.evaluate(f"history.replaceState(null, '', location.pathname + '#{view}?cube=KEQ0000999')")
    page.reload()
    shown_cubes(page, view, {FIRST, SECOND})
    at(page, f"#{view}")
    assert page.locator(f"#{view} select[name=cube]").input_value() == ""


@pytest.mark.parametrize("view", list(PAGES))
def test_an_address_is_kept_through_the_sign_in(new_context, case, watch, guard, view):
    """A page of its own without a session: the sign-in asked for at the
    page's address, which it then shows."""
    page = own_page(new_context, guard, watch)
    page.goto(URL + f"#{view}?cube={FIRST}")
    sign_in(page, key=True, wait="started")
    shown_cubes(page, view, {FIRST})
    at(page, f"#{view}?cube={FIRST}")


def test_an_address_the_server_has_no_page_for_shows_rooms(page, case):
    """What an app newer than its server opens (AP HouseSettings, Block 9):
    an address of a page this server has not lands on Rooms."""
    page.evaluate("history.replaceState(null, '', location.pathname + '#nosuchpage')")
    page.reload()
    page.locator("#rooms").wait_for(state="visible")
    at(page, "")
    assert css_hidden(page, "#programmes") and css_hidden(page, "#roomsettings")


def filtering(page):
    """Whether Settings says that it filters by a value of the comfort temperature."""
    card = page.locator("#roomsettings [data-card='comfort_temp']")
    return page_text(page, "roomsettings.filtering") in card.text_content()


def filter_both(page, view):
    """Only differences checked, on Settings also a value's filter before it."""
    if view == "roomsettings":
        value = page.locator("#roomsettings [data-key^='h|comfort_temp|']").first
        value.locator("summary").click()
        value.locator(".menu-items .sd-filter").click()
        assert filtering(page)
    page.locator(f"#{view} input[name=differing]").check()


def filtered(page, view):
    """The page's filters, each on or off."""
    differing = page.locator(f"#{view} input[name=differing]")
    differing.wait_for()
    return [differing.is_checked()] + ([filtering(page)] if view == "roomsettings" else [])


@pytest.fixture
def loaded(page, case, two_cubes, request):
    """The server told to load all Cubes, or one at a time, the page loaded anew."""
    api_call("PUT", "api/v1/settings", {"page.cubes_loaded": request.param})
    try:
        page.reload()
        wait_rooms(page, selector=".cube-card", state="attached")
        assert wait_until(page, f"state.cubesLoaded === '{request.param}'", 10), request.param
        yield request.param
    finally:
        api_call("PUT", "api/v1/settings", {"page.cubes_loaded": None})


@pytest.mark.parametrize("loaded", ("all", "one"), indirect=True)
@pytest.mark.parametrize("view", list(PAGES))
def test_back_keeps_the_filters_and_a_cards_menu_clears_them(page, loaded, view):
    item, _ = PAGES[view]
    choose_dots(head(page, SECOND), item)
    shown_cubes(page, view, {SECOND})
    filter_both(page, view)
    on = [True] * len(filtered(page, view))
    show_view(page, "tiles")
    page.go_back()
    at(page, f"#{view}?cube={SECOND}")
    assert filtered(page, view) == on, "back"
    page.go_back()
    page.locator("#rooms").wait_for(state="visible")
    page.go_forward()
    at(page, f"#{view}?cube={SECOND}")
    assert filtered(page, view) == on, "forward"
    show_view(page, "tiles")
    show_view(page, view)
    assert filtered(page, view) == on, "☰"
    show_view(page, "tiles")
    choose_dots(head(page, SECOND), item)
    at(page, f"#{view}?cube={SECOND}")
    assert filtered(page, view) == [False] * len(on), "the card of the same Cube"
    filter_both(page, view)
    page.evaluate(f"location.hash = '#{view}?cube={FIRST}'")
    at(page, f"#{view}?cube={FIRST}")
    shown_cubes(page, view, {FIRST})
    assert filtered(page, view) == [False] * len(on), "an address of another Cube"


@pytest.mark.cases("1100-en")
@pytest.mark.parametrize("loaded", ("one",), indirect=True)
@pytest.mark.parametrize("view", list(PAGES))
def test_an_address_naming_no_cube_but_an_objects_own_name(page, loaded, view):
    """Under "one" an address that names __proto__ shows the Cube seen last and
    marks nothing on every object. It holds the behaviour: only a listed
    Cube's serial was ever taken from the address."""
    page.evaluate(f"chooseCube('{SECOND}')")
    page.evaluate(f"history.replaceState(null, '', location.pathname + '#{view}?cube=__proto__')")
    page.reload()
    shown_cubes(page, view, {SECOND})
    assert page.evaluate("state.serial") == SECOND
    assert page.evaluate("({}).stale === undefined")


def unanswered(page):
    """The Cubes' list with the second Cube as one configured by its address
    that has not answered yet, without a serial number; returns the call
    that has it answer."""
    late = [True]

    def cubes(route):
        if route.request.method != "GET" or not late:
            route.fallback()
            return
        got = route.fetch()
        body = got.json()
        for c in body:
            if c["serial"] == SECOND:
                c["serial"] = ""
        route.fulfill(response=got, body=json.dumps(body))

    safe_route(page, "**/api/v1/cubes", cubes)

    def answers():
        late.clear()
        load_cubes(page)

    return answers


@pytest.mark.parametrize("loaded", ("all", "one"), indirect=True)
@pytest.mark.parametrize("view", list(PAGES))
def test_a_serial_that_arrives_late_leads_to_the_named_cube(page, loaded, view):
    answers = unanswered(page)
    page.evaluate(f"history.replaceState(null, '', location.pathname + '#{view}?cube={SECOND}')")
    page.reload()
    shown_cubes(page, view, {FIRST})
    at(page, f"#{view}?cube={SECOND}")
    answers()
    shown_cubes(page, view, {SECOND})
    at(page, f"#{view}?cube={SECOND}")
    if loaded == "one":
        assert page.evaluate("state.serial") == SECOND
    else:
        assert page.locator(f"#{view} select[name=cube]").input_value() == SECOND


def test_a_cube_without_a_serial_number_has_no_entry_for_the_two_pages(page, case, two_cubes):
    answers = unanswered(page)
    load_cubes(page)
    dots_button(head(page, "")).click()
    assert head(page, "").locator(".card-settings").is_visible()
    assert head(page, "").locator(".card-programmes, .card-roomsettings").count() == 0
    answers()
    dots_button(head(page, SECOND)).click()
    assert head(page, SECOND).locator(".card-programmes, .card-roomsettings").count() == 2


@pytest.mark.parametrize("loaded", ("one",), indirect=True)
@pytest.mark.parametrize("view", list(PAGES))
def test_a_cube_chosen_while_the_named_one_is_waited_for_stays(page, loaded, view):
    third = {"serial": ""}

    def cubes(route):
        if route.request.method != "GET":
            route.fallback()
            return
        got = route.fetch()
        body = got.json()
        route.fulfill(response=got, body=json.dumps(body + [dict(body[0], **third)]))

    safe_route(page, "**/api/v1/cubes", cubes)
    # the made-up Cube's run, as the first Cube's
    run = json.dumps(api_call("GET", f"api/v1/cubes/{FIRST}/config/run"))
    safe_route(page, "**/api/v1/cubes/KEQ0000102/config/run", lambda route: route.fulfill(status=200, content_type="application/json", body=run))
    page.evaluate(f"history.replaceState(null, '', location.pathname + '#{view}?cube=KEQ0000102')")
    page.reload()
    shown_cubes(page, view, {FIRST})
    page.evaluate(f"chooseCube('{SECOND}')")
    shown_cubes(page, view, {SECOND})
    at(page, f"#{view}?cube={SECOND}")
    third["serial"] = "KEQ0000102"
    load_cubes(page)
    assert wait_until(page, "state.cubes.every((c) => c.serial)", 5)
    page.evaluate("new Promise((done) => requestAnimationFrame(() => setTimeout(done)))")
    assert page.evaluate("state.serial") == SECOND
    at(page, f"#{view}?cube={SECOND}")
