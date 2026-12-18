// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/install"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// Who reboots: the Windows service itself; systemd's and launchd's
// services through their helper, which is there once its mark is;
// nobody for Homebrew's service, a terminal, or Linux without systemd,
// each cause its sentinel, which the API refuses with a code of its own.
func TestRebootBy(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	unit := processInfo{goos: "linux", getenv: envOf(map[string]string{"INVOCATION_ID": "0123abcd", "SYSTEMD_EXEC_PID": "4242"}), pid: 4242, ppid: 1}
	daemon := processInfo{goos: "darwin", getenv: envOf(map[string]string{"XPC_SERVICE_NAME": install.Label}), pid: 4242, ppid: 1}
	user, none := server.ErrRebootUserService, server.ErrRebootNoService
	for _, c := range []struct {
		name    string
		p       processInfo
		by      string
		blocked error
		helper  bool
	}{
		{"windows service", processInfo{goos: "windows", getenv: envOf(nil), service: true}, byWindows, nil, false},
		{"systemd", unit, bySystemd, nil, true},
		{"launchd", daemon, byLaunchd, nil, true},
		{"homebrew", processInfo{goos: "darwin", getenv: envOf(map[string]string{"XPC_SERVICE_NAME": homebrewLabel}), pid: 4242, ppid: 1}, "", user, false},
		{"homebrew alpha", processInfo{goos: "darwin", getenv: envOf(map[string]string{"XPC_SERVICE_NAME": homebrewLabel + "-alpha"}), pid: 4242, ppid: 1}, "", user, false},
		{"terminal", processInfo{goos: "linux", getenv: envOf(nil), pid: 4242, ppid: 4000}, "", none, false},
		{"windows terminal", processInfo{goos: "windows", getenv: envOf(nil), pid: 4242, ppid: 4000}, "", none, false},
		{"a user's systemd shell", processInfo{goos: "linux", getenv: envOf(map[string]string{"INVOCATION_ID": "0123abcd", "SYSTEMD_EXEC_PID": "17"}), pid: 4242, ppid: 4000}, "", none, false},
	} {
		by, blocked, helper := rebootBy(c.p, root)
		if by != c.by || (blocked == nil) != (c.blocked == nil) || (c.blocked != nil && !errors.Is(blocked, c.blocked)) || (helper != nil) != c.helper {
			t.Errorf("%s: %q %v helper %v; want %q %v helper %v", c.name, by, blocked, helper != nil, c.by, c.blocked, c.helper)
		}
	}
	_, _, linux := rebootBy(unit, root)
	_, _, mac := rebootBy(daemon, root)
	if linux() != noRebootHelper || mac() != noRebootHelper {
		t.Fatalf("no marks: %q %q", linux(), mac())
	}
	for _, p := range []string{install.RebootPathWant, install.PlistPath(install.RebootLabel)} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if linux() != "" || mac() != "" {
		t.Fatalf("with the marks: %q %q", linux(), mac())
	}
}

// The request is in place once written, and its writer returns once the
// helper took it; one the helper did not take is removed after the wait,
// and a directory that is missing is an error at once.
func TestRebootRequester(t *testing.T) {
	testkit.Swapping(t)
	take, poll := rebootTake, rebootPoll
	t.Cleanup(func() { rebootTake, rebootPoll = take, poll })
	// The window in which the goroutine below must take the file takes the
	// scale; the one nothing takes the file in is waited out, and its text
	// names its length, so it stays 300ms.
	rebootTake, rebootPoll = testkit.Scale(300*time.Millisecond), 10*time.Millisecond
	path := filepath.Join(t.TempDir(), "reboot-request")
	taken := make(chan string, 1)
	go func() {
		// A goroutine cannot t.Fatal: it says what it took, "" where it
		// took nothing, and the test fails on that.
		var b []byte
		if testkit.Within(5*time.Second, func() bool {
			var err error
			b, err = os.ReadFile(path)
			return err == nil
		}, testkit.Every(5*time.Millisecond)) {
			os.Remove(path)
			taken <- string(b)
			return
		}
		taken <- ""
	}()
	if err := rebootRequester(path)(); err != nil {
		t.Fatalf("taken: %v", err)
	}
	if line := <-taken; !strings.HasPrefix(line, "massimo: reboot requested at ") {
		t.Fatalf("the request: %q", line)
	}
	rebootTake = 300 * time.Millisecond
	err := rebootRequester(path)()
	if err == nil || !strings.Contains(err.Error(), "did not take the request within 300ms") {
		t.Fatalf("not taken: %v", err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("the request is left: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 0 {
		t.Fatalf("left in the directory: %v", entries)
	}
	if err := rebootRequester(filepath.Join(t.TempDir(), "missing", "reboot-request"))(); err == nil || !strings.Contains(err.Error(), "writing the reboot request") {
		t.Fatalf("a missing directory: %v", err)
	}
	log, w := testkit.LogWatch(nil)
	os.WriteFile(path, []byte("x"), 0o600)
	removeStaleReboot(path, log)
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("the stale request is left: %v", err)
	}
	w.Has(t, 0, "the stale request's removal", testkit.Msg("a reboot request left from before removed"))
}

// Windows reboots at once through shutdown.exe of its system directory,
// with a planned reason and without forcing programs to close; its
// failure names the command and what it printed.
func TestWindowsRebooter(t *testing.T) {
	testkit.Swapping(t)
	name, args := windowsShutdown(`D:\Win`)
	if name != `D:\Win\System32\shutdown.exe` || strings.Join(args, " ") != "/r /t 0 /d p:4:1 /c Massimo: reboot requested from the web UI" {
		t.Fatalf("%s %q", name, args)
	}
	if name, _ := windowsShutdown(""); name != `C:\Windows\System32\shutdown.exe` {
		t.Fatalf("without SystemRoot: %s", name)
	}
	run := runCommand
	t.Cleanup(func() { runCommand = run })
	var got []string
	runCommand = func(name string, args ...string) ([]byte, error) {
		got = append([]string{name}, args...)
		return []byte("Access is denied.(5)\r\n"), os.ErrPermission
	}
	t.Setenv("SystemRoot", `C:\Windows`)
	err := windowsRebooter()()
	if len(got) == 0 || got[0] != `C:\Windows\System32\shutdown.exe` || err == nil || !strings.Contains(err.Error(), "Access is denied.(5)") {
		t.Fatalf("%q: %v", got, err)
	}
}

// The settings file's MASSIMO_REBOOT applies at once, both ways, and is
// never listed as waiting for the next start; with -allow-reboot given,
// the file's value does not count.
func TestReloadAppliesTheRebootSwitch(t *testing.T) {
	unsetForTest(t, rebootVar)
	p := filepath.Join(t.TempDir(), "env")
	os.WriteFile(p, nil, 0o600)
	t.Cleanup(func() { os.WriteFile(p, nil, 0o600); env.ReloadFile(p) })
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	st := storekit.Open(t, "")
	opts := server.RebootOptions{By: bySystemd, Reboot: func() error { t.Error("rebooted"); return nil }}
	srv := server.New(server.Options{Store: st, Logger: quiet, Reboot: opts})
	available := func(srv *server.Server) bool {
		t.Helper()
		req := httptest.NewRequest("GET", "/api/v1/reboot", nil)
		req.Host = "127.0.0.1:8099" // an open server answers its own names only
		req.RemoteAddr = "127.0.0.1:5000"
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("GET /api/v1/reboot: %d %s", rec.Code, rec.Body.String())
		}
		var v struct {
			Available bool `json:"available"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v.Available
	}
	r := newSettingsReloader(p, quiet, srv, settings(), nil, nil)
	if available(srv) {
		t.Fatal("available before the switch")
	}
	for _, c := range []struct {
		line string
		want bool
	}{{rebootVar + "=on\n", true}, {rebootVar + "=maybe\n", false}, {rebootVar + "=yes\n", true}, {"", false}} {
		os.WriteFile(p, []byte(c.line), 0o600)
		r.reload(t.Context(), "test")
		if available(srv) != c.want || len(r.pending()) != 0 {
			t.Fatalf("%q: available %v, pending %v", c.line, !c.want, r.pending())
		}
	}
	opts.Allowed = true
	srv2 := server.New(server.Options{Store: st, Logger: quiet, Reboot: opts})
	r2 := newSettingsReloader(p, quiet, srv2, settings(), fixedSettings(map[string]string{"allow-reboot": "on"}), nil)
	os.WriteFile(p, []byte(rebootVar+"=off\n"), 0o600)
	r2.reload(t.Context(), "test")
	if !available(srv2) || len(r2.pending()) != 0 {
		t.Fatalf("with -allow-reboot: available %v, pending %v", available(srv2), r2.pending())
	}
}
