// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/view"
)

// getJSON reads path with a GET, with the token's header only where token
// is not "" and no content type, through testkit.Request; the body of a
// 200 is decoded into v, where v is not nil, and the status comes back.
func getJSON(t *testing.T, ts *httptest.Server, token, path string, v any) int {
	t.Helper()
	opts := []testkit.RequestOption{testkit.WithoutContentType(), testkit.WithoutEmptyToken()}
	resp, text := testkit.Request(t, ts.URL, "GET", path, token, "", opts...)
	if v != nil && resp.StatusCode == 200 {
		if err := json.NewDecoder(strings.NewReader(text)).Decode(v); err != nil {
			t.Fatal(err)
		}
	}
	return resp.StatusCode
}

// A Cube's summary says when its clock was read, at the greeting, so that
// a client can move the clock on.
func TestCubeTimeAt(t *testing.T) {
	t.Parallel()
	before := time.Now()
	ts := startServer(t).ts
	var c cubeView
	if getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100", &c) != 200 || c.CubeTime == "" {
		t.Fatalf("cube %+v", c)
	}
	if c.CubeTimeAt == nil {
		t.Fatalf("cube %+v without cube_time_at", c)
	}
	testkit.Between(t, "cube_time_at, the greeting's time", *c.CubeTimeAt, before, time.Now(), 0)
}

func TestServerReadsAndSetpoints(t *testing.T) {
	t.Parallel()
	rg := startServer(t)
	fc, ts, s := rg.fc, rg.ts, rg.s
	received := cubewatch.Lines(fc)
	var c cubeView
	if getJSON(t, ts, "", "/api/v1/cubes/keq0000100", &c) != 200 || c.Rooms != 6 || c.Devices != 6 || c.Firmware != "1.1.3" || len(c.RoomList) != 6 {
		t.Fatalf("cube %+v", c)
	}
	var devs []view.Device
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices?devices=real", &devs)
	if len(devs) != 6 || devs[0].Name == "" {
		t.Fatalf("devices %+v", devs)
	}
	var rooms []view.Room
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/rooms", &rooms)
	if len(rooms) != 6 {
		t.Fatalf("rooms %+v", rooms)
	}
	for _, r := range rooms {
		for _, d := range r.Devices {
			if d.Reported != (d.State != nil) || (!d.Reported && r.Ready) {
				t.Fatalf("room %d ready=%v device %+v", r.ID, r.Ready, d)
			}
		}
	}
	var d deviceDetail
	if getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices/0a010d", &d) != 200 || d.Thermostat == nil || d.Thermostat.ComfortTemp != 21.5 || d.RoomID != 6 {
		t.Fatalf("device %+v", d)
	}
	if getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices/abcdef", nil) != 404 {
		t.Fatal("unknown device not 404")
	}
	// Setpoint on a device, then on a room.
	for _, c := range []struct{ path, body, want string }{
		{"/api/v1/cubes/KEQ0000100/devices/0a010d/setpoint", `{"mode":"manual","temp":21.5}`, "s:AARAAAAACgENBms="},
		{"/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`, "s:AARAAAAACgENBgA="},
	} {
		code, res := do(t, ts, "PUT", c.path, c.body)
		if code != 200 || res["ok"] != true {
			t.Fatalf("%s: %d %v", c.path, code, res)
		}
		got := cubewatch.Strings(received.Since(0, cubewatch.Type('s')))
		if got[len(got)-1] != c.want {
			t.Fatalf("%s sent %v, want last %s", c.path, got, c.want)
		}
	}
	// Key lock: wakeup of the room, then radiogram 0x80 to the device.
	if code, _ := do(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a010d/lock", `{"locked":false}`); code != 200 {
		t.Fatalf("lock: %d", code)
	}
	lines := cubewatch.Strings(received.Since(0, cubewatch.Except('l')))
	if n := len(lines); n < 2 || lines[n-1] != "s:AACAAAAACgENAAA=" || !strings.HasPrefix(lines[n-2], "z:1e,G,06") {
		t.Fatalf("lock sent %v", lines)
	}
	// Deleting rooms: occupied ones are refused, unknown ones are 404,
	// an empty one goes to the cube as a metadata write.
	for _, c := range []struct {
		path string
		want int
	}{{"/api/v1/cubes/KEQ0000100/rooms/6", 409}, {"/api/v1/cubes/KEQ0000100/rooms/42", 404}} {
		if code, _ := do(t, ts, "DELETE", c.path, ""); code != c.want {
			t.Fatalf("DELETE %s: %d, want %d", c.path, code, c.want)
		}
	}
	rt := s.cubes["keq0000100"]
	withRoom := *rt.client.Snapshot().Metadata()
	withRoom.Rooms = append(append([]cube.RoomMeta(nil), withRoom.Rooms...), cube.RoomMeta{ID: 7, Name: "Empty"})
	cmds, _ := cube.WriteMetadataCommands(&withRoom)
	_, data, _ := strings.Cut(cmds[0].Data, ",")
	rt.client.ApplyLocal(cube.Message{Type: 'M', Data: "00,01," + data})
	before := received.Mark()
	code, _ := do(t, ts, "DELETE", "/api/v1/cubes/KEQ0000100/rooms/7", "")
	if n := received.Count(before, cubewatch.Type('m')); code != 200 || n != 1 || len(rt.client.Snapshot().Metadata().Rooms) != 6 {
		t.Fatalf("DELETE empty room: %d, %d m lines, rooms %d", code, n, len(rt.client.Snapshot().Metadata().Rooms))
	}
	// Bad requests.
	if code, _ := do(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a010d/setpoint", `{"mode":"turbo"}`); code != 400 {
		t.Fatalf("an unknown mode accepted: %d", code)
	}
	// Backup download.
	code, text := callAPI(t, ts, "GET", "/api/v1/cubes/KEQ0000100/backup?format=yaml", "", "")
	head := text[:min(len(text), 200)]
	if code != 200 || !strings.Contains(head, "serial: KEQ0000100") {
		t.Fatalf("backup %d %q", code, head)
	}
}

func TestServerToken(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withOptions(Options{Token: "secret"})).ts
	if getJSON(t, ts, "", "/api/v1/cubes", nil) != 401 {
		t.Fatal("no token accepted")
	}
	if getJSON(t, ts, "wrong", "/api/v1/cubes", nil) != 401 {
		t.Fatal("wrong token accepted")
	}
	if getJSON(t, ts, "", "/healthz", nil) != 200 {
		t.Fatal("healthz needs a token")
	}
}

func TestHealthzStarted(t *testing.T) {
	t.Parallel()
	before := time.Now()
	ts := startServer(t, withOptions(Options{Token: "secret"})).ts
	var h struct {
		OK        bool      `json:"ok"`
		StartedAt time.Time `json:"started_at"`
	}
	if code := getJSON(t, ts, "", "/healthz", &h); code != 200 {
		t.Fatalf("healthz: %d", code)
	}
	if !h.OK {
		t.Fatalf("healthz %+v, want ok", h)
	}
	testkit.Between(t, "started_at", h.StartedAt, before, time.Now(), 0)
}

// The setting auth.password_reveal (AP MobileApp, D84-A): on by default,
// a switch written as the others are, by a holder of settings alone, and
// said by GET /healthz to anyone, before a sign-in, as the web UI's
// sign-in card reads it; a server without a store says on.
func TestPasswordReveal(t *testing.T) {
	t.Parallel()
	healthz := func(ts *httptest.Server) any {
		t.Helper()
		var h map[string]any
		if code := getJSON(t, ts, "", "/healthz", &h); code != 200 {
			t.Fatalf("healthz: %d", code)
		}
		return h["password_reveal"]
	}
	if v := healthz(startServer(t, withOptions(Options{Token: "secret"})).ts); v != true {
		t.Errorf("without a store, healthz says %v", v)
	}
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts := r.ts
	setting := func() settingView {
		t.Helper()
		_, body := callAPI(t, ts, "GET", "/api/v1/settings", "secret", "")
		var all map[string]settingView
		if err := json.Unmarshal([]byte(body), &all); err != nil {
			t.Fatalf("settings: %v %s", err, body)
		}
		return all[store.PasswordRevealKey]
	}
	if v := setting(); v.Value != "true" || v.Default != "true" || v.Set || v.InEffect != "true" || v.Applies != "now" {
		t.Fatalf("the default: %+v", v)
	}
	if v := healthz(ts); v != true {
		t.Errorf("by default, healthz says %v", v)
	}
	viewer := userToken(t, r.s.opts.Store, "vera", store.RoleViewer)
	if code, _ := callAPI(t, ts, "PUT", "/api/v1/settings", viewer, `{"`+store.PasswordRevealKey+`":false}`); code != 403 {
		t.Errorf("a viewer writes it: %d", code)
	}
	for _, bad := range []string{`"no"`, `1`, `"false"`} {
		if code, _ := callAPI(t, ts, "PUT", "/api/v1/settings", "secret", `{"`+store.PasswordRevealKey+`":`+bad+`}`); code != 400 {
			t.Errorf("%s: %d", bad, code)
		}
	}
	if code, body := callAPI(t, ts, "PUT", "/api/v1/settings", "secret", `{"`+store.PasswordRevealKey+`":false}`); code != 200 || setting().Value != "false" {
		t.Fatalf("off: %d %s", code, body)
	}
	if v := healthz(ts); v != false {
		t.Errorf("switched off, healthz says %v", v)
	}
	callAPI(t, ts, "PUT", "/api/v1/settings", "secret", `{"`+store.PasswordRevealKey+`":null}`)
	if v := setting(); v.Set || v.Value != "true" || healthz(ts) != true {
		t.Errorf("back to the default: %+v", v)
	}
}

func TestPeriodicRefreshReconnects(t *testing.T) {
	t.Parallel()
	fc := startServer(t, withOptions(Options{RefreshInterval: 50 * time.Millisecond})).fc
	testkit.Within(5*time.Second, func() bool { return fc.Connections() >= 3 })
	if fc.Connections() < 3 {
		t.Fatalf("connections %d", fc.Connections())
	}
}

func TestDeviceValueTimes(t *testing.T) {
	t.Parallel()
	greeting := recorded(t)
	// 0a010d reports in the greeting: manual, 21 °C, valve 30 %.
	l := &greeting[len(greeting)-1]
	raw, _ := base64.StdEncoding.DecodeString(l.Data)
	copy(raw, []byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, 0x12, 0x01, 30, 42, 0, 0, 0})
	l.Data = base64.StdEncoding.EncodeToString(raw)
	before := time.Now()
	ts := startServer(t, withGreeting(greeting)).ts
	var c cubeView
	testkit.Within(5*time.Second, func() bool {
		getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100", &c)
		return c.Connected
	})
	if !c.Connected {
		t.Fatalf("cube %+v", c)
	}
	testkit.Between(t, "observed_since", c.ObservedSince, before, time.Now(), 0)
	var d map[string]any
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices/0a010d", &d)
	rec, _ := d["received"].(map[string]any)
	if d["last_seen"] == nil || rec["setpoint"] == nil || rec["valve_pct"] == nil || d["stale"] != nil {
		t.Fatalf("device %v", d)
	}
	var u map[string]any
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices/0a010a", &u)
	if _, ok := u["last_seen"]; ok || u["rf_address"] != "0a010a" {
		t.Fatalf("unreported device has times: %v", u)
	}
}

// fakeSource stands in for a certificate source: what the server does
// with one (the HSTS header, /healthz) is tested over httptest's plain
// listener, so no certificate is ever served.
type fakeSource struct{ st certs.Status }

func (f fakeSource) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return nil, errors.New("not served in the test")
}

func (f fakeSource) Status() certs.Status { return f.st }

// statementSource is a fakeSource with hand-over statements, as the box
// certificate's source is.
type statementSource struct {
	fakeSource
	list []certs.Statement
}

func (s statementSource) Statements() []certs.Statement { return s.list }

// showing serves s as a connection that showed a certificate would, the
// public one or the box's own, described as st (certs.ShownFrom).
func showing(t *testing.T, s *Server, public bool, st certs.Status) *httptest.Server {
	t.Helper()
	rec := &certs.Record{}
	rec.Set(certs.Shown{Public: public, Status: st})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Handler().ServeHTTP(w, r.WithContext(certs.WithRecord(r.Context(), rec)))
	}))
	// Not t.Cleanup: the finished test would keep ts, and the server behind
	// it with its store, as long as the binary runs (testkit.Cleanup).
	testkit.Cleanup(t, ts.Close)
	return ts
}

// The key statements are served without a sign-in, none where the source
// has none, and /healthz names the box CA's key.
func TestKeyStatements(t *testing.T) {
	t.Parallel()
	get := func(t *testing.T, o Options, path string) map[string]any {
		t.Helper()
		ts := startServer(t, withOptions(o)).ts
		var body map[string]any
		if code := getJSON(t, ts, "", path, &body); code != http.StatusOK {
			t.Fatalf("%s: %d", path, code)
		}
		return body
	}
	box := statementSource{fakeSource{certs.Status{Source: "self-signed", CAFingerprint: "SHA256:abc"}},
		[]certs.Statement{{Text: "massimo key statement v1", Signature: "c2ln", Certificate: "Y2VydA=="}}}
	o := Options{Token: "secret", TLS: box}
	list, _ := get(t, o, "/api/v1/key-statements")["statements"].([]any)
	if len(list) != 1 {
		t.Fatalf("statements %v", list)
	}
	if first, _ := list[0].(map[string]any); first["text"] != "massimo key statement v1" || first["signature"] != "c2ln" || first["certificate"] != "Y2VydA==" {
		t.Fatalf("statement %v", list[0])
	}
	_, text := testkit.Request(t, showing(t, startServer(t, withOptions(o)).s, false, box.Status()).URL, "GET", "/healthz", "", "", testkit.Raw())
	var health struct {
		TLS map[string]any `json:"tls"`
	}
	if err := json.NewDecoder(strings.NewReader(text)).Decode(&health); err != nil || health.TLS["ca_fingerprint"] != "SHA256:abc" {
		t.Errorf("healthz tls %v %v", health.TLS, err)
	}
	for name, o := range map[string]Options{"owner's files": {Token: "secret", TLS: fakeSource{certs.Status{Source: "files"}}}, "no TLS": {Token: "secret"}} {
		if list, ok := get(t, o, "/api/v1/key-statements")["statements"].([]any); !ok || len(list) != 0 {
			t.Errorf("%s: %v", name, list)
		}
	}
}

// A request through a reverse proxy, by what it adds or by the proxy's
// address, gets no key statements, which may carry an old certificate
// naming the box, and no "tls" from /healthz, which would describe the hop
// from the proxy to the box; the request direct gets both (D36-B).
func TestKeyStatementsAndHealthzNotThroughAProxy(t *testing.T) {
	t.Parallel()
	box := statementSource{fakeSource{certs.Status{Source: "self-signed", Names: []string{"nas", "nas.local", "192.168.1.20"}, CAFingerprint: "SHA256:abc"}},
		[]certs.Statement{{Text: "massimo key statement v1", Signature: "c2ln", Certificate: "Y2VydA=="}}}
	trusted, err := ParseTrustedProxies("127.0.0.1,::1")
	if err != nil {
		t.Fatal(err)
	}
	// ask reads both routes of a server whose connections show the box's own certificate
	ask := func(t *testing.T, o Options, headers map[string]string) (statements int, tls map[string]any) {
		t.Helper()
		ts := showing(t, startServer(t, withOptions(o)).s, false, box.Status())
		var ks keyStatementsView
		resp, text := testkit.Request(t, ts.URL, "GET", "/api/v1/key-statements", "", "", testkit.Raw(), testkit.WithHeaders(headers))
		if err := json.NewDecoder(strings.NewReader(text)).Decode(&ks); err != nil || resp.StatusCode != http.StatusOK || ks.Statements == nil {
			t.Fatalf("key-statements: %d %q %v", resp.StatusCode, text, err)
		}
		var health struct {
			TLS map[string]any `json:"tls"`
		}
		resp, text = testkit.Request(t, ts.URL, "GET", "/healthz", "", "", testkit.Raw(), testkit.WithHeaders(headers))
		if err := json.NewDecoder(strings.NewReader(text)).Decode(&health); err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("healthz: %d %q %v", resp.StatusCode, text, err)
		}
		return len(ks.Statements), health.TLS
	}
	if n, tls := ask(t, Options{Token: "secret", TLS: box}, nil); n != 1 || len(tls["names"].([]any)) != 3 {
		t.Errorf("direct: %d statements, tls %v", n, tls)
	}
	for _, h := range [][2]string{{"X-Forwarded-For", "192.0.2.10"}, {"Forwarded", "for=192.0.2.10"}, {"X-Forwarded-Proto", "https"}} {
		if n, tls := ask(t, Options{Token: "secret", TLS: box}, map[string]string{h[0]: h[1]}); n != 0 || tls != nil {
			t.Errorf("%s: %d statements, tls %v", h[0], n, tls)
		}
	}
	if n, tls := ask(t, Options{Token: "secret", TLS: box, TrustedProxies: trusted}, nil); n != 0 || tls != nil {
		t.Errorf("from a trusted proxy's address: %d statements, tls %v", n, tls)
	}
}

func TestHSTSAndHealthzTLS(t *testing.T) {
	t.Parallel()
	st := certs.Status{Source: "files", Names: []string{"massimo.example.net"}, NotAfter: time.Now().Add(24 * time.Hour).Truncate(time.Second), Fingerprint: "SHA256:00:11"}
	header := func(ts *httptest.Server, token, path string) (string, map[string]any) {
		t.Helper()
		opts := []testkit.RequestOption{testkit.WithoutContentType(), testkit.WithoutEmptyToken()}
		resp, text := testkit.Request(t, ts.URL, "GET", path, token, "", opts...)
		var body map[string]any
		json.NewDecoder(strings.NewReader(text)).Decode(&body)
		return resp.Header.Get("Strict-Transport-Security"), body
	}
	t.Run("a year", func(t *testing.T) {
		ts := showing(t, startServer(t, withOptions(Options{Token: "secret", TLS: fakeSource{st}, HSTSDays: 365})).s, true, st)
		h, body := header(ts, "", "/healthz")
		if h != "max-age=31536000" {
			t.Fatalf("HSTS %q", h)
		}
		tlsInfo, _ := body["tls"].(map[string]any)
		if tlsInfo["source"] != "files" || tlsInfo["fingerprint"] != "SHA256:00:11" || tlsInfo["self_signed"] != false {
			t.Fatalf("healthz tls %v", body["tls"])
		}
		if h, _ := header(ts, "secret", "/api/v1/cubes"); h != "max-age=31536000" {
			t.Fatalf("HSTS on the API %q", h)
		}
	})
	t.Run("cleared", func(t *testing.T) {
		ts := showing(t, startServer(t, withOptions(Options{TLS: fakeSource{st}, HSTSDays: 0})).s, true, st)
		if h, _ := header(ts, "", "/healthz"); h != "max-age=0" {
			t.Fatalf("HSTS %q", h)
		}
	})
	t.Run("the box's own certificate", func(t *testing.T) {
		box := certs.Status{Source: "self-signed", Fingerprint: "SHA256:22:33"}
		s := startServer(t, withOptions(Options{TLS: fakeSource{st}, HSTSDays: 365})).s
		h, body := header(showing(t, s, false, box), "", "/healthz")
		if h != "" {
			t.Fatalf("HSTS with the box's certificate %q", h)
		}
		if tlsInfo, _ := body["tls"].(map[string]any); tlsInfo["fingerprint"] != "SHA256:22:33" {
			t.Fatalf("healthz tls %v", body["tls"])
		}
	})
	t.Run("plain to a server with TLS", func(t *testing.T) {
		ts := startServer(t, withOptions(Options{TLS: fakeSource{st}, HSTSDays: 365})).ts
		h, body := header(ts, "", "/healthz")
		if _, ok := body["tls"]; ok || h != "" {
			t.Fatalf("a plain connection speaks of TLS: %q %v", h, body["tls"])
		}
	})
	t.Run("plain", func(t *testing.T) {
		ts := startServer(t).ts
		h, body := header(ts, "", "/healthz")
		if h != "" {
			t.Fatalf("HSTS without TLS %q", h)
		}
		if _, ok := body["tls"]; ok {
			t.Fatal("tls reported without TLS")
		}
	})
}

// TestLockoutBehindProxy counts failed token checks per client the proxy
// names, not per proxy, and the stream asks nginx not to buffer.
func TestLockoutBehindProxy(t *testing.T) {
	t.Parallel()
	proxies, _ := ParseTrustedProxies("127.0.0.1,::1")
	ts := startServer(t, withOptions(Options{Token: "secret", TrustedProxies: proxies, AuthFailures: 3})).ts
	try := func(client, token string) int {
		resp, _ := callWith(t, ts, "GET", "/api/v1/cubes", token, "", map[string]string{"X-Forwarded-For": client})
		return resp.StatusCode
	}
	for i := 0; i < 3; i++ {
		if try("192.0.2.10", "wrong") != 401 {
			t.Fatal("not 401")
		}
	}
	if try("192.0.2.10", "secret") != 429 {
		t.Fatal("the client that failed is not locked out")
	}
	if try("192.0.2.11", "secret") != 200 {
		t.Fatal("another client behind the same proxy locked out")
	}
	callAPI(t, ts, "GET", "/healthz", "", "")
	resp := send(t, "GET", ts.URL+"/api/v1/cubes/KEQ0000100/events", "secret")
	if resp.StatusCode != 200 || resp.Header.Get("X-Accel-Buffering") != "no" {
		t.Fatalf("stream: %d %q", resp.StatusCode, resp.Header.Get("X-Accel-Buffering"))
	}
}
