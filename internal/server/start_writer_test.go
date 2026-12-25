// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's writer at the start: what was queued before Run is written
// before Run starts a Cube (docs/testing.md, "The start").

import (
	"context"
	"log/slog"
	"net"
	"net/http/httptest"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// An event handed to the store with AddEvent before Run, which only queues
// it, is in the store by the time the server dials its Cube, as a watch
// that reads the store without a flush needs it, and the log of the API
// holds it. The Cube's port is held and the test sends no greeting, so
// that nothing but Run itself writes the event before the first dial: the
// writer keeps a queued event a second (store.flushAfter) before it writes
// it, and a read of the log flushes it, which only a greeting makes.
func TestRunWritesWhatWasQueuedBeforeIt(t *testing.T) {
	t.Parallel()
	held, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	st := storekit.Open(t, "")
	var cubeID int64
	cfg := storedCube(t, st, CubeConfig{Serial: "KEQ0000100", Addr: held.Addr().String()}, func(st *store.Store, id int64) {
		cubeID = id
		st.AddEvent(storedEvent(id, event{Kind: "slots", Source: "cube", Level: "warn", Time: time.Now(),
			Summary: map[string]any{"state": slotsStateLow, "free_slots": 1, "since": time.Now().Format(time.RFC3339)}}))
	})
	seeded := func(evs []store.Event) int {
		n := 0
		for _, e := range evs {
			if e.Kind == "slots" && e.Level == store.LevelWarn {
				n++
			}
		}
		return n
	}
	if page, err := st.Events(t.Context(), store.EventQuery{CubeID: cubeID}); err != nil || seeded(page) != 0 {
		t.Fatalf("the seed is in the store before Run, so it was not only queued: %d, %v", seeded(page), err)
	}
	s := New(Options{Store: st, Cubes: []CubeConfig{cfg}, Queue: engine.Options{Gap: time.Millisecond}, PollInterval: time.Hour,
		Logger: slog.New(slog.DiscardHandler)})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(testkit.Scale(10 * time.Second)):
			t.Errorf("the server's Run did not end within %v of its stop", testkit.Scale(10*time.Second))
		}
	})
	dialed := make(chan net.Conn, 1)
	go func() {
		if c, err := held.Accept(); err == nil {
			dialed <- c
		}
	}()
	select {
	case c := <-dialed:
		defer c.Close()
	case <-time.After(testkit.Scale(10 * time.Second)):
		t.Fatal("the server did not dial its Cube")
	}
	page, err := st.Events(t.Context(), store.EventQuery{CubeID: cubeID})
	if err != nil || seeded(page) != 1 {
		t.Fatalf("%d seeded events in the store at the Cube's first dial, want 1: %v", seeded(page), err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	var evs []event
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/log?level=debug&limit=500&kind=slots", &evs)
	if len(evs) != 1 || evs[0].Summary["state"] != slotsStateLow || evs[0].Summary["free_slots"] != float64(1) {
		t.Fatalf("the API's log holds %+v, want the seeded warning alone", evs)
	}
}
