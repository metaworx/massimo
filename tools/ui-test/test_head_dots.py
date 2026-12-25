# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The menu ⋯ in the head of a provider's, a role's and an integration's
panel (ui/src/shared/fold.tsx FoldHead's menu, shared/dots.tsx; AP
Dropdowns v1.3, Block 10): Remove of a sign-in provider, Disable or Enable
and Remove of a role, Revoke of an integration. ⋯ is at the top right of the
head, at 390 px too, and a click in the menu does not fold the panel. Each
item opens the panel and asks as its button did: the question floats from ⋯,
Cancel and Escape give the focus back to it, Enter presses the action once,
a held-down Enter that opened the question presses nothing. A panel that Yes
removes, or that goes while its menu is open, leaves the focus on the next
panel's ⋯, the one before's, or on the card's ⋯ (Providers, Roles), which holds the
Add item (AP Dropdowns v1.4, Block 18), or its title.
The owner role has no ⋯; Disable asks, as a warning, only where a role has
users, Enable never; SecondFactor's question, who would need a factor,
floats from ⋯; a role without roles.disable that has nothing else to offer
has none. Revoke from a closed panel opens it and reads its users; Refuse
stays beside Approve."""
import json

import pytest

from conftest import api_call
from helpers import (OPERATOR_PASSWORD, GUARD_IG, boxes, card_dots, ends_by_menu, GUARD_REQ, answered, choose_dots, dots_button, frames, has_focus, hold, named_buttons, own_page,
                     remove_role, remove_user, reads_of, safe_route, scroll_width, settled, show_view, sign_in, stub_integrations, undo, unhold, wait_held,
                     wait_until)

# A head: how ⋯ lies against it. ⋯ ends where the head does and starts at its top; the head's own part (the name, the key, the badges) is a
# row that ⋯ lies over the top right of, nothing of it under ⋯'s box.
HEAD = """(panel) => {
  const sum = panel.querySelector(':scope > summary'), dots = sum.querySelector(':scope > details.dots > summary');
  const head = sum.querySelector(':scope > .panel-head').getBoundingClientRect(), s = sum.getBoundingClientRect();
  const d = dots ? dots.getBoundingClientRect() : null;
  return { grid: getComputedStyle(sum).display === 'grid', head: !dots || [...sum.querySelector(':scope > .panel-head').children].every((c) => {
             const b = c.getBoundingClientRect(); return !b.width || b.right <= d.left + 0.5 || b.top >= d.bottom - 0.5; }),
           right: d ? Math.abs(s.right - d.right) : 0, top: d ? Math.abs(d.top - s.top) : 0, has: !!dots, height: s.height, headHeight: head.height };
}"""

# The box under ⋯ of the head it floats from: its top is below ⋯'s bottom, its right edge in line with ⋯'s, or 16 px from the window's left.
BOX_UNDER = """([panel, box]) => {
  const d = document.querySelector(panel + ' > summary > details.dots > summary').getBoundingClientRect();
  const b = document.querySelector(box).getBoundingClientRect();
  return { below: b.top >= d.bottom - 1, right: Math.abs(b.right - d.right) <= 1.5 || b.left <= 16.5 };
}"""


# The ⋯ in the head of the card of an id (AP Dropdowns v1.4, Block 18), which holds Add a provider.
CARD_DOTS = "#%s .section-menu > details.dots > summary"


def dots_of(key, cls, attr="key"):
    """The selector of ⋯'s button in the head of the panel of the class cls whose data-attr is key."""
    return f".{cls}[data-{attr}='{key}'] > summary > details.dots > summary"


def test_badges_end_under_the_menu(page, case):
    """AP HomePage v1.0, Block 2, D15-A: a provider with a long name, off.
    On a phone its badge does not fit beside the name and goes under ⋯,
    ending where ⋯ does; at 1100 px, in a column of the page, it is beside ⋯
    or under it as the column lets it."""
    key = f"he{case.width}{case.lang}"
    make_provider(key, "Head menu provider with a name that fills the head")
    try:
        show_view(page, "system")
        head = page.locator(f".provider-panel[data-key='{key}'] > summary > .panel-head")
        head.wait_for()
        ends_by_menu(page, head, "the provider's badge", under=True if case.width == 390 else None)
        line, name = boxes(page, head, head.locator(".panel-name"))
        assert name["y"] - line["y"] < 8, f"the name on the head's first line: {line} {name}"
        assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    show_view(page, "tiles")


# A one-line panel head: its height against ⋯'s, and how far the middles of its name and badges are from ⋯'s.
ONE_LINE = """(sum) => {
  const r = (q) => sum.querySelector(q).getBoundingClientRect(), mid = (b) => (b.top + b.bottom) / 2;
  const d = r(':scope > details.dots > summary');
  return { height: sum.getBoundingClientRect().height - d.height - parseFloat(getComputedStyle(sum).paddingTop) - parseFloat(getComputedStyle(sum).paddingBottom),
           name: mid(r('.panel-name')) - mid(d), badges: mid(r('.panel-badges')) - mid(d),
           under: r('.panel-badges').top >= d.bottom - 0.5 };
}"""

# A head without ⋯: how far its badges end from the head's right edge, and whether a place is kept for a ⋯.
NO_MENU = """(sum) => {
  const row = sum.querySelector(':scope > .panel-head');
  return { dots: !!sum.querySelector('details.dots'), kept: getComputedStyle(row, '::before').content,
           right: row.getBoundingClientRect().right - row.querySelector('.panel-badges').getBoundingClientRect().right,
           end: sum.getBoundingClientRect().right - row.getBoundingClientRect().right };
}"""


def test_a_panel_heads_line_and_one_without_a_menu(page, case):
    """AP HomePage v1.0, Block 2: a panel head of one line is as tall as its
    ⋯, its name and badges centred on it, to the pixel; the owner role's
    head, which has no ⋯, keeps no place for one and its badges end at its
    right edge."""
    show_view(page, "system")
    head = page.locator(".role-panel[data-key='operator'] > summary")
    head.locator(".panel-badges").wait_for()
    ok, got = settled(page, lambda: head.evaluate(ONE_LINE),
                      lambda g: g["under"] or (abs(g["height"]) <= 1 and abs(g["name"]) <= 1 and abs(g["badges"]) <= 1))
    assert ok, f"the head's one line: {got}"
    assert case.width == 390 or not got["under"], f"one line at 1100 px: {got}"
    got = page.locator(".role-panel[data-key='owner'] > summary").evaluate(NO_MENU)
    assert not got["dots"] and got["kept"] == "none" and abs(got["right"]) <= 1 and abs(got["end"]) <= 1, f"the owner's head: {got}"
    show_view(page, "tiles")


def test_badges_clear_the_menu_at_larger_text(page, case):
    """AP HomePage v1.0, Block 2: with the text set larger (the root's font
    size), ⋯ grows and so does the place kept for it, so that nothing lies
    over ⋯ and the badges stay beside it or end under it."""
    key = f"hl{case.width}{case.lang}"
    make_provider(key, "Head menu provider with a name that fills the head")
    try:
        show_view(page, "system")
        head = page.locator(f".provider-panel[data-key='{key}'] > summary > .panel-head")
        head.wait_for()
        for size in (20, 24, 32):
            page.evaluate("(s) => { document.documentElement.style.fontSize = s + 'px'; }", size)
            for row, what in ((head, "the provider"), (page.locator(".role-panel[data-key='operator'] > summary > .panel-head"), "the operator role")):
                ends_by_menu(page, row, f"{what} at {size} px")
    finally:
        page.evaluate("document.documentElement.style.fontSize = ''")
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    show_view(page, "tiles")


def holds(page, panel, want):
    """The ⋯ of the head of panel opened by its click holds the items whose texts are the keys want, in their order, and nothing else; Escape closes it,
    the focus back on ⋯, and the panel is as folded as it was."""
    was = panel.evaluate("(d) => d.open")
    button = dots_button(panel, own=True)
    button.click()
    items = panel.locator(":scope > summary > details.dots .menu-items button")
    items.first.wait_for(state="visible")
    got, texts = items.all_inner_texts(), page.evaluate("(keys) => keys.map((k) => t(k))", want)
    assert got == texts, f"the menu holds {texts}, not {got}"
    assert panel.evaluate("(d) => d.open") == was, "a click in the menu does not fold or open the panel"
    page.keyboard.press("Escape")
    items.first.wait_for(state="hidden")
    assert button.evaluate("(b) => b === document.activeElement"), "Escape gives the focus back to ⋯"


def at_top_right(page, case, panel, what):
    """⋯ at the top right of the head of panel, its head in the column before it, and the page without a horizontal scroll."""
    got = panel.evaluate(HEAD)
    assert got["grid"] and got["head"] and got["right"] < 1.5 and got["top"] < 2, f"{what}: ⋯ top right: {got}"
    assert scroll_width(page) <= case.width, f"{what}: no horizontal scroll"


def under(page, panel_sel, box_sel, what):
    """The box floats from ⋯ of the head of panel_sel."""
    ok, got = settled(page, lambda: page.evaluate(BOX_UNDER, [panel_sel, box_sel]), lambda g: g["below"] and g["right"])
    assert ok, f"{what}: under ⋯: {got}"


def requests_of(page, method, tail):
    """The page's requests of method whose URL has tail in its path, collected from now on, as a list of (path in the API, body)."""
    seen = []
    page.on("request", lambda r: seen.append((r.url.split("/api/v1", 1)[1], r.post_data_json if r.post_data else None))
            if r.method == method and tail in r.url.split("?")[0] else None)
    return seen


def make_provider(key, name):
    """A provider the test makes, off, gone first where a run before left it; the test removes it again."""
    undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    api_call("POST", "api/v1/providers", {"key": key, "name": name, "issuer": "https://issuer.example.org", "client_id": "x", "enabled": False})


def make_role(key, users=()):
    """A role of read alone the test makes, gone first where a run before left it, with a user each of users: the users first, then the role."""
    for name in users:
        remove_user(name)
    remove_role(key)
    api_call("POST", "api/v1/roles", {"key": key, "capabilities": ["read"]})
    for name in users:
        api_call("POST", "api/v1/users", {"name": name, "role": key, "password": OPERATOR_PASSWORD})


@pytest.mark.fresh_session
def test_a_providers_remove_is_in_its_head_menu(page, case):
    """Two providers, the first with a long name: ⋯ top right of each head
    and holding Remove alone, which the form's footer has no more. Remove
    from a closed panel opens it and asks under ⋯, which Cancel and Escape
    give the focus back to; a held-down Enter that opened the question
    presses nothing; Enter sends the DELETE once, and the panel gone, the
    focus is on the next panel's ⋯, and with the last one gone, on Add a
    provider."""
    first = f"hd{case.width}{case.lang}a"
    second = f"hd{case.width}{case.lang}b"
    make_provider(first, "Head menu provider whose long name wraps")
    make_provider(second, "Second provider")
    sent = requests_of(page, "DELETE", "/providers/")
    try:
        show_view(page, "system")
        one, two = (page.locator(f".provider-panel[data-key='{k}']") for k in (first, second))
        one.wait_for()
        two.wait_for()
        order = page.evaluate("[...document.querySelectorAll('.provider-panel')].map((p) => p.dataset.key)")
        assert order.index(first) < order.index(second), f"the providers' order: {order}"
        for k, panel in ((first, one), (second, two)):
            at_top_right(page, case, panel, f"the provider {k}")
            assert panel.locator(".provider-form .remove-provider").count() == 0, "no Remove in the form's footer"
            assert not panel.evaluate("(d) => d.open"), "the panel is folded"
        holds(page, one, ["providers.remove"])
        named_buttons(page, "the providers' list")

        # Remove from the closed panel: it opens, the question floats from ⋯
        choose_dots(one, ".remove-provider", own=True)
        box = one.locator(".confirm-box")
        box.wait_for()
        assert one.evaluate("(d) => d.open"), "the item opens the panel"
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the focus on the action"
        under(page, f".provider-panel[data-key='{first}']", ".provider-panel[data-key='%s'] .confirm-box" % first, "Remove")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        box.locator(".confirm-no").click()
        box.wait_for(state="detached")
        assert has_focus(page, dots_of(first, "provider-panel")), "Cancel gives the focus back to ⋯"
        choose_dots(one, ".remove-provider", own=True)
        box.wait_for()
        page.keyboard.press("Escape")
        box.wait_for(state="detached")
        assert has_focus(page, dots_of(first, "provider-panel")), "Escape gives the focus back to ⋯"
        assert sent == [], f"nothing sent by Cancel or Escape: {sent}"

        # the item chosen by the keys, Enter held down: the question that opens presses nothing
        page.locator(dots_of(first, "provider-panel")).focus()
        page.keyboard.press("ArrowDown")
        assert wait_until(page, "document.activeElement.classList.contains('remove-provider')", 5), "ArrowDown opens ⋯ on Remove"
        page.keyboard.down("Enter")
        box.wait_for()
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the question has the focus on its action"
        page.keyboard.down("Enter")  # the key still held: a repeat
        page.keyboard.up("Enter")
        frames(page)
        assert sent == [] and box.is_visible(), f"a held Enter presses nothing: {sent}"

        # Enter on its action sends once; the panel gone, the focus on the next panel's ⋯
        page.keyboard.press("Enter")
        assert wait_until(page, f"!document.querySelector(\".provider-panel[data-key='{first}']\")", 5), "the provider removed"
        assert [u for u, _ in sent] == [f"/providers/{first}"], f"one DELETE: {sent}"
        assert wait_until(page, "document.activeElement === document.querySelector(%r)" % dots_of(second, "provider-panel"), 5), \
            "the focus on the next panel's ⋯"

        # the last of them: the focus on the card's ⋯, which holds Add a provider
        choose_dots(two, ".remove-provider", own=True)
        two.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".provider-panel[data-key='{second}']\")", 5), "the second removed"
        assert wait_until(page, "document.activeElement === document.querySelector(%r)" % (CARD_DOTS % "sys-providers"), 5), \
            "the focus on the card's ⋯"
    finally:
        for k in (first, second):
            undo(f"the provider {k}", lambda k=k: api_call("DELETE", f"api/v1/providers/{k}"))
    show_view(page, "tiles")


def test_a_panel_that_goes_with_its_menu_open_leaves_the_focus_on_the_next(page, case):
    """The ⋯ of a provider's head open, the provider removed at the server
    and the list read again (the page shown again, as a poll or a change
    from another browser brings it): the panel and its box are gone, and the
    focus is on the next panel's ⋯."""
    first = f"hg{case.width}{case.lang}a"
    second = f"hg{case.width}{case.lang}b"
    make_provider(first, "First")
    make_provider(second, "Second")
    try:
        show_view(page, "system")
        one, two = (page.locator(f".provider-panel[data-key='{k}']") for k in (first, second))
        one.wait_for()
        two.wait_for()
        order = page.evaluate("[...document.querySelectorAll('.provider-panel')].map((p) => p.dataset.key)")
        assert order.index(first) < order.index(second), f"the providers' order: {order}"
        dots_button(one, own=True).click()
        one.locator(":scope > summary .menu-items button").first.wait_for(state="visible")
        api_call("DELETE", f"api/v1/providers/{first}")
        page.evaluate("document.dispatchEvent(new CustomEvent('viewshown', { detail: 'system' }))")
        assert wait_until(page, f"!document.querySelector(\".provider-panel[data-key='{first}']\")", 5), "the panel is gone"
        answered(page)
        assert page.locator("details.menu[open]").count() == 0, "no menu is left open, and no box"
        assert wait_until(page, "document.activeElement === document.querySelector(%r)" % dots_of(second, "provider-panel"), 5), \
            "the focus on the next panel's ⋯"
    finally:
        for k in (first, second):
            undo(f"the provider {k}", lambda k=k: api_call("DELETE", f"api/v1/providers/{k}"))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_roles_menu_holds_disable_enable_and_remove(page, case, after_pages):
    """The owner role has no ⋯, a built-in one holds Disable alone, a role
    nobody has Disable and Remove, one with a user Disable alone; none has
    them in the form's footer. Disable and Enable of a role nobody has send
    at once; Remove asks, and Cancel sends nothing. Disable of a role with
    a user asks as a warning, which Cancel and Escape give the focus back to
    ⋯, a held-down Enter that opened it presses nothing and Enter presses
    the action once; Enable asks nothing."""
    plain, used, who = f"hr{case.width}{case.lang}p", f"hr{case.width}{case.lang}u", f"hr-{case.width}-{case.lang}"
    make_role(plain)
    make_role(used, [who])
    puts = requests_of(page, "PUT", "/disabled")
    deletes = requests_of(page, "DELETE", "/roles/")
    try:
        show_view(page, "system")
        owner, builtin, mine, busy = (page.locator(f".role-panel[data-key='{k}']") for k in ("owner", "viewer", plain, used))
        for panel in (owner, builtin, mine, busy):
            panel.wait_for()
        assert owner.locator(":scope > summary details.dots").count() == 0, "the owner role has no ⋯"
        for k, panel in (("viewer", builtin), (plain, mine), (used, busy)):
            at_top_right(page, case, panel, f"the role {k}")
            assert panel.locator(".role-form .disable-role, .role-form .remove-role").count() == 0, "no Disable or Remove in the form's footer"
        holds(page, builtin, ["roles.disable"])
        holds(page, mine, ["roles.disable", "roles.remove"])
        holds(page, busy, ["roles.disable"])
        named_buttons(page, "the roles' list")

        # a role nobody has: Disable and Enable send at once, and open the panel
        choose_dots(mine, ".disable-role", own=True)
        assert wait_until(page, f"document.querySelector(\".role-panel[data-key='{plain}'] > summary .flag.bad, .role-panel[data-key='{plain}'] > summary .panel-badges\")"
                                f".textContent.includes(t('roles.disabled'))", 5), "disabled, and its head says so"
        assert mine.locator(".confirm-box").count() == 0 and mine.evaluate("(d) => d.open"), "no question, the panel open"
        assert [b for _, b in puts] == [{"disabled": True}], f"one PUT, disabling: {puts}"
        holds(page, mine, ["roles.enable", "roles.remove"])
        choose_dots(mine, ".disable-role", own=True)
        assert wait_until(page, f"!document.querySelector(\".role-panel[data-key='{plain}'] > summary .panel-badges\").textContent.includes(t('roles.disabled'))", 5), \
            "enabled again"
        assert [b for _, b in puts] == [{"disabled": True}, {"disabled": False}] and mine.locator(".confirm-box").count() == 0, f"Enable asks nothing: {puts}"

        # Remove asks; Cancel sends nothing
        choose_dots(mine, ".remove-role", own=True)
        box = mine.locator(".confirm-box")
        box.wait_for()
        under(page, f".role-panel[data-key='{plain}']", ".role-panel[data-key='%s'] .confirm-box" % plain, "Remove")
        box.locator(".confirm-no").click()
        box.wait_for(state="detached")
        assert has_focus(page, dots_of(plain, "role-panel")) and deletes == [], f"Cancel: the focus on ⋯, nothing sent: {deletes}"

        # Disable of a role with a user asks, as a warning
        before = len(puts)
        choose_dots(busy, ".disable-role", own=True)
        box = busy.locator(".confirm-box")
        box.wait_for()
        assert "confirm-warning" in (box.get_attribute("class") or ""), "a warning"
        assert box.locator(".confirm-text").inner_text() == page.evaluate("(k) => t('roles.disableConfirm', { role: k })", used), "its text names the role"
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the focus on the action"
        under(page, f".role-panel[data-key='{used}']", ".role-panel[data-key='%s'] .confirm-box" % used, "Disable")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        box.locator(".confirm-no").click()
        box.wait_for(state="detached")
        assert has_focus(page, dots_of(used, "role-panel")), "Cancel gives the focus back to ⋯"
        choose_dots(busy, ".disable-role", own=True)
        box.wait_for()
        page.keyboard.press("Escape")
        box.wait_for(state="detached")
        assert has_focus(page, dots_of(used, "role-panel")) and len(puts) == before, f"Escape: the focus on ⋯, nothing sent: {puts}"
        page.locator(dots_of(used, "role-panel")).focus()
        page.keyboard.press("ArrowDown")
        assert wait_until(page, "document.activeElement.classList.contains('disable-role')", 5), "ArrowDown opens ⋯ on Disable"
        page.keyboard.down("Enter")
        box.wait_for()
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the question has the focus on its action"
        page.keyboard.down("Enter")  # still held: a repeat
        page.keyboard.up("Enter")
        frames(page)
        assert len(puts) == before and box.is_visible(), f"a held Enter presses nothing: {puts}"
        page.keyboard.press("Enter")
        assert wait_until(page, f"document.querySelector(\".role-panel[data-key='{used}'] > summary .panel-badges\").textContent.includes(t('roles.disabled'))",
                          5), "disabled"
        assert [b for _, b in puts[before:]] == [{"disabled": True}], f"Enter pressed the action once: {puts}"
        box.wait_for(state="detached")
        assert wait_until(page, "document.activeElement === document.querySelector(%r)" % dots_of(used, "role-panel"), 5), "the focus on ⋯"

        # Enable of it asks nothing
        choose_dots(busy, ".disable-role", own=True)
        assert wait_until(page, f"!document.querySelector(\".role-panel[data-key='{used}'] > summary .panel-badges\").textContent.includes(t('roles.disabled'))", 5), \
            "enabled again"
        assert busy.locator(".confirm-box").count() == 0 and [b for _, b in puts[before:]] == [{"disabled": True}, {"disabled": False}], f"no question: {puts}"
    finally:
        after_pages(lambda: remove_user(who), lambda: remove_role(plain), lambda: remove_role(used))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_roles_question_of_those_it_affects_floats_from_the_menu(page, case, watch):
    """Enable of a disabled role that makes users need a second factor
    (the server's refusal 2fa_affects, stubbed) asks who would need one, in
    a box under ⋯; Cancel changes nothing and gives the focus back to ⋯,
    Yes sends the change again, confirmed."""
    key = f"hs{case.width}{case.lang}"
    make_role(key)
    api_call("PUT", f"api/v1/roles/{key}/disabled", {"disabled": True})
    sent = requests_of(page, "PUT", f"/roles/{key}/disabled")
    refusal = {"error": "this makes users need a second factor who have none", "code": "2fa_affects", "others": 0,
               "affected": [{"name": "stub-user", "display": "Stub User", "never_signed_in": True}]}

    def refuse(route):
        if "second_factor=confirmed" in route.request.url:
            route.fallback()
        else:
            route.fulfill(status=409, content_type="application/json", body=json.dumps(refusal))

    pattern = f"**/api/v1/roles/{key}/disabled*"
    watch.expected += [(f"/roles/{key}/disabled", 409)]
    routed = safe_route(page, pattern, refuse)
    try:
        show_view(page, "system")
        panel = page.locator(f".role-panel[data-key='{key}']")
        panel.wait_for()
        assert not panel.evaluate("(d) => d.open"), "the panel is folded"
        choose_dots(panel, ".disable-role", own=True)
        ask = panel.locator(".affected-ask")
        ask.wait_for()
        assert panel.evaluate("(d) => d.open"), "the item opens the panel"
        assert "Stub User" in ask.locator(".affected-list").inner_text(), "who would need a factor"
        under(page, f".role-panel[data-key='{key}']", ".role-panel[data-key='%s'] .affected-ask" % key, "the question")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        ask.locator(".confirm-no").click()
        ask.wait_for(state="detached")
        assert has_focus(page, dots_of(key, "role-panel")), "Cancel gives the focus back to ⋯"
        assert panel.locator("> summary .panel-badges").inner_text().count(page.evaluate("t('roles.disabled')")) == 1, "still disabled"
        choose_dots(panel, ".disable-role", own=True)
        ask.wait_for()
        ask.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".role-panel[data-key='{key}'] > summary .panel-badges\").textContent.includes(t('roles.disabled'))", 5), \
            "enabled once confirmed"
        assert [u for u, _ in sent].count(f"/roles/{key}/disabled?second_factor=confirmed") == 1, f"sent again, confirmed: {sent}"
    finally:
        page.unroute(pattern, routed)
        remove_role(key)
    show_view(page, "tiles")


def test_a_role_without_roles_disable_sees_what_it_may(new_context, case, watch, guard, after_pages):
    """A role with roles but not roles.disable: a built-in role has no ⋯ for
    it (it holds neither Disable nor Remove), a role nobody has holds Remove
    alone."""
    limited, plain, who = f"hl{case.width}{case.lang}", f"hl{case.width}{case.lang}p", f"hl-{case.width}-{case.lang}"
    make_role(plain)
    remove_user(who)
    remove_role(limited)
    api_call("POST", "api/v1/roles", {"key": limited, "capabilities": ["read", "roles"]})
    api_call("POST", "api/v1/users", {"name": who, "role": limited, "password": OPERATOR_PASSWORD})
    try:
        page = own_page(new_context, guard, watch, ready="card")
        sign_in(page, who, OPERATOR_PASSWORD)
        show_view(page, "system")
        panel = page.locator(f".role-panel[data-key='{plain}']")
        panel.wait_for()
        assert page.locator(".role-panel[data-key='viewer']").count() == 1, "the built-in roles are listed"
        assert page.locator(".role-panel[data-key='viewer'] > summary details.dots").count() == 0, "a built-in role: nothing to offer, no ⋯"
        assert page.locator(".role-panel[data-key='owner'] > summary details.dots").count() == 0, "the owner role: no ⋯"
        holds(page, panel, ["roles.remove"])
    finally:
        after_pages(lambda: remove_user(who), lambda: remove_role(limited), lambda: remove_role(plain))


def test_a_panel_of_a_role_that_goes_with_its_menu_open(page, case):
    """A role's ⋯ open, the role removed at the server, the list read
    again: its panel and box are gone, the focus on the next panel's ⋯."""
    first, second = f"hh{case.width}{case.lang}a", f"hh{case.width}{case.lang}b"
    make_role(first)
    make_role(second)
    try:
        show_view(page, "system")
        one, two = (page.locator(f".role-panel[data-key='{k}']") for k in (first, second))
        one.wait_for()
        two.wait_for()
        order = page.evaluate("[...document.querySelectorAll('.role-panel')].map((p) => p.dataset.key)")
        assert order.index(first) < order.index(second), f"the roles' order: {order}"
        dots_button(one, own=True).click()
        one.locator(":scope > summary .menu-items button").first.wait_for(state="visible")
        api_call("DELETE", f"api/v1/roles/{first}")
        page.evaluate("document.dispatchEvent(new CustomEvent('viewshown', { detail: 'system' }))")
        assert wait_until(page, f"!document.querySelector(\".role-panel[data-key='{first}']\")", 5), "the panel is gone"
        answered(page)
        assert page.locator("details.menu[open]").count() == 0, "no menu is left open, and no box"
        assert wait_until(page, "document.activeElement === document.querySelector(%r)" % dots_of(second, "role-panel"), 5), \
            "the focus on the next panel's ⋯"
    finally:
        remove_role(first)
        remove_role(second)
    show_view(page, "tiles")


def test_an_integrations_revoke_is_in_its_head_menu(page, case):
    """An integration (stubbed, so that nothing is revoked): ⋯ top right of
    its head holding Revoke alone, which the panel's end has no more, and
    none in a waiting request's head, whose Refuse stays beside Approve.
    Revoke from the closed panel opens it, reads its users and asks under
    ⋯; Cancel and Escape give the focus back to ⋯; Yes revokes, and the
    integration stays listed. A panel that goes while its menu is open
    leaves the focus on its card's title."""
    stub_integrations(page)
    gone = {"yes": False}
    reads_of(page).change("**/api/v1/integrations", lambda body: [r for r in body if not (gone["yes"] and r["uuid"] == GUARD_IG)])
    deletes = requests_of(page, "DELETE", f"/integrations/{GUARD_IG}")
    show_view(page, "system")
    panel = page.locator(f".integration-panel[data-uuid='{GUARD_IG}']")
    request = page.locator(f".integration-request[data-uuid='{GUARD_REQ}']")
    panel.wait_for()
    request.wait_for()
    assert not panel.evaluate("(d) => d.open"), "the panel is folded"
    at_top_right(page, case, panel, "the integration")
    assert request.locator(":scope > summary details.dots").count() == 0, "a request's head has no ⋯"
    assert request.locator(".refuse-integration").count() == 1 and request.locator(".approve-integration").count() == 1, "Refuse stays beside Approve"
    assert panel.locator(".integration-body .revoke-integration").count() == 0, "no Revoke at the panel's end"
    holds(page, panel, ["integrations.revoke"])

    # Revoke from the closed panel: it opens and reads its users, the question floats from ⋯
    with page.expect_request(lambda r: r.method == "GET" and r.url.split("?")[0].endswith(f"/api/v1/integrations/{GUARD_IG}")):
        choose_dots(panel, ".revoke-integration", own=True)
    box = panel.locator(".confirm-box")
    box.wait_for()
    assert panel.evaluate("(d) => d.open"), "the item opens the panel"
    panel.locator(".integration-user").first.wait_for()
    assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the focus on the action"
    under(page, f".integration-panel[data-uuid='{GUARD_IG}']", ".integration-panel[data-uuid='%s'] .confirm-box" % GUARD_IG, "Revoke")
    assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
    box.locator(".confirm-no").click()
    box.wait_for(state="detached")
    assert has_focus(page, dots_of(GUARD_IG, "integration-panel", "uuid")), "Cancel gives the focus back to ⋯"
    choose_dots(panel, ".revoke-integration", own=True)
    box.wait_for()
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    assert has_focus(page, dots_of(GUARD_IG, "integration-panel", "uuid")) and deletes == [], f"Escape: the focus on ⋯, nothing sent: {deletes}"
    choose_dots(panel, ".revoke-integration", own=True)
    box.wait_for()
    box.locator(".confirm-yes").click()
    assert wait_until(page, "document.getElementById('integrations-msg').classList.contains('ok')", 5), "revoked"
    assert len(deletes) == 1 and panel.count() == 1, f"one DELETE, the integration still listed: {deletes}"

    # a panel that goes with its menu open: the focus on its card's title
    dots_button(panel, own=True).click()
    panel.locator(":scope > summary .menu-items button").first.wait_for(state="visible")
    gone["yes"] = True
    page.evaluate("document.dispatchEvent(new CustomEvent('viewshown', { detail: 'system' }))")
    assert wait_until(page, f"!document.querySelector(\".integration-panel[data-uuid='{GUARD_IG}']\")", 5), "the panel is gone"
    answered(page)
    assert page.locator("details.menu[open]").count() == 0, "no menu is left open, and no box"
    assert wait_until(page, "document.activeElement === document.querySelector('#sys-integrations-h .section-fold')", 5), "the focus on the card's title"
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_last_provider_removed_with_the_add_form_open_leaves_the_focus_on_the_cards_menu(page, case):
    """The new provider's form is shown, opened from the card's ⋯: the last
    provider's panel that Yes removes leaves the focus on the card's ⋯,
    which stays while the form is shown."""
    key = f"hf{case.width}{case.lang}"
    make_provider(key, "The only one")
    try:
        show_view(page, "system")
        panel = page.locator(f".provider-panel[data-key='{key}']")
        panel.wait_for()
        card_dots(page, "sys-providers", "#provider-add")
        page.locator("#provider-new input").first.wait_for(state="visible")
        assert card_dots(page, "sys-providers").is_visible(), "the card's ⋯ stays while the form is shown"
        choose_dots(panel, ".remove-provider", own=True)
        panel.locator(".confirm-yes").click()
        assert wait_until(page, f"!document.querySelector(\".provider-panel[data-key='{key}']\")", 5), "the provider removed"
        assert wait_until(page, "document.activeElement === document.querySelector(%r)" % (CARD_DOTS % "sys-providers"), 5), "the focus on the card's ⋯"
    finally:
        undo(f"the provider {key}", lambda: api_call("DELETE", f"api/v1/providers/{key}"))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_disable_question_acts_on_the_role_it_asked_about(page, case, after_pages):
    """Disable asking for a role with a user, the role disabled elsewhere
    meanwhile and the list read again: the question stays, and its Yes
    sends disabled, as it said, once; it does not turn the role the other
    way, as the button of the role's state would."""
    key, who = f"hq{case.width}{case.lang}", f"hq-{case.width}-{case.lang}"
    make_role(key, [who])
    puts = requests_of(page, "PUT", f"/roles/{key}/disabled")
    badge = f"document.querySelector(\".role-panel[data-key='{key}'] > summary .panel-badges\").textContent.includes(t('roles.disabled'))"
    try:
        show_view(page, "system")
        panel = page.locator(f".role-panel[data-key='{key}']")
        panel.wait_for()
        choose_dots(panel, ".disable-role", own=True)
        box = panel.locator(".confirm-box")
        box.wait_for()
        api_call("PUT", f"api/v1/roles/{key}/disabled", {"disabled": True})
        page.evaluate("document.dispatchEvent(new CustomEvent('viewshown', { detail: 'system' }))")
        assert wait_until(page, badge, 5), "the list read again says the role is disabled"
        assert box.is_visible(), "the question stays"
        box.locator(".confirm-yes").click()
        ok, got = settled(page, lambda: [b for _, b in puts], lambda b: len(b) >= 1)
        assert ok and got == [{"disabled": True}], f"Yes sends disabled once: {got}"
        answered(page)
        stored = next(r for r in api_call("GET", "api/v1/roles")["roles"] if r["key"] == key)
        assert stored.get("disabled") is True, f"the role is still disabled: {stored}"
        assert wait_until(page, badge, 5), "and the page says so"
    finally:
        after_pages(lambda: remove_user(who), lambda: remove_role(key))
    show_view(page, "tiles")


@pytest.mark.fresh_session
def test_a_choice_in_the_menu_replaces_the_question_that_is_shown(page, case, after_pages):
    """Disable asking for a role with a user, the user gone meanwhile
    and the list read again, so that the role offers Remove: Remove chosen
    in ⋯ asks Remove's question, in its words, one box, and Cancel sends
    nothing."""
    key, who = f"hw{case.width}{case.lang}", f"hw-{case.width}-{case.lang}"
    make_role(key, [who])
    sent = requests_of(page, "PUT", "/disabled") + requests_of(page, "DELETE", "/roles/")
    try:
        show_view(page, "system")
        panel = page.locator(f".role-panel[data-key='{key}']")
        panel.wait_for()
        choose_dots(panel, ".disable-role", own=True)
        box = panel.locator(".confirm-box")
        box.wait_for()
        assert box.locator(".confirm-text").inner_text() == page.evaluate("(k) => t('roles.disableConfirm', { role: k })", key), "Disable's question"
        api_call("DELETE", f"api/v1/users/{who}")
        page.evaluate("document.dispatchEvent(new CustomEvent('viewshown', { detail: 'system' }))")
        assert wait_until(page, f"document.querySelector(\".role-panel[data-key='{key}'] > summary .panel-badges\").textContent.includes(tn('roles.users', 0))", 5), \
            "the role has no user in the list read again"
        choose_dots(panel, ".remove-role", own=True)
        want = page.evaluate("(k) => t('roles.removeConfirm', { role: k })", key)
        assert wait_until(page, f"document.querySelector(\".role-panel[data-key='{key}'] .confirm-text\")?.textContent === {json.dumps(want)}", 5), \
            "Remove's question, in its words"
        assert panel.locator(".confirm-box").count() == 1, "one question"
        panel.locator(".confirm-no").click()
        panel.locator(".confirm-box").wait_for(state="detached")
        assert sent == [], f"Cancel sends nothing: {sent}"
    finally:
        after_pages(lambda: remove_user(who), lambda: remove_role(key))
    show_view(page, "tiles")


def test_a_disable_sent_from_the_menu_holds_the_forms_buttons(page, case):
    """While Disable of a role nobody has is sent, the form's Save and
    Reset are off, as they are while its Remove is sent."""
    key = f"hb{case.width}{case.lang}"
    make_role(key)
    pattern = f"**/api/v1/roles/{key}/disabled*"
    held, sent = [], []
    try:
        show_view(page, "system")
        panel = page.locator(f".role-panel[data-key='{key}']")
        panel.wait_for()
        panel.locator("> summary .panel-name").click()
        panel.locator("input[name=name]").fill("A changed name")
        save, reset = panel.locator(".role-form button[type=submit]"), panel.locator(".role-form .form-reset")
        assert save.is_enabled() and reset.is_enabled(), "a changed form can be saved and reset"
        hold(page, pattern, "PUT", held, sent)
        choose_dots(panel, ".disable-role", own=True)
        assert wait_held(page, held), "Disable is sent"
        assert save.is_disabled() and reset.is_disabled(), "Save and Reset are off while it is sent"
    finally:
        unhold(page, pattern, held)
        remove_role(key)
    show_view(page, "tiles")
