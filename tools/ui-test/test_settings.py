# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The settings: My settings and System settings open, and a language
chosen in My settings redraws what the scripts cloned from the page's
templates; My profile changes the own display name and keys; a role
without System settings' capabilities has none in ☰."""
import ast
import json
from pathlib import Path

import pytest
from playwright.sync_api import Error

from conftest import api_call
from helpers import (safe_route, KEY_COPY, PANEL_TEXTS, VIEWER, assert_busy, choose_dots, copies, css_hidden, grant_clipboard, hold, icon_after_last_line, named_buttons, open_fold, released, saved_line, setting,
                     scroll_width, show_view, undo, unhold, wait_held, wait_until)


def test_settings_open(page, case):
    """My settings holds the page's settings, System settings the
    server's, Maintenance Software update, the server's upkeep and the
    Cubes' backups; each opens on its own page, named and without a
    horizontal scroll."""
    show_view(page, "prefs")
    assert page.locator("#prefs #poll-input").is_visible() and page.locator("#prefs .appearance").is_visible(), \
        "My settings: the poll and the appearance"
    assert page.locator("#system").is_hidden() and page.locator("#me").is_visible(), "My settings on the personal page"
    named_buttons(page, "My settings")
    assert scroll_width(page) <= case.width, "no horizontal scroll on My settings"
    show_view(page, "system")
    page.wait_for_timeout(500)
    for part in (".cubes-settings", ".users-settings", ".roles-settings"):
        assert page.locator("#system " + part).is_visible(), f"System settings: {part}"
    assert page.locator("#prefs").is_hidden(), "System settings alone"
    named_buttons(page, "System settings")
    assert scroll_width(page) <= case.width, "no horizontal scroll on System settings"
    show_view(page, "maint")
    for part in (".update", ".maint-settings", ".backup-settings"):
        assert page.locator("#maint-page " + part).is_visible(), f"Maintenance: {part}"
    named_buttons(page, "Maintenance")
    assert scroll_width(page) <= case.width, "no horizontal scroll on Maintenance"
    show_view(page, "tiles")
    assert page.locator(".room").first.is_visible(), "back to the tiles"


def test_language_redraw(page):
    """With the Cube's panel open in System settings, English and then
    German chosen in My settings: its labels in the language chosen and
    the panel still open; back to the browser's language at the end."""
    show_view(page, "system")
    panel = page.locator(".cube-panel[data-serial='KEQ0000100']")
    if panel.get_attribute("open") is None:
        panel.locator(":scope > summary").click()
    for lang in ("en", "de"):
        show_view(page, "prefs")
        page.locator("#lang-select").select_option(lang)
        assert wait_until(page, "document.documentElement.lang === %s" % json.dumps(lang), 5), f"{lang} chosen in the settings"
        show_view(page, "system")
        want = PANEL_TEXTS[lang]
        got = [panel.locator(sel).inner_text().strip() for sel in ("label[for='cube-KEQ0000100-address']", ".cube-hidden-title", "form.cube-form button[type=submit]")]
        assert panel.get_attribute("open") is not None and got == want, f"the open Cube panel redrawn in {lang}: {got}"
    show_view(page, "prefs")
    page.locator("#lang-select").select_option("auto")
    show_view(page, "tiles")


def test_a_superseded_language_says_nothing(page):
    """French chosen, then German before French has come: German applies,
    and French, failing afterwards, shows no error on the German page.
    The test holds French's table and answers it with something that is
    no JSON, which fails the load without a console error."""
    held = []
    safe_route(page, "**/i18n/fr.json", lambda route: held.append(route))
    try:
        show_view(page, "prefs")
        page.locator("#lang-select").select_option("fr")
        page.locator("#lang-select").select_option("de")
        assert wait_until(page, "document.documentElement.lang === 'de'", 5), "German applies"
        assert held, "French's table was asked for"
        released(page, held[0], status=200, content_type="application/json", body="not a table")
        assert page.locator("#message").is_hidden(), f"no error of the French load: {page.locator('#message').inner_text()}"
        assert page.evaluate("document.documentElement.lang") == "de", "the page stays German"
    finally:
        page.unroute("**/i18n/fr.json")
    page.locator("#lang-select").select_option("auto")
    show_view(page, "tiles")


def test_my_profile_changes_the_own_display_name(page, case):
    """My profile, for the owner the suite's key signs in: Save is off
    until the display name differs, turns while it is sent, and the name
    is the user's afterwards; put back at the end."""
    show_view(page, "profile")
    name = page.locator("#profile-display-name")
    name.wait_for()
    save = page.locator("#profile-name button[type=submit]")
    was = name.input_value()
    assert save.is_disabled(), "Save is off while the name is the stored one"
    name.fill("Owner " + case.lang)
    assert save.is_enabled(), "a changed name turns Save on"
    held, sent = [], []
    hold(page, "**/api/v1/users/owner", "PUT", held, sent)
    try:
        save.click()
        assert wait_held(page, held), "the PUT is sent"
        assert_busy(page, "#profile-name button[type=submit]", "Save")
        assert sent == [{"display_name": "Owner " + case.lang}], f"the display name alone: {sent}"
        for route in held:
            route.continue_()
    finally:
        unhold(page, "**/api/v1/users/owner", held)
    assert wait_until(page, "!document.getElementById('profile-msg').classList.contains('hidden')", 5), "it says it saved"
    assert api_call("GET", "api/v1/users/owner")["display_name"] == "Owner " + case.lang, "the server has it"
    api_call("PUT", "api/v1/users/owner", {"display_name": was})
    show_view(page, "tiles")


class Caught:
    """The page, but for route: the handler a helper routes is kept in
    handler, not routed, for the test to call."""

    def __init__(self, page):
        self.page, self.handler = page, None

    def route(self, pattern, handler):
        self.handler = handler

    def __getattr__(self, name):
        return getattr(self.page, name)


def test_a_late_handler_of_hold_lets_the_request_be(page):
    """hold's handler that meets a request the route's removal has let go
    already lets it be, without an error (AP SteadyTests, Block 65): a
    request the handler took up while the page's last route went is let
    through by Playwright's driver itself, and the handler's own
    continue_() after it was "Route is already handled!", raised at the
    test's next step (main's CI run 48136428666, test_limits.py). The
    handler meets it here on purpose: the test's route of the settings
    takes the page's read up, removes itself, the page's last route,
    and only then hands the read to the handler hold routes."""
    caught, met = Caught(page), []
    hold(caught, "**/api/v1/settings", "PUT", [], [])  # a read goes through, as hold lets every other method

    def late(route):
        page.unroute("**/api/v1/settings")  # the driver lets the read through itself
        try:
            caught.handler(route)
        except Error as e:
            met.append((str(e).splitlines() or [""])[0])

    try:
        safe_route(page, "**/api/v1/settings", late)
        read = page.evaluate("api('GET', 'api/v1/settings').then((s) => 'log.keep_days' in s)")
        assert caught.handler is not None and read, "the read answered by the server"
        assert met == [], f"the late handler lets the request be: {met}"
    finally:
        page.unroute("**/api/v1/settings")


# What has names of its own in Python: a function and a comprehension.
SCOPES = (ast.FunctionDef, ast.AsyncFunctionDef, ast.Lambda, ast.ListComp, ast.SetComp, ast.DictComp, ast.GeneratorExp)


def removals_by_a_handed_function(source, name="<source>"):
    """The removals of a route in source that name a function handed to
    safe_route rather than what safe_route returned, as "file:line
    call": within one function, a name passed to safe_route as its
    handler and then to .unroute( or unhold( as theirs, where it was not
    assigned safe_route's return. safe_route routes a wrapper of its own,
    and Playwright's page.unroute maps a function to a wrapper of its
    own, never routed: such a removal removes nothing, and the route
    stays on the page for the test's further steps (AP SteadyTests v1.17,
    Block 65)."""
    tree = ast.parse(source, name)
    found = []

    def calls(scope):
        """The calls of scope, not those of a function or a comprehension
        in it, whose names are their own."""
        todo = list(ast.iter_child_nodes(scope))
        while todo:
            node = todo.pop()
            if node is not scope and isinstance(node, SCOPES):
                continue
            if isinstance(node, ast.Call):
                yield node
            todo.extend(ast.iter_child_nodes(node))

    def callee(call):
        f = call.func
        return f.id if isinstance(f, ast.Name) else f.attr if isinstance(f, ast.Attribute) else ""

    def handler_arg(call, at):
        arg = call.args[at] if len(call.args) > at else next((k.value for k in call.keywords if k.arg == "handler"), None)
        return arg.id if isinstance(arg, ast.Name) else None

    for scope in [tree] + [n for n in ast.walk(tree) if isinstance(n, SCOPES)]:
        own = list(calls(scope))
        handed = {handler_arg(c, 2) for c in own if callee(c) == "safe_route"} - {None}
        returned = set()
        for node in ast.walk(scope):
            if isinstance(node, ast.Assign) and isinstance(node.value, ast.Call) and callee(node.value) == "safe_route":
                returned |= {t.id for t in node.targets if isinstance(t, ast.Name)}
        for c in own:
            at = {"unroute": 1, "unhold": 3}.get(callee(c))
            removed = handler_arg(c, at) if at is not None else None
            if removed in handed - returned:
                found.append(f"{name}:{c.lineno} {ast.unparse(c)}")
    return found


@pytest.mark.cases("1100-en")
def test_a_route_is_removed_by_what_safe_route_returned(case):
    """No file of the suite removes a route by the function it handed to
    safe_route: a removal takes what safe_route returned, or the pattern
    alone (removals_by_a_handed_function). The check itself finds the
    removal the conversion to safe_route once left in test_discover.py."""
    broken = ("def test(page):\n"
              "    def refuse(route):\n"
              "        route.fallback()\n"
              "    safe_route(page, '**/api/v1/cubes', refuse)\n"
              "    page.unroute('**/api/v1/cubes', refuse)\n")
    assert removals_by_a_handed_function(broken) == ["<source>:5 page.unroute('**/api/v1/cubes', refuse)"], "the check finds it"
    assert removals_by_a_handed_function(broken.replace("    safe_route(", "    refuse = safe_route(")) == [], "what safe_route returned"
    listed = ("def test(page, routes):\n"
              "    routed = [(p, safe_route(page, p, handler)) for p, handler in routes]\n"
              "    for p, handler in routed:\n"
              "        page.unroute(p, handler)\n")
    assert removals_by_a_handed_function(listed) == [], "what safe_route returned, kept in a list (test_backup.py)"
    here = Path(__file__).parent
    found = [f for p in sorted(here.glob("*.py")) for f in removals_by_a_handed_function(p.read_text(), p.name)]
    assert found == [], f"a removal by the function handed to safe_route removes nothing: {found}"


def test_my_profile_lists_and_creates_own_keys(page, case):
    """My profile lists the own sessions and keys, the suite's among them,
    and Create key shows a new key once, which copies as the page's other
    texts do, named Copy the key and not by the key, its copy icon right
    after the key's last line (AP KeyLife, D1-A); Revoke, asked first,
    takes it again.
    Fails on the page before: the key a paragraph alone. The key is shown
    as soon as it is made, and the list is read by a request of its own,
    so the row is waited for, not counted at once. A key of the test's
    label that the test leaves, as a try that failed leaves it, is revoked
    at its end: the retry's list would hold two rows of the label."""
    grant_clipboard(page)
    show_view(page, "profile")
    rows = page.locator("#profile-tokens .user-tokens li")
    assert wait_until(page, "document.querySelectorAll('#profile-tokens .user-tokens li .token-label').length > 0", 5), "the own keys are listed"
    assert "MASSIMO_API_TOKEN" in page.locator("#profile-tokens .user-tokens").inner_text(), "the suite's key among them"
    before = rows.count()
    label = "profile test " + case.lang
    listed = "document.querySelectorAll('#profile-tokens .user-tokens li').length === %d"
    try:
        open_fold(page, "#profile-tokens .key-new")
        page.locator("#profile-tokens input[name=label]").fill(label)
        page.locator("#profile-tokens .create-key").click()
        assert wait_until(page, "!document.querySelector('#profile-tokens .user-key-box').classList.contains('hidden')", 5), "the new key is shown"
        assert wait_until(page, listed % (before + 1), 5), "and listed"
        sel = "#profile-tokens .user-key"
        placed, m = icon_after_last_line(page, sel)
        assert placed, f"its copy icon right after its last line: {m}"
        copies(page, sel, page.locator(sel).inner_text().strip(), KEY_COPY[case.lang])
        row = page.locator("#profile-tokens .user-tokens li", has_text=label)
        choose_dots(row, ".revoke-token")
        row.locator(".confirm-yes").click()
        assert wait_until(page, listed % before, 5), "Revoke takes it"
    finally:
        for tk in api_call("GET", "api/v1/users/owner/tokens") or []:
            if tk.get("label") == label:
                undo("the key made", lambda tk=tk: api_call("DELETE", "api/v1/users/owner/tokens/%d" % tk["id"]))
    show_view(page, "tiles")


def test_no_system_settings_without_their_capabilities(page, case):
    """A viewer (/me stubbed) has no System settings in ☰, and an
    address or a page asking for them shows Rooms; the operator, with
    backup, has them."""
    safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(VIEWER)))
    try:
        show_view(page, "system")
        page.evaluate("loadMe()")
        assert wait_until(page, "document.body.classList.contains('no-system')", 5), "no System settings for a viewer"
        assert css_hidden(page, "#menu-system"), "not in ☰"
        assert page.locator("#system").is_hidden() and page.locator(".room").first.is_visible(), \
            "System settings, open as the viewer signs in, gives way to Rooms"
        page.evaluate("MassimoParts.pages.showView('system')")
        assert page.locator("#system").is_hidden(), "and does not open"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    assert wait_until(page, "!document.body.classList.contains('no-system')", 5), "the owner has it again"


def test_cubes_loaded_at_once(page, case):
    """☰ → Maintenance, Cubes loaded at once (AP HomePage v1.1, Block 6c): Automatic says what it is on this server; a
    choice is stored, its line naming it, and the page follows it at once. Each case puts the setting back."""
    api_call("PUT", "api/v1/settings", {"page.cubes_loaded": None})
    try:
        show_view(page, "maint")
        sel = page.locator("#cubes-loaded")
        auto = setting("page.cubes_loaded")["auto"]
        want = page.evaluate("(a) => t('maint.cubesAuto', { value: t(a === 'one' ? 'maint.cubesOne' : 'maint.cubesAll') })", auto)
        assert wait_until(page, "!document.getElementById('cubes-loaded').disabled", 5), "read"
        assert sel.input_value() == "auto"
        assert sel.locator("option[value=auto]").inner_text() == want
        assert sel.get_attribute("aria-describedby") == "cubes-loaded-text"
        assert page.evaluate("state.cubesLoaded") == auto
        gap = "(row) => Math.round(row.getBoundingClientRect().bottom - row.querySelector('.field-hint').getBoundingClientRect().bottom)"
        assert page.locator(".cubes-loaded-row").evaluate(gap) == page.locator(".announce-row").evaluate(gap), "the room below the hint of its neighbours"
        for value, key in (("one", "maint.cubesOne"), ("all", "maint.cubesAll")):
            sel.select_option(value)
            said = saved_line(page, page.evaluate(f"t('{key}')"))
            assert wait_until(page, "document.querySelector('#cubes-loaded-msg').textContent === %s" % json.dumps(said), 5), f"saved {value}"
            assert setting("page.cubes_loaded")["value"] == value
            assert wait_until(page, f"state.cubesLoaded === '{value}'", 5), "the page follows"
        assert scroll_width(page) <= case.width, "no horizontal scroll in ☰ → Maintenance"
    finally:
        api_call("PUT", "api/v1/settings", {"page.cubes_loaded": None})
        show_view(page, "tiles")
