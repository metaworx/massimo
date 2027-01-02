// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package core

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// TestMain unsets every MASSIMO_CUBE_* variable before the tests run: the
// server reads the settings file's Cubes from the process's environment,
// and the parallel tests serve none.
func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, env.Prefix) {
			os.Unsetenv(k)
		}
	}
	os.Exit(m.Run())
}

// quiet are the options of a test's server: no read of the Cubes again
// and no search of the LAN, which would send a broadcast.
const quiet = `{"refresh_interval":"0","discover_interval":"0"}`

// testHost is a host of the test's own, stopped at its end, whose log is
// printed where the test fails. The data directories of its server come
// from dataDir.
func testHost(t *testing.T) *host {
	t.Helper()
	h := newHost()
	h.logger, _ = testkit.FailureLog(t, nil)
	t.Cleanup(func() { h.stop() })
	return h
}

// dataDir is a data directory for the server of h, which the end of the
// test removes after it has stopped the server. Cleanups run last in, first
// out: the stop of testHost, registered before the test made any directory,
// would run after the removal of every one, with the server still running
// over it. A server's certificate watch makes its first check as the server
// starts, so a test that ends soon after its Start has the check write a
// CA certificate into the directory that is being removed, which fails the
// removal with "directory not empty" on a machine slow enough, as QEMU is
// (CI's armv6 job). The stop is registered here, after the directory, for
// every directory a server runs over, and a stop of a server that is not
// running does nothing: no test makes a data directory but through this
// function (TestDataDirsAreMadeByDataDir).
func dataDir(t *testing.T, h *host) string {
	t.Helper()
	dir := t.TempDir()
	t.Cleanup(func() { h.stop() })
	return dir
}

// TestDataDirsAreMadeByDataDir: no test of the package makes its directory
// with t.TempDir() but dataDir, which orders the removal after the stop of
// the server over it.
func TestDataDirsAreMadeByDataDir(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("the package's test files: %v, %v", files, err)
	}
	needle := "t.Temp" + "Dir()"
	allowed := "dir := " + needle
	found := 0
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			switch trimmed := strings.TrimSpace(line); {
			case strings.HasPrefix(trimmed, "//") || !strings.Contains(trimmed, needle):
			case trimmed == allowed:
				found++
			default:
				t.Errorf("%s:%d makes a directory with %s: use dataDir(t, h), which stops h's server before the directory goes", f, i+1, needle)
			}
		}
	}
	if found != 1 {
		t.Errorf("%d lines of dataDir make the directory with %s, want 1", found, needle)
	}
}

// TestTheServerStopsBeforeItsDataDirectoryGoes: a test that ends with its
// server running has the server's run end while the directory is still
// there, the order dataDir gives (the run is where a server writes). A file
// of the test's own tells: the server makes directories again where it finds
// them removed, and never this file.
func TestTheServerStopsBeforeItsDataDirectoryGoes(t *testing.T) {
	t.Parallel()
	var there atomic.Bool
	ended := make(chan struct{})
	t.Run("a test that ends with the server running", func(t *testing.T) {
		h := testHost(t)
		dir := ownedDir(t, h)
		marker := filepath.Join(dir, "marker")
		if err := os.WriteFile(marker, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		h.serveRun = func(ctx context.Context, inst *serve.Instance) error {
			err := inst.Run(ctx)
			_, statErr := os.Stat(marker)
			there.Store(statErr == nil)
			close(ended)
			return err
		}
		if err := h.start(dir, "127.0.0.1:0", quiet); err != nil {
			t.Fatal(err)
		}
	})
	select {
	case <-ended:
	case <-time.After(testkit.Scale(slow)):
		t.Fatal("the server's run had not ended when the test did")
	}
	if !there.Load() {
		t.Fatal("the data directory was removed before the server's run ended")
	}
}

// statusOf reads a Status's JSON.
func statusOf(t *testing.T, js string) status {
	t.Helper()
	var st status
	if err := json.Unmarshal([]byte(js), &st); err != nil {
		t.Fatalf("Status %q: %v", js, err)
	}
	return st
}

// recorder is an Events that keeps what it was told.
type recorder struct {
	statuses *testkit.Watch[string]
	notes    *testkit.Watch[string]
}

func newRecorder() *recorder {
	show := func(s string) string { return s }
	return &recorder{statuses: testkit.NewWatch(show), notes: testkit.NewWatch(show)}
}

func (r *recorder) OnStatus(js string)       { r.statuses.Add(js) }
func (r *recorder) OnNotification(js string) { r.notes.Add(js) }

// panicker is an Events whose callbacks panic.
type panicker struct{}

func (panicker) OnStatus(string)       { panic("status boom") }
func (panicker) OnNotification(string) { panic("notification boom") }

// slow is how long a call of the core is given, before the scale: a Start
// opens a store and makes a certificate, which a loaded host under the race
// detector takes seconds for.
const slow = 30 * time.Second

// anything matches every item of a watch.
func anything(string) bool { return true }

// isRunning is whether a status's JSON says that the server runs.
func isRunning(js string) bool {
	var st status
	return json.Unmarshal([]byte(js), &st) == nil && st.Running
}

// finishes reports whether f returns within the scaled wait; f runs in a
// goroutine of its own, which a failure leaves where it is.
func finishes(f func()) bool {
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
		return true
	case <-time.After(testkit.Scale(slow)):
		return false
	}
}

// anyCert takes the certificate of the server's own authority, which the
// test's system does not trust; TestTheLoopbackSpeaksTLSAlone checks the
// chain.
var anyCert = testkit.WithClient(&http.Client{Transport: &http.Transport{
	TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, DisableKeepAlives: true,
}})

// get reads a path of the server at addr; the second result is the
// error of a server that does not answer.
func get(t *testing.T, addr, path string) (*http.Response, string, error) {
	t.Helper()
	resp, text, err := testkit.TryRequest("https://"+addr, http.MethodGet, path, "", "", testkit.Raw(), anyCert)
	return resp, text, err
}

// healthy fails the test unless /healthz of the server at addr says ok.
func healthy(t *testing.T, addr string) {
	t.Helper()
	resp, text := testkit.Request(t, "https://"+addr, http.MethodGet, "/healthz", "", "", testkit.Raw(), anyCert)
	var h struct {
		OK bool `json:"ok"`
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal([]byte(text), &h) != nil || !h.OK {
		t.Fatalf("GET /healthz at %s: %s %q", addr, resp.Status, text)
	}
}

// The core as the app calls it: Start over a data directory against a
// fake Cube, whose address the process's environment gives the server as
// the settings file's would; Status says the address and lists the Cube;
// /healthz and the Cube answer; Stop ends the server and closes the
// store, and the events told it both ways.
func TestStartServesTheFakeCube(t *testing.T) {
	testkit.Swapping(t)
	fake := cubewatch.Address(t)
	t.Setenv("MASSIMO_CUBE_KEQ0000100_ADDRESS", fake)
	std.logger, _ = testkit.FailureLog(t, nil)
	t.Cleanup(func() { std.logger = nil })
	data := ownedDir(t, std)
	rec := newRecorder()
	SetEvents(rec)
	t.Cleanup(func() { SetEvents(nil); Stop() })

	if err := Start(data, "127.0.0.1:0", `{"version":"v9.9.9-test","refresh_interval":"0","discover_interval":"0"}`); err != nil {
		t.Fatal(err)
	}
	st := statusOf(t, Status())
	ip, port, err := net.SplitHostPort(st.Address)
	if err != nil || ip != "127.0.0.1" || port == "" || port == "0" {
		t.Fatalf("Status address %q: %v", st.Address, err)
	}
	if !st.Running || st.URL != "https://"+st.Address || st.Version != "v9.9.9-test" || st.Error != "" {
		t.Fatalf("Status %+v", st)
	}
	healthy(t, st.Address)
	_, text := testkit.Request(t, "https://"+st.Address, http.MethodGet, "/healthz", "", "", testkit.Raw(), anyCert)
	if !strings.Contains(text, "v9.9.9-test") {
		t.Fatalf("/healthz does not name the version: %s", text)
	}
	// A second Start, through the exported function, changes nothing.
	if err := Start(ownedDir(t, std), "127.0.0.1:0", quiet); err == nil || !strings.Contains(err.Error(), "running already") {
		t.Fatalf("a second Start: %v", err)
	}
	if got := statusOf(t, Status()); got.Address != st.Address {
		t.Fatalf("the second Start moved the server: %+v", got)
	}
	key := ownerKey(t, data)
	// The settings show the announcement as the app's, not as a choice.
	var settings struct {
		Announce struct {
			FixedBy string `json:"fixed_by"`
		} `json:"announce"`
	}
	_, text = testkit.Request(t, "https://"+st.Address, http.MethodGet, "/api/v1/settings", key, "", anyCert)
	if err := json.Unmarshal([]byte(text), &settings); err != nil || settings.Announce.FixedBy != "the app" {
		t.Fatalf("the announce setting's fixed_by %q, want the app (%v): %s", settings.Announce.FixedBy, err, text)
	}
	var list []struct {
		Serial    string `json:"serial"`
		Connected bool   `json:"connected"`
	}
	if !testkit.Within(10*time.Second, func() bool {
		resp, text, err := testkit.TryRequest("https://"+st.Address, http.MethodGet, "/api/v1/cubes", key, "", anyCert)
		list = nil
		return err == nil && resp.StatusCode == http.StatusOK && json.Unmarshal([]byte(text), &list) == nil &&
			len(list) == 1 && list[0].Serial == "KEQ0000100" && list[0].Connected
	}) {
		t.Fatalf("the fake Cube never connected: %+v", list)
	}
	cubes := statusOf(t, Status()).Cubes
	if len(cubes) != 1 || cubes[0].Serial != "KEQ0000100" || cubes[0].Address != fake || !cubes[0].Configured {
		t.Fatalf("Status cubes %+v, the fake Cube is at %s", cubes, fake)
	}

	if err := Stop(); err != nil {
		t.Fatal(err)
	}
	after := statusOf(t, Status())
	if after.Running || after.Address != "" || after.URL != "" || len(after.Cubes) != 0 || after.Error != "" {
		t.Fatalf("Status after Stop %+v", after)
	}
	if _, _, err := get(t, st.Address, "/healthz"); err == nil {
		t.Fatalf("the server still answers at %s after Stop", st.Address)
	}
	if _, err := os.Stat(filepath.Join(data, store.FileName)); err != nil {
		t.Fatal(err)
	}
	told, _ := rec.statuses.AwaitN(t, 0, "the two statuses, of the start and of the stop", 2, anything)
	if !statusOf(t, told[0]).Running || statusOf(t, told[0]).Address != st.Address || statusOf(t, told[1]).Running {
		t.Fatalf("OnStatus was told %q", told)
	}
	if got := rec.statuses.Since(0, nil); len(got) != 2 {
		t.Fatalf("OnStatus was told %q", got)
	}
}

// The URL Status gives is one a client on the device can use: 127.0.0.1
// where the server listens on every address, else the address itself.
func TestStatusURLForAWildcardListen(t *testing.T) {
	t.Parallel()
	for addr, want := range map[string]string{
		"127.0.0.1:8099":    "https://127.0.0.1:8099",
		"192.0.2.7:8099":    "https://192.0.2.7:8099",
		"0.0.0.0:8099":      "https://127.0.0.1:8099",
		"[::]:8099":         "https://127.0.0.1:8099",
		"[::1]:8099":        "https://[::1]:8099",
		"[2001:db8::1]:443": "https://[2001:db8::1]:443",
	} {
		if got := localURL(addr); got != want {
			t.Errorf("localURL(%q) = %q, want %q", addr, got, want)
		}
	}
	h := testHost(t)
	if err := h.start(ownedDir(t, h), "0.0.0.0:0", quiet); err != nil {
		t.Fatal(err)
	}
	st := statusOf(t, h.statusJSON())
	_, port, err := net.SplitHostPort(st.Address)
	if err != nil || st.URL != "https://127.0.0.1:"+port {
		t.Fatalf("a listen on every address: address %q, url %q (%v)", st.Address, st.URL, err)
	}
	healthy(t, "127.0.0.1:"+port)
}

// A panic inside an entry point comes back as an error (Status: in its
// error key), and leaves the core as it was: a panic across the
// boundary gomobile makes would end the app's process.
func TestEntryPointsRecoverAPanic(t *testing.T) {
	testkit.Swapping(t)
	old := std
	t.Cleanup(func() { std = old })
	h := newHost()
	h.logger, _ = testkit.FailureLog(t, nil)
	std = h

	h.open = func(context.Context, serve.Config) (*serve.Instance, error) { panic("open boom") }
	err := Start(ownedDir(t, h), "127.0.0.1:0", quiet)
	if err == nil || !strings.Contains(err.Error(), "Start panicked") || !strings.Contains(err.Error(), "open boom") {
		t.Fatalf("Start whose open panics: %v", err)
	}
	if st := statusOf(t, Status()); st.Running {
		t.Fatalf("a Start that panicked left a server running: %+v", st)
	}

	// The server is at the address it says, and the Cubes' read panics.
	h.mu.Lock()
	h.run = &running{
		address: "127.0.0.1:1", url: "https://127.0.0.1:1", done: make(chan struct{}),
		cancel: func() { panic("cancel boom") },
		cubes:  func(context.Context) ([]cubeStatus, error) { panic("cubes boom") },
	}
	h.mu.Unlock()
	st := statusOf(t, Status())
	if !st.Running || st.Address != "127.0.0.1:1" || !strings.Contains(st.Error, "Status panicked") || !strings.Contains(st.Error, "cubes boom") {
		t.Fatalf("Status whose read of the Cubes panics: %+v", st)
	}
	err = Stop()
	if err == nil || !strings.Contains(err.Error(), "Stop panicked") || !strings.Contains(err.Error(), "cancel boom") {
		t.Fatalf("Stop whose server's stop panics: %v", err)
	}
	h.mu.Lock()
	h.run = nil
	h.mu.Unlock()

	// The core is as it was: the next Start serves.
	h.open = serve.Open
	if err := Start(ownedDir(t, h), "127.0.0.1:0", quiet); err != nil {
		t.Fatalf("Start after a panic: %v", err)
	}
	healthy(t, statusOf(t, Status()).Address)
	if err := Stop(); err != nil {
		t.Fatal(err)
	}
}

// One server at a time: a second Start while one runs is an error that
// leaves the first alone, and the next one serves once Stop has ended it.
func TestSecondStartIsRefused(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	if err := h.start(ownedDir(t, h), "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	first := statusOf(t, h.statusJSON()).Address
	err := h.start(ownedDir(t, h), "127.0.0.1:0", quiet)
	if err == nil || !strings.Contains(err.Error(), "running already") || !strings.Contains(err.Error(), first) {
		t.Fatalf("a second Start: %v", err)
	}
	if got := statusOf(t, h.statusJSON()); !got.Running || got.Address != first {
		t.Fatalf("Status after the refused Start %+v", got)
	}
	healthy(t, first)
	if err := h.stop(); err != nil {
		t.Fatal(err)
	}
	if err := h.start(ownedDir(t, h), "127.0.0.1:0", quiet); err != nil {
		t.Fatalf("Start after Stop: %v", err)
	}
	healthy(t, statusOf(t, h.statusJSON()).Address)
}

// Stop is safe where nothing runs: before any Start, twice, and after a
// stopped server.
func TestStopWhenNotRunning(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	for i := 0; i < 2; i++ {
		if err := h.stop(); err != nil {
			t.Fatalf("Stop before any Start: %v", err)
		}
	}
	if err := h.start(ownedDir(t, h), "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := h.stop(); err != nil {
			t.Fatalf("Stop %d: %v", i+1, err)
		}
	}
	if st := statusOf(t, h.statusJSON()); st.Running {
		t.Fatalf("Status after Stop %+v", st)
	}
}

// Status where no server was started has every key, and a Cubes list
// that is [], which an app's parser reads as a list.
func TestStatusBeforeAnyStart(t *testing.T) {
	t.Parallel()
	js := newHost().statusJSON()
	var keys map[string]json.RawMessage
	if err := json.Unmarshal([]byte(js), &keys); err != nil {
		t.Fatalf("Status %q: %v", js, err)
	}
	for _, k := range []string{"running", "address", "url", "version", "cubes"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("Status %s has no %q", js, k)
		}
	}
	if len(keys) != 5 || string(keys["cubes"]) != "[]" || string(keys["running"]) != "false" {
		t.Errorf("Status %s", js)
	}
	if st := statusOf(t, js); st.Version != defaultVersion {
		t.Errorf("version %q, want %q", st.Version, defaultVersion)
	}
}

// What Start hands the server where the options say nothing: the
// loopback's port 8099 for an empty listen, no proxy, no announcement,
// the data directory given, the notifications as the app's, and the
// certificate renewed for a new address of the LAN, a phone having no
// command that makes one.
func TestStartDefaultsAreLoopbackWithoutProxyOrAnnouncement(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	var got serve.Config
	h.open = func(_ context.Context, cfg serve.Config) (*serve.Instance, error) {
		got = cfg
		return nil, errors.New("not opened")
	}
	data := ownedDir(t, h)
	if err := h.start(data, "", ""); err == nil || !strings.Contains(err.Error(), "not opened") {
		t.Fatalf("Start: %v", err)
	}
	if got.Listen != "127.0.0.1:8099" || got.DataDir != data {
		t.Errorf("listen %q, data %q", got.Listen, got.DataDir)
	}
	if len(got.Proxies) != 1 || got.Proxies[0] != "off" {
		t.Errorf("proxies %q, want off", got.Proxies)
	}
	if got.Announce.On || got.Announce.Auto || got.Announce.FixedBy != "the app" {
		t.Errorf("announce %+v, want none, fixed by the app", got.Announce)
	}
	if got.Token != "" || got.TLS != (serve.TLS{RenewForAddress: true}) || !got.NoPlainHTTP {
		t.Errorf("token set, plain HTTP answered, or TLS not the renewal for a new address alone: %+v", got)
	}
	if got.PollInterval != nil || got.RefreshInterval != nil || got.DiscoverInterval != nil {
		t.Errorf("intervals set: %v %v %v", got.PollInterval, got.RefreshInterval, got.DiscoverInterval)
	}
	if len(got.Deliverers) != 1 {
		t.Errorf("deliverers %d, want the app's", len(got.Deliverers))
	}
	if !strings.HasPrefix(got.Version, "massimo v0.0.0-dev (go") {
		t.Errorf("version %q", got.Version)
	}
}

// What the options set reaches the server's configuration.
func TestOptionsReachTheConfiguration(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	var got serve.Config
	h.open = func(_ context.Context, cfg serve.Config) (*serve.Instance, error) {
		got = cfg
		return nil, errors.New("not opened")
	}
	opts := `{"version":"v1.2.3","proxy":["KEQ0000100=127.0.0.1:62910"],"announce":true,"name":"Phone",
		"poll_interval":"0","refresh_interval":"90m","discover_interval":"15s"}`
	if err := h.start(ownedDir(t, h), "0.0.0.0:0", opts); err == nil {
		t.Fatal("Start opened nothing and did not fail")
	}
	if !got.NoMaintenanceSwitch {
		t.Error("the phone's server offers the maintenance mode's switch")
	}
	if got.Listen != "0.0.0.0:0" || len(got.Proxies) != 1 || got.Proxies[0] != "KEQ0000100=127.0.0.1:62910" {
		t.Errorf("listen %q, proxies %q", got.Listen, got.Proxies)
	}
	if !got.Announce.On || got.Announce.Auto || got.Announce.Name != "Phone" || got.Announce.Version != "v1.2.3" ||
		got.Announce.FixedBy != "the app" {
		t.Errorf("announce %+v", got.Announce)
	}
	if !got.NoPlainHTTP {
		t.Error("the phone's server answers plain HTTP")
	}
	if got.PollInterval == nil || *got.PollInterval != 0 || got.RefreshInterval == nil || *got.RefreshInterval != 90*time.Minute ||
		got.DiscoverInterval == nil || *got.DiscoverInterval != 15*time.Second {
		t.Errorf("intervals %v %v %v", got.PollInterval, got.RefreshInterval, got.DiscoverInterval)
	}
	if !strings.HasPrefix(got.Version, "massimo v1.2.3 (go") {
		t.Errorf("version %q", got.Version)
	}
}

// The options are refused where a key is not one of the documented ones,
// in whatever case, or a value is of the wrong kind, and no server is
// started for them; empty, null and {} are no options.
func TestOptionsAreChecked(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, opts, want string // want "" is accepted
	}{
		{"empty", "", ""},
		{"blank", "  \n", ""},
		{"null", "null", ""},
		{"an empty object", "{}", ""},
		{"every key", `{"version":"v1","proxy":["off"],"announce":false,"name":"n","poll_interval":"1s","refresh_interval":"0","discover_interval":"0s"}`, ""},
		{"an unknown key", `{"listen":"127.0.0.1:1"}`, `unknown key "listen"`},
		{"a key in another case", `{"Version":"v1"}`, `unknown key "Version"`},
		{"a known key beside an unknown one", `{"version":"v1","token":"x"}`, `unknown key "token"`},
		{"not an object", `["version"]`, "options"},
		{"not JSON", `version=v1`, "options"},
		{"after the object", `{"version":"v1"} {"name":"n"}`, "options"},
		{"a string for a bool", `{"announce":"yes"}`, "announce"},
		{"a number for a string", `{"version":1}`, "version"},
		{"a string for the proxy list", `{"proxy":"off"}`, "proxy"},
		{"a duration that is none", `{"poll_interval":"often"}`, "poll_interval"},
		{"a duration without a unit", `{"refresh_interval":"10"}`, "refresh_interval"},
		{"a negative duration", `{"discover_interval":"-1s"}`, "negative"},
		{"a number for a duration", `{"poll_interval":10}`, "poll_interval"},
		{"the setting of plain HTTP there is no more", `{"plain_http":"off"}`, `unknown key "plain_http"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := parseOptions(c.opts)
			switch {
			case c.want == "" && err != nil:
				t.Fatalf("%q refused: %v", c.opts, err)
			case c.want != "" && err == nil:
				t.Fatalf("%q accepted, want an error naming %q", c.opts, c.want)
			case c.want != "" && !strings.Contains(err.Error(), c.want):
				t.Fatalf("%q: %v, want it to name %q", c.opts, err, c.want)
			}
		})
	}
}

// Options or a data directory that are refused start nothing: the server
// is not even opened.
func TestRefusedStartOpensNothing(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	opened := false
	h.open = func(context.Context, serve.Config) (*serve.Instance, error) {
		opened = true
		return nil, errors.New("not opened")
	}
	if err := h.start(ownedDir(t, h), "127.0.0.1:0", `{"listen":"x"}`); err == nil || !strings.Contains(err.Error(), "unknown key") {
		t.Fatalf("Start with an unknown key: %v", err)
	}
	if opened {
		t.Fatal("Start opened the server for options it refused")
	}
	if err := h.start("", "127.0.0.1:0", ""); err == nil || !strings.Contains(err.Error(), "no data directory") {
		t.Fatalf("Start without a data directory: %v", err)
	}
	if opened {
		t.Fatal("Start opened the server without a data directory")
	}
}

// A start that fails, as at an address another program holds, is an
// error that leaves no server and no store open: the next Start over the
// same data directory serves.
func TestStartFailureLeavesNothingRunning(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	data := ownedDir(t, h)
	taken := testkit.Listen(t).Addr().String()
	err := h.start(data, taken, quiet)
	if err == nil || !strings.Contains(err.Error(), "listen") {
		t.Fatalf("Start at an address that is taken: %v", err)
	}
	if st := statusOf(t, h.statusJSON()); st.Running {
		t.Fatalf("Status after the failed Start %+v", st)
	}
	if err := h.stop(); err != nil {
		t.Fatalf("Stop after the failed Start: %v", err)
	}
	if err := h.start(data, "127.0.0.1:0", quiet); err != nil {
		t.Fatalf("Start over the same data directory: %v", err)
	}
	healthy(t, statusOf(t, h.statusJSON()).Address)
}

// The app is told the server's state at its start and at its stop, and
// a notification of the server's rules as Web Push carries it with the
// user's id; with the Events taken away it is told nothing.
func TestEventsAreToldStatusAndNotifications(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	rec := newRecorder()
	h.setEvents(rec)
	// The deliverer the server is opened with is the app's.
	var cfg serve.Config
	h.open = func(ctx context.Context, c serve.Config) (*serve.Instance, error) {
		cfg = c
		return serve.Open(ctx, c)
	}
	if err := h.start(ownedDir(t, h), "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Deliverers) != 1 {
		t.Fatalf("the server was opened with %d deliverers", len(cfg.Deliverers))
	}
	addr := statusOf(t, h.statusJSON()).Address
	told, _ := rec.statuses.AwaitN(t, 0, "the status of the start", 1, anything)
	if !statusOf(t, told[0]).Running || statusOf(t, told[0]).Address != addr {
		t.Fatalf("OnStatus after Start was told %q", told)
	}

	at := time.Date(2026, 12, 21, 7, 30, 0, 0, time.UTC)
	cfg.Deliverers[0].Deliver(context.Background(), 7, notify.Notification{Kind: "cube_found", Cube: "KEQ0000100", URL: "/cubes", Time: at})
	notes, _ := rec.notes.AwaitN(t, 0, "the notification", 1, anything)
	var n struct {
		UserID int64     `json:"user_id"`
		Kind   string    `json:"kind"`
		Cube   string    `json:"cube"`
		URL    string    `json:"url"`
		Time   time.Time `json:"time"`
	}
	if err := json.Unmarshal([]byte(notes[0]), &n); err != nil {
		t.Fatalf("notification %q: %v", notes[0], err)
	}
	if n.UserID != 7 || n.Kind != "cube_found" || n.Cube != "KEQ0000100" || n.URL != "/cubes" || !n.Time.Equal(at) {
		t.Fatalf("notification %q", notes[0])
	}
	// What the server makes while no Events are registered is not kept
	// for the next ones: the one told next is the one made after them.
	h.setEvents(nil)
	cfg.Deliverers[0].Deliver(context.Background(), 7, notify.Notification{Kind: "while_away"})
	h.setEvents(rec)
	cfg.Deliverers[0].Deliver(context.Background(), 7, notify.Notification{Kind: "after_away"})
	notes, _ = rec.notes.AwaitN(t, 0, "the notification made with the Events registered again", 2, anything)
	if !strings.Contains(notes[1], `"kind":"after_away"`) {
		t.Fatalf("OnNotification was told %q after the Events were taken away and given again", notes)
	}
	if got := rec.notes.Since(0, nil); len(got) != 2 {
		t.Fatalf("OnNotification was told %q", got)
	}

	if err := h.stop(); err != nil {
		t.Fatal(err)
	}
	told, _ = rec.statuses.AwaitN(t, 0, "the status of the stop", 2, anything)
	if statusOf(t, told[1]).Running {
		t.Fatalf("OnStatus after Stop was told %q", told)
	}
}

// Events that panic are logged and the server goes on: a callback that
// ended the Start, the Stop or the server's goroutine would take the app
// with it.
func TestEventsThatPanicDoNotStopTheServer(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	h.setEvents(panicker{})
	if err := h.start(ownedDir(t, h), "127.0.0.1:0", quiet); err != nil {
		t.Fatalf("Start with Events that panic: %v", err)
	}
	healthy(t, statusOf(t, h.statusJSON()).Address)
	h.deliver(1, notify.Notification{Kind: "cube_found"})
	if err := h.stop(); err != nil {
		t.Fatalf("Stop with Events that panic: %v", err)
	}
	if st := statusOf(t, h.statusJSON()); st.Running {
		t.Fatalf("Status after Stop %+v", st)
	}
}

// A server that ends by itself, with an error or a panic, is told to the
// app and shown by Status with the reason, and a Start serves again.
func TestServerEndingByItselfIsToldWithItsReason(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		run  func(context.Context, *serve.Instance) error
		want string
	}{
		{"an error", func(context.Context, *serve.Instance) error { return errors.New("the store failed") }, "the store failed"},
		{"a panic", func(context.Context, *serve.Instance) error { panic("run boom") }, "run boom"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := testHost(t)
			rec := newRecorder()
			h.setEvents(rec)
			var failed atomic.Bool
			h.serveRun = func(ctx context.Context, inst *serve.Instance) error {
				if !failed.Swap(true) {
					inst.Close() // what Run does before it returns
					return c.run(ctx, inst)
				}
				return inst.Run(ctx)
			}
			data := ownedDir(t, h)
			if err := h.start(data, "127.0.0.1:0", quiet); err != nil {
				t.Fatal(err)
			}
			_, _ = rec.statuses.Await(t, 0, "the status of the server that ended", func(js string) bool {
				st := statusOf(t, js)
				return !st.Running && strings.Contains(st.Error, c.want)
			})
			st := statusOf(t, h.statusJSON())
			if st.Running || !strings.Contains(st.Error, c.want) {
				t.Fatalf("Status after the server ended %+v", st)
			}
			if err := h.stop(); err != nil {
				t.Fatalf("Stop after the server ended: %v", err)
			}
			if err := h.start(data, "127.0.0.1:0", quiet); err != nil {
				t.Fatalf("Start after the server ended: %v", err)
			}
			if st := statusOf(t, h.statusJSON()); !st.Running || st.Error != "" {
				t.Fatalf("Status after the new Start %+v", st)
			}
			healthy(t, statusOf(t, h.statusJSON()).Address)
		})
	}
}

// restarter is an Events that starts the server again whenever it is told
// that none runs, as an app's service that keeps the core up would.
type restarter struct {
	h    *host
	data string
	errs chan error // the result of each Start the callback made
}

func (r *restarter) OnStatus(js string) {
	if !isRunning(js) {
		r.errs <- r.h.start(r.data, "127.0.0.1:0", quiet)
	}
}
func (r *restarter) OnNotification(string) {}

// A callback may start the server again where it is told that none runs,
// at Stop's end: Stop returns without the stall of a Start that waits for
// Stop while Stop waits for the callback, and the server runs after.
func TestACallbackMayStartTheServerAgain(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	if err := h.start(ownedDir(t, h), "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	r := &restarter{h: h, data: ownedDir(t, h), errs: make(chan error, 4)}
	h.setEvents(r)
	var stopErr error
	if !finishes(func() { stopErr = h.stop() }) {
		t.Fatal("Stop did not return while a callback started the server again")
	}
	if stopErr != nil {
		t.Fatalf("Stop: %v", stopErr)
	}
	select {
	case err := <-r.errs:
		if err != nil {
			t.Fatalf("the callback's Start: %v", err)
		}
	case <-time.After(testkit.Scale(slow)):
		t.Fatal("the callback's Start did not return")
	}
	var st status
	testkit.Eventually(t, "the server the callback started", func() bool {
		st = statusOf(t, h.statusJSON())
		return st.Running
	})
	healthy(t, st.Address)
	h.setEvents(nil)
	if err := h.stop(); err != nil {
		t.Fatalf("Stop of the server the callback started: %v", err)
	}
	if st := statusOf(t, h.statusJSON()); st.Running {
		t.Fatalf("Status after Stop %+v", st)
	}
}

// reentrant is an Events whose callback, told that the server runs, asks
// Status, stops the server and registers other Events, once.
type reentrant struct {
	h       *host
	next    Events
	once    sync.Once
	done    chan struct{}
	during  string // Status, in the callback
	stopErr error  // Stop, in the callback
}

func (r *reentrant) OnStatus(js string) {
	if !isRunning(js) {
		return
	}
	r.once.Do(func() {
		defer close(r.done)
		r.during = r.h.statusJSON()
		r.stopErr = r.h.stop()
		r.h.setEvents(r.next)
	})
}
func (r *reentrant) OnNotification(string) {}

// A callback may call Status, Stop and SetEvents, and Start returns
// without waiting for it; what is told after it goes to the Events it
// registered.
func TestACallbackMayCallStatusStopAndSetEvents(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	rec := newRecorder()
	r := &reentrant{h: h, next: rec, done: make(chan struct{})}
	h.setEvents(r)
	if !finishes(func() {
		if err := h.start(ownedDir(t, h), "127.0.0.1:0", quiet); err != nil {
			t.Error(err)
		}
	}) {
		t.Fatal("Start did not return while a callback called Stop")
	}
	select {
	case <-r.done:
	case <-time.After(testkit.Scale(slow)):
		t.Fatal("the callback did not return")
	}
	if st := statusOf(t, r.during); !st.Running || st.Address == "" {
		t.Fatalf("Status in the callback: %s", r.during)
	}
	if r.stopErr != nil {
		t.Fatalf("Stop in the callback: %v", r.stopErr)
	}
	told, _ := rec.statuses.AwaitN(t, 0, "the status of the stop, told to the Events the callback registered", 1, anything)
	if statusOf(t, told[0]).Running {
		t.Fatalf("OnStatus was told %q", told)
	}
	if st := statusOf(t, h.statusJSON()); st.Running {
		t.Fatalf("Status after the callback's Stop %+v", st)
	}
}

// lagging is an Events whose first callback does not return until hold
// is closed, so that what comes after it waits in the core's queue.
type lagging struct {
	*recorder
	hold  chan struct{}
	first sync.Once
}

func (l *lagging) OnStatus(js string) {
	l.first.Do(func() { <-l.hold })
	l.recorder.OnStatus(js)
}

// What the app is told is in the order of the states: each start and each
// stop, in the order they were made, also of those that waited in the
// queue behind a callback that did not return.
func TestEventsAreToldInTheOrderOfTheStates(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	l := &lagging{recorder: newRecorder(), hold: make(chan struct{})}
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(l.hold) }) })
	h.setEvents(l)
	data := ownedDir(t, h)
	const cycles = 3
	var addrs []string
	for i := 0; i < cycles; i++ {
		if err := h.start(data, "127.0.0.1:0", quiet); err != nil {
			t.Fatal(err)
		}
		addrs = append(addrs, statusOf(t, h.statusJSON()).Address)
		if err := h.stop(); err != nil {
			t.Fatal(err)
		}
	}
	once.Do(func() { close(l.hold) })
	told, _ := l.statuses.AwaitN(t, 0, "every status", 2*cycles, anything)
	for i, js := range told {
		st := statusOf(t, js)
		if st.Running != (i%2 == 0) {
			t.Fatalf("status %d of the cycles of Start and Stop: running is %v in %q", i, st.Running, told)
		}
		if st.Running && st.Address != addrs[i/2] {
			t.Fatalf("status %d is of %s, the run was at %s", i, st.Address, addrs[i/2])
		}
	}
}

// A run that ends by itself is told before the Start that follows it,
// though a Start can be made as soon as the run is gone.
func TestARunEndedByItselfIsToldBeforeTheNextStart(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	rec := newRecorder()
	h.setEvents(rec)
	release := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	var failed atomic.Bool
	h.serveRun = func(ctx context.Context, inst *serve.Instance) error {
		if !failed.Swap(true) {
			<-release
			inst.Close() // what Run does before it returns
			return errors.New("the store failed")
		}
		return inst.Run(ctx)
	}
	data := ownedDir(t, h)
	if err := h.start(data, "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	once.Do(func() { close(release) })
	testkit.Eventually(t, "a Start where the run has ended", func() bool {
		return h.start(data, "127.0.0.1:0", quiet) == nil
	})
	told, _ := rec.statuses.AwaitN(t, 0, "the three statuses", 3, anything)
	if first, ended, second := statusOf(t, told[0]), statusOf(t, told[1]), statusOf(t, told[2]); !first.Running ||
		ended.Running || !strings.Contains(ended.Error, "the store failed") || !second.Running || second.Error != "" {
		t.Fatalf("OnStatus was told %q, want the first run, its end with the reason, the second run", told)
	}
	if err := h.stop(); err != nil {
		t.Fatal(err)
	}
}

// A failed read of the Cubes is in Status's error key, and in the status
// the app is told at the start, with the server running and no Cubes.
func TestAFailedReadOfTheCubesShowsInStatusError(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	rec := newRecorder()
	h.setEvents(rec)
	h.cubes = func(context.Context, *serve.Instance) ([]cubeStatus, error) {
		return nil, errors.New("the store is gone")
	}
	if err := h.start(ownedDir(t, h), "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	js := h.statusJSON()
	st := statusOf(t, js)
	if !st.Running || !strings.Contains(st.Error, "the Cubes were not read") || !strings.Contains(st.Error, "the store is gone") || !strings.Contains(js, `"cubes":[]`) {
		t.Fatalf("Status where the Cubes cannot be read: %s", js)
	}
	told, _ := rec.statuses.AwaitN(t, 0, "the status of the start", 1, anything)
	if started := statusOf(t, told[0]); !started.Running || !strings.Contains(started.Error, "the store is gone") {
		t.Fatalf("OnStatus at the start was told %q", told)
	}
	h.cubes = cubesOf
	if st := statusOf(t, h.statusJSON()); !st.Running || st.Error != "" {
		t.Fatalf("Status where the Cubes can be read again %+v", st)
	}
	if err := h.stop(); err != nil {
		t.Fatal(err)
	}
}

// blocker is an Events whose OnStatus does not return until released.
type blocker struct {
	entered chan struct{}
	release chan struct{}
}

func (b *blocker) OnStatus(string) {
	b.entered <- struct{}{}
	<-b.release
}
func (b *blocker) OnNotification(string) {}

// dispatchers is the number of goroutines of the core that make the
// app's calls, of every host of the process.
func dispatchers() int {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			return strings.Count(string(buf[:n]), "(*host).dispatch(")
		}
		buf = make([]byte, 2*len(buf))
	}
}

// settled is the number of goroutines once it has held for a while.
func settled(t *testing.T) int {
	t.Helper()
	last, same := -1, 0
	testkit.Eventually(t, "the number of goroutines to settle", func() bool {
		if n := runtime.NumGoroutine(); n == last {
			same++
		} else {
			last, same = n, 0
		}
		return same >= 10
	})
	return last
}

// The goroutine that makes the app's calls exists while there is
// something to tell and no longer: one for a callback that does not
// return, however much waits behind it, none once the queue is empty,
// and no goroutine is left over many starts and stops with the events.
func TestNoGoroutineOutlivesTheEvents(t *testing.T) {
	h := testHost(t)
	b := &blocker{entered: make(chan struct{}, 8), release: make(chan struct{})}
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(b.release) }) })
	h.setEvents(b)
	if got := dispatchers(); got != 0 {
		t.Fatalf("%d goroutines that make the app's calls, before any event", got)
	}
	data := ownedDir(t, h)
	if !finishes(func() {
		if err := h.start(data, "127.0.0.1:0", quiet); err != nil {
			t.Error(err)
		}
	}) {
		t.Fatal("Start did not return while the callback is held")
	}
	select {
	case <-b.entered:
	case <-time.After(testkit.Scale(slow)):
		t.Fatal("OnStatus was not called")
	}
	// Stop does not wait for the held callback, and its status waits.
	if !finishes(func() {
		if err := h.stop(); err != nil {
			t.Error(err)
		}
	}) {
		t.Fatal("Stop did not return while the callback is held")
	}
	for i := 0; i < 5; i++ {
		h.deliver(1, notify.Notification{Kind: "cube_found"})
	}
	if got := dispatchers(); got != 1 {
		t.Fatalf("%d goroutines that make the app's calls while one callback is held, want 1", got)
	}
	once.Do(func() { close(b.release) })
	testkit.Eventually(t, "the goroutine that makes the app's calls to end", func() bool { return dispatchers() == 0 })

	rec := newRecorder()
	h.setEvents(rec)
	cycle := func() {
		if err := h.start(data, "127.0.0.1:0", quiet); err != nil {
			t.Fatal(err)
		}
		h.deliver(1, notify.Notification{Kind: "cube_found"})
		if err := h.stop(); err != nil {
			t.Fatal(err)
		}
	}
	cycle()
	testkit.Eventually(t, "no goroutine that makes the app's calls", func() bool { return dispatchers() == 0 })
	base := settled(t)
	for i := 0; i < 5; i++ {
		cycle()
	}
	testkit.Eventually(t, "no goroutine that makes the app's calls after the cycles", func() bool { return dispatchers() == 0 })
	testkit.Eventually(t, "the goroutines of the first cycle, no more", func() bool { return runtime.NumGoroutine() <= base })
}

// Every call is safe beside the others: of many Starts at once exactly
// one serves, Status and Stop meanwhile are answered, and the Stops end
// it together. Under -race it finds a shared field left unguarded.
func TestConcurrentCalls(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = h.start(ownedDir(t, h), "127.0.0.1:0", quiet)
			_ = h.statusJSON()
		}()
	}
	wg.Wait()
	served := 0
	for _, err := range errs {
		if err == nil {
			served++
		} else if !strings.Contains(err.Error(), "running already") {
			t.Errorf("a Start failed otherwise: %v", err)
		}
	}
	if served != 1 {
		t.Fatalf("%d of %d concurrent Starts served, want 1", served, n)
	}
	healthy(t, statusOf(t, h.statusJSON()).Address)
	stops := make([]error, n)
	for i := range stops {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = h.statusJSON()
			stops[i] = h.stop()
		}()
	}
	wg.Wait()
	for _, err := range stops {
		if err != nil {
			t.Errorf("a Stop failed: %v", err)
		}
	}
	if st := statusOf(t, h.statusJSON()); st.Running {
		t.Fatalf("Status after the Stops %+v", st)
	}
}

// The phone's server speaks TLS at the loopback as at every address, under
// a certificate its own authority signed for 127.0.0.1, and answers no
// plain HTTP there: a read is redirected to https://, any other request is
// refused (AP MobileApp v2.7, D216-C).
func TestTheLoopbackSpeaksTLSAlone(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	dir := ownedDir(t, h)
	if err := h.start(dir, "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	addr := statusOf(t, h.statusJSON()).Address
	ca, err := certs.ReadCA(dir)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	tr := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}
	t.Cleanup(tr.CloseIdleConnections)
	client := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if resp, text := testkit.Request(t, "https://"+addr, http.MethodGet, "/healthz", "", "", testkit.Raw(), testkit.WithClient(client)); resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz over TLS: %s %q", resp.Status, text)
	}
	plain := testkit.WithClient(client)
	resp, _ := testkit.Request(t, "http://"+addr, http.MethodGet, "/healthz", "", "", testkit.Raw(), plain)
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "https://"+addr+"/healthz" {
		t.Fatalf("a plain GET from the loopback: %s to %q", resp.Status, resp.Header.Get("Location"))
	}
	resp, text := testkit.Request(t, "http://"+addr, http.MethodPost, "/api/v1/login/start", "", `{"user":"owner","ke1":""}`, testkit.WithoutToken(), plain)
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(text, "plain_http_refused") {
		t.Fatalf("a plain POST from the loopback: %s %q", resp.Status, text)
	}
}
