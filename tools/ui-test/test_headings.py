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
from helpers import axe_results, config_tab, heading_levels, open_system_panel, own_page, safe_route, show_view, stub_integrations, update_json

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


def test_no_level_is_skipped_on_any_page_of_the_main_area_and_each_title_is_its_levels(page, case):
    """Rooms (with its House tile, without it and with Devices without a
    room, a room's devices, its configuration's tabs and its repairs),
    the log, Cube settings, System settings (a Cube's panel, a user's panel,
    an integration's panel, a request waiting, what is seen on the LAN),
    Maintenance (the update's history, the server backups' groups), System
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
    for view in ("log", "cube"):
        show_view(page, view)
        walk.look(view)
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


def test_the_apps_page_skips_no_level(new_context, case, watch, guard):
    """The app's page, the connect page (docs/app.md), with the fake bridge:
    its h1 is the product's name, Servers an h2 that only a screen reader
    meets, the server on the phone an h3, a server's settings under its
    Info the panel's name (h3) with Server and Certificate as captions (h4),
    and the Add page's On this network an h3: no level is skipped."""
    config = {"servers": [{"id": "s1", "name": "Home", "node": "11111111-1111-4111-8111-111111111111", "lan": "http://192.0.2.10:8099/", "remote": "",
                           "fp": "", "login": "", "login_key": 0, "ask": "start", "push": False, "start": False, "session": None, "trusted_at": "",
                           "unrevoked": [], "unended": []}],
              "core": {"running": False, "address": "http://127.0.0.1:8099/", "version": "v0.0.0-test"}}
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
