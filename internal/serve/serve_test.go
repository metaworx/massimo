// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// TestMain keeps the look for servers beside each discovery run off the
// network: it finds none. It unsets every MASSIMO_CUBE_* variable before
// the tests run, which the parallel ones rely on (noCubeEnv).
func TestMain(m *testing.M) {
	browseServers = func(context.Context, time.Duration, ...net.IP) ([]announce.Found, error) { return nil, nil }
	unsetCubeEnv()
	os.Exit(m.Run())
}

// getJSON decodes the answer of a GET into v.
func getJSON(t *testing.T, url string, v any) {
	t.Helper()
	resp, text := testkit.Request(t, url, http.MethodGet, "", "", "", testkit.Raw())
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %s", url, resp.Status)
	}
	if err := json.Unmarshal([]byte(text), v); err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
}

// runInstance runs inst until the test cancels the returned function,
// which waits for Run to return and gives its error.
func runInstance(t *testing.T, inst *Instance) (stop func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- inst.Run(ctx) }()
	t.Cleanup(cancel)
	return func() error {
		cancel()
		select {
		case err := <-done:
			return err
		case <-time.After(testkit.Scale(20 * time.Second)):
			t.Fatal("Run did not return")
			return nil
		}
	}
}

// waitForCube waits until GET /api/v1/cubes lists the fake Cube's serial
// as connected.
func waitForCube(t *testing.T, base string) {
	t.Helper()
	var list []struct {
		Serial    string `json:"serial"`
		Connected bool   `json:"connected"`
	}
	if !testkit.Within(10*time.Second, func() bool {
		list = nil
		getJSON(t, base+"/api/v1/cubes", &list)
		return len(list) == 1 && list[0].Serial == "KEQ0000100" && list[0].Connected
	}) {
		t.Fatalf("the fake Cube never connected: %+v", list)
	}
}

// never is an interval of 0: no refresh, discovery only on request.
var never = time.Duration(0)

// The call a program embedding the server makes: Open over a data
// directory of its own and Run until the context ends. The Cube is
// served, /healthz names the node, and once Run returns the store is
// closed and the data directory holds massimo.db.
func TestOpenRunsAgainstFakeCube(t *testing.T) {
	clearCubeEnv(t)
	t.Setenv("MASSIMO_CUBE_KEQ0000100_ADDRESS", cubewatch.Address(t))
	data := t.TempDir()
	logger, logs := testkit.FailureLog(t, nil)
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", DataDir: data, Version: "massimo test", Proxies: []string{"off"},
		RefreshInterval: &never, DiscoverInterval: &never, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	if _, port, _ := net.SplitHostPort(inst.Addr()); port == "" || port == "0" {
		t.Fatalf("Addr %q: no port taken", inst.Addr())
	}
	stop := runInstance(t, inst)
	base := "http://" + inst.Addr()
	var h struct {
		OK      bool   `json:"ok"`
		Version string `json:"version"`
		NodeID  string `json:"node_id"`
	}
	getJSON(t, base+"/healthz", &h)
	if !h.OK || h.Version != "massimo test" || h.NodeID == "" || h.NodeID != inst.Store().NodeID() {
		t.Fatalf("healthz %+v", h)
	}
	waitForCube(t, base)
	// The API's address, published for the commands, and gone with the
	// serve.
	if f, err := ReadAPIFile(data); err != nil || f.URL != base || f.Node != h.NodeID || f.PID != os.Getpid() {
		t.Fatalf("serve.api %+v %v", f, err)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadAPIFile(data); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("serve.api after the stop: %v", err)
	}
	logs.Has(t, 0, "the cube served", testkit.Msg("serving cube", "source", "system", "serial", "KEQ0000100"))
	logs.Has(t, 0, "the API listening, open, with the box's own certificate alone", testkit.Msg("api listening", "source", "system", "addr", inst.Addr(),
		"auth", "open", "restart", "none", "reboot", "none", "tls", "self-signed", "plain_http", "off", "data", data))
	logs.Has(t, 0, "the store closed", testkit.Msg("store closed"))
	if _, err := os.Stat(filepath.Join(data, store.FileName)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(data, store.FileName+"-wal")); err == nil {
		t.Fatal("the store was not closed: its -wal file is left")
	}
}

// With Config.Addr the instance serves that one Cube without a store,
// and writes nothing into the data directory.
func TestOpenWithoutStore(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	data := t.TempDir()
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", Addr: cubewatch.Address(t), DataDir: data, Proxies: []string{"off"},
		RefreshInterval: &never, DiscoverInterval: &never, Logger: serverLog(t)})
	if err != nil {
		t.Fatal(err)
	}
	if inst.Store() != nil {
		t.Fatal("a store with Config.Addr")
	}
	stop := runInstance(t, inst)
	base := "http://" + inst.Addr()
	var h map[string]any
	getJSON(t, base+"/healthz", &h)
	if _, ok := h["node_id"]; ok || h["ok"] != true {
		t.Fatalf("healthz without a store %v", h)
	}
	waitForCube(t, base)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(data); len(entries) != 0 {
		t.Fatalf("written into the data directory: %v", entries)
	}
}

// An instance that is not run is released by Close: the listener and
// the store; a second Close does nothing.
func TestCloseWithoutRun(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	data := t.TempDir()
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", DataDir: data, Logger: quietLog()})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := inst.Close(); err != nil {
			t.Fatal(err)
		}
	}
	// Not a dial of the instance's address, which is nobody's once it is
	// closed: another program can take the port, and the dial then connects.
	if !testkit.Closed(t, inst.ln) {
		t.Fatal("still listening after Close")
	}
	if _, err := os.Stat(filepath.Join(data, store.FileName+"-wal")); err == nil {
		t.Fatal("the store was not closed: its -wal file is left")
	}
}

// The start's own errors, of the box's state, name their setting as
// the start's checks do (AP StartConfiguration, D20-A), "serve: " once:
// an API address that does not parse, a data directory that is a file,
// for the store, the self-signed pair and DNS-01's cache alike, and,
// once the API listens, an HTTP-01 address that does not parse.
func TestOpenErrorsNameTheSetting(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	notDir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notDir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(t.TempDir(), "hook.sh")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// A store refused, here a stranger's file, says what to do, not the
	// directory's setting.
	stranger := t.TempDir()
	db, err := sql.Open("sqlite", store.Path(stranger))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE other (x INTEGER)`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	// Nothing asks the ACME directory before Run ends.
	acme := TLS{Mode: "acme", Names: "massimo.example.net", HTTP: "127.0.0.1:99999", ACMEDirectory: "http://127.0.0.1:1/directory"}
	for _, c := range []struct {
		what string
		cfg  Config
		want string
	}{
		{"the API's address", Config{Listen: "127.0.0.1:99999", Addr: "127.0.0.1:1"},
			"serve: -listen or MASSIMO_LISTEN: listen tcp: address 99999: invalid port"},
		{"the data directory", Config{Listen: "127.0.0.1:0", DataDir: notDir},
			"serve: -data or MASSIMO_DATA: store: mkdir " + notDir + ": "},
		{"a store refused", Config{Listen: "127.0.0.1:0", DataDir: stranger}, "serve: store: "},
		// The server's own certificate is made once the store is open.
		{"the data directory, self-signed", Config{Listen: "127.0.0.1:0", DataDir: notDir, TLS: TLS{Mode: "self-signed"}},
			"serve: -data or MASSIMO_DATA: store: mkdir " + notDir + ": "},
		{"the data directory, self-signed without a store", Config{Listen: "127.0.0.1:0", Addr: "127.0.0.1:1", DataDir: notDir, TLS: TLS{Mode: "self-signed"}},
			"serve: -data or MASSIMO_DATA: store: "},
		{"the data directory, DNS-01", Config{Listen: "127.0.0.1:0", DataDir: notDir,
			TLS: TLS{Mode: "acme", Names: "massimo.example.net", DNSHook: hook, ACMEDirectory: "http://127.0.0.1:1/directory"}},
			"serve: -data or MASSIMO_DATA: mkdir " + notDir + ": "},
		{"the HTTP-01 address", Config{Listen: "127.0.0.1:0", Addr: "127.0.0.1:1", TLS: acme},
			"serve: -tls-http or MASSIMO_TLS_HTTP: listen tcp: address 99999: invalid port"},
	} {
		c.cfg.Proxies, c.cfg.RefreshInterval, c.cfg.DiscoverInterval, c.cfg.Logger = []string{"off"}, &never, &never, quietLog()
		if c.cfg.DataDir == "" {
			c.cfg.DataDir = t.TempDir()
		}
		inst, err := Open(context.Background(), c.cfg)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), testkit.Scale(20*time.Second))
			err = inst.Run(ctx)
			cancel()
		}
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("%s: %v, want %s…", c.what, err, c.want)
		}
	}
}

// An interval given wins over the store's setting, 0 included, and the
// settings name its flag; one not given takes the store's, else the
// default. The stale threshold too, and the duty cycle's hold, which has
// no flag.
func TestOpenIntervals(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	data := t.TempDir()
	st := storekit.Open(t, data)
	ctx := context.Background()
	for k, v := range map[string]string{store.PollIntervalKey: "5m", store.RefreshIntervalKey: "12h", store.DutyWaitKey: "15m"} {
		if err := st.SetSetting(ctx, k, v); err != nil {
			t.Fatal(err)
		}
	}
	st.Close()
	stale := 90 * time.Second // below the API's minimum of an hour, as a test gives it
	inst, err := Open(ctx, Config{Listen: "127.0.0.1:0", DataDir: data, RefreshInterval: &never, StaleAfter: &stale, Logger: serverLog(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	if got, wall := inst.Server().StaleAfter(), inst.Server().StaleAfterWall(); got != stale || wall != stale {
		t.Errorf("stale after %s and %s for wall thermostats, want %s for both", got, wall, stale)
	}
	ts := httptest.NewServer(inst.Server().Handler())
	defer ts.Close()
	var settings map[string]struct {
		InEffect string `json:"in_effect"`
		FixedBy  string `json:"fixed_by"`
	}
	getJSON(t, ts.URL+"/api/v1/settings", &settings)
	for k, want := range map[string]string{store.PollIntervalKey: "5m", store.RefreshIntervalKey: "0", store.DiscoverIntervalKey: "30m", store.DutyWaitKey: "15m"} {
		if got := settings[k].InEffect; got != want {
			t.Errorf("%s in effect %q, want %q", k, got, want)
		}
	}
	for k, want := range map[string]string{store.PollIntervalKey: "", store.RefreshIntervalKey: "-refresh", store.DiscoverIntervalKey: "", store.StaleAfterKey: "-stale-after", store.StaleAfterWallKey: "-stale-after"} {
		if got := settings[k].FixedBy; got != want {
			t.Errorf("%s fixed by %q, want %q", k, got, want)
		}
	}
}

// A poll interval given as 0 is never, as watch -poll 0 is, where the
// server takes 0 for its default: the Cube is asked for no device list
// over a window in which a poll of the default would have come, and the
// settings say 0 in effect, fixed by -poll, beside the setting's own
// value, which keeps its range.
func TestOpenPollNever(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	fc, cubeAddr := cubewatch.Start(t)
	lines := cubewatch.Lines(fc)
	ctx := context.Background()
	data := t.TempDir()
	st := storekit.Open(t, data)
	if _, err := st.AddCube(ctx, store.Cube{Serial: "KEQ0000100", Configured: true, Address: cubeAddr, Source: store.SourceUI}, 0); err != nil {
		t.Fatal(err)
	}
	st.Close()
	zero := time.Duration(0)
	inst, err := Open(ctx, Config{Listen: "127.0.0.1:0", DataDir: data, Proxies: []string{"off"},
		PollInterval: &zero, RefreshInterval: &never, DiscoverInterval: &never, Logger: serverLog(t)})
	if err != nil {
		t.Fatal(err)
	}
	stop := runInstance(t, inst)
	base := "http://" + inst.Addr()
	waitForCube(t, base)
	connected := time.Now()
	var settings map[string]struct {
		Value    string `json:"value"`
		InEffect string `json:"in_effect"`
		FixedBy  string `json:"fixed_by"`
	}
	getJSON(t, base+"/api/v1/settings", &settings)
	if p := settings[store.PollIntervalKey]; p.Value != "10s" || p.InEffect != "0" || p.FixedBy != "-poll" {
		t.Fatalf("poll_interval %+v, want the value 10s, 0 in effect, fixed by -poll", p)
	}
	// The window outlasts a poll of the default from the connect on; a
	// poll's l: would come within it.
	window := server.DefaultPollInterval + 2*time.Second
	lines.Never(t, 0, "an l: line, a poll", cubewatch.Type('l'), func() bool { return time.Since(connected) > window },
		testkit.For(2*window))
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

// fakeAnnounce replaces the responder for the test: it records the
// service, fails with err where that is set, and says that an interface
// has joined at once, or, where the test gives joined, once it closes it.
// The look at the LAN for Home Assistant finds one installation, and one
// without a valid id.
func fakeAnnounce(t *testing.T, err error, joined chan struct{}) (got chan announce.Service, stopped chan struct{}) {
	t.Helper()
	testkit.Swapping(t)
	got, stopped = make(chan announce.Service, 1), make(chan struct{})
	if joined == nil {
		joined = make(chan struct{})
		close(joined)
	}
	oldBrowse := browseHomeAssistant
	browseHomeAssistant = func(context.Context, time.Duration, ...net.IP) ([]announce.HomeAssistant, error) {
		return []announce.HomeAssistant{
			{Name: "Casa Esempio", From: net.IPv4(192, 0, 2, 20), Port: 8123, UUID: "0123456789abcdef0123456789abcdef", Location: "Casa Esempio", Version: "2026.11.1", InternalURL: "http://192.0.2.20:8123"},
			{Name: "old", From: net.IPv4(192, 0, 2, 21), UUID: "not-an-id"},
		}, nil
	}
	t.Cleanup(func() { browseHomeAssistant = oldBrowse })
	old := startAnnounce
	startAnnounce = func(ctx context.Context, svc announce.Service, log *slog.Logger) (<-chan struct{}, func(), error) {
		got <- svc
		if err != nil {
			return nil, nil, err
		}
		return joined, func() { <-ctx.Done(); close(stopped) }, nil
	}
	t.Cleanup(func() { startAnnounce = old })
	return got, stopped
}

// With Config.Announce on, Run announces the server once it listens,
// with its port, node, version and name, and waits for the goodbye when
// it stops.
func TestRunAnnounces(t *testing.T) {
	clearCubeEnv(t)
	got, stopped := fakeAnnounce(t, nil, nil)
	logger, logs := testkit.FailureLog(t, nil)
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", DataDir: t.TempDir(), Proxies: []string{"off"}, DiscoverInterval: &never,
		Announce: Announce{On: true, Name: "box.example.lan", Version: "v0.12.0"}, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	stop := runInstance(t, inst)
	svc := <-got
	_, port, _ := net.SplitHostPort(inst.Addr())
	if svc.Instance != "box.example.lan" || fmt.Sprint(svc.Port) != port || svc.Node != inst.Store().NodeID() || svc.Version != "v0.12.0" || svc.Fingerprint == nil || svc.Fingerprint() != inst.src.Box().Status().Fingerprint ||
		svc.Location != "box.example.lan" || svc.URL == nil || svc.URL() != "" || svc.Registration == nil || !svc.Registration() {
		t.Fatalf("service %+v", svc)
	}
	// reg follows the setting at each answer.
	if err := inst.Store().SetSetting(context.Background(), store.IntegrationRequestsKey, false); err != nil {
		t.Fatal(err)
	}
	if svc.Registration() {
		t.Fatal("reg=1 with the requests off")
	}
	// The Home Assistant installations seen, the one without an id left
	// out.
	if found, err := findIntegrations(context.Background()); err != nil || len(found) != 1 || found[0].InstanceID != "0123456789abcdef0123456789abcdef" ||
		found[0].Kind != store.KindHomeAssistant || found[0].Address != "192.0.2.20" || found[0].URL != "http://192.0.2.20:8123" {
		t.Fatalf("found %+v %v", found, err)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("Run returned before the announcement stopped")
	}
	logs.Has(t, 0, "the announcement", testkit.Msg("announced on the LAN", "source", "system", "service", "_massimo._tcp", "name", "box", "port", port))
}

// A responder that cannot start is a warning, and the server serves
// unannounced; without a store nothing is announced.
func TestRunUnannouncedWarns(t *testing.T) {
	clearCubeEnv(t)
	got, _ := fakeAnnounce(t, errors.New("no mDNS socket"), nil)
	logger, logs := testkit.FailureLog(t, nil)
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", DataDir: t.TempDir(), Proxies: []string{"off"}, DiscoverInterval: &never,
		Announce: Announce{On: true}, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	stop := runInstance(t, inst)
	<-got
	var h map[string]any
	getJSON(t, "http://"+inst.Addr()+"/healthz", &h)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	logs.Has(t, 0, "the warning that nothing was announced", testkit.MsgAt(slog.LevelWarn, "not announced on the LAN", "source", "system", "error", "no mDNS socket"))

	logger, logs = testkit.FailureLog(t, nil)
	inst, err = Open(context.Background(), Config{Listen: "127.0.0.1:0", Addr: "127.0.0.1:1", Proxies: []string{"off"}, DiscoverInterval: &never,
		Announce: Announce{On: true}, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	if err := runInstance(t, inst)(); err != nil {
		t.Fatal(err)
	}
	select {
	case svc := <-got:
		t.Fatalf("announced without a store: %+v", svc)
	default:
	}
	logs.Has(t, 0, "no announcement without a store", testkit.Msg("not announced on the LAN", "source", "system", "reason", "no store (-addr), so no node"))
}

// A server that starts before an interface takes the announcement, as
// before the network is up, warns once, and says that it is announced
// once one does.
func TestRunAnnouncesLater(t *testing.T) {
	clearCubeEnv(t)
	joined := make(chan struct{})
	got, stopped := fakeAnnounce(t, nil, joined)
	logger, logs := testkit.FailureLog(t, nil)
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", DataDir: t.TempDir(), Proxies: []string{"off"}, DiscoverInterval: &never,
		Announce: Announce{On: true, Name: "box.example.lan"}, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	stop := runInstance(t, inst)
	<-got
	warned := testkit.MsgAt(slog.LevelWarn, "not announced on the LAN", "source", "system", "error", announce.ErrNoInterface.Error(), "retry", "until an interface joins")
	announced := testkit.Msg("announced on the LAN", "source", "system", "name", "box")
	logs.Await(t, 0, "the warning that nothing is announced yet", warned)
	logs.HasNot(t, 0, "an announcement before an interface joined", announced)
	close(joined)
	logs.Await(t, 0, "the announcement", announced)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("Run returned before the announcement stopped")
	}
	if w, a := logs.Count(0, warned), logs.Count(0, announced); w != 1 || a != 1 {
		t.Errorf("%d warnings and %d announcements, want one of each", w, a)
	}
}

// A server stopped before any interface took the announcement stops it
// without waiting for one.
func TestRunStopsUnannounced(t *testing.T) {
	clearCubeEnv(t)
	got, stopped := fakeAnnounce(t, nil, make(chan struct{}))
	logger, logs := testkit.FailureLog(t, nil)
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", DataDir: t.TempDir(), Proxies: []string{"off"}, DiscoverInterval: &never,
		Announce: Announce{On: true}, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	stop := runInstance(t, inst)
	<-got
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("Run returned before the announcement stopped")
	}
	logs.HasNot(t, 0, "an announcement with no interface", testkit.Msg("announced on the LAN"))
}

// postDiscover asks for a search and gives the answer's status and found
// Cubes' serials.
func postDiscover(t *testing.T, base string) (int, []string) {
	t.Helper()
	resp, text := testkit.Request(t, base, http.MethodPost, "/api/v1/cubes/discover", "", "", testkit.Raw())
	var out struct {
		Found []struct {
			Serial string `json:"serial"`
		} `json:"found"`
	}
	if resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			t.Fatal(err)
		}
	}
	var serials []string
	for _, f := range out.Found {
		serials = append(serials, f.Serial)
	}
	return resp.StatusCode, serials
}

// Config.DiscoveryListen is the discovery socket's address: held by
// another socket, a search answers 503 however free UDP 23272 is; once
// it is free, the search finds the fake Cube that DiscoveryTargets asks,
// which answers to that address within the search's wait: 200 ms,
// scaled, the deadline for its answer.
func TestOpenDiscoveryListen(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	held, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	responder, err := fakecube.StartDiscovery("127.0.0.1:0", "KEQ0000000", 0x0a0b0c)
	if err != nil {
		t.Fatal(err)
	}
	defer responder.Close()
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", Addr: cubewatch.Address(t), DataDir: t.TempDir(), Proxies: []string{"off"},
		RefreshInterval: &never, DiscoverInterval: &never, DiscoveryTargets: []string{responder.Addr()}, DiscoveryListen: held.LocalAddr().String(),
		discoveryWait: testkit.Scale(200 * time.Millisecond), Logger: serverLog(t)})
	if err != nil {
		t.Fatal(err)
	}
	stop := runInstance(t, inst)
	base := "http://" + inst.Addr()
	if code, found := postDiscover(t, base); code != http.StatusServiceUnavailable {
		t.Fatalf("a search with the address held: %d %v, want 503", code, found)
	}
	held.Close()
	if code, found := postDiscover(t, base); code != http.StatusOK || len(found) != 1 || found[0] != "KEQ0000000" {
		t.Fatalf("a search with the address free: %d %v", code, found)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

// The setting announce decides where neither -announce nor
// MASSIMO_ANNOUNCE did: on, off, or auto by the listener's address; a
// value that is none of them is auto, with a line in the log.
func TestAnnounceSetting(t *testing.T) {
	t.Parallel()
	st := storekit.Open(t, t.TempDir())
	ctx := context.Background()
	logger, logs := testkit.FailureLog(t, nil)
	for _, c := range []struct {
		value, listen string
		want          bool
	}{
		{"", "127.0.0.1:8099", false}, {"", "0.0.0.0:8099", true}, {"", "localhost:8099", false},
		{"auto", ":8099", true}, {"on", "127.0.0.1:8099", true}, {"off", "0.0.0.0:8099", false}, {"sometimes", "[::1]:8099", false},
	} {
		if c.value == "" {
			st.DeleteSetting(ctx, store.AnnounceKey)
		} else if err := st.SetSetting(ctx, store.AnnounceKey, c.value); err != nil {
			t.Fatal(err)
		}
		if got := announceSetting(ctx, st, c.listen, logger); got != c.want {
			t.Errorf("%q on %s: %v, want %v", c.value, c.listen, got, c.want)
		}
	}
	logs.Has(t, 0, "the bad setting ignored", testkit.Msg("setting ignored", "key", "announce", "value", "sometimes"))
	if announceSetting(ctx, nil, "0.0.0.0:8099", logger) != true {
		t.Fatal("without a store: auto")
	}
}

// With Announce.Auto, a server on the loopback announces itself where the
// setting says on, and the settings show it in effect.
func TestRunAnnouncesBySetting(t *testing.T) {
	clearCubeEnv(t)
	got, _ := fakeAnnounce(t, nil, nil)
	dir := t.TempDir()
	st := storekit.Open(t, dir)
	if err := st.SetSetting(context.Background(), store.AnnounceKey, "on"); err != nil {
		t.Fatal(err)
	}
	st.Close()
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", DataDir: dir, Proxies: []string{"off"}, DiscoverInterval: &never,
		Announce: Announce{Auto: true}, Logger: serverLog(t)})
	if err != nil {
		t.Fatal(err)
	}
	stop := runInstance(t, inst)
	select {
	case <-got:
	case <-time.After(testkit.Scale(5 * time.Second)):
		t.Fatal("not announced with the setting on")
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

// A server on the loopback whose setting announce is auto does not look
// for Home Assistant on the LAN, and its found answer gives the loopback
// as the reason (AP LookReason).
func TestOpenNotLookingOnTheLoopback(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", DataDir: t.TempDir(), Proxies: []string{"off"}, DiscoverInterval: &never,
		Announce: Announce{Auto: true}, Logger: serverLog(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer inst.Close()
	ts := httptest.NewServer(inst.Server().Handler())
	defer ts.Close()
	var found struct {
		Looks    bool `json:"looks"`
		Announce struct {
			Why string `json:"why"`
		} `json:"announce"`
	}
	getJSON(t, ts.URL+"/api/v1/integrations/found", &found)
	if found.Looks || found.Announce.Why != "loopback" {
		t.Errorf("found %+v, want not looking for the loopback", found)
	}
}

// A clean stop takes the automatic backup of a change pending before the
// store closes (AP BackupWatch v1.0, Block 1; docs/store.md section 9
// (e)): a room renamed after a backup by hand, with no look of the
// automatic backup since, is in massimo.db once Run has returned.
func TestStopTakesThePendingBackup(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	ctx := context.Background()
	data := t.TempDir()
	st := storekit.Open(t, data)
	if _, err := st.AddCube(ctx, store.Cube{Serial: "KEQ0000100", Configured: true, Address: cubewatch.Address(t), Source: store.SourceUI}, 0); err != nil {
		t.Fatal(err)
	}
	st.Close()
	inst, err := Open(ctx, Config{Listen: "127.0.0.1:0", DataDir: data, Version: "massimo test", Proxies: []string{"off"},
		RefreshInterval: &never, DiscoverInterval: &never, Logger: serverLog(t)})
	if err != nil {
		t.Fatal(err)
	}
	stop := runInstance(t, inst)
	base := "http://" + inst.Addr()
	waitForCube(t, base)
	send := func(method, path, body string, want int) {
		t.Helper()
		resp, _ := testkit.Request(t, base, method, path, "", body, testkit.WithoutToken())
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %s", method, path, resp.Status)
		}
	}
	send("POST", "/api/v1/cubes/KEQ0000100/backups", "", http.StatusCreated)
	send("PUT", "/api/v1/cubes/KEQ0000100/rooms/6", `{"name":"Renamed"}`, http.StatusOK)
	roomName := func(f *backup.File) string {
		for _, r := range f.Rooms {
			if r.ID == 6 {
				return r.Name
			}
		}
		return ""
	}
	if !testkit.Within(5*time.Second, func() bool {
		_, text, err := testkit.TryRequest(base, http.MethodGet, "/api/v1/cubes/KEQ0000100/backup", "", "", testkit.Raw())
		if err != nil {
			return false
		}
		f, err := backup.Unmarshal([]byte(text), false)
		return err == nil && roomName(f) == "Renamed"
	}) {
		t.Fatal("the rename never reached the Cube's configuration")
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}

	st = storekit.Open(t, data)
	row, _, _ := st.Cube(ctx, "KEQ0000100")
	list, err := st.Backups(ctx, row.ID)
	if err != nil || len(list) != 2 || list[0].Reason != store.ReasonAuto || list[1].Reason != store.ReasonManual {
		t.Fatalf("the backups after the stop: %+v %v", list, err)
	}
	body, _, err := st.BackupBody(ctx, row.ID, list[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if f, err := backup.Unmarshal(body, false); err != nil || roomName(f) != "Renamed" {
		t.Fatalf("the stop's backup is not of the change (%v)", err)
	}
	if p, ok, err := st.BackupPending(ctx, row.ID); ok || err != nil {
		t.Fatalf("windows kept after the stop's backup: %+v %v", p, err)
	}
}

// An open server answers MASSIMO_ALLOWED_HOSTS and the host of
// MASSIMO_PUBLIC_URL, the name the announcement gives the clients.
func TestAllowedHosts(t *testing.T) {
	t.Parallel()
	cfg := Config{AllowedHosts: "alias.lan, Box.Example.net", Announce: Announce{PublicURL: "https://Heizung.example.org:8443/massimo"}}
	got := allowedHosts(cfg)
	want := []string{"alias.lan", "box.example.net", "heizung.example.org"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := allowedHosts(Config{Announce: Announce{PublicURL: "not a URL"}}); len(got) != 0 {
		t.Errorf("a public URL without a host: %q", got)
	}
}

// An open server answers the machine's real host name, which
// os.Hostname reads (internal/server's tests give it a fixed one),
// exactly and its first label under a private suffix, and the host of
// MASSIMO_PUBLIC_URL; it refuses another name, and the first label
// under a domain of the page's.
func TestOpenServerAnswersTheMachineName(t *testing.T) {
	t.Parallel()
	h, err := os.Hostname()
	first, _, _ := strings.Cut(strings.ToLower(h), ".")
	if err != nil || first == "" || first == "localhost" {
		t.Skipf("no host name with a first label of its own: %q %v", h, err)
	}
	srv := server.New(server.Options{Store: storekit.Open(t, ""), Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		AllowedHosts: allowedHosts(Config{Announce: Announce{PublicURL: "https://heizung.example.org/"}})})
	for host, want := range map[string]int{
		first + ".lan:8099": 200, h: 200, "heizung.example.org": 200,
		"attacker.example:8099": 403, first + "evil.example": 403, first + ".attacker.example": 403,
	} {
		req := httptest.NewRequest("GET", "/api/v1/cubes", nil)
		req.Host = host
		req.RemoteAddr = "192.168.1.20:5000"
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s: %d %s, want %d", host, rec.Code, rec.Body.String(), want)
		}
	}
}

// heldBox is the box's certificate, whose check waits at the gate.
type heldBox struct {
	certs.Source
	gate *testkit.Gate
}

func (h heldBox) Check(time.Time) { h.gate.Pass() }

// Run returns only once a check of the box's certificate under way has
// ended: the check writes into the data directory, which the caller may
// remove once Run has returned.
func TestRunWaitsForTheCertificateCheck(t *testing.T) {
	t.Parallel()
	noCubeEnv(t)
	inst, err := Open(context.Background(), Config{Listen: "127.0.0.1:0", DataDir: t.TempDir(), Proxies: []string{"off"}, DiscoverInterval: &never, Logger: serverLog(t)})
	if err != nil {
		t.Fatal(err)
	}
	var gate testkit.Gate
	release := gate.Hold()
	inst.src = certs.NewByName(heldBox{inst.src.Box(), &gate}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- inst.Run(ctx) }()
	t.Cleanup(func() {
		release()
		cancel()
	})
	gate.Held(t, "the first check of the box's certificate")
	cancel()
	// Nothing says that Run goes on to wait; what must not come is its
	// return.
	select {
	case err := <-done:
		t.Fatalf("Run returned (%v) with the check of the box's certificate under way", err)
	case <-time.After(testkit.Scale(time.Second)):
	}
	release()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(testkit.Scale(20 * time.Second)):
		t.Fatal("Run did not return")
	}
}
