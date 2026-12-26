# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The floating box's place (ui/src/shared/popup.ts; AP Dropdowns, Block
2, D11-A), on the menus, a tip and SET's list. A box lies under its
button. Where it does not fit above the window's bottom, the page scrolls
until it does, grown by the box where that ends it, but no further than
its button just under the header; only then does the box scroll inside. An
open box that grows past the window's bottom scrolls the page on.
Under a button in the header or in a page's row, which stay at the
window's top, the page does not scroll, and an open box that grows is
placed again inside the window. Escape closes a box and gives the focus
back to its button, and goes no further; where a dialog lies over the box,
it is the dialog's. A click outside and a change of page close a box; one
opened from a button inside another leaves that one open. A question lines
up with its button's right edge, and is moved right just far enough where
the window lacks the room to its left. The apps' connect page's ☰ is on this
base too (test_connect.py)."""
from helpers import answered, choose_dots, frames, scrolled_to, settled, show_view, wait_until

# A button and its box: the window, the header pinned at its top, where the
# two lie, whether the box scrolls inside, and the page's scroll and length.
AT = """([button, box]) => {
  const b = document.querySelector(button).getBoundingClientRect(), el = document.querySelector(box), r = el.getBoundingClientRect();
  return { shown: !!el.getClientRects().length, vh: innerHeight, vw: document.documentElement.clientWidth,
    header: document.querySelector("header.top").getBoundingClientRect().bottom, top: b.top, bottom: b.bottom,
    box: { t: r.top, b: r.bottom, l: r.left, r: r.right }, scrolls: el.scrollHeight > el.clientHeight + 1,
    y: scrollY, length: document.documentElement.scrollHeight };
}"""

# A button's and its box's left and right edges, and the window's width.
SIDES = """([button, box]) => {
  const b = document.querySelector(button).getBoundingClientRect(), r = document.querySelector(box)?.getBoundingClientRect();
  return r && { button: [b.left, b.right], box: [r.left, r.right], window: document.documentElement.clientWidth };
}"""
# The Cube settings' menu ⋯, whose items ask, and the question they open.
DOTS = "#cube-page .cube-panel[data-serial='KEQ0000100'] > summary > details.dots > summary"
QUESTION = ".float.confirm-box"

# The page scrolled so that an element's top is at a height in the window.
PUT = """([sel, at]) => window.scrollTo({ top: scrollY + document.querySelector(sel).getBoundingClientRect().top - at, behavior: "instant" })"""

# Where the page is scrolled to, and whether its header is compacted
# (chrome/scroll.ts: the class scrolled, set by a scroll event from 96 px down).
SCROLL = """() => ({ y: scrollY, scrolled: document.body.classList.contains("scrolled") })"""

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


def three_boxes(room):
    """A menu, a tip and the list of temperatures of the tile room: for each
    its name, its button and its box in the tile, and an expression true once
    it is closed."""
    hidden = "document.querySelector(%r).classList.contains('hidden')"
    return (("a menu", " .more-menu > summary", " .more-menu > .menu-items", "!document.querySelector(%r).open" % (room + " .more-menu")),
            ("a tip", " .setpoint-row .tip-btn", " .setpoint-row .tip-btn + .tip-text", hidden % (room + " .setpoint-row .tip-btn + .tip-text")),
            ("the list of temperatures", " .set-open", " .set-pop", hidden % (room + " .set-pop")))


def placed(page, button, box, ok, what):
    """The button and its box, as AT reads them, once ok holds of them: a
    menu is placed as it opens, and again once what it loads then is in its
    list."""
    held, m = settled(page, lambda: page.evaluate(AT, [button, box]), ok)
    assert held, f"{what}: {m}"
    return m


def test_a_question_ends_where_its_button_does(page, case):
    """With room to its left, a question's right edge is its button's:
    Reboot's, asked from the menu ⋯ of a Cube's head, at the right end of
    the head, in a window 1100 px wide."""
    size = page.viewport_size
    button = DOTS
    try:
        page.set_viewport_size({"width": 1100, "height": size["height"]})
        show_view(page, "cube")
        choose_dots(page.locator("#cube-page .cube-panel"), ".cube-reboot-btn", own=True)
        ok, got = settled(page, lambda: page.evaluate(SIDES, [button, QUESTION]), lambda g: g and abs(g["box"][1] - g["button"][1]) <= 1)
        assert ok, f"the right edges in line: {got}"
        assert got["box"][0] > 16.5 and got["box"][0] < got["button"][0], f"there was room, and it reaches left of the button: {got}"
        page.keyboard.press("Escape")
        page.locator(QUESTION).wait_for(state="detached")
    finally:
        page.set_viewport_size(size)
        show_view(page, "tiles")


def test_a_question_near_the_windows_left_moves_right_just_far_enough(page, case):
    """Set the clocks, asked from ⋯ in a window 390 px wide, where ⋯ is so
    near the window's left edge that a question ending where it does would
    run out of the window: it is moved right to 16 px from that edge, and
    no further."""
    size = page.viewport_size
    button = DOTS
    try:
        page.set_viewport_size({"width": 390, "height": size["height"]})
        show_view(page, "cube")
        choose_dots(page.locator("#cube-page .cube-panel"), ".cube-clock-btn", own=True)
        ok, got = settled(page, lambda: page.evaluate(SIDES, [button, QUESTION]), lambda g: g and abs(g["box"][0] - 16) <= 1)
        assert ok, f"16 px from the window's left: {got}"
        width = got["box"][1] - got["box"][0]
        assert got["button"][1] - width < 16, f"in line with the button's right edge it would have run out: {got}"
        assert got["box"][1] <= got["window"] - 15.5, f"inside at the right too: {got}"
        page.keyboard.press("Escape")
        page.locator(QUESTION).wait_for(state="detached")
    finally:
        page.set_viewport_size(size)
        show_view(page, "tiles")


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
        y = page.evaluate("scrollY")
        page.evaluate("window.dispatchEvent(new Event('resize'))")
        assert page.evaluate("scrollY") == y, "placed again, the page stays where it is"
        page.keyboard.press("Escape")
        assert wait_until(page, "document.documentElement.scrollHeight === %d" % length, 5), "the page as long as before once it is closed"
    finally:
        page.keyboard.press("Escape")
        page.set_viewport_size(size)
        page.evaluate("window.scrollTo({ top: 0, behavior: 'instant' })")


# An open box grown by something added to it, as what it loads or what is
# typed in it grows one, and placed again; SHORTER undoes it.
TALLER = """(box) => {
  const more = document.createElement("div");
  more.id = "float-tall";
  more.style.height = "150px";
  document.querySelector(box).append(more);
  window.dispatchEvent(new Event("resize"));
}"""
SHORTER = """() => document.getElementById("float-tall")?.remove()"""


def test_a_box_that_grows_at_the_windows_end_scrolls_the_page(page, case):
    """The tip of IS, lower than a box's least height, opened with its button
    near the window's bottom, so that the page is scrolled just far enough
    for it, then grown: the page scrolls on, and the whole tip shows again,
    16 px above the window's bottom."""
    size = page.viewport_size
    try:
        button, box = tile(page, 0) + " .setpoint-row .tip-btn", tile(page, 0) + " .setpoint-row .tip-btn + .tip-text"
        low(page, button, 24)
        page.locator(button).first.click()
        first = placed(page, button, box, lambda m: whole(m) and m["box"]["b"] - m["box"]["t"] < 100, "the tip open, low")
        page.evaluate(TALLER, box)
        placed(page, button, box, lambda m: whole(m) and m["y"] > first["y"] and m["top"] >= m["header"] - 0.5,
               "grown, whole under its button, the page scrolled on")
    finally:
        page.evaluate(SHORTER)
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
                # the page's cards grow as their reads answer, the last two after
                # the others: a page scrolled before they have is moved on by the
                # browser's scroll anchoring, by what grew above its view
                answered(page)
            page.set_viewport_size({"width": size["width"], "height": height})
            page.evaluate(LONG)
            scrolled_to(page, 300)
            held, got = settled(page, lambda: page.evaluate(SCROLL), lambda g: g["y"] == 300 and g["scrolled"])
            assert held, f"{what}: the page scrolled to 300 and its header compacted: {got}"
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
    for what, button, shown, closed in three_boxes(room):
        page.locator(room + button).first.click()
        page.locator(room + shown).first.wait_for(state="visible")
        page.evaluate("() => { MassimoParts.pages.showView('info'); }")
        page.evaluate("() => { MassimoParts.pages.showView('tiles'); }")
        page.locator(room).wait_for(state="visible")
        assert wait_until(page, closed, 5), f"{what} closed by the change of page"


def test_a_click_outside_closes_a_box(page, case):
    """A click on the page beside a menu, a tip and the list of temperatures
    closes each."""
    room = tile(page, 0)
    for what, button, shown, closed in three_boxes(room):
        page.locator(room + button).first.click()
        page.locator(room + shown).first.wait_for(state="visible")
        page.mouse.click(3, 3)
        assert wait_until(page, closed, 5), f"{what} closed by a click outside"


def test_an_escape_that_closes_a_menu_goes_no_further(page, case):
    """A tile's holiday form open, then its More menu: Escape closes the menu
    and leaves the form, which the next Escape closes."""
    room = tile(page, 0)
    page.locator(room + " .more-menu > summary").click()
    page.locator(room + " .menu-holiday").click()
    form = page.locator(room + " .vacation-panel")
    form.wait_for(state="visible")
    menu = page.locator(room + " .more-menu")
    page.locator(room + " .more-menu > summary").click()
    page.locator(room + " .menu-holiday").wait_for(state="visible")
    page.keyboard.press("Escape")
    assert not menu.evaluate("(e) => e.open"), "Escape closes the menu"
    assert form.is_visible(), "and leaves the holiday form open"
    page.keyboard.press("Escape")
    form.wait_for(state="hidden")


# A tile's tip of IS moved into its More menu's list, so that a button inside
# an open box opens a box of its own; window.__tipBack() puts it back.
INSIDE = """(room) => {
  const list = document.querySelector(room + " .more-menu > .menu-items");
  const tip = document.querySelector(room + " .setpoint-row .tip");
  const button = tip.querySelector("button");
  const place = document.createComment("");
  tip.before(place);
  list.append(tip);
  button.setAttribute("data-keep-open", "");
  window.__tipBack = () => {
    place.replaceWith(tip);
    button.removeAttribute("data-keep-open");
  };
}"""


def test_a_box_opened_inside_another_leaves_it(page, case):
    """A button inside an open menu opens a tip: both are open, and Escape
    closes the tip alone, then the menu."""
    room = tile(page, 0)
    menu = page.locator(room + " .more-menu")
    page.locator(room + " .more-menu > summary").click()
    page.locator(room + " .menu-holiday").wait_for(state="visible")
    page.evaluate(INSIDE, room)
    try:
        page.locator(room + " .more-menu .tip-btn").click()
        tip = page.locator(room + " .more-menu .tip-text")
        tip.wait_for(state="visible")
        assert menu.evaluate("(e) => e.open"), "the menu stays open"
        page.keyboard.press("Escape")
        assert tip.is_hidden() and menu.evaluate("(e) => e.open"), "Escape closes the tip alone"
        page.keyboard.press("Escape")
        assert not menu.evaluate("(e) => e.open"), "then the menu"
    finally:
        page.keyboard.press("Escape")
        page.evaluate("window.__tipBack()")


# A modal dialog of the page, opened by script, as the password prompt opens
# over what has sent a request.
OVER = """() => {
  const d = document.createElement("dialog");
  d.id = "float-dialog";
  d.append(document.createElement("button"));
  document.body.append(d);
  d.showModal();
}"""


def test_escape_under_a_dialog_is_the_dialogs(page, case):
    """A modal dialog over an open menu: Escape closes the dialog and leaves
    the menu, which the next Escape closes."""
    room = tile(page, 0)
    menu = page.locator(room + " .more-menu")
    page.locator(room + " .more-menu > summary").click()
    page.locator(room + " .menu-holiday").wait_for(state="visible")
    page.evaluate(OVER)
    try:
        page.keyboard.press("Escape")
        assert wait_until(page, "!document.getElementById('float-dialog').open", 5), "Escape closes the dialog"
        assert menu.evaluate("(e) => e.open"), "and leaves the menu open"
        page.keyboard.press("Escape")
        assert not menu.evaluate("(e) => e.open"), "the next one closes the menu"
    finally:
        page.evaluate("document.getElementById('float-dialog')?.remove()")
        page.keyboard.press("Escape")


# An open list made as wide as the window may hold it by a line added to it,
# as new data widens one: a line wider than the window, whatever the fonts;
# NARROW undoes it.
WIDER = """(box) => {
  const list = document.querySelector(box);
  list.style.maxWidth = "calc(100vw - 32px)";
  const p = document.createElement("p");
  p.id = "float-wide";
  p.style.width = "100vw";
  list.append(p);
}"""
NARROW = """(box) => {
  document.getElementById("float-wide")?.remove();
  document.querySelector(box).style.maxWidth = "";
}"""


def test_a_menu_that_grows_stays_in_the_window(page, case):
    """An open menu whose list grows to the window's width is placed again,
    16 px inside the window's sides, the page not scrolled."""
    button, box = tile(page, 0) + " .more-menu > summary", tile(page, 0) + " .more-menu > .menu-items"
    page.locator(button).click()
    first = placed(page, button, box, under, "the menu open")
    try:
        page.evaluate(WIDER, box)
        placed(page, button, box, lambda m: under(m) and m["box"]["r"] - m["box"]["l"] >= m["vw"] - 34 and m["y"] == first["y"],
               "as wide as the window may hold it, inside it, the page where it was")
    finally:
        page.evaluate(NARROW, box)
        page.keyboard.press("Escape")
