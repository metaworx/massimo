# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The levels of the headers (AP UiCleanup, Block 8; D70-A; docs/ui.md,
"Headers and their levels"): a page's title is an h2, a card's (a section
card's, a tile's) an h3, a group's (shared/grouptitle.tsx) an h4 and a
caption (shared/caption.tsx, and the plain scripts' h4.caption) an h4, or
an h5 inside a group. On every page, in the states that show each kind, no
level is skipped (a level falls by any steps and rises by one), every
title is the element of its level and none is of no level of the model,
with axe's own rule of the order beside it (heading-order); the groups and
the captions each have one look wherever they stand; and a caption in a box
that keeps its own title, the help of the messages, takes the caption's
look. The app's page, the connect page, which the app bundles, is a page of
its own (docs/app.md), walked with the fake bridge as test_connect.py does."""
import json

from conftest import URL
from helpers import CUBES, axe_results, choose_dots, config_tab, heading_levels, open_system_panel, own_page, safe_route, show_view, stub_integrations, update_json, wait_until

# axe's rule of the headings' order, run alone: it reads the same walk as heading_levels.
ORDER = {"runOnly": {"type": "rule", "values": ["heading-order"]}}

# What the page's style gives each kind of title that has one look: the font size (1 rem is 16 px, a caption's 0.9 rem is 14.4 px), the weight and,
# for a caption, the width of the line above it (none); a group's line is the box's own where it is the box's first title.
GROUP, CAPTION = ("16px", "600"), ("14.4px", "600", "0px")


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


def cube_repairs(page, walk, panel_sel, where):
    """The Cube's repairs opened from the menu ⋯ of its panel (panel_sel), walked with their entries drawn, and closed again."""
    panel = page.locator(panel_sel).first
    panel.wait_for(state="visible")
    choose_dots(panel, ".repair-open", own=True)
    box = panel.locator(".repair-box")
    box.wait_for(state="visible")
    box.locator(".repair-name").first.wait_for()
    walk.look(where)
    box.locator(".repair-close").click()
    box.wait_for(state="detached")


def test_no_level_is_skipped_on_any_page_of_the_main_area_and_each_title_is_its_levels(page, case):
    """Rooms (with its House tile, without it and with Devices without a
    room, a room's devices, its configuration's tabs and its repairs),
    the log, Cube settings (with the Cube's repairs open), System settings
    (a Cube's panel with its repairs open, a user's panel, an integration's
    panel, a request waiting, what is seen on the LAN), Maintenance (the update's history, the server backups' groups), System
    info and the personal page's three cards: the page's first heading is
    its h1, no heading rises by more than one level, a page's title is an
    h2, a card's an h3, a group's an h4, a caption's an h4 and, under a
    group's title, an h5, and no heading is of no level of the model; the
    groups have one look and so have the captions."""
    walk = Walk(page)
    walk.look("rooms")
    tile = page.locator("#rooms .room[data-id]").first
    tile.locator(".tile-info").click()
    walk.look("a room's devices")
    for tab in ("program", "copy", "devices"):
        config_tab(tile, tab)
        walk.look(f"a room's configuration, {tab}")
    tile.locator(".tile-cog").click()
    tile.locator(".tile-head .menu > summary").click()
    tile.locator(".menu-repair").click()
    tile.locator(".repair-box:not(.hidden)").wait_for(state="visible")
    walk.look("a room's repairs")
    tile.locator(".repair-close").click()
    # the House tile is not there for a Cube without a thermostat (rooms.js hides it), Devices without a room is there for a device that has none
    page.evaluate("() => { document.getElementById('house').classList.add('hidden'); document.getElementById('unlisted').classList.remove('hidden'); }")
    walk.look("rooms without the House tile, and Devices without a room")
    page.evaluate("() => { document.getElementById('house').classList.remove('hidden'); document.getElementById('unlisted').classList.add('hidden'); }")
    show_view(page, "log")
    walk.look("log")
    # Cube settings draws the Cube's panel in no card, under the page's h2: the Cube's repairs that open in it, a group, follow the Cube's own title, an h3
    show_view(page, "cube")
    walk.look("Cube settings")
    cube_repairs(page, walk, "#cube-page .cube-panel", "Cube settings, with the Cube's repairs open")
    # and the same box in System settings' Cubes, a card
    show_view(page, "system")
    cube_repairs(page, walk, "#cubes-list .cube-panel", "System settings, with the Cube's repairs open under Cubes")
    made = stub_integrations(page)
    show_view(page, "system")
    open_system_panel(page, ".user-panel[data-name='operator']").locator(".user-tokens-box > .group-title").wait_for()
    integration = open_system_panel(page, f".integration-panel[data-uuid='{made[0]}']")
    integration.locator(".integration-user").first.wait_for()
    page.locator("#sys-integrations .group-title").first.wait_for()
    walk.look("System settings, with a panel of a user and of an integration open")
    show_view(page, "maint")
    body = json.loads(update_json("up-to-date", "v0.0.1-test", False))
    body["history"] = [{"at": "2026-11-14T18:00:00Z", "by": {"name": "anna", "display_name": "Anna"}, "from": "v0.0.2", "to": "v0.0.3", "channel": "devel"}]
    safe_route(page, "**/api/v1/update*", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(body)))
    page.locator("#update-check").click()
    page.locator("#update-history-list li").first.wait_for()
    walk.look("Maintenance, with the update's history")
    for view in ("info", "me"):
        show_view(page, view)
        walk.look(view)
    walk.finish([("product", 1), ("page", 2), ("card", 3), ("group", 4), ("caption", 4), ("caption", 5)])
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
    # Rooms without a Cube: the home notice says why, after the page's title
    show_view(page, "tiles")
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


def test_the_apps_page_skips_no_level(new_context, case, watch, guard):
    """The app's page, the connect page (docs/app.md), with the fake bridge:
    its h1 is the product's name, Servers an h2 that only a screen reader
    meets, the server on the phone an h3, a server's settings under its
    Info the panel's name (h3) with Server and Certificate as captions (h4),
    and the Add page's On this network an h3: no level is skipped."""
    config = {"servers": [{"id": "s1", "name": "Home", "node": "11111111-1111-4111-8111-111111111111", "lan": "http://192.0.2.10:8099/", "remote": "",
                           "fp": "", "login": "", "login_key": 0, "ask": "start", "push": False, "start": False, "session": None, "trusted_at": "",
                           "unrevoked": [], "unended": []}],
              "core": {"mode": "permanent", "running": True, "address": "127.0.0.1:8099", "url": "http://127.0.0.1:8099/", "battery": False,
                       "notifications": False, "lan": True, "boot": True}}
    page = own_page(new_context, guard, watch, bridge=config)
    page.goto(URL + "ui/connect.html")
    page.locator("#servers-body").wait_for(state="visible")
    page.locator("#core-card").wait_for(state="visible")
    walk = Walk(page)
    walk.look("the app's servers, and the server on the phone")
    row = page.locator(".server-row", has=page.locator(".server-name", has_text="Home"))
    row.locator(".server-menu-btn").click()
    row.locator(".server-menu-info").click()
    panel = row.locator(".server-panel")
    panel.wait_for(state="visible")
    panel.locator(".server-tab[data-tab='info']").click()
    panel.locator(".server-section[data-section='info']").wait_for(state="visible")
    walk.look("a server's settings, Info")
    panel.locator(".server-close").click()
    panel.wait_for(state="detached")
    page.locator("#page-links .page-link[data-view=add]").click()
    page.locator("#add").wait_for(state="visible")
    walk.look("the Add page")
    walk.finish([("product", 1), ("page", 2), ("card", 3), ("caption", 4)])
    cards = {h["text"] for h in walk.seen if h["kind"] == "card"}
    for key in ("connect.found", "connect.core"):
        assert page.evaluate("(k) => t(k)", key)[:40] in cards, f"the walk saw {key} among the cards: {sorted(cards)}"
