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
import re
import time
import urllib.request
from urllib.parse import urlsplit
from datetime import datetime, timedelta, timezone

import pytest

from conftest import CUBE, URL, api_call, api_open
from helpers import (look_at_cube, TWO_FIRST, open_house, press_house, GUEST_PASSWORD, LONG_AGO, LONG_OVER, GuestSet, Stay, guest_session, own_page, make_apartment, own_id,
                     remove_user, answered, apartment_item, apartment_tile, choose_apartment, choose_dots, frames, dots_button, open_main_menu, show_cubes, page_text, pause_clock,
                     safe_route, wait_toast, close_toasts, sent_requests, settled, show_view, sign_in, sign_out, stub_me, remove_role, hold, unhold, wait_held,
                     wait_until, apartment_with_rooms, DIALOG_OPEN, LEAVING_DIALOG, answer_all, expire, house_choices, stream_event)

JSON = "application/json"
LATER = "2099-07-12T15:00"
LATER_END = "2099-07-19T11:00"


def apartments_asked(page):
    """The page's reads of the list of apartments (the holder of apartments'), by its requests."""
    return [u for m, u in page.requests if m == "GET" and u.split("?")[0].endswith("/api/v1/apartments")]


def test_a_guest_with_one_current_stay_lands_in_its_apartment(new_context, guard, watch, case, after_pages):
    """A guest with one current stay is in its apartment at the page's
    start, sees the tiles of its rooms alone, is offered that apartment in
    the Cube choice and no other, and never asks for the list of apartments;
    a reload restores it, and an apartment stored that is not its own is not
    taken."""
    s = GuestSet(case, after_pages)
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
    assert page.locator("#apartment-menu").count() == 0, "one apartment and it is shown: nothing to choose"
    assert not apartments_asked(page), f"a guest does not ask for the list of apartments: {apartments_asked(page)}"
    # the next load restores it
    page.reload()
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.roomsOf === 'apt:' + state.apt.uid", 15), "restored"
    assert not apartments_asked(page), "nor after a reload"


def test_a_guest_with_two_apartments_is_given_the_choice(new_context, guard, watch, case, after_pages):
    """With two current stays the guest is in none, is offered each by a
    button, chooses one, and a reload restores it."""
    s = GuestSet(case, after_pages)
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
    s = GuestSet(case, after_pages, 1)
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
    s = GuestSet(case, after_pages)
    s.stay(0)
    s.stay(1, LATER, LATER_END)
    s.stay(1, LONG_AGO, LONG_OVER)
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
    s = GuestSet(case, after_pages)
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
    s = GuestSet(case, after_pages, 1)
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
    s = GuestSet(case, after_pages)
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
    page.evaluate("MassimoParts.header.loadApartments()")  # made elsewhere: the choice is drawn once the list has it
    asked = sent_requests(page, "GET", "**/api/v1/apartments")
    page.locator("#apartment-menu > summary").click()
    apartment_item(page, uid).wait_for(state="attached")
    # the entry is there from the list read before: the read at the opening may still be on its way
    settled(page, lambda: len(asked), lambda n: n > 0, 10)
    assert asked, "the owner's choice reads the list of apartments"
    page.keyboard.press("Escape")
    assert page.locator("#stay-home *").count() == 0, "no notice about stays"
    assert page.evaluate("document.body.classList.contains('no-stays')"), "no My stays"
    show_view(page, "me")
    assert not page.locator("#stays").is_visible(), "the card is not shown"


# --- the page reads no Cube route for a scoped user (AP Apartments v1.5, Block 10, part 10a) ---

CUBE_ROUTE = re.compile(r"/api/v1/(cubes|events|system)(/|$)")


def cube_calls(page):
    """The page's requests, since it was opened, to a route a user bounded by a stay may not be asked for: the Cubes and everything under
    them (its time zone, its rooms, its log), the stream of all Cubes with its ticket, and System info's facts."""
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
    s = GuestSet(case, after_pages)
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
    s = GuestSet(case, after_pages)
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
    s = GuestSet(case, after_pages)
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
    s = GuestSet(case, after_pages, 1)
    page = s.page(new_context, guard, watch, clock=True)
    page.locator("#stay-none").wait_for()
    assert page.evaluate("state.apt") is None, "no apartment"
    assert not apartment_tickets(page), "no stream of any kind"
    assert page.locator("#home-notice").is_hidden(), "no notice of a missing Cube"
    assert not page.locator("#apartment-menu").is_visible(), "the choice has nothing to choose from and is not shown"
    scoped_page_reads_no_cube(page, "with no stay")
    assert page.evaluate("MassimoParts.pages.shown()") == "log", "the log is the page shown"


def test_an_unscoped_user_still_reads_the_cubes_and_its_stream(new_context, guard, watch):
    """The owner is not bounded: its start reads the Cubes, takes a Cube's
    ticket and opens its stream, its log reads the Cube's own, and System
    info and Cube settings are offered."""
    page = own_page(new_context, guard, watch, token=True, ready="started")
    calls = cube_calls(page)
    assert any(m == "GET" and u.split("?")[0].endswith("/api/v1/cubes") for m, u in calls), f"the start reads the Cubes: {calls}"
    assert any(m == "POST" and u.endswith("/events/ticket") for m, u in calls), f"the ticket of the stream of all Cubes is taken: {calls}"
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
    s = GuestSet(case, after_pages, 1)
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
    s = GuestSet(case, after_pages, 1)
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
    # no wait of the kit's: it asks for the devices of every Cube listed, and the server knows none of the stubbed one
    sign_in(page, key=True, wait=None)
    assert wait_until(page, "!document.getElementById('login-dialog').open && !document.body.classList.contains('signed-out')"
                      f" && state.roomsOf === '{CUBE}'", 30), "the owner is in, the stored Cube's rooms read"
    assert page.evaluate("state.apt") is None, "the owner is not in the guest's apartment"
    assert page.evaluate("state.cubes[0].serial") == "KEQ0000999", "the list names another Cube first"
    assert page.evaluate("state.serial") == CUBE, "the owner gets the Cube it had stored"
    assert page.evaluate("localStorage.getItem('massimo.apt')") is None


def test_a_failed_first_read_of_who_is_in_is_tried_again_and_reads_no_cube_meanwhile(new_context, guard, watch, case, after_pages):
    """The first read of who is in fails (a 500): the page cannot tell a
    bounded user from one that is not, so it reads no Cube route; it tries
    again by the scope timer's backoff and, once who is in is read, shows
    the guest's apartment with no Cube route read at any time."""
    s = GuestSet(case, after_pages)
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
    s = GuestSet(case, after_pages, 1)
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
    s = GuestSet(case, after_pages)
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
    s = GuestSet(case, after_pages, count=left + 1)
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


@pytest.mark.cases("390-en", "1100-de")
def test_a_guests_setpoint_changes_in_a_menu(page, new_context, guard, watch, case, after_pages):
    """A guest's menu ⋯ lists the setpoint changes of its room: its own by its
    name, the owner's as "Someone else", nothing of a room from before the
    apartment took it in, and no log of a Cube is asked for. The box goes
    with the stay, and nothing is read after it."""
    s = GuestSet(case, after_pages, 1)
    room = s.rooms[0]
    late = next(r for r in s.rooms[1:] if any(d["type"] in ("radiator_thermostat", "wall_thermostat") for d in r["devices"]))
    shift = (case.width < 500) + 2 * (case.lang == "de")  # new ones for each case: the cases share the server

    def put(r, temp):
        api_call("PUT", f"api/v1/cubes/{CUBE}/rooms/{r['id']}/setpoint", {"temp": temp, "mode": "manual"})

    def logged(r, temp):
        def read():
            api_call("POST", f"api/v1/cubes/{CUBE}/refresh")
            return [e for e in api_call("GET", f"api/v1/cubes/{CUBE}/log?setpoints=all&limit=50&room={r['room_uid']}") or []
                    if (e.get("changes") or {}).get("setpoint", {}).get("to") == temp]

        ok, seen = settled(page, read, bool, 30)
        assert ok, f"the change to {temp} is logged: {seen}"

    put(late, 20.5 + shift)
    logged(late, 20.5 + shift)
    api_call("PUT", f"api/v1/apartments/{s.apartments[0][0]}/rooms/{late['room_uid']}")
    stay = s.stay(0)
    put(room, 12.5 + shift)
    logged(room, 12.5 + shift)
    token = guest_session(s.name)
    req = urllib.request.Request(URL.rstrip("/") + f"/api/v1/apartments/{s.apartments[0][0]}/rooms/{room['room_uid']}/setpoint", method="PUT",
                                 headers={"Content-Type": JSON, "Authorization": "Bearer " + token},
                                 data=json.dumps({"temp": 23.5 + shift, "mode": "manual"}).encode())
    with api_open(req, 20) as resp:
        assert resp.status == 200, "the guest's own change"
    logged(room, 23.5 + shift)
    page = s.page(new_context, guard, watch)
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r} && state.roomsOf === 'apt:' + state.apt.uid", 15), "in its apartment"
    loaded = ".sp-box:not(.hidden) .sp-list[aria-busy=false]"

    def open_list(r):
        choose_dots(apartment_tile(page, r["room_uid"]).locator(".tile-head"), ".menu-setpoints")
        assert wait_until(page, "!!document.querySelector(%r)" % loaded, 10), "the list"
        return page.locator(loaded).inner_text()

    text = open_list(room)
    sources = page.locator(loaded + " .sp-source").all_inner_texts()
    assert s.name in sources and page_text(page, "setpoints.by.other") in sources, sources
    assert "operator" not in text, text
    page.keyboard.press("Escape")
    page.keyboard.press("Escape")
    text = open_list(late)
    assert page.locator(loaded + " .sp-entry").count() == 0 and page_text(page, "setpoints.none") in text, "from before it was the apartment's: " + text
    cubes = [u for m, u in page.requests if "/api/v1/cubes/" in u and urlsplit(u).path.endswith("/log")]
    assert not cubes, f"no log of a Cube: {cubes}"
    stay.end()
    page.evaluate("() => { rereadScope(); }")
    assert wait_until(page, "!state.apt && !document.querySelector('.sp-box:not(.hidden)')", 15), "the box goes with the stay"
    reads = len([u for m, u in page.requests if "setpoints=" in u])
    frames(page)
    assert len([u for m, u in page.requests if "setpoints=" in u]) == reads, "and nothing reads on"


def nothing_of_the_apartment(page, room, after):
    """The page of a user with no apartment left: no tile, nothing kept of one, and neither the apartment's name nor the room's."""
    ok = wait_until(page, "!state.apt && !!document.querySelector('#stay-none') && !document.querySelector('#rooms .room')", 15)
    assert ok, f"{after}: the tiles are gone"
    assert page.evaluate("[state.rooms.length, state.unlisted.length, state.roomsOf, Object.keys(state.ui).length]") == [0, 0, None, 0], after
    assert not page.locator(".sp-box:not(.hidden), details.dots[open], #rooms .config-body form").count(), f"{after}: nothing open"
    said = page.evaluate("document.body.innerText + ' ' + document.title")
    for name in ("Stay0", room["name"]):
        assert name not in said, f"{after}: {name} is on the page"


@pytest.mark.cases("390-en", "1100-de")
@pytest.mark.parametrize("state", ["tiles", "settings", "menu", "log"])
def test_nothing_of_the_apartment_stays_after_the_last_stay(new_context, guard, watch, case, after_pages, state):
    """A guest's only stay ending takes the apartment off the page, whatever
    was open of it; a stay that begins later shows its rooms again, nothing
    open."""
    role = "guest"
    if state == "settings":  # a guest may not configure
        role = "res-" + own_id()[:12]
        api_call("POST", "api/v1/roles", {"key": role, "capabilities": ["read", "setpoint", "configure"]})
    s = GuestSet(case, after_pages, 1, role=role)
    if state == "settings":
        after_pages(lambda: remove_role(role))  # once its user is gone
    stay = s.stay(0)
    room = s.rooms[0]
    page = s.page(new_context, guard, watch)
    tile = apartment_tile(page, room["room_uid"])
    tile.wait_for()
    if state == "settings":
        tile.locator(".tile-cog").click()
        tile.locator(".config-body form").first.wait_for()
    elif state == "menu":
        choose_dots(tile.locator(".tile-head"), ".menu-setpoints")
        page.locator(".sp-box:not(.hidden) .sp-list[aria-busy=false]").wait_for()
    elif state == "log":
        api_call("PUT", f"api/v1/cubes/{CUBE}/rooms/{room['id']}/setpoint", {"temp": 11.5 + (case.width < 500), "mode": "manual"})
        page.evaluate("() => { location.hash = '#log'; }")
        assert wait_until(page, "MassimoParts.log.state.lines.length > 0 || !!document.querySelector('#logview')", 10), "the log"
    stay.end()
    page.evaluate("() => { rereadScope(); }")
    if state == "log":
        assert wait_until(page, "!state.apt && !state.rooms.length", 15), "the rooms are forgotten"
        assert wait_until(page, "!document.querySelector('#logview').innerText.includes(%s)" % json.dumps(room["name"]), 10), "no line of the room"
        page.evaluate("() => { MassimoParts.pages.showView('tiles'); }")
    nothing_of_the_apartment(page, room, "after the stay")
    s.stay(0)
    page.evaluate("() => { rereadScope(); }")
    apartment_tile(page, room["room_uid"]).wait_for()
    assert not page.locator("#rooms .config-body form, .sp-box:not(.hidden)").count(), "drawn anew"


@pytest.mark.cases("390-en", "1100-de")
@pytest.mark.clock
def test_a_stepped_value_waiting_is_not_sent_after_the_stay(new_context, guard, watch, case, after_pages):
    """A value stepped and still waiting for its time when the guest's stay
    ends is dropped, not sent."""
    s = GuestSet(case, after_pages, 1)
    stay = s.stay(0)
    room = s.rooms[0]
    page = s.page(new_context, guard, watch, clock=True)
    tile = apartment_tile(page, room["room_uid"])
    tile.wait_for()
    pause_clock(page)
    tile.locator(".step-plus").click()
    assert page.evaluate("Object.values(state.ui).some((u) => u.timer)"), "a value waits"
    stay.end()
    page.evaluate("() => { rereadScope(); }")
    nothing_of_the_apartment(page, room, "after the stay")
    page.clock.run_for(5000)
    frames_of = [u for m, u in page.requests if m == "PUT" and "/setpoint" in u]
    assert not frames_of, f"nothing is sent: {frames_of}"


@pytest.mark.cases("390-en", "1100-de")
def test_a_user_limited_meanwhile_loses_the_rooms_shown(page):
    """A user bounded while the page shows a Cube, with no current stay,
    keeps none of its rooms."""
    wait_until(page, "state.rooms.length > 0", 10)
    name = page.evaluate("state.rooms[0].name")
    stub_me(page, ["read"], scope={"apartments": []})
    ok = wait_until(page, "!!document.querySelector('#stay-none') && !document.querySelector('#rooms .room') && !state.rooms.length && !state.roomsOf", 15)
    assert ok, "no room stays"
    assert name not in page.evaluate("document.querySelector('main').innerText"), "nor its name"


@pytest.mark.cases("390-en", "1100-de")
def test_a_write_out_in_an_apartment_that_ends_is_not_told(new_context, guard, watch, case, after_pages):
    """A guest shows apartment B while a write in A is out, and A's stay ends:
    its failure is not told, which would name A and its room; a failure in B
    is."""
    s = GuestSet(case, after_pages)
    ends = s.stay(0)
    s.stay(1)
    page = s.page(new_context, guard, watch)
    held, sent = [], []
    watch.expected.append(("/setpoint", 500))
    url = "**/api/v1/apartments/*/rooms/*/setpoint"
    hold(page, url, "PUT", held, sent)

    def step(i):
        if page.evaluate("state.apt && state.apt.uid") != s.uid(i):  # the one apartment left and shown has no choice
            choose_apartment(page, s.uid(i))
        apartment_tile(page, s.rooms[i]["room_uid"]).locator(".step-plus").click()
        assert wait_held(page, held, 10), "the write is out"

    def refuse(word):
        held.pop(0).fulfill(status=500, content_type=JSON, body=json.dumps({"error": word}))

    try:
        step(0)
        choose_apartment(page, s.uid(1))
        ends.end()
        page.evaluate("() => { rereadScope(); }")
        assert wait_until(page, "state.me.scope.apartments.length === 1", 10), "A has ended"
        refuse("late-of-a")
        step(1)
        refuse("late-of-b")
        assert wait_until(page, "document.body.innerText.includes('late-of-b')", 10), "B's own failure is told"
        said = page.evaluate("document.body.innerText")
        for gone in ("late-of-a", "Stay0"):
            assert gone not in said, f"{gone} is told: {said}"
    finally:
        unhold(page, url, held)


@pytest.mark.cases("390-en", "1100-de")
def test_the_log_forgets_its_lines_and_device_with_the_apartment(page, new_context, guard, watch, case, after_pages):
    """The log's lines read and the device chosen in its filter go with a
    guest's last stay, the log not shown."""
    s = GuestSet(case, after_pages, 1)
    stay = s.stay(0)
    room = s.rooms[0]
    api_call("PUT", f"api/v1/cubes/{CUBE}/rooms/{room['id']}/setpoint", {"temp": 9.5 + (case.width < 500), "mode": "manual"})
    temp = 9.5 + (case.width < 500)

    def read():
        api_call("POST", f"api/v1/cubes/{CUBE}/refresh")
        return [e for e in api_call("GET", f"api/v1/cubes/{CUBE}/log?setpoints=all&limit=50&room={room['room_uid']}") or []
                if (e.get("changes") or {}).get("setpoint", {}).get("to") == temp]

    ok, seen = settled(page, read, bool, 30)
    assert ok, f"the change is logged: {seen}"
    page = s.page(new_context, guard, watch)
    apartment_tile(page, room["room_uid"]).wait_for()
    page.evaluate("() => { location.hash = '#log'; }")
    assert wait_until(page, "MassimoParts.log.state.lines.length > 0 && !MassimoParts.log.state.loading", 15), "lines of the room"
    # a device is chosen by an address: a guest's filter offers the sources alone
    rf = page.evaluate("state.rooms[0].devices[0].rf_address")
    page.evaluate("(rf) => { location.hash = '#log?device=' + rf; }", rf)
    assert wait_until(page, "MassimoParts.log.state.device === %s && !MassimoParts.log.state.loading" % json.dumps(rf), 10), "a device chosen"
    page.evaluate("() => { MassimoParts.pages.showView('tiles'); }")
    stay.end()
    page.evaluate("() => { rereadScope(); }")
    assert wait_until(page, "!state.apt && MassimoParts.log.state.lines.length === 0 && MassimoParts.log.state.device === ''", 15), \
        page.evaluate("JSON.stringify([MassimoParts.log.state.lines.length, MassimoParts.log.state.device])")


@pytest.mark.cases("390-en", "1100-de")
def test_a_guests_drawn_apartment_goes_as_every_stay_ends_on_the_way_to_another(new_context, guard, watch, case, after_pages):
    """B is drawn, A is chosen and its rooms not read yet, both stays end: B's
    tiles do not stay."""
    s = GuestSet(case, after_pages)
    stays = [s.stay(0), s.stay(1)]
    page = s.page(new_context, guard, watch)
    choose_apartment(page, s.uid(1))
    apartment_tile(page, s.rooms[1]["room_uid"]).wait_for()
    held, sent = [], []
    url = f"**/api/v1/apartments/{s.uid(0)}/rooms?devices=all"
    hold(page, url, "GET", held, sent)
    try:
        page.evaluate("(uid) => { selectApartment(uid, 'Stay0'); }", s.uid(0))
        assert wait_held(page, held, 10), "A's rooms are being read"
        for stay in stays:
            stay.end()
        page.evaluate("() => { rereadScope(); }")
        nothing_of_the_apartment(page, s.rooms[1], "after both stays")
    finally:
        watch.expected.append(("/rooms?devices=all", 404))
        unhold(page, url, held)


@pytest.mark.cases("390-en", "1100-de")
def test_a_user_limited_meanwhile_loses_an_apartment_drawn_behind_a_cube(page, case, after_pages):
    """An apartment is drawn, a Cube chosen and its rooms not read yet, and the
    user is limited to no apartment: the apartment's tiles do not stay."""
    key, uid, rooms = apartment_with_rooms(case, after_pages, "lim", "Stay9")
    choose_apartment(page, uid)
    apartment_tile(page, rooms[0]["room_uid"]).wait_for()
    held, sent = [], []
    url = f"**/api/v1/cubes/{CUBE}/rooms?devices=all"
    hold(page, url, "GET", held, sent)
    try:
        page.evaluate("(sn) => { forgetCubeData(sn); showCubes(); seeCube(sn); }", CUBE)
        assert wait_held(page, held, 10), "the Cube's rooms are being read"
        stub_me(page, ["read"], scope={"apartments": []})
        ok = wait_until(page, "!!document.querySelector('#stay-none') && !document.querySelector('#rooms .room') && !state.rooms.length && !state.roomsOf", 15)
        assert ok, "no room stays"
    finally:
        unhold(page, url, held)


@pytest.mark.cases("390-en", "1100-de")
def test_a_refused_apartment_is_not_chosen_again_while_who_is_in_cannot_be_read(new_context, guard, watch, case, after_pages):
    """The apartment answers 404 while who is in cannot be read: it is not
    asked again and again, a write's failure for it is not told, and the page
    goes on once who is in answers."""
    s = GuestSet(case, after_pages, 1)
    stay = s.stay(0)
    room = s.rooms[0]
    page = s.page(new_context, guard, watch)
    tile = apartment_tile(page, room["room_uid"])
    tile.wait_for()
    held, sent = [], []
    watch.expected += [("/setpoint", 500), ("/rooms?devices=all", 404), ("/api/v1/me", 503), ("/events/ticket", 404)]
    url = "**/api/v1/apartments/*/rooms/*/setpoint"
    hold(page, url, "PUT", held, sent)
    rooms_url = f"**/api/v1/apartments/{s.uid(0)}/rooms?devices=all"
    try:
        tile.locator(".step-plus").click()
        assert wait_held(page, held, 10), "the write is out"
        asked = sent_requests(page, "GET", rooms_url)
        away = safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=503, content_type=JSON, body='{"error": "away"}'))
        gone = safe_route(page, rooms_url, lambda route: route.fulfill(status=404, content_type=JSON, body='{"error": "no such apartment"}'))
        page.evaluate("() => { loadRooms(); }")
        assert wait_until(page, "!state.rooms.length && !document.querySelector('#rooms .room')", 10), "the tiles are gone"
        settled(page, lambda: len(asked), lambda n: n >= 5, 3)
        assert len(asked) < 5, f"asked {len(asked)} times"
        held.pop(0).fulfill(status=500, content_type=JSON, body='{"error": "late-failure"}')
        assert not wait_until(page, "document.body.innerText.includes('late-failure')", 2), "not told"
        stay.end()
        page.unroute("**/api/v1/me", away)
        assert wait_until(page, "!!document.querySelector('#stay-none') && state.me.scope.apartments.length === 0", 20), "who is in was read again"
        page.unroute(rooms_url, gone)
        nothing_of_the_apartment(page, room, "once who is in is read")
    finally:
        unhold(page, url, held)


@pytest.mark.cases("390-en", "1100-de")
def test_an_apartments_unsaved_form_goes_though_another_is_drawn(new_context, guard, watch, case, after_pages):
    """A form changed in A and left, B drawn, A's stay ends: the form is no
    longer kept, nor named as not saved."""
    role = "res-" + own_id()[:12]
    api_call("POST", "api/v1/roles", {"key": role, "capabilities": ["read", "setpoint", "configure"]})
    s = GuestSet(case, after_pages, role=role)
    after_pages(lambda: remove_role(role))  # once its user is gone
    ends = s.stay(0)
    s.stay(1)
    page = s.page(new_context, guard, watch)
    choose_apartment(page, s.uid(0))
    tile = apartment_tile(page, s.rooms[0]["room_uid"])
    tile.locator(".tile-cog").click()
    tile.locator(".config-body form input:visible").first.fill("17.5")
    choose_apartment(page, s.uid(1))
    apartment_tile(page, s.rooms[1]["room_uid"]).wait_for()
    ends.end()
    page.evaluate("() => { rereadScope(); }")
    assert wait_until(page, "state.me.scope.apartments.length === 1", 10), "A has ended"
    sign_out(page)
    assert wait_until(page, "%s || !!document.querySelector(%s)?.open" % (DIALOG_OPEN, json.dumps(LEAVING_DIALOG)), 10), "signed out or asked"
    assert page.evaluate(DIALOG_OPEN), "signed out without a question: no form is named as not saved"


@pytest.mark.cases("390-en", "1100-de")
@pytest.mark.clock
def test_a_room_of_both_keeps_its_open_form_and_drops_the_value_of_the_ended(new_context, guard, watch, case, after_pages):
    """A value stepped in A waits, B holds the room too and is drawn with its
    holiday form open, A ends: the value is not sent, the form stays."""
    s = GuestSet(case, after_pages)
    ends = s.stay(0)
    s.stay(1)
    room = s.rooms[0]["room_uid"]
    api_call("PUT", f"api/v1/apartments/{s.apartments[1][0]}/rooms/{room}")
    page = s.page(new_context, guard, watch, clock=True)
    choose_apartment(page, s.uid(0))
    tile = apartment_tile(page, room)
    tile.wait_for()
    pause_clock(page)
    tile.locator(".step-plus").click()
    page.evaluate("(uid) => { selectApartment(uid, 'Stay1'); }", s.uid(1))
    assert wait_until(page, f"state.roomsOf === 'apt:{s.uid(1)}'", 10), "B is drawn"
    drawn = apartment_tile(page, room)
    drawn.locator(".more-sum").click()
    drawn.locator(".menu-holiday").click()
    drawn.locator(".vacation-panel").wait_for()
    ends.end()
    page.evaluate("() => { rereadScope(); }")
    assert wait_until(page, "state.me.scope.apartments.length === 1", 10), "A has ended"
    page.clock.run_for(5000)
    sent = [u for m, u in page.requests if m == "PUT" and "/setpoint" in u]
    assert not sent, f"nothing is sent: {sent}"
    assert apartment_tile(page, room).locator(".vacation-panel").is_visible(), "the form stays open"


# The House panel's "until the next switch" in an apartment's view (AP SetpointModes v1.3, Block 6, over AP Apartments v1.6): the
# programmes, the rooms read again and the writes go by the apartment's routes.
NEXT = {"next_switch": "2031-03-05 17:00", "cube_now": "2031-03-05 12:00:00"}
PROGRAMS, SETPOINTS = "**/rooms/*/program", "**/rooms/*/setpoint"
SEND = ".house-panel button[type=submit]"


def stub_house(page):
    """Programmes and writes answered by the test; the paths of each after
    api/v1/ and the bodies written."""
    asked, written = [], []

    def program(route):
        asked.append(route.request.url.split("/api/v1/", 1)[1])
        route.fulfill(status=200, content_type=JSON, body=json.dumps(NEXT))

    def write(route):
        written.append((route.request.url.split("/api/v1/", 1)[1], route.request.post_data_json))
        route.fulfill(status=200, content_type=JSON, body="{}")

    safe_route(page, PROGRAMS, program)
    safe_route(page, SETPOINTS, write)
    return asked, written


def press_eco_until_switch(page):
    press_house(page.locator(".apt-card"), "eco")
    page.locator(".house-panel input[name^=house-duration][value=switch]").check()
    label = page.locator(".house-panel label:has(input[name^=house-duration][value=switch]) span")
    want = page.evaluate("t('room.presetUntilTime', {time: '17:00'})")
    ok, got = settled(page, label.text_content, lambda g: g == want)
    assert ok, f"the choice reads {want!r}: {got!r}"


@pytest.mark.cases("390-en", "1100-de")
@pytest.mark.parametrize("who", ["guest", "manager"])
def test_house_until_the_next_switch_goes_by_the_apartments_routes(page, new_context, guard, watch, case, after_pages, who):
    """Eco until the next switch in an apartment's view reads its rooms'
    programmes and writes them by the apartment's routes."""
    s = GuestSet(case, after_pages, 1)
    room = s.rooms[0]["room_uid"]
    if who == "guest":
        s.stay(0)
        page = s.page(new_context, guard, watch)
    else:
        choose_apartment(page, s.uid(0))
    apartment_tile(page, room).wait_for()
    asked, written = stub_house(page)
    press_eco_until_switch(page)
    page.locator(SEND).click()
    ok, got = settled(page, lambda: list(written), lambda g: len(g) == 1)
    assert ok, f"one room is written: {got}, {page.locator('.house-panel').inner_text()!r}"
    path = f"apartments/{s.uid(0)}/rooms/{room}"
    assert [p.split("?")[0] for p, _ in written] == [path + "/setpoint"], written
    body = written[0][1]
    assert body["mode"] == "auto" and isinstance(body["temp"], (int, float)) and set(body) == {"mode", "temp"}, body
    assert asked and set(asked) == {path + "/program"}, asked
    result = page.locator(".house-panel .tile-result")
    ok, text = settled(page, result.inner_text, lambda g: "17:00" in g)
    assert ok, f"the result names the switch point: {text!r}"


@pytest.mark.cases("390-en", "1100-de")
@pytest.mark.parametrize("then", ["another", "gone"])
def test_house_send_holds_to_its_apartment(new_context, guard, watch, case, after_pages, then):
    """Another apartment chosen while Send reads, its rooms not yet there:
    the rooms of the panel's are written. Its stay ending while Send reads:
    nothing is written and nothing said of it."""
    s = GuestSet(case, after_pages)
    stays = [s.stay(0), s.stay(1)]
    page = s.page(new_context, guard, watch)
    room = s.rooms[0]["room_uid"]
    choose_apartment(page, s.uid(0))
    apartment_tile(page, room).wait_for()
    asked, written = stub_house(page)
    press_eco_until_switch(page)
    held, sent = [], []
    away = f"**/api/v1/apartments/{s.uid(1 if then == 'another' else 0)}/rooms?devices=all"
    hold(page, away, "GET", held, sent)
    try:
        if then == "another":
            title = page.locator(".house-panel-title").text_content()
            assert title == page.evaluate("t('house.roomsOf', {cube: 'Stay0'})"), f"the panel is named after the rooms drawn: {title!r}"
            programmes, reading = f"**/api/v1/apartments/{s.uid(0)}/rooms/*/program", []
            hold(page, programmes, "GET", reading, sent)
            try:
                page.locator(SEND).click()
                assert wait_held(page, reading, 10), "Send reads A's programmes"
                page.evaluate("(uid) => { selectApartment(uid, 'Stay1'); }", s.uid(1))
                assert wait_held(page, held, 10), "B's rooms are being read"
                answer_all(reading, NEXT)
                ok, got = settled(page, lambda: list(written), lambda g: len(g) == 1)
                assert ok and got[0][0].startswith(f"apartments/{s.uid(0)}/rooms/{room}/setpoint"), written
            finally:
                unhold(page, programmes, reading)
        else:
            page.locator(SEND).click()
            assert wait_held(page, held, 10), "A's rooms are being read"
            stays[0].end()
            page.evaluate("() => { rereadScope(); }")
            assert wait_until(page, "state.me.scope.apartments.length === 1", 10), "A has ended"
            assert wait_until(page, f"state.roomsOf === 'apt:{s.uid(1)}'", 10), "B is shown"
            watch.expected.append(("/rooms?devices=all", 404))
            page.unroute(away)
            while held:
                held.pop(0).continue_()  # the server refuses A's rooms, and the press's reads are in
            answered(page)  # the press is over: its reads are in, and its panel went with its apartment
            assert not wait_until(page, "document.body.innerText.includes('Stay0')", 2), "nothing is said of A"
            assert not written, written
    finally:
        watch.expected.append(("/rooms?devices=all", 404))
        unhold(page, away, held)


@pytest.mark.cases("390-en", "1100-de")
def test_the_open_alerts_of_an_apartment_go_while_they_are_worked_out(new_context, guard, watch, case, after_pages):
    """A guest's last stay ends while the server works the open alerts out:
    those read before do not stay."""
    s = GuestSet(case, after_pages, 1)
    stay = s.stay(0)
    pending = []

    def alerts(route):
        body = {"level": "", "alerts": [], "pending": True} if pending else {"level": "warn", "alerts": [
            {"id": 1, "level": "warn", "kind": "battery", "time": "2031-03-05T12:00:00Z"}]}
        route.fulfill(status=200, content_type=JSON, body=json.dumps(body))

    page = s.page(new_context, guard, watch)
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    safe_route(page, "**/api/v1/log/alerts?*", alerts)
    page.evaluate("async () => { await MassimoParts.log.loadAlerts(); }")
    badge = page.locator("summary .menu-count")
    ok, got = settled(page, badge.count, lambda n: n == 1)
    assert ok, "an open alert is counted"
    pending.append(1)
    stay.end()
    page.evaluate("() => { rereadScope(); }")
    ok, got = settled(page, badge.count, lambda n: n == 0)
    assert ok, "the alert does not stay"


@pytest.mark.cases("390-en", "1100-de")
def test_an_alerts_answer_on_its_way_as_an_apartment_is_lost_is_dropped(new_context, guard, watch, case, after_pages):
    """The alerts asked before a guest's last stay ends, answered after it,
    are not taken, though the next answer only says they are worked out."""
    s = GuestSet(case, after_pages, 1)
    stay = s.stay(0)
    held, sent = [], []
    page = s.page(new_context, guard, watch)
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    url = "**/api/v1/log/alerts?*"
    hold(page, url, "GET", held, sent)

    def answer(body):
        held.pop(0).fulfill(status=200, content_type=JSON, body=json.dumps(body))

    try:
        page.evaluate("() => { MassimoParts.log.loadAlerts(); }")
        assert wait_held(page, held, 10), "the alerts are asked"
        stay.end()
        page.evaluate("() => { rereadScope(); }")
        assert wait_held(page, held, 10, 2), "asked again once the apartment is lost"
        answer({"level": "warn", "alerts": [{"id": 1, "level": "warn", "kind": "battery", "time": "2031-03-05T12:00:00Z"}]})
        answer({"level": "", "alerts": [], "pending": True})
        frames(page)
        assert not wait_until(page, "!!document.querySelector('summary .menu-count')", 2), "the old answer is not taken"
    finally:
        unhold(page, url, held)


@pytest.mark.cases("390-en", "1100-de")
def test_an_apartment_lost_while_its_read_is_on_its_way_keeps_nothing(new_context, guard, watch, case, after_pages):
    """A guest chooses A again, and A's stay ends while its rooms are read;
    the answer, from before the end, keeps and draws nothing."""
    s = GuestSet(case, after_pages)
    ends = s.stay(0)
    s.stay(1)
    page = s.page(new_context, guard, watch)
    choose_apartment(page, s.uid(1))
    apartment_tile(page, s.rooms[1]["room_uid"]).wait_for()
    held, sent = [], []
    url = f"**/api/v1/apartments/{s.uid(0)}/rooms?devices=all"
    hold(page, url, "GET", held, sent)
    try:
        page.evaluate("(uid) => { selectApartment(uid, 'Stay0'); }", s.uid(0))
        assert wait_held(page, held, 10), "A's rooms are being read"
        answer = held[0].fetch()  # as the server answered while the stay went on
        assert s.rooms[0]["name"] in answer.text(), "the answer has A's room"
        ends.end()
        page.evaluate("() => { rereadScope(); }")
        assert wait_until(page, "state.me.scope.apartments.length === 1", 10), "A has ended"
        with page.expect_response(url):
            held.pop(0).fulfill(response=answer)
        assert wait_until(page, "!roomsRuns.size", 10)
        frames(page)
        assert not page.evaluate("(uid) => 'apt:' + uid in state.data || viewOf() === 'apt:' + uid", s.uid(0)), "nothing of A is kept"
        assert apartment_tile(page, s.rooms[0]["room_uid"]).count() == 0, "no tile of A"
    finally:
        watch.expected.append(("/rooms?devices=all", 404))
        unhold(page, url, held)


# --- the page "Apartments" (AP Apartments v1.6, over AP HomePage's cards) ----


@pytest.mark.cases("390-en", "1100-de")
@pytest.mark.parametrize("loaded", ["one", "all"])
def test_a_guests_page_is_apartments_and_names_no_cube(new_context, guard, watch, case, after_pages, loaded):
    """A guest's page is titled Apartments, holds the word Cube nowhere and
    asks for no route of a Cube, however many Cubes a page loads at once."""
    s = GuestSet(case, after_pages, 1)
    s.stay(0)
    api_call("PUT", "api/v1/settings", {"page.cubes_loaded": loaded})
    after_pages(lambda: api_call("PUT", "api/v1/settings", {"page.cubes_loaded": None}))
    page = s.page(new_context, guard, watch)
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    answered(page)
    assert page.locator("#rooms-title").inner_text() == page_text(page, "apartments.title")
    said = page.evaluate("document.body.innerText + ' ' + document.title")
    assert not re.search("cube", said, re.IGNORECASE), f"the word is on the page: {said}"
    assert not cube_calls(page), cube_calls(page)


def test_a_user_limited_with_a_card_and_its_panel_open_keeps_nothing(page, cubes):
    """Limited while a Cube's card and its panel are open and a read is held
    back: card, panel and names go at once, and the late answer brings
    nothing."""
    card = page.locator(f".cube-card[data-cube='{TWO_FIRST}']")
    open_house(card)
    cubes.holding_first = True
    page.evaluate(f"() => {{ loadRooms('{TWO_FIRST}'); }}")
    assert wait_held(page, cubes.first_held), "the read is on its way"
    stub_me(page, ["read"], scope={"apartments": []})
    stays = """() => Object.entries({
        "no notice of no stay": !document.querySelector('#stay-none'),
        "a Cube's card": document.querySelector('.cube-card'),
        "the panel": document.querySelector('.house-panel'),
        "rooms held": Object.keys(state.data).join(' '),
        "the stream": state.eventsCube !== null || state.events,
    }).filter(([, left]) => left).map(([what, left]) => typeof left === 'string' ? what + ': ' + left : what)"""
    ok, left = settled(page, lambda: page.evaluate(stays), lambda got: not got, 15)
    assert ok, f"nothing of the Cubes stays: {left}"
    names = [r["name"] for r in cubes.first if r["name"] != "Empty"]
    cubes.release_first()
    frames(page)
    assert wait_until(page, "!roomsRuns.size", 10)
    left = page.evaluate(stays)
    assert not left, f"nothing after the late answer: {left}"
    said = page.evaluate("document.body.innerText")
    assert not [n for n in names if n in said], f"no room's name: {[n for n in names if n in said]}"


@pytest.mark.cases("390-en", "1100-de")
def test_nothing_of_a_send_stays_for_the_next_user(page, case, after_pages, watch):
    """Send in a Cube's panel with its writes held, an apartment chosen, the
    session ending and another user signing in: no panel is open, and nothing
    of what the first user chose is on the page."""
    s = GuestSet(case, after_pages, 2, role="operator")
    held, sent = [], []
    hold(page, "**/rooms/*/setpoint", "PUT", held, sent)
    try:
        press_house(page.locator(f".cube-card[data-cube='{CUBE}']"), "manu")
        panel = page.locator(".house-panel")
        panel.locator("input[type=number]").first.fill("23.5")
        panel.locator("button[type=submit]").click()
        assert wait_held(page, held, 10), "a write is out"
        page.evaluate("(a) => { selectApartment(a, 'Stay0'); }", s.uid(0))
        # the session that ends, and the next user's read of the apartment the page still has chosen, which is not theirs
        rooms = f"/api/v1/apartments/{s.uid(0)}/rooms?devices=all"
        watch.expected += [("/api/v1/me", 401), (rooms, 401), (rooms, 403)]
        expire(page)
        sign_in(page, user=s.name, password=GUEST_PASSWORD)
        answer_all(held)
        frames(page)
        assert not page.locator(".house-panel:visible").count(), "no panel is open"
        assert page.evaluate("state.apt") is None or page.evaluate("state.apt.uid") != s.uid(0), "not the first user's view"
        assert page.evaluate("state.apt") is None, "the next user, who has no stay, is on the Cubes"
        look_at_cube(page, CUBE)
        assert not page.locator(".house-panel:visible").count(), "nor on the Cube's card"
        assert not page.evaluate("[...document.querySelectorAll('.house-panel input')].some((i) => i.value === '23.5')"), "nor the value"
    finally:
        unhold(page, "**/rooms/*/setpoint", held)


def test_a_guest_reloading_its_setpoint_changes_has_the_list(new_context, guard, watch, case, after_pages):
    """A guest on the setpoint changes of a room reloads: the list is drawn
    once the apartment's rooms are read, with no event to draw it again."""
    s = GuestSet(case, after_pages, 1)
    s.stay(0)
    room = s.rooms[0]
    temp = 13.5 + (case.width < 500) + 2 * (case.lang == "de")
    api_call("PUT", f"api/v1/cubes/{CUBE}/rooms/{room['id']}/setpoint", {"temp": temp, "mode": "manual"})

    def read():
        api_call("POST", f"api/v1/cubes/{CUBE}/refresh")
        return [e for e in api_call("GET", f"api/v1/cubes/{CUBE}/log?setpoints=all&limit=50&room={room['room_uid']}") or []
                if (e.get("changes") or {}).get("setpoint", {}).get("to") == temp]

    page = s.page(new_context, guard, watch)
    assert settled(page, read, bool, 30)[0], "the change is logged"
    page.evaluate("(h) => { location.hash = h; }", "#log?setpoints=all&range=1h&room=" + room["room_uid"])
    assert wait_until(page, "!!document.querySelector('#sp-lines .sp-entry')", 15), "the list"
    page.reload()
    assert wait_until(page, "!!document.querySelector('#sp-lines .sp-entry')", 30), "the list after the reload"



# --- Home's order and the page Settings for a limited user (AP HomePage, Block 7; HouseSettings, Block 7) ---



def let_go(held):
    """Every held request goes on to the server, so that its late answer is the server's."""
    while held:
        held.pop(0).continue_()


@pytest.mark.cases("390-en", "1100-de")
def test_a_guest_is_refused_the_page_settings_and_shown_its_rooms(new_context, guard, watch, case, after_pages):
    """The address of the page Settings gives a guest its apartment's rooms
    and asks no route of a Cube."""
    s = GuestSet(case, after_pages)
    s.stay(0)
    page = s.page(new_context, guard, watch)
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    page.evaluate("location.hash = '#roomsettings'")
    assert wait_until(page, "MassimoParts.pages.shown() !== 'roomsettings'", 5), "not opened"
    answered(page)
    assert apartment_tile(page, s.rooms[0]["room_uid"]).is_visible(), "its rooms are shown"
    assert page.locator("#roomsettings [data-card]:visible").count() == 0
    assert not cube_calls(page), f"no route of a Cube: {cube_calls(page)}"


@pytest.mark.cases("390-en", "1100-de")
def test_a_user_limited_on_the_page_settings_keeps_no_value_and_no_choice(page):
    """A user limited while the page Settings is open, a choice made and a
    read of the values held back: cards, values and choice go, the tab's
    store holds none, and the late answer brings nothing."""
    names = [r["name"] for r in api_call("GET", f"api/v1/cubes/{CUBE}/config")["rooms"] if r["devices"]]
    page.evaluate("MassimoParts.pages.showView('roomsettings')")
    card = page.locator("#roomsettings [data-card='comfort_temp']")
    card.locator(".section-fold").click()
    entry = card.locator("[data-key^='e|comfort_temp|']").first
    entry.locator("summary").click()
    entry.locator(".sd-number input").fill("19")
    entry.locator(".sd-number .sd-set").click()
    assert wait_until(page, "!!document.querySelector('#roomsettings .house-tray')", 5) and house_choices(page), "a choice is made"
    held, sent = [], []
    pattern = f"**/api/v1/cubes/{CUBE}/config"
    hold(page, pattern, "GET", held, sent)
    try:
        with page.expect_request(lambda r: r.url.endswith(f"/cubes/{CUBE}/config")):
            stream_event(page, "config", {"cube_serial": CUBE})
        assert wait_held(page, held, 10), "a read of the values is on its way"
        stub_me(page, ["read", "configure"], scope={"apartments": []})

        def left():
            got = page.evaluate("""() => ({ cards: document.querySelectorAll('#roomsettings [data-card]').length,
              rooms: document.querySelectorAll('#roomsettings .sd-room').length, text: document.querySelector('main').innerText })""")
            return {"cards": got["cards"], "rooms": got["rooms"], "choices": house_choices(page),
                    "names": [n for n in names if n in got["text"]]}

        nothing = {"cards": 0, "rooms": 0, "choices": [], "names": []}
        ok, got = settled(page, left, lambda g: g == nothing, 15)
        assert ok, f"nothing of the Cube stays: {got}"
        further = sent_requests(page, "GET", "**/api/v1/cubes/**")
        let_go(held)
        frames(page)
        answered(page)
        assert left() == nothing, f"nothing after the late answer: {left()}"
        assert not further, f"no further read of a Cube: {[r.url for r in further]}"
    finally:
        unhold(page, pattern, held)


@pytest.mark.cases("390-en", "1100-de")
def test_home_has_no_title_before_who_is_in_and_never_the_cubes_one_for_a_guest(new_context, guard, watch, case, after_pages):
    """While the read of who is in is held, Home has no title and no empty
    heading that is read out; a guest is then told "Apartments", and the
    title has said nothing else at any time."""
    s = GuestSet(case, after_pages)
    s.stay(0)
    noted = """window.__titles = [];
      new MutationObserver(() => {
        const e = document.getElementById('rooms-title');
        const text = e && !e.closest('.hidden') ? e.textContent.trim() : '';
        if (text && !__titles.includes(text)) __titles.push(text);
      }).observe(document, { subtree: true, childList: true, characterData: true, attributes: true });"""
    page = own_page(new_context, guard, watch, token=guest_session(s.name), init=noted)
    held, sent = [], []
    hold(page, "**/api/v1/me", "GET", held, sent)
    try:
        page.goto(URL)
        assert wait_held(page, held, 15), "who is in is asked for"
        frames(page)
        empty = """[...document.querySelectorAll('h1,h2,h3')].filter((h) => !h.textContent.trim() && h.checkVisibility()).map((h) => h.id)"""
        assert page.evaluate("__titles") == [], "no title before who is in is known"
        assert page.evaluate(empty) == [], "no empty heading"
        let_go(held)
        title = page.locator("#rooms-title")
        assert wait_until(page, "state.me && state.roomsOf && document.getElementById('rooms-title')?.textContent.trim() !== ''", 15)
        assert title.inner_text() == page_text(page, "apartments.title")
        apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
        assert page.evaluate("__titles") == [page_text(page, "apartments.title")], "never another one"
    finally:
        unhold(page, "**/api/v1/me", held)


@pytest.mark.cases("390-en", "1100-de")
@pytest.mark.parametrize("role", ("guest", "resident"))
def test_a_limited_user_is_led_to_no_page_of_a_cube(new_context, guard, watch, case, after_pages, role):
    """☰, the apartment's card's ⋯ and the addresses of Week programmes and of
    a Cube's Room settings give a limited user nothing of a Cube, and ask no
    route of one."""
    if role == "resident":  # one who may set its rooms up
        role = "res-" + own_id()[:12]
        api_call("POST", "api/v1/roles", {"key": role, "capabilities": ["read", "setpoint", "configure"]})
    s = GuestSet(case, after_pages, 1, role=role)
    if role != "guest":
        after_pages(lambda: remove_role(role))  # once its user is gone
    s.stay(0)
    page = s.page(new_context, guard, watch)
    apartment_tile(page, s.rooms[0]["room_uid"]).wait_for()
    open_main_menu(page)
    assert page.locator("#menu-log").is_visible()
    assert not page.locator("#menu-programmes").is_visible() and not page.locator("#menu-roomsettings").is_visible(), "neither page in ☰"
    page.keyboard.press("Escape")
    head = page.locator("#rooms section.cube-card.apt-card .cube-card-head")
    if head.locator("details.dots").count():
        dots_button(head).click()
    card = page.locator("#rooms section.cube-card.apt-card")
    assert card.locator("a[href^='#programmes'], a[href^='#roomsettings']").count() == 0, "no link on the card"
    said = card.inner_text()
    assert page_text(page, "programmes.title") not in said and page_text(page, "roomsettings.title") not in said, said
    page.keyboard.press("Escape")
    for address in ("#programmes", f"#roomsettings?cube={CUBE}"):
        page.evaluate("(a) => { location.hash = a; }", address)
        answered(page)
        view = address[1:].split("?")[0]
        assert page.evaluate("MassimoParts.pages.shown()") != view, f"{address} is not opened"
        assert page.locator(f"#{view} [data-card], #{view} .week-cube").count() == 0, f"{address}: nothing drawn"
    assert not cube_calls(page), f"no route of a Cube: {cube_calls(page)}"


def test_a_page_that_does_not_know_who_is_in_asks_for_nothing_of_a_cube(new_context, guard, watch, case, after_pages):
    """Another user's Cube stays stored in the browser (massimo.serial). A
    guest's page whose first read of who is in fails does not take it: the
    log, Cube settings, Room settings, System info and Maintenance shown
    meanwhile ask for no route of a Cube, and the page holds no Cube."""
    s = GuestSet(case, after_pages, 1)
    s.stay(0)
    page = s.page(new_context, guard, watch)
    assert wait_until(page, f"state.apt && state.apt.uid === {s.uid(0)!r}", 15), "the guest is in its apartment"
    page.evaluate(f"localStorage.setItem('massimo.serial', {CUBE!r})")
    watch.expected.append(("/api/v1/me", 503))
    safe_route(page, "**/api/v1/me", lambda route: route.fulfill(status=503, content_type=JSON, body='{"error": "unavailable"}'))
    mark = len(page.requests)
    page.evaluate("history.replaceState(null, '', location.pathname + '#log')")
    page.reload()
    assert wait_until(page, "!document.body.classList.contains('loading') && state.me === null", 15), "the page does not know who is in"
    for address in ("#log", "#cube", "#roomsettings", "#info", "#maintenance"):
        page.evaluate("(a) => { history.pushState(null, '', location.pathname + a); MassimoParts.pages.showAddress(); }", address)
        frames(page)
    asked = [u for _, u in page.requests[mark:] if re.search(r"/api/v1/(cubes|system|backups/unserved)\b", urlsplit(u).path)]
    assert not asked, f"nothing of a Cube is asked for: {asked}"
    assert page.evaluate("state.serial") is None, "no Cube is held"
    page.unroute("**/api/v1/me")
