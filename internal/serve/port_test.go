// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/testkit"
)

// claimedListener gives each connection it accepts the remote address the
// test says, so that a connection over loopback is one from elsewhere.
type claimedListener struct {
	net.Listener
	from atomic.Pointer[net.TCPAddr] // nil: the connection's own
}

func (l *claimedListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if from := l.from.Load(); err == nil && from != nil {
		return claimedConn{Conn: c, from: from}, nil
	}
	return c, err
}

type claimedConn struct {
	net.Conn
	from net.Addr
}

func (c claimedConn) RemoteAddr() net.Addr { return c.from }

// port is the server's port as serve builds it, with the public
// certificate of files for localhost beside the box's own.
type port struct {
	addr   string
	public string // the public certificate's fingerprint
	box    string // the box's
	ln     *claimedListener
	stop   func()
}

func servePort(t *testing.T, opts server.Options) *port {
	t.Helper()
	return servePortOf(t, opts, boxIdentity{})
}

// servePortOf is servePort with the box identity its own certificate is
// signed with.
func servePortOf(t *testing.T, opts server.Options, box boxIdentity) *port {
	t.Helper()
	certPath, keyPath, der := testkit.CertPair(t, t.TempDir())
	src, err := sourceFor(TLS{Mode: "files", Cert: certPath, Key: keyPath}, "127.0.0.1:0", t.TempDir(), box)
	if err != nil {
		t.Fatal(err)
	}
	opts.Logger, opts.Version, opts.TLS, opts.HSTSDays = quietLog(), "massimo v9.9.9", src, 7
	srv := server.New(opts)
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ln := &claimedListener{Listener: inner}
	hs, wrapped := portServer(ln, src, srv.Handler())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serveHTTP(ctx, hs, wrapped) }()
	stop := sync.OnceFunc(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	t.Cleanup(stop)
	return &port{addr: inner.Addr().String(), public: certs.Fingerprint(der), box: src.Box().Status().Fingerprint, ln: ln, stop: stop}
}

// client is an HTTP client that asks for serverName, "" for none, and
// takes any certificate.
func (p *port) client(serverName string, sessions tls.ClientSessionCache) *http.Client {
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: serverName, ClientSessionCache: sessions},
		ForceAttemptHTTP2: true, DisableKeepAlives: true}
	return &http.Client{Transport: tr, Timeout: testkit.Scale(5 * time.Second),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

type healthz struct {
	OK  bool `json:"ok"`
	TLS *struct {
		Source      string `json:"source"`
		Fingerprint string `json:"fingerprint"`
	} `json:"tls"`
}

// shows reads /healthz over TLS as a client that asks for serverName and
// checks the certificate presented, the one /healthz names and HSTS.
func (p *port) shows(t *testing.T, client *http.Client, what, source, fingerprint, hsts string) *http.Response {
	t.Helper()
	resp, err := client.Get("https://" + p.addr + "/healthz")
	if err != nil {
		t.Fatal(what, err)
	}
	defer resp.Body.Close()
	var h healthz
	if err := json.NewDecoder(resp.Body).Decode(&h); err != nil || !h.OK || h.TLS == nil {
		t.Fatalf("%s: healthz %v %+v", what, err, h)
	}
	if h.TLS.Source != source || h.TLS.Fingerprint != fingerprint {
		t.Errorf("%s: healthz names %s %s, want %s %s", what, h.TLS.Source, h.TLS.Fingerprint, source, fingerprint)
	}
	if resp.TLS == nil || resp.TLS.Version < tls.VersionTLS12 || resp.ProtoMajor != 2 {
		t.Fatalf("%s: not HTTP/2 over TLS: %s", what, resp.Proto)
	}
	// A resumed session keeps the certificate of the handshake it was made in.
	if got := certs.Fingerprint(resp.TLS.PeerCertificates[0].Raw); got != fingerprint {
		t.Errorf("%s: the certificate presented is %s, want %s", what, got, fingerprint)
	}
	if got := resp.Header.Get("Strict-Transport-Security"); got != hsts {
		t.Errorf("%s: HSTS %q, want %q", what, got, hsts)
	}
	return resp
}

// anySession offers the last session whatever name it was made for, as a
// client that mixes up its sessions would.
type anySession struct {
	mu   sync.Mutex
	last *tls.ClientSessionState
}

func (a *anySession) Get(string) (*tls.ClientSessionState, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.last, a.last != nil
}

func (a *anySession) Put(_ string, s *tls.ClientSessionState) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.last = s
}

// The port presents the public certificate for its names and the box's
// own for every other name, for an address and without a name; /healthz
// reports the one the connection showed, and HSTS goes with the public
// one alone, in a resumed session too.
func TestPortCertificateByName(t *testing.T) {
	t.Parallel()
	p := servePort(t, server.Options{})
	const hsts = "max-age=604800"
	p.shows(t, p.client("localhost", nil), "the public name", "files", p.public, hsts)
	p.shows(t, p.client("massimo.example.invalid", nil), "another name", "self-signed", p.box, "")
	// A client that dials an address sends no name.
	p.shows(t, p.client("", nil), "an address", "self-signed", p.box, "")

	sessions := &anySession{}
	p.shows(t, p.client("localhost", sessions), "a first session", "files", p.public, hsts)
	if resp := p.shows(t, p.client("localhost", sessions), "a resumed session", "files", p.public, hsts); !resp.TLS.DidResume {
		t.Error("the session was not resumed")
	}
	if resp := p.shows(t, p.client("massimo.example.invalid", sessions), "a session of the public name under another", "self-signed", p.box, ""); resp.TLS.DidResume {
		t.Error("a session crossed from the public certificate to the box's")
	}
	if resp := p.shows(t, p.client("massimo.example.invalid", sessions), "the box's session resumed", "self-signed", p.box, ""); !resp.TLS.DidResume {
		t.Error("the box's session was not resumed")
	}
}

// With NoPlainHTTP (the server on a phone) nobody is answered in plain
// HTTP, this computer itself, a trusted proxy and the callers named
// included: a read is redirected to https://, any other request refused.
func TestPortNoPlainHTTP(t *testing.T) {
	t.Parallel()
	p := servePort(t, server.Options{
		NoPlainHTTP:    true,
		TrustedProxies: []netip.Prefix{netip.MustParsePrefix("192.0.2.1/32")},
		PlainHTTP:      server.PlainHTTP{All: true},
	})
	plain := p.client("", nil)
	for _, c := range []struct{ what, from string }{{"loopback", ""}, {"a trusted proxy", "192.0.2.1"}, {"a caller named", "198.51.100.7"}} {
		var from *net.TCPAddr
		if c.from != "" {
			from = &net.TCPAddr{IP: net.ParseIP(c.from), Port: 40000}
		}
		p.ln.from.Store(from)
		resp, _ := testkit.Request(t, "http://"+p.addr, http.MethodGet, "/healthz?x=1", "", "", testkit.Raw(), testkit.WithClient(plain))
		if want := "https://" + p.addr + "/healthz?x=1"; resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != want {
			t.Errorf("%s: GET %d %q, want 302 %s", c.what, resp.StatusCode, resp.Header.Get("Location"), want)
		}
		resp, body := testkit.Request(t, "http://"+p.addr, http.MethodPost, "/api/v1/login/start", "", "{}", testkit.Raw(), testkit.WithClient(plain))
		if resp.StatusCode != http.StatusForbidden || !strings.Contains(body, "plain_http_refused") {
			t.Errorf("%s: POST %d %s", c.what, resp.StatusCode, body)
		}
	}
}

// The port speaks TLS and plain HTTP: plain from this computer, from a
// trusted proxy and from a caller the switch names; from any other
// address a GET is redirected to https:// and a write refused. TLS is
// served to all.
func TestPortPlainHTTP(t *testing.T) {
	t.Parallel()
	p := servePort(t, server.Options{
		TrustedProxies: []netip.Prefix{netip.MustParsePrefix("192.0.2.1/32")},
		PlainHTTP:      server.PlainHTTP{From: []netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")}},
	})
	plain := p.client("", nil)
	get := func(what, method string) *http.Response {
		t.Helper()
		// Built by hand, not through testkit.Request: it goes through the port's own client, which follows no redirect, and the 302 is what is checked.
		req, err := http.NewRequest(method, "http://"+p.addr+"/healthz?x=1", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := plain.Do(req)
		if err != nil {
			t.Fatal(what, err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		return resp
	}
	for _, c := range []struct {
		what, from string
		served     bool
	}{
		{"loopback", "", true},
		{"a trusted proxy", "192.0.2.1", true},
		{"a caller the switch names", "198.51.100.7", true},
		{"a proxy not named", "192.0.2.2", false},
		{"another address", "203.0.113.9", false},
	} {
		var from *net.TCPAddr
		if c.from != "" {
			from = &net.TCPAddr{IP: net.ParseIP(c.from), Port: 40000}
		}
		p.ln.from.Store(from)
		resp := get(c.what, http.MethodGet)
		if !c.served {
			want := "https://" + p.addr + "/healthz?x=1"
			if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != want {
				t.Errorf("%s: GET %d %q, want 302 %s", c.what, resp.StatusCode, resp.Header.Get("Location"), want)
			}
			if resp := get(c.what, http.MethodPost); resp.StatusCode != http.StatusForbidden {
				t.Errorf("%s: POST %d", c.what, resp.StatusCode)
			} else if body, _ := io.ReadAll(resp.Body); !strings.Contains(string(body), "plain_http_refused") || !strings.Contains(string(body), "MASSIMO_PLAIN_HTTP") {
				t.Errorf("%s: POST says %s", c.what, body)
			}
		} else {
			var h healthz
			if err := json.NewDecoder(resp.Body).Decode(&h); err != nil || resp.StatusCode != http.StatusOK || !h.OK {
				t.Errorf("%s: GET %d %v", c.what, resp.StatusCode, err)
			}
			if h.TLS != nil || resp.Header.Get("Strict-Transport-Security") != "" {
				t.Errorf("%s: a plain connection speaks of TLS: %+v %q", c.what, h.TLS, resp.Header.Get("Strict-Transport-Security"))
			}
		}
		if c.what == "a trusted proxy" {
			// a request from a trusted proxy is told nothing of the box's certificate (D36-B)
			resp, err := p.client("", nil).Get("https://" + p.addr + "/healthz")
			if err != nil {
				t.Fatal(c.what, err)
			}
			var h healthz
			if err := json.NewDecoder(resp.Body).Decode(&h); err != nil || !h.OK || h.TLS != nil {
				t.Errorf("%s over TLS: healthz %v %+v, want no tls", c.what, err, h)
			}
			resp.Body.Close()
			continue
		}
		p.shows(t, p.client("", nil), c.what+" over TLS", "self-signed", p.box, "")
	}
}

// A connection that sends nothing holds up no other, and ends with the
// server.
func TestPortSilentConnection(t *testing.T) {
	t.Parallel()
	p := servePort(t, server.Options{})
	silent, err := net.Dial("tcp", p.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	p.shows(t, p.client("", nil), "beside a silent connection", "self-signed", p.box, "")
	p.stop()
	silent.SetReadDeadline(time.Now().Add(testkit.Scale(5 * time.Second)))
	if _, err := silent.Read(make([]byte, 1)); err == nil {
		t.Error("the silent connection is still open")
	} else if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Error("the silent connection was not closed")
	}
}

// A connection that stops in its TLS handshake or in a request's header
// is closed; an answer that goes on, as an event stream does, is not cut
// off by that wait.
func TestPortHeaderWait(t *testing.T) {
	t.Parallel()
	wait := testkit.Scale(500 * time.Millisecond)
	src, err := sourceFor(TLS{}, "127.0.0.1:0", t.TempDir(), boxIdentity{})
	if err != nil {
		t.Fatal(err)
	}
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	hs, ln := portServer(inner, src, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "first\n")
		http.NewResponseController(w).Flush()
		select {
		case <-time.After(2 * wait):
			io.WriteString(w, "second\n")
		case <-r.Context().Done():
		}
	}))
	if hs.ReadHeaderTimeout != headerWait {
		t.Fatalf("the wait for a header: %v", hs.ReadHeaderTimeout)
	}
	hs.ReadHeaderTimeout = wait
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serveHTTP(ctx, hs, ln) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	addr := inner.Addr().String()

	for what, sent := range map[string]string{"a handshake": "\x16", "a header": "GET / HT"} {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if _, err := io.WriteString(c, sent); err != nil {
			t.Fatal(err)
		}
		c.SetReadDeadline(time.Now().Add(testkit.Scale(5 * time.Second)))
		_, err = io.ReadAll(c)
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			t.Errorf("%s that stops is left open", what)
		}
	}

	p := &port{addr: addr}
	for _, scheme := range []string{"https", "http"} {
		resp, err := p.client("", nil).Get(scheme + "://" + addr + "/")
		if err != nil {
			t.Fatal(scheme, err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || string(body) != "first\nsecond\n" {
			t.Errorf("%s: the stream read %q, %v", scheme, body, err)
		}
	}
}

// A request through the server's own listener reaches its handler with the
// protocol its TLS handshake negotiated: h2 and http/1.1 for the clients that
// offer them, none for one that offers no ALPN, which the handover's refusal
// of such a handshake reads (internal/server, atHome).
func TestPortNegotiatedProtocol(t *testing.T) {
	t.Parallel()
	src, err := sourceFor(TLS{}, "127.0.0.1:0", t.TempDir(), boxIdentity{})
	if err != nil {
		t.Fatal(err)
	}
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	hs, ln := portServer(inner, src, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			io.WriteString(w, "no TLS")
			return
		}
		io.WriteString(w, "["+r.TLS.NegotiatedProtocol+"]")
	}))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serveHTTP(ctx, hs, ln) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	for name, c := range map[string]struct {
		tr   *http.Transport
		want string
	}{
		// a transport with its own TLS configuration offers no ALPN unless told to
		"no ALPN":         {&http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, "[]"},
		"http/1.1":        {&http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, NextProtos: []string{"http/1.1"}}}, "[http/1.1]"},
		"h2 and http/1.1": {&http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, ForceAttemptHTTP2: true}, "[h2]"},
	} {
		client := &http.Client{Transport: c.tr, Timeout: testkit.Scale(10 * time.Second)}
		resp, err := client.Get("https://" + inner.Addr().String() + "/")
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || string(body) != c.want {
			t.Errorf("%s: the handler saw %q, %v, want %q", name, body, err, c.want)
		}
		c.tr.CloseIdleConnections()
	}
}
