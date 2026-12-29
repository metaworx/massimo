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

	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// kitAfter is the counter's afterFunc by the kit's clock.
func kitAfter(clock *testkit.Clock) afterFunc {
	return func(d time.Duration, f func()) func() {
		t := clock.AfterFunc(d, f)
		return func() { t.Stop() }
	}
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
	counts := func() (n int) {
		rg.rt.proxyLines.mu.Lock()
		defer rg.rt.proxyLines.mu.Unlock()
		for _, w := range rg.rt.proxyLines.windows {
			for _, tally := range w.tallies() {
				n += tally.n
			}
		}
		return n
	}
	testkit.Eventually(t, "the clients' 38 counted lines", func() bool { return counts() == 38 })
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
