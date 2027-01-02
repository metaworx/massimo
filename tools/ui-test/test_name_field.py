# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The name fields' translations (AP Apartments v1.4, Block 6, D20-A): the
setting labels.languages as a row of System settings → Maintenance (a
checkbox per language, saved at once, given to the page as it is saved),
and the shared name field of a room, a device, an apartment and a role
with its globe button, "Translations: n of m", which shows one row per
listed language: hidden while the list is empty, opened and used by the
keyboard, a save writing the changed rows after the name, a row's delete
button asking with a warning under it, an emptied row refused. The
settings, the labels and the forms are the server's."""
import json

from conftest import CUBE, api_call
from helpers import (config_tab, first_thermostat_room, in_tile, named_buttons, offer_languages, safe_route, save_state, saved_line, scroll_width, sent_requests,
                     setting, settled, show_view, undo, wait_until)

KEY = "labels.languages"


def label_texts(page, n, m):
    """The globe's text for n of m."""
    return page.evaluate("([n, m]) => t('names.button', {n, m})", [n, m])


def test_the_languages_row_saves_and_tells_the_page(page, case):
    """The row lists the six languages, none chosen by default; a choice
    by the keyboard is saved at once with its line naming the languages,
    kept in the fixed order whichever was chosen first, and given to the
    page, whose name fields then offer them; taking one off saves the rest."""
    was = setting(KEY).get("value") or ""
    api_call("PUT", "api/v1/settings", {KEY: None})
    try:
        show_view(page, "maint")
        row = page.locator("#label-languages")
        row.wait_for(state="visible")
        boxes = row.locator("input[type=checkbox]")
        assert wait_until(page, "!document.querySelector('#label-languages input').disabled", 5), "read, so open"
        assert boxes.count() == 6, "the six languages"
        assert [boxes.nth(i).is_checked() for i in range(6)] == [False] * 6, "none by default"
        assert page.locator("#label-languages-text").inner_text() == page.evaluate("t('maint.languagesHint')"), "its hint"
        boxes.nth(3).focus()
        assert page.evaluate("document.activeElement.value") == "it", "the keyboard reaches the boxes"
        page.keyboard.press("Space")
        said = saved_line(page, page.evaluate("LANGUAGE_NAMES.it"))
        assert wait_until(page, "document.querySelector('#label-languages-msg').textContent === %s" % json.dumps(said), 5), "the line names it"
        assert setting(KEY).get("value") == "it", "stored"
        boxes.nth(0).focus()
        page.keyboard.press("Space")
        assert wait_until(page, "state.me.label_languages && state.me.label_languages.join() === 'de,it'", 5), "given to the page, in the fixed order"
        assert setting(KEY).get("value") == "de,it", "stored in the fixed order"
        boxes.nth(3).focus()
        page.keyboard.press("Space")
        assert wait_until(page, "state.me.label_languages && state.me.label_languages.join() === 'de'", 5), "one taken off"
        boxes.nth(0).focus()
        page.keyboard.press("Space")
        assert wait_until(page, "!state.me.label_languages", 5), "none again"
        assert (setting(KEY).get("value") or "") == "", "none stored"
        named_buttons(page, "System settings → Maintenance, label languages")
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        api_call("PUT", "api/v1/settings", {KEY: was.split(",") if was else None})
        show_view(page, "tiles")


def test_an_empty_list_draws_no_globe(page, case):
    """With no language listed a room's name field is the plain field:
    no globe and no row, and no label is read."""
    room = first_thermostat_room(page)
    tile = page.locator(in_tile(room))
    reads = sent_requests(page, "GET", "**/labels")
    config_tab(tile, "room")
    assert tile.locator("input[name=name]").count() == 1, "the name field"
    assert tile.locator(".name-globe").count() == 0 and tile.locator(".name-rows").count() == 0, "no globe, no rows"
    assert reads == [], "no label read"
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def test_a_room_name_field_with_translations(page, case, after_pages):
    """The globe says "Translations: 0 of 2" and shows two rows, de and en,
    when opened by the keyboard (the name's field, then the globe in the
    tab order); a text typed into a row is written by the form's Send, a
    PUT of that label alone (the name unchanged sends none), and the globe
    counts it; an emptied row is refused with its reason and Send stays off;
    Delete asks first, a warning under its button, Cancel keeps the label
    and Yes removes it; no `default` row."""
    room = first_thermostat_room(page)
    path = f"api/v1/cubes/{CUBE}/rooms/{room['id']}"
    for lang in ("de", "en"):
        undo(f"the {lang} label", lambda lang=lang: api_call("DELETE", f"{path}/labels/{lang}"))
        after_pages(lambda lang=lang: undo(f"the {lang} label", lambda: api_call("DELETE", f"{path}/labels/{lang}")))
    after_pages(offer_languages(page, "de", "en"))
    tile = page.locator(in_tile(room))
    form = config_tab(tile, "room")
    field = form.locator("input[name=name]")
    globe = form.locator(".name-globe")
    assert wait_until(page, "document.querySelector(%r).textContent.trim() === %s" % (in_tile(room, ".name-globe"), json.dumps(label_texts(page, 0, 2))), 5), "0 of 2"
    assert globe.get_attribute("aria-expanded") == "false" and form.locator(".name-rows").count() == 0, "closed"
    assert page.locator(in_tile(room, "input[name=name]")).input_value() == page.evaluate("state.rooms.find((r) => r.id === %d).stored_name" % room["id"]), "the name input holds the stored name"
    field.focus()
    page.keyboard.press("Tab")  # past the hint (not focusable) to the globe
    assert page.evaluate("document.activeElement.classList.contains('name-globe')"), "the globe follows the name in the tab order"
    page.keyboard.press("Enter")
    form.locator(".name-rows").wait_for(state="visible")
    assert globe.get_attribute("aria-expanded") == "true", "open"
    assert [r.get_attribute("data-lang") for r in form.locator(".name-row").all()] == ["de", "en"], "a row per listed language, none for default"
    assert form.locator("input[name=label-de]").is_enabled(), "the labels read, the rows open"
    assert form.locator("button.name-remove").count() == 0, "nothing to delete yet"
    submit = form.locator("button[type=submit]")
    assert submit.is_disabled(), "nothing to send"
    puts = sent_requests(page, "PUT", "**/api/v1/cubes/**")
    de = form.locator("input[name=label-de]")
    de.focus()
    page.keyboard.type("Küche")
    assert submit.is_enabled(), "a typed label can be sent"
    page.keyboard.press("Enter")
    assert wait_until(page, "document.querySelector(%r).textContent.trim() === %s" % (in_tile(room, ".name-globe"), json.dumps(label_texts(page, 1, 2))), 10), "1 of 2"
    assert api_call("GET", f"{path}/labels") == {"labels": {"de": "Küche"}}, "written, as a label of de alone"
    assert [r.url.split(f"/rooms/{room['id']}")[1] for r in puts] == ["/labels/de"], "the name was not sent again"
    assert submit.is_disabled(), "clean again"

    # an emptied row is refused, with its reason
    de.fill("")
    limit = form.locator("#%s-limit" % de.get_attribute("id"))
    assert limit.is_visible() and limit.inner_text() == page.evaluate("t('names.rowEmpty', {n: 64})"), "its reason"
    assert submit.is_disabled(), "Send stays off"
    de.fill("Küche")

    # Delete asks first
    form.locator("button.name-remove").click()
    box = page.locator(".confirm-box.confirm-warning")
    box.wait_for(state="visible")
    assert "Küche" in box.inner_text(), "the question names the label"
    box.locator(".confirm-no").click()
    box.wait_for(state="hidden")
    assert api_call("GET", f"{path}/labels")["labels"] == {"de": "Küche"}, "Cancel keeps it"
    form.locator("button.name-remove").click()
    page.locator(".confirm-box.confirm-warning .confirm-yes").click()
    assert wait_until(page, "document.querySelector(%r).textContent.trim() === %s" % (in_tile(room, ".name-globe"), json.dumps(label_texts(page, 0, 2))), 10), "0 of 2"
    assert api_call("GET", f"{path}/labels") == {"labels": {}}, "removed"
    assert form.locator("button.name-remove").count() == 0, "its delete button is gone"
    assert form.locator("input[name=label-de]").input_value() == "", "the row is empty"
    assert page.evaluate("document.activeElement.name") == "label-de", "the focus in the row's field"
    named_buttons(page, "a room's name field with translations")
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def test_an_apartment_name_field_saves_its_labels(page, case, after_pages):
    """The apartment's name field draws the globe; a label typed in its
    row is written by the form's Save, the label route alone sent where the
    name is unchanged, and the stored name stays."""
    after_pages(offer_languages(page, "fr"))
    key = f"nf{case.width}{case.lang}"
    undo(f"the apartment {key}", lambda: api_call("DELETE", "api/v1/apartments/" + key))
    made = api_call("POST", "api/v1/apartments", {"key": key, "name": "Casa"})
    after_pages(lambda: undo(f"the apartment {key}", lambda: api_call("DELETE", "api/v1/apartments/" + key)))
    show_view(page, "system")
    panel = page.locator(f".apartment-panel[data-key='{key}']")
    panel.wait_for()
    if not panel.evaluate("(d) => d.open"):
        panel.locator("> summary").click()
    form = panel.locator("form.apartment-form")
    form.locator(".name-globe").click()
    fr = form.locator("input[name=label-fr]")
    assert wait_until(page, "!document.querySelector(%s).disabled" % json.dumps(f".apartment-panel[data-key='{key}'] input[name=label-fr]"), 5), "the labels read"
    puts = sent_requests(page, "PUT", "**/api/v1/apartments/**")
    fr.fill("Maison")
    form.locator("button[type=submit]").click()
    assert wait_until(page, "document.querySelector(%s).textContent.trim() === %s" % (json.dumps(f".apartment-panel[data-key='{key}'] .name-globe"), json.dumps(label_texts(page, 1, 1))), 10), "1 of 1"
    assert api_call("GET", f"api/v1/apartments/{made['uid']}/labels")["labels"] == {"fr": "Maison"}, "the label written"
    assert api_call("GET", "api/v1/apartments/" + key)["stored_name"] == "Casa", "the name stays"
    assert [r.url.rsplit("/", 2)[-2:] for r in puts] == [["labels", "fr"]], "the label route alone"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    show_view(page, "tiles")


def test_a_role_name_field_and_the_owner_without_one(page, case, after_pages):
    """A created role's name field draws the globe and saves a label; the
    owner's name field, which cannot be changed, draws none."""
    after_pages(offer_languages(page, "it"))
    role = f"nf{case.width}{case.lang}"
    api_call("POST", "api/v1/roles", {"key": role, "capabilities": ["read"], "name": "Gast"})
    after_pages(lambda: undo(f"the role {role}", lambda: api_call("DELETE", "api/v1/roles/" + role)))
    show_view(page, "system")
    panel = page.locator(f".role-panel[data-key='{role}']")
    panel.wait_for()
    if not panel.evaluate("(d) => d.open"):
        panel.locator("> summary").click()
    panel.locator(".name-globe").click()
    it = panel.locator("input[name=label-it]")
    assert wait_until(page, "!document.querySelector(%s).disabled" % json.dumps(f".role-panel[data-key='{role}'] input[name=label-it]"), 5), "the labels read"
    it.fill("Ospite")
    panel.locator("form.role-form button[type=submit]").click()
    assert wait_until(page, "document.querySelector(%s).textContent.trim() === %s" % (json.dumps(f".role-panel[data-key='{role}'] .name-globe"), json.dumps(label_texts(page, 1, 1))), 10), "1 of 1"
    assert api_call("GET", f"api/v1/roles/{role}/labels")["labels"] == {"it": "Ospite"}, "the label written"
    owner = page.locator(".role-panel[data-key='owner']")
    if not owner.evaluate("(d) => d.open"):
        owner.locator("> summary").click()
    assert owner.locator("form.role-form input[name=name]").is_disabled() and owner.locator(".name-globe").count() == 0, "the owner's name has no translations"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    show_view(page, "tiles")


def test_a_device_name_field_holds_the_globe(page, case, after_pages):
    """A device's name field in the Devices tab draws the globe, its virtual
    wall thermostat none (its name is its room's); a label typed is written
    by the device's Send, the label route alone."""
    room = first_thermostat_room(page)
    dev = page.evaluate("""(id) => { const d = state.rooms.find((r) => r.id === id).devices.find((x) => !x.virtual); return { rf: d.rf_address, serial: d.serial }; }""", room["id"])
    path = f"api/v1/cubes/{CUBE}/devices/{dev['rf']}"
    undo("the device label", lambda: api_call("DELETE", f"{path}/labels/nl"))
    after_pages(lambda: undo("the device label", lambda: api_call("DELETE", f"{path}/labels/nl")))
    after_pages(offer_languages(page, "nl"))
    tile = page.locator(in_tile(room))
    config_tab(tile, "devices")
    form = tile.locator(f".config-body form.cfg-device").filter(has=page.locator(f"input[id$='-{dev['rf']}-name']"))
    field = form.locator(f"input[id$='-{dev['rf']}-name']").get_attribute("id")
    form.locator(".name-globe").click()
    nl = form.locator("input[name=label-nl]")
    assert wait_until(page, "!document.querySelector(%s).disabled" % json.dumps(f"#{field}-nl"), 5), "the labels read"
    puts = sent_requests(page, "PUT", "**/api/v1/cubes/**")
    nl.fill("Kachel")
    form.locator("button[type=submit]").click()
    assert wait_until(page, "document.querySelector(%s).textContent.trim() === %s" % (json.dumps(f"#{field}-globe"), json.dumps(label_texts(page, 1, 1))), 10), "1 of 1"
    assert api_call("GET", f"{path}/labels")["labels"] == {"nl": "Kachel"}, "the label written"
    assert [r.url.rsplit("/", 2)[-2:] for r in puts] == [["labels", "nl"]], "the label route alone"
    real = page.evaluate("(id) => state.rooms.find((r) => r.id === id).devices.filter((d) => !d.virtual).length", room["id"])
    assert tile.locator(".name-globe").count() == real, "a globe for each device but the virtual one"
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def room_with_rows(page, after_pages, *langs):
    """A room's Room tab with the languages listed and its rows open, the
    labels and the name put back once the pages are closed: the room, its
    API path, its form and its name as it was."""
    room = first_thermostat_room(page)
    path = f"api/v1/cubes/{CUBE}/rooms/{room['id']}"
    old = page.evaluate("(id) => state.rooms.find((r) => r.id === id).stored_name", room["id"])
    for lang in langs:
        undo(f"the {lang} label", lambda lang=lang: api_call("DELETE", f"{path}/labels/{lang}"))
        after_pages(lambda lang=lang: undo(f"the {lang} label", lambda: api_call("DELETE", f"{path}/labels/{lang}")))
    after_pages(lambda: undo("the room's name", lambda: api_call("PUT", path, {"name": old})))
    after_pages(offer_languages(page, *langs))
    form = config_tab(page.locator(in_tile(room)), "room")
    form.locator(".name-globe").click()
    assert wait_until(page, "!document.querySelector(%s).disabled" % json.dumps(in_tile(room, f"input[name=label-{langs[0]}]")), 5), "the labels read"
    return room, path, form, old


def test_a_label_refused_after_the_name(page, case, watch, after_pages):
    """One Send with a renamed room and two changed labels writes the name
    first and then the labels in the list's order; the second label's PUT
    refused (400, stubbed), the name stays saved, the result line says which
    language failed, its draft is kept and the form is marked failed."""
    watch.expected.append(("/labels/en", 400))  # the refusal is the test's
    room, path, form, old = room_with_rows(page, after_pages, "de", "en")
    new = old[:20] + " 3"
    puts = sent_requests(page, "PUT", "**/api/v1/cubes/**")
    safe_route(page, "**/labels/en", lambda r: r.fulfill(status=400, content_type="application/json", body=json.dumps({"error": "refused for the test"})))
    form.locator("input[name=name]").fill(new)
    form.locator("input[name=label-de]").fill("Küche")
    form.locator("input[name=label-en]").fill("Kitchen")
    form.locator("button[type=submit]").click()
    english = page.evaluate("LANGUAGE_NAMES.en")
    result = page.locator(in_tile(room, ".config-body > .tile-result"))
    assert wait_until(page, "document.querySelector(%s).textContent.includes(%s)" % (json.dumps(in_tile(room, ".config-body > .tile-result")), json.dumps(english)), 10), "the result names the language"
    tails = [r.url.split("/cubes/" + CUBE)[1] for r in puts]
    assert tails == [f"/rooms/{room['id']}", f"/rooms/{room['id']}/labels/de", f"/rooms/{room['id']}/labels/en"], f"the name first, then the labels in order: {tails}"
    assert page.evaluate("(id) => state.rooms.find((r) => r.id === id).stored_name", room["id"]) == new, "the name is saved"
    assert api_call("GET", f"{path}/labels") == {"labels": {"de": "Küche"}}, "the first label is written"
    assert form.locator("input[name=label-en]").input_value() == "Kitchen", "the refused draft is kept"
    ok, got = settled(page, lambda: save_state(form), lambda state: state[3] == "bad")
    assert ok, f"the form is marked failed: {got}"
    assert result.is_visible(), "the line stays"
    assert scroll_width(page) <= case.width, "no horizontal scroll"


def test_a_name_equal_to_the_label_is_sent(page, case, after_pages):
    """The stored name "Bad" with a label "Bathroom" for the reader: typing
    "Bathroom" in the form is a rename to it, not "unchanged" (the form
    compares with the stored name, not with the name the page shows)."""
    room, path, form, old = room_with_rows(page, after_pages, "de")
    label = "Label " + old[:20]
    api_call("PUT", f"{path}/labels/default", {"label": label})
    after_pages(lambda: undo("the default label", lambda: api_call("DELETE", f"{path}/labels/default")))
    form.locator("input[name=name]").fill(label)
    form.locator("button[type=submit]").click()
    assert wait_until(page, "state.rooms.find((r) => r.id === %d).stored_name === %s" % (room["id"], json.dumps(label)), 20), "sent as the new name"


def test_reset_and_cancel_drop_the_label_drafts(page, case, after_pages):
    """Reset and Cancel with a typed translation: the draft is gone, the
    row is empty again and nothing is sent."""
    room, path, form, old = room_with_rows(page, after_pages, "de")
    puts = sent_requests(page, "PUT", "**/api/v1/cubes/**")
    de = form.locator("input[name=label-de]")
    de.fill("Entwurf")
    assert form.locator("button[type=submit]").is_enabled(), "a change to send"
    form.locator("button.form-reset").click()
    assert wait_until(page, "document.querySelector(%s).value === ''" % json.dumps(in_tile(room, "input[name=label-de]")), 5), "Reset drops the draft"
    de.fill("Entwurf")
    form.locator("button.form-cancel").click()
    form = config_tab(page.locator(in_tile(room)), "room")
    if not form.locator(".name-rows").count():  # the rows stay open as they were left
        form.locator(".name-globe").click()
    assert wait_until(page, "document.querySelector(%s) && document.querySelector(%s).value === ''" % ((json.dumps(in_tile(room, "input[name=label-de]")),) * 2), 5), "Cancel dropped it too"
    assert puts == [] and api_call("GET", f"{path}/labels") == {"labels": {}}, "nothing sent"


def test_the_delete_question_by_keyboard(page, case, after_pages):
    """Enter on Delete asks, a warning under it; Escape closes the question,
    keeps the label and gives the focus back to Delete."""
    room = first_thermostat_room(page)
    path = f"api/v1/cubes/{CUBE}/rooms/{room['id']}"
    api_call("PUT", f"{path}/labels/de", {"label": "Küche"})
    after_pages(lambda: undo("the de label", lambda: api_call("DELETE", f"{path}/labels/de")))
    after_pages(offer_languages(page, "de"))
    form = config_tab(page.locator(in_tile(room)), "room")
    form.locator(".name-globe").click()
    remove = form.locator("button.name-remove")
    remove.wait_for(state="visible")
    remove.focus()
    page.keyboard.press("Enter")
    box = page.locator(".confirm-box.confirm-warning")
    box.wait_for(state="visible")
    page.keyboard.press("Escape")
    box.wait_for(state="hidden")
    assert page.evaluate("document.activeElement.classList.contains('name-remove')"), "the focus is back on Delete"
    assert api_call("GET", f"{path}/labels")["labels"] == {"de": "Küche"}, "the label stays"
