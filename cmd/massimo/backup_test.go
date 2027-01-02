// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A restore straight to the Cube says that a change made minutes ago may
// be missed, before "nothing to do" as before the steps (through the
// server it does not: TestRestoreThroughServe).
func TestRestorePlanSaysWhatItMayMiss(t *testing.T) {
	t.Parallel()
	_, addr := cubewatch.Start(t)
	c, err := connectCube(t.Context(), addr)
	if err != nil {
		t.Fatal(err)
	}
	f, err := backup.Take(c.Snapshot(), nil, "test", time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	printed := func() string {
		t.Helper()
		p, err := backup.NewPlan(f, backup.Current{Snapshot: c.Snapshot()}, backup.PlanOptions{SkipClock: true})
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		printRestorePlan(&out, f, c.Snapshot().Hello(), p)
		return out.String()
	}
	check := func(out, then string) {
		t.Helper()
		note, end := strings.Index(out, "note: "+lateChangeNote), strings.Index(out, then)
		if note < 0 || end < note {
			t.Errorf("want the note, then %q:\n%s", then, out)
		}
	}
	check(printed(), "nothing to do")

	f.Rooms[0].Name += " 2"
	check(printed(), " 1. ")
}
