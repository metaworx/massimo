// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/base64"
	"encoding/json"
	goruntime "runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// programWith reads a programme route, with its tag from the body and the
// header.
func programWith(t *testing.T, url string) (map[string]any, string) {
	t.Helper()
	resp, text := testkit.Request(t, url, "GET", "", "", "", testkit.Raw())
	var body map[string]any
	json.NewDecoder(strings.NewReader(text)).Decode(&body)
	if resp.StatusCode != 200 {
		t.Fatalf("GET %s: %d %v", url, resp.StatusCode, body)
	}
	tag, _ := body["etag"].(string)
	if tag == "" || resp.Header.Get("ETag") != `"`+tag+`"` {
		t.Fatalf("GET %s: tag %q, header %q", url, tag, resp.Header.Get("ETag"))
	}
	return body, tag
}

// putProgram writes a programme with If-Match where given, to the whole
// URL, through testkit.Request in its raw mode: no token, no content type.
func putProgram(t *testing.T, url, ifMatch, body string) (int, map[string]any) {
	t.Helper()
	opts := []testkit.RequestOption{testkit.Raw()}
	if ifMatch != "" {
		opts = append(opts, testkit.WithHeaders(map[string]string{"If-Match": ifMatch}))
	}
	resp, text := testkit.Request(t, url, "PUT", "", "", body, opts...)
	var out map[string]any
	json.NewDecoder(strings.NewReader(text)).Decode(&out)
	return resp.StatusCode, out
}

// A programme's tag covers the room: a write with an old tag is refused,
// one with the current tag goes, a write still on its way counts, and a
// member's own write changes the room's tag. The write is on its way
// while the fake Cube holds its apply, until the test releases it.
func TestProgramTag(t *testing.T) {
	t.Parallel()
	// The follow-up re-reads every 100 ms for a minute and ends at the
	// first re-read that shows the write: only a held one waits longer.
	r := startServer(t, storedRooms(), editOptions(func(o *Options) {
		o.FollowUpDelays = slices.Repeat([]time.Duration{100 * time.Millisecond}, 600)
	}), quiet())
	fc, ts := r.fc, r.ts
	base := ts.URL + "/api/v1/cubes/KEQ0000100/"
	room, tag := programWith(t, base+"rooms/2/program")
	if room["pending"] != false || room["program_consistent"] != true || room["source"] != "0a0204" {
		t.Fatalf("room 2's programme %v", room)
	}
	if _, dtag := programWith(t, base+"devices/0a0205/program"); dtag != tag {
		t.Fatalf("a member's tag %s, the room's %s", dtag, tag)
	}
	if _, vtag := programWith(t, base+"devices/room-2/program"); vtag != tag {
		t.Fatalf("the virtual wall thermostat's tag %s", vtag)
	}

	received := cubewatch.Lines(fc)
	sent := received.Mark()
	monday := `{"monday":[{"temp":17,"until":"06:00"},{"temp":21.5,"until":"22:00"},{"temp":17,"until":"24:00"}]}`
	if code, body := putProgram(t, base+"rooms/2/program", `"p0000"`, monday); code != 412 || body["etag"] != tag || body["code"] != "program_changed" {
		t.Fatalf("an old tag: %d %v", code, body)
	}
	if got := received.Since(sent, cubewatch.Type('s')); len(got) != 0 {
		t.Fatalf("a refused write sent %v", got)
	}
	release := fc.HoldApply() // the room's thermostats asleep: the write stays on its way
	t.Cleanup(release)
	code, body := putProgram(t, base+"rooms/2/program", `W/"`+tag+`"`, monday)
	if code != 200 || body["etag"] == tag || body["etag"] == "" {
		t.Fatalf("the current tag: %d %v", code, body)
	}
	written := body["etag"].(string)
	// On its way: the room shows the programme written, pending.
	room, now := programWith(t, base+"rooms/2/program")
	if now != written || room["pending"] != true {
		t.Fatalf("on its way: %s pending %v, want %s", now, room["pending"], written)
	}
	if code, _ := putProgram(t, base+"rooms/2/program", `"`+tag+`"`, monday); code != 412 {
		t.Fatalf("a tag from before the write on its way: %d", code)
	}
	release() // they wake and take it
	// Confirmed: the same tag, no longer pending.
	testkit.Eventually(t, "the written programme confirmed", func() bool {
		room, now = programWith(t, base+"rooms/2/program")
		return room["pending"] == false
	})
	if now != written {
		t.Fatalf("confirmed under %s, written as %s", now, written)
	}
	// One member's own write: the room's tag changes, its members differ.
	if code, _ := putProgram(t, base+"devices/0a0206/program", `"`+written+`"`, `{"sunday":[{"temp":19,"until":"24:00"}]}`); code != 200 {
		t.Fatalf("a member's write: %d", code)
	}
	room, member := programWith(t, base+"rooms/2/program")
	if member == written || room["program_consistent"] != false {
		t.Fatalf("after a member's write: %s consistent %v", member, room["program_consistent"])
	}
	// Each write is confirmed before the next, so that no re-read is in
	// flight when it is sent (cubelan.ErrBusy).
	testkit.Eventually(t, "the member's programme confirmed", func() bool {
		room, _ = programWith(t, base+"rooms/2/program")
		return room["pending"] == false
	})
	// Without If-Match a write is unconditional.
	if code, _ := putProgram(t, base+"rooms/2/program", "", monday); code != 200 {
		t.Fatalf("without If-Match: %d", code)
	}
}

// parkedInProgramOf reports whether the goroutine of the test function
// named by caller waits for a mutex inside programOf: its stack is the
// one thing that shows a call has got as far as the lock, where the
// product keeps no mark of it.
func parkedInProgramOf(caller string) bool {
	buf := make([]byte, 1<<16)
	n := goruntime.Stack(buf, true)
	for n == len(buf) { // cut short: the stacks of the parallel tests are many
		buf = make([]byte, 2*len(buf))
		n = goruntime.Stack(buf, true)
	}
	for _, g := range strings.Split(string(buf[:n]), "\n\n") {
		header, _, _ := strings.Cut(g, "\n")
		waits := strings.Contains(header, "[sync.Mutex.Lock") || strings.Contains(header, "[semacquire")
		if waits && strings.Contains(g, "(*runtime).programOf(") && strings.Contains(g, caller) {
			return true
		}
	}
	return false
}

// A call of programOf that waits for the lock of the pending programmes,
// while another call sees the Cube's new configuration and ends the
// entry, answers with the new programme: it reads the configuration
// under that lock. Read before the lock, it showed the old programme as
// no longer pending, under a tag the room never had. The test holds the
// lock, so that the call is known to wait at it (its stack shows that;
// the product keeps no mark of it): a read before the lock is done by
// then.
func TestProgramOfReadsUnderTheLock(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), quiet())
	rt, snap := r.rt, r.rt.client.Snapshot()
	const rf cube.RFAddress = 0x0a0204
	rt.pumpSync(t) // the greeting's events handled: no call of the pump meets the lock held below
	c := snap.Config(rf)
	if c == nil || c.Thermostat == nil {
		t.Fatalf("0a0204's configuration %+v", c)
	}
	old := c.Thermostat.WeekProgram
	written := old
	written[cube.Monday] = cube.DayProgram{{Temp: 17, Until: 360}, {Temp: 21.5, Until: 1320}, {Temp: 17, Until: 1440}}
	newRaw, err := cube.EncodeWeekProgram(written)
	if err != nil {
		t.Fatal(err)
	}
	raw := slices.Clone(c.Raw)
	at := -1 // where the week programme lies in the C line
	for i := 0; at < 0 && i+cube.WeekProgramSize <= len(raw); i++ {
		if samePrograms(cube.DecodeWeekProgram(raw[i:i+cube.WeekProgramSize]), old) {
			at = i
		}
	}
	if at < 0 || samePrograms(old, written) {
		t.Fatalf("0a0204's programme is not in its C line, or the written one is the old one")
	}
	copy(raw[at:], newRaw)
	if got, err := cube.DecodeConfig(raw); err != nil || !samePrograms(got.Thermostat.WeekProgram, written) {
		t.Fatalf("the C line with the written programme: %v, %v", got, err)
	}
	arrived := cube.Message{Type: 'C', Data: rf.String() + "," + base64.StdEncoding.EncodeToString(raw)}
	rt.programs.note(rf, written) // the write on its way

	p := &rt.programs
	p.mu.Lock()
	unlock := sync.OnceFunc(p.mu.Unlock)
	t.Cleanup(unlock)
	type answer struct {
		prog        cube.WeekProgram
		pending, ok bool
	}
	got := make(chan answer, 1)
	go func() {
		prog, pending, ok := rt.programOf(rf)
		got <- answer{prog, pending, ok}
	}()
	testkit.Eventually(t, "the call to wait for the lock", func() bool {
		return parkedInProgramOf("TestProgramOfReadsUnderTheLock")
	})
	// The Cube's new line arrives, and another call, the pump's, sees it
	// and ends the entry.
	if err := snap.Apply(arrived, time.Now()); err != nil {
		t.Fatal(err)
	}
	delete(p.set, rf)
	unlock()
	select {
	case a := <-got:
		if !a.ok || a.pending || !samePrograms(a.prog, written) {
			which := "neither the old nor the written programme"
			switch {
			case samePrograms(a.prog, old):
				which = "the old programme"
			case samePrograms(a.prog, written):
				which = "the written programme"
			}
			t.Fatalf("answered %s, pending %v, ok %v: want the written programme, no longer pending", which, a.pending, a.ok)
		}
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("the call did not answer once the lock was free")
	}
}

// A confirmed programme change is a config event of the member, with
// what changed and the new tag, and of its room's virtual wall
// thermostat.
func TestProgramConfigEvents(t *testing.T) {
	t.Parallel()
	// The start has the greeting through the pump: its configurations
	// are what the write's config events are measured against.
	ts := startServer(t, storedRooms(), fastFollowUps(), quiet()).ts
	evs := readStreamURL(t, ts.URL+"/api/v1/cubes/KEQ0000100/events?devices=all")
	_, after := burstOf(t, evs, 0, 10)
	if code, body := putProgram(t, ts.URL+"/api/v1/cubes/KEQ0000100/rooms/2/program", "", `{"tuesday":[{"temp":18,"until":"24:00"}]}`); code != 200 {
		t.Fatalf("write: %d %v", code, body)
	}
	programOf := func(device string) func(testkit.Event) bool {
		return func(ev testkit.Event) bool {
			if ev.Kind != "config" {
				return false
			}
			var e event
			json.Unmarshal([]byte(ev.Data), &e)
			return e.Device == device && len(e.Changed) == 1 && e.Changed[0] == "program" && e.Etag != ""
		}
	}
	evs.AwaitAll(t, after, "config events with changed and etag of 0a0204 and 000002", programOf("0a0204"), programOf("000002"))
}
