# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The line that says how something went, one component for every place
(shared/result.tsx, AP UiCleanup v1.0, D68-E), on a room tile, under
SET's field and on a settings row: a success goes by itself after the time
reading it takes (helpers.reading_ms; D68-J), an error stays, each has a ×, a state or a field's hint neither; the time
runs only while the line can be seen, and the pointer and the focus hold
it; a closed line stays closed when the page draws again, a new outcome
of the same words is a new line, said again, and × gives the focus back
to the control that caused the line where that is in its card, else to
the card's title. The writes are stubbed: nothing is changed on the
server."""
import json

import pytest

from helpers import AUTO_TILE, has_focus, hold, open_fold, pause_clock, reading_ms, released, safe_route, show_view, unhold, wait_held, wait_until

SETPOINT = "**/api/v1/cubes/*/rooms/*/setpoint"
SETTINGS = "**/api/v1/settings"


def a_tile(page):
    """The first tile with Auto to press: its selector, which stays, and its result line's."""
    first = page.locator(AUTO_TILE).first
    first.wait_for()
    sel = '.room[data-id="%s"]' % first.get_attribute("data-id")
    return sel, sel + " > .tile-result"


def stays(page, line):
    """The automatic time of the line's text, in ms."""
    return reading_ms(page.locator(line + " .result-text").text_content())


def drawn(page, line):
    """Whether the line is there and shown."""
    return page.evaluate("(s) => { const p = document.querySelector(s); return !!p && !p.classList.contains('hidden'); }", line)


def has_class(page, line, name):
    return wait_until(page, "!!document.querySelector(%s)?.classList.contains(%s)" % (json.dumps(line), json.dumps(name)), 5)


def gone(page, line):
    return wait_until(page, "!!document.querySelector(%s)?.classList.contains('hidden')" % json.dumps(line), 5)


@pytest.mark.clock
def test_a_success_goes_after_its_automatic_time(page, case):
    """Auto pressed: while the answer is out the tile's line says that it
    waits, without a × and without an end; taken, the line is green, has a
    ×, 24 px to press and making the line no taller, is there just under
    its automatic time later and gone once that has passed."""
    sel, line = a_tile(page)
    held, sent = [], []
    hold(page, SETPOINT, "PUT", held, sent)
    try:
        page.locator(sel + " .mode-auto").click()
        assert wait_held(page, held), "Auto sent"
        waiting = page.evaluate("t('result.waiting', {label: t('label.auto')})")
        assert page.locator(line).inner_text() == waiting, f"waiting: {page.locator(line).inner_text()!r}"
        pause_clock(page)
        page.clock.run_for(31000)
        assert drawn(page, line) and page.locator(line).inner_text() == waiting, "waiting stays until the outcome"
        assert page.locator(line + " .result-x").count() == 0, "a state has no ×"
        released(page, held[0], status=200, content_type="application/json", body="{}")
        assert has_class(page, line, "ok"), "taken, in green"
        said = page.locator(line).inner_text()
        assert said != waiting, f"the outcome: {said!r}"
        close = page.locator(line + " .result-x")
        assert close.is_visible() and close.get_attribute("aria-label") == page.evaluate("t('action.close')"), "a × named Close"
        assert close.get_attribute("data-tip") == page.evaluate("t('action.close')") and close.get_attribute("title") is None, "its tooltip the page's, no title"
        sizes = page.evaluate("""(s) => { const p = document.querySelector(s), b = p.querySelector('.result-x');
          const height = () => p.getBoundingClientRect().height;
          const box = b.getBoundingClientRect(), withIt = height();
          b.style.display = 'none'; p.classList.remove('result-closable');
          const without = height();
          b.style.display = ''; p.classList.add('result-closable');
          return {width: box.width, high: box.height, withIt, without}; }""", line)
        assert sizes["width"] >= 24 and sizes["high"] >= 24, f"24 px to press: {sizes}"
        assert sizes["withIt"] == sizes["without"], f"the × makes the tile no taller: {sizes}"
        page.clock.run_for(stays(page, line) - 200)
        assert drawn(page, line), f"still there just under {stays(page, line)} ms on"
        page.clock.run_for(400)
        assert gone(page, line), f"gone {stays(page, line)} ms on"
    finally:
        page.clock.resume()
        unhold(page, SETPOINT, held)


@pytest.mark.clock
def test_an_error_stays_until_closed_and_stays_closed(page, case, watch):
    """A refused write's line is red and stays past the longest automatic
    time; its × closes it, and it stays closed as the rooms are read again
    and the pages change; the same refusal again is a new line."""
    sel, line = a_tile(page)
    rid = sel.split('"')[1]
    watch.expected.append(("/rooms/%s/setpoint" % rid, 503))
    refusal = {"status": 503, "content_type": "application/json", "body": json.dumps({"error": "the Cube is away"})}
    held, sent = [], []
    hold(page, SETPOINT, "PUT", held, sent)
    try:
        page.locator(sel + " .mode-auto").click()
        assert wait_held(page, held), "Auto sent"
        released(page, held[0], **refusal)
        assert has_class(page, line, "bad"), "the refusal, in red"
        said = page.locator(line).inner_text()
        pause_clock(page)
        page.clock.run_for(31000)
        assert drawn(page, line) and page.locator(line).inner_text() == said, "an error stays"
        page.locator(line + " .result-x").click()
        assert gone(page, line), "closed by its ×"
        page.clock.resume()
        page.evaluate("async () => { await loadRooms(); }")
        show_view(page, "maint")
        show_view(page, "tiles")
        assert not drawn(page, line), "closed, it stays closed when the page draws again"
        assert page.locator(line + " .result-x").count() == 1, "its outcome still there, closed"
        page.locator(sel + " .mode-auto").click()
        assert wait_held(page, held, n=2), "Auto sent again"
        released(page, held[1], **refusal)
        assert wait_until(page, "!document.querySelector(%s).classList.contains('hidden')" % json.dumps(line), 5), "a new outcome, a new line"
        assert page.locator(line).inner_text() == said, "of the same words"
    finally:
        page.clock.resume()
        unhold(page, SETPOINT, held)


@pytest.mark.clock
def test_the_pointer_and_the_focus_hold_the_time(page, case):
    """The time stands while the pointer is on the line, and while the
    keyboard focus is on its ×; taken away, it runs on with what was left."""
    sel, line = a_tile(page)
    held, sent = [], []
    hold(page, SETPOINT, "PUT", held, sent)
    try:
        page.locator(sel + " .mode-auto").click()
        assert wait_held(page, held), "Auto sent"
        page.mouse.move(0, 0)
        pause_clock(page)
        released(page, held[0], status=200, content_type="application/json", body="{}")
        assert has_class(page, line, "ok"), "taken"
        said = page.locator(line).inner_text()
        whole = stays(page, line)
        page.clock.run_for(whole // 2)
        page.locator(line).evaluate("(e) => e.scrollIntoView({block: 'center'})")
        box = page.locator(line).bounding_box()
        page.mouse.move(box["x"] + 20, box["y"] + box["height"] / 2)
        page.clock.run_for(31000)
        assert drawn(page, line), "held by the pointer"
        page.mouse.move(0, 0)
        page.clock.run_for(whole // 2 - 1000)
        assert drawn(page, line), "what was left, not the whole time anew"
        page.locator(line + " .result-x").evaluate("(b) => b.focus()")
        page.clock.run_for(31000)
        assert drawn(page, line), "held by the focus"
        page.evaluate("() => document.activeElement.blur()")
        page.clock.run_for(1200)
        assert gone(page, line), "the rest run out"
    finally:
        page.clock.resume()
        unhold(page, SETPOINT, held)


def test_close_gives_the_focus_back(page, case):
    """× gives the focus to the control that caused the line, Auto; where
    that control is gone, as the stepper's Save once it has saved, to the
    title of the tile."""
    sel, line = a_tile(page)
    taken = {"status": 200, "content_type": "application/json", "body": "{}"}
    held, sent = [], []
    hold(page, SETPOINT, "PUT", held, sent)
    try:
        page.locator(sel + " .mode-auto").click()
        assert wait_held(page, held), "Auto sent"
        released(page, held[0], **taken)
        assert has_class(page, line, "ok"), "taken"
        page.locator(line + " .result-x").click()
        assert gone(page, line), "closed"
        assert has_focus(page, sel + " .mode-auto", 5), "the focus back on Auto"
        page.locator(sel + " .step-plus").click()
        page.locator(sel + " .pending-save").click()
        assert wait_held(page, held, n=2), "the stepped setpoint sent"
        released(page, held[1], **taken)
        assert has_class(page, line, "ok"), "the stepped setpoint taken"
        assert wait_until(page, "document.querySelector(%s).classList.contains('hidden')" % json.dumps(sel + " .pending-row"), 5), "Save gone"
        page.locator(line + " .result-x").click()
        assert gone(page, line), "closed"
        assert has_focus(page, sel + " .room-name-btn", 5), "the focus on the tile's title"
    finally:
        unhold(page, SETPOINT, held)


@pytest.mark.clock
def test_the_time_runs_only_while_the_line_is_seen(page, case):
    """A success that comes while its page is not shown keeps its time: its
    page shown, it goes after its automatic time from then; and the window
    in the background holds it too."""
    sel, line = a_tile(page)
    held, sent = [], []
    hold(page, SETPOINT, "PUT", held, sent)
    try:
        page.locator(sel + " .mode-auto").click()
        assert wait_held(page, held), "Auto sent"
        page.evaluate("() => { MassimoParts.pages.showView('maint'); }")
        pause_clock(page)
        released(page, held[0], status=200, content_type="application/json", body="{}")
        assert has_class(page, line, "ok"), "taken while its page is not shown"
        said = page.locator(line).text_content()
        page.clock.run_for(40000)
        page.evaluate("() => { MassimoParts.pages.showView('tiles'); }")
        page.clock.run_for(stays(page, line) - 1000)
        assert drawn(page, line), "its time from when its page is shown"
        page.evaluate("() => { Object.defineProperty(document, 'visibilityState', {configurable: true, get: () => 'hidden'}); }")
        page.clock.run_for(40000)
        assert drawn(page, line), "held while the window is in the background"
        page.evaluate("() => { delete document.visibilityState; }")
        page.clock.run_for(2000)
        assert gone(page, line), "then the rest run out"
    finally:
        page.clock.resume()
        unhold(page, SETPOINT, held)


@pytest.mark.clock
def test_a_folded_card_holds_the_time(page, case):
    """A setting's "Saved" in a card folded meanwhile is still there when
    the card is opened again, and goes after its time from then."""
    msg = "#limit-window-warn-msg"
    fold = "() => { document.querySelector('%s').closest('.section-card').querySelector('.section-fold').click(); }" % msg
    empty = "document.querySelector(%s).textContent === ''" % json.dumps(msg)
    held, sent = [], []
    hold(page, SETTINGS, "PUT", held, sent)
    try:
        show_view(page, "maint")
        assert wait_until(page, "!document.querySelector('#limit-window-warn').disabled", 5), "the list read"
        page.locator("#limit-window-warn").select_option("180")
        assert wait_held(page, held), "3 min sent"
        pause_clock(page)
        released(page, held[0], status=200, content_type="application/json", body="{}")
        assert has_class(page, msg, "ok"), "saved"
        said = page.locator(msg).text_content()
        page.evaluate(fold)
        assert not page.locator(msg).is_visible(), "the card folded"
        page.clock.run_for(40000)
        page.evaluate(fold)
        page.clock.run_for(stays(page, msg) - 1000)
        assert page.locator(msg).text_content() == said, "its time from when the card is open"
        page.clock.run_for(2000)
        assert wait_until(page, empty, 5), "then it goes"
    finally:
        page.clock.resume()
        unhold(page, SETTINGS, held)
        show_view(page, "tiles")


def test_close_leaves_what_was_used_elsewhere(page, case):
    """× of a line no runner made, after the user went on to another card:
    the focus goes to the title of the line's card, not to the control used
    elsewhere meanwhile."""
    sel, line = a_tile(page)
    other = page.locator(".room:not(%s)" % sel[len(".room"):]).first
    held, sent = [], []
    hold(page, SETPOINT, "PUT", held, sent)
    try:
        page.locator(sel + " .mode-auto").click()
        assert wait_held(page, held), "Auto sent"
        other.locator(".tile-info").click()
        released(page, held[0], status=200, content_type="application/json", body="{}")
        assert has_class(page, line, "ok"), "taken"
        page.locator(line + " .result-x").click()
        assert gone(page, line), "closed"
        assert has_focus(page, sel + " .room-name-btn", 5), "the focus on the title of the line's tile"
    finally:
        unhold(page, SETPOINT, held)


def test_the_same_words_again_are_said_again(page, case):
    """A new outcome of the words the line still shows puts its text anew
    into the line's status, of which a screen reader is told what is added;
    the page drawn again leaves the text as it is."""
    sel, line = a_tile(page)
    say = "(room) => { MassimoParts.rooms.result(room, 'auto: ok', true); }"
    room = int(sel.split('"')[1])
    node = "document.querySelector(%s)?.firstChild" % json.dumps(line + " > .result-text")
    page.evaluate(say, room)
    assert wait_until(page, "!!" + node, 5), "said"
    page.evaluate("() => { window.__said = %s; }" % node)
    page.evaluate("async () => { await loadRooms(); }")
    assert page.evaluate("%s === window.__said" % node), "drawn again, the text stays"
    page.evaluate(say, room)
    assert wait_until(page, "!!%s && %s !== window.__said" % (node, node), 5), "the same words put in anew"
    assert page.locator(line).inner_text() == "auto: ok", "the line reads as before"


@pytest.mark.clock
def test_a_hint_has_no_close(page, case):
    """What is wrong with a temperature typed under SET has no × and no
    time: it stands until the next key."""
    sel, _ = a_tile(page)
    hint = sel + " .set-msg"
    page.locator(sel + " .set-open").click()
    field = page.locator(sel + " .set-field")
    field.fill("99")
    field.press("Enter")
    assert has_class(page, hint, "bad"), "the range said"
    said = page.locator(hint).inner_text()
    try:
        pause_clock(page)
        page.clock.run_for(31000)
        assert drawn(page, hint) and page.locator(hint).inner_text() == said, "a hint stays"
        assert page.locator(hint + " .result-x").count() == 0, "and has no ×"
    finally:
        page.clock.resume()


def test_a_state_a_part_draws_is_the_shared_line_in_its_own_element(page, case, watch):
    """A state or a field's hint that a part draws (AP UiCleanup, Block 7)
    is the shared line with neither × nor time, in the element it stood in:
    a list that could not be read is the list's item, the app link's that it
    could not be read the paragraph with its button beside the text; a fact
    (Maintenance's restart) is neither green nor red, and a line that had no
    class has none; a field's limit is the span in its row, hidden while the
    value is in its range."""
    watch.expected.append(("/tokens", 500))
    watch.expected.append(("/api/v1/app-link", 500))

    def fail(route):
        route.fulfill(status=500, content_type="application/json", body='{"error": "broken"}')

    safe_route(page, "**/api/v1/users/*/tokens", lambda route: fail(route) if route.request.method == "GET" else route.fallback())
    safe_route(page, "**/api/v1/app-link", fail)
    try:
        show_view(page, "profile")
        item = "#profile-tokens .user-tokens > li.bad"
        page.locator(item).wait_for()
        assert page.locator(item + " > .result-text").text_content() == "broken", "a list that could not be read: the list's item with the words"
        assert page.locator(item + " .result-x").count() == 0 and not page.locator(item).evaluate("(e) => e.classList.contains('result-closable')"), \
            "a state has no ×"
        show_view(page, "info")
        open_fold(page, "#app-link-info")
        retry = "#app-link-info p.cubes-msg.bad > #app-link-retry"
        page.locator(retry).wait_for()
        assert page.locator("#app-link-info p.cubes-msg.bad > .result-text").text_content().endswith("broken"), "the app link that could not be read, in a paragraph"
        assert page.locator("#app-link-info .result-x").count() == 0, "with no ×, its button beside the text"
        show_view(page, "maint")
        said = "#restart-text"
        assert wait_until(page, "!!document.querySelector(%s + ' > .result-text')?.textContent" % json.dumps(said), 5), "the restart's words"
        kinds = page.evaluate("(s) => { const p = document.querySelector(s); return [p.tagName, p.classList.contains('ok'), p.classList.contains('bad'), p.classList.contains('hidden')]; }", said)
        assert kinds == ["P", False, False, False], f"a fact is a paragraph, neither green nor red: {kinds}"
        assert wait_until(page, "!!document.getElementById('update-text')", 5), "the version line"
        assert not page.evaluate("document.getElementById('update-text').hasAttribute('class')"), "a line with no class has no class attribute"
        show_view(page, "system")
        field = page.locator("#key-idle-days")
        field.wait_for()
        field.fill("4000")
        field.press("Tab")
        limit = "#key-idle-days-limit"
        assert wait_until(page, "!document.querySelector(%s).classList.contains('hidden')" % json.dumps(limit), 5), "out of its range: the limit shows"
        kinds = page.evaluate("(s) => { const e = document.querySelector(s); return [e.tagName, e.classList.contains('ok'), e.classList.contains('bad'), e.querySelector(':scope > .result-text').getAttribute('role')]; }", limit)
        assert kinds == ["SPAN", False, False, "status"], f"the limit is a span in its row, neither green nor red, said as a status: {kinds}"
        field.fill("")
        field.press("Tab")
        assert wait_until(page, "document.querySelector(%s).classList.contains('hidden')" % json.dumps(limit), 5), "in its range again: the limit is hidden"
    finally:
        page.unroute("**/api/v1/users/*/tokens")
        page.unroute("**/api/v1/app-link")
        show_view(page, "tiles")


def test_a_rows_close_gives_the_focus_back_to_its_list(page, case):
    """A setting saved as it is chosen: its line's × empties it, the line
    keeping its place, and gives the focus back to the list."""
    warn = "#limit-window-warn"
    msg = warn + "-msg"
    safe_route(page, SETTINGS, lambda route: route.fulfill(status=200, content_type="application/json", body="{}")
               if route.request.method == "PUT" else route.fallback())
    try:
        show_view(page, "maint")
        assert wait_until(page, "!document.querySelector(%s).disabled" % json.dumps(warn), 5), "the list read"
        page.locator(warn).click()
        page.keyboard.press("Escape")
        page.locator(warn).select_option("180")
        assert has_class(page, msg, "ok"), "saved"
        page.locator(msg + " .result-x").click()
        assert wait_until(page, "document.querySelector(%s).textContent === ''" % json.dumps(msg), 5), "emptied"
        assert drawn(page, msg) and not page.locator(msg + " .result-x").is_visible(), "the empty line in its place, without its ×"
        assert has_focus(page, warn, 5), "the focus back on the list"
    finally:
        page.unroute(SETTINGS)
        show_view(page, "tiles")
