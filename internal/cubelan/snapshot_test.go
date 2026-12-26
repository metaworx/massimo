// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubelan

import (
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A snapshot built from a greeting's lines holds what a connection
// holds, and gives the same lines back.
func TestSnapshotOf(t *testing.T) {
	t.Parallel()
	greeting := cubewatch.Greeting(t)
	s, err := SnapshotOf(greeting, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if h := s.Hello(); h == nil || h.Serial == "" {
		t.Fatalf("hello %+v", h)
	}
	if md := s.Metadata(); md == nil || len(md.Rooms) == 0 || len(s.Devices()) != len(md.Devices) {
		t.Fatalf("metadata %+v, devices %v", md, s.Devices())
	}
	for _, rf := range s.Devices() {
		if s.Config(rf) == nil {
			t.Fatalf("no configuration of %s", rf)
		}
		if _, ok := s.State(rf); !ok {
			t.Fatalf("no state of %s", rf)
		}
	}
	again, err := SnapshotOf(s.Lines(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	a, b := s.Lines(), again.Lines()
	if len(a) != len(b) {
		t.Fatalf("%d lines, again %d", len(a), len(b))
	}
	for i := range a {
		if a[i].String() != b[i].String() {
			t.Fatalf("line %d: %s, again %s", i, a[i], b[i])
		}
	}
}

// Each state event carries the entry that raised it: the one before, nil
// for a device's first, the entry itself and when it changed (AP
// ServerLeftovers v1.1, Block 4).
func TestStateEventCarriesItsEntry(t *testing.T) {
	t.Parallel()
	const rf cube.RFAddress = 0x0a010d
	s := newSnapshot()
	t0 := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	// stateOf is rf's state event among those of m, applied at at.
	stateOf := func(m cube.Message, at time.Time) *StateEntry {
		t.Helper()
		evs, err := s.apply(m, at)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range evs {
			if e.Kind == EventState && e.Device == rf {
				return e.Entry
			}
		}
		return nil
	}
	var first *StateEntry
	for _, m := range cubewatch.Greeting(t) {
		if e := stateOf(m, t0); e != nil {
			first = e
		}
	}
	if first == nil || first.Was != nil || !first.At.Equal(t0) {
		t.Fatalf("the first entry %+v", first)
	}
	t1, t2 := t0.Add(time.Hour), t0.Add(2*time.Hour)
	one := stateOf(entry(21, 30, 205), t1)
	two := stateOf(entry(22, 40, 205), t2)
	if one == nil || two == nil {
		t.Fatalf("no event: %v, %v", one, two)
	}
	for _, c := range []struct {
		what     string
		e, was   *StateEntry
		setpoint float64
		at       time.Time
	}{{"the first report", one, first, 21, t1}, {"the second", two, one, 22, t2}} {
		if c.e.Was == nil || !slices.Equal(c.e.Was.Raw, c.was.Is.Raw) || !c.e.At.Equal(c.at) || c.e.Is.Setpoint == nil || *c.e.Is.Setpoint != c.setpoint {
			t.Fatalf("%s: %+v", c.what, c.e)
		}
	}
}
