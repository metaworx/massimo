# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The event stream opens with tickets, never with the token, and after
a refused stream (a used ticket, which the server answers with 401) the
page opens it again with a new ticket; one stream brings every Cube's
events."""
import json

import pytest
from playwright.sync_api import Error

from conftest import api_call
from helpers import answered, USED, wait_held, wait_until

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


def test_one_stream_across_a_cube_switch(page, watch, after_pages):
    """One stream brings every Cube's events: another Cube seen
    asks for no ticket and opens no stream (AP HomePage v1.1, Block 6a)."""
    added = False
    try:
        api_call("POST", "api/v1/cubes", {"serial": SECOND, "address": "127.0.0.1:9", "name": "Second"})
        added = True
        page.evaluate("loadCubes()")
        # the stream ends as a Cube is added, and the next one follows it
        assert wait_until(page, "state.eventsOpen && cubeFresh(%s)" % json.dumps(SECOND), 15), "the second Cube's rooms read and followed"
        since = len(watch.streams)
        for serial in (SECOND, SERIAL):
            page.evaluate("(s) => { seeCube(s); }", serial)
            assert wait_until(page, "state.roomsOf === %s && state.eventsOpen" % json.dumps(serial), 10), "the Cube shown"
        answered(page)  # a ticket asked for by the look would be out by now
        assert watch.streams[since:] == [], f"no other stream: {watch.streams[since:]}"
        assert "api/v1/events?" in page.evaluate("state.events.url"), "the stream of every Cube"
    finally:
        page.evaluate("(s) => { if (state.serial !== s) seeCube(s); }", SERIAL)
        wait_until(page, "state.roomsOf === %s" % json.dumps(SERIAL), 10)
        if added:
            after_pages(lambda: api_call("DELETE", "api/v1/cubes/" + SECOND))
