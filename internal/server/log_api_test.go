// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// logOf reads a page of the fake Cube's log.
func logOf(t *testing.T, ts *httptest.Server, query string) (int, []event) {
	t.Helper()
	var evs []event
	code := getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/log"+query, &evs)
	return code, evs
}

// rawLog reads a page of the log as JSON objects, to see what a stored
// event holds.
func rawLog(t *testing.T, ts *httptest.Server, query string) []map[string]any {
	t.Helper()
	var evs []map[string]any
	if code := getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/log"+query, &evs); code != 200 {
		t.Fatalf("log%s: %d", query, code)
	}
	return evs
}

// The log of a Cube with a row is the store's: ids in order, pages by
// id and by time, filters by kind and device, the stored copy without
// the received times, a change of a device as a state event.
func TestLogFromStore(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withOptions(Options{PollInterval: 50 * time.Millisecond}))
	fc, ts := r.fc, r.ts
	// The connect burst, which the start has through the pump and in the
	// store.
	_, all := logOf(t, ts, "?limit=1000")
	connected, burst := false, 0
	for _, e := range all {
		connected = connected || e.Kind == "connected"
		if e.Kind == "state" {
			burst++
		}
	}
	if !connected || burst < 6 {
		t.Fatalf("the connect burst in the log: connected %v, %d state lines", connected, burst)
	}
	for i, e := range all {
		if e.ID == 0 || i > 0 && e.ID <= all[i-1].ID {
			t.Fatalf("event %d: id %d after %d", i, e.ID, all[max(i-1, 0)].ID)
		}
	}
	if code, page := logOf(t, ts, "?limit=5"); code != 200 || len(page) != 5 || page[4].ID != all[len(all)-1].ID || page[0].ID != all[len(all)-5].ID {
		t.Fatalf("the last five, oldest first: %d %v", code, ids(page))
	}

	// Paged back by id, every event once.
	seen := map[int64]bool{}
	for before := all[len(all)-1].ID + 1; ; {
		_, page := logOf(t, ts, "?limit=3&before="+strconv.FormatInt(before, 10))
		if len(page) == 0 {
			break
		}
		for _, e := range page {
			if seen[e.ID] || e.ID >= before {
				t.Fatalf("paging: %d before %d, seen %v", e.ID, before, seen[e.ID])
			}
			seen[e.ID] = true
		}
		before = page[0].ID
	}
	if len(seen) != len(all) {
		t.Fatalf("paged %d of %d events", len(seen), len(all))
	}

	// By kind, by device, by time.
	_, states := logOf(t, ts, "?kind=state")
	for _, e := range states {
		if e.Kind != "state" {
			t.Fatalf("kind=state answered %s", e.Kind)
		}
	}
	if len(states) < 6 {
		t.Fatalf("%d state events", len(states))
	}
	rf := states[0].Device
	_, mine := logOf(t, ts, "?device="+rf)
	for _, e := range mine {
		if e.Device != rf {
			t.Fatalf("device=%s answered %s", rf, e.Device)
		}
	}
	if len(mine) == 0 {
		t.Fatal("no event of the device")
	}
	if _, both := logOf(t, ts, "?kind=state&device="+rf); len(both) == 0 || len(both) > len(mine) {
		t.Fatalf("kind and device: %d of %d", len(both), len(mine))
	}
	// The burst's events share a millisecond, which is why the pages go
	// by id; a time bound takes the events before that millisecond.
	first, last := all[0], all[len(all)-1]
	if code, page := logOf(t, ts, "?limit=1000&before="+url.QueryEscape(first.Time.Format(time.RFC3339Nano))); code != 200 || len(page) != 0 {
		t.Fatalf("before the first event's time: %d %d", code, len(page))
	}
	if code, page := logOf(t, ts, "?limit=1000&before="+url.QueryEscape(last.Time.Add(time.Millisecond).Format(time.RFC3339Nano))); code != 200 || len(page) != len(all) {
		t.Fatalf("before a millisecond after the last event: %d %d of %d", code, len(page), len(all))
	}
	// since takes the events at or after a time, with before too.
	if code, page := logOf(t, ts, "?limit=1000&since="+url.QueryEscape(first.Time.Format(time.RFC3339Nano))); code != 200 || len(page) != len(all) {
		t.Fatalf("since the first event's time: %d %d of %d", code, len(page), len(all))
	}
	if code, page := logOf(t, ts, "?limit=1000&since="+url.QueryEscape(last.Time.Add(time.Millisecond).Format(time.RFC3339Nano))); code != 200 || len(page) != 0 {
		t.Fatalf("since a millisecond after the last event: %d %d", code, len(page))
	}
	if code, page := logOf(t, ts, "?limit=1000&since="+url.QueryEscape(last.Time.Format(time.RFC3339Nano))+
		"&before="+url.QueryEscape(last.Time.Add(time.Millisecond).Format(time.RFC3339Nano))); code != 200 || len(page) == 0 || page[len(page)-1].ID != last.ID {
		t.Fatalf("since and before around the last event: %d %v", code, ids(page))
	}
	for _, q := range []string{"?before=x", "?before=0", "?limit=0", "?limit=1001", "?limit=x", "?device=zz", "?since=x", "?since=4711",
		"?since=2026-11-06T21:00:00Z&before=2026-11-06T20:00:00Z"} {
		if code, _ := logOf(t, ts, q); code != 400 {
			t.Errorf("%s: %d", q, code)
		}
	}

	// A change of a device's values is a state event with its changes.
	greeting := recorded(t)
	l := greeting[len(greeting)-1]
	raw, _ := base64.StdEncoding.DecodeString(l.Data)
	copy(raw, []byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, 0x12, 0x01, 30, 42, 0, 0, 0})
	m := logMark(t, ts)
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)})
	raw[7] = 55
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)})
	logAfter(t, m, "the change in the log", func(e event) bool {
		return logLine("state", "0a010d")(e) && e.Changes["valve_pct"].To == 55.0
	})
	// The device view has its received times; the stored copy not.
	var dev map[string]any
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices/0a010d", &dev)
	if dev["received"] == nil {
		t.Fatalf("the device view without received: %v", dev)
	}
	for _, e := range rawLog(t, ts, "?kind=state&device=0a010d&limit=1000") {
		st, _ := e["state"].(map[string]any)
		if _, has := st["received"]; has {
			t.Fatalf("a stored state event with received: %v", e)
		}
	}
}

func ids(evs []event) []int64 {
	out := []int64{}
	for _, e := range evs {
		out = append(out, e.ID)
	}
	return out
}

// The log survives a restart of the server on the same store: the
// first run's events come before the second's connected.
func TestLogSurvivesRestart(t *testing.T) {
	t.Parallel()
	discard := withOptions(Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	r := startServer(t, stored(), discard)
	ts := r.ts
	if _, page := logOf(t, ts, "?kind=connected"); len(page) != 1 {
		t.Fatalf("the first run's connected after its start: %+v", page)
	}
	r.stop()
	// The first run's rows, its stop's included, as the log shows them:
	// the server's and the Cube's, from info up.
	info := store.LevelInfo
	first := storekit.Events(t, r.st, store.EventQuery{CubeID: rowID(t, r.st, "KEQ0000100"), Server: true, MinLevel: &info, Limit: store.MaxEventsPage})
	if len(first) == 0 {
		t.Fatalf("the first run's rows: %d", len(first))
	}
	ts = startServer(t, again(r), discard).ts
	if _, page := logOf(t, ts, "?kind=connected"); len(page) != 2 || page[0].ID >= page[1].ID || page[0].Time.After(page[1].Time) {
		t.Fatalf("the two runs' connected after the second start: %+v", page)
	}
	_, all := logOf(t, ts, "?limit=1000")
	kept := map[int64]string{}
	for _, e := range all {
		kept[e.ID] = e.Kind
	}
	for _, row := range first {
		if kept[row.ID] != row.Kind {
			t.Errorf("the first run's %s (id %d) is not in the log after the restart", row.Kind, row.ID)
		}
	}
}

// What a goroutine of the server emits as Run ends, as a restore's
// restore_done does, is in the store once Run has returned: the writer
// stops after the server's goroutines, not with them.
func TestLogLastEvents(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withOptions(Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}))
	s, st := r.s, r.st
	tctx := s.track()
	if tctx == nil {
		t.Fatal("Run tracks nothing")
	}
	go func() {
		defer s.wg.Done()
		<-tctx.Done()
		// Built by hand, not through Scale: the stand-in's own delay, so that
		// it emits after Run's other goroutines stopped and the store writer
		// must outlive them.
		time.Sleep(50 * time.Millisecond)
		for _, rt := range s.runtimes() {
			rt.emit(event{Kind: "restore_done", Time: time.Now()})
		}
	}()
	r.stop()
	if page := storekit.Events(t, st, store.EventQuery{CubeID: rowID(t, st, "KEQ0000100"), Kind: "restore_done"}); len(page) != 1 {
		t.Fatalf("the event emitted as Run ended: %d", len(page))
	}
}

// A Cube without a row keeps its log in the ring, each line with an id
// of the server's ring counter (logRing), in order from the server's
// start in microseconds: the filters applied in memory, a page before an
// id the last lines before it, an id below the ring's an empty page, a
// device and a time as on the store.
func TestLogWithoutStore(t *testing.T) {
	t.Parallel()
	r := startServer(t)
	ts := r.ts
	// The connect burst, which the start has through the pump.
	_, all := logOf(t, ts, "?limit=1000")
	if len(all) < 6 {
		t.Fatalf("the connect burst in the ring: %d lines", len(all))
	}
	for i, e := range all {
		if e.ID < r.s.started.UnixMicro() || i > 0 && e.ID <= all[i-1].ID {
			t.Fatalf("a ring event's id at %d: %v, the server started at %d µs", i, ids(all), r.s.started.UnixMicro())
		}
	}
	_, states := logOf(t, ts, "?kind=state&limit=2")
	if len(states) != 2 || states[0].Kind != "state" || states[1].Kind != "state" {
		t.Fatalf("kind=state&limit=2: %+v", states)
	}
	// The connect burst may have added events since the first read, all
	// of them with higher ids.
	newest := strconv.FormatInt(all[len(all)-1].ID, 10)
	if _, page := logOf(t, ts, "?limit=1000&before="+newest); !slices.Equal(ids(page), ids(all[:len(all)-1])) {
		t.Fatalf("before=%s on the ring: %v of %v", newest, ids(page), ids(all))
	}
	if _, page := logOf(t, ts, "?limit=2&before="+newest); !slices.Equal(ids(page), ids(all[len(all)-3:len(all)-1])) {
		t.Fatalf("before=%s&limit=2 on the ring: %v of %v", newest, ids(page), ids(all))
	}
	if _, page := logOf(t, ts, "?before=5"); len(page) != 0 {
		t.Fatalf("an id bound below the ring's ids: %d", len(page))
	}
	rf := states[0].Device
	_, mine := logOf(t, ts, "?limit=1000&device="+rf)
	if len(mine) == 0 {
		t.Fatalf("device=%s: nothing", rf)
	}
	for _, e := range mine {
		if e.Device != rf {
			t.Fatalf("device=%s: %+v", rf, e)
		}
	}
	last := all[len(all)-1].Time
	_, older := logOf(t, ts, "?limit=1000&before="+url.QueryEscape(last.Format(time.RFC3339Nano)))
	for _, e := range older {
		if !e.Time.Before(last) {
			t.Fatalf("before=%v on the ring: %+v", last, e)
		}
	}
	if len(older) == 0 && all[0].Time.Before(last) {
		t.Fatalf("before=%v on the ring: nothing", last)
	}
	_, newer := logOf(t, ts, "?limit=1000&since="+url.QueryEscape(last.Format(time.RFC3339Nano)))
	// The connect burst may have added events since the first read; of
	// those since its last one, count the ones it had.
	read := 0
	for _, e := range newer {
		if e.Time.Before(last) {
			t.Fatalf("since=%v on the ring: %+v", last, e)
		}
		if !e.Time.After(last) {
			read++
		}
	}
	if read == 0 || read+len(older) != len(all) {
		t.Fatalf("since=%v on the ring: %d of the first read (%d now), and %d before, of %d", last, read, len(newer), len(older), len(all))
	}
	if code, _ := logOf(t, ts, "?limit=1001"); code != http.StatusBadRequest {
		t.Fatalf("limit=1001: %d", code)
	}
	var raw json.RawMessage
	if code := getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/log?kind=nothing", &raw); code != 200 || string(raw) != "[]" {
		t.Fatalf("an empty page: %d %s", code, raw)
	}
}

// A page by command holds that command's events alone, each naming it;
// an event of the audit visibility is on the page of a user with audit
// and on no other user's; command takes a positive id.
func TestLogByCommandAndVisibility(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	ctx := t.Context()
	viewer := userToken(t, st, "anna", store.RoleViewer)
	cmd, err := st.AddCommand(ctx, store.Command{Action: "setpoint"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s.logServer(event{Kind: "command", Source: "queue", Time: now, Command: cmd.ID})
	s.logServer(event{Kind: "login", Source: "server", Time: now, audit: true})
	s.logServer(event{Kind: "change", Source: "config", Time: now})

	var evs []event
	if code := getJSON(t, ts, "secret", "/api/v1/cubes/KEQ0000100/log?command="+strconv.FormatInt(cmd.ID, 10), &evs); code != 200 || len(evs) != 1 || evs[0].Kind != "command" || evs[0].Command != cmd.ID {
		t.Fatalf("the command's page: %d %+v", code, evs)
	}
	kinds := func(token string) map[string]bool {
		t.Helper()
		var page []event
		if code := getJSON(t, ts, token, "/api/v1/cubes/KEQ0000100/log?limit=1000", &page); code != 200 {
			t.Fatalf("log: %d", code)
		}
		seen := map[string]bool{}
		for _, e := range page {
			seen[e.Kind] = true
		}
		return seen
	}
	if seen := kinds("secret"); !seen["login"] || !seen["change"] {
		t.Errorf("the owner's page: %v", seen)
	}
	if seen := kinds(viewer); seen["login"] || !seen["change"] {
		t.Errorf("a viewer's page: %v", seen)
	}
	for _, bad := range []string{"0", "-1", "x"} {
		if code, _ := callAPI(t, ts, "GET", "/api/v1/cubes/KEQ0000100/log?command="+bad, "secret", ""); code != 400 {
			t.Errorf("command=%s: %d", bad, code)
		}
	}
}

// A setpoint's lines are found by its command: the step queued and sent
// at debug, acknowledged at info, and its change line, each naming the
// command.
func TestSetpointLinesByCommand(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret"))).ts
	m := logMarkAs(t, ts, "secret")
	if code, text := callAPI(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", "secret", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("setpoint: %d %s", code, text)
	}
	rows := auditRows(t, ts, "secret", "?limit=1")
	if len(rows) != 1 || rows[0].CommandID == 0 {
		t.Fatalf("audit row %+v", rows)
	}
	id := strconv.FormatInt(rows[0].CommandID, 10)
	want := []string{"command:queued:debug", "command:sent:debug", "command:acknowledged:info", "change::info"}
	// A device's new state, where the room's command reached one, is left
	// out.
	logAfterN(t, m, "the setpoint's lines", len(want), func(e event) bool { return e.Command == rows[0].CommandID && e.Kind != "state" })
	var evs []event
	getJSON(t, ts, "secret", "/api/v1/cubes/KEQ0000100/log?level=debug&command="+id, &evs)
	var got []string
	for _, e := range evs {
		if e.Kind == "state" {
			continue
		}
		state, _ := e.Summary["state"].(string)
		got = append(got, e.Kind+":"+state+":"+e.Level)
		if e.Command != rows[0].CommandID {
			t.Fatalf("a line of another command: %+v", e)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("the setpoint's lines %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("the setpoint's lines %v, want %v", got, want)
		}
	}
}

// A sign-in, a failed one and a lockout are the server's lines, which a
// user with audit sees and a viewer does not, on the log and the stream.
func TestSignInLinesForAuditorsAlone(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	viewer := userToken(t, s.opts.Store, "anna", store.RoleViewer)
	m := logMarkAs(t, ts, "secret")
	s.logSignIn("login", "anna", 0, "192.0.2.1")
	s.logSignIn("login_failed", "bob", 0, "192.0.2.2")
	s.logLockout("192.0.2.2", "logins")
	kinds := func(token string) map[string]string {
		t.Helper()
		var page []event
		getJSON(t, ts, token, "/api/v1/cubes/KEQ0000100/log?limit=1000&source=server", &page)
		seen := map[string]string{}
		for _, e := range page {
			seen[e.Kind] = e.Level
		}
		return seen
	}
	logAfterN(t, m, "the owner's sign-in lines", 3, func(e event) bool { return e.Source == "server" && atInfo(e) })
	if seen := kinds("secret"); len(seen) != 3 || seen["login"] != "info" || seen["login_failed"] != "warn" || seen["locked_out"] != "warn" {
		t.Errorf("the owner's lines: %v", seen)
	}
	if seen := kinds(viewer); len(seen) != 0 {
		t.Errorf("a viewer's lines: %v", seen)
	}
	rt := s.runtimes()[0]
	sees := func(sub *subscriber) int {
		rt.subsMu.Lock()
		defer rt.subsMu.Unlock()
		n := 0
		for _, p := range rt.replay {
			if p.ev.audit && sub.sees(p.ev, p.user) {
				n++
			}
		}
		return n
	}
	if n := sees(&subscriber{user: 2}); n != 0 {
		t.Errorf("a viewer's stream sees %d sign-in lines", n)
	}
	if n := sees(&subscriber{audit: true}); n != 3 {
		t.Errorf("an auditor's stream sees %d sign-in lines, want 3", n)
	}
}

// A proxy client's setpoint is a command of the store, with no user and
// the client's address, whose step and the device's next state are found
// by ?command=; the client's connection is a line of source proxy.
func TestProxyClientsCommandInTheLog(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	proxyAddr := ports.Hold(t)
	rg := startServer(t, stored(), withOptions(Options{PollInterval: 50 * time.Millisecond, Proxy: []ProxyListener{{Addr: proxyAddr}}}), listenOn(ports))
	fc, ts, st := rg.fc, rg.ts, rg.st
	conn, r := proxyClient(t, proxyAddr)
	m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a010d}, 21, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	sent := logMark(t, ts)
	// The S reply, past the L lines the proxy pushes as the polls come.
	conn.Write([]byte(m.Wire()))
	for {
		reply, err := r.Read()
		if err != nil {
			t.Fatal(err)
		}
		if reply.Type == 'S' {
			break
		}
		if reply.Type != 'L' {
			t.Fatalf("%s answered %v", m, reply)
		}
	}
	acked, _ := logAfter(t, sent, "the proxy client's command acknowledged", func(e event) bool {
		return e.Source == "queue" && logLine("command", "")(e) && e.Summary["state"] == store.StateAcknowledged
	})
	id := acked.Command
	c, ok, err := st.Command(t.Context(), id)
	if err != nil || !ok || c.Action != "proxy.radio" || c.Target != "device:0a010d" || c.UserID != 0 || len(c.Steps) != 1 || !strings.Contains(string(c.Request), `"remote":"127.0.0.1:`) {
		t.Fatalf("the proxy client's command: %+v %v %v", c, ok, err)
	}
	testkit.Eventually(t, "the command finished", func() bool {
		c, _, _ = st.Command(t.Context(), id)
		return c.State == store.StateAcknowledged
	})

	// The device's new state names the command.
	greeting := recorded(t)
	raw, _ := base64.StdEncoding.DecodeString(greeting[len(greeting)-1].Data)
	copy(raw, []byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, 0x12, 0x01, 30, 42, 0, 0, 0})
	listed := logMark(t, ts)
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)})
	logAfter(t, listed, "the state line of the command", func(e event) bool { return e.Kind == "state" && e.Command == id })
	var evs []event
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/log?level=debug&command="+strconv.FormatInt(id, 10), &evs)
	kinds := map[string]bool{}
	for _, e := range evs {
		kinds[e.Kind] = true
	}
	if !kinds["command"] || !kinds["state"] {
		t.Fatalf("the command's lines: %+v", evs)
	}
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/log?source=proxy", &evs)
	if len(evs) == 0 || evs[0].Kind != "proxy_connected" || !strings.HasPrefix(fmt.Sprint(evs[0].Summary["remote"]), "127.0.0.1:") {
		t.Fatalf("the proxy's lines: %+v", evs)
	}
}

// secondCube is a second Cube, KEQ0000200, that never connects, for
// alsoCube.
var secondCube = CubeConfig{Serial: "KEQ0000200", Addr: "127.0.0.1:9"}

// rowID is the id of serial's row in st.
func rowID(t *testing.T, st *store.Store, serial string) int64 {
	t.Helper()
	row, ok, err := st.Cube(context.Background(), serial)
	if err != nil || !ok {
		t.Fatalf("no row of %s: %v", serial, err)
	}
	return row.ID
}

// allLog reads a page of every Cube's log.
func allLog(t *testing.T, ts *httptest.Server, query string) []event {
	t.Helper()
	var evs []event
	if code := getJSON(t, ts, "", "/api/v1/log"+query, &evs); code != 200 {
		t.Fatalf("log%s: %d", query, code)
	}
	return evs
}

// Every Cube's log is each Cube's rows, with the Cube's S/N, and the
// server's once, without one, oldest first; paged back by id across the
// Cubes, every row once; a device by its S/N or by its radio address on
// every Cube; a Cube's own log carries no Cube's S/N.
func TestLogOfEveryCube(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), alsoCube(secondCube))
	ts, s, st, second := r.ts, r.s, r.st, rowID(t, r.st, "KEQ0000200")
	// The fake Cube's burst, which the start has through the pump and in
	// the store.
	if _, own := logOf(t, ts, "?kind=state"); len(own) < 6 {
		t.Fatalf("the fake Cube's burst in the store: %d state lines", len(own))
	}
	at := time.Now().UTC()
	data, _ := json.Marshal(event{Kind: "state", Device: "0a0909", Serial: "MEQ0000909", Time: at})
	st.AddEvent(store.Event{CubeID: second, Time: at, Kind: "state", Source: "device", Device: "0a0909", Serial: "MEQ0000909", Data: data})
	s.logServer(systemEvent("settings_read", 0, nil))

	all := allLog(t, ts, "?limit=1000")
	servers, seconds := map[string]int{}, 0
	for i, e := range all {
		if i > 0 && e.ID <= all[i-1].ID {
			t.Fatalf("not oldest first at %d: %v", i, ids(all))
		}
		switch {
		case e.CubeSerial == "":
			if e.Source != "system" && e.Source != "server" {
				t.Fatalf("a Cube's line without its Cube: %+v", e)
			}
			servers[e.Kind]++
		case e.Serial == "MEQ0000909":
			seconds++
			if e.CubeSerial != "KEQ0000200" {
				t.Fatalf("the second Cube's line: %+v", e)
			}
		case e.CubeSerial != "KEQ0000100" && e.CubeSerial != "KEQ0000200":
			t.Fatalf("a Cube's line: %+v", e)
		}
	}
	if servers["server_started"] != 1 || servers["settings_read"] != 1 || seconds != 1 {
		t.Fatalf("the server's lines %v, the second Cube's %d", servers, seconds)
	}

	seen := map[int64]bool{}
	for before := all[len(all)-1].ID + 1; ; {
		page := allLog(t, ts, "?limit=4&before="+strconv.FormatInt(before, 10))
		if len(page) == 0 {
			break
		}
		for _, e := range page {
			if seen[e.ID] || e.ID >= before {
				t.Fatalf("paging: %d before %d", e.ID, before)
			}
			seen[e.ID] = true
		}
		before = page[0].ID
	}
	if len(seen) != len(all) {
		t.Fatalf("paged %d of %d", len(seen), len(all))
	}

	for _, device := range []string{"MEQ0000909", "0a0909"} {
		page := allLog(t, ts, "?device="+device)
		if len(page) != 1 || page[0].CubeSerial != "KEQ0000200" {
			t.Fatalf("device=%s: %+v", device, page)
		}
	}
	for _, e := range rawLog(t, ts, "?limit=1000") {
		if _, ok := e["cube_serial"]; ok {
			t.Fatalf("a Cube's own log names the Cube: %v", e)
		}
	}
}

// Without a store, every Cube's log merges the Cubes' rings by id, which
// they take from one counter, each Cube's events with its S/N and the
// server's once, though every ring keeps them: a line stamped an hour
// before it was kept comes last. Paged back by id across the rings,
// every line once.
func TestLogOfEveryCubeWithoutStore(t *testing.T) {
	t.Parallel()
	r := startServer(t, alsoCube(secondCube))
	ts, s := r.ts, r.s
	// The fake Cube's burst, and the line the second Cube's runtime logs
	// once its dial has failed, which can come after the start.
	testkit.Eventually(t, "the fake Cube's six state lines and the second Cube's disconnected", func() bool {
		var gone []event
		getJSON(t, ts, "", "/api/v1/cubes/KEQ0000200/log?kind=disconnected", &gone)
		_, own := logOf(t, ts, "?kind=state")
		return len(own) >= 6 && len(gone) > 0
	})
	late := systemEvent("settings_read", 0, nil)
	late.Time = late.Time.Add(-time.Hour)
	s.logServer(late)
	all := allLog(t, ts, "?limit=1000")
	at := slices.IndexFunc(all, func(e event) bool { return e.Kind == "settings_read" })
	if at < 1 || !all[at-1].Time.After(late.Time) {
		t.Fatalf("the line stamped an hour before it was kept, at %d, not after the lines before it: %v", at, ids(all))
	}
	servers, cubes := map[string]int{}, map[string]int{}
	for i, e := range all {
		if i > 0 && e.ID <= all[i-1].ID {
			t.Fatalf("not by id at %d: %v", i, ids(all))
		}
		if e.CubeSerial == "" {
			if e.Source != "system" && e.Source != "server" {
				t.Fatalf("a Cube's line without its Cube: %+v", e)
			}
			servers[e.Kind]++
		}
		cubes[e.CubeSerial]++
	}
	if servers["server_started"] != 1 || servers["settings_read"] != 1 {
		t.Fatalf("the server's lines, each once: %v", servers)
	}
	if cubes["KEQ0000100"] < 6 || cubes["KEQ0000200"] == 0 || len(cubes) != 3 {
		t.Fatalf("the lines by Cube: %v", cubes)
	}
	seen := map[int64]bool{}
	for before := all[len(all)-1].ID + 1; ; {
		page := allLog(t, ts, "?limit=4&before="+strconv.FormatInt(before, 10))
		if len(page) == 0 {
			break
		}
		for _, e := range page {
			if seen[e.ID] || e.ID >= before {
				t.Fatalf("paging: %d before %d", e.ID, before)
			}
			seen[e.ID] = true
		}
		before = page[0].ID
	}
	if len(seen) != len(all) {
		t.Fatalf("paged %d of %d", len(seen), len(all))
	}
}

// roomUIDs are the uids of the fake Cube's rooms, by number.
func roomUIDs(t *testing.T, ts *httptest.Server) map[int]string {
	t.Helper()
	var rooms []struct {
		ID  int    `json:"id"`
		UID string `json:"room_uid"`
	}
	if code := getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/rooms", &rooms); code != 200 {
		t.Fatalf("rooms: %d", code)
	}
	out := map[int]string{}
	for _, r := range rooms {
		out[r.ID] = r.UID
	}
	return out
}

// emitted emits a state event of a device on the fake Cube's runtime, with
// setBy, "" for none, stamped ago before now.
func emitted(t *testing.T, r *rig, device, setBy string, ago time.Duration) {
	t.Helper()
	rf, err := cube.ParseRFAddress(device)
	if err != nil {
		t.Fatal(err)
	}
	r.rt.emit(event{Kind: "state", Device: device, Serial: r.rt.client.Snapshot().Serial(rf), SetBy: setBy, Time: time.Now().UTC().Add(-ago)})
}

// marks names the lines of a page by their device and set_by.
func marks(evs []event) []string {
	out := []string{}
	for _, e := range evs {
		out = append(out, e.Device+" "+e.SetBy)
	}
	return out
}

// pageIs fails unless the page of path answers 200 with the lines want.
func pageIs(t *testing.T, ts *httptest.Server, path string, want ...string) []event {
	t.Helper()
	var evs []event
	code := getJSON(t, ts, "", path, &evs)
	if got := marks(evs); code != 200 || !slices.Equal(got, append([]string{}, want...)) {
		t.Errorf("%s: %d %v, want %v", path, code, got, want)
	}
	return evs
}

// beyondAll is a cursor beyond every id the log gives out.
const beyondAll = "4611686018427387904"

// setpoints= and room= on both routes, on the store and on the ring: the
// setpoint changes alone, with or without the week programme's, and a
// room's lines by its uid, with since, before, after and limit, which count
// only the lines that pass.
func TestLogBySetpointsAndRoom(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		opts []startOpt
	}{{"store", []startOpt{stored()}}, {"ring", nil}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, append(c.opts, rooms(), quiet(), alsoCube(secondCube))...)
			ts := r.ts
			const a, b, user = "0a0204 device", "0a0205 program", "0a0108 user"
			uids := roomUIDs(t, ts)
			two := uids[2]
			emitted(t, r, "0a0204", "device", 4*time.Second)
			emitted(t, r, "0a0205", "program", 3*time.Second)
			emitted(t, r, "0a0206", "", 2*time.Second)
			emitted(t, r, "0a0108", "user", time.Second)

			for _, route := range []string{"/api/v1/cubes/KEQ0000100/log", "/api/v1/log"} {
				all := pageIs(t, ts, route+"?setpoints=all", a, b, user)
				pageIs(t, ts, route+"?setpoints=no_program", a, user)
				pageIs(t, ts, route+"?setpoints=all&room="+two, a, b)
				pageIs(t, ts, route+"?setpoints=no_program&room="+two, a)
				if len(all) != 3 {
					continue
				}
				first, second := all[0], all[1]
				id := func(e event) string { return strconv.FormatInt(e.ID, 10) }
				at := func(e event) string { return url.QueryEscape(e.Time.Format(time.RFC3339Nano)) }
				q := route + "?setpoints=all&room=" + two
				// The lines the filters drop do not shorten a page.
				pageIs(t, ts, q+"&limit=1", b)
				pageIs(t, ts, q+"&limit=1&before="+id(second), a)
				pageIs(t, ts, q+"&limit=1&after=0", a)
				pageIs(t, ts, q+"&limit=1&after="+id(first), b)
				pageIs(t, ts, q+"&after="+id(second))
				pageIs(t, ts, route+"?setpoints=no_program&limit=1&after="+id(first), user)
				pageIs(t, ts, q+"&since="+at(second), b)
				pageIs(t, ts, q+"&before="+at(second), a)
				pageIs(t, ts, q+"&device=0a0205", b)
				pageIs(t, ts, q+"&kind=state&source=device&level=info", a, b)
				pageIs(t, ts, q+"&kind=connected")
				pageIs(t, ts, q+"&user=nobody")

				var mine []event
				if code := getJSON(t, ts, "", route+"?limit=1000&room="+two, &mine); code != 200 {
					t.Fatalf("%s: room: %d", route, code)
				}
				got := marks(mine)
				if !slices.Contains(got, "0a0206 ") || slices.Contains(got, user) {
					t.Errorf("%s: room 2's lines: %v", route, got)
				}
				pageIs(t, ts, route+"?room=00000000-0000-4000-8000-000000000000")
				pageIs(t, ts, route+"?room="+two+"x&after=0")
				// A cursor beyond the newest line is 409 also where the
				// page can hold no line.
				for _, q := range []string{"room=" + two, "room=" + two + "x", "user=nobody"} {
					if code := getJSON(t, ts, "", route+"?"+q+"&after="+beyondAll, nil); code != 409 {
						t.Errorf("%s?%s&after beyond: %d", route, q, code)
					}
				}
				for _, bad := range []string{"?setpoints=program", "?setpoints=ALL", "?setpoints=1"} {
					if code := getJSON(t, ts, "", route+bad, nil); code != 400 {
						t.Errorf("%s%s: %d", route, bad, code)
					}
				}
			}
			// A room of another Cube is none of this one's.
			pageIs(t, ts, "/api/v1/cubes/KEQ0000200/log?room="+two)
		})
	}
}

// A room of another Cube, which the store has rows of, gives an empty page
// on a Cube's route and that Cube's lines alone on every Cube's.
func TestLogByRoomOfAnotherCube(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), rooms(), quiet(), alsoCube(secondCube))
	ts, st, second := r.ts, r.st, rowID(t, r.st, "KEQ0000200")
	rooms, err := st.SyncRooms(t.Context(), second, []uint8{2})
	if err != nil || len(rooms) != 1 {
		t.Fatalf("rooms: %+v %v", rooms, err)
	}
	at := time.Now().UTC()
	data, _ := json.Marshal(event{Kind: "state", Device: "0a0909", Time: at})
	st.AddEvent(store.Event{CubeID: second, Time: at, Kind: "state", Source: "device", Level: store.LevelInfo, Device: "0a0909",
		RoomID: rooms[0].ID, SetBy: "device", Data: data})
	emitted(t, r, "0a0204", "device", 0)
	uid := rooms[0].UUID
	pageIs(t, ts, "/api/v1/cubes/KEQ0000100/log?room="+uid)
	pageIs(t, ts, "/api/v1/cubes/KEQ0000200/log?room="+uid, "0a0909 device")
	pageIs(t, ts, "/api/v1/log?room="+uid, "0a0909 device")
	pageIs(t, ts, "/api/v1/log?setpoints=all&room="+roomUIDs(t, ts)[2], "0a0204 device")
	if code := getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/log?room="+uid+"&after="+beyondAll, nil); code != 409 {
		t.Errorf("another Cube's room, after beyond: %d", code)
	}
}

// A deleted room's uid keeps its own lines and no others, not those of a
// later room with its number, on the store and on the ring.
func TestLogByADeletedRoom(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		opts []startOpt
	}{{"store", []startOpt{stored()}}, {"ring", nil}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, append(c.opts, confirming(time.Hour, 0))...)
			ts := r.ts
			old := roomUIDs(t, ts)[2]
			emitted(t, r, "0a0204", "device", 0)
			for _, rf := range []string{"0a0204", "0a0205", "0a0206"} {
				if code, out := do(t, ts, "PUT", confirmBase+"/devices/"+rf, `{"room_id":1}`); code != 200 {
					t.Fatalf("move %s: %d %v", rf, code, out)
				}
			}
			if code, out := do(t, ts, "DELETE", confirmBase+"/rooms/2", ""); code != 200 {
				t.Fatalf("delete: %d %v", code, out)
			}
			r.rt.pumpSync(t)
			code, out := do(t, ts, "PUT", confirmBase+"/devices/0a0204", `{"room_name":"Bad"}`)
			if code != 200 || out["room_id"] != float64(2) {
				t.Fatalf("the new room: %d %v", code, out)
			}
			r.rt.pumpSync(t)
			testkit.Eventually(t, "room 2's new uid", func() bool {
				uid := roomUIDs(t, ts)[2]
				return uid != "" && uid != old
			})
			emitted(t, r, "0a0204", "user", 0)
			for _, route := range []string{"/api/v1/cubes/KEQ0000100/log", "/api/v1/log"} {
				pageIs(t, ts, route+"?setpoints=all&room="+old, "0a0204 device")
				pageIs(t, ts, route+"?setpoints=all&room="+roomUIDs(t, ts)[2], "0a0204 user")
				var lines []event
				getJSON(t, ts, "", route+"?limit=1000&room="+old, &lines)
				if !slices.ContainsFunc(lines, func(e event) bool {
					return slices.ContainsFunc(e.ListChanges, func(c listChange) bool { return c.What == "room_deleted" })
				}) {
					t.Errorf("%s: the deletion's list line not among the deleted room's: %v", route, marks(lines))
				}
			}
		})
	}
}
