// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package core

// The maintenance mode as the app's App settings switch it (AP
// IncidentTools v1.2, Block 12): with the store alone, while the server
// runs and while it does not.

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// switched is the answer of a call on the mode.
func switched(t *testing.T, js string, err error) maintenanceState {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	var m maintenanceState
	if err := json.Unmarshal([]byte(js), &m); err != nil {
		t.Fatalf("answer %q: %v", js, err)
	}
	return m
}

// modeRows counts the audit rows of the mode's switches in dir's store, by
// action, each made with the store alone (the remote "cli").
func modeRows(t *testing.T, dir string) (on, off int) {
	t.Helper()
	st := storekit.Open(t, dir)
	defer st.Close()
	rows, err := st.AuditList(context.Background(), time.Time{}, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Action != "maintenance.on" && r.Action != "maintenance.off" {
			continue
		}
		if r.Remote != store.RemoteCLI || r.Result != store.ResultOK || r.Target != "server" {
			t.Errorf("audit row %+v", r)
		}
		if r.Action == "maintenance.on" {
			on++
		} else {
			off++
		}
	}
	return on, off
}

// With no server running: a directory without a store has the mode off and
// gets none for asking; on makes no key and keeps no proxy, a second on
// changes nothing, and off ends it once; each change has its audit row.
func TestMaintenanceWithTheStoreAlone(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	empty := dataDir(t, h)
	for _, ask := range []func() (string, error){
		func() (string, error) { return h.maintenance(empty) },
		func() (string, error) { return h.setMaintenance(empty, false) },
	} {
		if js, err := ask(); err != nil || js != `{"on":false}` {
			t.Fatalf("without a store: %q %v", js, err)
		}
	}
	if _, err := os.Stat(store.Path(empty)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a store was made: %v", err)
	}
	// on makes no store either: there is no server to shut
	if js, err := h.setMaintenance(empty, true); err != nil || js != `{"on":false}` {
		t.Fatalf("on without a store: %q %v", js, err)
	}
	if _, err := os.Stat(store.Path(empty)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a store was made: %v", err)
	}

	dir := ownedDir(t, h)
	js, err := h.setMaintenance(dir, true)
	first := switched(t, js, err)
	since, perr := time.Parse(time.RFC3339, first.Since)
	if !first.On || perr != nil {
		t.Fatalf("on: %+v %v", first, perr)
	}
	st := storekit.Open(t, dir)
	m, err := st.Maintenance(context.Background())
	st.Close()
	if err != nil || !m.On || m.KeyHash != "" || m.User != "" || m.KeepProxies || m.By != maintenanceByApp || !m.Since.Equal(since) {
		t.Fatalf("the mode kept: %+v %v", m, err)
	}
	// with no server the switch writes the log's warning, one open alert
	if warns, open := modeLines(t, dir); warns != 1 || open != 1 {
		t.Errorf("after on: %d warnings, %d open, want one of each", warns, open)
	}
	js, err = h.setMaintenance(dir, true)
	if again := switched(t, js, err); again != first {
		t.Errorf("on twice: %+v, then %+v", first, again)
	}
	js, err = h.maintenance(dir)
	if read := switched(t, js, err); read != first {
		t.Errorf("Maintenance: %+v, want %+v", read, first)
	}
	for range 2 {
		js, err = h.setMaintenance(dir, false)
		if off := switched(t, js, err); off != (maintenanceState{}) {
			t.Errorf("off: %+v", off)
		}
	}
	if on, off := modeRows(t, dir); on != 1 || off != 1 {
		t.Errorf("audit rows: %d on, %d off, want one of each", on, off)
	}
	if warns, open := modeLines(t, dir); warns != 1 || open != 0 {
		t.Errorf("after off: %d warnings, %d open, want one and none", warns, open)
	}
}

// modeLines counts the warnings of the mode in dir's log, and those of
// them that are open alerts.
func modeLines(t *testing.T, dir string) (warns, open int) {
	t.Helper()
	st := storekit.Open(t, dir)
	defer st.Close()
	q := store.EventQuery{Kind: "maintenance", Server: true, Audit: true}
	for _, e := range storekit.Events(t, st, q) {
		if e.Level == store.LevelWarn {
			warns++
		}
	}
	q.Open = true
	for _, e := range storekit.Events(t, st, q) {
		if e.Level == store.LevelWarn {
			open++
		}
	}
	return warns, open
}

// proxyGreets reports whether a proxy at addr accepts a client and greets
// it with its H: line.
func proxyGreets(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(testkit.Scale(5 * time.Second)))
	b := make([]byte, 2)
	_, err = conn.Read(b)
	return err == nil && string(b) == "H:"
}

// While the server runs: the switch shuts its API at the next request and
// has it close the proxy the options asked for, /healthz saying that no
// key ends the mode; off takes the session of before again, opens the
// proxy and settles the log's alert.
func TestMaintenanceWhileTheServerRuns(t *testing.T) {
	testkit.Swapping(t)
	t.Setenv("MASSIMO_CUBE_KEQ0000100_ADDRESS", cubewatch.Address(t))
	h := testHost(t)
	logger, records := testkit.LogWatch(slog.LevelDebug)
	h.logger = logger
	dir := ownedDir(t, h)
	// a mode switched on before the start: the switch's line, and then the
	// start's, which is the alert alone
	js, err := h.setMaintenance(dir, true)
	switched(t, js, err)
	proxy := testkit.FreeAddr(t)
	options := `{"refresh_interval":"0","discover_interval":"0","proxy":["` + proxy + `"]}`
	if err := h.start(dir, "127.0.0.1:0", options); err != nil {
		t.Fatal(err)
	}
	base := "https://" + statusOf(t, h.statusJSON()).Address
	key := ownerKey(t, dir)
	me := func() (int, string) {
		t.Helper()
		resp, body := testkit.Request(t, base, http.MethodGet, "/api/v1/me", key, "", anyCert)
		return resp.StatusCode, body
	}
	health := func() map[string]any {
		t.Helper()
		_, body := testkit.Request(t, base, http.MethodGet, "/healthz", "", "", anyCert)
		var h map[string]any
		if err := json.Unmarshal([]byte(body), &h); err != nil {
			t.Fatalf("healthz %q: %v", body, err)
		}
		return h
	}
	shut := func(when string) {
		t.Helper()
		if status, body := me(); status != http.StatusServiceUnavailable || !strings.Contains(body, `"maintenance"`) {
			t.Errorf("%s: %d %s", when, status, body)
		}
		if h := health(); h["maintenance"] != true || h["maintenance_key"] != false {
			t.Errorf("%s: healthz %v", when, h)
		}
	}
	open := func(when string) {
		t.Helper()
		if status, body := me(); status != http.StatusOK {
			t.Errorf("%s: %d %s", when, status, body)
		}
		h := health()
		if _, there := h["maintenance"]; there || h["maintenance_key"] != nil {
			t.Errorf("%s: healthz %v", when, h)
		}
	}
	// lines counts the log's lines of the mode at level, as the store holds
	// them
	lines := func(level int) int {
		t.Helper()
		st := storekit.Open(t, dir)
		defer st.Close()
		n := 0
		for _, e := range storekit.Events(t, st, store.EventQuery{Kind: "maintenance", Server: true, Audit: true}) {
			if e.Level == level {
				n++
			}
		}
		return n
	}
	// alerted reports whether the mode's line is an open alert
	alerted := func() bool {
		t.Helper()
		resp, body := testkit.Request(t, base, http.MethodGet, "/api/v1/log/alerts", key, "", anyCert)
		var v struct {
			Alerts []struct {
				Kind string `json:"kind"`
			} `json:"alerts"`
		}
		if err := json.Unmarshal([]byte(body), &v); err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("alerts: %d %s: %v", resp.StatusCode, body, err)
		}
		for _, a := range v.Alerts {
			if a.Kind == "maintenance" {
				return true
			}
		}
		return false
	}

	shut("started in the mode")
	// the server writes its start's lines once it runs, the mode's among them
	oneAlert := func(what string, warns int) {
		t.Helper()
		testkit.Eventually(t, what, func() bool {
			w, open := modeLines(t, dir)
			return w == warns && open == 1
		})
	}
	oneAlert("the start's line of the mode, the one open alert", 2)
	if proxyGreets(proxy) {
		t.Error("a proxy of a server started in the mode")
	}
	js, err = h.setMaintenance(dir, false)
	switched(t, js, err)
	open("off")
	testkit.Eventually(t, "the proxy", func() bool { return proxyGreets(proxy) })
	testkit.Eventually(t, "the line of off", func() bool { return lines(store.LevelInfo) == 1 })
	testkit.Eventually(t, "the mode's alert settled", func() bool { return !alerted() })

	mark := records.Mark()
	js, err = h.setMaintenance(dir, true)
	switched(t, js, err)
	shut("switched on")
	oneAlert("the line of on while the server runs", 3)
	records.Await(t, mark, "the proxy closed", testkit.Msg("cube proxy stopped: maintenance mode"))
	if proxyGreets(proxy) {
		t.Error("the proxy answers in the mode")
	}
	js, err = h.setMaintenance(dir, false)
	switched(t, js, err)
	open("off again, with the session of before")
	testkit.Eventually(t, "the alert of the switch settled", func() bool { return !alerted() })
	testkit.Eventually(t, "the proxy back", func() bool { return proxyGreets(proxy) })

	// off while no server runs settles the alert of the start before
	restart := func() {
		t.Helper()
		if err := h.start(dir, "127.0.0.1:0", quiet); err != nil {
			t.Fatal(err)
		}
		base = "https://" + statusOf(t, h.statusJSON()).Address
	}
	stop := func() {
		t.Helper()
		if err := h.stop(); err != nil {
			t.Fatal(err)
		}
	}
	js, err = h.setMaintenance(dir, true)
	switched(t, js, err)
	stop()
	restart()
	oneAlert("the second start's line", 5)
	stop()
	js, err = h.setMaintenance(dir, false)
	switched(t, js, err)
	restart()
	open("started after an off with no server")
	if alerted() {
		t.Error("the alert of the start stays open")
	}
	stop()
	if on, off := modeRows(t, dir); on != 3 || off != 3 {
		t.Errorf("audit rows: %d on, %d off, want three of each", on, off)
	}
}
