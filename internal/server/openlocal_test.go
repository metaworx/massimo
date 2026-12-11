// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/announce"
)

// serveFrom answers a request as if it came from addr, with the headers.
func serveFrom(s *Server, method, path, addr string, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.RemoteAddr = addr
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, r)
	return rec
}

// A server that asks for no key answers its local network only: the
// box, the private ranges, IPv6 unique local and link-local addresses;
// a public address gets 403 with the reason, and so does a request that
// names a client in a forwarding header without a trusted proxy. With
// users, or a token, the address does not matter.
func TestOpenServerAnswersItsNetwork(t *testing.T) {
	t.Parallel()
	s := startServer(t, withOptions(storeOptions(t, t.TempDir(), ""))).s
	cubes := "/api/v1/cubes"
	for addr, want := range map[string]int{
		"127.0.0.1:5000": 200, "[::1]:5000": 200, "192.168.1.20:5000": 200, "10.0.0.5:5000": 200, "172.16.0.5:5000": 200,
		"[fd00::5]:5000": 200, "[fe80::5]:5000": 200, "169.254.1.5:5000": 200,
		"203.0.113.9:5000": 403, "[2001:db8::1]:5000": 403, "100.64.1.1:5000": 403, "8.8.8.8:5000": 403,
	} {
		rec := serveFrom(s, "GET", cubes, addr, nil)
		if rec.Code != want || want == 403 && !isRefusal(rec.Code, rec.Body.String(), 403, "server_open_local_only", "", openRefused) {
			t.Errorf("%s: %d %s, want %d", addr, rec.Code, rec.Body.String(), want)
		}
	}
	for _, h := range []map[string]string{{"X-Forwarded-For": "192.168.1.20"}, {"X-Real-IP": "192.168.1.20"}, {"Forwarded": "for=192.168.1.20"}} {
		if rec := serveFrom(s, "GET", cubes, "127.0.0.1:5000", h); rec.Code != 403 {
			t.Errorf("through a proxy that is not trusted, %v: %d %s", h, rec.Code, rec.Body.String())
		}
	}
	if rec := serveFrom(s, "GET", "/api/v1/cubes/KEQ0000100/events", "203.0.113.9:5000", nil); rec.Code != 403 {
		t.Errorf("the event stream from the internet: %d %s", rec.Code, rec.Body.String())
	}
	if rec := serveFrom(s, "GET", "/healthz", "203.0.113.9:5000", nil); rec.Code != 200 {
		t.Errorf("/healthz stays open: %d", rec.Code)
	}
	// A refused write is counted with its address's refusals, as a write
	// refused before anyone is known always is (audit.go).
	if rec := serveFrom(s, "POST", "/api/v1/cubes/discover", "203.0.113.9:5000", nil); rec.Code != 403 {
		t.Errorf("a write from the internet: %d %s", rec.Code, rec.Body.String())
	}
	s.refusals.mu.Lock()
	_, noted := s.refusals.open["203.0.113.9"]
	s.refusals.mu.Unlock()
	if !noted {
		t.Error("the refused write of 203.0.113.9 is not in the audit")
	}

	// Through a trusted proxy, the client it names decides.
	opts := storeOptions(t, t.TempDir(), "")
	trusted, err := ParseTrustedProxies("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	opts.TrustedProxies = trusted
	p := startServer(t, withOptions(opts)).s
	if rec := serveFrom(p, "GET", cubes, "127.0.0.1:5000", map[string]string{"X-Forwarded-For": "192.168.1.20"}); rec.Code != 200 {
		t.Errorf("a LAN client through the trusted proxy: %d %s", rec.Code, rec.Body.String())
	}
	if rec := serveFrom(p, "GET", cubes, "127.0.0.1:5000", map[string]string{"X-Forwarded-For": "203.0.113.9"}); rec.Code != 403 {
		t.Errorf("an internet client through the trusted proxy: %d %s", rec.Code, rec.Body.String())
	}

	// With users the address does not matter.
	u := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret"))).s
	if rec := serveFrom(u, "GET", cubes, "203.0.113.9:5000", map[string]string{"Authorization": "Bearer secret"}); rec.Code != 200 {
		t.Errorf("users mode from the internet: %d %s", rec.Code, rec.Body.String())
	}
}

// Without a store, the same holds without a token, and a token lifts it.
func TestOpenLegacyServerAnswersItsNetwork(t *testing.T) {
	t.Parallel()
	s := New(Options{})
	if rec := serveFrom(s, "GET", "/api/v1/cubes", "192.168.1.20:5000", nil); rec.Code != http.StatusOK {
		t.Errorf("from the LAN: %d %s", rec.Code, rec.Body.String())
	}
	if rec := serveFrom(s, "GET", "/api/v1/cubes", "203.0.113.9:5000", nil); !isRefusal(rec.Code, rec.Body.String(), http.StatusForbidden, "server_open_local_only", "", openRefused) {
		t.Errorf("from the internet: %d %s", rec.Code, rec.Body.String())
	}
	tok := New(Options{Token: "secret"})
	if rec := serveFrom(tok, "GET", "/api/v1/cubes", "203.0.113.9:5000", map[string]string{"Authorization": "Bearer secret"}); rec.Code != http.StatusOK {
		t.Errorf("with the token from the internet: %d %s", rec.Code, rec.Body.String())
	}
}

// A server that asks for no key answers a request to its own address
// or name only: a web page that rebinds its own name to the box's
// address (DNS rebinding) names its own host and gets 403 with the
// reason. Behind a trusted proxy the host it forwards counts alike.
// Users mode does not look at the host.
func TestOpenServerAnswersItsOwnNames(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "")
	opts.AllowedHosts = ParseAllowedHosts("Heizung.Example.net:8099, alias.lan.")
	s := startServer(t, withOptions(opts)).s
	get := func(s *Server, host string, headers map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/v1/cubes", nil)
		r.RemoteAddr = "192.168.1.20:5000"
		r.Host = host
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, r)
		return rec
	}
	for host, want := range map[string]int{
		"192.168.1.5:8099": 200, "[fd00::5]:8099": 200, "127.0.0.1": 200, "localhost:8099": 200, "LocalHost": 200,
		"[fe80::1%25eth0]:8099": 200, "[fe80::1%25eth0]": 200,
		testHost + ":8099": 200, "kitchen:8099": 200, "kitchen.local:8099": 200, "kitchen.local.": 200,
		// The router's name for the box: the host name's first label
		// under one private suffix or search domain (the owner's
		// decision M1-names: A).
		"kitchen.lan:8099": 200, "KITCHEN.home": 200, "kitchen.home.arpa": 200, "kitchen.internal": 200,
		"kitchen.localdomain": 200, "kitchen." + testSearchDomain: 200,
		announce.HostName(s.opts.Store.NodeID()) + ":8099": 200,
		"heizung.example.net":                              200, "alias.lan:8099": 200,
		"attacker.example:8099": 403, "attacker.example": 403, "kitchenevil.example": 403, "localhost.attacker.example": 403,
		"massimo-00000000.local": 403, "other.example.net": 403, "fe80::1%25eth0.attacker.example": 403,
		// A page's own name that begins with the host's first label or
		// its private name.
		"kitchen.attacker.example": 403, "kitchen.attacker.example:8099": 403, "kitchen.lan.attacker.example": 403,
		"kitchen.fritz.box.attacker.example": 403, "kitchen.box": 403, "example.attacker.example": 403,
		"kitchen.example.org.attacker.example": 403,
	} {
		rec := get(s, host, nil)
		if rec.Code != want || want == 403 && !isRefusal(rec.Code, rec.Body.String(), 403, "server_open_host_refused", "", openHostRefused) {
			t.Errorf("%s: %d %s, want %d", host, rec.Code, rec.Body.String(), want)
		}
	}

	opts = storeOptions(t, t.TempDir(), "")
	trusted, err := ParseTrustedProxies("192.168.1.20")
	if err != nil {
		t.Fatal(err)
	}
	opts.TrustedProxies = trusted
	p := startServer(t, withOptions(opts)).s
	lan := map[string]string{"X-Forwarded-For": "192.168.1.30"}
	if rec := get(p, "localhost:8099", lan); rec.Code != 200 {
		t.Errorf("through the trusted proxy to localhost: %d %s", rec.Code, rec.Body.String())
	}
	if rec := get(p, "attacker.example", lan); rec.Code != 403 {
		t.Errorf("through the trusted proxy to another name: %d %s", rec.Code, rec.Body.String())
	}
	if rec := get(p, "127.0.0.1:8099", map[string]string{"X-Forwarded-For": "192.168.1.30", "X-Forwarded-Host": "attacker.example"}); rec.Code != 403 {
		t.Errorf("a forwarded host of another name: %d %s", rec.Code, rec.Body.String())
	}

	u := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret"))).s
	if rec := get(u, "attacker.example", map[string]string{"Authorization": "Bearer secret"}); rec.Code != 200 {
		t.Errorf("users mode with another name: %d %s", rec.Code, rec.Body.String())
	}
}

// MASSIMO_ALLOWED_HOSTS is a list of names separated by commas,
// semicolons or spaces; a port, brackets, case and the root's dot are
// left out.
func TestParseAllowedHosts(t *testing.T) {
	t.Parallel()
	got := ParseAllowedHosts(" Heizung.example.net:8099,alias.lan.; [fd00::5]  box ")
	if want := []string{"heizung.example.net", "alias.lan", "fd00::5", "box"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := ParseAllowedHosts(""); len(got) != 0 {
		t.Errorf("empty: %q", got)
	}
}

// The host names the check reads are the host's: hostNames asks
// hostName, which is os.Hostname outside the tests (internal/serve's
// TestOpenServerAnswersTheMachineName runs the real one).
func TestOpenServerReadsTheHostName(t *testing.T) {
	t.Parallel()
	if got := hostNames(); !slices.Equal(got, []string{testHost}) {
		t.Errorf("hostNames %q, want the host's name %q", got, testHost)
	}
}

// The first label of the host's name counts bare or under exactly one
// private suffix or search domain, nothing after it; a host name of
// localhost or without a first label allows nothing that way.
func TestFirstLabelAllowed(t *testing.T) {
	t.Parallel()
	domains := []string{"fritz.box"}
	for _, c := range []struct {
		host, own string
		want      bool
	}{
		{"kitchen", "kitchen", true}, {"kitchen.lan", "kitchen.example.org", true}, {"kitchen.home.arpa", "kitchen", true},
		{"kitchen.fritz.box", "kitchen", true}, {"kitchen.local", "Kitchen.", true},
		{"kitchen.attacker.example", "kitchen", false}, {"kitchen.lan.attacker.example", "kitchen", false},
		{"kitchen.box", "kitchen", false}, {"kitchen.arpa", "kitchen", false}, {"kitchen.", "kitchen", false},
		{"localhost.attacker.example", "localhost", false}, {"localhost.lan", "localhost", false},
		{"localhost.lan", "localhost.localdomain", false}, {".lan", ".lan", false}, {"lan", "", false},
	} {
		if got := firstLabelAllowed(c.host, c.own, domains); got != c.want {
			t.Errorf("%q for host name %q: %v, want %v", c.host, c.own, got, c.want)
		}
	}
}

// The private suffixes' file holds the six suffixes, every line of it a
// comment, blank, or a suffix with its leading dot, in lower case,
// without spaces or an empty label.
func TestPrivateSuffixesFile(t *testing.T) {
	t.Parallel()
	got, err := parsePrivateSuffixes(privateSuffixesFile)
	if err != nil {
		t.Errorf("private-suffixes.txt: %v", err)
	}
	for _, want := range []string{"local", "lan", "home", "home.arpa", "internal", "localdomain"} {
		if !slices.Contains(got, want) {
			t.Errorf("private-suffixes.txt lacks .%s: %q", want, got)
		}
	}
	if !slices.Equal(privateSuffixes(), got) {
		t.Errorf("privateSuffixes %q, the file %q", privateSuffixes(), got)
	}
	for _, bad := range []string{"lan", ". lan", ".Lan", ".home..arpa", ".", ".lan."} {
		if _, err := parsePrivateSuffixes("# a comment\n" + bad + "\n"); err == nil {
			t.Errorf("%q passes as a suffix", bad)
		}
	}
}

// resolv.conf's search and domain lines give the box's suffixes: a
// suffix of one label alone, such as a public TLD, the root or an empty
// one is left out.
func TestSearchDomainsOf(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "resolv.conf")
	text := "# generated\nnameserver 192.168.178.1\nsearch fritz.box Home.Example.net. lan .\ndomain fritz.box\noptions edns0\nsearch\n"
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if got, want := searchDomainsOf(f), []string{"fritz.box", "home.example.net"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
