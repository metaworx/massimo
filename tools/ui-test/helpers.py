# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""What the tests of the web UI suite share: the texts they expect in
English and German, the fixed answers they stub, and the helpers that
wait on the page or look at all of it.

The page's Content-Security-Policy rules out wait_for_function with a
string, so waiting on the page's state polls page.evaluate from here
(wait_until). A look of a wait that looks again which throws, its element
not drawn yet, is a look that does not hold, and a wait whose last look
threw raises LookThrew with that error (looked). `state` is a top-level const of app.js, in the page's
global scope but not on window; page.evaluate reaches it there.

What the page reads and what its stream brings (docs/ui-testing.md,
section 1): Reads answers the page's own reads with the server's data
and what a test put in, a device's or a room's in the rooms' read among
it (Reads.device, Reads.room), kept through the server's own events of
them; Stream watches the page's event stream from a mark; isolate_log
keeps a log of the test's own lines; AlertsStub answers the log's open
alerts and their settle from the test's list; wait_log_live waits until the log
takes the stream's state events; safe_route is the one route handler
that lets go a request the page no longer waits for; released lets a
request the test holds go and waits until the page has taken its answer,
as long as the page waits for it; undo is a cleanup
that says what it could not undo; own_id is an id of a test's own, new
at each call, for what it makes that no API removes; held_poll holds
the page's poll while a test measures what the page does by itself;
held_timers holds the page's timed states, "Copied", the messages at the
page's foot and the settings' push, while a test checks them, and the parts' clock, the
minute and an open window's time, while a test counts what the page
draws by itself; pause_clock pauses
Playwright's clock at the page's now. open_fold, close_fold and
toggle_fold take a fold's toggle event before a test acts inside it.
toast_gone, toast_says, wait_toast and close_toasts look at the messages
at the page's foot and close them, wait_toast returning what a message says
by the page's text (ToastWords), which a card has before it is drawn, where
its rendered text is none; reading_ms is how long reading a text takes, as
the page times it.
commit_field types a value into a field and commits it with one change
event, as a person's typing and leaving the field does.
wait_started waits for the page's start, the page fixture's and
own_page's, and says on a timeout which read it waited for; answered
waits until the page has read all it reads now, a read it starts only
after another has answered among them. boxes reads several elements'
boxes at one moment, for a check that compares where they are.
grant_clipboard and copies check what a shared Copy puts into the
clipboard and how it is named; icon_after_last_line where its icon
sits. bubble, bubble_at and wait_bubble_at look at the page's bubble
(showBubble of components.js), where it shows against its control, and
wait_bubble_foot at one shown at the window's foot. page_defaults gives
every page of a context the suite's default timeout and counts its
reads; wait_rooms waits for the room tiles after a load, a reload or a
sign-in of the test's own; open_details opens a list within a look of
settled's. animations_done waits until the transitions under an element
have ended, before a test reads the style a change leads to. toasts_placed
waits so for the messages at the foot, and toasts_at_rest until they are
calm too; axe_results is the one way a test runs axe-core, taken once
they are, since a card that fades in or is dimmed for a second has other
colours than its own.

Every wait of this kit, and every page's of the suite, lasts its seconds
times UI_TEST_SCALE (scaled), a positive number, 1 where it is not set: a
slow or loaded runner sets more, and run.sh's retry, which runs with the
trace, raises it. A test states no time of its own as a number: a
Playwright call takes the page's default (PAGE_SECONDS, scaled), a longer
one scaled_ms, a look's of settled look_ms, which the idioms guard keeps
(idioms/literal_timeout.txt). A window that waits for nothing to come is
not scaled: ApiReads.answered's quiet time, scroll_settled's still frames,
a fixed pause.
"""
import base64
import contextlib
import copy
import hashlib
import hmac
import json
import math
import os
import queue
import re
import secrets
import socket
import sqlite3
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
import weakref
from datetime import datetime, timedelta, timezone
from http.server import ThreadingHTTPServer, BaseHTTPRequestHandler
from urllib.parse import parse_qs, urlparse

from axe_playwright_python.sync_playwright import Axe
from playwright.sync_api import Error
from playwright.sync_api import TimeoutError as PlaywrightTimeout

# The password of the operator that run.sh adds with massimo user add, in
# every set: of 8 characters or more, as a new password is
# (internal/password).
OPERATOR_PASSWORD = "op-password"
# The password of the owner of the suite's token, which run.sh sets
# through the API before it adds the operator, while the server has had
# no way in and the owner's first password is not asked (AP KeyLife
# v1.3, D41-A): a password of version 1, which POST /api/v1/login takes,
# so that conftest.api_call answers an ask for it with a proof. Neither
# the user's name nor massimo in it, which the password's rule refuses.
OWNER_PASSWORD = "bolted-gate-1"

OPEN = {"en": "open", "de": "offen"}
USED = "0" * 48
FOUND2 = {"serial": "LEQ0000506", "configured": False, "address": "192.168.1.78", "rf_address": "0a1b2e",
          "firmware": "1.1.3", "found_at": "2026-11-05T18:40:00+01:00", "last_seen": "2026-11-05T18:40:00+01:00"}
CHANGES = {"en": "window opened, set 18.0 → 5.0", "de": "Fenster geöffnet, Soll 18,0 → 5,0"}
SEARCHING = {"en": "Searching…", "de": "Suche läuft…"}
FOUND_N = {"en": "{n} Cube{s} found, not configured", "de": "{n} Cube{s} gefunden, nicht eingerichtet"}
STALE = {"en": "Not seen for 30 hours", "de": "Seit 30 Stunden keine Meldung"}
ECO_BUTTON = {"en": "eco button", "de": "Eco-Taster"}
CONTRAST_SCHEME = {"en": "High contrast", "de": "Hoher Kontrast"}
SAVED = {"en": "Saved as “Test scheme”.", "de": "Als „Test scheme“ gespeichert."}
HEX_LABEL = {"en": "Lines, hex", "de": "Linien, Hex"}
HEX_BAD = {"en": "Lines: “nope” is not a colour. Write it as #rrggbb or #rgb, the # may be left out; Escape puts the colour back.",
           "de": "Linien: „nope“ ist keine Farbe. Als #rrggbb oder #rgb schreiben, das # darf fehlen; Escape stellt die Farbe wieder her."}
PANEL_TEXTS = {"en": ["Address", "Hidden devices", "Save"], "de": ["Adresse", "Ausgeblendete Geräte", "Speichern"]}
NAME_BAD = {"en": "Only the letters a to z, digits and . _ - @ + ', without spaces, starting with a letter or a digit; at most 254 characters.",
            "de": "Nur die Buchstaben a bis z, Ziffern und . _ - @ + ', ohne Leerzeichen, am Anfang ein Buchstabe oder eine Ziffer; höchstens 254 Zeichen."}
NAME_TAKEN = {"en": "There is already a user named {name}.", "de": "Es gibt schon einen Benutzer {name}."}
KEY_COPY = {"en": "Copy the key", "de": "Den Schlüssel kopieren"}
NOT_A_SCHEME = {"en": "Not a Massimo colour scheme: unknown format", "de": "Kein Massimo-Farbschema: unbekanntes Format"}


def parse_scale(v):
    """UI_TEST_SCALE's value v as a number: 1 where it is empty, else a
    positive number, as MASSIMO_TEST_SCALE is for the Go tests
    (internal/testkit); anything else is refused, so that a typo does not
    run every wait at a length nobody meant."""
    if v == "":
        return 1.0
    try:
        f = float(v)
    except ValueError:
        f = math.nan
    if not f > 0 or math.isinf(f):
        raise ValueError(f"UI_TEST_SCALE is a positive number, not {v!r}")
    return f


SCALE = parse_scale(os.environ.get("UI_TEST_SCALE", ""))


def scaled(seconds):
    """seconds times UI_TEST_SCALE: the time a wait gives what comes
    within seconds on an unhurried machine. Not for a window that waits
    for nothing to come, which a scale would only make longer."""
    return seconds * SCALE


def scaled_ms(seconds):
    """seconds, scaled, in milliseconds: a timeout handed to Playwright,
    which takes none of the scale by itself, and a time handed to a page
    script. A wait longer than the page's default (PAGE_SECONDS) states
    its seconds through it."""
    return scaled(seconds) * 1000


# How long a Playwright call of a page of the suite waits for what it
# waits for where it states no time of its own, before the scale
# (page_defaults): an action's element, a locator's wait_for,
# wait_for_selector, expect_request and expect_response, goto and reload.
PAGE_SECONDS = 5

# How long one look of a wait that looks again takes at most, before the
# scale (look_ms).
LOOK_SECONDS = 1


def look_ms():
    """The timeout of a Playwright call within a look of a wait that looks
    again (settled): LOOK_SECONDS, scaled, in milliseconds, so that an
    element the page draws anew meanwhile fails that look rather than
    waiting out the page's default."""
    return scaled_ms(LOOK_SECONDS)


class LookThrew(AssertionError):
    """A wait that looks again gave up, and its last look threw: the
    Playwright error of that look is its cause, and its text is in the
    message (looked, AP SteadyTests v2.3, Block 9)."""


def looked(page, look):
    """One look of a wait that looks again: (what look() gave, None), or
    (None, the Playwright error it raised), a look that does not hold:
    its element not drawn yet or drawn anew, its document loaded anew
    meanwhile. An error that no later look heals is raised at once: the
    page closed, or an expression that does not parse (a SyntaxError);
    a name not defined is looked at again, since a script the page
    loads later may define it."""
    try:
        return look(), None
    except Error as e:
        if page.is_closed() or "SyntaxError:" in e.message:
            raise
        return None, e


def gave_up(what, seconds, err):
    """The LookThrew of a wait of what, which gave up after seconds
    (scaled) with err at its last look."""
    return LookThrew(f"{what}: its last look, after {scaled(seconds):g} s, threw: {err.message}")


class NotHeld:
    """What wait_until returns where it gave up: false, and its repr says
    the last value the expression gave, cut at 150 characters, and the
    wait's seconds (scaled), so that a failed assert shows what the page
    showed; the expression is not in it, as pytest prints the call."""

    def __init__(self, got, seconds):
        self.got, self.seconds = got, seconds

    def __bool__(self):
        return False

    def __repr__(self):
        shown = repr(self.got)
        if len(shown) > 150:
            shown = shown[:150] + "…"
        return f"NotHeld: the last value, after {scaled(self.seconds):g} s, was {shown}"


def wait_until(page, expr, seconds):
    """Polls a page expression from here, for seconds (scaled), and
    returns True where it held, else a NotHeld, which is false and says
    the last value: the page's CSP rules out wait_for_function
    with a string. An expression that throws, as one that reads an
    element the page has not drawn yet does, is looked at again (looked);
    where its last look threw, the wait raises LookThrew with its error
    rather than returning a NotHeld."""
    end = time.time() + scaled(seconds)
    while True:
        got, err = looked(page, lambda: page.evaluate(expr))
        if err is None and got:
            return True
        if time.time() >= end:
            if err is not None:
                shown = expr if len(expr) <= 200 else expr[:200] + "…"
                raise gave_up(f"wait_until({shown!r})", seconds, err) from err
            return NotHeld(got, seconds)
        page.wait_for_timeout(200)


def burst_in(page, seconds=10):
    """Waits for the event stream of a page just opened without a cursor,
    open and its burst of states in, and returns whether both came, for
    seconds (scaled) each. The stream starts with a state per device,
    which the page takes up as it comes, over what a read a test started
    meanwhile answered (duringRead): state.eventsOpen alone is no such
    moment. The server gives the cursor's id with the last state of each
    Cube, so eventsLast holds every Cube with devices once all are in; a
    Cube without any has no state and no id. The devices are asked for
    outside the page, whose requests the tests count and whose routes
    stub."""
    if not wait_until(page, "state.eventsOpen", seconds):
        return False
    origin, token, serials = page.evaluate(
        "[location.origin, state.token, state.eventsCube ? [state.eventsCube] : state.cubes.map((c) => c.serial).filter(Boolean)]")
    with_devices = []
    for serial in serials:
        answer = page.context.request.get(f"{origin}/api/v1/cubes/{serial}/devices?devices=all",
                                          headers={"Authorization": "Bearer " + token} if token else {})
        assert answer.ok, f"the devices of {serial}: HTTP {answer.status}"
        if answer.json():
            with_devices.append(serial)
    if not with_devices:
        return True
    return wait_until(page, "state.eventsCube ? !!eventsLast : "
                      f"{json.dumps(with_devices)}.every((s) => (eventsLast || '').split(',').some((i) => i.startsWith(s + ':')))", seconds)


def settled(page, look, ok, seconds=5, every=0.1):
    """Looks (look(), from here) until ok holds of what it saw, for
    seconds (scaled) at most, every seconds apart, and returns whether it
    held and the last look. With a page: for a check of what a test told
    the page's reads (Reads.device), which a server's own event of the
    device draws over until keep's read brings it back, and which takes
    several of Playwright's calls to look at; a Playwright error of a
    look, an element drawn anew meanwhile, is a look that does not hold,
    and the last look where it was the last (looked). page is None for a
    test without a page, which looks at the server's API alone; where each
    look makes something on the server, every keeps their number down."""
    end = time.time() + scaled(seconds)
    while True:
        got, err = looked(page, look)
        if err is None and ok(got):
            return True, got
        if time.time() >= end:
            return False, got if err is None else err
        if page is None:
            time.sleep(every)
        else:
            page.wait_for_timeout(every * 1000)


def fixed_read(page, sel, by, seconds=5):
    """Waits, for seconds (scaled), until the settings' read has made a
    control read-only: its line, the element its aria-describedby names,
    names what decides it, by, and the control is disabled; returns the
    line's text, or None (LookThrew where the last look threw: looked).
    A control saved at once is disabled before the
    settings are read too (useSetOnceRead, AP SteadyTests v1.10, Block
    50), so its "disabled" alone says nothing of the read, and its line
    read then is the one from before it (AP SteadyTests v1.12, Block
    56)."""
    expr = """(a) => {
      const e = document.querySelector(a.sel);
      const ids = ((e && e.getAttribute('aria-describedby')) || '').split(/\\s+/).filter(Boolean);
      const text = ids.map((i) => (document.getElementById(i) || {}).textContent || '').join(' ');
      return e && e.disabled && text.includes(a.by) ? text : null;
    }"""
    end = time.time() + scaled(seconds)
    while True:
        text, err = looked(page, lambda: page.evaluate(expr, {"sel": sel, "by": by}))
        if text is not None:
            return text
        if time.time() >= end:
            if err is not None:
                raise gave_up(f"fixed_read({sel!r})", seconds, err) from err
            return None
        page.wait_for_timeout(200)


def pause_clock(page, ahead_ms=50):
    """Playwright's clock paused at the page's now and ahead_ms on. At the
    pause Playwright runs once every timer due up to the pause's time, a
    pending animation frame and a timer due within ahead_ms among them;
    after it, no timer and no frame of the page's comes by itself: what a
    test gets is that nothing due later than now plus ahead_ms has run. The
    test runs them with page.clock.run_for, and drives the page meanwhile by
    evaluate and by
    Python's own waits (wait_until), none of which waits on a timer or a
    frame of the page's. Python's pause_at takes seconds, the page's
    Date.now() milliseconds: given those, the clock jumped millennia ahead
    and fired every timer of the page's at once, its poll, its stream's
    renewal and a held read's time limit among them, which aborts it
    (apiRequest, AP MobileApp, D82-A). It pauses ahead_ms on, so that the
    time asked for is not past once the call arrives; where it is past all
    the same, as on a run with the trace, whose every call takes longer,
    Playwright refuses it and it asks again from the page's new now, twice
    as far on, up to four times (100 to 800 ms, the timers due within them
    run at that pause). It is the one way the tests pause the
    clock: conftest.py fails the collection of a test module that calls
    pause_at itself."""
    for attempt in range(5):
        try:
            page.clock.pause_at((page.evaluate("Date.now()") + ahead_ms * 2 ** attempt) / 1000)
            return
        except Error as e:
            if "Cannot fast-forward to the past" not in str(e) or attempt == 4:
                raise


def scroll_settled(page, seconds=3):
    """Waits until the page has not scrolled for ten animation frames;
    false if it is still scrolling after so many seconds (scaled; the
    ten frames are not). Chromium runs a smooth scroll on the compositor,
    and an instant scroll sent while it ends can be undone by it: the
    page back where the smooth scroll was going. Frames, not polls from
    here: two equal readings 200 ms apart can be one pause of a starved
    renderer."""
    return page.evaluate("""(ms) => new Promise((done) => {
        const end = performance.now() + ms;
        let last = window.scrollY, still = 0;
        const frame = () => {
            if (window.scrollY !== last) {
                last = window.scrollY;
                still = 0;
            } else if (++still >= 10) {
                return done(true);
            }
            if (performance.now() > end) return done(false);
            requestAnimationFrame(frame);
        };
        requestAnimationFrame(frame);
    })""", scaled_ms(seconds))


def scrolled_to(page, y):
    """Scrolls the window to y at once and waits until it rests there
    (scroll_settled); the scroll it rests at."""
    page.evaluate("(y) => window.scrollTo({top: y, behavior: 'instant'})", y)
    assert scroll_settled(page), f"the page rests at {y}"
    return page.evaluate("window.scrollY")


def scroll_at_rest(page, read="window.scrollY", seconds=5):
    """scroll_settled for a page whose clock is paused (pause_clock): the
    frames it counts are the page's, and a paused clock runs none, so that
    it never comes back. Looks from here, as settled does, at the page
    expression read (the window's scroll, or a scroller's scrollTop) until
    four looks 100 ms apart agree, for seconds (scaled) at most; returns
    whether they did. A smooth scroll the browser makes itself, by a key
    or by the wheel, is waited to its end before the next key, wheel or
    instant scroll: one sent while it runs can be lost to it."""
    looks = []

    def quiet(got):
        looks.append(got)
        return len(looks) >= 4 and len(set(looks[-4:])) == 1
    return settled(page, lambda: page.evaluate(read), quiet, seconds)[0]


# ANIMATIONS_DONE waits in the page for the finite animations under an
# element, transitions among them, its pseudo-elements' too, to finish.
# getAnimations flushes the style first, so that a transition a change just
# made has started and is among them; one that starts as another ends is
# looked for again. An endless one (the blink, the busy spinner) is not
# waited for.
ANIMATIONS_DONE = """async ([sel, ms, but]) => {
  const end = performance.now() + ms;
  const el = document.querySelector(sel);
  if (!el) return false;
  const running = () => el.getAnimations({ subtree: true })
    .filter((a) => a.playState !== 'finished' && a.effect.getComputedTiming().endTime !== Infinity)
    .filter((a) => !(but && a.effect.target && a.effect.target.closest(but)));
  for (;;) {
    const now = running();
    if (!now.length) return true;
    const left = end - performance.now();
    if (left <= 0) return false;
    await Promise.race([Promise.allSettled(now.map((a) => a.finished)), new Promise((done) => setTimeout(done, left))]);
  }
}"""


# HOLD_TRANSITIONS makes every CSS transition that starts under an element
# wait at its start, paused as its `transitionrun` event is dispatched, in
# the same task and before a frame of it is drawn: no transition moves
# until a test sets where it stands (TRANSITIONS_AT).
HOLD_TRANSITIONS = """(sel) => {
  const el = document.querySelector(sel);
  window.__held = [];
  el.addEventListener('transitionrun', (e) => {
    for (const a of e.target.getAnimations()) {
      if (a.transitionProperty === e.propertyName && !window.__held.includes(a)) {
        a.pause();
        window.__held.push(a);
      }
    }
  }, true);
}"""

# TRANSITIONS_AT sets every transition held to a fraction of its time (its
# delay included in neither: the time of its effect, its easing applied by
# the browser), and returns how many there are.
TRANSITIONS_AT = """(fraction) => {
  for (const a of window.__held) a.currentTime = fraction * a.effect.getComputedTiming().endTime;
  return window.__held.length;
}"""


def hold_transitions(page, sel):
    """Every CSS transition that starts under the element sel from now on is
    held where it starts, paused as it is created (the page's own task,
    `transitionrun`), so that it moves by no real time: a test sets how far it
    has come with transitions_at, and reads a box that follows what moves.
    For the frames the page draws by `requestAnimationFrame`, which the
    paused clock (pause_clock) runs by page.clock.run_for."""
    page.evaluate(HOLD_TRANSITIONS, sel)


def transitions_at(page, fraction):
    """The transitions held by hold_transitions put at a fraction (0 to 1) of
    their time, and how many are held; the page's style and layout read after
    it are the ones of that moment of the transition, whatever the host's
    speed."""
    return page.evaluate(TRANSITIONS_AT, fraction)


def animations_done(page, sel, seconds=3, but=None):
    """Waits until the finite CSS transitions and animations of the element
    sel, of what is under it and of their pseudo-elements have ended, for
    seconds (scaled) at most, those of what `but` (a selector) matches, or
    is under, not waited for: a transition that starts anew as it ends, as the
    messages' time line's width at each tick of the page's clock; returns
    whether they had. A style read the
    moment after a change is the first frame of the transition it starts,
    which still has the value from before: a chevron's turn read then is
    the one it had closed (test_group_title.py, AP Dropdowns v1.3, Block
    8), and a click that is waited for has not waited for it. A test reads
    a style a change leads to after this."""
    return page.evaluate(ANIMATIONS_DONE, [sel, int(scaled_ms(seconds)), but])


# The messages at the page's foot are placed: none waits to be drawn and
# measured. A page without the column holds none.
_TOASTS_PLACED = """() => {
  const toast = window.MassimoParts && MassimoParts.toast;
  if (!document.getElementById('toasts') || !toast) return true;
  return toast.inspect().counts.waiting === 0;
}"""

# They are at rest too: nothing moves, none is guarded or shielded (its
# buttons dimmed for a second after it came or moved), "hide previews" is not
# off: the page's clock has run what it counts.
_TOASTS_AT_REST = """() => {
  const toast = window.MassimoParts && MassimoParts.toast;
  if (!document.getElementById('toasts') || !toast) return true;
  const look = toast.inspect();
  return look.counts.waiting === 0 && !look.moving && !look.hide.off && !look.cards.some((c) => c.guarded || c.shielded);
}"""

# The times of the messages held while axe runs, so that none goes, falls into
# the pile or starts to fade meanwhile; false where they are held already
# (held_timers), which keeps that hold.
_HOLD_TOASTS = """() => {
  try {
    window.__axeHeld = MassimoParts.toast.hold();
    return true;
  } catch {
    return false;
  }
}"""


def _toasts_wait(page, ready, seconds):
    """Waits until ready holds of the page, then until the column's CSS
    transitions and animations have ended, but the time line's, which starts
    its width anew at each tick of a page whose clock runs: they run in the
    browser's own time, not the page's clock's, so that the store's word
    that a card is placed or moves does not say what is drawn. A page without
    the column is ready."""
    if not wait_until(page, ready, seconds):
        return False
    if not page.evaluate("!!document.getElementById('toasts')"):
        return True
    return animations_done(page, "#toasts", seconds, but=".toast-clock")


def toasts_placed(page, seconds=5, arrivals_wait=False):
    """Waits until every message at the page's foot is drawn and placed and
    the column's CSS transitions and animations have ended (the entry's fade
    of 0.3 s, a move's 0.35 s), for seconds (scaled) at most, and returns
    whether they had: the box of a card read then is its place, and a colour
    its own. With arrivals_wait a message that waits to come in, held back by
    the pointer on a card, is not waited for. Works with the page's clock
    paused, whose store does not end a move (toast_calm, which runs it on),
    and without the column."""
    return _toasts_wait(page, "() => true" if arrivals_wait else _TOASTS_PLACED, seconds)


def toasts_at_rest(page, seconds=5):
    """Waits until the messages at the page's foot are at rest, for seconds
    (scaled) at most, and returns whether they were: every card placed, nothing
    moving, none guarded or shielded, and the transitions and animations under
    the column ended (toasts_placed). The page's own state is read, nothing is
    slept. A page whose clock is paused never ends a guard: a test that has
    one there runs the clock on first (toast_calm). A page without the column
    is at rest."""
    return _toasts_wait(page, _TOASTS_AT_REST, seconds)


def axe_results(page, context=None, options=None):
    """axe-core's results on the page (on context, an axe context, and with
    options, where given), taken once the messages at the foot are at rest and while their
    times are held (toasts_at_rest): the colour axe reads of a card that is
    fading in, or has its buttons dimmed for the second after it came, is not
    its own (a contrast of 3.2 to 4.2 for the card's time where its own is
    5.4, AP UiCleanup, Block 10). The one way a test runs axe: the idioms
    guard counts Axe() in a test file."""
    assert toasts_at_rest(page), "the messages at the foot came to rest before axe ran"
    held = page.evaluate(_HOLD_TOASTS)
    try:
        return Axe().run(page, context=context, **({} if options is None else {"options": options}))
    finally:
        if held:
            page.evaluate("() => { window.__axeHeld(); }")


# The ApiReads of each page, the first made for it (api_reads).
_API_READS = weakref.WeakKeyDictionary()


class ApiReads:
    """The page's requests to the server that have no answer yet, its API's
    and /healthz (the header's version check, a restart's following),
    counted from the moment it is made: a page shown sends its cards' reads
    at once, and their answers come in any order, so a card that grows with
    a later one (System settings → Integrations, with why the server does
    not look on the LAN, api/v1/integrations/found) changes the page's
    height after the answer a test waited for. The event stream, which
    stays open, is left out. The first made for a page is its own
    (api_reads): the one every page of the suite's contexts gets as it is
    made, before its start (page_defaults). It holds its page weakly, so
    that the page's entry goes with the page.

    A read that is still open when the main frame gets a new document, by
    page.goto (one that loads from the network, not about:blank or a data:
    URL, which send no request: the reads wait for the next navigation that
    does), a reload or a link, is forgotten (_navigated): it belongs to the
    document that was left, and neither requestfinished nor requestfailed
    ever comes for it (Playwright 1.64, Chromium 156; the debounced PUT of
    the user's settings, login.js, schedulePreferences, unanswered at a
    goto failed test_a_closed_panel_reads_no_identities on CI so: "still
    open PUT .../me/preferences/ui"). The reads of the new document are
    counted as before, and a navigation within the document (a hash,
    history.pushState) leaves them all open, as does a request for a
    document that brings none (a 204 or 205, a download): its response or
    its failure says so (_responded, _failed), not the end of the request,
    since a small document may end before it commits."""

    def __init__(self, page):
        self._page = weakref.ref(page)
        self.open = set()
        self.changes = 0  # the reads started and ended so far, for answered's quiet time
        self._loading = None  # the request for a new document of the main frame that no commit has followed yet
        page.on("request", self._sent)
        page.on("response", self._responded)
        page.on("requestfinished", self._done)
        page.on("requestfailed", self._failed)
        page.on("framenavigated", self._navigated)
        _API_READS.setdefault(page, self)

    @property
    def page(self):
        """The page, None once it is gone."""
        return self._page()

    @staticmethod
    def _api(request):
        path = urlparse(request.url).path
        return ("/api/v1/" in path and not re.search(r"/events$", path)) or path.endswith("/healthz")  # not the stream (app.js connectEvents)

    @staticmethod
    def _main_document(request):
        """Whether the request is for a document of the main frame. For a
        navigation request that is issued before its frame belongs to a page
        (a popup's first, a new frame's) Playwright raises on request.frame:
        that is no request of this page's main frame, whose frame exists."""
        try:
            return request.is_navigation_request() and request.frame.parent_frame is None
        except Error:
            return False

    def _sent(self, request):
        if self._main_document(request):
            self._loading = request  # a redirect's next request, or another goto, takes the place of the one before
        if self._api(request):
            self.open.add(request)
            self.changes += 1

    def _done(self, request):
        if request in self.open:
            self.open.discard(request)
            self.changes += 1

    def _responded(self, response):
        """The response to the request for a new document says by itself
        that it brings none: a 204 or 205, or a file to download
        (Content-Disposition: attachment). Not the end of the request: the
        order measured is the response, the commit, then the end, which
        nothing guarantees for a small document, and a mark dropped at an
        early end would leave the left document's reads open."""
        if response.request is not self._loading:
            return
        if response.status in (204, 205) or response.headers.get("content-disposition", "").lstrip().lower().startswith("attachment"):
            self._loading = None

    def _failed(self, request):
        """A file the browser downloads or cannot show (no header says so,
        a zip) fails with net::ERR_ABORTED and brings no document; any
        other failure of a document's request brings the error page, which
        commits after it."""
        if request is self._loading and request.failure == "net::ERR_ABORTED":
            self._loading = None
        self._done(request)

    def _navigated(self, frame):
        """The main frame has navigated. After a request for a new document
        of that frame, the reads still open are the left document's and
        are forgotten. Playwright says framenavigated for a navigation
        within the document too (a hash, history.pushState), which sends
        no request for a document and keeps every read of the page open;
        a child frame's navigation is no concern of the reads. The new
        document's first read comes after this event (400 navigations in
        a row, with its first request sent by an init script as the
        earliest possible, and with a route on the page), so none of its
        reads is forgotten with the left document's."""
        if frame.parent_frame is not None or self._loading is None:
            return
        self._loading = None
        if self.open:
            self.open.clear()
            self.changes += 1

    def pending(self):
        """The reads without an answer, each as its method and URL, sorted."""
        return sorted(f"{r.method} {r.url}" for r in self.open)

    def _waiting(self, held):
        """The reads without an answer but those of held, routes (or
        requests) the test holds."""
        kept = {getattr(h, "request", h) for h in held}
        return [r for r in self.open if r not in kept]

    def answered(self, seconds=5, quiet_ms=200, held=()):
        """Waits until every read has its answer, but those of held, the
        routes (or requests) the test holds, a list it adds to meanwhile
        among them; and for quiet_ms no read has started or ended and
        nothing more is drawn (the page's height unchanged). A read the page
        starts only after another has answered comes within quiet_ms of
        that answer and is waited for in turn: a burst's next read
        (shared/burst.ts), the next of the page's start (app.js init), a
        load an answer sets off. quiet_ms is not scaled: it waits for
        nothing to come. Measured from here, by Playwright's own timer, so
        that a page under a paused clock is waited for as well. False after
        so many seconds (scaled); a look at the page's height that throws, its
        document loaded anew, is not quiet (looked). A read of a document
        that has since been left (a page.goto that loads from the network,
        not about:blank, a reload) is not waited for: it is no longer open
        (the class)."""
        page = self.page
        end = time.monotonic() + scaled(seconds)
        err = None
        while time.monotonic() < end:
            if self._waiting(held):
                err = None
                page.wait_for_timeout(25)
                continue
            changes = self.changes
            height, err = looked(page, lambda: page.evaluate("document.documentElement.scrollHeight"))
            page.wait_for_timeout(quiet_ms)
            if err is None:
                now, err = looked(page, lambda: page.evaluate("document.documentElement.scrollHeight"))
                if err is None and self.changes == changes and now == height and not self._waiting(held):
                    return True
        if err is not None:
            raise gave_up("ApiReads.answered", seconds, err) from err
        return False


def api_reads(page):
    """The page's ApiReads (the first made for it): for a page of the
    suite's contexts the one made with it (page_defaults), before its
    start; one made now for any other page, which sees no read the page
    sent before."""
    return _API_READS.get(page) or ApiReads(page)


def page_defaults(context):
    """Gives every page that context makes from now on, popups among them,
    the kit's defaults: its Playwright calls that state no time of their
    own wait PAGE_SECONDS, scaled, and its API reads are counted from its
    start (api_reads), so that a wait for its start names the reads still
    open (wait_rooms). The time is the page's own default, not the
    context's, which route.fetch would take too: that keeps Playwright's
    30 s. conftest.py's new_context, and so the page fixture's context,
    has it, as has STATE_ACCESS."""

    def made(page):
        page.set_default_timeout(scaled_ms(PAGE_SECONDS))
        ApiReads(page)

    context.on("page", made)
    context.add_init_script(STATE_ACCESS)


def answer_invented_cube(page, serial):
    """Answers the reads of a Cube the server
    does not serve (itself, its rooms and its devices), which a test put into the page's list of Cubes, as
    those of a Cube without any: the page reads every Cube it lists, and
    the server's 404 would fail the test (the guard of the page
    fixture)."""
    def empty(route):
        route.fulfill(status=200, content_type="application/json", body="[]")

    safe_route(page, "**/api/v1/cubes/%s" % serial, lambda route: route.fulfill(status=200, content_type="application/json", body="{}"))
    safe_route(page, "**/api/v1/cubes/%s/rooms?devices=all" % serial, empty)
    safe_route(page, "**/api/v1/cubes/%s/devices?devices=real" % serial, empty)
    safe_route(page, "**/api/v1/cubes/%s/config/run" % serial,
               lambda route: route.fulfill(status=200, content_type="application/json", body='{"state":"none"}'))


def control(method, path, body=None):
    """Asks the set's fake Cube's control (conftest.CONTROL): /duty, /drop."""
    from conftest import CONTROL, api_open  # conftest imports this file
    req = urllib.request.Request(CONTROL.rstrip("/") + path, data=None if body is None else json.dumps(body).encode(), method=method)
    with api_open(req) as resp:
        assert resp.status == 204, f"the fake Cube's {method} {path}: {resp.status}"


def budget_of(page, pct):
    """The fake Cube reports pct of its radio budget used, and the server,
    connected to it again, has read that."""
    from conftest import cube_entry  # conftest imports this file
    control("PUT", "/duty", {"duty": pct})
    control("POST", "/drop")

    def read(entry):
        return (entry.get("connected") and (entry.get("budget") or {}).get("duty_cycle_pct") == pct
                and (entry.get("link") or {}).get("state") == "connected")
    held, last = settled(page, cube_entry, read, 30)
    assert held, f"the server reads {pct} % used: {last}"


def plan_of(*rooms):
    """A plan of the settings run as POST …/config/plan answers it, stubbed:
    the eco temperature of each room's first thermostat changed."""
    def first(room):
        return next(d["rf_address"] for d in room["devices"] if d["type"].endswith("thermostat") or d["type"].endswith("plus"))
    return {"plan": "stubbed", "cost_pct": 4, "duty_cycle_pct": 3, "ceiling_pct": 70, "rooms_now": len(rooms), "backup": True, "equal": [],
            "rooms": [{"room_id": r["id"], "wakeups": 1, "radiograms": 1, "cost_pct": 2, "warnings": [],
                       "devices": [{"rf_address": first(r), "changes": [{"field": "eco_temp", "old": 17, "new": 16}]}]} for r in rooms]}


def run_of(state, rooms, room_state):
    """A run as GET …/config/run answers it, stubbed."""
    return {"id": "stubbed", "kind": "send", "state": state, "by": "owner", "started": "2026-01-01T00:00:00Z", "ceiling_pct": 70,
            "budget": {"duty_cycle_pct": 3, "free_memory_slots": 50, "updated_at": "2026-01-01T00:00:00Z"},
            "rooms": [{"room_id": r["id"], "state": room_state, "devices": []} for r in rooms]}


def run_over(page, serial):
    """No settings run of the Cube goes: one left by a failed test is aborted."""
    from conftest import api_call  # conftest imports this file

    def run():
        return api_call("GET", f"api/v1/cubes/{serial}/config/run")

    if run().get("state") in ("running", "waiting"):
        api_call("DELETE", f"api/v1/cubes/{serial}/config/run")
    held, last = settled(page, run, lambda r: r.get("state") not in ("running", "waiting"), 60)
    assert held, f"the run over: {last}"


def stream_event(page, kind, data):
    """An event of the open stream, as the server would send it."""
    page.evaluate("([kind, data]) => state.events.dispatchEvent(new MessageEvent(kind, {data: JSON.stringify(data)}))", [kind, data])


def reread(page, serial="KEQ0000100"):
    """An event of the Cube's values, and the read it asks."""
    with page.expect_response(lambda r: r.url.endswith(f"/cubes/{serial}/config")):
        stream_event(page, "config", {"cube_serial": serial})
    answered(page)


def answered(page, held=(), seconds=5):
    """Waits until the page's reads have all answered and none starts
    within the quiet time (ApiReads.answered of api_reads), held aside,
    the routes the test holds; fails, naming the reads still open, after
    so many seconds (scaled). The one wait for "the page has read all it
    reads now", before a count of what an action read or a check of what
    the answers drew: it follows a read that starts only after another
    has answered, where a request of the test's own that overtakes the
    page's does not (docs/ui-testing.md, section 1). A read the page's
    document left open when the test navigated (a page.goto that loads
    from the network, not about:blank, a reload) is not waited for: it
    belongs to the document that was left, and no event will end it
    (ApiReads)."""
    reads = api_reads(page)
    assert reads.answered(seconds, held=held), \
        f"the page's reads answered within {scaled(seconds):g} s: still open {', '.join(reads.pending()) or 'none'}"


# QUIET_JS is a function of a page script's: it waits in the page until
# count(), the script's own count of the page's requests under way (fetch
# wrapped), is 0 at quiet looks in a row, 50 ms apart, for ms milliseconds
# at most (scaled_ms), and resolves to whether it was. For a script that
# applies a source and reads the page again within the page; a test's own
# wait for the page's reads is answered.
QUIET_JS = """async (count, quiet, ms) => {
  for (let still = 0, n = 0; n < ms / 50; n++) {
    await new Promise((done) => setTimeout(done, 50));
    still = count() ? 0 : still + 1;
    if (still >= quiet) return true;
  }
  return false;
}"""


def load_cubes(page):
    """A load of the Cubes' list, as the poll makes it (loadCubes()), and
    the reads it sets off answered (answered)."""
    page.evaluate("loadCubes()")
    answered(page)


def scroll_width(page):
    """The page's width with what sticks out of it; more than the
    viewport's width is a horizontal scroll."""
    return page.evaluate("document.documentElement.scrollWidth")


# A head row's boxes (a panel's head, a Cube's, a device's) against its ⋯: whether nothing of the row lies over ⋯, and, of its end (the badges, a Cube's
# pill), its width, how far its right edge is from ⋯'s, its top from ⋯'s bottom and its right edge from ⋯'s left, whether it shares ⋯'s line, and the
# row's gap.
HEAD_ROW = """(row) => {
  const box = row.matches('.list-row-head') ? row : row.parentElement;
  const d = box.querySelector(':scope > details.dots').getBoundingClientRect();
  const boxes = [...row.querySelectorAll('.panel-name, .mono, .cube-head-stats, .cube-pill, .panel-badges, .device-name, .device-badges')]
    .map((e) => e.getBoundingClientRect()).filter((b) => b.width);
  const end = row.querySelector('.panel-badges, .device-badges, .cube-pill').getBoundingClientRect();
  return { clear: boxes.every((b) => b.right <= d.left + 0.5 || b.top >= d.bottom - 0.5),
    under: end.top >= d.bottom - 0.5, gap: end.top - d.bottom, right: end.right - d.right, left: d.left - end.right, width: end.width,
    line: end.top < d.bottom && end.bottom > d.top, rowGap: parseFloat(getComputedStyle(row).getPropertyValue('--hr-gap')) };
}"""


def ends_by_menu(page, row, what, under=None):
    """The head row of the locator row (.panel-head, .cube-head-who or .device-head), with a ⋯ and badges: nothing of it lies over ⋯, and its end,
    which has a width, is beside ⋯, on its line and no more than the row's gap (and 2 px) left of it, or under it, on the next line, and ends
    where ⋯ does, to the pixel (AP HomePage v1.0, Block 2, D15-A). under says which of the two it is to be; None, either."""
    def fits(g):
        if not g["clear"] or not g["width"] or g["rowGap"] is None or (under is not None and g["under"] != under):
            return False
        if g["under"]:
            return abs(g["right"]) <= 1 and g["gap"] >= -0.5
        return g["line"] and -0.5 <= g["left"] <= g["rowGap"] + 2

    ok, got = settled(page, lambda: row.evaluate(HEAD_ROW), fits)
    assert ok, f"{what}: the badges beside or under ⋯, ending where it does: {got}"
    return got


def named_buttons(page, where):
    """Every button of the page has an accessible name: its text, an
    aria-label, an aria-labelledby or a title (an icon-only button's, its
    tooltip, a data-tip). The scripts build most of them, so this runs on
    every page the tests open."""
    nameless = page.evaluate("""() => [...document.querySelectorAll('button')].filter((b) => {
      const by = (b.getAttribute('aria-labelledby') || '').split(/\\s+/).map((id) => document.getElementById(id))
        .filter((e) => e).map((e) => e.textContent).join('');
      return ![b.textContent, b.getAttribute('aria-label'), b.title, b.dataset.tip, by].some((n) => n && n.trim());
    }).map((b) => b.outerHTML.slice(0, 160))""")
    assert not nameless, f"every button has a name on {where}: {nameless}"


def ax_name(page, selector, what="name"):
    """The accessible name Chromium gives the element selector finds,
    as a screen reader is told it (its accessibility tree, through CDP);
    with what="description", its accessible description; with
    what="ignored", whether the tree leaves the element out altogether
    (inert, aria-hidden, not drawn), which a screen reader is not told of."""
    cdp = page.context.new_cdp_session(page)
    try:
        cdp.send("Accessibility.enable")
        root = cdp.send("DOM.getDocument", {"depth": 0})["root"]["nodeId"]
        node = cdp.send("DOM.querySelector", {"nodeId": root, "selector": selector})["nodeId"]
        nodes = cdp.send("Accessibility.getPartialAXTree", {"nodeId": node, "fetchRelatives": False})["nodes"]
        if what == "ignored":
            return bool(nodes[0].get("ignored"))
        return nodes[0].get(what, {}).get("value")
    finally:
        cdp.detach()


def found_text(lang, n):
    return FOUND_N[lang].format(n=n, s="" if n == 1 else "s")


def open_found(page):
    """Opens System settings → Cubes' fold of what was found on the
    network, where it is closed."""
    fold = page.locator("#cubes-list .found-panel")
    fold.wait_for(state="attached")
    if not fold.evaluate("(d) => d.open"):
        fold.locator(":scope > summary").click()


def update_json(state, to, available, manager=None, channel="alpha", suite=None):
    """GET /api/v1/update's answer with the update helper in the given
    state, the package manager that owns the binary, if any, the channel
    in effect and apt's suite; the build's flavour is alpha."""
    return ('{"current": "v0.0.0-test", "flavour": "alpha", "channel": "%s", %s%s"latest": "%s", "available": %s, "can_update": %s, '
            '"helper": {"state": "%s", "to": "%s", "time": "2026-01-01T00:00:00Z"}}'
            % (channel, '"manager": "%s", ' % manager if manager else "", '"suite": "%s", ' % suite if suite else "",
               to, "true" if available else "false", "true" if available else "false", state, to))


def used_ticket_first(refused):
    """A route handler for the ticket requests: the first one gets a used
    ticket, so the server refuses that stream with a 401; the others go
    through. (A handler with a second parameter would get the request.)"""

    def handle(route):
        if not refused:
            refused.append(USED)
            route.fulfill(status=200, content_type="application/json", body='{"ticket": "%s"}' % USED)
        else:
            route.continue_()

    return handle


def hold(page, pattern, method, held, sent, after=0, fallback=False):
    """Holds the requests of a method to pattern until the test lets them
    go (route.continue_() or route.fulfill()), as a slow server would,
    and counts them in sent; other methods go through. With after, the
    first after requests of the method go through, neither held nor
    counted, for a read the page makes after one the test lets through.
    With fallback, a request of another method goes on to the route
    beneath (route.fallback()), not to the server, so that a read and a
    write of one address are each held: the read's hold first, then the
    write's with fallback.
    A held write is cleaned up with unhold. The route is safe_route's, so
    that a request the handler takes up while the page's last route goes
    (unhold, page.unroute) and Playwright lets it through itself is let
    be, not answered a second time."""
    passed = []

    def handle(route):
        if route.request.method != method:
            if fallback:
                route.fallback()
            else:
                route.continue_()
        elif len(passed) < after:
            passed.append(route.request.url)
            route.continue_()
        else:
            sent.append(route.request.post_data_json if route.request.post_data else route.request.url)
            held.append(route)

    safe_route(page, pattern, handle)


def unhold(page, pattern, held, handler=None):
    """The cleanup of a route that holds writes, for a test's finally in
    place of page.unroute(pattern, handler): every write in held that the
    test has not answered is aborted, then the route removed. page.unroute
    alone lets a held request through, so that a write a failing test had
    held would reach the server and stay stored there for the tests after
    it. A held read is let through as page.unroute does."""
    for route in held:
        if route.request.method in ("GET", "HEAD"):
            continue
        try:
            route.abort("aborted")  # the code Chromium writes no console error for
        except Error as e:
            if "already handled" not in str(e):  # the test answered it
                raise
    page.unroute(pattern, handler)


def wait_held(page, held, seconds=5, n=1):
    """Waits until held holds n requests, one by default, for seconds
    (scaled): the requests held (hold), a route's of the test's that
    notes each it answers, or the page's own as it sends them
    (sent_requests). A check of a request waits for the request itself,
    not for what the page draws before it sends it (docs/ui-testing.md,
    section 1, "The request itself")."""
    end = time.time() + scaled(seconds)
    while len(held) < n and time.time() < end:
        page.wait_for_timeout(100)
    return len(held) >= n


def sent_requests(page, method, pattern):
    """The page's requests of method whose URL pattern matches
    (route_matches), from now on, in a list that grows as the page sends
    them, each Playwright's Request (its url, its post_data_json); a
    route of the test's or the server answers them as before. For a
    request that no route of the test's notes: the settings the page
    pushes by itself a second after a sign-in, and the stream's tickets
    (stream_tickets); wait_held waits for the next."""
    sent = []
    page.on("request", lambda r: sent.append(r) if r.method == method and route_matches(pattern, r.url) else None)
    return sent


def stream_tickets(page):
    """The stream's tickets the page asks for from now on, a list that
    grows (sent_requests): taken before a sign-in of the test's own, for
    started_again."""
    return sent_requests(page, "POST", "**/events/ticket")


def started_again(page, seen, before=0, seconds=10):
    """Waits until the page's start after a sign-in of the test's own is
    over, for seconds (scaled): a stream ticket asked for after the before
    first of seen (stream_tickets, taken before the sign-in), and the
    stream open. The page asks for that ticket last, once who is in and
    the user's settings are read and applied (login.js afterLogin,
    loadMeAndPreferences), so that what those reads bring is drawn by
    then: the settings, the notice of the changes not saved. The stream
    open alone is no such moment on a page whose session ended while it
    ran: its stream stays open behind the sign-in card, and a wait for it
    returns at once, before the settings are read (AP SteadyTests v2.8,
    Block 24). A ticket the page asked for before the sign-in, refused and
    sent again after it, is one more to wait past (before + 1)."""
    came, _ = settled(page, lambda: len(seen) > before and page.evaluate("state.eventsOpen"), bool, seconds)
    came = came and burst_in(page, seconds)
    assert came, f"the page started again after the sign-in, its stream open: {len(seen) - before} new ticket(s)"


# TAKEN_KIT notes in window.__uiTaken, from its first run in a document on,
# each answer whose body the page has read, its URL and status, in turn:
# Response's body methods are wrapped, and each notes its answer once the
# body is read, before the page's code that awaited it goes on in the same
# turn; a body that does not parse is read too (failed), and the page's
# code that catches it goes on in the same turn as well. It returns how
# many were noted before, where taken and released count from.
TAKEN_KIT = """() => {
  if (!window.__uiTaken) {
    const taken = (window.__uiTaken = []);
    for (const m of ["text", "json", "arrayBuffer", "blob", "formData"]) {
      const read = Response.prototype[m];
      if (typeof read !== "function") continue;
      Response.prototype[m] = function () {
        const r = this;
        return read.call(r).then((v) => {
          taken.push({ url: r.url, status: r.status });
          return v;
        }, (e) => {
          taken.push({ url: r.url, status: r.status, failed: true });
          throw e;
        });
      };
    }
  }
  return window.__uiTaken.length;
}"""


@contextlib.contextmanager
def taken(page, predicate, seconds=5, **kw):
    """page.expect_response(predicate, **kw) for a block, whose answer it
    gives as .value, and at the block's end a wait, for seconds (scaled), until
    the page has read that answer's body as well (TAKEN_KIT): the answer
    reaches Playwright when its head comes, and the page reads its body
    and goes on with it later, its parts drawing what it brings in that
    turn (app.js apiRequest), so a test's next step that the answer must
    come before overtook it, a told event that the answer then took back
    among them (test_pairing_updates.py). For a block whose answer a check
    of what the page drew, or of what it did not draw, comes after
    (docs/ui-testing.md, section 1, "The answer taken"). An answer of the
    same URL whose body the page reads after the block began counts too.
    Within one document."""
    start = page.evaluate(TAKEN_KIT)
    with page.expect_response(predicate, **kw) as info:
        yield info
    answer = info.value
    assert wait_until(page, "(window.__uiTaken || []).slice(%d).some((a) => a.url === %s)" % (start, json.dumps(answer.url)), seconds), \
        f"the page read the answer of {answer.request.method} {answer.url} within {scaled(seconds):g} s"


def request_taken(page, end, method="GET"):
    """taken for the page's request of method (a GET) whose URL ends with
    end: a block whose end waits until the page has read the answer."""
    return taken(page, lambda r: r.request.method == method and r.url.endswith(end))


# --- a held request let go ------------------------------------------------

# The page's own limit for a request's answer, in ms (waitOf of app.js,
# 20 s for most), by its method and its path as the page asks for it;
# 20 s on a page without it.
PAGE_LIMIT = "([m, p]) => (typeof waitOf === 'function' ? waitOf(m, p) : 20000)"


def page_limit(page, request):
    """How long the page waits for request's answer before it gives up,
    in seconds: its own limit for it (waitOf of app.js), 20 s for most
    requests, longer for a search, a backup or an update."""
    u = urlparse(request.url)
    return page.evaluate(PAGE_LIMIT, [request.method, u.path.lstrip("/") + ("?" + u.query if u.query else "")]) / 1000


def released(page, route, fallback=False, read=True, **answer):
    """Lets a request the test holds go and waits until the page has
    taken its answer: route.fulfill(**answer) where an answer is given,
    route.fallback() to the test's next route with fallback, else
    route.continue_() on to the server; then the answer of that very
    request, and, with read, the page's read of its body (TAKEN_KIT, as
    taken), after which the page's code that awaited it has gone on.
    It waits as long as the page waits for that answer, its own limit
    (page_limit, waitOf of app.js), scaled, not Playwright's default of
    5 s, so that a server a loaded host slows fails the test only where
    it fails the page: a PUT of the settings, let go inside
    expect_response's 5 s, failed test_limits.py beside three go vet
    runs, and the retry's four times the scale passed it (AP SteadyTests
    v1.5, Block 32). A check of what the answer drew, of what it did not
    draw, of what the server holds after it, and a cleanup that must come
    after it, come after released, not after the release alone, which
    returns once the browser has the request on its way. read=False for
    an answer whose body the page does not read. Returns the answer,
    Playwright's Response. Within one document."""
    request = route.request
    what = f"{request.method} {request.url}"
    limit = page_limit(page, request)
    start = page.evaluate(TAKEN_KIT)
    try:
        with page.expect_response(lambda r: r.request == request, timeout=scaled_ms(limit)) as info:
            if answer:
                route.fulfill(**answer)
            elif fallback:
                route.fallback()
            else:
                route.continue_()
    except PlaywrightTimeout:
        raise AssertionError(f"the answer of {what} let go came within {scaled(limit):g} s, the page's own limit for it (waitOf)") from None
    if read:
        assert wait_until(page, "(window.__uiTaken || []).slice(%d).some((a) => a.url === %s)" % (start, json.dumps(info.value.url)), limit), \
            f"the page read the answer of {what} within {scaled(limit):g} s"
    return info.value


def answer_all(held, body="{}", status=200, *, page=None, until=None, why="the answers taken"):
    """Answers every held write with a stub and clears the list: route.fulfill
    with body (a string, or a dict or list sent as JSON; "{}" by default)
    and status (200). With until, a script of the page that page waits to
    turn true afterwards (why says what it shows): a tile whose write is
    over, say. For the routes of a held list a test fulfils alike; a
    single request let go with its answer waited for is released."""
    if not isinstance(body, str):
        body = json.dumps(body)
    for route in held:
        route.fulfill(status=status, content_type="application/json", body=body)
    held.clear()
    if until is not None:
        assert wait_until(page, until, 5), why


def refuse_the_read(page, watch, path, url, words, times=None):
    """Refuses every GET of path from now on, or the first times of them,
    with a 503 that says words, the rest going on, to an earlier route of
    the test's or the server: the read after a write that went through.
    Returns the list of the reads refused."""
    refused = []

    def refuse(route):
        if route.request.method == "GET" and (times is None or len(refused) < times):
            refused.append(route.request.url)
            route.fulfill(status=503, content_type="application/json", body=json.dumps({"error": words}))
        else:
            route.fallback()

    watch.expected.append((url, 503))
    safe_route(page, path, refuse)
    return refused


def assert_saved_but_not_read(page, line_id, saved, words):
    """The line says the change's ok text, then that the list cannot be
    loaded and why, as a success. line_id is the line's id, or, for a line
    that has none, its selector, which starts with "."."""
    selector = line_id if line_id.startswith(".") else "#" + line_id
    line = page.locator(selector)
    want = page.evaluate("([s, e]) => s + ' ' + t('msg.cannotLoad', {error: e})", [saved, words])
    assert wait_until(page, f"document.querySelector({json.dumps(selector)})?.textContent === {json.dumps(want)}", 5), \
        f"the line says the change and why the list is old: {line.text_content()!r}"
    classes = line.get_attribute("class").split()
    assert "ok" in classes and "bad" not in classes, f"as a success: {classes}"


def capability_switch(page, form, cap):
    """The switch of the capability cap (its key) in a role's panel or an
    integration's maximum, by its label in the page's language."""
    label = page.evaluate("(c) => t('cap.' + c)", cap)
    return form.locator(".switch").filter(has=page.locator(".switch-label", has_text=re.compile("^" + re.escape(label) + "$")))


# The values of a field in the objects that the page's parts are drawn from:
# Preact keeps the tree it drew with the element it rendered into (__k).
DRAWN_FROM = """(field) => {
  const found = [];
  const look = (v) => {
    if (!v || typeof v !== 'object') return;
    for (const [prop, x] of Object.entries(v.props || {})) {
      if (prop !== 'children' && x && typeof x === 'object' && Object.hasOwn(x, field)) found.push([x.name || x.key || '', x[field]]);
    }
    for (const k of [].concat(v.__k || [])) look(k);
  };
  for (const el of document.querySelectorAll('*')) if (el.__k) look(el.__k);
  return found;
}"""


def drawn_from(page, field):
    """[name or key, value] of each object with field that a part is drawn
    from now, an entry of a store among them: what the page holds of an
    answer and no element says."""
    return page.evaluate(DRAWN_FROM, field)


# The page's poll timer cleared, the one it runs, and handed back.
CLEAR_POLL = "(() => { const t = state.pollTimer; clearInterval(t); return t; })()"


class PollHold:
    """The page's poll as held_poll holds it: timer is the poll's timer
    it cleared last, which the hold's end finds the page's still."""

    def __init__(self, page):
        self.page = page
        self.timer = page.evaluate(CLEAR_POLL)

    def again(self):
        """Holds the poll again where the page has started it anew since
        the hold last cleared it, as Rooms shown from another page does
        (homeShown of app.js; AP ServerLimits, D17-A), and reports whether
        it had: the page's timer another than the one held."""
        timer = self.page.evaluate(CLEAR_POLL)
        anew, self.timer = timer != self.timer, timer
        return anew


@contextlib.contextmanager
def held_poll(page):
    """The page's poll held for the with block: its timer cleared, and
    started again at the end (startPolling()), for a test that measures
    what the page does by itself, which a poll would change (docs/ui-
    testing.md, section 1). Whatever calls startPolling() meanwhile ends
    the hold unseen: applySettings() (a setting changed, expert mode, a
    sign-in), the poll's field, a sign-out, Rooms shown from another page.
    So a block that ends without an error of its own fails where the
    timer is no longer the one the hold cleared; a block that shows Rooms
    from another page holds the poll again after it with the hold it is
    given, again(), which says whether the page started it anew."""
    hold = PollHold(page)
    try:
        yield hold
        now = page.evaluate("state.pollTimer")
        assert now == hold.timer, f"the page's poll stayed held: something started it again meanwhile (timer {hold.timer}, now {now})"
    finally:
        if not page.is_closed():
            page.evaluate("startPolling()")


# --- a timed state held ---------------------------------------------------

# The page's timers that held_timers holds, by kind, each with what the
# page shows or sends while it runs:
# - copied: the page's bubble, "Copied" at a copy control or any other,
#   taken away 1400 ms after it shows (showBubble of components.js, which
#   copied() calls, bubbleState.timer);
# - toast: the messages at the page's foot, each gone once read where it
#   has a time (showToast of components.js, shared/toaststore.ts), held by
#   the parts (MassimoParts.toast.hold);
# - push: the settings' push to the server, sent 1 s after a change or
#   the end of a sign-in that held it (schedulePreferences of login.js,
#   prefsSync.timer);
# - minute and window, the parts' clock (CLOCK): the page's minute, raised a
#   minute after the last from the page's load on, which the ages and the
#   log's time range follow, and an open window's next warning or alert
#   time, at which every problem list that names the window, the tiles',
#   the header's and a Cube's, is drawn again (shared/clock.ts minuteNow,
#   windowNow, clockTick; the server's window times come 5 and 10 minutes
#   after the set's start, docs/ui-testing.md, section 1).
TIMED = ("copied", "toast", "push", "minute", "window")

# The parts' clock, the kinds of TIMED a test that counts what the page
# draws by itself holds while it counts (held_timers(page, *CLOCK)).
CLOCK = ("minute", "window")

# The hold, in the page: an observer of the classes and of the children
# clears the timer of the bubble shown, once the page has set it (a bubble
# shown anew writes its text, though its class may not change); the
# push's timer is cleared as the page sets it, the push noted as due. The
# page's own code is not changed: a later copy, a push taken by a sign-in
# go as they do, and a bubble still goes at a scroll that moves its
# control or once the control has left the page. The messages' times and
# the parts' clock are held by the parts themselves (MassimoParts.toast,
# MassimoParts.clock), whose timers are their own: a message added later
# is held too, and closed by its × it goes; a clock's timer runs, and its
# raise is noted, not made.
HOLD_TIMED = """(kinds) => {
  const k = window.__uiTest || (window.__uiTest = {});
  if (k.timed) throw new Error("held_timers: a hold is on already");
  const clock = kinds.filter((x) => x === "minute" || x === "window");
  if (clock.length && !MassimoParts.clock.hold(clock)) throw new Error("held_timers: the parts' clock is held already");
  const h = k.timed = { kinds, clock, observer: null, toasts: null, due: false };
  const sweep = () => {
    if (kinds.includes("copied") && bubbleState.el && !bubbleState.el.classList.contains("hidden") && bubbleState.timer) {
      clearTimeout(bubbleState.timer);
      bubbleState.timer = 0;
    }
  };
  sweep();
  if (kinds.includes("toast")) h.toasts = MassimoParts.toast.hold();
  if (kinds.includes("copied")) {
    h.observer = new MutationObserver(sweep);
    h.observer.observe(document.documentElement, { subtree: true, childList: true, attributes: true, attributeFilter: ["class"] });
  }
  if (kinds.includes("push")) {
    if (prefsSync.timer) {
      clearTimeout(prefsSync.timer);
      h.due = true;
    }
    Object.defineProperty(prefsSync, "timer", { configurable: true,
      get: () => (h.due ? -1 : null),
      set: (t) => {
        if (t) clearTimeout(t);
        h.due = !!t;
      } });
  }
}"""

# The hold's end: what it held goes at once, as its timer would have by
# then: the bubble taken away, the messages that have a time gone, a push
# that came due sent, the minute and the window's time raised where they
# came due.
END_TIMED = """() => {
  const k = window.__uiTest || {};
  const h = k.timed;
  if (!h) return false;
  k.timed = null;
  if (h.observer) h.observer.disconnect();
  if (h.clock.length) MassimoParts.clock.release();
  if (h.kinds.includes("copied")) hideBubble();
  if (h.toasts) {
    h.toasts();
    MassimoParts.toast.clear();
  }
  if (h.kinds.includes("push")) {
    Object.defineProperty(prefsSync, "timer", { configurable: true, writable: true, value: null });
    if (h.due) prefsSync.timer = setTimeout(pushPreferences, 0);
  }
  return true;
}"""


@contextlib.contextmanager
def held_timers(page, *kinds):
    """The page's timed states of kinds (TIMED) held for the with block:
    the bubble, "Copied" at a copy control (copied), the messages at the
    page's foot (toast) and the settings' push (push) stay or wait until
    the block ends, not
    until a product timer that a slow runner, or the retry's trace, outlasts:
    "Copied" fades after 1400 ms, which a copy, a page shown again and its
    reads did not fit in (test_maint_updates.py, AP SteadyTests, Block
    13). The parts' clock (CLOCK: minute, window) waits too, for a test
    that counts what the page draws by itself: an open window's warning
    time, which comes at a moment the test does not choose, drew the
    problem lists three times in test_unsaved.py's second of nothing
    (AP SteadyTests v1.5, Block 32). Nothing else of the page stops: a
    later copy, a × on a message, a push a sign-in takes go as they do,
    and MassimoParts.minute() still raises the minute at once. At the end what it held goes at once, as its timer
    would have by then. It holds within one document, as a mark does: a
    block whose page was loaded anew meanwhile fails at its end, and a hold
    already on fails."""
    unknown = [k for k in kinds if k not in TIMED]
    if unknown or not kinds:
        raise ValueError(f"held_timers holds {', '.join(TIMED)}, not {', '.join(unknown) or 'nothing'}")
    page.evaluate(HOLD_TIMED, list(kinds))
    try:
        yield
    except BaseException:
        if not page.is_closed():
            page.evaluate(END_TIMED)
        raise
    assert page.evaluate(END_TIMED), f"the page's {', '.join(kinds)} held until the end: its document was loaded anew meanwhile"


def start_pushed(page, seconds=5):
    """Whether, within seconds (scaled), the server holds the settings the
    page's start leaves it with: no push waits, and the page knows what
    the server holds (prefsSync of login.js). A page whose user the server
    holds no settings of, as the page fixture's after clear_preferences,
    sends the browser's by itself a second after it read the preferences,
    a preference more on the server; one the server holds settings of took
    them, and waits for nothing. A test that compares two readings of what
    the server holds, or whose own change is to be a push of its own,
    waits for this first (docs/ui-testing.md, section 1; AP SteadyTests
    v1.10, Block 49)."""
    return wait_until(page, "!prefsSync.timer && !!prefsSync.held.ui", seconds)


def pushes_done(page):
    """Waits until no push of the settings waits or is under way."""
    assert wait_until(page, "!prefsSync.timer && !prefsSync.keys.size && !prefsSync.sending.ui.length && "
                            "!prefsSync.sending.schemes.length", 5), "the pushes are done"


# --- the stream held ------------------------------------------------------

# The hold of the stream, in the page (PAGE_KIT's k.held): from now on the
# server's events wait at the page's listeners until RELEASE_STREAM.
HOLD_STREAM = """() => {
  const k = window.__uiTest;
  if (!k || !k.release) throw new Error("held_stream: the page has no kit (PAGE_KIT)");
  if (k.held) throw new Error("held_stream: a hold is on already");
  k.held = [];
}"""
# Its end: what was held is handed on at once, in order; -1 where no hold
# was on, the document loaded anew meanwhile.
RELEASE_STREAM = "() => { const k = window.__uiTest; return k && k.held ? k.release() : -1; }"


@contextlib.contextmanager
def held_stream(page):
    """The server's events held at the page's listeners for the with
    block, for a test that counts what the page draws or reads by itself:
    the server sends events of its own, at a moment the test does not
    choose, which the page draws or reads on as it should, such as the
    config event of a follow-up's re-read of a C line, up to six minutes
    after a configuration write, an earlier file's among them
    (internal/server/followup.go): the config event of a re-read after
    test_pairing.py's copy into the virtual thermostat's room drew its
    form in test_unsaved.py's second of nothing (AP SteadyTests v1.10,
    Block 52); or the structure check's "done" line, two minutes after a
    pairing or a removal, which lifts a list of a full page, the log's
    200, past what a reload brings (test_log_filters, AP SteadyTests v2.4,
    Block 15). The stream stays open and every event is recorded as it
    comes (Stream, its held true until it is handed on); events a test
    dispatches, its probes among them, go as they do. At the end the held
    events go to the page's listeners at once, in order, but those of a
    stream the page closed meanwhile (held "dropped"). It holds within
    one document, as a mark does: a block whose page was loaded anew
    meanwhile fails at its end, and a hold already on fails."""
    page.evaluate(HOLD_STREAM)
    try:
        yield
    except BaseException:
        if not page.is_closed():
            page.evaluate(RELEASE_STREAM)
        raise
    assert page.evaluate(RELEASE_STREAM) >= 0, "the page's stream held until the end: its document was loaded anew meanwhile"


# --- what the page reads and what its stream brings -------------------

# The one place where a test reads or writes the rooms and the devices of
# the view shown: once the page's scripts are in, state.rooms and
# state.unlisted are those of viewOf() (the Cube chosen, state.serial, or
# the apartment chosen, "apt:<uid>"), and state.roomsOf is that view once
# its rooms are read, null before. The page itself keeps them per view
# (app.js roomsOfCube).
STATE_ACCESS = """document.addEventListener("DOMContentLoaded", () => {
  if (typeof state === "undefined" || typeof roomsOfCube !== "function") return;
  Object.defineProperties(state, {
    rooms: { configurable: true, get: () => roomsOfCube(viewOf()), set: (v) => { cubeData(viewOf()).rooms = v; } },
    unlisted: { configurable: true, get: () => unlistedOfCube(viewOf()), set: (v) => { cubeData(viewOf()).unlisted = v; } },
    roomsOf: { configurable: true, get: () => (cubeLoaded(viewOf()) ? viewOf() : null) },
  });
});"""

# PAGE_KIT is put into every page of the page fixture before the page's
# own scripts (conftest.py). It wraps the page's EventSource, so that
# every event the page's listeners take is recorded in
# window.__uiTest.events, in order, the server's and those a test
# dispatches, each with whether it is trusted (the server's) and how many
# times the page handed it to MassimoParts.log.event (Stream reads them); and,
# once the page's scripts are in,
# its MassimoParts.log.event, which isolate_log can have keep the server's lines
# out and wait_log_live probes. The page itself is not changed: app.js
# calls the log's event through window.MassimoParts at each event. Every
# stream also reads the rooms again after the server's state and config
# events of a device in window.__uiTest.keep (Reads.keep), once the page's
# own listeners have drawn the event; kept counts those reads. While
# held_stream holds the stream, the server's events wait for its end
# before the page's listeners and those reads. An event a test dispatches
# on the stream without a cube_serial is one of the Cube chosen, as each
# of a Cube's events names its Cube (GET /api/v1/events), but for the
# server's own kinds (app.js SERVER_KINDS), which name none.
PAGE_KIT = """(() => {
  const k = window.__uiTest = { events: [], streams: 0, fromServer: false, isolated: false, probes: 0, probed: 0, appends: 0,
    keep: new Set(), kept: 0, held: null };
  const Real = window.EventSource;
  if (!Real) return;
  const add = EventTarget.prototype.addEventListener;
  const remove = EventTarget.prototype.removeEventListener;
  const wrapped = new WeakMap();
  const seen = new WeakMap();
  const record = (es, ev, logged, held = false) => {
    let r = seen.get(ev);
    if (!r) {
      const data = typeof ev.data === "string" ? ev.data : null;
      r = { n: k.events.length, kind: ev.type, id: ev.lastEventId || "", data, server: ev.isTrusted, stream: es.__uiStream || 0,
        logged: 0, probe: !!data && data.includes('"__probe"'), t: Math.round(performance.now()), held: false };
      seen.set(ev, r);
      k.events.push(r);
    }
    r.logged += logged;
    r.held = held;
  };
  // While held_stream holds the stream (k.held a list), a server's event
  // is not handed to a listener: the handing on is queued for the hold's
  // end (RELEASE_STREAM), recorded as held where it is the page's.
  const hold = (es, ev, handOn, page) => {
    if (!k.held || !ev.isTrusted) return false;
    if (page) record(es, ev, 0, true);
    k.held.push({ es, ev, handOn });
    return true;
  };
  k.release = () => {
    const held = k.held || [];
    k.held = null;
    for (const { es, ev, handOn } of held) {
      if (es.readyState === Real.CLOSED) {
        const r = seen.get(ev);
        if (r) r.held = "dropped"; // the page closed its stream meanwhile, which would have taken it before
        continue;
      }
      try {
        handOn();
      } catch (e) {
        setTimeout(() => { throw e; }, 0); // a listener's error, as the page would have met it
      }
    }
    return held.length;
  };
  const readKept = function (ev) {
    if (hold(this, ev, () => readKept.call(this, ev), false)) return;
    if (!ev.isTrusted || !k.keep.size || typeof loadRooms !== "function") return;
    let device;
    try {
      device = JSON.parse(ev.data).device;
    } catch {
      return;
    }
    if (!k.keep.has(device)) return;
    k.kept++;
    setTimeout(() => loadRooms().catch(() => {}), 0);
  };
  class Watched extends Real {
    constructor(url, opts) {
      super(url, opts);
      this.__uiStream = ++k.streams;
      for (const kind of ["open", "error"]) add.call(this, kind, (ev) => record(this, ev, 0));
      for (const kind of ["state", "config"]) add.call(this, kind, readKept);
    }
    addEventListener(type, fn, opts) {
      if (typeof fn !== "function") return add.call(this, type, fn, opts);
      let w = wrapped.get(fn);
      if (!w) {
        w = function (ev) {
          if (hold(this, ev, () => w.call(this, ev), true)) return;
          const was = k.fromServer;
          const appends = k.appends;
          k.fromServer = ev.isTrusted;
          try {
            return fn.call(this, ev);
          } finally {
            k.fromServer = was;
            record(this, ev, k.appends - appends);
          }
        };
        wrapped.set(fn, w);
      }
      return add.call(this, type, w, opts);
    }
    removeEventListener(type, fn, opts) {
      return remove.call(this, type, wrapped.get(fn) || fn, opts);
    }
    dispatchEvent(ev) {
      if (ev instanceof MessageEvent && typeof ev.data === "string" && typeof state !== "undefined" && state.serial &&
          !(typeof SERVER_KINDS !== "undefined" && SERVER_KINDS.has(ev.type))) {
        const data = JSON.parse(ev.data);
        if (data && typeof data === "object" && !Array.isArray(data) && !("cube_serial" in data)) {
          ev = new MessageEvent(ev.type, { data: JSON.stringify({ ...data, cube_serial: state.serial }), lastEventId: ev.lastEventId });
        }
      }
      return super.dispatchEvent(ev);
    }
  }
  window.EventSource = Watched;
  document.addEventListener("DOMContentLoaded", () => {
    const log = window.MassimoParts && window.MassimoParts.log;
    if (!log || typeof log.event !== "function") return;
    const append = log.event;
    log.event = function (ev) {
      if (ev && ev.__probe) {
        k.probed = ev.__probe;
        return;
      }
      k.appends++;
      if (k.isolated && k.fromServer) return;
      return append.apply(this, arguments);
    };
  });
})();"""

# The guard's problems of each page (report_to), where safe_route says
# what a route handler of the test's raised.
_PROBLEMS = weakref.WeakKeyDictionary()


def report_to(page, problems):
    """Has safe_route add what a route handler of the test's raised on
    page to problems, the guard's (conftest.py's page fixture)."""
    _PROBLEMS[page] = problems


def report(page, problem):
    """A problem of a route handler's for the guard of page, printed at
    once as well: the test may fail on its own before the guard looks
    (conftest.py adds the guard's problems to such a failure)."""
    print("ui-test: " + problem, file=sys.stderr)
    if page in _PROBLEMS:
        _PROBLEMS[page].append(problem)


def safe_route(page, pattern, handler):
    """page.route with handler, the one place that lets go a request the
    page no longer waits for. Where the handler meets Playwright's Error,
    the request is aborted: where the page closed with the request on
    its way, or the request was answered already, the abort fails as
    well and that is all, since neither is the test's; where the abort
    goes through, the page still waited for it (the server did not
    answer route.fetch(), say), and that goes to the guard's problems,
    which fail the test. Anything else the handler raises (a failed
    assertion, a typo) is the test's too: Playwright would only print it,
    so it goes to the guard's problems and the request is aborted, so
    that the page does not wait for it. Returns the handler as routed:
    a removal of this one route takes it (page.unroute(pattern, routed),
    unhold's handler), never the handler given, which was never routed
    and whose removal removes nothing, the route left on the page; or it
    names the pattern alone (test_settings.py's
    test_a_route_is_removed_by_what_safe_route_returned)."""

    def routed(route):
        try:
            handler(route)
        except Error as e:
            try:
                route.abort()
            except Error:
                return  # the page closed, or the request was answered
            first = (str(e).splitlines() or [""])[0]  # without Playwright's call log
            report(page, f"the route of {pattern} met {first}; the request was aborted")
        except Exception as e:  # noqa: BLE001 - reported to the guard, not swallowed
            report(page, f"the route of {pattern} raised {type(e).__name__}: {e}")
            try:
                route.abort()
            except Error:
                pass

    page.route(pattern, routed)
    return routed


class Refusal:
    """A route on pattern that counts every request of method in `sent` and
    answers the next `armed` ones with status and {"error": error} (a 401
    unauthorized unless asked otherwise); the others go to the server, or are
    answered by answer, a route's handler. match narrows the requests of the
    method that count to those it accepts. The test sets `armed` again whenever
    the next ones are to be refused: a save the server does not take, and the
    one after it that it does. With watch the status is listed there as
    expected (the browser writes a refused request to the console, which the
    guard fails else)."""

    def __init__(self, page, pattern, method, armed=1, answer=None, match=None, status=401, error="unauthorized", watch=None):
        self.method = method
        self.match = match
        self.sent = []
        self.armed = armed
        self.answer = answer
        self.status = status
        self.error = error
        if watch is not None:
            watch.expected.append((pattern.lstrip("*"), status))
        safe_route(page, pattern, self.handle)

    def handle(self, route):
        if route.request.method != self.method or (self.match and not self.match(route.request)):
            route.continue_()
            return
        self.sent.append(route.request.url)
        if self.armed > 0:
            self.armed -= 1
            route.fulfill(status=self.status, content_type="application/json", body=json.dumps({"error": self.error}))
        elif self.answer:
            self.answer(route)
        else:
            route.continue_()


def message_line(page):
    """The page's message line, "" while it is hidden."""
    return page.evaluate("(() => { const m = document.getElementById('message'); return !m || m.classList.contains('hidden') ? '' : m.textContent; })()")


def stub_for_life(page, pattern, answer="[]", status=200, handler=None):
    """pattern answered, by safe_route, for the page's whole life: answer, a
    JSON text or a value sent as JSON, with status, or a route handler of the
    test's in place of both. The route is never removed: the page and its
    context are the test's own (conftest.py's page and new_context, function
    scoped), closed once its guard has looked, which takes the route off.
    For a stub of what the server does not have, a user or an integration
    that only the test knows. Removed at the test's end, it would
    let through a read of the page's that is still on its way, and that read
    meets the server's 404, which the browser writes to the console and the
    guard fails: a panel the test leaves open reads its data as it opens, a
    frame after the click, and again at each read of its list, at moments no
    wait of the test ends (docs/ui-testing.md, "A stub for the page's whole
    life"). A test that needs the server's own answer again takes a route of
    its own, closes the panel that reads it, calls answered, and only then
    removes the route: a panel left open reads again at every read of the
    users, which answered does not cover. The route as safe_route returns
    it, for a test that answers a request of its own beside it."""
    def serve(route):
        route.fulfill(status=status, content_type="application/json", body=answer if isinstance(answer, str) else json.dumps(answer))

    return safe_route(page, pattern, handler or serve)


CUBES = "**/api/v1/cubes"
# The page's read of the chosen Cube's rooms (fetchRooms of app.js), the
# pattern Reads.device and Reads.room tell it by.
ROOMS = "**/api/v1/cubes/*/rooms?devices=all"
# A read of the chosen Cube's rooms, as fetchRooms of app.js sends it: a
# pattern of Reads.clear that matches it forgets the devices kept and
# the devices and rooms told.
ROOMS_READ = "http://127.0.0.1/api/v1/cubes/KEQ0000100/rooms?devices=all"


def route_matches(pattern, url):
    """Whether a route's pattern matches url: a compiled regex where it
    finds it, a glob where it matches the whole of it, * within a path's
    segment and ** across them."""
    if isinstance(pattern, re.Pattern):
        return pattern.search(url) is not None
    parts = re.split(r"(\*\*|\*)", pattern)
    return re.fullmatch("".join(".*" if p == "**" else "[^/]*" if p == "*" else re.escape(p) for p in parts), url) is not None


def configured_only(cubes):
    """GET /api/v1/cubes without the Cubes found on the network."""
    return [c for c in cubes if c.get("configured") is not False]


def found_only(cubes):
    """GET /api/v1/cubes with the Cubes found on the network alone: the
    list gives no Cube the server serves."""
    return [c for c in cubes if c.get("configured") is False]


def _told_merged(told, fields):
    """fields told after those in told: each in place of its value told
    before, a state's or sources' fields beside those told before."""
    for k, v in fields.items():
        v = json.loads(json.dumps(v))  # a copy: the test may change its own afterwards
        if k in ("state", "sources") and isinstance(v, dict) and isinstance(told.get(k), dict):
            told[k] = dict(told[k], **v)
        else:
            told[k] = v


def _told_into(entry, fields):
    """The fields told put into an entry of the rooms' read: a state's
    fields into its state, any other in place of the entry's own; None
    takes a field out (state None the state)."""
    for k, v in fields.items():
        if k == "state" and isinstance(v, dict):
            st = dict(entry.get("state") or {})
            for sk, sv in v.items():
                if sv is None:
                    st.pop(sk, None)
                else:
                    st[sk] = json.loads(json.dumps(sv))
            entry["state"] = st
        elif v is None:
            entry.pop(k, None)
        else:
            entry[k] = json.loads(json.dumps(v))


class Reads:
    """The page's own reads answered with the server's data and what the
    test put in (D13-A of AP TestInfrastructure). The page takes its data
    anew from every read: its poll, every 10 s by default, and the reads
    that events and actions start (loadCubes, loadRooms, refresh), so
    data a test put into the page alone, into `state` or by an event, is
    gone at the next one. What a test tells this is in the server's
    answer from then on: every GET of the pattern is answered with the
    server's answer, changed by each change told for it in turn, until
    the test clears it or its page closes. The test then shows it by a
    read of the page's own, such as loadCubes(); other methods than GET
    go on to the test's other routes or the server. One per page
    (reads_of), the fixture reads of conftest.py; it holds its page
    weakly, so that the page's entry in reads_of goes with the page."""

    def __init__(self, page):
        self._page = weakref.ref(page)
        self.changes = {}  # pattern: [the changes told, in turn]
        self.routed = {}  # pattern: the handler as routed
        self.cubes = {}  # serial: the fields told for the Cube
        self.found_cubes = {}  # serial: a found Cube's whole entry
        self.kept = set()  # the devices kept (keep), by radio address
        self.devices = {}  # radio address: {"like": a copy's source, "fields": told} (device)
        self.rooms = {}  # room id: the fields told for its entry (room)

    @property
    def page(self):
        """The page, None once it is gone."""
        return self._page()

    def change(self, pattern, fn):
        """Every GET of pattern from now on answered with fn(the answer
        so far), the server's JSON with the changes told before; fn may
        change it in place and returns it. The same function told again
        for the pattern is applied once (a new lambda is another). A read
        that the patterns of several changes match takes each of them, by
        the order their patterns were first told: of two routes that match
        a request, Playwright runs the later one alone, which answers it."""
        if pattern not in self.changes:
            self.changes[pattern] = []
            self.routed[pattern] = safe_route(self.page, pattern, lambda route: self._answer(pattern, route))
        if fn not in self.changes[pattern]:
            self.changes[pattern].append(fn)

    def _answer(self, pattern, route):
        if route.request.method != "GET":
            route.fallback()
            return
        answer = route.fetch()
        if not answer.ok:
            route.fulfill(response=answer)
            return
        text = answer.text()
        body = json.loads(text) if text else None
        url = route.request.url
        for p, fns in list(self.changes.items()):
            if p != pattern and not route_matches(p, url):
                continue
            for fn in list(fns):
                body = fn(body)
        # the server's own headers, its Date among them, which the page
        # takes the server's clock from; the length is the new body's
        headers = {k: v for k, v in answer.headers.items() if k.lower() != "content-length"}
        route.fulfill(status=answer.status, headers=headers, body=json.dumps(body))

    def clear(self, pattern=CUBES):
        """The reads of pattern answered by the server alone again, what
        was told for them forgotten; a pattern that the rooms' read
        matches forgets the devices kept (keep) and the devices and rooms
        told (device, room) as well."""
        if pattern == CUBES:
            self.cubes.clear()
            self.found_cubes.clear()
        self.changes.pop(pattern, None)
        routed = self.routed.pop(pattern, None)
        page = self.page
        if routed is not None and page is not None and not page.is_closed():
            page.unroute(pattern, routed)
        if route_matches(pattern, ROOMS_READ):
            self.devices.clear()
            self.rooms.clear()
        if self.kept and route_matches(pattern, ROOMS_READ):
            self.kept.clear()
            if page is not None and not page.is_closed():
                page.evaluate("() => window.__uiTest.keep.clear()")

    def keep(self, rf):
        """The device rf kept as the test told it to the rooms' read: from
        now on, after each state or config event of rf that the server
        sends, which brings the device as the server has it, the page
        reads its rooms again, so that what was told is drawn again. The
        server sends them by itself, at its poll after an earlier write
        and at a follow-up's re-read of a C line, and a test cannot time
        them. Every stream of the page does it, a reopened one too
        (PAGE_KIT), once the page's own listeners have drawn the event;
        an event a test dispatches starts no read. It holds within one
        document, as a Stream's mark: a reload forgets it, and the test
        keeps again after it; clear of the rooms' read forgets it."""
        self.kept.add(rf)
        self.page.evaluate("(rf) => { window.__uiTest.keep.add(rf); }", rf)

    def device(self, rf, like=None, **fields):
        """The device rf's entry in the rooms' read (ROOMS) with fields in
        it from now on, beside those told for it before, each in place of
        its value told before: state's fields into the device's state, any
        other in place of the entry's own, a None taking a field out (state
        None the state, until None a holiday's end); the device kept
        (keep), so that what is told comes back after the server's own
        state and config events of it, which bring it as the server has
        it, and after any read of the page's own. With like, a device the
        server does not list: a copy of the server's entry of like, at the
        end of the devices of its room, or of the room room_id among fields
        names. The page shows it at its next read of the rooms: the test
        reads them (loadRooms()) or puts the same into the page itself (the
        state event under test, say). A check after it waits (wait_until),
        since keep's read brings it back a moment after such an event has
        drawn the server's."""
        told = self.devices.setdefault(rf, {"like": None, "fields": {}})
        if like is not None:
            told["like"] = like
        _told_merged(told["fields"], fields)
        self.change(ROOMS, self._rooms_told)
        self.keep(rf)

    def room(self, rid, **fields):
        """The room rid's entry in the rooms' read (ROOMS) with fields in it
        from now on, beside those told before, each in place of its value
        told before, a None taking a field out: its presets (eco_temp,
        comfort_temp), its thermostat, and sources, those of its virtual
        wall thermostat (setpoint: the thermostats whose setpoint it shows,
        None for none), beside the sources told before. The room's
        thermostats and its virtual wall thermostat, as the page has them,
        kept (keep), so that what is told of them stays drawn after the
        server's own events of them: without fields, room keeps them
        alone. The page shows it at its next read, as device says."""
        if fields:
            _told_merged(self.rooms.setdefault(rid, {}), fields)
            self.change(ROOMS, self._rooms_told)
        for rf in self.page.evaluate("""(rid) => { const r = state.rooms.find((x) => x.id === rid);
          return !r ? [] : r.devices.filter(isThermostat).map((d) => d.rf_address).concat(r.vwt ? [r.vwt.rf_address] : []); }""", rid):
            self.keep(rf)

    def age(self, rid, seconds, already=False):
        """How old the values of the room rid's devices are, its virtual
        wall thermostat's among them, told: every time their entries in
        the rooms' read say a value came (received), seconds before the
        page's now, the devices kept (device). The server received the
        fake Cube's values when it connected, at its set's start, and the
        page counts their age from then, so without it an age grows with
        the run, "≥ 17 Min." seventeen minutes in, and with it the width
        of what shows it (AP SteadyTests v1.1, Block 14). already makes
        them values that were there when the server connected, which the
        page marks "≥": the Cube's observed_since told a second before
        them, beside the Cube's other fields told (cube); else an hour
        before them. The page reads the Cubes and the rooms at once;
        returns the age as the page says it (fmtAge of app.js), which a
        check waits for, a look at a time: a server's own event of a
        device draws its own age until keep's read is answered."""
        at, since, rfs = self.page.evaluate("""([rid, s, already]) => {
          const r = state.rooms.find((x) => x.id === rid);
          const at = Date.now() - s * 1000;
          return [new Date(at).toISOString(), new Date(at - (already ? 1000 : 3600e3)).toISOString(),
                  r.devices.concat(r.vwt ? [r.vwt] : []).map((d) => [d.rf_address, Object.keys(d.received || {})])];
        }""", [rid, seconds, already])
        serial = self.page.evaluate("state.serial")
        self.cube(serial, **dict(self.cubes.get(serial, {}), observed_since=since))
        for rf, fields in rfs:
            if fields:
                self.device(rf, received={f: at for f in fields})
        self.page.evaluate("() => { loadCubes(); loadRooms(); }")
        return self.page.evaluate("([at, already]) => fmtAge(Date.parse(at), already)", [at, already])

    def _rooms_told(self, rooms):
        rooms = rooms if isinstance(rooms, list) else []
        listed = {d.get("rf_address"): d for r in rooms for d in r.get("devices") or []}
        # the copies first, each of the server's entry of its source
        for rf, told in self.devices.items():
            src = listed.get(told["like"])
            if rf in listed or src is None:
                continue
            copy = json.loads(json.dumps(src))
            copy["rf_address"] = rf
            rid = told["fields"].get("room_id", src.get("room_id"))
            room = next((r for r in rooms if r.get("id") == rid), None)
            if room is not None:
                room["devices"] = (room.get("devices") or []) + [copy]
        for r in rooms:
            for d in r.get("devices") or []:
                told = self.devices.get(d.get("rf_address"))
                if told:
                    _told_into(d, told["fields"])
            fields = dict(self.rooms.get(r.get("id")) or {})
            sources = fields.pop("sources", None)
            _told_into(r, fields)
            if sources:
                for v in r.get("devices") or []:
                    if v.get("virtual"):
                        v["sources"] = dict(v.get("sources") or {})
                        _told_into(v["sources"], sources)
        return rooms

    def cube(self, serial, **fields):
        """The server's entry of the Cube serial in GET /api/v1/cubes with
        fields in it, from now on, in place of those told for it before;
        without fields, the server's own entry again."""
        self._told_cubes()
        self.cubes[serial] = fields

    def found(self, cube):
        """A Cube found on the network in GET /api/v1/cubes from now on, in
        place of the server's entry of its serial: a server that found a
        Cube lists it from then on, once per serial."""
        self._told_cubes()
        self.found_cubes[cube["serial"]] = cube

    def _told_cubes(self):
        self.change(CUBES, self._cubes_told)  # once, beside other changes of the list

    def _cubes_told(self, cubes):
        listed = [dict(c, **self.cubes.get(c.get("serial"), {})) for c in cubes if c.get("serial") not in self.found_cubes]
        return listed + list(self.found_cubes.values())


_READS = weakref.WeakKeyDictionary()


def reads_of(page):
    """The page's Reads, made at the first call: a helper that has the
    page alone reaches the one its test holds."""
    if page not in _READS:
        _READS[page] = Reads(page)
    return _READS[page]


class Stream:
    """The page's event stream as the page took it (PAGE_KIT): every
    event its listeners handled, the server's and those a test
    dispatched, in order, each recorded once the page's listener has run.
    A mark says "from now on"; wait returns the first event from a mark
    that matches and skips the rest, and on a timeout says what did come
    since the mark. A mark holds within one document: a reload starts
    the record again, and the test marks again after it. The probes of
    wait_log_live are left out. The fixture stream of conftest.py."""

    def __init__(self, page):
        self.page = page

    def mark(self):
        """From now on: the number of events recorded so far."""
        return self.page.evaluate("window.__uiTest.events.length")

    def since(self, mark=0):
        """The events recorded since mark, as dicts: n (its place in the
        record), kind, id, data (the event's JSON), server (the event's
        isTrusted: true for what the server sent and for the browser's own
        open and error, false for what a test dispatched), stream (the
        page's stream it came on, counted from 1), logged (how many times
        the page handed it to MassimoParts.log.event, those isolate_log keeps out
        of the log among them), t (the page's milliseconds), held (true
        while held_stream holds it from the page's listeners, "dropped"
        where its stream closed before the hold's end)."""
        events = self.page.evaluate("(m) => window.__uiTest.events.slice(m)", mark)
        for e in events:
            try:
                e["data"] = json.loads(e["data"]) if e.get("data") else None
            except ValueError:
                pass  # not JSON: the text as it came
        return [e for e in events if not e["probe"]]

    def wait(self, what, kind, match=None, mark=0, server=None, seconds=5):
        """The first event of kind since mark for which match(data) holds
        (any where match is None), trusted or dispatched by a test where
        server says which (true for the server's), what naming it, within
        seconds (scaled); on a timeout an AssertionError with the events
        that came since the mark, or LookThrew where the last look at them
        threw (looked)."""
        end = time.time() + scaled(seconds)
        cursor = mark
        while True:
            got, err = looked(self.page, lambda: self.since(cursor))
            for e in got or ():
                cursor = e["n"] + 1
                if e["kind"] == kind and (server is None or e["server"] == server) and (match is None or match(e["data"])):
                    return e
            if time.time() >= end:
                if err is not None:
                    raise gave_up(f"{what}: Stream.wait", seconds, err) from err
                break
            self.page.wait_for_timeout(100)
        seen = self.since(mark)
        shown = ", ".join(describe_event(e) for e in seen[-20:])
        raise AssertionError(f"{what}: no {kind} event within {scaled(seconds):g} s; {len(seen)} since the mark{': ' if seen else ''}{shown}")


def describe_event(e):
    """An event of Stream in a few words: its kind, its device where it
    has one, and who sent it, with whether held_stream held it."""
    data = e.get("data")
    device = data.get("device") if isinstance(data, dict) else None
    held = {True: "held", "dropped": "held, dropped"}.get(e.get("held"))
    return " ".join(x for x in (e["kind"], device, "(server" + (", " + held if held else "") + ")" if e["server"] else "(test)") if x)


# The probe of wait_log_live: a state event without a state, which the
# page's state listener hands to MassimoParts.log.event once the stream's first
# 1.5 s are over, and PAGE_KIT's wrapper takes out before the log.
LOG_PROBE = """() => {
  const k = window.__uiTest;
  if (!k || !state.events) return false;
  const n = ++k.probes;
  state.events.dispatchEvent(new MessageEvent("state", { data: JSON.stringify({ kind: "state", __probe: n }) }));
  return k.probed === n;
}"""


def wait_log_live(page, seconds=5):
    """Waits until the log takes the stream's state events, for seconds
    (scaled, by wait_until): the page leaves a stream's first 1.5 s out
    of the log, the burst of states a connection starts with, and again
    after a resync (app.js, connectEvents). A probe, which the log never
    shows, is sent until the page's state listener hands one on to the
    log."""
    assert wait_until(page, LOG_PROBE, seconds), "the log takes the stream's state events (a stream's first 1.5 s are left out)"


# The log's reads of a Cube: its pages, not its alerts (api/v1/log/alerts)
# nor every Cube's (api/v1/log).
CUBE_LOG = re.compile(r"/api/v1/cubes/[^/]+/log\?")


def no_lines(lines):
    """A page of the log without a line."""
    return []


def isolate_log(page, reads=None):
    """Has the log hold the test's own lines alone: the lines of the
    events the server sends on the stream are kept out of the log from
    now on (the page's other work on them goes on); with reads, the log's
    reads of the Cube are answered with no line and the log is loaded
    anew, so that it starts empty. A test that answers the log's reads
    itself gives no reads."""
    page.evaluate("window.__uiTest.isolated = true")
    if reads is not None:
        reads.change(CUBE_LOG, no_lines)
        page.evaluate("MassimoParts.log.load()")
        assert wait_until(page, "!MassimoParts.log.state.loading && MassimoParts.log.state.lines.length === 0", 5), "the log loaded, without a line of the server's"


def own_id(what=""):
    """An id of the test's own, new at each call: 32 hex digits, what
    hex-encoded first (at most 8 bytes of it, for a reader of the
    server's log), then random ones. For what a test makes on the shared
    server that no API removes, so that its next run, a repeat on the
    same server among them, makes its own and meets nothing the last one
    left: an integration's installation id and the ids of its users
    there, since an integration is only disabled at its end and a
    request from the same installation joins it (docs/ui-testing.md,
    section 1; AP SteadyTests, Block 11). An id made from the case alone
    is the same at every repeat."""
    head = what.encode()[:8].hex()
    return head + secrets.token_hex(16)[:32 - len(head)]


def undo(what, call, absent=(404,)):
    """A cleanup's step: call(), what naming what it undoes. An answer
    with a status of absent means there was nothing to undo; anything
    else that fails is said, so that a test which leaves the shared
    server changed fails where it did, not a later one on its worker."""
    try:
        return call()
    except urllib.error.HTTPError as e:
        if e.code in absent:
            return None
        raise AssertionError(f"the cleanup could not undo {what}: HTTP {e.code} {e.reason}") from e
    except Exception as e:  # noqa: BLE001 - said, with what it could not undo
        raise AssertionError(f"the cleanup could not undo {what}: {type(e).__name__}: {e}") from e


def cleanup(*steps):
    """Runs every step of a cleanup in turn, each a callable without
    arguments, one that fails among them, so that a failed step leaves no
    later one undone; the first error is raised once all have run, the
    later ones as its notes."""
    errors = []
    for step in steps:
        try:
            step()
        except Exception as e:  # noqa: BLE001 - raised below, the first of them
            errors.append(e)
    if errors:
        for e in errors[1:]:
            errors[0].add_note(f"and then: {type(e).__name__}: {e}")
        raise errors[0]


def busy_state(page, selector):
    """A button's [disabled, turning (class busy), aria-busy]."""
    return page.evaluate("(() => { const b = document.querySelector(%r); return b && [b.disabled, b.classList.contains('busy'), "
                         "b.getAttribute('aria-busy')]; })()" % selector)


def assert_busy(page, selector, what):
    """The button is off, turns (class busy) and is aria-busy, as setBusy
    makes a button whose request runs."""
    state = busy_state(page, selector)
    assert state == [True, True, "true"], f"{what} is off with its spinner while the request runs: {state}"


def css_hidden(page, selector):
    """Whether the page's style hides an element (display none), shown or
    not where it sits: an item of a closed menu is not."""
    return page.locator(selector).evaluate("(e) => getComputedStyle(e).display === 'none'")


def grant_clipboard(page):
    """The page's origin may read and write the browser's clipboard, which
    is emptied: for a test of what a copy put there (copies)."""
    page.context.grant_permissions(["clipboard-read", "clipboard-write"], origin=page.evaluate("location.origin"))
    page.evaluate("navigator.clipboard.writeText('')")


def clipboard_holds(page, value):
    """Waits until the clipboard holds value, the clipboard granted
    (grant_clipboard): what a copy just pressed put there."""
    return wait_until(page, "navigator.clipboard.readText().then((t) => t === %r)" % value, 3)


def copies(page, sel, value, name, keeps_text=False):
    """The shared Copy with its icon whose text is the element sel
    (src/shared/copy.tsx; the icon the button right after it in its
    copy-pair), the clipboard granted (grant_clipboard): a button to the
    keyboard, it and its icon named name for a screen reader and as the
    tooltip (the text's title, the icon's data-tip), value in neither; a click on it, Enter and Space on it, and
    a click on its icon each put value into the clipboard, emptied before
    each. With keeps_text (the connect page's fingerprints, the shared Fingerprint of
    ui/src/shared/fingerprint.tsx), the text has no aria-label: its own text, value
    without its breaks, is its accessible name (a button of that name is
    there, which a screen reader reads), name its tooltip only."""
    assert value, f"{sel}: something to copy"
    text, icon = page.locator(sel), page.locator(sel + " + .copy-icon")
    assert text.get_attribute("role") == "button" and text.get_attribute("tabindex") == "0", f"{sel}: a button to the keyboard"
    named = [text.get_attribute("aria-label"), text.get_attribute("title"), icon.get_attribute("aria-label"), icon.get_attribute("data-tip")]
    assert icon.get_attribute("title") is None, f"{sel}: its icon shows the page's tooltip, no title of the browser's"
    if keeps_text:
        assert named == [None, name, name, name], f"{sel}: its tooltip and its icon named {name!r}, no label on it: {named}"
        assert page.get_by_role("button", name=value, exact=True).count() == 1, f"{sel}: its text is its accessible name"
        named = named[1:]
    else:
        assert named == [name] * 4, f"{sel}: it and its icon named {name!r}: {named}"
    assert not any(value in (n or "") for n in named), f"{sel}: its name and tooltip do not tell what it copies"
    for what, act in (("a click on it", text.click), ("Enter on it", lambda: (text.focus(), page.keyboard.press("Enter"))),
                      ("Space on it", lambda: (text.focus(), page.keyboard.press("Space"))), ("a click on its icon", icon.click)):
        page.evaluate("navigator.clipboard.writeText('')")
        act()
        assert clipboard_holds(page, value), f"{sel}: {what} copies it"


# The copy icon of the text sel and the text's last line: where the icon
# is, the last line's box (a range over the text, so that a text a flex
# item made a block of gives its lines too) and how many lines it takes.
ICON_PLACE = """(sel) => {
  const el = document.querySelector(sel);
  const range = document.createRange();
  range.selectNodeContents(el);
  const lines = [...range.getClientRects()].filter((r) => r.width > 0);
  const icon = el.nextElementSibling;
  if (!lines.length || !icon || !icon.classList.contains("copy-icon")) return { lines: lines.length, icon: null };
  const box = (b) => ({ left: b.left, right: b.right, top: b.top, bottom: b.bottom });
  return { lines: lines.length, last: box(lines[lines.length - 1]), icon: box(icon.getBoundingClientRect()) };
}"""


def icon_after_last_line(page, sel):
    """Whether the copy icon of the text sel follows the text's last
    line, however many lines the text takes: after its end, its middle
    within that line's height; or, where the text fills its last line,
    at the start of the line below it (within its margin of the text's
    left edge, its top within 8 px of that line's bottom), as an inline
    icon wraps; never beside the text's lines, centred between them, as
    a flex pair sets it. Also what was measured (no icon where the text
    has none, or no text)."""
    m = page.evaluate(ICON_PLACE, sel)
    if m["icon"] is None:
        return False, m
    icon, last = m["icon"], m["last"]
    mid = (icon["top"] + icon["bottom"]) / 2
    after = icon["left"] >= last["right"] - 0.5 and last["top"] - 0.5 <= mid <= last["bottom"] + 0.5
    below = icon["left"] <= last["left"] + 8 and last["bottom"] - 0.5 <= icon["top"] <= last["bottom"] + 8
    return after or below, m


def look_at_cube(page, serial):
    """A look at a Cube, as a tap on its card's name or on Home's row makes
    it: the Cube the one seen last (seeCube, app.js), its card opened and
    brought into view (showCard)."""
    page.evaluate("(s) => { seeCube(s); MassimoParts.rooms.showCard(s); }", serial)


def pick_page_cube(page, serial):
    """Cube settings' choice in the title row opened and a Cube chosen, as
    a user does; there where the page has several Cubes."""
    menu = page.locator("#cube-page .page-cube, .page-bar .page-cube")
    if menu.get_attribute("open") is None:
        menu.locator(":scope > summary").click()
    menu.locator(".menu-items button[data-value='%s']" % serial).click()


def search_for_cubes(page):
    """The search for new Cubes started by the button in System settings →
    Cubes, as a user does; the page stays there."""
    show_view(page, "system")
    page.locator(SEARCH_BUTTON).click()


SEARCH_BUTTON = "#cubes-list .search-cubes"


def search_done(page):
    """Waits until the search for Cubes can run again."""
    assert wait_until(page, "!document.querySelector('%s').disabled" % SEARCH_BUTTON, 10), "the search done"


def _dots_menu(at, own=False):
    """The details of the menu ⋯ (shared/dots.tsx) of at: the one such menu
    that at holds, anywhere in it; with own, the menu of at itself, in its
    head (a panel's summary, FoldHead's menu) or directly in it, which is
    needed where at holds others (a user's panel holds its head's ⋯ and its
    token rows')."""
    return at.locator(":scope > summary > details.dots, :scope > details.dots" if own else "details.dots")


def dots_button(at, own=False):
    """The button ⋯ (shared/dots.tsx) of at, a locator of what has one such
    menu: a row of a user's sessions and keys, a Cube backup's row, a room's
    tile; with own, of the menu of at itself where it holds others (_dots_menu).
    """
    return _dots_menu(at, own).locator(":scope > summary")


def confirm_settled(question):
    """Answers a form's question Yes and waits until the question is gone,
    which is when the form has finished with what it sent: the page shows
    the result line at once, but reads the rooms again before it takes the
    sent values as the form's own (forms.ts save, take), and a choice made
    in between is dropped (AP Apartments v1.4, Block 3: the move form's
    room, whose life choice then vanishes). A test that touches the form
    again waits for this, not for the result line."""
    question.locator(".confirm-yes").click()
    question.wait_for(state="hidden")


def choose_dots(at, item, own=False):
    """The menu ⋯ of at opened and the item of the selector item chosen, as a
    user does; with own, the menu of at itself (_dots_menu)."""
    menu = _dots_menu(at, own)
    if menu.get_attribute("open") is None:
        dots_button(at, own).click()
    menu.locator(item).click()


def slide_choice(group, value=None):
    """The sliding switch group (a locator of its radio group, ui/src/shared/slide.tsx): with value, that option tapped, as a user does;
    returns the value chosen."""
    if value is not None:
        group.locator(f"input[value='{value}']").check()
    return group.locator("input:checked").get_attribute("value")


# A sliding switch as it is drawn: whether its filled part is measured and glides, by how many pixels that part misses the chosen label,
# the labels whose text or box leaves their own, the row's or the window's room, and the rows the labels take.
_SLIDE_LOOK = r"""(el) => {
  const box = (n) => n.getBoundingClientRect();
  const within = (a, b) => a.left >= b.left - 0.5 && a.right <= b.right + 0.5 && a.top >= b.top - 0.5 && a.bottom <= b.bottom + 0.5;
  const group = box(el), row = box(el.closest('.field'));
  const labels = [...el.querySelectorAll(':scope > .slide-opt')];
  const cells = [...el.querySelectorAll('.slide-cell')];
  const cut = labels.filter((label, i) => {
    const words = document.createRange();
    words.selectNodeContents(label.querySelector('span'));
    const own = box(label), copy = box(cells[i]);
    return ![...words.getClientRects()].every((r) => within(r, own)) || !within(own, group) || !within(group, row)
      || group.right > innerWidth || Math.abs(own.width - copy.width) > 1 || Math.abs(own.height - copy.height) > 1;
  }).map((label) => label.textContent);
  const fill = el.querySelector('.slide-fill');
  // the page's own inset(), its four sides written as CSS shortens them
  const clip = /^inset\(([^)]*?)\s+round /.exec(fill.style.clipPath);
  let off = null;
  if (clip) {
    const [top, right = top, bottom = top, left = right] = clip[1].split(' ').map(parseFloat);
    const of = box(fill), on = box(el.querySelector(':scope > .slide-opt.on'));
    off = Math.max(Math.abs(of.top + top - on.top), Math.abs(of.right - right - on.right), Math.abs(of.bottom - bottom - on.bottom),
      Math.abs(of.left + left - on.left));
  }
  return { measured: el.classList.contains('measured'), glide: el.classList.contains('glide'), off, cut, shown: group.width > 0,
    rows: new Set(labels.map((label) => label.offsetTop)).size };
}"""


def slide_look(group):
    """The sliding switch group (a locator) as it is drawn: measured, glide, off (px between the filled part and the chosen label, None
    before it is measured), cut (the labels not whole), shown and rows (_SLIDE_LOOK)."""
    return group.evaluate(_SLIDE_LOOK)


def card_dots(page, card, item=None):
    """The button ⋯ in the head of a section card (ui/src/chrome/Cards.tsx,
    shared/card.ts cardMenu; AP Dropdowns v1.4, Block 18), card its id
    (sys-users), a locator; with item, a selector, the menu opened first
    and that item chosen, as a user does (choose_dots): Add a user, Add a
    role, Add a provider, Look again."""
    menu = page.locator(f"#{card} > .section-head > .section-menu")
    if item:
        choose_dots(menu, item)
    return dots_button(menu)


def open_main_menu(page):
    """☰ in the header opened, as a user does."""
    menu = page.locator("#nav-menu")
    if menu.get_attribute("open") is None:
        menu.locator("summary").click()
    menu.locator(".menu-items").wait_for(state="visible")
    return menu


# The next keydown of a key, its modifiers' own apart, watched from the
# window: whether a listener of the page prevented its default, seen
# after the page's own listeners, and each element that takes the focus
# from that keydown on (focusin, seen first), until KEY_DONE.
KEY_WATCH = """() => { const w = window.__keyWatch = { prevented: null, trail: [], on: false };
  const mod = (ev) => ["Alt", "Control", "Shift", "Meta"].includes(ev.key);
  w.start = (ev) => { if (!mod(ev)) w.on = true; };
  w.seen = (ev) => { if (mod(ev)) return; w.prevented = ev.defaultPrevented; removeEventListener("keydown", w.seen); };
  w.focus = (ev) => { if (w.on) w.trail.push(ev.target); };
  addEventListener("keydown", w.start, true);
  addEventListener("keydown", w.seen);
  addEventListener("focusin", w.focus, true); }"""

# How many elements have taken the focus in KEY_WATCH's watch so far.
KEY_TRAIL = "() => window.__keyWatch.trail.length"

# KEY_WATCH's watch ended, its listeners gone: whether the key's default
# was prevented, the trail of the focus described (tag, id, data-value,
# classes) and, with a selector, whether each element of it is that one.
KEY_DONE = """(sel) => {
  const w = window.__keyWatch;
  removeEventListener("keydown", w.start, true);
  removeEventListener("keydown", w.seen);
  removeEventListener("focusin", w.focus, true);
  const said = (el) => el.tagName.toLowerCase() + (el.id ? "#" + el.id : "") + (el.dataset && el.dataset.value ? "[" + el.dataset.value + "]" : "")
    + (typeof el.className === "string" && el.className.trim() ? "." + el.className.trim().split(/\\s+/).join(".") : "");
  const want = sel ? document.querySelector(sel) : null;
  return { prevented: w.prevented, trail: w.trail.map(said), at: w.trail.map((el) => el === want) };
}"""

# How long no element may take the focus before a key's watch has
# settled, in real time: a window that waits for nothing, not scaled.
KEY_QUIET = 0.2


def press_watched(page, key, focus=None, seconds=2):
    """Presses key, in Playwright's form ("Alt+ArrowDown"), on the element
    in focus and watches it from the window (AP ServerLimits, Block 3):
    whether the page prevented its default, which for an arrow key
    scrolls the page, read after the page's own listeners; and the trail
    of the focus, each element that took it from the key's keydown until
    the page settled, no element taking it for KEY_QUIET of real time,
    looked at from here as wait_until does (up to seconds, scaled), so
    that the watch waits on no timer or frame of the page's and returns
    under a paused clock (pause_clock). A focus given twice, at the key to
    one element and a task later to another, shows as both: each look is
    a task of the page's after the key's own. Gives {"prevented", "trail",
    "at"}: the trail's elements described (tag, id, data-value, classes),
    and whether each is the element of the selector focus."""
    page.evaluate(KEY_WATCH)
    page.keyboard.press(key)
    end = time.time() + scaled(seconds)
    last, since = page.evaluate(KEY_TRAIL), time.time()
    while time.time() - since < KEY_QUIET and time.time() < end:
        page.wait_for_timeout(50)
        n = page.evaluate(KEY_TRAIL)
        if n != last:
            last, since = n, time.time()
    return page.evaluate(KEY_DONE, focus)


def press_prevented(page, key):
    """Presses key on the element in focus and gives whether the page
    prevented its default, read as soon as the key is pressed (KEY_WATCH,
    whose trail it does not wait for)."""
    page.evaluate(KEY_WATCH)
    page.keyboard.press(key)
    return page.evaluate(KEY_DONE, None)["prevented"]


def open_by_key(page, menu, key, focus):
    """The menu of the selector menu, a details.menu, closed, opened by
    key on its summary, the focus put there first, as a keyboard's user
    does (AP ServerLimits, D16-A): it was closed, it opens, the page
    prevents the key's default, so that the page does not scroll, and the
    focus moves once, to the element of the selector focus, and to no
    other before or after it (press_watched's trail); with focus None it
    stays on the summary."""
    m = page.locator(menu)
    assert m.get_attribute("open") is None, f"{menu} closed before {key}"
    m.locator(":scope > summary").focus()
    w = press_watched(page, key, focus)
    assert w["prevented"], f"{key} on {menu}: its default prevented, the page not scrolled"
    assert m.get_attribute("open") is not None, f"{key} opens {menu}"
    want = [True] if focus else []
    assert w["at"] == want, f"{key} on {menu}: the focus once, on {focus or 'the summary, where it was'}, not {w['trail']}"


def click_aside(page):
    """A click in the page's margin at the window's left edge, half way
    down: outside every menu, popup and control, as a user's click
    outside one; the point is checked to be the page's own first."""
    y = page.evaluate("Math.round(innerHeight / 2)")
    assert page.evaluate("(y) => [document.body, document.documentElement].includes(document.elementFromPoint(2, y))", y), \
        "the page's margin at the window's left edge"
    page.mouse.click(2, y)


def open_personal_page(page):
    """The personal page, opened from ☰ → Personal settings."""
    open_main_menu(page)
    page.locator("#menu-me").click()
    page.locator("#me").wait_for(state="visible")


def sign_out(page):
    """Sign out (or Forget key) at the top of the personal page, the
    question Forget key asks answered with Yes."""
    open_personal_page(page)
    button = page.locator("#logout-btn")
    button.wait_for(state="visible")  # who is in is known, and so are its words
    key = page.evaluate("document.getElementById('logout-label').textContent === t('me.forgetKey')")
    button.click()
    if key:
        page.locator(".page-bar .confirm-yes").click()


# The sign-in card's box and its title's middle, and the room the
# signed-out page gives the card: the window's height less the body's
# padding above and below it (style.css, body.signed-out), 868 px of the
# suite's 900.
LOGIN_CARD = """() => {
  const card = document.getElementById('login-dialog').getBoundingClientRect();
  const range = document.createRange();
  range.selectNodeContents(document.getElementById('login-title'));
  const title = range.getBoundingClientRect();
  const body = getComputedStyle(document.body);
  const pad = [parseFloat(body.paddingTop), parseFloat(body.paddingBottom)];
  return {top: card.top, bottom: innerHeight - card.bottom, height: card.height, left: card.left,
          right: document.documentElement.clientWidth - card.right, card: (card.left + card.right) / 2,
          title: (title.left + title.right) / 2, pad, room: innerHeight - pad[0] - pad[1], scrollY};
}"""

# Where the card is, whether it shows all it holds (a card that cuts or
# scrolls what overflows it does not), and each control of it shown: its
# name, whether it lies inside the card's box, and its top and bottom in
# the page, its scroll added.
LOGIN_CARD_LOOK = """() => {
  const card = document.getElementById('login-dialog');
  const box = card.getBoundingClientRect();
  const name = (e) => e.id || e.getAttribute('aria-label') || e.textContent.trim().slice(0, 40) || e.tagName;
  const controls = [...card.querySelectorAll('button, input, select, textarea, summary, a[href], [role=button]')]
    .filter((e) => e.checkVisibility({ visibilityProperty: true })).map((e) => {
      const r = e.getBoundingClientRect();
      return {name: name(e), top: r.top + scrollY, bottom: r.bottom + scrollY,
              inside: r.top >= box.top - 0.5 && r.bottom <= box.bottom + 0.5 && r.left >= box.left - 0.5 && r.right <= box.right + 0.5};
    });
  return {top: box.top, bottom: box.bottom, left: box.left, innerHeight, scrollY, controls,
          whole: card.scrollHeight <= card.clientHeight + 1, held: [card.scrollHeight, card.clientHeight]};
}"""


def controls_reached(look, reach, what):
    """The card of LOGIN_CARD_LOOK's look showing all it holds, and each
    of its controls inside its box and within the part of the page a
    user's scroll reaches, from its start to reach, the page's bottom edge
    at its end (the window's height where the page does not scroll): each
    in view at some scroll, however tall the card."""
    assert look["whole"], f"the card shows all it holds on {what}: its content and its box, {look['held']}"
    cut = [c["name"] for c in look["controls"] if not c["inside"]]
    assert not cut, f"each control of the card inside the card's box on {what}: {cut}"
    out = [c["name"] for c in look["controls"] if c["top"] < -0.5 or c["bottom"] > reach + 0.5]
    assert not out, f"each control of the card in view at some scroll on {what}: {out}, the page reached to {reach}"


def assert_login_card_centred(page, what):
    """The sign-in card, open, in the middle of the window: no taller than
    the room the page gives it, the window less the body's padding above
    and below (AP AccessEnds, D18), as much room above it as below and
    left as right, its title's text in the middle of the card (AP
    MobileApp, Block 14: F27), each within 2 px, and each of its controls
    shown inside it and in view (controls_reached). The sign-in card's own
    measure: one that grows taller than the room by accident fails here
    (D16)."""
    page.evaluate("scrollTo({ top: 0, behavior: 'instant' })")
    m = page.evaluate(LOGIN_CARD)
    assert m["height"] <= m["room"], f"the card fits the window's height on {what}: {m}"
    assert abs(m["top"] - m["bottom"]) <= 2, f"the card in the middle of the window's height on {what}: {m}"
    centred_across(m, what)
    look = page.evaluate(LOGIN_CARD_LOOK)
    controls_reached(look, look["innerHeight"], what)


# The sign-in card's top and height, for a test that checks the card
# stays where it was (same_box).
LOGIN_BOX = "(() => { const r = document.getElementById('login-dialog').getBoundingClientRect(); return [r.top, r.height]; })()"


def same_box(page, before, what):
    """The sign-in card where it was and as tall (LOGIN_BOX, before taken
    earlier), within half a pixel."""
    after = page.evaluate(LOGIN_BOX)
    assert all(abs(a - b) <= 0.5 for a, b in zip(after, before)), f"{what}: the card moved, {before} → {after}"


def centred_across(m, what):
    """The card of LOGIN_CARD's measure m in the middle of the window's
    width, and its title's text in the middle of the card, each within
    2 px."""
    assert abs(m["left"] - m["right"]) <= 2, f"the card in the middle of the window's width on {what}: {m}"
    assert abs(m["card"] - m["title"]) <= 2, f"the title in the middle of the card on {what}: {m}"


def assert_login_card_placed(page, what):
    """The sign-in card, open, where the signed-out page places it
    (style.css; AP PasswordRules, D57-A): a card within the room, the
    window less the body's padding above and below, in the middle of the
    window as assert_login_card_centred has it; a taller one, from the page
    at its start, its top at the body's padding, and at the page's end, as
    the wheel scrolls it, its bottom inside the window (AP AccessEnds,
    D17); either way each control of the card shown inside the card and in
    view at some scroll (controls_reached), the card in the middle of the
    window's width, its title in the middle of the card, and no horizontal
    scroll. The page is left at its start. The first owner's card's
    measure, which a press of the dice makes taller than the room the
    window leaves it in the app at 390 px (D16)."""
    page.evaluate("scrollTo({ top: 0, behavior: 'instant' })")
    m = page.evaluate(LOGIN_CARD)
    start = page.evaluate(LOGIN_CARD_LOOK)
    if m["height"] <= m["room"]:
        assert abs(m["top"] - m["bottom"]) <= 2, f"the card in the middle of the window's height on {what}: {m}"
        reach = start["innerHeight"]
    else:
        assert abs(start["top"] - m["pad"][0]) <= 1, f"the card taller than its room starts at its top on {what}: {m}"
        # to the page's end as a user scrolls, by the wheel over the card's own padding, which a page that cannot be
        # scrolled does not move, where a script's scroll would; the scroll runs after the wheel's event, until the end
        page.mouse.move(start["left"] + 8, start["innerHeight"] / 2)
        page.mouse.wheel(0, page.evaluate("document.documentElement.scrollHeight"))
        wait_until(page, "scrollY >= document.documentElement.scrollHeight - innerHeight - 1", 2)
        assert scroll_settled(page), f"the page comes to rest at its end on {what}"
        end = page.evaluate(LOGIN_CARD_LOOK)
        page.evaluate("scrollTo({ top: 0, behavior: 'instant' })")
        assert end["bottom"] <= end["innerHeight"], f"the page scrolls to the card's bottom on {what}: {m}, {end}"
        reach = end["scrollY"] + end["innerHeight"]
    controls_reached(start, reach, what)
    centred_across(m, what)
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"no horizontal scroll on {what}: {scroll_width(page)}"


def assert_login_row(page, what):
    """The sign-in card's row on one line: each button's text on one line
    (its lines counted by a Range over its text, since a button of a fixed
    height does not grow with a line that wraps), the ways shown, then the
    card's ☰, all at one height, the ☰ at the card's right edge inside its
    padding and nothing past it (AP MobileApp, Block 14: F27)."""
    m = page.evaluate("""() => {
      const card = document.getElementById('login-dialog');
      const cs = getComputedStyle(card);
      const edge = card.getBoundingClientRect().right - parseFloat(cs.paddingRight) - parseFloat(cs.borderRightWidth);
      const items = [...document.querySelectorAll('#login-ways > .login-way:not(.hidden)'), document.querySelector('#login-menu > summary')];
      const row = document.getElementById('login-row');
      const lines = (e) => {
        const tops = new Set();
        for (const n of e.childNodes) {
          if (n.nodeType !== Node.TEXT_NODE || !n.textContent.trim()) continue;
          const range = document.createRange();
          range.selectNodeContents(n);
          for (const r of range.getClientRects()) tops.add(Math.round(r.top));
        }
        return tops.size;
      };
      return {edge, last: row.lastElementChild.id, items: items.map((e) => {
        const b = e.getBoundingClientRect();
        return {name: e.textContent.trim() || e.getAttribute('aria-label'), top: b.top, right: b.right, lines: lines(e)};
      })};
    }""")
    items = m["items"]
    assert all(i["lines"] <= 1 for i in items), f"each button's text on one line on {what}: {items}"
    assert m["last"] == "login-menu", f"the card's ☰ ends the row on {what}: {m}"
    assert max(i["top"] for i in items) - min(i["top"] for i in items) <= 1, f"the row on one line on {what}: {items}"
    assert abs(items[-1]["right"] - m["edge"]) <= 1, f"the ☰ at the card's right edge on {what}: {m}"
    assert all(i["right"] <= m["edge"] + 1 for i in items), f"nothing past the card's edge on {what}: {m}"


# /me of a viewer signed in, for a test that stubs it: no capability of
# System settings; read, preferences, notifications and units.read, as
# the role viewer is seeded. viewer1 is a user of every set, a viewer with a
# password, which run.sh adds beside the operator and the guest.
VIEWER = {"mode": "users", "user": {"name": "viewer1", "role": "viewer", "has_password": True},
          "role": {"key": "viewer"}, "capabilities": ["read", "preferences", "notifications", "units.read"], "token": {"kind": "session"}}


def stub_me(page, capabilities, **more):
    """The page signed in with these capabilities: GET /api/v1/me answered
    as VIEWER's with them (safe_route), and read (loadMe()); the owner's
    token still answers the other reads. Its user, viewer1, is in the
    store (run.sh), so that the personal page, whose profile reads the
    user by name, reads it as a real one's (AP IntegrationLeftovers,
    D38-A). more are further fields of the answer (withheld). The route as routed; a test takes it away with
    page.unroute("**/api/v1/me")."""
    me = dict(VIEWER, capabilities=capabilities, **more)
    routed = safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(me)))
    page.evaluate("loadMe()")
    return routed


# The pages of the main area: how a user opens each, and the section it
# shows.
VIEW_BUTTON = {"tiles": "#view-tiles"}
VIEW_MENU = {"log": "#menu-log", "programmes": "#menu-programmes", "roomsettings": "#menu-roomsettings", "cube": "#menu-cube", "system": "#menu-system", "maint": "#menu-maint", "info": "#menu-info",
             "me": "#menu-me"}  # in ☰
VIEW_CARD = ("profile", "prefs", "notify")  # the personal page's cards, from its sections menu
VIEW_SECTION = {"tiles": "#rooms", "log": "#logview", "programmes": "#programmes", "roomsettings": "#roomsettings", "me": "#me", "profile": "#profile", "prefs": "#prefs", "notify": "#notify",
                "cube": "#cube-page", "system": "#system", "maint": "#maint-page", "info": "#info-page"}


def show_view(page, view):
    """A page of the main area, opened as a user opens it: Rooms with its
    button in the header, every other page from ☰; My profile, My
    settings and Notifications from the personal page's sections menu."""
    if view in VIEW_CARD:
        open_personal_page(page)
        menu = page.locator("#me .sec-menu")
        if menu.get_attribute("open") is None:
            menu.locator("summary").click()
        menu.locator(f".toc-link[data-target='{view}']").click()
        page.locator(VIEW_SECTION[view]).wait_for(state="visible")
        assert scroll_settled(page), f"the smooth scroll to {view} comes to rest"  # the menu brings the card in with one
    elif view in VIEW_MENU:
        open_main_menu(page)
        page.locator(VIEW_MENU[view]).click()
    else:
        page.locator(VIEW_BUTTON[view]).click()
    page.locator(VIEW_SECTION[view]).wait_for(state="visible")


def show_view_again(page, view):
    """The page of the main area that is shown already, shown again by the
    page's own call (MassimoParts.pages.showView) and no click: the
    viewshown event its loaders read again at, with nothing else done.
    For a test that has a floating question open and needs it open
    until what the page draws from its reads takes it away: a click
    outside a floating box closes it (popup.ts), so show_view, which
    clicks ☰ and its entry, closes the question at the click, before
    the answer the test waits for has come, and a wait for "the
    question gone" holds at once."""
    page.evaluate(f"MassimoParts.pages.showView({view!r})")
    page.locator(VIEW_SECTION[view]).wait_for(state="visible")


# The fake Cube's panel in System settings → Cubes.
CUBE_PANEL = "#cubes-list .cube-panel[data-serial='KEQ0000100']"
# The same Cube's panel on its own page (Cube settings), and the route of its clock command.
CUBE_PAGE_PANEL = "#cube-page .cube-panel[data-serial='KEQ0000100']"
CUBE_CLOCK = "**/api/v1/cubes/KEQ0000100/clock"


def question_box(page):
    """The question open, one at a time: the floating box of the shared parts."""
    return page.locator(".float.confirm-box")


def open_cube_panel(page):
    """System settings → Cubes with the fake Cube's panel open, opened by
    its name in the summary where it is closed (a click elsewhere on the
    summary may meet one of its controls); the panel and its form, shown."""
    show_view(page, "system")
    panel = page.locator(CUBE_PANEL)
    if panel.get_attribute("open") is None:
        panel.locator(":scope > summary .cube-head-who").click()
    form = panel.locator("form.cube-form")
    form.wait_for(state="visible")
    return panel, form

# --- the same element ----------------------------------------------------

def mark(page, selectors):
    """Marks the element of each selector, so that a later look tells
    whether it is still the same element (replaced)."""
    page.evaluate("(ss) => ss.forEach((s) => { document.querySelector(s).__mark = s; })", selectors)


def replaced(page, selectors):
    """The selectors whose element is not the one mark marked, or is gone."""
    return page.evaluate("(ss) => ss.filter((s) => { const e = document.querySelector(s); return !e || e.__mark !== s; })", selectors)


def same_and_open(page, selector):
    """Whether the element of selector, a details, is the one mark marked
    and is open: a list that a load left in place and open."""
    return page.evaluate("(s) => { const d = document.querySelector(s); return !!d && d.__mark === s && d.open; }", selector)


def focus_awaited(page, selector):
    """True once the focus is on an element that matches selector, waited for."""
    return wait_until(page, "!!document.activeElement && document.activeElement.matches(%r)" % selector, 5)


def focus_in_turn(page, click, focused):
    """Clicks the element of click in the page and reports whether the
    element of focused has the focus once the drawing that follows is
    done, before a frame: a part gives the focus in a layout effect, in
    the drawing's own turn, where an effect gives it a frame later, when a
    user (or a test) may be typing elsewhere (common.md, "The focus is
    given in a layout effect")."""
    return page.evaluate("""async ([click, focused]) => {
      document.querySelector(click).click();
      for (let i = 0; i < 10; i++) await Promise.resolve();
      return document.activeElement === document.querySelector(focused);
    }""", [click, focused])


def frames(page):
    """Two frames and a task: a part drawn again after a change has been drawn."""
    page.evaluate("() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(done, 0))))")


# --- a value typed and committed ------------------------------------------

# FIELD_CHANGES counts in the page, from its first run in a document on,
# the change events each element receives, the browser's and a script's,
# by a listener of the window's in the capture phase, which comes before
# the page's own; it returns the element's count so far.
FIELD_CHANGES = """(el) => {
  if (!window.__uiChanges) {
    const n = (window.__uiChanges = new WeakMap());
    window.addEventListener("change", (e) => n.set(e.target, (n.get(e.target) || 0) + 1), true);
  }
  return window.__uiChanges.get(el) || 0;
}"""


def commit_field(field, value, keep_focus=False):
    """Types value into field, a Locator of an input or a textarea, and
    commits it with one change event, as a person's typing and leaving the
    field does: Playwright's fill, which sends input events and no change,
    then the field left (blur), whose change is the browser's own. A
    change the test dispatches after a fill is a second one for the same
    value: the browser still sends its own as the field loses the focus,
    at the test's next click or where the page moves the focus (the
    sign-in card), and the page saves or pushes the value twice (AP
    SteadyTests, Block 23). With keep_focus the field keeps the focus and
    is committed by Enter, as a person who commits a field without
    leaving it does: the browser's own change, after which leaving the
    field sends none; a field in a form is committed by leaving it, since
    its Enter submits the form. It fails unless the field received exactly
    one change event: none where it held the value already, two where
    another came with it (docs/ui-testing.md, section 1, "A value typed and
    committed once")."""
    if keep_focus and field.evaluate("(el) => !!el.form"):
        raise ValueError("commit_field: the field is in a form, which its Enter submits: commit it by leaving it")
    before = field.evaluate(FIELD_CHANGES)
    field.fill(value)
    if keep_focus:
        field.press("Enter")
    else:
        field.blur()
    got = field.evaluate(FIELD_CHANGES) - before
    assert got == 1, (f"commit_field: {got} change events for {value!r} typed, want one: "
                      + ("the field held it already" if got == 0 else "another change came with the browser's"))


# --- the bubble -------------------------------------------------------------

# The page's bubble (components.js showBubble) while it shows: its text,
# its box, the window's size, its aria-hidden and its z-index; null while
# it does not show. #bubble is made at the page's first bubble.
BUBBLE = """() => {
  const b = document.getElementById('bubble');
  if (!b || !b.getClientRects().length) return null;
  const r = b.getBoundingClientRect();
  return { text: b.textContent, left: r.left, right: r.right, top: r.top, bottom: r.bottom,
           width: document.documentElement.clientWidth, height: document.documentElement.clientHeight,
           hidden: b.getAttribute('aria-hidden'), z: Number(getComputedStyle(b).zIndex) };
}"""

# What the page's live region of bubbles says, "" while it is not there:
# showBubble makes #bubble-status at the page's first bubble, which may
# come once the clipboard has answered, so a wait that reads it before
# then must not throw (wait_until does not retry an expression that
# throws).
BUBBLE_STATUS = "(document.getElementById('bubble-status') || {textContent: ''}).textContent"

# Where the bubble saying text shows against the element of sel: "above"
# or "below" it, at most 8 px from it, centred on it or, where the window
# has no room for that, at the window's edge on its side, and inside the
# window, and, while a modal dialog is open, inside it (the top layer
# hides what is in the body, and a dialog outside it that says it is modal,
# aria-modal, lies over it by its z-index); else what is wrong.
BUBBLE_AT = """([sel, text]) => {
  const b = document.getElementById('bubble');
  const el = document.querySelector(sel);
  if (!el) return 'no element ' + sel;
  if (!b || !b.getClientRects().length) return 'no bubble';
  const modal = 'dialog:modal, dialog[open][aria-modal=true]';
  if (document.querySelector(modal) && !b.closest(modal)) return 'under a modal dialog, outside it';
  if (b.textContent !== text) return 'it says ' + JSON.stringify(b.textContent);
  const r = b.getBoundingClientRect(), c = el.getBoundingClientRect();
  const w = document.documentElement.clientWidth, h = document.documentElement.clientHeight;
  if (r.left < -0.5 || r.right > w + 0.5 || r.top < -0.5 || r.bottom > h + 0.5) return 'outside the window: ' + JSON.stringify(r);
  const off = (r.left + r.right) / 2 - (c.left + c.right) / 2;
  if (Math.abs(off) > 1 && !(off > 0 ? r.left <= 8.5 : r.right >= w - 8.5)) return 'not centred on it: ' + off.toFixed(1) + ' px';
  if (r.bottom <= c.top + 0.5 && c.top - r.bottom <= 8) return 'above';
  if (r.top >= c.bottom - 0.5 && r.top - c.bottom <= 8) return 'below';
  return 'far from it: ' + JSON.stringify({ bubble: r, it: c });
}"""


def bubble(page):
    """The page's bubble while it shows (BUBBLE), None while it does not."""
    return page.evaluate(BUBBLE)


def bubble_at(page, sel, text):
    """Where the bubble saying text shows against the element of sel:
    "above" or "below" it, else what is wrong (BUBBLE_AT)."""
    return page.evaluate(BUBBLE_AT, [sel, text])


def wait_bubble_at(page, sel, text, seconds=3):
    """Waits, for seconds (scaled), until the bubble says text above or
    below the element of sel, and returns where, or what was wrong at the
    last look (LookThrew where it threw: looked). The bubble shows for
    1.4 s, so a test looks right after what shows it."""
    end = time.time() + scaled(seconds)
    while True:
        where, err = looked(page, lambda: bubble_at(page, sel, text))
        if where in ("above", "below"):
            return where
        if time.time() >= end:
            if err is not None:
                raise gave_up(f"wait_bubble_at({sel!r})", seconds, err) from err
            return where
        page.wait_for_timeout(50)


# Whether the bubble saying text shows at the window's foot, as showBubble
# shows it without a control: "foot" where it does, centred and 16 px
# above the window's bottom, inside the window; else what is wrong.
BUBBLE_FOOT = """(text) => {
  const b = document.getElementById('bubble');
  if (!b || !b.getClientRects().length) return 'no bubble';
  if (b.textContent !== text) return 'it says ' + JSON.stringify(b.textContent);
  const r = b.getBoundingClientRect();
  const w = document.documentElement.clientWidth, h = document.documentElement.clientHeight;
  if (!b.classList.contains('foot')) return 'at a control: ' + JSON.stringify(r);
  if (Math.abs((r.left + r.right) / 2 - w / 2) > 1 || Math.abs(h - 16 - r.bottom) > 1 || r.left < -0.5 || r.right > w + 0.5) return 'not at the foot: ' + JSON.stringify(r);
  return 'foot';
}"""


def wait_bubble_foot(page, text, seconds=3):
    """Waits, for seconds (scaled), until the bubble says text at the
    window's foot (BUBBLE_FOOT), and returns "foot", or what was wrong at
    the last look (LookThrew where it threw: looked): a copy that closes the
    menu its control is in says it there (AP MobileApp, D115-D)."""
    end = time.time() + scaled(seconds)
    while True:
        where, err = looked(page, lambda: page.evaluate(BUBBLE_FOOT, text))
        if where == "foot":
            return where
        if time.time() >= end:
            if err is not None:
                raise gave_up("wait_bubble_foot", seconds, err) from err
            return where
        page.wait_for_timeout(50)


# --- the tooltip ------------------------------------------------------------

# The page's tooltip (ui/src/shared/tooltip.tsx) while it shows: its text,
# role and aria-hidden, its box, the window's size, the modal dialog it is
# drawn in (null for the body) and its z-index; null while it does not
# show. #tooltip is drawn while a tip shows, and not otherwise.
TOOLTIP = """() => {
  const b = document.getElementById('tooltip');
  if (!b || !b.getClientRects().length) return null;
  const r = b.getBoundingClientRect();
  const d = b.closest('dialog');
  return { text: b.textContent, role: b.getAttribute('role'), hidden: b.getAttribute('aria-hidden'), left: r.left, right: r.right, top: r.top,
           bottom: r.bottom, width: document.documentElement.clientWidth, height: document.documentElement.clientHeight,
           dialog: d ? d.id || d.className || 'dialog' : null, z: Number(getComputedStyle(b).zIndex) };
}"""

# Where the tooltip shows against the element of sel: "above" or "below" it,
# at most 8 px from it, centred on it or, where the window has no room for
# that, 16 px inside the window's side, and inside the window; else what is
# wrong. Its text is the element's data-tip, and where a modal dialog is
# open it is drawn in the dialog that holds the element, the top layer
# hiding what is in the body.
TOOLTIP_AT = """(sel) => {
  const b = document.getElementById('tooltip');
  const el = document.querySelector(sel);
  if (!el) return 'no element ' + sel;
  if (!b || !b.getClientRects().length) return 'no tooltip';
  if (b.textContent !== el.dataset.tip) return 'it says ' + JSON.stringify(b.textContent) + ', not ' + JSON.stringify(el.dataset.tip);
  const dialog = el.closest('dialog');
  if (dialog && !dialog.contains(b)) return 'outside its dialog';
  if (!dialog && b.closest('dialog')) return 'in a dialog the element is not in';
  const r = b.getBoundingClientRect(), c = el.getBoundingClientRect();
  const w = document.documentElement.clientWidth, h = document.documentElement.clientHeight;
  if (r.left < -0.5 || r.right > w + 0.5 || r.top < -0.5 || r.bottom > h + 0.5) return 'outside the window: ' + JSON.stringify(r);
  const off = (r.left + r.right) / 2 - (c.left + c.right) / 2;
  if (Math.abs(off) > 1 && !(off > 0 ? r.left <= 16.5 : r.right >= w - 16.5)) return 'not centred on it: ' + off.toFixed(1) + ' px';
  if (r.bottom <= c.top + 0.5 && c.top - r.bottom <= 8) return 'above';
  if (r.top >= c.bottom - 0.5 && r.top - c.bottom <= 8) return 'below';
  return 'far from it: ' + JSON.stringify({ tooltip: r, it: c });
}"""


# The icon-only buttons and summaries the page shows now, in the page's
# open menus and fold-ups only where the user can see them: each as
# where it is, its name, its title, its tip, its description. A text of
# letters or digits makes a button no icon-only one; a character such as ×
# or ⋯ does not.
ICON_ONLY = """() => {
  const where = (e) => { const p = []; for (let x = e; x && x !== document.body && p.length < 4; x = x.parentElement) p.push(x.tagName.toLowerCase() + (x.id ? '#' + x.id : '') + (typeof x.className === 'string' && x.className.trim() ? '.' + x.className.trim().split(/\\s+/).slice(0, 2).join('.') : '')); return p.join(' < '); };
  const closed = (e) => {
    for (let d = e.closest('details'); d; d = d.parentElement && d.parentElement.closest('details')) {
      const sum = d.querySelector(':scope > summary');
      if (!d.open && !(sum && sum.contains(e))) return true;
    }
    return false;
  };
  const out = [];
  for (const el of document.querySelectorAll('button, summary, a.icon-btn')) {
    if (!el.getClientRects().length || closed(el) || el.closest('[hidden], .hidden')) continue;
    const text = (el.innerText || '').trim();
    if (/[\\p{L}\\p{N}]/u.test(text.replace(/[⌃⌄]/g, ''))) continue;
    out.push({ at: where(el), name: el.getAttribute('aria-label'), title: el.getAttribute('title'), tip: el.dataset.tip || null, desc: el.getAttribute('aria-description') });
  }
  return out;
}"""

def lacking_tooltip(page, where):
    """The icon-only buttons and summaries the page shows now (ICON_ONLY)
    as (the list of where each is, what is wrong with each): each has the
    page's tooltip, data-tip, which says its description, that is its title
    where it had one that says more than its name, else its name; has a
    name; and has no title of the browser's, which would show a second
    tooltip. where names the page's state in each line."""
    seen, wrong = [], []
    for e in page.evaluate(ICON_ONLY):
        seen.append(e["at"])
        tip = e["tip"]
        if not tip:
            wrong.append(f"{where}: no tooltip: {e}")
        elif e["title"] is not None:
            wrong.append(f"{where}: a title of the browser's beside the tooltip: {e}")
        elif tip != (e["desc"] or e["name"]):
            wrong.append(f"{where}: its tip is neither its description nor its name: {e}")
        elif not e["name"]:
            wrong.append(f"{where}: no name: {e}")
    return seen, wrong


# The headings the page shows now, in the order of the page, each with the
# level its element has, the kind of title it is by the model of the
# headers (AP UiCleanup, Block 8; docs/ui-internals.md "Headers and their levels")
# and, for a caption, whether it stands inside a group (a box of groupBoxes),
# and its look as the style gives it (font size, weight and the line above):
# the product's name (h1, the header's), a page's title (h2: the page bar's,
# Rooms' own, the log's and the app's Servers'), a card's (the head of a
# section card, a tile's, the app's Add page), a group's (.group-title), a
# caption (.caption), a title of a dialog, the box of the messages' help
# and what a dialog's steps title, whose outline is its own, or the name of
# a panel or of the scheme editor, which stay what they are; anything else
# is "none". A heading that is not drawn (display, visibility, a closed
# fold, a hidden ancestor) is left out, one that only a screen reader meets
# is not. The outlines: the page's, and each open dialog's apart.
HEADINGS = """(groupBoxes) => {
  const H = 'h1, h2, h3, h4, h5, h6';
  const PAGE = '.page-bar > *, .page-bar .page-title > *, #rooms-title, #logview > .tile-head > *, #servers > .tile-head > *';
  const CARD = '.section-head > *, .tile-head > *, .tile-head button > *, #add .connect-sub, #cube-page-body > .cube-page-name';
  const OWN = '.server-panel-title, #scheme-editor-title';
  const kindOf = (h) => {
    if (h.matches('.group-title')) return 'group';
    if (h.matches('.caption')) return 'caption';
    if (h.closest('dialog, [role="dialog"]')) return 'dialog';
    if (h.matches('.brand-name')) return 'product';
    if (h.matches(PAGE)) return 'page';
    if (h.matches('.cube-card h4.room-name, .cube-card h4.line-name, .unlisted h4')) return 'room';
    if (h.matches(CARD)) return 'card';
    if (h.matches(OWN)) return 'own';
    return 'none';
  };
  const out = [];
  for (const h of document.querySelectorAll(H)) {
    if (!h.checkVisibility({ visibilityProperty: true, contentVisibilityAuto: true }) || h.closest('[hidden], .hidden')) continue;
    const dlg = h.closest('dialog, [role="dialog"]');
    const cs = getComputedStyle(h);
    out.push({
      tag: h.tagName.toLowerCase(), level: Number(h.tagName[1]), kind: kindOf(h), text: (h.querySelector('.group-title-text') || h).textContent.trim().slice(0, 40),
      grouped: !!groupBoxes.length && !!h.closest(groupBoxes.join(', ')), tiled: !!h.closest('.tile.room'), look: [cs.fontSize, cs.fontWeight, cs.borderTopWidth],
      outline: dlg ? (dlg.id || dlg.className || 'dialog') : 'page',
    });
  }
  return out;
}"""

# The level each kind of title has by the model of the headers.
HEADING_LEVEL = {"product": 1, "page": 2, "card": 3, "group": 4, "room": 4}


def heading_levels(page, where, group_boxes=(".repair-box",)):
    """The headings the page shows now (HEADINGS) as (what it saw, what is
    wrong with each), the one walk of the headers' levels (AP UiCleanup,
    Block 8): the product's name is an h1, a page's title an h2, a card's
    an h3, a room's in a Cube's card (and
    Devices without a room) an h4, a group's an h4 and a caption an h4, or an h5 inside a group
    (a box of group_boxes, where a GroupTitle heads it), a group's and a
    caption's each a level lower in a room's tile, headed by an h4; a heading that is
    none of these, a dialog's, a panel's and the scheme editor's aside,
    has no level of the model; and, in each outline (the page's, a
    dialog's), a level falls by any steps and rises by one at most, so
    that none is skipped, the page's outline starting at its h1. where
    names the page's state in each line of the second list; the first has
    a dict for each heading seen: its kind, tag, level, text and look
    (font size, weight and the width of the line above), for a test that
    compares the looks of a kind."""
    seen, wrong = [], []
    last = {}
    for h in page.evaluate(HEADINGS, list(group_boxes)):
        said = f'{h["tag"]} "{h["text"]}"'
        seen.append({"kind": h["kind"], "tag": h["tag"], "level": h["level"], "text": h["text"], "look": tuple(h["look"])})
        want = HEADING_LEVEL.get(h["kind"])
        if h["kind"] == "group" and h["tiled"]:
            want += 1
        if h["kind"] == "caption":
            want = (5 if h["grouped"] else 4) + h["tiled"]
            if h["level"] != want:
                wrong.append(f'{where}: a caption is an h{want} {"inside" if h["grouped"] else "outside"} a group, not an {h["tag"]}: {said}')
        elif h["kind"] == "none":
            wrong.append(f"{where}: a heading of no level of the model: {said} ({h['outline']})")
        elif want is not None and h["level"] != want:
            wrong.append(f'{where}: a {h["kind"]} title is an h{want}, not an {h["tag"]}: {said}')
        before = last.get(h["outline"])
        if before is None and h["outline"] == "page" and h["level"] != 1:
            wrong.append(f"{where}: the page's first heading is an h1, not {said}")
        elif before is not None and h["level"] > before + 1:
            wrong.append(f"{where}: a level skipped in {h['outline']}: {said} after an h{before}")
        last[h["outline"]] = h["level"]
    return seen, wrong


def tooltip(page):
    """The page's tooltip while it shows (TOOLTIP), None while it does
    not."""
    return page.evaluate(TOOLTIP)


def tooltip_at(page, sel):
    """Where the tooltip shows against the element of sel: "above" or
    "below" it, else what is wrong (TOOLTIP_AT)."""
    return page.evaluate(TOOLTIP_AT, sel)


def tip_of(page, sel):
    """What the tooltip of the element of sel says, its data-tip: the
    element's title where it has one, else its accessible name
    (ui/src/shared/tooltip.tsx); None for an element with none. A button
    keeps no native title then, which would show a second tooltip."""
    return page.evaluate("(sel) => { const e = document.querySelector(sel); return e ? e.dataset.tip || null : undefined; }", sel)


# --- one moment ------------------------------------------------------------

# The boxes of elements read in one turn of the page's, each as
# Playwright's bounding_box gives it (x, y, width and height in the
# viewport's pixels), None for one that is not drawn, "gone" for one that
# left the document after it was found.
BOXES = """(els) => els.map((e) => {
  if (!e.isConnected) return "gone";
  if (!e.getClientRects().length) return null;
  const r = e.getBoundingClientRect();
  return { x: r.x, y: r.y, width: r.width, height: r.height };
})"""


def boxes(page, *targets, seconds=5):
    """The boxes of targets, each a selector or a Locator, read at one
    moment of the page's, in one evaluate, each as bounding_box gives it
    (None for an element not drawn): for a check that compares where
    elements are, since the page may draw between two calls. The server's
    poll drew a device's values above the pairing form between the form's
    two bounding_box() calls, and the limit, read second, came out 78 px
    below the box it sits above (test_pairing.py, AP SteadyTests, Block
    13). Each target is found as bounding_box finds it, one element,
    waited for; where one was drawn anew between its finding and the read,
    all are found and read again, within seconds (scaled)."""
    end = time.monotonic() + scaled(seconds)
    while True:
        handles = [(page.locator(t) if isinstance(t, str) else t).element_handle() for t in targets]
        try:
            got = page.evaluate(BOXES, handles)
        finally:
            for h in handles:
                h.dispose()
        if "gone" not in got:
            return got
        if time.monotonic() >= end:
            gone = [str(t) for t, b in zip(targets, got) if b == "gone"]
            raise AssertionError(f"the boxes at one moment: {', '.join(gone)} drawn anew at every read for {scaled(seconds):g} s")


def assert_over_rooms(page, target, seconds=5):
    """target, a selector or a Locator, lies over the rooms: its top above
    the first room's, the two boxes read at one moment (boxes) and looked
    at until they hold (settled, for seconds, scaled), since the page may
    draw above them between two reads. For a notice at the top of the page,
    which the rooms stand under."""
    held, got = settled(page, lambda: boxes(page, target, page.locator(".room").first), lambda g: g[0]["y"] < g[1]["y"], seconds)
    assert held, f"over the rooms: {got}"


# --- a fold ---------------------------------------------------------------

# A fold's summary clicked, and the fold's toggle event taken, in ms
# milliseconds at most: the event, which tells the page's part the fold's
# new state (Fold's onToggle), comes in a task of its own after the
# click, and a part that starts anew at it (#me-password and .user-panel
# start their password fields anew) drops what the test did inside the
# fold before it. A click that toggles nothing fails once ms have passed,
# not at the test's end. Resolves to whether the fold is open.
FOLD_TOGGLE = """([sel, ms]) => new Promise((done, fail) => {
  const d = document.querySelector(sel);
  if (!d) {
    fail(new Error("no fold " + sel));
    return;
  }
  const took = () => {
    clearTimeout(timer);
    setTimeout(() => done(d.open), 0);
  };
  const timer = setTimeout(() => {
    d.removeEventListener("toggle", took);
    fail(new Error("no toggle event of " + sel + " within " + ms + " ms"));
  }, ms);
  d.addEventListener("toggle", took, { once: true });
  d.querySelector(":scope > summary").click();
})"""


def toggle_fold(page, sel, seconds=3):
    """The fold sel, a <details>, opened or closed by its summary, its
    toggle event taken within seconds (scaled) and the part drawn again
    (frames); returns whether it is open."""
    is_open = page.evaluate(FOLD_TOGGLE, [sel, int(scaled_ms(seconds))])
    frames(page)
    return is_open


def open_fold(page, sel, seconds=3):
    """The fold sel open, its toggle event taken (toggle_fold) where it
    was closed."""
    if not page.evaluate("(sel) => document.querySelector(sel).open", sel):
        assert toggle_fold(page, sel, seconds), f"the fold {sel} opens"


def close_fold(page, sel, seconds=3):
    """The fold sel closed, its toggle event taken (toggle_fold) where it
    was open."""
    if page.evaluate("(sel) => document.querySelector(sel).open", sel):
        assert not toggle_fold(page, sel, seconds), f"the fold {sel} closes"


def open_details(details):
    """The <details> of the Locator details opened by its summary where it
    is closed, each call within a look's time (look_ms): a step of a look
    (settled) at a list that the page draws anew, closed, at an event or a
    read, which fails that look and the next opens it again. A fold whose
    toggle event a part takes is opened with open_fold."""
    if not details.evaluate("(d) => d.open", timeout=look_ms()):
        details.locator(":scope > summary").click(timeout=look_ms())


def open_system_panel(page, sel):
    """System settings shown and the panel of sel (a user's, a role's, a
    provider's, an integration's) open by its own summary; the panel."""
    show_view(page, "system")
    panel = page.locator(sel)
    panel.wait_for()
    if not panel.evaluate("(d) => d.open"):
        panel.locator("> summary").click()
    return panel


# --- the page's start -----------------------------------------------------

# How long the page's start may take, before the scale: longer than the
# page's own limit of a read, API_WAIT_MS of app.js (20 s), so that a
# read the server answers late is the page's to give up, which it says
# on its message line, and not a wait of the test's that ends first.
START_SECONDS = 30


def wait_started(page, api, seconds=START_SECONDS, selector=".room", state="visible"):
    """Waits until the page's start is over, its room tiles drawn (the
    element of selector, in state, as wait_for_selector takes it), for
    seconds (scaled): the page fixture's wait after its goto,
    own_page's and wait_rooms'. api is an ApiReads made before the
    start; on a timeout an AssertionError names the API reads still open
    and the page's message line, which say which read the start waited
    for."""
    if selector == ".room" and state == "visible":
        selector = ".room:visible"  # the Cubes' cards stay in the page, hidden, while an apartment is shown
    try:
        page.wait_for_selector(selector, state=state, timeout=scaled_ms(seconds))
    except PlaywrightTimeout:
        raise AssertionError(f"the page's start: no {selector} {state} within {scaled(seconds):g} s; "
                             f"the API reads still open: {', '.join(api.pending()) or 'none'}; "
                             f"the message line: {message_line(page) or 'empty'}") from None


def wait_rooms(page, selector=".room", state="visible"):
    """Waits until the page shows its room tiles after a load, a reload or
    a sign-in of the test's own, as the page fixture waits for the page's
    start (wait_started): START_SECONDS, scaled, longer than the page's
    own limit of a read, and on a timeout the API reads still open and the
    page's message line. With state="attached" the tiles are there, shown
    or not, as on a page whose address shows another view."""
    wait_started(page, api_reads(page), selector=selector, state=state)


# --- the sign-in ------------------------------------------------------------

# The sign-in card is open, and the leaving dialog the page asks first.
DIALOG_OPEN = "document.getElementById('login-dialog').open"
LEAVING_DIALOG = "#leaving dialog.forms-dialog"

_SIGN_IN_WAITS = ("rooms", "started", "scoped", None)


def fresh(new_context):
    """A browser context of its own with the token and nothing else."""
    from conftest import TOKEN, URL  # conftest imports this file
    ctx = new_context()  # not own_page: this helper has no guard or watch to give it
    ctx.add_init_script(f"localStorage.setItem('massimo.token', {TOKEN!r})")
    page = ctx.new_page()
    page.goto(URL)
    wait_rooms(page)
    return page


def rule_row(page, kind):
    """The row of a kind's rule on Notifications."""
    return page.locator(f"#notify-rules .notify-row[data-kind={kind}]")


def sign_in(page, user=None, password=None, *, key=None, wait="rooms"):
    """The sign-in card's sign-in, the one way a test signs in: the card
    open first (it is waited for), then the password way with user and
    password, or the API key's way with key (key=True: the owner's key of
    the suite, UI_TEST_TOKEN; a string: that key). The stream's tickets
    are taken before the submit (stream_tickets), and wait says what the
    test waits for after it:

    "rooms" (the default): the card closed, the page's start over
    (started_again: a ticket asked for after the submit and the stream
    open, which the page asks last, once who is in and the settings are
    read and applied) and the room tiles drawn (wait_rooms): the page a
    test goes on from, as the page fixture's after its goto.

    "started": the card closed and the page's start over, no tiles: for a
    page the sign-in leaves on another view (the log, Notifications), where
    no tile is shown.

    "scoped": the card closed and the page of a user bounded by a stay or
    a maker started (own_page's ready="scoped": who is in names a scope and
    a poll has run), no tile and no Cube stream: for a guest without a stay,
    which the page of Apartments v1.5, Block 10, part 10a leaves with no room
    to wait for and no ticket to be asked.

    None: the submit only, nothing waited for: a refusal, the card under
    test (its keep slider, its focus), or a wait of the caller's own, as
    started_again(page, seen, before=1) where a ticket refused before is
    asked again, with the seen of stream_tickets taken before the call.

    There is no fixed pause after it: a test that counts what the start
    asks (one ticket, one read of who is in) waits for the quiet it checks
    with settled, held_stream or answered. A new way to sign in extends
    this helper, and no test signs in with a card of its own."""
    assert wait in _SIGN_IN_WAITS, f"sign_in: wait is one of {_SIGN_IN_WAITS}, not {wait!r}"
    assert (user is not None) != (key is not None), "sign_in: the password way (user, password) or the key's way (key)"
    assert wait_until(page, DIALOG_OPEN, 10), "the sign-in asked for"
    seen = stream_tickets(page)
    if user is not None:
        page.locator("#login-user").fill(user)
        page.locator("#login-password").fill(password)
        page.locator("#login-form button[type=submit]").click()
    else:
        page.locator("#login-ways .login-way[data-way='key']").click()
        page.locator("#login-token").fill(os.environ.get("UI_TEST_TOKEN", "") if key is True else key)
        page.locator("#login-key-form button[type=submit]").click()
    if wait is None:
        return
    assert wait_until(page, f"!({DIALOG_OPEN})", 10), "the sign-in closed"
    assert wait_until(page, "!document.body.classList.contains('signed-out')", 5), "the page is shown"
    if wait == "scoped":
        assert wait_until(page, "state.me && state.me.scope && state.lastPoll", 15), "the scoped user's start is over"
        return
    started_again(page, seen, seconds=START_SECONDS)
    if wait == "rooms":
        wait_rooms(page)


# HIDE_PAGE hides the page as a browser does where its tab goes to the
# background, and takes the pretence back, so that the page lives on: what
# waits is sent at once (flushPreferences of login.js).
HIDE_PAGE = """() => { Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true });
  document.dispatchEvent(new Event('visibilitychange'));
  delete document.visibilityState; }"""


def expire(page):
    """The session taken as expired: a token the server does not know, and
    a request that meets its 401, which asks for a sign-in."""
    page.evaluate("() => { setToken('expired-session'); loadMe(); }")
    assert wait_until(page, DIALOG_OPEN, 5), "the sign-in asked for"


def sign_out_asked(page):
    """Sign out, through the leaving dialog where a form has changes."""
    sign_out(page)
    assert wait_until(page, "%s || !!document.querySelector(%s)?.open" % (DIALOG_OPEN, json.dumps(LEAVING_DIALOG)), 5), \
        "signed out or asked first"
    if page.evaluate("!!document.querySelector(%s)?.open" % json.dumps(LEAVING_DIALOG)):
        page.locator(LEAVING_DIALOG + " .dialog-go").click()


def sign_off(page, how):
    """The session ended as how says, then the operator in (sign_in, the
    tiles shown): "sign-out", through the leaving dialog where it asks
    (sign_out_asked), or anything else, the session taken as expired
    (expire), the operator signed in after it."""
    if how == "sign-out":
        sign_out_asked(page)
    else:
        expire(page)
    sign_in(page, "operator", OPERATOR_PASSWORD)
    assert page.evaluate("state.me.user.name") == "operator", "the operator is in"


def sessions_of(user):
    """The ids of the user's live sessions at the server."""
    from conftest import api_call  # conftest imports this file
    return {t["id"] for t in api_call("GET", f"api/v1/users/{user}/tokens") or [] if t.get("kind") == "session"}


# --- the users and keys a test makes -------------------------------------

def password_user(name, role="operator", password=None):
    """A user made anew with a password (FACTOR_PASSWORD by default) and no second factor; of version 1 until its first sign-in. The test
    removes the user (remove_user)."""
    from conftest import api_call  # conftest imports this file
    remove_user(name)
    api_call("POST", "api/v1/users", {"name": name, "role": role, "password": password or FACTOR_PASSWORD})


def remove_user(name):
    """A user the test made, gone again; none is fine (a 404)."""
    from conftest import api_call  # conftest imports this file
    undo(f"the user {name}", lambda: api_call("DELETE", "api/v1/users/" + name))


# --- the apartments a test makes ----------------------------------------------

def key_of(case, tail=""):
    """An apartment key of this case's own: the cases of a file share one server."""
    return f"t{case.width}{case.lang}{tail}"


def make_apartment(case, after_pages, tail="", name="Casa"):
    """An apartment made by the API, removed once the test's pages are closed
    (a read the page has under way meets no 404); its key and uid."""
    from conftest import api_call  # conftest imports this file
    key = key_of(case, tail)
    undo(f"the apartment {key}", lambda: api_call("DELETE", "api/v1/apartments/" + key))
    made = api_call("POST", "api/v1/apartments", {"key": key, "name": name})
    after_pages(lambda: undo(f"the apartment {key}", lambda: api_call("DELETE", "api/v1/apartments/" + key)))
    return key, made["uid"]


def apartment_with_rooms(case, after_pages, tail="", name="Casa"):
    """make_apartment holding every room of the set's Cube (the rooms the
    server has a uid of): its key, its uid and those rooms as the Cube's
    view gives them."""
    from conftest import CUBE, api_call  # conftest imports this file
    key, uid = make_apartment(case, after_pages, tail, name)
    rooms = [r for r in api_call("GET", f"api/v1/cubes/{CUBE}/rooms") or [] if r.get("room_uid")]
    assert rooms, "the set's Cube has rooms the server knows"
    for r in rooms:
        api_call("PUT", f"api/v1/apartments/{key}/rooms/{r['room_uid']}")
    return key, uid, rooms


GUEST_PASSWORD = "quiet-harbour-attempt"
LONG_AGO = "2000-01-01T00:00"  # a stay's start and end, both over
LONG_OVER = "2000-06-01T00:00"


def guest_session(name):
    """A session of the user name, made with GUEST_PASSWORD, by the password
    sign-in (POST api/v1/login)."""
    from conftest import URL, api_open  # conftest imports this file
    req = urllib.request.Request(URL.rstrip("/") + "/api/v1/login", method="POST", headers={"Content-Type": "application/json"},
                                 data=json.dumps({"user": name, "password": GUEST_PASSWORD, "label": "ui-test"}).encode())
    with api_open(req, 10) as resp:
        return json.loads(resp.read())["token"]


class Stay:
    """A stay of a user in an apartment, a row written to the set's store as
    the stay routes write it, from starts to ends (local times
    of the apartment, None for none); end() ends it in the past and remove()
    takes it away again."""

    def __init__(self, user, apartment_uid, starts=LONG_AGO, ends=None):
        if not os.environ.get("UI_TEST_SERVE_LOG"):
            import pytest  # the kit needs it nowhere else
            pytest.skip("the set's store is not known: a stay is written there")
        self.path = data_path("massimo.db")
        self.uid = "01a9b000-0000-7000-8000-" + own_id()[:12]
        at = time.strftime("%Y-%m-%dT%H:%M:%S.000Z", time.gmtime())
        self.run("INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, ends_local, created_at, updated_at, origin) "
                 "SELECT ?, a.id, u.uuid, ?, ?, ?, ?, '' FROM apartments a, users u WHERE a.uuid = ? AND u.name = ?",
                 (self.uid, starts, ends, at, at, apartment_uid, user))
        self.run("UPDATE users SET scoped = 1 WHERE name = ?", (user,))

    def run(self, sql, args):
        db = sqlite3.connect(self.path, timeout=30)
        try:
            db.execute(sql, args)
            db.commit()
        finally:
            db.close()

    def end(self):
        """The stay over, so that the user's scope is empty."""
        self.run("UPDATE apartment_users SET starts_local = ?, ends_local = ? WHERE uuid = ?", (LONG_AGO, LONG_OVER, self.uid))

    def remove(self):
        self.run("DELETE FROM apartment_users WHERE uuid = ?", (self.uid,))


class GuestSet:
    """What a test of a user limited to apartments sets up: apartments, each
    with a room of the set's Cube, a guest (role another one) and the stays
    the test gives it."""

    def __init__(self, case, after_pages, count=2, role="guest"):
        from conftest import CUBE, api_call  # conftest imports this file
        rooms = [r for r in api_call("GET", f"api/v1/cubes/{CUBE}/rooms") or [] if r.get("room_uid")]
        assert len(rooms) >= count, f"the set's Cube has {count} rooms the server knows"
        self.rooms, self.apartments, self.stays = rooms, [], []
        for i in range(count):
            key, uid = make_apartment(case, after_pages, "sc%d" % i, "Stay%d" % i)
            api_call("PUT", f"api/v1/apartments/{key}/rooms/{rooms[i]['room_uid']}")
            self.apartments.append((key, uid))
        self.name = "gst-" + own_id()[:12]
        api_call("POST", "api/v1/users", {"name": self.name, "role": role, "password": GUEST_PASSWORD})
        after_pages(lambda: ([s.remove() for s in self.stays], remove_user(self.name)))

    def stay(self, i, starts=LONG_AGO, ends=None):
        """A stay in the i-th apartment."""
        s = Stay(self.name, self.apartments[i][1], starts, ends)
        self.stays.append(s)
        return s

    def uid(self, i):
        return self.apartments[i][1]

    def page(self, new_context, guard, watch, **args):
        """The guest's page, its start over."""
        return own_page(new_context, guard, watch, token=guest_session(self.name), ready="scoped", **args)


# The apartments' choice in the header (header/Choice.tsx): an entry per apartment by "apt:" and its uid, and, for who reads Cubes, first
# the entry that leads back to the Cubes' cards.
APARTMENT_ITEM = "#apartment-menu .menu-items button[data-value='%s']"
CUBES_ITEM = "#apartment-menu .menu-items button:not([data-value^='apt:'])"


def apartment_item(page, uid):
    """The apartments' choice's entry of an apartment, by its uid; in the
    page whether the choice is open or not."""
    return page.locator(APARTMENT_ITEM % ("apt:" + uid))


def _choose(page, item):
    """The apartments' choice opened and an entry chosen, as a user does."""
    menu = page.locator("#apartment-menu")
    if menu.get_attribute("open") is None:
        menu.locator(":scope > summary").click()
    item.click()


def choose_apartment(page, uid, seconds=10):
    """An apartment chosen in the apartments' choice, as a user does, once
    the choice lists it (the page reads the apartments as the choice opens
    and where it restores one: the test has it read at once), and the page
    showing its rooms: state.apt is it and the rooms are its own
    (state.roomsOf)."""
    page.evaluate("MassimoParts.header.loadApartments()")
    assert wait_until(page, "document.querySelector(%s) !== null" % json.dumps(APARTMENT_ITEM % ("apt:" + uid)), seconds), \
        "the choice lists the apartment"
    _choose(page, apartment_item(page, uid))
    assert wait_until(page, "state.apt && state.apt.uid === %s && state.roomsOf === 'apt:' + state.apt.uid && state.rooms.length > 0" % json.dumps(uid), seconds), \
        "the apartment's rooms are shown"


def show_cubes(page, serial=None, seconds=10):
    """The way back from an apartment to the Cubes' cards by the choice's
    first entry, as a user does; with serial, that Cube then looked at
    (look_at_cube)."""
    _choose(page, page.locator(CUBES_ITEM).first)
    assert wait_until(page, "!state.apt && state.roomsOf === state.serial", seconds), "the Cubes are shown"
    if serial:
        look_at_cube(page, serial)
        assert wait_until(page, "state.serial === %s && state.roomsOf === %s" % (json.dumps(serial), json.dumps(serial)), seconds), "that Cube is seen"


def apartment_tile(page, room_uid):
    """A room's tile in an apartment's view, by the room's uid (its data-id
    there; a Cube's view has the room's number): a locator."""
    return page.locator(f"{_ROOM_TILE}[data-id='{room_uid}']")


def remove_role(key):
    """A role the test made, gone again once no user has it; none is fine (a 404)."""
    from conftest import api_call  # conftest imports this file
    undo(f"the role {key}", lambda: api_call("DELETE", "api/v1/roles/" + key))


def revoke_keys(label, *, exact=False):
    """The operator's API keys whose label starts with label (with exact,
    whose label is label) revoked, so that the four cases leave the server
    as they found it."""
    from conftest import api_call  # conftest imports this file
    for tk in api_call("GET", "api/v1/users/operator/tokens") or []:
        got = tk.get("label") or ""
        if (got == label) if exact else got.startswith(label):
            api_call("DELETE", "api/v1/users/operator/tokens/%d" % tk["id"])


# --- a second factor -------------------------------------------------------

# The password of the users a test gives a second factor: neither a user's
# name nor massimo in it, which the password's rule refuses.
FACTOR_PASSWORD = "violet-harbour-lamp"


def totp_code(secret, offset=0):
    """The six digits an authenticator app shows for secret (base32, in
    groups) at the time step of now, or offset steps of 30 s from it (RFC
    6238, HMAC-SHA-1). The server takes the step before and after now's,
    and each step once: after a code at one offset, only a higher one is
    taken."""
    key = base64.b32decode(secret.replace(" ", ""))
    step = int(time.time()) // 30 + offset
    mac = hmac.new(key, step.to_bytes(8, "big"), hashlib.sha1).digest()
    at = mac[-1] & 0xF
    return "%06d" % ((int.from_bytes(mac[at:at + 4], "big") & 0x7FFFFFFF) % 1000000)


def wrong_totp(secret):
    """Six digits that are none of the codes the server takes now."""
    right = {totp_code(secret, n) for n in (-2, -1, 0, 1, 2)}
    return next(c for c in ("000000", "111111", "222222", "333333", "444444", "555555") if c not in right)


def confirm_factor(name, token, secret):
    """The first code of a secret that name's session token asked for sent
    (PUT api/v1/users/<name>/second-factor), as the step before now's, so
    that the test has now's and the next left (totp_code, offsets 0 and 1);
    the answer's JSON, with the recovery codes. That code is good only to
    the end of now's step (the server takes the step before, now's and the
    next), so where a step passed between its making and the server's check
    (a 403) it is sent once more, made anew."""
    from conftest import api_call  # conftest imports this file
    path = f"api/v1/users/{name}/second-factor"
    try:
        return api_call("PUT", path, {"code": totp_code(secret, -1)}, token=token)
    except urllib.error.HTTPError as e:
        if e.code != 403:
            raise
        return api_call("PUT", path, {"code": totp_code(secret, -1)}, token=token)  # a step passed meanwhile


def enrol_factor(name, token, password=None, proof=None):
    """The second factor of user name turned on through its session token,
    as the user itself does it, by the API: the secret asked for (the
    change takes password, or proof, a proof of it, in its header), its
    first code sent by confirm_factor (the step before now's, with the step
    retry); (its secret, its recovery codes)."""
    from conftest import api_call  # conftest imports this file
    secret = api_call("POST", f"api/v1/users/{name}/second-factor", token=token, password=password, proof=proof)["secret"]
    return secret, confirm_factor(name, token, secret)["recovery_codes"]


def factor_user(name, password=FACTOR_PASSWORD, role="operator"):
    """A user made anew with a password and a second factor turned on
    (enrol_factor); (its secret, its recovery codes). The test removes the
    user (remove_user)."""
    from conftest import api_call  # conftest imports this file
    password_user(name, role, password)
    session = api_call("POST", "api/v1/login", {"user": name, "password": password, "label": "ui-test-enrol"})["token"]
    got = enrol_factor(name, session, password=password)
    api_call("POST", "api/v1/logout", token=session)
    return got


def new_code_shown(page):
    """The new one-time code the page shows once, kept."""
    shown = page.locator(".new-code-value")
    shown.wait_for()
    code = shown.inner_text()
    assert len(code) == 11 and code[5] == "-", f"a one-time code: {code!r}"
    page.locator(".new-code-kept").click()
    return code


def open_add_user(page):
    """Add a user chosen in the Users card's ⋯ and Password chosen in "Signs
    in with" (which starts at One-time code where the page is signed in with a
    session, and at Password else), as the tests of the password's pair want
    it (AP Dropdowns v1.4, Block 17)."""
    card_dots(page, "sys-users", "#user-add")
    page.locator("#user-new-name").wait_for()
    page.locator("#user-new-how").select_option("password")


def fill_pair(page, field, value):
    """A new password's pair filled with value (shared/password.tsx,
    NewPassword): the field of the id field and, where it is shown, its
    repetition, whose id is field + "-again" (the eye hides it while it
    shows the password, and it then holds the first's value)."""
    page.locator("#" + field).fill(value)
    again = page.locator("#" + field + "-again")
    if again.is_visible():
        again.fill(value)


def opaque_factor_user(new_context, guard, watch, name):
    """factor_user, its password then of version 2, which the app's proof
    needs (a user of version 1 is upgraded at its first password sign-in on
    a server's page, which this makes, in a page of its own, with the
    factor's current code: the password sign-in of login.js and the second
    step's answer, no card); (its secret, its recovery codes). The current
    code is spent, so the test takes the next (totp_code, offset 1)."""
    secret, recovery = factor_user(name)
    page = own_page(new_context, guard, watch, ready="card")
    page.evaluate("""([name, password, code]) => signIn(name, password, undefined, (step) =>
        apiRequest("POST", "api/v1/login/second", { pending: step.pending, code }, { auth: false }))""", [name, FACTOR_PASSWORD, totp_code(secret)])
    page.close()
    return secret, recovery


def code_factor_user(name, role="operator"):
    """A user without a password who signs in with one-time codes and has a
    second factor on too (AP AppPages, Block 13 (D25-A)); (its secret, its
    recovery codes, the session the user holds, the current one-time
    code). The session signs in with the first code, the factor is
    turned on (enrol_factor) with the second code as the proof of the
    change (POST api/v1/me/second-factor, in place of the password), so that the
    current code is the third; the factor's first code is the step before
    now's (as factor_user), leaving now's for the test (totp_code,
    offset 0). The test removes the user (remove_user)."""
    from conftest import api_call  # conftest imports this file
    first = api_call("POST", "api/v1/login/code", {"user": name, "code": code_user(name, role)})
    held = api_call("POST", "api/v1/login/second", {"pending": first["pending"], "new_code": True})
    token = held["token"]
    proof = api_call("POST", "api/v1/me/second-factor", {"code": held["setup_code"], "proof": True}, token=token)
    secret, recovery = enrol_factor(name, token, proof=proof["proof"])
    return secret, recovery, token, proof["setup_code"]


def one_time_code_for(name, reset=False):
    """A one-time code the owner makes for name: a signed-in person's, not
    a key's, and made while no capability is marked, which would limit the
    owner's session. With reset, name's second factor is reset and the code
    is the one the reset gives; else the code is made by Prepare 2FA…, the
    user's password, factor and sessions kept."""
    from conftest import api_call  # conftest imports this file
    owner = api_call("POST", "api/v1/login", {"user": "owner", "password": OWNER_PASSWORD, "label": "ui-test-code"})["token"]
    path, method = f"api/v1/users/{name}/second-factor", "DELETE" if reset else "POST"
    code = api_call(method, path if reset else path + "/code", token=owner, password=OWNER_PASSWORD)["setup_code"]
    api_call("POST", "api/v1/logout", token=owner)
    return code


def code_user(name, role="operator"):
    """A user made anew with a one-time code in place of a password, and
    the code. The owner makes it, signed in, since a key makes no code: so
    before a test marks a capability, which would limit the owner's
    session. The test removes the user (remove_user)."""
    from conftest import api_call  # conftest imports this file
    remove_user(name)
    owner = api_call("POST", "api/v1/login", {"user": "owner", "password": OWNER_PASSWORD, "label": "ui-test-code"})["token"]
    try:
        return api_call("POST", "api/v1/users", {"name": name, "role": role, "one_time_code": True}, token=owner,
                        password=OWNER_PASSWORD)["setup_code"]
    finally:
        api_call("POST", "api/v1/logout", token=owner)


# --- the password asked again ---------------------------------------------

# The header of a proof of the password (docs/api-v1.md, "The password
# asked again"; AP KeyLife v1.3, Block 9).
PROOF_HEADER = "X-Massimo-Password-Proof"
# The page's password dialog is open.
ASK_OPEN = "!!document.querySelector('dialog.password-ask[open]')"


def assert_password_kept(page, password, what, eye=True):
    """The password dialog's field after a wrong password, or the one
    whose code's step ended (AP AppPages v1.4, Block 16): it holds
    password, masked, in focus with the whole text selected, the eye of
    the page (eye: it has one, the server's setting being on; the connect
    page's has one where /healthz says so, Block 18) offering to show it;
    then the next typed key replaces the text, so that the field ends holding "x". The caller leaves the eye as it
    submitted: pressed to show the password, it is masked again here."""
    field = "password-ask-input"
    assert wait_until(page, f"document.activeElement && document.activeElement.id === '{field}'", 3), f"{what}: the focus in the field"
    s = page.evaluate(EYE_STATE, field)
    assert (s["type"], s["value"], s["focused"], s["caret"]) == ("password", password, True, [0, len(password)]), f"{what}: kept, masked, selected: {s}"
    assert s["eye"] == eye, f"{what}: the eye {'is' if eye else 'is not'} there: {s}"
    if eye:
        assert s["pressed"] == "false", f"{what}: the eye offers to show it: {s}"
    page.keyboard.type("x")
    assert page.locator(f"#{field}").input_value() == "x", f"{what}: the next typed key replaces it"


def proofs_of(page, path_part, method="PUT"):
    """The requests of method (a PUT by default) page sends to a path
    holding path_part, each as (its body, whether it carries a proof of
    the password), in order, as a list that fills while the page runs."""
    sent = []
    page.on("request", lambda r: sent.append((r.post_data_json, bool(r.headers.get(PROOF_HEADER.lower()))))
            if r.method == method and path_part in r.url else None)
    return sent


def answer_ask(page, user, password):
    """The password dialog open, asking for user's password (AP KeyLife
    v1.3, Block 9): its words name the user, the focus is in its field,
    and password is given; the dialog closed once it is taken."""
    assert wait_until(page, ASK_OPEN, 5), "the password asked in its dialog"
    ask = page.locator("dialog.password-ask")
    assert ask.locator(".password-ask-text").inner_text() == page.evaluate("(user) => t('passwordAsk.text', { user })", user), \
        f"its words name the user: {ask.locator('.password-ask-text').inner_text()!r}"
    assert wait_until(page, "document.activeElement && document.activeElement.id === 'password-ask-input'", 3), "the focus in its field"
    page.locator("#password-ask-input").fill(password)
    ask.locator("button[type=submit]").click()
    assert wait_until(page, "!" + ASK_OPEN, 10), "the dialog closes once the password is taken"


# A control of the page's, in the page's own content and in a corner of the
# window, with the focus, as the control that asks for the password has it,
# and a count of the clicks it gets; the ask, not awaited, its answer kept
# in window.__answer.
ASKED_FROM = """(user) => {
  const b = document.createElement('button');
  b.id = 'ask-opener';
  b.textContent = 'opener';
  Object.assign(b.style, { position: 'fixed', left: '0', top: '0', width: '12px', height: '12px', padding: '0' });
  window.__opened = 0;
  b.addEventListener('click', () => { window.__opened++; });
  document.querySelector('main').append(b);
  b.focus();
  window.__answer = 'waiting';
  MassimoParts.askPassword({ user, way: 'password' }).then((a) => { window.__answer = a; });
}"""


def ask_from(page, user):
    """The password dialog opened from a control of the page's own
    (ASKED_FROM: #ask-opener, which has the focus, and window.__answer,
    window.__opened), asking for user's password, and settled: open, its
    field visible, and the draws done that carry the form's late focus.
    dialog.show() gives the field the focus at the draw that opens the
    dialog, and the form's effect gives it again a frame later (a passive
    effect, which Preact flushes at the next animation frame and a task
    after); no signal shows that it ran, since its focus changes nothing
    on a field that has the focus already. A test that moves the focus to
    a node outside the dialog right after the open, and reads it, would
    meet that second focus between its own and its read on a loaded runner
    (test_an_escape_from_a_node_of_the_body_leaves_the_dialog, 1100-en and
    390-de on CI, 2026-12-18); the wait is for the draws (frames), never
    for a time. No other helper opens the dialog this way: answer_ask
    takes a dialog that is open and answers it, and keeps no control, nor
    its answer, in the page."""
    page.evaluate(ASKED_FROM, user)
    assert wait_until(page, ASK_OPEN, 5), "the dialog open"
    page.locator("#password-ask-input").wait_for(state="visible")
    frames(page)


# --- a page of its own ------------------------------------------------------


# The script that gives a page the app's JavaScript bridge
# (fake_bridge.js, window.__fakeBridgeConfig).
FAKE_BRIDGE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "fake_bridge.js")

# What own_page leaves out of a page that stands for itself: no who-is-in stub, no load.
_BARE = object()
_KEY = object()


def me_route(page, answer):
    """GET /api/v1/me answered by answer(): a dict, or None for the server's own answer."""
    def handle(route):
        body = answer()
        if body is None:
            return route.continue_()
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
    safe_route(page, "**/api/v1/me", handle)


def own_page(new_context, guard, watch, me=_BARE, *, app=None, bridge=None, bridge_token=_KEY, more=None, init=None, clock=False, url=None,
             address="", token=None, ready=None, fresh_preferences=False, **ctx_args):
    """A page of its own, in a context of its own (ctx_args go to
    new_context), watched for page errors, its requests noted in
    page.requests as (method, url): the one starter of the suite's own
    pages, as options say.

    Alone it is a bare page, not loaded and without the test's token, for
    a test that signs in by name (sign_in) or loads it itself.
    With me, the page is loaded at url (the server's by default, address
    added) with the owner's key as its token and GET /api/v1/me stubbed
    from its start (me_route): me a dict, or a function that gives one, or
    None for the server's own answer.
    token says the key without me: True for the owner's key, a string for
    another key, False for none, "first" for the owner's key at the page's
    first load alone, as a browser keeps it, so that a reload after the
    session ended starts with the token the page kept, where the page
    fixture's token comes back at every load.
    app: the login status of the app's bridge (FAKE_BRIDGE), where the
    page runs in the app, the key in the bridge's configuration
    (bridge_token, the owner's key by default, None for none; more adds
    to the configuration), and the page is loaded; bridge: the bridge's
    whole configuration, for a page that is not a server's (the Connect
    page).
    fresh_preferences: the server's preferences cleared first.
    init: a script run before the page's own. clock: under Playwright's
    clock, its time flowing until the test pauses it.
    ready loads the page (even without me) and waits for it: "card", the
    sign-in card open; "started", the room tiles shown and the stream open;
    "scoped", the page of a user a stay or a maker bounds, which reads no
    Cube and opens no Cube stream (AP Apartments v1.5, Block 10, part 10a):
    who is in read with its scope, and the first poll's pass over the Cubes
    (state.lastPoll, which names none) done; the rooms of its apartment
    and its stream are for the test to wait for."""
    from conftest import TOKEN, URL, clear_preferences  # conftest imports this file
    assert ready in (None, "card", "started", "scoped"), f"own_page: ready is 'card', 'started' or 'scoped', not {ready!r}"
    assert token in (None, True, False, "first") or isinstance(token, str), f"own_page: token is True, False, 'first' or a key, not {token!r}"
    stubbed = me is not _BARE
    if token is None:
        token = stubbed and app is None and bridge is None
    if fresh_preferences:
        clear_preferences()
    ctx = new_context(**ctx_args)
    if clock:
        ctx.clock.install()
    in_app = app is not None
    if app is not None and bridge is None:
        bridge = {"kind": "server", "token": TOKEN if bridge_token is _KEY else bridge_token, "login": app, **(more or {})}
    if bridge is not None:
        ctx.add_init_script(f"window.__fakeBridgeConfig = {json.dumps(bridge)};")
        ctx.add_init_script(path=FAKE_BRIDGE)
    elif token == "first":
        ctx.add_init_script("if (!sessionStorage.getItem('ui-test-token')) {"
                            f" sessionStorage.setItem('ui-test-token', '1'); localStorage.setItem('massimo.token', {TOKEN!r}); }}")
    elif token:
        key = TOKEN if token is True else token
        ctx.add_init_script(f"localStorage.setItem('massimo.token', {key!r})")
    if init:
        ctx.add_init_script(init)
    page = ctx.new_page()
    guard.page = page
    page.on("pageerror", lambda e: watch.problems.append(f"page error: {e}"))
    page.requests = []
    page.on("request", lambda r: page.requests.append((r.method, r.url)))
    if stubbed:
        me_route(page, me if callable(me) else (lambda: me))
    if stubbed or ready or in_app:
        page.goto((url or URL) + address)
    if ready == "card":
        page.locator("#login-dialog[open]").wait_for()
    elif ready == "started":
        wait_rooms(page)
        assert burst_in(page), "the stream is open, its states in"
    elif ready == "scoped":
        assert wait_until(page, "state.me && state.me.scope && state.lastPoll", 15), "the scoped user's start is over"
    return page


def stub_creation(page, posts=None, *, stage=None):
    """The owner's creation stubbed: the password's registration and the
    sign-in in the page (the sign-in's session is the owner's key), and
    POST /api/v1/users answered 201, its URL noted in posts where a list
    is given and, with stage (a dict), stage["me"] set to None, so that
    who is in is the server's own (the owner's key) from then on."""
    from conftest import TOKEN  # conftest imports this file

    def users(route):
        if route.request.method != "POST":
            return route.continue_()
        if posts is not None:
            posts.append(route.request.url)
        if stage is not None:
            stage["me"] = None
        route.fulfill(status=201, content_type="application/json", body="{}")
    safe_route(page, "**/api/v1/users", users)
    page.evaluate("""(token) => {
      registerPassword = async () => ({ record: "r", ksf: "m=19456,t=2,p=1" });
      signIn = async () => ({ token });
    }""", TOKEN)


# --- the page set up, a request told ----------------------------------------

def expert(page, on=True):
    """Expert mode for this page alone, as the rooms' tests set it: the
    setting in the page's state, not setSetting, which would store it on
    the server."""
    page.evaluate("(on) => { state.settings.expert = on; applySettings(); }", on)


def is_read(end, method="GET"):
    """A test of a request: of method (a GET), its path ending with end."""
    return lambda r: r.method == method and r.url.split("?")[0].endswith(end)


# --- the repairs' routes --------------------------------------------------

# The radio budget a repair's preview and run name, as the Cube reports it.
REPAIR_BUDGET = {"duty_cycle_pct": 3, "free_memory_slots": 50, "updated_at": "2026-11-15T10:00:00Z"}


def repair_nothing(repair, why):
    """The preview of a repair with nothing to send, and why."""
    return {"action": repair, "plan": "", "steps": [], "radiograms": 0, "duty_cost_pct": 0, "slots": 0, "held_slots": 0, "resets": 0,
            "wakeups": 0, "metadata": False, "notes": [], "budget": REPAIR_BUDGET, "nothing": why}


class RepairStub:
    """The repairs' routes (safe_route): a GET answers previews[repair],
    the repair the path's last part, a preview, the text of one with
    nothing to do, or a function of the query (parse_qs) that returns
    either; with previews["list-name"] a listing without room_name asks
    for room 7's name. With runs a POST is kept in runs with its path and
    query and answers a run whose steps the Cube accepted; without, it
    goes on to the test's other routes (the guard's, which refuse it)."""

    PATTERN = "**/repair/**"

    def __init__(self, page, previews, runs=True):
        self.page, self.previews, self.answer_runs, self.runs = page, previews, runs, []
        self.routed = safe_route(page, self.PATTERN, self.handle)

    def handle(self, route):
        url = urlparse(route.request.url)
        repair = url.path.rsplit("/", 1)[1]
        query = parse_qs(url.query)
        if route.request.method != "GET":
            if not self.answer_runs:
                route.fallback()
                return
            self.runs.append((url.path, query))
            body = {"ok": True, "action": repair, "steps": [{"what": "x", "lines": 3, "accepted": 3}], "budget": REPAIR_BUDGET}
            if repair in ("relink", "unlink-relink"):
                body["confirmation"] = "pending"
            if repair == "reset":
                body["still_flagged"] = []
            route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
            return
        answer = self.previews.get(repair, "nothing to repair")
        if callable(answer):
            answer = answer(query)
        if repair == "list" and "room_name" not in query and self.previews.get("list-name"):
            answer = dict(repair_nothing(repair, "room 7 is not in the list"), details={"code": "room_name_needed", "room": 7})
        elif not isinstance(answer, dict):
            answer = repair_nothing(repair, answer)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(answer))

    def close(self):
        """The repairs' routes answered by the server again."""
        page = self.page
        if not page.is_closed():
            page.unroute(self.PATTERN, self.routed)


class LifeStub(RepairStub):
    """The device lives' two radio routes, GET and POST …/life/restore
    and …/life/replace (AP Apartments v1.4, Block 3), answered as
    RepairStub answers the repairs': the pattern is the only difference,
    these routes are not under /repair/. previews is by the route's last
    part, restore or replace."""

    PATTERN = "**/life/**"


def stub_unstored_detail(page, *serials):
    """GET of the detail of each device serial, which only the test's stub
    names (a device joined while the Cube pairs, one without a room that the
    fixture has none of), answered as the server does for a device whose life
    the store does not keep yet: 200 and no life, where the server's own 404
    would be written to the console, which the guard fails; the card's life
    prompts and a row's menu read it as they are drawn and opened. Other
    methods go on to the page's other routes. stub_for_life with a handler
    does the routing; it was not extended since it answers every method."""
    def serve(route):
        path = urlparse(route.request.url).path
        if route.request.method == "GET" and path.rsplit("/", 1)[1] in serials:
            route.fulfill(status=200, content_type="application/json", body=json.dumps({"serial": path.rsplit("/", 1)[1]}))
            return
        route.fallback()

    return stub_for_life(page, "**/api/v1/cubes/*/devices/*", handler=serve)


def stub_life_detail(page, dev, *, lost=False, **life):
    """GET of the device dev's detail (a dict with rf and serial) answered
    as the server does, its life changed by life (restorable, provisional,
    a uuid), or taken away with lost, as for a device the store keeps no
    life of: the page reads it again (forgetDetails, a state event).
    Returns the route as routed, which a test takes away with
    page.unroute("**/api/v1/cubes/*/devices/*", routed) and reads the
    details again. stub_for_life answers a fixed text and could not keep
    the rest of the server's own detail, which this fetches and changes."""

    def detail(route):
        path = urlparse(route.request.url).path
        if route.request.method == "GET" and path.rsplit("/", 1)[1] in (dev["rf"], dev["serial"]):
            body = route.fetch().json()
            if lost:
                body.pop("life", None)
            else:
                body["life"] = dict(body.get("life") or {"uuid": "00000000-0000-8000-8000-000000000001", "life": 0, "started_at": "2026-12-01T10:00:00Z"}, **life)
            route.fulfill(status=200, content_type="application/json", body=json.dumps(body))
            return
        route.fallback()

    routed = safe_route(page, "**/api/v1/cubes/*/devices/*", detail)
    page.evaluate("forgetDetails()")
    state_events(page)
    return routed


def life_candidate(uuid, name, state, ended_at=None, room=None, type="radiator_thermostat", cube="KEQ0000100"):
    """A life a device may replace, as GET …/predecessors lists it (AP
    Apartments v1.4, Block 3, D48-A): its state says the route that
    replaces it."""
    c = {"uuid": uuid, "cube": cube, "name": name, "type": type, "state": state, "room": room}
    if ended_at:
        c["ended_at"] = ended_at
    return c


class LivesStub:
    """The device lives' two read routes (AP Apartments v1.4, Block 3,
    D48-A), answered from the test's lists, which it may change as it goes:
    GET …/devices/{rf}/predecessors answers candidates and GET …/lives
    answers lives. asked keeps the paths of the reads. close() takes the
    route away. RepairStub and LifeStub answer a radio route's preview and
    run under one pattern by the route's last part; these two reads are
    lists of a device, not a plan, with nothing to run, and a test changes
    the lists between its steps and asks which reads the page made."""

    def __init__(self, page, candidates=(), lives=()):
        self.page, self.candidates, self.lives = page, list(candidates), list(lives)
        self.asked = []
        self.read = safe_route(page, "**/api/v1/cubes/*/devices/*/*", self.answer)

    def answer(self, route):
        path = urlparse(route.request.url).path
        for end, key, body in (("/predecessors", "predecessors", self.candidates), ("/lives", "lives", self.lives)):
            if route.request.method == "GET" and path.endswith(end):
                self.asked.append(path)
                route.fulfill(status=200, content_type="application/json", body=json.dumps({key: body}))
                return
        route.fallback()

    def close(self):
        """The route answered by the server again."""
        if not self.page.is_closed():
            self.page.unroute("**/api/v1/cubes/*/devices/*/*", self.read)


# --- a state event per device ---------------------------------------------

# A state event of the stream for every device of the chosen Cube, as the
# server sends it, the devices without a room's too; without a stream,
# the page's updateDevice. A function for page.evaluate; the guard's
# round calls it too (test_parts_guard.py, GUARD_JS).
STATE_EVENTS_JS = """() => {
    const devices = [];
    for (const r of state.rooms) {
      devices.push(...r.devices);
      if (r.vwt) devices.push(r.vwt);
    }
    devices.push(...state.unlisted);
    for (const d of devices) {
      const copy = JSON.parse(JSON.stringify(d));
      if (state.events) {
        state.events.dispatchEvent(new MessageEvent("state", { data: JSON.stringify({
          kind: "state", device: copy.rf_address, state: copy, time: new Date().toISOString() }) }));
      } else {
        updateDevice(copy, state.serial);
      }
    }
  }"""


def state_events(page):
    """A state event per device, as STATE_EVENTS_JS sends them."""
    page.evaluate(STATE_EVENTS_JS)


# --- the log's own lines (test_log_updates.py, the guard's log-lines) ----

# The test's lines of the log, a command's line with its detail among
# them, and the stub that answers the log's reads of the Cube with them.

LOG_BASE = datetime(2026, 11, 20, 8, 0, tzinfo=timezone.utc)
LOG_FIRST = 970000  # the test's ids, above the server's


def log_event(n, kind="hello", **kw):
    """The test's event n: a hello of the Cube unless told otherwise."""
    e = {"id": LOG_FIRST + n, "kind": kind, "source": "cube", "level": "info", "time": (LOG_BASE + timedelta(seconds=n)).isoformat().replace("+00:00", "Z"),
         "summary": {"firmware": "1.1.3", "duty_cycle_pct": n % 50, "free_memory_slots": 10}}
    e.update(kw)
    return e


LOG_CMD = 77  # the command of the test's command line
LOG_CMD_LINE = LOG_FIRST + 19
LOG_TEXT_LINE = LOG_FIRST + 18
LOG_ALERT_A, LOG_ALERT_B = LOG_FIRST + 17, LOG_FIRST + 16


def log_lines(n=20):
    """n lines, oldest first, the last ones a command's line and lines to hold."""
    out = [log_event(i - n) for i in range(n - 4)]  # older than the four below
    out += [log_event(16), log_event(17), log_event(18, summary={"firmware": "selected-firmware", "duty_cycle_pct": 1, "free_memory_slots": 2}),
            log_event(19, "command", source="queue", command=LOG_CMD, summary={"state": "acknowledged"})]
    return out


class StubLog:
    """Answers the log's reads of the Cube from lines (oldest first), as
    the server pages them: the newest limit, before an id, after one; with
    gone true, an after= with 409, a log that ends before that line; with
    fail true, every read with 503, a server not up yet; with
    whole true, the newest page with every line, whatever the limit (a log
    at its 2000 lines in one load). off() takes the route away."""

    PATTERN = "**/api/v1/cubes/*/log?*"

    def __init__(self, page, lines, whole=False):
        self.page, self.lines, self.whole, self.gone, self.fail = page, lines, whole, False, False
        self.asked = []
        self.routed = safe_route(page, self.PATTERN, self.answer)

    def answer(self, route):
        url = route.request.url
        self.asked.append(url)
        q = parse_qs(urlparse(url).query)
        limit = int(q.get("limit", ["200"])[0])
        if self.fail:
            route.fulfill(status=503, content_type="application/json", body=json.dumps({"error": "the server is starting"}))
            return
        if "after" in q and self.gone:
            route.fulfill(status=409, content_type="application/json", body=json.dumps({"error": "beyond the newest"}))
            return
        if "after" in q:
            body = [x for x in self.lines if x["id"] > int(q["after"][0])][:limit]
        else:
            page = self.lines
            if "before" in q:
                page = [x for x in page if x["id"] < int(q["before"][0])]
            body = page if self.whole else page[-limit:]
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    def off(self):
        if not self.page.is_closed():
            self.page.unroute(self.PATTERN, self.routed)


LOG_CMD_DETAIL = {"id": "00000000-0000-0000-0000-000000000077", "action": "setpoint", "target": "room:1", "state": "acknowledged", "user": "owner",
          "steps": [{"state": "acknowledged", "target": "room 1"}]}


def stub_log_command(page):
    """The test's command's detail, GET /api/v1/commands/77; the route as routed."""
    return safe_route(page, f"**/api/v1/commands/{LOG_CMD}", lambda r: r.fulfill(status=200, content_type="application/json", body=json.dumps(LOG_CMD_DETAIL)))


# --- the log's open alerts (test_log_alerts.py) ---------------------------

# GET /api/v1/log/alerts with its query, and POST …/{id}/settle: a glob's
# * stops at a slash, so the settle's path needs a pattern of its own.
LOG_ALERTS = re.compile(r"/api/v1/log/alerts(?:\?|/|$)")


def alerts_after(page, floor, server):
    """The page's reads of the log's alerts of the server at the address
    server answered with its answer, the alerts up to the id floor left
    out and its level the worst of the rest (AP OpenAlerts;
    docs/ui-testing.md, section 1, "The warnings seen"): the page
    fixture's, floor the newest alert the server held before the page,
    which an earlier test left. A seen alert stays open and keeps ☰'s
    count and mark until something settles it (D2-B), so the marks of
    clear_preferences no longer keep it off ☰; an alert newer than the
    page's start comes through as the server gives it. A settle, an
    answer other than 200 and another server's reads go on unchanged.
    A test's own route of the alerts (AlertsStub, alerts_route of
    test_log_alerts.py) comes later and answers first. Returns the
    handler as routed, for page.unroute."""

    def answer(route):
        req = route.request
        if req.method != "GET" or not req.url.startswith(server) or not urlparse(req.url).path.endswith("/api/v1/log/alerts"):
            route.fallback()
            return
        resp = route.fetch()
        if resp.status != 200:
            route.fulfill(response=resp)
            return
        body = resp.json()
        alerts = [a for a in body.get("alerts") or [] if a.get("id", 0) > floor]
        level = "error" if any(a.get("level") == "error" for a in alerts) else ("warn" if alerts else "")
        route.fulfill(response=resp, json={**body, "level": level, "alerts": alerts})

    return safe_route(page, LOG_ALERTS, answer)


def _query_flag(q, name):
    """A flag of the alerts' query as the server reads it: true, 1 or no
    value for true; absent or false, 0 for false."""
    v = q.get(name)
    return v is not None and v[0] in ("", "true", "1")


class AlertsStub:
    """GET /api/v1/log/alerts and POST /api/v1/log/alerts/{id}/settle
    answered from the test's alerts as the server answers them (AP
    OpenAlerts, Block 2): alerts is a list, newest first, of the answer's
    entries, each with seen (whether the token's user marked it, False
    where it is not given), settle (a kind only a person settles) and
    line (its event as GET /api/v1/log lists it) as the test gives them.
    A GET without seen=true leaves out the alerts seen and says seen of
    none; without lines=true no alert has its line; level is the worst
    of all of them. With limit, a page holds that many, those before the
    request's before, and says more and next_before where others follow;
    with pending set to True the answer is the server's while it works the
    alerts out, none and pending (AP AlertsStored, D4-A, D7-A); with
    unread set to True the first page lists none and says that older ones
    follow, as where the server read as far as it does without finding one.
    An alert with a flag, a device's, is on the first page alone, beside
    the limit, in its place by the id. A settle of an alert with settle
    takes it out of alerts and answers {"ok": true}; one without settle answers 409, an
    id not listed 404, each with its code, its params and the server's
    English error, as the server refuses them (errcodes_cubes.go).
    The test changes alerts as it goes, and the page shows it at its
    next read (MassimoParts.log.loadAlerts(), the poll). asked keeps the
    GETs' URLs, settled the ids settled; off() takes the route away."""

    def __init__(self, page, alerts, limit=None):
        self.page, self.alerts, self.limit = page, alerts, limit
        self.pending = self.unread = False
        self.asked = []
        self.settled = []
        self.routed = safe_route(page, LOG_ALERTS, self.answer)

    def answer(self, route):
        req = route.request
        url = urlparse(req.url)
        m = re.search(r"/api/v1/log/alerts/(\d+)/settle$", url.path)
        if m and req.method == "POST":
            self._settle(route, int(m.group(1)))
            return
        if req.method != "GET" or not url.path.endswith("/api/v1/log/alerts"):
            route.fallback()
            return
        self.asked.append(req.url)
        q = parse_qs(url.query, keep_blank_values=True)
        with_seen, with_lines = _query_flag(q, "seen"), _query_flag(q, "lines")
        if self.pending:
            route.fulfill(status=200, content_type="application/json", body=json.dumps({"level": "", "alerts": [], "pending": True}))
            return
        before = int(q.get("before", ["0"])[0])
        out = []
        for a in self.alerts:
            seen = bool(a.get("seen"))
            if seen and not with_seen or before and (a["id"] >= before or a.get("flag")):
                continue
            entry = {k: v for k, v in a.items() if k not in ("seen", "line")}
            if with_seen:
                entry["seen"] = seen
            if with_lines and "line" in a:
                entry["line"] = a["line"]
            out.append(entry)
        level = "error" if any(a["level"] == "error" for a in self.alerts) else ("warn" if self.alerts else "")
        lines, flags = [a for a in out if not a.get("flag")], [a for a in out if a.get("flag")]
        body = {"level": level, "alerts": sorted(lines[:self.limit] + flags, key=lambda a: -a["id"])}
        if self.unread and not before:
            body.update(alerts=[], more=True, next_before=max(a["id"] for a in self.alerts) + 1)
        elif self.limit and len(lines) > self.limit:
            body.update(more=True, next_before=lines[self.limit - 1]["id"])
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    def _settle(self, route, id):
        a = next((x for x in self.alerts if x["id"] == id), None)
        if a is None:
            status, body = 404, {"error": f"no open alert {id}", "code": "alert_unknown", "params": {"line": id}}
        elif not a.get("settle"):
            status, body = 409, {"error": f"alert {id} ({a['kind']}) is settled once what it says is over, not by hand",
                                 "code": "alert_settled_otherwise", "params": {"line": id, "kind": a["kind"]}}
        else:
            self.alerts.remove(a)
            self.settled.append(id)
            status, body = 200, {"ok": True}
        route.fulfill(status=status, content_type="application/json", body=json.dumps(body))

    def off(self):
        if not self.page.is_closed():
            self.page.unroute(LOG_ALERTS, self.routed)


# --- small helpers of many tests --------------------------------------------


def setting(key):
    """A setting as GET /api/v1/settings gives it."""
    from conftest import api_call  # conftest imports this file
    return (api_call("GET", "api/v1/settings") or {}).get(key) or {}


def offer_languages(page, *langs):
    """The label languages listed (labels.languages, AP Apartments v1.4,
    Block 6): set through the API, and given to the page's state.me as
    the Maintenance row gives them, so that a name field shows its
    translations without a new sign-in; the step that puts them back, for
    cleanup or after_pages."""
    from conftest import api_call  # conftest imports this file
    was = (setting("labels.languages").get("value") or "").split(",") if setting("labels.languages").get("value") else []
    api_call("PUT", "api/v1/settings", {"labels.languages": list(langs)})
    page.evaluate("(l) => { state.me = { ...state.me, label_languages: l.length ? l : undefined }; }", list(langs))

    def back():
        api_call("PUT", "api/v1/settings", {"labels.languages": was})
    return back


def days_ahead(page, days, hhmm):
    """A day so many days from the page's today at a time, as a date and time field holds it."""
    return page.evaluate("""([days, hhmm]) => {
      const d = new Date(), p = (n) => String(n).padStart(2, "0");
      const w = new Date(d.getFullYear(), d.getMonth(), d.getDate() + days);
      return w.getFullYear() + "-" + p(w.getMonth() + 1) + "-" + p(w.getDate()) + "T" + hhmm;
    }""", [days, hhmm])


def has_focus(page, sel, seconds=0):
    """Whether the element of selector has the focus: at one look, or with
    seconds (scaled) once it has come within them, for a focus a part gives
    in the drawing that follows a press or a key, such as the one Escape,
    Cancel or an answer gives back to the button that asked (settled)."""
    ok, _ = settled(page, lambda: page.evaluate("(s) => document.activeElement === document.querySelector(s)", sel), bool, seconds)
    return ok


def x_room(page, line, boxes=()):
    """What the × of a result line (shared/result.tsx) takes: its width and
    height, and the line's height and the top of each of boxes (selectors,
    the buttons under the line) with the ×, with its width kept and no
    height (a spacer: not seen, no height, no vertical margin) and with it
    away altogether, at one look, as {"width", "high", "with", "kept",
    "without"}; each of the last three {"height", "tops"}. "with" and "kept"
    differ where the × itself makes the line taller; "kept" and "without"
    where its width makes a text that fills the line wrap one line sooner.
    The × is put back as it was."""
    return page.evaluate("""([s, boxes]) => { const p = document.querySelector(s), b = p.querySelector('.result-x');
      const read = () => ({height: p.getBoundingClientRect().height, tops: boxes.map((q) => document.querySelector(q).getBoundingClientRect().top)});
      const box = b.getBoundingClientRect(), withIt = read(), was = b.getAttribute('style');
      b.style.visibility = 'hidden'; b.style.height = '0'; b.style.marginTop = '0'; b.style.marginBottom = '0';
      const kept = read();
      if (was === null) b.removeAttribute('style'); else b.setAttribute('style', was);
      b.style.display = 'none'; p.classList.remove('result-closable');
      const without = read();
      if (was === null) b.removeAttribute('style'); else b.setAttribute('style', was);
      p.classList.add('result-closable');
      return {width: box.width, high: box.height, with: withIt, kept, without}; }""", [line, list(boxes)])


def close_result(page, line, focus=None):
    """Presses the × of a result line (shared/result.tsx) and waits for what
    it does: the line closed, which is gone from the page, hidden, or, where
    it stands there empty (kept), its text empty and its × away; and where
    focus (a selector) is given, the focus given back to it, which the page
    does in the drawing that follows (has_focus). Each says what it waited
    for."""
    page.locator(line + " .result-x").click()
    closed = """((s) => { const p = document.querySelector(s); if (!p) return true; const x = p.querySelector('.result-x');
      return p.classList.contains('hidden') || (p.querySelector('.result-text').textContent === '' && (!x || x.hidden)); })(%s)""" % json.dumps(line)
    assert wait_until(page, closed, 5), f"the × of {line} closed the line"
    if focus:
        assert has_focus(page, focus, 5), \
            f"the × of {line} gave the focus back to {focus}: {page.evaluate('document.activeElement && document.activeElement.outerHTML.slice(0, 120)')}"


def assert_error_x(page, line, boxes=(), field=None, back=None):
    """The shown error line of a dialog or a form (AP UiCleanup, Block 6)
    has its ×, named Close, with the page's tooltip and no title, 24 px to
    press, and the × makes nothing taller: the line is as tall and each of
    boxes (the buttons under it) as far down with it as with a spacer of
    its width and no height (x_room), whatever the text; its width is room,
    which a text that fills the line at 390 px gives up by wrapping one
    line sooner; and the line took the focus from nobody: it is not in the
    line, and where field (a selector) is given it is in that field, which
    a part that gives it there may take a drawing to do (has_focus). Where
    field or back is given, the × is pressed then (close_result) and the
    focus is back in back, else in field: field is where the focus is now,
    back the control that the × gives it to where that is another; a wrong
    code has emptied its field by then, and so has the user a password's,
    and so the submit button, the control last used, is off, which the
    error then has to name itself. The line is closed after."""
    close = page.locator(line + " .result-x")
    assert close.is_visible(), f"{line} has a ×"
    named = page.evaluate("t('action.close')")
    assert close.get_attribute("aria-label") == named and close.get_attribute("data-tip") == named and close.get_attribute("title") is None, \
        f"the × of {line} is named {named!r} by its label and its tooltip"
    room = x_room(page, line, boxes)
    assert room["width"] >= 24 and room["high"] >= 24, f"the × of {line} is 24 px to press: {room}"
    assert room["with"] == room["kept"], f"the × of {line} makes neither the line nor the buttons' place taller: {room}"
    assert not page.evaluate("(s) => document.querySelector(s).contains(document.activeElement)", line), f"the focus is not in {line}"
    if field:
        assert has_focus(page, field, 3), f"the focus stays in {field}: {page.evaluate('document.activeElement && document.activeElement.outerHTML.slice(0, 120)')}"
    if field or back:
        close_result(page, line, back or field)


def css_colour(page, var):
    """A colour variable of the page's style, as a computed colour."""
    return page.evaluate("""(v) => { const p = document.createElement('i'); p.style.color = 'var(' + v + ')';
      document.body.appendChild(p); const c = getComputedStyle(p).color; p.remove(); return c; }""", var)


def assert_error_colour(page, line, dialog=None):
    """The shown error line (a result line that failed: the class bad) is
    in the error colour, the colour of an ordinary result line's error,
    in light and in dark (AP UiCleanup, Block 6): read in the same page
    from a `p.cubes-msg.bad` set beside it for the reading and taken away,
    and not the colour of the same text that did not fail (`p.cubes-msg`),
    so that the reading means something, whatever token the colour is.
    Where dialog (a selector) is given, axe finds nothing in it in either,
    with the error shown; the line must be open then. The page's theme is
    put back as it was."""
    classes = page.locator(line).get_attribute("class").split()
    assert "bad" in classes, f"{line} is an error line: {classes}"
    theme_to = "(t) => { if (t) document.documentElement.dataset.theme = t; else delete document.documentElement.dataset.theme; }"
    probe = """(s) => { const line = document.querySelector(s);
      const colour = (cls) => { const p = document.createElement('p'); p.className = cls;
        p.style.cssText = 'position: fixed; visibility: hidden; pointer-events: none'; document.body.append(p);
        const c = getComputedStyle(p).color; p.remove(); return c; };
      return {line: getComputedStyle(line).color, error: colour('cubes-msg bad'), plain: colour('cubes-msg')}; }"""
    was = page.evaluate("document.documentElement.dataset.theme || null")
    try:
        for theme in ("light", "dark"):
            page.evaluate(theme_to, theme)
            got = page.evaluate(probe, line)
            assert got["error"] != got["plain"], f"the reading means something in {theme}: an error's colour is not the text's: {got}"
            assert got["line"] == got["error"], f"{line} is in the error colour in {theme}: {got}"
            if dialog:
                results = axe_results(page, dialog)
                assert results.violations_count == 0, f"axe on {dialog} with its error, in {theme}:\n{results.generate_report()}"
    finally:
        page.evaluate(theme_to, was)


def press_house(where, choice):
    """A command for a whole Cube in the head of its card, where the page with one card or a card: eco, auto, comfort,
    manu or holiday, from the badge's menu below 900 px, else its button."""
    badge = where.locator(".mode-menu > summary")
    badge.or_(where.locator(".mode-buttons")).filter(visible=True).first.wait_for(state="visible")
    if badge.is_visible():
        badge.click()
        where.locator(f".mode-menu .choice-{choice}").click()
    else:
        where.locator(f".mode-buttons .mode-{choice}").click()


def open_house(page):
    """The House panel opened with AUTO."""
    press_house(page, "auto")
    page.locator(".house-panel").wait_for(state="visible")


# A message's card at the page's foot (shared/toasts.tsx): one that is not on its way out (a card that goes stays drawn
# for the length of its move), in the order of the page, the oldest first (a pile's front card is where the open pile
# has its foot, whatever its age: the cells' order in the page is not their order on the screen); the rest is by its cell's data-state.
TOAST = "#toasts .toast-card:not(.leaving)"


def toast_gone(page):
    """Waits until no message is shown at the page's foot."""
    return wait_until(page, f"!document.querySelector({json.dumps(TOAST)})", 5)


def toast_says(page, key, seconds=10):
    """Waits until a message at the page's foot has the text of key in the
    page's language, by the page's text (textContent), which a card has
    before it is drawn (ToastWords)."""
    return wait_until(page, "[...document.querySelectorAll('#toasts .toast-card:not(.leaving) .toast-text')]"
                      f".some((e) => e.textContent === t({json.dumps(key)}))", seconds)


class ToastWords(str):
    """What a message at the page's foot says, as wait_toast reads it: the
    str is the words of the whole message, its title and its text one after
    the other; heading (its .toast-title, "" where it has none) and text are
    its parts, actions the labels of its buttons in their order, and kind its
    kind (the card's data-kind). Every one is the page's text (textContent),
    as the card has it from the moment it is added, drawn or not. The title is
    the heading here, since str has a method of that name."""

    def __new__(cls, message, heading, text, actions, kind):
        words = super().__new__(cls, message)
        words.heading, words.text, words.actions, words.kind = heading, text, actions, kind
        return words


# One look at the messages at the page's foot for the first that says text, an error where bad and none where not, and of kind where
# it is not null: its words, by textContent (wait_toast).
_TOAST_WORDS = """([text, bad, kind]) => {
  const card = [...document.querySelectorAll('#toasts .toast-card:not(.leaving)')].find((e) =>
    (e.dataset.kind === 'error') === bad && (kind === null || e.dataset.kind === kind)
    && e.querySelector('.toast-message').textContent.includes(text));
  if (!card) return null;
  const one = (sel) => { const e = card.querySelector(sel); return e ? e.textContent : ''; };
  return { message: one('.toast-message'), heading: one('.toast-title'), text: one('.toast-text'),
    actions: [...card.querySelectorAll('.toast-action')].map((e) => e.textContent), kind: card.dataset.kind };
}"""


def wait_toast(page, text="", bad=False, kind=None, seconds=5):
    """Waits until a message at the page's foot says text, in its title or
    its text, an error where bad and none where not, and of kind where
    given, and returns its words (ToastWords), read at the same look: a
    message read goes by itself. The words are the page's text
    (textContent), which a card has from the moment it is added: the card
    need not be drawn, and a new one is not, for the first frames, or for as
    long as the pointer holds another card back. Its cell is hidden then
    (visibility: hidden, `waiting`), and what Playwright reads of it by what
    is rendered (inner_text, is_visible) is nothing. A test that checks what
    a message says takes its words from here, never by inner_text; one that
    checks how it looks, its box, its colour or whether it shows, waits for
    toasts_placed first."""
    ok, got = settled(page, lambda: page.evaluate(_TOAST_WORDS, [text, bad, kind]), lambda g: g is not None, seconds)
    cards = "[...document.querySelectorAll('#toasts .toast-card:not(.leaving)')].map((e) => [e.dataset.kind, e.textContent])"
    assert ok, f"a message says {text!r}, bad {bad}, kind {kind}: {page.evaluate(cards)}"
    return ToastWords(got["message"], got["heading"], got["text"], got["actions"], got["kind"])


def show_toast(page, text, **opts):
    """A message raised as a caller raises it (showToast), with the options given: kind, title, timeout, key, buttons, links."""
    page.evaluate("([text, opts]) => { showToast(text, opts); }", [text, opts])


def toast_cards(page, text):
    """The messages at the foot that have text in them, as a locator; the cards that are leaving are not among them."""
    return page.locator(TOAST).filter(has_text=text)


def toast_look(page):
    """What the column of messages holds (MassimoParts.toast.inspect()): each
    card's id, text, kind, state (waiting, preview, pileHidden, pileVisible),
    its time and what of it has run (seen as a preview, left as the front card),
    whether it runs, is guarded or shielded, and the store's own facts: the front
    card, the cards held, the oldest held preview, whether something moves and
    whether time counts, the column's height, "hide previews" (its place and
    whether it is off), whether the bar shows and whether less motion is asked
    for (`less`, as the store follows the system's setting), whether the pile
    is open (`open`) and whether the help of the bar is open, which holds every
    time (`help`); each card too whether the app took it back while the pile
    was open (`resolved`, which stays until the pile closes) and whether it is
    flashing (`flash`: the second after a tap or the keyboard opened the pile by it)."""
    return page.evaluate("MassimoParts.toast.inspect()")


def toast_card(page, text):
    """The look (toast_look) of the card whose text starts with text, None where there is none."""
    return next((c for c in toast_look(page)["cards"] if c["text"].startswith(text)), None)


def toast_aside(page, text, aside=True):
    """Waits until the column of messages has stepped aside for a question box (the class `aside` of #toasts; with aside False, until it has come
    back), for 3 s (scaled), and checks that the message that starts with text is in the store all the while, and has a time: a question drops
    nothing, the messages that have a time included (AP UiCleanup, D107-A). Reads the store, so the clock may run or be paused; a message that
    has a time can go by it, so the caller holds it (held_timers "toast")."""
    assert wait_until(page, f"document.getElementById('toasts').classList.contains('aside') === {json.dumps(aside)}", 3), \
        f"the column {'steps aside for' if aside else 'comes back from'} the question box: {toast_look(page)}"
    card = toast_card(page, text)
    assert card is not None, f"the question dropped nothing, yet {text!r} is gone: {[c['text'] for c in toast_look(page)['cards']]}"
    assert card["time"] > 0, f"{text!r} has a time, the kind of message a question once dropped: {card}"


def motion(page, setting):
    """The system's setting for motion, "reduce" or "no-preference", and the page's store has taken it (`less` of toast_look): the page hears of the
    change by an event of the browser, in a frame of its own, which the paused clock does not run, so that what a test reads right after
    emulate_media may be what it was before. Where the setting is what it was, no event comes and the store has it already."""
    page.emulate_media(reduced_motion=setting)
    assert wait_until(page, f"MassimoParts.toast.inspect().less === {'true' if setting == 'reduce' else 'false'}", 5), \
        f"the page's store follows the setting {setting}: {toast_look(page)['less']}"


def toast_open(page, want=True, seconds=5):
    """Waits until the store says the pile of the messages is open (closed, with want False) and the column is drawn and placed there
    (toasts_placed: its transitions and animations over, the card's flash of a second included), for seconds (scaled) at most, and returns
    whether it was. The clock may be paused: the store's word is read, no time is waited for."""
    return wait_until(page, f"MassimoParts.toast.inspect().open === {json.dumps(want)}", seconds) and toasts_placed(page, seconds)


def toast_box(page, text):
    """The box of the card whose text starts with text, once the column is placed (toasts_placed), None where there is none."""
    assert toasts_placed(page, arrivals_wait=True), f"the column is placed before the box of {text!r} is read"
    return page.locator(TOAST).filter(has_text=text).bounding_box()


def click_in(page, box, fx=0.5, fy=0.5):
    """A mouse click at fx, fy (shares of its width and height) of box, a bounding box: for what a locator's click would wait for the page's frames to
    settle, which a paused clock does not run. Returns the point (x, y)."""
    x, y = box["x"] + box["width"] * fx, box["y"] + box["height"] * fy
    page.mouse.click(x, y)
    return x, y


def touch_drag(page, x, y, dx=0, dy=0, steps=6, hold_ms=0, lift=True):
    """A finger put down at x, y and dragged by dx, dy in steps moves, through the browser's own touch events (Input.dispatchTouchEvent): the
    pointer events and the gestures follow as for a finger. hold_ms is run on the paused clock before the first move (a hold); with lift False
    the finger stays down, and the call returns what lifts it (touch_lift). Returns None where lifted."""
    cdp = page.context.new_cdp_session(page)

    def at(kind, px, py):
        cdp.send("Input.dispatchTouchEvent", {"type": kind, "touchPoints": [] if kind == "touchEnd" else [{"x": px, "y": py, "id": 1}]})
    at("touchStart", x, y)
    if hold_ms:
        page.clock.run_for(hold_ms)
    for i in range(1, steps + 1):
        at("touchMove", x + dx * i / steps, y + dy * i / steps)
    if not lift:
        return cdp
    at("touchEnd", x + dx, y + dy)
    cdp.detach()
    return None


def touch_lift(held):
    """Lifts the finger that touch_drag left down (lift False): held is what it returned."""
    held.send("Input.dispatchTouchEvent", {"type": "touchEnd", "touchPoints": []})
    held.detach()


def toast_calm(page, seconds=3):
    """Runs the paused clock on, 100 ms at a time, until nothing of the column
    moves and no card is guarded or shielded, nor "hide previews" off (a card's
    buttons do nothing for 1 s after it moved or came, 0.5 s for a shield), for seconds of the page's
    time at most, and then waits until the column's CSS transitions and
    animations have ended too, which run in the browser's own time, not the
    clock's (animations_done): a box read on a runner that is slow is the
    card's place, not a frame on its way, and a colour is its own; returns
    whether it was calm. Time runs on meanwhile: a test that wants the time a
    card counted reads it from toast_look, not from the clock."""
    for _ in range(int(seconds * 10)):
        look = toast_look(page)
        if not look["moving"] and not look["hide"]["off"] and not any(c["guarded"] or c["shielded"] for c in look["cards"]):
            return animations_done(page, "#toasts", seconds, but=".toast-clock")
        page.clock.run_for(100)
    return False


def toast_stay(page, text, kind="error"):
    """A message that stays until closed."""
    show_toast(page, text, kind=kind, timeout=0)


def toast_settle(page):
    """Every message drawn and placed, and calm (the clock paused: it is run on until nothing moves)."""
    assert wait_until(page, "MassimoParts.toast.inspect().counts.waiting === 0", 3), "no message waits"
    assert toast_calm(page), "calm: nothing moves, nothing guarded"


def toast_pile(page, *kinds, prefix="P", fold=True, end=""):
    """Messages that stay, one of each of kinds, the first the pile's front card, the others previews over it, or with fold (more than one) put
    into the pile by "hide previews"; each text is the prefix, its number, the kind and end; returns the texts in the order of the pile."""
    texts = [f"{prefix}{i} {kind}{end}" for i, kind in enumerate(kinds)]
    for text, kind in zip(texts, kinds):
        toast_stay(page, text, kind)
    toast_settle(page)
    if fold and len(kinds) > 1:
        page.locator(".toast-hide").click()
        page.mouse.move(0, 0)
        toast_settle(page)
    return texts


def toast_counted(page, text, limit_ms=20000, step=100):
    """Runs the paused clock on, step ms at a time, until the card whose text
    starts with text is gone, or limit_ms has run, and returns the time it had
    counted at the last look before it went, in ms (None where it had not gone
    by the limit), and the time it had (its `time`): the time the card counts
    is the store's own, so that what moves and what is guarded meanwhile, which
    count nothing, take nothing from a test's reading."""
    first = toast_card(page, text)
    assert first is not None, f"a card of {text!r}"
    last = first
    for _ in range(limit_ms // step):
        page.clock.run_for(step)
        now = toast_card(page, text)
        if now is None:
            return last["elapsed"], first["time"]
        last = now
    return None, first["time"]


def close_toasts(page):
    """Closes every message at the page's foot by its ×, which at 390 px
    covers what is under it, those that lie hidden in the pile too; one that
    went by itself meanwhile is gone. A card that has just come, or moved, ignores
    the press for a second (the guard of the column), so the press is made
    again until none is left."""
    ok, left = settled(page, lambda: page.evaluate(
        "() => { document.querySelectorAll('#toasts .toast-card:not(.leaving) .toast-close').forEach((b) => b.click());"
        " return document.querySelectorAll('#toasts .toast-card:not(.leaving)').length; }"), lambda n: n == 0)
    assert ok and toast_gone(page), f"the messages closed: {left} left"


def toast_unguarded(page, seconds=5):
    """Waits until no message at the foot is guarded or shielded: a card that
    has just come or moved by itself has its buttons off for a second, a card
    that came into the place of one the user closed for half a second; on a
    page whose clock runs (toast_calm is for a paused one). Returns whether it
    came."""
    return wait_until(page, "!MassimoParts.toast.inspect().cards.some((c) => c.guarded || c.shielded)", seconds)


# The characters a second each reading speed reads (src/shared/toastconst.ts).
CHARS_PER_SECOND = {"fast": 18, "medium": 12, "slow": 8}


def reading_ms(text, speed="medium"):
    """How long reading text takes, in ms, as autoMs of src/shared/time.ts:
    its characters by the reading speed, at least 2 s and at most 15 s."""
    return min(15000, max(2000, len(text) * 1000 / CHARS_PER_SECOND[speed]))


# --- the first owner's card ------------------------------------------------------

OPEN_SERVER = {"mode": "open", "user": None, "role": None, "capabilities": [], "setup": True}


_OWNER_SHOWN = "!document.getElementById('setup').classList.contains('hidden')"


IN_FIELD = "!!document.activeElement && ['INPUT', 'SELECT', 'TEXTAREA'].includes(document.activeElement.tagName)"


OWNER_APP = {"status": {"can": True, "user": "", "ask": "start", "plain": False}}


def buttons_wrapped(page):
    """The first owner's buttons shown whose text takes more than one line,
    counted by a Range over the text, as assert_login_row counts them."""
    return page.evaluate("""() => [...document.querySelectorAll('#setup button')].filter((b) => b.offsetParent).filter((b) => {
      const tops = new Set();
      for (const n of b.childNodes) {
        if (n.nodeType !== Node.TEXT_NODE || !n.textContent.trim()) continue;
        const range = document.createRange();
        range.selectNodeContents(n);
        for (const r of range.getClientRects()) tops.add(Math.round(r.top));
      }
      return tops.size > 1;
    }).map((b) => b.textContent)""")


def requests_noted(page, method, end):
    """The requests of method whose path ends with end, sent so far."""
    return [u for m, u in page.requests if m == method and u.split("?")[0].endswith(end)]


def owner_card(page):
    """The card open with the first owner's form."""
    assert wait_until(page, DIALOG_OPEN, 10), "the card opens"
    assert wait_until(page, _OWNER_SHOWN, 5), "with the first owner's form"
    frames(page)


def card_turned(page):
    """The card turned to the sign-in: the password's way and its form,
    the reason said, the first owner's form gone, nothing carried over."""
    assert wait_until(page, "document.getElementById('setup').classList.contains('hidden')", 5), "the first owner's form gone"
    assert page.evaluate(DIALOG_OPEN), "the card stays open"
    assert page.locator("#login-form").is_visible() and page.locator("#login-ways").is_visible(), "the sign-in, its ways shown"
    assert page.locator("#login-ways .login-way[data-way='password']").get_attribute("aria-pressed") == "true", "the password's way"
    assert page.evaluate("document.getElementById('login-title').textContent === t('login.title')"), "the sign-in's title"
    assert page.evaluate("document.getElementById('login-error').textContent === t('setup.exists')"), "it says that the owner exists"
    assert page.locator("#login-user").input_value() == "", "no name carried into the sign-in"


def each_language(page, case, title, check):
    """check(lang) with each of French, Italian, Dutch and Polish chosen
    in the card's ☰, the card's title then the words of title in it; the
    browser's language, the case's, chosen again after, and ☰ closed."""
    page.locator("#login-menu summary").click()
    for lang in ("fr", "it", "nl", "pl"):
        page.locator("#login-lang").select_option(lang)
        assert wait_until(page, f"i18n.lang === {lang!r} && document.getElementById('login-title').textContent === t({title!r})", 5), \
            f"the card in {lang}"
        frames(page)
        check(lang)
    page.locator("#login-lang").select_option("auto")
    assert wait_until(page, f"i18n.lang === {case.lang!r} && document.getElementById('login-title').textContent === t({title!r})", 5), \
        f"the card in {case.lang} again"
    page.keyboard.press("Escape")
    frames(page)


def dice_pressed(page):
    """The dice beside the first owner's Password pressed: the field
    filled with a suggestion and the rule's line written anew, the part
    drawn (test_password_suggest.py's press, which imports this module)."""
    old = page.locator("#setup-password").input_value()
    page.locator(".pw-box:has(> #setup-password) > .pw-dice").click()
    assert wait_until(page, f"document.getElementById('setup-password').value !== {old!r} && document.getElementById('setup-password').value !== ''", 5), \
        "the dice fills Password"
    assert wait_until(page, "document.getElementById('setup-password-rule').textContent !== ''", 3), "the line written anew"
    frames(page)


# What a submit of a new password typed twice left: the repetition's line,
# the form's own line (msg) and the field in focus.
_SAID_ONCE = """([again, msg]) => {
  const line = document.getElementById(again + '-problem');
  return {line: line ? line.textContent : null, msg: document.querySelector(msg).textContent,
          focus: document.activeElement ? document.activeElement.id : null};
}"""


def mismatch_said_once(page, again, msg, what, focus=None):
    """A submit where the two new passwords differ, the repetition typed,
    has said it once: on the line under the repetition, again, the form's
    own line, msg, saying nothing, the focus in the repetition, or in
    focus where the browser refused a field first (AP MobileApp, D118-A).
    Fails on the page before: the form's line said it too, and My profile
    left the focus on Save."""
    frames(page)
    s = page.evaluate(_SAID_ONCE, [again, msg])
    want = {"line": page.evaluate("t('setup.mismatch')"), "msg": "", "focus": focus or again}
    assert s == want, f"{what}: the mismatch said once, under the repetition: {s}"


# --- the integrations the pages show ---------------------------------------------

def menu_mark(page):
    """☰'s mark's tone, "" for none."""
    return page.evaluate("(() => { const m = document.querySelector('#nav-menu > summary .mark-sign'); "
                         "return m ? ([...m.classList].find((c) => c.startsWith('tone-')) || '') : ''; })()")


def stub_integrations(page):
    """GET /api/v1/integrations answered with a request and an integration
    of the guard's (test_parts_guard.py), the integration's own read with
    its user; their uuids. The server takes ten registration requests from
    one address in ten minutes, and the suite's four cases share it: the
    tests that only read the integrations use this, and only the
    approval's test makes a request of its own."""
    reads_of(page).change("**/api/v1/integrations", lambda body: [REQ_STUB, IG_STUB])
    safe_route(page, f"**/api/v1/integrations/{GUARD_IG}", lambda r: r.fulfill(
        status=200, content_type="application/json", body=json.dumps(dict(IG_STUB, users=[IG_USER]))))
    return [GUARD_IG, GUARD_REQ]


ON_BEHALF_HEADER = "X-MassimoHA-On-Behalf-Of"


GUARD_IG = "01a1e000-0000-7000-8000-00000000a001"


GUARD_REQ = "01a1e000-0000-7000-8000-00000000a002"


IG_STUB = {"uuid": GUARD_IG, "kind": "homeassistant", "name": "Guard home", "reported_name": "Guard home", "state": "active",
           "instance_id": "a1" * 16, "url": "http://192.0.2.30:8123", "version": "2026.11.1", "max_caps": ["read", "setpoint"], "units_to_integrations": False,
           "key_issued_at": "2026-11-15T10:00:00Z", "created_at": "2026-11-15T10:00:00Z", "seen": True}


REQ_STUB = {"uuid": GUARD_REQ, "kind": "homeassistant", "name": "Guard request", "reported_name": "Guard request", "state": "pending",
            "instance_id": "a2" * 16, "request_code": "GRD-123", "request_remote": "192.0.2.31", "created_at": "2026-11-15T10:00:00Z",
            "request_expires": "2099-01-01T00:00:00Z"}


IG_USER = {"id": "b" * 32, "name": "Guard user", "display": "Guard home › Guard user", "user": GUARD_IG + ":" + "b" * 32,
           "own_user": GUARD_IG + ":" + "b" * 32, "linked": False, "last_level": "control", "last_used_at": "2026-11-15T10:00:00Z"}


INTEGRATION_UUID = "01a1e000-0000-7000-8000-000000000001"


PHONE_USER = INTEGRATION_UUID + ":" + "a" * 32


INTEGRATION_USERS = [
    {"name": INTEGRATION_UUID + ":", "display_name": "Home", "display": "Home", "role": "integration", "disabled": False, "has_password": False,
     "auth_version": 1, "created_at": "2026-11-16T10:00:00Z", "updated_at": "2026-11-16T10:00:00Z",
     "may": {"manage": True, "password": True}, "integration": {"key": INTEGRATION_UUID, "uuid": INTEGRATION_UUID}},
    {"name": PHONE_USER, "display_name": "Anna's phone", "display": "Home › Anna's phone, as operator", "role": "integration",
     "disabled": False, "has_password": False, "auth_version": 1, "created_at": "2026-11-16T10:00:00Z", "updated_at": "2026-11-16T10:00:00Z",
     "may": {"manage": True, "password": True},
     "integration": {"key": INTEGRATION_UUID, "uuid": INTEGRATION_UUID, "id": "a" * 32, "name": "Anna's phone", "linked_to": "operator"}},
]


def stub_integration_users(page, handler=None):
    """The sessions, keys and identities of the users INTEGRATION_USERS
    lists (every request under /api/v1/users/{INTEGRATION_UUID}…/) answered
    with none, or by handler, for the page's whole life (stub_for_life). The
    server has no such user, and a user's panel that is open reads them as it
    opens and again at every read of the users, so a test never removes this
    route at its end, however it ends: a read still on its way then meets the
    server's 404 (docs/ui-testing.md, "A stub for the page's whole life").
    The route as stub_for_life returns it."""
    return stub_for_life(page, f"**/api/v1/users/{INTEGRATION_UUID}*/**", "[]", handler=handler)


# --- a setting saved, a list's rows ----------------------------------------------

def saved_line(page, value):
    """The line of a save, naming value as its list names it (D12-B): one
    full stop after a unit that ends in one."""
    return page.evaluate("(v) => t('action.saved', {value: v}).replace(/\\.\\.$/, '.')", value)


def row_top(page, sel):
    """The top of the row of a list, from the page's top, in px. A test
    that compares it with a later one measures the first after
    answered(page): Maintenance's Software update card, above the rows,
    draws its channel and automatic rows only once its reads have
    answered, the versions and then the settings, and they push every row
    below them down by their height (test_limits.py)."""
    return page.evaluate("(s) => document.querySelector(s).closest('.limit-row, .interval-row, .announce-row').getBoundingClientRect().top + scrollY", sel)


def settings_change(**want):
    """A match of Stream.wait: the change event of a PUT /api/v1/settings
    that set exactly want, as the server sends it for a write of the
    test's own (None for a setting set back to its default)."""
    return lambda d: (d.get("summary") or {}).get("action") == "settings.update" and (d.get("summary") or {}).get("set") == want


def switch_off_asks(page, switch, puts, asked, off_body, on_body, off_name, on_name):
    """A switch saved at once that asks before it turns off (useSetRow's
    ask: the proxy's two switches, AP Apartments v1.4, Block 8), from on
    to off and back, with the PUTs of the test's own route in puts, which
    changes what the page reads as the server would: the mouse's click
    asks, the question names what it is asked about (asked, its text) and
    nothing is sent, the switch showing the choice and the box within the
    page's width; Cancel sends nothing, puts the switch back on and gives
    it the focus back; the keyboard's Space asks again, the focus staying on the switch,
    and Tab to Yes and Enter send off_body, the line saying "Saved: off_name.";
    the click that turns it on asks nothing and sends on_body, the line
    naming on_name. switch is the checkbox's id selector, its line's
    that and -msg."""
    box = page.locator(".confirm-box.confirm-warning")
    label = page.locator(f"label.switch:has(> {switch})")
    assert page.locator(switch).is_checked() and page.locator(switch).is_enabled(), "on, and open"
    sent = len(puts)
    label.click()
    assert wait_until(page, "!!document.querySelector('.confirm-box.confirm-warning')", 5), "turning it off asks"
    assert box.locator(".confirm-text").inner_text() == asked, "the question names what is asked"
    assert len(puts) == sent and not page.locator(switch).is_checked(), "nothing sent while it asks, the switch showing the choice"
    where, width = box.bounding_box(), page.viewport_size["width"]
    assert where["x"] >= 0 and where["x"] + where["width"] <= width + 1, f"the question inside the page's width: {where!r}, {width}"
    box.locator(".confirm-no").click()
    assert wait_until(page, "!document.querySelector('.confirm-box')", 5), "Cancel takes the question back"
    assert has_focus(page, switch, 3), "the focus on the switch again"
    answered(page)
    assert len(puts) == sent and page.locator(switch).is_checked(), "Cancel sends nothing and leaves it on"
    page.keyboard.press("Space")
    assert wait_until(page, "!!document.querySelector('.confirm-box.confirm-warning')", 5), "the keyboard's Space asks as well"
    assert has_focus(page, switch), "the focus stays on the switch while it asks (useSetRow)"
    for _ in range(4):  # Tab goes on into the question: Cancel, then Yes
        if has_focus(page, ".confirm-box .confirm-yes"):
            break
        page.keyboard.press("Tab")
    assert has_focus(page, ".confirm-box .confirm-yes", 3), "Tab reaches Yes"
    page.keyboard.press("Enter")
    assert wait_held(page, puts, n=sent + 1), "Yes sends the change"
    assert puts[sent] == off_body, f"the body of the change: {puts[sent]!r}"
    assert wait_until(page, "!document.querySelector('.confirm-box')", 5), "the question is gone"
    line = switch + "-msg"
    said = saved_line(page, off_name)
    assert wait_until(page, "document.querySelector(%s).textContent === %s" % (json.dumps(line), json.dumps(said)), 5), f"the line says {said!r}"
    assert wait_until(page, "!document.querySelector(%s).checked" % json.dumps(switch), 5), "off now"
    label.click()
    assert wait_held(page, puts, n=sent + 2), "turning it on sends the change"
    assert puts[sent + 1] == on_body, f"the body of turning on: {puts[sent + 1]!r}"
    assert box.count() == 0, "turning on asked nothing"
    said = saved_line(page, on_name)
    assert wait_until(page, "document.querySelector(%s).textContent === %s" % (json.dumps(line), json.dumps(said)), 5), f"the line says {said!r}"
    assert wait_until(page, "document.querySelector(%s).checked" % json.dumps(switch), 5), "on again"


# --- the log's open alerts' route ------------------------------------------------

def alerts_route(page, alerts):
    """Stubs GET /api/v1/log/alerts with the list alerts as it is at each
    request, the worst level from it; returns the URLs asked."""
    asked = []

    def handle(route):
        asked.append(route.request.url)
        level = "error" if any(a["level"] == "error" for a in alerts) else ("warn" if alerts else "")
        route.fulfill(status=200, content_type="application/json", body=json.dumps({"level": level, "alerts": alerts}))

    safe_route(page, "**/api/v1/log/alerts*", handle)
    return asked


# --- the reported devices of the batteries ---------------------------------------

# The page's read of the chosen Cube's rooms (fetchRooms of app.js).
ROOMS_ANY = "**/rooms?devices=all"


class Device:
    """A reported thermostat of the rooms, its level and flag as the
    test tells them to the page's reads of the rooms, kept through the
    server's own events of it; its row in its tile's device list, whose
    menu ⋯ holds its New batteries (AP Dropdowns v1.3, Block 13)."""

    def __init__(self, page, reads):
        self.page, self.reads = page, reads
        found = page.evaluate("""() => {
          const r = state.rooms.find((r) => r.devices.some((d) => isThermostat(d) && !d.virtual && d.reported));
          const d = r.devices.find((d) => isThermostat(d) && !d.virtual && d.reported);
          return { room: r.name, rf: d.rf_address, serial: d.serial, name: deviceName(d) };
        }""")
        self.rf, self.serial, self.name = found["rf"], found["serial"], found["name"]
        self.want = {"level": "ok", "flag": False}
        reads.change(ROOMS_ANY, self._told)
        self.tile = page.locator(".room", has=page.locator(".room-name", has_text=found["room"])).first
        self.selector = ".room .device[data-rf='%s']" % self.rf
        self.row = page.locator(self.selector)
        self.button = self.row.locator(".device-batteries")

    def _told(self, rooms):
        for r in rooms or []:
            for d in r.get("devices") or []:
                if d.get("rf_address") == self.rf:
                    d["reported"] = True
                    d.setdefault("state", {})["battery_low"] = self.want["flag"]
                    if self.want["level"] is None:
                        d.pop("battery", None)
                    else:
                        d["battery"] = self.want["level"]
        return rooms

    def told(self, level, flag):
        """The device's level and flag in the rooms read from now on, and
        read at once; kept (reads.keep), since a state or config event of
        the device that the server sends by itself, after an earlier
        test's write, brings the server's battery and starts no read."""
        self.want = {"level": level, "flag": flag}
        self.reads.keep(self.rf)
        self.page.evaluate("loadRooms()")
        js_level = "undefined" if level is None else json.dumps(level)
        assert wait_until(self.page, "(() => { const d = state.rooms.flatMap((r) => r.devices).find((d) => d.rf_address === %s);"
                          " return d && d.battery === %s && d.state.battery_low === %s; })()"
                          % (json.dumps(self.rf), js_level, json.dumps(flag)), 5), f"the page has {level}, flag {flag}"

    def open(self):
        """The device's tile with its device list open."""
        if self.row.count() == 0:
            self.tile.locator(".room-name-btn").click()
        self.row.wait_for(state="visible")

    def press(self):
        """New batteries chosen in the row's menu ⋯, as a user does."""
        choose_dots(self.row, ".device-batteries")

    def shows(self, button, what, badge=None, first=False):
        """Waits until the row offers New batteries (in its menu, drawn
        while the role has configure) or not (absent), and, where badge
        says, shows the battery's badge or not, and where first, the item
        first of the menu's; all in one look at each try. The told level and flag do not stay drawn between
        two looks: a state or config event of the device that the server
        sends by itself draws the server's battery, and keep's read of the
        rooms brings the told ones back only once its answer has come
        (reads.keep), so a check waits for them rather than looking once."""
        js = """(([sel, button, badge, first]) => {
          const row = document.querySelector(sel);
          if (!row) return false;
          const b = row.querySelector('.device-batteries');
          const i = !!row.querySelector(".device-badges .problems-sum use[href='#icon-battery']");
          if (button ? !b : !!b) return false;
          if (badge !== null && i !== badge) return false;
          return !first || row.querySelector('.device-menu .menu-items > button') === b;
        })(%s)""" % json.dumps([self.selector, button, badge, first])
        assert wait_until(self.page, js, 5), what


# --- the notifications' page -----------------------------------------------------

# The fake push of a browser: a service worker container whose register
# and ready give a registration with a pushManager, whose subscription
# has a real P-256 key made by WebCrypto, as the server checks it; and
# Notification's permission, granted when asked. What the page did is
# kept on window for the test.
FAKE_PUSH = """(() => {
  const endpoint = "http://127.0.0.1:9/push/ui-test/" + Math.random().toString(36).slice(2);
  const b64 = (buf) => btoa(String.fromCharCode(...new Uint8Array(buf))).replace(/\\+/g, "-").replace(/\\//g, "_").replace(/=+$/, "");
  let current = null;
  let registered = false;
  window.__push = { registered: "", messages: [], unsubscribed: false };
  const reg = {
    pushManager: {
      getSubscription: async () => current,
      subscribe: async (opts) => {
        const pair = await crypto.subtle.generateKey({ name: "ECDH", namedCurve: "P-256" }, true, ["deriveBits"]);
        const raw = await crypto.subtle.exportKey("raw", pair.publicKey);
        const auth = crypto.getRandomValues(new Uint8Array(16));
        current = {
          endpoint,
          options: { applicationServerKey: opts.applicationServerKey.buffer },
          toJSON: () => ({ endpoint, expirationTime: null, keys: { p256dh: b64(raw), auth: b64(auth) } }),
          unsubscribe: async () => { current = null; window.__push.unsubscribed = true; return true; },
        };
        return current;
      },
    },
    active: { postMessage: (m) => window.__push.messages.push(m) },
  };
  const sw = new EventTarget();
  sw.register = async (url) => { window.__push.registered = url; registered = true; return reg; };
  sw.getRegistration = async () => (registered ? reg : undefined);
  Object.defineProperty(sw, "ready", { get: () => Promise.resolve(reg) });
  Object.defineProperty(navigator, "serviceWorker", { value: sw, configurable: true });
  const N = function () {};
  N.permission = "default";
  N.requestPermission = async () => (N.permission = "granted");
  window.Notification = N;
})();"""


def reload_with(page, script=None):
    """The page loaded again, with an init script before its own; its
    room tiles there, shown or not, as the address has it."""
    if script:
        page.context.add_init_script(script)
    page.reload()
    wait_rooms(page, state="attached")
    assert burst_in(page), "the event stream opens again, its states in"


WINDOW_ROW = "#notify-rules .notify-row[data-kind=window_open] input[type=number]"


def notify_shown(page):
    """Notifications shown, its rules and devices read."""
    with request_taken(page, "/api/v1/me/push"):
        show_view(page, "notify")
    page.locator(WINDOW_ROW).wait_for()


STALE_ROW = "#notify-rules .notify-row[data-kind=device_stale] input[type=checkbox]"


def notify_puts(page):
    """The page's PATCHes of …/me/preferences/notify from now on: (the token it carried, its body)."""
    puts = []
    page.on("request", lambda r: puts.append((r.headers.get("authorization", ""), r.post_data_json))
            if r.method == "PATCH" and r.url.endswith("/api/v1/me/preferences/notify") else None)
    return puts


def flip_stale(page):
    """The device_stale rule's switch flipped, as a click does, without the
    click's own waits for the page's frames."""
    page.locator(STALE_ROW).evaluate("(i) => i.click()")


# --- the OIDC provider -----------------------------------------------------------

OIDC_CLIENT_ID = "massimo-ui-test"


OIDC_SECRET = "ui-test-secret"


def back_at_page(url):
    """Whether a navigation is the page's again, back from a provider (the callback is a redirect, which the browser does not stop at)."""
    from conftest import URL  # conftest imports this file
    return url.startswith(URL.rstrip("/") + "/") and "/api/" not in url


class FakeProvider:
    """A provider that signs in whoever comes, as the e-mail it was
    given, verified: discovery, an authorization endpoint that sends the
    browser straight back with a code, a token endpoint that answers the
    code with an id_token once the client and the PKCE verifier match."""

    def __init__(self, email):
        self.email = email
        self.grants = {}
        provider = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args):
                pass

            def answer(self, status, body, headers=()):
                data = json.dumps(body).encode()
                self.send_response(status)
                for k, v in headers:
                    self.send_header(k, v)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

            def do_GET(self):
                url = urllib.parse.urlsplit(self.path)
                if url.path == "/.well-known/openid-configuration":
                    self.answer(200, {"issuer": provider.issuer, "authorization_endpoint": provider.issuer + "/authorize",
                                      "token_endpoint": provider.issuer + "/token"})
                    return
                if url.path == "/authorize":
                    q = dict(urllib.parse.parse_qsl(url.query))
                    code = secrets.token_urlsafe(16)
                    provider.grants[code] = q
                    back = q["redirect_uri"] + "?" + urllib.parse.urlencode({"code": code, "state": q["state"]})
                    self.send_response(302)
                    self.send_header("Location", back)
                    self.end_headers()
                    return
                self.answer(404, {})

            def do_POST(self):
                form = dict(urllib.parse.parse_qsl(self.rfile.read(int(self.headers["Content-Length"])).decode()))
                auth = self.headers.get("Authorization", "")
                ok_client = auth == "Basic " + base64.b64encode(f"{OIDC_CLIENT_ID}:{OIDC_SECRET}".encode()).decode()
                q = provider.grants.pop(form.get("code", ""), None)
                challenge = base64.urlsafe_b64encode(hashlib.sha256(form.get("code_verifier", "").encode()).digest()).rstrip(b"=").decode()
                if not ok_client or not q or q["code_challenge"] != challenge or q["redirect_uri"] != form.get("redirect_uri"):
                    self.answer(400, {"error": "invalid_grant"})
                    return
                claims = {"iss": provider.issuer, "aud": OIDC_CLIENT_ID, "sub": "sub-" + provider.email, "exp": int(time.time()) + 300,
                          "nonce": q["nonce"], "email": provider.email, "email_verified": True}
                payload = base64.urlsafe_b64encode(json.dumps(claims).encode()).rstrip(b"=").decode()
                self.answer(200, {"access_token": "at", "token_type": "Bearer", "id_token": "eyJhbGciOiJSUzI1NiJ9." + payload + ".c2ln"})

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.issuer = f"http://127.0.0.1:{self.server.server_address[1]}"
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def close(self):
        """The provider stopped."""
        self.server.shutdown()


# --- the password's eye and reopened card ----------------------------------------

# A password field and its eye as they stand: the field's type, value,
# caret and autocomplete, whether it has the focus, and the eye's state,
# name and icon, whether it sits inside the field's box, which is the
# frame (AP Dropdowns v1.4, D51-A), at its end, and whether the input's
# right edge is left of the eye's left edge, the eye beside the input
# and none over it.
EYE_STATE = """(id) => {
  const f = document.getElementById(id);
  const box = f.parentElement;
  const eye = box.querySelector(':scope > .pw-eye');
  const out = {type: f.type, value: f.value, focused: document.activeElement === f, caret: [f.selectionStart, f.selectionEnd],
               autocomplete: f.getAttribute('autocomplete'), eye: !!eye,
               keyboard: [f.getAttribute('autocorrect'), f.getAttribute('autocapitalize'), f.getAttribute('spellcheck')]};
  if (!eye) return out;
  const fr = f.getBoundingClientRect(), er = eye.getBoundingClientRect(), br = box.getBoundingClientRect();
  return Object.assign(out, {pressed: eye.getAttribute('aria-pressed'), label: eye.getAttribute('aria-label'), tip: eye.dataset.tip, title: eye.getAttribute('title'),
    icon: eye.querySelector('use').getAttribute('href'), controls: eye.getAttribute('aria-controls'),
    inside: er.left >= br.left && er.right <= br.right + 0.5 && er.top >= br.top - 0.5 && er.bottom <= br.bottom + 0.5 && br.right - er.right < 8,
    beside: fr.right <= er.left + 0.5});
}"""


def eye_of(page, field):
    """The eye of the password field with the id field."""
    return page.locator(f".pw-box:has(> #{field}) > .pw-eye")


def say_reveal(page, reveal):
    """/healthz answers password_reveal so from now on, as the server's
    setting would make it."""
    def healthz(route):
        r = route.fetch()
        body = r.json()
        body["password_reveal"] = reveal
        route.fulfill(response=r, json=body)
    safe_route(page, "**/healthz", healthz)


# The sign-in card closed, its close handled, and opened anew, on the way
# given ("owner" for the first owner's form), not awaited.
_REOPEN_CARD = """(on) => new Promise((done) => {
  const d = document.getElementById('login-dialog');
  d.addEventListener('close', () => setTimeout(() => { askLogin(on || undefined); done(); }, 0), { once: true });
  d.close();
})"""


def reopen(page, on=None):
    """The sign-in card closed and opened anew, as a later refusal opens it."""
    page.evaluate(_REOPEN_CARD, on)
    assert wait_until(page, "document.getElementById('login-dialog').open", 5)
    frames(page)


# --- the password's rule ---------------------------------------------------------

PASSWORD_CASES = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "internal", "password", "testdata", "cases.json")


# The field's description as it stands: the line it names, its role, its
# text, the sign beside the words (the symbol of its icon), the line's
# height, whether the field is marked invalid; and the top of the row
# after the field's, which the line must not move.
_RULE_LINE = """(id) => {
  const f = document.getElementById(id);
  const d = f.getAttribute('aria-describedby');
  const l = d ? document.getElementById(d) : null;
  const row = f.closest('.field');
  const next = row && row.nextElementSibling;
  if (!l) return {id: d, line: false};
  const use = l.querySelector('use');
  const said = l.querySelector(':scope > .result-text');  // the line's role is its text's (result.tsx)
  return {id: d, line: true, role: said.getAttribute('role'), text: l.textContent, sign: use ? use.getAttribute('href') : null,
          invalid: f.getAttribute('aria-invalid'),
          height: Math.round(l.getBoundingClientRect().height), next: next ? Math.round(next.getBoundingClientRect().top) : null};
}"""


# From now on, a count of what is written into the line, or into its
# parent's list of children (window.__lineWrites), and the line's element
# itself, which must stay the same one (window.__lineEl).
WATCH_LINE = """(id) => {
  window.__lineWrites = 0;
  const l = document.getElementById(document.getElementById(id).getAttribute('aria-describedby'));
  window.__lineEl = l;
  if (window.__lineWatch) window.__lineWatch.disconnect();
  window.__lineWatch = new MutationObserver((records) => { window.__lineWrites += records.length; });
  window.__lineWatch.observe(l, {childList: true, characterData: true, subtree: true});
  window.__lineWatch.observe(l.parentElement, {childList: true});
}"""


SAME_LINE = "(id) => document.getElementById(document.getElementById(id).getAttribute('aria-describedby')) === window.__lineEl"


def rule_line(page, field):
    """What the line under the password field field shows (_RULE_LINE)."""
    return page.evaluate(_RULE_LINE, field)


# registerPassword of login.js replaced by one that notes the password it
# is given and answers a record the server is not asked for; the real one
# kept, to be put back.
STUB_REGISTER = """() => {
  window.__registered = [];
  if (!window.__realRegister) window.__realRegister = registerPassword;
  registerPassword = async (name, password) => { window.__registered.push(password); return { record: "r", ksf: "m=19456,t=2,p=1" }; };
}"""


REAL_REGISTER = "() => { if (window.__realRegister) { registerPassword = window.__realRegister; delete window.__realRegister; } }"


def user_writes(page):
    """The requests other than GET the page sends from now on to the users'
    routes and the sign-in's, as (method, URL), and the function that stops
    counting them; the page's own pushes of its preferences are no
    password's."""
    out = []

    def note(r):
        if r.method != "GET" and ("/api/v1/users" in r.url or "/api/v1/login" in r.url):
            out.append((r.method, r.url))
    page.on("request", note)
    return out, lambda: page.remove_listener("request", note)


# --- the reboot and restart pages ------------------------------------------------

REBOOT_AVAILABLE = {"available": True, "by": "systemd"}


_REBOOT_ROUTE = "**/api/v1/reboot"


def iso_in(seconds):
    """The time seconds from now, as the server writes it."""
    return (datetime.now(timezone.utc) + timedelta(seconds=seconds)).strftime("%Y-%m-%dT%H:%M:%SZ")


class RebootStub:
    """GET answers self.answer; a POST or a DELETE is kept with its body
    and moves the answer on: a POST to a reboot that waits (or has begun,
    with no delay), a DELETE back to available. Its route is safe_route's
    (AP ServerTraffic, D5-A): a page that follows a reboot reads it every
    two seconds, and where close takes the page's last route away while
    such a read is in the handler, Playwright has sent the read on to the
    server by the time the handler answers it, whose answer then fails
    with "Route is already handled!"; safe_route lets it go."""

    def __init__(self, page, answer):
        self.page, self.answer, self.requests = page, dict(answer), []
        safe_route(page, _REBOOT_ROUTE, self.handle)

    def handle(self, route):
        """The route's handler: a GET answered, a POST or a DELETE kept and answered."""
        req = route.request
        if req.method == "GET":
            route.fulfill(status=200, content_type="application/json", body=json.dumps(self.answer))
            return
        self.requests.append((req.method, json.loads(req.post_data) if req.post_data else None))
        if req.method == "POST":
            delay = json.loads(req.post_data).get("delay", 60)
            at = iso_in(delay)
            self.answer = {"available": False, "by": "systemd", "at": at,
                           "blocked": "the reboot has begun" if delay == 0 else "a reboot is waiting", "begun": delay == 0}
            route.fulfill(status=202, content_type="application/json", body=json.dumps({"ok": True, "by": "systemd", "at": at}))
        else:
            self.answer = dict(REBOOT_AVAILABLE)
            route.fulfill(status=200, content_type="application/json", body='{"ok": true}')

    def close(self):
        """The route taken off, the server's answer again."""
        self.page.unroute(_REBOOT_ROUTE)


def reboot_text(page):
    """The text of the Reboot card."""
    return page.locator("#reboot-text").inner_text()


RESTART_AVAILABLE = '{"available": true, "by": "systemd"}'


RESTART_BLOCKED = '{"available": false, "blocked": "no service manager would start this server again"}'


def stub_restart(page, answer, posts):
    """GET /api/v1/restart answers answer (a JSON text, or a function that
    gives one at each read); a POST is counted and answered 202."""
    def handle(route):
        if route.request.method == "POST":
            posts.append(1)
            route.fulfill(status=202, content_type="application/json", body='{"ok": true, "by": "systemd"}')
        else:
            route.fulfill(status=200, content_type="application/json", body=answer() if callable(answer) else answer)
    safe_route(page, "**/api/v1/restart", handle)


def settings_read(page, level, summary):
    """A settings_read event at level ("" for info), as the stream brings it."""
    page.evaluate("""([level, s]) => state.events.dispatchEvent(new MessageEvent('settings_read', { data: JSON.stringify({
      kind: 'settings_read', source: 'system', time: new Date().toISOString(), summary: s,
      ...(level ? { level, error: 'the next start refuses: ' + level } : {}) }) }))""", [level, summary])


# A settings file that does not parse: the next start refuses the file
# alone, without a setting, and nothing waits for it.
RESTART_UNPARSED = {"error": "/etc/massimo/env:3: expected KEY=VALUE"}


# --- a room's problems on its tile head ------------------------------------------

def open_problem_list(tile, check, what):
    """The tile head's problem list opened, again where a redraw closed it
    (a server's event of a thermostat, then keep's read, each draw the
    list anew, closed), until check (a JS function of the list's details)
    holds."""
    details = tile.locator(".tile-head details.problems")

    def look():
        open_details(details)
        return details.evaluate(check, timeout=look_ms())

    ok, got = settled(tile.page, look, bool)
    assert ok, f"{what} (the last look: {got})"


def change_room(room_id, fn):
    """A change of the rooms read (reads.change) that applies fn to the
    room room_id alone."""
    def change(rooms):
        for r in rooms or []:
            if r.get("id") == room_id:
                fn(r)
        return rooms
    return change


def sign_icons(summary):
    """The icons of a problems' summary, each by its symbols: a sign with
    a mark as its drawing and its mark, "#icon-radio-small+#mark-corner-x"."""
    return [svg.evaluate("(s) => [...s.querySelectorAll('use')].map((u) => u.getAttribute('href')).join('+')")
            for svg in summary.locator("svg").all()]


def cube_problem_icons(page):
    """The icons of the Cube problems' pill, each by its symbols, the server's sign first."""
    return sign_icons(page.locator("#cube-problems .problems-sum"))


def cubes_restored(page):
    """The server's own list of Cubes again, after a stubbed one."""
    reads_of(page).clear(CUBES)
    page.evaluate("loadCubes()")


def bridge_calls(page, name=None):
    """The calls the page made to the app's bridge (FAKE_BRIDGE), or those of one name."""
    got = page.evaluate("window.__fakeBridge.calls")
    return [c for c in got if name is None or c[0] == name]


def bridge_proofs(page, *answers):
    """The fake phone's answers of proof() from now on (FAKE_BRIDGE,
    proofs: in turn, the last one repeated), and the signature the page
    keeps dropped, so that its next request asks for one. An answer with
    w "now" signs the window of the moment it is asked; one with a window
    the test works out itself is for a page whose clock is held
    (held_proof_window)."""
    page.evaluate("(answers) => { window.__fakeBridgeConfig.proofs = answers; keyProof = null; }", list(answers))


@contextlib.contextmanager
def held_proof_window(page):
    """The page's clock held for the with block, 15 s into a 30-second
    slot of the server's time (t = 30 * slot + 15), when the phone signs
    the window slot - 1 (keyProofWindow of app.js); yields slot. A
    signature serves its 30-second window alone and the page asks the phone
    again once that has passed, so a window that ends within a test changes
    what the page asks and sends, or fails the request where the test gave
    the fake phone a window of its own ("the app could not sign the
    request", AP SteadyTests v2.13, Block 30). Date.now alone is held, the
    page's timers run; a test moves the held clock by setting Date.now
    itself. At the end the page has its own clock again."""
    slot = page.evaluate("""() => {
        window.__realNow = Date.now;
        const slot = Math.floor(window.__realNow() / 30000);
        Date.now = () => (slot * 30 + 15) * 1000;
        return slot;
    }""")
    try:
        yield slot
    finally:
        if not page.is_closed():
            page.evaluate("() => { Date.now = window.__realNow; }")


def head_problem_icons(room):
    """The icons of a tile head's problems, by their symbols."""
    return sign_icons(room.locator(".tile-head .problems-sum"))


def head_shows(room, want, what, tone=None):
    """Waits until a tile head's problems show the icons want, the first
    in tone where given (settled)."""
    def look():
        icons = head_problem_icons(room)
        first = room.locator(".tile-head .problems-sum svg").first.get_attribute("class", timeout=look_ms()) or "" if tone else ""
        return icons, first
    ok, got = settled(room.page, look, lambda g: (g[0] == want if not callable(want) else want(g[0])) and (tone is None or tone in g[1]))
    assert ok, f"{what}: {got}"
    return got[0]


# --- a room's tile and its configuration -----------------------------------------

# A tile whose room has an RT or WT: one without it greys AUTO (aria-disabled).
AUTO_TILE = ".room:has(.mode-auto:not([aria-disabled]))"


def first_tile(page):
    """The first tile with a thermostat; its selector for page.evaluate."""
    tile = page.locator(AUTO_TILE).first
    tile.wait_for()
    rid = tile.get_attribute("data-id")
    return tile, '.room[data-id="%s"]' % rid


def save_state(form):
    """Save's state: [off, primary, busy, the class of its first child's sign or ""]."""
    return form.locator("button[type=submit]").evaluate("""(b) => {
      const s = b.firstElementChild;
      const sign = !s ? "" : s.matches(".mark-sign.tone-warn") ? "warn" : s.matches(".mark-sign.tone-bad") ? "bad" : s.matches(".ok-check") ? "ok" : "?";
      return [b.disabled, b.classList.contains("primary"), b.classList.contains("busy"), sign];
    }""")


def wait_save(page, form, want, what):
    """Waits until Save is in the state want (save_state), what naming it."""
    ok, got = settled(page, lambda: save_state(form), lambda state: state == want)
    assert ok, f"{what}: Save is {got}, not {want}"


_ROOM_TILE = "#rooms .cube-card:not(.hidden) .room"


def in_tile(room, sel=""):
    """A selector in the room's tile."""
    return f"{_ROOM_TILE}[data-id='{room['id']}'] {sel}".strip()


def config_tab(tile, tab):
    """The tile's configuration open on tab; its first form."""
    if not tile.locator(".config-body").count():
        tile.locator(".tile-cog").click()
    tile.locator(".config-body").wait_for()
    tile.locator(".config-tabs [role=tab][data-tab=%s]" % tab).click()
    form = tile.locator(".config-body form").first
    form.wait_for(state="visible")
    return form


def tell_next(page, reads, rid):
    """The room's next switch point and the Cube's clock as the programme's
    read tells them from now on, a list [next_switch, cube_now] that the
    test sets: next_switch "" for none, the Cube's clock at first noon of
    the browser's today."""
    told = ["", page.evaluate("localDateTimeValue(new Date()).slice(0, 10)") + " 12:00:00"]

    def with_next(body):
        body.pop("next_switch", None)
        if told[0]:
            body["next_switch"] = told[0]
        body["cube_now"] = told[1]
        return body
    reads.change("**/rooms/%d/program" % rid, with_next)
    return told


def first_thermostat_room(page):
    """The first room with a thermostat: {id, name}."""
    return page.evaluate("(() => { const r = state.rooms.find(roomThermostat); return {id: r.id, name: r.name}; })()")


def vwt_room(page):
    """The first room with a virtual wall thermostat: {id, name, path (its
    device's API path, a glob)}."""
    return page.evaluate("""() => {
      const r = state.rooms.find((x) => x.vwt);
      return {id: r.id, name: r.name, path: '**/api/v1/cubes/' + state.roomsOf + '/devices/' + r.vwt.serial};
    }""")


def open_vwt(page, room):
    """The room's (vwt_room) device list open with the virtual
    thermostat's settings drawn; their form. The row is an expert's
    (expert)."""
    tile = page.locator(in_tile(room))
    if tile.locator(".devices .device.virtual").count() == 0:
        tile.locator(".tile-info").click()
    form = tile.locator(".devices .device.virtual form.vwt-settings")
    form.wait_for(state="attached")
    return form


# --- the server backups' page ----------------------------------------------------

BACKUPS_CARD = "#sys-server-backups"


BACKUP_KEYS_API = "api/v1/server-backup-keys"


BACKUP_TARGETS_API = "api/v1/server-backup-targets"


BACKUPS_API = "api/v1/server-backups"


# The retention of every target a test makes: the last 50. The night's
# run of the schedule may come during a test and add a backup (run.sh
# has the server make up none it missed, -backup-catch-up=false), and a
# target's default retention, the newest of each day alone, would then
# prune the test's own.
BACKUPS_KEEP = {"last": 50}


def data_path(*parts):
    """A path in the set's data directory, where its massimo.db is."""
    return os.path.join(os.path.dirname(os.environ["UI_TEST_SERVE_LOG"]), *parts)


def maintenance(*args):
    """massimo maintenance ARGS (on, off) against the set's store, as the
    box's owner runs it beside the server, with the binary run.sh built
    above the set's data directory (data_path); its output. A command that
    fails raises with what it said."""
    work = os.path.dirname(os.path.dirname(os.environ["UI_TEST_SERVE_LOG"]))
    run = subprocess.run([os.path.join(work, "massimo"), "-data", data_path(), "maintenance", *args],
                         env={"PATH": os.environ["PATH"], "HOME": os.environ.get("HOME", "")}, cwd=data_path(),
                         capture_output=True, text=True, timeout=scaled(30))
    assert run.returncode == 0, f"massimo maintenance {args}: {run.stderr}{run.stdout}"
    return run.stdout


def page_text(page, key, **args):
    """A text of the page's language, with its arguments."""
    return page.evaluate("([k, a]) => t(k, a)", [key, args])


def maintenance_shown(page):
    """Maintenance shown again, so that the card reads what the API changed."""
    show_view(page, "tiles")
    show_view(page, "maint")
    page.locator(BACKUPS_CARD).scroll_into_view_if_needed()


# --- the sign-out's page of the next user ----------------------------------------

def nothing_busy(page):
    """Nothing of the next user's page waits on a request of the user
    before: no control busy, turning or off for it (aria-busy, the class
    busy)."""
    left = page.evaluate("() => [...document.querySelectorAll('[aria-busy=true], button.busy')].map((e) => e.id || e.className)")
    assert not left, f"nothing of the next user's page busy: {left}"
    search = page.evaluate("(s) => { const e = document.querySelector(s); return e ? e.disabled : false; }", SEARCH_BUTTON)
    assert not search, "the next user's search for Cubes can run"


UNLISTED_DEVICE = {"rf_address": "0a0f01", "type": "radiator_thermostat", "name": "", "room_id": 0, "serial": "MEQ0000901",
            "unlisted": True, "reported": False}


def unlisted_row(page):
    """Rooms with a device without a room, GET …/devices answered with the
    server's answer and it at every load, the detail of it answered as for a
    device the store keeps no life of (stub_unstored_detail)."""
    reads_of(page).change("**/api/v1/cubes/*/devices?devices=real", lambda devices: (devices or []) + [UNLISTED_DEVICE])
    stub_unstored_detail(page, UNLISTED_DEVICE["serial"])
    page.evaluate("loadRooms()")
    row = page.locator(".unlisted .device[data-rf='0a0f01']")
    row.wait_for(state="visible")
    return row


# --- the system information's texts ----------------------------------------------

INFO_PENDING = {"en": "being read…", "de": "wird gelesen…"}


INFO_UNREAD = {"en": "could not be read", "de": "konnte nicht gelesen werden"}


# --- a page long enough to scroll ------------------------------------------------

def long_page(page, section):
    """A page made long enough to scroll several screens, whatever it holds
    on the test's server."""
    page.evaluate("""(id) => { const d = document.createElement('div');
      d.className = 'test-spacer'; d.style.height = '3000px'; document.getElementById(id).appendChild(d); }""", section)


# --- the update's channel --------------------------------------------------------

def channel_routes(page, manager=None, variable=None, suite=None):
    """Stubs GET /api/v1/update and the setting update.channel, the build's
    flavour alpha and no channel stored; variable is the channel
    MASSIMO_UPDATE_CHANNEL sets, suite the one apt follows. Returns the
    bodies of the settings PUTs."""
    state = {"stored": None}
    puts = []

    def effect():
        return variable or state["stored"] or suite or "alpha"

    def update(route):
        route.fulfill(status=200, content_type="application/json",
                      body=update_json("up-to-date", "v0.0.1-test", False, manager, effect(), suite))

    def settings(route):
        if route.request.method == "PUT":
            body = json.loads(route.request.post_data)
            puts.append(body)
            state["stored"] = body.get("update.channel")
            route.fulfill(status=200, content_type="application/json", body="{}")
            return
        view = {"value": state["stored"] or "alpha", "default": "alpha", "set": state["stored"] is not None,
                "in_effect": effect(), "applies": "now"}
        route.fulfill(status=200, content_type="application/json", body=json.dumps({"update.channel": view}))

    safe_route(page, "**/api/v1/update*", update)
    safe_route(page, "**/api/v1/settings", settings)
    return puts


def unroute_channel(page):
    """The routes channel_routes set, taken off again."""
    page.unroute("**/api/v1/update*")
    page.unroute("**/api/v1/settings")


# --- two Cubes with the same room numbers -----------------------------------

TWO_FIRST = "KEQ0000100"
TWO_SECOND = "KEQ0000710"
EMPTY_ROOM = 90  # a room without devices, which the menu offers to delete
TWO_OTHER = "B "  # what the second Cube's rooms are named with
# No read of a Cube's rooms is under way or waiting (app.js).
NO_READ = "!roomsRuns.size && !turn"


class TwoCubes:
    """The two Cubes as the test answers them: every write is noted in
    writes as (method, path after api/v1/), answered ok, or kept in held
    while holding; the first Cube's next room read is kept in first_held
    where holding_first, the second's in reads while holding_read, and
    details notes the devices whose detail was read of
    it."""

    def __init__(self, page):
        from conftest import api_call  # conftest imports this file

        self.page = page
        self.writes = []
        self.bodies = []
        self.held = []
        self.reads = []
        self.details = []
        self.holding = False
        self.holding_read = False
        self.first_held = []
        self.holding_first = False
        self.second_loose = []  # the second Cube's devices without a room
        self.failing_first = 0  # the first Cube's room reads to refuse
        self.removed = False  # the second Cube removed by the test
        self.first_loose = []  # the first Cube's devices without a room, beside its own
        self.differing = []  # the days a room of the first Cube is told to differ on
        self.gets = []  # the reads of a room's settings and programme
        self.first = api_call("GET", f"api/v1/cubes/{TWO_FIRST}/rooms?devices=all")
        self.first.append({"id": EMPTY_ROOM, "name": "Empty", "ready": True, "devices": []})
        self.second = copy.deepcopy(self.first)
        for room in self.second:
            room["name"] = TWO_OTHER + room["name"]

    def handle(self, route):
        from conftest import api_call  # conftest imports this file

        request = route.request
        path = request.url.split("/api/v1/", 1)[1]
        if request.method != "GET":
            if path.endswith("/events/ticket"):
                route.fallback()
                return
            self.writes.append((request.method, path))
            self.bodies.append(request.post_data_json if request.post_data else None)
            if self.holding:
                self.held.append(route)
            else:
                self.answer(route)
        elif "/rooms/" in path:
            self.gets.append(path)
            if self.differing and path.startswith(f"cubes/{TWO_FIRST}/") and path.endswith("/program"):
                self.json(route, {**api_call("GET", "api/v1/" + path), "differing_days": self.differing})
            else:
                route.fallback()
        elif path == f"cubes/{TWO_FIRST}/rooms?devices=all" and self.failing_first:
            self.failing_first -= 1
            self.refuse_route(route, 503)
        elif path == f"cubes/{TWO_FIRST}/rooms?devices=all" and self.holding_first:
            self.holding_first = False  # that read alone
            self.first_held.append(route)
        elif path == f"cubes/{TWO_FIRST}/rooms?devices=all":
            self.json(route, self.first)
        elif path == f"cubes/{TWO_SECOND}/rooms?devices=all":
            if self.holding_read:
                self.reads.append(route)
            else:
                self.json(route, self.second)
        elif path == f"cubes/{TWO_FIRST}/devices?devices=real" and self.first_loose:
            self.json(route, api_call("GET", "api/v1/" + path) + self.first_loose)
        elif path == f"cubes/{TWO_SECOND}/devices?devices=real":
            self.json(route, self.second_loose)
        elif path.startswith(f"cubes/{TWO_SECOND}/devices/"):
            serial = path.rsplit("/", 1)[1]
            self.details.append(serial)
            detail = api_call("GET", f"api/v1/cubes/{TWO_FIRST}/devices/{serial}")
            detail["settings"] = {**(detail.get("settings") or {}), "temp_method": "mean"}
            self.json(route, detail)
        else:
            route.fallback()

    @staticmethod
    def json(route, body):
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    def answer(self, route):
        self.json(route, {"ok": True, "devices": []})

    def release(self):
        """Lets the oldest held write be answered."""
        self.answer(self.held.pop(0))

    def refuse(self, status=409):
        """Refuses the oldest held write."""
        self.refuse_route(self.held.pop(0), status)

    @staticmethod
    def refuse_route(route, status):
        route.fulfill(status=status, content_type="application/json", body=json.dumps({"error": "refused by the test"}))

    def fail_read_of_second(self, watch, fold=True):
        """The second Cube chosen, its first room read refused. Later reads
        stay held."""
        watch.expected.append(("devices=all", 503))
        self.choose_second(fold=fold)
        self.refuse_route(self.reads.pop(0), 503)
        assert wait_until(self.page, "!document.getElementById('message').classList.contains('hidden')", 10), "the failed read said"

    def event(self, kind, data):
        """An event of the open stream, as the server would send it."""
        stream_event(self.page, kind, data)

    def release_first(self):
        """Lets the held read of the first Cube's rooms be answered."""
        self.json(self.first_held.pop(0), self.first)

    def release_reads(self):
        self.holding_read = False
        while self.reads:
            self.json(self.reads.pop(0), self.second)

    def rooms(self):
        """The first Cube's rooms with a radiator thermostat."""
        return [r for r in self.first if any(d["type"].startswith("radiator") for d in r["devices"])]

    def name(self):
        """The first Cube's name."""
        return self.page.evaluate(f"state.cubes.find((c) => c.serial === '{TWO_FIRST}').name")

    def choose_second(self, held=True, fold=True):
        """The second Cube looked at (look_at_cube), what the page holds of its
        rooms (it follows every Cube) forgotten first, so that they are read
        as the test answers them now; held, they do not come. Its card
        opens; with fold, the first Cube's card is then closed, so that the
        first Cube is one whose rooms the page does not show."""
        assert wait_until(self.page, f"!roomsRuns.has('{TWO_SECOND}') && !wanted.has('{TWO_SECOND}')", 20), "the second Cube not being read"
        self.holding_read = held
        self.page.evaluate(f"forgetCubeData('{TWO_SECOND}')")
        look_at_cube(self.page, TWO_SECOND)
        if held:
            assert wait_held(self.page, self.reads), "the second Cube's rooms asked for"
        else:
            assert wait_until(self.page, f"roomsOfCube('{TWO_SECOND}').length > 0", 5), "the second Cube's rooms read"
        if fold:
            self.fold_first()

    def fold_first(self):
        head = cube_card(self.page).locator(".card-fold")
        if head.get_attribute("aria-expanded") == "true":
            head.click()

    def wrote(self, n):
        assert wait_held(self.page, self.writes, seconds=8, n=n), f"{n} writes: {self.writes}"

    def all_first(self):
        other = [w for w in self.writes if not w[1].startswith(f"cubes/{TWO_FIRST}/")]
        assert not other, f"written to another Cube than the tile's: {other}"


def connect_second(page):
    """The second Cube of TwoCubes answered as connected and the Cubes read, so that its card's commands are there."""
    reads_of(page).cube(TWO_SECOND, connected=True)
    page.evaluate("loadCubes()")
    assert wait_until(page, f"!!document.querySelector(\".cube-card[data-cube='{TWO_SECOND}']:not(.offline)\")", 5), "the second Cube connected"


def cube_card(page, cube=TWO_FIRST):
    """The card of a Cube."""
    return page.locator(f".cube-card[data-cube='{cube}']")


def shown_order(page):
    """The Cubes of Home's cards, in the order they stand."""
    return page.evaluate("[...document.querySelectorAll('#rooms .cube-card')].map((c) => c.dataset.cube)")


# --- the pages of all rooms (house/) ----------------------------------------


def house_choices(page):
    """The choices the tab's selection of the pages of all rooms holds."""
    return page.evaluate("JSON.parse(sessionStorage.getItem('massimo.house.selection') || '{}').choices || []")


def loads_one(page):
    """The page told that it follows one Cube at a time (GET /healthz's cubes_loaded, answered by the test)."""
    from conftest import api_call  # conftest imports this file

    health = dict(api_call("GET", "healthz"), cubes_loaded="one")
    safe_route(page, "**/healthz", lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(health)))
    page.evaluate("async () => { await checkVersion(); }")


def unserved(page, serial):
    """The Cubes' list answered without the Cube serial, and read: the server serves it no more."""
    from conftest import api_call  # conftest imports this file

    listed = [c for c in api_call("GET", "api/v1/cubes") if c["serial"] != serial]
    safe_route(page, CUBES, lambda route: route.fulfill(status=200, content_type="application/json", body=json.dumps(listed)))
    load_cubes(page)


def with_wall(page, room, week=None, serial="KEQ0000100", walls=("0a0999",), virtual=False, change=None):
    """The reads of the rooms and their values answered with wall
    thermostats beside the room's radiator thermostat, their week the given
    one (another Monday by default); the room's virtual wall thermostat
    left in with virtual, and change(thermostats by radio address) run on the
    room's values. Of the dict returned, "now" set takes the wall
    thermostats away, and "to" moves them to that room."""
    from conftest import api_call  # conftest imports this file

    at = {}

    def placed(body, make):
        if at.get("now"):
            return
        r = next(x for x in body if x["id"] == at.get("to", room["id"]))
        src = next(x for x in body if x["id"] == room["id"])
        r["devices"] += [make(next(d for d in src["devices"] if not d.get("virtual")), rf) for rf in walls]

    def values(route):
        body = api_call("GET", f"api/v1/cubes/{serial}/config")

        def make(radiator, rf):
            wall = copy.deepcopy(radiator)
            wall.update(rf_address=rf, name="Wall " + rf[-1], type="wall_thermostat", pending=[], unconfirmed=[])
            wall["program"] = week or dict(wall["program"], monday=[{"temp": 9.5, "until": "24:00"}])
            return wall

        placed(body["rooms"], make)
        if change:
            change({d["rf_address"]: d for r in body["rooms"] if r["id"] == room["id"] for d in r["devices"]})
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    def rooms(route):
        body = api_call("GET", route.request.url.split("/", 3)[3])
        if not virtual:
            for r in body:
                r["devices"] = [d for d in r["devices"] if not d.get("virtual")]
        placed(body, lambda radiator, rf: dict(copy.deepcopy(radiator), rf_address=rf, name="Wall " + rf[-1], type="wall_thermostat"))
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    safe_route(page, f"**/api/v1/cubes/{serial}/config", values)
    safe_route(page, f"**/api/v1/cubes/{serial}/rooms?devices=all", rooms)
    page.evaluate("async () => { await loadRooms(); }")
    return at


def stub_config_plan(page, rooms, asked):
    """The plan of a choice answered with one of the rooms' (plan_of), what was asked added to asked: for thermostats and Cubes the server cannot plan."""
    def plan(route):
        asked.append(route.request.post_data_json)
        route.fulfill(status=200, content_type="application/json", body=json.dumps(plan_of(*rooms)))
    safe_route(page, "**/api/v1/cubes/*/config/plan", plan)


def planning(page):
    """The answer of the next plan the page asks."""
    return page.expect_response(lambda r: r.url.endswith("/config/plan"))


def said_n(page, key, n, **params):
    """The text of the plural key for n in the page's language."""
    return page.evaluate("([k, n, p]) => tn(k, n, p)", [key, n, params])


# --- a heating unit's source -----------------------------------------------------

# The description and the values FakeUnitSource puts a unit with where the
# test gives none: placeholders, one field of each type, a writable and a
# read-only one, and one action with a parameter.
UNIT_DESCRIPTION = {
    "kind": "heat_source", "lang": "en", "labels": {"en": "Test heat source", "de": "Test-Wärmeerzeuger"},
    "groups": [{"key": "circuit", "labels": {"en": "Circuit", "de": "Kreis"}}],
    "fields": [
        {"key": "mode", "role": "mode", "group": "circuit", "type": "enum", "writable": True,
         "labels": {"en": "Mode", "de": "Betriebsart"},
         "options": [{"value": "Standby"}, {"value": "Heating"}]},
        {"key": "target", "group": "circuit", "type": "number", "unit": "°C", "min": 10, "max": 65, "step": 0.5,
         "writable": True, "labels": {"en": "Water target", "de": "Wassersoll"}},
        {"key": "outside", "role": "outside_temp", "type": "number", "unit": "°C",
         "labels": {"en": "Outside", "de": "Außen"}},
        {"key": "eco", "group": "circuit", "type": "bool", "writable": True, "labels": {"en": "Eco", "de": "Sparen"}},
        {"key": "note", "type": "text", "writable": True, "labels": {"en": "Note", "de": "Notiz"}},
        {"key": "away_until", "group": "circuit", "type": "date", "writable": True,
         "labels": {"en": "Away until", "de": "Abwesend bis"}}],
    "actions": [{"key": "boost", "labels": {"en": "Heat water once", "de": "Wasser einmal heizen"}, "confirm": True,
                 "params": [{"key": "temperature", "type": "number", "unit": "°C", "min": 10, "max": 65, "step": 0.5}]}]}
UNIT_VALUES = {"mode": "Standby", "target": 48, "outside": 7.5, "eco": False, "note": "test", "away_until": "2030-01-31"}

# Seconds between a FakeUnitSource's signs of life: the server takes a
# source without a request for 90 s as not connected and asks for one at
# least every 60 s (docs/api-v1.md, "Units"). Real time, not scaled: the
# server's window is not.
UNIT_BEAT_SECONDS = 30


class FakeUnitSource:
    """An integration's side of its heating units, with the integration's
    own key (the fixture unit_source of conftest.py): it puts units,
    patches their state, holds the units' stream open and confirms the
    commands that stream brings. While it is connected a thread makes a
    request every UNIT_BEAT_SECONDS, so that its units read as connected.
    A command waits until the test confirms it: command() takes the next
    one, confirm() answers it, and one not confirmed stays pending.

    silence() stops the requests and leaves the stream open: the units
    read as not connected 90 s after the last one. drop() closes the
    stream: they read so at once. Either way the server takes commands for
    15 s more, then refuses them (unit_not_connected); connect() brings
    the source back. close() removes its units and drops it, and raises
    what its threads met: a stream the server ended, or a second sign of
    life in a row that failed. Where the test has the server shut the
    source out, its integration disabled or the maintenance mode on,
    expect_refusal() says so first."""

    def __init__(self, key):
        self.auth = {"Authorization": "Bearer " + key}
        self.commands = queue.Queue()
        self.problems = []
        self.response = self.reader = self.beat = self.beat_stop = None
        self.dropping = False
        self.refusal_expected = False

    def call(self, method, path, body=None):
        """A request of the source's own (conftest.raw_call); its answer's JSON."""
        from conftest import raw_call  # conftest imports this file
        return raw_call(method, path, body, headers=self.auth)[1]

    def put(self, source_key=None, description=None, values=None):
        """Puts a unit, its description and its state, available, and
        returns its id. source_key is one of its own where none is given,
        description UNIT_DESCRIPTION, values UNIT_VALUES."""
        source_key = source_key or "unit-" + secrets.token_hex(4)
        self.call("PUT", f"api/v1/units/{source_key}", UNIT_DESCRIPTION if description is None else description)
        return self.patch(source_key, UNIT_VALUES if values is None else values, available=True)["id"]

    def patch(self, source_key, values=None, available=None):
        """A state patch: the changed values alone, a None taking a value
        back; with neither, a sign of life that changes nothing."""
        body = {}
        if values is not None:
            body["values"] = values
        if available is not None:
            body["available"] = available
        return self.call("PATCH", f"api/v1/units/{source_key}/state", body)

    def delete(self, source_key):
        """Removes a unit of the source's."""
        self.call("DELETE", f"api/v1/units/{source_key}")

    def source_keys(self):
        """The source's keys of its units."""
        return self.call("GET", "api/v1/unit-source-keys")["source_keys"]

    def delete_units(self):
        """Removes every unit of the source's."""
        cleanup(*(lambda key=key: undo(f"the unit {key}", lambda: self.delete(key)) for key in self.source_keys()))

    def expect_refusal(self):
        """Said before what has the server shut the source out: from now
        until connect() has brought it back, a stream the server ends and a
        sign of life it refuses are no problem. The test puts the server
        back before it ends, since close() can remove the units only where
        the server takes the source's requests."""
        self.refusal_expected = True

    def connect(self):
        """Opens the units' stream, where none is open, and starts the
        signs of life; returns once the server has taken both, so that the
        units read as connected. A stream that has ended, or any after
        expect_refusal(), is dropped first and opened anew."""
        from conftest import URL, api_open  # conftest imports this file
        if self.reader is not None and (self.refusal_expected or not self.reader.is_alive()):
            self.drop()
        if self.response is None:
            req = urllib.request.Request(URL.rstrip("/") + "/api/v1/units/events", headers=self.auth)
            # longer than the stream's comment line every 30 s
            self.response = api_open(req, 70)
            self.dropping = False
            self.reader = threading.Thread(target=self._read, args=(self.response,), daemon=True)
            self.reader.start()
        if self.beat is None:
            self.source_keys()
            self.beat_stop = threading.Event()
            self.beat = threading.Thread(target=self._beat, args=(self.beat_stop,), daemon=True)
            self.beat.start()
        self.refusal_expected = False

    def _read(self, response):
        name = None
        try:
            for raw in response:
                line = raw.decode().rstrip("\r\n")
                if line.startswith("event: "):
                    name = line[7:]
                elif line.startswith("data: ") and name == "unit_command":
                    self.commands.put(json.loads(line[6:]))
                elif not line:
                    name = None
            if not (self.dropping or self.refusal_expected):
                self.problems.append("the server ended the units' stream")
        except Exception as e:  # noqa: BLE001 - said by command() and close()
            if not (self.dropping or self.refusal_expected):
                self.problems.append(f"the units' stream: {type(e).__name__}: {e}")

    def _beat(self, stop):
        missed = 0  # in a row: the server's window of 90 s bears two
        while not stop.wait(UNIT_BEAT_SECONDS):
            try:
                self.source_keys()
                missed = 0
            except Exception as e:  # noqa: BLE001 - said by command() and close()
                missed += 1
                if missed == 2 and not self.refusal_expected:
                    self.problems.append(f"the sign of life, twice in a row: {type(e).__name__}: {e}")

    def silence(self):
        """No request any more, the stream left open. A put, patch, delete
        or confirm of the test's own afterwards is a sign of life too, and
        starts the server's 90 s anew."""
        if self.beat is not None:
            self.beat_stop.set()
            self.beat.join()
            self.beat = None

    def drop(self):
        """Closes the units' stream and makes no request any more. A
        command the stream brought and command() did not take is forgotten:
        the server sends none twice, and command() then returns what the
        next stream brings."""
        self.silence()
        if self.response is None:
            return
        self.dropping = True
        try:
            # ends the read the thread waits in, which close() would not
            self.response.fp.raw._sock.shutdown(socket.SHUT_RDWR)
        except (AttributeError, OSError):
            pass  # the server has closed it
        self.reader.join(scaled(10))
        assert not self.reader.is_alive(), "the units' stream's thread ends once its socket is shut"
        self.response.close()
        self.response = self.reader = None
        self.commands = queue.Queue()

    def command(self, seconds=10):
        """The next command the stream brought, the data of its
        unit_command event, waited for, for seconds (scaled)."""
        try:
            return self.commands.get(timeout=scaled(seconds))
        except queue.Empty:
            raise AssertionError(f"no unit_command within {scaled(seconds):g} s; "
                                 f"the source's problems: {self.problems}") from None

    def confirm(self, command, ok=True, error=None):
        """Confirms a command() took, as done, or with ok=False as refused,
        with an error's text where given; returns the command's state."""
        body = {"ok": ok}
        if error is not None:
            body["error"] = error
        return self.call("POST", f"api/v1/units/{command['unit']}/commands/{command['command']}", body)["state"]

    def close(self):
        """Removes the units, while the key is still let in, and drops the
        stream; raises what the threads met."""
        def met():
            assert not self.problems, f"the unit source: {self.problems}"
        cleanup(self.delete_units, self.drop, met)
