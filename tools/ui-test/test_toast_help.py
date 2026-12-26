# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The help about the messages at the page's foot (shared/toasthelp.tsx,
toastbar.tsx, help.tsx, float.tsx, popup.ts; AP UiCleanup, D94-A, D90-A,
Block 13), written from the plan's rules: the "?" at the left end of the
bar opens a box above it, its left edge in line with the button's, up to the
room above the bar and the whole window where less than 240 px are free,
scrolling inside; it follows the bar, closes with it, and closes by the "?"
again, by Escape, by a press outside and by the focus leaving it, the focus
going back to the "?" by Escape alone; where it takes the whole window it
covers the bar's "?" and draws one of its own in the same place, pressed;
every time of the messages stands while it is open; its text follows the
language, the setting "Messages stay until closed", the setting "Shown in
full" and the system's wish for less motion; it is no card of the column and
no result line, and it has its contrast.

The page's clock is paused (pause_clock) as in test_toast_column.py: CSS
transitions and the browser's own events do not run on it, so the state of
the column is read from the store (toast_look: `help`, `counting`, a card's
`elapsed`) and a place once the column's transitions are over (toasts_placed).
The wheel and the keys are the browser's own (mouse.wheel, keyboard.press)."""
import json
import pathlib
import re

import pytest

from conftest import HEIGHT
from helpers import (TOAST, ax_name, axe_results, click_in, has_focus, heading_levels, motion, page_text, settled, toast_calm, toast_look, toast_pile, toast_settle, toast_stay,
                     toast_unguarded, toasts_placed, wait_until, hold_transitions, transitions_at)

BAR = "#toasts .toast-bar"
HELP = "#toasts .toast-bar .help-btn"
BOX = "#toast-help"
BODY = "#toast-help .float-body"
OWN = "#toast-help .help-btn"
SHORT = 280  # a window high enough for the bar and not for the box above it: less than 240 px of room above the "?"
KINDS = ("error", "question", "warning", "success", "info")
LANGS = ("en", "de", "fr", "it", "nl", "pl")
I18N = pathlib.Path(__file__).resolve().parents[2] / "internal" / "server" / "ui" / "i18n"

# The box, its button and the window at one look (px), and what its body holds.
ACTIVE = "(() => { const a = document.activeElement; return a ? (a.id || a.className || a.tagName) : null; })()"

LOOK = """() => {
  const box = document.getElementById('toast-help'), button = document.querySelector('#toasts .toast-bar .help-btn');
  const body = box && box.querySelector('.float-body'), own = box && box.querySelector('.help-btn');
  const r = (e) => { if (!e) return null; const x = e.getBoundingClientRect(); return { x: x.x, y: x.y, right: x.right, bottom: x.bottom, w: x.width, h: x.height }; };
  return { box: r(box), button: r(button), own: r(own), inert: !!button && button.inert, shown: !!box && !box.classList.contains('hidden') && box.getClientRects().length > 0,
    body: body && { client: body.clientHeight, scroll: body.scrollHeight, top: body.scrollTop, across: body.scrollWidth - body.clientWidth,
      overflow: getComputedStyle(body).overflowY },
    w: innerWidth, h: innerHeight };
}"""


def look(page):
    return page.evaluate(LOOK)


def with_bar(page, *kinds):
    """Messages that stay, the first the pile's front card, the others folded into the pile: the bar shows (from two cards in the pile)."""
    texts = toast_pile(page, *(kinds or ("error", "question", "warning", "success")), prefix="M", end=".")
    assert page.locator(BAR).is_visible(), "the bar shows"
    return texts


def opened(page):
    """The help opened by a click on the "?": the store says it, the box is drawn and the column placed."""
    page.locator(HELP).click()
    assert wait_until(page, "MassimoParts.toast.inspect().help === true", 5), f"the help is open: {toast_look(page)}"
    page.locator(BOX).wait_for(state="visible")
    assert toasts_placed(page), "the column is placed"


def shut(page, how):
    """Whether the help has closed (waits for it, 3 s scaled): the store's word and the box, hidden by the class "hidden"."""
    return wait_until(page, "MassimoParts.toast.inspect().help === false && (() => { const b = document.getElementById('toast-help'); return !b || b.classList.contains('hidden'); })()", 3), how


def is_closed(page, how):
    ok, _ = shut(page, how)
    assert ok, f"the help closed by {how}: {look(page)} {toast_look(page)}"


def text_of(page):
    return page.evaluate("document.getElementById('toast-help').textContent")


def short_window(page, height=SHORT):
    """The window made height px high with the help open: the box takes the whole window, 16 px inside it, over the bar's "?" and with one of its
    own (the window's resize event comes in a frame of the browser's own: waited for by what is checked). Returns the look."""
    page.set_viewport_size({"width": page.viewport_size["width"], "height": height})
    ok, got = settled(page, lambda: look(page), lambda g: (g["h"] == height and abs(g["box"]["y"] - 16) <= 1 and abs(g["box"]["bottom"] - (height - 16)) <= 1
                                                       and g["own"] is not None and g["inert"]))
    assert ok and toasts_placed(page), f"the box takes the whole window and draws its own ?: {got}"
    return look(page)


def in_place(got):
    """Whether the box's own "?" is where the bar's is, to a px, in a look."""
    return got["own"] is not None and all(abs(got["own"][k] - got["button"][k]) <= 1 for k in ("x", "y", "w", "h"))


def test_the_bar_has_the_help_at_its_left_end(column):
    """The "?" is the first of the bar's buttons, named after the messages, with the tooltip "About these messages", a button of the bar's
    size, and it opens a dialog its aria says: collapsed, controlling the box, with the popup's role."""
    page = column
    with_bar(page)
    names = page.locator(f"{BAR} > *").evaluate_all("(e) => e.map((x) => x.tagName + ':' + (x.className.baseVal ?? x.className))")
    assert "help-btn" in names[0], f"the first in the bar: {names}"
    button = page.locator(HELP)
    assert page.locator(f"{BAR} .help-btn").count() == 1, "one help in the bar"
    assert button.get_attribute("aria-label") == page_text(page, "help.button", label=page_text(page, "toast.help.what")), "named after the messages"
    assert button.get_attribute("data-tip") == page_text(page, "toast.help.title"), "its tooltip says what it opens"
    assert [button.get_attribute(a) for a in ("aria-expanded", "aria-controls", "aria-haspopup")] == ["false", "toast-help", "dialog"], "its aria"
    stash = page.locator(f"{BAR} .toast-stash").bounding_box()
    got = button.bounding_box()
    assert abs(got["width"] - stash["width"]) <= 1 and abs(got["height"] - stash["height"]) <= 1, f"as large as the bar's other buttons: {got} {stash}"
    assert got["x"] < stash["x"], f"the left end: {got} {stash}"
    assert not look(page)["shown"], "no box drawn before it is asked"
    assert page.locator(f"{BOX} *").count() == 0, "and none of its text in the page"


def test_a_lone_card_has_no_bar_and_so_no_help(column):
    """The help belongs to the bar: a column with one card shows none, nor a "?"."""
    page = column
    toast_stay(page, "Alone.", "error")
    toast_settle(page)
    assert not page.locator(BAR).is_visible() and not page.locator(HELP).is_visible(), "no bar, no help"


def test_the_help_opens_above_its_button_in_line_with_it_and_inside_the_window(column):
    """The box lies GAP above the button, its left edge where the button's is and its right edge at the column's (the column's width less the
    bar's edge), inside the window at both widths, in a dialog of its own named by its title, the focus in its body; it holds a sign of each kind,
    and no card of the column."""
    page = column
    with_bar(page)
    cards = [c["text"] for c in toast_look(page)["cards"]]
    opened(page)
    got = look(page)
    box, button = got["box"], got["button"]
    assert got["shown"] and box["bottom"] <= button["y"], f"above its button: {box} {button}"
    assert 2 <= button["y"] - box["bottom"] <= 8, f"a few px over it: {box} {button}"
    assert abs(box["x"] - button["x"]) <= 1, f"in line with the button: {box} {button}"
    column_box = page.locator("#toasts .toast-cell.front").bounding_box()
    assert abs(box["right"] - (column_box["x"] + column_box["width"])) <= 1, f"as wide as the column from there: {box} {column_box}"
    assert box["x"] >= 15 and box["right"] <= got["w"] - 15 and box["y"] >= 15, f"inside the window: {box} {got['w']}"
    assert got["body"]["overflow"] == "auto" and got["body"]["across"] <= 0, f"scrolls inside, never across: {got['body']}"
    over = page.evaluate("([x, y]) => { const e = document.elementFromPoint(x, y); return !!e && !!e.closest('#toast-help'); }", [box["x"] + box["w"] / 2, box["bottom"] - 6])
    assert over, "the box lies over the closed column's cards (the front card is under its foot), which have z-index up to 700"
    assert page.locator(BOX).get_attribute("role") == "dialog", "a dialog"
    title = page.locator(BOX).get_attribute("aria-labelledby")
    assert page.locator(f"#{title}").inner_text() == page_text(page, "toast.help.title"), "named by its title"
    assert page.locator(HELP).get_attribute("aria-expanded") == "true", "the button says it is open"
    assert has_focus(page, BODY, 3), "the focus is in the box's body, which the keyboard scrolls"
    assert page.locator(BODY).get_attribute("tabindex") == "0", "which is in the Tab order of every browser, as a scroller of Chromium's own is not in an older one"
    assert page.locator(f"{BOX} .toast-sign").count() >= len(KINDS), "a sign of each kind"
    assert page.locator(f"{BOX} .toast-card, {BOX} .toast-chip, {BOX} .toast-clock, {BOX} .toast-strip, {BOX} .toast-bar").count() == 0, \
        "no sample is a card, a count, a time line or a bar of the column"
    assert [c["text"] for c in toast_look(page)["cards"]] == cards, "no card was added by it"
    assert page.locator(TOAST).count() == len(cards), "nor drawn"


def test_the_help_scrolls_inside_by_the_keyboard_and_the_wheel(column):
    """Its text is longer than the box: the body scrolls by Page Down and the arrows (the box leaves the keys to itself) and by the wheel, and the
    page behind does not move; Escape closes it with the focus on the "?"."""
    page = column
    with_bar(page)
    page.evaluate("() => { const d = document.createElement('div'); d.style.height = '3000px'; document.body.appendChild(d); }")
    opened(page)
    body = look(page)["body"]
    assert body["scroll"] > body["client"] + 50, f"more than it shows: {body}"
    page.keyboard.press("PageDown")
    assert wait_until(page, "document.querySelector('#toast-help .float-body').scrollTop > 0", 3), f"Page Down scrolls the body: {look(page)['body']}"
    after_key = look(page)["body"]["top"]
    page.keyboard.press("ArrowDown")
    assert wait_until(page, f"document.querySelector('#toast-help .float-body').scrollTop > {after_key}", 3), "and so does the arrow"
    assert not toast_look(page)["open"], "the pile did not open by the keys"
    page.evaluate("document.querySelector('#toast-help .float-body').scrollTop = 0")
    box = page.locator(BOX).bounding_box()
    page.mouse.move(box["x"] + box["width"] / 2, box["y"] + box["height"] / 2)
    page.mouse.wheel(0, 200)
    assert wait_until(page, "document.querySelector('#toast-help .float-body').scrollTop > 0", 3), f"the wheel scrolls the body: {look(page)['body']}"
    assert page.evaluate("window.scrollY") == 0, "the page behind stays"
    page.keyboard.press("Escape")
    is_closed(page, "Escape")
    assert has_focus(page, HELP, 3), "the focus is back on the ?"


def test_a_window_without_room_above_gives_the_box_the_whole_window(column):
    """Where less than 240 px are free above the "?" the box takes the whole window, 16 px inside it at the top and the foot, over its button,
    its text scrolling inside; with room it stays above the button."""
    page = column
    with_bar(page)
    roomy = look(page)
    assert roomy["button"]["y"] > 240 + 20, f"room above the button in the test's window: {roomy['button']}"
    opened(page)
    assert look(page)["box"]["bottom"] <= look(page)["button"]["y"], "above the button where there is room"
    page.set_viewport_size({"width": page.viewport_size["width"], "height": 280})
    # the window's resize event comes in a frame of the browser's own, and the box is placed by it: waited for by what is checked
    ok, got = settled(page, lambda: look(page), lambda g: g["h"] == 280 and abs(g["box"]["y"] - 16) <= 1 and abs(g["box"]["bottom"] - (280 - 16)) <= 1)
    assert ok and toasts_placed(page), f"the box takes the whole window: {got}"
    got = look(page)
    box, button = got["box"], got["button"]
    assert 240 > button["y"] - 20, f"under 240 px of room above the button: {button}"
    assert abs(box["y"] - 16) <= 1 and abs(box["bottom"] - (280 - 16)) <= 1, f"the whole window, 16 px inside it: {box}"
    assert box["bottom"] > button["y"], f"over its button: {box} {button}"
    assert got["body"]["scroll"] > got["body"]["client"], f"scrolling inside: {got['body']}"
    page.keyboard.press("Escape")
    is_closed(page, "Escape in a short window")
    assert has_focus(page, HELP, 3), "the focus is back on the ?"


def test_the_help_closes_by_the_button_by_escape_and_by_a_press_outside(column):
    """The "?" again, Escape and a press outside close it and only it (the pile stays shut, nothing else opens): Escape gives the focus back to the "?",
    a press on a control leaves it there, and a press on the page leaves it on none (the "?" is in the front card's cell, which a focus holds)."""
    page = column
    with_bar(page)
    page.evaluate("""() => { const b = document.createElement('button'); b.id = 'probe'; b.textContent = 'probe'; b.style.cssText = 'position:fixed;left:4px;top:45%;z-index:2000';
      document.body.appendChild(b); }""")
    opened(page)
    page.locator(HELP).click()
    is_closed(page, "the ? again")
    assert not toast_look(page)["open"] and page.locator(HELP).get_attribute("aria-expanded") == "false", "closed, and the button says so"
    opened(page)
    page.keyboard.press("Escape")
    is_closed(page, "Escape")
    assert has_focus(page, HELP, 3) and not toast_look(page)["open"], "the focus back on the ?, the pile shut"
    opened(page)
    page.locator("#probe").click()
    is_closed(page, "a press on another control")
    assert has_focus(page, "#probe", 3), "the focus stays on the control pressed"
    assert not toast_look(page)["open"], "the pile is shut"
    opened(page)
    page.mouse.click(8, 400)  # the page margin: at 390 px the box covers all but 16 px at each side
    is_closed(page, "a press on the page")
    assert page.evaluate("document.activeElement === document.body"), f"no focus on the column after a press by the mouse: {page.evaluate(ACTIVE)}"
    assert not toast_look(page)["open"], "the pile is shut"


def test_a_press_on_a_card_closes_the_help_and_does_not_open_the_pile(column):
    """The press that takes the box back is not the tap that opens the pile: a tap on a card with the help open only closes the help; the next one
    opens the pile."""
    page = column
    with_bar(page)
    opened(page)
    # the front card's left edge lies left of the box, which starts at the button's x, 16 px inside the card's
    card = page.locator(".toast-cell.front .toast-card").bounding_box()
    box = look(page)["box"]
    assert card["x"] + 8 < box["x"] - 2, f"a point of the card the box leaves: {card} {box}"
    page.mouse.click(card["x"] + 8, card["y"] + card["height"] / 2)
    is_closed(page, "a press on the card")
    assert not toast_look(page)["open"], f"the pile stays shut by the press that took the box back: {toast_look(page)}"
    click_in(page, page.locator(".toast-cell.front .toast-card").bounding_box(), 0.3, 0.5)
    assert wait_until(page, "MassimoParts.toast.inspect().open === true", 5), "the next press opens the pile"


def front_elapsed(page):
    """What the front card has counted, ms (toast_look)."""
    got = toast_look(page)
    return next(c["elapsed"] for c in got["cards"] if c["id"] == got["front"])


def counted_by_the_moving_mouse(page, steps=6, at=(300, 300)):
    """The paused clock run on by 500 ms, steps times, the mouse moved a little before each, from at on: the pointer and the focus are in use, as
    they are for a user who goes on with the page. Returns what the front card counted meanwhile."""
    before = front_elapsed(page)
    for i in range(steps):
        page.mouse.move(at[0] + 7 * i, at[1])
        page.clock.run_for(500)
    return front_elapsed(page) - before


def test_every_time_stands_while_the_help_is_open(column):
    """The cards' times run while the help is closed, stand while it is open (the store does not count, the card's elapsed time does not grow, the
    front card does not turn), and run on once it is closed (UiCleanup.D90-A),
    by a press outside, with the mouse moving after it and nothing blurred."""
    page = column
    with_bar(page)
    run = lambda ms: page.clock.run_for(ms)
    first = toast_look(page)
    run(3000)
    ran = max(c["elapsed"] for c in toast_look(page)["cards"])
    assert ran > max(c["elapsed"] for c in first["cards"]) and toast_look(page)["counting"], f"time runs with the help closed: {toast_look(page)}"
    opened(page)
    page.mouse.move(0, 0)  # the pointer that pressed the ? rests in the front card's cell, which holds its time as the focus there does
    run(500)
    held = toast_look(page)
    assert held["held"] == [] and held["hold"] is None, f"no card is held by the pointer or the focus: {held}"
    assert held["help"] and not held["counting"], f"nothing counts: {held}"
    run(20000)
    later = toast_look(page)
    assert [c["elapsed"] for c in later["cards"]] == [c["elapsed"] for c in held["cards"]], f"no time passed in the cards: {later}"
    assert [c["id"] for c in later["cards"]] == [c["id"] for c in held["cards"]] and later["front"] == held["front"], "the front card did not turn"
    page.mouse.click(8, 400)
    is_closed(page, "a press on the page")
    assert counted_by_the_moving_mouse(page) >= 2500, f"time runs on once it is closed, the mouse moving: {toast_look(page)}"


def test_a_press_outside_leaves_no_focus_on_the_column_and_the_front_card_counts_on(column):
    """The help opened by the mouse and taken back by a press on the page: the focus is on none (not on the "?", which sits in the front card's cell,
    and a focus there holds that card for as long as the pointer or a finger
    moves, UiCleanup.D115-A), no card is held, and the front card counts on
    while the mouse is moved about. The "?" keeps the focus only where the
    keyboard gave it (Escape)."""
    page = column
    with_bar(page)
    opened(page)
    page.mouse.click(8, 400)
    is_closed(page, "a press on the page")
    assert page.evaluate("document.activeElement === document.body"), f"no focus on the column: {page.evaluate(ACTIVE)}"
    page.mouse.move(300, 300)
    page.clock.run_for(100)
    assert toast_look(page)["held"] == [], f"no card is held: {toast_look(page)}"
    assert counted_by_the_moving_mouse(page) >= 2500, f"the front card counts while the mouse moves: {toast_look(page)}"


def test_escape_by_the_keyboard_gives_the_focus_back_to_the_question_mark(column):
    """Opened by the keyboard (Enter on the "?", the focus in the box's body with its ring), Escape gives the focus back to the "?"."""
    page = column
    with_bar(page)
    page.locator(HELP).focus()
    page.keyboard.press("Enter")
    assert wait_until(page, "MassimoParts.toast.inspect().help === true", 5) and has_focus(page, BODY, 3), f"opened, the focus in the box: {page.evaluate(ACTIVE)}"
    assert page.evaluate("document.activeElement.matches(':focus-visible')"), "by the keyboard, as the focus ring says"
    page.keyboard.press("Escape")
    is_closed(page, "Escape")
    assert has_focus(page, HELP, 3), f"the focus back on the ?: {page.evaluate(ACTIVE)}"
    assert not toast_look(page)["open"], "the pile is shut"


def test_the_focus_leaving_the_box_by_the_keyboard_closes_it_and_is_not_taken_back(column):
    """The box is no modal: Shift+Tab from its body goes on to the page, and the box closes (every time stood while it was open), the focus
    staying where it went, on neither the box nor the "?"."""
    page = column
    with_bar(page)
    page.locator(HELP).focus()
    page.keyboard.press("Enter")
    assert wait_until(page, "MassimoParts.toast.inspect().help === true", 5) and has_focus(page, BODY, 3), "opened by the keyboard"
    page.keyboard.press("Shift+Tab")
    is_closed(page, "the focus leaving by Shift+Tab")
    where = page.evaluate("() => { const a = document.activeElement; return { box: !!a.closest('#toast-help'), help: !!a.closest('.help-btn'), body: a === document.body }; }")
    assert not where["box"] and not where["help"] and not where["body"], f"the focus went on, and was not taken back: {where}"
    assert not toast_look(page)["help"], "the times are released"


# A listener of the document's in the bubble phase, after the page's own (popup.ts is in the capture phase): it notes for each Tab whether the page
# held its move back (defaultPrevented), and holds the move back itself while window.__holdTab is set, as where Tab goes on to the browser's own
# controls and no focus event reaches the page.
HOLD_TAB = """() => {
  window.__tabs = [];
  window.__holdTab = true;
  document.addEventListener('keydown', (e) => {
    if (e.key !== 'Tab' || e.shiftKey) return;
    window.__tabs.push(e.defaultPrevented);
    if (window.__holdTab) e.preventDefault();
  });
}"""


def test_tab_from_the_last_control_of_the_box_closes_it_where_it_leaves_the_page(column):
    """Where Tab goes on from the box's last control to the browser's own controls, no focus event reaches the page, so that the focus leaving
    could not close the box: the Tab itself does, and the page leaves its move alone (AP UiCleanup, D129-A). The box holds one control, its
    scrolling body; the test holds the Tab's move back, so that the focus does not go anywhere and only the key is there to close the box."""
    page = column
    with_bar(page)
    page.locator(HELP).focus()
    page.keyboard.press("Enter")
    assert wait_until(page, "MassimoParts.toast.inspect().help === true", 5) and has_focus(page, BODY, 3), "opened by the keyboard"
    page.evaluate(HOLD_TAB)
    page.keyboard.press("Tab")
    is_closed(page, "Tab on the box's last control")
    assert page.evaluate("window.__tabs") == [False], "the page left the Tab's own move alone"


def test_tab_goes_on_inside_the_box_to_its_own_question_mark_and_from_there_closes_it(column):
    """A box that takes the whole window has a "?" of its own in its foot, after its body: Tab from the body goes on to it and the box stays open;
    Tab from it, the last control, closes the box (AP UiCleanup, D129-A)."""
    page = column
    with_bar(page)
    opened(page)
    short_window(page)
    assert has_focus(page, BODY, 3), f"the focus in the box's body: {page.evaluate(ACTIVE)}"
    page.keyboard.press("Tab")
    assert has_focus(page, OWN, 3), f"Tab went on to the box's own ?: {page.evaluate(ACTIVE)}"
    assert toast_look(page)["help"], "the box is open still"
    page.evaluate(HOLD_TAB)
    page.keyboard.press("Tab")
    is_closed(page, "Tab on the box's own ?")
    assert page.evaluate("window.__tabs") == [False], "the page left the Tab's own move alone"


def test_a_focus_in_the_box_goes_back_where_it_came_from_as_the_bar_goes(column):
    """The last messages gone while the keyboard's focus is in the box: the box closes with the bar, and the focus goes to the element outside the
    column that had it before it came in (as it does for a control of the column that goes), not to the page."""
    page = column
    with_bar(page)
    page.evaluate("""() => { const b = document.createElement('button'); b.id = 'probe'; b.textContent = 'probe'; b.style.cssText = 'position:fixed;left:4px;top:45%;z-index:2000';
      document.body.appendChild(b); }""")
    page.locator("#probe").focus()
    page.locator(HELP).focus()
    page.keyboard.press("Enter")
    assert wait_until(page, "MassimoParts.toast.inspect().help === true", 5) and has_focus(page, BODY, 3), "opened, the focus in the box"
    page.evaluate("() => { clearToasts(); }")
    is_closed(page, "the bar going")
    assert has_focus(page, "#probe", 3), f"the focus went back to the control it came from: {page.evaluate(ACTIVE)}"
    assert not toast_look(page)["help"], "no time held"


def test_the_help_closes_with_the_bar(column):
    """With the last messages gone the bar goes, and the help with it: no box open, no time held."""
    page = column
    with_bar(page, "error", "question", "warning")
    opened(page)
    page.evaluate("() => { clearToasts(); }")
    is_closed(page, "the bar going")
    assert not toast_look(page)["help"], "the store does not hold the times for a box that is gone"
    assert not page.locator(BAR).is_visible(), "no bar"


def test_the_help_follows_the_bar_when_the_window_changes(column):
    """The window resized, the box is where its "?" is, in line with it and above it."""
    page = column
    with_bar(page)
    opened(page)
    width = page.viewport_size["width"]
    # the box is where its button is: in line with it and above it, at the window's new height and back (a resize event comes in a frame of its own)
    above = lambda h: lambda g: (g["h"] == h and g["shown"] and abs(g["box"]["x"] - g["button"]["x"]) <= 1
                                 and 2 <= g["button"]["y"] - g["box"]["bottom"] <= 8 and g["button"]["bottom"] <= h)
    for h in (HEIGHT - 150, HEIGHT):
        page.set_viewport_size({"width": width, "height": h})
        ok, got = settled(page, lambda: look(page), above(h))
        assert ok and toasts_placed(page), f"the box above its button at {h} px: {got}"


def test_its_text_says_the_numbers_the_settings_and_the_system_give_it(column, case):
    """The text names what the app does now: the page's language, the number the pile shows in full (setting "Shown in full"), the time a
    resting mouse holds and the press that holds (the constants), "Messages stay until closed" in place of how long they stay, and the line about
    less motion only where the system asks for less."""
    page = column
    with_bar(page)
    num = lambda v, d: page.evaluate("([v, d]) => fmtNum(v, d)", [v, d])
    opened(page)
    text = text_of(page)
    assert page_text(page, "toast.help.title") in text and "{" not in text and "toast.help." not in text, f"words, no placeholder and no key: {text}"
    assert text.startswith(page_text(page, "toast.help.title")), "the title first"
    for s in (f"{num(30, 0)} s", f"{num(0.5, 1)} s", f"{num(1, 0)} s", f"{num(15, 0)} s", f"40 %"):
        assert s in text, f"{s!r} in the text: {text}"
    assert page_text(page, "toast.help.stay.first", offline=page_text(page, "notify.cube_offline.title")) in text, "how long they stay"
    assert page_text(page, "toast.help.stayClosed.first") not in text, "not the other"
    assert page_text(page, "toast.help.line.less") not in text, "no line about less motion"
    page.keyboard.press("Escape")
    is_closed(page, "Escape")
    page.evaluate("setSetting('toastShown', 60)")
    page.evaluate("setSetting('toastStay', true)")
    motion(page, "reduce")
    opened(page)
    text = text_of(page)
    assert "60 %" in text and "40 %" not in text, f"the number follows the setting: {text}"
    assert page_text(page, "toast.help.stayClosed.first") in text and page_text(page, "toast.help.stay.first", offline="x")[:20] not in text, "the other way they stay"
    assert page_text(page, "toast.help.line.less") in text, "the line about less motion"
    page.keyboard.press("Escape")
    is_closed(page, "Escape")
    page.evaluate("setSetting('toastShown', 40)")
    page.evaluate("setSetting('toastStay', false)")
    motion(page, "no-preference")


@pytest.mark.cases("1100-en")
def test_every_language_draws_it_whole_and_inside_the_box(column):
    """In each of the six languages the open box has every word in the language's own text (no key, no placeholder, no tag left), nothing wider
    than the box, and its title first."""
    page = column
    with_bar(page)
    for lang in LANGS:
        page.evaluate(f"() => {{ setSetting('lang', {lang!r}); return changeLanguage({lang!r}).then(applyLanguage); }}")
        assert wait_until(page, f"i18n.lang === {lang!r}", 5), f"the page in {lang}"
        opened(page)
        text = text_of(page)
        want = json.loads((I18N / f"{lang}.json").read_text(encoding="utf-8"))["toast.help.title"]
        assert text.startswith(want), f"{lang}: the title first, {want!r}: {text[:80]}"
        assert not re.search(r"\{|\}|toast\.help\.|<[a-z]+>", text), f"{lang}: nothing of the template is left: {text}"
        got = look(page)
        assert got["body"]["across"] <= 0 and got["box"]["x"] >= 15 and got["box"]["right"] <= got["w"] - 15, f"{lang}: inside the window and the box: {got}"
        gaps = page.evaluate(LEFTS)["gaps"]
        assert gaps and all(g >= 4 for g in gaps), f"{lang}: no sample runs into its text: {gaps}"
        page.keyboard.press("Escape")
        is_closed(page, f"Escape in {lang}")
    page.evaluate("() => { setSetting('lang', 'auto'); return changeLanguage('auto').then(applyLanguage); }")


@pytest.mark.cases("1100-en")
def test_the_help_has_one_text_in_every_language_with_the_same_places_to_fill():
    """Every language holds the same toast.help keys as English, each text with the same {placeholders} and the same tags as English's, and
    none that is left in English (the text of a language is its own)."""
    en = json.loads((I18N / "en.json").read_text(encoding="utf-8"))
    keys = sorted(k for k in en if k.startswith("toast.help."))
    assert len(keys) > 30, f"the help's texts: {keys}"
    holes = lambda s: sorted(re.findall(r"\{[a-zA-Z]+\}|</?[a-z]+>", s))
    for lang in LANGS[1:]:
        data = json.loads((I18N / f"{lang}.json").read_text(encoding="utf-8"))
        assert sorted(k for k in data if k.startswith("toast.help.")) == keys, f"{lang}: the same keys"
        for k in keys:
            assert holes(data[k]) == holes(en[k]), f"{lang} {k}: the same places to fill and tags: {data[k]!r} against {en[k]!r}"
            if len(en[k]) > 25:
                assert data[k] != en[k], f"{lang} {k}: translated"


STYLE = """() => {
  const read = (e) => { const c = getComputedStyle(e), i = getComputedStyle(e.querySelector('svg'));
    return [c.color, c.backgroundColor, c.borderTopColor, c.borderTopLeftRadius, i.width, i.height, e.getAttribute('aria-label'), e.getAttribute('data-tip'),
      e.getAttribute('aria-expanded'), e.getAttribute('aria-controls'), e.getAttribute('aria-haspopup'), e.classList.contains('active')]; };
  return [read(document.querySelector('#toasts .toast-bar .help-btn')), read(document.querySelector('#toast-help .help-btn'))];
}"""

# the left edge of everything in the box's body, how far each sample (what is drawn in it, too) ends from its text, and how wide the samples are
LEFTS = """() => {
  const own = document.querySelector('#toast-help .help-btn');
  const body = document.querySelector('#toast-help .float-body');
  const lefts = [...body.querySelectorAll('*')].filter((e) => e.getClientRects().length).map((e) => e.getBoundingClientRect().left);
  return { own: own ? own.getBoundingClientRect().right : null, least: Math.min(...lefts), across: body.scrollWidth - body.clientWidth,
    samples: [...body.querySelectorAll('.toast-help-sample')].map((e) => e.getBoundingClientRect().width),
    gaps: [...body.querySelectorAll('.toast-help-row')].map((r) => {
      const s = r.querySelector('.toast-help-sample'), w = r.querySelector('.toast-help-what');
      return w.getBoundingClientRect().left - Math.max(...[s, ...s.querySelectorAll('*')].map((e) => e.getBoundingClientRect().right));
    }) };
}"""


def test_a_box_that_takes_the_whole_window_draws_the_question_mark_pressed_where_the_bars_is(column):
    """With room above the bar the box draws no "?" and the bar's is shown; where it takes the whole window it lies over the bar's and draws one of
    its own in the same place (to a px), as large, named, told and looking as the bar's open one, inside the box, with the text starting to its
    right (a gutter) at every scroll of the body, the samples 44 px wide at least and none running into its text."""
    page = column
    with_bar(page)
    opened(page)
    roomy = look(page)
    assert roomy["own"] is None and not roomy["inert"] and page.locator(OWN).count() == 0, f"no ? of the box's, the bar's is shown: {roomy}"
    got = short_window(page)
    box, own = got["box"], got["own"]
    assert in_place(got), f"the box's ? is where the bar's is, to a px: {own} {got['button']}"
    assert page.locator(OWN).count() == 1 and page.locator(f"{BOX} .help-btn").count() == 1, "one in the box"
    assert box["x"] - 1 <= own["x"] and own["right"] <= box["right"] + 1 and box["y"] <= own["y"] and own["bottom"] <= box["bottom"] + 1, f"inside the box: {own} {box}"
    bar_look, own_look = page.evaluate(STYLE)
    assert bar_look == own_look and own_look[-1] and own_look[8] == "true", f"in the bar's look, pressed, with its name, tooltip and aria: {bar_look} {own_look}"
    assert page.evaluate("(() => { const e = document.elementFromPoint(%s, %s); return !!e && !!e.closest('#toast-help .help-btn'); })()" % (own["x"] + own["w"] / 2, own["y"] + own["h"] / 2)), \
        "it is the one on top at its place, over the front card's cell"
    for top in (0, 400, 100000):
        page.evaluate("(t) => { document.querySelector('#toast-help .float-body').scrollTop = t; }", top)
        read = page.evaluate(LEFTS)
        assert read["least"] >= read["own"] + 4, f"no line of the text runs under it at scroll {top}: {read}"
        assert all(w >= 43 for w in read["samples"]) and all(g >= 4 for g in read["gaps"]) and read["across"] <= 0, \
            f"the samples keep their width (44 px at least), none runs into its text, nothing is wider than the box: {read}"


def test_the_help_has_one_question_mark_in_the_page_at_any_moment(column):
    """The bar's "?" is out of the Tab order and out of the accessibility tree while the box lies over it with one of its own (inert), and back
    when the box goes: one button of that name is reached, and one told, at every moment; Tab from the box's body reaches it and the focus there
    does not close the box, Shift+Tab goes back to the body and the next one leaves the box, which closes."""
    page = column
    with_bar(page)
    bar = "#toasts .toast-bar .help-btn"
    name = ax_name(page, bar)
    assert name and not ax_name(page, bar, "ignored"), "the bar's ? is told before the help"
    page.locator(HELP).focus()
    page.keyboard.press("Enter")
    assert wait_until(page, "MassimoParts.toast.inspect().help === true", 5) and has_focus(page, BODY, 3), "opened by the keyboard, the focus in the box"
    assert not ax_name(page, bar, "ignored") and look(page)["own"] is None, "room above: the bar's ? is the one"
    short_window(page)
    assert ax_name(page, bar, "ignored"), "the bar's ? is left out of the accessibility tree under the box"
    assert not ax_name(page, OWN, "ignored") and ax_name(page, OWN) == name, "the box's is told, with the bar's name"
    assert not page.evaluate("(s) => { const b = document.querySelector(s); b.focus(); return document.activeElement === b; }", bar), "the bar's takes no focus"
    page.locator(BODY).focus()
    page.keyboard.press("Tab")
    assert has_focus(page, OWN, 3), f"Tab from the body reaches the box's ?: {page.evaluate(ACTIVE)}"
    assert toast_look(page)["help"], "the focus on it does not close the box"
    page.keyboard.press("Shift+Tab")
    assert has_focus(page, BODY, 3) and toast_look(page)["help"], f"back in the body, the box open: {page.evaluate(ACTIVE)}"
    page.keyboard.press("Shift+Tab")
    is_closed(page, "Shift+Tab leaving the box")
    assert not page.evaluate("!!document.activeElement.closest('.help-btn')"), f"no ? has the focus: {page.evaluate(ACTIVE)}"
    assert not ax_name(page, bar, "ignored") and not look(page)["inert"], "the box gone, the bar's ? is told and reached again"


def test_a_press_on_the_question_mark_the_box_drew_closes_it_and_the_front_card_counts_on(column):
    """A press by the mouse on the box's own "?" closes the box as the bar's does, leaves the focus on none (the "?" in the front card's cell would
    hold that card's time for as long as the pointer moves) and gives the bar's "?" back, shut."""
    page = column
    with_bar(page)
    opened(page)
    short_window(page)
    page.locator(OWN).click()
    is_closed(page, "a press on the box's own ?")
    assert page.evaluate("document.activeElement === document.body"), f"the focus is on none: {page.evaluate(ACTIVE)}"
    got = look(page)
    assert got["own"] is None and not got["inert"] and page.locator(HELP).get_attribute("aria-expanded") == "false", f"the bar's ? is back, shut: {got}"
    page.mouse.move(4, 100)  # the pointer that pressed rests in the front card's cell, which holds its time as a focus there does
    page.clock.run_for(100)
    assert toast_look(page)["held"] == [], f"no card is held: {toast_look(page)}"
    assert counted_by_the_moving_mouse(page, at=(4, 100)) >= 2500, f"the front card counts on while the mouse moves: {toast_look(page)}"


def test_enter_and_space_on_the_question_mark_the_box_drew_close_it_and_give_the_focus_to_the_bars(column):
    """By the keyboard the box's own "?" closes the box as Escape does, the focus going to the bar's "?", which is back in the Tab order in time for
    it; the box was opened by Enter on the bar's, the window made short with the focus in it."""
    page = column
    with_bar(page)
    page.locator(HELP).focus()
    for key in ("Enter", " "):
        page.keyboard.press("Enter")
        assert wait_until(page, "MassimoParts.toast.inspect().help === true", 5) and has_focus(page, BODY, 3), f"opened by the keyboard: {page.evaluate(ACTIVE)}"
        short_window(page)
        page.keyboard.press("Tab")
        assert has_focus(page, OWN, 3), f"the focus on the box's own ?: {page.evaluate(ACTIVE)}"
        page.keyboard.press(key)
        is_closed(page, f"{key!r} on the box's own ?")
        assert has_focus(page, HELP, 3), f"the focus on the bar's ?: {page.evaluate(ACTIVE)}"
        assert not look(page)["inert"] and look(page)["own"] is None, "the bar's ? is back"


def test_the_question_mark_the_box_drew_stays_where_the_bars_is_as_the_window_and_the_bar_change(column):
    """The window resized in height and in width, and the bar's front card taken back by the app (the next card steps in with its own bar and its
    own "?"): the box's "?" is where the bar's is, to a px, and the bar's is the one that is covered."""
    page = column
    page.evaluate("() => { window.__hs = ['error', 'question', 'warning', 'success'].map((k, i) => showToast(`H${i} ${k}.`, { kind: k, timeout: 0 })); }")
    toast_settle(page)
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)
    toast_settle(page)
    opened(page)
    short_window(page)
    width = page.viewport_size["width"]
    for w, h in ((width, SHORT - 30), (width - 24, SHORT - 30), (width, SHORT + 20)):
        page.set_viewport_size({"width": w, "height": h})
        ok, got = settled(page, lambda: look(page), lambda g: g["h"] == h and g["w"] == w and in_place(g) and g["inert"])
        assert ok and toasts_placed(page), f"in place at {w} x {h}: {got}"
    front = toast_look(page)["front"]
    page.evaluate("() => { window.__hs[0].cancel(); }")
    assert wait_until(page, f"MassimoParts.toast.inspect().front !== {front}", 5), f"the front card went: {toast_look(page)}"
    assert toast_calm(page) and toasts_placed(page), "the new front card is placed, its bar with it"
    ok, got = settled(page, lambda: look(page), lambda g: in_place(g) and g["inert"] and g["shown"])
    assert ok, f"the box's ? over the new front card's, which is covered: {got}"
    assert toast_look(page)["help"] and page.locator(OWN).count() == 1, "open still, one ? in the box"


def test_the_question_mark_the_box_drew_goes_where_the_window_has_room_again(column):
    """Made short and high again, the box moves above the bar's "?", which is shown and reached again, and draws none of its own."""
    page = column
    with_bar(page)
    opened(page)
    short_window(page)
    page.set_viewport_size({"width": page.viewport_size["width"], "height": HEIGHT})
    ok, got = settled(page, lambda: look(page), lambda g: g["h"] == HEIGHT and g["own"] is None and not g["inert"] and g["shown"]
                      and 2 <= g["button"]["y"] - g["box"]["bottom"] <= 8)
    assert ok and toasts_placed(page), f"the box above the bar's ?, none of its own: {got}"
    assert not ax_name(page, "#toasts .toast-bar .help-btn", "ignored") and toast_look(page)["help"], "told again, and the box open still"


def test_the_focus_on_the_bars_question_mark_goes_to_the_boxs_where_it_covers_it_and_back(column):
    """The focus on the bar's "?" (the one place the box lets it rest) as the window is made short is on the box's own, and on the bar's again as
    it is made high: no focus is lost to the page by the one that goes inert."""
    page = column
    with_bar(page)
    opened(page)
    page.locator(HELP).focus()
    assert has_focus(page, HELP, 3) and toast_look(page)["help"], "the focus on the bar's ?, the box open (it allows that)"
    short_window(page)
    assert has_focus(page, OWN, 3), f"on the box's own: {page.evaluate(ACTIVE)}"
    page.set_viewport_size({"width": page.viewport_size["width"], "height": HEIGHT})
    ok, got = settled(page, lambda: look(page), lambda g: g["h"] == HEIGHT and g["own"] is None and not g["inert"])
    assert ok and has_focus(page, HELP, 3), f"back on the bar's: {page.evaluate(ACTIVE)} {got}"


CLOSE_TOP = "() => MassimoParts.closeTop()"


@pytest.mark.parametrize("short", (False, True), ids=("roomy", "short"))
def test_back_closes_the_help_as_escape_does(column, short):
    """The app's Back and its swipe run `MassimoParts.closeTop()` in the page: it closes the help and says so, the focus going to the bar's "?" where
    it was in the box (the next call finds nothing), in a window with room above the bar and in one without."""
    page = column
    with_bar(page)
    opened(page)
    if short:
        short_window(page)
    assert page.evaluate(CLOSE_TOP) is True, "the help was open"
    is_closed(page, "Back")
    assert has_focus(page, HELP, 3), f"the focus is on the bar's ?: {page.evaluate(ACTIVE)}"
    assert not toast_look(page)["open"], "the pile is shut"
    assert page.evaluate(CLOSE_TOP) is False, "nothing left"


def pile_in(page, theme):
    """The page in a look, the five kinds of message shown and put into the pile, whose bar shows, and the help opened (the page's clock runs:
    axe's own timers would never fire on a paused one)."""
    page.evaluate("(t) => { chooseMode(t); }", theme)
    assert page.evaluate("document.documentElement.dataset.theme") == theme, "the look is set"
    for kind in KINDS:
        toast_stay(page, f"A {kind}.", kind)
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 5) and toast_unguarded(page), "every message is shown, none guarded"
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)
    assert toast_unguarded(page) and page.locator(BAR).is_visible(), "the cards went into the pile, whose bar shows"
    opened(page)
    page.mouse.move(0, 0)


def test_the_help_has_its_title_an_h3_and_six_captions_of_the_one_look(column):
    """The box is a dialog with a title of its own, an h3 (a dialog keeps its title, AP UiCleanup, Block 8), and its six sections are captions,
    h4 of the class caption, with the look every caption has (0.9 rem, weight 600, no line): its headings are walked apart from the page's and no
    level is skipped in either."""
    page = column
    with_bar(page)
    opened(page)
    seen, wrong = heading_levels(page, "the help of the messages")
    assert not wrong, "the headers' levels:\n" + "\n".join(wrong)
    title = [h for h in seen if h["kind"] == "dialog"]
    assert [(h["tag"], h["text"]) for h in title] == [("h3", page_text(page, "toast.help.title"))], f"the box's own title, an h3: {title}"
    captions = [h for h in seen if h["kind"] == "caption"]
    keys = ("toast.help.kinds", "toast.help.stay", "toast.help.do", "toast.help.line", "toast.help.pile", "toast.help.buttons")
    assert [h["text"] for h in captions] == [page_text(page, k) for k in keys], f"the six sections, in order: {captions}"
    assert {(h["tag"], h["look"]) for h in captions} == {("h4", ("14.4px", "600", "0px"))}, f"h4 of the caption's look: {captions}"


@pytest.mark.parametrize("theme", ("light", "dark"))
def test_every_text_of_the_help_has_its_contrast(page, theme):
    """The open box, its text, its samples and its "?" have the contrast axe asks for, light and dark, at each width of the cases.
    The page's clock runs: axe's own timers would never fire on a paused one."""
    pile_in(page, theme)
    assert page.locator(BOX).get_attribute("aria-live") == "off", "a screen reader is not told its text as it opens in the live region"
    results = axe_results(page, "#toasts")
    assert results.violations_count == 0, f"axe on the help, {theme}:\n{results.generate_report()}"
    assert page.locator(f"{BOX} h4").count() >= 5, "its sections were among what axe read"
    page.evaluate("document.querySelector('#toast-help .float-body').scrollTop = 100000")
    results = axe_results(page, "#toasts")
    assert results.violations_count == 0, f"axe on the help's foot, {theme}:\n{results.generate_report()}"


@pytest.mark.parametrize("theme", ("light", "dark"))
def test_the_question_mark_the_box_draws_over_the_bars_has_its_contrast(page, theme):
    """In a window without room above the bar the box takes the whole window and draws a "?" of its own: axe reads the box with it, light and dark,
    and finds a button named once (the bar's, which is covered and inert, is left out)."""
    pile_in(page, theme)
    got = short_window(page)
    assert in_place(got), f"the box's ? is where the bar's is: {got}"
    results = axe_results(page, "#toasts")
    assert results.violations_count == 0, f"axe on the help with its own ?, {theme}:\n{results.generate_report()}"


def test_a_front_card_the_app_takes_back_while_the_help_is_open_leaves_the_box_by_its_button(column):
    """The bar belongs to the front card's cell: the app takes the front message back (cancel()) while the help is open, the next card steps in with
    its own bar and its own "?", and the box, open still and holding every time, floats from that one, in line with it and above it."""
    page = column
    page.evaluate("() => { window.__hs = ['error', 'question', 'warning', 'success'].map((k, i) => showToast(`H${i} ${k}.`, { kind: k, timeout: 0 })); }")
    toast_settle(page)
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)
    toast_settle(page)
    assert page.locator(BAR).is_visible(), "the bar shows"
    opened(page)
    front = toast_look(page)["front"]
    page.evaluate("() => { window.__hs[0].cancel(); }")
    assert wait_until(page, f"MassimoParts.toast.inspect().front !== {front}", 5), f"the front card went: {toast_look(page)}"
    assert toast_calm(page) and toasts_placed(page), "the new front card is placed, its bar with it"
    ok, got = settled(page, lambda: look(page), lambda g: g["shown"] and abs(g["box"]["x"] - g["button"]["x"]) <= 0.5 and 2 <= g["button"]["y"] - g["box"]["bottom"] <= 8)
    assert ok, f"the box above its button, in line with it: {got}"
    assert toast_look(page)["help"] and page.locator(HELP).get_attribute("aria-expanded") == "true", "open still, every time held"


def test_the_box_follows_the_bar_frame_by_frame_while_the_bar_moves(column):
    """The bar moves by a CSS transition (about 350 ms) when the app takes the front card back; the box follows it by the page's frames
    (requestAnimationFrame, which the paused clock runs by run_for), and once more where the transition ends. The transitions are held at 30
    and at 70 per cent of their time and the clock is run by one frame each time: the box's foot is on the bar's top and its left edge in line
    with the "?" there, which only the frames can bring about, since the transition does not end while it is held and no real time counts
    (AP UiCleanup, D130-A)."""
    page = column
    page.evaluate("() => { window.__hs = ['error', 'question', 'warning', 'success'].map((k, i) => showToast(`H${i} ${k}.`, { kind: k, timeout: 0 })); }")
    toast_settle(page)
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)
    toast_settle(page)
    opened(page)
    front = toast_look(page)["front"]
    hold_transitions(page, "#toasts")
    page.evaluate("() => { window.__hs[0].cancel(); }")
    assert wait_until(page, f"MassimoParts.toast.inspect().front !== {front}", 5), f"the front card went: {toast_look(page)}"
    assert wait_until(page, "window.__held.length > 0", 5), "the bar's transitions started and are held"
    assert transitions_at(page, 0) > 0, "the transitions are held"
    page.clock.run_for(16)
    start = look(page)["button"]  # where the bar steps in from
    for fraction in (0.3, 0.7):
        assert transitions_at(page, fraction) > 0, "the transitions are held"
        page.clock.run_for(16)
        got = look(page)
        moved = abs(got["button"]["x"] - start["x"]) + abs(got["button"]["y"] - start["y"])
        assert moved > 4, f"the bar is on its way at {fraction:.0%} of its time: {start} to {got['button']}"
        assert got["shown"] and abs(got["box"]["x"] - got["button"]["x"]) <= 0.5, f"the box in line with the ? at {fraction:.0%}: {got}"
        assert 2 <= got["button"]["y"] - got["box"]["bottom"] <= 8, f"the box's foot on the bar's top at {fraction:.0%}: {got}"
