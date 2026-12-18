// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The proxy in front of the server, for GET /api/v1/system: a request a
// trusted proxy (Options.TrustedProxies) forwarded says, in one of the
// common headers, at which scheme, host and port the proxy serves it. No
// header names the proxy's certificate, so the server reads it through a
// TLS handshake with the proxy itself, best effort: at the first proxied
// request after the start, once a day after, and again when the proxied
// address changes.

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
)

// proxyCheckTimeout bounds a handshake with the proxy, proxyCheckEvery
// is how often its certificate is read again.
const (
	proxyCheckTimeout = 5 * time.Second
	proxyCheckEvery   = 24 * time.Hour
)

// proxyView is the proxy a request came through, as GET /api/v1/system
// shows it: the scheme, the host and the port it serves the server at,
// Proto empty where no header says, Port 0 where neither the scheme nor
// a port is said; and, for https, its certificate as the last check read
// it, nil before the first.
type proxyView struct {
	Proto       string     `json:"proto,omitempty"`
	Host        string     `json:"host"`
	Port        int        `json:"port,omitempty"`
	Certificate *proxyCert `json:"certificate,omitempty"`
}

// proxyCert is a proxy's certificate: what certs.Describe reads from it,
// who issued it, whether it is valid for the proxied host against the
// system's roots, and when it was read; where it was not read, why, in
// Error, with the code and params of its cause or of the server's own
// where it has one (causeFailure).
type proxyCert struct {
	certs.Status
	Issuer      string         `json:"issuer,omitempty"`
	Trusted     bool           `json:"trusted"`
	CheckedAt   time.Time      `json:"checked_at"`
	Error       string         `json:"error,omitempty"`
	ErrorCode   string         `json:"error_code,omitempty"`
	ErrorParams map[string]any `json:"error_params,omitempty"`
}

// fail keeps err as why the certificate was not read (causeFailure); a
// certificate not read is not trusted.
func (c *proxyCert) fail(err error) {
	f := causeFailure(err)
	c.Error, c.ErrorCode, c.ErrorParams, c.Trusted = f.Error, f.Code, f.Params, false
}

// proxied is the proxy a request came through, nil where it came from no
// trusted proxy or names none: the address it serves, and for https the
// certificate of the proxy at the request's peer and the forwarded port.
func (s *Server) proxied(r *http.Request) *proxyView {
	peer := peerIP(r.RemoteAddr)
	if !proxyHeaders(r.Header) || !s.trustedProxy(peer) {
		return nil
	}
	proto, host, port := forwardedTarget(r.Header, r.Host)
	v := &proxyView{Proto: proto, Host: host, Port: port}
	if proto == "https" {
		v.Certificate = s.proxyCheck.note(s, net.JoinHostPort(peer, strconv.Itoa(port)), host)
	}
	return v
}

// schemeHeaders say the scheme the proxy serves at, https or http;
// onHeaders say https with "on".
var (
	schemeHeaders = []string{"X-Forwarded-Proto", "X-Forwarded-Scheme", "X-Forwarded-Protocol", "X-Url-Scheme", "X-Scheme"}
	onHeaders     = []string{"X-Forwarded-Ssl", "Front-End-Https"}
)

// proxyHeaders reports whether a request carries a header a proxy sets:
// one naming the client (forwarded), the scheme, the host or the port.
func proxyHeaders(h http.Header) bool {
	for _, k := range append(append([]string{"X-Forwarded-For", "X-Real-IP", "Forwarded", "X-Forwarded-Host", "X-Forwarded-Port", "CF-Visitor"},
		schemeHeaders...), onHeaders...) {
		if len(h.Values(k)) > 0 {
			return true
		}
	}
	return false
}

// forwardedTarget reads where a proxy serves a request: the scheme from
// RFC 7239's Forwarded, the X-Forwarded-Proto kind (schemeHeaders),
// X-Forwarded-Ssl or Front-End-Https "on", or Cloudflare's CF-Visitor,
// "" where none says; the host from Forwarded, X-Forwarded-Host, else the
// request's Host; the port from X-Forwarded-Port, else the host's own,
// else the scheme's, 0 where no scheme is said either. Of a list, the
// first value counts: the proxy the client reached.
func forwardedTarget(h http.Header, requestHost string) (proto, host string, port int) {
	fw := forwardedPairs(h.Get("Forwarded"))
	proto = strings.ToLower(fw["proto"])
	for _, k := range schemeHeaders {
		if proto == "" {
			proto = strings.ToLower(firstValue(h.Get(k)))
		}
	}
	for _, k := range onHeaders {
		if proto == "" && strings.EqualFold(firstValue(h.Get(k)), "on") {
			proto = "https"
		}
	}
	if v := h.Get("CF-Visitor"); proto == "" && v != "" {
		var cf struct {
			Scheme string `json:"scheme"`
		}
		if json.Unmarshal([]byte(v), &cf) == nil {
			proto = strings.ToLower(cf.Scheme)
		}
	}
	if proto != "https" && proto != "http" {
		proto = ""
	}
	host = fw["host"]
	if host == "" {
		host = firstValue(h.Get("X-Forwarded-Host"))
	}
	if host == "" {
		host = requestHost
	}
	if hp, p, err := net.SplitHostPort(host); err == nil {
		host = hp
		port, _ = strconv.Atoi(p)
	} else {
		host = strings.Trim(host, "[]")
	}
	if p, err := strconv.Atoi(firstValue(h.Get("X-Forwarded-Port"))); err == nil && p > 0 {
		port = p
	}
	switch {
	case port != 0:
	case proto == "https":
		port = 443
	case proto == "http":
		port = 80
	}
	return proto, host, port
}

// firstValue is the first of a header's comma-separated values, without
// spaces or quotes.
func firstValue(v string) string {
	first, _, _ := strings.Cut(v, ",")
	return strings.Trim(strings.TrimSpace(first), `"`)
}

// forwardedPairs reads the first element of an RFC 7239 Forwarded header,
// for=…;proto=https;host=…, into its pairs, the keys in lower case.
func forwardedPairs(v string) map[string]string {
	out := map[string]string{}
	first, _, _ := strings.Cut(v, ",")
	for _, pair := range strings.Split(first, ";") {
		k, val, ok := strings.Cut(strings.TrimSpace(pair), "=")
		if ok {
			out[strings.ToLower(k)] = strings.Trim(strings.TrimSpace(val), `"`)
		}
	}
	return out
}

// proxyCheck keeps the proxy's certificate: which proxy, at its address
// and for its host, the last check's result, and when the next is due.
type proxyCheck struct {
	mu      sync.Mutex
	addr    string
	host    string
	result  *proxyCert
	due     time.Time
	running bool
}

// note takes the proxy a request came through and gives the certificate
// the last check of it read, nil before the first; a check starts in the
// background where none of this proxy ran yet or the last is a day old.
func (c *proxyCheck) note(s *Server, addr, host string) *proxyCert {
	c.mu.Lock()
	defer c.mu.Unlock()
	if addr != c.addr || host != c.host {
		c.addr, c.host, c.result, c.due = addr, host, nil, time.Time{}
	}
	c.start(s)
	if c.result == nil {
		return nil
	}
	r := *c.result
	return &r
}

// start starts a check where one is due and none is running; c.mu held.
func (c *proxyCheck) start(s *Server) {
	if c.running || time.Now().Before(c.due) {
		return
	}
	c.running = true
	go s.checkProxy(c.addr, c.host)
}

// checkProxy reads the proxy's certificate, keeps it where the proxy is
// still the one noted, and reads it again in a day.
func (s *Server) checkProxy(addr, host string) {
	s.mu.RLock()
	ctx := s.ctx
	s.mu.RUnlock()
	if ctx == nil {
		ctx = context.Background()
	}
	cctx, cancel := context.WithTimeout(ctx, proxyCheckTimeout)
	res := readProxyCert(cctx, addr, host, nil)
	cancel()
	if res.Error != "" {
		s.log.Info("proxy certificate not read", "proxy", addr, "host", host, "error", res.Error)
	} else {
		s.log.Info("proxy certificate read", "proxy", addr, "host", host, "names", strings.Join(res.Names, ","),
			"expires", res.NotAfter.Format(time.RFC3339), "trusted", res.Trusted)
		// The signed answer names the certificates of the files, so one
		// the proxy shows beside them is one no app can match.
		if s.proxyCerts != nil && !slices.Contains(s.proxyCerts.Fingerprints(), res.Fingerprint) {
			s.log.Warn("the proxy's certificate is none of the files'", "setting", env.ProxyCerts, "proxy", addr, "host", host, "fingerprint", res.Fingerprint)
		}
	}
	c := &s.proxyCheck
	c.mu.Lock()
	c.running = false
	current := c.addr == addr && c.host == host
	if current {
		c.result = &res
		c.due = res.CheckedAt.Add(proxyCheckEvery)
	}
	c.mu.Unlock()
	if !current || ctx.Err() != nil {
		return
	}
	time.AfterFunc(proxyCheckEvery, func() {
		if ctx.Err() != nil {
			return
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.addr == addr && c.host == host {
			c.start(s)
		}
	})
}

// readProxyCert reads the certificate the TLS server at addr presents for
// host, whatever it is, and whether it is valid for host against roots
// (nil: the system's). The handshake verifies it as any client does; one
// it refuses, expired, self-signed or for another name, still hands over
// the certificates (tls.CertificateVerificationError), which are read as
// not trusted. It only reads: the connection is closed after the
// handshake, nothing is sent.
func readProxyCert(ctx context.Context, addr, host string, roots *x509.CertPool) proxyCert {
	out := proxyCert{CheckedAt: time.Now()}
	// An address as ServerName is verified against the certificate's
	// addresses and sent as no SNI.
	d := tls.Dialer{Config: &tls.Config{ServerName: host, RootCAs: roots}}
	var chain []*x509.Certificate
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err == nil {
		defer conn.Close()
		chain = conn.(*tls.Conn).ConnectionState().PeerCertificates
		out.Trusted = true
	} else {
		var refused *tls.CertificateVerificationError
		if !errors.As(err, &refused) {
			out.fail(err)
			return out
		}
		chain = refused.UnverifiedCertificates
	}
	out.describe(chain)
	return out
}

// describe reads the certificates a proxy presented, its own first, into
// c: what certs.Describe says of it and who issued it; or why there is
// nothing to read, as where it presented none.
func (c *proxyCert) describe(chain []*x509.Certificate) {
	if len(chain) == 0 {
		c.fail(refuse(http.StatusInternalServerError, codeProxyNoCertificate))
		return
	}
	raw := make([][]byte, len(chain))
	for i, cert := range chain {
		raw[i] = cert.Raw
	}
	st, err := certs.Describe("proxy", &tls.Certificate{Certificate: raw, Leaf: chain[0]})
	if err != nil {
		c.fail(err)
		return
	}
	c.Status = st
	c.Issuer = chain[0].Issuer.CommonName
	if c.Issuer == "" && len(chain[0].Issuer.Organization) > 0 {
		c.Issuer = chain[0].Issuer.Organization[0]
	}
}

// proxiedURL is the address a trusted proxy serves the server at, as the
// last authorized request through it said, kept in the store
// (store.ProxiedURLKey) so that a restart keeps it: the announcement's url
// where MASSIMO_PUBLIC_URL is not set (AP IntegrationUsers, D12-A).
type proxiedURL struct {
	mu     sync.Mutex
	v      string
	loaded bool
}

// publicURL is scheme://host[:port], the port left out where it is the
// scheme's own.
func publicURL(proto, host string, port int) string {
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port == 0 || proto == "https" && port == 443 || proto == "http" && port == 80 {
		return proto + "://" + host
	}
	return proto + "://" + host + ":" + strconv.Itoa(port)
}

// noteProxied takes the address of an authorized request that a trusted
// proxy forwarded with its scheme, and stores it where it changed. Only a
// caller who holds settings counts: the headers are the proxy's only where
// it sets or strips them, and a proxy that passes a client's Forwarded or
// X-Forwarded-Host on would let a viewer choose the host the announcement
// names. A holder of settings could change the server's settings anyway.
func (s *Server) noteProxied(r *http.Request, p *principal) {
	st := s.opts.Store
	if st == nil || !p.has("settings") || !proxyHeaders(r.Header) || !s.trustedProxy(peerIP(r.RemoteAddr)) {
		return
	}
	proto, host, port := forwardedTarget(r.Header, r.Host)
	if proto == "" || host == "" || strings.ContainsAny(host, " /\\@?#%") {
		return
	}
	u := publicURL(proto, host, port)
	s.ProxiedURL() // loads the stored one first
	s.proxiedURL.mu.Lock()
	same := s.proxiedURL.v == u
	s.proxiedURL.v = u
	s.proxiedURL.mu.Unlock()
	if same {
		return
	}
	// The address comes from the proxy's headers, so the log names the
	// setting, not the value (GET /api/v1/system shows it).
	if err := st.SetSetting(context.WithoutCancel(r.Context()), store.ProxiedURLKey, u); err != nil {
		s.log.Warn("the proxy's address not stored", "setting", store.ProxiedURLKey, "error", err)
		return
	}
	s.log.Info("the proxy's address noted for the announcement", "setting", store.ProxiedURLKey)
}

// ProxiedURL is the address a trusted proxy serves the server at, as the
// last authorized request through it said; "" before any.
func (s *Server) ProxiedURL() string {
	s.proxiedURL.mu.Lock()
	defer s.proxiedURL.mu.Unlock()
	if !s.proxiedURL.loaded && s.opts.Store != nil {
		s.proxiedURL.loaded = true
		if v, err := s.opts.Store.SettingString(context.Background(), store.ProxiedURLKey); err == nil {
			s.proxiedURL.v = v
		}
	}
	return s.proxiedURL.v
}
