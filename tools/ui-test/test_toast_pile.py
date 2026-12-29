# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The open pile of the messages at the page's foot, its gestures and Clear
all (shared/toaststore.ts openPile, toastgesture.ts, toastscroll.ts,
toastclear.tsx, toasts.tsx; AP UiCleanup, Block 11), written from the plan's
rules: a tap or a click on a card, a gap, a frame or the layer opens the pile,
and in the open pile closes it; a hold, a drag, a swipe, a selection, the
second click of a double one and a press on a button do none of that; the
keyboard (Tab opens the pile, Escape, the arrows, Page Up and Page Down, Home
and End); the scroll arrows; a swipe to the right by a finger; Clear all.

The page's clock is paused (pause_clock) as in test_toast_column.py: CSS
transitions and the browser's own events do not run on it, so a card's look
is read from the store (toast_look: open, a card's resolved and flash) and a
place is read once the column's transitions are over (toasts_placed). A
finger is driven through the browser's own touch events (touch_drag), as a
mouse drag selects text."""
import os
import pathlib

import pytest

from conftest import HEIGHT
from helpers import (TOAST, axe_results, click_in, dots_button, has_focus, long_page, motion, own_page, pause_clock, press_prevented, show_view, toast_box,
                     toast_calm, toast_card, toast_look, toast_cards, toast_open, toast_pile, settled, toast_settle, toast_stay, touch_drag, touch_lift,
                     scroll_at_rest, toasts_placed, wait_until)

KINDS = ("error", "question", "warning", "success", "info")

# Where a test asks for the screenshots of its look (UI_TEST_SHOTS names the directory), which only the author reads.
SHOTS = os.environ.get("UI_TEST_SHOTS")

BAR = "#toasts .toast-bar"
TOGGLE = "#toasts .toast-toggle"
CLEAR_ALL = "#toasts .toast-clearall"
STASH = "#toasts .toast-stash"


def pile_of(page, *kinds, prefix="M", fold=False):
    """toast_pile with this file's texts (the number, the kind and a full stop) and the previews left over the pile unless fold puts them into it."""
    return toast_pile(page, *kinds, prefix=prefix, fold=fold, end=".")


def opened(page, text=None):
    """The pile opened by a click on the card that starts with text (the front card where none is named), on the card's text, not a button."""
    box = toast_box(page, text) if text else page.locator(".toast-cell.front .toast-card").bounding_box()
    click_in(page, box, 0.3, 0.5)
    assert toast_open(page), f"opened by a click: {toast_look(page)}"


def closed(page):
    assert toast_open(page, False), f"closed: {toast_look(page)}"


def shoot_flash(page, name):
    """For the author's look, where UI_TEST_SHOTS asks: the card's flash held a tenth of a second in, its animation then let run on."""
    if SHOTS:
        page.evaluate("() => document.getAnimations().filter((a) => a.animationName === 'toast-flash').forEach((a) => { a.pause(); a.currentTime = 100; })")
        shoot(page, name)
        page.evaluate("() => document.getAnimations().filter((a) => a.animationName === 'toast-flash').forEach((a) => { a.play(); })")


def is_open(page):
    return toast_look(page)["open"]


def shoot(page, name):
    if SHOTS:
        pathlib.Path(SHOTS).mkdir(parents=True, exist_ok=True)
        page.screenshot(path=str(pathlib.Path(SHOTS) / f"{name}.png"))


@pytest.fixture
def touching(new_context, case, watch, guard):
    """A page on a touch screen, its clock paused."""
    page = own_page(new_context, guard, watch, None, ready="started", has_touch=True, is_mobile=case.width == 390)
    pause_clock(page)
    return page


PROBES = """() => {
  const column = document.getElementById('toasts');
  const before = document.createElement('button');
  before.id = 'probe-before';
  before.textContent = 'before';
  column.before(before);
  const after = document.createElement('button');
  after.id = 'probe-after';
  after.textContent = 'after';
  column.after(after);
}"""

ACTIVE = "(() => { const a = document.activeElement; return a ? (a.id || a.className || a.tagName) : null; })()"
IN_CARD = "!!document.activeElement && !!document.activeElement.closest('#toasts .toast-card')"


def probes(page):
    """A button before the column and one after it in the page's order, to Tab in from and out to; the focus on the first."""
    page.evaluate(PROBES)
    page.locator("#probe-before").focus()
    assert has_focus(page, "#probe-before"), "the focus is before the column"


def clear_closed(page):
    """Whether Clear all's box has closed (waits for it, 3 s scaled): it stays drawn, hidden by the class "hidden"."""
    return wait_until(page, "(() => { const b = document.querySelector('.toast-clear'); return !b || b.classList.contains('hidden'); })()", 3)


def tab(page, n=1, back=False):
    for _ in range(n):
        page.keyboard.press("Shift+Tab" if back else "Tab")


def test_a_tap_on_a_card_opens_the_pile_and_a_tap_closes_it(column):
    """A tap or a click on a card, its frame or a gap opens the pile: every card in one column, the front card at the foot, the bar at the foot,
    the page dimmed; in the open pile a tap on a card, outside it or on the dimmed page closes it. The cards keep their state: the pile's
    queue is not changed by opening or closing it, and no time runs while it is open."""
    page = column
    texts = pile_of(page, "error", "question", "warning", "success", "info")
    before = toast_look(page)
    assert not before["open"], "closed"
    assert page.locator(".toasts.open").count() == 0 and page.locator(".toast-scrim").count() == 0, "nothing of the open pile is drawn"
    opened(page, texts[0])
    look = toast_look(page)
    assert look["open"] and page.locator("#toasts.open .toast-scrim").count() == 1, "open, the page dimmed"
    tops = {t: toast_box(page, t)["y"] for t in texts}
    assert [t for t in sorted(tops, key=lambda t: -tops[t])] == texts, f"the front card at the foot, then the queue, then the previews up: {tops}"
    gaps = [tops[texts[i]] - (tops[texts[i + 1]] + toast_box(page, texts[i + 1])["height"]) for i in range(4)]
    assert all(7.5 <= g <= 8.5 for g in gaps), f"8 px between the cards: {gaps}"
    foot = toast_box(page, texts[0])
    bar = page.locator(BAR).bounding_box()
    assert 7.5 <= bar["y"] - (foot["y"] + foot["height"]) <= 8.5, f"the bar 8 px under the front card: {foot} {bar}"
    assert abs((bar["y"] + bar["height"]) - (HEIGHT - 16)) <= 1 and abs(bar["x"] + bar["width"] - (page.viewport_size["width"] - 16)) <= 1, f"the bar at the foot: {bar}"
    assert all(c["state"] != "waiting" for c in look["cards"]), "no card waits"
    elapsed = {c["text"]: c["elapsed"] for c in look["cards"]}
    page.clock.run_for(20000)
    assert is_open(page) and {c["text"]: c["elapsed"] for c in toast_look(page)["cards"]} == elapsed, "no time runs while the pile is open"
    # a tap on a card closes it
    click_in(page, toast_box(page, texts[2]), 0.3, 0.5)
    closed(page)
    assert [c["text"] for c in toast_look(page)["cards"]] == [c["text"] for c in before["cards"]], "no card lost"
    # a tap on the dimmed page, outside the column, closes it too
    opened(page, texts[2])
    page.mouse.click(5, 300)
    closed(page)
    # and a tap between two cards
    opened(page, texts[2])
    gap = toast_box(page, texts[3])["y"] + toast_box(page, texts[3])["height"] + 4
    page.mouse.click(toast_box(page, texts[3])["x"] + 40, gap)
    closed(page)


def test_a_lone_card_opens_the_pile_too(column):
    """A tap on a lone card opens the pile, which shows its bar (a lone card has none while the pile is closed); the toggle closes it again."""
    page = column
    toast_stay(page, "Alone.", "success")
    toast_settle(page)
    assert not page.locator(BAR).is_visible() or page.locator(".toast-cell.front.nobar").count() == 1, "a lone card has no bar while closed"
    opened(page, "Alone.")
    assert page.locator(BAR).is_visible() and page.locator(TOGGLE).is_visible(), "the bar is there while open"
    assert page.locator(TOGGLE).get_attribute("aria-label") == t(page, "toast.pile.close"), "its toggle closes"
    page.locator(TOGGLE).click()
    closed(page)
    assert page.locator(".toast-cell.front.nobar").count() == 1, "and the bar goes again"


def t(page, key):
    return page.evaluate("(k) => t(k)", key)


def test_the_toggle_escape_and_a_press_outside_close_the_pile(column):
    """The bar's toggle opens the pile and closes it (its label says which), Escape closes it, and so does a press on the dimmed page."""
    page = column
    pile_of(page, "error", "warning", "info", fold=True)
    toggle = page.locator(TOGGLE)
    assert toggle.get_attribute("aria-label") == t(page, "toast.pile.open"), "the toggle opens"
    toggle.click()
    assert toast_open(page), "opened by the toggle"
    assert toggle.get_attribute("aria-label") == t(page, "toast.pile.close"), "and then closes"
    assert has_focus(page, TOGGLE, 3), "the focus stays on the toggle"
    toggle.click()
    closed(page)
    toggle.click()
    assert toast_open(page)
    page.keyboard.press("Escape")
    closed(page)
    toggle.click()
    assert toast_open(page)
    page.mouse.click(5, 5)
    closed(page)
    assert toast_look(page)["cards"] and all(c["state"] != "waiting" for c in toast_look(page)["cards"]), "every card is still there"


def tab_to_card(page, back=False):
    """Tab (or Shift+Tab) until the focus is on a control of a card, at most 12 presses; returns whether it came."""
    for _ in range(12):
        tab(page, back=back)
        if page.evaluate(IN_CARD):
            return True
    return False


def tab_to(page, element_id, back=False):
    """Tab (or Shift+Tab) until the focus is on the element with the id, at most 40 presses; returns whether it came."""
    for _ in range(40):
        if page.evaluate("document.activeElement.id") == element_id:
            return True
        tab(page, back=back)
    return page.evaluate("document.activeElement.id") == element_id


def test_tab_that_reaches_a_card_opens_the_pile_and_tab_past_its_ends_closes_it(column):
    """The keyboard (UiCleanup.D105-C): Tab reaches the closed column's bar
    first (its buttons can be pressed without opening anything); the next Tab,
    that reaches a card, opens the pile with the focus where it is;
    Tab past the last stop of the open pile leaves it and closes it,
    and Escape closes it with the focus back where it was before the column.
    A focus a click or the page gives opens nothing."""
    page = column
    pile_of(page, "error", "warning", "info", fold=True)
    probes(page)
    tab(page)
    assert page.evaluate("document.activeElement.closest('.toast-bar') !== null") and not is_open(page), \
        f"the bar's button first, no pile: {page.evaluate(ACTIVE)}"
    # the page's own focus of a card's control opens nothing
    page.evaluate("document.querySelector('#toasts .toast-card .toast-close').focus()")
    assert not is_open(page), "a focus given by the page opens nothing"
    page.locator("#probe-before").focus()
    assert tab_to_card(page), f"Tab reached a card: {page.evaluate(ACTIVE)}"
    assert toast_open(page), f"the pile opened: {toast_look(page)}"
    assert page.evaluate(IN_CARD), "and the focus stays where it came"
    page.keyboard.press("Escape")
    closed(page)
    assert has_focus(page, "#probe-before", 3), f"Escape: the focus is back where it was before the column: {page.evaluate(ACTIVE)}"
    # forward past the last stop of the open pile
    assert tab_to_card(page) and toast_open(page)
    assert tab_to(page, "probe-after"), f"Tab leaves the column: {page.evaluate(ACTIVE)}"
    closed(page)
    # and backward: Shift+Tab from after the column enters at its end, a card's control or the hide button
    assert tab_to_card(page, back=True) and toast_open(page), "Shift+Tab reached a card too, and opened the pile"
    assert tab_to(page, "probe-before", back=True), "Shift+Tab leaves it at the other end"
    closed(page)


def test_a_card_reached_by_tab_keeps_its_place(column):
    """The card Tab reached keeps the height it had on the screen as the pile opens, as a tapped card does (the pile's queue, which the open
    pile shows between the front card and the previews, pushes the previews up, and the column is scrolled to keep the card's place).
    Shift+Tab from after the column reaches the newest preview's controls first (the hide button stands before the cards in the page's order)."""
    page = column
    pile_of(page, "error", "warning", "info", fold=True)
    texts = pile_of(page, "success", "info", prefix="N")
    before = toast_box(page, texts[1])
    probes(page)
    page.locator("#probe-after").focus()
    assert tab_to_card(page, back=True), "the newest preview"
    assert toast_open(page), f"Shift+Tab opened the pile on the way: {toast_look(page)}"
    assert page.evaluate("document.activeElement.closest('.toast-card').textContent.includes(" + repr(texts[1]) + ")"), "on the newest preview"
    after = toast_box(page, texts[1])
    assert abs(before["y"] - after["y"]) <= 1.5, f"it kept its place: {before} {after}"
    assert [c["text"] for c in toast_look(page)["cards"] if c["flash"]] == [], "a card reached by the keyboard does not flash"


def tab_trail_back(page, texts, stop_id, limit=60):
    """tab_trail with Shift+Tab."""
    return tab_trail(page, texts, stop_id, limit, back=True)


def tab_trail(page, texts, stop_id, limit=60, back=False):
    """The cards of texts that the focus visits as Tab goes on from where it is until the element with the id stop_id has it (at most limit
    presses), each as it comes, in turn."""
    seen = []
    for _ in range(limit):
        if page.evaluate("document.activeElement.id") == stop_id:
            break
        text = page.evaluate("(() => { const c = document.activeElement.closest('#toasts .toast-card'); return c ? c.textContent : ''; })()")
        card = next((t for t in texts if t in text), None)
        if card and (not seen or seen[-1] != card):
            seen.append(card)
        tab(page, back=back)
    return seen


def test_tab_goes_through_the_open_pile_in_the_order_of_the_screen_from_its_foot_up(column):
    """The cells stand in the page in the order the Tab key goes through them: in the open pile that is the order of the screen, the front card
    at the foot first and then up, not the order of arrival, which a card sent to the back has left (WCAG 2.4.3). The focus stays where Tab put
    it as the pile opens and the cells take their order, entering from either end (a preview, which the cells' move may carry, has it from
    Shift+Tab), and the pile stays open."""
    page = column
    texts = pile_of(page, "error", "warning", "info", "success", fold=True)
    previews = pile_of(page, "success", "info", prefix="N")
    front = toast_look(page)["front"]
    assert toast_calm(page)
    page.locator(STASH).click()
    assert wait_until(page, f"MassimoParts.toast.inspect().front !== {front}", 3), "the front card went to the back"
    assert toast_calm(page)
    # the pile's order, the front card first, then the queue, then the previews, the oldest first: the screen's from the foot up
    order = [texts[1], texts[2], texts[3], texts[0], *previews]
    every = texts + previews
    probes(page)
    assert tab_to_card(page), f"Tab reached a card: {page.evaluate(ACTIVE)}"
    assert toast_open(page), "and opened the pile"
    assert page.evaluate("document.activeElement.closest('.toast-card') === document.querySelector('.toast-cell.front .toast-card')"), \
        "the front card has the focus: the first stop of the open pile"
    page.clock.run_for(300)
    assert is_open(page) and page.evaluate(IN_CARD), "the focus stayed as the cells took their order, and the pile stays open"
    ys = {t: toast_box(page, t)["y"] for t in every}
    assert sorted(every, key=lambda t: -ys[t]) == order, f"the screen goes from the foot up in the pile's order: {ys}"
    stand = page.evaluate(f"[...document.querySelectorAll('#toasts .toast-cell')].map((c) => {order!r}.findIndex((t) => c.textContent.includes(t)))")
    assert stand == list(range(len(order))), f"the cells stand in the page in that order: {stand}"
    seen = tab_trail(page, every, "probe-after")
    assert seen == order, f"Tab goes from the foot up, as the eye does: {seen}"
    closed(page)
    # from the other end: Shift+Tab reaches the newest preview first, the pile opens, the focus is kept, and it goes on down to the front card
    assert tab_to_card(page, back=True), f"Shift+Tab reached a card: {page.evaluate(ACTIVE)}"
    assert toast_open(page), "and opened the pile"
    page.clock.run_for(300)
    assert is_open(page) and page.evaluate(IN_CARD), "the focus stays, the pile open"
    assert page.evaluate("document.activeElement.closest('.toast-card').textContent.includes(" + repr(order[-1]) + ")"), "on the newest preview"
    seen = tab_trail_back(page, every, "probe-before")
    assert seen == order[::-1], f"Shift+Tab goes from the top down: {seen}"


NO_MOVE_BEFORE = """
delete Element.prototype.moveBefore;
window.__closes = 0;
{
  let before = null;
  const open = (cls) => /(^| )open( |$)/.test(cls || "");
  new MutationObserver((records) => {
    for (const r of records) {
      if (r.target.id !== "toasts") continue;
      if (before === true && !open(r.oldValue)) window.__closes++;
      before = open(r.oldValue);
    }
  }).observe(document, { subtree: true, attributes: true, attributeFilter: ["class"], attributeOldValue: true });
}
"""


def test_the_pile_stays_open_when_the_browser_moves_the_focused_cell_by_insert_before(new_context, case, watch, guard):
    """Preact moves the cells with `moveBefore` where the browser has it, which keeps the focus; a browser without it (Firefox, Safari, an older
    Chromium) moves a node by `insertBefore`, and the node lets go of the focus, with a `focusout` that has no related target while Tab is down,
    which the keyboard's listener takes for a Tab that leaves the pile. The page deletes `moveBefore` here to be that browser, and watches the pile's
    class. The front card is another than the first of the pile after two presses of "send to the back", so that the open pile's order moves its
    cell: Tab into it opens the pile, which stays open, never closed and opened again by the focus that is given back, and the focus is on the card."""
    page = own_page(new_context, guard, watch, None, ready="started", init=NO_MOVE_BEFORE)
    assert page.evaluate("typeof Element.prototype.moveBefore") == "undefined", "the browser of this test has no moveBefore"
    pause_clock(page)
    page.mouse.move(0, 0)
    pile_of(page, "error", "warning", "info", fold=True)
    for _ in range(2):
        front = toast_look(page)["front"]
        page.locator(STASH).click()
        assert wait_until(page, f"MassimoParts.toast.inspect().front !== {front}", 3), "the front card went to the back"
        assert toast_calm(page)
    probes(page)
    assert tab_to_card(page), f"Tab reached a card: {page.evaluate(ACTIVE)}"
    assert toast_open(page), "and opened the pile"
    page.clock.run_for(300)
    assert is_open(page), f"and the pile stays open: {toast_look(page)}"
    assert page.evaluate("window.__closes") == 0, "it did not close, and open again by the focus that was given back"
    assert page.evaluate("document.querySelector('#toasts .toast-cell').classList.contains('front')"), "the front card's cell moved to the first place in the page"
    assert page.evaluate("document.activeElement.closest('.toast-card') === document.querySelector('.toast-cell.front .toast-card')"), \
        f"the focus is on the front card's control: {page.evaluate(ACTIVE)}"


def test_the_tapped_card_keeps_its_place_and_flashes_about_a_second(column):
    """The card a tap opens the pile by keeps the height it had on the screen (the pile's queue, which the open pile shows below the previews,
    only makes the column taller below it), and flashes, about a second (FLASH_MS, 1 s of the page's clock); with less motion asked for it
    has a steady outline instead of the animation, as long. A tap in a gap between two cards flashes both, the nearer keeping its place."""
    page = column
    pile_of(page, "error", "question", "info", fold=True)
    texts = pile_of(page, "success", "info", "warning", prefix="N")
    before = {t: toast_box(page, t) for t in texts}
    click_in(page, before[texts[1]], 0.3, 0.5)
    assert wait_until(page, "MassimoParts.toast.inspect().open", 5), "opened"
    shoot_flash(page, f"flash-{page.viewport_size['width']}")
    assert toast_open(page), "and placed, the flash over"
    # toast_open waits for the card's CSS flash: the store's flash is on the page's clock
    assert [c["text"] for c in toast_look(page)["cards"] if c["flash"]] == [texts[1]], "the tapped card flashes"
    assert toast_cards(page, texts[1]).evaluate("(e) => e.classList.contains('flash')"), "it has the class that animates"
    after = toast_box(page, texts[1])
    assert abs(after["y"] - before[texts[1]]["y"]) <= 1.5, f"it kept its place: {before[texts[1]]} {after}"
    assert toast_cards(page, texts[1]).evaluate("(e) => document.activeElement === e"), "and has the focus"
    page.clock.run_for(900)
    assert [c["text"] for c in toast_look(page)["cards"] if c["flash"]] == [texts[1]], "still, before the second is over"
    page.clock.run_for(200)
    assert not [c for c in toast_look(page)["cards"] if c["flash"]], "and not after"
    assert not toast_cards(page, texts[1]).evaluate("(e) => e.classList.contains('flash')"), "the class is gone"
    page.mouse.click(5, 5)
    closed(page)
    # less motion: a steady outline in place of the animation
    motion(page, "reduce")
    click_in(page, toast_box(page, texts[1]), 0.3, 0.5)
    assert wait_until(page, "MassimoParts.toast.inspect().open", 3)
    style = toast_cards(page, texts[1]).evaluate("(e) => { const s = getComputedStyle(e); return { name: s.animationName, outline: s.outlineStyle, width: s.outlineWidth }; }")
    assert style["name"] == "none" and style["outline"] == "solid" and style["width"] == "2px", f"a steady outline: {style}"
    assert not page.evaluate("document.activeElement.matches(':focus-visible')"), "a tap's focus has no ring of its own: the outline is the flash's"
    page.clock.run_for(1100)
    gone = toast_cards(page, texts[1]).evaluate("(e) => ({ flash: e.classList.contains('flash'), outline: getComputedStyle(e).outlineStyle })")
    assert gone == {"flash": False, "outline": "none"}, f"and the outline goes after the second: {gone}"
    page.mouse.click(5, 5)
    closed(page)
    motion(page, "no-preference")
    # a tap in the gap between two previews: both flash, the nearer one keeps its place
    pre = {t: toast_box(page, t) for t in texts}
    states = {c["text"]: c["state"] for c in toast_look(page)["cards"]}
    assert states[texts[1]] == states[texts[2]] == "preview", f"two previews: {states}"
    gap_y = pre[texts[2]]["y"] + pre[texts[2]]["height"] + 2  # just under the top one, over the middle one
    assert pre[texts[1]]["y"] - gap_y > 1, f"the gap between the two previews: {pre}"
    page.mouse.click(pre[texts[2]]["x"] + 40, gap_y)
    assert toast_open(page), "the gap opened it"
    lit = sorted(c["text"] for c in toast_look(page)["cards"] if c["flash"])
    assert lit == sorted([texts[1], texts[2]]), f"both neighbours flash: {lit}"
    kept = toast_box(page, texts[2])
    assert abs(kept["y"] - pre[texts[2]]["y"]) <= 1.5, f"the nearer keeps its place: {pre[texts[2]]} {kept}"


def test_the_keys_move_through_the_open_pile_and_keep_their_meaning_closed(column):
    """In the open pile Up and Down move by one card, Page Up and Page Down by one page, Home and End to the ends, the focus with them; with
    the pile closed they scroll the page as ever; in a box opened from the bar they are the box's."""
    page = column
    long_page(page, "rooms")
    texts = pile_of(page, "error", "warning", "info", "success", "question", "info", "success", "warning", "error", "info", "success", "question", "warning",
                    "info", fold=False)
    page.evaluate("window.scrollTo(0, 0)")
    page.mouse.move(300, 200)
    page.keyboard.press("PageDown")
    assert wait_until(page, "window.scrollY > 100", 5), "closed: Page Down scrolls the page"
    assert scroll_at_rest(page), "and its scroll comes to rest, where a Home that comes while it runs can be lost to it"
    page.keyboard.press("Home")
    assert wait_until(page, "window.scrollY === 0", 5), "and Home"
    page.locator(TOGGLE).click()
    assert toast_open(page)
    focus = "(() => { const c = document.activeElement.closest('.toast-card'); return c ? c.textContent : ''; })()"
    page.keyboard.press("End")  # the front card, at the foot
    assert wait_until(page, f"{focus}.includes({texts[0]!r})", 5), "End: the front card"
    page.keyboard.press("ArrowUp")
    assert wait_until(page, f"{focus}.includes({texts[1]!r})", 5), f"Up: the next card up: {page.evaluate(focus)}"
    page.keyboard.press("ArrowDown")
    assert wait_until(page, f"{focus}.includes({texts[0]!r})", 5), "Down: back"
    page.keyboard.press("Home")
    assert wait_until(page, f"{focus}.includes({texts[-1]!r})", 5), "Home: the card at the top"
    top = page.evaluate("document.querySelector('.toast-view').scrollTop")
    assert wait_until(page, "document.querySelector('.toast-view').scrollTop < -1", 5), f"and the column is scrolled up to it: {top}"
    page.keyboard.press("PageDown")
    assert wait_until(page, "(() => { const v = document.querySelector('.toast-view'); return v.scrollTop > -1 || document.querySelector('.toast-jump.down') !== null; })()", 5)
    here = page.evaluate(focus)
    assert not here or texts[-1] not in here, f"Page Down: the focus moved with the page: {here}"
    assert page.evaluate("window.scrollY") == 0, "the page behind stays"
    page.keyboard.press("End")
    assert wait_until(page, f"{focus}.includes({texts[0]!r})", 5) and wait_until(page, "document.querySelector('.toast-view').scrollTop > -1", 5), \
        "End: the foot"
    # a box opened from the bar: the keys are its own
    page.locator(CLEAR_ALL).click()
    page.locator(".toast-clear").wait_for(state="visible")
    inside = "document.activeElement.closest('.toast-clear') !== null"
    assert wait_until(page, inside, 3), "the focus is in the box"
    page.keyboard.press("ArrowDown")
    page.keyboard.press("PageUp")
    page.keyboard.press("Home")
    assert page.evaluate(inside) and page.evaluate("window.scrollY") == 0, "the keys did not leave the box"
    page.keyboard.press("Escape")
    assert clear_closed(page), "Escape closes the box"
    assert is_open(page), "and leaves the pile open"


def test_the_closed_columns_buttons_work_by_the_keyboard_without_opening_the_pile(column):
    """The closed column's own buttons are reached by Tab and pressed without a card being reached, in the order Tab goes: "hide previews" first
    (it stands before the cards in the page's order, so that it is reached before the previews it hides, not after them), then the front card's
    bar: the help "?" at its left end (AP UiCleanup, Block 13), "send to the back" and the toggle; none of them opens the pile but the toggle."""
    page = column
    texts = pile_of(page, "error", "warning", "info", fold=True)
    pile_of(page, "success", "info", prefix="N")
    probes(page)
    tab(page)
    assert page.evaluate("document.activeElement.classList.contains('toast-hide')") and not is_open(page), \
        f"hide previews first, from before the column: {page.evaluate(ACTIVE)}"
    assert toast_calm(page)
    page.keyboard.press("Enter")
    assert wait_until(page, "MassimoParts.toast.inspect().cards.every((c) => c.state === 'pileHidden' || c.state === 'pileVisible')", 3), "the previews went into the pile"
    assert not is_open(page), "and nothing opened"
    assert has_focus(page, STASH, 3), f"the button went with the previews: the focus is on the next control of the column, not out of it: {page.evaluate(ACTIVE)}"
    assert toast_calm(page)
    page.locator("#probe-before").focus()
    front = toast_look(page)["front"]
    tab(page)
    assert page.evaluate("document.activeElement.classList.contains('help-btn')"), f"the bar's first button is the help: {page.evaluate(ACTIVE)}"
    tab(page)
    assert page.evaluate("document.activeElement.classList.contains('toast-stash')"), \
        f"then send to the back: {page.evaluate(ACTIVE)}"
    page.keyboard.press("Enter")
    assert wait_until(page, f"MassimoParts.toast.inspect().front !== {front}", 3), "the front card went to the back"
    assert not is_open(page), "and nothing opened"
    assert toast_calm(page), "the new front card is placed, its bar with it"
    page.locator("#probe-before").focus()
    tab(page, 3)
    assert page.evaluate("document.activeElement.classList.contains('toast-toggle')"), f"the toggle: {page.evaluate(ACTIVE)}"
    page.keyboard.press("Enter")
    assert toast_open(page), "the toggle opens it"
    assert has_focus(page, TOGGLE), "the focus on the toggle"
    page.keyboard.press("Enter")
    closed(page)
    assert has_focus(page, TOGGLE, 3), f"the toggle keeps the focus as the pile closes: {page.evaluate(ACTIVE)}"
    assert len(texts) == 3


def test_a_selection_a_hold_a_button_and_a_double_click_do_not_toggle(column):
    """A text selected, a press held for half a second, a press on a button or a link, and the second click of a double click open or close
    nothing; the bar's buttons do only their own job; a click on a card's × closes that card alone."""
    page = column
    texts = pile_of(page, "error", "warning", "info", fold=True)
    pile_of(page, "success", prefix="N")
    box = toast_box(page, "N0")
    # a selection: a drag over the text
    y = box["y"] + box["height"] / 2
    page.mouse.move(box["x"] + 20, y)
    page.mouse.down()
    page.mouse.move(box["x"] + 120, y, steps=4)
    page.mouse.up()
    assert not is_open(page), "a selection opens nothing"
    # a hold of 0.5 s, the mouse still
    page.mouse.move(box["x"] + 30, y)
    page.mouse.down()
    page.clock.run_for(600)
    page.mouse.up()
    assert not is_open(page), "a hold opens nothing"
    # the bar's buttons: send to the back only
    front = toast_look(page)["front"]
    page.locator(STASH).click()
    assert wait_until(page, f"MassimoParts.toast.inspect().front !== {front}", 3) and not is_open(page), "send to the back only does that"
    # the card's own ×: the card, nothing else
    page.locator(TOAST).filter(has_text="N0").locator(".toast-close").click()
    assert wait_until(page, "!MassimoParts.toast.inspect().cards.some((c) => c.text.startsWith('N0'))", 3), "the card closed"
    assert not is_open(page), "and the pile did not open"
    page.clock.run_for(500)  # past the third of a second after a close, where a tap opens nothing (the next test)
    # a double click: the first opens, the second does not close
    box = page.locator(".toast-cell.front .toast-card").bounding_box()
    page.mouse.dblclick(box["x"] + 30, box["y"] + box["height"] / 2)
    assert toast_open(page), "a double click opens and stays open"
    page.clock.run_for(1000)
    assert is_open(page), "and stays"
    assert len(texts) == 3


def test_a_card_closed_by_its_cross_does_not_let_the_next_tap_open_the_pile_at_once(column):
    """A double click on a card's × (the second click lands on the card that came into its place) must not open the pile: for a third of a second
    after the user closed a card a tap on a card opens nothing. The lower of two previews is closed, so that the one above comes down into its
    place, and the second click is where the first card stood (on a card, not on empty page); a tap there once the third of a second has run opens
    the pile."""
    page = column
    pile_of(page, "error", "warning", "info", fold=True)
    pile_of(page, "success", "info", prefix="N")
    box = toast_box(page, "N0")
    top = toast_box(page, "N1")
    assert top["y"] < box["y"], f"N1 stands over N0: {top} {box}"
    cross = page.locator(TOAST).filter(has_text="N0").locator(".toast-close").bounding_box()
    page.mouse.click(cross["x"] + 5, cross["y"] + 5)
    assert wait_until(page, "!MassimoParts.toast.inspect().cards.some((c) => c.text.startsWith('N0'))", 3), "N0 closed"
    assert toasts_placed(page), "and N1 has come down into its place"
    now = toast_box(page, "N1")
    assert abs(now["y"] - box["y"]) <= 1.5, f"a card stands where N0 stood: {now} {box}"
    page.mouse.click(box["x"] + 30, box["y"] + box["height"] / 2)
    assert not is_open(page), "the tap right after a close, on the card that came into the place, opens nothing"
    page.clock.run_for(400)
    page.mouse.click(box["x"] + 30, box["y"] + box["height"] / 2)
    assert toast_open(page), "and a third of a second later it does"


def many(page, n=14, prefix="Q"):
    """n messages that stay, of the kinds in turn, drawn and placed; returns their texts, the first the pile's front card."""
    texts = [f"{prefix}{i} {KINDS[i % 5]}." for i in range(n)]
    for i, text in enumerate(texts):
        toast_stay(page, text, KINDS[i % 5])
    toast_settle(page)
    return texts


VIEW = "document.querySelector('#toasts .toast-view')"
# The arrow up is drawn when the store has seen the column's scroll: it follows the scroll, a frame later, and a test that counts the arrow and then
# presses it would press one that has just gone.
UP_FOLLOWS = f"""(() => {{ const v = {VIEW}; const more = v.scrollHeight - v.clientHeight + v.scrollTop > 1;
  return (document.querySelector('#toasts .toast-jump.up') !== null) === more; }})()"""


def test_the_scroll_arrows_show_while_cards_lie_beyond_and_move_a_page(column):
    """With more cards than the window shows, an arrow stands at the end where cards are hidden (up at the top first); a press scrolls one page, with
    one card of overlap, and the arrows follow what is hidden; where an arrow has just gone, a tap there does nothing for a second. With less motion
    asked for the scroll is at once, and with it allowed the column comes to the same place smoothly."""
    page = column
    motion(page, "reduce")  # a smooth scroll runs in the browser's own time: a test reads where it ends, not a place on its way
    texts = many(page, 30)
    page.locator(TOGGLE).click()
    assert toast_open(page), "open"
    up = page.locator("#toasts .toast-jump.up")
    assert up.is_visible() and page.locator("#toasts .toast-jump.down").count() == 0, "an arrow up only, the column is at its foot"
    assert up.get_attribute("aria-label") == t(page, "toast.scrollUp"), "named"
    room = page.evaluate(f"(() => {{ const v = {VIEW}; return v.clientHeight - parseFloat(getComputedStyle(v).paddingBottom); }})()")
    up.click()
    assert wait_until(page, f"{VIEW}.scrollTop < -50", 5), "scrolled up"
    assert wait_until(page, "document.querySelector('#toasts .toast-jump.down') !== null", 5), "and now an arrow down"
    shoot(page, f"arrows-{page.viewport_size['width']}")
    one = -page.evaluate(f"{VIEW}.scrollTop")
    assert 0.5 * room <= one <= room - 61, f"one page with a card of overlap: {one} of {room}"
    # smooth: the same place in the end
    page.locator("#toasts .toast-jump.down").click()
    assert wait_until(page, f"{VIEW}.scrollTop > -1", 5), "the arrow down brings it back"
    motion(page, "no-preference")
    page.locator("#toasts .toast-jump.up").click()
    assert wait_until(page, f"{VIEW}.scrollTop === {-one}", 5), "smoothly to the same place"
    motion(page, "reduce")
    # to the end: the arrow up goes, the last press moves less than a page
    for _ in range(6):
        assert wait_until(page, UP_FOLLOWS, 5), "the arrow up stands where the column has more above it, and not where it has none"
        if not page.locator("#toasts .toast-jump.up").count():
            break
        before = page.evaluate(f"{VIEW}.scrollTop")
        page.locator("#toasts .toast-jump.up").click()
        assert wait_until(page, f"{VIEW}.scrollTop < {before} - 5", 5), "a press scrolls"
    assert wait_until(page, "document.querySelector('#toasts .toast-jump.up') === null", 5), "no arrow up at the top"
    assert page.locator("#toasts .toast-jump.down").is_visible(), "and one down"
    top = page.evaluate(f"{VIEW}.scrollTop")
    assert top <= -(page.evaluate(f"{VIEW}.scrollHeight - {VIEW}.clientHeight") - 1.5), "at the very top"
    first = toast_box(page, texts[-1])
    assert first["y"] >= -1, f"the newest card shows: {first}"
    # a tap where the arrow up has just gone does nothing for a second: it would hit the card under it
    width = page.viewport_size["width"]
    spot = (width - 16 - (min(380, width - 44)) / 2, 30)
    page.mouse.click(*spot)
    assert is_open(page), "ignored"
    page.clock.run_for(1100)
    page.mouse.click(*spot)
    closed(page)


def test_a_new_message_stands_at_the_top_and_the_cards_in_view_stay(column):
    """In the open pile a message that comes stands at the top of the column, and the cards in view do not move."""
    page = column
    motion(page, "reduce")  # the column's scroll is at once: no place on its way is read
    texts = many(page, 16)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    page.locator("#toasts .toast-jump.up").click()
    assert wait_until(page, f"{VIEW}.scrollTop < -50", 5)
    shown = [t for t in texts if 0 < toast_box(page, t)["y"] < 500]
    assert shown, "some cards are in view"
    before = {t: toast_box(page, t)["y"] for t in shown}
    toast_stay(page, "A new one.", "info")
    assert wait_until(page, "MassimoParts.toast.inspect().cards.some((c) => c.text === 'A new one.')", 5)
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 5)
    assert toasts_placed(page)
    assert {t: toast_box(page, t)["y"] for t in shown} == before, "the cards in view did not move"
    ys = {c["text"]: toast_box(page, c["text"])["y"] for c in toast_look(page)["cards"]}
    assert ys["A new one."] == min(ys.values()), "the new one stands at the top"
    assert is_open(page), "the pile stays open"


def test_the_page_does_not_scroll_under_the_open_pile(column):
    """The wheel scrolls the column beside it or over it, never the page behind, and the column bounces at its ends rather than the page moving."""
    page = column
    long_page(page, "rooms")
    texts = many(page, 16)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    page.mouse.move(300, 300)
    page.mouse.wheel(0, 400)  # at the foot already: it bounces
    assert wait_until(page, f"{VIEW}.classList.contains('pulled')", 5), "pulled past the foot"
    page.clock.run_for(200)  # and lets go (the page's timer)
    assert wait_until(page, f"!{VIEW}.classList.contains('pulled')", 5), "and springs back"
    page.mouse.wheel(0, -200)
    assert wait_until(page, f"{VIEW}.scrollTop < -50", 5), "beside the column: the column scrolled"
    assert page.evaluate("window.scrollY") == 0, "the page did not"
    box = toast_box(page, texts[8])  # a card the scroll has left in the middle of the window
    assert 0 < box["y"] < 800, f"in view: {box}"
    page.mouse.move(box["x"] + 20, box["y"] + 10)
    before = page.evaluate(f"{VIEW}.scrollTop")
    page.mouse.wheel(0, -200)
    assert wait_until(page, f"{VIEW}.scrollTop < {before} - 20", 5), "over a card: the column scrolled"
    # past the foot it bounces, the page stays
    page.mouse.wheel(0, 3000)
    assert wait_until(page, f"{VIEW}.scrollTop > -2", 5), "back at the foot"
    page.mouse.wheel(0, 300)
    assert wait_until(page, f"{VIEW}.classList.contains('pulled')", 5), "pulled past the foot again"
    assert page.evaluate("window.scrollY") == 0, "the page stayed at the foot too"
    assert is_open(page)


def test_a_swipe_to_the_right_closes_a_card_at_a_third_and_springs_back_before(touching, case):
    """A finger dragging a card to the right moves its box with the finger, the bar and the frames staying; past a third of its width it closes the
    card, before it the card springs back (a little under and a little over the third, which the page says: SWIPE_COMMIT_FRACTION); a swipe down, up
    or to the left does nothing; a finger that is held half a second first selects and does not swipe. In the closed column and in the open pile
    alike."""
    page = touching
    front_texts = pile_of(page, "error", "warning", "info", fold=True)
    texts = pile_of(page, "success", "info", "warning", prefix="S")
    third = page.evaluate("MassimoParts.toast.fractions.SWIPE_COMMIT_FRACTION")
    assert 0.2 < third < 0.5, f"about a third: {third}"
    under, over = third - 0.04, third + 0.04
    # the front card is swiped first: its bar and its frames stay where they are
    fbox = toast_box(page, front_texts[0])
    bar = page.locator(BAR).bounding_box()
    strips = page.locator(".toast-cell.front .toast-strip").evaluate_all("(e) => e.map((x) => JSON.stringify(x.getBoundingClientRect()))")
    assert page.locator(".toast-cell.front .toast-card").first.evaluate("(e) => getComputedStyle(e).touchAction") == "pan-y pinch-zoom", \
        "the page scrolls by a finger still"
    held = touch_drag(page, fbox["x"] + 60, fbox["y"] + fbox["height"] / 2, dx=fbox["width"] * under, steps=4, lift=False)
    moved = page.locator(".toast-cell.front .toast-card").evaluate("(e) => e.getBoundingClientRect().x")
    assert moved - fbox["x"] > fbox["width"] * (under - 0.03), f"the front card follows the finger: {moved - fbox['x']}"
    assert page.locator(BAR).bounding_box() == bar, "the bar stays"
    assert page.locator(".toast-cell.front .toast-strip").evaluate_all("(e) => e.map((x) => JSON.stringify(x.getBoundingClientRect()))") == strips, \
        "and the frames"
    touch_lift(held)
    assert page.locator(".toast-cell.front .toast-card").evaluate("(e) => e.style.translate") == "", "a little under the third it springs back"
    assert toast_card(page, front_texts[0]) is not None, "and stays"
    assert toasts_placed(page), "it is back before the next finger comes"
    # the topmost preview
    box = toast_box(page, texts[2])
    x, y, width = box["x"] + 60, box["y"] + box["height"] / 2, box["width"]
    # other directions and a hold do nothing
    for dx, dy, hold in ((-width * 0.6, 0, 0), (0, 80, 0), (0, -80, 0), (width * 0.6, 0, 700)):
        touch_drag(page, x, y, dx=dx, dy=dy, hold_ms=hold)
        assert toast_card(page, texts[2]) is not None, f"nothing for a swipe by {dx}, {dy} after a hold of {hold} ms"
        assert page.locator(TOAST).filter(has_text=texts[2]).evaluate("(e) => e.style.translate") == "", "and nothing moved"
    assert not is_open(page), "none of them opened the pile"
    # a little over the third it closes
    touch_drag(page, x, y, dx=width * over)
    assert wait_until(page, f"!MassimoParts.toast.inspect().cards.some((c) => c.text.startsWith({texts[2]!r}))", 5), "a little over a third the card closed"
    assert not is_open(page), "without opening the pile"
    # in the open pile too: under the third it springs back, over it closes
    page.locator(TOGGLE).click()
    assert toast_open(page)
    box = toast_box(page, texts[1])
    touch_drag(page, box["x"] + 60, box["y"] + box["height"] / 2, dx=box["width"] * under)
    assert toast_card(page, texts[1]) is not None, "under the third it stays in the open pile"
    assert page.locator(TOAST).filter(has_text=texts[1]).evaluate("(e) => e.style.translate") == "", "and springs back"
    assert toasts_placed(page), "it is back before the next finger comes"
    touch_drag(page, box["x"] + 60, box["y"] + box["height"] / 2, dx=box["width"] * over)
    assert wait_until(page, f"!MassimoParts.toast.inspect().cards.some((c) => c.text.startsWith({texts[1]!r}))", 5), "over it, closed in the open pile"
    assert is_open(page), "which stays open"


def test_the_open_pile_asks_clear_all_by_kind(column, case):
    """Clear all: its box stands above its button, right-aligned with it and inside the window; a row for each kind present in the order of the
    kinds, each with its sign and count; every kind checked but questions; the box's button says how many it clears and is off with none checked;
    Cancel, Escape and a press outside close the box and leave the pile as it is, the focus back on Clear all; clearing takes the checked kinds
    away and leaves the pile open."""
    page = column
    pile_of(page, "info", "error", "question", "warning", "success", "error", fold=True)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    button = page.locator(CLEAR_ALL)
    button.click()
    box = page.locator(".toast-clear")
    box.wait_for(state="visible")
    assert toasts_placed(page)
    b, a = box.bounding_box(), button.bounding_box()
    view = page.viewport_size
    assert b["y"] + b["height"] <= a["y"] + 0.5 and a["y"] - (b["y"] + b["height"]) <= 16, f"above its button: {b} {a}"
    # right-aligned with its button; where the window lacks the room for that to the left (the box wider than the button's left edge less the margin,
    # as at 390 px in German), Float moves it just far enough to be inside: its left edge at the margin, 16 px
    aligned = abs((b["x"] + b["width"]) - (a["x"] + a["width"])) <= 1.5
    moved_in = abs(b["x"] - 16) <= 1.5 and b["x"] + b["width"] > a["x"] + a["width"]
    assert aligned or moved_in, f"right-aligned with it, or moved in just far enough: {b} {a}"
    assert b["x"] >= 0 and b["y"] >= 0 and b["x"] + b["width"] <= view["width"] and b["y"] + b["height"] <= view["height"], f"inside the window: {b}"
    assert box.locator(".toast-clear-title").inner_text() == t(page, "toast.clear.title"), "asks"
    rows = box.locator(".checks label")
    got = rows.evaluate_all("(e) => e.map((l) => [l.querySelector('input').checked, l.textContent.trim(), !!l.querySelector('svg.toast-sign')])")
    want = [(True, 2, "error"), (False, 1, "question"), (True, 1, "warning"), (True, 1, "success"), (True, 1, "info")]
    assert [(c, ok) for c, _, ok in got] == [(c, True) for c, _, _ in want], f"checked but the question, a sign each: {got}"
    assert [r[1] for r in got] == [page.evaluate("([k, n]) => tn('toast.count.' + k, n)", [k, n]) for _, n, k in want], f"in the order of the kinds, with their counts: {got}"
    yes = box.locator(".toast-clear-yes")
    assert yes.inner_text() == page.evaluate("tn('toast.clear.yes', 5)") and yes.is_enabled(), "the button says 5"
    # none checked: off
    for i in range(rows.count()):
        if rows.nth(i).locator("input").is_checked():
            rows.nth(i).locator("input").click()
    assert not yes.is_enabled(), "off with none checked"
    rows.nth(1).locator("input").click()
    assert yes.inner_text() == page.evaluate("tn('toast.clear.yes', 1)") and yes.is_enabled(), "one question: Clear 1 message"
    # Cancel, Escape and a press outside close the box and leave the pile
    texts_before = sorted(c["text"] for c in toast_look(page)["cards"])
    box.locator(".toast-clear-no").click()
    assert clear_closed(page), "Cancel closes the box"
    assert is_open(page) and sorted(c["text"] for c in toast_look(page)["cards"]) == texts_before, "and leaves the pile as it was"
    assert has_focus(page, CLEAR_ALL, 3), "the focus back on Clear all"
    button.click()
    box.wait_for(state="visible")
    assert [r[0] for r in rows.evaluate_all("(e) => e.map((l) => [l.querySelector('input').checked])")] == [True, False, True, True, True], "asked anew, as at the first"
    page.keyboard.press("Escape")
    assert clear_closed(page) and is_open(page), "Escape closes the box only"
    assert has_focus(page, CLEAR_ALL, 3), "and the focus is back"
    button.click()
    box.wait_for(state="visible")
    page.mouse.click(5, 5)
    assert clear_closed(page) and is_open(page), "a press outside closes the box only"
    # clear what is checked: the questions stay, the pile stays open
    button.click()
    box.wait_for(state="visible")
    box.locator(".toast-clear-yes").click()
    assert wait_until(page, "MassimoParts.toast.inspect().cards.length === 1", 5), "the five went"
    assert toast_look(page)["cards"][0]["kind"] == "question" and is_open(page), "the question stays, the pile open"
    # only a question is there: it is checked
    button.click()
    box.wait_for(state="visible")
    assert rows.count() == 1 and rows.first.locator("input").is_checked(), "a lone question is checked"
    box.locator(".toast-clear-yes").click()
    assert wait_until(page, "MassimoParts.toast.inspect().cards.length === 0", 5), "all gone"
    closed(page)
    assert page.locator(".toast-clear:not(.hidden)").count() == 0, "and the box with the pile"


def test_clear_alls_box_is_quiet_for_a_screen_reader(column):
    """The column is a polite live region and Clear all's box opens in it: the box says aria-live="off" as the help's box does (Float's quiet), so
    that a screen reader is not read its text as it opens, the focus on Cancel giving it the box."""
    page = column
    pile_of(page, "info", "error", fold=True)
    page.locator(TOGGLE).click()
    assert toast_open(page), f"the pile is open: {toast_look(page)}"
    page.locator(CLEAR_ALL).click()
    box = page.locator(".toast-clear")
    box.wait_for(state="visible")
    assert box.evaluate("(b) => !!b.closest('#toasts[aria-live=polite]')"), "the box opens in the column's polite live region"
    assert box.get_attribute("aria-live") == "off", "a screen reader is not told its text as it opens in the live region"
    assert has_focus(page, ".toast-clear-no", 3), "the focus on Cancel gives it the box"


def test_a_message_the_app_takes_back_in_the_open_pile_stays_marked_resolved(column):
    """cancel() of a message while the pile is open leaves its card, marked Resolved, until it is closed; the handle's done is settled at once;
    its answers are off, its × is not (it closes the card, as it does any); closing the pile takes the cards away."""
    page = column
    pile_of(page, "error", "warning", prefix="R", fold=True)
    page.evaluate("() => { window.__h = MassimoParts.toast.create('The one to take back.', { kind: 'info', timeout: 0 }); }")
    page.evaluate("() => { window.__k = MassimoParts.toast.create('The other one.', { kind: 'info', timeout: 0 }); }")
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 3)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    page.evaluate("() => { window.__h.cancel(); window.__k.cancel(); }")
    assert page.evaluate("() => window.__h.done") == "cancelled", "done is settled"
    card = toast_card(page, "The one to take back.")
    assert card is not None and card["resolved"], f"the card stays, resolved: {card}"
    assert page.locator(TOAST).filter(has_text="The one to take back.").locator(".toast-resolved").text_content() == t(page, "toast.resolved"), "and says so"
    cross = page.locator(TOAST).filter(has_text="The one to take back.").locator(".toast-close")
    assert cross.get_attribute("aria-disabled") is None, "its × is not off, as the answers of a resolved card are"
    cross.click()
    assert wait_until(page, "!MassimoParts.toast.inspect().cards.some((c) => c.text.startsWith('The one to take back.'))", 3), "and it closes the card"
    assert is_open(page), "the pile stays open"
    assert toast_card(page, "The other one.")["resolved"], "the other is still marked"
    page.locator(TOGGLE).click()
    closed(page)
    assert toast_card(page, "The other one.") is None, "the pile closed, the card went"
    assert len(toast_look(page)["cards"]) == 2, "the others stay"


ASK = """(text) => { window.__h = MassimoParts.toast.create(text, { key: 'ask', timeout: 0, buttons: [{ label: 'Do it', run: () => {} }] }); }"""


def test_a_message_shown_again_under_its_key_in_the_open_pile_is_live_again(column):
    """A message of a key that the app took back while the pile was open (the card stays, marked Resolved, its answers off) and shows again under
    the same key is a live message again: not marked, its answer on, the pile's close leaves it, and its handle
    is a live one: its `done` is pending, not the settled one of the message taken back, and says "answered" once the answer is pressed."""
    page = column
    pile_of(page, "error", "warning", prefix="K", fold=True)
    page.evaluate(ASK, "Keyed ask.")
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 3)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    page.evaluate("() => { window.__h.cancel(); }")
    assert page.evaluate("() => window.__h.done") == "cancelled", "the first handle's done is settled by the take-back"
    assert toast_card(page, "Keyed ask.")["resolved"], "taken back, marked resolved"
    card = page.locator(TOAST).filter(has_text="Keyed ask.")
    assert card.locator(".toast-action").get_attribute("aria-disabled") == "true", "its answer is off"
    page.evaluate(ASK, "Keyed ask, again, a second time.")
    assert wait_until(page, "MassimoParts.toast.inspect().cards.some((c) => c.text.startsWith('Keyed ask, again,') && !c.resolved)", 3), \
        f"live again: {toast_look(page)['cards']}"
    again = page.locator(TOAST).filter(has_text="Keyed ask, again,")
    assert again.count() == 1 and again.locator(".toast-resolved").count() == 0, "no mark, and one card of the key"
    assert again.locator(".toast-action").get_attribute("aria-disabled") is None, "its answer is on"
    pending = "() => Promise.race([window.__h.done, Promise.resolve('pending')])"
    assert page.evaluate(pending) == "pending", "the new handle's done is pending: the message is live"
    page.locator(TOGGLE).click()
    closed(page)
    assert toast_card(page, "Keyed ask, again,") is not None, "and the pile's close leaves it"
    assert page.evaluate(pending) == "pending", "still pending"
    assert toast_calm(page)
    again.locator(".toast-action").click()
    assert wait_until(page, "!MassimoParts.toast.inspect().cards.some((c) => c.text.startsWith('Keyed ask, again,'))", 3), "the answer closes it"
    assert page.evaluate("() => window.__h.done") == "answered", "and settles the new handle's done as an answer"


def test_the_bars_counts_of_the_open_pile_follow_a_message_put_under_its_key_again(column):
    """The open pile's bar counts every card, the pile's and the previews' alike: a message that is put under its key again, of another kind, is
    counted at once as what it is now."""
    page = column
    pile_of(page, "error", "warning", prefix="C", fold=True)
    toast_stay(page, "A success.", "success")
    page.evaluate("() => { MassimoParts.toast.create('Keyed.', { key: 'k', kind: 'info', timeout: 0 }); }")
    toast_settle(page)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    chips = "(() => [...document.querySelectorAll('#toasts .toast-bar .toast-chip')].map((x) => [x.dataset.kind, x.textContent.trim()]))()"
    assert page.evaluate(chips) == [["error", "1"], ["warning", "1"], ["success", "1"], ["info", "1"]], f"every card is counted: {page.evaluate(chips)}"
    page.evaluate("() => { MassimoParts.toast.create('Keyed, an error now.', { key: 'k', kind: 'error', timeout: 0 }); }")
    assert wait_until(page, f"JSON.stringify({chips}) === JSON.stringify([['error', '2'], ['warning', '1'], ['success', '1']])", 3), \
        f"counted as it is now, the previews with the pile: {page.evaluate(chips)}"


@pytest.mark.parametrize("kept", (True, False))
def test_the_focus_goes_back_when_clear_all_clears_the_last_messages(column, kept):
    """Clear all that clears the last messages closes the pile, and its button, its box and the focus that Yes held go with it: the focus goes to
    the element that had it before it came into the column, where that is in the page still; where it is not, the focus is let go of on purpose,
    and stands on the page (the body), not on a button that is gone."""
    page = column
    pile_of(page, "info", "success", fold=True)
    probes(page)
    assert tab_to_card(page) and toast_open(page), "the keyboard opened the pile, from the button before the column"
    page.locator(CLEAR_ALL).focus()
    page.keyboard.press("Enter")
    box = page.locator(".toast-clear")
    box.wait_for(state="visible")
    box.locator(".toast-clear-yes").focus()
    if not kept:
        page.evaluate("document.getElementById('probe-before').remove()")
    page.keyboard.press("Enter")
    assert wait_until(page, "MassimoParts.toast.inspect().cards.length === 0", 5), "the messages went"
    closed(page)
    if kept:
        assert has_focus(page, "#probe-before", 3), f"the focus is back where it was before the column: {page.evaluate(ACTIVE)}"
    else:
        assert wait_until(page, "document.activeElement === document.body", 3), f"the focus is let go of, on the page: {page.evaluate(ACTIVE)}"


@pytest.mark.parametrize("kept", (True, False))
def test_the_focus_goes_back_when_the_bar_of_a_lone_card_goes_with_the_pile(column, kept):
    """The toggle pressed by the keyboard on a lone card's open pile closes the pile, and the bar, which a lone card has only while the pile is
    open, goes with the focus on it: the focus goes to the element that had it before it came into the column, else it is let go of on purpose."""
    page = column
    toast_stay(page, "Alone.", "success")
    toast_settle(page)
    probes(page)
    assert tab_to_card(page) and toast_open(page), "the keyboard opened the pile"
    page.locator(TOGGLE).focus()
    if not kept:
        page.evaluate("document.getElementById('probe-before').remove()")
    page.keyboard.press("Enter")
    closed(page)
    assert page.locator(".toast-cell.front.nobar").count() == 1, "the bar is gone"
    if kept:
        assert has_focus(page, "#probe-before", 3), f"the focus is back where it was before the column: {page.evaluate(ACTIVE)}"
    else:
        assert wait_until(page, "document.activeElement === document.body", 3), f"the focus is let go of, on the page: {page.evaluate(ACTIVE)}"


def wheel_look(page):
    """Where the page and the pile stand, for the message of a wait on the wheel: the page's scroll, the column's classes (aside), whether its view
    is pulled, and what lies under the pointer at (300, 300)."""
    return page.evaluate(f"""() => {{ const at = document.elementFromPoint(300, 300);
      return {{scrollY: Math.round(window.scrollY), toasts: document.getElementById('toasts').className,
        pulled: {VIEW}?.classList.contains('pulled'), under: at ? at.tagName + '.' + at.className : null}}; }}""")


def test_the_open_pile_leaves_the_keys_and_the_wheel_to_a_question_box_that_makes_it_step_aside(column):
    """A question box that opens while the pile is open (Reboot's: the column steps aside, hidden, the pile open as it was, nothing dropped) has
    the keys that scroll and the wheel to itself and the page: Page Down scrolls the page and the wheel turned over it does too; Escape closes the
    question only; the pile is there as it was when the question has gone, and has the keys and the wheel again."""
    page = column
    show_view(page, "cube")
    long_page(page, "cube-page")
    pile_of(page, "error", "warning", "info", fold=True)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    panel = page.locator("#cube-page .cube-panel[data-serial='KEQ0000100']")
    # the dimmed layer is over the page: the question is asked by the page itself, as an app event would
    dots_button(panel, own=True).evaluate("(e) => e.click()")
    panel.locator(".cube-reboot-btn").evaluate("(e) => e.click()")
    box = page.locator(".float.confirm-box")
    box.wait_for(state="visible")
    assert wait_until(page, "document.getElementById('toasts').classList.contains('aside')", 3), "the column steps aside"
    assert is_open(page), "the pile is open still, nothing dropped"
    assert page.evaluate("window.scrollY") == 0
    assert not press_prevented(page, "PageDown"), "Page Down is not the pile's while the question is asked"
    assert wait_until(page, "window.scrollY > 100", 5), "it scrolled the page"
    # Page Down's smooth scroll runs in the browser's own time, and a wheel that comes while it does is lost to it: it is over before the wheel
    assert scroll_at_rest(page), f"Page Down's scroll comes to rest: {wheel_look(page)}"
    page.mouse.move(300, 300)
    before = page.evaluate("window.scrollY")
    page.mouse.wheel(0, 400)
    assert wait_until(page, f"window.scrollY > {before} + 100", 5), f"the wheel scrolled the page, from {before}: {wheel_look(page)}"
    assert scroll_at_rest(page), f"and the wheel's scroll comes to rest: {wheel_look(page)}"
    assert not page.evaluate(f"{VIEW}.classList.contains('pulled')"), "the pile was not pulled"
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    assert wait_until(page, "!document.getElementById('toasts').classList.contains('aside')", 3), "the column is back"
    assert is_open(page), "Escape closed the question only, the pile is as it was"
    page.evaluate("window.scrollTo(0, 0)")  # instant, and nothing of the wheel's scroll is on its way to undo it
    page.mouse.wheel(0, 400)
    assert wait_until(page, f"{VIEW}.classList.contains('pulled')", 5), f"the pile has the wheel again: {wheel_look(page)}"
    assert page.evaluate("window.scrollY") == 0, f"and the page does not scroll: {wheel_look(page)}"
    page.clock.run_for(200)
    page.keyboard.press("Escape")
    closed(page)
    show_view(page, "tiles")


WHEELS = """() => { const on = new Set(); window.__wheels = on;
  const add = EventTarget.prototype.addEventListener, drop = EventTarget.prototype.removeEventListener;
  EventTarget.prototype.addEventListener = function (type, fn, opts) {
    if (type === 'wheel' && this === window && !(opts && opts.passive)) on.add(fn);
    return add.call(this, type, fn, opts); };
  EventTarget.prototype.removeEventListener = function (type, fn, opts) {
    if (type === 'wheel' && this === window) on.delete(fn);
    return drop.call(this, type, fn, opts); }; }"""


def test_the_pile_listens_to_the_wheel_only_while_it_is_open(column):
    """The wheel listener that may cancel the page's scroll is on the window only while the pile is open: the closed column holds back no scroll
    of the page (a listener that may cancel makes the browser wait for it)."""
    page = column
    page.evaluate(WHEELS)
    pile_of(page, "error", "warning", "info", fold=True)
    assert page.evaluate("window.__wheels.size") == 0, "none while the column is closed"
    page.locator(TOGGLE).click()
    assert toast_open(page)
    assert page.evaluate("window.__wheels.size") == 1, "one while it is open"
    page.locator(TOGGLE).click()
    closed(page)
    assert page.evaluate("window.__wheels.size") == 0, "and none again once it is closed"
    page.locator(TOGGLE).click()
    assert toast_open(page) and page.evaluate("window.__wheels.size") == 1, "a pile opened again has its one"


def test_nothing_behind_clear_all_scrolls_by_the_wheel_over_its_parts(column):
    """The wheel turned over Clear all's box (its title, its rows, its buttons) scrolls neither the column behind it nor the page."""
    page = column
    long_page(page, "rooms")
    many(page, 16)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    page.mouse.move(300, 300)
    page.mouse.wheel(0, -300)
    assert wait_until(page, f"{VIEW}.scrollTop < -50", 5), "the column scrolls where the wheel is turned on it"
    assert scroll_at_rest(page, f"{VIEW}.scrollTop"), "and its scroll comes to rest, before the place it rests at is read to be kept"
    page.locator(CLEAR_ALL).click()
    box = page.locator(".toast-clear")
    box.wait_for(state="visible")
    assert toasts_placed(page)
    before = page.evaluate(f"{VIEW}.scrollTop")
    assert before < -50, f"the column is scrolled up, so that it could scroll either way: {before}"
    for part in (".toast-clear-title", ".toast-clear-yes", ".toast-clear-no"):
        at = box.locator(part).bounding_box()
        page.mouse.move(at["x"] + at["width"] / 2, at["y"] + at["height"] / 2)
        for dy in (-300, 300):
            page.mouse.wheel(0, dy)
            page.clock.run_for(300)
            assert page.evaluate(f"{VIEW}.scrollTop") == before, f"the wheel by {dy} over {part} scrolled the column: {before} {page.evaluate(f'{VIEW}.scrollTop')}"
    assert page.evaluate("window.scrollY") == 0, "and the page"


BEHIND = """() => { const body = document.querySelector('.toast-clear .float-body'); const view = document.querySelector('.toast-view');
  return [Math.round(window.scrollY), body ? body.scrollTop : -1, Math.round(view.scrollTop)]; }"""


def finger_on(page, target, dy):
    """A finger dragged by dy on the element of the locator target, through the browser's own touch events (touch_drag), and what it scrolled once
    nothing moves any more (three looks 100 ms apart agree): [the page's scrollY, the box's body's scrollTop (-1: no box), the column's scrollTop]."""
    at = target.bounding_box()
    touch_drag(page, at["x"] + at["width"] / 2, at["y"] + at["height"] / 2, dy=dy, steps=8)
    looks = []

    def quiet(got):
        looks.append(got)
        return len(looks) >= 3 and looks[-1] == looks[-2] == looks[-3]
    ok, got = settled(page, lambda: page.evaluate(BEHIND), quiet, 5)
    assert ok, f"the scroll came to rest: {looks[-4:]}"
    return got


def test_a_finger_on_clear_alls_box_and_the_arrows_scrolls_nothing_behind_them(touching):
    """A finger dragged on a scroll arrow or on the foot of Clear all's box (touch-action none: neither is a scroller) scrolls nothing behind it,
    the page least; on the box's rows or its title it pans the body of the box where that has more than it shows (a window so low that it has),
    and the page behind does not move with it, at the body's ends either (it is a scroller with overscroll-behavior contain). Read in a
    window of the case's height and in a low one, both ways of the finger."""
    page = touching
    long_page(page, "rooms")
    many(page, 16)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    up = page.locator(".toast-jump.up")
    assert up.count() == 1, "an arrow stands where cards lie beyond the column's top"
    page.evaluate("window.scrollTo(0, 300)")
    for dy in (-70, 70):
        assert finger_on(page, up, dy) == [300, -1, 0], f"a finger by {dy} on the arrow scrolled nothing"
    page.locator(CLEAR_ALL).click()
    page.locator(".toast-clear").wait_for(state="visible")
    assert toasts_placed(page)
    row, title, yes = page.locator(".toast-clear .checks label").first, page.locator(".toast-clear-title"), page.locator(".toast-clear-yes")
    for target in (row, title, yes):
        for dy in (-70, 70):
            assert finger_on(page, target, dy) == [300, 0, 0], f"a finger by {dy} on {target}: the page, the column and the box stay"
    # a low window: the box's body has more than it shows
    page.set_viewport_size({"width": page.viewport_size["width"], "height": 330})
    assert wait_until(page, "(() => { const b = document.querySelector('.toast-clear .float-body'); return b.scrollHeight - b.clientHeight > 20; })()", 5), \
        "the box's body has more than it shows"
    assert toasts_placed(page)
    page.evaluate("window.scrollTo(0, 300)")
    for target in (row, title):
        page.evaluate("document.querySelector('.toast-clear .float-body').scrollTop = 0")
        got = finger_on(page, target, -70)
        assert got[1] > 20 and got[0] == 300 and got[2] == 0, f"a finger up on {target} pans the body and not the page: {got}"
    last = page.locator(".toast-clear .checks label").last
    page.evaluate("document.querySelector('.toast-clear .float-body').scrollTop = 1000")
    end = page.evaluate("document.querySelector('.toast-clear .float-body').scrollTop")
    got = finger_on(page, last, -70)
    assert got == [300, end, 0], f"a finger up at the body's foot moves nothing, the page least: {got}"
    got = finger_on(page, last, 70)
    assert got[1] < end - 20 and got[0] == 300, f"a finger down pans the body back, the page stays: {got}"
    for dy in (-70, 70):
        assert finger_on(page, yes, dy)[0] == 300, f"a finger by {dy} on the foot scrolled the page"


@pytest.mark.parametrize("scheme", ("massimo", "graphite"))
@pytest.mark.parametrize("theme", ("light", "dark"))
def test_every_text_of_the_open_pile_has_its_contrast(page, theme, scheme):
    """The open pile, with a card of each kind and Clear all's box, has the contrast axe asks for, light and dark, in the default scheme and in
    graphite, at each width of the cases; and it is photographed for the author where UI_TEST_SHOTS asks."""
    page.evaluate("([t, s]) => { chooseMode(t); chooseScheme(s); }", [theme, scheme])
    assert page.evaluate("document.documentElement.dataset.theme") == theme and page.evaluate("state.settings.scheme") == scheme, "the look is set"
    for kind in KINDS:
        toast_stay(page, f"A {kind}.", kind)
    toast_stay(page, "A success whose text is long enough to wrap onto a second line of its card, as a message of the app may be.", "success")
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 5)
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)
    page.locator(TOGGLE).click()
    assert toast_open(page)
    page.mouse.move(0, 0)
    shoot(page, f"open-{theme}-{scheme}-{page.viewport_size['width']}")
    results = axe_results(page, "#toasts")
    assert results.violations_count == 0, f"axe on the open pile, {theme}, {scheme}:\n{results.generate_report()}"
    page.locator(CLEAR_ALL).click()
    page.locator(".toast-clear").wait_for(state="visible")
    assert toasts_placed(page)
    shoot(page, f"clear-{theme}-{scheme}-{page.viewport_size['width']}")
    results = axe_results(page, "#toasts")
    assert results.violations_count == 0, f"axe on Clear all, {theme}, {scheme}:\n{results.generate_report()}"
