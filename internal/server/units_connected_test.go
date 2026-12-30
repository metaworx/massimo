// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Whether a unit's source is connected (HeatSource.D40-A): the units'
// answers and events say it, and a command to a unit whose source is away
// for longer than the grace is refused.

import (
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// openSource opens the source's own units stream and returns it with what
// cuts it off.
func openSource(t *testing.T, c cmdRig) (eventStream, func()) {
	t.Helper()
	resp, _ := testkit.Request(t, c.r.ts.URL, "GET", unitStreamPath, c.key, "",
		testkit.WithoutContentType(), testkit.OpenBody())
	if resp.StatusCode != 200 {
		resp.Body.Close()
		t.Fatalf("stream: %d", resp.StatusCode)
	}
	return testkit.StreamWatch(t, resp.Body), func() { resp.Body.Close() }
}

// connected is what the owner's read says of the unit's source.
func (c cmdRig) connected(t *testing.T) bool {
	t.Helper()
	got := unitsOf(t, c.r, c.owner, nil)
	if len(got) != 1 {
		t.Fatalf("the units: %+v", got)
	}
	return got[0].Connected
}

// disconnect cuts a source's stream and waits until the server has seen it.
func (c cmdRig) disconnect(t *testing.T, cut func()) {
	t.Helper()
	cut()
	testkit.Eventually(t, "the source's stream gone", func() bool { return !c.connected(t) })
}

// sourceStreams is how many streams of the source the server holds.
func (c cmdRig) sourceStreams() int {
	d := &c.r.s.unitCmds
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.streams[c.i.ID])
}

// refusedAway fails unless a set is refused because the source is away.
func (c cmdRig) refusedAway(t *testing.T, when string) {
	t.Helper()
	resp, text := c.post(t, "/set", c.owner, `{"field":"eco","value":true}`, nil)
	if resp.StatusCode != 409 || answerCode(text) != "unit_not_connected" {
		t.Errorf("%s: %d %s", when, resp.StatusCode, text)
	}
}

// A unit reads as connected while a stream of its source's own key is open,
// and a reader's stream is told when that changes; the source is told
// nothing of its units.
func TestUnitConnected(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	if c.connected(t) {
		t.Error("connected without a stream")
	}
	w := openUnits(t, c.r, "", c.owner, nil)
	_, data, from := unitEventOf(t, w, 0, unitEvent, c.unit)
	if data["connected"] != false {
		t.Errorf("at the start: %v", data["connected"])
	}
	// neither a call for a user nor another integration's key is the source
	openUnits(t, c.r, "", c.key, as(haAnna, LevelControl))
	if c.connected(t) {
		t.Error("connected by a call for a user")
	}

	source, cut := openSource(t, c)
	_, data, from = unitEventOf(t, w, from, unitStateEvent, c.unit)
	if data["connected"] != true || data["available"] != true || !c.connected(t) {
		t.Errorf("with the source: %v", data)
	}
	_, second := openSource(t, c)
	second()
	testkit.Eventually(t, "the second stream gone", func() bool { return c.sourceStreams() < 2 })
	if !c.connected(t) {
		t.Error("not connected with one of two streams cut")
	}

	c.disconnect(t, cut)
	_, data, _ = unitEventOf(t, w, from, unitStateEvent, c.unit)
	if data["connected"] != false || data["available"] != true {
		t.Errorf("without the source: %v", data)
	}
	noUnitEvents(t, source, 0, "the source", c.unit)
}

// A command is refused at once where the source has had no stream for
// longer than the grace, which counts from the server's start and from the
// end of the source's last stream; the refusal is a row of the audit, no
// line of the unit's log and no alert. A caller who may not see or control
// the unit is told that and not that the source is away, and the key of a
// command accepted before replays its answer.
func TestUnitCommandSourceAway(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	const body = `{"field":"eco","value":true}`
	withKey := func(key string) map[string]string { return map[string]string{"Idempotency-Key": key} }
	c.clock.Add(unitSourceGrace)
	resp, text := c.post(t, "/set", c.owner, body, withKey("before")) // not longer than the grace
	before := accepted(t, resp, text)
	c.clock.Add(time.Nanosecond)
	lines := len(unitLines(t, c.r, unitReader{who: "the owner", key: c.owner}, ""))
	c.refusedAway(t, "never connected")
	rows := auditRows(t, c.r.ts, c.owner, "")
	if len(rows) == 0 || rows[0].Action != unitSetAction || detailOf(t, rows[0])["error"] != "unit_not_connected" {
		t.Errorf("the refusal's row, of %d: %+v", len(rows), rows[:min(1, len(rows))])
	}
	if got := len(unitLines(t, c.r, unitReader{who: "the owner", key: c.owner}, "")); got != lines {
		t.Errorf("%d lines of the unit's log for a refusal", got-lines)
	}
	if n := c.alerts(t); n != 0 {
		t.Errorf("%d alerts for a refusal", n)
	}

	_, other := registerHAAt(t, c.r.st, strings.Repeat("9", 32), integrationCeiling)
	viewer := userToken(t, c.r.st, "vera", store.RoleViewer)
	for _, x := range []struct {
		who, key, code string
		status         int
	}{
		{"who does not see the unit", other, "unit_unknown", 404},
		{"who may not control it", viewer, "capability_required", 403},
	} {
		if resp, text := c.post(t, "/set", x.key, body, nil); resp.StatusCode != x.status || answerCode(text) != x.code {
			t.Errorf("%s: %d %s", x.who, resp.StatusCode, text)
		}
	}
	resp, text = c.post(t, "/set", c.owner, body, withKey("before"))
	if accepted(t, resp, text) != before {
		t.Errorf("the replay of an accepted command: %s", text)
	}
	// a refusal replays too, also once the source is back
	for range 2 {
		resp, text = c.post(t, "/set", c.owner, body, withKey("refused"))
		if resp.StatusCode != 409 || answerCode(text) != "unit_not_connected" {
			t.Errorf("a refusal's key: %d %s", resp.StatusCode, text)
		}
		c.sourceJustLeft()
	}
	resp, text = c.post(t, "/set", c.owner, body, withKey("after"))
	accepted(t, resp, text)
	c.clock.Add(unitSourceGrace + time.Nanosecond)

	_, cut := openSource(t, c)
	c.clock.Add(time.Hour)
	c.heartbeat(t)
	c.setUnit(t, "eco", "true")
	c.disconnect(t, cut)
	c.clock.Add(unitSourceGrace)
	c.setUnit(t, "eco", "true")
	c.clock.Add(time.Nanosecond)
	c.refusedAway(t, "after the last stream")

	// unavailable is said first
	writtenUnit(t, c.r, "PATCH", unitPath+"/state", c.key, `{"available":false}`)
	resp, text = c.post(t, "/set", c.owner, body, nil)
	if resp.StatusCode != 409 || answerCode(text) != "unit_unavailable" {
		t.Errorf("unavailable and away: %d %s", resp.StatusCode, text)
	}
}

// After a start no source is connected, and the grace counts from it.
func TestUnitSourceAwayAfterARestart(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	_, cut := openSource(t, c)
	c.clock.Add(time.Hour)
	cut()
	c.r.stop()
	o := Options{Store: c.r.st, Token: "secret"}
	o.clock = kitClock{c.clock}
	c.r = startServer(t, withOptions(o), quiet())
	if c.connected(t) {
		t.Error("connected after a restart")
	}
	c.clock.Add(unitSourceGrace)
	c.setUnit(t, "eco", "true")
	c.clock.Add(time.Nanosecond)
	c.refusedAway(t, "after a restart")
}

// heartbeat is a request of the source that changes nothing: an empty state
// patch.
func (c cmdRig) heartbeat(t *testing.T) {
	t.Helper()
	writtenUnit(t, c.r, "PATCH", unitPath+"/state", c.key, `{}`)
}

// toldConnected waits for the next unit_state of the unit after from and
// fails unless it says connected as want.
func (c cmdRig) toldConnected(t *testing.T, w eventStream, from testkit.Cursor, want bool) testkit.Cursor {
	t.Helper()
	_, data, next := unitEventOf(t, w, from, unitStateEvent, c.unit)
	if data["connected"] != want {
		t.Errorf("the event: connected %v, want %v", data["connected"], want)
	}
	return next
}

// signRig is a cmdRig with the source's stream open and a reader's, the
// reader told that the unit is connected; cut ends the source's stream.
func signRig(t *testing.T) (c cmdRig, reader eventStream, from testkit.Cursor, cut func()) {
	t.Helper()
	c = startCmdRig(t)
	reader = openUnits(t, c.r, "", c.owner, nil)
	_, _, from = unitEventOf(t, reader, 0, unitEvent, c.unit)
	_, cut = openSource(t, c)
	return c, reader, c.toldConnected(t, reader, from, true), cut
}

// A source that makes no request for 90 s reads as not connected while its
// stream is open (HeatSource.D42-B), and its next request says it is there
// again; a reader is told both, and a caller without sight neither.
func TestUnitSignOfLife(t *testing.T) {
	t.Parallel()
	c, reader, from, _ := signRig(t)
	made := userToken(t, c.r.st, "made", store.RoleOwner)
	asAnIntegrations(t, c.r.st, "made", c.i)
	_, otherKey := registerHAAt(t, c.r.st, strings.Repeat("9", 32), integrationCeiling)
	blind := openUnits(t, c.r, "", otherKey, nil)

	c.clock.Add(unitSignOfLife - time.Nanosecond)
	if !c.connected(t) {
		t.Error("not connected before the time is up")
	}
	// neither a call for a user, nor a key of a user the integration made,
	// nor a reader's request is the source's
	unitsOf(t, c.r, c.key, as(haAnna, LevelAdmin))
	unitsOf(t, c.r, made, nil)
	unitsOf(t, c.r, c.owner, nil)
	c.clock.Add(time.Nanosecond)
	if c.connected(t) {
		t.Error("connected without a sign of life")
	}
	from = c.toldConnected(t, reader, from, false)
	unitsOf(t, c.r, made, nil)
	if c.connected(t) {
		t.Error("connected by a key of a user it made")
	}

	// any request of the source's own key counts
	if resp, text := callWith(t, c.r.ts, "GET", "/api/v1/unit-source-keys", c.key, "", nil); resp.StatusCode != 200 {
		t.Fatalf("the keys: %d %s", resp.StatusCode, text)
	}
	if !c.connected(t) {
		t.Error("not connected after a request")
	}
	from = c.toldConnected(t, reader, from, true)

	// an empty patch within the time keeps it so, past the first 90 s
	for range 3 {
		c.clock.Add(60 * time.Second)
		c.heartbeat(t)
		if !c.connected(t) {
			t.Fatal("not connected with a sign of life each minute")
		}
	}
	reader.HasNot(t, from, "a change of connected", func(e testkit.Event) bool { return e.Kind == unitStateEvent })
	c.clock.Add(unitSignOfLife)
	c.toldConnected(t, reader, from, false)
	noUnitEvents(t, blind, 0, "another integration", c.unit)
}

// A command is refused once the source has made no request for 90 s and
// then the grace.
func TestUnitCommandWithoutASignOfLife(t *testing.T) {
	t.Parallel()
	c, _, _, _ := signRig(t)
	c.clock.Add(unitSignOfLife + unitSourceGrace)
	c.setUnit(t, "eco", "true")
	c.clock.Add(time.Nanosecond)
	c.refusedAway(t, "without a sign of life")
	c.heartbeat(t)
	c.setUnit(t, "eco", "true")
}

// A stream that ends after its source's sign of life ran out gives no new
// grace: the source is away since the time was up.
func TestUnitCommandAfterALapsedStreamEnds(t *testing.T) {
	t.Parallel()
	c, _, _, cut := signRig(t)
	c.clock.Add(unitSignOfLife + unitSourceGrace + time.Nanosecond)
	c.refusedAway(t, "with the stream open")
	cut()
	// not disconnect, which the lapse satisfies already
	testkit.Eventually(t, "the source's stream gone", func() bool { return c.sourceStreams() == 0 })
	c.refusedAway(t, "after its stream ended")
}
