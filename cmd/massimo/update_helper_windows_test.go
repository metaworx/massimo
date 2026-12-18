// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"go.metaworx.ch/massimo/internal/install"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/update"
)

func TestHelperEnv(t *testing.T) {
	t.Parallel()
	got := helperEnv([]string{"Path=C:\\Windows", "MASSIMO_API_TOKEN=x", "massimo_cube_KEQ0000000_KEY=y", "MASSIMO_GITHUB_TOKEN=t", "MASSIMO_UPDATE_API=http://127.0.0.1:1", "MASSIMO_ENV_FILE=C:\\ProgramData\\Massimo\\env", "SystemRoot=C:\\Windows"})
	want := []string{"Path=C:\\Windows", "MASSIMO_GITHUB_TOKEN=t", "MASSIMO_UPDATE_API=http://127.0.0.1:1", "SystemRoot=C:\\Windows", "MASSIMO_ENV_FILE=" + noEnvFile}
	if !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
}

// A job's limits decide a helper's creation flags, and whether the job
// would end it with the server: only a job that kills its processes on
// its close and lets none break away does.
func TestJobDecision(t *testing.T) {
	t.Parallel()
	if f, killed := jobDecision(0); f != 0 || killed {
		t.Fatal("a plain job")
	}
	if f, killed := jobDecision(windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | windows.JOB_OBJECT_LIMIT_BREAKAWAY_OK); f != windows.CREATE_BREAKAWAY_FROM_JOB || killed {
		t.Fatal("breakaway allowed")
	}
	if f, killed := jobDecision(windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | windows.JOB_OBJECT_LIMIT_SILENT_BREAKAWAY_OK); f != 0 || killed {
		t.Fatal("silent breakaway")
	}
	if f, killed := jobDecision(windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE); f != 0 || !killed {
		t.Fatal("killed with the job, not blocked")
	}
	// Whatever this test runs in, the check itself must work.
	if _, _, err := jobFlags(); err != nil {
		t.Fatal(err)
	}
}

// The starter runs a process and refuses a second start until it exits.
// The process lives until the test lets it go, not for a time of its
// own, so that the second start comes while it surely runs (AP
// SteadyTests, Block 27): a cmd.exe, which the starter gives no stdin,
// that looks for the file let-go in its directory about once a second,
// and ends after a minute or so where none comes.
func TestHelperStarterGuard(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := &helperStarter{
		log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		exe:     filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe"),
		args:    []string{"/c", "for /l %i in (1,1,60) do (if exist let-go (exit) else (ping -n 2 127.0.0.1 >NUL))"},
		dir:     dir,
		logPath: filepath.Join(dir, "update.log"),
		flags:   windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP,
	}
	letGo := func() error { return os.WriteFile(filepath.Join(dir, "let-go"), nil, 0o600) }
	exited := func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return !h.running
	}
	if err := h.start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { // before t.TempDir removes the directory it runs in
		letGo()
		testkit.Within(10*time.Second, exited)
	})
	if err := h.start(); err != update.ErrHelperRunning {
		t.Fatalf("second start: %v", err)
	}
	if err := letGo(); err != nil {
		t.Fatal(err)
	}
	// Once it has exited (and let go of update.log), the guard is released.
	testkit.Eventually(t, "the helper's exit", exited, testkit.For(10*time.Second), testkit.Every(100*time.Millisecond))
}

// With -update-request, a listen address the update helper cannot ask
// /healthz at no longer stops the start (AP StartConfiguration,
// D21-A): serve listens on port 0, and the update API says why updates
// cannot be started, naming the setting, in GET's blocked and POST's
// 403, by the code update_no_health_url with the address and the reason,
// install's bad port, listen_port_bad (AP BlockedCauses, D4-A; AP
// ErrorCauses, D5-A). serve runs in the test's process, stopped as
// the manager's stop does, with a data directory and a %ProgramData% of
// its own; nothing asks GitHub.
func TestUpdateHelperListenKeepsTheStart(t *testing.T) {
	testkit.Swapping(t)
	clearCubeEnv(t)
	tempServiceLog(t)
	t.Setenv(update.APIVar, "http://127.0.0.1:1") // never GitHub
	defer func(old *serviceRun) { theService = old }(theService)
	theService = newServiceRun()

	dir := t.TempDir()
	logPath := filepath.Join(dir, "serve.log")
	t.Cleanup(func() {
		if b, err := os.ReadFile(logPath); t.Failed() && err == nil {
			t.Logf("serve's log:\n%s", b)
		}
	})
	served := make(chan error, 1)
	go func() {
		served <- runServe([]string{"-listen", "127.0.0.1:0", "-discover-interval", "0", "-discover-listen", "127.0.0.1:0", "-proxy", "off", "-token", "test-token",
			"-log", logPath, "-log-process-format", "none", "-update-request", filepath.Join(dir, "update-request"), "-update-status", filepath.Join(dir, "update-status.json")})
	}()
	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		close(theService.stop) // what the manager's stop does
		select {
		case err := <-served:
			if err != nil {
				t.Errorf("serve ended on the stop with %v", err)
			}
		// Built by hand, not through Scale: stopWait is the product's own wait
		// for serve, the one the manager is told, and the test waits out the
		// same time.
		case <-time.After(stopWait):
			t.Errorf("serve did not end within %s", stopWait)
		}
	}
	defer stop()

	// The address is the log's: "api listening" says which port it got.
	logs := func() *testkit.Watch[testkit.Record] {
		w := testkit.NewWatch[testkit.Record](nil)
		if f, err := os.Open(logPath); err == nil {
			testkit.ReadLog(w, f)
			f.Close()
		}
		return w
	}
	var addr string
	testkit.Eventually(t, "serve's api listening", func() bool {
		select {
		case err := <-served:
			stopped = true
			t.Fatalf("serve ended at the start: %v", err)
		default:
		}
		if r := logs().Since(0, testkit.Msg("api listening")); len(r) > 0 {
			addr = r[0].Attrs["addr"]
		}
		return addr != ""
	}, testkit.For(15*time.Second), testkit.Every(50*time.Millisecond))

	want := `-listen or MASSIMO_LISTEN: the update helper cannot ask "127.0.0.1:0" for /healthz: bad port`
	logs().Has(t, 0, "the reason in the log", testkit.MsgAt(slog.LevelWarn, "updates cannot be started from the API", "reason", want))
	ask := func(method string) (int, map[string]any) {
		req, err := http.NewRequest(method, "http://"+addr+"/api/v1/update", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer test-token")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatalf("%s /api/v1/update: %s, %v", method, resp.Status, err)
		}
		return resp.StatusCode, out
	}
	params := map[string]any{"listen": "127.0.0.1:0", "reason": map[string]any{"error": "bad port", "code": "listen_port_bad"}}
	if code, out := ask(http.MethodGet); code != http.StatusOK || out["can_update"] != false || out["blocked"] != want ||
		out["blocked_code"] != "update_no_health_url" || !reflect.DeepEqual(asMap(out["blocked_params"]), params) {
		t.Errorf("GET /api/v1/update: %d %v; want blocked %q, update_no_health_url %v", code, out, want, params)
	}
	if code, out := ask(http.MethodPost); code != http.StatusForbidden || out["error"] != want ||
		out["code"] != "update_no_health_url" || !reflect.DeepEqual(asMap(out["params"]), params) {
		t.Errorf("POST /api/v1/update: %d %v; want 403 %q, update_no_health_url %v", code, out, want, params)
	}
	if _, err := os.Stat(filepath.Join(dir, "update-request")); !os.IsNotExist(err) {
		t.Errorf("the request file was written: %v", err)
	}
	stop()
}

// asMap is a JSON object as decoded into any, nil for anything else.
func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

// The update helper is this binary's massimo update for the request and
// status files, restarting the service and asking health, detached,
// breaking away from a job that allows it, writing to logPath; in a job
// that would end it with the server there is none, and the cause is
// server.ErrUpdateJobObject. It is never started here.
func TestUpdateHelper(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe, health := `C:\Program Files\Massimo\massimo.exe`, "http://127.0.0.1:8099/healthz"
	req, status, logPath := filepath.Join(dir, "update-request"), filepath.Join(dir, "update-status.json"), filepath.Join(dir, "update.log")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h, blocked := newUpdateHelper(log, exe, req, status, health, logPath, windows.CREATE_BREAKAWAY_FROM_JOB, false)
	if h == nil || blocked != nil {
		t.Fatalf("helper %v, blocked: %v", h, blocked)
	}
	args := strings.Join([]string{"update", "-request", req, "-status", status, "-restart", install.ServiceName, "-health", health}, " ")
	if h.exe != exe || strings.Join(h.args, " ") != args || h.logPath != logPath || h.dir != dir || h.name != "" {
		t.Fatalf("helper %+v", h)
	}
	if h.flags&windows.DETACHED_PROCESS == 0 || h.flags&windows.CREATE_BREAKAWAY_FROM_JOB == 0 {
		t.Fatalf("flags %#x: not detached, or not breaking away", h.flags)
	}
	if h, blocked := newUpdateHelper(log, exe, req, status, health, logPath, 0, true); h != nil || !errors.Is(blocked, server.ErrUpdateJobObject) {
		t.Fatalf("in a job that kills it: helper %v, blocked %v; want none, %v", h, blocked, server.ErrUpdateJobObject)
	}
	// Whatever this test runs in, the starter's own check of the job
	// gives a helper or the job object's cause.
	if start, blocked := updateHelperStarter(log, exe, req, status, health, logPath); (start == nil) == (blocked == nil) ||
		(blocked != nil && !errors.Is(blocked, server.ErrUpdateJobObject)) {
		t.Fatalf("updateHelperStarter: start %v, blocked %v", start != nil, blocked)
	}
}

// The restart helper is this binary's massimo restart for the service,
// detached, breaking away from a job that allows it, writing to
// service.log in the data directory; in a job that would end it with the
// server there is none, and the cause is server.ErrRestartJobObject. It
// is never started here: on the owner's box that would restart the real
// service.
func TestRestartHelper(t *testing.T) {
	t.Setenv("ProgramData", t.TempDir()) // service.log is the real service's otherwise
	exe := `C:\Program Files\Massimo\massimo.exe`
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h, blocked := newRestartHelper(log, exe, windows.CREATE_BREAKAWAY_FROM_JOB, false)
	if h == nil || blocked != nil {
		t.Fatalf("helper %v, blocked: %v", h, blocked)
	}
	if h.exe != exe || strings.Join(h.args, " ") != "restart -service "+install.ServiceName || h.logPath != serviceLogPath() || h.dir != filepath.Dir(serviceLogPath()) || h.name != "restart helper" {
		t.Fatalf("helper %+v", h)
	}
	if !strings.HasPrefix(h.logPath, os.Getenv("ProgramData")) {
		t.Fatalf("log %s outside the test's ProgramData", h.logPath)
	}
	if h.flags&windows.DETACHED_PROCESS == 0 || h.flags&windows.CREATE_BREAKAWAY_FROM_JOB == 0 {
		t.Fatalf("flags %#x: not detached, or not breaking away", h.flags)
	}
	if h, blocked := newRestartHelper(log, exe, 0, true); h != nil || !errors.Is(blocked, server.ErrRestartJobObject) {
		t.Fatalf("in a job that kills it: helper %v, blocked %v; want none, %v", h, blocked, server.ErrRestartJobObject)
	}
	// Whatever this test runs in, the starter's own check of the job
	// gives a helper or the job object's cause.
	if start, blocked := restartHelperStarter(log, exe); (start == nil) == (blocked == nil) || (blocked != nil && !errors.Is(blocked, server.ErrRestartJobObject)) {
		t.Fatalf("restartHelperStarter: start %v, blocked %v", start != nil, blocked)
	}
}
