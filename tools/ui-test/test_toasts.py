# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The messages at the page's foot, one model for all (shared/toast.ts,
toaststore.ts, toastcard.tsx; AP UiCleanup, Block 4): five kinds, each with
its token's colour at its edge, an error and a question staying until
closed and the others going once they are read, at the speed My settings
chooses; messages one above the other, each with its own time, which
stands while the pointer or the focus is on a card; buttons, links and the
tags of a translated text; a "Cube offline" until its Cube is back or gone;
a notification naming a Cube the page does not show. What the column does
with several (the previews, the pile, the plan of times, the limit) is
test_toast_column.py's; the times here are the time a card has counted
(toast_counted), which a move and a guard take nothing from. The connect page's "does not answer", taken back by
cancel(), is test_connect.py's; a sign-out taking away the owner's message
is test_first_owner.py's too."""
import pytest

from helpers import (TOAST, answer_invented_cube, clipboard_holds, grant_clipboard, has_focus, pause_clock, safe_route, show_toast as show, show_view, sign_out, slide_choice, toast_calm, toast_card, toast_look,
                     toast_cards as card, toast_counted, toast_gone, toasts_placed, wait_toast, wait_until)

# The kinds, with the token of each one's colour at its card's edge.
EDGES = {"error": "--bad", "question": "--accent", "warning": "--warn-mark", "success": "--ok", "info": "--muted"}
# A notification of each kind, and of each event of a second factor, with
# the kind of its message (notify.js).
NOTIFIED = [
    ("cube_offline", {"minutes": 10}, "warning"), ("cube_online", {"down_minutes": 12}, "success"), ("window_open", {"minutes": 30}, "warning"),
    ("battery_low", {}, "warning"), ("battery_weak", {}, "warning"), ("frost", {"actual_c": 6, "below_c": 8}, "warning"),
    ("device_stale", {}, "warning"), ("device_error", {"error": True}, "error"), ("server_backup_failed", {}, "error"), ("paired", {}, "success"),
    ("cube_found", {"address": "192.0.2.20"}, "info"), ("update", {"version": "9.9.9"}, "info"), ("second_factor", {"event": "on"}, "success"),
    ("second_factor", {"event": "renewed"}, "success"), ("second_factor", {"event": "code"}, "info"), ("second_factor", {"event": "off"}, "warning"),
    ("unheard_of", {}, "info"),
]
# A translated text with each tag, a placeholder beside them, and what is no tag.
TAGGED = "Press <b>Save</b> for <i>{name}</i>:<br><code>{name} 42</code> <key> <u>as written</u>"
NAME = "<b>Casa</b>"  # a name that looks like a tag
GIVEN_MS = 5000  # a time a caller gives


def notify(page, kind, at, cube="KEQ0000001", device="0a0101", part=None, **values):
    """A notification as the page takes one from its stream: part the keyed
    part of its Cube on an apartment's stream, where the notification names none."""
    page.evaluate("([n, part]) => notifyToast(n, part)", [{"kind": kind, "cube": cube, "device": device, "time": at, "values": values}, part])


def notice_texts(page):
    """The text of each message at the foot."""
    return sorted(page.locator(TOAST + " .toast-text").all_text_contents())


def notice_body(page, kind, **values):
    """What a notification of kind says, of the device 0a0101."""
    return page.evaluate("(n) => notifyText(n, t, fmtNum).body", {"kind": kind, "device": "0a0101", "values": values})


@pytest.mark.clock
def test_a_success_goes_after_the_time_of_its_text(page):
    """At each reading speed a success goes once its title, text and links
    have been read, 8, 12 or 18 characters a second, in proportion, not
    before, never before 2 s nor after 15 s."""
    pause_clock(page)
    for speed, title, text, link, ms in (
            ("medium", "", "a" * 120, "", 10000),
            ("fast", "", "b" * 180, "", 10000),
            ("slow", "", "c" * 80, "", 10000),
            ("medium", "T" * 60, "d" * 60, "", 10000),
            ("medium", "", "e" * 60, "L" * 60, 10000),
            ("medium", "", "Ok.", "", 2000),
            ("fast", "", "f" * 400, "", 15000),
    ):
        page.evaluate("(s) => setSetting('readingSpeed', s)", speed)
        show(page, text, kind="success", title=title, links=[{"label": link, "href": "https://example.org/"}] if link else [])
        what = f"{speed}, {len(title + text + link)} characters"
        counted, whole = toast_counted(page, text)
        assert whole == ms, f"{what}: its time is {ms} ms, not {whole}"
        assert counted is not None and ms - 150 <= counted <= ms, f"{what}: gone once it had counted {ms} ms, not {counted}"


@pytest.mark.clock
def test_an_error_and_a_question_stay_until_closed(page):
    """An error and a question stay past any time, told a screen reader at
    once; a button makes a message a question whatever kind its caller
    names; × closes each."""
    pause_clock(page)
    show(page, "The Cube did not answer.", kind="error")
    page.evaluate("() => { showToast('Rooms were changed.', { kind: 'success', buttons: [{ label: 'Show', run: () => {} }] }); }")
    show(page, "Saved.", kind="success")
    # told at once: each comes into sight with the role alert (the pile's one that lies hidden later comes forward untold, which test_toast_column.py has)
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 5)
    roles = page.locator(TOAST).evaluate_all("(e) => Object.fromEntries(e.map((x) => [x.dataset.kind, x.getAttribute('role')]))")
    assert roles == {"error": "alert", "question": "alert", "success": "status"}, f"told at once, or politely: {roles}"
    page.clock.run_for(120000)
    assert card(page, "Saved.").count() == 0, "a success went"
    assert toast_calm(page)
    # both stay, one at the pile's front, the other behind it: each is closed by its ×, the front one in turn
    seen = set()
    for _ in range(2):
        front = page.locator(".toast-cell.front .toast-card")
        seen.add(front.get_attribute("data-kind"))
        front.locator(".toast-close").click()
        assert toast_calm(page)
    assert seen == {"error", "question"}, f"both stayed until closed: {seen}"
    assert page.locator(TOAST).count() == 0, "closed by their ×"


@pytest.mark.clock
def test_a_callers_time(page):
    """timeout 0 keeps a success, -1 times an error by its length, a number
    is the milliseconds; left out, the kind says."""
    pause_clock(page)
    show(page, "Kept.", kind="success", timeout=0)
    show(page, "g" * 120, kind="error", timeout=-1)
    show(page, "Five seconds.", kind="info", timeout=GIVEN_MS)
    # the error that is timed by its length is the lowest preview and counts first, the info message after it
    counted, whole = toast_counted(page, "g" * 120)
    assert whole == 10000 and counted is not None and 9850 <= counted <= 10000, f"an error with -1 goes once read: {counted}"
    counted, whole = toast_counted(page, "Five seconds.")
    assert whole == GIVEN_MS and counted is not None and GIVEN_MS - 150 <= counted <= GIVEN_MS, f"gone after its milliseconds: {counted}"
    page.clock.run_for(60000)
    assert card(page, "Kept.").count() == 1, "a success with 0 stays"


@pytest.mark.clock
def test_my_settings_keep_messages_and_set_the_reading_speed(page):
    """My settings' two rows: with "Messages stay until closed" a success
    stays, one with a time of -1 too; the reading speed chosen times what
    is shown after it. Both are kept in the browser. Fails on the page
    before: no rows."""
    show_view(page, "prefs")
    stay = page.locator("label.switch:has(#toast-stay-toggle) .slider")
    speed = page.locator("#reading-speed-select")
    stay.click()
    slide_choice(speed, "slow")
    assert page.evaluate("[state.settings.toastStay, state.settings.readingSpeed]") == [True, "slow"]
    assert page.evaluate("[localStorage.getItem('massimo.toastStay'), localStorage.getItem('massimo.readingSpeed')]") == ["1", "slow"]
    pause_clock(page)
    show(page, "Stays as chosen.", kind="success")
    show(page, "Stays all the same.", kind="success", timeout=-1)
    page.clock.run_for(120000)
    assert card(page, "Stays as chosen.").count() == 1 and card(page, "Stays all the same.").count() == 1, "both stay"
    stay.click()
    page.mouse.move(0, 0)  # off where the card comes up: the pointer on a card holds its time
    show(page, "h" * 80, kind="success")
    page.clock.run_for(9700)
    assert card(page, "h" * 80).count() == 1, "read slowly, 10 s"
    page.clock.run_for(600)
    assert card(page, "h" * 80).count() == 0
    slide_choice(speed, "medium")
    assert page.evaluate("[localStorage.getItem('massimo.toastStay'), localStorage.getItem('massimo.readingSpeed')]") == [None, None]


@pytest.mark.clock
def test_two_messages_stand_one_above_the_other_each_with_its_own_time(page):
    """A second message stands above the first, which it leaves in place;
    each goes at its own time (the first, the pile's lone card, counts first,
    the second waits for it: the plan of times, test_toast_column.py)."""
    pause_clock(page)
    show(page, "Older.", kind="success")
    show(page, "n" * 120, kind="success")
    assert toasts_placed(page), "both are placed: the newer's fade in is over"
    older, newer = card(page, "Older.").bounding_box(), card(page, "n" * 120).bounding_box()
    assert newer["y"] + newer["height"] <= older["y"], f"the newer above the older: {newer}, {older}"
    counted, whole = toast_counted(page, "Older.")
    assert whole == 2000 and counted is not None and 1850 <= counted <= 2000, f"the first gone at its time: {counted}"
    assert toast_card(page, "n" * 120)["elapsed"] == 0, "the second did not count meanwhile"
    counted, whole = toast_counted(page, "n" * 120)
    assert whole == 10000 and counted is not None and 9850 <= counted <= 10000, f"the second gone at its own time: {counted}"


@pytest.mark.clock
def test_the_pointer_and_the_focus_hold_a_messages_time(page):
    """A card's time stands while the pointer is on it or the focus in it, at
    most 30 s since either last moved, a movement holding it anew, and runs on
    with what was left once one rested so long or is gone (UiCleanup.D115-A)."""
    page.mouse.move(0, 0)
    pause_clock(page)
    for by in ("pointer", "focus"):
        def take(one, step):
            """The pointer put on the card, or the focus in it; step 1 moves it."""
            if by == "pointer":
                assert toasts_placed(page), "the card's fade in is over, where the pointer is put"
                box = one.bounding_box()
                page.mouse.move(box["x"] + 20 + 5 * step, box["y"] + 10)
            else:
                one.locator(".copy-icon" if step else ".toast-close").first.evaluate("(b) => b.focus()")

        def let_go():
            if by == "pointer":
                page.mouse.move(0, 0)
            else:
                page.evaluate("() => document.activeElement.blur()")

        text = f"Rests by the {by}. " + "p" * 100
        show(page, text, kind="success")
        one = card(page, text)
        whole = len(text) * 1000 // 12
        page.clock.run_for(whole // 2)
        take(one, 0)
        page.clock.run_for(29000)
        assert one.count() == 1, f"held by the {by} for 29 s"
        take(one, 1)
        page.clock.run_for(29000)
        assert one.count() == 1, f"the {by} moved: held 30 s anew"
        page.clock.run_for(1000 + whole // 2 - 500)
        assert one.count() == 1, f"the {by} rested 30 s: what was left runs, not less"
        page.clock.run_for(1000)
        assert one.count() == 0, f"the {by} rested 30 s: the card goes, the {by} still on it"
        let_go()

        text = f"Left by the {by}. " + "q" * 100
        show(page, text, kind="success")
        one = card(page, text)
        whole = len(text) * 1000 // 12
        page.clock.run_for(whole // 2)
        take(one, 0)
        page.clock.run_for(10000)
        assert one.count() == 1, f"held by the {by}"
        let_go()
        page.clock.run_for(whole // 2 - 500)
        assert one.count() == 1, f"{by} gone: what was left, not less"
        page.clock.run_for(1000)
        assert one.count() == 0, f"{by} gone: what was left, not the whole time anew"


def test_close_gives_the_focus_on(page):
    """A card gone under a click gives the focus back to where it was; from
    the keyboard, to the × of the card beside it, and after the last to
    where it was before the messages."""
    opener = "#nav-menu summary"
    page.locator(opener).focus()
    show(page, "First.", kind="error")
    show(page, "Second.", kind="error")
    card(page, "Second.").locator(".toast-close").click()  # waits for the card's guard
    assert has_focus(page, opener, 3), "a click: back to where the focus was"
    show(page, "Third.", kind="error")
    x = card(page, "Third.").locator(".toast-close")
    assert wait_until(page, "!document.querySelector('#toasts .toast-card.guarded')", 5), "the new card's guard ends"
    x.focus()
    page.keyboard.press("Shift+Tab")
    page.keyboard.press("Tab")
    assert x.evaluate("(b) => b === document.activeElement && b.matches(':focus-visible')"), "the × reached by the keyboard"
    page.keyboard.press("Enter")
    assert has_focus(page, TOAST + " .toast-close", 3), "from the keyboard: the × of the card beside it"
    page.keyboard.press("Enter")
    assert toast_gone(page)
    assert has_focus(page, opener, 3), "after the last: where the focus was before"


@pytest.mark.clock
def test_a_repeated_key_updates_its_card_and_starts_its_time_anew(page):
    """A message put again under its key takes the card's place, its time
    whole again, and makes no second."""
    pause_clock(page)
    show(page, "i" * 120, kind="success", key="same")
    page.clock.run_for(7000)
    show(page, "j" * 120, kind="success", key="same")
    assert page.locator(TOAST).count() == 1 and card(page, "j" * 120).count() == 1, "one card, updated"
    assert toast_card(page, "j" * 120)["elapsed"] == 0, "its time started anew"
    counted, whole = toast_counted(page, "j" * 120)
    assert whole == 10000 and counted is not None and 9850 <= counted <= 10000, f"gone after its whole time: {counted}"
    assert page.locator(TOAST).count() == 0


@pytest.mark.clock
def test_a_handle_says_why_its_message_went(page):
    """createToast's handle: cancel() takes the message away, replace() is
    not built and says so, done resolves with why it went; toast.clear()
    takes only the messages that have a time."""
    pause_clock(page)
    said = page.evaluate("""() => {
      window.__done = {};
      const note = (name, t) => { t.done.then((why) => { window.__done[name] = why; }); return t; };
      const gone = note("cancelled", showToast("Cancelled.", { timeout: 0 }));
      gone.cancel();
      note("timedOut", showToast("Ok.", { kind: "success" }));
      note("closed", showToast("Closed.", { kind: "error" }));
      note("answered", showToast("Answered.", { buttons: [{ label: "Go", run: () => {} }] }));
      note("cleared", showToast("Cleared.", { kind: "success", timeout: 600000 }));
      const stays = note("stays", showToast("Stays.", { timeout: 0 }));
      try {
        stays.replace("Other.");
      } catch (e) {
        return [gone.state, stays.state, typeof stays.startTime, stays.elapsed];
      }
      return "replaced";
    }""")
    assert said == ["gone", "waiting", "number", 0], f"the handle: {said}"  # a card waits until it is drawn and measured
    assert wait_until(page, f"MassimoParts.toast.inspect().cards.length === 5", 3), "the other five are there"
    counted, _ = toast_counted(page, "Ok.")  # its 2 s counted, once the previews that count before it have gone into the pile
    assert counted is not None, "the success went by itself"
    assert toast_calm(page), "nothing moves or is guarded"
    # a card may lie hidden in the pile: its buttons are pressed by script
    card(page, "Closed.").locator(".toast-close").evaluate("(b) => b.click()")
    assert toast_calm(page), "the card that came into its place is shielded for a moment"
    card(page, "Answered.").locator(".toast-action").evaluate("(b) => b.click()")
    page.evaluate("MassimoParts.toast.clear()")
    assert wait_until(page, "Object.keys(window.__done).length === 5", 3), page.evaluate("window.__done")
    assert page.evaluate("window.__done") == {k: k for k in ("cancelled", "timedOut", "closed", "answered", "cleared")}
    assert page.locator(TOAST).count() == 1 and card(page, "Stays.").count() == 1, "what stays is kept by toast.clear()"


def test_a_new_card_has_its_words_before_it_has_rendered_text(page):
    """A message is added as a card that waits (`waiting`) until it is drawn
    and measured, its cell hidden (`visibility: hidden`): in the first look
    at the card the page draws, its text is in the page and none of it is
    rendered. A read by what is rendered (inner_text, is_visible) of a card
    that a wait took by its text (wait_toast, toast_says) read nothing in
    that moment: `test_profile_failure_in_the_toast` failed so on CI. Here
    the first look is in the page's own task, in which nothing is drawn
    before the page has done its work; the kit's wait takes the words by
    the page's text, and toasts_placed waits until the card is drawn."""
    first = page.evaluate("""async (text) => {
      showToast(text, { kind: 'info', timeout: 0 });
      let cell = null;
      for (let i = 0; i < 100 && !(cell = document.querySelector('#toasts .toast-cell')); i++) await Promise.resolve();
      if (!cell) return null;
      const words = cell.querySelector('.toast-text');
      return { waiting: cell.classList.contains('waiting'), visibility: getComputedStyle(words).visibility, rendered: words.innerText,
        text: words.textContent, state: MassimoParts.toast.inspect().cards[0].state };
    }""", "First look.")
    assert first == {"waiting": True, "visibility": "hidden", "rendered": "", "text": "First look.", "state": "waiting"}, f"the first look at the card: {first}"
    said = wait_toast(page, "First look.")
    assert said.text == "First look." and said.kind == "info", f"the words of the card: {said!r}"
    assert toasts_placed(page), "the card is drawn and placed"
    arrived = card(page, "First look.")
    assert arrived.locator(".toast-text").evaluate("(e) => e.innerText") == "First look." and arrived.is_visible(), "drawn: its rendered text is its words"


def test_a_card_held_back_has_its_words_and_is_drawn_when_it_comes(page):
    """A card that the pointer on a preview holds back stays `waiting`, not
    drawn: wait_toast has its words, what is rendered of it is none and it
    does not show, toasts_placed does not return for it (with arrivals_wait it
    does not wait for it), and once the pointer is off, it returns when the
    card is drawn and the card's rendered text is its words."""
    page.mouse.move(0, 0)  # off the column: no card is held
    show(page, "Front.", kind="info", timeout=0)
    show(page, "Held.", kind="info", timeout=0)
    assert toasts_placed(page), "both are drawn and placed"
    card(page, "Held.").hover()
    assert wait_until(page, "MassimoParts.toast.inspect().hold !== null", 3), "the pointer on a preview holds it"
    show(page, "Arrival.", kind="info", timeout=0)
    said = wait_toast(page, "Arrival.")
    assert (said, said.text, said.heading, said.actions, said.kind) == ("Arrival.", "Arrival.", "", [], "info"), f"the words of the card: {said!r}"
    assert toast_card(page, "Arrival.")["state"] == "waiting", "the arrival waits for the held card"
    arrival = card(page, "Arrival.")
    assert arrival.locator(".toast-text").evaluate("(e) => e.innerText") == "", "what is rendered of it is none, as inner_text reads it"
    assert not arrival.is_visible(), "and it does not show"
    assert toasts_placed(page, arrivals_wait=True), "the others are placed, which is all arrivals_wait waits for"
    assert not toasts_placed(page, 1), "toasts_placed does not return while the arrival is not drawn"
    page.mouse.move(0, 0)
    assert toasts_placed(page), "let go: the arrival is drawn and placed"
    assert arrival.locator(".toast-text").evaluate("(e) => e.innerText") == "Arrival." and arrival.is_visible(), "drawn: its rendered text is its words"


def test_a_message_raised_before_the_parts_is_kept(page):
    """showToast, clearToasts and cancel() before the parts have run are kept,
    in their order, and made once they are there."""
    page.evaluate("""() => {
      const parts = window.MassimoParts, part = parts.toast;
      parts.toast = undefined;
      showToast("Early.", { kind: "error" });
      showToast("Brief.", { kind: "success" });
      clearToasts();
      showToast("Late.", { kind: "error" });
      showToast("Taken back.", { kind: "error" }).cancel();
      parts.toast = part;
      toastsReady();
    }""")
    assert wait_until(page, f"document.querySelectorAll({TOAST!r}).length === 1", 3), "one message"
    assert card(page, "Late.").count() == 1, "the one after the clear alone: the others cleared and cancelled in their turn"


def test_each_kinds_edge_has_its_colour(page):
    """A card's left edge has its kind's token colour, in light and dark."""
    for kind in EDGES:
        show(page, f"A {kind}.", kind=kind, timeout=0)
    seen = {}
    for theme in ("light", "dark"):
        page.evaluate("(t) => { document.documentElement.dataset.theme = t; }", theme)
        for kind, token in EDGES.items():
            got = card(page, f"A {kind}.").evaluate("(e) => getComputedStyle(e).borderLeftColor")
            want = page.evaluate("""(v) => { const p = document.createElement('i'); p.style.color = 'var(' + v + ')';
              document.body.append(p); const c = getComputedStyle(p).color; p.remove(); return c; }""", token)
            assert got == want, f"{theme}, {kind}: the edge {got}, the token {token} {want}"
            seen.setdefault(kind, set()).add(got)
    assert any(len(colours) > 1 for colours in seen.values()), f"the two themes differ: {seen}"


@pytest.mark.clock
def test_a_notification_takes_the_kind_of_what_it_reports(page):
    """A notification's message is of the kind of what it reports, each
    under its title."""
    pause_clock(page)  # no poll: a read of the Cubes takes a "Cube offline" of these, of no Cube the server serves, away
    for i, (kind, values, want) in enumerate(NOTIFIED):
        notify(page, kind, f"2026-01-01T10:00:{i:02d}Z", cube=f"KEQ00000{i:02d}", **values)
        assert wait_until(page, f"document.querySelectorAll({TOAST!r}).length === {i + 1}", 3), f"{kind}: a message"
        got = page.locator(TOAST).last.get_attribute("data-kind")
        assert got == want, f"{kind} {values}: {got}, not {want}"


@pytest.mark.clock
def test_a_newer_notice_takes_its_subjects_card(page):
    """A newer notice of one subject takes its card, whatever its words:
    one card for the updates, the newest version winning; an older one that
    arrives late is dropped, and shows again once the card is closed."""
    pause_clock(page)

    def body(version):
        return notice_body(page, "update", version=version)

    for minute, version in enumerate(("9.9.1", "9.9.2", "9.9.3"), start=1):
        notify(page, "update", f"2026-01-01T10:0{minute}:00Z", version=version)
    assert notice_texts(page) == [body("9.9.3")], "one card, of the newest version"
    notify(page, "update", "2026-01-01T10:00:00Z", version="9.9.0")
    assert notice_texts(page) == [body("9.9.3")], "an older notice does not replace it"
    page.clock.run_for(2000)  # the guard of the card and its shield end
    page.locator(TOAST + " .toast-close").evaluate("(b) => b.click()")
    page.clock.run_for(2000)  # its way out
    assert toast_gone(page)
    notify(page, "update", "2026-01-01T09:00:00Z", version="9.8.0")
    assert notice_texts(page) == [body("9.8.0")], "nothing is remembered of a card gone"


@pytest.mark.clock
def test_a_notices_card_is_its_subjects(page):
    """Each device and security event keeps a card of its own; a newer
    notice of the same device's error, of its batteries, weak then low, of a
    failed backup and of a wrong code takes the card's place."""
    pause_clock(page)

    def count(what):
        assert page.locator(TOAST).count() == what[0], f"{what[1]}: {notice_texts(page)}"
        page.evaluate("clearToasts()")
        assert toast_gone(page)

    notify(page, "device_error", "2026-01-01T10:00:00Z", error=True)
    notify(page, "device_error", "2026-01-01T10:01:00Z", device="0a0102", error=True)
    notify(page, "device_error", "2026-01-01T10:02:00Z", link_error=True)
    assert notice_body(page, "device_error", link_error=True) in notice_texts(page), "the newer error of the device"
    count((2, "one card for each device"))
    notify(page, "battery_weak", "2026-01-01T10:03:00Z")
    notify(page, "battery_low", "2026-01-01T10:04:00Z")
    assert notice_texts(page) == [notice_body(page, "battery_low")]
    count((1, "low takes weak's card"))
    for minute, (target, backup) in enumerate((("one", "b1"), ("two", "b2"), ("two", "b3")), start=5):
        notify(page, "server_backup_failed", f"2026-01-01T10:0{minute}:00Z", step="copy", target=target, backup=backup)
    count((1, "the failed backups share one card"))
    for minute, event in enumerate(("on", "on", "wrong_code", "wrong_code"), start=10):
        notify(page, "second_factor", f"2026-01-01T10:{minute}:00Z", event=event)
    count((3, "each event its own card, the wrong codes one"))


def toast_calm_real(page):
    """No card is on its way out, nor guarded, on the page's own clock."""
    return wait_until(page, "!document.querySelector('#toasts .toast-card.leaving, #toasts .toast-card.guarded')", 5)


def another_cube(page, listed):
    """The reads of the Cubes list a second Cube beside the fake's,
    KEQ0000001 named Annex, as listed says at each read: connected, served
    (configured), gone, or the read failing."""
    def cubes(route):
        if listed.get("fails"):
            route.fulfill(status=500, content_type="application/json", body='{"error": "no"}')
            return
        answer = route.fetch()
        both = answer.json()
        if not listed.get("gone"):
            both.append(dict(both[0], serial="KEQ0000001", name="Annex", connected=listed.get("connected", True), configured=listed.get("configured", True)))
        route.fulfill(response=answer, json=both)

    safe_route(page, "**/api/v1/cubes", cubes)
    answer_invented_cube(page, "KEQ0000001")


def read_cubes(page):
    page.evaluate("async () => { await loadCubes().catch(() => {}); }")


@pytest.mark.clock
def test_a_cube_offline_without_a_cube_names_the_heating(page):
    """A "Cube offline" or "Cube back" that names no Cube, a scoped user's
    (AP Apartments v1.5, Block 11, D63-B), says "the heating" in the page's
    language, with no Cube, serial or empty place, and a Cube's own text keeps
    naming its Cube; the six languages have the four texts, none naming a
    Cube, as the JSON tables hold them (the service worker takes the same
    notifyText with its own lookup, which this test does not run)."""
    pause_clock(page)
    for kind, values, key in (("cube_offline", {"minutes": 10}, "notify.cube_offline.scoped"), ("cube_online", {"down_minutes": 12}, "notify.cube_online.scoped")):
        got = page.evaluate("(n) => notifyText(n, t, fmtNum)", {"kind": kind, "device": "", "time": "2026-01-01T10:00:00Z", "values": values})
        assert got["title"] == page.evaluate("(k) => t(k)", key + ".title"), f"{kind}: the title is the heating's"
        assert got["title"] != page.evaluate("(k) => t(k)", key.replace(".scoped", "") + ".title"), f"{kind}: not the Cube's title"
        assert "{" not in got["body"] and "undefined" not in got["body"] and "KEQ" not in got["body"], f"{kind}: a broken text {got}"
        assert not got["body"].startswith(" "), f"{kind}: an empty place at its start {got}"
        named = page.evaluate("(n) => notifyText(n, t, fmtNum)", {"kind": kind, "cube": "KEQ0000001", "time": "2026-01-01T10:00:00Z", "values": values})
        assert "KEQ0000001" in named["body"], f"{kind}: a Cube's own text names its Cube: {named}"
    notify(page, "cube_offline", "2026-01-01T10:00:01Z", cube="", minutes=10)
    wait_toast(page, page.evaluate("t('notify.cube_offline.scoped.title')"), kind="warning")
    for lang in ("en", "de", "fr", "it", "nl", "pl"):
        texts = page.evaluate("(l) => fetch('ui/i18n/' + l + '.json').then((r) => r.json()).then((d) => ['cube_offline', 'cube_online'].flatMap((k) => [d['notify.' + k + '.scoped.title'], d['notify.' + k + '.scoped.body']]))", lang)
        assert all(texts), f"{lang}: the four texts of the heating: {texts}"
        assert all("{cube}" not in x and "{serial}" not in x and "Cube" not in x for x in texts), f"{lang}: a text names the Cube: {texts}"
        assert "{minutes}" in texts[1] and "{down}" in texts[3], f"{lang}: the minutes: {texts}"


@pytest.mark.clock
def test_a_guests_heating_out_of_reach_stays_until_it_is_back(page):
    """A scoped user's "Heating out of reach", from its apartment's stream,
    stays under the Cube's part past any time and goes on the part's "Heating
    back", not on that of another part; the push's copy, which has no part,
    makes none beside it, coming after the stream's or before (the stream's
    then takes the place of the push's, which goes by itself), and its "back"
    takes it away as well, before or after the stream's."""
    pause_clock(page)
    one = lambda: page.locator(TOAST).count()
    notify(page, "cube_offline", "2026-01-01T10:00:00Z", cube="", part="p1", minutes=10)
    wait_toast(page, page.evaluate("t('notify.cube_offline.scoped.title')"), kind="warning")
    notify(page, "cube_offline", "2026-01-01T10:00:00Z", cube="", minutes=10)  # the push's copy after
    assert one() == 1, "the push's copy makes no second message"
    page.clock.run_for(120000)
    assert one() == 1, "it stays while its heating is away"
    notify(page, "cube_online", "2026-01-01T10:05:00Z", cube="", part="p2", down_minutes=5)
    wait_toast(page, page.evaluate("t('notify.cube_online.scoped.title')"), kind="success")
    page.clock.run_for(60000)
    page.clock.run_for(60000)
    assert one() == 1, "another part's back takes nothing away, its own message gone by itself"
    notify(page, "cube_online", "2026-01-01T11:00:00Z", cube="", part="p1", down_minutes=60)
    wait_toast(page, page.evaluate("t('notify.cube_online.scoped.title')"), kind="success")
    assert page.locator(TOAST).count() == 1, "the offline message goes with its part's back"
    page.clock.run_for(60000)
    page.clock.run_for(60000)
    # the push's copy first, then the stream's: one message, which stays
    notify(page, "cube_offline", "2026-01-01T12:00:00Z", cube="", minutes=10)
    assert one() == 1, "the push's copy shows a message"
    notify(page, "cube_offline", "2026-01-01T12:00:00Z", cube="", part="p1", minutes=10)
    page.clock.run_for(120000)
    assert one() == 1, "the stream's copy takes the push's place, once, and it stays"
    # the push's "back" first, then the stream's: it goes with the stream's
    notify(page, "cube_online", "2026-01-01T13:00:00Z", cube="", down_minutes=60)
    notify(page, "cube_online", "2026-01-01T13:00:00Z", cube="", part="p1", down_minutes=60)
    wait_toast(page, page.evaluate("t('notify.cube_online.scoped.title')"), kind="success")
    page.clock.run_for(60000)
    page.clock.run_for(60000)
    assert toast_gone(page), "the offline message went with the part's back, whichever copy came first"


@pytest.mark.clock
def test_a_guests_cards_are_their_subjects(page):
    """A scoped user's notices name no Cube: each Cube out of reach has a card
    of its own by its part, whose newer notice takes its place; the push's
    copies, which have no part, take nobody's, and a device's notice goes by
    the device."""
    pause_clock(page)

    def count(what):
        assert page.locator(TOAST).count() == what[0], f"{what[1]}: {notice_texts(page)}"
        page.evaluate("clearToasts()")
        assert toast_gone(page)

    notify(page, "cube_offline", "2026-01-01T10:00:00Z", cube="", device="", part="p1", minutes=10)
    notify(page, "cube_offline", "2026-01-01T10:01:00Z", cube="", device="", part="p2", minutes=10)
    assert page.locator(TOAST).count() == 2, "a card for each part"
    notify(page, "cube_offline", "2026-01-01T10:02:00Z", cube="", device="", part="p1", minutes=20)
    count((2, "the newer one of a part takes its card"))
    notify(page, "cube_offline", "2026-01-01T10:03:00Z", cube="", device="", minutes=10)
    notify(page, "cube_offline", "2026-01-01T10:04:00Z", cube="", device="", minutes=10)
    count((2, "two pushes, which may be of two Cubes"))
    notify(page, "frost", "2026-01-01T10:05:00Z", cube="", device="0a0101")
    notify(page, "frost", "2026-01-01T10:06:00Z", cube="", device="0a0102")
    notify(page, "frost", "2026-01-01T10:07:00Z", cube="", device="0a0101")
    count((2, "one card for each device"))


@pytest.mark.clock
def test_a_cube_offline_stays_until_its_cube_is_back(page):
    """A "Cube offline" stays past any time; a read of the Cubes that lists
    its Cube connected takes it back, for a Cube the page does not show,
    with "Cube back" switched off; "Cube back" takes it away at once and
    says so."""
    listed = {"connected": False}
    another_cube(page, listed)
    try:
        read_cubes(page)
        assert page.evaluate("state.serial") != "KEQ0000001", "not the Cube shown"
        pause_clock(page)
        notify(page, "cube_offline", "2026-01-01T10:00:00Z", minutes=10)
        page.clock.run_for(120000)
        read_cubes(page)
        assert page.locator(TOAST).count() == 1, "it stays while its Cube is away"
        listed["connected"] = True
        read_cubes(page)
        assert toast_gone(page), "a read that lists the Cube connected takes it back"
        listed["connected"] = False
        notify(page, "cube_offline", "2026-01-01T11:00:00Z", minutes=10)
        notify(page, "cube_online", "2026-01-01T11:12:00Z", down_minutes=12)
        wait_toast(page, page.evaluate("t('notify.cube_online.title')"), kind="success")
        assert page.locator(TOAST).count() == 1, "the offline one gone"
    finally:
        page.clock.resume()
        page.unroute("**/api/v1/cubes")


@pytest.mark.clock
def test_a_cube_offline_of_a_cube_no_longer_served_goes(page, watch):
    """A "Cube offline" goes once a read of the Cubes no longer lists its
    Cube among those served, one removed or only found on the LAN again;
    a read that fails leaves it."""
    watch.expected.append(("/api/v1/cubes", 500))
    listed = {"connected": False}
    another_cube(page, listed)
    try:
        read_cubes(page)
        pause_clock(page)
        for i, gone in enumerate(({"gone": True}, {"configured": False})):
            listed.clear()
            listed["connected"] = False
            notify(page, "cube_offline", f"2026-01-01T1{i}:00:00Z", minutes=10)
            listed["fails"] = True
            read_cubes(page)
            assert page.locator(TOAST).count() == 1, "a failed read leaves it"
            del listed["fails"]
            listed.update(gone)
            read_cubes(page)
            assert toast_gone(page), f"no longer served ({gone}): gone"
    finally:
        page.clock.resume()
        page.unroute("**/api/v1/cubes")


@pytest.mark.clock
def test_a_notification_names_its_cube_where_there_are_several(page):
    """Where the user has several Cubes, a notification whose text names no
    Cube has its Cube's name after its title, that of the Cube seen last
    too, the header naming none (AP HomePage, Block 8); one whose text names
    its Cube, and every one of a user with one Cube, keep their title."""
    shown = page.evaluate("state.serial")
    kinds = ("window_open", "frost", "battery_low", "battery_weak", "device_error", "device_stale")
    at = 0

    def title(kind, cube):
        nonlocal at
        at += 1
        page.evaluate("clearToasts()")
        notify(page, kind, f"2026-01-01T10:00:{at:02d}Z", cube=cube, minutes=30, actual_c=6, below_c=8, error=True)
        return wait_toast(page, bad=kind == "device_error").heading

    def plain(kind):
        return page.evaluate("(k) => notifyText({ kind: k, cube: 'KEQ0000001', values: { minutes: 30 } }, t, fmtNum).title", kind)

    pause_clock(page)  # no poll reads the second Cube before the test does
    name = page.evaluate("state.cubes[0].name || state.cubes[0].serial")
    another_cube(page, {})
    try:
        assert title("window_open", "KEQ0000001") == plain("window_open"), "one Cube: no name, not even of a Cube the list lacks"
        read_cubes(page)
        for kind in kinds:
            assert title(kind, "KEQ0000001") == plain(kind) + " · Annex", f"{kind}: the other Cube named"
            assert title(kind, shown) == plain(kind) + " · " + name, f"{kind}: the Cube seen last named too"
        assert title("cube_offline", "KEQ0000001") == plain("cube_offline"), "its text names the Cube"
    finally:
        page.clock.resume()
        page.unroute("**/api/v1/cubes")


def test_the_x_stands_beside_the_text(page):
    """A card without button or link has its × at the bottom right, beside
    the text; with one, the text is above and the × below it; a text taller
    than the window scrolls inside its card, the × in sight."""
    def placed(c):
        assert toasts_placed(page), "the card has come in: its box is its place"
        return c.evaluate("""(c) => { const box = (e) => e.getBoundingClientRect().toJSON();
          return { card: box(c), body: box(c.querySelector('.toast-body')), close: box(c.querySelector('.toast-close')), height: innerHeight }; }""")

    show(page, "Password changed.", kind="success", timeout=0)
    b = placed(card(page, "Password changed."))
    assert b["close"]["left"] >= b["body"]["right"] and b["close"]["top"] < b["body"]["bottom"], f"beside the text: {b}"
    assert b["card"]["bottom"] - b["close"]["bottom"] <= 10 and b["card"]["right"] - b["close"]["right"] <= 10, f"bottom right: {b}"
    assert b["card"]["height"] < 80, f"no row of its own: {b['card']}"
    show(page, "See the notes.", timeout=0, links=[{"label": "Notes", "href": "https://example.org/"}])
    b = placed(card(page, "See the notes."))
    assert b["close"]["top"] >= b["body"]["bottom"], f"below the text: {b}"
    assert b["body"]["right"] >= b["close"]["right"] - 0.5, f"the text over the card's width: {b}"
    page.evaluate("clearToasts()")
    for links in ([], [{"label": "Notes", "href": "https://example.org/"}]):
        show(page, "Long. " * 800, kind="error", links=links)
        long = card(page, "Long.")
        b = placed(long)
        assert b["card"]["top"] >= 0 and b["card"]["bottom"] <= b["height"], f"the card in the window: {b}"
        assert b["close"]["bottom"] <= b["card"]["bottom"] and b["close"]["top"] >= b["card"]["top"], f"the × in sight: {b}"
        assert long.locator(".toast-message").evaluate("(e) => e.classList.contains('cut') && e.scrollHeight > e.clientHeight"), "the text is shrunk and scrolls in the card"
        long.locator(".toast-close").click()
        assert toast_calm_real(page), "the card is gone"


def test_buttons_and_a_link_wrap_left_of_the_x(page):
    """A message's buttons and links stand left of its ×, wrapping where
    they do not fit, inside the card and the window; a button does its own
    thing and takes the message away, a link opens in a tab of its own and
    leaves it, and a link alone makes no question."""
    page.evaluate("""() => {
      window.__ran = [];
      showToast("Die Räume wurden auf einem anderen Gerät geändert.", { kind: "info", buttons: [
        { label: "Einstellungen öffnen und alles prüfen", run: () => window.__ran.push("first") },
        { label: "Me le rappeler plus tard dans la journée", run: () => window.__ran.push("second") }],
        links: [{ label: "Documentation complète des messages", href: location.origin + "/healthz" }] });
    }""")
    one = page.locator(TOAST)
    one.wait_for()
    assert one.get_attribute("data-kind") == "question"
    assert toasts_placed(page), "the card has come in: its boxes are its places"
    boxes = one.evaluate("""(c) => { const box = (e) => e.getBoundingClientRect().toJSON();
      return { card: box(c), close: box(c.querySelector('.toast-close')), does: [...c.querySelectorAll('.toast-action, .toast-link')].map(box),
               width: document.documentElement.clientWidth }; }""")
    card_box, close = boxes["card"], boxes["close"]
    assert card_box["left"] >= 0 and card_box["right"] <= boxes["width"], f"the card in the window: {card_box}"
    for b in boxes["does"]:
        assert b["right"] <= close["left"] + 0.5 and b["left"] >= card_box["left"] and b["bottom"] <= card_box["bottom"], f"left of the ×: {b}, {close}"
    assert len({round(b["top"]) for b in boxes["does"]}) > 1, f"wrapped onto a new line: {boxes['does']}"
    assert wait_until(page, "!document.querySelector('#toasts .toast-card.guarded')", 5), "the new card's guard ends: a link is not followed before"
    with page.context.expect_page() as opened:
        one.locator(".toast-link").click()
    opened.value.close()
    assert one.count() == 1, "the link leaves the message"
    for theme in ("light", "dark"):
        page.evaluate("(t) => { document.documentElement.dataset.theme = t; }", theme)
        got = one.locator(".toast-link").evaluate("(a) => getComputedStyle(a).color")
        want = page.evaluate("""() => { const p = document.createElement('i'); p.style.color = 'var(--accent)';
          document.body.append(p); const c = getComputedStyle(p).color; p.remove(); return c; }""")
        assert got == want, f"{theme}: the link {got}, the accent {want}"
    one.locator(".toast-action").nth(1).click()
    assert toast_gone(page) and page.evaluate("window.__ran") == ["second"], "the button ran, the message gone"
    show(page, "See the notes.", kind="info", links=[{"label": "Notes", "href": "https://example.org/"}])
    assert page.locator(TOAST).get_attribute("data-kind") == "info", "a link alone makes no question"


def test_a_text_draws_its_tags_and_shows_the_rest_as_written(page):
    """A translated text's <b>, <i>, <code> and <br> are drawn as elements,
    what else looks like a tag as written, a name put in too; a plain string
    is never read for tags. The card copies its title and text without the
    tags, a <br> as a new line, each code by its own icon; a click on the
    text copies nothing, and the text can be selected."""
    page.evaluate("([s, name]) => { I18N.en['test.tags'] = s; showToast(tTags('test.tags', { name }), { title: 'Tags', timeout: 0 }); }", [TAGGED, NAME])
    one = page.locator(TOAST)
    text = one.locator(".toast-text")
    text.wait_for()
    assert [text.locator(tag).all_text_contents() for tag in ("b", "i", "br", "u")] == [["Save"], [NAME], [""], []], text.inner_html()
    assert text.locator("code").all_text_contents() == [f"{NAME} 42"]
    assert "<key> <u>as written</u>" in text.text_content(), f"what is no tag, as written: {text.text_content()!r}"
    grant_clipboard(page)
    whole = one.locator(".toast-body > .copy-pair > .copy-icon")
    whole.click()
    assert clipboard_holds(page, f"Tags\nPress Save for {NAME}:\n{NAME} 42 <key> <u>as written</u>"), page.evaluate("navigator.clipboard.readText()")
    text.locator("code + .copy-icon").click()
    assert clipboard_holds(page, f"{NAME} 42"), "the code by its icon"
    page.evaluate("navigator.clipboard.writeText('')")
    # selected by a drag over the word: a click on a card opens the pile (a double click would open it by its first click, and a lone card then moves for
    # the bar the open pile shows), a drag opens nothing (AP UiCleanup, Block 11)
    word = text.locator("b").bounding_box()
    page.mouse.move(word["x"] + 1, word["y"] + word["height"] / 2)
    page.mouse.down()
    page.mouse.move(word["x"] + word["width"] - 1, word["y"] + word["height"] / 2, steps=6)
    page.mouse.up()
    assert page.evaluate("String(getSelection())").strip() == "Save", "the text can be selected"
    assert not toast_look(page)["open"], "and a selection opens no pile"
    assert page.evaluate("navigator.clipboard.readText()") == "", "a click on the text copies nothing"
    one.locator(".toast-close").click()

    plain = "<b>Casa</b> and <br> and <code>x</code>"
    show(page, plain, timeout=0)
    assert wait_toast(page, plain).text == plain, "a plain string shows as written"
    assert page.locator(TOAST + " .toast-text *").count() == 0
    one.locator(".toast-close").click()
    page.evaluate("() => { showToast(tTags('users.keyShown'), { timeout: 0 }); }")
    assert page.locator(TOAST + " .toast-text").text_content() == page.evaluate("t('users.keyShown')"), "users.keyShown's <key> as written"
    assert page.locator(TOAST + " .toast-text *").count() == 0


@pytest.mark.clock
def test_tags_count_nothing_in_the_reading_time(page):
    """The reading time of a tagged text is that of what it shows."""
    pause_clock(page)
    page.evaluate("""() => { I18N.en['test.time'] = '<b>' + 'x'.repeat(60) + '</b><br><i><code>' + 'y'.repeat(60) + '</code></i>';
      showToast(tTags('test.time'), { kind: 'success' }); }""")
    counted, whole = toast_counted(page, "x" * 60)
    assert whole == 10000 and counted is not None and 9850 <= counted <= 10000, f"120 characters, 10 s: {counted}"


@pytest.mark.clock
def test_a_sign_out_leaves_no_message(page, watch):
    """A sign-out takes every message away, one that stays until closed
    too, so that the next user finds none, and forgets the "Cube offline"
    messages it had."""
    watch.expected.append(("/api/v1/me", 401))  # the page asks who is in without the key it forgot
    show(page, "An error of the user's own.", kind="error")
    assert card(page, "An error of the user's own.").count() == 1
    pause_clock(page)  # no poll: a read of the Cubes takes a "Cube offline" of a Cube not served away
    notify(page, "cube_offline", "2026-01-01T10:00:00Z", minutes=10)
    assert page.evaluate("notifyOffline.size") == 1
    page.clock.resume()
    sign_out(page)
    assert toast_gone(page), "no message for the next user"
    assert wait_until(page, "notifyOffline.size === 0", 3), "nor what the page kept of it"
