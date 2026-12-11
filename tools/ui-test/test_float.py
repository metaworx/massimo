# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The floating box's place (ui/src/shared/popup.ts; AP Dropdowns, Block
2, D11-A), on the menus, a tip and SET's list. A box lies under its
button. Where it does not fit above the window's bottom, the page scrolls
until it does, grown by the box where that ends it, but no further than
its button just under the header; only then does the box scroll inside.
Under a button in the header or in a page's row, which stay at the
window's top, the page does not scroll. Escape closes a box and gives the
focus back to its button, and a change of page closes it."""
from helpers import frames, settled, show_view, wait_until

# A button and its box: the window, the header pinned at its top, where the
# two lie, whether the box scrolls inside, and the page's scroll and length.
AT = """([button, box]) => {
  const b = document.querySelector(button).getBoundingClientRect(), el = document.querySelector(box), r = el.getBoundingClientRect();
  return { shown: !!el.getClientRects().length, vh: innerHeight, vw: document.documentElement.clientWidth,
    header: document.querySelector("header.top").getBoundingClientRect().bottom, top: b.top, bottom: b.bottom,
    box: { t: r.top, b: r.bottom, l: r.left, r: r.right }, scrolls: el.scrollHeight > el.clientHeight + 1,
    y: scrollY, length: document.documentElement.scrollHeight };
}"""

# The page scrolled so that an element's top is at a height in the window.
PUT = """([sel, at]) => window.scrollTo({ top: scrollY + document.querySelector(sel).getBoundingClientRect().top - at, behavior: "instant" })"""

# The page made long enough to scroll, and back.
LONG = """() => {
  const spacer = document.createElement("div");
  spacer.id = "float-spacer";
  spacer.style.height = "2000px";
  document.querySelector("main").appendChild(spacer);
}"""
SHORT = """() => {
  document.getElementById("float-spacer")?.remove();
  window.scrollTo({ top: 0, behavior: "instant" });
}"""


def tile(page, which):
    """The selector of the first room's tile, or with which -1 the last's."""
    ids = page.locator("#rooms .room[data-id]").evaluate_all("(els) => els.map((e) => e.dataset.id)")
    return '#rooms .room[data-id="%s"]' % ids[which]


def low(page, button, room_under):
    """The window made so high that the button, the page at its start, ends
    room_under px above the window's bottom."""
    page.evaluate("window.scrollTo({ top: 0, behavior: 'instant' })")
    end = page.evaluate("(s) => document.querySelector(s).getBoundingClientRect().bottom", button)
    page.set_viewport_size({"width": page.viewport_size["width"], "height": round(end) + room_under})


def under(m):
    """Whether the box shows under its button, inside the window's sides."""
    return m["shown"] and m["box"]["t"] >= m["bottom"] - 1 and m["box"]["l"] >= 15.5 and m["box"]["r"] <= m["vw"] - 15.5


def above_the_end(m):
    """Whether the box ends 16 px or more above the window's bottom."""
    return m["box"]["b"] <= m["vh"] - 15.5


def whole(m):
    """Whether the box shows under its button, whole in the window."""
    return under(m) and above_the_end(m) and not m["scrolls"]


def placed(page, button, box, ok, what):
    """The button and its box, as AT reads them, once ok holds of them: a
    menu is placed as it opens, and again once what it loads then is in its
    list."""
    held, m = settled(page, lambda: page.evaluate(AT, [button, box]), ok)
    assert held, f"{what}: {m}"
    return m


def test_a_box_low_in_the_window_scrolls_the_page(page, case):
    """A tile's More menu, the tip of IS and, at the page's end, the last
    tile's list of temperatures, each opened with its button near the
    window's bottom: the page scrolls just so far that the whole box shows
    under the button, 16 px above the window's bottom, the button still
    under the header; where the box ends the page, the page grows by it and
    is as long as before once it is closed."""
    size = page.viewport_size
    try:
        # a selector that matches IS's tip and SET's means the first, IS's
        for what, button, box in (("More", " .more-menu > summary", " .more-menu > .menu-items"),
                                  ("the tip of IS", " .setpoint-row .tip-btn", " .setpoint-row .tip-btn + .tip-text")):
            button, box = tile(page, 0) + button, tile(page, 0) + box
            low(page, button, 24)
            page.locator(button).first.click()
            placed(page, button, box, lambda m: whole(m) and m["y"] > 0 and abs(m["box"]["b"] - (m["vh"] - 16)) <= 2
                   and m["top"] >= m["header"] - 0.5,
                   f"{what} whole under its button, the page scrolled until it fits and no further, the button still under the header")
            page.keyboard.press("Escape")
        page.set_viewport_size({"width": size["width"], "height": 560})
        button, box = tile(page, -1) + " .set-open", tile(page, -1) + " .set-pop"
        page.evaluate("window.scrollTo({ top: document.documentElement.scrollHeight, behavior: 'instant' })")
        length = page.evaluate("document.documentElement.scrollHeight")
        page.locator(button).click()
        placed(page, button, box, lambda m: whole(m) and m["length"] > length, "the list at the page's end whole, the page grown by it")
        page.keyboard.press("Escape")
        assert wait_until(page, "document.documentElement.scrollHeight === %d" % length, 5), "the page as long as before once it is closed"
    finally:
        page.keyboard.press("Escape")
        page.set_viewport_size(size)
        page.evaluate("window.scrollTo({ top: 0, behavior: 'instant' })")


def test_a_box_taller_than_the_window_scrolls_inside(page, case):
    """In a window too low for a tile's More menu under its button, the page
    scrolls until the button is just under the header, as it is once the
    page has scrolled, and the menu scrolls inside, ending 16 px above the
    window's bottom."""
    size = page.viewport_size
    try:
        button, box = tile(page, 0) + " .more-menu > summary", tile(page, 0) + " .more-menu > .menu-items"
        page.set_viewport_size({"width": size["width"], "height": 280})
        page.evaluate(LONG)
        page.evaluate(PUT, [button, 220])
        assert wait_until(page, "scrollY > 96 && document.body.classList.contains('scrolled')", 5), "the page scrolled, its header small"
        page.locator(button).click()
        placed(page, button, box, lambda m: under(m) and above_the_end(m) and m["scrolls"] and -0.5 <= m["top"] - m["header"] <= 8,
               "the button just under the header, the menu under it, scrolling inside")
    finally:
        page.keyboard.press("Escape")
        page.set_viewport_size(size)
        page.evaluate(SHORT)


def test_a_menu_in_the_header_leaves_the_page(page, case):
    """☰ in the header and the personal page's sections menu in its page row,
    opened in a low window on a scrolled page: the page stays where it is.
    ☰, too long for the window, scrolls inside."""
    size = page.viewport_size
    try:
        for what, view, height, button, box, ok in (
                ("☰ scrolling inside", None, 280, "#nav-menu > summary", "#nav-menu > .menu-items",
                 lambda m: under(m) and above_the_end(m) and m["scrolls"]),
                ("the sections menu under its button", "me", 220, "#me .sec-menu > summary", "#me .sec-menu > .menu-items", under)):
            if view:
                show_view(page, view)
            page.set_viewport_size({"width": size["width"], "height": height})
            page.evaluate(LONG)
            page.evaluate("window.scrollTo({ top: 300, behavior: 'instant' })")
            assert wait_until(page, "scrollY === 300 && document.body.classList.contains('scrolled')", 5), f"{what}: the page scrolled"
            page.locator(button).click()
            placed(page, button, box, ok, what)
            frames(page)
            assert page.evaluate("scrollY") == 300, f"{what}: the page stays where it was"
            page.keyboard.press("Escape")
            page.evaluate(SHORT)
            page.set_viewport_size(size)
    finally:
        page.keyboard.press("Escape")
        page.set_viewport_size(size)
        page.evaluate(SHORT)


def test_escape_and_a_change_of_page_close_a_box(page, case):
    """Escape closes a menu opened from the keyboard and gives the focus back
    to its button; a change of page, which no click or key of the box made,
    closes a menu, a tip and the list of temperatures."""
    room = tile(page, 0)
    summary = page.locator(room + " .more-menu > summary")
    summary.focus()
    page.keyboard.press("ArrowDown")
    assert wait_until(page, "!!document.activeElement.closest('.more-menu .menu-items')", 5), "the menu open, the focus on its first item"
    page.keyboard.press("Escape")
    assert not page.locator(room + " .more-menu").evaluate("(e) => e.open"), "Escape closes it"
    assert summary.evaluate("(e) => e === document.activeElement"), "the focus back on its button"
    for what, button, shown, closed in (
            ("a menu", " .more-menu > summary", " .more-menu > .menu-items", "!document.querySelector(%r).open" % (room + " .more-menu")),
            ("a tip", " .setpoint-row .tip-btn", " .setpoint-row .tip-btn + .tip-text",
             "document.querySelector(%r).classList.contains('hidden')" % (room + " .setpoint-row .tip-btn + .tip-text")),
            ("the list of temperatures", " .set-open", " .set-pop",
             "document.querySelector(%r).classList.contains('hidden')" % (room + " .set-pop"))):
        page.locator(room + button).first.click()
        page.locator(room + shown).first.wait_for(state="visible")
        page.evaluate("() => { MassimoParts.pages.showView('info'); }")
        page.evaluate("() => { MassimoParts.pages.showView('tiles'); }")
        page.locator(room).wait_for(state="visible")
        assert wait_until(page, closed, 5), f"{what} closed by the change of page"
