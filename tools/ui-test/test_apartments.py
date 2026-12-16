# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""System settings → Apartments (AP Apartments v1.4, Block 4, the page's
half): the card shown only to a holder of the capability apartments; an
apartment added, renamed and re-keyed, and removed after a warning
question under its ⋯; a room put in and taken out across two Cubes by the
room picker; a lost room said on the apartment's card until it is taken
out; the apartment's optional time zone (its own, else the server's, named
in the field's placeholder) and the warning where the zone in use does not
match the rules of its Cube; the stays of each user, with their local dates
as the server keeps them, no zone arithmetic in the page (the apartment's
zone named beside the fields, the times starting at 15:00 and 11:00; AP
Apartments v1.4, Block 4, D51-E), every stay part greyed with its reason and sending nothing while
the guard stands (AP Apartments, Q5-A: the server answers 501
scope_not_enforced to the three stay routes); and the rows' ⋯ menus read
top down. The lost room and the stays are the server's answers stubbed
(GET /api/v1/apartments and …/{id}), since the guard keeps the server from
making a stay and no restore is run here; the apartments, the rooms of the
set's own Cube and the changes of the first tests are the server's."""
import json

from conftest import CUBE, api_call
from helpers import (card_dots, choose_dots, named_buttons, page_text, reads_of, safe_route, scroll_width, sent_requests, show_view, stub_me, undo, wait_until)

SECOND = "KEQ0000200"
LOFT = "01a9a000-0000-7000-8000-0000000000f1"
STUB_UID = "01a9a000-0000-7000-8000-00000000a001"
LOST_ROOM = "01a9a000-0000-7000-8000-0000000000e1"
JSON = "application/json"


def key_of(case, tail=""):
    """An apartment key of this case's own: the cases of a file share one server."""
    return f"t{case.width}{case.lang}{tail}"


def panel_of(page, key):
    """An apartment's panel, by its key."""
    return page.locator(f".apartment-panel[data-key='{key}']")


def open_panel(panel):
    """The panel open by its own head, as a user does."""
    if not panel.evaluate("(d) => d.open"):
        panel.locator("> summary").click()
    return panel


def make_apartment(case, after_pages, tail="", name="Casa"):
    """An apartment made by the API, removed once the test's pages are closed (a read the page has under way meets no 404); its key and uid."""
    key = key_of(case, tail)
    undo(f"the apartment {key}", lambda: api_call("DELETE", "api/v1/apartments/" + key))
    made = api_call("POST", "api/v1/apartments", {"key": key, "name": name})
    after_pages(lambda: undo(f"the apartment {key}", lambda: api_call("DELETE", "api/v1/apartments/" + key)))
    return key, made["uid"]


def test_the_card_is_for_a_holder_of_apartments(page, case):
    """The owner sees Apartments between Integrations and Roles; a user
    with the capability alone sees it, and sees System settings for it;
    one without it does not (the page signed in with the capabilities, the
    server's answer to /me stubbed). The owner holds the capability by
    default and any role given it does; no role is seeded with it."""
    show_view(page, "system")
    card = page.locator("#sys-apartments")
    card.wait_for(state="visible")
    ids = page.evaluate("[...document.querySelectorAll('#system .section-card')].map((c) => c.id)")
    assert ids.index("sys-apartments") == ids.index("sys-integrations") + 1, f"after Integrations: {ids}"
    title = page.locator("#sys-apartments .section-title")
    assert title.inner_text() == page_text(page, "apartments.title"), "titled"
    try:
        stub_me(page, ["read", "apartments"])
        assert wait_until(page, "!document.body.classList.contains('no-apartments') && document.body.classList.contains('no-users')", 5), "apartments alone"
        assert card.is_visible() and page.locator("#sys-users").is_hidden(), "its card, and not the others"
        page.unroute("**/api/v1/me")
        stub_me(page, ["read", "users", "integrations"])
        assert wait_until(page, "document.body.classList.contains('no-apartments')", 5), "without the capability"
        assert card.is_hidden(), "no card"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    show_view(page, "tiles")


def test_add_rename_rekey_and_remove(page, case, watch, after_pages):
    """Add an apartment… in the card's ⋯ opens the form with the focus in
    its key; Create adds the apartment, its panel counting no room and no
    stay; a key taken says so; the form's Save renames it and gives it
    another key; Remove in ⋯ asks first, a warning under ⋯ whose text names
    the apartment, Cancel keeps it and Yes removes it."""
    key = key_of(case)
    watch.expected.append(("/api/v1/apartments", 409))  # the taken key is the test's
    undo(f"the apartment {key}", lambda: api_call("DELETE", "api/v1/apartments/" + key))
    after_pages(lambda: undo(f"the apartment {key}", lambda: api_call("DELETE", "api/v1/apartments/" + key)))
    after_pages(lambda: undo(f"the apartment {key}x", lambda: api_call("DELETE", "api/v1/apartments/" + key + "x")))
    show_view(page, "system")
    card_dots(page, "sys-apartments", "#apartment-add")
    form = page.locator("#apartment-new form")
    form.locator("[name=key]").wait_for(state="visible")
    assert page.evaluate("document.activeElement.name") == "key", "the focus in the key"
    form.locator("[name=key]").fill(key.upper())
    form.locator("[name=name]").fill("Casa")
    form.locator("button[type=submit]").click()
    panel = panel_of(page, key)
    panel.wait_for()
    assert wait_until(page, "!document.querySelector('#apartment-new form')", 5), "the form closed"
    made = api_call("GET", "api/v1/apartments/" + key)
    assert made["name"] == "Casa" and made["rooms"] == [] and made["stays"] == [], f"made, the key lower case: {made}"
    assert panel.locator("> summary .panel-name").inner_text() == "Casa" and panel.locator("> summary .mono").inner_text() == key, "its name and its key"
    assert page.locator("#sys-apartments .section-badges").inner_text().strip(), "the card counts the apartments"

    card_dots(page, "sys-apartments", "#apartment-add")
    form.locator("[name=key]").fill(key)
    form.locator("button[type=submit]").click()
    taken = page.evaluate("([k, a]) => t(k, a)", ["err.apartment_key_taken", {"key": key}])  # page_text takes no argument named key
    assert wait_until(page, f"document.querySelector('#apartments-msg').textContent.includes({json.dumps(taken)})", 5), "the key taken, said in the page's language"
    form.locator(".form-cancel").click()

    open_panel(panel)
    saved = panel.locator(".apartment-form")
    saved.locator("[name=name]").fill("Casa Nuova")
    saved.locator("button[type=submit]").click()
    assert wait_until(page, "document.querySelector('.apartment-panel[data-key=\"%s\"] > summary .panel-name').textContent === 'Casa Nuova'" % key, 5), "renamed"
    assert api_call("GET", "api/v1/apartments/" + key)["name"] == "Casa Nuova", "at the server"
    saved.locator("[name=key]").fill(key + "x")
    saved.locator("button[type=submit]").click()
    panel = panel_of(page, key + "x")
    panel.wait_for()
    assert api_call("GET", "api/v1/apartments/" + key + "x")["uid"] == made["uid"], "the same apartment under another key"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    named_buttons(page, "System settings → Apartments")

    menu = panel.locator("> summary details.dots")
    choose_dots(panel, ".remove-apartment", own=True)
    box = page.locator(".confirm-box.confirm-warning")
    box.wait_for(state="visible")
    assert box.locator(".confirm-text").inner_text() == page_text(page, "apartments.removeConfirm", name="Casa Nuova"), "the question says what goes"
    below = page.evaluate("([b, m]) => document.querySelector(b).getBoundingClientRect().top >= document.querySelector(m).getBoundingClientRect().bottom - 1",
                          [".confirm-box.confirm-warning", f".apartment-panel[data-key='{key}x'] > summary details.dots > summary"])
    assert below, "under its ⋯"
    assert menu.count() == 1, "one menu"
    box.locator(".confirm-no").click()
    assert api_call("GET", "api/v1/apartments/" + key + "x"), "Cancel keeps it"
    choose_dots(panel, ".remove-apartment", own=True)
    page.locator(".confirm-box.confirm-warning .confirm-yes").click()
    assert wait_until(page, f"!document.querySelector(\".apartment-panel[data-key='{key}x']\")", 5), "the panel gone"
    gone = [a["key"] for a in api_call("GET", "api/v1/apartments")]
    assert key + "x" not in gone, f"removed at the server: {gone}"
    show_view(page, "tiles")


def test_a_room_across_two_cubes(page, case, after_pages):
    """The room picker lists the rooms of every Cube, each Cube a group
    under its name, those the apartment holds left out; a room of the
    set's Cube is put in at once and shown with its Cube's name, and taken
    out by ⋯; a room of a second Cube (whose rooms and whose answer to the
    put are stubbed: it is no Cube that is reached) sends the put of its uid."""
    key, uid = make_apartment(case, after_pages)
    after_pages(lambda: undo(f"the Cube {SECOND}", lambda: api_call("DELETE", "api/v1/cubes/" + SECOND)))
    api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
    rooms = [r for r in api_call("GET", f"api/v1/cubes/{CUBE}/rooms") if r.get("room_uid")]
    assert rooms, "the set's Cube has rooms the server knows"
    real = rooms[0]
    cube_name = next(c["name"] for c in api_call("GET", "api/v1/cubes") if c["serial"] == CUBE)
    safe_route(page, f"**/api/v1/cubes/{SECOND}/rooms", lambda r: r.fulfill(status=200, content_type=JSON, body=json.dumps(
        [{"id": 1, "name": "Loft", "room_uid": LOFT, "ready": False}])))
    sent = []

    def put(route):
        if route.request.url.endswith("/rooms/" + LOFT):
            sent.append((route.request.method, route.request.url.split("/api/v1/")[1]))
            route.fulfill(status=200, content_type=JSON, body="{}")
        else:
            route.fallback()
    safe_route(page, "**/api/v1/apartments/*/rooms/*", put)
    page.evaluate("loadCubes()")
    show_view(page, "system")
    panel = open_panel(panel_of(page, key))
    picker = panel.locator(f"#apartment-room-add-{uid}")
    picker.wait_for()
    assert wait_until(page, f"document.querySelectorAll('#apartment-room-add-{uid} .menu-items .menu-group').length === 2", 5), "two Cubes read"
    picker.locator("> summary").click()
    groups = picker.locator(".menu-group").all_inner_texts()
    assert groups == [cube_name, "Second"], f"a group per Cube, by its name: {groups}"
    assert picker.locator(f".menu-items button[data-value='{LOFT}']").inner_text().startswith("Loft"), "the second Cube's room"
    picker.locator(f".menu-items button[data-value='{real['room_uid']}']").click()
    row = panel.locator(f".apartment-room[data-uid='{real['room_uid']}']")
    row.wait_for()
    assert row.locator(".apartment-room-name").inner_text() == real["name"], "the room, by its name"
    assert row.locator(".list-row-sub").inner_text() == cube_name, "under it, its Cube"
    held = api_call("GET", "api/v1/apartments/" + key)["rooms"]
    assert [r["room_uid"] for r in held] == [real["room_uid"]], f"in it at the server: {held}"
    assert picker.locator(f".menu-items button[data-value='{real['room_uid']}']").count() == 0, "the room is no longer offered"
    assert scroll_width(page) <= case.width, "no horizontal scroll"

    picker.locator("> summary").click()
    with page.expect_request(lambda r: r.method == "PUT" and r.url.endswith(f"/rooms/{LOFT}")):
        picker.locator(f".menu-items button[data-value='{LOFT}']").click()
    assert [m for m, _ in sent] == ["PUT"] and sent[0][1].endswith(f"/rooms/{LOFT}"), f"the second Cube's room sent by its uid: {sent}"

    choose_dots(row, ".take-room-out")
    assert wait_until(page, f"!document.querySelector(\".apartment-room[data-uid='{real['room_uid']}']\")", 5), "taken out"
    assert api_call("GET", "api/v1/apartments/" + key)["rooms"] == [], "at the server"
    assert panel.locator(".apartment-rooms-none").is_visible(), "no room, said"
    show_view(page, "tiles")


def test_a_found_cube_is_left_out_and_its_rooms_are_not_read(page, case):
    """A Cube that is only found on the LAN, not added (GET /api/v1/cubes
    lists it with configured false), has no runtime: its rooms are not
    asked, which the server would answer 404 cube_unknown, and it is not
    in the room picker. The list is the server's with one found Cube
    added."""
    found = "KEQ0000999"

    def cubes(route):
        listed = route.fetch().json()
        route.fulfill(status=200, content_type=JSON, body=json.dumps(listed + [{"serial": found, "address": "127.0.0.1:9", "configured": False}]))
    safe_route(page, "**/api/v1/cubes", cubes)
    asked = sent_requests(page, "GET", "**/api/v1/cubes/*/rooms")
    try:
        with page.expect_request(lambda r: r.method == "GET" and r.url.endswith(f"/api/v1/cubes/{CUBE}/rooms")):
            show_view(page, "system")
        page.wait_for_load_state("networkidle")
        assert [r.url for r in asked if f"/cubes/{found}/" in r.url] == [], "the found Cube's rooms are not asked"
    finally:
        page.unroute("**/api/v1/cubes")
        show_view(page, "tiles")


def test_a_role_without_read_sees_names_and_zone_and_cannot_pick_a_room(page, case, after_pages):
    """The capability apartments alone, without read: the apartment's rooms
    are named and the zone is named, from the apartments' own answers, the
    page asks neither the Cubes nor the system, and the room picker is
    greyed with its reason in a tip."""
    key, uid = make_apartment(case, after_pages)
    real = next(r for r in api_call("GET", f"api/v1/cubes/{CUBE}/rooms") if r.get("room_uid"))
    api_call("PUT", f"api/v1/apartments/{key}/rooms/{real['room_uid']}")
    zone = api_call("GET", "api/v1/apartments/" + key)["time_zone"]
    assert zone, "the answer names the zone in use"
    show_view(page, "system")
    try:
        stub_me(page, ["apartments"])
        assert wait_until(page, "!document.body.classList.contains('no-apartments')", 5), "the card for apartments alone"
        show_view(page, "tiles")
        asked = [sent_requests(page, "GET", pattern) for pattern in ("**/api/v1/cubes**", "**/api/v1/system**")]
        show_view(page, "system")
        panel = open_panel(panel_of(page, key))
        row = panel.locator(f".apartment-room[data-uid='{real['room_uid']}']")
        row.wait_for()
        assert row.locator(".apartment-room-name").inner_text() == real["name"], "the room named from the apartment's answer"
        assert wait_until(page, f"document.querySelector('.stay-zone-name').textContent === {json.dumps(page_text(page, 'apartments.stayZone', zone=zone))}", 5), \
            f"the zone named from the apartment's answer: {zone!r}"
        grey = panel.locator(".apartment-room-add-grey button")
        assert grey.get_attribute("aria-disabled") == "true", "the room picker greyed"
        assert panel.locator(f"#apartment-room-add-{uid}").count() == 0, "no picker"
        grey.click(force=True)
        panel.locator(".apartment-room-add-grey .tip-text").wait_for(state="visible")
        assert panel.locator(".apartment-room-add-grey .tip-text").inner_text() == page_text(page, "apartments.roomNeedsRead"), "its reason"
        assert [r.url for sent in asked for r in sent] == [], "neither the Cubes nor the system was asked"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    show_view(page, "tiles")


# The stubbed apartment: a lost room, and a user's three stays, one of each state.
STAY = {"apartment": "stub", "apartment_uid": STUB_UID, "user_uid": "01a9a000-0000-7000-8000-0000000000b1", "user": "guest1", "user_lost": False,
        "created_at": "2026-12-01T10:00:00Z"}
STAYS = [
    dict(STAY, id="01a9a000-0000-7000-8000-0000000000c1", starts_local="2026-01-02T15:00", ends_local="2026-01-05T11:00", state="past"),
    dict(STAY, id="01a9a000-0000-7000-8000-0000000000c2", starts_local="2026-12-14T15:00", ends_local="2036-12-31T11:00", state="current"),
    dict(STAY, id="01a9a000-0000-7000-8000-0000000000c3", starts_local="2036-12-31T15:00", ends_local="2037-01-05T11:00", state="coming"),
]
STUB = {"uid": STUB_UID, "key": "stub", "name": "Stub apartment", "rooms": [{"room_uid": LOST_ROOM, "name": "", "lost": True, "created_at": "2026-12-01T10:00:00Z"}],
        "rooms_lost": 1, "current_stays": 1, "coming_stays": 1, "created_at": "2026-12-01T10:00:00Z", "updated_at": "2026-12-01T10:00:00Z",
        "time_zone": "Europe/Zurich", "time_zone_source": "server"}


def stub_apartment(page, **extra):
    """The list answered with the stubbed apartment (carrying its zone in use and its source, as the real answers do; extra adds fields
    such as time_zone_mismatch), its own read with its stays, and a delete of its lost room (the server does not know it). Returns a
    function that lists the requests that change anything and go to the apartments, as (method, path) pairs, from now on."""
    stub = dict(STUB, **extra)
    writes = [sent_requests(page, m, "**/api/v1/apartments**") for m in ("POST", "PUT", "DELETE")]
    reads_of(page).change("**/api/v1/apartments", lambda body: [stub])
    safe_route(page, f"**/api/v1/apartments/{STUB_UID}", lambda r: r.fulfill(status=200, content_type=JSON, body=json.dumps(dict(stub, stays=STAYS)))
               if r.request.method == "GET" else r.fallback())
    safe_route(page, f"**/api/v1/apartments/{STUB_UID}/rooms/{LOST_ROOM}", lambda r: r.fulfill(status=200, content_type=JSON, body="{}"))
    return lambda: [(r.method, r.url.split("/api/v1/")[1]) for sent in writes for r in sent]


def test_a_lost_room_says_so_until_it_is_taken_out(page, case):
    """An apartment with a room that no live room answers to says so on its
    card, in its head and in its body, and lists the room as lost, with
    what is left to do, taking it out of the apartment (the delete of its
    uid is sent)."""
    sent = stub_apartment(page)
    show_view(page, "system")
    panel = panel_of(page, "stub")
    panel.wait_for()
    badge = panel.locator("> summary .flag.warn")
    assert badge.inner_text() == page.evaluate("tn('apartments.lost', 1)"), "the lost room said in the card's head, the panel closed"
    open_panel(panel)
    note = panel.locator(".apartment-lost")
    assert note.inner_text() == page_text(page, "apartments.lostNotice"), "and in its body"
    row = panel.locator(".apartment-room[data-lost='true']")
    assert row.locator(".flag.warn").inner_text() == page_text(page, "apartments.roomLost"), "the room marked"
    assert row.locator(".list-row-sub").inner_text() == page_text(page, "apartments.roomLostSub"), "and what is left"
    with page.expect_request(lambda r: r.method == "DELETE" and r.url.endswith(f"/rooms/{LOST_ROOM}")):
        choose_dots(row, ".take-room-out")
    got = sent()
    assert [m for m, _ in got] == ["DELETE"] and got[0][1].endswith(f"/rooms/{LOST_ROOM}"), f"taking it out sends the delete of its uid: {got}"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    show_view(page, "tiles")


def test_the_stay_parts_are_greyed_and_send_nothing(page, case):
    """While the guard stands the stays are listed, each user's, with their
    state and dates, and every part that would send one is shown and greyed
    with its reason: the form's fields off, with the times at 15:00 and
    11:00 and the apartment's zone named under them, Add stay and each row's
    ⋯ items greyed, a click on one showing the reason in a tip and asking
    nothing; no request that changes anything is sent. The rows read top
    down, ⋯ at the end of the first line and the dates under it; ⋯ holds,
    top down, Change dates… then End now (a current stay), Change dates…
    then Remove (a coming one) and Remove from the list (a past one)."""
    sent = stub_apartment(page)
    zone = STUB["time_zone"]
    show_view(page, "system")
    panel = open_panel(panel_of(page, "stub"))
    reason = page_text(page, "apartments.staysGuard")
    assert panel.locator(".apartment-stays-guard").inner_text() == reason, "the reason said above the stays"
    group = panel.locator(".apartment-stay-group[data-user='guest1']")
    group.wait_for()
    states = group.locator(".apartment-stay .flag").all_inner_texts()
    assert states == [page_text(page, "apartments.state." + s) for s in ("past", "current", "coming")], f"the states, by their start: {states}"
    shown = group.locator(".apartment-stay-dates").all_inner_texts()
    assert shown == [page_text(page, "apartments.stayRange", **{"from": f, "to": u}) for f, u in (
        ("2026-01-02 15:00", "2026-01-05 11:00"), ("2026-12-14 15:00", "2036-12-31 11:00"), ("2036-12-31 15:00", "2037-01-05 11:00"))], \
        f"the local dates as the server keeps them, no zone arithmetic: {shown}"

    form = panel.locator(".apartment-stay-form")
    for sel in ("input[name=stay-user]", f"input[name='stay-from-{STUB_UID}-date']", f"input[name='stay-from-{STUB_UID}-time']",
                f"input[name='stay-to-{STUB_UID}-date']", f"input[name='stay-to-{STUB_UID}-time']"):
        assert form.locator(sel).is_disabled(), f"{sel} is off"
    assert form.locator(f"input[name='stay-from-{STUB_UID}-time']").input_value() == "15:00", "the start's time at 15:00"
    assert form.locator(f"input[name='stay-to-{STUB_UID}-time']").input_value() == "11:00", "the end's time at 11:00"
    assert form.locator("input[type=date]").evaluate_all("(l) => l.map((i) => i.value)") == ["", ""], "no date"
    assert wait_until(page, f"document.querySelector('.stay-zone-name').textContent === {json.dumps(page_text(page, 'apartments.stayZone', zone=zone))}", 5), \
        f"the apartment's zone named beside the fields: {zone!r}"
    assert panel.locator(".stay-zone-name").is_visible(), "shown"
    add = form.locator("button.add-stay")
    assert add.get_attribute("aria-disabled") == "true", "Add stay greyed"
    add.click(force=True)  # aria-disabled: Playwright would wait for it to be enabled
    form.locator(".tip-text").wait_for(state="visible")
    assert form.locator(".tip-text").inner_text() == reason, "its reason in a tip"

    # the rows read top down, ⋯ the last item of the first line
    row = group.locator(".apartment-stay.stay-current")
    got = row.evaluate("""(r) => { const q = (s) => r.querySelector(s).getBoundingClientRect();
        const t = q('.apartment-stay-user'), d = q('details.dots > summary'), s = q('.apartment-stay-dates');
        return { dotsRight: d.right, rowRight: r.getBoundingClientRect().right, dotsTop: d.top, titleTop: t.top, subTop: s.top, titleBottom: t.bottom, dotsBottom: d.bottom }; }""")
    assert got["dotsRight"] >= got["rowRight"] - 12, f"⋯ at the row's right end: {got}"
    assert got["subTop"] >= max(got["titleBottom"], got["dotsBottom"]) - 2, f"the dates under the first line: {got}"
    for state, items in (("current", ["change-stay", "end-stay"]), ("coming", ["change-stay", "remove-stay"]), ("past", ["purge-stay"])):
        r = group.locator(f".apartment-stay.stay-{state}")
        r.locator("details.dots > summary").click()
        classes = r.locator(".menu-items button").evaluate_all("(l) => l.map((b) => b.className.split(' ')[0])")
        assert classes == items, f"{state}: ⋯ read top down: {classes}"
        assert all(a == "true" for a in r.locator(".menu-items button").evaluate_all("(l) => l.map((b) => b.getAttribute('aria-disabled'))")), f"{state}: every item greyed"
        r.locator(".menu-items button").last.click(force=True)  # aria-disabled
        r.locator(".tip-text").wait_for(state="visible")
        assert r.locator(".tip-text").inner_text() == reason, f"{state}: the reason in a tip"
        assert page.locator(".confirm-box").count() == 0, f"{state}: it asks nothing"
        for _ in range(2):  # the tip, then the menu
            page.keyboard.press("Escape")
        assert wait_until(page, "document.querySelectorAll('details.menu[open]').length === 0", 5), f"{state}: the menu closed"
    # the apartment's own ⋯
    choose_dots(panel, ".remove-apartment", own=True)
    page.locator(".confirm-box.confirm-warning .confirm-no").click()
    named_buttons(page, "System settings → Apartments, the stays")
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    assert sent() == [], f"nothing that changes anything was sent: {sent()}"
    show_view(page, "tiles")


def test_the_apartment_form_has_an_optional_zone(page, case, watch, after_pages):
    """The apartment form's Time zone is optional: empty, the server's zone
    is the placeholder and the hint says whose it is; a zone typed is saved
    as time_zone and the answer says it is the apartment's own
    (time_zone_source); a name that does not load is refused in the page's
    language; emptied, the apartment goes back to the server's zone. The
    list offers the zone names the browser knows."""
    key, uid = make_apartment(case, after_pages)
    watch.expected.append(("/api/v1/apartments/" + uid, 400))  # the unknown zone is the test's
    served = api_call("GET", "api/v1/apartments/" + key)
    assert served["time_zone_source"] == "server" and served["time_zone"], f"the server's zone at first: {served}"
    show_view(page, "system")
    panel = open_panel(panel_of(page, key))
    field = panel.locator(f"#apartment-zone-{uid}")
    field.wait_for()
    assert field.input_value() == "" and field.get_attribute("placeholder") == served["time_zone"], "empty, the server's zone shown"
    assert page.evaluate(f"document.querySelector('#apartment-zone-{uid}').list.options.length") > 50, "the zone names the browser knows are offered"
    field.fill("Asia/Tokyo")
    panel.locator(".apartment-form button[type=submit]").click()
    saved = page_text(page, "apartments.saved", name="Casa")
    assert wait_until(page, f"document.querySelector('#apartments-msg').textContent.includes({json.dumps(saved)})", 5), "saved"
    own = api_call("GET", "api/v1/apartments/" + key)
    assert (own["time_zone"], own["time_zone_source"]) == ("Asia/Tokyo", "apartment"), f"its own zone at the server: {own}"
    assert panel.locator(f"#apartment-zone-{uid}").input_value() == "Asia/Tokyo", "kept in the field"
    assert panel.locator(".apartment-stay-form .stay-zone-name").inner_text() == page_text(page, "apartments.stayZone", zone="Asia/Tokyo"), "the stay form names it"

    field.fill("Mars/Olympus")
    panel.locator(".apartment-form button[type=submit]").click()
    bad = page.evaluate("([k, a]) => t(k, a)", ["err.apartment_zone_bad", {"zone": "Mars/Olympus"}])
    assert wait_until(page, f"document.querySelector('#apartments-msg').textContent.includes({json.dumps(bad)})", 5), "an unknown zone said in the page's language"
    assert api_call("GET", "api/v1/apartments/" + key)["time_zone"] == "Asia/Tokyo", "unchanged at the server"

    field.fill("")
    panel.locator(".apartment-form button[type=submit]").click()
    assert wait_until(page, f"document.querySelector('#apartment-zone-{uid}').placeholder === {json.dumps(served['time_zone'])}", 5), "back to the server's zone"
    back = api_call("GET", "api/v1/apartments/" + key)
    assert (back["time_zone"], back["time_zone_source"]) == (served["time_zone"], "server"), f"the server's zone again: {back}"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    show_view(page, "tiles")


def test_a_zone_that_disagrees_with_the_cube_is_warned_of(page, case):
    """Where the apartment's answer carries time_zone_mismatch the panel
    shows a warning under the form naming the zone, the Cube (its serial
    where the Cubes are not named) and its rule names; without the field,
    none."""
    stub_apartment(page, time_zone="Asia/Tokyo", time_zone_source="apartment", time_zone_mismatch={"cube": CUBE, "rules": "CET/CEST"})
    show_view(page, "system")
    panel = open_panel(panel_of(page, "stub"))
    note = panel.locator(".apartment-zone-mismatch")
    note.wait_for()
    cube_name = api_call("GET", f"api/v1/cubes/{CUBE}").get("name") or CUBE
    assert note.inner_text() == page_text(page, "apartments.zoneMismatch", zone="Asia/Tokyo", cube=cube_name, rules="CET/CEST"), "the warning names the zone, the Cube and its rules"
    assert note.get_attribute("role") == "note", "a note"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    show_view(page, "tiles")
    stub_apartment(page)
    show_view(page, "system")
    open_panel(panel_of(page, "stub")).wait_for()
    assert wait_until(page, "document.querySelectorAll('.apartment-zone-mismatch').length === 0", 5), "no warning where the zones agree"
    show_view(page, "tiles")
