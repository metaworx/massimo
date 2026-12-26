# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The tooltip of an icon-only button (AP UiCleanup, Block 9; D83-B,
D114-A; ui/src/shared/tooltip.tsx): every button and every summary of the
page that shows an icon and no word has the page's own tooltip, its text
the button's title where it has one, else its name; it shows on hover, 0.4
s after a real move of the mouse onto the button and not when the page
scrolls under a still mouse, at once on keyboard focus, and, on a touch
screen, after a hold of 0.5 s, the release of that hold not pressing the
button. It lies above the button and under it where there is no room above,
inside the window and, in a modal dialog, inside that dialog; a menu and
the tooltip do not close each other. The browser's own title is not there
on such a button, or it would show a second tooltip, and a screen reader
keeps the title's wording as the button's description. The focus a menu
gives back to its button at Escape shows no tooltip, a finger down on such
a button keeps the browser's long-press menu away, and a button that is
hidden shows none.

The page's clock is the test's: the 0.4 s and the 0.5 s are the page's
timers, run by page.clock.run_for."""
import pytest

from helpers import ax_name, boxes, close_toasts, lacking_tooltip, pause_clock, page_text, show_view, tip_of, tooltip, tooltip_at, wait_rooms, wait_until

# The element of the page's start whose tip is looked at: the selector, the
# key of its tip's text and where it shows, "below" for the header's buttons,
# which have no room above, "above" for the rest.
BUTTONS = (
    ("#view-tiles", "nav.roomsTitle", "below"),
    ("#nav-menu > summary", "nav.moreTitle", "below"),
    ("#rooms .room .tile-info", "room.devicesTitle", "above"),
    ("#rooms .room .tile-cog", "room.configureTitle", "above"),
)

# A button of the test's, below the window's first screen at 200 px from
# the left, which a scroll of the page brings under a mouse that stays.
BELOW = """() => {
  const spacer = document.createElement('div');
  spacer.id = 'test-spacer';
  spacer.style.cssText = 'height: 3000px; width: 1px';
  const b = iconButton('icon-copy', 'Test button', null, 'test-below');
  b.id = 'test-below';
  b.style.cssText = 'position: absolute; left: 200px; top: 1700px';
  document.body.append(spacer, b);
}"""

# Icon-only buttons of the test in a corner of the window: one in the page, and
# one in a fold that is open.
HIDEABLE = """() => {
  const b = iconButton('icon-copy', 'Hidden before its time', null, 'test-hide');
  b.id = 'test-hide';
  b.style.cssText = 'position: fixed; left: 200px; top: 300px; z-index: 50';
  const fold = document.createElement('details');
  fold.id = 'test-fold';
  fold.open = true;
  fold.style.cssText = 'position: fixed; left: 200px; top: 360px; z-index: 50';
  const sum = document.createElement('summary');
  sum.textContent = 'A fold of the test';
  const inner = iconButton('icon-copy', 'In a fold', null, 'test-in-fold');
  inner.id = 'test-in-fold';
  fold.append(sum, inner);
  document.body.append(b, fold);
}"""

# A cancelable contextmenu event dispatched at the element of sel, the browser's long press on a
# touch screen, and whether a listener of the page took its default away.
CONTEXT_MENU = """(sel) => {
  const ev = new MouseEvent('contextmenu', { bubbles: true, cancelable: true });
  document.querySelector(sel).dispatchEvent(ev);
  return ev.defaultPrevented;
}"""

# A modal dialog of the test with an icon-only button in it.
MODAL = """() => {
  const dlg = document.createElement('dialog');
  dlg.id = 'test-modal';
  const b = iconButton('icon-copy', 'Test button in a dialog', null, 'test-in-modal');
  b.id = 'test-in-modal';
  dlg.append(b);
  document.body.appendChild(dlg);
  dlg.showModal();
}"""


def tip_text(page):
    """What the tooltip says now, None while it shows none."""
    shown = tooltip(page)
    return shown["text"] if shown else None


def hover(page, sel):
    """The mouse moved onto the element of sel, as a user's is, and on it
    for no more than the page's own time (the clock is paused)."""
    page.locator(sel).first.hover()


def tab_to(page, sel, most=120):
    """Tab pressed until the focus is on the element of sel, as a user's
    keyboard gets there (and so shows a focus ring, :focus-visible)."""
    page.locator("body").evaluate("() => { document.activeElement && document.activeElement.blur(); window.scrollTo(0, 0); }")
    for _ in range(most):
        page.keyboard.press("Tab")
        if page.evaluate("(s) => document.activeElement === document.querySelector(s)", sel):
            return
    raise AssertionError(f"Tab did not reach {sel} in {most} presses")


def test_every_icon_only_button_has_the_pages_tooltip_and_no_title(page, case):
    """On every page of the main area, in a room's devices and its
    configuration, with a message at the foot and with ☰ open, a button or
    a summary that shows no word has a tooltip text (data-tip), which says
    its title where it had one and else its name (aria-label), is named,
    has no title of the browser's, and has its title's wording as its
    description where that is not its name. Fails on a page whose buttons show a title: the
    browser's tooltip would not show on a phone nor on the keyboard's
    focus."""
    wait_rooms(page)
    seen, wrong = [], []

    def look(where):
        got, bad = lacking_tooltip(page, where)
        seen.extend(got)
        wrong.extend(bad)
    look("rooms")
    page.evaluate("showToast('A message of the test.', { timeout: 0 })")
    page.locator(".toast-close").first.wait_for(state="visible")
    look("a message at the foot")
    close_toasts(page)
    tile = page.locator("#rooms .room[data-id]").first
    tile.locator(".tile-info").click()
    look("a room's devices")
    tile.locator(".tile-cog").click()
    look("a room's configuration")
    tile.locator(".tile-cog").click()
    page.locator("#nav-menu > summary").click()
    page.locator("#nav-menu .menu-items").wait_for(state="visible")
    look("☰ open")
    page.keyboard.press("Escape")
    for view in ("log", "cube", "system", "maint", "info", "me"):
        show_view(page, view)
        look(view)
    assert not wrong, "every icon-only button has the page's tooltip:\n" + "\n".join(wrong)
    assert len(seen) >= 12, f"the pages show icon-only buttons: {seen}"


@pytest.mark.clock
def test_the_tooltip_shows_on_hover_after_0_4_s_above_or_under_the_button(page, case):
    """A mouse moved onto an icon-only button shows its tooltip after the
    page's 0.4 s and not before: with the text of the button's title where it
    has one, else of its name, above the button and centred on it, inside
    the window, and under the button where there is no room above (the
    header's); it goes with the mouse leaving the button. It is no
    accessible node: role tooltip, aria-hidden; a hover's takes the
    pointer (AP PageLeftovers, D6-D)."""
    wait_rooms(page)
    pause_clock(page)
    for sel, key, where in BUTTONS:
        hover(page, sel)
        page.clock.run_for(300)
        assert tooltip(page) is None, f"{sel}: no tooltip before 0.4 s"
        page.clock.run_for(100)
        shown = tooltip(page)
        assert shown is not None, f"{sel}: the tooltip after 0.4 s"
        want = page_text(page, key)
        assert shown["text"].startswith(want) and tip_of(page, sel) == shown["text"], f"{sel}: its text is its title {want!r}: {shown['text']!r}"
        assert shown["role"] == "tooltip" and shown["hidden"] == "true", f"{sel}: a tooltip box a screen reader is not told: {shown}"
        assert tooltip_at(page, sel) == where, f"{sel}: {where} the button: {tooltip_at(page, sel)}"
        assert page.evaluate("getComputedStyle(document.getElementById('tooltip')).pointerEvents") == "auto", f"{sel}: it can be hovered"
        page.mouse.move(case.width // 2, 500)
        assert tooltip(page) is None, f"{sel}: gone with the mouse"
        page.clock.run_for(500)
        assert tooltip(page) is None, f"{sel}: and not back"


@pytest.mark.clock
def test_the_tooltip_stays_while_the_mouse_is_on_it_or_on_its_way(page, case):
    """A tooltip shown by hover stays while the mouse goes from its button
    over the gap onto it, under the button and above it, and goes where
    the mouse leaves both (WCAG 1.4.13; AP PageLeftovers, D6-D). Fails on
    the page before, where the gap takes the tip away."""
    wait_rooms(page)
    pause_clock(page)
    for sel, where in (("#view-tiles", "below"), ("#rooms .room .tile-info", "above")):
        hover(page, sel)
        page.clock.run_for(400)
        assert tooltip_at(page, sel) == where, f"{sel}: the tooltip {where} it"
        button, tip = boxes(page, page.locator(sel).first, "#tooltip")
        upper, lower = (tip, button) if where == "above" else (button, tip)
        gap = (upper["y"] + upper["height"] + lower["y"]) / 2
        assert lower["y"] - upper["y"] - upper["height"] > 2, f"{sel}: a gap between the two: {button} {tip}"
        for at, x, y in (("in the gap", button["x"] + button["width"] / 2, gap),
                         ("on the tip", tip["x"] + tip["width"] / 2, tip["y"] + tip["height"] / 2)):
            page.mouse.move(x, y)
            page.clock.run_for(1000)
            assert tooltip_at(page, sel) == where, f"{sel}: {at}, the tooltip stays: {tooltip(page)}"
        page.mouse.move(case.width // 2, 500)
        assert tooltip(page) is None, f"{sel}: gone where the mouse leaves both"


# A button of the test that counts its presses, laid where the tooltip is shown.
UNDER = """() => {
  const r = document.getElementById('tooltip').getBoundingClientRect();
  const b = document.createElement('button');
  b.type = 'button';
  b.id = 'test-under';
  b.textContent = 'under';
  b.style.cssText = `position: fixed; left: ${r.left}px; top: ${r.top}px; width: ${r.width}px; height: ${r.height}px; z-index: 50; padding: 0`;
  b.dataset.presses = '0';
  b.addEventListener('click', () => { b.dataset.presses = Number(b.dataset.presses) + 1; });
  document.body.append(b);
}"""


def press(page, x, y):
    """A press of the mouse at x, y that lasts as a user's does: the page's
    time passes between the button's going down and up, in which it draws
    what the press has changed. The tooltip's text while the button was
    down, None for no tooltip then."""
    page.mouse.move(x, y)
    page.mouse.down()
    page.clock.run_for(100)
    down = tip_text(page)
    page.mouse.up()
    return down


@pytest.mark.clock
def test_a_press_on_the_tooltip_presses_nothing(page, case):
    """A press on a tooltip shown by hover takes it away and presses
    nothing: ☰, open beside it, stays open and keeps the focus, and a
    button that the tip covers counts the second press alone (AP
    PageLeftovers, D6-D). Fails on the page before, where the press goes
    through the tip."""
    wait_rooms(page)
    pause_clock(page)
    page.locator("#nav-menu > summary").click()
    page.locator("#nav-menu .menu-items").wait_for(state="visible")
    focus = page.evaluate_handle("document.activeElement")
    hover(page, "#view-tiles")
    page.clock.run_for(400)
    tip = boxes(page, "#tooltip")[0]
    assert press(page, tip["x"] + tip["width"] / 2, tip["y"] + tip["height"] / 2), "the tip stays while the button is down"
    assert tooltip(page) is None, "the press takes the tip away"
    assert page.locator("#nav-menu").get_attribute("open") is not None, "☰ stays open"
    assert page.evaluate("(e) => document.activeElement === e && e !== document.body", focus), "and keeps the focus"
    page.keyboard.press("Escape")
    page.evaluate(HIDEABLE)
    try:
        hover(page, "#test-hide")
        page.clock.run_for(400)
        page.evaluate(UNDER)
        tip = boxes(page, "#tooltip")[0]
        x, y = tip["x"] + tip["width"] / 2, tip["y"] + tip["height"] / 2
        presses = "document.getElementById('test-under').dataset.presses"
        press(page, x, y)
        assert page.evaluate(presses) == "0" and tooltip(page) is None, f"the first press presses nothing: {page.evaluate(presses)}"
        press(page, x, y)
        assert page.evaluate(presses) == "1", "the second reaches what the tip covered"
    finally:
        page.evaluate("() => { for (const id of ['test-under', 'test-hide', 'test-fold']) document.getElementById(id)?.remove(); }")


@pytest.mark.clock
def test_a_button_is_named_by_its_title_else_by_its_name(page, case):
    """The tooltip says the button's title where it has one, else its
    name: ☰'s, the room's Devices, a Cube's ⋯ in System settings, whose
    text is its name alone, and a copy icon's. The title's wording is the
    button's description in the accessibility tree where it is not its
    name, so that a screen reader keeps what the title told it."""
    wait_rooms(page)
    pause_clock(page)
    hover(page, "#rooms .room .tile-info")
    page.clock.run_for(400)
    shown = tooltip(page)
    name = page.locator("#rooms .room .tile-info").first.get_attribute("aria-label")
    assert shown["text"] == page_text(page, "room.devicesTitle") and shown["text"] != name, f"a title wording more than the name: {shown['text']!r}, {name!r}"
    desc = page.evaluate("(s) => document.querySelector(s).getAttribute('aria-description')", "#rooms .room .tile-info")
    assert desc == shown["text"], f"the title's wording is its description: {desc!r}"
    assert ax_name(page, "#rooms .room .tile-info") == name, "its accessible name is the name"
    assert ax_name(page, "#rooms .room .tile-info", "description") == shown["text"], "its accessible description is the title's wording"
    page.mouse.move(case.width // 2, 500)
    show_view(page, "system")
    sel = "#cubes-list .cube-dots-sum"
    page.locator(sel).first.wait_for(state="visible")
    hover(page, sel)
    page.clock.run_for(400)
    shown = tooltip(page)
    name = page.locator(sel).first.get_attribute("aria-label")
    assert shown and shown["text"] == name and page.locator(sel).first.get_attribute("aria-description") is None, f"no title: its name is its tooltip: {shown}, {name!r}"
    assert page.locator(sel).first.get_attribute("title") is None, "and the browser's title is not there"


@pytest.mark.clock
def test_the_tooltip_shows_at_once_on_keyboard_focus_and_goes_with_it(page, case):
    """A button the Tab key reaches shows its tooltip at once, no 0.4 s;
    Escape and the focus leaving take it away, and so does a key that
    presses the button, which opens ☰ as it did: the menu is not closed by
    the tooltip, nor the tooltip kept by the menu."""
    wait_rooms(page)
    pause_clock(page)
    tab_to(page, "#view-tiles")
    assert tooltip_at(page, "#view-tiles") == "below", "at once, under the header's button"
    assert page.evaluate("getComputedStyle(document.getElementById('tooltip')).pointerEvents") == "none", "the focus's takes no pointer"
    page.keyboard.press("Escape")
    assert tooltip(page) is None, "Escape takes it away"
    tab_to(page, "#view-tiles")
    assert tooltip(page) is not None, "shown again at the next focus"
    page.evaluate("document.activeElement.blur()")
    assert tooltip(page) is None, "the focus leaving takes it away"
    tab_to(page, "#nav-menu > summary")
    assert tooltip_at(page, "#nav-menu > summary") == "below", "☰'s tooltip at once"
    page.keyboard.press("Enter")
    page.locator("#nav-menu .menu-items").wait_for(state="visible")
    assert tooltip(page) is None, "pressing ☰ takes the tooltip away and opens its menu"
    assert page.locator("#nav-menu").get_attribute("open") is not None, "the menu stays open"
    page.keyboard.press("Escape")
    assert page.locator("#nav-menu").get_attribute("open") is None, "Escape closes the menu as before"
    tab_to(page, "#rooms .room .tile-info")
    assert tooltip_at(page, "#rooms .room .tile-info") == "above", "a room's button: above it"


@pytest.mark.clock
def test_the_focus_a_menu_gives_back_at_escape_shows_no_tooltip(page, case):
    """☰ opened by the keyboard (ArrowDown, the focus in its list) and closed by Escape gives the focus back to
    its button, which is :focus-visible, but that is no arrival of the
    keyboard there: no tooltip shows for it, and the next focus the keyboard
    brings shows its own. The quiet lasts until Escape's release or the next
    key or press, not for a time (the clock is paused here)."""
    wait_rooms(page)
    pause_clock(page)
    summary = "#nav-menu > summary"
    tab_to(page, summary)
    page.keyboard.press("ArrowDown")  # opens it with the focus on its first item, which Escape then gives back
    page.locator("#nav-menu .menu-items").wait_for(state="visible")
    assert page.evaluate("document.activeElement.closest('#nav-menu .menu-items') !== null"), "the focus is in the menu's list"
    page.keyboard.press("Escape")
    assert page.locator("#nav-menu").get_attribute("open") is None, "Escape closes the menu"
    assert page.evaluate("(s) => document.activeElement === document.querySelector(s)", summary), "the menu gave ☰'s button the focus back"
    assert page.evaluate("(s) => document.querySelector(s).matches(':focus-visible')", summary), "a focus that is :focus-visible, the case of the loop"
    assert tooltip(page) is None, "and shows no tooltip after Escape"
    # Escape's release ended the quiet: the keyboard's next focus, here a script's after it, shows its tip
    page.evaluate("document.querySelector('#view-tiles').focus()")
    assert tooltip_at(page, "#view-tiles") == "below", "the focus after Escape's release shows its tooltip"
    # Escape held down: only another key ends the quiet, not a time
    tab_to(page, summary)
    page.keyboard.press("ArrowDown")
    page.locator("#nav-menu .menu-items").wait_for(state="visible")
    assert page.evaluate("document.activeElement.closest('#nav-menu .menu-items') !== null"), "the focus is in the menu's list again"
    page.keyboard.down("Escape")
    try:
        assert page.locator("#nav-menu").get_attribute("open") is None, "Escape (not yet released) closes the menu"
        page.clock.run_for(1000)
        assert tooltip(page) is None, "no tooltip after Escape, however long"
        for _ in range(40):
            page.keyboard.press("Tab")
            if page.evaluate("!!document.activeElement.dataset.tip"):
                break
        assert page.evaluate("document.activeElement !== document.querySelector(%r)" % summary), "the next key moved the focus on"
        assert tip_text(page) == page.evaluate("document.activeElement.dataset.tip"), "the next icon button the keyboard reaches shows its tooltip"
    finally:
        page.keyboard.up("Escape")


@pytest.mark.clock
def test_a_menu_and_the_tooltip_do_not_close_each_other(page, case):
    """With ☰ open, a hover onto the Rooms button shows its tooltip and
    leaves the menu open; the menu's own keys, Escape, close the menu and
    take the tooltip too, and the press that opens a menu takes the
    tooltip of its button away at once."""
    wait_rooms(page)
    pause_clock(page)
    hover(page, "#nav-menu > summary")
    page.clock.run_for(400)
    assert tip_text(page) is not None, "☰'s tooltip"
    page.locator("#nav-menu > summary").click()
    page.locator("#nav-menu .menu-items").wait_for(state="visible")
    assert tooltip(page) is None, "the press takes it away"
    hover(page, "#view-tiles")
    page.clock.run_for(400)
    assert tooltip_at(page, "#view-tiles") == "below", "another button's tooltip with the menu open"
    assert page.locator("#nav-menu").get_attribute("open") is not None, "the menu is not closed by it"
    page.keyboard.press("Escape")
    assert page.locator("#nav-menu").get_attribute("open") is None and tooltip(page) is None, "Escape closes both"


@pytest.mark.clock
def test_a_page_scrolling_under_a_still_mouse_shows_no_tooltip(page, case):
    """The mouse rests where a button is not; the page scrolls and the
    button comes under the mouse: no tooltip, however long the mouse stays,
    for the mouse has moved nothing (the browser's own hover follows the
    scroll, which a title does not wait for: the tooltip is for the user who
    moves onto a button). The next real move of the mouse on the button
    shows it."""
    wait_rooms(page)
    page.evaluate(BELOW)
    pause_clock(page)
    try:
        page.mouse.move(212, 212)
        page.clock.run_for(100)
        page.evaluate("window.scrollTo({ top: 1500, behavior: 'instant' })")
        assert wait_until(page, "Math.round(window.scrollY) === 1500", 3), "scrolled"
        assert wait_until(page, "document.querySelector('#test-below').matches(':hover')", 3), "the button comes under the mouse (the browser's own hover follows the scroll)"
        page.clock.run_for(1000)
        assert tooltip(page) is None, f"no tooltip for a mouse that did not move: {tip_text(page)!r}"
        page.mouse.move(214, 213)
        page.clock.run_for(400)
        assert tooltip_at(page, "#test-below") == "above", "a real move of the mouse shows it"
        page.evaluate("window.scrollTo({ top: 1300, behavior: 'instant' })")
        assert wait_until(page, "Math.round(window.scrollY) === 1300", 3), "scrolled on"
        assert wait_until(page, "!document.getElementById('tooltip')", 3), "a scroll that moves the button takes the tooltip away (the browser sends its event with its next frame)"
    finally:
        page.evaluate("() => { document.getElementById('test-below')?.remove(); document.getElementById('test-spacer')?.remove(); window.scrollTo(0, 0); }")


@pytest.mark.clock
def test_the_tooltip_in_a_modal_dialog_is_drawn_in_it(page, case):
    """A button in a modal dialog shows its tooltip inside the dialog,
    above the button, or it would lie under the dialog's top layer, as the
    bubble of a copy does; once the dialog is closed, a button of the body
    has it in the body again."""
    wait_rooms(page)
    pause_clock(page)
    page.evaluate(MODAL)
    try:
        hover(page, "#test-in-modal")
        page.clock.run_for(400)
        assert tooltip_at(page, "#test-in-modal") == "above", "above the button in the dialog"
        assert page.evaluate("!!document.querySelector('#test-modal #tooltip')"), "the box lies in the dialog"
        assert tip_text(page) == "Test button in a dialog", "its text"
        page.mouse.move(case.width // 2, 500)
        page.evaluate("document.getElementById('test-modal').close()")
    finally:
        page.evaluate("() => document.getElementById('test-modal')?.remove()")
    hover(page, "#rooms .room .tile-info")
    page.clock.run_for(400)
    assert tooltip_at(page, "#rooms .room .tile-info") == "above" and page.evaluate("document.getElementById('tooltip').closest('dialog') === null"), \
        "back in the body for a button of the page"


# A touch of the finger at a place, through the browser's own: type is touchStart,
# touchMove or touchEnd.
def touch(cdp, kind, x, y):
    points = [] if kind == "touchEnd" else [{"x": x, "y": y, "id": 1}]
    cdp.send("Input.dispatchTouchEvent", {"type": kind, "touchPoints": points})


def centre_of(page, sel):
    """The middle of the first element of sel, scrolled into view."""
    loc = page.locator(sel).first
    loc.scroll_into_view_if_needed()
    box = loc.bounding_box()
    return box["x"] + box["width"] / 2, box["y"] + box["height"] / 2


@pytest.mark.clock
@pytest.mark.browser_context_args(has_touch=True)
def test_a_hold_of_0_5_s_shows_the_tooltip_and_its_release_does_not_press(page, case):
    """On a touch screen a finger held 0.5 s on an icon-only button shows
    its tooltip above it, and lifting the finger does not press the button;
    a short tap presses it and shows none; a finger that moves away is a
    scroll and shows none. The next tap on the button presses it again."""
    wait_rooms(page)
    pause_clock(page)
    sel = "#rooms .room .tile-info"
    x, y = centre_of(page, sel)
    cdp = page.context.new_cdp_session(page)
    try:
        touch(cdp, "touchStart", x, y)
        page.clock.run_for(400)
        assert tooltip(page) is None, "no tooltip before 0.5 s"
        page.clock.run_for(100)
        assert tooltip_at(page, sel) == "above", "the tooltip above the held button"
        touch(cdp, "touchEnd", x, y)
        page.clock.run_for(50)
        assert page.locator(sel).first.get_attribute("aria-expanded") == "false", "the release of a hold does not press"
        assert tooltip(page) is not None, "the tooltip stays for the finger's release"
        # a short tap: it presses, and shows nothing
        touch(cdp, "touchStart", x, y)
        page.clock.run_for(100)
        touch(cdp, "touchEnd", x, y)
        assert wait_until(page, "document.querySelector('#rooms .room .tile-info').getAttribute('aria-expanded') === 'true'", 3), "a short tap presses"
        page.clock.run_for(1000)
        assert tooltip(page) is None, "and shows no tooltip"
        # a finger moving away is a scroll, not a hold
        x, y = centre_of(page, sel)
        touch(cdp, "touchStart", x, y)
        touch(cdp, "touchMove", x, y - 30)
        page.clock.run_for(700)
        assert tooltip(page) is None, "a moving finger shows no tooltip"
        touch(cdp, "touchEnd", x, y - 30)
    finally:
        cdp.detach()


@pytest.mark.clock
def test_a_button_that_is_hidden_shows_no_tooltip(page, case):
    """A button that is hidden before its hover time has run out, as the
    mouse rests on where it was, shows no tooltip; one whose tooltip shows
    loses it where it is hidden, and where the fold it is in closes."""
    wait_rooms(page)
    page.evaluate(HIDEABLE)
    pause_clock(page)
    try:
        hover(page, "#test-hide")
        page.clock.run_for(200)
        page.evaluate("document.getElementById('test-hide').hidden = true")
        assert not page.evaluate("document.getElementById('test-hide').getClientRects().length"), "the button is hidden"
        page.clock.run_for(400)
        assert tooltip(page) is None, f"no tooltip for a hidden button: {tip_text(page)!r}"
        page.evaluate("document.getElementById('test-hide').hidden = false")
        page.mouse.move(case.width // 2, 600)
        hover(page, "#test-hide")
        page.clock.run_for(400)
        assert tooltip_at(page, "#test-hide") == "above", "shown again once it is not hidden"
        page.evaluate("document.getElementById('test-hide').hidden = true")
        assert wait_until(page, "!document.getElementById('tooltip')", 3), "a button hidden while its tooltip shows takes it away"
        page.mouse.move(case.width // 2, 600)
        hover(page, "#test-in-fold")
        page.clock.run_for(400)
        assert tooltip_at(page, "#test-in-fold") == "above", "a button in an open fold shows its tooltip"
        page.evaluate("document.getElementById('test-fold').open = false")
        assert wait_until(page, "!document.getElementById('tooltip')", 3), "the fold closing takes the tooltip of a button in it away"
    finally:
        page.evaluate("() => { document.getElementById('test-hide')?.remove(); document.getElementById('test-fold')?.remove(); }")


@pytest.mark.clock
@pytest.mark.browser_context_args(has_touch=True)
def test_a_finger_down_on_an_icon_button_keeps_the_browsers_long_press_menu_away(page, case):
    """The browser's own long press, a context menu that Android 12 and later
    send at about 0.4 s, before the hold of 0.5 s that shows the tooltip,
    is prevented while a finger is down on a button with a tip, and not on a
    text button, on a plain element or for another target than the button
    held, nor once the finger is up; style.css lets no callout or selection
    start on such a button (-webkit-touch-callout, which only iOS has, is not
    read here)."""
    wait_rooms(page)
    pause_clock(page)
    page.evaluate("""() => { const d = document.createElement('div'); d.id = 'test-plain';
      d.style.cssText = 'position: fixed; left: 0; top: 300px; width: 60px; height: 60px'; document.body.append(d); }""")
    icon, text, plain = "#rooms .room .tile-info", "#rooms .room .room-name-btn", "#test-plain"
    cdp = page.context.new_cdp_session(page)
    try:
        x, y = centre_of(page, icon)
        touch(cdp, "touchStart", x, y)
        assert page.evaluate(CONTEXT_MENU, icon), "a finger down on an icon button: its context menu is prevented"
        assert not page.evaluate(CONTEXT_MENU, text), "not another element's"
        touch(cdp, "touchEnd", x, y)
        page.clock.run_for(50)
        assert not page.evaluate(CONTEXT_MENU, icon), "once the finger is up it is not prevented"
        # a hold that showed the tip keeps it away, through the release and its click
        x, y = centre_of(page, icon)
        touch(cdp, "touchStart", x, y)
        page.clock.run_for(500)
        assert tooltip(page) is not None, "the hold shows the tooltip"
        assert page.evaluate(CONTEXT_MENU, icon), "after the hold it is prevented"
        touch(cdp, "touchEnd", x, y)
        page.clock.run_for(50)
        # a text button and a plain element have no tip to keep it for
        for sel, what in ((text, "a text button"), (plain, "a plain element")):
            x, y = centre_of(page, sel)
            touch(cdp, "touchStart", x, y)
            assert not page.evaluate(CONTEXT_MENU, sel), f"{what}: its context menu is the browser's"
            touch(cdp, "touchEnd", x, y)
            page.clock.run_for(50)
        assert page.evaluate("(s) => getComputedStyle(document.querySelector(s)).userSelect", icon) == "none", "no selection starts on an icon button"
        assert page.evaluate("(s) => getComputedStyle(document.querySelector(s)).userSelect", plain) != "none", "text and plain elements stay selectable"
    finally:
        cdp.detach()
        page.evaluate("document.getElementById('test-plain')?.remove()")
