# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page of a user a stay bounds, a guest (AP Apartments v1.4, Block 9,
part 9f): it has its apartments from `me.scope`, not from the list a holder
of apartments reads (a guest never asks for it), lands in the one it has,
is offered a choice among several, is told that it has no current stay, when
the next one starts, and where its stays are, lists its own stays, and reads
who is in again at the instant its scope may change and where its streams
end.

A guest's stay is written to the set's store directly, since the stay
routes (their guard lifted by AP Apartments v1.5, Block 12) take no stay
that is over or begins in the past by years; the server reads it at its
next request. The set's Cube is the real one, its rooms put into
apartments as test_apartments.py does. The harness cannot move the server's
clock and a stay's dates are minutes, so the timer is tested with a `me`
whose scope_until is a few seconds off, once, and the stay ended in the
store, which the page finds when the timer has read who is in."""
import json
import os
import re
import sqlite3
import time
import urllib.request
from urllib.parse import urlsplit
from datetime import datetime, timedelta, timezone

import pytest

from conftest import CUBE, URL, api_call, api_open
from helpers import (own_page, data_path, make_apartment, own_id, remove_user, answered, apartment_item, apartment_tile, choose_apartment, open_main_menu,
                     page_text, pause_clock, safe_route, wait_toast, close_toasts, sent_requests, settled, show_view, sign_in, sign_out, wait_until)

JSON = "application/json"
GUEST_PASSWORD = "quiet-harbour-attempt"
LONG_AGO = "2000-01-01T00:00"
OVER = "2000-06-01T00:00"
LATER = "2099-07-12T15:00"
LATER_END = "2099-07-19T11:00"


def guest_session(name):
    """A session of the user name by the password sign-in (POST api/v1/login)."""
    req = urllib.request.Request(URL.rstrip("/") + "/api/v1/login", method="POST", headers={"Content-Type": JSON},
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
        self.run("UPDATE apartment_users SET starts_local = ?, ends_local = ? WHERE uuid = ?", (LONG_AGO, OVER, self.uid))

    def remove(self):
        self.run("DELETE FROM apartment_users WHERE uuid = ?", (self.uid,))


class Set:
    """What a test sets up: apartments (each with a room of the set's Cube
    but the last), a guest and its stays."""

    def __init__(self, case, after_pages, count=2):
        rooms = [r for r in api_call("GET", f"api/v1/cubes/{CUBE}/rooms") or [] if r.get("room_uid")]
        assert len(rooms) >= count, f"the set's Cube has {count} rooms the server knows"
        self.rooms, self.apartments, self.stays = rooms, [], []
        for i in range(count):
            key, uid = make_apartment(case, after_pages, "sc%d" % i, "Stay%d" % i)
            api_call("PUT", f"api/v1/apartments/{key}/rooms/{rooms[i]['room_uid']}")
            self.apartments.append((key, uid))
        self.name = "gst-" + own_id()[:12]
        api_call("POST", "api/v1/users", {"name": self.name, "role": "guest", "password": GUEST_PASSWORD})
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


def apartments_asked(page):
    """The page's reads of the list of apartments (the holder of apartments'), by its requests."""
    return [u for m, u in page.requests if m == "GET" and u.split("?")[0].endswith("/api/v1/apartments")]


def test_a_guest_with_one_current_stay_lands_in_its_apartment(new_context, guard, watch, case, after_pages):
    """A guest with one current stay is in its apartment at the page's
    start, sees the tiles of its rooms alone, is offered that apartment in
    the Cube choice and no other, and never asks for the list of apartments;
    a reload restores it, and an apartment stored that is not its own is not
    taken."""
    s = Set(case, after_pages)
    s.stay(0)
    other = s.uid(1)
    page = s.page(new_context, guard, watch, init=f"localStorage.setItem('massimo.scopedApt', {other!r}); localStorage.setItem('massimo.scopedAptName', 'Stay1');")
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.roomsOf === 'apt:' + state.apt.uid", 10), "the guest lands in its apartment"
    assert page.evaluate("state.apt.name") == "Stay0", "named as me.scope names it"
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    assert page.evaluate("localStorage.getItem('massimo.scopedApt')") == s.uid(0), "the apartment shown is the one kept, under the bounded user's own key"
    assert page.evaluate("localStorage.getItem('massimo.apt')") is None, "and not under the key a holder of apartments restores"
    assert page.locator("#stay-home *").count() == 0, "nothing to choose, nothing to say"
    assert not page.evaluate("state.rooms.some((r) => r.devices.some((d) => d.serial && !d.virtual))"), "no device on the page names its serial"
    watch.expected.append(("/rooms", 404))  # the other apartment's refusal is the test's
    assert page.evaluate("api('GET', 'api/v1/apartments/%s/rooms').then(() => 0, (e) => e.status)" % other) == 404, "another apartment is not there"
    page.locator("#cube-menu summary").click()
    apartment_item(page, s.uid(0)).wait_for(state="attached")
    assert apartment_item(page, other).count() == 0, "no other apartment is listed"
    assert page.locator("#cube-menu .menu-group", has_text=page_text(page, "header.apartments")).count() == 1, "under the apartments' group"
    page.keyboard.press("Escape")
    assert not apartments_asked(page), f"a guest does not ask for the list of apartments: {apartments_asked(page)}"
    # the next load restores it
    page.reload()
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.roomsOf === 'apt:' + state.apt.uid", 15), "restored"
    assert not apartments_asked(page), "nor after a reload"


def test_a_guest_with_two_apartments_is_given_the_choice(new_context, guard, watch, case, after_pages):
    """With two current stays the guest is in none, is offered each by a
    button, chooses one, and a reload restores it."""
    s = Set(case, after_pages)
    s.stay(0)
    s.stay(1)
    page = s.page(new_context, guard, watch)
    choice = page.locator("#stay-choice")
    choice.wait_for()
    assert page.evaluate("state.apt") is None, "no apartment is chosen for it"
    assert choice.locator("p.home-notice-title").inner_text() == page_text(page, "stays.choose"), "asked to choose"
    names = choice.locator("button").all_inner_texts()
    assert sorted(names) == ["Stay0", "Stay1"], f"each apartment is a button: {names}"
    choice.locator(f"button[data-uid='{s.uid(1)}']").click()
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(1)!r} && state.roomsOf === 'apt:' + state.apt.uid", 10), "the apartment chosen is shown"
    page.locator("#stay-choice").wait_for(state="detached")
    apartment_tile(page, s.rooms[1]["room_uid"]).wait_for()
    assert not apartments_asked(page), "no list of apartments is asked for"
    page.reload()
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(1)!r}", 15), "the apartment last shown is restored while it is the guest's"
    # the other one through the Cube choice, as a holder of apartments would
    choose_apartment(page, s.uid(0))
    assert page.evaluate("state.apt.name") == "Stay0"


def test_a_guest_with_no_current_stay_is_told_so_and_when_the_next_starts(new_context, guard, watch, case, after_pages):
    """With no current stay, but one coming, the guest is told that it has no
    current stay and when the next one starts, in the apartment's local time,
    with a way to its stays; with no stay at all it is told that it has no
    apartment yet, and is shown no way to stays."""
    s = Set(case, after_pages, 1)
    page = s.page(new_context, guard, watch)
    none = page.locator("#stay-none")
    none.wait_for()
    assert none.locator("p.home-notice-title").inner_text() == page_text(page, "stays.noneYet"), "no stay at all: no apartment yet"
    assert page.locator("#stay-show").count() == 0, "no stays to show"
    assert page.evaluate("state.apt") is None
    assert page.evaluate("document.body.classList.contains('no-stays')"), "My stays is not offered"
    # a coming stay
    s.stay(0, LATER, LATER_END)
    page.reload()
    none.wait_for()
    assert wait_until(page, "document.querySelector('#stay-none .home-notice-detail') !== null", 10), "the next stay is told once the stays are read"
    assert none.locator("p.home-notice-title").inner_text() == page_text(page, "stays.noCurrent"), "no current stay"
    detail = none.locator(".home-notice-detail").inner_text()
    zone = api_call("GET", f"api/v1/apartments/{s.apartments[0][0]}")["time_zone"]
    assert "Stay0" in detail and "2099" in detail and "15:00" in detail and zone in detail, f"the apartment, when and in what zone: {detail}"
    assert detail == page.evaluate("""([a, s, z]) => t('stays.next', { apartment: a, start: new Intl.DateTimeFormat(i18n.lang, { year: 'numeric', month: '2-digit',
      day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false, timeZone: 'UTC' }).format(new Date(s)), zone: z })""", ["Stay0", LATER + ":00Z", zone]), \
        "its own words, the digits as the apartment gives them"
    assert not page.evaluate("document.body.classList.contains('no-stays')"), "My stays is offered"
    none.locator("#stay-show").click()
    page.locator("#stays").wait_for(state="visible")
    assert page.evaluate("location.hash") == "#stays", "the card has its address"
    assert page.locator("#stays-list .stay-row").count() == 1, "its stay is listed"


def test_the_stays_list_shows_a_guests_stays_past_current_and_coming(new_context, guard, watch, case, after_pages):
    """My stays on the personal page lists every stay of the guest, current
    first, coming next, past last, with the apartment's name, its state and
    its local dates, and says "removed apartment" where the apartment is
    gone."""
    s = Set(case, after_pages)
    s.stay(0)
    s.stay(1, LATER, LATER_END)
    s.stay(1, LONG_AGO, OVER)
    page = s.page(new_context, guard, watch)
    show_view(page, "me")
    page.locator("#stays").wait_for(state="visible")
    rows = page.locator("#stays-list .stay-row")
    assert wait_until(page, "document.querySelectorAll('#stays-list .stay-row').length === 3", 10), "its three stays"
    assert rows.evaluate_all("(rs) => rs.map((r) => r.dataset.state)") == ["current", "coming", "past"], "current, coming, past"
    current, coming, past = (rows.nth(i).inner_text() for i in range(3))
    assert "Stay0" in current and page_text(page, "stays.current") in current and "2000" in current, f"the current stay: {current}"
    assert "Stay1" in coming and "2099" in coming and "15:00" in coming and "11:00" in coming, f"the coming stay: {coming}"
    assert "Stay1" in past and page_text(page, "stays.past") in past and "2000" in past, f"the past stay: {past}"
    assert page.locator("#stays .stay-zone").first.inner_text() == page_text(page, "stays.zone", zone=api_call("GET", f"api/v1/apartments/{s.apartments[0][0]}")["time_zone"]), "the zone"
    # an apartment removed: its stays say so
    api_call("DELETE", f"api/v1/apartments/{s.apartments[1][0]}")
    page.reload()
    page.locator("#stays").wait_for(state="visible")
    assert wait_until(page, "document.querySelectorAll('#stays-list .stay-row').length === 3", 10), "the stays are read again"
    removed = [r for r in rows.all_inner_texts() if page_text(page, "stays.removed") in r]
    assert len(removed) == 2, f"two stays of the removed apartment: {rows.all_inner_texts()}"
    assert page.locator("#stays-empty").count() == 0


def me_stub(page, shorten, then=None):
    """GET /api/v1/me answered by the server's own, its first answer's
    scope_until set to shorten seconds from now (the read of who is in
    names an instant the harness cannot make by moving the server's clock),
    later ones by then(route, got) where it is given; the time of each read
    (time.time()) kept in the list returned with the route as routed."""
    calls = []

    def handler(route):
        got = route.fetch()
        calls.append(time.time())
        if len(calls) == 1:
            body = got.json()
            body["scope_until"] = (datetime.now(timezone.utc) + timedelta(seconds=shorten)).strftime("%Y-%m-%dT%H:%M:%SZ")
            route.fulfill(status=200, content_type=JSON, body=json.dumps(body))
        elif then:
            then(route, got)
        else:
            route.fulfill(response=got)
    return safe_route(page, "**/api/v1/me", handler), calls


def test_the_timer_at_scope_until_reads_who_is_in_and_the_scope_that_grew_shows(new_context, guard, watch, case, after_pages):
    """The page sets a timer for me.scope_until (the read of who is in
    made it a few seconds off). A second stay is added meanwhile, so that
    the guest's scope grows and no refusal can show the page the change: it
    shows the new apartment in the Cube choice only if the timer read who is
    in, and not before the instant."""
    s = Set(case, after_pages)
    s.stay(0)
    page = s.page(new_context, guard, watch)
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.roomsOf === 'apt:' + state.apt.uid", 10), "in its apartment"
    answered(page)
    # No stream is left to end: the server ends a stream of a changed scope at its next keep-alive (30 s), and its error reads who is in as
    # well (test_the_end_of_a_stream_reads_who_is_in_again). Under UI_TEST_SCALE=4 the wait below is long enough for that, so the timer is
    # the only read that can show the new apartment.
    page.evaluate("() => { closeEvents(); }")
    assert page.evaluate("!state.eventsOpen && !state.aptEventsOpen"), "the streams are closed"
    routed, calls = me_stub(page, 4)
    try:
        page.evaluate("() => { loadMe(false); }")
        assert wait_until(page, "state.me.scope_until !== null", 10), "who is in names the instant"
        until = page.evaluate("Date.parse(state.me.scope_until) / 1000")
        assert page.evaluate(f"MassimoParts.header.apartmentName({s.uid(1)!r})") == "", "the second apartment is not the guest's yet"
        s.stay(1)  # the server's scope has grown from the next request on
        assert wait_until(page, f"MassimoParts.header.apartmentName({s.uid(1)!r}) !== ''", 20), "the timer read who is in: the new apartment is listed"
        answered(page)
        assert len(calls) == 2, f"who is in was read once more, by the timer, and no more by itself: {len(calls)}"
        assert calls[1] >= until - 0.3, f"the second read came at the instant, not before: {calls[1] - until:+.2f} s"
        assert page.evaluate("state.apt.uid") == s.uid(0), "the guest stays in the apartment it was in"
        assert page.evaluate("!state.eventsOpen && !state.aptEventsOpen"), "no stream was opened again: the timer's read it was"
    finally:
        page.unroute("**/api/v1/me", routed)


def test_the_timer_backs_off_while_reading_who_is_in_fails(new_context, guard, watch, case, after_pages):
    """Where the read the timer makes fails (a 500), the instant stays past
    and the timer waits longer each time, from 2 s, doubling, not 2 s over
    and over."""
    s = Set(case, after_pages, 1)
    s.stay(0)
    page = s.page(new_context, guard, watch)
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r}", 10), "in its apartment"
    answered(page)
    watch.expected.append(("/api/v1/me", 500))  # the failing reads are the test's
    routed, calls = me_stub(page, 2, lambda route, got: route.fulfill(status=500, content_type=JSON, body=json.dumps({"error": "down"})))
    try:
        page.evaluate("() => { loadMe(false); }")
        assert wait_until(page, "state.me.scope_until !== null", 10), "who is in names the instant"
        ok, _ = settled(page, lambda: len(calls), lambda n: n >= 5, 40)  # the page's own clock runs the timer; nothing here reads
        assert ok, f"the timer kept reading: {len(calls)}"
        gaps = [b - a for a, b in zip(calls[1:], calls[2:])]
        assert gaps[0] >= 1.7 and gaps[1] >= gaps[0] + 1.5 and gaps[2] >= gaps[1] + 3.0, f"each wait longer than the last (2, 4, 8 s): {gaps}"
    finally:
        page.unroute("**/api/v1/me", routed)


def test_the_timer_waits_by_the_servers_clock_and_backs_off_past_instants(page):
    """scopeDelay, the timer's wait: an instant ahead by the server's clock
    is waited for as it is, the skew counted (a server behind the page's
    waits longer, one ahead less); an instant past, which a failed read
    leaves, is waited for 2 s, then 4, doubling up to 5 minutes; the most is
    setTimeout's."""
    d = lambda until, now, skew, backoff: page.evaluate("([u, n, s, b]) => scopeDelay(u, n, s, b)", [until, now, skew, backoff])
    assert d(10000, 4000, 0, 0) == {"delay": 6000, "backoff": 0}, "ahead: as it is"
    assert d(10000, 4000, -3000, 0) == {"delay": 9000, "backoff": 0}, "the server's clock behind the page's: the instant is later by the page's"
    assert d(10000, 4000, 3000, 8000) == {"delay": 3000, "backoff": 0}, "the server's clock ahead: sooner, the backoff reset"
    assert d(10000, 10000, 0, 0) == {"delay": 2000, "backoff": 2000}, "reached: 2 s first"
    assert d(10000, 99000, 0, 2000) == {"delay": 4000, "backoff": 4000}, "past: doubled"
    assert d(10000, 99000, 0, 200000) == {"delay": 300000, "backoff": 300000}, "past: 5 minutes at most"
    assert d(10000, 99000, 0, 300000) == {"delay": 300000, "backoff": 300000}, "and it stays"
    assert d(1e13, 0, 0, 0)["delay"] == 2147483647, "an instant far off: setTimeout's most"


def test_the_end_of_a_stream_reads_who_is_in_again(new_context, guard, watch, case, after_pages):
    """The server ends a guest's streams where its scope changed: the end of
    the apartment's stream (an error of its EventSource) reads who is in
    again. A second stay is added while the guest is in its apartment, so
    that nothing refuses the page a route: the new apartment is listed only if
    the end of the stream read who is in."""
    s = Set(case, after_pages)
    s.stay(0)
    page = s.page(new_context, guard, watch)
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.aptEventsOpen", 10), "its apartment's stream is open"
    answered(page)
    assert page.evaluate(f"MassimoParts.header.apartmentName({s.uid(1)!r})") == "", "the second apartment is not the guest's yet"
    s.stay(1)
    page.evaluate("() => { state.aptEvents.dispatchEvent(new Event('error')); }")
    assert wait_until(page, f"MassimoParts.header.apartmentName({s.uid(1)!r}) !== ''", 15), "who is in was read again: the new apartment is listed"
    assert page.evaluate("state.apt.uid") == s.uid(0), "the guest stays in the apartment it was in"


def test_a_holder_of_apartments_is_unchanged(page, case, after_pages):
    """The owner is not bounded: it reads the list of apartments as the
    choice opens, sees no stay notice and no My stays."""
    key, uid = make_apartment(case, after_pages, "own", "Casa")
    asked = sent_requests(page, "GET", "**/api/v1/apartments")
    page.locator("#cube-menu summary").click()
    apartment_item(page, uid).wait_for(state="attached")
    assert asked, "the owner's choice reads the list of apartments"
    page.keyboard.press("Escape")
    assert page.locator("#stay-home *").count() == 0, "no notice about stays"
    assert page.evaluate("document.body.classList.contains('no-stays')"), "no My stays"
    show_view(page, "me")
    assert not page.locator("#stays").is_visible(), "the card is not shown"


# --- the page reads no Cube route for a scoped user (AP Apartments v1.5, Block 10, part 10a) ---

CUBE_ROUTE = re.compile(r"/api/v1/(cubes|system)(/|$)")


def cube_calls(page):
    """The page's requests, since it was opened, to a route a user bounded by a stay may not be asked for: the Cubes and everything under
    them (a Cube's ticket, its time zone, its rooms, its log) and System info's facts."""
    return [(m, u) for m, u in page.requests if CUBE_ROUTE.search(urlsplit(u).path)]


def allowed_paths():
    """The paths of the API a user bounded by a stay may call, as Block 10's table gives them (part 10e; AP Apartments v1.5), by mode:
    open (/healthz), public (the sign-in's), self (who is in, its own account under /me/profile, its settings, its push, sign-out, its
    handover token and the app's link, D67-C),
    apartment (an apartment's view and its stream by its uid, none of the routes that manage apartments), and filtered (the log and
    its alerts, a command by its id). The maker's mode (the users it made, their stays) is no guest's: a guest's page reads none of it, and none
    under /users/{name} is its own account's (that is /me/profile, part 10c)."""
    own = [
        r"/healthz",
        r"/api/v1/(login|key-statements|server-proof|tokens/revoke)(/.*)?",
        r"/api/v1/(me|logout)(/.*)?", r"/api/v1/push/vapid", r"/api/v1/app-link",
        r"/api/v1/apartments/[^/]+/(rooms|events|events/ticket)",
        r"/api/v1/apartments/[^/]+/rooms/[^/]+/(config|program|setpoint)",
        r"/api/v1/apartments/[^/]+/devices/[^/]+/(setpoint|lock)",
        r"/api/v1/log", r"/api/v1/log/alerts(/[^/]+/settle)?", r"/api/v1/commands/[^/]+",
    ]
    return [re.compile(x) for x in own]


def paths_allowed(page):
    """Asserts that every request of the page to the API is on the allowed list (allowed_paths) and says which is not."""
    ok = allowed_paths()
    off = [(m, urlsplit(u).path) for m, u in page.requests if ("/api/v1/" in urlsplit(u).path or urlsplit(u).path.endswith("/healthz"))
           and not any(r.fullmatch(urlsplit(u).path) for r in ok)]
    assert not off, f"requests to routes a scoped user may not call: {off}"


def apartment_tickets(page):
    """The page's requests for an apartment's stream's ticket."""
    return [u for m, u in page.requests if m == "POST" and re.search(r"/api/v1/apartments/[^/]+/events/ticket$", u)]


def one_poll(page):
    """The page's poll run once under the paused clock: lastPoll, which every poll sets, moves on."""
    every = page.evaluate("state.settings.poll") * 1000
    before = page.evaluate("+state.lastPoll")
    page.clock.run_for(every + 100)
    assert wait_until(page, f"+state.lastPoll > {before}", 10), "the poll ran"


def scoped_page_reads_no_cube(page, case_name):
    """What the page of a scoped user does at its start, in a poll, on the log page and with System info's address: asks for no Cube
    route, takes no Cube's ticket, opens no Cube stream, hides System info and the Cube's settings, and reads the log through /log."""
    assert not cube_calls(page), f"{case_name}: the start reads no Cube route: {cube_calls(page)}"
    assert page.evaluate("state.events === null && !state.eventsOpen"), f"{case_name}: no Cube stream is open"
    assert page.evaluate("state.serial === null && state.cubes.length === 0"), f"{case_name}: no Cube is chosen or listed"
    pause_clock(page)
    try:
        one_poll(page)
        one_poll(page)
        assert not cube_calls(page), f"{case_name}: a poll reads no Cube route: {cube_calls(page)}"
        # the pages that need a Cube's route are not there
        open_main_menu(page)
        assert not page.locator("#menu-info").is_visible(), f"{case_name}: System info is not offered"
        assert not page.locator("#menu-cube").is_visible(), f"{case_name}: Cube settings is not offered"
        assert page.locator("#menu-log").is_visible(), f"{case_name}: the log is"
        page.keyboard.press("Escape")
        page.evaluate("location.hash = '#info'")
        assert wait_until(page, "MassimoParts.pages.shown() !== 'info'", 5), f"{case_name}: the address of System info does not open it"
        page.evaluate("location.hash = '#cube'")
        assert wait_until(page, "MassimoParts.pages.shown() !== 'cube'", 5), f"{case_name}: nor the address of Cube settings"
        # the log reads /log, with no Cube choice
        reads = sent_requests(page, "GET", "**/api/v1/log?*")
        show_view(page, "log")
        assert wait_until(page, "!MassimoParts.log.state.loading", 10), f"{case_name}: the log is loaded"
        assert reads, f"{case_name}: the log is read through /api/v1/log"
        assert not page.locator("#log-cubes").is_visible(), f"{case_name}: the log has no Cube choice"
        one_poll(page)
        assert not cube_calls(page), f"{case_name}: the log reads no Cube route: {cube_calls(page)}"
        paths_allowed(page)
    finally:
        page.clock.resume()


def test_a_guest_in_its_apartment_reads_no_cube_route(new_context, guard, watch, case, after_pages):
    """A guest with a current stay, in its apartment: at the start, in two
    polls, on the log page and with the addresses of System info and the
    Cube's settings, the page asks for nothing under /api/v1/cubes or for
    /api/v1/system and takes no Cube's ticket; the apartment's stream is the
    only one it opens, and its tiles are read through the apartment. It does
    read where the box is at home (/api/v1/app-link, D67-C)."""
    s = Set(case, after_pages)
    s.stay(0)
    page = s.page(new_context, guard, watch, clock=True)
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.roomsOf === 'apt:' + state.apt.uid && state.aptEventsOpen", 15), \
        "the guest is in its apartment, its stream open"
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    assert [u for m, u in page.requests if m == "GET" and urlsplit(u).path.endswith("/api/v1/app-link")], "where the box is at home is read"
    assert len(apartment_tickets(page)) == 1, f"the apartment's stream is the one stream: {apartment_tickets(page)}"
    scoped_page_reads_no_cube(page, "in an apartment")
    assert page.locator("#home-notice").is_hidden(), "no notice of a missing Cube"
    assert apartment_tile(page, s.rooms[0]["room_uid"]).count() == 1, "the apartment's room is still shown"


def test_a_guests_toasts_come_on_its_apartments_stream(new_context, guard, watch, case, after_pages):
    """A guest has no Cube stream, so its notifications come on the apartment's
    (AP Apartments v1.5, Block 11, item 5): a notification event on that stream
    shows a toast, with no Cube named in it, and the page opens no Cube route."""
    s = Set(case, after_pages)
    s.stay(0)
    page = s.page(new_context, guard, watch, clock=True)
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.aptEventsOpen", 15), "the guest is in its apartment, its stream open"
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    assert page.evaluate("state.events === null"), "no Cube stream is open"
    n = {"kind": "window_open", "device_name": "Window", "room": 1, "room_name": "Bath", "values": {"minutes": 30}, "time": "2026-12-20T06:42:00Z", "url": "/"}
    page.evaluate("""(n) => state.aptEvents.dispatchEvent(new MessageEvent("notification", { data: JSON.stringify({ kind: "notification", notification: n }) }))""", n)
    wait_toast(page, "Window")
    close_toasts(page)
    assert not cube_calls(page), f"the guest's page reads no Cube route: {cube_calls(page)}"


def test_a_guests_my_profile_goes_through_me_profile(new_context, guard, watch, case, after_pages):
    """A guest with a current stay opens My profile, which reads its record, sessions and keys, identities and second factor, and changes
    its password, the registration and the record sent: every call of the account is under /api/v1/me/profile, none under
    /api/v1/users/{name}, and every request of the page is on the allowed list (AP Apartments v1.5, Block 10, part 10c)."""
    s = Set(case, after_pages)
    s.stay(0)
    page = s.page(new_context, guard, watch)
    show_view(page, "profile")
    page.locator("#profile-tokens li[data-id]").first.wait_for()
    page.locator("#me-factor-title").click()
    page.locator("#me-factor-on").wait_for()
    page.locator("#me-password summary").click()
    page.locator("#me-current").fill(GUEST_PASSWORD)
    page.locator("#me-new").fill("amber-window-kettle")
    page.locator("#me-again").fill("amber-window-kettle")
    with page.expect_response(lambda r: r.request.method == "PUT" and r.url.endswith("/api/v1/me/profile")) as saved:
        page.locator("#me-password-form button[type=submit]").click()
    assert saved.value.status == 200, "the password is changed"
    mine = {(m, urlsplit(u).path) for m, u in page.requests if urlsplit(u).path.startswith("/api/v1/me/profile")}
    for want in (("GET", "/api/v1/me/profile"), ("GET", "/api/v1/me/profile/tokens"), ("GET", "/api/v1/me/profile/identities"),
                 ("GET", "/api/v1/me/profile/second-factor"), ("POST", "/api/v1/me/profile/register"), ("PUT", "/api/v1/me/profile")):
        assert want in mine, f"{want} among {sorted(mine)}"
    own = [(m, urlsplit(u).path) for m, u in page.requests if f"/api/v1/users/{s.name}" in u]
    assert not own, f"the guest's page called its own account under /users: {own}"
    paths_allowed(page)


def test_a_guest_with_no_current_stay_reads_no_cube_route(new_context, guard, watch, case, after_pages):
    """A guest with no stay at all is told so and reads no Cube route:
    nothing at the start, in a poll or on the log page, and opens no stream."""
    s = Set(case, after_pages, 1)
    page = s.page(new_context, guard, watch, clock=True)
    page.locator("#stay-none").wait_for()
    assert page.evaluate("state.apt") is None, "no apartment"
    assert not apartment_tickets(page), "no stream of any kind"
    assert page.locator("#home-notice").is_hidden(), "no notice of a missing Cube"
    assert not page.locator("#cube-menu").is_visible(), "the Cube choice has nothing to choose from and is not shown"
    scoped_page_reads_no_cube(page, "with no stay")
    assert page.evaluate("MassimoParts.pages.shown()") == "log", "the log is the page shown"


def test_an_unscoped_user_still_reads_the_cubes_and_its_stream(new_context, guard, watch):
    """The owner is not bounded: its start reads the Cubes, takes a Cube's
    ticket and opens its stream, its log reads the Cube's own, and System
    info and Cube settings are offered."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    calls = cube_calls(page)
    assert any(m == "GET" and u.split("?")[0].endswith("/api/v1/cubes") for m, u in calls), f"the start reads the Cubes: {calls}"
    assert any(m == "POST" and u.endswith("/events/ticket") for m, u in calls), f"a Cube's ticket is taken: {calls}"
    assert page.evaluate("state.eventsOpen"), "its stream is open"
    reads = sent_requests(page, "GET", "**/api/v1/cubes/*/log?*")
    show_view(page, "log")
    assert wait_until(page, "!MassimoParts.log.state.loading", 10)
    assert reads, "the log reads the Cube's own"
    open_main_menu(page)
    assert page.locator("#menu-info").is_visible(), "System info is offered"
    assert page.locator("#menu-cube").is_visible(), "Cube settings is offered"


def test_a_stay_given_mid_session_turns_the_page_cubeless_at_the_streams_end(new_context, guard, watch, case, after_pages):
    """A viewer, not bounded, has its Cubes and its stream; a stay is given
    to it meanwhile. At the end of the Cube's stream the page reads who is
    in again, finds it bounded, closes the stream and reads no Cube route
    from then on, a poll included."""
    s = Set(case, after_pages, 1)
    name = "vwr-" + own_id()[:12]
    api_call("POST", "api/v1/users", {"name": name, "role": "viewer", "password": GUEST_PASSWORD})
    stays = []
    after_pages(lambda: ([x.remove() for x in stays], remove_user(name)))
    page = own_page(new_context, guard, watch, token=guest_session(name), ready="started", clock=True)
    assert page.evaluate("!state.me.scope && state.cubes.length > 0"), "not bounded: it has its Cubes"
    stays.append(Stay(name, s.uid(0)))
    page.evaluate("() => { state.events.dispatchEvent(new Event('error')); }")
    assert wait_until(page, "state.me.scope && document.body.classList.contains('cubeless') && state.events === null && state.serial === null", 15), \
        "the page found itself bounded and let the Cube's stream go"
    seen = len(cube_calls(page))
    pause_clock(page)
    try:
        one_poll(page)
        page.clock.run_for(70000)  # past the stream's longest retry
    finally:
        page.clock.resume()
    assert len(cube_calls(page)) == seen, f"no Cube route is read once it is bounded: {cube_calls(page)[seen:]}"
    assert page.evaluate("state.events === null && !state.eventsOpen"), "no Cube stream came back"


def test_the_next_user_on_the_page_gets_its_own_cube_not_a_guests_apartment(new_context, guard, watch, case, after_pages):
    """A guest signs out and the owner signs in on the same page: the guest
    left no apartment under the key a holder of apartments restores, and the
    owner gets the Cube it had stored, though the Cubes' list names another
    first."""
    s = Set(case, after_pages, 1)
    s.stay(0)
    page = s.page(new_context, guard, watch, init=f"if (!sessionStorage.getItem('seeded')) {{ sessionStorage.setItem('seeded', '1'); localStorage.setItem('massimo.serial', {CUBE!r}); }}")

    def first_other(route):
        got = route.fetch()
        cubes = got.json()
        route.fulfill(status=200, content_type=JSON, body=json.dumps([{**cubes[0], "serial": "KEQ0000999", "name": "Other", "connected": False}] + cubes))
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.aptEventsOpen", 15), "the guest is in its apartment"
    assert page.evaluate("localStorage.getItem('massimo.apt')") is None, "the guest's choice is not kept under the holder of apartments' key"
    assert page.evaluate("localStorage.getItem('massimo.serial')") == CUBE, "the Cube stored stays stored"
    safe_route(page, "**/api/v1/cubes", lambda route: first_other(route) if route.request.method == "GET" else route.continue_())
    sign_out(page)
    sign_in(page, key=True)
    assert page.evaluate("state.apt") is None, "the owner is not in the guest's apartment"
    assert page.evaluate("state.cubes[0].serial") == "KEQ0000999", "the list names another Cube first"
    assert page.evaluate("state.serial") == CUBE, "the owner gets the Cube it had stored"
    assert page.evaluate("localStorage.getItem('massimo.apt')") is None


def test_a_failed_first_read_of_who_is_in_is_tried_again_and_reads_no_cube_meanwhile(new_context, guard, watch, case, after_pages):
    """The first read of who is in fails (a 500): the page cannot tell a
    bounded user from one that is not, so it reads no Cube route; it tries
    again by the scope timer's backoff and, once who is in is read, shows
    the guest's apartment with no Cube route read at any time."""
    s = Set(case, after_pages)
    s.stay(0)
    calls = []

    def handler(route):
        calls.append(time.time())
        if len(calls) == 1:
            route.fulfill(status=500, content_type=JSON, body=json.dumps({"error": "unavailable"}))
        else:
            route.continue_()
    page = own_page(new_context, guard, watch, token=guest_session(s.name))
    watch.expected.append(("/me", 500))
    safe_route(page, "**/api/v1/me", handler)
    page.goto(URL)
    assert wait_until(page, f"state.me && state.me.scope && state.apt && state.apt.uid === {s.uid(0)!r} && state.aptEventsOpen", 30), "who is in was read again"
    assert len(calls) >= 2, "the first read failed and was tried again"
    assert not cube_calls(page), f"no Cube route was read, before or after: {cube_calls(page)}"


def test_a_bounded_user_that_holds_guests_asks_for_no_update_without_settings_or_update(new_context, guard, watch, case, after_pages):
    """Who is in answers a capability that shows Maintenance (guests) and
    none of settings or update: neither the page's start, which asks the
    server's version before who is in is read, nor Maintenance shown asks
    for GET /api/v1/update, which only a holder of settings or update
    reads."""
    s = Set(case, after_pages, 1)
    s.stay(0)

    def handler(route):
        got = route.fetch()
        body = got.json()
        body["capabilities"] = sorted(set(body.get("capabilities") or []) | {"guests"} - {"settings", "update"})
        route.fulfill(status=200, content_type=JSON, body=json.dumps(body))
    page = own_page(new_context, guard, watch, token=guest_session(s.name))
    safe_route(page, "**/api/v1/me", handler)
    page.goto(URL)
    assert wait_until(page, "state.me && state.me.scope && state.lastPoll", 15), "the start is over"
    assert wait_until(page, "MassimoParts.pages.mayShow('maint')", 5), "Maintenance may be shown to it"
    page.evaluate("MassimoParts.pages.showView('maint')")
    assert wait_until(page, "MassimoParts.pages.shown() === 'maint'", 5)
    updates = [u for m, u in page.requests if urlsplit(u).path.endswith("/api/v1/update")]
    assert not updates, f"no read of the versions: {updates}"


@pytest.mark.cases("390-en", "1100-de")
def test_a_guest_reads_who_changed_its_rooms(new_context, guard, watch, case, after_pages):
    """A guest reads the setpoint changes of its apartment's rooms, live and
    after a reload: its own by its name, anyone else's, the owner's among them,
    as "Someone else"; a room of another apartment says it is not there."""
    s = Set(case, after_pages)
    s.stay(0)
    page = s.page(new_context, guard, watch)
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.roomsOf === 'apt:' + state.apt.uid && state.aptEventsOpen", 15), \
        "the guest is in its apartment, its stream open"
    room = s.rooms[0]
    page.evaluate("(h) => { location.hash = h; }", "#log?setpoints=all&range=1h&room=" + room["room_uid"])
    assert wait_until(page, "!!document.querySelector('#sp-lines[aria-busy=false]')", 10), "the view"
    top = "document.querySelector('#sp-lines .sp-entry')?.innerText || ''"
    other = page_text(page, "setpoints.by.other")

    def shows(who):
        def read():
            api_call("POST", f"api/v1/cubes/{CUBE}/refresh")  # no poll: the server reads what the Cube holds
            return page.evaluate(top)

        ok, seen = settled(page, read, lambda got: who in got, 30)
        assert ok, f"{who}: {seen}"

    temp = 16.5 + (case.width < 500) + 2 * (case.lang == "de")  # new ones for each case: the cases share the server
    api_call("PUT", f"api/v1/cubes/{CUBE}/rooms/{room['id']}/setpoint", {"temp": temp, "mode": "manual"})
    shows(other)
    assert page.locator("#sp-lines").inner_text().count("operator") == 0, "no name of the house's"
    page.reload()
    assert wait_until(page, "!!document.querySelector('#sp-lines[aria-busy=false]')", 30), "the view after a reload"
    shows(other)
    token = guest_session(s.name)
    req = urllib.request.Request(URL.rstrip("/") + f"/api/v1/apartments/{s.apartments[0][0]}/rooms/{room['room_uid']}/setpoint", method="PUT",
                                 headers={"Content-Type": JSON, "Authorization": "Bearer " + token}, data=json.dumps({"temp": temp + 4, "mode": "manual"}).encode())
    with api_open(req, 20) as resp:
        assert resp.status == 200, "the guest's own change"
    shows(s.name)
    page.reload()
    assert wait_until(page, "!!document.querySelector('#sp-lines[aria-busy=false]')", 30), "the view after a reload"
    shows(s.name)
    page.evaluate("(h) => { location.hash = h; }", "#log?setpoints=all&room=" + s.rooms[1]["room_uid"])
    gone = page_text(page, "setpoints.noRoomApartment")
    assert wait_until(page, "document.querySelector('#sp-lines .sp-none')?.textContent === %s" % json.dumps(gone), 10), "another apartment's room"
    assert page.locator("#sp-lines .sp-entry").count() == 0


@pytest.mark.cases("390-en", "1100-de")
@pytest.mark.parametrize("left", [0, 2])
def test_the_setpoint_view_ends_with_the_guests_stay(new_context, guard, watch, case, after_pages, left):
    """A stay that ends with the view open takes the view and its rows with
    it, whether the guest has no apartment then or a choice of two."""
    s = Set(case, after_pages, count=left + 1)
    stays = [s.stay(i) for i in range(left + 1)]
    page = s.page(new_context, guard, watch)
    if left:
        choose_apartment(page, s.uid(0))
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.roomsOf === 'apt:' + state.apt.uid", 15), "in the apartment"
    room = s.rooms[0]
    temp = 14.5 + (case.width < 500) + 2 * (case.lang == "de") + left  # new ones for each case: the cases share the server
    api_call("PUT", f"api/v1/cubes/{CUBE}/rooms/{room['id']}/setpoint", {"temp": temp, "mode": "manual"})
    page.evaluate("(h) => { location.hash = h; }", "#log?setpoints=all&range=1h&room=" + room["room_uid"])
    count = "document.querySelectorAll('#sp-lines .sp-entry').length"

    def read():
        api_call("POST", f"api/v1/cubes/{CUBE}/refresh")
        page.evaluate("() => { MassimoParts.log.apartmentResumed(); }")
        return page.evaluate(count)

    ok, seen = settled(page, read, lambda got: got > 0, 30)
    assert ok, f"the change: {seen}"
    stays[0].end()
    page.evaluate("() => { rereadScope(); }")
    assert wait_until(page, f"!state.apt && {count} === 0 && !location.hash.includes('setpoints')", 15), \
        "the view ended: " + page.evaluate("location.hash + ' ' + (document.querySelector('#sp-lines')?.innerText || '')")
