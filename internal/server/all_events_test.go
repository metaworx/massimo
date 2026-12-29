// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"maps"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/view"
)

// The serials of the two Cubes of these tests.
const firstSN, otherSN = "KEQ0000100", "KEQ0000200"

// twoCubes starts a server over two fake Cubes, KEQ0000100 and KEQ0000200,
// and returns once both are connected.
func twoCubes(t *testing.T, opts ...startOpt) *rig {
	t.Helper()
	_, addr := cubewatch.Start(t, cubewatch.WithGreeting(recorded(t)))
	r := startServer(t, append([]startOpt{alsoCube(CubeConfig{Serial: otherSN, Addr: addr})}, opts...)...)
	testkit.Ready(t, runtimeOf(t, r.s, otherSN).client)
	runtimeOf(t, r.s, otherSN).pumpSync(t)
	return r
}

// openAll opens the stream of all Cubes, with a query and a token, "" for
// none.
func openAll(t *testing.T, ts *httptest.Server, query, token string) *testkit.Watch[testkit.Event] {
	t.Helper()
	opts := []testkit.RequestOption{testkit.WithoutContentType(), testkit.OpenBody(), testkit.WithoutEmptyToken()}
	resp, _ := testkit.Request(t, ts.URL, "GET", "/api/v1/events"+query, token, "", opts...)
	if resp.StatusCode != 200 {
		resp.Body.Close()
		t.Fatalf("stream of all Cubes: %d", resp.StatusCode)
	}
	return testkit.StreamWatch(t, resp.Body)
}

// devicesOn is how many devices' state a Cube's stream starts with.
func (r *rig) devicesOn(sn string) int {
	return len(r.s.devicesOf(runtimeOf(r.t, r.s, sn), view.KindDefault))
}

// allState reads the state the stream of all Cubes starts with, and
// returns it with the id of its last event.
func (r *rig) allState(evs *testkit.Watch[testkit.Event]) (string, testkit.Cursor) {
	r.t.Helper()
	got, c := evs.AwaitN(r.t, 0, "the state of both Cubes' devices", r.devicesOn(firstSN)+r.devicesOn(otherSN), testkit.Kind("state"))
	return got[len(got)-1].ID, c
}

// fields are an event's data.
func fields(t *testing.T, e testkit.Event) map[string]any {
	t.Helper()
	return testkit.DecodeJSON[map[string]any](t, e.Data)
}

// eventLines is each event of evs as "<kind> <cube_serial> <n>", n its
// summary's, "-" where the event has no cube_serial or no n.
func eventLines(t *testing.T, evs []testkit.Event, kinds ...string) []string {
	t.Helper()
	var out []string
	for _, e := range evs {
		if !slices.Contains(kinds, e.Kind) {
			continue
		}
		f := fields(t, e)
		sn, ok := f["cube_serial"].(string)
		if !ok {
			sn = "-"
		}
		n := "-"
		if sum, ok := f["summary"].(map[string]any); ok {
			if v, ok := sum["n"].(float64); ok {
				n = strconv.Itoa(int(v))
			}
		}
		out = append(out, e.Kind+" "+sn+" "+n)
	}
	return out
}

// serverMark sends a test event of the server's, no Cube's.
func serverMark(s *Server, n int) {
	s.logServer(event{Kind: "test", Source: "system", Summary: map[string]any{"n": n}, Time: time.Now()})
}

// end is the last event a test sends: it reaches a stream after all that
// was published before it.
const end = 99

func isEnd(e testkit.Event) bool {
	return e.Kind == "test" && strings.Contains(e.Data, `"n":`+strconv.Itoa(end))
}

// The stream of all Cubes carries what the two Cubes' streams carry, each
// Cube's in its order and named by its serial, and what both carry, the
// server's events and a notification, once and with no Cube's serial.
func TestAllStreamCarriesEachCubesEvents(t *testing.T) {
	t.Parallel()
	r := twoCubes(t)
	ts, s := r.ts, r.s
	first, other := runtimeOf(t, s, firstSN), runtimeOf(t, s, otherSN)
	ofFirst := openCubeStream(t, ts, firstSN, "", "", nil)
	ofOther := openCubeStream(t, ts, otherSN, "", "", nil)
	all := openAll(t, ts, "", "")
	_, from := r.allState(all)
	// the state the stream starts with is each Cube's, named
	states := map[string]int{}
	for _, e := range all.Since(0, testkit.Kind("state")) {
		states[fields(t, e)["cube_serial"].(string)]++
	}
	if states[firstSN] != r.devicesOn(firstSN) || states[otherSN] != r.devicesOn(otherSN) {
		t.Fatalf("states by Cube %v", states)
	}

	mark(first, 1)
	mark(other, 2)
	serverMark(s, 3)
	mark(other, 4)
	s.streamNotification(0, notify.Notification{Kind: notify.KindUpdate, Time: time.Now(), URL: "/"})
	mark(first, 5)
	serverMark(s, end)
	all.Await(t, from, "the last event", isEnd)
	got := eventLines(t, all.Since(from, nil), "test", "notification")
	want := []string{"test " + firstSN + " 1", "test " + otherSN + " 2", "test - 3", "test " + otherSN + " 4",
		"notification - -", "test " + firstSN + " 5", "test - 99"}
	if !slices.Equal(got, want) {
		t.Fatalf("the stream of all Cubes\n%v\nwant\n%v", got, want)
	}
	// and each Cube's stream has the same data, but for the serial
	var merged []string
	for _, e := range all.Since(from, testkit.Kind("test")) {
		f := fields(t, e)
		delete(f, "cube_serial")
		b, _ := json.Marshal(f)
		merged = append(merged, string(b))
	}
	for _, w := range []*testkit.Watch[testkit.Event]{ofFirst, ofOther} {
		w.Await(t, 0, "the last event of a Cube's stream", isEnd)
		for _, e := range w.Since(0, testkit.Kind("test")) {
			b, _ := json.Marshal(fields(t, e))
			if !slices.Contains(merged, string(b)) {
				t.Errorf("not on the stream of all Cubes: %s", b)
			}
		}
	}
}

// A client that names the last id it read gets what came since, from each
// Cube in its order, and no state; what every Cube's ring holds a copy of,
// once, and not again what it read before.
func TestAllStreamResumes(t *testing.T) {
	t.Parallel()
	r := twoCubes(t)
	ts, s := r.ts, r.s
	first, other := runtimeOf(t, s, firstSN), runtimeOf(t, s, otherSN)
	all := openAll(t, ts, "", "")
	_, from := r.allState(all)
	serverMark(s, 1) // the last event the client reads: both rings hold it
	read, _ := all.Await(t, from, "the server's event", testkit.Kind("test"))
	mark(other, 2)
	mark(first, 3)
	serverMark(s, 4)
	mark(other, 5)
	for name, w := range map[string]*testkit.Watch[testkit.Event]{
		"parameter": openAll(t, ts, "?last_event_id="+read.ID, ""),
		"header":    readStreamFrom(t, ts.URL+"/api/v1/events", read.ID),
	} {
		serverMark(s, end)
		w.Await(t, 0, name+": the last event", isEnd)
		got := eventLines(t, w.Since(0, nil), "state", "resync", "test")
		got = got[:slices.Index(got, "test - 99")]
		want := []string{"test " + otherSN + " 2", "test " + firstSN + " 3", "test - 4", "test " + otherSN + " 5"}
		// the Cubes' own keep their order; the merge is by time
		slices.Sort(want)
		sorted := slices.Sorted(slices.Values(got))
		sorted = slices.DeleteFunc(sorted, func(e string) bool { return e == "test - 99" })
		if !slices.Equal(sorted, want) {
			t.Fatalf("%s: resumed with %v, want %v", name, got, want)
		}
		if slices.Index(got, "test "+otherSN+" 2") > slices.Index(got, "test "+otherSN+" 5") {
			t.Fatalf("%s: a Cube's events out of order: %v", name, got)
		}
	}
}

// While the Cubes go on publishing, a client that resumes from any event
// it read gets with what it had read every event exactly once.
func TestAllStreamLosesAndDoublesNothing(t *testing.T) {
	t.Parallel()
	r := twoCubes(t)
	ts, s := r.ts, r.s
	first, other := runtimeOf(t, s, firstSN), runtimeOf(t, s, otherSN)
	all := openAll(t, ts, "", "")
	_, from := r.allState(all)
	// few enough that a client's channel holds them all
	const rounds = 25
	var want []string
	for n := 1; n <= rounds; n++ {
		want = append(want, "test "+firstSN+" "+strconv.Itoa(n), "test "+otherSN+" "+strconv.Itoa(100+n), "test - "+strconv.Itoa(200+n))
	}
	want = append(want, "test - "+strconv.Itoa(end))
	half := make(chan struct{})
	var publisher sync.WaitGroup
	publisher.Go(func() {
		for n := 1; n <= rounds; n++ {
			if n == rounds/2 {
				<-half
			}
			mark(first, n)
			mark(other, 100+n)
			serverMark(s, 200+n)
		}
		serverMark(s, end)
	})
	defer publisher.Wait()
	// the resumptions from here run beside the second half
	early, _ := all.AwaitN(t, from, "the first rounds", rounds, testkit.Kind("test"))
	close(half)
	resumed := map[int]*testkit.Watch[testkit.Event]{}
	for _, k := range []int{0, 1, 2, 7, rounds - 1} {
		resumed[k] = openAll(t, ts, "?last_event_id="+early[k].ID, "")
	}
	for k, w := range resumed {
		w.Await(t, 0, "the last event", isEnd)
		got := append(eventLines(t, early[:k+1], "test"), eventLines(t, w.Since(0, nil), "test", "state", "resync")...)
		slices.Sort(got)
		if sorted := slices.Sorted(slices.Values(want)); !slices.Equal(got, sorted) {
			t.Errorf("resumed after event %d: %v\nwant %v", k, got, sorted)
		}
	}
}

// A replay writes a copy in its place among a Cube's events, as the Cube
// published them, whatever their times: a copy written after a later event
// of the Cube would be behind a cursor that had passed it. The order of the
// copies among themselves, where one Cube's replay lacks one, is
// TestAllStreamReplaysCopiesInTheirOrder's.
func TestAllStreamReplaysCopiesInTheirPlace(t *testing.T) {
	t.Parallel()
	r := twoCubes(t)
	ts, s := r.ts, r.s
	first := runtimeOf(t, s, firstSN)
	all := openAll(t, ts, "", "")
	id, _ := r.allState(all)
	serverMark(s, 1)
	// published after the copy, made before it
	first.send(event{Kind: "test", Summary: map[string]any{"n": 2}, Time: time.Now().Add(-time.Hour)})
	serverMark(s, end)
	w := openAll(t, ts, "?last_event_id="+id, "")
	w.Await(t, 0, "the last event", isEnd)
	got := eventLines(t, w.Since(0, nil), "test")
	if want := []string{"test - 1", "test " + firstSN + " 2", "test - 99"}; !slices.Equal(got, want) {
		t.Fatalf("replayed %v, want %v", got, want)
	}
}

// Cut after any id it wrote, and resumed from there, a resumption that
// resynced one Cube and replayed the other gives with what was read before
// the cut every event of the other Cube and every copy exactly once.
func TestAllStreamResumesFromEveryIDOfAResumption(t *testing.T) {
	t.Parallel()
	for _, lost := range []string{firstSN, otherSN} {
		kept := map[string]string{firstSN: otherSN, otherSN: firstSN}[lost]
		t.Run(lost, func(t *testing.T) {
			t.Parallel()
			r := twoCubes(t)
			ts, s := r.ts, r.s
			all := openAll(t, ts, "", "")
			_, from := r.allState(all)
			serverMark(s, 1)
			read, _ := all.Await(t, from, "the server's event", testkit.Kind("test"))
			here := runtimeOf(t, s, kept)
			mark(here, 2)
			serverMark(s, 3)
			for range replaySize + 2 {
				mark(runtimeOf(t, s, lost), 0)
			}
			mark(here, 4)
			serverMark(s, 5)
			first := openAll(t, ts, "?last_event_id="+read.ID, "")
			first.Await(t, 0, "the newest event", testkit.Kind("test", `"n":5`))
			evs := first.Since(0, nil)
			want := []string{"test - 3", "test - 5", "test - 99", "test " + kept + " 2", "test " + kept + " 4"}
			cut := map[int]*testkit.Watch[testkit.Event]{}
			for i, e := range evs {
				if e.ID != "" {
					cut[i] = openAll(t, ts, "?last_event_id="+e.ID, "")
				}
			}
			if len(cut) < 5 {
				t.Fatalf("%d ids to cut at: %v", len(cut), evs)
			}
			serverMark(s, end)
			for i, w := range cut {
				w.Await(t, 0, "the last event", isEnd)
				got := append(eventLines(t, evs[:i+1], "test"), eventLines(t, w.Since(0, nil), "test")...)
				slices.Sort(got)
				if !slices.Equal(got, want) {
					t.Errorf("cut after event %d (%s): %v\nwant %v", i, evs[i].Kind, got, want)
				}
			}
		})
	}
}

// Every copy moves each Cube's item of the cursor, so that a Cube with
// nothing of its own to say is resumed after more copies than its ring
// holds.
func TestAllStreamMovesTheCursorWithCopies(t *testing.T) {
	t.Parallel()
	r := twoCubes(t)
	ts, s := r.ts, r.s
	all := openAll(t, ts, "", "")
	_, from := r.allState(all)
	// in turns that the client's channel holds
	var last testkit.Event
	for n := 0; n < replaySize+100; {
		for range 40 {
			n++
			serverMark(s, 1000+n)
		}
		last, from = all.Await(t, from, "the turn's last event", testkit.Kind("test", `"n":`+strconv.Itoa(1000+n)))
	}
	// one more, so that its id has what every Cube brought before it
	serverMark(s, 1)
	last, _ = all.Await(t, from, "one more", testkit.Kind("test", `"n":1}`))
	w := openAll(t, ts, "?last_event_id="+last.ID, "")
	serverMark(s, end)
	w.Await(t, 0, "the last event", isEnd)
	if got := eventLines(t, w.Since(0, nil), "state", "resync", "test"); !slices.Equal(got, []string{"test - 99"}) {
		t.Fatalf("resumed with %d lines, want the last event alone: %.300v", len(got), got)
	}
}

// Where one Cube's replay lacks a copy that the other's holds, and the
// times put a later copy first, the earlier one is written before it.
func TestAllStreamReplaysCopiesInTheirOrder(t *testing.T) {
	t.Parallel()
	r := twoCubes(t)
	ts, s := r.ts, r.s
	first, other := runtimeOf(t, s, firstSN), runtimeOf(t, s, otherSN)
	head := func(rt *runtime) string {
		rt.subsMu.Lock()
		defer rt.subsMu.Unlock()
		return rt.cubeSerial() + ":" + rt.streamID(rt.seq)
	}
	before := head(first)
	// made later than what follows it
	first.send(event{Kind: "test", Summary: map[string]any{"n": 2}, Time: time.Now().Add(time.Hour)})
	serverMark(s, 1)
	past := head(other)
	serverMark(s, 3)
	w := openAll(t, ts, "?last_event_id="+before+","+past, "")
	serverMark(s, end)
	w.Await(t, 0, "the last event", isEnd)
	got := slices.Sorted(slices.Values(eventLines(t, w.Since(0, nil), "test", "resync")))
	if want := []string{"test - 1", "test - 3", "test - 99", "test " + firstSN + " 2"}; !slices.Equal(got, want) {
		t.Fatalf("replayed %v, want %v", got, want)
	}
}

// A runtime that has learned the serial another one serves, and is not
// removed yet, is not on the stream, whose cursor stays the other's.
func TestAllStreamTakesOneRuntimePerSerial(t *testing.T) {
	t.Parallel()
	r := startServer(t)
	ts, s := r.ts, r.s
	second := s.newRuntime(CubeConfig{Addr: "127.0.0.1:9"}, "127.0.0.1:9")
	if err := s.register(second); err != nil {
		t.Fatal(err)
	}
	defer s.unregister(second) // never started
	second.learnSerial(firstSN)
	all := openAll(t, ts, "", "")
	_, from := all.AwaitN(t, 0, "the state", r.devicesOn(firstSN), testkit.Kind("state"))
	mark(r.rt, 1)
	read, _ := all.Await(t, from, "the event", testkit.Kind("test"))
	if n := strings.Count(read.ID, firstSN+":"); n != 1 {
		t.Errorf("the serial %d times in the cursor %q", n, read.ID)
	}
	mark(r.rt, 2)
	w := openAll(t, ts, "?last_event_id="+read.ID, "")
	serverMark(s, end)
	w.Await(t, 0, "the last event", isEnd)
	got := eventLines(t, w.Since(0, nil), "state", "resync", "test")
	if want := []string{"test " + firstSN + " 2", "test - 99"}; !slices.Equal(got, want) {
		t.Errorf("resumed with %v, want %v", got, want)
	}
}

// A Cube without a serial yet is not resumed, and no resync says so: it
// would name no Cube.
func TestAllStreamSendsNoNamelessResync(t *testing.T) {
	t.Parallel()
	r := startServer(t, withCubes(CubeConfig{Addr: testkit.RefusedAddr(t)}))
	ts, s := r.ts, r.s
	w := openAll(t, ts, "?last_event_id=x:y", "")
	serverMark(s, end)
	w.Await(t, 0, "the last event", isEnd)
	w.HasNot(t, 0, "a resync that names no Cube", testkit.Kind("resync"))
}

// A Cube whose part of the cursor cannot be resumed is a resync of its own,
// with its devices' state; the other Cube resumes, and what the Cube's ring
// held a copy of comes from the other, once.
func TestAllStreamResyncsOneCube(t *testing.T) {
	t.Parallel()
	for _, lost := range []string{firstSN, otherSN} {
		kept := map[string]string{firstSN: otherSN, otherSN: firstSN}[lost]
		t.Run(lost, func(t *testing.T) {
			t.Parallel()
			r := twoCubes(t)
			ts, s := r.ts, r.s
			all := openAll(t, ts, "", "")
			id, _ := r.allState(all)
			serverMark(s, 1)
			mark(runtimeOf(t, s, kept), 2)
			gone := runtimeOf(t, s, lost)
			for range replaySize + 2 {
				mark(gone, 3)
			}
			w := openAll(t, ts, "?last_event_id="+id, "")
			serverMark(s, end)
			w.Await(t, 0, "the last event", isEnd)
			var want []string
			want = append(want, "resync "+lost+" -")
			for range r.devicesOn(lost) {
				want = append(want, "state "+lost+" -")
			}
			got := eventLines(t, w.Since(0, nil), "state", "resync", "test")
			if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
				t.Fatalf("the Cube that cannot resume: %v, want it to begin %v", got, want)
			}
			rest := slices.Sorted(slices.Values(got[len(want):]))
			if wantRest := slices.Sorted(slices.Values([]string{"test - 1", "test " + kept + " 2", "test - 99"})); !slices.Equal(rest, wantRest) {
				t.Fatalf("after it: %v, want %v", rest, wantRest)
			}
		})
	}
}

// A Cube removed or added ends the stream; the new one resumes the Cubes
// that stayed, and sends what came since once, the removed Cube being the
// first.
func TestAllStreamEndsWithTheCubes(t *testing.T) {
	t.Parallel()
	r := twoCubes(t, stored())
	ts, s := r.ts, r.s
	all := openAll(t, ts, "", "")
	_, from := r.allState(all)
	serverMark(s, 1)
	read, _ := all.Await(t, from, "the server's event", testkit.Kind("test"))
	if code, out := do(t, ts, "DELETE", "/api/v1/cubes/"+firstSN, ""); code != 200 {
		t.Fatalf("delete %d %v", code, out)
	}
	testkit.Eventually(t, "the stream's end at the removal", all.Ended)
	serverMark(s, 2)
	w := openAll(t, ts, "?last_event_id="+read.ID, "")
	serverMark(s, end)
	w.Await(t, 0, "the last event", isEnd)
	var got []string
	for _, e := range eventLines(t, w.Since(0, nil), "state", "resync", "test") {
		if strings.HasPrefix(e, "test") {
			got = append(got, e)
		} else if strings.Contains(e, firstSN) {
			t.Errorf("of the removed Cube: %s", e)
		}
	}
	if want := []string{"test - 2", "test - 99"}; !slices.Equal(got, want) {
		t.Fatalf("after the removal: %v, want %v", got, want)
	}

	if code, out := do(t, ts, "POST", "/api/v1/cubes", `{"serial":"`+firstSN+`","address":"`+r.addr+`"}`); code != 201 {
		t.Fatalf("add %d %v", code, out)
	}
	testkit.Eventually(t, "the stream's end at the addition", w.Ended)
}

// A Cube served by its address alone has no serial until it answers: the
// stream of all Cubes ends once the server learns it, and the next one
// names the Cube.
func TestAllStreamEndsWhenASerialIsLearned(t *testing.T) {
	t.Parallel()
	fc, addr := cubewatch.Start(t, cubewatch.WithGreeting(recorded(t)))
	fc.Pause()
	r := startServer(t, withCubes(CubeConfig{Addr: addr}), editOptions(func(o *Options) { o.PollInterval = time.Hour }))
	ts := r.ts
	all := openAll(t, ts, "", "")
	if err := fc.Resume(); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the stream's end", all.Ended)
	next := openAll(t, ts, "", "")
	state, _ := next.Await(t, 0, "the Cube's state", testkit.Kind("state"))
	if sn := fields(t, state)["cube_serial"]; sn != firstSN {
		t.Errorf("cube_serial %v", sn)
	}
}

// A stream that has ended, its client gone or fallen behind, leaves no
// subscriber with any Cube; a client that falls behind ends its own.
func TestAllStreamLeavesNoSubscriber(t *testing.T) {
	t.Parallel()
	r := twoCubes(t)
	ts, s := r.ts, r.s
	first, other := runtimeOf(t, s, firstSN), runtimeOf(t, s, otherSN)
	subscribers := func() int {
		n := 0
		for _, rt := range []*runtime{first, other} {
			rt.subsMu.Lock()
			n += len(rt.subs)
			rt.subsMu.Unlock()
		}
		return n
	}
	all := openAll(t, ts, "", "")
	_, from := r.allState(all)
	// the Cube's side of falling behind: its subscriber is dropped and told
	// to end, and then the other Cube's, which must not end it twice
	drop := func(rt *runtime) {
		rt.subsMu.Lock()
		defer rt.subsMu.Unlock()
		for ch, sub := range rt.subs {
			delete(rt.subs, ch)
			sub.end()
		}
	}
	drop(other)
	testkit.Eventually(t, "the stream's end", all.Ended)
	testkit.Eventually(t, "no subscriber left", func() bool { return subscribers() == 0 })
	all.HasNot(t, from, "an event after the end", testkit.Kind("test"))

	// a full channel, the publisher going on: one end, no Cube held up
	gone, once := make(chan struct{}), new(sync.Once)
	ch := make(chan event)
	for _, rt := range []*runtime{first, other} {
		rt.subsMu.Lock()
		rt.subs[ch] = &subscriber{gone: gone, goneOnce: once, part: "p"}
		rt.subsMu.Unlock()
	}
	mark(first, 1)
	mark(other, 2)
	select {
	case <-gone:
	default:
		t.Fatal("the full subscriber was not told to end")
	}
	if n := subscribers(); n != 0 {
		t.Fatalf("%d subscribers left", n)
	}

	// a client that goes
	resp, _ := testkit.Request(t, ts.URL, "GET", "/api/v1/events", "", "", testkit.WithoutContentType(), testkit.OpenBody(), testkit.WithoutEmptyToken())
	testkit.Eventually(t, "a subscriber with each Cube", func() bool { return subscribers() == 2 })
	resp.Body.Close()
	testkit.Eventually(t, "none once the client has gone", func() bool { return subscribers() == 0 })
}

// The stream of all Cubes takes a ticket of its own, once, and no Cube's;
// its ticket opens no Cube's stream.
func TestAllStreamTicket(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(Options{Token: "secret"}))
	ts := r.ts
	all := func() string {
		code, text := callAPI(t, ts, "POST", "/api/v1/events/ticket", "secret", "")
		if code != 200 {
			t.Fatalf("ticket: %d %s", code, text)
		}
		return testkit.DecodeJSON[map[string]any](t, text)["ticket"].(string)
	}
	status := func(path string) int {
		return send(t, "GET", ts.URL+path, "").StatusCode
	}
	ticket := all()
	openAll(t, ts, "?ticket="+ticket, "")
	if code := status("/api/v1/events?ticket=" + ticket); code != 401 {
		t.Errorf("a ticket used twice: %d", code)
	}
	if code := status("/api/v1/events?ticket=" + ticketFor(t, ts, "secret", firstSN)); code != 401 {
		t.Errorf("a Cube's ticket on the stream of all: %d", code)
	}
	if code := status("/api/v1/cubes/" + firstSN + "/events?ticket=" + all()); code != 401 {
		t.Errorf("the ticket of all on a Cube's stream: %d", code)
	}
	if code := status("/api/v1/events"); code != 401 {
		t.Errorf("without a token: %d", code)
	}
}

// Without a Cube there is no stream and no ticket.
func TestAllStreamWithoutACube(t *testing.T) {
	t.Parallel()
	r := startServer(t, withCubes())
	for _, c := range [][2]string{{"GET", "/api/v1/events"}, {"POST", "/api/v1/events/ticket"}} {
		code, out := do(t, r.ts, c[0], c[1], "")
		refusedWithCode(t, c[0], code, out, 404, "cube_none", "null")
	}
}

// The stream of all Cubes ends at a key revoked, and gives a caller without
// audit none of what a Cube's stream gives only with it.
func TestAllStreamKeepsTheCallersRights(t *testing.T) {
	t.Parallel()
	r := twoCubes(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	r.keepAliveByTest()
	viewer := userToken(t, st, "viewer1", store.RoleViewer)
	owner := userToken(t, st, "owner1", store.RoleOwner)
	ofViewer := openAll(t, ts, "", viewer)
	ofOwner := openAll(t, ts, "", owner)
	s.logServer(event{Kind: "login_failed", Source: "server", Level: "warn", Time: time.Now(), audit: true})
	s.streamNotification(mustUser(t, st, "viewer1").ID, notify.Notification{Kind: notify.KindUpdate, Time: time.Now(), URL: "/"})
	serverMark(s, end)
	ofViewer.Await(t, 0, "the end on the viewer's", isEnd)
	ofOwner.Await(t, 0, "the end on the owner's", isEnd)
	ofViewer.HasNot(t, 0, "a sign-in's line on a viewer's stream", testkit.Kind("login_failed"))
	if n := len(ofViewer.Since(0, testkit.Kind("notification"))); n != 1 {
		t.Errorf("the viewer's stream has its notification %d times, want once", n)
	}
	ofOwner.HasNot(t, 0, "another user's notification", testkit.Kind("notification"))
	if n := len(ofOwner.Since(0, testkit.Kind("login_failed"))); n != 1 {
		t.Errorf("the owner's stream has the line %d times, want once", n)
	}

	toks, err := st.Tokens(t.Context(), mustUser(t, st, "viewer1").ID)
	if err != nil || len(toks) != 1 {
		t.Fatalf("the viewer's tokens: %v %v", toks, err)
	}
	if _, err := st.RevokeToken(t.Context(), toks[0].ID); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("after the revocation", []eventStream{ofOwner}, []eventStream{ofViewer})
}

// A cursor's items that are not of its form, a part given again and a
// cursor past its bound resume nothing; a number of the copies not issued,
// or of another run, is none.
func TestMergedCursor(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]map[string]string{
		"":                                    {},
		"garbage":                             {},
		firstSN + ":a-1," + otherSN + ":b-2":  {firstSN: "a-1", otherSN: "b-2"},
		":a-1," + otherSN + ":,x,*:c-3":       {copiesPart: "c-3"},
		firstSN + ":a-1," + firstSN + ":a-9":  {firstSN: "a-1"},
		strings.Repeat("x", maxCursorBytes+1): {},
		firstSN + ":a-1," + strings.Repeat(",", maxCursorBytes): {},
	} {
		if got := parseCursor(in); !maps.Equal(got, want) {
			t.Errorf("%.60q: %v, want %v", in, got, want)
		}
	}
	if got := formatCursor(map[string]string{"b": "2", "a": "1"}, []string{"a", "c", "b"}); got != "a:1,b:2" {
		t.Errorf("cursor %q", got)
	}
	s := New(Options{})
	s.copies = 5
	for id, want := range map[string]uint64{s.copyEpoch() + "-4": 4, s.copyEpoch() + "-6": 0, "0-4": 0, "": 0, s.copyEpoch() + "-x": 0} {
		if got := s.copiesRead(id); got != want {
			t.Errorf("copies of %q: %d, want %d", id, got, want)
		}
	}
}
