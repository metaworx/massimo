# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The event stream opens with tickets, never with the token, and after
a refused stream (a used ticket, which the server answers with 401) the
page opens it again with a new ticket; a ticket asked for one Cube opens
no other Cube's stream."""
import json

import pytest
from playwright.sync_api import Error

from conftest import api_call
from helpers import USED, released, safe_route, unhold, wait_held, wait_until

SERIAL = "KEQ0000100"
# A second Cube the test adds to the server, which never connects.
SECOND = "KEQ0000800"


@pytest.mark.used_ticket
def test_new_ticket_after_a_401(page, watch):
    wait_held(page, watch.streams)  # the first stream request follows the ticket's
    streams, refused = watch.streams, watch.refused
    assert len(refused) == 1 and streams and streams[0].endswith("ticket=" + USED), "the first stream request had the used ticket"
    assert wait_until(page, "state.eventsOpen", 10), "event stream open again after a 401"
    assert len(streams) >= 2, "a new stream request after the 401"
    assert all("ticket=" in u and "token=" not in u for u in streams), "stream opened with tickets only"
    tickets = [u.split("ticket=", 1)[1] for u in streams if "ticket=" in u]
    assert len(set(tickets)) == len(tickets), "a new ticket for every stream request"


def test_stream_handlers_catch_their_reloads(page, watch):
    """The events that make the page load again (hello, metadata,
    device_forgotten, connected, disconnected) leave no rejected promise
    uncaught when the load fails, as when the server is briefly gone; the
    test makes the loads fail and puts them back."""
    page.evaluate("""() => {
      window.realLoads = { loadCubes, loadRooms, refresh };
      const fail = () => Promise.reject(new Error("a reload that failed"));
      window.loadCubes = fail;
      window.loadRooms = fail;
      window.refresh = fail;
      for (const kind of ["hello", "metadata", "device_forgotten", "connected", "disconnected"]) {
        state.events.dispatchEvent(new MessageEvent(kind, { data: JSON.stringify({ kind, time: new Date().toISOString() }) }));
      }
    }""")
    page.wait_for_timeout(500)
    page.evaluate("() => Object.assign(window, window.realLoads)")
    uncaught = [p for p in watch.problems if "a reload that failed" in p]
    watch.problems[:] = [p for p in watch.problems if p not in uncaught]
    assert not uncaught, f"the reloads' failures are caught: {uncaught}"


def let_go(page, route):
    """Lets a held request of a ticket go to the server, answers it with
    the server's answer, waited for until the page has taken it
    (released), and returns its ticket: fetched first, since the test
    needs the ticket the page got."""
    answer = route.fetch()
    released(page, route, response=answer)
    return answer.json()["ticket"]


def test_a_ticket_across_a_cube_switch(page, watch, after_pages):
    """The stream's ticket asked for one Cube and answered once another is
    shown: the page drops it, opens no stream with it, and asks for the
    shown Cube's, whose stream it opens with its own (AP SteadyTests v1.2,
    Block 20). The switch closes the streams first (selectCube, AP
    Apartments v1.4, Block 7c), so the connect that asked the first ticket
    is dropped at once; its ticket is held across the switch, and the
    second Cube's rooms after it, so that the switch's own reconnect, which
    waits for them (selectCube), comes last. Fails on a page that opened
    the shown Cube's stream with the other Cube's ticket, a 401 in the
    console."""
    tickets, rooms = [], []

    def ticket(route):
        if route.request.method == "POST":
            tickets.append(route)
        else:
            route.fallback()

    added = held = False
    try:
        api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
        added = True
        page.evaluate("loadCubes()")
        assert wait_until(page, "state.cubes.some((c) => c.serial === %s)" % json.dumps(SECOND), 5), "the second Cube listed"
        routed = safe_route(page, "**/events/ticket", ticket)
        rooms_routed = safe_route(page, "**/api/v1/cubes/%s/rooms?devices=all" % SECOND, rooms.append)
        held = True
        page.evaluate("() => { connectEvents(); }")
        assert wait_held(page, tickets), "the shown Cube's ticket asked for, held"
        assert SERIAL in tickets[0].request.url, f"for the shown Cube: {tickets[0].request.url}"
        page.evaluate("(s) => { selectCube(s); }", SECOND)
        assert wait_held(page, rooms), "the second Cube shown, its rooms asked for and held"
        since = len(watch.streams)
        let_go(page, tickets[0])  # the first Cube's ticket arrives after the switch: no stream opens with it
        for route in rooms:
            route.fallback()  # the switch's reads go on, and its reconnect asks the ticket of the Cube shown
        assert wait_held(page, tickets, n=2), f"a ticket asked for again, the streams opened: {watch.streams[since:]}"
        assert SECOND in tickets[1].request.url, f"for the Cube shown: {tickets[1].request.url}"
        own = let_go(page, tickets[1])
        assert wait_until(page, "state.eventsOpen", 5), "the stream open"
        opened = watch.streams[since:]
        assert opened and all(f"/cubes/{SECOND}/events?" in u and "ticket=" + own in u for u in opened), \
            f"the shown Cube's stream opened with its own ticket alone: {opened}"
    finally:
        if held:
            unhold(page, "**/events/ticket", tickets, routed)
            page.unroute("**/api/v1/cubes/%s/rooms?devices=all" % SECOND, rooms_routed)
            for route in rooms:
                try:
                    route.fallback()  # a read, to the server, where the test has not let it go
                except Error:
                    pass  # answered already
        page.evaluate("(s) => { if (state.serial !== s) selectCube(s); }", SERIAL)
        wait_until(page, "state.serial === %s && state.eventsOpen" % json.dumps(SERIAL), 10)  # the first Cube's stream again
        if added:
            after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + SECOND))


def test_a_ticket_for_a_cube_gone_from_the_list(page, watch, after_pages):
    """The stream's ticket asked for a Cube that the Cubes' list then no
    longer has, so that the page shows another without a switch (loadCubes
    moves state.serial): the ticket is dropped when it comes and the
    Cube shown now's is asked for, whose stream opens with its own
    ticket alone."""
    tickets = []

    def ticket(route):
        if route.request.method == "POST":
            tickets.append(route)
        else:
            route.fallback()

    def without_first(route):
        body = [c for c in route.fetch().json() if c["serial"] != SERIAL]
        route.fulfill(status=200, content_type="application/json", body=json.dumps(body))

    added = held = False
    listed = None
    try:
        api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
        added = True
        page.evaluate("loadCubes()")
        assert wait_until(page, "state.cubes.some((c) => c.serial === %s)" % json.dumps(SECOND), 5), "the second Cube listed"
        routed = safe_route(page, "**/events/ticket", ticket)
        held = True
        page.evaluate("() => { connectEvents(); }")
        assert wait_held(page, tickets), "the shown Cube's ticket asked for, held"
        assert SERIAL in tickets[0].request.url, f"for the shown Cube: {tickets[0].request.url}"
        since = len(watch.streams)
        listed = safe_route(page, "**/api/v1/cubes", without_first)
        page.evaluate("() => { loadCubes(); }")
        assert wait_until(page, "state.serial === %s" % json.dumps(SECOND), 5), "the page shows the other Cube now"
        let_go(page, tickets[0])
        assert wait_held(page, tickets, n=2), f"a ticket asked for again, the streams opened: {watch.streams[since:]}"
        assert SECOND in tickets[1].request.url, f"for the Cube shown: {tickets[1].request.url}"
        own = let_go(page, tickets[1])
        assert wait_until(page, "state.eventsOpen", 5), "the stream open"
        opened = watch.streams[since:]
        assert opened and all(f"/cubes/{SECOND}/events?" in u and "ticket=" + own in u for u in opened), \
            f"the shown Cube's stream opened with its own ticket alone: {opened}"
    finally:
        if held:
            if listed is not None:
                page.unroute("**/api/v1/cubes", listed)
            unhold(page, "**/events/ticket", tickets, routed)
        page.evaluate("() => { loadCubes(); }")
        page.evaluate("(s) => { if (state.serial !== s) selectCube(s); }", SERIAL)
        wait_until(page, "state.serial === %s && state.eventsOpen" % json.dumps(SERIAL), 10)
        if added:
            after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + SECOND))
