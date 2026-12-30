// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// Against the server itself: a change the server still has on its way,
// which the Cube does not show, is planned by the command as the page
// plans it, and restored through the server.
func TestRestoreAgainstTheServerWithAChangeOnItsWay(t *testing.T) {
	t.Parallel()
	// The serial the fake Cube of the rooms fixture greets with: the server
	// sends a run's writes to no other.
	const sn = "KEQ0000100"
	greeting, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	fc, addr := cubewatch.Start(t, func(fc *fakecube.Server) { fc.Greeting, fc.Apply = greeting, true })
	dir := t.TempDir()
	st := storekit.Open(t, dir)
	srv := server.New(server.Options{Cubes: []server.CubeConfig{{Serial: sn, Addr: addr}}, Store: st,
		Logger: slog.New(slog.DiscardHandler), Queue: engine.Options{Gap: time.Millisecond}})
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { defer close(ended); srv.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-ended })
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	api := "/api/v1/cubes/" + sn
	testkit.Eventually(t, "the Cube connected", func() bool {
		_, body := testkit.Request(t, ts.URL, "GET", api, "", "", testkit.WithoutToken())
		return strings.Contains(body, `"connected": true`)
	})

	// The backup holds what the Cube shows now.
	res, data := testkit.Request(t, ts.URL, "GET", api+"/backup", "", "", testkit.WithoutToken())
	f, err := backup.Unmarshal([]byte(data), false)
	if res.StatusCode != 200 || err != nil {
		t.Fatalf("backup: %d %v", res.StatusCode, err)
	}
	file := filepath.Join(t.TempDir(), "backup.json")
	if err := os.WriteFile(file, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	// A setting changed on the server, which the Cube does not show yet.
	release := fc.HoldApply()
	t.Cleanup(release)
	if res, body := testkit.Request(t, ts.URL, "PUT", api+"/devices/0a0202/config", "", `{"eco_temp":17.5}`, testkit.WithoutToken()); res.StatusCode != 200 {
		t.Fatalf("change: %d %s", res.StatusCode, body)
	}
	res, body := testkit.Request(t, ts.URL, "POST", api+"/restore/plan", "", data, testkit.WithoutToken())
	var page apiRestorePlan
	if err := json.Unmarshal([]byte(body), &page); res.StatusCode != 200 || err != nil || len(page.Steps) != 1 {
		t.Fatalf("the page's plan of %d devices: %d %v %s", len(f.Devices), res.StatusCode, err, body)
	}

	run := func(a cubeRestoreArgs) (string, error) {
		var out bytes.Buffer
		c := &cubeRestoreCLI{dir: dir, listen: strings.TrimPrefix(ts.URL, "http://"), out: &out, errOut: &out,
			poll: 10 * time.Millisecond, interrupt: context.WithCancel}
		ctx, cancel := context.WithTimeout(t.Context(), testkit.Scale(30*time.Second))
		defer cancel()
		c.interrupt = func(context.Context) (context.Context, context.CancelFunc) { return context.WithCancel(ctx) }
		err := c.run(ctx, a)
		return out.String(), err
	}
	out, err := run(cubeRestoreArgs{from: file, dry: true})
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	contains(t, out, " 1. "+page.Steps[0].What+"\n", "1 steps, ")
	release()
	out, err = run(cubeRestoreArgs{from: file, yes: true})
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	contains(t, out, " 1. "+page.Steps[0].What+": ", "done: 1 steps sent")
}
