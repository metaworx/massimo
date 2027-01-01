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
server.

The lines the plain scripts write (AP UiCleanup, Block 5): showResult of
components.js hands its element to the part (MassimoParts.result), which
draws the same line in it: the page's message line, the Cubes' lines under
the list and the Cube's panel, and the line under the devices without a
room; a success has a × and goes by itself, an error a × and stays, and
"cannot load" is a state, with neither."""
import json

import pytest

from helpers import (AUTO_TILE, UNLISTED_DEVICE, answered, choose_dots, close_result, hold, open_fold, own_page, pause_clock, reading_ms, released, safe_route, show_view,
                     sign_off, unhold, unlisted_row, wait_held, wait_until, x_room)

SETPOINT = "**/api/v1/cubes/*/rooms/*/setpoint"
SETTINGS = "**/api/v1/settings"


def a_tile(page):
    """The first tile with Auto to press: its selector, which stays, and its result line's."""
    first = page.locator(AUTO_TILE).first
    first.wait_for()
    sel = '.room[data-id="%s"]' % first.get_attribute("data-id")
    return sel, sel + " > .tile-result"


def stays(page, line):
    """The automatic time of the line's text, in whole ms."""
    return int(reading_ms(page.locator(line + " .result-text").text_content()))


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
        sizes = x_room(page, line)
        assert sizes["width"] >= 24 and sizes["high"] >= 24, f"24 px to press: {sizes}"
        assert sizes["with"] == sizes["without"], f"the × makes the tile no taller: {sizes}"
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
        close_result(page, line)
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
        close_result(page, line, focus=sel + " .mode-auto")
        page.locator(sel + " .step-plus").click()
        page.locator(sel + " .pending-save").click()
        assert wait_held(page, held, n=2), "the stepped setpoint sent"
        released(page, held[1], **taken)
        assert has_class(page, line, "ok"), "the stepped setpoint taken"
        assert wait_until(page, "document.querySelector(%s).classList.contains('hidden')" % json.dumps(sel + " .pending-row"), 5), "Save gone"
        close_result(page, line, focus=sel + " .room-name-btn")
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
        close_result(page, line, focus=sel + " .room-name-btn")
    finally:
        unhold(page, SETPOINT, held)


def test_the_same_words_again_are_said_again(page, case):
    """A new outcome of the words the line still shows puts its text anew
    into the line's status, of which a screen reader is told what is added;
    the page drawn again leaves the text as it is."""
    sel, line = a_tile(page)
    say = "(room) => { MassimoParts.rooms.result(tileAt(state.rooms.find((r) => r.id === room)), 'auto: ok', true); }"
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

    # a user's own tokens are read through the account's own path (accountPath), another's through the users'
    for tokens in ("**/api/v1/users/*/tokens", "**/api/v1/me/profile/tokens"):
        safe_route(page, tokens, lambda route: fail(route) if route.request.method == "GET" else route.fallback())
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
        close_result(page, msg, focus=warn)
        assert drawn(page, msg) and not page.locator(msg + " .result-x").is_visible(), "the empty line in its place, without its ×"
    finally:
        page.unroute(SETTINGS)
        show_view(page, "tiles")


# --- the lines the plain scripts write -------------------------------------

MESSAGE = "#message"
UNLISTED = ".unlisted-msg"
ROOM_DELETE = "**/api/v1/cubes/*/rooms/*"
UNLISTED_DELETE = "**/api/v1/cubes/*/devices/*"
TAKEN = {"status": 200, "content_type": "application/json", "body": "{}"}


def deletes_a_room(page, held, sent):
    """The first room's deletion started as its tile's question does (deleteRoom of rooms.js), held until the test answers
    it and waited for until the page has sent it; the room as {id, name}."""
    room = page.evaluate("() => { const r = state.rooms[0]; return { id: r.id, name: r.name }; }")
    before = len(held)  # counted before the page sends it: the route may hold it as the evaluate returns
    page.evaluate("(id) => { deleteRoom(state.rooms.find((r) => r.id === id)); }", room["id"])
    assert wait_held(page, held, n=before + 1), "the deletion sent"
    return room


def listed(page, line):
    """Whether the plain page counts the element among the failures it can take back (failedLines of components.js)."""
    return page.evaluate("(sel) => failedLines.has(document.querySelector(sel))", line)


@pytest.mark.clock
def test_a_deleted_rooms_line_goes_by_itself(page, case):
    """A room deleted says so on the page's message line, green, with a ×,
    24 px to press, and the line goes after the time reading its text
    takes: not before, not later."""
    held, sent = [], []
    hold(page, ROOM_DELETE, "DELETE", held, sent)
    try:
        pause_clock(page)
        room = deletes_a_room(page, held, sent)
        released(page, held[0], **TAKEN)
        assert has_class(page, MESSAGE, "ok"), "deleted, in green"
        want = page.evaluate("([n]) => t('room.deleted', { name: n })", [room["name"]])
        assert page.locator(MESSAGE).inner_text() == want, f"the room named: {page.locator(MESSAGE).inner_text()!r}"
        close = page.locator(MESSAGE + " .result-x")
        assert close.is_visible() and close.get_attribute("aria-label") == page.evaluate("t('action.close')"), "a × named Close"
        box = close.bounding_box()
        assert box["width"] >= 24 and box["height"] >= 24, f"24 px to press: {box}"
        assert not listed(page, MESSAGE), "a success is no failure to take back"
        page.clock.run_for(stays(page, MESSAGE) - 200)
        assert drawn(page, MESSAGE), f"still there just under {stays(page, MESSAGE)} ms on"
        page.clock.run_for(400)
        assert gone(page, MESSAGE), f"gone {stays(page, MESSAGE)} ms on"
    finally:
        page.clock.resume()
        unhold(page, ROOM_DELETE, held)


@pytest.mark.clock
def test_a_failed_deletion_stays_and_closes(page, case, watch):
    """A room whose deletion is refused says so, red, with a ×, and stays
    past the longest automatic time; its × closes it and takes it off the
    failures the page can take back; the same refusal again is a new line."""
    watch.expected.append(("/rooms/%s" % page.evaluate("state.rooms[0].id"), 503))
    refusal = {"status": 503, "content_type": "application/json", "body": json.dumps({"error": "the Cube is away"})}
    held, sent = [], []
    hold(page, ROOM_DELETE, "DELETE", held, sent)
    try:
        pause_clock(page)
        room = deletes_a_room(page, held, sent)
        released(page, held[0], **refusal)
        assert has_class(page, MESSAGE, "bad"), "the refusal, in red"
        said = page.locator(MESSAGE).inner_text()
        start = page.evaluate("([n]) => t('room.deleteFailed', { name: n, error: '' })", [room["name"]])
        assert said.startswith(start) and "the Cube is away" in said, f"the room and the reason: {said!r}"
        assert page.locator(MESSAGE + " .result-x").is_visible(), "with a ×"
        assert listed(page, MESSAGE), "a failure the page can take back"
        page.clock.run_for(31000)
        assert drawn(page, MESSAGE) and page.locator(MESSAGE).inner_text() == said, "an error stays"
        page.locator(MESSAGE + " .result-x").click()
        assert gone(page, MESSAGE), "closed by its ×"
        assert not listed(page, MESSAGE), "a closed line leaves the failures"
        deletes_a_room(page, held, sent)
        released(page, held[1], **refusal)
        assert wait_until(page, "!document.querySelector(%s).classList.contains('hidden')" % json.dumps(MESSAGE), 5), "the same refusal, a new line"
        assert page.locator(MESSAGE).inner_text() == said, "of the same words"
    finally:
        page.clock.resume()
        unhold(page, ROOM_DELETE, held)


@pytest.mark.clock
def test_cannot_load_has_no_close_and_a_read_that_works_takes_it_back(page, case, watch):
    """A read that fails says so on the message line, red: a state, without
    a × and without an end. A read that works takes it back; an error with
    a × stays through it, and goes by its ×."""
    watch.expected.append(("/api/v1/cubes", 503))
    held, sent = [], []
    pause_clock(page)  # the page's own poll sends no read of the Cubes beside the test's
    hold(page, "**/api/v1/cubes", "GET", held, sent)
    try:
        page.evaluate("() => { refresh(); }")
        assert wait_held(page, held), "the read of the Cubes sent"
        released(page, held[0], status=503, content_type="application/json", body='{"error": "the server is away"}')
        assert has_class(page, MESSAGE, "bad"), "the failed read, in red"
        start = page.evaluate("t('msg.cannotLoad', { error: '' })").strip()
        said = page.locator(MESSAGE).inner_text()
        assert said.startswith(start), f"cannot load: {said!r}"
        assert page.locator(MESSAGE + " .result-x").count() == 0 and not page.evaluate(
            "document.querySelector(%s).classList.contains('result-closable')" % json.dumps(MESSAGE)), "a state has no ×"
        page.clock.run_for(31000)
        assert drawn(page, MESSAGE) and page.locator(MESSAGE).inner_text() == said, "and no end"
    finally:
        page.clock.resume()
        unhold(page, "**/api/v1/cubes", held)
    page.evaluate("async () => { await refresh(); }")
    assert gone(page, MESSAGE), "a read that works takes it back"
    page.evaluate("() => { showMessage('Marking failed: disk full', false); }")
    assert has_class(page, MESSAGE, "bad") and page.locator(MESSAGE + " .result-x").is_visible(), "an error, with its ×"
    page.evaluate("async () => { await refresh(); }")
    assert drawn(page, MESSAGE), "a read that works leaves an error: it stays until closed"
    page.locator(MESSAGE + " .result-x").click()
    assert gone(page, MESSAGE), "closed by its ×"


def test_the_not_sent_lines_alone_are_taken_back(page, case):
    """What the page told a user who is gone (forgetNotSent of app.js):
    the lines that say a write was not sent, on the message line and the
    Cubes' line, go; another error stays; a line closed before is not
    taken back twice."""
    other = "#cubes-msg"
    page.evaluate("""() => {
      showResult($('message'), notSentText(), false);
      showResult($('cubes-msg'), 'Another failure', false);
    }""")
    assert has_class(page, MESSAGE, "bad") and has_class(page, other, "bad"), "both said"
    assert listed(page, MESSAGE) and listed(page, other), "both failures the page can take back"
    page.evaluate("() => { forgetNotSent(); }")
    assert gone(page, MESSAGE), "the not-sent line taken back"
    assert not listed(page, MESSAGE), "and off the list"
    assert drawn(page, other) and page.locator(other).inner_text() == "Another failure", "the other error stays"
    page.evaluate("() => { showMessage(notSentText(), false); }")
    assert has_class(page, MESSAGE, "bad"), "said again"
    page.locator(MESSAGE + " .result-x").click()
    assert gone(page, MESSAGE) and not listed(page, MESSAGE), "closed, it leaves the list"
    page.evaluate("() => { forgetNotSent(); }")
    assert drawn(page, other), "taken back once: the other still stands"


@pytest.mark.clock
def test_the_devices_without_a_rooms_line_has_a_close_and_goes_by_itself(page, case):
    """The line under the devices without a room: a device removed says so,
    green, with a × and the automatic time."""
    row = unlisted_row(page)
    held, sent = [], []
    hold(page, UNLISTED_DELETE, "DELETE", held, sent, fallback=True)  # the row's detail read goes on to its stub (unlisted_row)
    try:
        pause_clock(page)
        choose_dots(row, ".remove-device")
        row.locator(".confirm-yes").click()
        assert wait_held(page, held), "the removal sent"
        released(page, held[0], **TAKEN)
        assert has_class(page, UNLISTED, "ok"), "removed, in green"
        assert page.locator(UNLISTED + " .result-x").is_visible(), "with a ×"
        page.clock.run_for(stays(page, UNLISTED) - 200)
        assert drawn(page, UNLISTED), "just under its time"
        page.clock.run_for(400)
        assert gone(page, UNLISTED), "gone after it"
    finally:
        page.clock.resume()
        unhold(page, UNLISTED_DELETE, held)


@pytest.mark.clock
def test_a_refused_removal_under_the_devices_without_a_room_stays(page, case, watch):
    """A removal the Cube refuses is said under the devices without a room,
    red, with a ×, and stays; its × closes it."""
    row = unlisted_row(page)
    watch.expected.append(("/devices/%s" % UNLISTED_DEVICE["serial"], 503))
    held, sent = [], []
    hold(page, UNLISTED_DELETE, "DELETE", held, sent, fallback=True)  # the row's detail read goes on to its stub (unlisted_row)
    try:
        pause_clock(page)
        choose_dots(row, ".remove-device")
        row.locator(".confirm-yes").click()
        assert wait_held(page, held), "the removal sent"
        released(page, held[0], status=503, content_type="application/json", body='{"error": "the Cube is away"}')
        assert has_class(page, UNLISTED, "bad"), "refused, in red"
        said = page.locator(UNLISTED).inner_text()
        assert page.locator(UNLISTED + " .result-x").is_visible(), "with a ×"
        page.clock.run_for(31000)
        assert drawn(page, UNLISTED) and page.locator(UNLISTED).inner_text() == said, "an error stays"
        page.locator(UNLISTED + " .result-x").click()
        assert gone(page, UNLISTED), "closed by its ×"
    finally:
        page.clock.resume()
        unhold(page, UNLISTED_DELETE, held)


# --- what the lines of the plain scripts leave --------------------------------

LEFT = {
    "sign-out": (("#message", False), ("#cubes-msg", True), ("#cube-page-msg", False), (".unlisted-msg", True)),
    "expired": (("#message", True), ("#cubes-msg", False), ("#cube-page-msg", True), (".unlisted-msg", False)),
}


def says(page, line):
    """What the line shows, its text alone (its × has none)."""
    return page.evaluate("(s) => document.querySelector(s).textContent", line)


@pytest.mark.parametrize("way", ["sign-out", "expired"])
def test_the_next_user_sees_none_of_the_lines_of_the_one_before(new_context, case, watch, guard, way):
    """What the lines of the page's own scripts said, an error and a success
    on the message line and the Cubes' lines, is of the user who is gone: a
    sign-out and a session ended that another user's sign-in follows take
    them all back, so that the next user sees none, and no success's time,
    which runs only while its line is seen, is left for the next user to
    watch run out. Fails on the page before: it took back the lines saying
    a write was not sent alone."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    lines = LEFT[way]
    page.evaluate("(lines) => { for (const [sel, ok] of lines) showResult(document.querySelector(sel), 'Room Kitchen: said before', ok); }",
                  [list(one) for one in lines])
    for sel, ok in lines:
        assert drawn(page, sel) and says(page, sel) == "Room Kitchen: said before", f"{sel} says it"
        assert has_class(page, sel, "ok" if ok else "bad"), f"{sel} in {'green' if ok else 'red'}"
    sign_off(page, way)
    for sel, _ in lines:
        assert gone(page, sel), f"{sel} taken back with the user who left"
        assert says(page, sel) == "", f"{sel} says nothing of it"
    assert not page.evaluate("(lines) => lines.some((s) => shownLines.has(document.querySelector(s)))", [sel for sel, _ in lines]), \
        "the page lists none of them as shown"


def test_a_cube_chosen_takes_the_message_line_back_a_read_does_not(page, case):
    """What the message line says is about the Cube it was about: choosing
    a Cube on Cube settings or in the log (chooseCube) takes it back; a
    read that works, which a reconnect of the stream and a resync make
    (refresh), leaves an error that is still there until its × takes it
    away, and so does a Cube only looked at (seeCube: a card opened)."""
    page.evaluate("() => { showMessage('Marking failed: disk full', false); }")
    assert drawn(page, MESSAGE), "an error said"
    page.evaluate("async () => { await refresh(); }")
    assert drawn(page, MESSAGE) and says(page, MESSAGE) == "Marking failed: disk full", "a read that works leaves it"
    page.evaluate("() => { seeCube('KEQ0000999'); }")
    assert drawn(page, MESSAGE), "a Cube looked at leaves it"
    page.evaluate("() => { seeCube('KEQ0000100'); chooseCube('KEQ0000999'); }")
    assert gone(page, MESSAGE), "a Cube chosen takes it back"
    assert not listed(page, MESSAGE), "and the page lists it no more"
    answered(page)


def test_a_line_in_no_card_gives_the_focus_to_its_control_else_to_the_first_heading(page, case):
    """The message line sits in no card: × gives the focus to the control
    that caused the line where that is on the page and drawn, else to the
    page's first heading shown, and never lets it fall to the page's body
    with the × that goes."""
    page.evaluate("""() => {
      for (const [id, hide] of [["cause-shown", false], ["cause-hidden", true]]) {
        const b = document.createElement("button");
        b.id = id;
        b.type = "button";
        b.textContent = id;
        if (hide) b.style.display = "none";
        document.querySelector("main").append(b);
      }
    }""")
    for cause, want in (("cause-shown", "#cause-shown"), ("cause-hidden", "main :is(h1, h2, h3):not(.visually-hidden)")):
        page.evaluate("(id) => { showResult(document.getElementById('message'), 'Not done: ' + id, false, false, document.getElementById(id)); }", cause)
        page.locator(MESSAGE + " .result-x").click()
        assert gone(page, MESSAGE), f"closed ({cause})"
        assert wait_until(page, "document.activeElement && document.activeElement.matches(%s)" % json.dumps(want), 5), \
            f"the focus on {want} after the line of {cause}: {page.evaluate('document.activeElement && document.activeElement.outerHTML.slice(0, 80)')}"
        assert page.evaluate("document.activeElement !== document.body"), "not on the body"
