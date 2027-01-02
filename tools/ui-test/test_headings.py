# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The levels of the headers (AP UiCleanup, Block 8; D70-A; docs/ui-internals.md,
"Headers and their levels"): a page's title is an h2, a card's (a section
card's, a tile's) an h3, a group's (shared/grouptitle.tsx) an h4 and a
caption (shared/caption.tsx, and the plain scripts' .caption) an h4, or
an h5 inside a group; in a room's tile, headed by an h4, a group's and a
caption's title are each a level lower. On every page, in the states that show each kind, no
level is skipped (a level falls by any steps and rises by one), every
title is the element of its level and none is of no level of the model,
with axe's own rule of the order beside it (heading-order); the groups and
the captions each have one look wherever they stand; and a caption in a box
that keeps its own title, the help of the messages, takes the caption's
look. The app's page, the connect page, which the app bundles, is a page of
its own (docs/app.md), walked with the fake bridge as
test_connect.py does. The first owner's card and a Cube in error are walked
too, and in one case every heading of the main area's states, of those two
among them, is checked to fit at 390 px in German, French and Polish (AP
TestLeftovers, Block 5)."""
import json

import pytest

from conftest import URL
from helpers import (CUBES, OPEN_SERVER, VIEW_BUTTON, axe_results, choose_dots, config_tab, frames, heading_levels, open_system_panel, own_page, owner_card,
                     safe_route, show_card, show_view, stub_integrations, update_json, wait_until)

# axe's rule of the headings' order, run alone: it reads the same walk as heading_levels.
ORDER = {"runOnly": {"type": "rule", "values": ["heading-order"]}}

# What the page's style gives each kind of title that has one look: the font size (1 rem is 16 px, a caption's 0.9 rem is 14.4 px), the weight and,
# for a caption, the width of the line above it (none); a group's line is the box's own where it is the box's first title.
GROUP, CAPTION = ("16px", "600"), ("14.4px", "600", "0px")

# The headings that show a name, which style.css cuts with an ellipsis by design (names are data, not translations), and those that only a
# screen reader meets, the page's title among them where the page bar shows the settings pages in its place (style.css).
APART = "#rooms .card-title, #rooms .room-name, #rooms .line-name, .house-name, .panel-name, .visually-hidden, .page-bar.has-switch:not(.single-page) > h2"

# Every heading shown, but those of APART and those that hold one of its names: where it starts and ends beside the window's width, and its
# widths where it, or a part of it that cuts with an ellipsis, does not hold its text.
FITS = """(apart) => [...document.querySelectorAll('h1, h2, h3, h4, h5, h6')]
  .filter((h) => h.checkVisibility({ visibilityProperty: true, contentVisibilityAuto: true }) && !h.closest('[hidden], .hidden')
    && !h.closest(apart) && !h.querySelector('.house-name, .panel-name'))
  .map((h) => {
    const r = h.getBoundingClientRect();
    const cut = [h, ...h.querySelectorAll('*')].filter((e) => e === h || getComputedStyle(e).textOverflow === 'ellipsis')
      .find((e) => e.clientWidth > 0 && e.scrollWidth > e.clientWidth);
    return { text: h.textContent.trim(), left: r.left, right: r.right, width: document.documentElement.clientWidth,
             cut: cut ? [cut.scrollWidth, cut.clientWidth] : null };
  })"""

# A Cube not connected, its link stale, a thermostat with a transmit error and a proxy that does not listen.
IN_ERROR = {"connected": False, "link": {"state": "stale", "since": "2026-11-13T21:41:24+01:00"},
            "problems": [{"rf_address": "0a0101", "type": "radiator_thermostat", "name": "Radiator", "room": "Kitchen", "serial": "MEQ0000101",
                          "reported": True, "state": {"error": True, "battery_low": False, "link_error": False}}],
            "proxy_failing": [{"addr": "0.0.0.0:62910", "error": "in use"}]}


class Walk:
    """The headings of the states a test opens, each looked at once."""

    def __init__(self, page):
        self.page = page
        self.seen, self.wrong = [], []

    def look(self, where):
        """Every heading shown now: no level wrong or skipped by heading_levels, none by axe's heading-order."""
        got, bad = heading_levels(self.page, where)
        self.seen.extend(got)
        self.wrong.extend(bad)
        order = axe_results(self.page, options=ORDER)
        if order.violations_count:
            self.wrong.append(f"{where}: axe's heading-order:\n{order.generate_report()}")

    def kinds(self):
        """The kinds and levels seen, as (kind, level)."""
        return {(h["kind"], h["level"]) for h in self.seen}

    def finish(self, want):
        """Fails with every line of what was wrong, and where the walk did not see each of want, the (kind, level) pairs."""
        assert not self.wrong, "the headers' levels:\n" + "\n".join(self.wrong)
        missing = [w for w in want if w not in self.kinds()]
        assert not missing, f"the walk saw no {missing} among {sorted(self.kinds())}"
        for kind, look in (("group", GROUP), ("caption", CAPTION)):
            looks = {h["look"][: len(look)] for h in self.seen if h["kind"] == kind}
            assert looks <= {look}, f"one look for every {kind} wherever it stands, {look}: {sorted(looks)}"


def cube_repairs(page, look, panel_sel, where):
    """The Cube's repairs opened from the menu ⋯ of its panel (panel_sel), looked at with their entries drawn, and closed again."""
    panel = page.locator(panel_sel).first
    panel.wait_for(state="visible")
    choose_dots(panel, ".repair-open", own=True)
    box = panel.locator(".repair-box")
    box.wait_for(state="visible")
    box.locator(".repair-name").first.wait_for()
    look(where)
    box.locator(".repair-close").click()
    box.wait_for(state="detached")


def main_states(page, look):
    """The states of the main area that show each kind of title, look(where) called at each: Rooms (a Cube's card open and closed, a
    room's devices, configuration and repairs), the log, Cube settings and System settings (the Cube's repairs open in both, a user's and
    an integration's panel), Maintenance (the update's history), System info and the personal page."""
    look("rooms")
    tile = page.locator("#rooms .room[data-id]").first
    tile.locator(".tile-info").click()
    look("a room's devices")
    for tab in ("program", "copy", "devices"):
        config_tab(tile, tab)
        look(f"a room's configuration, {tab}")
    tile.locator(".tile-cog").click()
    tile.locator(".tile-head .menu > summary").click()
    tile.locator(".menu-repair").click()
    tile.locator(".repair-box:not(.hidden)").wait_for(state="visible")
    look("a room's repairs")
    tile.locator(".repair-close").click()
    # Devices without a room is there for a device that has none
    page.evaluate("() => document.querySelector('#rooms .unlisted').classList.remove('hidden')")
    look("Devices without a room")
    page.evaluate("() => document.querySelector('#rooms .unlisted').classList.add('hidden')")
    page.locator("#rooms .card-fold").first.click()
    look("a Cube's card closed, a line per room")
    page.locator("#rooms .card-fold").first.click()
    show_view(page, "log")
    look("log")
    # Cube settings draws the Cube's panel in no card, under the page's h2: the Cube's repairs that open in it, a group, follow the Cube's own title, an h3
    show_view(page, "cube")
    look("Cube settings")
    cube_repairs(page, look, "#cube-page .cube-panel", "Cube settings, with the Cube's repairs open")
    # and the same box in System settings' Cubes, a card
    show_view(page, "system")
    cube_repairs(page, look, "#cubes-list .cube-panel", "System settings, with the Cube's repairs open under Cubes")
    made = stub_integrations(page)
    show_view(page, "system")
    open_system_panel(page, ".user-panel[data-name='operator']").locator(".user-tokens-box > .group-title").wait_for()
    integration = open_system_panel(page, f".integration-panel[data-uuid='{made[0]}']")
    integration.locator(".integration-user").first.wait_for()
    page.locator("#sys-integrations .group-title").first.wait_for()
    look("System settings, with a panel of a user and of an integration open")
    show_view(page, "maint")
    body = json.loads(update_json("up-to-date", "v0.0.1-test", False))
    body["history"] = [{"at": "2026-11-14T18:00:00Z", "by": {"name": "anna", "display_name": "Anna"}, "from": "v0.0.2", "to": "v0.0.3", "channel": "devel"}]
    safe_route(page, "**/api/v1/update*", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(body)))
    page.locator("#update-check").click()
    page.locator("#update-history-list li").first.wait_for()
    look("Maintenance, with the update's history")
    for view in ("info", "me"):
        show_view(page, view)
        look(view)


def test_no_level_is_skipped_on_any_page_of_the_main_area_and_each_title_is_its_levels(page, case):
    """Rooms (a Cube's card with Devices without a room and closed, a
    room's devices, its configuration's tabs and its repairs),
    the log, Cube settings (with the Cube's repairs open), System settings
    (a Cube's panel with its repairs open, a user's panel, an integration's
    panel, a request waiting, what is seen on the LAN), Maintenance (the update's history, the server backups' groups), System
    info and the personal page's three cards: the page's first heading is
    its h1, no heading rises by more than one level, a page's title is an
    h2, a card's an h3, a group's an h4, a caption's an h4 and, under a
    group's title, an h5, in a room's tile each a level lower, and no heading is of no level of the model; the
    groups have one look and so have the captions."""
    walk = Walk(page)
    main_states(page, walk.look)
    walk.finish([("product", 1), ("page", 2), ("card", 3), ("room", 4), ("group", 4), ("group", 5), ("caption", 4), ("caption", 5), ("caption", 6)])
    # the named parts are among what the walk saw
    titles = {h["text"] for h in walk.seen if h["kind"] in ("group", "caption")}
    for key in ("update.history", "integrations.waiting", "integrations.found", "integrations.users", "repair.title", "repair.relink", "cfg.devices", "users.tokens"):
        assert page.evaluate("(k) => t(k)", key)[:40] in titles, f"the walk saw {key}: {sorted(titles)}"


def test_the_cube_settings_title_is_the_cubes_name_for_a_screen_reader_and_there_only_where_the_panel_is(page, case, reads):
    """Cube settings draws the Cube's panel in no card, under the page's h2,
    so the panel has a card's title for the screen reader alone, an h3 of the
    class visually-hidden that says the Cube's name as the panel does, right
    before the panel; it is not there where the page is not shown, nor where
    no Cube is chosen, and the focus a line gives back to the page's first
    heading shown is never on it."""
    show_view(page, "cube")
    panel = page.locator("#cube-page .cube-panel")
    panel.wait_for(state="visible")
    title = page.locator("#cube-page-body > .cube-page-name")
    name = panel.locator(".panel-name").inner_text()
    assert title.count() == 1 and title.inner_text() == name, f"one title, the Cube's name {name!r}: {title.all_inner_texts()}"
    assert title.evaluate("(h) => h.tagName === 'H3' && h.classList.contains('visually-hidden') && h.nextElementSibling === document.querySelector('#cube-page .cube-panel')"), \
        "an h3, visually hidden, right before the panel"
    walk = Walk(page)
    walk.look("Cube settings")
    assert not walk.wrong, walk.wrong
    assert [h["text"] for h in walk.seen if h["kind"] == "page"] == [page.locator("#cube-page .page-bar h2").inner_text()[:40]], f"the page's h2: {walk.seen}"
    assert name[:40] in [h["text"] for h in walk.seen if h["kind"] == "card"], f"the Cube's title among the cards: {walk.seen}"
    # a line in no card, its cause out of sight: the focus goes to a title that is seen, not to this one
    page.evaluate("""() => {
      const b = document.createElement("button");
      b.id = "cause-hidden";
      b.type = "button";
      b.style.display = "none";
      document.querySelector("main").append(b);
      showResult(document.getElementById("message"), "Not done", false, false, b);
    }""")
    page.locator("#message .result-x").click()
    assert wait_until(page, "!!document.activeElement && document.activeElement.matches('main :is(h1, h2, h3):not(.visually-hidden)')", 5), \
        f"the focus on a title that is seen: {page.evaluate('document.activeElement && document.activeElement.outerHTML.slice(0, 80)')}"
    # System settings draws its list instead: no title of the page's panel
    show_view(page, "system")
    assert page.locator("#cube-page-body > .cube-page-name").count() == 0, "none while the page is not shown"
    assert not page.locator("#cube-page").is_visible(), "and the page is hidden"
    # no Cube chosen: the page says so, with no title for a panel
    show_view(page, "cube")
    page.locator("#cube-page .cube-panel").wait_for(state="visible")
    reads.change(CUBES, lambda cubes: [])
    page.evaluate("loadCubes()")
    assert wait_until(page, "!document.querySelector('#cube-page .cube-panel') && !!document.querySelector('#cube-page-body > p')", 5), "the page without a Cube"
    assert page.locator("#cube-page-body > .cube-page-name").count() == 0, "no title for a panel that is not there"
    walk.look("Cube settings without a Cube")
    # Rooms without a Cube: the home notice says why, after the page's title, and no card is drawn
    page.locator(VIEW_BUTTON["tiles"]).click()
    page.locator("#home-notice").wait_for(state="visible")
    walk.look("Rooms without a Cube")
    assert not walk.wrong, "the headers' levels:\n" + "\n".join(walk.wrong)
    assert page.evaluate("() => document.getElementById('rooms-title').compareDocumentPosition(document.getElementById('home-notice')) & Node.DOCUMENT_POSITION_FOLLOWING"), \
        "Rooms' title is before the notice that says why the page is empty"


def test_the_sign_in_card_has_its_own_title_and_the_page_no_other(new_context, case, watch, guard):
    """Signed out the page shows the sign-in card, a dialog of its own with
    an h3 for its title, and no other heading: its outline is one title, and
    axe's heading-order finds none out of order."""
    page = own_page(new_context, guard, watch)
    page.goto(URL)
    assert wait_until(page, "document.getElementById('login-dialog').open", 5), "the sign-in card is open"
    walk = Walk(page)
    walk.look("the sign-in card")
    walk.finish([("dialog", 3)])
    assert [(h["kind"], h["text"]) for h in walk.seen] == [("dialog", page.evaluate("() => t('login.title')"))], f"the card's title alone: {walk.seen}"


def cube_in_error_states(page, reads, look):
    """The page told IN_ERROR of its Cube, look(where) called on Rooms, Cube settings, System settings and with the header's list of open
    problems open."""
    reads.cube(page.evaluate("state.serial"), **IN_ERROR)
    page.evaluate("loadCubes()")
    show_view(page, "tiles")
    listed = page.locator("#cube-problems .problems-list")
    assert wait_until(page, "state.cubes.some((c) => c.serial === state.serial && c.connected === false)", 5), "the page has the Cube in error"
    look("Rooms, the Cube in error")
    show_view(page, "cube")
    page.locator("#cube-page .cube-panel").wait_for(state="visible")
    look("Cube settings, the Cube in error")
    show_view(page, "system")
    page.locator("#cubes-list .cube-panel").first.wait_for(state="visible")
    look("System settings, the Cube in error")
    page.locator("#cube-problems .problems-sum").click()
    listed.wait_for(state="visible")
    assert "0.0.0.0:62910" in listed.inner_text(), "the open problems name the proxy that does not listen"
    look("the header's open problem list")
    page.keyboard.press("Escape")


def test_the_owner_card_has_its_own_title(new_context, case, watch, guard):
    """On a server that keeps no user yet the page shows the card with the
    first owner's form, a dialog with an h3 for its title: no level is
    wrong."""
    page = own_page(new_context, guard, watch, OPEN_SERVER)
    owner_card(page)
    walk = Walk(page)
    walk.look("the first owner's card")
    walk.finish([("dialog", 3)])


def test_a_cube_in_error_skips_no_level(page, case, reads):
    """With a Cube not connected, its link stale, a thermostat with a
    transmit error and a proxy that does not listen, no level is wrong or
    skipped on Rooms, Cube settings, System settings and with the open
    problem list."""
    walk = Walk(page)
    cube_in_error_states(page, reads, walk.look)
    walk.finish([("page", 2), ("card", 3)])


@pytest.mark.cases("390-en")  # one run: it switches the page's language itself
def test_long_headings_fit_at_390(page, case, reads, new_context, watch, guard):
    """At 390 px every heading of the states of the other walks, those of
    the first owner's card and of a Cube in error among them, ends within
    the window and is not cut in German, French and Polish, whose words are
    long; names and the titles for a screen reader apart (APART)."""
    wrong, seen = [], {}

    def looked_at(shown):
        def look(where):
            for lang in ("de", "fr", "pl"):
                shown.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", lang)
                frames(shown)
                got = shown.evaluate(FITS, APART)
                seen.setdefault(lang, set()).update(h["text"] for h in got)
                wrong.extend(f'{lang}, {where}: "{h["text"]}" from {h["left"]:g} to {h["right"]:g} of {h["width"]} px, cut {h["cut"]}'
                             for h in got if h["left"] < -0.5 or h["right"] > h["width"] + 0.5 or h["cut"])
            shown.evaluate("async (l) => { await changeLanguage(l); applyLanguage(); }", case.lang)
            frames(shown)
        return look

    main_states(page, looked_at(page))
    owner = own_page(new_context, guard, watch, OPEN_SERVER)
    owner_card(owner)
    looked_at(owner)("the first owner's card")
    cube_in_error_states(page, reads, looked_at(page))
    assert not wrong, "headings that do not fit:\n" + "\n".join(wrong)
    # the walk saw headings, each language its own words
    assert len(seen["de"]) > 10 and seen["de"] != seen["fr"] != seen["pl"], f"the headings of each language: {seen}"


def test_the_apps_page_skips_no_level(new_context, case, watch, guard):
    """The app's page, the connect page (docs/app.md), with the fake bridge:
    its h1 is the product's name, Servers an h2 that only a screen reader
    meets, a server's settings under its Info the panel's name (h3) with
    Server and Certificate as captions (h4), the server on the phone a card
    (h3) on Add server and on Settings and a caption (h4) in the tab Server
    of its settings (D215-A), and the Add page's On this network an h3: no
    level is skipped."""
    def entry(sid, name, node, lan):
        return {"id": sid, "name": name, "node": node, "lan": lan, "remote": "", "fp": "", "login": "", "login_key": 0, "ask": "start",
                "push": False, "start": False, "session": None, "trusted_at": "", "unrevoked": [], "unended": []}

    core = {"mode": "permanent", "running": True, "address": "127.0.0.1:8099", "url": "https://127.0.0.1:8099/", "battery": False,
            "notifications": False, "lan": True, "boot": True}
    config = {"servers": [entry("s1", "Home", "11111111-1111-4111-8111-111111111111", "http://192.0.2.10:8099/"),
                          entry("s2", "This phone", "22222222-2222-4222-8222-222222222222", "https://127.0.0.1:8099/")],
              "core": core}
    page = own_page(new_context, guard, watch, bridge=config)
    page.goto(URL + "ui/connect.html")
    page.locator("#servers-body").wait_for(state="visible")
    walk = Walk(page)
    walk.look("the app's servers")

    def titled(where):
        """The card's title as the walk sees it at where."""
        walk.look(where)
        title = page.evaluate("t('connect.core')")[:40]
        return [(h["kind"], h["level"]) for h in walk.seen if h["text"] == title]

    def settings(name, tab):
        row = page.locator(".server-row", has=page.locator(".server-name", has_text=name))
        row.locator(".server-menu-btn").click()
        row.locator(".server-menu-info").click()
        panel = row.locator(".server-panel")
        panel.wait_for(state="visible")
        panel.locator(f".server-tab[data-tab='{tab}']").click()
        panel.locator(f".server-section[data-section='{tab}']").wait_for(state="visible")
        return panel

    panel = settings("Home", "info")
    walk.look("a server's settings, Info")
    panel.locator(".server-close").click()
    panel.wait_for(state="detached")
    panel = settings("This phone", "server")
    page.locator("#core-card").wait_for(state="visible")
    assert titled("the settings of the server on the phone, Server") == [("caption", 4)]
    panel.locator(".server-close").click()
    panel.wait_for(state="detached")
    show_card(page)
    assert titled("the app's settings")[-1] == ("card", 3)
    # Add server has the card while the server on the phone is off
    page.evaluate("() => { Object.assign(window.__fakeBridge.core, { mode: 'off', running: false, address: '', url: '' }); window.__fakeBridge.coreEvent(); }")
    page.locator("#page-links .page-link[data-view=add]").click()
    page.locator("#add").wait_for(state="visible")
    page.locator("#core-card").wait_for(state="visible")
    assert titled("the Add page")[-1] == ("card", 3)
    walk.finish([("product", 1), ("page", 2), ("card", 3), ("caption", 4)])
    cards = {h["text"] for h in walk.seen if h["kind"] == "card"}
    for key in ("connect.found", "connect.core"):
        assert page.evaluate("(k) => t(k)", key)[:40] in cards, f"the walk saw {key} among the cards: {sorted(cards)}"
