# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The heating card on the home page (AP HeatSource v1.3, Block 6): a block
per unit of an integration, its values by kind, the lines of a unit that is
unavailable or whose source is gone (D44-A), who sees it and when it goes.
The units come from the kit's source of heating units (unit_source); the
server's 15 s of grace is test_unit_source.py's, the page's here runs under
Playwright's clock."""
import base64
import copy
import json

import pytest

from conftest import URL, api_call
from helpers import (LEAVING_DIALOG, UNIT_DESCRIPTION, UNIT_VALUES, GuestSet, apartment_with_rooms, assert_busy, axe_results, choose_apartment, choose_dots, heading_levels, key_of,
                     offer_languages, own_id, own_page, page_text, remove_role, remove_user, report_to, safe_route, show_view, settled, show_cubes, sign_in, sign_out, wait_rooms,
                     wait_until)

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


def field(page, unit, key):
    return unit_of(page, unit).locator(f".unit-field[data-field='{key}']")


def input_of(page, unit, key):
    return field(page, unit, key).locator("input, select")


def save(page, unit, key):
    return field(page, unit, key).locator(".unit-save")


def result(page, unit, key):
    return field(page, unit, key).locator(".unit-result")


def waiting(page, unit, key):
    return field(page, unit, key).locator(".unit-waiting")


def holds(page, locator, want):
    """Waits until the control holds the value want."""
    held, last = settled(page, locator.input_value, lambda got: got == want)
    assert held, f"{want!r} in the control, not {last!r}"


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


def test_an_unavailable_unit_is_greyed_and_disabled(page, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key)
    shown(page)
    block = unit_of(page, unit)
    assert "off" not in block.get_attribute("class"), "available, not greyed"
    assert input_of(page, unit, "target").is_enabled() and not block.locator(".unit-gone").count()
    input_of(page, unit, "target").fill("50")
    save(page, unit, "target").click()
    says(page, waiting(page, unit, "target"), page_text(page, "heatunit.waiting"))

    unit_source.patch(key, available=False)
    block.locator(".unit-unavailable").wait_for()
    assert "off" in block.get_attribute("class"), "greyed"
    assert block.locator(".unit-unavailable").inner_text().startswith(page_text(page, "heatunit.unavailable").split("{")[0]), "the line says which"
    says(page, value(page, unit, "outside"), number(page, 7.5, 1))
    for f in ("mode", "target", "eco", "note", "away_until"):
        assert input_of(page, unit, f).is_disabled(), f"{f}'s control is off"
        assert save(page, unit, f).is_disabled(), f"{f}'s Save is off"
    assert block.locator(".unit-action > button").is_disabled(), "the action is off"
    says(page, waiting(page, unit, "target"), page_text(page, "heatunit.waiting"))
    assert not block.locator(".unit-gone").count(), "its source is connected"
    unit_source.confirm(unit_source.command())
    unit_source.patch(key, available=True)
    block.locator(".unit-unavailable").wait_for(state="detached")
    assert "off" not in block.get_attribute("class"), "back"
    assert input_of(page, unit, "mode").is_enabled(), "usable again"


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
    unit = unit_source.put(key)
    shown(page)
    block = unit_of(page, unit)
    input_of(page, unit, "target").fill("50")
    controls = (input_of(page, unit, "target"), save(page, unit, "target"), block.locator(".unit-action > button"))
    gone_seen(page, unit_source, unit, key)
    page.clock.run_for(14000)
    assert not block.locator(".unit-gone").count(), "nothing yet at 14 s"
    assert "off" not in block.get_attribute("class")
    assert all(c.is_enabled() for c in controls), "the controls are on within the grace"
    page.clock.run_for(2000)
    block.locator(".unit-gone").wait_for()
    assert "off" in block.get_attribute("class"), "greyed"
    assert all(c.is_disabled() for c in controls), "the input, Save and the action are off"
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
    says(page, value(page, unit, "eco"), page_text(page, "heatunit.off"))
    assert page.locator(f"{CARD} .unit :is(input, select, button)").count() == 0, "no control, no action"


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


@pytest.mark.cases("1100-en")
def test_a_first_unit_appears_and_a_removed_one_goes(page, unit_source):
    page.evaluate("syncUnits()")
    assert page.locator(CARD).count() == 0, "no card without a unit"
    first, second = own_id("unit"), own_id("unit")
    one = unit_source.put(first)
    shown(page)
    other = unit_source.put(second)
    unit_of(page, other).wait_for()

    input_of(page, one, "note").focus()
    unit_source.delete(first)
    unit_of(page, one).wait_for(state="detached")
    assert wait_until(page, f"!!document.activeElement.closest(\".unit[data-unit='{other}']\")", 5), "the focus goes on to the next unit"
    unit_source.delete(second)
    page.locator(CARD).wait_for(state="detached")
    assert wait_until(page, "document.activeElement.id === 'rooms-title'", 5), "and then to the page's title"


def test_a_save_sends_one_field_and_shows_waiting_then_done(page, case, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key)
    shown(page)
    assert save(page, unit, "mode").is_disabled(), "nothing to save"
    input_of(page, unit, "mode").select_option("Heating")
    save(page, unit, "mode").click()
    says(page, waiting(page, unit, "mode"), page_text(page, "heatunit.waiting"))
    assert_busy(page, f"{CARD} .unit-field[data-field='mode'] .unit-save", "the Save waits")
    assert input_of(page, unit, "mode").is_disabled(), "its control too"
    assert input_of(page, unit, "target").is_enabled(), "the others stay usable"

    # the source confirms, then reports
    command = unit_source.command()
    assert (command["item"], command["value"]) == ("field:mode", "Heating"), f"one field, one command: {command}"
    unit_source.confirm(command)
    says(page, result(page, unit, "mode"), page_text(page, "heatunit.done"))
    holds(page, input_of(page, unit, "mode"), "Heating")
    unit_source.patch(key, {"mode": "Heating"})
    holds(page, input_of(page, unit, "mode"), "Heating")
    assert save(page, unit, "mode").is_disabled(), "what is stored is what is shown"

    # the source reports, then confirms: nothing says "changed meanwhile"
    input_of(page, unit, "target").fill("50")
    save(page, unit, "target").click()
    command = unit_source.command()
    assert command["value"] == 50, f"a number: {command}"
    unit_source.patch(key, {"target": 50, "note": "reported"})
    holds(page, input_of(page, unit, "note"), "reported")
    assert not field(page, unit, "target").locator(".field-meanwhile").count(), "no notice while it waits"
    unit_source.confirm(command)
    says(page, result(page, unit, "target"), page_text(page, "heatunit.done"))
    holds(page, input_of(page, unit, "target"), "50")
    assert not field(page, unit, "target").locator(".field-meanwhile").count()

    # a source that rounds
    input_of(page, unit, "target").fill("40")
    save(page, unit, "target").click()
    unit_source.confirm(unit_source.command())
    says(page, result(page, unit, "target"), page_text(page, "heatunit.done"))
    unit_source.patch(key, {"target": 40.5})
    holds(page, input_of(page, unit, "target"), "40.5")
    assert save(page, unit, "target").is_disabled(), "the reported value, nothing to save"
    assert not field(page, unit, "target").locator(".field-meanwhile").count()


@pytest.mark.cases("1100-en")
def test_each_kind_is_sent_as_its_type(page, unit_source):
    d = copy.deepcopy(UNIT_DESCRIPTION)
    d["fields"] += [{"key": "free", "type": "number", "writable": True, "labels": {"en": "Free"}},
                    {"key": "flag", "type": "bool", "writable": True, "labels": {"en": "Flag"}},
                    {"key": "memo", "type": "text", "writable": True, "labels": {"en": "Memo"}}]
    unit = unit_source.put(description=d)
    shown(page)

    def sent(f):
        save(page, unit, f).click()
        command = unit_source.command()
        unit_source.confirm(command)
        says(page, result(page, unit, f), page_text(page, "heatunit.done"))
        return command["value"]

    input_of(page, unit, "free").fill("7.5")
    assert sent("free") == 7.5, "a number without bounds"
    input_of(page, unit, "target").fill("48.3")
    assert save(page, unit, "target").is_disabled(), "not on the step"
    assert field(page, unit, "target").locator(".field-limit").inner_text() == page.evaluate("t('heatunit.step', {step: fmtNum(0.5, 1)})")
    input_of(page, unit, "target").fill("5")
    assert save(page, unit, "target").is_disabled(), "below the minimum"
    assert save(page, unit, "flag").is_enabled(), "a switch without a value may send off"
    assert sent("flag") is False
    assert save(page, unit, "memo").is_disabled(), "a text without a value only once typed"
    input_of(page, unit, "memo").fill("a")
    input_of(page, unit, "memo").fill("")
    assert sent("memo") == "", "and an empty one then"
    input_of(page, unit, "note").fill("")
    assert sent("note") == "", "emptying a text sends it"
    input_of(page, unit, "note").fill("x" * 257)
    assert save(page, unit, "note").is_disabled(), "too long"
    field(page, unit, "eco").locator("label.switch").click()
    assert sent("eco") is True
    input_of(page, unit, "away_until").fill("2031-02-03")
    assert sent("away_until") == "2031-02-03"


def test_a_refusal_shows_at_its_field(page, unit_source, watch):
    key = own_id("unit")
    unit = unit_source.put(key)
    shown(page)

    def refuse(f, **answer):
        save(page, unit, f).click()
        unit_source.confirm(unit_source.command(), ok=False, **answer)

    input_of(page, unit, "mode").select_option("Heating")
    refuse("mode", error="<img src=x onerror=alert(1)>")
    says(page, result(page, unit, "mode"), f"{page_text(page, 'err.unit_refused')}: <img src=x onerror=alert(1)>")
    assert not result(page, unit, "mode").locator("img").count(), "as text only"
    assert input_of(page, unit, "mode").input_value() == "Heating", "the draft stays"
    assert save(page, unit, "mode").is_enabled(), "and Save is on"

    input_of(page, unit, "target").fill("50")
    refuse("target")
    says(page, result(page, unit, "target"), f"{page_text(page, 'err.unit_refused')}")
    save(page, unit, "target").click()
    says(page, result(page, unit, "target"), "")
    unit_source.confirm(unit_source.command())
    says(page, result(page, unit, "target"), page_text(page, "heatunit.done"))

    # the server's own refusal: eight commands of the unit wait
    for _ in range(8):
        api_call("POST", f"api/v1/units/{unit}/set", {"field": "mode", "value": "Standby"})
    watch.expected.append(("/set", 409))
    input_of(page, unit, "target").fill("55")
    save(page, unit, "target").click()
    says(page, result(page, unit, "target"), page.evaluate("t('err.unit_command_limit', {max: 8})"))
    assert input_of(page, unit, "target").input_value() == "55", "the draft stays"
    for _ in range(8):
        unit_source.confirm(unit_source.command())


@pytest.mark.cases("1100-en")
def test_a_command_shows_only_where_it_was_pressed(page, unit_source, watch):
    key = own_id("unit")
    unit = unit_source.put(key)
    shown(page)
    other = page.context.new_page()
    report_to(other, watch.problems)
    other.goto(URL)
    wait_rooms(other)
    shown(other)
    input_of(page, unit, "mode").select_option("Heating")
    save(page, unit, "mode").click()
    says(page, waiting(page, unit, "mode"), page_text(page, "heatunit.waiting"))
    command = unit_source.command()
    # what the other page shows once it has heard of a change since the press
    unit_source.patch(key, {"note": "heard"})
    holds(other, input_of(other, unit, "note"), "heard")
    assert not waiting(other, unit, "mode").inner_text().strip(), "no waiting line there"
    assert input_of(other, unit, "mode").is_enabled()
    unit_source.confirm(command, ok=False, error="nope")
    says(page, result(page, unit, "mode"), f"{page_text(page, 'err.unit_refused')}: nope")
    unit_source.patch(key, {"note": "heard again"})
    holds(other, input_of(other, unit, "note"), "heard again")
    assert not result(other, unit, "mode").inner_text().strip(), "no failure there"
    page.reload()
    wait_rooms(page)
    shown(page)
    assert not result(page, unit, "mode").inner_text().strip(), "none after a reload"
    assert not waiting(page, unit, "mode").inner_text().strip()


def action_description():
    d = copy.deepcopy(UNIT_DESCRIPTION)
    d["actions"] = [{"key": "boost", "labels": {"en": "Boost", "de": "Schub"}, "confirm": True, "params": [
        {"key": "level", "type": "enum", "labels": {"en": "Level", "de": "Stufe"},
         "options": [{"value": "lo", "labels": {"en": "Low", "de": "Niedrig"}}, {"value": "hi", "labels": {"en": "High", "de": "Hoch"}}]},
        {"key": "minutes", "type": "number", "min": 1, "max": 60, "step": 1, "labels": {"en": "Minutes", "de": "Minuten"}}]}]
    return d


def test_an_action_asks_and_sends_its_parameters(page, case, unit_source):
    unit = unit_source.put(description=action_description())
    shown(page)
    action = unit_of(page, unit).locator(".unit-action")
    name, level, minutes, high = {"en": ("Boost", "Level", "Minutes", "High"), "de": ("Schub", "Stufe", "Minuten", "Hoch")}[case.lang]
    action.get_by_role("button", name=name).click()
    send = action.locator("form button[type=submit]")
    assert send.is_disabled(), "every parameter is required"
    action.get_by_label(level).select_option(label=high)
    assert send.is_disabled()
    action.get_by_label(minutes).fill("90")
    assert send.is_disabled(), "above the maximum"
    action.get_by_label(minutes).fill("15")
    send.click()
    asked = page.locator(".confirm-box")
    assert name in asked.inner_text(), "asked first, by the action's name"
    asked.locator(".confirm-no").click()
    assert unit_source.commands.empty(), "cancelled, nothing is sent"
    send.click()
    page.locator(".confirm-box .confirm-yes").click()
    command = unit_source.command()
    assert (command["item"], command["params"]) == ("action:boost", {"level": "hi", "minutes": 15}), f"{command}"
    unit_source.confirm(command)
    says(page, action.locator(".unit-result"), page_text(page, "heatunit.done"))
    assert not action.locator("form").count(), "the form is closed"


def label_of(unit, item=None):
    """The stored labels of a unit or of one of its items."""
    path = f"api/v1/units/{unit}" + (f"/items/{item}" if item else "")
    return api_call("GET", path + "/labels")["labels"]


def names_row(page, unit, item):
    return page.locator(f"{CARD} .unit-names-unit[data-unit='{unit}'] .unit-names-row[data-item='{item}']")


def open_names(page, unit):
    choose_dots(page.locator(f"{CARD} > .tile-head"), ".unit-names-open")
    fold = page.locator(f"{CARD} .unit-names-unit[data-unit='{unit}']")
    fold.locator("> summary").click()
    names_row(page, unit, "").wait_for()
    return fold


def edit(page, unit, item):
    """The row's Edit pressed, its labels read: its editor and name field."""
    names_row(page, unit, item).locator(".unit-names-head button").click()
    form = names_row(page, unit, item).locator("form")
    name = form.locator("input").first
    name.wait_for(state="visible")
    held, _ = settled(page, name.is_enabled, bool)
    assert held, "the labels are read"
    return form, name


def rename(page, unit, item, text):
    """The item renamed in its open editor."""
    form = names_row(page, unit, item).locator("form")
    form.locator("input").first.fill(text)
    form.locator(".actions button[type=submit]").click()


def stored(page, unit, item, want):
    held, last = settled(page, lambda: label_of(unit, item), lambda got: got == want)
    assert held, f"{want} stored, not {last}"


def test_names_renames_a_unit_and_its_items(page, case, unit_source, after_pages):
    after_pages(offer_languages(page, "de", "fr"))
    d = copy.deepcopy(UNIT_DESCRIPTION)
    value = "a/\u00fc"
    d["fields"] += [{"key": "prog", "type": "enum", "labels": {"en": "Programme"}, "options": [{"value": value, "labels": {"en": "Day"}}]},
                    {"key": "x", "type": "enum", "labels": {"en": "X"}, "options": [{"value": "y:z", "labels": {"en": "One"}}]},
                    {"key": "x:y", "type": "enum", "labels": {"en": "XY"}, "options": [{"value": "z", "labels": {"en": "Two"}}]}]
    unit = unit_source.put(description=d)
    shown(page)
    asked = []
    page.on("request", lambda r: asked.append(f"{r.method} {r.url}") if "/labels" in r.url else None)
    fold = open_names(page, unit)
    assert not asked, f"opening asks for no labels: {asked}"
    assert not unit_of(page, unit).is_visible(), "the names stand in place of the units"
    assert not fold.locator(".unit-names-row[data-item*='temperature']").count(), "no row for a parameter"
    assert not fold.locator(".unit-names-row[data-item^='option:']").count(), "a closed fold of options draws no row"
    for options in fold.locator(".unit-names-options > summary").all():
        options.click()
    assert not fold.locator(".unit-names-row[data-item^='option:x']").count(), "no row for options that read as one"

    _, name = edit(page, unit, "")
    assert len(asked) == 1, f"one read, for the row edited: {asked}"
    assert name.get_attribute("placeholder") == names_row(page, unit, "").locator(".unit-names-label").inner_text(), "with no label, what is shown"
    rename(page, unit, "", "Cellar boiler")
    stored(page, unit, None, {"default": "Cellar boiler"})
    says(page, names_row(page, unit, "").locator(".unit-names-label"), "Cellar boiler")

    day = "option:prog:" + base64.urlsafe_b64encode(value.encode()).decode().rstrip("=")
    for item, text in (("field:target", "Warm water"), ("action:boost", "Quick"), (day, "Daytime")):
        edit(page, unit, item)
        rename(page, unit, item, text)
        stored(page, unit, item, {"default": text})
        says(page, names_row(page, unit, item).locator(".unit-names-label"), text)

    # a translation, through the globe
    form = names_row(page, unit, "field:target").locator("form")
    form.locator(".name-globe").click()
    form.locator(".name-row[data-lang='fr'] input").fill("Eau chaude")
    form.locator(".actions button[type=submit]").click()
    stored(page, unit, "field:target", {"default": "Warm water", "fr": "Eau chaude"})

    # an emptied name takes the source's back
    rename(page, unit, "action:boost", "")
    stored(page, unit, "action:boost", {})
    says(page, names_row(page, unit, "action:boost").locator(".unit-names-label"), d["actions"][0]["labels"][case.lang])

    page.locator(f"{CARD} .unit-names-close").click()
    assert wait_until(page, "!!document.activeElement.closest('#units-slot .tile-head details.dots')", 5), "the focus back on the card's menu"
    says(page, unit_of(page, unit).locator(".group-title"), "Cellar boiler")
    says(page, field(page, unit, "target").locator("label"), "Warm water")

    offer_languages(page)
    open_names(page, unit)
    edit(page, unit, "")
    assert not page.locator(f"{CARD} .name-globe").count(), "no globe without a label language"
    page.keyboard.press("Escape")
    page.locator(f"{CARD} .unit-names").wait_for(state="detached")


@pytest.mark.cases("1100-en", "390-de")
def test_the_card_is_accessible(page, unit_source):
    d = copy.deepcopy(UNIT_DESCRIPTION)
    d["fields"].append({"key": "long", "type": "text", "writable": True, "labels": {"en": "x" * 256}})
    unit = unit_source.put(description=d)
    shown(page)

    def clean(what):
        for scheme in ("light", "dark"):
            page.emulate_media(color_scheme=scheme)
            found = axe_results(page, context="#units-slot").response["violations"]
            assert not found, f"{what}, {scheme}: {[(v['id'], [n['target'] for n in v['nodes']]) for v in found]}"
        assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth"), f"{what}: nothing scrolls sideways"

    clean("the card")
    page.locator(f"{CARD} > .tile-head details.dots > summary").focus()
    page.keyboard.press("Enter")
    page.locator(f"{CARD} .unit-names-open").focus()
    page.keyboard.press("Enter")
    page.locator(f"{CARD} .unit-names").wait_for()
    page.locator(f"{CARD} .unit-names-unit[data-unit='{unit}'] > summary").focus()
    page.keyboard.press("Space")
    names_row(page, unit, "field:long").locator(".unit-names-head button").focus()
    page.keyboard.press("Enter")
    names_row(page, unit, "field:long").locator("form input:not([disabled])").first.wait_for()
    page.keyboard.press("Tab")
    assert page.evaluate("!!document.activeElement.closest('.unit-names')"), "Tab goes on inside the names"
    clean("the names")


def typed_name(page, unit, text):
    """The unit's own name typed into Names and not saved."""
    open_names(page, unit)
    _, name = edit(page, unit, "")
    name.fill(text)
    assert wait_until(page, "MassimoParts.leaving.changes()", 5), "the form listed as changed"


@pytest.mark.cases("1100-en")
def test_a_removed_units_unsaved_name_asks_no_more(page, unit_source):
    first, second = own_id("unit"), own_id("unit")
    one, other = unit_source.put(first), None
    shown(page)
    other = unit_source.put(second)
    unit_of(page, other).wait_for()
    typed_name(page, one, "Never saved")
    unit_source.delete(first)
    page.locator(f"{CARD} .unit-names-unit[data-unit='{one}']").wait_for(state="detached")
    assert wait_until(page, "!MassimoParts.leaving.changes()", 5), "nothing of the removed unit asks at a leave"


@pytest.mark.cases("1100-en")
def test_an_unsaved_name_opens_from_another_page_and_from_an_apartment(page, case, after_pages, unit_source):
    unit = unit_source.put()
    _, uid, _ = apartment_with_rooms(case, after_pages, "hn")
    shown(page)
    typed_name(page, unit, "Kept")
    seen = []
    page.on("dialog", lambda d: (seen.append(d.type), d.dismiss()))
    name = names_row(page, unit, "").locator("form input").first
    focused = "!!document.activeElement.closest('#units-slot .unit-names-row form')"

    def open_from_the_dialog():
        n = len(seen)
        page.close(run_before_unload=True)
        dialog = page.locator(LEAVING_DIALOG)
        dialog.wait_for(state="visible")
        assert seen[n:] == ["beforeunload"]
        dialog.locator(".dialog-form").click()
        name.wait_for(state="visible")
        assert wait_until(page, focused, 5), "the focus in the form"
        held, last = settled(page, name.input_value, lambda got: got == "Kept")
        assert held, f"the draft as typed: {last!r}"

    show_view(page, "system")
    open_from_the_dialog()
    choose_apartment(page, uid)
    page.locator(CARD).wait_for(state="detached")
    open_from_the_dialog()


@pytest.mark.cases("1100-en")
def test_a_refused_action_keeps_what_was_typed(page, unit_source):
    unit = unit_source.put(description=action_description())
    shown(page)
    action = unit_of(page, unit).locator(".unit-action")
    button = action.get_by_role("button", name="Boost")

    def run():
        action.locator("form button[type=submit]").click()
        page.locator(".confirm-box .confirm-yes").click()

    button.click()
    action.get_by_label("Level").select_option(label="High")
    action.get_by_label("Minutes").fill("15")
    run()
    unit_source.confirm(unit_source.command(), ok=False, error="busy")
    says(page, action.locator(".unit-result"), f"{page_text(page, 'err.unit_refused')}: busy")
    button.click()
    assert (action.get_by_label("Level").input_value(), action.get_by_label("Minutes").input_value()) == ("hi", "15"), "as typed"
    run()
    unit_source.confirm(unit_source.command())
    says(page, action.locator(".unit-result"), page_text(page, "heatunit.done"))
    button.click()
    assert action.get_by_label("Minutes").input_value() == "", "empty once done"


@pytest.mark.cases("1100-en")
def test_names_leaves_a_typed_value_in_its_field(page, unit_source):
    unit = unit_source.put()
    shown(page)
    input_of(page, unit, "target").fill("50")
    input_of(page, unit, "note").fill("typed")
    open_names(page, unit)
    page.locator(f"{CARD} .unit-names-close").click()
    unit_of(page, unit).wait_for()
    assert (input_of(page, unit, "target").input_value(), input_of(page, unit, "note").input_value()) == ("50", "typed")


@pytest.mark.clock
@pytest.mark.cases("1100-en")
def test_a_refused_list_is_read_once_more_and_then_waits(page, watch, unit_source):
    asked, me = [], []
    watch.expected.append(("/api/v1/units", 403))

    def refuse(route):
        asked.append(1)
        route.fulfill(status=403, content_type="application/json", body='{"error": "not allowed", "code": "forbidden"}')

    safe_route(page, "**/api/v1/units", refuse)
    page.on("request", lambda r: me.append(1) if r.url.endswith("/api/v1/me") else None)
    unit_source.put()
    page.evaluate("syncUnits()")
    assert settled(page, lambda: len(me), lambda n: n >= 1)[0], "who is in is read again"
    for _ in range(3):
        page.evaluate("syncUnits()")
    assert (len(asked), len(me)) == (1, 1), f"no loop: {len(asked)} list reads, {len(me)} of who is in"
    page.clock.run_for(2500)
    assert settled(page, lambda: len(asked), lambda n: n == 2)[0], f"the next try by the backoff: {len(asked)}"
    for _ in range(3):
        page.evaluate("syncUnits()")
    assert (len(asked), len(me)) == (2, 1), f"who is in read once alone: {len(asked)}, {len(me)}"


@pytest.mark.cases("1100-en")
def test_a_unit_gone_before_the_stream_opens_and_a_resync(page, unit_source):
    key = own_id("unit")
    ghost = "00000000-0000-4000-8000-00000000dead"
    answers, renamed, asked = [], [], []

    def listed(route):
        body = route.fetch().json()
        if not answers:
            body = body + [dict(body[0], id=ghost)]
        elif renamed:
            body = [dict(u, label="Read again") for u in body]
        answers.append(len(body))
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    page.evaluate("""() => { const Base = window.EventSource; window.EventSource = class extends Base {
        constructor(url, o) { super(url, o); if (String(url).includes('units/events')) window.__unitsStream = this; } }; }""")
    page.on("request", lambda r: asked.append(r.url) if "units/events?" in r.url else None)
    unit = unit_source.put(key)
    safe_route(page, "**/api/v1/units", listed)
    shown(page)
    assert settled(page, lambda: len(answers), lambda n: n >= 2)[0], f"the list read again as the stream opens: {answers}"
    unit_of(page, ghost).wait_for(state="detached")

    unit_source.patch(key, {"note": "an id"})
    holds(page, input_of(page, unit, "note"), "an id")
    renamed.append(True)
    page.evaluate("window.__unitsStream.dispatchEvent(new MessageEvent('resync', {data: '{}'}))")
    says(page, unit_of(page, unit).locator(".group-title"), "Read again")
    n = len(asked)
    page.evaluate("MassimoParts.units.close(); syncUnits()")
    assert settled(page, lambda: len(asked), lambda got: got > n)[0]
    assert "last_event_id" not in asked[-1], f"nothing resumed after a resync: {asked[-1]}"


@pytest.mark.clock
@pytest.mark.cases("1100-en")
def test_following_a_command_stops(page, watch, unit_source):
    key = own_id("unit")
    unit = unit_source.put(key)
    shown(page)
    asked = []

    def answer(status):
        def handle(route):
            asked.append(status)
            watch.expected.append((route.request.url.rsplit("/", 1)[-1], status))
            route.fulfill(status=status, content_type="application/json", body='{"error": "no such command"}')
        safe_route(page, "**/api/v1/commands/*", handle)

    def send(f, text):
        input_of(page, unit, f).fill(text)
        save(page, unit, f).click()
        return unit_source.command()

    def ends(f, want, step):
        """The clock moved on by steps until the field's line says want."""
        for _ in range(12):
            page.clock.run_for(step)
            if settled(page, result(page, unit, f).inner_text, lambda got: got.strip() == want, 1)[0]:
                return
        says(page, result(page, unit, f), want)

    answer(404)
    command = send("target", "50")
    ends("target", "no such command", 1000)
    n = len(asked)
    page.clock.run_for(20000)
    assert len(asked) == n == 1, f"a 4xx ends it: {asked}"
    unit_source.confirm(command)

    page.unroute("**/api/v1/commands/*")
    answer(500)
    command = send("note", "lost")
    ends("note", page_text(page, "heatunit.unknownResult"), 20000)
    unit_source.confirm(command)

    # a value taken and never reported is held for 5 s alone
    page.unroute("**/api/v1/commands/*")
    unit_source.confirm(send("target", "55"))
    ends("target", page_text(page, "heatunit.done"), 1000)
    holds(page, input_of(page, unit, "target"), "55")
    page.clock.run_for(6000)
    holds(page, input_of(page, unit, "target"), "48")
