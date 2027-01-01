// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// The proxy switches (proxy_switch.go): the setting proxy.enabled and the
// Cube's proxy_enabled stop and start the Cube's listener, which runs
// only where both are on; a stopped listener is kept as a plan and
// starts again at its address, with its discovery serial.

// proxySwitchRig is a server with a stored Cube whose proxy is planned at addr,
// answering discovery with the serial KEQ0000999 at disc.
type proxySwitchRig struct {
	*rig
	ports *testkit.Ports
	addr  string // the proxy of KEQ0000100
	disc  string // the discovery socket
}

// switchedOptions are o with the proxy listener of KEQ0000100 planned at a
// free address, answering discovery with the serial KEQ0000999 at a free
// socket, and the ports that hold them.
func switchedOptions(t *testing.T, o Options) (Options, *testkit.Ports, string, string) {
	t.Helper()
	ports := &testkit.Ports{}
	addr := ports.Keep(t)
	disc := testkit.FreeUDPAddr(t)
	o.proxyRetry, o.DiscoveryAddr = quickRetry, disc
	o.Proxy = append(o.Proxy, ProxyListener{Serial: "KEQ0000100", Addr: addr, Discovery: true, DiscoverySerial: "KEQ0000999"})
	return o, ports, addr, disc
}

func startSwitched(t *testing.T, o Options, extra ...startOpt) proxySwitchRig {
	t.Helper()
	o, ports, addr, disc := switchedOptions(t, o)
	opts := append([]startOpt{stored(), withOptions(o), listenOn(ports)}, extra...)
	return proxySwitchRig{rig: startServer(t, opts...), ports: ports, addr: addr, disc: disc}
}

// listeningOf is the addresses the Cube serial's proxies listen on.
func (r proxySwitchRig) listeningOf(serial string) []string {
	r.t.Helper()
	rt := r.s.runtimeOfSerial(serial)
	if rt == nil {
		r.t.Fatalf("no runtime for %s", serial)
	}
	return r.s.proxyListening(rt)
}

// setting puts proxy.enabled, a JSON value.
func (r proxySwitchRig) setting(value string) {
	r.t.Helper()
	if code, out := do(r.t, r.ts, "PUT", "/api/v1/settings", `{"proxy.enabled":`+value+`}`); code != 200 {
		r.t.Fatalf("put proxy.enabled %s: %d %v", value, code, out)
	}
}

// cubeSwitch puts a Cube's proxy_enabled and returns the Cube as the PUT
// answers it.
func (r proxySwitchRig) cubeSwitch(serial string, on bool) map[string]any {
	r.t.Helper()
	body := `{"proxy_enabled":false}`
	if on {
		body = `{"proxy_enabled":true}`
	}
	code, out := do(r.t, r.ts, "PUT", "/api/v1/cubes/"+serial, body)
	if code != 200 {
		r.t.Fatalf("put %s %s: %d %v", serial, body, code, out)
	}
	return out
}

// proxies is GET /api/v1/system's cube_proxies by address.
func (r proxySwitchRig) proxies() map[string]proxyStatus {
	r.t.Helper()
	var sys systemView
	getJSON(r.t, r.ts, "", "/api/v1/system", &sys)
	out := map[string]proxyStatus{}
	for _, p := range sys.CubeProxies {
		out[p.Addr] = p
	}
	return out
}

// answersDiscovery reports whether the server's discovery socket answers
// a search with the serial of the proxy.
func (r proxySwitchRig) answersDiscovery() bool {
	r.t.Helper()
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		testkit.BindOrSkip(r.t, err)
	}
	defer pc.Close()
	dst, err := net.ResolveUDPAddr("udp4", r.disc)
	if err != nil {
		r.t.Fatal(err)
	}
	request := append([]byte("eQ3Max*\x00**********"), 'I')
	buf := make([]byte, 512)
	for range 3 {
		if _, err := pc.WriteTo(request, dst); err != nil {
			return false
		}
		pc.SetReadDeadline(time.Now().Add(testkit.Scale(300 * time.Millisecond)))
		if n, _, err := pc.ReadFrom(buf); err == nil && bytes.Contains(buf[:n], []byte("KEQ0000999")) {
			return true
		}
	}
	return false
}

func noneListening(t *testing.T, r proxySwitchRig, serial string) {
	t.Helper()
	testkit.Eventually(t, serial+"'s proxy to stop", func() bool { return len(r.listeningOf(serial)) == 0 })
}

func listeningAt(t *testing.T, r proxySwitchRig, serial string, addr string) {
	t.Helper()
	testkit.Eventually(t, serial+"'s proxy to listen at "+addr, func() bool {
		l := r.listeningOf(serial)
		return len(l) == 1 && l[0] == addr
	})
}

// The setting off stops the listener, frees its port, closes the clients
// it holds and takes it out of the discovery answers; the System info
// keeps it as stopped by the server. On starts it again at the same
// address with the same discovery serial.
func TestProxySwitchGlobalOffOn(t *testing.T) {
	t.Parallel()
	r := startSwitched(t, Options{})
	listeningAt(t, r, "KEQ0000100", r.addr)
	if !r.answersDiscovery() {
		t.Fatal("the proxy does not answer discovery before the switch")
	}
	conn, err := net.Dial("tcp", r.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	r.setting(`false`)
	noneListening(t, r, "KEQ0000100")
	// the client is cut: its read ends
	conn.SetReadDeadline(time.Now().Add(testkit.Scale(5 * time.Second)))
	buf := make([]byte, 4096)
	for {
		if _, err := conn.Read(buf); err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				t.Fatal("the client was not cut at the stop")
			}
			break
		}
	}
	if r.answersDiscovery() {
		t.Error("the proxy answers discovery while stopped")
	}
	p, ok := r.proxies()[r.addr]
	if !ok || p.Listening || p.StoppedBy != "server" || p.DiscoverySerial != "KEQ0000999" || p.Serial != "KEQ0000100" {
		t.Errorf("cube_proxies while off: %+v %v", p, ok)
	}
	_, cb := do(t, r.ts, "GET", "/api/v1/cubes/KEQ0000100", "")
	if cb["proxy_enabled"] != true || cb["proxy_stopped"] != "server" || cb["proxy_fixed_by"] != nil || cb["proxy_listening"] != nil {
		t.Errorf("the Cube while off: %v", cb)
	}
	_, all := do(t, r.ts, "GET", "/api/v1/settings", "")
	sv, _ := all["proxy.enabled"].(map[string]any)
	if sv["value"] != "false" || sv["in_effect"] != "false" || sv["default"] != "true" || sv["set"] != true || sv["fixed_by"] != nil {
		t.Errorf("the setting while off: %v", sv)
	}

	r.setting(`true`)
	listeningAt(t, r, "KEQ0000100", r.addr)
	greetingAt(t, r.addr)
	if !r.answersDiscovery() {
		t.Error("the proxy does not answer discovery again after the switch")
	}
	if p := r.proxies()[r.addr]; !p.Listening || p.StoppedBy != "" || p.DiscoverySerial != "KEQ0000999" {
		t.Errorf("cube_proxies after on: %+v", p)
	}
	_, cb = do(t, r.ts, "GET", "/api/v1/cubes/KEQ0000100", "")
	if cb["proxy_stopped"] != nil {
		t.Errorf("the Cube after on: %v", cb)
	}
	// null is the default, on
	r.setting(`false`)
	noneListening(t, r, "KEQ0000100")
	r.setting(`null`)
	listeningAt(t, r, "KEQ0000100", r.addr)
	if code, _ := do(t, r.ts, "PUT", "/api/v1/settings", `{"proxy.enabled":"no"}`); code != 400 {
		t.Errorf("a string: %d", code)
	}
}

// A Cube's own switch stops and starts its listener alone, at its address
// and with its discovery serial; the answers say why it is stopped.
func TestProxySwitchCubeOffOn(t *testing.T) {
	t.Parallel()
	r := startSwitched(t, Options{})
	listeningAt(t, r, "KEQ0000100", r.addr)

	out := r.cubeSwitch("KEQ0000100", false)
	if out["proxy_enabled"] != false || out["proxy_stopped"] != "cube" || out["proxy_listening"] != nil {
		t.Errorf("the PUT's answer: %v", out)
	}
	if r.answersDiscovery() {
		t.Error("the proxy is reachable after its Cube's switch went off")
	}
	if p := r.proxies()[r.addr]; p.Listening || p.StoppedBy != "cube" || p.DiscoverySerial != "KEQ0000999" {
		t.Errorf("cube_proxies: %+v", p)
	}
	_, all := do(t, r.ts, "GET", "/api/v1/settings", "")
	if sv, _ := all["proxy.enabled"].(map[string]any); sv["value"] != "true" || sv["in_effect"] != "true" {
		t.Errorf("the setting stays on: %v", sv)
	}
	// the change is audited as any field of the Cube
	if err := r.st.FlushEvents(context.Background()); err != nil {
		t.Fatal(err)
	}
	rows, err := r.st.AuditList(context.Background(), time.Time{}, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	audited := false
	for _, row := range rows {
		audited = audited || bytes.Contains(row.Detail, []byte("proxy_enabled"))
	}
	if !audited {
		t.Errorf("no audit row names proxy_enabled: %d rows", len(rows))
	}

	out = r.cubeSwitch("KEQ0000100", true)
	if out["proxy_enabled"] != true || out["proxy_stopped"] != nil {
		t.Errorf("the PUT's answer: %v", out)
	}
	listeningAt(t, r, "KEQ0000100", r.addr)
	greetingAt(t, r.addr)
	if !r.answersDiscovery() {
		t.Error("no discovery answer after the Cube's switch went on")
	}
}

// Two Cubes: one switch off leaves the other; a Cube switched on while
// the setting is off stays stopped; the setting on starts only the Cubes
// whose own switch is on.
func TestProxySwitchTwoCubes(t *testing.T) {
	t.Parallel()
	g2, err := fakecube.RoomsFixtureOf("KEQ0000300", 3)
	if err != nil {
		t.Fatal(err)
	}
	_, addr2 := cubewatch.Start(t, cubewatch.WithGreeting(g2))
	ports := &testkit.Ports{}
	a1, a3 := ports.Keep(t), ports.Keep(t)
	r := proxySwitchRig{rig: startServer(t, stored(), listenOn(ports), alsoCube(CubeConfig{Serial: "KEQ0000300", Addr: addr2}),
		withOptions(Options{proxyRetry: quickRetry, Proxy: []ProxyListener{{Serial: "KEQ0000100", Addr: a1}, {Serial: "KEQ0000300", Addr: a3}}})),
		ports: ports, addr: a1}
	testkit.Eventually(t, "the second Cube's runtime", func() bool { return r.s.runtimeOfSerial("KEQ0000300") != nil })
	listeningAt(t, r, "KEQ0000100", a1)
	listeningAt(t, r, "KEQ0000300", a3)

	r.cubeSwitch("KEQ0000100", false)
	noneListening(t, r, "KEQ0000100")
	if got := r.listeningOf("KEQ0000300"); len(got) != 1 || got[0] != a3 {
		t.Errorf("after the first Cube's switch the second listens at %v, want %s", got, a3)
	}
	r.setting(`false`)
	noneListening(t, r, "KEQ0000300")
	// on while the setting is off: still stopped, by the server
	out := r.cubeSwitch("KEQ0000100", true)
	if out["proxy_stopped"] != "server" || len(r.listeningOf("KEQ0000100")) != 0 {
		t.Errorf("a Cube on under the setting off: %v", out)
	}
	if ps := r.proxies(); ps[a1].StoppedBy != "server" || ps[a3].StoppedBy != "server" {
		t.Errorf("cube_proxies: %+v", ps)
	}
	r.cubeSwitch("KEQ0000300", false)
	r.setting(`true`)
	listeningAt(t, r, "KEQ0000100", a1)
	if got := r.listeningOf("KEQ0000300"); len(got) != 0 {
		t.Errorf("the setting on started a Cube whose switch is off: %v", got)
	}
	if ps := r.proxies(); ps[a3].StoppedBy != "cube" || ps[a3].Listening {
		t.Errorf("cube_proxies: %+v", ps[a3])
	}
	r.cubeSwitch("KEQ0000300", true)
	listeningAt(t, r, "KEQ0000300", a3)
}

// Where -proxy fixes the listeners both switches are stored and stop
// nothing; fixed_by and proxy_fixed_by name the flag, and the setting's
// in_effect says what runs, also under -proxy off.
func TestProxySwitchFixed(t *testing.T) {
	t.Parallel()
	r := startSwitched(t, Options{ProxyFixed: true})
	listeningAt(t, r, "KEQ0000100", r.addr)
	r.setting(`false`)
	out := r.cubeSwitch("KEQ0000100", false)
	if out["proxy_enabled"] != false || out["proxy_fixed_by"] != "-proxy" || out["proxy_stopped"] != nil {
		t.Errorf("the Cube under -proxy: %v", out)
	}
	_, all := do(t, r.ts, "GET", "/api/v1/settings", "")
	sv, _ := all["proxy.enabled"].(map[string]any)
	if sv["value"] != "false" || sv["in_effect"] != "true" || sv["fixed_by"] != "-proxy" {
		t.Errorf("the setting under -proxy: %v", sv)
	}
	if got := r.listeningOf("KEQ0000100"); len(got) != 1 || !r.answersDiscovery() {
		t.Errorf("-proxy's listener stopped: %v", got)
	}
	if p := r.proxies()[r.addr]; !p.Listening || p.StoppedBy != "" {
		t.Errorf("cube_proxies: %+v", p)
	}

	// -proxy off: no listeners; the setting shows false in effect
	off := startServer(t, stored(), withOptions(Options{ProxyFixed: true}))
	_, all = do(t, off.ts, "GET", "/api/v1/settings", "")
	sv, _ = all["proxy.enabled"].(map[string]any)
	if sv["value"] != "true" || sv["in_effect"] != "false" || sv["fixed_by"] != "-proxy" {
		t.Errorf("the setting under -proxy off: %v", sv)
	}
}

// A start with the setting off starts no listener, but keeps the plans:
// System info lists them as stopped, no discovery answers, and the
// setting on starts them at their addresses.
func TestProxySwitchStartWithTheSettingOff(t *testing.T) {
	t.Parallel()
	r := startSwitched(t, Options{}, beforeRun(func(s *Server) {
		if err := s.opts.Store.SetSettingBy(context.Background(), store.ProxyEnabledKey, false, 0); err != nil {
			t.Fatal(err)
		}
	}))
	if got := r.listeningOf("KEQ0000100"); len(got) != 0 || r.answersDiscovery() {
		t.Fatalf("a listener at the start with the setting off: %v", got)
	}
	if p, ok := r.proxies()[r.addr]; !ok || p.Listening || p.StoppedBy != "server" || p.DiscoverySerial != "KEQ0000999" {
		t.Errorf("cube_proxies: %+v %v", p, ok)
	}
	r.setting(`true`)
	listeningAt(t, r, "KEQ0000100", r.addr)
	if !r.answersDiscovery() {
		t.Error("no discovery answer after the setting went on")
	}
}

// A port another program takes while the listener is stopped is tried
// again when it is switched on, and listens once the port is free.
func TestProxySwitchPortTakenWhileStopped(t *testing.T) {
	t.Parallel()
	var taken atomic.Bool
	ports := &testkit.Ports{}
	addr := ports.Keep(t)
	listen := func(a string) (net.Listener, error) {
		if a == addr && taken.Load() {
			return nil, errors.New("listen tcp " + a + ": bind: address already in use")
		}
		return ports.Listen(a)
	}
	r := proxySwitchRig{rig: startServer(t, stored(), withOptions(Options{proxyRetry: quickRetry, ProxyListen: listen,
		Proxy: []ProxyListener{{Serial: "KEQ0000100", Addr: addr}}})), ports: ports, addr: addr}
	listeningAt(t, r, "KEQ0000100", addr)
	r.cubeSwitch("KEQ0000100", false)
	noneListening(t, r, "KEQ0000100")
	taken.Store(true)
	out := r.cubeSwitch("KEQ0000100", true)
	if out["proxy_stopped"] != nil {
		t.Errorf("a switched-on Cube is not stopped: %v", out)
	}
	testkit.Eventually(t, "the failing listener", func() bool {
		_, cb := do(t, r.ts, "GET", "/api/v1/cubes/KEQ0000100", "")
		f, _ := cb["proxy_failing"].([]any)
		return len(f) == 1
	})
	if got := r.listeningOf("KEQ0000100"); len(got) != 0 {
		t.Fatalf("listening on a taken port: %v", got)
	}
	taken.Store(false)
	listeningAt(t, r, "KEQ0000100", addr)
}

// A Cube removed after a switch stopped its listener leaves no plan, and
// the setting on starts nothing for it.
func TestProxySwitchRemoveCubeAfterAStop(t *testing.T) {
	t.Parallel()
	r := startSwitched(t, Options{})
	listeningAt(t, r, "KEQ0000100", r.addr)
	r.setting(`false`)
	noneListening(t, r, "KEQ0000100")
	if code, out := do(t, r.ts, "DELETE", "/api/v1/cubes/KEQ0000100", ""); code != 200 {
		t.Fatalf("delete: %d %v", code, out)
	}
	listens := r.ports.Listens(r.addr)
	r.s.proxyMu.Lock()
	plans := len(r.s.proxyPlans)
	r.s.proxyMu.Unlock()
	if plans != 0 {
		t.Errorf("%d plans left", plans)
	}
	if ps := r.proxies(); len(ps) != 0 {
		t.Errorf("cube_proxies: %+v", ps)
	}
	r.setting(`true`)
	if len(r.proxies()) != 0 || r.ports.Listens(r.addr) != listens {
		t.Errorf("a listener for a removed Cube: %+v", r.proxies())
	}
}

// A proxy address put while the listener is stopped changes its plan and
// starts nothing; on starts it at the new address.
func TestProxySwitchAddressPutWhileStopped(t *testing.T) {
	t.Parallel()
	r := startSwitched(t, Options{})
	listeningAt(t, r, "KEQ0000100", r.addr)
	for _, off := range []func(){func() { r.setting(`false`) }, func() { r.cubeSwitch("KEQ0000100", false) }} {
		off()
		noneListening(t, r, "KEQ0000100")
		next, was := r.ports.Keep(t), r.ports.Listens(r.addr)
		if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100", `{"proxy_address":"`+next+`"}`); code != 200 {
			t.Fatalf("put address: %d %v", code, out)
		}
		if r.ports.Listens(next) != 0 || r.ports.Listens(r.addr) != was || len(r.listeningOf("KEQ0000100")) != 0 {
			t.Fatalf("a listener started by an address put while stopped")
		}
		if p, ok := r.proxies()[next]; !ok || p.Listening || p.StoppedBy == "" {
			t.Errorf("cube_proxies at %s: %+v %v", next, p, ok)
		}
		if _, ok := r.proxies()[r.addr]; ok {
			t.Errorf("the old address is still planned: %+v", r.proxies())
		}
		r.setting(`true`)
		r.cubeSwitch("KEQ0000100", true)
		listeningAt(t, r, "KEQ0000100", next)
		r.addr = next
	}
}

// The setting is a bool setting: on by default, null resets, and the
// feature is named.
func TestProxySwitchSettingAndFeature(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	_, all := do(t, r.ts, "GET", "/api/v1/settings", "")
	sv, _ := all["proxy.enabled"].(map[string]any)
	if sv["value"] != "true" || sv["default"] != "true" || sv["set"] != false || sv["in_effect"] != "true" || sv["applies"] != "now" || sv["fixed_by"] != nil {
		t.Errorf("the default: %v", sv)
	}
	if got := featuresAt(t, r.ts)["proxy_switch"]; got != "1.0" {
		t.Errorf("the feature: %q", got)
	}
}

// A restore of the settings or the cubes scope, with no restart after it
// (the box cannot restart itself), applies the switches the backup holds:
// the setting stops every listener, a Cube's switch stops its own; and
// a restore of the switches turned on starts them again.
func TestProxySwitchRestoreAppliesTheSwitches(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	addr := ports.Keep(t)
	sb, keyFile := startSBWith(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC), func(o *Options) {
		o.proxyRetry, o.ProxyListen = quickRetry, ports.Listen
		o.Proxy = []ProxyListener{{Serial: "KEQ0000100", Addr: addr}}
	})
	r := sb.rig
	listening := func() int { return len(r.s.proxyListening(r.s.runtimeOfSerial("KEQ0000100"))) }
	testkit.Eventually(t, "the proxy to listen", func() bool { return listening() == 1 })
	backup := func() string {
		t.Helper()
		code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
		if code != 201 {
			t.Fatalf("a backup: %d %s", code, text)
		}
		var made struct {
			Backup struct {
				UUID string `json:"uuid"`
			} `json:"backup"`
		}
		json.Unmarshal([]byte(text), &made)
		return made.Backup.UUID
	}
	restore := func(id, scope string) {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"key_file": string(keyFile), "scopes": []string{scope}})
		if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+id+"/restore", "secret", string(b)); code != 200 {
			t.Fatalf("restore: %d %s", code, text)
		}
	}
	put := func(path, body string) {
		t.Helper()
		if code, text := callAPI(t, r.ts, "PUT", path, "secret", body); code != 200 {
			t.Fatalf("put %s %s: %d %s", path, body, code, text)
		}
	}
	for _, c := range []struct{ scope, path, off, on string }{
		{"settings", "/api/v1/settings", `{"proxy.enabled":false}`, `{"proxy.enabled":true}`},
		{"cubes", "/api/v1/cubes/KEQ0000100", `{"proxy_enabled":false}`, `{"proxy_enabled":true}`},
	} {
		// a backup is restored right after it is made: the catalogue a
		// restore brings back holds no later one
		put(c.path, c.off)
		if listening() != 0 {
			t.Fatalf("%s: the switch off left the listener", c.scope)
		}
		off := backup()
		put(c.path, c.on)
		if listening() != 1 {
			t.Fatalf("%s: the switch on did not start the listener", c.scope)
		}
		restore(off, c.scope)
		if listening() != 0 {
			t.Errorf("%s: the restore of the switch off left the listener", c.scope)
		}
		put(c.path, c.on)
		on := backup()
		put(c.path, c.off)
		restore(on, c.scope)
		if listening() != 1 {
			t.Errorf("%s: the restore of the switch on did not start the listener", c.scope)
		}
	}
}
