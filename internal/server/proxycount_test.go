// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// kitAfter is the counter's afterFunc by the kit's clock.
func kitAfter(clock *testkit.Clock) afterFunc {
	return func(d time.Duration, f func()) func() {
		t := clock.AfterFunc(d, f)
		return func() { t.Stop() }
	}
}

// pendingCount is how many lines a counter has counted and not written
// yet.
func pendingCount(c *proxyCounter) (n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, w := range c.windows {
		for _, tally := range w.tallies() {
			n += tally.n
		}
	}
	return n
}

// counted is a proxyCounter on the kit's clock, and the lines it wrote,
// each given its id as the log would.
type counted struct {
	*proxyCounter
	clock *testkit.Clock
	lines []event
	at    time.Time
}

func newCounted() *counted {
	c := &counted{clock: testkit.NewClock(time.Unix(1_700_000_000, 0)), at: time.Unix(1_700_000_000, 0)}
	c.proxyCounter = newProxyCounter(c.record, kitAfter(c.clock))
	return c
}

// newCountedCommands is newCounted of the proxy's clients' commands.
func newCountedCommands() *counted {
	c := newCounted()
	c.proxyCounter = newLineCounter(commandLineRules, c.record, kitAfter(c.clock))
	return c
}

func (c *counted) record(ev event) {
	ev.ID = int64(len(c.lines) + 1)
	if ev.ref != nil {
		ev.ref.Set(ev.ID)
	}
	c.lines = append(c.lines, ev)
}

// event adds a proxy's line, each a second after the one before.
func (c *counted) event(kind, level, remote string, summary map[string]any) {
	c.at = c.at.Add(time.Second)
	summary = maps.Clone(summary)
	if summary == nil {
		summary = map[string]any{}
	}
	if remote != "" {
		summary["remote"] = remote
	}
	c.add(event{Kind: kind, Source: "proxy", Level: level, Time: c.at, Summary: summary})
}

// failed adds a line at warn of a command that the client at remote
// passed on for device, "" for none, each a second after the one before.
func (c *counted) failed(device, state, remote, why string, step int64) {
	c.at = c.at.Add(time.Second)
	ev := event{Kind: "command", Source: "queue", Level: "warn", Time: c.at, Device: device, Error: why,
		Summary: map[string]any{"state": state, "step": step, "key": ""}}
	markProxyCommand(&ev, remote)
	c.add(ev)
}

// failedRoom is failed for a room's command that names no device.
func (c *counted) failedRoom(room int) {
	c.at = c.at.Add(time.Second)
	ev := event{Kind: "command", Source: "queue", Level: "warn", Time: c.at, room: uint8(room),
		Summary: map[string]any{"state": "failed", "key": "", "room": room}}
	markProxyCommand(&ev, "192.0.2.1:1")
	c.add(ev)
}

// wrote is the lines written, each as its kind, remote, more and like.
func (c *counted) wrote() []string {
	var out []string
	for _, ev := range c.lines {
		s := ev.Kind
		for _, k := range []string{"remote", "why", "line", "more", "like"} {
			if v, ok := ev.Summary[k]; ok {
				s += fmt.Sprintf(" %s=%v", k, v)
			}
		}
		out = append(out, s)
	}
	return out
}

func wantCounted(t *testing.T, c *counted, want ...string) {
	t.Helper()
	if got := c.wrote(); !slices.Equal(got, want) {
		t.Fatalf("lines written:\n%q\nwant:\n%q", got, want)
	}
}

func TestProxyCounterCountsEqualLines(t *testing.T) {
	t.Parallel()
	c := newCounted()
	for i := range 100 {
		c.event("proxy_connected", "info", fmt.Sprintf("192.0.2.1:%d", 1000+i), nil)
	}
	wantCounted(t, c, "proxy_connected remote=192.0.2.1:1000")
	c.clock.Add(proxyWindow - time.Nanosecond)
	wantCounted(t, c, "proxy_connected remote=192.0.2.1:1000")
	c.clock.Add(time.Nanosecond)
	wantCounted(t, c, "proxy_connected remote=192.0.2.1:1000", "proxy_connected remote=192.0.2.1 more=99 like=1")
	if ev := c.lines[1]; ev.Level != "info" || ev.Source != "proxy" {
		t.Errorf("the count line is %s of %s", ev.Level, ev.Source)
	}
	// A new window: the next is written at once again.
	c.event("proxy_connected", "info", "192.0.2.1:2000", nil)
	if n := len(c.lines); n != 3 {
		t.Fatalf("after the window %d lines", n)
	}
}

func TestProxyCounterWritesDifferingLines(t *testing.T) {
	t.Parallel()
	c := newCounted()
	c.event("proxy_discarded", "warn", "192.0.2.1:1", map[string]any{"line": "s"})
	c.event("proxy_discarded", "warn", "192.0.2.1:2", map[string]any{"line": "r"})
	c.event("proxy_discarded", "warn", "192.0.2.2:3", map[string]any{"line": "s"})
	c.add(event{Kind: "proxy_discarded", Source: "proxy", Level: "warn", Time: c.at, Error: "other",
		Summary: map[string]any{"remote": "192.0.2.1:4", "line": "s"}})
	if n := len(c.lines); n != 4 {
		t.Fatalf("another detail, address or reason: %d lines, want 4: %q", n, c.wrote())
	}
	c.clock.Add(proxyWindow)
	if n := len(c.lines); n != 4 {
		t.Fatalf("a count of nothing written: %q", c.wrote())
	}
}

func TestProxyCounterCapsDifferingLines(t *testing.T) {
	t.Parallel()
	c := newCounted()
	for i := range proxyDiffering + 7 {
		c.event("proxy_connected", "info", fmt.Sprintf("192.0.2.%d:1", i+1), nil)
	}
	// A line written already is still counted apart.
	c.event("proxy_connected", "info", "192.0.2.1:2", nil)
	if n := len(c.lines); n != proxyDiffering {
		t.Fatalf("%d lines at once, want %d", n, proxyDiffering)
	}
	c.clock.Add(proxyWindow)
	if got, want := c.wrote()[proxyDiffering:], []string{"proxy_connected more=7 like=1", "proxy_connected remote=192.0.2.1 more=1 like=1"}; !slices.Equal(got, want) {
		t.Fatalf("the counts %q, want %q", got, want)
	}
}

// A pending count is written before a line that settles it or that it
// settles, so that the alert list ends as the events did.
func TestProxyCounterWritesBeforeWhatSettles(t *testing.T) {
	t.Parallel()
	refused := map[string]any{"why": "cube not connected"}
	alerts := func(c *counted) []logAlert {
		warnings := slices.DeleteFunc(slices.Clone(c.lines), func(e event) bool { return e.Level != "warn" })
		return unsettled(warnings, c.lines, c.at)
	}

	t.Run("a connect of the Cube", func(t *testing.T) {
		t.Parallel()
		c := newCounted()
		c.event("proxy_refused", "warn", "192.0.2.1:1", refused)
		c.event("proxy_refused", "warn", "192.0.2.1:2", refused)
		c.before("connected")
		c.record(event{Kind: "connected", Level: "info"})
		wantCounted(t, c, "proxy_refused remote=192.0.2.1:1 why=cube not connected",
			"proxy_refused remote=192.0.2.1 why=cube not connected more=1 like=1", "connected")
		if a := alerts(c); len(a) != 0 {
			t.Fatalf("unsettled: %+v", a)
		}
		// Refused again after the connect: shown at once.
		c.event("proxy_refused", "warn", "192.0.2.1:3", refused)
		if a := alerts(c); len(a) != 1 {
			t.Fatalf("a refusal after the connect: %+v", a)
		}
	})
	t.Run("a client's connect", func(t *testing.T) {
		t.Parallel()
		c := newCounted()
		c.event("proxy_refused", "warn", "192.0.2.1:1", refused)
		c.event("proxy_refused", "warn", "192.0.2.1:2", refused)
		c.event("proxy_connected", "info", "192.0.2.3:1", nil)
		if a := alerts(c); len(a) != 0 {
			t.Fatalf("unsettled: %q %+v", c.wrote(), a)
		}
	})
	t.Run("a refusal after the clients' connects", func(t *testing.T) {
		t.Parallel()
		c := newCounted()
		c.event("proxy_connected", "info", "192.0.2.3:1", nil)
		c.event("proxy_connected", "info", "192.0.2.3:2", nil)
		c.event("proxy_refused", "warn", "192.0.2.1:1", refused)
		// The pending connect came before the refusal, and so does its
		// line: the refusal stays unsettled.
		if a := alerts(c); len(a) != 1 {
			t.Fatalf("alerts: %q %+v", c.wrote(), a)
		}
	})
	t.Run("counts of both, in the order of their last", func(t *testing.T) {
		t.Parallel()
		c := newCounted()
		c.event("proxy_refused", "warn", "192.0.2.1:1", refused)
		c.event("proxy_connected", "info", "192.0.2.3:1", nil)
		c.event("proxy_connected", "info", "192.0.2.3:2", nil)
		c.event("proxy_refused", "warn", "192.0.2.1:2", refused)
		c.close()
		if a := alerts(c); len(a) != 1 || c.lines[len(c.lines)-1].Kind != "proxy_refused" {
			t.Fatalf("alerts: %q %+v", c.wrote(), a)
		}
	})
}

func TestProxyCounterCloses(t *testing.T) {
	t.Parallel()
	c := newCounted()
	c.event("proxy_disconnected", "info", "192.0.2.1:1", nil)
	c.event("proxy_disconnected", "info", "192.0.2.1:2", nil)
	c.close()
	c.close()
	wantCounted(t, c, "proxy_disconnected remote=192.0.2.1:1", "proxy_disconnected remote=192.0.2.1 more=1 like=1")
	c.clock.Add(proxyWindow)
	// Nothing would write a count from now on: each line is written.
	c.event("proxy_disconnected", "info", "192.0.2.1:3", nil)
	c.event("proxy_disconnected", "info", "192.0.2.1:4", nil)
	if n := len(c.lines); n != 4 {
		t.Fatalf("after the close: %q", c.wrote())
	}
}

// proxyRows are the store's rows of source proxy, oldest first.
func proxyRows(t *testing.T, st *store.Store) []store.Event {
	t.Helper()
	if err := st.FlushEvents(context.Background()); err != nil {
		t.Fatal(err)
	}
	cubeID := rowID(t, st, "KEQ0000100")
	rows, err := st.Events(context.Background(), store.EventQuery{CubeID: cubeID, Source: "proxy", Forward: true, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// containsJSON reports whether a row's data holds part.
func containsJSON(data json.RawMessage, part string) bool {
	return strings.Contains(string(data), part)
}

// A flood of a proxy's clients leaves the first line in the store and,
// after the window, one that counts the rest and names the first's id;
// a Cube's connect writes a pending refusal first, so that the alerts
// end settled; and the server's stop writes what is pending.
func TestProxyRepeatedLinesInTheLog(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Now())
	ports := &testkit.Ports{}
	addr := ports.Hold(t)
	rg := startServer(t, stored(), withOptions(Options{Proxy: []ProxyListener{{Addr: addr}}, proxyAfter: kitAfter(clock)}), listenOn(ports))

	for range 20 {
		conn, _ := proxyClient(t, addr)
		conn.Close()
	}
	// The clients' lines, all taken: one window each for two kinds.
	testkit.Eventually(t, "the clients' 38 counted lines", func() bool { return pendingCount(rg.rt.proxyLines) == 38 })
	if rows := proxyRows(t, rg.st); len(rows) != 2 {
		t.Fatalf("%d rows at once, want the first connect and the first going", len(rows))
	}
	clock.Add(proxyWindow)
	rows := proxyRows(t, rg.st)
	if len(rows) != 4 {
		t.Fatalf("%d rows after the window, want 4", len(rows))
	}
	for _, kind := range []string{"proxy_connected", "proxy_disconnected"} {
		var of []store.Event
		for _, r := range rows {
			if r.Kind == kind {
				of = append(of, r)
			}
		}
		if len(of) != 2 {
			t.Fatalf("%s: %d rows", kind, len(of))
		}
		want := fmt.Sprintf(`"summary":{"like":%d,"more":19,"remote":"127.0.0.1"}`, of[0].ID)
		if !containsJSON(of[1].Data, want) {
			t.Fatalf("%s's count %s, want %s", kind, of[1].Data, want)
		}
	}

	// A refusal, its repeat pending, then the Cube's connect.
	refuse := func() {
		rg.rt.proxyEvent(proxy.Event{Kind: proxy.EventRefused, Level: 4, Remote: "192.0.2.7:5000", Summary: map[string]any{"why": "cube not connected"}})
	}
	refuse()
	refuse()
	rg.fc.Pause()
	testkit.Eventually(t, "the cube's loss", func() bool { return !rg.rt.client.Connected() })
	if err := rg.fc.Resume(); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the alerts without the refusal", func() bool {
		var a logAlertsView
		getJSON(t, rg.ts, "", "/api/v1/log/alerts", &a)
		return len(proxyRows(t, rg.st)) == 6 &&
			!slices.ContainsFunc(a.Alerts, func(a logAlert) bool { return a.Kind == "proxy_refused" })
	})

	rg.rt.proxyEvent(proxy.Event{Kind: proxy.EventWarning, Level: 4, Remote: "192.0.2.7:5001", Summary: map[string]any{"what": "metadata_multipart"}})
	rg.rt.proxyEvent(proxy.Event{Kind: proxy.EventWarning, Level: 4, Remote: "192.0.2.7:5002", Summary: map[string]any{"what": "metadata_multipart"}})
	rg.stop()
	rows = proxyRows(t, rg.st)
	if last := rows[len(rows)-1]; last.Kind != proxy.EventWarning || !containsJSON(last.Data, `"more":1,`) {
		t.Fatalf("the stop left the count unwritten: %s %s", last.Kind, last.Data)
	}
}

// What a Cube has counted is written as the Cube is removed.
func TestProxyCountAtACubesRemoval(t *testing.T) {
	t.Parallel()
	rg := startServer(t, stored())
	for i := range 3 {
		rg.rt.proxyEvent(proxy.Event{Kind: proxy.EventDisconnected, Remote: fmt.Sprintf("192.0.2.7:%d", 5000+i)})
	}
	rg.s.removeCube(rg.rt)
	rows := proxyRows(t, rg.st)
	if len(rows) != 2 || !containsJSON(rows[1].Data, `"more":2,`) {
		t.Fatalf("%d rows at the removal", len(rows))
	}
}

// The failed commands of a proxy's clients are equal by their device and
// key alone: the client's address, the error, the state and the step
// differ as the client likes.
func TestCommandCounterCountsByDeviceAndKey(t *testing.T) {
	t.Parallel()
	c := newCountedCommands()
	c.failed("", "failed", "192.0.2.1:1000", "refused", 1)
	c.failed("", "failed", "192.0.2.1:1001", "refused", 2)
	c.failed("", "dropped", "[2001:db8::7]:1000", "too late", 3)
	c.failed("0a0101", "failed", "192.0.2.1:1002", "refused", 4)
	c.failed("0a0101", "failed", "192.0.2.1:1003", "no answer", 5)
	wantCounted(t, c, "command remote=192.0.2.1", "command remote=192.0.2.1")
	c.clock.Add(proxyWindow)
	// The remote stays where every line counted has the first's.
	wantCounted(t, c, "command remote=192.0.2.1", "command remote=192.0.2.1",
		"command more=2 like=1", "command remote=192.0.2.1 more=1 like=2")
	first, count := c.lines[1], c.lines[3]
	if first.Summary["asked"] != setByProxy || first.Summary["step"] != int64(4) || first.Error != "refused" {
		t.Errorf("the line written: %+v", first)
	}
	if count.Source != "queue" || count.Level != "warn" || count.Device != "0a0101" || count.Error != "" || count.Command != 0 ||
		count.Summary["asked"] != setByProxy || count.Summary["state"] != "failed" || count.Summary["key"] != "" || count.Summary["step"] != nil {
		t.Errorf("the count line: %+v", count)
	}
	c.failed("", "failed", "192.0.2.1:1004", "refused", 6)
	if n := len(c.lines); n != 5 {
		t.Fatalf("a failure after the window is not written at once: %q", c.wrote())
	}
}

// A window writes the lines of ten devices, and one line counts those of
// the further ones, of no device.
func TestCommandCounterCapsDevices(t *testing.T) {
	t.Parallel()
	c := newCountedCommands()
	for i := range proxyDiffering + 1 {
		for range 2 {
			c.failed(fmt.Sprintf("0a01%02x", i+1), "failed", "192.0.2.1:1", "no answer", 1)
		}
	}
	if n := len(c.lines); n != proxyDiffering {
		t.Fatalf("%d lines at once, want %d", n, proxyDiffering)
	}
	c.clock.Add(proxyWindow)
	if n := len(c.lines); n != 2*proxyDiffering+1 {
		t.Fatalf("%d lines after the window, want ten, their counts and the rest: %q", n, c.wrote())
	}
	rest := c.lines[len(c.lines)-1]
	if want := map[string]any{"asked": setByProxy, "rest": true, "more": 2, "like": int64(1)}; rest.Device != "" || !maps.Equal(rest.Summary, want) {
		t.Errorf("the further devices' line: %q %v, want %v", rest.Device, rest.Summary, want)
	}
}

// A line that settles failed commands comes after what is counted of its
// own device and key, whose next failure is written at once; the counts
// of the others go on.
func TestCommandCounterEndsByDeviceAndKey(t *testing.T) {
	t.Parallel()
	c := newCountedCommands()
	for range 2 {
		c.failed("", "failed", "192.0.2.1:1", "refused", 1)
		c.failed("0a0101", "failed", "192.0.2.1:1", "no answer", 2)
	}
	acknowledged := func(device, key string) event {
		return event{Kind: "command", Source: "queue", Level: "info", Device: device, Summary: map[string]any{"state": "acknowledged", "key": key}}
	}
	c.ended(acknowledged("0a0102", ""))
	c.ended(acknowledged("0a0101", "temp:0a0101"))
	if n := len(c.lines); n != 2 {
		t.Fatalf("another device's and another key's command ended the counting: %q", c.wrote())
	}
	c.ended(acknowledged("0a0101", ""))
	wantCounted(t, c, "command remote=192.0.2.1", "command remote=192.0.2.1", "command remote=192.0.2.1 more=1 like=2")
	c.failed("0a0101", "failed", "192.0.2.1:1", "no answer", 3)
	if n := len(c.lines); n != 4 {
		t.Fatalf("the next failure of the device is not written at once: %q", c.wrote())
	}
	c.failed("", "failed", "192.0.2.1:1", "refused", 4)
	c.close()
	if got, want := c.wrote()[4:], []string{"command remote=192.0.2.1 more=2 like=1"}; !slices.Equal(got, want) {
		t.Fatalf("at the close %q, want %q", got, want)
	}
	c.failed("", "failed", "192.0.2.1:1", "refused", 5)
	c.failed("", "failed", "192.0.2.1:1", "refused", 6)
	if n := len(c.lines); n != 7 {
		t.Fatalf("after the close every line is written: %q", c.wrote())
	}
}

// commandRows are a Cube's rows of kind command at level or above, oldest
// first.
func commandRows(t *testing.T, st *store.Store, cubeID int64, level int) []event {
	t.Helper()
	return kindRows(t, st, cubeID, "command", level)
}

// kindRows are a Cube's rows of a kind at level or above, oldest first.
func kindRows(t *testing.T, st *store.Store, cubeID int64, kind string, level int) []event {
	t.Helper()
	if err := st.FlushEvents(context.Background()); err != nil {
		t.Fatal(err)
	}
	var out []event
	for after := int64(0); ; {
		rows := storekit.Events(t, st, store.EventQuery{CubeIDs: []int64{cubeID}, Server: cubeID == 0, Kind: kind, MinLevel: &level, Forward: true, AfterID: after})
		for _, row := range rows {
			ev, err := rowEvent(row)
			if err != nil {
				t.Fatal(err)
			}
			ev.Command = row.CommandID
			out, after = append(out, ev), row.ID
		}
		if len(rows) < store.MaxEventsPage {
			return out
		}
	}
}

// However many commands a proxy's clients fail, from whatever addresses
// and with whatever errors, a window leaves a first line, its count and
// the further devices' line of those without a device, and however many
// windows there were, only the newest of each are open.
func TestCommandFloodLeavesFewLines(t *testing.T) {
	t.Parallel()
	const windows, each = 1000, 100
	st := storekit.Open(t, "")
	if err := st.SetSettler(t.Context(), alertSettler()); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	writer := st.StartEvents(ctx)
	t.Cleanup(func() { stop(); <-writer })
	c := newCountedCommands()
	c.write = func(ev event) { st.AddEvent(storedEvent(0, ev)) }
	written := func() bool { return st.FlushEvents(t.Context()) == nil }
	want := 0
	for w := range windows {
		for i := range each {
			c.failed("", []string{"failed", "dropped"}[i%2], fmt.Sprintf("[2001:db8::%x]:1", w*each+i), fmt.Sprintf("why %d", i), int64(i))
		}
		want += 2
		if w%100 == 0 { // the devices' too, more than a window writes
			for i := range proxyDiffering + 3 {
				c.failed(fmt.Sprintf("0a01%02x", i+1), "failed", "192.0.2.1:1", "no answer", 1)
			}
			want++
		}
		c.clock.Add(proxyWindow)
		testkit.Eventually(t, "the lines written", written)
		open := 0
		for _, row := range storekit.Events(t, st, store.EventQuery{Server: true, Kind: "command", Open: true}) {
			if row.Device == "" {
				open++
			}
		}
		if open < 2 || open > 3 {
			t.Fatalf("%d open lines without a device after window %d, want the last line, its count and the further devices'", open, w+1)
		}
	}
	noDevice, more := 0, 0
	for _, ev := range commandRows(t, st, 0, store.LevelWarn) {
		if ev.Device == "" {
			noDevice++
			if ev.Summary["rest"] == nil {
				more += int(summaryID(&ev, "more"))
			}
		}
	}
	if noDevice != want || more != windows*(each-1) {
		t.Errorf("%d lines without a device that count %d, want %d that count %d", noDevice, more, want, windows*(each-1))
	}
}

// The commands that name no device are counted by their room, and the
// line that counts them is that room's.
func TestCommandCounterCountsEachRoomApart(t *testing.T) {
	t.Parallel()
	c := newCountedCommands()
	for _, room := range []int{1, 2, 1, 2, 2} {
		c.failedRoom(room)
	}
	if n := len(c.lines); n != 2 {
		t.Fatalf("%d lines at once, want one for each room: %q", n, c.wrote())
	}
	ack := event{Kind: "command", Source: "queue", Level: "info", room: 2, Summary: map[string]any{"state": "acknowledged", "key": "", "room": 2}}
	c.ended(ack)
	if n := len(c.lines); n != 3 || c.lines[2].room != 2 || c.lines[2].Summary["room"] != 2 || summaryID(&c.lines[2], "more") != 2 {
		t.Fatalf("room 2 ended: %q, %+v", c.wrote(), c.lines[len(c.lines)-1])
	}
	c.failedRoom(1) // still counted
	c.failedRoom(2) // written at once
	if n := len(c.lines); n != 4 || c.lines[3].room != 2 {
		t.Fatalf("after room 2 ended: %q", c.wrote())
	}
	c.clock.Add(proxyWindow)
	if n := len(c.lines); n != 5 || c.lines[4].room != 1 || c.lines[4].Summary["room"] != 1 || summaryID(&c.lines[4], "more") != 2 {
		t.Fatalf("room 1's count: %q", c.wrote())
	}
}

// A proxy client's room commands to address 000000 name no device: each
// room's failures are its own lines and alerts, and a room's command the
// Cube takes settles that room's alone.
func TestProxyRoomCommandsKeptApart(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Now())
	ports := &testkit.Ports{}
	addr := ports.Hold(t)
	rg := startServer(t, stored(), withOptions(Options{Proxy: []ProxyListener{{Addr: addr}}, proxyAfter: kitAfter(clock)}), listenOn(ports))
	cubeID := rowID(t, rg.st, "KEQ0000100")
	conn, _ := proxyClient(t, addr)
	send := func(room uint8) {
		t.Helper()
		m, err := cube.CmdSetTemperature(cube.Target{RFAddress: cube.ZeroAddress, RoomID: room, Room: true}, 21, cube.ModeManual, cube.Until{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Write([]byte(m.Wire())); err != nil {
			t.Fatal(err)
		}
	}
	rg.fc.Pause()
	testkit.Eventually(t, "the Cube away", func() bool { return !rg.rt.client.Connected() })
	send(1)
	send(2)
	testkit.Eventually(t, "a line for each room", func() bool { return len(commandRows(t, rg.st, cubeID, store.LevelWarn)) == 2 })
	rooms := func() (out []int64) {
		t.Helper()
		list, _ := alertsOf(t, rg.ts, "", "?lines=true")
		for _, a := range list {
			if a.Kind == "command" {
				summary, _ := a.Line["summary"].(map[string]any)
				room, _ := summary["room"].(float64)
				out = append(out, int64(room))
			}
		}
		slices.Sort(out)
		return out
	}
	if got := rooms(); !slices.Equal(got, []int64{1, 2}) {
		t.Fatalf("alerts of rooms %v, want 1 and 2", got)
	}
	if err := rg.fc.Resume(); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the Cube back", rg.rt.client.Connected)
	send(2)
	testkit.Eventually(t, "room 2's command acknowledged", func() bool {
		return slices.ContainsFunc(commandRows(t, rg.st, cubeID, store.LevelInfo), func(ev event) bool {
			return acknowledged(&ev) && summaryID(&ev, "room") == 2
		})
	})
	if got := rooms(); !slices.Equal(got, []int64{1}) {
		t.Fatalf("alerts of rooms %v after room 2's, want 1", got)
	}
}

// A proxy client's burst of commands while the Cube is away is one failed
// line at once and one count of the others after the window, with a row
// for each command; a command acknowledged for no device settles the line
// and its count; and the server's stop writes what is pending.
func TestProxyCommandsRepeatedInTheLog(t *testing.T) {
	t.Parallel()
	const burst = 6
	clock := testkit.NewClock(time.Now())
	ports := &testkit.Ports{}
	addr := ports.Hold(t)
	rg := startServer(t, stored(), withOptions(Options{Proxy: []ProxyListener{{Addr: addr}}, proxyAfter: kitAfter(clock)}), listenOn(ports))
	cubeID := rowID(t, rg.st, "KEQ0000100")
	wakeup := cube.CmdWakeup(30, cube.WakeupAll, "")
	conn, r := proxyClient(t, addr)
	away := func() {
		t.Helper()
		rg.fc.Pause()
		testkit.Eventually(t, "the Cube away", func() bool { return !rg.rt.client.Connected() })
	}
	fail := func(n int) {
		t.Helper()
		for range n {
			if _, err := fmt.Fprintf(conn, "%s\r\n", wakeup); err != nil {
				t.Fatal(err)
			}
		}
	}
	away()
	fail(burst)
	testkit.Eventually(t, "the burst counted", func() bool { return pendingCount(rg.rt.commandLines) == burst-1 })
	rows := commandRows(t, rg.st, cubeID, store.LevelWarn)
	if len(rows) != 1 || rows[0].Summary["state"] != "failed" || rows[0].Summary["asked"] != setByProxy || rows[0].Summary["remote"] != "127.0.0.1" || rows[0].Command == 0 {
		t.Fatalf("at once: %+v", rows)
	}
	clock.Add(proxyWindow)
	rows = commandRows(t, rg.st, cubeID, store.LevelWarn)
	if len(rows) != 2 || summaryID(&rows[1], "more") != burst-1 || summaryID(&rows[1], "like") != rows[0].ID || rows[1].Command != 0 {
		t.Fatalf("after the window: %+v", rows)
	}
	commands := map[int64]bool{}
	for _, ev := range commandRows(t, rg.st, cubeID, store.LevelDebug) {
		if ev.Summary["state"] == "queued" {
			commands[ev.Command] = true
		}
	}
	if len(commands) != burst {
		t.Fatalf("%d commands queued, want %d", len(commands), burst)
	}
	for id := range commands {
		testkit.Eventually(t, "the command's row failed", func() bool {
			c, ok, err := rg.st.Command(t.Context(), id)
			return err == nil && ok && c.State == store.StateFailed && len(c.Steps) == 1 && c.Steps[0].State == store.StateFailed
		})
	}

	alerts := func() (n int) {
		list, _ := alertsOf(t, rg.ts, "", "")
		for _, a := range list {
			if a.Kind == "command" {
				n++
			}
		}
		return n
	}
	if n := alerts(); n != 2 {
		t.Fatalf("%d alerts, want the line and its count", n)
	}
	fail(2) // written, and counted
	testkit.Eventually(t, "the next one counted", func() bool { return pendingCount(rg.rt.commandLines) == 1 })
	if err := rg.fc.Resume(); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the Cube back", rg.rt.client.Connected)
	if _, err := fmt.Fprintf(conn, "%s\r\n", wakeup); err != nil {
		t.Fatal(err)
	}
	if m, err := r.Read(); err != nil {
		t.Fatalf("the wakeup answered %v, %v", m, err)
	}
	testkit.Eventually(t, "no alert left", func() bool { return rg.st.FlushEvents(t.Context()) == nil && alerts() == 0 })
	if n := len(commandRows(t, rg.st, cubeID, store.LevelWarn)); n != 4 {
		t.Errorf("%d warnings, want two lines and their counts", n)
	}

	away()
	fail(3)
	testkit.Eventually(t, "two counted", func() bool { return pendingCount(rg.rt.commandLines) == 2 })
	rg.stop()
	rows = commandRows(t, rg.st, cubeID, store.LevelWarn)
	if last := rows[len(rows)-1]; len(rows) != 6 || summaryID(&last, "more") != 2 {
		t.Errorf("the stop left the count unwritten: %d warnings, the last %+v", len(rows), last)
	}
}

// A proxy client's commands to radio address 000000, and those that link
// a device to it, devices of its choosing among them, are one line of the
// proxy's at once and one count of the others after the window; no
// command and no row is made of them. Each line stays an alert until a
// person settles it (AP AlertsStored, D16-B).
func TestProxyZeroAddressInTheLog(t *testing.T) {
	t.Parallel()
	const devices = proxyDiffering + 5
	clock := testkit.NewClock(time.Now())
	ports := &testkit.Ports{}
	addr := ports.Hold(t)
	rg := startServer(t, stored(), withOptions(Options{Proxy: []ProxyListener{{Addr: addr}}, proxyAfter: kitAfter(clock)}), listenOn(ports))
	cubeID := rowID(t, rg.st, "KEQ0000100")
	anna := userToken(t, rg.st, "anna", store.RoleOwner)
	conn, _ := proxyClient(t, addr)
	direct, err := cube.CmdSetTemperature(cube.Target{RFAddress: cube.ZeroAddress}, 21, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	// row writes a row of the commands, the next by its id.
	row := func() int64 {
		t.Helper()
		c, err := rg.st.AddCommand(t.Context(), store.Command{CubeID: cubeID, Action: "test"})
		if err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	before := row()
	lines := []cube.Message{direct}
	for i := range devices {
		lines = append(lines, cube.CmdLinkPartner(cube.Target{RFAddress: cube.RFAddress(0x0a01c0 + i)}, i%2 == 0, cube.ZeroAddress, cube.DeviceWallThermostat))
	}
	for _, m := range lines {
		if _, err := conn.Write([]byte(m.Wire())); err != nil {
			t.Fatal(err)
		}
	}
	refusals := func() []event {
		t.Helper()
		return kindRows(t, rg.st, cubeID, "proxy_command_refused", store.LevelDebug)
	}
	testkit.Eventually(t, "the refusals counted", func() bool { return pendingCount(rg.rt.proxyLines) == devices })
	if rows := refusals(); len(rows) != 1 || rows[0].Level != "warn" || rows[0].Source != "proxy" || rows[0].Device != "" || rows[0].Command != 0 ||
		rows[0].Summary["line"] != "s" || rows[0].Summary["why"] != "zero_address" || rows[0].Summary["remote"] != conn.LocalAddr().String() {
		t.Fatalf("at once: %+v", rows)
	}
	clock.Add(proxyWindow)
	rows := refusals()
	if len(rows) != 2 || summaryID(&rows[1], "more") != devices || summaryID(&rows[1], "like") != rows[0].ID {
		t.Fatalf("after the window: %+v", rows)
	}
	if got := commandRows(t, rg.st, cubeID, store.LevelDebug); len(got) != 0 {
		t.Errorf("lines of a command: %+v", got)
	}
	if n := row() - before; n != 1 {
		t.Errorf("%d rows of the commands made", n-1)
	}
	for _, row := range rows {
		if code, body := callAPI(t, rg.ts, "POST", fmt.Sprintf("/api/v1/log/alerts/%d/settle", row.ID), anna, ""); code != 200 {
			t.Errorf("line %d settled by a person: %d %s", row.ID, code, body)
		}
	}
	if left, _ := alertsOf(t, rg.ts, anna, ""); byKind(t, left)["proxy_command_refused"] != 0 {
		t.Errorf("the alerts after the settles: %+v", left)
	}
}

// A failed command of a user, of the API and of the server's own, a
// schedule's among them, is written each time, counted by nothing.
func TestOnlyProxyCommandsAreCounted(t *testing.T) {
	t.Parallel()
	rg := startServer(t, stored())
	cubeID := rowID(t, rg.st, "KEQ0000100")
	o := rg.s.newObserver(rg.rt).(*stepObserver)
	who := map[string]any{"a user": &askedBy{by: setByUser, userID: 1}, "the API's key": &askedBy{by: setByUser}, "the server": nil}
	for _, asked := range who {
		for range 3 {
			o.stepEvent(engine.Command{Target: 0x0a0101, Asked: asked}, 0, 0, store.StateFailed, "warn", map[string]any{"error": "no answer"})
		}
	}
	rows := commandRows(t, rg.st, cubeID, store.LevelWarn)
	if len(rows) != 3*len(who) || pendingCount(rg.rt.commandLines) != 0 {
		t.Fatalf("%d lines, want each of %d", len(rows), 3*len(who))
	}
	for _, ev := range rows {
		if ev.Summary["asked"] != nil || ev.Summary["remote"] != nil {
			t.Errorf("marked as a proxy client's: %v", ev.Summary)
		}
	}
}

// A proxy client's failed command, written or counted, settles the older
// ones of proxy clients like it, but the line it counts more of; the
// further devices' line only the one before it. The failed command of a
// user, of the API's key or of a schedule neither settles any nor is
// settled by one; an acknowledged command settles them all but the
// further devices' line (AP AlertsStored, D15-B).
func TestCountedCommandsSettleTheOlder(t *testing.T) {
	t.Parallel()
	line := func(id int64, device string, summary map[string]any) event {
		ev := event{ID: id, Kind: "command", Source: "queue", Level: "warn", Device: device, Summary: map[string]any{"state": "failed", "key": ""}}
		maps.Copy(ev.Summary, summary)
		return ev
	}
	counted := func(more map[string]any) map[string]any {
		out := map[string]any{"asked": setByProxy}
		maps.Copy(out, more)
		return out
	}
	acknowledged := line(100, "", map[string]any{"state": "acknowledged"})
	acknowledged.Level = "info"
	ofRoom := line(100, "", map[string]any{"state": "acknowledged", "room": 2})
	ofRoom.Level = "info"
	movedDevice := line(100, "0a0101", map[string]any{"state": "acknowledged", "room": 2})
	movedDevice.Level = "info"
	room := func(n int) map[string]any { return counted(map[string]any{"room": n}) }
	for _, c := range []struct {
		name  string
		lines []event
		want  []int64
	}{
		{"the next line", []event{line(1, "", counted(nil)), line(2, "", counted(map[string]any{"more": 4, "like": 1})), line(3, "", counted(nil))}, []int64{3}},
		{"a count leaves its line", []event{line(1, "", counted(nil)), line(2, "", counted(nil)), line(3, "", counted(map[string]any{"more": 4, "like": 2}))}, []int64{2, 3}},
		{"another device", []event{line(1, "0a0101", counted(nil)), line(2, "0a0102", counted(nil)), line(3, "", counted(nil))}, []int64{1, 2, 3}},
		{"another key", []event{line(1, "", counted(map[string]any{"key": "temp"})), line(2, "", counted(nil))}, []int64{1, 2}},
		{"the further devices' lines", []event{line(1, "", counted(nil)), line(2, "", counted(map[string]any{"more": 1, "rest": true, "like": 1})),
			line(3, "", counted(map[string]any{"more": 2, "rest": true, "like": 1})), line(4, "", counted(nil))}, []int64{3, 4}},
		{"a user's, the key's or a schedule's", []event{line(1, "", nil), line(2, "", counted(nil)), line(3, "", nil), line(4, "", counted(nil))}, []int64{1, 3, 4}},
		{"acknowledged", []event{line(1, "", nil), line(2, "", counted(nil)), line(3, "", counted(map[string]any{"more": 1, "like": 2})),
			line(4, "", counted(map[string]any{"more": 1, "rest": true})), acknowledged}, []int64{4}},
		{"another room's next line", []event{line(1, "", room(1)), line(2, "", room(2)), line(3, "", room(1))}, []int64{2, 3}},
		{"a room's acknowledged", []event{line(1, "", room(1)), line(2, "", room(2)), line(3, "", counted(nil)), ofRoom}, []int64{1, 3}},
		{"a device's in another room", []event{line(1, "0a0101", map[string]any{"room": 1}), movedDevice}, nil},
	} {
		st := storekit.Open(t, "")
		if err := st.SetSettler(t.Context(), alertSettler()); err != nil {
			t.Fatal(err)
		}
		for _, ev := range c.lines {
			insertLine(t, st, 0, ev)
		}
		var got []int64
		for _, row := range storekit.Events(t, st, store.EventQuery{Server: true, Kind: "command", Open: true, Forward: true}) {
			got = append(got, row.ID)
		}
		slices.Sort(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: open %v, want %v", c.name, got, c.want)
		}
	}
}

// A failed command is counted by its room too: one room's failures are no
// line of another's, a passed-on room command having no device; a device's
// acknowledged command ends its counting in the rooms it was in.
func TestCommandCounterCountsByRoom(t *testing.T) {
	t.Parallel()
	c := newCountedCommands()
	failed := func(device string, room uint8) {
		ev := event{Kind: "command", Source: "queue", Level: "warn", Device: device, room: room,
			Summary: map[string]any{"state": "failed", "key": ""}}
		markProxyCommand(&ev, "")
		c.add(ev)
	}
	rooms := func() (out []string) {
		for _, ev := range c.lines {
			more, _ := ev.Summary["more"].(int)
			out = append(out, fmt.Sprintf("%s/%d+%d", ev.Device, ev.room, more))
		}
		return out
	}
	failed("", 1)
	for range 3 {
		failed("", 2)
	}
	failed("0a0101", 1)
	failed("0a0101", 2) // moved within the window
	failed("0a0101", 1)
	if got, want := rooms(), []string{"/1+0", "/2+0", "0a0101/1+0", "0a0101/2+0"}; !slices.Equal(got, want) {
		t.Fatalf("at once %q, want %q", got, want)
	}
	c.ended(event{Kind: "command", Source: "queue", Level: "info", Device: "0a0101", room: 2,
		Summary: map[string]any{"state": "acknowledged", "key": ""}})
	failed("0a0101", 1)
	if got, want := rooms()[4:], []string{"0a0101/1+1", "0a0101/1+0"}; !slices.Equal(got, want) {
		t.Fatalf("after the device's command %q, want %q", got, want)
	}
	c.close()
	if got, want := rooms()[6:], []string{"/2+2"}; !slices.Equal(got, want) {
		t.Fatalf("at the close %q, want %q", got, want)
	}
}

// A passed-on command of a device is counted by the room its line is
// logged with: failed in one room, moved and failed in the next, the
// guest of the next has its line and its alert, and an acknowledged
// command ends the counting wherever the device is.
func TestScopedReadersOfADeviceMovedWithinACount(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	tokens := map[string]string{}
	for _, apartment := range []string{"casa", "other"} {
		u, token := v.guest(t, "of-"+apartment, "guest", 0)
		v.stayNow(t, v.st.Now(), apartment, u.Name)
		tokens[apartment] = token
	}
	rf := v.roomDevice(t, v.rt, 2).RFAddress
	target, err := cube.ParseRFAddress(rf)
	if err != nil {
		t.Fatal(err)
	}
	o := v.s.newObserver(v.rt).(*stepObserver)
	step := func(state, level string) {
		o.stepEvent(engine.Command{Target: target, Asked: &askedBy{by: setByProxy}}, 0, 0, state, level, map[string]any{})
	}
	open := func(apartment string) int {
		code, text := callAPI(t, v.ts, "GET", "/api/v1/log/alerts", tokens[apartment], "")
		if code != 200 {
			t.Fatalf("%s: %d %s", apartment, code, text)
		}
		return strings.Count(compact(t, text), `"kind":"command"`)
	}
	step(store.StateFailed, "warn")
	testkit.Eventually(t, "the alert where it is", func() bool { return open("other") == 1 })
	if code, text := callAPI(t, v.ts, "PUT", confirmBase+"/devices/"+rf, "secret", `{"room_id":1,"copy":false}`); code != 200 {
		t.Fatalf("move: %d %s", code, text)
	}
	testkit.Eventually(t, "the move", func() bool {
		d, ok := v.rt.deviceOf(rf)
		return ok && d.RoomID == v.rt.roomRow(1) && v.rt.deviceRoom(rf) == 1
	})
	step(store.StateFailed, "warn")
	testkit.Eventually(t, "the alert where it went", func() bool { return open("casa") == 1 })
	step(store.StateFailed, "warn") // counted
	step("acknowledged", "info")
	testkit.Eventually(t, "both settled", func() bool { return open("casa") == 0 && open("other") == 0 })
	step(store.StateFailed, "warn")
	testkit.Eventually(t, "the next one written at once", func() bool { return open("casa") == 1 })
}
