// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/testkit"
)

// clearCubeEnv unsets every MASSIMO_CUBE_* variable for the test, and
// points the settings file and the data directory away from the
// checkout's.
func clearCubeEnv(t *testing.T) {
	t.Helper()
	testkit.Swapping(t)
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, env.Prefix) {
			t.Setenv(k, "")
			os.Unsetenv(k)
		}
	}
	t.Setenv(env.FileVar, os.DevNull)
	t.Setenv(env.DataVar, t.TempDir())
	selectedSN, snExplicit = "", false
}

func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// A listen address the update helper cannot ask /healthz at, port 0, a
// service name or none, blocks updates from the API with the reason,
// naming the setting, and the start goes on: serveUpdateHelper returns
// no error (AP StartConfiguration, D21-A). The cause is a
// *server.HealthURLError with the address, ErrUpdateNoHealthURL by
// errors.Is, its text HealthURL's (AP BlockedCauses, D4-A). A readable
// one prepares the helper as before, which only Windows starts.
func TestServeUpdateHelperListen(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	req, status := filepath.Join(dir, "update-request"), filepath.Join(dir, "update-status.json")
	for _, c := range []struct{ listen, reason string }{
		{"127.0.0.1:0", "bad port"}, {":0", "bad port"}, {"127.0.0.1:http", "bad port"}, {"[::1]:http", "bad port"},
		{"localhost", "address localhost: missing port in address (want host:port or :port)"},
	} {
		log, logs := testkit.LogWatch(nil)
		start, blocked, err := serveUpdateHelper(log, c.listen, false, req, status)
		if err != nil {
			t.Errorf("%s: the start stops with %v", c.listen, err)
			continue
		}
		want := fmt.Sprintf("-listen or MASSIMO_LISTEN: the update helper cannot ask %q for /healthz: %s", c.listen, c.reason)
		var h *server.HealthURLError
		if start != nil || blocked == nil || blocked.Error() != want || !errors.Is(blocked, server.ErrUpdateNoHealthURL) || !errors.As(blocked, &h) || h.Listen != c.listen {
			t.Errorf("%s: start %v, blocked %v (%T); want no start, a *server.HealthURLError of the address, %q", c.listen, start != nil, blocked, blocked, want)
		}
		logs.Has(t, 0, c.listen+": the reason in the log", testkit.MsgAt(slog.LevelWarn, "updates cannot be started from the API", "reason", want))
	}
	start, blocked, err := serveUpdateHelper(quietLog(), "127.0.0.1:8099", true, req, status)
	switch {
	case err != nil:
		t.Fatalf("a readable address: %v", err)
	case runtime.GOOS == "windows" && (start == nil || blocked != nil):
		t.Fatalf("a readable address: start %v, blocked %v", start != nil, blocked)
	case runtime.GOOS != "windows" && (start != nil || blocked != nil):
		t.Fatalf("a readable address outside Windows: start %v, blocked %v; the operating system starts the helper", start != nil, blocked)
	}
}

// dataDir follows -data, then MASSIMO_DATA, then the current directory.
func TestDataDir(t *testing.T) {
	t.Setenv(env.DataVar, "")
	os.Unsetenv(env.DataVar)
	if d := dataDir(); d != "." {
		t.Fatalf("default %q", d)
	}
	t.Setenv(env.DataVar, "/srv/massimo")
	if d := dataDir(); d != "/srv/massimo" {
		t.Fatalf("MASSIMO_DATA %q", d)
	}
	if _, err := globalOptions([]string{"-data", "/var/lib/massimo", "serve"}); err != nil || dataDir() != "/var/lib/massimo" {
		t.Fatalf("-data %q %v", dataDir(), err)
	}
}

// The hidden -app-contract-min takes a whole number above 0 and leaves
// every other text to the constant, and the usage does not list it (AP
// AppPages v1.4, Block 22).
func TestAppContractMinFlag(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]int{"": 0, "12": 12, " 7 ": 7, "0": 0, "-3": 0, "x": 0, "1.5": 0} {
		if got := appContractMinOf(in); got != want {
			t.Errorf("appContractMinOf(%q) = %d, want %d", in, got, want)
		}
	}
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	var b strings.Builder
	fs.SetOutput(&b)
	fs.String("shown", "", "listed")
	fs.String("app-contract-min", "", "")
	fs.String("also", "", "listed too")
	printDefaultsBut(fs, "app-contract-min")
	if out := b.String(); strings.Contains(out, "app-contract-min") || !strings.Contains(out, "-shown") || !strings.Contains(out, "-also") {
		t.Errorf("usage:\n%s", out)
	}
}
