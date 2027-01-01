# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The heating card on the home page (AP HeatSource v1.3, Block 6): a block
per unit of an integration, its values by kind, the lines of a unit that is
unavailable or whose source is gone (D44-A), who sees it and when it goes.
The units come from the kit's source of heating units (unit_source); the
server's 15 s of grace is test_unit_source.py's, the page's here runs under
Playwright's clock."""
import copy

import pytest

from conftest import api_call
from helpers import (UNIT_DESCRIPTION, UNIT_VALUES, GuestSet, apartment_with_rooms, choose_apartment, heading_levels, key_of, own_id,
                     own_page, page_text, remove_role, remove_user, settled, show_cubes, sign_in, sign_out, wait_until)

CARD = "#units-slot .unit-card"


def read_only(description=UNIT_DESCRIPTION):
    """The description with no field writable, no action, and a fault field."""
    d = copy.deepcopy(description)
    for f in d["fields"]:
        f["writable"] = False
    d["fields"].append({"key": "fault", "role": "fault", "type": "bool", "labels": {"en": "Fault", "de": "Störung"}})
    d["actions"] = []
    return d


def shown(page):
    """The page asks for the units again, as its poll does, and the card is there."""
    page.evaluate("syncUnits()")
    page.locator(CARD).wait_for()


def unit_of(page, unit):
    return page.locator(f"{CARD} .unit[data-unit='{unit}']")


def value(page, unit, field):
    return unit_of(page, unit).locator(f".unit-field[data-field='{field}'] .unit-value")


def says(page, locator, text):
    """Waits until the locator's text is the one given."""
    held, last = settled(page, locator.inner_text, lambda got: got.strip() == text)
    assert held, f"{text!r} shown, not {last!r}"


def number(page, v, decimals):
    return page.evaluate("([v, d]) => fmtNum(v, d)", [v, decimals]) + " °C"


def reader(case, after_pages, tail, capabilities):
    """A role of these capabilities, its user and the user's key; both gone after the test."""
    role = f"units-{tail}-{key_of(case)}"
    name = f"un{tail}-{key_of(case)}"
    remove_user(name)
    remove_role(role)
    api_call("POST", "api/v1/roles", {"key": role, "capabilities": capabilities})
    after_pages(lambda: remove_user(name), lambda: remove_role(role))
    api_call("POST", "api/v1/users", {"name": name, "role": role})
    return name, role, api_call("POST", f"api/v1/users/{name}/tokens", {"label": "ui-test"})["token"]


def test_the_card_shows_each_kind_of_value(page, case, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key, read_only(), dict(UNIT_VALUES, fault=False))
    shown(page)
    assert page.locator(f"{CARD} h3").inner_text() == page_text(page, "heatunit.title"), "the card's title"
    block = unit_of(page, unit)
    labels = {"en": ("Test heat source", "Circuit", "Mode"), "de": ("Test-Wärmeerzeuger", "Kreis", "Betriebsart")}[case.lang]
    assert block.locator("h4.group-title").inner_text() == labels[0], "the unit by its name"
    assert block.locator("h5.caption").all_inner_texts() == [labels[1]], "its group under a caption"
    order = block.locator(".unit-field").evaluate_all("(els) => els.map((e) => e.dataset.field)")
    assert order == ["outside", "note", "fault", "mode", "target", "eco", "away_until"], f"ungrouped first, then the group: {order}"
    says(page, value(page, unit, "mode"), "Standby")
    says(page, value(page, unit, "target"), number(page, 48, 0))
    says(page, value(page, unit, "outside"), number(page, 7.5, 1))
    says(page, value(page, unit, "eco"), page_text(page, "heatunit.off"))
    says(page, value(page, unit, "note"), "test")
    says(page, value(page, unit, "away_until"), {"en": "01/31/2030", "de": "31.01.2030"}[case.lang])
    seen, wrong = heading_levels(page, "the heating card", group_boxes=(".unit", ".repair-box"))
    assert not wrong, "\n".join(wrong)

    unit_source.patch(key, {"outside": None, "mode": "Heating", "fault": True, "target": 7.300000000000001})
    says(page, value(page, unit, "outside"), "–")
    says(page, value(page, unit, "mode"), "Heating")
    says(page, value(page, unit, "target"), number(page, 7.3, 1))
    warned = value(page, unit, "fault")
    assert "warn-text" in warned.get_attribute("class"), "a fault stands as a warning"
    unit_source.patch(key, available=False)
    held, last = settled(page, lambda: warned.get_attribute("class"), lambda c: "warn-text" not in c)
    assert held, f"an unavailable unit's old fault is plain: {last}"


@pytest.mark.cases("1100-en")
def test_a_date_is_the_same_day_west_of_utc(new_context, guard, watch, unit_source):
    page = own_page(new_context, guard, watch, token=True, ready="started", timezone_id="America/New_York")
    unit = unit_source.put(description=read_only())
    shown(page)
    says(page, value(page, unit, "away_until"), "01/31/2030")


def test_an_unavailable_unit_is_greyed_and_says_so(page, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key, read_only())
    shown(page)
    block = unit_of(page, unit)
    assert "off" not in block.get_attribute("class"), "available, not greyed"
    unit_source.patch(key, available=False)
    block.locator(".unit-unavailable").wait_for()
    assert "off" in block.get_attribute("class"), "greyed"
    assert block.locator(".unit-unavailable").inner_text().startswith(page_text(page, "heatunit.unavailable").split("{")[0]), "the line says which"
    says(page, value(page, unit, "mode"), "Standby")
    assert not block.locator(".unit-gone").count(), "its source is connected"
    unit_source.patch(key, available=True)
    block.locator(".unit-unavailable").wait_for(state="detached")
    assert "off" not in block.get_attribute("class"), "back"


def gone_seen(page, unit_source, unit, key):
    """The source dropped and a value it then reports, which the card shows:
    the page has by then seen the unit as not connected."""
    unit_source.drop()
    unit_source.patch(key, {"outside": 8})
    says(page, value(page, unit, "outside"), number(page, 8, 0))


# One case each: they run the page's clock through the 15 s.
@pytest.mark.clock
@pytest.mark.cases("1100-en")
def test_a_source_not_connected_shows_after_15_s(page, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key, read_only())
    shown(page)
    block = unit_of(page, unit)
    gone_seen(page, unit_source, unit, key)
    page.clock.run_for(14000)
    assert not block.locator(".unit-gone").count(), "nothing yet at 14 s"
    assert "off" not in block.get_attribute("class")
    page.clock.run_for(2000)
    block.locator(".unit-gone").wait_for()
    assert "off" in block.get_attribute("class"), "greyed"
    says(page, block.locator(".unit-gone"), page_text(page, "heatunit.notConnected"))
    unit_source.patch(key, available=False)
    block.locator(".unit-unavailable").wait_for()
    assert block.locator(".unit-gone").count() == 1, "both lines where both are true"
    unit_source.connect()
    block.locator(".unit-gone").wait_for(state="detached")


@pytest.mark.clock
@pytest.mark.cases("1100-en")
def test_a_reconnect_within_the_grace_shows_nothing(page, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key, read_only())
    shown(page)
    gone_seen(page, unit_source, unit, key)
    unit_source.connect()
    unit_source.patch(key, {"outside": 9})
    says(page, value(page, unit, "outside"), number(page, 9, 0))
    page.clock.run_for(16000)
    assert not unit_of(page, unit).locator(".unit-gone").count(), "no line after the reconnect"


@pytest.mark.cases("1100-en")
def test_the_card_follows_sign_in_and_sign_out(new_context, guard, watch, case, after_pages, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key, read_only())
    page = own_page(new_context, guard, watch, token="first", ready="started")
    shown(page)
    sign_out(page)
    assert wait_until(page, "document.getElementById('login-dialog').open", 10), "signed out"
    assert page.locator(CARD).count() == 0, "no unit of who was signed in"
    sign_in(page, key=True)
    page.evaluate("() => { clearInterval(state.pollTimer); }")  # the stream alone from here
    page.locator(CARD).wait_for()
    unit_source.patch(key, {"note": "after"})
    says(page, value(page, unit, "note"), "after")

    _, _, token = reader(case, after_pages, "none", ["read"])
    sign_out(page)
    sign_in(page, key=token)
    assert page.locator(CARD).count() == 0, "a user without units.read sees no card"


@pytest.mark.cases("1100-en")
def test_a_viewer_sees_values_and_no_controls(new_context, guard, watch, case, after_pages, unit_source):
    unit = unit_source.put()
    _, _, token = reader(case, after_pages, "view", ["read", "units.read"])
    page = own_page(new_context, guard, watch, token=token, ready="started")
    shown(page)
    says(page, value(page, unit, "mode"), "Standby")
    assert page.locator(f"{CARD} .unit :is(input, select, button)").count() == 0, "no control"


def units_requests(page):
    return [u for m, u in page.requests if "/api/v1/units" in u]


@pytest.mark.cases("1100-en")
def test_no_units_request_where_not_allowed(new_context, guard, watch, case, after_pages, unit_source):
    unit_source.put(description=read_only())
    _, _, token = reader(case, after_pages, "deny", ["read"])
    page = own_page(new_context, guard, watch, token=token, ready="started")
    page.evaluate("syncUnits()")
    assert not units_requests(page), "no request without units.read"
    guests = GuestSet(case, after_pages, count=1)
    bounded = guests.page(new_context, guard, watch)
    bounded.evaluate("syncUnits()")
    assert not units_requests(bounded), "no request of a user bounded to apartments"


@pytest.mark.cases("1100-en")
def test_the_card_goes_with_an_apartment_and_comes_back(page, case, after_pages, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key, read_only())
    _, uid, _ = apartment_with_rooms(case, after_pages, "hc")
    shown(page)
    choose_apartment(page, uid)
    page.locator(CARD).wait_for(state="detached")
    show_cubes(page)
    page.locator(CARD).wait_for()
    unit_source.patch(key, {"note": "back"})
    says(page, value(page, unit, "note"), "back")


@pytest.mark.cases("1100-en")
def test_a_right_lost_a_language_change_and_a_cut_stream(new_context, guard, watch, case, after_pages, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key, read_only())
    _, role, token = reader(case, after_pages, "cut", ["read", "units.read"])
    page = own_page(new_context, guard, watch, token=token, ready="started")
    shown(page)
    block = unit_of(page, unit)

    page.evaluate("async () => { await changeLanguage('de'); applyLanguage(); }")
    held, last = settled(page, block.locator("h4.group-title").inner_text, lambda t: t == "Test-Wärmeerzeuger")
    assert held, f"the names follow the language: {last}"

    # the stream closed and opened again resumes after the last event
    page.evaluate("MassimoParts.units.close()")
    unit_source.patch(key, {"note": "cut"})
    page.evaluate("syncUnits()")
    says(page, value(page, unit, "note"), "cut")
    assert any("last_event_id=" in u for _, u in page.requests), "resumed"

    watch.expected.append(("units/events", 403))
    watch.expected.append(("units", 403))
    api_call("PUT", f"api/v1/roles/{role}", {"capabilities": ["read"]})
    page.evaluate("loadMe()")
    page.locator(CARD).wait_for(state="detached")
