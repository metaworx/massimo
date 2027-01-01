# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""The kit's source of heating units (helpers.FakeUnitSource, the fixture
unit_source; AP HeatSource v1.3, Block 6), proven through the API alone,
without a page: its units are listed and connected, a command reaches it
and ends as it confirms it or stays pending, a value it takes back is
gone, once its stream is dropped its units are not connected and, 15 s
later, refuse commands until it is back, a silent source keeps its
stream, and one the server shuts out is back by connect()."""
import json
import urllib.error

import pytest

from conftest import api_call
from helpers import UNIT_VALUES, scaled, settled


def _set(unit, field, value):
    return api_call("POST", f"api/v1/units/{unit}/set", {"field": field, "value": value})


def _command(command):
    return api_call("GET", f"api/v1/commands/{command['command']}")


def _set_answer(unit, field, value):
    """What a set is answered: "accepted", or the code of its refusal."""
    try:
        _set(unit, field, value)
    except urllib.error.HTTPError as e:
        return json.loads(e.read())["code"]
    return "accepted"


def test_the_source_puts_units_and_answers_commands(unit_source):
    unit = unit_source.put("boiler")
    got = api_call("GET", f"api/v1/units/{unit}")
    assert got["connected"] is True and got["available"] is True, f"connected and available: {got}"
    assert got["values"] == UNIT_VALUES, f"with the values put: {got['values']}"
    assert unit in [u["id"] for u in api_call("GET", "api/v1/units")], "and listed"
    assert unit_source.source_keys() == ["boiler"], "under the source's key"

    unit_source.patch("boiler", {"outside": None, "target": 50})
    values = api_call("GET", f"api/v1/units/{unit}")["values"]
    assert "outside" not in values and values["target"] == 50, f"a null takes a value back: {values}"

    sent = _set(unit, "mode", "Heating")
    command = unit_source.command()
    assert (command["command"], command["unit"], command["source_key"], command["item"], command["value"]) == \
        (sent["id"], unit, "boiler", "field:mode", "Heating"), f"the set reaches the source: {command}"
    assert unit_source.confirm(command) == "acknowledged", "confirmed"
    assert _command(command)["state"] == "acknowledged", "and read so"

    sent = api_call("POST", f"api/v1/units/{unit}/actions/boost", {"params": {"temperature": 55}})
    command = unit_source.command()
    assert (command["command"], command["item"], command["params"]) == (sent["id"], "action:boost", {"temperature": 55}), \
        f"the action reaches the source: {command}"
    assert unit_source.confirm(command, ok=False, error="too cold outside") == "failed", "refused"
    got = _command(command)
    assert got["result"]["code"] == "unit_refused" and got["result"]["error"] == "too cold outside", f"with the source's text: {got}"

    sent = _set(unit, "eco", True)
    command = unit_source.command()
    assert command["command"] == sent["id"] and _command(command)["state"] == "sent", "not confirmed, it waits"

    unit_source.delete("boiler")
    assert unit not in [u["id"] for u in api_call("GET", "api/v1/units")], "a removed unit is in no list"
    assert _command(command)["state"] == "dropped", "and its waiting command ends"


# One case: it waits for the server's 15 s of grace, which no scale and no
# page changes.
@pytest.mark.cases("1100-en")
def test_a_dropped_source_is_not_connected_and_refused_after_the_grace(unit_source):
    unit = unit_source.put()

    def connected():
        return api_call("GET", f"api/v1/units/{unit}")["connected"]

    unit_source.drop()
    held, last = settled(None, connected, lambda c: c is False)
    assert held, f"dropped, the unit is not connected: {last}"
    assert _set_answer(unit, "mode", "Heating") == "accepted", "within the grace a command is taken"
    # a second apart, since each set the server still takes is a command that waits
    held, last = settled(None, lambda: _set_answer(unit, "mode", "Standby"), lambda a: a == "unit_not_connected", 30, every=1)
    assert held, f"after 15 s a command is refused: {last}"

    unit_source.connect()
    assert connected() is True, "back, the unit is connected"
    command = unit_source.command()
    assert (command["unit"], command["value"]) == (unit, "Heating"), f"the command taken meanwhile reaches it: {command}"
    assert unit_source.confirm(command) == "acknowledged", "and is confirmed"


# One case each: neither looks at a page.
@pytest.mark.cases("1100-en")
def test_a_silent_source_keeps_its_stream_and_beats_again(unit_source):
    unit = unit_source.put()
    stream, beat = unit_source.response, unit_source.beat

    unit_source.silence()
    assert unit_source.beat is None and not beat.is_alive(), "no sign of life any more"
    # the 90 s until the server says otherwise are waited for nowhere
    assert api_call("GET", f"api/v1/units/{unit}")["connected"] is True, "silent, the unit is still connected"

    unit_source.connect()
    assert unit_source.response is stream and unit_source.beat.is_alive(), "the signs of life again, on the same stream"


@pytest.mark.cases("1100-en")
def test_a_source_the_server_shuts_out_is_brought_back(unit_source):
    unit = unit_source.put("pump")
    uuid = next(i["uuid"] for i in api_call("GET", "api/v1/integrations")
                if i["name"] == "Fake heat source" and i["state"] == "active")

    def integration(state, caps):
        api_call("PUT", f"api/v1/integrations/{uuid}", {"state": state, "max_caps": caps})

    def shut_out_and_back():
        """Disables the integration until the server has ended the stream,
        enables it again and connects; returns what the source met."""
        ended = unit_source.reader
        try:
            # a changed maximum has the server look at its streams at once,
            # not at their next keep-alive
            integration("disabled", ["read", "preferences"])
            ended.join(scaled(10))
            assert not ended.is_alive(), "the server ends a disabled integration's stream"
        finally:
            integration("active", ["read"])
        unit_source.connect()
        assert unit_source.reader is not ended and unit_source.reader.is_alive(), "a stream anew"
        return list(unit_source.problems)

    met = shut_out_and_back()
    assert met == ["the server ended the units' stream"], f"an end not said beforehand is a problem: {met}"
    unit_source.problems.clear()  # the test's own doing

    unit_source.expect_refusal()
    met = shut_out_and_back()
    assert met == [], f"said beforehand, it is none: {met}"

    unit_source.patch("pump", available=True)
    _set(unit, "mode", "Heating")
    command = unit_source.command()
    assert (command["unit"], command["value"]) == (unit, "Heating"), f"the new stream brings the commands: {command}"
    assert unit_source.confirm(command) == "acknowledged", "confirmed"
