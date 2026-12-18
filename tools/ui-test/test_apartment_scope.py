# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The page of a user a stay bounds, a guest (AP Apartments v1.4, Block 9,
part 9f): it has its apartments from `me.scope`, not from the list a holder
of apartments reads (a guest never asks for it), lands in the one it has,
is offered a choice among several, is told that it has no current stay, when
the next one starts, and where its stays are, lists its own stays, and reads
who is in again at the instant its scope may change and where its streams
end.

A guest's stay is written to the set's store as the stay routes will write
it (they answer 501 scope_not_enforced until Block 12); the server reads it
at its next request. The set's Cube is the real one, its rooms put into
apartments as test_apartments.py does. The harness cannot move the server's
clock and a stay's dates are minutes, so the timer is tested with a `me`
whose scope_until is a few seconds off, once, and the stay ended in the
store, which the page finds when the timer has read who is in."""
import json
import os
import sqlite3
import time
import urllib.request
from datetime import datetime, timedelta, timezone

import pytest

from conftest import CUBE, URL, api_call, api_open
from helpers import (own_page, data_path, make_apartment, own_id, remove_user, answered, apartment_item, apartment_tile, choose_apartment, page_text,
                     safe_route, sent_requests, settled, show_view, wait_until)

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
    the stay routes will (until Block 12), from starts to ends (local times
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
        return own_page(new_context, guard, watch, token=guest_session(self.name), ready="started", **args)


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
    page = s.page(new_context, guard, watch, init=f"localStorage.setItem('massimo.apt', {other!r}); localStorage.setItem('massimo.aptName', 'Stay1');")
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.roomsOf === 'apt:' + state.apt.uid", 10), "the guest lands in its apartment"
    assert page.evaluate("state.apt.name") == "Stay0", "named as me.scope names it"
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    assert page.evaluate("localStorage.getItem('massimo.apt')") == s.uid(0), "the apartment shown is the one kept"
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
