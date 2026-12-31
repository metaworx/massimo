# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""A Cube's actions in the menu ⋯ of its panel's head (ui/src/cubes/Actions.tsx,
Panel.tsx; AP Dropdowns v1.3, Block 12), on Cube settings and in System
settings → Cubes alike: one ⋯, the head's right-most item, right of the
problems pill, top right at 390 px as well (D28-B; D28-A had it left of the
pill), holding Pair a device, Set the clocks, Refresh the Cube,
Search again (while the Cube is not connected; AP HomePage v1.0, Block 4),
Repair…, a separator and Reboot the Cube and Remove, each where the role
holds what it needs; the body's row of buttons is gone. The pill is the
last item of the name's box, at its right end, on a line of its own under
the name where it does not fit beside it, and ⋯ stays at the head's top
right whatever wraps (AP Dropdowns v1.4, Block 15, D39-E). A click in ⋯ or in
its box, or in a question, folds nothing. The three questions float from ⋯
with the list's fold as it was: Cancel and Escape give the focus back to it,
a held-down Enter that opened one presses nothing and Enter presses the
action once. Pair a device and Repair… open the panel and show their part in
its body, the time takes the focus, and ⋯ takes it where the form, the run or
the repairs' box ends. Refresh turns ⋯. A Cube that Remove takes away, or
that goes with its menu open, leaves the focus on the next Cube's ⋯. The
radio, the Cube's pairing and its repairs are stubbed or only read: nothing
is sent to the fake Cube by these tests."""
import json
from datetime import datetime, timedelta, timezone

import pytest

from conftest import api_call
from helpers import (pick_page_cube, ends_by_menu, CUBES, answered, boxes, choose_dots, dots_button, frames, has_focus, hold, load_cubes, released, safe_route, scroll_width, settled,
                     show_view, stub_me, undo, unhold, wait_held, wait_until)

SERIAL = "KEQ0000100"
SECOND = "KEQ0000200"
PANELS = {"list": f"#cubes-list .cube-panel[data-serial='{SERIAL}']", "page": "#cube-page .cube-panel"}
OWN_DOTS = " > summary > details.dots"
# What the menu holds for the owner, in its order: the classes of its items, a separator '-'.
ALL = ["pair-open", "cube-clock-btn", "cube-refresh-btn", "repair-open", "-", "cube-reboot-btn", "remove-cube"]
TEXTS = {"pair-open": "pairing.open", "cube-clock-btn": "cubes.setClocks", "cube-refresh-btn": "cubes.refresh", "repair-open": "repair.open",
         "cube-reboot-btn": "cubes.reboot", "remove-cube": "cubes.remove"}
# The roles that hold some of the actions, and what ⋯ then holds.
ROLES = [
    (["read", "pair"], ["pair-open"]),
    (["read", "cubes"], ["cube-clock-btn", "-", "remove-cube"]),
    (["read", "pair", "restart", "repair"], ["pair-open", "cube-refresh-btn", "repair-open"]),
    (["read", "pair", "cubes.reboot"], ["pair-open", "-", "cube-reboot-btn"]),
    (["read", "roles", "restart", "repair"], ["cube-refresh-btn", "repair-open"]),
    (["read", "roles", "cubes.reboot"], ["cube-reboot-btn"]),
    (["read", "roles"], None),
]
# The questions: the item, what it sends, whether it warns.
QUESTIONS = [("cube-clock-btn", "POST", f"**/api/v1/cubes/{SERIAL}/clock", False), ("cube-reboot-btn", "POST", f"**/api/v1/cubes/{SERIAL}/reboot", True),
             ("remove-cube", "DELETE", f"**/api/v1/cubes/{SERIAL}", True)]


def panel_at(page, where):
    """The Cube's panel on Cube settings (page) or in System settings → Cubes (list), where its fold is closed."""
    show_view(page, "cube" if where == "page" else "system")
    panel = page.locator(PANELS[where])
    panel.wait_for(state="visible")
    return panel


def menu_of(panel):
    """The items of the panel's ⋯ in their order: the class of each, '-' for the separator, read as the DOM has them."""
    return panel.locator(":scope" + OWN_DOTS + " .menu-items").evaluate("(b) => [...b.children].map((e) => e.tagName === 'HR' ? '-' : e.className)")


def under_dots(page, dots, box, what):
    """The box lies under ⋯, its right edge in line with ⋯'s or, where the window has no room for that, 16 px from the window's left."""
    ok, got = settled(page, lambda: boxes(page, dots, box), lambda g: g[1]["y"] >= g[0]["y"] + g[0]["height"] - 1
                      and (abs(g[1]["x"] + g[1]["width"] - g[0]["x"] - g[0]["width"]) <= 1.5 or g[1]["x"] <= 16.5))
    assert ok, f"{what}: under ⋯: {got}"


@pytest.mark.parametrize("where", ["list", "page"])
def test_a_cubes_actions_are_in_a_menu_in_its_head(page, case, where):
    """For the owner: ⋯ holds the six items in the plan's order with a
    separator before Reboot, the right-most item of the head, right of the
    pill and at its top right, at 390 px too, and the body has no row of
    buttons; the pill is in the name's box and comes before ⋯ in the
    markup, so that the Tab key goes as the head is drawn, and it is left
    of ⋯ or under it (it may be on a line of its own, AP HomePage v1.0,
    Block 2); Tab from the pill goes to ⋯. A click in its box, on its padding, folds
    nothing; Escape gives ⋯ the focus."""
    panel = panel_at(page, where)
    button = dots_button(panel, own=True)
    pill = panel.locator(":scope > summary .cube-pill")
    head = panel.locator(":scope > summary")
    d, p, h = boxes(page, button, pill, head)
    ends_by_menu(page, panel.locator(":scope > summary .cube-head-who"), "the pill")
    assert d["y"] < h["y"] + 12, f"⋯ at the top of the head: {d} {h}"
    assert abs(d["x"] + d["width"] - h["x"] - h["width"]) < 2, f"⋯ at the head's right end: {d} {h}"
    right = head.evaluate(
        "(s) => Math.max(...[...s.children].filter((e) => e.matches('.cube-head-who, details.dots')).map((e) => e.getBoundingClientRect().right))")
    assert right <= d["x"] + d["width"] + 1, f"nothing of the head right of ⋯: {right} {d}"
    assert pill.evaluate("(e) => e.parentElement.matches('.cube-head-who') && e === e.parentElement.lastElementChild"), "the pill the last item of the name's box"
    assert pill.evaluate("(e) => !!(e.compareDocumentPosition(e.closest('summary').querySelector(':scope > details.dots')) & Node.DOCUMENT_POSITION_FOLLOWING)"), \
        "the pill before ⋯ in the markup, the Tab order"
    panel.locator(":scope > summary .cube-pill .problems-sum").focus()
    page.keyboard.press("Tab")
    assert has_focus(page, PANELS[where] + OWN_DOTS + " > summary"), "Tab goes from the pill to ⋯"
    assert scroll_width(page) <= case.width, "no horizontal scroll"
    assert panel.locator(".cube-actions, .cube-refresh, .cube-reboot, .cube-clock, .cube-remove, .cube-repair").count() == 0, "no row of buttons in the body"
    assert menu_of(panel) == ALL, f"the menu: {menu_of(panel)}"
    was = panel.evaluate("(d) => d.open")
    button.click()
    box = panel.locator(":scope" + OWN_DOTS + " .menu-items")
    box.wait_for(state="visible")
    assert not panel.evaluate("(d) => d.open") or where == "page", "a click on ⋯ opens the menu alone, in the list's fold too"
    got = box.locator("button").all_inner_texts()
    assert got == page.evaluate("(keys) => keys.map((k) => t(k))", [TEXTS[c] for c in ALL if c != "-"]), f"the items' texts: {got}"
    page.keyboard.press("Escape")
    box.wait_for(state="hidden")
    assert has_focus(page, PANELS[where] + OWN_DOTS + " > summary"), "Escape gives the focus back to ⋯"
    button.click()
    box.wait_for(state="visible")
    box.click(position={"x": 3, "y": 3})  # its padding
    box.locator("hr").click(force=True)
    frames(page)
    assert panel.evaluate("(d) => d.open") == was and box.is_visible(), "a click in the box folds nothing and keeps it open"
    page.keyboard.press("Escape")
    box.wait_for(state="hidden")
    assert panel.evaluate("(d) => d.open") == was, "the panel as it was"
    show_view(page, "tiles")


# A Cube with a name long enough to wrap on a phone and several problems, as the
# Cubes' list gives one: its link held back, three devices each with a fault of
# its own, and a proxy that does not listen, so that the pile has most of its
# icons.
LONG_NAME = "A Cube with a name long enough to wrap its head on a phone"
SEVERAL = {"connected": False, "link": {"state": "stale", "since": "2026-11-13T21:41:24+01:00"},
           "problems": [{"rf_address": rf, "type": "radiator_thermostat", "name": name, "room": "Kitchen", "serial": serial, "reported": True,
                         "state": dict({"error": False, "battery_low": False, "link_error": False}, **fault)}
                        for rf, name, serial, fault in [("0a0101", "Radiator one", "MEQ0000101", {"error": True}),
                                                        ("0a0102", "Radiator two", "MEQ0000102", {"battery_low": True}),
                                                        ("0a0103", "Radiator three", "MEQ0000103", {"link_error": True})]],
           "proxy_failing": [{"addr": "0.0.0.0:62910", "error": "in use"}]}

# The head's boxes at one moment: the head, the name's box and what is in it, the pile,
# ⋯, and the page's width.
HEAD_LOOK = """(sel) => {
  const s = document.querySelector(sel + " > summary");
  const r = (e) => e.getBoundingClientRect().toJSON();
  const who = s.querySelector(".cube-head-who");
  const pile = who.querySelector(".cube-pill");
  return { head: r(s), who: r(who), name: r(who.querySelector(".panel-name")), pile: r(pile), dots: r(s.querySelector(":scope > details.dots")),
           others: [...who.children].filter((e) => e !== pile).map(r), scroll: document.documentElement.scrollWidth };
}"""
# The open list and ⋯, and the window's width.
LIST_LOOK = """([sel, list]) => {
  const r = (e) => e.getBoundingClientRect().toJSON();
  return { list: r(document.querySelector(list)), dots: r(document.querySelector(sel + " > summary > details.dots")),
           width: document.documentElement.clientWidth };
}"""


def top_right_dots(g, width):
    """⋯ the head's right-most item at its top, the pile left of it or under it, nothing sticking out of the window."""
    return (g["dots"]["top"] < g["head"]["top"] + 12 and abs(g["dots"]["right"] - g["head"]["right"]) < 2
            and g["who"]["right"] <= g["dots"]["right"] + 1
            and (g["pile"]["right"] <= g["dots"]["left"] + 1 or g["pile"]["top"] >= g["dots"]["bottom"] - 1) and g["scroll"] <= width)


def under_the_menu(g):
    """The pile under the name and under ⋯, ending where ⋯ does."""
    return (g["pile"]["top"] >= g["name"]["bottom"] - 1 and g["pile"]["top"] >= g["dots"]["bottom"] - 1
            and abs(g["pile"]["right"] - g["dots"]["right"]) <= 1 and g["pile"]["left"] >= g["who"]["left"] - 1)


def middle(box):
    """The vertical middle of a box as getBoundingClientRect gives it."""
    return (box["top"] + box["bottom"]) / 2


def on_the_names_line(g):
    """The pile on the name's line, right of the name, just left of ⋯."""
    return (abs(middle(g["pile"]) - middle(g["name"])) <= 4 and g["pile"]["left"] >= g["name"]["right"] - 1
            and 0 <= g["dots"]["left"] - g["pile"]["right"] <= 12)


@pytest.mark.parametrize("where", ["list", "page"])
def test_a_pile_that_does_not_fit_beside_the_name_drops_under_it(page, case, reads, where):
    """AP Dropdowns v1.4, Block 15 (D39-E), for the owner: a Cube with
    several problems. On a phone, with a long name, the pile does not fit
    beside the name, serial and radio budget and is on a line of its own
    under them and under ⋯, ending where ⋯ does (AP HomePage v1.0, Block 2),
    ⋯ the head's right-most item at its top, no horizontal scroll; its list opens
    inside the window and not over ⋯. Where it fits (1100 px, the Cube's
    own name) it stays on the name's line, left of ⋯."""
    phone = case.width < 600
    reads.cube(SERIAL, **(dict(SEVERAL, name=LONG_NAME) if phone else SEVERAL))
    try:
        panel = panel_at(page, where)
        load_cubes(page)
        sel = PANELS[where]
        assert wait_until(page, f"!!document.querySelector(\"{sel} > summary .cube-pill .problems-sum .conn-sign.tone-bad\")", 5), "the pile with its problems"
        assert not phone or wait_until(page, f"document.querySelector(\"{sel} .panel-name\").textContent === {json.dumps(LONG_NAME)}", 5), "the long name"
        place = under_the_menu if phone else on_the_names_line
        ok, got = settled(page, lambda: page.evaluate(HEAD_LOOK, sel), lambda g: place(g) and top_right_dots(g, case.width))
        assert ok, f"the pile {'on a line of its own under the name' if phone else 'on the name line, at its right end'}, ⋯ right-most at the top: {got}"
        page.locator(sel + " > summary .cube-pill .problems-sum").click()
        listing = sel + " > summary .cube-pill .problems-list"
        panel.locator(":scope > summary .cube-pill .problems-list").wait_for(state="visible")
        ok, got = settled(page, lambda: page.evaluate(LIST_LOOK, [sel, listing]),
                          lambda g: g["list"]["left"] >= 0 and g["list"]["right"] <= g["width"]
                          and (g["list"]["right"] <= g["dots"]["left"] or g["list"]["left"] >= g["dots"]["right"]
                               or g["list"]["bottom"] <= g["dots"]["top"] or g["list"]["top"] >= g["dots"]["bottom"]))
        assert ok, f"the open list inside the window and not over ⋯: {got}"
        page.keyboard.press("Escape")
    finally:
        reads.clear(CUBES)
    load_cubes(page)
    show_view(page, "tiles")


@pytest.mark.cases("390-en", "390-de")
def test_a_head_without_a_menu_keeps_no_place_for_one(page, case, reads):
    """AP HomePage v1.0, Block 2: a Cube head without ⋯ (a role that holds
    none of its items) keeps no place for one, and a long name has the
    head's whole width."""
    stub_me(page, ["read", "roles"])
    try:
        reads.cube(SERIAL, name=LONG_NAME)
        page.evaluate("MassimoParts.cubes.render()")
        show_view(page, "system")
        load_cubes(page)
        sel = PANELS["list"]
        assert wait_until(page, f"document.querySelector(\"{sel} .panel-name\")?.textContent === {json.dumps(LONG_NAME)}", 5), "the long name"
        look = """(sel) => {
          const s = document.querySelector(sel + ' > summary'), who = s.querySelector('.cube-head-who');
          return { dots: !!s.querySelector('details.dots'), kept: getComputedStyle(who, '::before').content,
                   spare: who.getBoundingClientRect().width - who.querySelector('.panel-name').getBoundingClientRect().width,
                   gap: parseFloat(getComputedStyle(who).getPropertyValue('--hr-gap')) };
        }"""
        ok, got = settled(page, lambda: page.evaluate(look, sel), lambda g: not g["dots"] and g["kept"] == "none" and g["spare"] <= g["gap"] + 1)
        assert ok, f"the name at the head's whole width: {got}"
    finally:
        reads.clear(CUBES)
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    load_cubes(page)
    show_view(page, "tiles")


@pytest.mark.parametrize("caps, want", ROLES)
def test_a_role_sees_the_items_it_holds_and_no_lone_separator(page, case, caps, want):
    """⋯ holds the actions of the capabilities the role has, in the same
    order, a separator only between two groups that both hold one; a role
    that holds none has no ⋯."""
    stub_me(page, caps)
    try:
        page.evaluate("MassimoParts.cubes.render()")
        panel = page.locator(PANELS["list"])
        panel.wait_for(state="attached")
        if want is None:
            assert wait_until(page, f"document.querySelectorAll(\"{PANELS['list']} > summary details.dots\").length === 0", 5), "no ⋯"
            return
        assert wait_until(page, f"document.querySelectorAll(\"{PANELS['list']} > summary > details.dots\").length === 1", 5), "one ⋯"
        assert menu_of(panel) == want, f"the menu of {caps}: {menu_of(panel)}"
        if "cubes" in caps or "pair" in caps:
            show_view(page, "cube")
            shown = page.locator(PANELS["page"])
            shown.wait_for(state="visible")
            assert menu_of(shown) == want, f"the menu of {caps} on Cube settings: {menu_of(shown)}"
            assert scroll_width(page) <= case.width, "no horizontal scroll"
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    show_view(page, "tiles")


@pytest.mark.parametrize("where", ["list", "page"])
@pytest.mark.parametrize("item, method, pattern, warns", QUESTIONS)
def test_the_questions_float_from_the_menu(page, case, where, item, method, pattern, warns):
    """Set the clocks, Reboot and Remove ask in a box under ⋯, whose
    markup is in the head, so that the list's fold stays as it was, closed:
    a click in the question's text folds nothing. Cancel and Escape send
    nothing and give ⋯ the focus; a held-down Enter that opened the
    question presses nothing and Enter presses the action once (the request
    held, not sent on)."""
    held, sent = [], []
    hold(page, pattern, method, held, sent)
    try:
        panel = panel_at(page, where)
        was = panel.evaluate("(d) => d.open")
        dots = PANELS[where] + OWN_DOTS + " > summary"
        choose_dots(panel, "." + item, own=True)
        box = panel.locator(":scope > summary .confirm-box")
        box.wait_for()
        assert ("confirm-warning" in (box.get_attribute("class") or "")) == warns, "a warning where it removes or restarts"
        assert panel.evaluate("(d) => d.open") == was, "the fold as it was while the question is asked"
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the focus on the action"
        under_dots(page, page.locator(dots), box, "the question")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the question"
        box.locator(".confirm-text").click()
        frames(page)
        assert panel.evaluate("(d) => d.open") == was and box.is_visible(), "a click in the question's text folds nothing"
        box.locator(".confirm-no").click()
        box.wait_for(state="detached")
        assert has_focus(page, dots), "Cancel gives the focus back to ⋯"
        choose_dots(panel, "." + item, own=True)
        box.wait_for()
        page.keyboard.press("Escape")
        box.wait_for(state="detached")
        assert has_focus(page, dots) and sent == [], f"Escape: the focus on ⋯, nothing sent: {sent}"
        # the item chosen by the keys, Enter held down: the question that opens presses nothing
        page.locator(dots).focus()
        page.keyboard.press("ArrowDown")
        for _ in range(8):
            if page.evaluate("document.activeElement.classList.contains(%s)" % json.dumps(item)):
                break
            page.keyboard.press("ArrowDown")
        assert page.evaluate("document.activeElement.classList.contains(%s)" % json.dumps(item)), "the arrow keys reach the item"
        page.keyboard.down("Enter")
        box.wait_for()
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the question has the focus on its action"
        page.keyboard.down("Enter")  # still held: a repeat
        page.keyboard.up("Enter")
        frames(page)
        assert sent == [] and box.is_visible(), f"a held Enter presses nothing: {sent}"
        page.keyboard.press("Enter")
        assert wait_held(page, held), "Enter sent the request"
        frames(page)
        assert len(sent) == 1, f"once: {sent}"
        assert panel.evaluate("(d) => d.open") == was, "the fold as it was"
    finally:
        unhold(page, pattern, held)
    show_view(page, "tiles")


@pytest.mark.parametrize("where", ["list", "page"])
@pytest.mark.parametrize("item, method, pattern, warns", QUESTIONS)
def test_space_presses_the_answers_in_the_head(page, case, where, item, method, pattern, warns):
    """The answers of a question sit in the panel's summary, where Space on
    a button must press it and not fold the panel: Space on Cancel takes the
    question back, nothing sent; Space on the action sends the request once
    (held, not sent on); the fold is as it was."""
    held, sent = [], []
    hold(page, pattern, method, held, sent)
    try:
        panel = panel_at(page, where)
        was = panel.evaluate("(d) => d.open")
        dots = PANELS[where] + OWN_DOTS + " > summary"
        box = panel.locator(":scope > summary .confirm-box")
        choose_dots(panel, "." + item, own=True)
        box.wait_for()
        box.locator(".confirm-no").focus()
        page.keyboard.press("Space")
        box.wait_for(state="detached")
        frames(page)
        assert has_focus(page, dots) and sent == [], f"Space on Cancel: the focus on ⋯, nothing sent: {sent}"
        assert panel.evaluate("(d) => d.open") == was, "and the fold as it was"
        choose_dots(panel, "." + item, own=True)
        box.wait_for()
        assert wait_until(page, "document.activeElement.classList.contains('confirm-yes')", 5), "the focus on the action"
        page.keyboard.press("Space")
        assert wait_held(page, held), "Space on the action sent the request"
        frames(page)
        assert len(sent) == 1, f"once: {sent}"
        assert panel.evaluate("(d) => d.open") == was, "the fold as it was"
    finally:
        unhold(page, pattern, held)
    show_view(page, "tiles")


def pairing_stub(page, seconds):
    """The Cube's pairing answered by the test, so that no pairing starts on the fake Cube: a POST (Start) says it runs for seconds, a DELETE (Stop)
    that it does not; a read goes on to the server, which says it does not run."""
    def answer(route):
        if route.request.method == "GET":
            route.fallback()
            return
        start = route.request.method == "POST"
        until = (datetime.now(timezone.utc) + timedelta(seconds=seconds if start else 0)).strftime("%Y-%m-%dT%H:%M:%SZ")
        route.fulfill(status=200, content_type="application/json", body=json.dumps({"active": start, "until": until, "paired": []}))

    return safe_route(page, f"**/api/v1/cubes/{SERIAL}/pairing", answer)


@pytest.mark.parametrize("where", ["list", "page"])
def test_pair_a_device_opens_its_form_and_the_focus_goes_back_to_the_menu(page, case, where):
    """Pair a device opens the panel (the list's) and its form, and the time
    has the focus; the item is off while the form or a run shows; Cancel
    closes the form and the row under the form and the facts, the focus on
    ⋯; Start's run, then Stop, gives it back to ⋯ too, and so does a run that
    ends by itself while the focus is on Stop."""
    stub = pairing_stub(page, 3)
    try:
        panel = panel_at(page, where)
        dots = PANELS[where] + OWN_DOTS + " > summary"
        work = panel.locator(".cube-work")
        assert work.is_hidden(), "no row under the facts and the form before"
        choose_dots(panel, ".pair-open", own=True)
        form = panel.locator(".pairing-form")
        form.wait_for(state="visible")
        assert panel.evaluate("(d) => d.open"), "the panel is open"
        assert wait_until(page, f"document.activeElement.id === 'pair-seconds-{SERIAL}'", 5), "the time has the focus"
        assert work.is_visible() and work.evaluate("(e) => getComputedStyle(e).borderTopStyle") == "solid", "the row, with its line"
        dots_button(panel, own=True).click()
        assert panel.locator(".pair-open").is_disabled(), "Pair a device is off while its form shows"
        page.keyboard.press("Escape")
        form.locator(".form-cancel").click()
        form.wait_for(state="hidden")
        assert has_focus(page, dots), "Cancel gives the focus to ⋯"
        assert work.is_hidden(), "the row gone with the form"
        # Start, then Stop
        choose_dots(panel, ".pair-open", own=True)
        form.locator("button[type=submit]").click()
        running = panel.locator(".pairing-running")
        running.wait_for(state="visible")
        assert panel.locator(".pairing-countdown").inner_text() != "", "the countdown"
        dots_button(panel, own=True).click()
        assert panel.locator(".pair-open").is_disabled(), "off while a run shows"
        page.keyboard.press("Escape")
        assert scroll_width(page) <= case.width, "no horizontal scroll with the run"
        running.locator(".pair-stop").click()
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(dots), 5), "Stop gives the focus to ⋯"
        assert running.is_hidden(), "the run is over"
        # a run that ends by itself with the focus on Stop
        choose_dots(panel, ".pair-open", own=True)
        form.locator("button[type=submit]").click()
        running.wait_for(state="visible")
        running.locator(".pair-stop").focus()
        assert wait_until(page, "document.querySelector(%s).classList.contains('hidden')" % json.dumps(PANELS[where] + " .pairing-running"), 30), \
            "the run ends by itself, a read of the server saying so"
        assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(dots), 5), "the end of the run gives the focus to ⋯"
    finally:
        page.unroute(f"**/api/v1/cubes/{SERIAL}/pairing", stub)
    show_view(page, "tiles")


@pytest.mark.parametrize("where", ["list", "page"])
def test_a_run_that_ends_leaves_the_focus_where_the_user_went(page, case, where):
    """A run's Stop has the focus and a click on plain text outside the run
    takes it to the body: the run ends by itself, and the focus stays there;
    ⋯ takes it only where it was last in the run."""
    stub = pairing_stub(page, 3)
    try:
        panel = panel_at(page, where)
        choose_dots(panel, ".pair-open", own=True)
        panel.locator(".pairing-form button[type=submit]").click()
        running = panel.locator(".pairing-running")
        running.wait_for(state="visible")
        running.locator(".pair-stop").focus()
        panel.locator(".cube-info").click(position={"x": 1, "y": 1})  # plain text of the panel's facts, outside the run
        assert page.evaluate("document.activeElement === document.body"), "the click took the focus to the page's body"
        assert wait_until(page, "document.querySelector(%s).classList.contains('hidden')" % json.dumps(PANELS[where] + " .pairing-running"), 30), \
            "the run ends by itself, a read of the server saying so"
        frames(page)
        assert page.evaluate("document.activeElement === document.body"), "the focus stays where the user went, not on ⋯"
    finally:
        page.unroute(f"**/api/v1/cubes/{SERIAL}/pairing", stub)
    show_view(page, "tiles")


@pytest.mark.parametrize("where", ["list", "page"])
def test_repair_opens_its_box_and_the_focus_goes_back_to_the_menu(page, case, where):
    """Repair… opens the panel (the list's) and its box, only reading its
    previews; its item is marked current meanwhile and closes the box again;
    the box's Close gives the focus to ⋯; a closed fold with the box open
    shows it again from the item."""
    panel = panel_at(page, where)
    dots = PANELS[where] + OWN_DOTS + " > summary"
    repair = panel.locator(".repair-box")
    choose_dots(panel, ".repair-open", own=True)
    repair.wait_for(state="visible")
    assert panel.evaluate("(d) => d.open"), "the panel is open"
    assert panel.locator(".cube-work").is_visible(), "its row"
    dots_button(panel, own=True).click()
    assert panel.locator(".repair-open").get_attribute("aria-current") == "true", "the item marked while the box is open"
    page.keyboard.press("Escape")
    assert scroll_width(page) <= case.width, "no horizontal scroll with the box"
    repair.locator(".repair-close").click()
    repair.wait_for(state="detached")
    assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(dots), 5), "Close gives the focus to ⋯"
    assert panel.locator(".cube-work").is_hidden(), "no row once the box is closed"
    choose_dots(panel, ".repair-open", own=True)
    repair.wait_for(state="visible")
    choose_dots(panel, ".repair-open", own=True)
    repair.wait_for(state="detached")
    assert has_focus(page, dots), "the item closes the box, the focus on ⋯"
    dots_button(panel, own=True).click()
    assert panel.locator(".repair-open").get_attribute("aria-current") is None, "and no longer marks itself"
    page.keyboard.press("Escape")
    if where == "list":
        choose_dots(panel, ".repair-open", own=True)
        repair.wait_for(state="visible")
        panel.locator(":scope > summary .cube-head-who").click()
        assert not panel.evaluate("(d) => d.open"), "the panel folded, its box kept"
        choose_dots(panel, ".repair-open", own=True)
        assert panel.evaluate("(d) => d.open") and repair.is_visible(), "the item opens the panel and shows the box that was open"
        choose_dots(panel, ".repair-open", own=True)
        repair.wait_for(state="detached")
    show_view(page, "tiles")


@pytest.mark.parametrize("where", ["list", "page"])
def test_refresh_turns_the_menu(page, case, where):
    """Refresh sends at once and asks nothing; ⋯ turns, and its item, until
    the answer, which the test holds and lets go on."""
    held, sent = [], []
    pattern = f"**/api/v1/cubes/{SERIAL}/refresh"
    hold(page, pattern, "POST", held, sent)
    dots = PANELS[where] + OWN_DOTS + " > summary"
    try:
        panel = panel_at(page, where)
        choose_dots(panel, ".cube-refresh-btn", own=True)
        assert wait_held(page, held), "the refresh sent"
        assert panel.locator(".confirm-box").count() == 0, "no question"
        assert wait_until(page, "document.querySelector(%s).classList.contains('busy')" % json.dumps(dots), 5), "⋯ turns"
        assert page.locator(dots).get_attribute("aria-busy") == "true", "and says so"
        page.locator(dots).click()
        item = panel.locator(".cube-refresh-btn")
        assert item.is_disabled() and "busy" in (item.get_attribute("class") or ""), "the item turns"
        page.keyboard.press("Escape")
        released(page, held[0], status=200, content_type="application/json", body="{}")
        assert wait_until(page, "!document.querySelector(%s).classList.contains('busy')" % json.dumps(dots), 5), "⋯ back"
    finally:
        unhold(page, pattern, held)
    show_view(page, "tiles")


# What the search answers for the Cube, which the test tells: heard at the
# fake Cube's host, or not at all; and what the list says of the Cube then.
HEARD = [{"serial": SERIAL, "address": "127.0.0.1", "configured": True}]
ELSEWHERE = {"address": "192.0.2.9:62910", "configured": "127.0.0.1", "since": "2026-12-25T10:00:00Z"}
OUTCOMES = [
    ("heard", HEARD, {"state": "offline"}, None, "cubes.searchAnswered"),
    ("not found", [], {"state": "offline"}, None, "cubes.searchMissed"),
    ("elsewhere", HEARD, {"state": "offline"}, ELSEWHERE, "cubes.searchElsewhere"),
    ("held", HEARD, {"state": "held", "until": "2026-12-25T10:45:00Z"}, None, "cubes.searchHeld"),
]


def searched(ran=()):
    """A search's answer, with the Cubes of ran heard."""
    return {"status": 200, "content_type": "application/json", "body": json.dumps({"ran_at": "2026-12-25T10:00:00Z", "found": list(ran)})}


def says(page, line, want, what):
    """The message line says want. The page's clock is moved on at each
    look, past the pauses and the limit of Search again, which the test
    does not wait out (a page under the mark clock)."""
    def look():
        page.clock.fast_forward(1000)
        return page.locator(line).text_content() or ""

    ok, got = settled(page, look, lambda said: want in said, 10)
    assert ok, f"{what}: {got!r}, want {want!r}"


@pytest.mark.clock
@pytest.mark.parametrize("where", ["list", "page"])
def test_search_again_says_what_came_of_it(page, case, reads, where):
    """While the Cube is not connected, ⋯ holds Search again, which searches
    the LAN and says under the list, or under Cube settings' panel, what came
    of it: still not found, heard but not connected, found at another address
    than its fixed one, its held connection not dialled anew; and connected,
    once the Cube is, after which the item is gone; a refused search says the
    server's reason. The search is stubbed and
    the Cube's entry told: nothing is sent to the fake Cube."""
    panel = panel_at(page, where)
    assert "cube-search-btn" not in menu_of(panel), "no search for a connected Cube"
    line = "#cube-page-msg" if where == "page" else "#cubes-msg"
    now = {}

    def search(route):
        if now["refused"]:
            route.fulfill(status=503, content_type="application/json", body='{"error": "no discovery socket"}')
            return
        if now["connects"]:
            reads.cube(SERIAL)  # the server's own entry again: connected
        route.fulfill(**searched(now["found"]))

    safe_route(page, "**/api/v1/cubes/discover", search)
    values = {"serial": SERIAL, "address": "127.0.0.1", "found": ELSEWHERE["address"], "configured": ELSEWHERE["configured"]}
    for name, found, link, elsewhere, key in ([("refused", [], {"state": "offline"}, None, "cubes.failed")] + OUTCOMES
                                              + [("connected", HEARD, {"state": "offline"}, None, "cubes.searchConnected")]):
        now.update(found=found, connects=name == "connected", refused=name == "refused")
        reads.cube(SERIAL, connected=False, link=link, found_elsewhere=elsewhere)
        load_cubes(page)
        assert "cube-search-btn" in menu_of(panel), f"{name}: Search again while not connected"
        choose_dots(panel, ".cube-search-btn", own=True)
        want = page.evaluate("([k, v]) => t(k, v)", [key, dict(values, error="no discovery socket")])
        says(page, line, want, name)
        if name == "held":
            assert page.evaluate("t('cubes.searchAt', { address: '127.0.0.1' })") in page.locator(line).text_content(), "and that it answered"
        assert scroll_width(page) <= case.width, f"{name}: no horizontal scroll"
    assert wait_until(page, "!document.querySelector(\"%s .cube-search-btn\")" % PANELS[where].replace('"', "'"), 5), "the item gone once connected"
    reads.clear(CUBES)
    page.unroute("**/api/v1/cubes/discover")
    show_view(page, "tiles")


@pytest.mark.clock
def test_search_again_looks_again_after_a_failed_look(page, case, reads, watch):
    """A read of the Cubes that fails while Search again waits is read again:
    the Cube found connected then is said to be so; where the reads fail until
    the wait is over, the server's reason is said under the Cube's serial."""
    watch.expected.append(("/api/v1/cubes", 500))
    reads.cube(SERIAL, connected=False, link={"state": "offline"})
    load_cubes(page)
    panel = panel_at(page, "list")
    failing = {"left": 0}

    def cubes(route):
        if route.request.method != "GET" or not failing["left"]:
            route.fallback()
            return
        failing["left"] -= 1
        route.fulfill(status=500, content_type="application/json", body='{"error": "the store is busy"}')

    def search(route):
        if failing["connects"]:
            reads.cube(SERIAL)
        failing["left"] = failing["next"]
        route.fulfill(**searched(HEARD))

    failed_looks = safe_route(page, CUBES, cubes)
    safe_route(page, "**/api/v1/cubes/discover", search)
    failing.update(next=1, connects=True)
    choose_dots(panel, ".cube-search-btn", own=True)
    says(page, "#cubes-msg", page.evaluate("t('cubes.searchConnected', { serial: '%s' })" % SERIAL), "one failed look")
    reads.cube(SERIAL, connected=False, link={"state": "offline"})
    load_cubes(page)
    failing.update(next=1000, connects=False)
    choose_dots(panel, ".cube-search-btn", own=True)
    says(page, "#cubes-msg", page.evaluate("t('cubes.failed', { serial: '%s', error: 'the store is busy' })" % SERIAL), "every look failed")
    failing["left"] = 0
    page.unroute(CUBES, failed_looks)
    page.unroute("**/api/v1/cubes/discover")
    reads.clear(CUBES)
    show_view(page, "tiles")


def test_search_again_says_nothing_of_a_cube_removed_meanwhile(page, case, reads):
    """A Cube removed while Search again is under way: the search ends without
    a word, so that the line keeps saying that the Cube was removed. The
    search and the removal are stubbed: the server keeps the Cube."""
    removed = []
    reads.cube(SERIAL, connected=False, link={"state": "offline"})
    reads.change(CUBES, lambda cubes: [c for c in cubes if not (removed and c["serial"] == SERIAL)])
    load_cubes(page)
    panel = panel_at(page, "list")
    held, sent = [], []
    pattern = "**/api/v1/cubes/discover"
    hold(page, pattern, "POST", held, sent)

    def remove(route):
        if route.request.method != "DELETE":
            route.fallback()
            return
        removed.append(True)
        route.fulfill(status=200, content_type="application/json", body="{}")

    removal = safe_route(page, f"**/api/v1/cubes/{SERIAL}", remove)
    try:
        choose_dots(panel, ".cube-search-btn", own=True)
        assert wait_held(page, held), "the search sent"
        choose_dots(panel, ".remove-cube", own=True)
        panel.locator(".confirm-yes").click()
        want = page.evaluate("t('cubes.removed', { serial: '%s' })" % SERIAL)
        assert wait_until(page, "document.querySelector('#cubes-msg').textContent.includes(%s)" % json.dumps(want), 5), "removed"
        released(page, held[0], **searched())
        answered(page)
        assert want in page.locator("#cubes-msg").text_content(), "and the line still says so"
    finally:
        unhold(page, pattern, held)
    page.unroute(f"**/api/v1/cubes/{SERIAL}", removal)
    reads.clear(CUBES)
    load_cubes(page)
    show_view(page, "tiles")


def test_search_again_takes_discover(page, case, reads):
    """A role without discover has no Search again for a Cube that is not
    connected; one with discover has it."""
    reads.cube(SERIAL, connected=False, link={"state": "offline"})
    load_cubes(page)
    panel = panel_at(page, "list")
    try:
        for caps, has in ((["read", "pair"], False), (["read", "pair", "discover"], True)):
            stub_me(page, caps)
            page.evaluate("MassimoParts.cubes.render()")
            assert wait_until(page, "!!document.querySelector(\"%s .cube-search-btn\") === %s"
                              % (PANELS["list"].replace('"', "'"), json.dumps(has)), 5), f"{caps}: {menu_of(panel)}"
            page.unroute("**/api/v1/me")
    finally:
        page.unroute("**/api/v1/me")
        page.evaluate("loadMe()")
    reads.clear(CUBES)
    show_view(page, "tiles")


def test_remove_leaves_the_focus_on_the_next_cubes_menu(page, case, after_pages):
    """A second Cube: Remove, asked from ⋯ and answered Yes, takes its
    panel; the focus is on the next Cube's ⋯, or the one before's; the Cube
    added again, its menu open, goes at the server and is read again: the
    box is gone and the focus on a neighbour's ⋯."""
    after_pages(lambda: undo(f"the Cube {SECOND}", lambda: api_call("DELETE", "api/v1/cubes/" + SECOND)))
    api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
    page.evaluate("loadCubes()")
    show_view(page, "system")
    both = f"#cubes-list > .cube-panel[data-serial='{SERIAL}'], #cubes-list > .cube-panel[data-serial='{SECOND}']"
    assert wait_until(page, f"document.querySelectorAll(\"{both}\").length === 2", 5), "two Cubes"
    second = page.locator(f"#cubes-list .cube-panel[data-serial='{SECOND}']")
    order = page.evaluate(f"[...document.querySelectorAll(\"{both}\")].map((p) => p.dataset.serial)")
    other = order[order.index(SECOND) + 1] if order.index(SECOND) + 1 < len(order) else order[order.index(SECOND) - 1]
    heir = f"#cubes-list .cube-panel[data-serial='{other}'] > summary > details.dots > summary"
    choose_dots(second, ".remove-cube", own=True)
    second.locator(".confirm-yes").click()
    assert wait_until(page, f"!document.querySelector(\"#cubes-list .cube-panel[data-serial='{SECOND}']\")", 5), "the Cube removed"
    assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(heir), 5), "the focus on a neighbour's ⋯"
    # added again, its menu open, and gone at the server
    api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
    page.evaluate("loadCubes()")
    assert wait_until(page, f"!!document.querySelector(\"#cubes-list .cube-panel[data-serial='{SECOND}']\")", 5), "added again"
    dots_button(second, own=True).click()
    second.locator(":scope > summary .menu-items button").first.wait_for(state="visible")
    api_call("DELETE", "api/v1/cubes/" + SECOND)
    page.evaluate("loadCubes()")
    assert wait_until(page, f"!document.querySelector(\"#cubes-list .cube-panel[data-serial='{SECOND}']\")", 5), "the panel gone"
    assert page.locator("details.menu[open]").count() == 0, "no menu is left open"
    assert wait_until(page, "document.activeElement === document.querySelector(%s)" % json.dumps(heir), 5), "the focus on a neighbour's ⋯ again"
    show_view(page, "tiles")


def test_remove_on_cube_settings_leaves_the_focus_on_the_page(page, case, after_pages, watch):
    """On Cube settings of a second Cube, Remove answered Yes takes its
    panel; one Cube left, the title row has no choice, and the focus is on
    the page's sections menu."""
    after_pages(lambda: undo(f"the Cube {SECOND}", lambda: api_call("DELETE", "api/v1/cubes/" + SECOND)))
    api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
    page.evaluate("loadCubes()")
    try:
        show_view(page, "cube")
        assert wait_until(page, "!!document.querySelector('#cube-page .cube-panel')", 5), "the panel"
        pick_page_cube(page, SECOND)
        assert wait_until(page, "!!document.querySelector(\"#cube-page .cube-panel[data-serial='%s']\")" % SECOND, 5), "the page follows the choice"
        panel = page.locator(PANELS["page"])
        choose_dots(panel, ".remove-cube", own=True)
        answered(page)  # the reads of the panel's Cube, before it goes
        # what may still be asked of it until the page has read the list again
        watch.expected.extend((f"cubes/{SECOND}{read}", 404) for read in ("", "/proxy/reset-window", "/pairing", "/rooms?devices=all", "/devices?devices=real"))
        panel.locator(".confirm-yes").click()
        assert wait_until(page, "!document.querySelector(\"#cube-page .cube-panel[data-serial='%s']\")" % SECOND, 5), "the Cube removed"
        assert wait_until(page, "document.activeElement === document.querySelector('[data-bar=cube] .sec-menu > summary')", 5), "the focus on the sections menu"
    finally:
        page.evaluate("seeCube('%s')" % SERIAL)
    show_view(page, "tiles")
