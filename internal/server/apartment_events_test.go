// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
)

// aptStream is an open stream of the apartment "casa" of the view rig.
type aptStream = *testkit.Watch[testkit.Event]

// openApt opens the apartment's stream with the token, or with the ticket
// where the query is "?ticket=…" and the token "", the last id as the
// header gives it.
func (v viewRig) openApt(t *testing.T, token, query, lastID string) aptStream {
	t.Helper()
	return openAptStream(t, v.ts, "casa", token, query, lastID)
}

// openAptStream opens the stream of the apartment ref (its key or uid) on
// any server of the package's rigs, as openApt does for the view rig's casa.
func openAptStream(t *testing.T, ts *httptest.Server, ref, token, query, lastID string) aptStream {
	t.Helper()
	opts := []testkit.RequestOption{testkit.WithoutContentType(), testkit.OpenBody(), testkit.WithoutEmptyToken()}
	if lastID != "" {
		opts = append(opts, testkit.WithHeaders(map[string]string{"Last-Event-ID": lastID}))
	}
	resp, _ := testkit.Request(t, ts.URL, "GET", "/api/v1/apartments/"+ref+"/events"+query, token, "", opts...)
	if resp.StatusCode != 200 {
		resp.Body.Close()
		t.Fatalf("the apartment's stream: %d", resp.StatusCode)
	}
	return testkit.StreamWatch(t, resp.Body)
}

// aptTicketFor takes a ticket for the apartment's stream, by the key or the
// uid the path gives; the status and the ticket.
func (v viewRig) aptTicketFor(t *testing.T, token, ref string) (int, string) {
	t.Helper()
	return aptTicket(t, v.ts, token, ref)
}

// aptTicket is aptTicketFor on any server of the package's rigs.
func aptTicket(t *testing.T, ts *httptest.Server, token, ref string) (int, string) {
	t.Helper()
	code, text := callAPI(t, ts, "POST", "/api/v1/apartments/"+ref+"/events/ticket", token, "")
	var out struct{ Ticket string }
	if code == 200 {
		if err := json.Unmarshal([]byte(text), &out); err != nil || out.Ticket == "" {
			t.Fatalf("ticket: %s %v", text, err)
		}
	}
	return code, out.Ticket
}

// roomDevice is a device of the Cube's room (not a virtual one).
func (v viewRig) roomDevice(t *testing.T, rt *runtime, room uint8) view.Device {
	t.Helper()
	for _, d := range v.s.devicesOf(rt, view.KindAll) {
		if d.RoomID == room && !d.Virtual {
			return d
		}
	}
	t.Fatalf("no device in room %d of %s", room, rt.cubeSerial())
	return view.Device{}
}

// dataOf is an event's data as a map.
func dataOf(t *testing.T, e testkit.Event) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(e.Data), &m); err != nil {
		t.Fatalf("data %q: %v", e.Data, err)
	}
	return m
}

// nOf is the number a test event carries in its summary, or in its command
// where a scoped stream took the summary away (sendAt), 0 for none.
func nOf(t *testing.T, e testkit.Event) int {
	t.Helper()
	if e.Kind == "" {
		return 0
	}
	d := dataOf(t, e)
	s, _ := d["summary"].(map[string]any)
	if n, ok := s["n"].(float64); ok {
		return int(n)
	}
	n, _ := d["command"].(float64)
	return int(n)
}

// n is a test event of room (0 for none) of the Cube, with its number n in
// its summary, at the time.
func nEvent(kind string, room uint8, device string, n int, at time.Time) event {
	return event{Kind: kind, room: room, Device: device, Summary: map[string]any{"n": n}, Time: at}
}

// aptBurst reads the state burst of the stream from the cursor on, up to
// the event whose id names every part, and returns the events of it by
// Cube part, with the id and the cursor after it.
func aptBurst(t *testing.T, w aptStream, from testkit.Cursor, parts ...string) (map[string][]map[string]any, string, testkit.Cursor) {
	t.Helper()
	e, after := w.Await(t, from, "the burst's last event, whose id names every Cube", func(e testkit.Event) bool {
		if e.ID == "" {
			return false
		}
		if e.ID == strconv.Itoa(len(parts)) {
			return true // a scoped stream's ids count the events written with one
		}
		for _, p := range parts {
			if !strings.Contains(e.ID, p+":") {
				return false
			}
		}
		return true
	})
	out := map[string][]map[string]any{}
	for _, ev := range w.Since(from, nil)[:after-from] {
		if !isEvent(ev) {
			continue
		}
		if ev.Kind != "state" {
			t.Fatalf("burst event %q, want state", ev.Kind)
		}
		d := dataOf(t, ev)
		out[d["cube"].(string)] = append(out[d["cube"].(string)], d)
	}
	return out, e.ID, after
}

// The cursor is a list of "<part>:<id>" read and written by the Cubes'
// parts; an item that is not of that form is no part's.
func TestApartmentCursor(t *testing.T) {
	t.Parallel()
	c := parseAptCursor("0123456789ab:xyz-4,ba9876543210:q-12")
	if len(c) != 2 || c["0123456789ab"] != "xyz-4" || c["ba9876543210"] != "q-12" {
		t.Fatalf("parsed: %v", c)
	}
	if got := c.format([]string{"ba9876543210", "ffffffffffff", "0123456789ab"}); got != "ba9876543210:q-12,0123456789ab:xyz-4" {
		t.Fatalf("formatted: %q", got)
	}
	for _, bad := range []string{"", "garbage", "xyz-4", ":xyz-4", "0123456789ab:", "short:xyz-4", "0123456789ab-xyz-4,,"} {
		if c := parseAptCursor(bad); len(c) != 0 {
			t.Errorf("%q parsed as %v", bad, c)
		}
	}
	// an item in a list of good ones does not spoil them
	if c := parseAptCursor("junk,0123456789ab:xyz-4"); len(c) != 1 || c["0123456789ab"] != "xyz-4" {
		t.Errorf("a list with junk: %v", c)
	}
}

// A ticket of the apartment opens the apartment's stream, by its key or its
// uid, and a Cube's ticket never opens it, nor the apartment's a Cube's;
// the apartment's ticket needs apartments, and an apartment that is known.
func TestApartmentTicket(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	a, _, _ := v.st.Apartment(t.Context(), "casa")
	code, ticket := v.aptTicketFor(t, v.keeper, "casa")
	if code != 200 {
		t.Fatalf("ticket: %d", code)
	}
	// the ticket's apartment by its uid, the stream's by its key
	if code, byUID := v.aptTicketFor(t, v.keeper, a.UUID); code != 200 {
		t.Fatalf("ticket by uid: %d", code)
	} else if w := v.openApt(t, "", "?ticket="+byUID, ""); w == nil {
		t.Fatal("no stream")
	}
	w := v.openApt(t, "", "?ticket="+ticket, "")
	aptBurst(t, w, 0, mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300"))
	// used once
	if r := send(t, "GET", v.ts.URL+"/api/v1/apartments/casa/events?ticket="+ticket, ""); r.StatusCode != 401 {
		t.Errorf("a ticket used twice: %d", r.StatusCode)
	}
	// each target alone
	cubeTicket := ticketFor(t, v.ts, v.keeper, "KEQ0000100")
	if r := send(t, "GET", v.ts.URL+"/api/v1/apartments/casa/events?ticket="+cubeTicket, ""); r.StatusCode != 401 {
		t.Errorf("a Cube's ticket on the apartment: %d", r.StatusCode)
	}
	_, aptT := v.aptTicketFor(t, v.keeper, "casa")
	if r := send(t, "GET", v.ts.URL+"/api/v1/cubes/KEQ0000100/events?ticket="+aptT, ""); r.StatusCode != 401 {
		t.Errorf("the apartment's ticket on a Cube: %d", r.StatusCode)
	}
	// another apartment's ticket
	_, other := v.aptTicketFor(t, v.keeper, "other")
	if r := send(t, "GET", v.ts.URL+"/api/v1/apartments/casa/events?ticket="+other, ""); r.StatusCode != 401 {
		t.Errorf("another apartment's ticket: %d", r.StatusCode)
	}
	for _, c := range []struct {
		path, token string
		status      int
		code        string
	}{
		{"/api/v1/apartments/casa/events/ticket", v.manager, 403, "capability_required"},
		{"/api/v1/apartments/nowhere/events/ticket", v.keeper, 404, "apartment_unknown"},
		{"/api/v1/apartments/casa/events/ticket", "", 401, ""},
	} {
		code, text := callAPI(t, v.ts, "POST", c.path, c.token, "")
		if code != c.status || c.code != "" && answerCode(text) != c.code {
			t.Errorf("POST %s: %d %s", c.path, code, text)
		}
	}
	for _, c := range []struct {
		path, token string
		status      int
	}{
		{"/api/v1/apartments/casa/events", v.manager, 403},
		{"/api/v1/apartments/nowhere/events", v.keeper, 404},
		{"/api/v1/apartments/casa/events", "", 401},
	} {
		if code, text := callAPI(t, v.ts, "GET", c.path, c.token, ""); code != c.status {
			t.Errorf("GET %s: %d %s", c.path, code, text)
		}
	}
}

func mustPart(t *testing.T, v viewRig, serial string) string {
	t.Helper()
	p, err := v.st.CubeKey(serial)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// The stream opens with the state of the held rooms' devices of each Cube,
// each event naming its Cube's part, the last of each carrying the cursor;
// nothing of a room the apartment does not hold.
func TestApartmentStreamBurst(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	w := v.openApt(t, v.keeper, "", "")
	got, id, _ := aptBurst(t, w, 0, p1, p2)
	held := map[string]map[uint8]bool{p1: {1: true, 3: true}, p2: {2: true}}
	for part, rt := range map[string]*runtime{p1: v.rt, p2: v.rt2} {
		want := 0
		for _, d := range v.s.devicesOf(rt, view.KindDefault) {
			if held[part][d.RoomID] {
				want++
			}
		}
		if want == 0 || len(got[part]) != want {
			t.Errorf("Cube %s: %d state events, want %d", part, len(got[part]), want)
		}
		for _, d := range got[part] {
			st, _ := d["state"].(map[string]any)
			if !held[part][uint8(st["room_id"].(float64))] {
				t.Errorf("Cube %s: the state of %v, of a room not held", part, d["device"])
			}
		}
	}
	if !regexp.MustCompile(`^[0-9a-f]{12}:[0-9a-z]+-[0-9]+,[0-9a-f]{12}:[0-9a-z]+-[0-9]+$`).MatchString(id) {
		t.Errorf("the cursor %q", id)
	}
	// in the order of the Cubes' parts as the apartment lists them: by serial
	if !strings.HasPrefix(id, p1+":") || !strings.Contains(id, ","+p2+":") {
		t.Errorf("the cursor %q is not %s then %s", id, p1, p2)
	}
	// the rooms of the apartment only: room 2 of the first Cube is another's
	for _, d := range got[p1] {
		if st, _ := d["state"].(map[string]any); st["room_id"] == float64(2) {
			t.Errorf("a device of room 2: %v", d)
		}
	}
}

// What the stream carries is what resolves to a held room: a room's own
// event, a device's of a held room, nothing of the Cubes, the server, the
// users' notifications, or a room outside the set; each Cube's events come
// in its order.
func TestApartmentStreamFilterAndOrder(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	w := v.openApt(t, v.keeper, "", "")
	_, _, c := aptBurst(t, w, 0, p1, p2)
	now := time.Now()
	devIn1, devIn2 := v.roomDevice(t, v.rt, 1), v.roomDevice(t, v.rt, 2)
	u, _, _ := v.st.User(t.Context(), "kay")
	// kept: 1..8 in the two Cubes' orders; dropped: 101..
	v.rt.send(nEvent("change", 1, "", 1, now))
	v.rt2.send(nEvent("change", 2, "", 2, now))
	v.rt.send(nEvent("change", 2, "", 101, now))               // a room outside the set
	v.rt.send(nEvent("change", 0, devIn2.RFAddress, 102, now)) // a device of a room outside it
	v.rt.send(nEvent("test", 0, "", 103, now))                 // the Cube's own
	v.rt.send(nEvent("metadata", 1, "", 104, now))             // the Cube's own, naming a held room
	srv := nEvent("change", 1, "", 105, now)                   // the server's
	srv.server = true
	v.rt.send(srv)
	v.rt.sendUser(u.ID, nEvent("notification", 1, "", 106, now)) // the user's
	v.rt2.send(nEvent("change", 1, "", 107, now))                // room 1 is no room of the second Cube's set
	v.rt.send(nEvent("change", 0, devIn1.RFAddress, 3, now))     // a device of a held room
	v.rt2.send(nEvent("change", 2, "", 4, now))
	v.rt.send(nEvent("change", 3, "", 5, now))
	v.rt.send(nEvent("change", 1, "", 6, now))
	v.rt2.send(nEvent("change", 2, "", 7, now))
	v.rt.send(nEvent("change", 1, "", 99, now)) // the last
	w.Await(t, c, "the last kept event", func(e testkit.Event) bool { return nOf(t, e) == 99 })
	var perCube = map[string][]int{}
	for _, e := range w.Since(c, nil) {
		if n := nOf(t, e); n != 0 {
			part := dataOf(t, e)["cube"].(string)
			perCube[part] = append(perCube[part], n)
		}
	}
	if want := []int{1, 3, 5, 6, 99}; !slices.Equal(perCube[p1], want) {
		t.Errorf("the first Cube's events %v, want %v", perCube[p1], want)
	}
	if want := []int{2, 4, 7}; !slices.Equal(perCube[p2], want) {
		t.Errorf("the second Cube's events %v, want %v", perCube[p2], want)
	}
	// each id is the whole cursor: both parts
	for _, e := range w.Since(c, nil) {
		if nOf(t, e) != 0 && (!strings.Contains(e.ID, p1+":") || !strings.Contains(e.ID, p2+":")) {
			t.Errorf("an id that is not the whole cursor: %q", e.ID)
		}
	}
}

// A reconnection with the cursor gets what came since from both Cubes,
// merged by the events' times with each Cube's own order kept, no state
// and no resync; the replay drops what the live stream drops.
func TestApartmentStreamResumesMerged(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	first := v.openApt(t, v.keeper, "", "")
	_, cursor, _ := aptBurst(t, first, 0, p1, p2)
	base := time.Now().Add(time.Minute)
	at := func(s int) time.Time { return base.Add(time.Duration(s) * time.Second) }
	devIn2 := v.roomDevice(t, v.rt, 2)
	// the first Cube's events at +1 s and +5 s; the second's at +3 s, then
	// +2 s (sent after, in its own order, which a sort by time would turn)
	v.rt2.send(nEvent("change", 2, "", 1, at(3)))
	v.rt.send(nEvent("change", 1, "", 2, at(1)))
	v.rt.send(nEvent("change", 2, "", 101, at(1)))
	v.rt.send(nEvent("test", 0, "", 102, at(2)))
	v.rt.send(nEvent("change", 0, devIn2.RFAddress, 103, at(2)))
	v.rt.send(nEvent("change", 3, "", 3, at(5)))
	v.rt2.send(nEvent("change", 2, "", 4, at(2)))
	v.rt2.send(nEvent("change", 1, "", 104, at(2)))
	second := v.openApt(t, v.keeper, "", cursor)
	var got []int
	var c testkit.Cursor
	var last testkit.Event
	for len(got) < 4 {
		e, next := second.Await(t, c, "the next replayed event", isEvent)
		c = next
		switch e.Kind {
		case "state", "resync":
			t.Fatalf("a resumed stream sent %s", e.Kind)
		}
		got = append(got, nOf(t, e))
		last = e
	}
	if want := []int{2, 1, 4, 3}; !slices.Equal(got, want) {
		t.Fatalf("the replay %v, want %v (by time, each Cube's order kept)", got, want)
	}
	// the cursor after the last: the first Cube's newest kept, the second's
	// at its last
	if !strings.Contains(last.ID, p1+":") || !strings.Contains(last.ID, p2+":") {
		t.Errorf("the last replayed event's id %q", last.ID)
	}
	// the live stream goes on from there; nothing dropped came at any time
	v.rt.send(nEvent("change", 1, "", 99, time.Now()))
	second.Await(t, c, "the live event", func(e testkit.Event) bool { return nOf(t, e) == 99 })
	for _, e := range second.Since(0, nil) {
		if n := nOf(t, e); n > 100 && n < 200 {
			t.Errorf("the replay carried the event %d, which the live stream drops", n)
		}
	}
	// the resumed cursor is the same that a second reconnection resumes
	third := v.openApt(t, v.keeper, "", last.ID)
	third.Await(t, 0, "the live event after the cursor", func(e testkit.Event) bool { return nOf(t, e) == 99 })
	for _, e := range third.Since(0, nil) {
		if e.Kind == "state" || e.Kind == "resync" {
			t.Errorf("a resumption from the last id sent %s", e.Kind)
		}
	}
}

// A part the cursor does not hold or cannot resume is a resync of that Cube
// alone, with its part and its state; the other Cube resumes, whichever of
// the two it is, and its item is in the first id the stream writes.
func TestApartmentStreamResyncsOneCube(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	first := v.openApt(t, v.keeper, "", "")
	_, cursor, _ := aptBurst(t, first, 0, p1, p2)
	items := map[string]string{}
	for _, it := range strings.Split(cursor, ",") {
		part, id, _ := strings.Cut(it, ":")
		items[part] = id
	}
	v.rt.send(nEvent("change", 1, "", 1, time.Now()))
	v.rt2.send(nEvent("change", 2, "", 2, time.Now()))
	count := func(rt *runtime, rooms ...uint8) int {
		n := 0
		for _, d := range v.s.devicesOf(rt, view.KindDefault) {
			if slices.Contains(rooms, d.RoomID) {
				n++
			}
		}
		return n
	}
	for _, c := range []struct {
		name      string
		bad, good string // the part that resyncs, the one that resumes
		badRT     *runtime
		badRooms  []uint8
		goodN     int // the resumed Cube's replayed event
		cursors   map[string]string
	}{
		{"second resyncs", p2, p1, v.rt2, []uint8{2}, 1, map[string]string{
			"another epoch": p1 + ":" + items[p1] + "," + p2 + ":0-1",
			"missing":       p1 + ":" + items[p1],
			"malformed":     p1 + ":" + items[p1] + "," + p2 + ":garbage",
			"not issued":    p1 + ":" + items[p1] + "," + p2 + ":" + v.rt2.epoch + "-99999999",
		}},
		{"first resyncs", p1, p2, v.rt, []uint8{1, 3}, 2, map[string]string{
			"another epoch": p1 + ":0-1," + p2 + ":" + items[p2],
			"missing":       p2 + ":" + items[p2],
			"malformed":     p1 + ":garbage," + p2 + ":" + items[p2],
			"not issued":    p1 + ":" + v.rt.epoch + "-99999999," + p2 + ":" + items[p2],
		}},
	} {
		for name, cur := range c.cursors {
			name := c.name + ", " + name
			w := v.openApt(t, v.keeper, "", cur)
			rs, at := w.Await(t, 0, name+": the resync", testkit.Kind("resync"))
			if d := dataOf(t, rs); d["cube"] != c.bad {
				t.Fatalf("%s: the resync names %v, want %s", name, d["cube"], c.bad)
			}
			if rs.ID != "" {
				t.Errorf("%s: the resync has an id %q", name, rs.ID)
			}
			// the first id written already holds the resumed Cube's item
			firstID, _ := w.Await(t, at, name+": the first id", func(e testkit.Event) bool { return e.ID != "" })
			if !strings.Contains(firstID.ID, c.good+":"+items[c.good]) {
				t.Errorf("%s: the first id %q lost the resumed Cube's item %s", name, firstID.ID, items[c.good])
			}
			got, _, after := aptBurst(t, w, at, p1, p2)
			if len(got[c.bad]) != count(c.badRT, c.badRooms...) || len(got[c.good]) != 0 {
				t.Errorf("%s: a state burst of %d events of the resynced Cube and %d of the other", name, len(got[c.bad]), len(got[c.good]))
			}
			w.Await(t, after, name+": the resumed Cube's replayed event", func(e testkit.Event) bool { return nOf(t, e) == c.goodN })
			if n := w.Count(0, testkit.Kind("resync")); n != 1 {
				t.Errorf("%s: %d resyncs", name, n)
			}
		}
	}
	// a first connection, no cursor: no resync at all
	w := v.openApt(t, v.keeper, "", "")
	aptBurst(t, w, 0, p1, p2)
	if w.Count(0, testkit.Kind("resync")) != 0 {
		t.Error("a first connection sent a resync")
	}
}

// A subscriber of the apartment's stream holds a shared gone that closes
// once, whichever Cube's subscriber falls behind, and however often; a Cube's
// own subscriber closes its own.
func TestApartmentStreamGoneOnce(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	gone, once := make(chan struct{}), new(sync.Once)
	a, b := make(chan event, 1), make(chan event, 1)
	subA := &subscriber{gone: gone, goneOnce: once, rooms: map[uint8]bool{1: true}, part: "aaaaaaaaaaaa"}
	subB := &subscriber{gone: gone, goneOnce: once, rooms: map[uint8]bool{2: true}, part: "bbbbbbbbbbbb"}
	v.rt.subsMu.Lock()
	v.rt.subs[a] = subA
	v.rt.subsMu.Unlock()
	v.rt2.subsMu.Lock()
	v.rt2.subs[b] = subB
	v.rt2.subsMu.Unlock()
	now := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			v.rt.send(nEvent("change", 1, "", 1, now))
		}()
		go func() {
			defer wg.Done()
			v.rt2.send(nEvent("change", 2, "", 1, now))
			subB.end()
		}()
	}
	wg.Wait()
	select {
	case <-gone:
	default:
		t.Fatal("the stream was not told to end")
	}
	for _, c := range []struct {
		rt *runtime
		ch chan event
	}{{v.rt, a}, {v.rt2, b}} {
		c.rt.subsMu.Lock()
		_, still := c.rt.subs[c.ch]
		c.rt.subsMu.Unlock()
		if still {
			t.Error("a full subscriber is still subscribed")
		}
	}
}

// A stream ends at its next keep-alive when the apartment's Cubes or rooms
// changed, the apartment is gone, or the caller no longer holds apartments;
// it stays while none has.
func TestApartmentStreamEndsOnMembershipChange(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*testing.T, viewRig){
		"a Cube removed": func(t *testing.T, v viewRig) { v.s.removeCube(v.rt2) },
		"a room taken out": func(t *testing.T, v viewRig) {
			if _, err := v.st.RemoveApartmentRoom(t.Context(), "casa", v.room["KEQ0000300"][2], 0); err != nil {
				t.Fatal(err)
			}
		},
		"a room added": func(t *testing.T, v viewRig) {
			if _, err := v.st.AddApartmentRoom(t.Context(), "casa", v.room["KEQ0000100"][2], 0); err != nil {
				t.Fatal(err)
			}
		},
		"the apartment gone": func(t *testing.T, v viewRig) {
			if _, err := v.st.DeleteApartment(t.Context(), "casa", 0); err != nil {
				t.Fatal(err)
			}
		},
		"apartments taken from the caller": func(t *testing.T, v viewRig) {
			drop := func(r *store.Role) error {
				r.Capabilities = slices.DeleteFunc(slices.Clone(r.Capabilities), func(c string) bool { return c == "apartments" })
				return nil
			}
			if _, err := v.st.UpdateRole(t.Context(), "keeper", drop, 0); err != nil {
				t.Fatal(err)
			}
			v.s.streamNudge.nudge()
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			v := startViewRig(t)
			v.keepAliveByTest()
			p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
			w := v.openApt(t, v.keeper, "", "")
			aptBurst(t, w, 0, p1, p2)
			v.keepAlive("nothing changed", []eventStream{w}, nil)
			change(t, v)
			v.keepAlive(name, nil, []eventStream{w})
		})
	}
}

// A room the Cube deletes drops out of the stream's set at the Cube's
// metadata event, before any keep-alive: its number is no longer held, so an
// event of that number (a new room's) is not shown.
func TestApartmentStreamDropsADeletedRoom(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	w := v.openApt(t, v.keeper, "", "")
	_, _, c := aptBurst(t, w, 0, p1, p2)
	v.rt.vwt.mu.Lock()
	delete(v.rt.vwt.info, 1)
	v.rt.vwt.mu.Unlock()
	v.rt.send(event{Kind: "metadata", Source: "cube", Time: time.Now()})
	now := time.Now()
	v.rt.send(nEvent("change", 1, "", 101, now)) // the number the deleted room had
	v.rt.send(nEvent("change", 3, "", 2, now))
	w.Await(t, c, "the event of the room that stays", func(e testkit.Event) bool { return nOf(t, e) == 2 })
	for _, e := range w.Since(c, nil) {
		if nOf(t, e) == 101 {
			t.Error("an event of the deleted room's number was shown")
		}
	}
}

// The kinds that name a second room or a predecessor, and a hold of no room,
// are not the apartment's; a device's change (a route's, naming its serial)
// and the forgetting of a real device (its snapshot entry already gone) are.
func TestApartmentStreamKinds(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	w := v.openApt(t, v.keeper, "", "")
	_, _, c := aptBurst(t, w, 0, p1, p2)
	now := time.Now()
	dev := v.roomDevice(t, v.rt, 1)
	for i, k := range []string{"mismatch", "device_returned", "device_replaces", "hold"} {
		v.rt.send(nEvent(k, 1, dev.RFAddress, 101+i, now))
	}
	// a device's change as a route writes it
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/devices/"+dev.UID+"/lock", v.keeper, `{"locked": true}`); code != 200 {
		t.Fatalf("lock: %d %s", code, text)
	}
	w.Await(t, c, "the device's change", func(e testkit.Event) bool {
		return e.Kind == "change" && strings.Contains(e.Data, `"device":"`+dev.RFAddress+`"`)
	})
	// a real device forgotten: no configuration, the state names the room
	gone := dev
	gone.RFAddress = "0a09ff"
	v.rt.send(event{Kind: "device_forgotten", Device: gone.RFAddress, State: gone, Time: now, Source: "device"})
	v.rt.send(nEvent("change", 1, "", 99, now))
	w.Await(t, c, "the last event", func(e testkit.Event) bool { return nOf(t, e) == 99 })
	w.Has(t, c, "the forgotten device", testkit.Kind("device_forgotten", `"device":"0a09ff"`))
	for _, e := range w.Since(c, nil) {
		if n := nOf(t, e); n > 100 && n < 110 {
			t.Errorf("the event %d (%s) was shown", n, e.Kind)
		}
	}
}

// A write that puts a room into the apartment, takes one out or deletes the
// apartment ends its streams at once, without the keep-alive.
func TestApartmentStreamEndsAtOnceOnAWrite(t *testing.T) {
	t.Parallel()
	for name, do := range map[string]func(*testing.T, viewRig){
		"a room taken out": func(t *testing.T, v viewRig) {
			if code, text := callAPI(t, v.ts, "DELETE", "/api/v1/apartments/casa/rooms/"+v.room["KEQ0000300"][2], "secret", ""); code != 200 {
				t.Fatalf("%d %s", code, text)
			}
		},
		"a room put in": func(t *testing.T, v viewRig) {
			if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/rooms/"+v.room["KEQ0000100"][2], "secret", ""); code != 200 {
				t.Fatalf("%d %s", code, text)
			}
		},
		"the apartment deleted": func(t *testing.T, v viewRig) {
			if code, text := callAPI(t, v.ts, "DELETE", "/api/v1/apartments/casa", "secret", ""); code != 200 {
				t.Fatalf("%d %s", code, text)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			v := startViewRig(t)
			v.keepAliveByTest() // the keep-alive an hour: only the nudge can end it
			p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
			w := v.openApt(t, v.keeper, "", "")
			aptBurst(t, w, 0, p1, p2)
			do(t, v)
			testkit.Eventually(t, "the stream's end", w.Ended)
			if w.Err() != nil {
				t.Fatalf("cut, not ended: %v", w.Err())
			}
		})
	}
}

// A stream that falls behind on one Cube ends, and neither Cube keeps its
// subscriber; a Cube of the apartment that connects while it runs is a
// membership change, which ends it.
func TestApartmentStreamFallsBehindAndNewCube(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	w := v.openApt(t, v.keeper, "", "")
	aptBurst(t, w, 0, p1, p2)
	// the channel holds 128 for the two Cubes; the client reads, so fill
	// it from inside faster than the writer can: hold each Cube's lock
	// while publishing a burst
	v.rt2.subsMu.Lock()
	for i := 0; i < 400; i++ {
		v.rt2.publishLocked(nEvent("change", 2, "", i+1, time.Now()), 0)
	}
	v.rt2.subsMu.Unlock()
	testkit.Eventually(t, "the stream's end", w.Ended)
	for _, rt := range []*runtime{v.rt, v.rt2} {
		testkit.Eventually(t, "the subscribers gone", func() bool {
			rt.subsMu.Lock()
			defer rt.subsMu.Unlock()
			return len(rt.subs) == 0
		})
	}
	// a Cube of the apartment that gets served while the stream runs is a
	// membership change, which ends it (one served and not yet connected has
	// its subscriber from the start, and its connecting changes nothing)
	row, err := v.st.AddCube(t.Context(), store.Cube{Serial: "KEQ0000500", Configured: true})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := v.st.SyncRooms(t.Context(), row.ID, []uint8{1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.st.AddApartmentRoom(t.Context(), "casa", rows[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	w = v.openApt(t, v.keeper, "", "")
	aptBurst(t, w, 0, p1, p2)
	v.keepAlive("nothing changed", []eventStream{w}, nil)
	if _, err := v.s.addCube(row); err != nil {
		t.Fatal(err)
	}
	v.keepAlive("a Cube served", nil, []eventStream{w})
}

// A label changes the name of an event's device on the apartment's stream
// as each is written, for the stream's language, as on a Cube's own.
func TestApartmentStreamResolvesNames(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	dev := v.roomDevice(t, v.rt, 1)
	de := v.openApt(t, v.keeper, "?lang=de", "")
	plain := v.openApt(t, v.keeper, "", "")
	_, _, afterDe := aptBurst(t, de, 0, p1, p2)
	_, _, afterPlain := aptBurst(t, plain, 0, p1, p2)
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/"+dev.RFAddress+"/labels/de", "secret", `{"label": "Fensterheizung"}`); code != 200 {
		t.Fatalf("label: %d %s", code, text)
	}
	dev = v.roomDevice(t, v.rt, 1)
	v.rt.send(event{Kind: "state", Device: dev.RFAddress, State: dev, Time: time.Now()})
	nameIn := func(w aptStream, from testkit.Cursor) string {
		e, _ := w.Await(t, from, "the state event of "+dev.RFAddress, func(e testkit.Event) bool {
			return e.Kind == "state" && strings.Contains(e.Data, `"device":"`+dev.RFAddress+`"`)
		})
		st, _ := dataOf(t, e)["state"].(map[string]any)
		return st["name"].(string)
	}
	if got := nameIn(de, afterDe); got != "Fensterheizung" {
		t.Errorf("the stream of de: %q", got)
	}
	if got := nameIn(plain, afterPlain); got == "Fensterheizung" || got == "" {
		t.Errorf("the stream of no language: %q", got)
	}
}
