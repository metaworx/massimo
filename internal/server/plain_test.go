// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/testkit"
)

// PlainHTTP's setting: addresses, ranges, all, and off for nobody.
func TestParsePlainHTTP(t *testing.T) {
	t.Parallel()
	for v, want := range map[string]string{
		"": "off", "off": "off", "all": "all", "192.0.2.7, ALL": "all",
		"192.0.2.7": "192.0.2.7/32", "192.0.2.0/28;2001:db8::/64": "192.0.2.0/28,2001:db8::/64",
		// IPv4 in IPv6 form is IPv4, as the peer it is compared with.
		"::ffff:192.0.2.0/124": "192.0.2.0/28", "::ffff:192.0.2.7": "192.0.2.7/32",
	} {
		if p, err := ParsePlainHTTP(v); err != nil || p.String() != want {
			t.Errorf("%q: %s %v, want %s", v, p, err, want)
		}
	}
	_, err := ParsePlainHTTP("192.0.2.7, box.example.invalid")
	if err == nil || !strings.Contains(err.Error(), `"box.example.invalid" is neither`) {
		t.Fatalf("a name: %v", err)
	}
}

// A trusted proxy is one however its address is written: an IPv4 range
// in IPv6 form, and a link-local address, whose peer names a zone.
func TestPlainHTTPFromProxyForms(t *testing.T) {
	t.Parallel()
	proxies, err := ParseTrustedProxies("::ffff:192.0.2.0/120, fe80::1")
	if err != nil {
		t.Fatal(err)
	}
	s := startServer(t, quiet(), withOptions(Options{TLS: fakeSource{certs.Status{Source: "self-signed"}}, TrustedProxies: proxies})).s
	for _, peer := range []string{"192.0.2.9", "fe80::1%eth0"} {
		req := httptest.NewRequest(http.MethodGet, "http://massimo.example.invalid/healthz", nil)
		req.RemoteAddr = net.JoinHostPort(peer, "40000")
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: %d %s", peer, rec.Code, rec.Body)
		}
	}
}

// Who is answered in plain HTTP, by the TCP peer and never by a
// forwarding header: this computer, a trusted proxy and a caller the
// setting names. From anyone else a GET or HEAD goes to https:// on the
// same port and anything else is refused, and the log names the setting
// that would allow the caller, once for one address.
func TestPlainHTTPFrom(t *testing.T) {
	t.Parallel()
	proxies, err := ParseTrustedProxies("192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	logger, logs := testkit.FailureLog(t, slog.LevelWarn)
	s := startServer(t, withOptions(Options{TLS: fakeSource{certs.Status{Source: "self-signed"}}, Logger: logger, TrustedProxies: proxies,
		PlainHTTP: PlainHTTP{From: []netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")}}})).s
	ask := func(method, peer, host, target string, header ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "http://"+host+target, nil)
		req.RemoteAddr = net.JoinHostPort(peer, "40000")
		req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, net.Addr(&net.TCPAddr{IP: net.ParseIP("203.0.113.5"), Port: 8099})))
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		return rec
	}
	for what, peer := range map[string]string{
		"loopback": "127.0.0.1", "loopback of IPv6": "::1", "the address the connection reached": "203.0.113.5",
		"a trusted proxy": "192.0.2.1", "a caller the setting names": "198.51.100.7",
	} {
		if rec := ask(http.MethodGet, peer, "massimo.example.invalid:8099", "/healthz"); rec.Code != http.StatusOK {
			t.Errorf("%s: %d %s", what, rec.Code, rec.Body)
		}
	}
	// A header names no caller, and a request through a proxy that is not
	// trusted is refused rather than sent to the proxy's name on this
	// port, also a GET or HEAD.
	for i, h := range [][2]string{{"X-Forwarded-For", "127.0.0.1"}, {"X-Real-IP", "127.0.0.1"}, {"Forwarded", "for=127.0.0.1"},
		{"X-Forwarded-Proto", "https"}, {"X-Forwarded-Host", "massimo.example.invalid"}} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := ask(method, "203.0.113."+strconv.Itoa(20+i), "massimo.example.invalid", "/healthz", h[0], h[1])
			if rec.Code != http.StatusForbidden || rec.Header().Get("Location") != "" ||
				method == http.MethodGet && !strings.Contains(rec.Body.String(), "MASSIMO_TRUSTED_PROXIES") {
				t.Errorf("%s with %s: %d %s", method, h[0], rec.Code, rec.Body)
			}
		}
	}
	logs.Has(t, 0, "the proxy's refusal, with the setting", func(r testkit.Record) bool {
		return r.Msg == "api: plain HTTP refused" && strings.Contains(r.Line, "MASSIMO_TRUSTED_PROXIES")
	})
	for _, c := range []struct{ method, host, target, location string }{
		{http.MethodGet, "massimo.example.invalid:8099", "/ui/a%20b?x=1", "https://massimo.example.invalid:8099/ui/a%20b?x=1"},
		{http.MethodHead, "[2001:db8::2]:8099", "/", "https://[2001:db8::2]:8099/"},
		// The port of plain HTTP, which https:// has to name.
		{http.MethodGet, "massimo.example.invalid", "/", "https://massimo.example.invalid:80/"},
		{http.MethodGet, "[2001:db8::2]", "/", "https://[2001:db8::2]:80/"},
	} {
		rec := ask(c.method, "203.0.113.9", c.host, c.target)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != c.location || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s%s: %d %q", c.method, c.host, c.target, rec.Code, rec.Header().Get("Location"))
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		rec := ask(method, "203.0.113.9", "massimo.example.invalid:8099", "/api/v1/login")
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"plain_http_refused"`) || rec.Header().Get("Location") != "" {
			t.Errorf("%s: %d %s", method, rec.Code, rec.Body)
		}
	}
	logs.Has(t, 0, "the refusal, with the setting", func(r testkit.Record) bool {
		return r.Msg == "api: plain HTTP refused" && strings.Contains(r.Line, "MASSIMO_PLAIN_HTTP")
	})
	if n := logs.Count(0, testkit.Msg("api: plain HTTP refused", "remote", "203.0.113.9")); n != 1 {
		t.Errorf("one address logged %d times", n)
	}
}
