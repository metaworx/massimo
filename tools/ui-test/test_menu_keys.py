# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The menus' arrow keys (components.js menuArrows; AP ServerLimits,
Block 3) on a menu the test builds and hands to menuArrows, as a part's
menu (Dropdown) does: the arrow keys pass over an item hidden
by visibility and one without a box, so that neither holds the focus
back nor takes it unseen; a list and a field in the menu keep their own
arrow keys; a menu with no item on opens at ArrowDown, the focus staying
on its summary, and the arrow keys there scroll nothing; and the kit's
watch of a key returns with Playwright's clock paused."""
import pytest

from helpers import open_by_key, pause_clock, press_prevented, press_watched

MENU = "#keys-menu"

# A menu of the page's kind (details.menu, its list .menu-items), first
# in main: its items A, one hidden by visibility, one without a box and
# D, then a list (a select) and a field, which are not items; with off,
# every button is off. Their styles go through the CSSOM: the page's
# policy refuses a style attribute.
BUILD = """(off) => {
  const d = document.createElement("details");
  d.className = "menu";
  d.id = "keys-menu";
  const s = document.createElement("summary");
  s.textContent = "Keys";
  const list = document.createElement("div");
  list.className = "menu-items";
  const button = (id, style) => {
    const b = document.createElement("button");
    b.type = "button";
    b.id = id;
    b.textContent = id;
    b.disabled = off;
    Object.assign(b.style, style || {});
    return b;
  };
  const choice = document.createElement("select");
  choice.id = "keys-select";
  for (const v of ["a", "b", "c"]) {
    const o = document.createElement("option");
    o.value = v;
    o.textContent = v;
    choice.appendChild(o);
  }
  const field = document.createElement("input");
  field.id = "keys-field";
  field.value = "abc";
  list.append(button("keys-a"), button("keys-unseen", { visibility: "hidden" }),
    button("keys-flat", { width: "0", height: "0", minWidth: "0", minHeight: "0", padding: "0", border: "0", fontSize: "0", overflow: "hidden" }),
    button("keys-d"), choice, field);
  d.append(s, list);
  document.querySelector("main").prepend(d);
  // what Dropdown's floating box does for a part's menu: it closes at Escape
  d.addEventListener("keydown", (ev) => { if (ev.key === "Escape") d.open = false; });
  menuArrows(d, ".menu-items > button:not(:disabled)", false, () => {});
}"""

# The built menu taken out again.
GONE = "() => document.getElementById('keys-menu')?.remove()"

# The id of the element in focus.
FOCUSED = "document.activeElement ? document.activeElement.id : ''"


def test_items_unseen_are_passed_over(page, case):
    """ArrowDown on the closed menu's summary opens it, the focus on its
    first item alone; the arrow keys then pass over the item hidden by
    visibility, which has a box, and the one without a box, round at the
    ends, and not to the list or the field."""
    page.evaluate(BUILD, False)
    try:
        open_by_key(page, MENU, "ArrowDown", "#keys-a")
        boxes = page.evaluate("['keys-unseen', 'keys-flat'].map((id) => { const r = document.getElementById(id).getBoundingClientRect();"
                              " return r.width > 0 && r.height > 0; })")
        assert boxes == [True, False], f"the hidden item has a box, the flat one none: {boxes}"
        order = []
        for key in ("ArrowDown", "ArrowDown", "ArrowUp", "ArrowUp"):
            page.keyboard.press(key)
            order.append(page.evaluate(FOCUSED))
        assert order == ["keys-d", "keys-a", "keys-d", "keys-a"], f"between A and D alone, round at the ends: {order}"
        page.keyboard.press("Escape")  # the built menu's own handler closes it (BUILD)
    finally:
        page.evaluate(GONE)


def test_a_list_and_a_field_keep_their_keys(page, case):
    """In the open menu, ArrowDown on its list and on its field is
    theirs: not prevented and moving no focus, the list's choice moving
    on (Chromium off the Mac moves a closed list's choice at the arrow
    keys); on an item the arrow keys move the focus again."""
    page.evaluate(BUILD, False)
    try:
        open_by_key(page, MENU, "ArrowDown", "#keys-a")
        for sel in ("#keys-select", "#keys-field"):
            page.locator(sel).focus()
            w = press_watched(page, "ArrowDown")
            assert not w["prevented"] and w["trail"] == [], f"ArrowDown on {sel} is its own: {w}"
            assert page.evaluate(FOCUSED) == sel[1:], f"the focus stays on {sel}"
        assert page.locator("#keys-select").input_value() == "b", "the list's choice moved on"
        page.locator("#keys-d").focus()
        page.keyboard.press("ArrowDown")
        assert page.evaluate(FOCUSED) == "keys-a", "on an item the arrow keys move the focus"
        page.keyboard.press("Escape")
    finally:
        page.evaluate(GONE)


def test_a_menu_with_none_on(page, case):
    """A menu whose items are all off opens at ArrowDown, the focus
    staying on its summary; ArrowDown and ArrowUp there again are
    prevented, so that the page does not scroll, and the menu stays
    open."""
    page.evaluate(BUILD, True)
    try:
        open_by_key(page, MENU, "ArrowDown", None)
        for key in ("ArrowDown", "ArrowUp"):
            assert press_prevented(page, key), f"{key} on the open menu's summary scrolls nothing"
            assert page.evaluate("document.activeElement === document.querySelector('#keys-menu > summary')"), f"{key}: the focus on the summary"
            assert page.locator(MENU).get_attribute("open") is not None, f"{key}: the menu still open"
        page.keyboard.press("Escape")
    finally:
        page.evaluate(GONE)


@pytest.mark.clock
def test_a_key_watched_under_a_paused_clock(page, case):
    """With Playwright's clock paused (pause_clock), no timer and no frame
    of the page's comes by itself; the kit's watch of a key waits on
    neither and returns (press_watched, open_by_key, press_prevented): the
    menu opens at ArrowDown, the focus on its first item alone, ArrowDown
    moves it on to D alone, and ArrowUp is prevented. The menu needs no
    frame: it is not drawn into a part."""
    page.evaluate(BUILD, False)
    pause_clock(page)
    try:
        open_by_key(page, MENU, "ArrowDown", "#keys-a")
        w = press_watched(page, "ArrowDown", "#keys-d")
        assert w["prevented"] and w["at"] == [True], f"ArrowDown moves the focus on to D alone: {w}"
        assert press_prevented(page, "ArrowUp"), "ArrowUp prevented, the clock still paused"
        page.keyboard.press("Escape")
    finally:
        page.clock.resume()
        page.evaluate(GONE)
