// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// eventsStore opens a store with two Cubes and starts its writer, which
// the test's cleanup stops.
func eventsStore(t *testing.T, dir string) (*Store, Cube, Cube) {
	t.Helper()
	s := open(t, dir)
	ctx := context.Background()
	a, err := s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := s.AddCube(ctx, Cube{Serial: "KEQ0000002", Configured: true}, 0)
	startWriter(t, s)
	return s, a, b
}

// startWriter runs the store's writer until the test ends, or until the
// test calls the stop it returns, which waits for the writer's end.
func startWriter(t *testing.T, s *Store) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.RunEvents(ctx); close(done) }()
	var once sync.Once
	stop = func() { once.Do(func() { cancel(); <-done }) }
	t.Cleanup(stop)
	testkit.Eventually(t, "the writer's start", func() bool {
		s.ev.mu.Lock()
		defer s.ev.mu.Unlock()
		return s.ev.done != nil
	})
	return stop
}

func ev(cube int64, at time.Time, kind, device string, n int) Event {
	return Event{CubeID: cube, Time: at, Kind: kind, Device: device, Data: json.RawMessage(fmt.Sprintf(`{"kind":%q,"n":%d}`, kind, n))}
}

func numberOf(t *testing.T, e Event) int {
	t.Helper()
	var d struct{ N int }
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	return d.N
}

func flush(t *testing.T, s *Store) {
	t.Helper()
	if err := s.FlushEvents(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// holdPrune sets pruneStep, which runs after each chunk of a prune with
// the store's one connection free, so that the prune waits after each of
// its first chunks at the gate of that chunk while the test holds it
// (testkit.Gate): after the first at gates[0], after the second at
// gates[1], and so on; a later chunk goes on. The test acts between two
// chunks for as long as it needs and lets the prune go on, where a hook
// that slept a few milliseconds a chunk made the test's write only
// likely to land between two of them. The count is of the chunks done.
// The hook also runs after a final chunk that removes nothing, where no
// between follows, so a hold on the first chunk assumes that chunk
// removed rows, as the first chunks of the two tests' prunes do (10
// each). The hook is the store package's own variable, so the helper is this
// package's and not the kit's. The test sets pruneStep back to nil in
// its cleanup and releases its holds in a cleanup registered after its
// writer's start, which a failed test then runs before the writer's
// stop, which a held prune would not let end.
func holdPrune(gates ...*testkit.Gate) *atomic.Int32 {
	chunks := new(atomic.Int32)
	pruneStep = func() {
		if n := int(chunks.Add(1)); n <= len(gates) {
			gates[n-1].Pass()
		}
	}
	return chunks
}

// A burst is one transaction; 250 events need three; a flush makes them
// readable, in order.
func TestEventsBatched(t *testing.T) {
	t.Parallel()
	s, a, _ := eventsStore(t, t.TempDir())
	ctx := context.Background()
	at := time.Now()
	_, _, before := s.EventStats()
	for i := 0; i < 60; i++ {
		s.AddEvent(ev(a.ID, at, "state", "0abc01", i))
	}
	flush(t, s)
	written, dropped, flushes := s.EventStats()
	if flushes-before != 1 || written != 60 || dropped != 0 {
		t.Fatalf("a burst of 60: %d flushes, %d written, %d dropped", flushes-before, written, dropped)
	}
	page, err := s.Events(ctx, EventQuery{CubeID: a.ID, Limit: 1000})
	if err != nil || len(page) != 60 {
		t.Fatalf("%d events %v", len(page), err)
	}
	for i, e := range page {
		if numberOf(t, e) != 59-i || e.Kind != "state" || e.Device != "0abc01" || !e.Time.Equal(at.UTC().Truncate(time.Millisecond)) {
			t.Fatalf("event %d: %+v", i, e)
		}
	}
	before = flushes
	for i := 0; i < 250; i++ {
		s.AddEvent(ev(a.ID, at, "state", "", i))
	}
	flush(t, s)
	_, _, flushes = s.EventStats()
	if n := flushes - before; n < 1 || n > 3 {
		t.Fatalf("250 events in %d transactions, want at most 3", n)
	}
	// Bad events are dropped and counted; one of no Cube is the server's.
	_, dropped, _ = s.EventStats()
	s.AddEvent(Event{CubeID: a.ID, Data: json.RawMessage(`nope`)})
	s.AddEvent(Event{Data: json.RawMessage(``)})
	s.AddEvent(Event{Kind: "server_started", Data: json.RawMessage(`{}`)})
	if _, d, _ := s.EventStats(); d != dropped+2 {
		t.Fatalf("dropped %d, want %d", d, dropped+2)
	}
	flush(t, s)
	if page, _ := s.Events(ctx, EventQuery{Kind: "server_started", Limit: 1}); len(page) != 1 || page[0].CubeID != 0 {
		t.Fatalf("the server's event: %+v", page)
	}
	// An event without a time takes the store's clock.
	s.AddEvent(Event{CubeID: a.ID, Kind: "hello", Data: json.RawMessage(`{"kind":"hello"}`)})
	flush(t, s)
	if page, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Kind: "hello", Limit: 1}); len(page) != 1 || page[0].Time.IsZero() {
		t.Fatalf("no time: %+v", page)
	}
}

// A full queue drops and counts; the writer then takes what was queued.
// A store opened read-only drops with the error logged.
func TestEventsDropped(t *testing.T) {
	testkit.Swapping(t)
	keep := eventBuffer
	eventBuffer = 8
	t.Cleanup(func() { eventBuffer = keep })
	dir := t.TempDir()
	s := open(t, dir)
	a, _ := s.AddCube(context.Background(), Cube{Serial: "KEQ0000001", Configured: true}, 0)
	for i := 0; i < 20; i++ {
		s.AddEvent(ev(a.ID, time.Now(), "state", "", i))
	}
	if _, dropped, _ := s.EventStats(); dropped != 12 {
		t.Fatalf("dropped %d, want 12", dropped)
	}
	startWriter(t, s)
	flush(t, s)
	if written, _, _ := s.EventStats(); written != 8 {
		t.Fatalf("written %d, want 8", written)
	}

	log, logged := testkit.LogWatch(nil)
	ro, err := OpenReadOnly(dir, Options{Logger: log})
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	ro.AddEvent(ev(a.ID, time.Now(), "state", "", 0))
	if _, dropped, _ := ro.EventStats(); dropped != 1 || logged.Count(0, testkit.Msg("store: event dropped")) == 0 {
		t.Fatalf("read-only: dropped %d, log %v", dropped, logged.Since(0, nil))
	}
	if err := ro.FlushEvents(context.Background()); err != nil {
		t.Fatalf("flush without a writer: %v", err)
	}
}

// stopped waits for a writer's end, which the test's context caused.
func stopped(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(testkit.Scale(10 * time.Second)):
		t.Fatal("the writer did not stop")
	}
}

// StartEvents registers the writer before it returns: a flush that comes
// at once waits for it, and the events queued before the start are
// readable after it, with no wait and no sleep. The registration was the
// writer goroutine's own once, and a flush that came before that goroutine
// had run returned at once, with the events still queued.
func TestEventsStartRegistersTheWriter(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	a, err := s.AddCube(context.Background(), Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		s.AddEvent(ev(a.ID, time.Now(), "state", "0abc01", i))
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := s.StartEvents(ctx)
	flush(t, s)
	page, err := s.Events(context.Background(), EventQuery{CubeID: a.ID, Limit: 100})
	if err != nil || len(page) != 5 {
		t.Fatalf("%d events after the flush that followed the start, want the 5 queued before it: %v", len(page), err)
	}
	select {
	case <-done:
		t.Fatal("the writer stopped before its context ended")
	default:
	}
	// What is queued after the start waits for the writer as it did.
	s.AddEvent(ev(a.ID, time.Now(), "state", "0abc01", 5))
	flush(t, s)
	if page, _ := s.Events(context.Background(), EventQuery{CubeID: a.ID, Limit: 100}); len(page) != 6 {
		t.Fatalf("%d events after a second flush, want 6", len(page))
	}
	s.AddEvent(ev(a.ID, time.Now(), "state", "0abc01", 6))
	cancel()
	stopped(t, done)
	if page, _ := s.Events(context.Background(), EventQuery{CubeID: a.ID, Limit: 100}); len(page) != 7 {
		t.Fatalf("%d events after the stop, want the pending one written too: 7", len(page))
	}
	// The registration went with the writer: a flush returns at once, and
	// the next writer starts.
	flush(t, s)
	ctx2, cancel2 := context.WithCancel(context.Background())
	done2 := s.StartEvents(ctx2)
	s.AddEvent(ev(a.ID, time.Now(), "state", "0abc01", 7))
	flush(t, s)
	if page, _ := s.Events(context.Background(), EventQuery{CubeID: a.ID, Limit: 100}); len(page) != 8 {
		t.Fatalf("%d events after the next writer's flush, want 8", len(page))
	}
	cancel2()
	stopped(t, done2)
}

// RunEvents is StartEvents that returns once the writer has stopped: it
// writes what is pending at the stop, and a writer can start after it.
func TestEventsRunBlocksUntilTheStop(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	a, err := s.AddCube(context.Background(), Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	returned := make(chan struct{})
	go func() { s.RunEvents(ctx); close(returned) }()
	testkit.Eventually(t, "the writer's start", func() bool {
		s.ev.mu.Lock()
		defer s.ev.mu.Unlock()
		return s.ev.done != nil
	})
	s.AddEvent(ev(a.ID, time.Now(), "state", "0abc01", 1))
	select {
	case <-returned:
		t.Fatal("RunEvents returned before its context ended")
	default:
	}
	cancel()
	stopped(t, returned)
	if page, _ := s.Events(context.Background(), EventQuery{CubeID: a.ID, Limit: 100}); len(page) != 1 {
		t.Fatalf("%d events after RunEvents returned, want the pending one", len(page))
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	done := s.StartEvents(ctx2)
	select {
	case <-done:
		t.Fatal("no writer started after RunEvents returned")
	default:
	}
	cancel2()
	stopped(t, done)
}

// A store opened read-only has no writer, and a second writer is refused
// and logged: the channel StartEvents returns is closed at once, as
// RunEvents returned at once, and the first writer goes on.
func TestEventsStartRefused(t *testing.T) {
	t.Parallel()
	dir := copied(t)
	log, logged := testkit.LogWatch(nil)
	s, err := Open(dir, Options{Version: "test", Logger: log})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	a, err := s.AddCube(context.Background(), Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first := s.StartEvents(ctx)
	second := s.StartEvents(context.Background())
	select {
	case <-second:
	default:
		t.Fatal("a second writer's channel is open: it runs")
	}
	if logged.Count(0, testkit.Msg("store: an events writer runs already")) != 1 {
		t.Fatalf("the refusal is not logged once: %v", logged.Since(0, nil))
	}
	s.RunEvents(context.Background()) // refused as well, and returns at once
	s.AddEvent(ev(a.ID, time.Now(), "state", "0abc01", 1))
	flush(t, s)
	if page, _ := s.Events(context.Background(), EventQuery{CubeID: a.ID, Limit: 100}); len(page) != 1 {
		t.Fatalf("%d events, want the first writer's flush to have written 1", len(page))
	}
	select {
	case <-first:
		t.Fatal("the first writer stopped with the second's refusal")
	default:
	}
	cancel()
	stopped(t, first)

	ro, err := OpenReadOnly(dir, Options{Logger: quiet()})
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	select {
	case <-ro.StartEvents(context.Background()):
	default:
		t.Fatal("a read-only store's writer channel is open: it runs")
	}
	ro.RunEvents(context.Background()) // returns at once
	if err := ro.FlushEvents(context.Background()); err != nil {
		t.Fatalf("flush on a read-only store: %v", err)
	}
	ro.ev.mu.Lock()
	registered := ro.ev.done != nil
	ro.ev.mu.Unlock()
	if registered {
		t.Fatal("a read-only store has a writer registered")
	}
}

// Paging by id returns every event of a Cube once, newest first, also
// where several share a time; by time, the events before it; the kind
// and the device filter, together too.
func TestEventsPaged(t *testing.T) {
	t.Parallel()
	s, a, b := eventsStore(t, t.TempDir())
	ctx := context.Background()
	t0 := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	devices := []string{"0abc01", "0abc02", "0abc03"}
	for i := 0; i < 500; i++ {
		cube := a.ID
		if i%2 == 1 {
			cube = b.ID
		}
		kind := "state"
		if i%4 == 0 {
			kind = "config"
		}
		s.AddEvent(ev(cube, t0.Add(time.Duration(i/5)*time.Minute), kind, devices[i%3], i))
	}
	flush(t, s)
	seen := map[int64]bool{}
	var last int64
	for before := int64(0); ; {
		page, err := s.Events(ctx, EventQuery{CubeID: a.ID, BeforeID: before, Limit: 7})
		if err != nil {
			t.Fatal(err)
		}
		if len(page) == 0 {
			break
		}
		for _, e := range page {
			if e.CubeID != a.ID || seen[e.ID] || last != 0 && e.ID >= last {
				t.Fatalf("event %+v (last %d, seen %v)", e, last, seen[e.ID])
			}
			seen[e.ID], last = true, e.ID
		}
		before = page[len(page)-1].ID
	}
	if len(seen) != 250 {
		t.Fatalf("paged %d events of cube a, want 250", len(seen))
	}
	cut := t0.Add(20 * time.Minute) // events 0 to 99 lie before it
	page, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Before: cut, Limit: 1000})
	if len(page) != 50 {
		t.Fatalf("before a time: %d, want 50", len(page))
	}
	for _, e := range page {
		if !e.Time.Before(cut) {
			t.Fatalf("event at %v not before %v", e.Time, cut)
		}
	}
	since, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Since: cut, Limit: 1000})
	if len(since) != 200 {
		t.Fatalf("since a time: %d, want 200", len(since))
	}
	for _, e := range since {
		if e.Time.Before(cut) {
			t.Fatalf("event at %v before %v", e.Time, cut)
		}
	}
	upTo := t0.Add(40 * time.Minute) // events 100 to 199 lie from cut up to it
	between, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Since: cut, Before: upTo, Limit: 1000})
	if len(between) != 50 {
		t.Fatalf("since and before: %d, want 50", len(between))
	}
	if after, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Since: t0.Add(2 * time.Hour), Limit: 1000}); len(after) != 0 {
		t.Fatalf("since a time after every event: %d", len(after))
	}
	configs, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Kind: "config", Limit: 1000})
	if len(configs) != 125 {
		t.Fatalf("config events of cube a: %d, want 125", len(configs))
	}
	both, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Kind: "config", Device: "0abc02", Limit: 1000})
	for _, e := range both {
		if e.Kind != "config" || e.Device != "0abc02" {
			t.Fatalf("filtered %+v", e)
		}
	}
	if n := len(both); n == 0 || n >= len(configs) {
		t.Fatalf("kind and device: %d of %d", n, len(configs))
	}
	if none, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Kind: "paired", Limit: 10}); len(none) != 0 {
		t.Fatalf("an absent kind: %d", len(none))
	}
}

// Paging forward from a cursor (AP LogCursor) returns every event once,
// oldest first, each page the oldest after its cursor and the cursor
// itself not again: one Cube's, and every Cube's with the server's,
// through a burst many pages long; with a kind, inside a window before
// an id, and since a time, the same events as a page back. The newest id
// is the log's newest row, the audit's too, 0 for an empty log.
func TestEventsForward(t *testing.T) {
	t.Parallel()
	s, a, b := eventsStore(t, t.TempDir())
	ctx := context.Background()
	if id, err := s.NewestEventID(ctx); err != nil || id != 0 {
		t.Fatalf("an empty log's newest id: %d, %v", id, err)
	}
	if page, err := s.Events(ctx, EventQuery{CubeID: a.ID, Server: true, Forward: true}); err != nil || len(page) != 0 {
		t.Fatalf("an empty log forward: %v, %v", page, err)
	}
	if page, err := s.Events(ctx, EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: 5}); !errors.Is(err, ErrBeyondNewest) {
		t.Fatalf("an empty log after 5: %v, %v, want ErrBeyondNewest", page, err)
	}
	t0 := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 600; i++ {
		kind := "state"
		if i%4 == 0 {
			kind = "config"
		}
		s.AddEvent(ev([]int64{a.ID, b.ID, 0}[i%3], t0.Add(time.Duration(i/5)*time.Minute), kind, "0abc01", i))
	}
	flush(t, s)
	// back is a page newest first, turned round: what a walk forward is
	// to read.
	back := func(q EventQuery) []int64 {
		t.Helper()
		q.Limit = MaxEventsPage
		page, err := s.Events(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		ids := eventIDs(page)
		slices.Reverse(ids)
		return ids
	}
	// forward walks pages of 7 from q's cursor until one is empty.
	forward := func(q EventQuery) []int64 {
		t.Helper()
		q.Forward, q.Limit = true, 7
		read := []int64{}
		for {
			page, err := s.Events(ctx, q)
			if err != nil {
				t.Fatal(err)
			}
			if len(page) == 0 {
				return read
			}
			for i, e := range page {
				if e.ID <= q.AfterID || i > 0 && e.ID <= page[i-1].ID {
					t.Fatalf("the page after %d: %v", q.AfterID, eventIDs(page))
				}
			}
			read = append(read, eventIDs(page)...)
			q.AfterID = page[len(page)-1].ID
		}
	}
	every := EventQuery{CubeIDs: []int64{a.ID, b.ID}, Server: true}
	if got, want := forward(every), back(every); len(want) != 600 || !slices.Equal(got, want) {
		t.Fatalf("every Cube's forward: %d of %d events, %v", len(got), len(want), got)
	}
	one := EventQuery{CubeID: a.ID}
	want := back(one)
	if got := forward(one); len(want) != 200 || !slices.Equal(got, want) {
		t.Fatalf("cube a forward: %d of %d events, %v", len(got), len(want), got)
	}
	for _, q := range []EventQuery{
		{CubeID: a.ID, Kind: "config"},
		{CubeID: a.ID, AfterID: want[10], BeforeID: want[50]},
		{CubeID: a.ID, Server: true, Kind: "state", AfterID: want[10], BeforeID: want[150]},
		{CubeID: a.ID, Since: t0.Add(20 * time.Minute)},
		{CubeID: a.ID, Since: t0.Add(20 * time.Minute), Before: t0.Add(40 * time.Minute)},
	} {
		w := back(q)
		if got := forward(q); len(w) == 0 || !slices.Equal(got, w) {
			t.Fatalf("%+v forward: %v, want %v", q, got, w)
		}
	}
	if got := forward(EventQuery{CubeID: a.ID, AfterID: want[len(want)-1]}); len(got) != 0 {
		t.Fatalf("after cube a's newest: %v", got)
	}
	// A cursor beyond the newest row: one the log never gave out.
	if page, err := s.Events(ctx, EventQuery{CubeID: a.ID, Forward: true, AfterID: 601}); !errors.Is(err, ErrBeyondNewest) {
		t.Fatalf("after 601 of 600 rows: %d rows, %v", len(page), err)
	}
	// The newest row of the audit's counts, as the table holds it: a page
	// of an auditor's would stop below it otherwise.
	s.AddEvent(Event{CubeID: b.ID, Time: t0, Kind: "login", Visibility: VisibilityAudit, Data: json.RawMessage(`{"kind":"login"}`)})
	flush(t, s)
	var top int64
	if err := s.db.QueryRowContext(ctx, `SELECT max(id) FROM log`).Scan(&top); err != nil {
		t.Fatal(err)
	}
	all := back(EventQuery{CubeIDs: []int64{a.ID, b.ID}, Server: true, Audit: true})
	if id, err := s.NewestEventID(ctx); err != nil || id != top || all[len(all)-1] != top || id <= want[len(want)-1] {
		t.Fatalf("the newest id %d, %v; the table's newest row %d, an auditor's page's %d", id, err, top, all[len(all)-1])
	}
}

// A page is a walk of the Cube's rows and one of the server's, two
// statements, between which a write can commit: every walk stops at the
// newest row read before them, so that a page forward leaves no row out
// below its last. One Cube's rows and the server's, written one of each
// a transaction while a reader pages forward, are read each once.
func TestEventsForwardWhileWriting(t *testing.T) {
	t.Parallel()
	s, a, _ := eventsStore(t, t.TempDir())
	ctx := context.Background()
	const n = 1000
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range n {
			if err := s.writeEvents(ctx, []Event{ev(a.ID, time.Now(), "state", "0abc01", i), ev(0, time.Now(), "settings_read", "", i)}); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	// The reader pages until the writer has ended and a page comes back
	// empty; the writer's end bounds it, not a wait of its own, which a
	// loaded machine outran. It never returns before the writer, which
	// would write into a store the test's end closes.
	read := []int64{}
	var after int64
	var bad []int64
	for over := false; bad == nil; {
		select {
		case <-done:
			over = true // and the page below comes after the last write
		default:
		}
		page, err := s.Events(ctx, EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: after, Limit: 50})
		if err != nil {
			t.Error(err)
			break
		}
		for i, e := range page {
			if e.ID <= after || i > 0 && e.ID <= page[i-1].ID {
				bad = eventIDs(page)
				break
			}
		}
		read = append(read, eventIDs(page)...)
		if len(page) > 0 {
			after = page[len(page)-1].ID
		} else if over {
			break
		}
	}
	<-done
	if bad != nil {
		t.Fatalf("a page after %d: %v", after, bad)
	}
	if t.Failed() {
		return
	}
	if len(read) != 2*n || read[0] != 1 || read[len(read)-1] != 2*n {
		missed := []int64{}
		for id := int64(1); id <= 2*n && len(missed) < 10; id++ {
			if _, found := slices.BinarySearch(read, id); !found {
				missed = append(missed, id)
			}
		}
		t.Fatalf("read %d of %d rows, the first missed %v", len(read), 2*n, missed)
	}
}

// A page back, newest first, while the writer commits one Cube row and
// one server row a transaction: every row is the Cube's or the server's,
// so a page holds every id between its lowest and its highest. The one
// newest id bounding all of the page's walks ensures it; a client's
// first cursor forward is the top of such a page, and a hole below it
// would never be read.
func TestEventsBackWhileWriting(t *testing.T) {
	t.Parallel()
	s, a, _ := eventsStore(t, t.TempDir())
	ctx := context.Background()
	const n = 1000
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range n {
			if err := s.writeEvents(ctx, []Event{ev(a.ID, time.Now(), "state", "0abc01", i), ev(0, time.Now(), "settings_read", "", i)}); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	var hole []int64
	pages := 0
	for over := false; !over && hole == nil; pages++ {
		select {
		case <-done:
			over = true // and the page below comes after the last write
		default:
		}
		page, err := s.Events(ctx, EventQuery{CubeID: a.ID, Server: true, Limit: 50})
		if err != nil {
			t.Error(err)
			break
		}
		for i := 1; i < len(page); i++ {
			if page[i].ID != page[i-1].ID-1 {
				hole = eventIDs(page)
				break
			}
		}
	}
	<-done // the writer ends before the test does, which closes the store
	if hole != nil {
		t.Fatalf("page %d back has a hole: %v", pages, hole)
	}
}

// The prune removes the events older than the retention, per Cube and
// in chunks; 0 keeps everything; a second prune finds nothing more.
func TestEventsPruned(t *testing.T) {
	testkit.Swapping(t)
	keep := pruneChunk
	pruneChunk = 7
	t.Cleanup(func() { pruneChunk = keep })
	s, a, b := eventsStore(t, t.TempDir())
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Hour)
	t0 := now.Add(-40 * 24 * time.Hour)
	for d := 0; d < 40; d++ {
		for h := 0; h < 4; h++ {
			at := t0.Add(time.Duration(d)*24*time.Hour + time.Duration(h)*6*time.Hour)
			s.AddEvent(ev(a.ID, at, "state", "", d))
			s.AddEvent(ev(b.ID, at, "state", "", d))
		}
	}
	flush(t, s)
	if err := s.SetSetting(ctx, LogKeepDaysKey, 0); err != nil {
		t.Fatal(err)
	}
	if n, err := s.PruneEvents(ctx, now); err != nil || n != 0 {
		t.Fatalf("keep all: %d %v", n, err)
	}
	if err := s.DeleteSetting(ctx, LogKeepDaysKey); err != nil {
		t.Fatal(err)
	}
	if d, _ := s.LogKeepDays(ctx); d != DefaultLogKeepDays {
		t.Fatalf("the default: %d", d)
	}
	n, err := s.PruneEvents(ctx, now)
	if err != nil || n != 80 {
		t.Fatalf("pruned %d %v, want the 40 oldest of each Cube", n, err)
	}
	for _, cube := range []int64{a.ID, b.ID} {
		page, _ := s.Events(ctx, EventQuery{CubeID: cube, Limit: 1000})
		if len(page) != 120 || page[len(page)-1].Time.Before(now.Add(-30*24*time.Hour)) {
			t.Fatalf("cube %d kept %d, the oldest %v", cube, len(page), page[len(page)-1].Time)
		}
	}
	if n, _ := s.PruneEvents(ctx, now); n != 0 {
		t.Fatalf("a second prune removed %d", n)
	}

	// A request prunes now: the two events older than the retention go,
	// at its first prune, since a newer one follows them (the prune keeps
	// the log's newest row) and the second request may find the first
	// still pending.
	s.AddEvent(ev(a.ID, t0, "state", "", 100))
	s.AddEvent(ev(b.ID, t0, "state", "", 100))
	s.AddEvent(ev(a.ID, now, "state", "", 101))
	flush(t, s)
	s.PruneEventsSoon()
	s.PruneEventsSoon()
	cutoff := now.Add(-time.Duration(DefaultLogKeepDays) * 24 * time.Hour)
	var pa, pb []Event
	if !testkit.Within(5*time.Second, func() bool {
		pa, _ = s.Events(ctx, EventQuery{CubeID: a.ID, Before: cutoff})
		pb, _ = s.Events(ctx, EventQuery{CubeID: b.ID, Before: cutoff})
		return len(pa)+len(pb) == 0
	}) {
		t.Fatalf("PruneEventsSoon left %d and %d", len(pa), len(pb))
	}
	// Without a writer, a request while one is pending adds nothing.
	idle := open(t, t.TempDir())
	idle.PruneEventsSoon()
	idle.PruneEventsSoon()
	if n := len(idle.ev.prune); n != 1 {
		t.Fatalf("%d requests pending", n)
	}
}

// oldRows writes n rows of the Cube b, the server and the Cube a in
// turn, a minute apart from at, and returns the newest's id. The newest
// is a's, the first walk of a prune, and a minute before at: the oldest
// by time, as a line handed over late with an earlier time, so that the
// newest by id is not the newest by time.
func oldRows(t *testing.T, s *Store, a, b int64, at time.Time, n int) int64 {
	t.Helper()
	for i := range n {
		when := at.Add(time.Duration(i) * time.Minute)
		if i == n-1 {
			when = at.Add(-time.Minute)
		}
		s.AddEvent(ev([]int64{b, 0, a}[i%3], when, "state", "", i))
	}
	flush(t, s)
	newest, err := s.NewestEventID(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return newest
}

// logRows are the log's rows, id to uuid.
func logRows(t *testing.T, s *Store) map[int64]string {
	t.Helper()
	rows, err := s.db.Query(`SELECT id, uuid FROM log`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[int64]string{}
	for rows.Next() {
		var id int64
		var uuid string
		if err := rows.Scan(&id, &uuid); err != nil {
			t.Fatal(err)
		}
		out[id] = uuid
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// A prune of every row keeps the log's newest by id (AP LogEdges,
// D5-A), so that the next row's id is above it: SQLite gives out the
// highest id plus one, and a log emptied would give its ids out again.
// The next row is the prune's own line, written by the flush.
func TestEventsPruneKeepsTheNewest(t *testing.T) {
	t.Parallel()
	s, a, b := eventsStore(t, t.TempDir())
	ctx := context.Background()
	now := time.Now().UTC()
	newest := oldRows(t, s, a.ID, b.ID, now.Add(-40*24*time.Hour), 30)
	if n, err := s.PruneEvents(ctx, now); err != nil || n != 29 {
		t.Fatalf("pruned %d %v, want every row but the newest", n, err)
	}
	flush(t, s)
	if left := slices.Sorted(maps.Keys(logRows(t, s))); !slices.Equal(left, []int64{newest, newest + 1}) {
		t.Fatalf("left %v, want the newest, %d, and the prune's line after it", left, newest)
	}
	if page, err := s.Events(ctx, EventQuery{Kind: "log_pruned"}); err != nil || len(page) != 1 || page[0].ID != newest+1 {
		t.Fatalf("the prune's line: %v %v", eventIDs(page), err)
	}
}

// A later prune removes the row the prune kept, once a newer one is
// there.
func TestEventsPruneTakesTheKeptRow(t *testing.T) {
	t.Parallel()
	s, a, b := eventsStore(t, t.TempDir())
	ctx := context.Background()
	now := time.Now().UTC()
	kept := oldRows(t, s, a.ID, b.ID, now.Add(-40*24*time.Hour), 30)
	if n, err := s.PruneEvents(ctx, now); err != nil || n != 29 {
		t.Fatalf("pruned %d %v, want every row but the newest", n, err)
	}
	s.AddEvent(ev(b.ID, now, "hello", "", 1))
	flush(t, s)
	if n, err := s.PruneEvents(ctx, now); err != nil || n != 1 {
		t.Fatalf("the later prune removed %d %v, want the row kept", n, err)
	}
	flush(t, s)
	// The two prunes' own lines and hello.
	rows := logRows(t, s)
	if _, ok := rows[kept]; ok || len(rows) != 3 {
		t.Fatalf("left %v, want the prunes' lines and hello, not %d", slices.Sorted(maps.Keys(rows)), kept)
	}
}

// A start after log.keep_days, whose prune runs before the writer's
// first batch, gives no id twice: an id of the run before names the row
// it named then, or none. The newest row is the first walk's (oldRows),
// so that a prune that takes it gives an id out again whether the batch
// is written between two of its chunks or after them.
func TestEventsStartAfterKeepDays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := copied(t)
	then := time.Now().UTC().Add(-40 * 24 * time.Hour)
	s, err := Open(dir, Options{Logger: quiet(), Now: func() time.Time { return then }})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := s.AddCube(ctx, Cube{Serial: "KEQ0000002", Configured: true}, 0)
	stop := startWriter(t, s)
	newest := oldRows(t, s, a.ID, b.ID, then, 30)
	before := logRows(t, s)
	stop()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	// The next start, 40 days later: what the server logs as it starts
	// is handed over before the writer runs. A flush may be answered
	// between two chunks of the start's prune, which writes its own line
	// once it ends.
	s = open(t, dir)
	s.AddEvent(ev(0, time.Now(), "server_started", "", 100))
	s.AddEvent(ev(a.ID, time.Now(), "connected", "", 101))
	startWriter(t, s)
	testkit.Eventually(t, "the start's prune", func() bool {
		flush(t, s)
		page, _ := s.Events(ctx, EventQuery{Kind: "log_pruned", Limit: 1})
		return len(page) == 1
	})
	after := logRows(t, s)
	added := 0
	for id, uuid := range after {
		was, ok := before[id]
		switch {
		case ok && was != uuid:
			t.Errorf("id %d given out twice: %s, then %s", id, was, uuid)
		case ok && id != newest:
			t.Errorf("id %d of the run before left by the start's prune", id)
		case !ok:
			added++
		}
	}
	// The two lines and the prune's own.
	if added != 3 {
		t.Errorf("%d rows added at the start, want 3: %v", added, slices.Sorted(maps.Keys(after)))
	}
}

// A prune's walk reads log_cube_time, the rows before the cutoff alone,
// and the log's newest id at the table's end, so that its last chunk,
// which finds nothing, reads no row but the one it keeps
// (TestEventsPageQuery holds the pages to theirs).
func TestEventsPrunePlan(t *testing.T) {
	t.Parallel()
	s, a, _ := eventsStore(t, t.TempDir())
	by := testSettler()
	for name, by := range map[string]*Settler{"without a settler": nil, "with the settler": &by} {
		for _, cube := range []int64{a.ID, 0} {
			query, args := pruneWalk(cube, "", formatTime(time.Now()), by)
			plan := queryPlan(t, s, query, args...)
			walk := "USING COVERING INDEX log_cube_time (cube_id=? AND time>? AND time<?)"
			if by != nil { // whether a row is spared is on the row
				walk = "USING INDEX log_cube_time (cube_id=? AND time>? AND time<?)"
			}
			if !strings.Contains(plan, walk) || strings.Contains(plan, "log_open") ||
				strings.Contains(plan, "SCAN") || strings.Contains(plan, "TEMP B-TREE") || strings.Contains(plan, "CORRELATED") {
				t.Errorf("%s, cube %d: %s", name, cube, plan)
			} else {
				t.Logf("%s, cube %d: %s", name, cube, plan)
			}
		}
	}
}

// stateData is a state event of the shape the log keeps, about 420
// bytes of JSON.
const stateData = `{"kind":"state","device":"0abc01","time":"2026-11-06T10:00:00.000+01:00","state":{"rf_address":"0abc01","name":"Radiator 1","type":"radiator thermostat","room_id":1,"room":"Room 1","mode":"auto","setpoint":20.5,"temperature":21.3,"valve_pct":30,"battery_low":false,"window_open":false,"link_error":false,"panel_locked":false,"stale":false},"changes":{"valve_pct":{"from":20,"to":30}}}`

// fill writes n events of a Cube, or with cube 0 of the server, straight
// into the table, step apart from start: one in 500 connected (source
// cube), one in 97 config, the others state, over thirty devices, each
// with its serial; one in 13 at debug, one in 1000 at warn.
func fill(t testing.TB, s *Store, cube int64, n int, start time.Time, step time.Duration) {
	t.Helper()
	_, err := s.db.Exec(`WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i + 1 FROM n WHERE i < ? - 1)
		INSERT INTO log (uuid, cube_id, time, kind, source, level, device, serial, data)
		SELECT printf('fill-%d-%d-%d', ?, ?, i), ?, strftime('%Y-%m-%dT%H:%M:%fZ', ? + i * ?, 'unixepoch'),
			CASE WHEN i % 500 = 0 THEN 'connected' WHEN i % 97 = 0 THEN 'config' ELSE 'state' END,
			CASE WHEN i % 500 = 0 THEN 'cube' ELSE 'device' END,
			CASE WHEN i % 1000 = 0 THEN 4 WHEN i % 13 = 0 THEN -4 ELSE 0 END,
			printf('0abc%02d', i % 30), printf('MEQ00000%02d', i % 30), ? FROM n`,
		n, cube, start.UnixMilli(), nullID(cube), float64(start.UnixMilli())/1000, step.Seconds(), stateData)
	if err != nil {
		t.Fatal(err)
	}
}

// A page reads one index of migration 0004 in id order, whatever its
// terms, instead of sorting every one of the Cube's rows (the review of
// 2026-11-06: 1.3 s a page at 90,000 events); each page holds what its
// terms ask, newest first, and a page by time is the events before it;
// forward from a cursor the same, oldest first, the oldest after it.
// A page of warnings or errors with no other term reads the index of
// those rows, migration 0011's, rather than every row of the Cube (11 s
// at 90,000 events on a Raspberry Pi 1, docs/store.md section 5).
// 90,000 events of one Cube beside 10,000 of another, 3000 under -short;
// the time of each page is logged. The rows lie from 29 days ago to one
// day ago, inside log.keep_days' default of 30: the writer's first prune
// runs in its goroutine and may come after the fill, and would delete
// rows filled at the edge (under QEMU, the server's one warning).
func TestEventsPageQuery(t *testing.T) {
	t.Parallel()
	s, a, b := eventsStore(t, t.TempDir())
	ctx := context.Background()
	n := 90000
	if testing.Short() {
		n = 3000
	}
	start := time.Now().UTC().Add(-29 * 24 * time.Hour).Truncate(time.Second)
	step := 28 * 24 * time.Hour / time.Duration(n)
	fill(t, s, a.ID, n, start, step)
	fill(t, s, b.ID, n/9, start, 9*step)
	fill(t, s, 0, n/30, start, 30*step)
	mid := start.Add(14 * 24 * time.Hour)
	room := setpointRows(t, s, a.ID)
	anna, err := s.AddUser(ctx, User{Name: "anna", Role: RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE log SET effective_user_id = ?, real_user_id = ? WHERE cube_id = ? AND id % 211 = 0`, anna.ID, anna.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	// Anna's rows acting as bruno, as an integration's user linked to him.
	bruno, err := s.AddUser(ctx, User{Name: "bruno", Role: RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE log SET effective_user_id = ?, real_user_id = ? WHERE cube_id = ? AND id % 223 = 0`, bruno.ID, anna.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE log SET level = 8 WHERE level = 0 AND id % 997 = 0`); err != nil {
		t.Fatal(err)
	}
	cmd, err := s.AddCommand(ctx, Command{CubeID: a.ID, Action: "setpoint"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE log SET command_id = ? WHERE cube_id = ? AND (id % 301 = 0 OR set_by IS NOT NULL AND id % 200 = 0)`, cmd.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	// Rooms of Cube a, whose rows lie in a room by their id: a window is a
	// room's span of time (AP Apartments v1.5, Block 12).
	rooms, err := s.SyncRooms(ctx, a.ID, []uint8{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE log SET room_id = CASE WHEN id % 2 = 0 THEN ? ELSE ? END WHERE cube_id = ? AND id % 5 < 3`, rooms[0].ID, rooms[1].ID, a.ID); err != nil {
		t.Fatal(err)
	}
	// a few warnings in each room, so that a short run has some in the windows
	if _, err := s.db.Exec(`UPDATE log SET level = 4, room_id = CASE WHEN id % 2 = 0 THEN ? ELSE ? END WHERE cube_id = ? AND id % 53 = 1`, rooms[0].ID, rooms[1].ID, a.ID); err != nil {
		t.Fatal(err)
	}
	oneWindow := []LogWindow{{RoomID: rooms[0].ID, CubeID: a.ID, From: mid, To: mid.Add(24 * time.Hour)}}
	var severalWindows []LogWindow
	for i := 0; i < 6; i++ {
		from := start.Add(time.Duration(4*i+1) * 24 * time.Hour)
		severalWindows = append(severalWindows, LogWindow{RoomID: rooms[i%2].ID, CubeID: a.ID, From: from, To: from.Add(36 * time.Hour)})
	}
	info, warn, errs := LevelInfo, LevelWarn, LevelError
	shapes := []struct {
		name string
		q    EventQuery
	}{
		{"none", EventQuery{CubeID: a.ID}},
		{"id", EventQuery{CubeID: a.ID, BeforeID: int64(n / 2)}},
		{"time", EventQuery{CubeID: a.ID, Before: mid}},
		{"kind", EventQuery{CubeID: a.ID, Kind: "connected"}},
		{"kind and id", EventQuery{CubeID: a.ID, Kind: "connected", BeforeID: int64(n / 2)}},
		{"serial", EventQuery{CubeID: a.ID, Serial: "MEQ0000007"}},
		{"kind and serial", EventQuery{CubeID: a.ID, Kind: "state", Serial: "MEQ0000007"}},
		{"time and serial", EventQuery{CubeID: a.ID, Serial: "MEQ0000007", Before: mid}},
		{"source", EventQuery{CubeID: a.ID, Source: "cube"}},
		{"source and id", EventQuery{CubeID: a.ID, Source: "cube", BeforeID: int64(n / 2)}},
		{"info and above", EventQuery{CubeID: a.ID, MinLevel: &info}},
		{"warnings", EventQuery{CubeID: a.ID, MinLevel: &warn}},
		{"errors", EventQuery{CubeID: a.ID, MinLevel: &errs}},
		{"warnings and id", EventQuery{CubeID: a.ID, MinLevel: &warn, BeforeID: int64(n / 2)}},
		{"warnings by time", EventQuery{CubeID: a.ID, MinLevel: &warn, Before: mid}},
		{"warnings, with the server's", EventQuery{CubeID: a.ID, Server: true, MinLevel: &warn}},
		{"the server's warnings", EventQuery{CubeID: 0, MinLevel: &warn}},
		{"warnings of a kind", EventQuery{CubeID: a.ID, Kind: "connected", MinLevel: &warn}},
		{"a user", EventQuery{CubeID: a.ID, UserID: anna.ID}},
		{"a command", EventQuery{CubeID: a.ID, CommandID: cmd.ID}},
		{"a command, with the server's and the audit's", EventQuery{CubeID: a.ID, Server: true, CommandID: cmd.ID, Audit: true}},
		{"with the server's", EventQuery{CubeID: a.ID, Server: true}},
		{"with the server's, by time", EventQuery{CubeID: a.ID, Server: true, Before: mid, MinLevel: &info}},
		{"with the server's, a source", EventQuery{CubeID: a.ID, Server: true, Source: "cube"}},
		{"the server's", EventQuery{CubeID: 0}},
		{"since", EventQuery{CubeID: a.ID, Since: mid}},
		{"since and kind", EventQuery{CubeID: a.ID, Kind: "connected", Since: mid}},
		{"since and before", EventQuery{CubeID: a.ID, Since: start.Add(24 * time.Hour), Before: mid}},
		{"the other Cube", EventQuery{CubeID: b.ID}},
		// A scoped reader's windows, over the Cubes of its rooms alone and
		// with no server row (windowTerm).
		{"one window", EventQuery{CubeIDs: []int64{a.ID}, Windows: oneWindow, MinLevel: &info}},
		{"several windows", EventQuery{CubeIDs: []int64{a.ID}, Windows: severalWindows, MinLevel: &info}},
		{"windows with the server's", EventQuery{CubeIDs: []int64{a.ID}, Server: true, Windows: severalWindows, MinLevel: &info}},
		{"windows, warnings", EventQuery{CubeIDs: []int64{a.ID}, Windows: severalWindows, MinLevel: &warn}},
		{"windows, a window open to the end", EventQuery{CubeIDs: []int64{a.ID}, Windows: []LogWindow{{RoomID: rooms[1].ID, CubeID: a.ID, From: mid}}, MinLevel: &info}},
		{"forward, one window", EventQuery{CubeIDs: []int64{a.ID}, Windows: oneWindow, Forward: true, MinLevel: &info}},
		{"forward, several windows", EventQuery{CubeIDs: []int64{a.ID}, Windows: severalWindows, Forward: true, AfterID: int64(n / 3), MinLevel: &info}},
		// Forward from a cursor, oldest first (AP LogCursor).
		{"forward", EventQuery{CubeID: a.ID, Forward: true, AfterID: int64(n / 2)}},
		{"forward from the start", EventQuery{CubeID: a.ID, Forward: true}},
		{"forward, a kind", EventQuery{CubeID: a.ID, Forward: true, AfterID: int64(n / 2), Kind: "connected"}},
		{"forward, a serial", EventQuery{CubeID: a.ID, Forward: true, AfterID: int64(n / 2), Serial: "MEQ0000007"}},
		{"forward, a source", EventQuery{CubeID: a.ID, Forward: true, AfterID: int64(n / 2), Source: "cube"}},
		{"forward, warnings", EventQuery{CubeID: a.ID, Forward: true, AfterID: int64(n / 2), MinLevel: &warn}},
		{"forward, with the server's", EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: int64(n / 2)}},
		{"forward, with the server's warnings", EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: int64(n / 2), MinLevel: &warn}},
		{"forward, a user", EventQuery{CubeID: a.ID, Forward: true, AfterID: int64(n / 2), UserID: anna.ID}},
		{"forward, a command", EventQuery{CubeID: a.ID, Forward: true, AfterID: int64(n / 2), CommandID: cmd.ID}},
		{"forward and before", EventQuery{CubeID: a.ID, Forward: true, AfterID: int64(n / 4), BeforeID: int64(n / 2)}},
		{"forward since", EventQuery{CubeID: a.ID, Forward: true, Since: mid}},
		{"forward, the other Cube", EventQuery{CubeID: b.ID, Forward: true, AfterID: int64(n + n/18)}},
		// The forward shapes a log route sends, the server's walk and a
		// level with each.
		{"forward by time", EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: int64(n / 4), Before: mid, MinLevel: &info}},
		{"forward since and before", EventQuery{CubeID: a.ID, Server: true, Forward: true, Since: start.Add(24 * time.Hour), Before: mid, MinLevel: &info}},
		{"forward since and kind", EventQuery{CubeID: a.ID, Server: true, Forward: true, Since: mid, Kind: "connected", MinLevel: &info}},
		{"forward, warnings of a kind", EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: int64(n / 2), Kind: "connected", MinLevel: &warn}},
		{"forward, errors", EventQuery{CubeID: a.ID, Server: true, Forward: true, MinLevel: &errs}},
		{"forward, a device", EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: int64(n / 2), Device: "0abc07", MinLevel: &info}},
		{"forward, a user with the server's", EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: int64(n / 2), UserID: anna.ID, MinLevel: &info}},
		{"forward, a command, with the server's and the audit's", EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: int64(n / 2), CommandID: cmd.ID, Audit: true, MinLevel: &info}},
		{"forward, every Cube", EventQuery{CubeIDs: []int64{a.ID, b.ID}, Server: true, Forward: true, AfterID: int64(n / 2), MinLevel: &info}},
	}
	setpoint, setpointIndex := setpointShapes(a.ID, b.ID, room, cmd.ID, n, start.Add(24*time.Hour), mid)
	shapes = append(shapes, setpoint...)
	// The shapes each walk of which reads migration 0011's index.
	warnIndex := map[string]bool{"warnings": true, "errors": true, "warnings and id": true,
		"warnings by time": true, "warnings, with the server's": true, "the server's warnings": true,
		"forward, warnings": true, "forward, with the server's warnings": true, "forward, errors": true, "windows, warnings": true}
	// The shapes each walk of which reads the index of its term, also with
	// the page's bound, which is a filter and no range of the walk.
	termIndex := map[string]string{"forward, a kind": "log_cube_kind", "forward, a source": "log_cube_source",
		"forward, a serial": "log_cube_serial", "with the server's, a source": "log_cube_source", "forward, warnings of a kind": "log_cube_kind"}
	maps.Copy(termIndex, setpointIndex)
	// Each walk as Events sends it: bounded by the newest row where the
	// page goes forward or has more than one walk.
	newest, err := s.NewestEventID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, sh := range shapes {
		walks, queries, bounded := pageWalks(sh.q)
		if bounded {
			for i := range queries {
				queries[i] = pageBound(queries[i], newest)
			}
		}
		var plan []string
		for _, cube := range walks {
			for _, wq := range queries {
				query, args := eventsQuery(wq, cube, 200)
				rows, err := s.db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+query, args...)
				if err != nil {
					t.Fatal(err)
				}
				for rows.Next() {
					var id, parent, unused int
					var detail string
					if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
						t.Fatal(err)
					}
					plan = append(plan, detail)
				}
				rows.Close()
			}
		}
		joined := strings.Join(plan, "; ")
		if sh.q.UserID != 0 && (!strings.Contains(joined, "log_user") || !strings.Contains(joined, "log_real_user")) {
			t.Errorf("%s: not by log_user and log_real_user: %s", sh.name, joined)
		}
		if sh.q.Windows != nil && sh.q.RoomID != 0 && strings.Contains(joined, "log USING INDEX log_cube ") {
			t.Errorf("%s: a walk of the Cube's rows: %s", sh.name, joined)
		}
		if strings.Contains(joined, "TEMP B-TREE") || strings.Contains(joined, "SCAN log") {
			t.Errorf("%s: %s", sh.name, joined)
		}
		if sh.q.Windows != nil {
			// no walk of the server's rows, and the windows' span is a range of
			// the walk's index (an id bound), not a read of the whole Cube
			if slices.Contains(walks, 0) {
				t.Errorf("%s: a walk of the server's rows: %v", sh.name, walks)
			}
			// a room's rows are looked up by id (roomRows), no walk of a span
			// and no id bounds of one
			byRoom := sh.q.RoomID != 0 && sh.q.CommandID == 0
			if byRoom && strings.Contains(joined, "log_cube_time") {
				t.Errorf("%s: id bounds read for a room's rows: %s", sh.name, joined)
			}
			if !byRoom && !strings.Contains(joined, "COVERING INDEX log_cube_time") {
				t.Errorf("%s: the id bounds of the windows are not read by the covering index log_cube_time: %s", sh.name, joined)
			}
			if byRoom && !strings.Contains(joined, "INTEGER PRIMARY KEY (rowid=?)") {
				t.Errorf("%s: the room's rows are not looked up by id: %s", sh.name, joined)
			}
			if !byRoom && sh.q.CommandID == 0 && !strings.Contains(joined, "rowid>?") {
				t.Errorf("%s: the windows' span is no range of the walk: %s", sh.name, joined)
			}
		}
		if warnIndex[sh.name] && strings.Count(joined, "USING INDEX log_cube_warn (") != len(walks) {
			t.Errorf("%s: not every walk reads log_cube_warn: %s", sh.name, joined)
		}
		if ix := termIndex[sh.name]; ix != "" && strings.Count(joined, "USING INDEX "+ix+" (")+strings.Count(joined, "USING COVERING INDEX "+ix+" (") != len(walks) {
			t.Errorf("%s: not every walk reads %s: %s", sh.name, ix, joined)
		}
		q := sh.q
		q.Limit = 200
		began := time.Now()
		page, err := s.Events(ctx, q)
		took := time.Since(began)
		if err != nil || len(page) == 0 {
			t.Fatalf("%s: %d events, %v", sh.name, len(page), err)
		}
		for i, e := range page {
			if !slices.Contains(walks, e.CubeID) || (q.Kind != "" && e.Kind != q.Kind) || (q.Serial != "" && e.Serial != q.Serial) ||
				(q.Device != "" && e.Device != q.Device) || (q.CommandID != 0 && e.CommandID != q.CommandID) ||
				(q.Source != "" && e.Source != q.Source) || (q.UserID != 0 && e.EffectiveUserID != q.UserID && e.RealUserID != q.UserID) || (q.MinLevel != nil && e.Level < *q.MinLevel) ||
				(q.RoomID != 0 && e.RoomID != q.RoomID) || (q.Setpoints && e.SetBy == "") || (q.NoProgram && (e.SetBy == "program" || e.SetBy == "linked")) ||
				(q.BeforeID > 0 && e.ID >= q.BeforeID) || (!q.Before.IsZero() && !e.Time.Before(q.Before)) ||
				(!q.Since.IsZero() && e.Time.Before(q.Since)) || (q.AfterID > 0 && e.ID <= q.AfterID) ||
				(i > 0 && !q.Forward && e.ID >= page[i-1].ID) || (i > 0 && q.Forward && e.ID <= page[i-1].ID) {
				t.Fatalf("%s: event %d: %+v", sh.name, i, e)
			}
		}
		for _, e := range page {
			if q.Windows == nil {
				break
			}
			// a page of windows holds rows of a room within a window, and no server row
			ok := e.CubeID != 0 && slices.ContainsFunc(q.Windows, func(w LogWindow) bool {
				return w.RoomID == e.RoomID && !e.Time.Before(w.From) && (w.To.IsZero() || e.Time.Before(w.To))
			})
			if !ok {
				t.Fatalf("%s: event outside the windows: %+v", sh.name, e)
			}
		}
		if q.UserID != 0 && !slices.ContainsFunc(page, func(e Event) bool { return e.EffectiveUserID == bruno.ID && e.RealUserID == anna.ID }) {
			t.Errorf("%s: anna's rows acting as bruno left out", sh.name)
		}
		t.Logf("%-16s %3d events in %8v: %s", sh.name, len(page), took, joined)
	}
	page, err := s.Events(ctx, EventQuery{CubeID: a.ID, Before: mid, Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM log WHERE cube_id = ? AND time < ? ORDER BY id DESC LIMIT 5`, a.ID, formatTime(mid))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for i := 0; rows.Next(); i++ {
		var id int64
		rows.Scan(&id)
		if i >= len(page) || page[i].ID != id {
			t.Fatalf("the page before %v: %+v, event %d is %d", mid, page, i, id)
		}
	}
	// A page forward is the oldest rows after its cursor, not the newest.
	after := int64(n / 2)
	fwd, err := s.Events(ctx, EventQuery{CubeID: a.ID, Server: true, Forward: true, AfterID: after, Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	next, err := s.db.QueryContext(ctx, `SELECT id FROM log WHERE (cube_id = ? OR cube_id IS NULL) AND id > ? AND visibility = 'read' ORDER BY id LIMIT 5`, a.ID, after)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	want := []int64{}
	for next.Next() {
		var id int64
		next.Scan(&id)
		want = append(want, id)
	}
	if got := eventIDs(fwd); !slices.Equal(got, want) {
		t.Fatalf("the page after %d: %v, want %v", after, got, want)
	}
}

// eventIDs are the ids of a page, in its order.
func eventIDs(page []Event) []int64 {
	out := []int64{}
	for _, e := range page {
		out = append(out, e.ID)
	}
	return out
}

// A prune hands over between its chunks: a flush during it is answered,
// the event written, while the prune goes on to the end. The prune waits
// after its first chunk, where the flush is asked, and after its second,
// where the flush is found answered and the prune not at its end
// (testkit.Gate). The flush waits in a channel with a buffer of one, so
// that the test sees it asked: through the writer's channel without one
// the flush is only met if its caller waits there already when the
// writer looks, which nothing of the test shows.
func TestEventsPruneYields(t *testing.T) {
	testkit.Swapping(t)
	keep := pruneChunk
	pruneChunk = 10
	// Registered before the writer starts, so run after it stopped.
	t.Cleanup(func() { pruneChunk, pruneStep = keep, nil })
	s := open(t, t.TempDir())
	ctx := context.Background()
	a, err := s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	fill(t, s, a.ID, 500, time.Now().Add(-60*24*time.Hour), time.Second)
	var first, second testkit.Gate
	releaseFirst, releaseSecond := first.Hold(), second.Hold()
	chunks := holdPrune(&first, &second)
	s.ev.flush = make(chan chan error, 1)
	startWriter(t, s)
	t.Cleanup(func() { releaseFirst(); releaseSecond() })
	first.Held(t, "the prune after its first chunk, at the writer's start")
	s.AddEvent(ev(a.ID, time.Now(), "hello", "", 1))
	fctx, cancel := context.WithTimeout(ctx, testkit.Scale(10*time.Second))
	defer cancel()
	flushed := make(chan error, 1)
	go func() { flushed <- s.FlushEvents(fctx) }()
	testkit.Eventually(t, "the flush asked of the writer", func() bool { return len(s.ev.flush) == 1 })
	releaseFirst()
	second.Held(t, "the prune after its second chunk")
	select {
	case err := <-flushed:
		if err != nil {
			t.Fatalf("the flush during the prune, held after chunk %d: %v", chunks.Load(), err)
		}
	case <-time.After(testkit.Scale(5 * time.Second)):
		t.Fatalf("the flush was not answered between the first and the second chunk (%d chunks)", chunks.Load())
	}
	if page, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Kind: "hello"}); len(page) != 1 {
		t.Fatalf("the flush during the prune: %d events", len(page))
	}
	releaseSecond()
	testkit.Eventually(t, "the prune's end", func() bool {
		page, _ := s.Events(ctx, EventQuery{CubeID: a.ID, Kind: "state", Limit: 1})
		return len(page) == 0
	}, testkit.For(10*time.Second))
}

// A done ctx ends a prune between two chunks; the writer's last write
// still follows.
func TestEventsPruneStops(t *testing.T) {
	testkit.Swapping(t)
	keep := pruneChunk
	pruneChunk = 10
	t.Cleanup(func() { pruneChunk, pruneStep = keep, nil })
	s := open(t, t.TempDir())
	a, err := s.AddCube(context.Background(), Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	fill(t, s, a.ID, 500, time.Now().Add(-60*24*time.Hour), time.Second)
	s.AddEvent(ev(a.ID, time.Now(), "hello", "", 1)) // queued before the writer runs
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var steps atomic.Int32
	pruneStep = func() {
		if steps.Add(1) == 2 {
			cancel()
		}
	}
	done := make(chan struct{})
	go func() { s.RunEvents(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(testkit.Scale(10 * time.Second)):
		t.Fatal("the writer did not stop")
	}
	var left int
	// The prune's own line is the server's (logPruned), not one of the 500.
	if err := s.db.QueryRow(`SELECT count(*) FROM log WHERE kind NOT IN ('hello', 'log_pruned')`).Scan(&left); err != nil || left != 480 {
		t.Fatalf("%d left after two chunks (%d steps), %v", left, steps.Load(), err)
	}
	if page, _ := s.Events(context.Background(), EventQuery{CubeID: a.ID, Kind: "hello"}); len(page) != 1 {
		t.Fatalf("the pending event: %d", len(page))
	}
}

// TestEventSize measures what a state event of the measured shape costs
// in the file, the indexes included: 2000 of them written and the WAL
// checkpointed. docs/store.md states the figure. The rows go through
// writeEvents in the writer's batches of flushAt, without the writer, so
// that the test measures the rows and does not wait for the writer.
func TestEventSize(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	s, a, _ := eventsStore(t, dir)
	ctx := context.Background()
	size := func() int64 {
		if _, err := s.db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
			t.Fatal(err)
		}
		fi, err := os.Stat(Path(dir))
		if err != nil {
			t.Fatal(err)
		}
		return fi.Size()
	}
	start := size()
	at := time.Now().UTC()
	const n = 2000
	sample := 0
	batch := make([]Event, 0, n)
	for i := 0; i < n; i++ {
		rf := fmt.Sprintf("0abc%02x", i%30)
		data := fmt.Sprintf(`{"kind":"state","device":%q,"state":{"rf_address":%q,"type":"radiator_thermostat","name":"Radiator %d","room_id":%d,"serial":"KEQ00000%02d","reported":true,`+
			`"state":{"mode":"auto","setpoint":21.5,"actual_temp":20.3,"valve_pct":%d,"battery_low":false,"error":false,"link_error":false},"last_seen":"2026-11-06T20:00:00.000Z"},`+
			`"changes":{"valve_pct":{"from":20,"to":%d}},"time":"2026-11-06T20:00:%02d.123456789+01:00"}`, rf, rf, i%30, 1+i%8, i%30, i%100, i%100, i%60)
		sample = len(data)
		batch = append(batch, Event{CubeID: a.ID, Time: at.Add(time.Duration(i) * time.Second), Kind: "state", Source: "device", Device: rf,
			Serial: fmt.Sprintf("MEQ00000%02d", i%30), Data: json.RawMessage(data)})
	}
	for part := range slices.Chunk(batch, flushAt) {
		if err := s.writeEvents(ctx, part); err != nil {
			t.Fatal(err)
		}
	}
	grown := size() - start
	per := grown / n
	t.Logf("a state event of %d bytes of JSON takes %d bytes in the file, indexes included (%d events, %d bytes)", sample, per, n, grown)
	if per > 1024 {
		t.Fatalf("%d bytes per event, more than 1 KB", per)
	}
}

// LastStates is the newest state row with a valid state of each serial
// asked for, read through log_cube_serial without a sort: a row without a
// state, of another kind, device or Cube is not it.
func TestEventsLastStates(t *testing.T) {
	t.Parallel()
	s, a, b := eventsStore(t, t.TempDir())
	ctx := context.Background()
	row := func(cube int64, kind, serial, data string) {
		if err := s.InsertEvent(ctx, Event{CubeID: cube, Kind: kind, Source: "device", Serial: serial, Data: json.RawMessage(data)}); err != nil {
			t.Fatal(err)
		}
	}
	valid := func(temp string) string { return `{"state":{"state":{"mode":"manual","setpoint":` + temp + `}}}` }
	row(a.ID, "state", "MEQ0000001", valid("17"))
	row(a.ID, "state", "MEQ0000001", valid("19"))
	row(a.ID, "state", "MEQ0000001", `{"state":{"reported":false}}`)
	row(a.ID, "battery", "MEQ0000001", valid("20"))
	row(a.ID, "state", "MEQ0000002", valid("21"))
	row(b.ID, "state", "MEQ0000001", valid("22"))
	row(a.ID, "state", "MEQ0000003", `{"state":{}}`)
	got, err := s.LastStates(ctx, a.ID, []string{"MEQ0000001", "MEQ0000002", "MEQ0000003", "MEQ0000004"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || string(got["MEQ0000001"]) != valid("19") || string(got["MEQ0000002"]) != valid("21") {
		t.Errorf("last states: %s", got)
	}
	// A row whose data is broken is passed over, for the older one.
	if _, err := s.db.Exec(`UPDATE log SET data = '{' WHERE data = ?`, valid("19")); err != nil {
		t.Fatal(err)
	}
	got, err = s.LastStates(ctx, a.ID, []string{"MEQ0000001", "MEQ0000002"})
	if err != nil || string(got["MEQ0000001"]) != valid("17") || string(got["MEQ0000002"]) != valid("21") {
		t.Errorf("beside a broken row: %s %v", got, err)
	}
	rows, err := s.db.Query("EXPLAIN QUERY PLAN "+lastStateQuery, a.ID, "MEQ0000001")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detail)
	}
	if p := strings.Join(plan, "; "); !strings.Contains(p, "log_cube_serial (cube_id=? AND serial=?)") || strings.Contains(p, "TEMP B-TREE") {
		t.Errorf("the plan: %s", p)
	}
}

// A row written between a move to no room and the new life lies in no
// room; a windowed page of the room the device left holds it (roomRows),
// and the page of a room it did not leave does not.
func TestEventsRoomOfADeviceMovedToNoRoom(t *testing.T) {
	t.Parallel()
	s, a, _ := eventsStore(t, t.TempDir())
	ctx := t.Context()
	rooms, err := s.SyncRooms(ctx, a.ID, []uint8{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	res, err := s.db.Exec(`INSERT INTO devices (uuid, device_key, serial, rf_address, cube_id, room_id, started_at, ended_at, created_at, updated_at)
		VALUES ('00000000-0000-8000-8000-000000000001', x'01', 'KEQ0000000', '0abc01', ?, ?, ?, ?, ?, ?)`,
		a.ID, rooms[0].ID, formatTime(now.Add(-time.Hour)), formatTime(now), formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	old, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO devices (uuid, device_key, life, serial, rf_address, cube_id, started_at, created_at, updated_at)
		VALUES ('00000000-0000-8000-8000-000000000002', x'01', 1, 'KEQ0000000', '0abc01', ?, ?, ?, ?)`,
		a.ID, formatTime(now), formatTime(now), formatTime(now)); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertEvent(ctx, Event{CubeID: a.ID, Time: now.Add(-time.Minute), Kind: "state", Serial: "KEQ0000000",
		DeviceID: old, SetBy: "device", Visibility: VisibilityRead, Data: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	// and a line of that life that names no serial
	if err := s.InsertEvent(ctx, Event{CubeID: a.ID, Time: now.Add(-time.Minute), Kind: "structure",
		DeviceID: old, Visibility: VisibilityRead, Data: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	for _, room := range rooms {
		for _, setpoints := range []bool{false, true} {
			page, err := s.Events(ctx, EventQuery{CubeIDs: []int64{a.ID}, RoomID: room.ID, Setpoints: setpoints,
				Windows: []LogWindow{{RoomID: rooms[0].ID, CubeID: a.ID}, {RoomID: rooms[1].ID, CubeID: a.ID}}})
			if err != nil {
				t.Fatal(err)
			}
			want := 0
			if room.ID == rooms[0].ID {
				want = 2
				if setpoints {
					want = 1
				}
			}
			if len(page) != want {
				t.Errorf("room %d, setpoints %v: %d rows, want %d", room.ID, setpoints, len(page), want)
			}
		}
	}
}

// A row's Ref is given its id once written, and a row whose Like it is
// names it in its data's summary, written in the same batch or a later
// one; a row never written has no id, and its count names none.
func TestEventRefs(t *testing.T) {
	t.Parallel()
	s, cube, _ := eventsStore(t, t.TempDir())
	ctx := context.Background()
	at := time.Now()
	first, lost := &LogRef{}, &LogRef{}
	row := func(n int, ref, like *LogRef) Event {
		e := ev(cube.ID, at, "proxy_connected", "", n)
		e.Ref, e.Like = ref, like
		return e
	}
	s.AddEvent(row(1, first, nil))
	s.AddEvent(row(2, nil, first))
	if err := s.FlushEvents(ctx); err != nil {
		t.Fatal(err)
	}
	if first.ID() == 0 {
		t.Fatal("the written row's ref has no id")
	}
	s.AddEvent(row(3, nil, first))
	s.AddEvent(row(4, nil, lost))
	if err := s.FlushEvents(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Events(ctx, EventQuery{CubeID: cube.ID, Forward: true, Limit: 10})
	if err != nil || len(rows) != 4 {
		t.Fatal(len(rows), err)
	}
	if rows[0].ID != first.ID() {
		t.Errorf("the ref's id %d, the row's %d", first.ID(), rows[0].ID)
	}
	want := fmt.Sprintf(`"summary":{"like":%d}`, first.ID())
	for i, has := range []bool{false, true, true, false} {
		if got := strings.Contains(string(rows[i].Data), want); got != has {
			t.Errorf("row %d: %s", i+1, rows[i].Data)
		}
	}
	if strings.Contains(string(rows[3].Data), "like") {
		t.Errorf("a count of a row never written names one: %s", rows[3].Data)
	}
}
