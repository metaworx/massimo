# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The column of the messages at the page's foot (shared/toaststore.ts,
toastlayout.ts, toasts.tsx, pilefront.tsx, toastbar.tsx; AP UiCleanup, Block
10), written from the plan's rules: every arrival a preview over a pile, the
plan of times (which time runs), holding, the guards, the height limit and
the shrink, the front card with its bar and frames, "send to the back" and
"hide previews", no long-press menu, "back to top" above the column, the
column over the boxes, and a random use that keeps the store's invariants.

The page's clock is paused (pause_clock) where a time is measured, and a
time is read as what the card has counted (toast_look, toast_counted): CSS
transitions do not run under the fake clock, and what moves and what is
guarded counts nothing, so a wall time of the clock would say less than it
looks. A move is waited for by its state in the store, not by a time."""
import random

import pytest

from conftest import URL, api_call, backups_cleaned
from helpers import (ASK_OPEN, axe_results, BACKUP_KEYS_API, BACKUP_TARGETS_API, BACKUPS_API, BACKUPS_CARD, TOAST, animations_done, choose_dots, data_path, long_page, own_page, page_text,
                     pause_clock, scaled_ms, scrolled_to, settled, show_toast as show, show_view, toast_calm, toast_card, toast_cards as card, toast_counted, toast_look,
                     toast_unguarded, toasts_placed, toasts_at_rest, reload_with, wait_toast, wait_until)

SPEEDS = {"slow": 8, "medium": 12, "fast": 18}  # the characters a second (the setting "Reading speed")


def prose(tag, size):
    """A text of size characters that starts with tag, of words, so that it wraps as a message does."""
    text = tag + " "
    while len(text) < size:
        text += "lorem ipsum dolor sit amet "
    return text[:size - 1] + "."


# The column is still, on a page whose clock runs: nothing moves and no card is guarded or shielded.
CALM = "(() => { const l = MassimoParts.toast.inspect(); return !l.moving && !l.hide.off && !l.cards.some((c) => c.guarded || c.shielded); })()"


def state(page, text):
    """The state of the message that starts with text, None where it is gone."""
    got = toast_card(page, text)
    return got["state"] if got else None


def run(page, ms, step=500):
    """The paused clock on by ms, a step at a time, so that each tick of the store comes in its order."""
    for _ in range(ms // step):
        page.clock.run_for(step)
    page.clock.run_for(ms % step)


def settle(page):
    """Every message drawn and placed, and calm."""
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 3), "no message waits"
    assert toast_calm(page), "calm: nothing moves, nothing guarded"


def box(page, text):
    """The box of the card that starts with text, once the column's CSS transitions and animations have ended: they run in the browser's own time, which
    the paused clock does not move, so that a box read the moment after the store has placed a card is a frame on its way, on a runner that is slow."""
    assert toasts_placed(page, arrivals_wait=True), f"the column's transitions are over: {text!r} stands where it is placed"
    return page.locator(TOAST).filter(has_text=text).bounding_box()


def motion(page, setting):
    """The system's setting for motion, "reduce" or "no-preference", and the page's store has taken it (`less` of toast_look): the page hears of the
    change by an event of the browser, in a frame of its own, which the paused clock does not run, so that what a test reads right after
    emulate_media may be what it was before. Where the setting is what it was, no event comes and the store has it already."""
    page.emulate_media(reduced_motion=setting)
    assert wait_until(page, f"MassimoParts.toast.inspect().less === {'true' if setting == 'reduce' else 'false'}", 5), \
        f"the page's store follows the setting {setting}: {toast_look(page)['less']}"


def stay(page, text, kind="error"):
    """A message that stays until closed."""
    show(page, text, kind=kind, timeout=0)


@pytest.fixture
def column(page):
    """A page with its clock paused and the pointer off the column."""
    page.mouse.move(0, 0)
    pause_clock(page)
    return page


def test_a_short_success_counts_its_full_time_as_the_lowest_preview_and_leaves(column):
    """Over a front card, a success whose reading time is 10 s or less is a
    preview that counts its whole time and is gone, never piled; at each
    speed the reading time of 10 s is the border: 10 s is short, a
    character more is bound for the pile (D80-A)."""
    page = column
    for speed, per_second in SPEEDS.items():
        page.evaluate("(s) => setSetting('readingSpeed', s)", speed)
        stay(page, f"Front {speed}.")
        short = prose("Short", per_second * 10)
        show(page, short, kind="success")
        settle(page)
        got = toast_card(page, short)
        assert got["state"] == "preview" and got["time"] == 10000, f"{speed}: a short preview of 10 s: {got}"
        counted, whole = toast_counted(page, short)
        assert counted is not None and 9850 <= counted <= 10000 and whole == 10000, f"{speed}: counted its whole time and went: {counted}"
        longer = prose("Longer", per_second * 10 + 1)
        show(page, longer, kind="success")
        settle(page)
        got = toast_card(page, longer)
        assert got["time"] > 10000 and got["state"] == "preview", f"{speed}: a character more, bound for the pile: {got}"
        run(page, 5300)
        assert state(page, longer) == "pileHidden", f"{speed}: after its own 5 s it fell into the pile"
        page.evaluate("MassimoParts.toast.clear(true)")
        settle(page)


def test_a_longer_message_and_an_error_run_five_seconds_and_fall_into_the_pile(column):
    """A message bound for the pile (longer, or an error) runs its own 5 s
    from its arrival, whether it is the lowest or not, and falls in; the
    front card meanwhile stands."""
    page = column
    stay(page, "The front.", "question")
    show(page, "An error.", kind="error")
    show(page, prose("A long one.", 130), kind="warning")
    settle(page)
    assert [state(page, t) for t in ("The front.", "An error.", "A long one.")] == ["pileVisible", "preview", "preview"], toast_look(page)
    run(page, 4000)
    assert toast_card(page, "The front.")["elapsed"] == 0, "the front card's time stands while the previews count"
    both = [toast_card(page, t) for t in ("An error.", "A long one.")]
    assert all(4000 <= c["seen"] <= 5000 for c in both) and [c["state"] for c in both] == ["preview", "preview"], \
        f"each counts its own time, the upper one too: {both}"
    run(page, 2500)
    assert [state(page, t) for t in ("An error.", "A long one.")] == ["pileHidden", "pileHidden"], "after 5 s both are in the pile"


def test_the_front_cards_time_stands_while_the_lowest_preview_counts(column):
    """The front card waits while the lowest preview counts, whether that
    one then goes or falls into the pile, so that two cards never run out at
    once; only where the pile is one card and the lowest preview is short
    does the preview wait and the front card count."""
    page = column
    show(page, prose("Front.", 100), kind="success")  # a lone card is the pile's front card
    settle(page)
    show(page, prose("Quick.", 60), kind="success")  # short: the pile is one card
    settle(page)
    run(page, 1500)
    front, low = toast_card(page, "Front."), toast_card(page, "Quick.")
    assert front["state"] == "pileVisible" and low["state"] == "preview", toast_look(page)
    assert front["elapsed"] > 0 and low["elapsed"] == 0, f"one pile card and a short preview: the front card counts, the preview waits: {front}, {low}"
    # two pile cards: the lowest preview counts and the front card waits
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)
    stay(page, "Front A.")
    stay(page, "Front B.")
    settle(page)
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)  # the pointer on "hide previews" holds the previews
    settle(page)
    show(page, prose("Rapid.", 60), kind="success")
    settle(page)
    before = toast_card(page, "Front A.")["elapsed"]
    run(page, 2000)
    assert toast_card(page, "Rapid.")["elapsed"] > 1000, "the short preview counts"
    assert toast_card(page, "Front A.")["elapsed"] == before, "the front card's time stands while it does"


def counted_of(page):
    """What each card has counted, by the start of its text: its time as a preview and as the front card, in ms."""
    return {c["text"].split()[0]: (c["elapsed"], c["seen"]) for c in toast_look(page)["cards"]}


def test_no_time_runs_while_a_card_moves(column):
    """Nothing counts while a card moves (D90-A): an arrival slides in over
    the slide's time, and for that long, and the tick after it, no card of the
    column counts anything; before it and after it they do. The window is
    read as the store says it (moving), and set against the slide's time, which
    the style sheet takes from the same constants."""
    page = column
    page.evaluate("setSetting('toastShown', 60)")  # room for all: nothing is pushed into the pile
    stay(page, "Front.", "question")
    show(page, prose("Short.", 60), kind="success")  # the lowest preview, which counts
    show(page, prose("Bound.", 130), kind="info")  # bound for the pile: its own 5 s
    settle(page)
    run(page, 1000)
    before = counted_of(page)
    run(page, 500)
    still = counted_of(page)
    assert all(still[k][0] > before[k][0] for k in ("Short.", "Bound.")), f"the previews count while all is still: {before} {still}"
    # an arrival: every card counts nothing while it slides in
    stay(page, "Arrival.", "info")
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 3), "the arrival is placed"
    start = counted_of(page)
    assert toast_look(page)["moving"], "the arrival moves in"
    slide = page.evaluate("MassimoParts.toast.durations.slide")
    steps = 0
    while toast_look(page)["moving"]:
        page.clock.run_for(50)
        steps += 1
        assert steps < 40, "the move ends"
        assert counted_of(page) == start, f"nothing counted while a card moved ({steps * 50} ms in): {start} {counted_of(page)}"
    assert slide - 50 <= steps * 50 <= slide + 100, f"the window is the slide's time, {slide} ms: {steps * 50}"
    assert counted_of(page) == start, "and not on the tick after it"
    run(page, 1000)
    after = counted_of(page)
    assert all(after[k][0] > start[k][0] for k in ("Short.", "Bound.", "Arrival.")), f"all count once the move is over: {start} {after}"


def piled(page, *kinds, prefix="P"):
    """Messages that stay, one of each of kinds, the first the pile's front
    card, the others put into the pile by "hide previews"; returns their texts
    in the order of the pile."""
    texts = [f"{prefix}{i} {kind}" for i, kind in enumerate(kinds)]
    for text, kind in zip(texts, kinds):
        stay(page, text, kind)
    settle(page)
    if len(kinds) > 1:
        page.locator(".toast-hide").click()
        page.mouse.move(0, 0)
        settle(page)
    return texts


def line(page, text):
    """The line along a card's foot: whether it shows, solid ("gone") or dashed ("moves"), gray (idle), and the part left."""
    return page.locator(TOAST).filter(has_text=text).locator(".toast-clock").evaluate(
        "(e) => ({ shown: !e.hidden, line: e.dataset.line || null, idle: e.dataset.idle === 'true', part: parseFloat(e.dataset.part || '0') })")


def test_the_line_is_solid_or_dashed_blue_or_gray_none_while_a_preview_waits(column):
    """A card's line is solid where the card is gone at its end and dashed
    where it moves on; blue while its time runs and gray while it stands;
    none for the preview that waits for a counting front card; the front
    card of a lone pile has none while it stays until closed."""
    page = column
    page.evaluate("setSetting('toastShown', 60)")  # room for all previews: none is pushed into the pile by the limit
    stay(page, "Front.", "question")
    settle(page)
    assert not line(page, "Front.")["shown"], "a lone card that stays has no line"
    show(page, prose("Short.", 40), kind="success")
    show(page, prose("Bound.", 130), kind="info")
    settle(page)
    run(page, 1000)
    short, bound = line(page, "Short."), line(page, "Bound.")
    assert short["shown"] and short["line"] == "gone" and not short["idle"], f"the lowest preview, short: solid and blue: {short}"
    assert not bound["shown"], f"only the lowest preview shows a line: {bound}"
    assert short["part"] < 1, "the line shortens as the time runs"
    # a card that moves counts nothing: its line is gray meanwhile
    show(page, prose("Another.", 30), kind="success")
    assert wait_until(page, "MassimoParts.toast.inspect().moving", 3)
    page.clock.run_for(100)
    assert toast_look(page)["moving"], "it still moves"
    assert line(page, "Short.")["idle"], f"gray while a card moves: {line(page, 'Short.')} {toast_look(page)}"
    settle(page)
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)
    # a pile of two that stay: the front card's line is dashed (it moves on to the back) and gray while a preview counts
    first, _second = piled(page, "question", "error", prefix="L")
    show(page, prose("Meanwhile.", 40), kind="success")
    settle(page)
    run(page, 500)
    front = line(page, first)
    assert front["shown"] and front["line"] == "moves" and front["idle"], f"the front card, which waits for a preview: dashed and gray: {front}"
    run(page, 4500)
    assert not state(page, "Meanwhile."), "the short preview has gone"
    run(page, 1000)
    front = line(page, first)
    assert front["shown"] and front["line"] == "moves" and not front["idle"], f"the front card counts once it is alone: dashed and blue: {front}"
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)
    # the lone pile card that counts (it is a success) and a short preview that waits for it: the preview has no line
    show(page, prose("Counts.", 60), kind="success")
    settle(page)
    show(page, prose("Waits.", 30), kind="success")
    settle(page)
    run(page, 500)
    assert line(page, "Counts.")["shown"] and not line(page, "Counts.")["idle"], "the front card counts: blue"
    assert not line(page, "Waits.")["shown"], "the preview that waits has no line"


# The browser tells a page that a media setting changed in a frame of its own, which the fake clock does not run; here that frame comes 1.5 s late, so that
# what a test reads right after the change is what it was before, as it is on a runner that is slow. The delay is an animation's, which runs in the browser's
# own time, not the page's clock (the fake one of the test's). It stands in for the browser's lateness; the page's own code is not changed.
LATE_MEDIA = """(() => {
  const real = MediaQueryList.prototype.addEventListener;
  MediaQueryList.prototype.addEventListener = function (type, listener, ...rest) {
    if (type !== 'change') return real.call(this, type, listener, ...rest);
    return real.call(this, type, (ev) => { document.documentElement.animate([], { duration: 1500 }).finished.then(() => listener.call(this, ev)); }, ...rest);
  };
})();"""


@pytest.mark.parametrize("told", ("at once", "late"))
def test_the_line_goes_in_quarters_with_less_motion_followed_live(page, told):
    """With less motion asked for the line goes in quarters, and follows the
    system's setting as it changes, with no reload, whether the browser tells
    the page at once or late (LATE_MEDIA)."""
    if told == "late":
        reload_with(page, LATE_MEDIA)
    page.mouse.move(0, 0)
    pause_clock(page)
    stay(page, "Front.", "question")
    show(page, prose("Quarter.", 80), kind="success")
    settle(page)
    run(page, 1500)

    def part_after_a_tick():
        page.clock.run_for(100)
        return line(page, "Quarter.")["part"]

    def in_quarters(part):
        return abs(part * 4 - round(part * 4)) < 0.001

    motion(page, "no-preference")
    ok, whole = settled(page, part_after_a_tick, lambda part: not in_quarters(part))
    assert ok, f"a whole line, not in quarters: {whole}"
    motion(page, "reduce")
    ok, quarter = settled(page, part_after_a_tick, in_quarters)
    assert ok, f"in quarters with less motion: {quarter}"
    motion(page, "no-preference")
    ok, again = settled(page, part_after_a_tick, lambda part: not in_quarters(part))
    assert ok, f"whole again once the setting is back, followed live: {again}"


def test_a_card_that_becomes_the_piles_first_restarts_at_its_full_time(column):
    """A card that comes to the front of the pile, whatever it has run
    before, has its whole time again: a message its reading time, an error
    its turn of 15 s; an error's turn ends at the back of the pile."""
    page = column
    show(page, "Gone soon.", kind="success")  # a lone front card, 2 s
    show(page, prose("Long.", 150), kind="success")  # bound for the pile: 5 s as a preview, then in
    settle(page)
    run(page, 6000)
    assert state(page, "Long.") == "pileHidden", f"it fell in: {toast_look(page)}"
    long = toast_card(page, "Long.")
    assert long["time"] > 10000
    counted, _ = toast_counted(page, "Gone soon.")
    assert counted is not None
    got = toast_card(page, "Long.")
    assert got["state"] == "pileVisible" and got["time"] - 300 <= got["left"] <= got["time"], f"the front card with its whole time: {got}"
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)
    first, second = piled(page, "question", "error")
    run(page, 14000)
    assert state(page, first) == "pileVisible"
    run(page, 2500)
    assert (state(page, first), state(page, second)) == ("pileHidden", "pileVisible"), "after its turn of 15 s the front card goes to the back"
    got = toast_card(page, second)
    assert 12000 <= got["left"] <= 15000, f"the next card has its whole turn, less what has run since it came to the front: {got}"


def tall(page):
    """The window made tall and the limit 60 %, so that a short message would fit above any card that stands."""
    page.set_viewport_size({"width": page.viewport_size["width"], "height": 1600})
    page.evaluate("setSetting('toastShown', 60)")


def cell_of(page, text):
    """The cell of the card that starts with text: its classes and whether it is hidden from a screen reader."""
    return page.locator(".toast-cell:not(.leaving)").filter(has=page.locator(".toast-card", has_text=text)).evaluate(
        "(c) => ({ waiting: c.classList.contains('waiting'), front: c.classList.contains('front'), hidden: c.getAttribute('aria-hidden') === 'true' })")


def test_a_held_preview_holds_every_newer_one_and_arrivals_wait_where_they_would_fit(column):
    """While a preview is held (the pointer rests on it) every newer preview
    stands in its place and keeps its time, and a message that arrives waits,
    not drawn, even where it would fit above the held one in a tall window;
    once let go the held card's time goes on and the waiting one comes in."""
    page = column
    tall(page)
    stay(page, "Front.", "question")
    older, newer = prose("Older.", 130), prose("Newer.", 40)
    show(page, older, kind="info")
    show(page, newer, kind="success")
    settle(page)
    page.locator(TOAST).filter(has_text="Older.").hover()
    page.clock.run_for(300)
    look = toast_look(page)
    assert look["held"] and look["hold"] == toast_card(page, "Older.")["id"], f"the pointer on a preview holds it: {look}"
    assert 0.6 * 1600 - look["extent"] > 300, f"a short arrival would fit above the held one: {look['extent']} of {0.6 * 1600}"
    before = {c["text"][:6]: c["elapsed"] for c in look["cards"]}
    show(page, "Arrival.", kind="info")
    page.clock.run_for(3000)
    after = {c["text"][:6]: c["elapsed"] for c in toast_look(page)["cards"]}
    assert after["Older."] == before["Older."] and after["Newer."] == before["Newer."], f"the held card and the newer ones stand: {before} {after}"
    assert state(page, "Arrival.") == "waiting", f"the arrival waits, though it would fit: {toast_look(page)}"
    assert cell_of(page, "Arrival.") == {"waiting": True, "front": False, "hidden": True}, "its cell is drawn, not seen and not told"
    assert toast_look(page)["counts"]["preview"] == 2, "not drawn among the previews"
    page.mouse.move(0, 0)
    page.clock.run_for(500)
    assert wait_until(page, "MassimoParts.toast.inspect().held.length === 0", 3), "let go"
    assert toast_calm(page, 5), "calm again"
    assert state(page, "Arrival.") == "preview", f"the arrival has come in: {toast_look(page)}"
    assert cell_of(page, "Arrival.") == {"waiting": False, "front": False, "hidden": False}, "seen and told"


def test_wait_toast_returns_a_card_that_is_drawn_and_not_one_that_waits(column):
    """A message whose cell waits (an arrival while a preview is held) is in
    the document with its text, hidden (visibility:hidden), and Playwright
    reads its text as "": wait_toast does not return it, its failure says
    how many that say it wait in their cell, and once the cell is drawn it
    returns the text that the card's own read is, on a page whose clock is
    paused. Fails on the helper before: wait_toast returned the waiting
    card's text at once, and the read of its .toast-text right after was
    '' (test_profile_failure_in_the_toast failed so on CI: the line's
    words expected, the card's read as ''; CI run 50352362901)."""
    page = column
    tall(page)
    stay(page, "Front.", "question")
    show(page, prose("Older.", 130), kind="info")
    show(page, prose("Newer.", 40), kind="success")
    settle(page)
    page.locator(TOAST).filter(has_text="Older.").hover()
    page.clock.run_for(300)
    assert toast_look(page)["held"], f"the pointer on a preview holds it: {toast_look(page)}"
    show(page, "Arrival.", kind="info")
    page.clock.run_for(3000)
    assert state(page, "Arrival.") == "waiting", f"the arrival waits while the preview is held: {toast_look(page)}"
    assert cell_of(page, "Arrival.")["waiting"], "its cell is drawn and waits"
    arrival = card(page, "Arrival.")
    assert not arrival.is_visible() and arrival.locator(".toast-text").inner_text() == "", \
        "the cause: a card in a waiting cell is in the document, hidden, and reads as ''"
    with pytest.raises(AssertionError, match="1 that says it waits in its cell") as failed:
        wait_toast(page, "Arrival.", kind="info", seconds=1)
    assert "'waits'" in str(failed.value), f"the failure lists the card with its cell waiting: {failed.value}"
    page.mouse.move(0, 0)
    page.clock.run_for(500)
    assert wait_until(page, "MassimoParts.toast.inspect().held.length === 0", 3), "let go"
    said = wait_toast(page, "Arrival.", kind="info")
    assert said == "Arrival." and not cell_of(page, "Arrival.")["waiting"], f"the card that is drawn: {said!r}"
    assert arrival.locator(".toast-text").inner_text() == said, "its own read is what wait_toast returned"
    assert arrival.is_visible(), "and it is seen"


def test_wait_toast_on_a_page_without_the_column_fails_naming_no_card(new_context, guard, watch):
    """A page without #toasts has no card to wait for: the wait fails, as it
    did, with the failure's own words and none of the page's error."""
    page = own_page(new_context, guard, watch)
    with pytest.raises(AssertionError, match=r"0 that says it waits in its cell: \[\]"):
        wait_toast(page, "A message.", seconds=1)


def test_a_held_front_card_stays_where_it_is_and_takes_the_bars_room_once_let_go(column):
    """The front card that is held keeps its place: an arrival, which moves
    nothing under the pointer, comes in; a preview whose time is up goes into
    the pile, but the bar does not take room under the held card, which
    would move it, until it is let go."""
    page = column
    stay(page, "Front.", "question")
    settle(page)
    page.locator(TOAST).filter(has_text="Front.").hover()
    page.clock.run_for(300)
    assert toast_look(page)["held"] == [toast_card(page, "Front.")["id"]], "the front card is held"
    where = box(page, "Front.")
    stay(page, "Bound.", "info")
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 3), "an arrival that moves nothing of the held card comes in"
    assert state(page, "Bound.") == "preview"
    run(page, 7000)
    assert state(page, "Bound.") == "pileHidden", "its time is up: it is in the pile"
    assert box(page, "Front.") == where, "the held card did not move"
    assert not toast_look(page)["bar"] and page.locator(".toast-cell.front").evaluate("(c) => c.classList.contains('nobar')"), "and the bar takes no room under it"
    page.mouse.move(0, 0)
    run(page, 1500)
    assert toast_look(page)["bar"] and page.locator("#toasts .toast-bar").is_visible(), "the bar shows once the front card is let go"
    assert box(page, "Front.")["y"] < where["y"] - 30, "and the card has stepped up for it"


def test_a_held_preview_stops_the_front_card_that_would_count(column):
    """The front card counts where the pile is one card and the lowest
    preview is short (the preview waits); a preview that is held stops it all
    the same, and it counts on once the preview is let go."""
    page = column
    page.evaluate("setSetting('toastShown', 60)")
    show(page, prose("Front.", 100), kind="success")
    settle(page)
    show(page, prose("Quick.", 60), kind="success")
    settle(page)
    run(page, 1000)
    assert toast_card(page, "Front.")["elapsed"] > 500, "the front card counts while nothing is held"
    page.locator(TOAST).filter(has_text="Quick.").hover()
    page.clock.run_for(300)
    assert toast_look(page)["hold"] == toast_card(page, "Quick.")["id"], "the short preview is held"
    stood = toast_card(page, "Front.")["elapsed"]
    run(page, 3000)
    assert toast_card(page, "Front.")["elapsed"] == stood, "the front card stands while a preview is held"
    assert toast_card(page, "Quick.")["elapsed"] == 0, "and the preview too"
    page.mouse.move(0, 0)
    run(page, 1500)
    assert toast_card(page, "Front.")["elapsed"] > stood, "the front card counts again once it is let go"


def test_a_hidden_card_and_a_waiting_arrival_count_nothing(column):
    """A card that lies hidden in the pile has no time of its own, and an
    arrival that waits has none either; the front card's counts."""
    page = column
    first, second, third = piled(page, "question", "error", "info", prefix="H")
    hidden = {t: (toast_card(page, t)["elapsed"], toast_card(page, t)["seen"]) for t in (second, third)}
    start = toast_card(page, first)["elapsed"]
    run(page, 4000)
    front = toast_card(page, first)
    assert front["state"] == "pileVisible" and front["elapsed"] - start >= 3000, f"the front card counts: {front}"
    for text in (second, third):
        got = toast_card(page, text)
        assert got["state"] == "pileHidden" and (got["elapsed"], got["seen"]) == hidden[text], f"a hidden card counts nothing: {got}"
    stay(page, "Preview.", "info")
    settle(page)
    page.locator(TOAST).filter(has_text="Preview.").hover()
    page.clock.run_for(300)
    show(page, "Late.", kind="info")
    run(page, 3000)
    late = toast_card(page, "Late.")
    assert late["state"] == "waiting" and late["elapsed"] == 0 and late["seen"] == 0 and not late["runs"], f"a waiting arrival counts nothing: {late}"
    assert all(not toast_card(page, t)["runs"] and toast_card(page, t)["elapsed"] == hidden[t][0] for t in (second, third)), "nor do the hidden cards, held or not"
    page.mouse.move(0, 0)
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)


def test_pointing_at_hide_previews_holds_the_ladder(column):
    """The pointer on "hide previews" holds the topmost preview and with it the
    ladder: an arrival waits, the front card stands, and a lower preview
    whose time is up goes without the held one falling into its place, until
    the pointer goes."""
    page = column
    page.evaluate("setSetting('toastShown', 60)")
    stay(page, "Front.", "question")
    show(page, prose("Low.", 40), kind="success")  # the lowest preview, short
    stay(page, "Top.", "info")
    settle(page)
    where = box(page, "Top.")
    page.locator(".toast-hide").hover()
    page.clock.run_for(300)
    look = toast_look(page)
    assert look["hold"] == toast_card(page, "Top.")["id"] and look["held"], f"the topmost preview is held: {look}"
    front = toast_card(page, "Front.")["elapsed"]
    show(page, "Arrival.", kind="info")
    run(page, 6000)
    assert state(page, "Arrival.") == "waiting", "an arrival waits"
    assert not state(page, "Low."), "the lower preview, which was not held, went"
    assert box(page, "Top.") == where, "the ladder did not shift: the held card stands where it stood"
    assert toast_card(page, "Front.")["elapsed"] == front, "the front card stands"
    page.mouse.move(0, 0)
    run(page, 2000)
    assert box(page, "Top.")["y"] > where["y"] + 20, "the ladder fell once the pointer went"
    assert state(page, "Arrival.") == "preview", "and the arrival came in"


def test_the_pointer_crossing_a_gap_keeps_what_it_held_for_a_quarter_of_a_second(column):
    """A mouse that moves from a held card through a gap of the column keeps
    the hold for 0.25 s on the page's clock (an arrival still waits and the card
    still stands), and lets it go once it has rested in the gap longer."""
    page = column
    tall(page)
    stay(page, "Front.", "question")
    stay(page, "Lower.", "info")
    stay(page, "Upper.", "info")
    settle(page)
    page.locator(TOAST).filter(has_text="Lower.").hover()
    page.clock.run_for(300)
    held = toast_card(page, "Lower.")["id"]
    assert toast_look(page)["hold"] == held
    lower, upper = box(page, "Lower."), box(page, "Upper.")
    x, y = lower["x"] + lower["width"] / 2, (upper["y"] + upper["height"] + lower["y"]) / 2
    assert page.evaluate("([x, y]) => document.elementFromPoint(x, y).classList.contains('toast-under')", [x, y]), "the point is in the gap"
    show(page, "Arrival.", kind="info")
    page.mouse.move(x, y)
    stood = toast_card(page, "Lower.")["elapsed"]
    page.clock.run_for(100)
    assert toast_look(page)["hold"] == held, "still held 0.1 s after the mouse moved into the gap"
    assert state(page, "Arrival.") == "waiting" and toast_card(page, "Lower.")["elapsed"] == stood, "the arrival waits, the card stands"
    page.clock.run_for(400)
    assert toast_look(page)["hold"] is None, "let go once it has rested in the gap for more than 0.25 s"
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 5), "and the arrival comes in"


def test_a_replace_or_a_cancel_while_a_card_is_held(column):
    """A message put under the key of the held one takes its place in the
    card and starts its time anew, the card still held where it stands; a
    cancel of a card, the held one too, takes it away, and what waited comes
    in once the pointer is gone."""
    page = column
    tall(page)
    stay(page, "Front.", "question")
    show(page, "Held one.", kind="info", timeout=0, key="held")
    show(page, "Newer one.", kind="info", timeout=0, key="newer")
    page.evaluate("() => { window.__handles = [showToast('Cancelled one.', { kind: 'info', timeout: 0 })]; }")
    settle(page)
    page.locator(TOAST).filter(has_text="Held one.").hover()
    page.clock.run_for(300)
    held = toast_card(page, "Held one.")["id"]
    assert toast_look(page)["hold"] == held
    where = box(page, "Held one.")
    show(page, "Held two.", kind="warning", timeout=0, key="held")
    show(page, "Arrival.", kind="info")
    run(page, 2000)
    got = toast_card(page, "Held two.")
    assert got and got["id"] == held and got["kind"] == "warning" and not toast_card(page, "Held one."), f"the same card, a new message: {toast_look(page)}"
    assert got["elapsed"] == 0 and toast_look(page)["hold"] == held, "its time anew, and still held"
    assert box(page, "Held two.") == where, "where it stood"
    assert state(page, "Arrival.") == "waiting"
    page.evaluate("() => { window.__handles[0].cancel(); }")
    page.clock.run_for(500)
    assert not toast_card(page, "Cancelled one."), "a newer card cancelled is gone"
    assert toast_look(page)["hold"] == held and state(page, "Arrival.") == "waiting", "the held card is still held"
    page.evaluate("() => { showToast('Held cancelled.', { kind: 'info', timeout: 0, key: 'held' }).cancel(); }")
    page.mouse.move(0, 0)
    run(page, 1500)
    assert not toast_card(page, "Held cancelled.") and not toast_card(page, "Held two."), "the held card cancelled is gone"
    assert toast_look(page)["hold"] is None and wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 5), "nothing is held, the arrival is in"
    assert toast_calm(page, 5)
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)


def press(page, text, part):
    """A card's button pressed by script, as a click that reaches it would: the card's part (".toast-close", ".toast-action"); what it does is the page's."""
    page.locator(TOAST).filter(has_text=text).locator(part).evaluate("(b) => b.click()")


def test_a_card_the_page_moved_is_dim_and_off_for_a_second_and_never_after_the_users_own_act(column):
    """A card that the page moves by itself (a preview leaves under it) has
    its buttons dim and off for 1 s: a press does nothing and the message
    stays. What the user does moves a card without any guard; a closed
    question or error that is replaced by another at the same place shields
    that one for 0.5 s, so that a second press does not dismiss it unread."""
    page = column
    stay(page, "Front.", "question")
    show(page, prose("Soon gone.", 40), kind="success")
    stay(page, "Above.", "error")
    settle(page)
    run(page, 2700)  # the lowest preview's 4 s is nearly used
    assert toast_card(page, "Soon gone.") is not None
    got = None
    for _ in range(60):
        page.clock.run_for(100)
        got = toast_card(page, "Above.")
        if got["guarded"]:
            break
    assert got["guarded"], f"the card above a preview that left is guarded: {toast_look(page)}"
    assert page.locator(TOAST).filter(has_text="Above.").evaluate("(e) => e.classList.contains('guarded')"), "dim"
    assert page.locator(TOAST).filter(has_text="Above.").locator(".toast-close").get_attribute("aria-disabled") == "true", "the × is off"
    assert toast_look(page)["hide"]["off"] and page.locator(".toast-hide").get_attribute("aria-disabled") == "true", "and so is hide previews"
    press(page, "Above.", ".toast-close")
    assert state(page, "Above."), "a press in the guard closes nothing"
    page.clock.run_for(700)
    assert toast_card(page, "Above.")["guarded"], "still guarded after 0.7 s: it lasts a second from the move"
    page.clock.run_for(900)
    assert not toast_card(page, "Above.")["guarded"], "on again after the second"
    assert not toast_look(page)["hide"]["off"], "hide previews too"
    # the user's own act: a closed preview moves the card above it, and guards nothing
    show(page, prose("Closed by hand.", 40), kind="info")
    stay(page, "Moved by hand.", "warning")
    settle(page)
    press(page, "Closed by hand.", ".toast-close")
    page.clock.run_for(200)
    assert not any(c["guarded"] for c in toast_look(page)["cards"]), "nothing the user's own act moves is guarded"
    # an error that comes into the place of a closed one is shielded for 0.5 s
    settle(page)
    press(page, "Above.", ".toast-close")
    page.clock.run_for(100)
    look = toast_look(page)
    assert look["cards"], "something is left"
    assert any(c["shielded"] for c in look["cards"]), f"the card that comes into its place is shielded: {look}"
    page.clock.run_for(700)
    assert not any(c["shielded"] for c in toast_look(page)["cards"]), "and the shield is gone after 0.5 s"


def test_the_limit_pushes_the_lowest_preview_into_the_pile_and_shrinks_what_is_left(column):
    """The previews take no more of the page's height than the setting "Shown
    in full" says, 25, 40 or 60 %: what does not fit goes into the pile,
    oldest first, and a text is cut short (shrunk, fading at its foot) before
    a card is pushed out. A preview that is held is not pushed out."""
    page = column
    shown = {}
    for pct in (25, 40, 60):
        page.evaluate("(p) => setSetting('toastShown', p)", pct)
        stay(page, "Front.", "question")
        for i in range(8):
            show(page, prose(f"Item {i}.", 60), kind="info", timeout=0)
        settle(page)
        look = toast_look(page)
        height = page.evaluate("innerHeight")
        shown[pct] = look["counts"]["preview"]
        if pct == 25:  # one preview alone is let to stand over the limit, at the least of its text (shrunk)
            assert shown[pct] == 1, f"{pct} %: one preview, which is let to stand: {look['counts']}"
        else:  # the rule had work to do: more would fit the page than the limit lets show, and the column keeps within it
            assert shown[pct] >= 2 and look["extent"] <= height * pct / 100 + 1, f"{pct} %: two previews or more within the limit: {look['extent']} of {height}, {look['counts']}"
        assert look["counts"]["pileHidden"] >= 1, f"{pct} %: what does not fit lies in the pile: {look['counts']}"
        page.evaluate("MassimoParts.toast.clear(true)")
        settle(page)
    assert shown[25] < shown[40] < shown[60] and shown[25] >= 1, f"a higher limit shows more previews: {shown}"
    # one long text on its own is cut short, not pushed out
    page.evaluate("setSetting('toastShown', 25)")
    stay(page, "Front.", "question")
    show(page, prose("Long text.", 400), kind="warning")
    settle(page)
    cut = toast_card(page, "Long text.")
    assert cut["state"] == "preview" and cut["cut"] > 0, f"shrunk, not pushed out: {cut}"
    assert page.locator(TOAST).filter(has_text="Long text.").locator(".toast-message.cut").count() == 1, "its text is the cut one"
    assert page.locator(TOAST).filter(has_text="Long text.").locator(".toast-message").evaluate("(e) => e.scrollHeight > e.clientHeight + 1"), "with more under it"
    # held: no card is pushed out to make room, and the arrivals wait
    page.locator(TOAST).filter(has_text="Long text.").hover()
    page.clock.run_for(300)
    for i in range(4):
        show(page, prose(f"Late {i}.", 130), kind="info")
    page.clock.run_for(2000)
    assert state(page, "Long text.") == "preview", "the held card is not pushed out"
    assert state(page, "Late 3.") == "waiting", "the arrivals wait"
    page.mouse.move(0, 0)
    page.evaluate("MassimoParts.toast.clear(true)")
    page.evaluate("setSetting('toastShown', 40)")
    settle(page)


def test_the_front_card_and_its_bar_stand_as_two_boxes_with_frames_behind(column):
    """The pile's front card (PileFront) is two boxes, the card and the bar,
    of one width and one left edge, 4 px apart; behind the card at most two
    frames show, each marked in the kind of the card it stands for. The bar
    shows from two cards in the pile, counts them by kind, and is 42 px high
    with a mouse."""
    page = column
    stay(page, "Only one.", "question")
    settle(page)
    assert not page.locator("#toasts .toast-bar").is_visible(), "no bar for a pile of one"
    assert page.locator("#toasts .toast-strip.on").count() == 0, "no frame"
    kinds = ["question", "error", "warning", "success", "info"]
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)
    texts = piled(page, *kinds, prefix="K")
    bar = page.locator("#toasts .toast-bar")
    assert bar.is_visible(), "the bar shows from two cards"
    card_box, bar_box = box(page, texts[0]), bar.bounding_box()
    assert abs(card_box["x"] - bar_box["x"]) <= 1 and abs(card_box["width"] - bar_box["width"]) <= 1, f"one width and one left edge: {card_box} {bar_box}"
    gap = bar_box["y"] - (card_box["y"] + card_box["height"])
    assert 3.5 <= gap <= 4.5, f"4 px apart: {gap}"
    assert 41.5 <= bar_box["height"] <= 42.5, f"42 px with a mouse: {bar_box['height']}"
    frames_on = page.locator("#toasts .toast-strip.on")
    assert frames_on.count() == 2, "at most two frames"
    assert frames_on.evaluate_all("(e) => e.map((x) => x.dataset.kind)") in (["error", "warning"], ["warning", "error"]), "of the kinds of the second and third card"
    chips = page.locator("#toasts .toast-chip")
    assert chips.evaluate_all("(e) => Object.fromEntries(e.map((x) => [x.dataset.kind, x.textContent.trim()]))") == {k: "1" for k in kinds}, "a count for each kind"
    assert page.locator("#toasts .toast-counts").get_attribute("aria-label"), "told in words to a screen reader"


def test_send_to_the_back_and_hide_previews(column):
    """"Send the front message to the back" gives the next card the front
    and puts this one behind all others; "hide previews" puts every preview
    into the pile, where the bar counts it, and goes (nothing left to hide)."""
    page = column
    first, second, third = piled(page, "error", "warning", "question", prefix="B")
    assert toast_look(page)["front"] == toast_card(page, first)["id"], "the first is in front"
    page.locator("#toasts .toast-one").click()
    page.mouse.move(0, 0)
    settle(page)
    got = {t: state(page, t) for t in (first, second, third)}
    assert got == {first: "pileHidden", second: "pileVisible", third: "pileHidden"}, f"the next card is in front: {got}"
    page.locator("#toasts .toast-one").click()
    page.mouse.move(0, 0)
    settle(page)
    assert state(page, third) == "pileVisible", "and the next one after it: the first is at the back, the third in front"
    # previews: hide them
    show(page, prose("Preview one.", 60), kind="info", timeout=0)
    show(page, prose("Preview two.", 60), kind="info", timeout=0)
    settle(page)
    assert toast_look(page)["counts"]["preview"] == 2
    hide = page.locator("#toasts .toast-hide")
    assert hide.is_visible(), "the button shows while previews do"
    hide.click()
    page.mouse.move(0, 0)
    settle(page)
    assert toast_look(page)["counts"]["preview"] == 0 and toast_look(page)["counts"]["pileHidden"] == 4, "all in the pile"
    assert hide.is_hidden(), "no previews, no button"
    chips = page.locator("#toasts .toast-chip").evaluate_all("(e) => Object.fromEntries(e.map((x) => [x.dataset.kind, x.textContent.trim()]))")
    assert chips == {"error": "1", "warning": "1", "question": "1", "info": "2"}, f"the bar counts them: {chips}"


# What a screen reader would be told: a log of each cell's exposure (not aria-hidden, not leaving) and its card's role.
OBSERVE = """() => {
  window.__told = [];
  const last = new Map();
  const scan = () => {
    for (const cell of document.querySelectorAll('#toasts .toast-cell')) {
      const id = Number(cell.dataset.id);
      const role = cell.querySelector('.toast-card')?.getAttribute('role') ?? null;
      const exposed = cell.getAttribute('aria-hidden') !== 'true' && !cell.classList.contains('leaving');
      if (last.get(id) !== exposed + '/' + role) {
        last.set(id, exposed + '/' + role);
        window.__told.push({ id, exposed, role });
      }
    }
  };
  scan();
  new MutationObserver(scan).observe(document.getElementById('toasts'), { subtree: true, childList: true, attributes: true, attributeFilter: ['role', 'aria-hidden', 'class'] });
}"""


def told(page):
    """How often each card (by id) was told to a screen reader so far: how
    often its cell came into sight (not aria-hidden) with a live role (alert or
    status) after a look at it without."""
    live, count = {}, {}
    for entry in page.evaluate("window.__told"):
        now = entry["exposed"] and entry["role"] in ("alert", "status")
        if now and not live.get(entry["id"]):
            count[entry["id"]] = count.get(entry["id"], 0) + 1
        live[entry["id"]] = now
    return count


def test_a_card_is_told_once_and_one_that_lay_hidden_in_the_pile_comes_forward_untold(column):
    """A card that waits to arrive or lies hidden in the pile is hidden from a
    screen reader (aria-hidden on its cell), the front card's bar is not; a
    card is told once, as it first comes into sight, and when the front
    card's turn ends and a hidden card comes forward it comes without a live
    role, so that the polite region does not tell it again. A message put under
    its key again is told anew."""
    page = column
    page.evaluate(OBSERVE)
    show(page, "P0 error.", kind="error", timeout=0)
    show(page, "P1 warning.", kind="warning", timeout=0)
    show(page, "P2 info.", kind="info", timeout=0, key="p2")
    settle(page)
    ids = {t: toast_card(page, t)["id"] for t in ("P0", "P1", "P2")}
    assert told(page) == {i: 1 for i in ids.values()}, f"each told once, as it came into sight: {told(page)}"
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)
    settle(page)
    assert [cell_of(page, t)["hidden"] for t in ("P0", "P1", "P2")] == [False, True, True], "the pile's hidden cards are aria-hidden, its front card is not"
    assert page.locator(".toast-cell.front .toast-bar").evaluate("(b) => b.closest('[aria-hidden=true]') === null"), "the bar is not hidden"
    run(page, 14000)
    assert state(page, "P0") == "pileVisible"
    run(page, 2500)
    assert (state(page, "P0"), state(page, "P1")) == ("pileHidden", "pileVisible"), "the turn is over: P1 comes forward"
    assert [cell_of(page, t)["hidden"] for t in ("P0", "P1", "P2")] == [True, False, True], "exposed: the one that came forward, hidden: the one that went back"
    assert page.locator(TOAST).filter(has_text="P1").get_attribute("role") is None, "it comes forward without a live role"
    assert told(page) == {i: 1 for i in ids.values()}, f"nothing is told again: {told(page)}"
    # put under its key again while it lies hidden: it is told anew when it comes forward
    show(page, "P2 again.", kind="info", timeout=0, key="p2")
    assert page.locator(TOAST).filter(has_text="P2").get_attribute("role") == "status", "a message put anew is to be told"
    assert told(page) == {i: 1 for i in ids.values()}, "not while it is hidden"
    run(page, 16500)
    assert state(page, "P2") == "pileVisible", toast_look(page)
    assert told(page) == {ids["P0"]: 1, ids["P1"]: 1, ids["P2"]: 2}, f"the new message is told as it comes forward: {told(page)}"
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)


def test_a_message_put_under_a_key_shows_in_the_bars_counts_and_frames_at_once(column):
    """Another kind put under the key of a card of the pile, at the same
    height, changes the bar's counts and the frames' marks at once, not at some
    later change of the column."""
    page = column
    show(page, "Key A.", kind="info", timeout=0, key="a")
    show(page, "Key B.", kind="error", timeout=0, key="b")
    settle(page)
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)
    settle(page)
    chips = lambda: page.locator("#toasts .toast-chip").evaluate_all("(e) => Object.fromEntries(e.map((x) => [x.dataset.kind, x.textContent.trim()]))")
    frames = lambda: page.locator("#toasts .toast-strip.on").evaluate_all("(e) => e.map((x) => x.dataset.kind)")
    assert chips() == {"info": "1", "error": "1"} and frames() == ["error"]
    show(page, "Key C.", kind="warning", timeout=0, key="a")  # the front card
    assert chips() == {"warning": "1", "error": "1"}, f"the counts follow at once: {chips()}"
    show(page, "Key D.", kind="question", timeout=0, key="b")  # the one behind it
    assert chips() == {"warning": "1", "question": "1"} and frames() == ["question"], f"and so do the counts and the frame: {chips()} {frames()}"
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)


def test_the_style_sheet_takes_the_moves_times_from_the_script_alone(column):
    """The durations and curves of a card's moves are the script's (DURATIONS,
    CURVES), set on the column: the style sheet repeats none of them, so that
    it and the store's wait for the ladder cannot go different ways."""
    page = column
    stay(page, "A card.", "info")
    settle(page)
    got = page.evaluate("""() => {
      const names = ['--toast-move', '--toast-slide', '--toast-ran', '--toast-quick', '--toast-ease-move', '--toast-ease-slide', '--toast-ease-ran'];
      const own = [];
      for (const sheet of document.styleSheets) {
        let rules;
        try { rules = sheet.cssRules; } catch { continue; }
        for (const r of rules) if (r.selectorText && r.selectorText.split(',').some((x) => x.trim() === '.toasts')) for (const n of names) if (r.style.getPropertyValue(n)) own.push(n);
      }
      const box = getComputedStyle(document.getElementById('toasts'));
      const cell = getComputedStyle(document.querySelector('#toasts .toast-cell:not(.leaving)'));
      return { own, durations: MassimoParts.toast.durations, set: Object.fromEntries(names.map((n) => [n, box.getPropertyValue(n).trim()])),
               cell: cell.transitionDuration.split(',').map((x) => parseFloat(x) * 1000) };
    }""")
    assert got["own"] == [], f"the style sheet's own rule for the column repeats {got['own']}"
    d = got["durations"]
    assert [got["set"][f"--toast-{k}"] for k in ("move", "slide", "ran", "quick")] == [f"{d[k]}ms" for k in ("move", "slide", "ran", "quick")], f"set from the script: {got['set']}"
    assert all(v.startswith("cubic-bezier(") for k, v in got["set"].items() if "ease" in k), f"the curves too: {got['set']}"
    assert got["cell"] == [d["move"], d["move"], d["slide"], d["slide"]], f"a cell moves by those: {got['cell']}"
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)


def test_no_long_press_menu_on_a_card_for_a_finger_or_a_pen_but_for_a_mouse_and_a_link(column):
    """A long press with a finger or a pen opens no context menu on a card
    (the browser's menu would hide the card and make a press into a pick);
    one from a mouse, one the keyboard asks for and one on a link are not
    prevented."""
    page = column
    show(page, "Plain text.", kind="info", timeout=0)
    show(page, "A link.", kind="info", timeout=0, links=[{"label": "Here", "href": "https://example.org/"}])
    settle(page)
    send = """([sel, type]) => {
      const el = document.querySelector(sel);
      const ev = new PointerEvent("contextmenu", { pointerType: type, bubbles: true, cancelable: true });
      el.dispatchEvent(ev);
      return ev.defaultPrevented;
    }"""
    text = "#toasts .toast-card:not(.leaving) .toast-text"
    assert page.evaluate(send, [text, "touch"]) is True, "touch: prevented"
    assert page.evaluate(send, [text, "pen"]) is True, "pen: prevented"
    assert page.evaluate(send, [text, "mouse"]) is False, "mouse: a menu"
    assert page.evaluate(send, [text, ""]) is False, "the keyboard's: a menu"
    assert page.evaluate(send, ["#toasts .toast-card:not(.leaving) a", "touch"]) is False, "a link keeps its browser menu"


def test_back_to_top_stands_above_the_column(page):
    """The page's back to top (↑ at the bottom right) stands above the column
    of messages, not behind it, and comes down again once the messages are
    gone."""
    long_page(page, "rooms")
    scrolled_to(page, page.evaluate("window.innerHeight") + 40)
    top = page.locator("#to-top")
    assert wait_until(page, "!document.getElementById('to-top').classList.contains('hidden')", 3), "the arrow shows a screen down"
    bare = top.bounding_box()
    stay(page, "Over the arrow.", "warning")
    stay(page, "And another.", "error")
    assert wait_until(page, CALM, 5), "the column stands"
    assert wait_until(page, "getComputedStyle(document.getElementById('to-top')).bottom !== '16px'", 3), "the arrow moves up"
    assert animations_done(page, "#to-top"), "and has come to its place (its move takes 0.35 s)"
    column = page.evaluate("Math.min(...[...document.querySelectorAll('#toasts .toast-cell')].map((c) => c.getBoundingClientRect().top))")
    now = top.bounding_box()
    assert now["y"] + now["height"] <= column + 1, f"the arrow above the column: {now} against {column}"
    assert now["y"] < bare["y"], "higher than it was"
    page.evaluate("MassimoParts.toast.clear(true)")
    assert wait_until(page, "getComputedStyle(document.getElementById('to-top')).bottom === '16px'", 5), "down again with the last message gone"


def test_the_setting_shown_in_full_keeps_the_limit_of_the_previews(page):
    """My settings has "Shown in full", 25, 40 or 60 % of the page's height
    for the previews, 40 % by default; it is kept in this browser alone and
    takes effect at once."""
    show_view(page, "prefs")
    select = page.locator("#toast-shown-select")
    assert select.input_value() == "40", "40 % by default"
    assert select.locator("option").evaluate_all("(o) => o.map((x) => x.value)") == ["25", "40", "60"]
    assert select.locator("option[value='25']").inner_text() == page_text(page, "settings.toastShownPct", pct=25), "named in the page's language"
    select.select_option("25")
    assert page.evaluate("[state.settings.toastShown, localStorage.getItem('massimo.toastShown')]") == [25, "25"]
    for i in range(8):
        show(page, prose(f"Preview {i}.", 60), kind="info", timeout=0)
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 5)
    assert wait_until(page, CALM, 5), "the column stands"
    small = toast_look(page)
    height = page.evaluate("innerHeight")
    assert small["counts"]["preview"] == 1, f"25 %: one preview, which is let to stand over the limit: {small['counts']}"
    page.evaluate("MassimoParts.toast.clear(true)")
    select.select_option("60")
    assert page.evaluate("[state.settings.toastShown, localStorage.getItem('massimo.toastShown')]") == [60, "60"]
    for i in range(8):
        show(page, prose(f"Preview {i}.", 60), kind="info", timeout=0)
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 5)
    assert wait_until(page, CALM, 5), "the column stands"
    big = toast_look(page)
    assert big["counts"]["preview"] >= 3 and big["extent"] <= height * 0.6 + 1, f"more previews with 60 %, within it: {big['counts']}, {big['extent']} of {height}"
    page.evaluate("MassimoParts.toast.clear(true)")
    select.select_option("40")
    assert page.evaluate("[state.settings.toastShown, localStorage.getItem('massimo.toastShown')]") == [40, None], "the default is not stored"


# --- over the boxes --------------------------------------------------------------------------


CARD_STYLES = """() => {
  const props = ['marginTop', 'marginRight', 'marginBottom', 'marginLeft', 'paddingTop', 'paddingRight', 'paddingBottom', 'paddingLeft', 'fontSize', 'lineHeight',
    'fontWeight', 'display', 'columnGap', 'rowGap', 'color', 'borderLeftWidth', 'borderRadius'];
  const out = {};
  for (const sel of ['.toast-card', '.toast-in', '.toast-body', '.toast-when', '.toast-message', '.toast-title', '.toast-text', '.toast-foot', '.toast-does', '.toast-action',
    '.toast-link', '.toast-close', '.toast-bar', '.toast-chip', '.toast-one']) {
    const el = document.querySelector('#toasts .toast-cell:not(.leaving) ' + sel);
    out[sel] = el ? Object.fromEntries(props.map((p) => [p, getComputedStyle(el)[p]])) : null;
  }
  return out;
}"""

QUESTION_WITH_LINK = """() => { showToast('A card that looks as it looks.', { title: 'Title', timeout: 0, buttons: [{ label: 'Do it', run: () => {} }],
  links: [{ label: 'Here', href: 'https://example.org/' }] }); }"""


def test_a_dialogs_own_rules_for_its_paragraphs_do_not_reach_a_card(column):
    """The rules of a dialog for its paragraphs and labels (Restore a backup's,
    the forms dialog's) are for the dialog's own text: a card in it has the
    margins, the sizes and the colours it has on the page. Tried by the dialogs'
    classes on the page's body, which makes their rules reach the column."""
    page = column
    page.evaluate(QUESTION_WITH_LINK)
    page.evaluate("showToast('Another.', { kind: 'info', timeout: 0 })")
    settle(page)
    plain = page.evaluate(CARD_STYLES)
    assert all(v is not None for v in plain.values()), f"the card has every part: {plain}"
    assert {sel: v["marginTop"] for sel, v in plain.items() if sel == ".toast-when"} == {".toast-when": "0px"}, "the time has no margin"
    for name in ("forms-dialog", "sb-restore-dialog"):
        page.evaluate("(c) => document.body.classList.add(c)", name)
        try:
            assert page.evaluate(CARD_STYLES) == plain, f"with the rules of .{name} reaching it, the card looks as it does on the page"
        finally:
            page.evaluate("(c) => document.body.classList.remove(c)", name)
    page.evaluate("MassimoParts.toast.clear(true)")
    settle(page)


def raised_and_closed(page, text):
    """A message raised that stays, closed by its × as a user presses it:
    the × is reached (Playwright clicks where it can hit it, so that a box
    over it fails the click) and the message goes."""
    stay(page, text, "info")
    got = page.locator(TOAST).filter(has_text=text)
    got.wait_for()
    assert toast_unguarded(page), "the card is no longer guarded"
    got.locator(".toast-close").click(timeout=scaled_ms(8))
    assert wait_until(page, f"!MassimoParts.toast.inspect().cards.some((c) => c.text.startsWith({text!r}))", 5), f"{text!r} closed by its ×"


def test_a_message_stands_over_the_password_box_and_closes_by_its_x(page):
    """With the password box open (which makes the page behind it inert) a
    message raised stands above it and is closed by its ×; one left there
    is still there when the box closes."""
    page.evaluate("() => { MassimoParts.askPassword({ user: 'owner', way: 'password' }); }")
    assert wait_until(page, ASK_OPEN, 5), "the password box is open"
    raised_and_closed(page, "Over the password box.")
    stay(page, "Left behind.", "info")
    page.keyboard.press("Escape")
    assert wait_until(page, "!" + ASK_OPEN, 5), "the box closes"
    assert card(page, "Left behind.").count() == 1, "a message left there is still there"
    assert page.locator("#toasts").evaluate("(e) => e.closest('#page-root') === null"), "the column is not in the page's root"


def test_a_message_stands_over_restore_a_backup_and_closes_by_its_x(page, case):
    """Restore a backup is a modal dialog in the browser's top layer, which
    makes everything outside it inert: the column stands inside it while it
    is open, a message is closed by its ×, and the column goes back to the
    page when the dialog closes, a message left in it still there."""
    backups_cleaned()
    try:
        made = api_call("POST", BACKUP_KEYS_API, {"label": "over", "make": "classic"})
        api_call("POST", f"{BACKUP_KEYS_API}/{made['key']['uuid']}/confirm", {"last_six": made["identity"][-6:]})
        api_call("POST", BACKUP_TARGETS_API, {"name": "Here", "kind": "local", "config": {"path": data_path(f"toast-over-{case.width}-{case.lang}")},
                                              "retention": {"last": 50}})
        uuid = api_call("POST", BACKUPS_API, {})["backup"]["uuid"]
        show_view(page, "maint")
        page.evaluate(QUESTION_WITH_LINK)
        assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 5)
        on_page = page.evaluate(CARD_STYLES)
        page.locator(BACKUPS_CARD).scroll_into_view_if_needed()
        fold = page.locator(f".sb-backup[data-uuid='{uuid}']")
        fold.wait_for(timeout=scaled_ms(10))
        if fold.get_attribute("open") is None:
            fold.locator(":scope > summary").click()
        fold.locator(":scope > summary .sb-backup-menu-sum").click()
        fold.locator(".sb-restore").click()
        dialog = page.locator("dialog.sb-restore-dialog")
        dialog.wait_for(state="visible")
        assert wait_until(page, "document.querySelector('#toasts').parentNode.matches('dialog.sb-restore-dialog')", 5), "the column stands in the dialog"
        assert page.locator("dialog.sb-restore-dialog p").count() > 0, "the dialog has paragraphs, whose margins are its own"
        in_dialog = page.evaluate(CARD_STYLES)
        assert in_dialog[".toast-when"]["marginBottom"] == "0px" and in_dialog[".toast-when"]["marginTop"] == "0px", f"no margin of the dialog's paragraphs on the time: {in_dialog['.toast-when']}"
        assert in_dialog == on_page, "the card looks in the dialog as it does on the page"
        raised_and_closed(page, "Over the restore box.")
        stay(page, "Left in the dialog.", "info")
        page.keyboard.press("Escape")
        assert wait_until(page, "!document.querySelector('dialog.sb-restore-dialog')?.open", 5), "the dialog closes"
        assert wait_until(page, "document.querySelector('#toasts').parentNode === document.body", 5), "the column is back in the page"
        assert card(page, "Left in the dialog.").count() == 1, "a message left there is still there"
    finally:
        backups_cleaned()
    show_view(page, "tiles")


def test_a_message_stands_over_a_box_of_the_apps_page(new_context, case, watch, guard):
    """On the app's own page (the connect page) a box in the top layer, the
    fingerprint sheet, has the column inside it: a message is closed by its
    ×, and one left there is still there when the box closes."""
    host = "https://home.example.net/"
    fingerprint = "SHA256:" + ":".join(["A1"] * 32)
    config = {"servers": [], "answers": {host: {"node": "11111111-1111-4111-8111-111111111111", "fingerprint": fingerprint, "self_signed": True}}}
    page = own_page(new_context, guard, watch, bridge=config)
    page.goto(URL + "ui/connect.html")
    page.locator("#servers").wait_for(state="visible")
    page.locator("#add-address").fill("home.example.net")
    page.locator("#add-form button[type=submit]").click()
    dialog = page.locator("#fp-dialog")
    dialog.wait_for(state="visible")
    assert wait_until(page, "document.querySelector('#toasts').parentNode === document.getElementById('fp-dialog')", 5), "the column stands in the box"
    raised_and_closed(page, "Over the fingerprint sheet.")
    stay(page, "Left in the sheet.", "info")
    page.locator("#fp-cancel").click()
    assert wait_until(page, "!document.getElementById('fp-dialog').open", 5), "the sheet closes"
    assert wait_until(page, "document.querySelector('#toasts').parentNode === document.body", 5), "the column is back in the page"
    assert card(page, "Left in the sheet.").count() == 1, "a message left there is still there"


def test_the_column_steps_aside_for_a_question_box_and_drops_nothing(page):
    """A question box open (here Reboot's) takes the column's place: the
    column is not shown meanwhile, no time runs and no message is dropped; it
    comes back when the question closes."""
    pause_clock(page)
    stay(page, "Kept while asked.", "info")
    show(page, prose("Timed.", 60), kind="success")
    settle(page)
    show_view(page, "cube")
    panel = page.locator("#cube-page .cube-panel[data-serial='KEQ0000100']")
    choose_dots(panel, ".cube-reboot-btn", own=True)
    box = page.locator(".float.confirm-box")
    box.wait_for(state="visible")
    assert wait_until(page, "document.getElementById('toasts').classList.contains('aside')", 3), "the column steps aside"
    assert page.locator("#toasts").evaluate("(e) => getComputedStyle(e).visibility === 'hidden' || getComputedStyle(e).opacity === '0' || e.getClientRects().length === 0"), \
        "not shown"
    before = toast_card(page, "Timed.")["elapsed"]
    page.clock.run_for(8000)
    assert toast_card(page, "Timed.") is not None and toast_card(page, "Timed.")["elapsed"] == before, "no time ran, nothing dropped"
    page.keyboard.press("Escape")
    box.wait_for(state="detached")
    assert wait_until(page, "!document.getElementById('toasts').classList.contains('aside')", 3), "the column is back"
    assert state(page, "Kept while asked.") is not None, "the message stayed"
    show_view(page, "tiles")


def test_the_bar_is_50_px_high_for_touch(new_context, case, watch, guard):
    """On a touch screen the bar under the front card is 50 px high (42 with a
    mouse), its button as large as a finger's."""
    page = own_page(new_context, guard, watch, None, ready="started", has_touch=True, is_mobile=case.width == 390)
    pause_clock(page)
    piled(page, "error", "warning", prefix="T")
    bar = page.locator("#toasts .toast-bar").bounding_box()
    assert 49.5 <= bar["height"] <= 50.5, f"50 px with touch: {bar['height']}"
    one = page.locator("#toasts .toast-one").bounding_box()
    assert one["width"] >= 43.5 and one["height"] >= 43.5, f"a finger's button: {one}"


def test_two_digit_counts_fit_the_bar_in_german_at_390(page, case):
    """Counts of two digits for three kinds fit the bar's one line at every
    width and in German: they come closer, and each number then stands
    under its sign, before a count is cut off."""
    pause_clock(page)
    for kind, n in (("error", 12), ("question", 11), ("warning", 10), ("success", 10), ("info", 10)):
        for i in range(n):
            stay(page, f"{kind} {i}", kind)
    settle(page)
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)
    settle(page)
    counts = page.locator("#toasts .toast-counts")
    assert counts.evaluate("(e) => e.scrollWidth <= e.clientWidth"), "no count is cut off"
    chips = page.locator("#toasts .toast-chip").evaluate_all("(e) => e.map((x) => x.textContent.trim())")
    assert chips == ["12", "11", "10", "10", "10"] or sorted(chips) == sorted(["12", "11", "10", "10", "10"]), f"the five counts: {chips}"


def test_the_ladder_falls_after_a_third_of_the_leaving_cards_way(column):
    """The cards above a preview that leaves fall once it has gone a third
    of its way (D81-A), no later: their wait is that third's time by the
    leaving card's curve, between nothing and the whole move; a test may set
    the fraction (MassimoParts.toast.fractions), and with less motion asked
    for no card waits. The wait is read from the cell's own transition
    delay; CSS transitions do not run under the fake clock, so the move
    itself is not waited for."""
    page = column
    delay = """(text) => {
      const id = MassimoParts.toast.inspect().cards.find((c) => c.text.startsWith(text)).id;
      return parseFloat(getComputedStyle(document.querySelector(`#toasts .toast-cell[data-id='${id}']`)).transitionDelay) * 1000;
    }"""

    def left(fraction, setting="no-preference"):
        motion(page, setting)
        if fraction is not None:
            page.evaluate("(f) => { MassimoParts.toast.fractions.LADDER_FALL_FRACTION = f; }", fraction)
        stay(page, "Front.", "question")
        show(page, prose("Goes.", 30), kind="success")
        stay(page, "Above.", "info")
        settle(page)
        for _ in range(80):
            page.clock.run_for(100)
            if not state(page, "Goes."):
                break
        assert not state(page, "Goes."), "the short preview left"
        got = page.evaluate(delay, "Above.")
        page.evaluate("MassimoParts.toast.clear(true)")
        settle(page)
        return got
    assert page.evaluate("MassimoParts.toast.fractions") == {"LADDER_FALL_FRACTION": 1 / 3, "SWIPE_COMMIT_FRACTION": 1 / 3}, "a third each, by default"
    third = left(None)
    try:
        whole, none = left(1), left(1 / 3, "reduce")
    finally:
        page.evaluate("() => { MassimoParts.toast.fractions.LADDER_FALL_FRACTION = 1 / 3; }")
    assert 0 < third < whole, f"a third of the way is sooner than the whole: {third} against {whole}"
    assert 400 <= whole <= 500, f"the whole way of a leaving card takes its move's time: {whole}"
    assert 100 <= third <= 300, f"a third of it: {third}"
    assert none == 0, f"with less motion nothing waits: {none}"


KINDS = ("error", "warning", "success", "info", "question")

# A card's entry (`el.animate`, 0.3 s) held half way until the test lets it go, as a runner that is slow holds it: every animation the page starts from now on.
HOLD_ENTRY = """() => {
  const real = Element.prototype.animate;
  window.__entries = [];
  Element.prototype.animate = function (...args) {
    const animation = real.apply(this, args);
    animation.pause();
    animation.currentTime = animation.effect.getComputedTiming().duration / 2;
    window.__entries.push(animation);
    return animation;
  };
}"""


def test_a_card_is_read_by_axe_only_once_it_has_come_in(page):
    """axe reads the colour a card has at that moment, so that a card that is
    half way through its entry (a fade of 0.3 s) has the page's colour blended
    into every text of it: its time, `--muted` on the card at 5.4 to 1, reads
    at about 2 to 1. The kit's axe (axe_results) waits for the entry and the
    card's moves to end; here the entry is held half way, as a slow runner holds
    it, until the test lets it go."""
    page.evaluate(HOLD_ENTRY)
    show(page, "Half way in.", kind="info", timeout=0)
    assert wait_until(page, "window.__entries.length > 0", 5), "the card's entry has begun"
    assert page.locator(TOAST).filter(has_text="Half way in.").evaluate("(c) => c.closest('.toast-cell').getAnimations().length > 0"), "and runs"
    assert not toasts_at_rest(page, 1), "a card half way in is not at rest"
    assert not toasts_placed(page, 1), "nor placed: its box is a frame on its way"
    page.evaluate("() => { window.__entries.forEach((a) => a.play()); }")
    assert toasts_at_rest(page), "the entry over and the guard ended, the column is at rest"
    results = axe_results(page, "#toasts")
    assert results.violations_count == 0, f"axe on the card at rest:\n{results.generate_report()}"


@pytest.mark.parametrize("theme", ("light", "dark"))
def test_every_text_of_the_column_has_its_contrast_at_rest(page, theme):
    """Once the column is at rest, every text of it has the contrast axe asks
    for (4.5 to 1), light and dark, at each width of the cases: the card's
    time (the page's gray on the card), title, text, buttons and link, the
    bar's counts and the hide button. It is read at rest only (axe_results):
    a card that is fading in or whose buttons are dimmed for a second has
    colours of its own blended with the page's (UiCleanup, Block 10)."""
    page.evaluate("(t) => { document.documentElement.dataset.theme = t; }", theme)
    page.evaluate(QUESTION_WITH_LINK)
    for kind in KINDS:
        show(page, f"A {kind}.", kind=kind, timeout=0)
    show(page, "A success with a title.", kind="success", title="Saved", timeout=0, links=[{"label": "Here", "href": "https://example.org/"}])
    assert toast_unguarded(page), "no card is guarded"
    page.locator(".toast-hide").click()
    page.mouse.move(0, 0)
    assert toast_unguarded(page), "and none is, after the cards went into the pile"
    assert page.locator("#toasts .toast-bar").is_visible(), "the pile's bar shows its counts"
    results = axe_results(page, "#toasts")
    assert results.violations_count == 0, f"axe on the column, {theme}:\n{results.generate_report()}"
    assert page.locator("#toasts .toast-when").count() > 0, "the card's time was among what axe read"


# --- a random use -------------------------------------------------------------------------


DOM_LOOK = """() => ({
  cells: [...document.querySelectorAll('#toasts .toast-cell:not(.leaving)')].map((c) => ({
    id: Number(c.dataset.id), waiting: c.classList.contains('waiting'), hidden: c.getAttribute('aria-hidden') === 'true', front: c.classList.contains('front'),
    nobar: c.classList.contains('nobar'), drawn: c.querySelectorAll('.toast-card').length })),
  chips: Object.fromEntries([...document.querySelectorAll('#toasts .toast-cell.front .toast-chip')].map((x) => [x.dataset.kind, Number(x.textContent.trim())])),
})"""


def invariants(page):
    """What holds of the column at any look, by the store and by the page's
    own look at it: every message in exactly one cell, which says what the store
    does (waiting, hidden, front, a preview), one front card of a pile, its bar
    from two cards and its counts the kinds of the pile's cards."""
    look = toast_look(page)
    cards, counts = look["cards"], look["counts"]
    states = ["waiting", "preview", "pileHidden", "pileVisible"]
    assert all(c["state"] in states for c in cards), f"each in one state: {cards}"
    assert sum(counts[k] for k in states) == len(cards), f"the counts equal the cards: {counts}, {len(cards)}"
    piled = [c for c in cards if c["state"] in ("pileHidden", "pileVisible")]
    assert counts["pileVisible"] == (1 if piled else 0), f"a pile has one front card: {counts}"
    assert (look["front"] is not None) == bool(piled), f"the store's front: {look['front']}"
    assert len({c["id"] for c in cards}) == len(cards), "no message twice"
    dom = page.evaluate(DOM_LOOK)
    assert sorted(c["id"] for c in dom["cells"]) == sorted(c["id"] for c in cards), f"each message is in one cell: {dom['cells']} {cards}"
    assert all(c["drawn"] == 1 for c in dom["cells"]), "one card in each cell"
    by_id = {c["id"]: c["state"] for c in cards}
    for c in dom["cells"]:
        seen_as = "waiting" if c["waiting"] else "pileHidden" if c["hidden"] else "pileVisible" if c["front"] else "preview"
        assert seen_as == by_id[c["id"]], f"the cell says {seen_as}, the store {by_id[c['id']]}: {c} {cards}"
    assert len([c for c in dom["cells"] if c["front"]]) == (1 if piled else 0), "one front cell for a pile"
    # the bar shows from two cards (a front card that is held takes its room later), and its counts are the kinds of the pile's cards
    assert [c["nobar"] for c in dom["cells"] if c["front"]] == ([not look["bar"]] if piled else []), f"the bar is where the store says: {look['bar']}"
    assert len(piled) >= 2 or not look["bar"] or look["front"] in look["held"], f"no bar under fewer than two cards, but under a front card that is held: {len(piled)}"
    assert dom["chips"] == {k: len([c for c in piled if c["kind"] == k]) for k in {c["kind"] for c in piled}}, f"the bar counts the pile's kinds: {dom['chips']} {piled}"
    return look


def test_a_random_use_keeps_the_stores_rules(column, case):
    """Messages raised, closed, held, hidden and sent to the back at random,
    with the clock running on by random steps: at each look every message
    is in exactly one state, the counts equal the cards, and no time is
    counted while a card moves. The random numbers are seeded by the case, so
    that a failure comes again."""
    page = column
    rnd = random.Random(f"{case.width}-{case.lang}")
    kinds = ["error", "question", "warning", "success", "info"]
    for step in range(70):
        op = rnd.choice(["create", "create", "create", "advance", "advance", "close", "hold", "hide", "stash", "point"])
        if op == "create":
            opts = rnd.choice([{}, {}, {"timeout": 0}, {"timeout": 3000}])
            show(page, prose(f"R{step}.", rnd.choice([20, 60, 130, 400])), kind=rnd.choice(kinds), **opts)
        elif op == "advance":
            page.clock.run_for(rnd.choice([100, 300, 1000, 4000, 9000]))
        elif op == "close":
            cards = toast_look(page)["cards"]
            if cards:
                press(page, rnd.choice(cards)["text"][:5], ".toast-close")
        elif op == "hold":
            page.evaluate("() => { if (window.__release) { window.__release(); window.__release = null; } else window.__release = MassimoParts.toast.hold(); }")
        elif op == "hide":
            page.evaluate("() => { const b = document.querySelector('#toasts .toast-hide:not([hidden])'); if (b) b.click(); }")
        elif op == "stash":
            page.evaluate("() => { const b = document.querySelector('#toasts .toast-one'); if (b) b.click(); }")
        else:
            cards = page.locator(TOAST)
            if cards.count() and rnd.random() < 0.5:
                cards.nth(rnd.randrange(cards.count())).hover(force=True)
            else:
                page.mouse.move(0, 0)
        before = invariants(page)
        elapsed = {c["id"]: (c["elapsed"], c["seen"], c["state"]) for c in before["cards"]}
        page.clock.run_for(50)
        after = invariants(page)
        for c in after["cards"]:
            if c["id"] not in elapsed:
                continue
            was = elapsed[c["id"]]
            if before["moving"] and after["moving"]:
                assert (c["elapsed"], c["seen"]) == was[:2], f"step {step} ({op}): time counted while a card moved: {c}"
            if was[2] in ("waiting", "pileHidden") and c["state"] == was[2]:
                assert (c["elapsed"], c["seen"]) == was[:2], f"step {step} ({op}): a card that is {c['state']} counted: {c}"
    page.evaluate("() => { if (window.__release) window.__release(); MassimoParts.toast.clear(true); }")
    for _ in range(100):
        page.clock.run_for(200)
        if not toast_look(page)["cards"]:
            break
    assert not toast_look(page)["cards"], "every message could be cleared"
    assert page.locator(TOAST).count() == 0, "and none is left drawn"
