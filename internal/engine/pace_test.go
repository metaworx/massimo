// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package engine

import (
	"context"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

func setpoint(t *testing.T) cube.Message {
	t.Helper()
	m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0108, RoomID: 3, Room: true}, 18, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// A burst of radio lines goes at once, the line past it is held, and a
// LAN client's line is not.
func TestQueueHoldsRadioLinesPastTheBurst(t *testing.T) {
	srv, q, cancel := setup(t, Options{RadioBurst: 3, RadioEvery: time.Hour})
	lines := cubewatch.Lines(srv)
	m := setpoint(t)
	ctx := context.Background()
	for i := range 3 {
		if res := q.Enqueue(Command{Lines: []cube.Message{m}}).Wait(ctx); res.Err != nil {
			t.Fatalf("command %d: %v", i+1, res.Err)
		}
	}
	// A client's line is counted and goes at once.
	if res := q.Enqueue(Command{Passthrough: true, Lines: []cube.Message{m}}).Wait(ctx); res.Err != nil {
		t.Fatal(res.Err)
	}
	mark := lines.Mark()
	held := q.Enqueue(Command{Lines: []cube.Message{m}})
	select {
	case res := <-held.Done():
		t.Fatalf("the line past the burst was not held: %+v", res)
	// Built by hand, not through Never: no end exists, a line held for an
	// hour is followed by nothing.
	case <-time.After(200 * time.Millisecond):
	}
	if got := lines.Since(mark, cubewatch.Type('s')); len(got) != 0 {
		t.Fatalf("sent %v", got)
	}
	cancel()
	if res := held.Wait(ctx); res.Err == nil {
		t.Fatal("the held line was not ended with the queue")
	}
}

// Past the burst the radio lines go one each RadioEvery.
func TestQueueSpacesRadioLines(t *testing.T) {
	_, q, _ := setup(t, Options{RadioBurst: 1, RadioEvery: 100 * time.Millisecond})
	m := setpoint(t)
	start := time.Now()
	res := q.Enqueue(Command{Lines: []cube.Message{m, m, m}}).Wait(context.Background())
	// Built by hand, not through Scale: a lower bound against the
	// RadioEvery of the two lines past the burst.
	if res.Err != nil || time.Since(start) < 200*time.Millisecond {
		t.Fatalf("three lines in %s: %v", time.Since(start), res.Err)
	}
}
