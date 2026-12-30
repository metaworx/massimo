// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Whether a unit's source is connected (HeatSource.D40-A): the units'
// answers and events say it, and a command to a unit whose source is away
// for longer than the grace is refused.

import (
	"testing"
	"time"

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
// end of the source's last stream; the refusal is a row of the audit and no
// alert.
func TestUnitCommandSourceAway(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	c.clock.Add(unitSourceGrace)
	c.setUnit(t, "eco", "true") // not longer than the grace
	c.clock.Add(time.Nanosecond)
	c.refusedAway(t, "never connected")
	if n := c.alerts(t); n != 0 {
		t.Errorf("%d alerts for a refusal", n)
	}

	_, cut := openSource(t, c)
	c.clock.Add(time.Hour)
	c.setUnit(t, "eco", "true")
	c.disconnect(t, cut)
	c.clock.Add(unitSourceGrace)
	c.setUnit(t, "eco", "true")
	c.clock.Add(time.Nanosecond)
	c.refusedAway(t, "after the last stream")

	// unavailable is said first
	writtenUnit(t, c.r, "PATCH", unitPath+"/state", c.key, `{"available":false}`)
	resp, text := c.post(t, "/set", c.owner, `{"field":"eco","value":true}`, nil)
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
