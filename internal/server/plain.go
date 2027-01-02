// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Plain HTTP on a server that terminates TLS itself (AP ServerTrust v1.1,
// Block 5, D8-B): the port answers it for this computer itself, for the
// trusted proxies and for the callers MASSIMO_PLAIN_HTTP names. From
// anyone else a GET or HEAD is redirected to https:// on the same port,
// and any other request is refused, so that no password or key is taken
// from a network in plain text. A request with a forwarding header from
// such a caller is refused whatever its method: it is a reverse proxy
// that is not trusted, whose Host is its own name and not this port's.
// The caller is the TCP peer, never what a forwarding header says.
// Where Options.NoPlainHTTP is set, nobody is answered in plain HTTP, this
// computer itself included.

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/env"
)

// PlainHTTP names the callers answered in plain HTTP beside this computer
// itself and the trusted proxies: All of them, or those From holds. The
// zero value names none.
type PlainHTTP struct {
	All  bool
	From []netip.Prefix
}

// String is the setting as the log says it: all, the ranges, or off.
func (p PlainHTTP) String() string {
	switch {
	case p.All:
		return "all"
	case len(p.From) == 0:
		return "off"
	}
	return strings.Join(prefixStrings(p.From), ",")
}

// ParsePlainHTTP reads serve's -plain-http, whose default is
// MASSIMO_PLAIN_HTTP: addresses and CIDRs separated by commas or spaces,
// as ParseTrustedProxies reads them, or all; off, like an empty value,
// names nobody. An entry that is none of these is a *StartCheckError.
func ParsePlainHTTP(v string) (PlainHTTP, error) {
	var out PlainHTTP
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == ';' || r == '\t' }) {
		switch {
		case strings.EqualFold(f, "all"):
			out.All = true
		case strings.EqualFold(f, "off"):
		default:
			p, ok := readPrefix(f, true)
			if !ok {
				return PlainHTTP{}, &StartCheckError{Check: StartPlainHTTP, Variable: env.PlainHTTP, Value: f,
					Err: fmt.Errorf("-plain-http or %s: %q is neither an address, a CIDR nor all", env.PlainHTTP, f)}
			}
			out.From = append(out.From, unmapPrefix(p))
		}
	}
	return out, nil
}

// plainAllowed reports whether a plain request is answered: from this
// computer, by its loopback or by the address the connection reached,
// from a trusted proxy, or from a caller PlainHTTP names; never with
// NoPlainHTTP.
func (s *Server) plainAllowed(r *http.Request) bool {
	if s.opts.NoPlainHTTP {
		return false
	}
	if s.opts.PlainHTTP.All {
		return true
	}
	peer := peerIP(r.RemoteAddr)
	a, err := netip.ParseAddr(peer)
	if err != nil {
		return false
	}
	a = a.Unmap()
	if a.IsLoopback() || s.trustedProxy(peer) {
		return true
	}
	if local, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok && peerIP(local.String()) == peer {
		return true
	}
	for _, p := range s.opts.PlainHTTP.From {
		if p.Contains(a.WithZone("")) {
			return true
		}
	}
	return false
}

// httpsTarget is r's address with https://, on the port the client used:
// false where r names no host. A Host without a port is the port of
// plain HTTP, 80, which https:// then has to name.
func httpsTarget(r *http.Request) (string, bool) {
	host := r.Host
	if host == "" {
		return "", false
	}
	if _, _, err := net.SplitHostPort(host); err != nil {
		host = net.JoinHostPort(strings.TrimSuffix(strings.TrimPrefix(host, "["), "]"), "80")
	}
	u := url.URL{Scheme: "https", Host: host, Path: r.URL.Path, RawPath: r.URL.RawPath, RawQuery: r.URL.RawQuery}
	return u.String(), true
}

// proxied reports whether a request carries what a reverse proxy adds:
// a header that names another client (forwarded), or the scheme or host
// the client asked.
func proxied(r *http.Request) bool {
	return forwarded(r) || r.Header.Get("X-Forwarded-Proto") != "" || r.Header.Get("X-Forwarded-Host") != ""
}

// refusePlain answers a plain request from a caller plain HTTP is not
// for: a GET or HEAD with a redirect to https://, any other with 403
// plain_http_refused. The redirect is temporary and not to be cached, so
// that naming the caller takes effect at once. A request through a proxy
// gets the 403, which names MASSIMO_TRUSTED_PROXIES, for every method:
// the redirect would send its client to the proxy's name with this
// port's number, or port 80. The log says the setting that allows the
// caller, once a minute for one address.
func (s *Server) refusePlain(w http.ResponseWriter, r *http.Request) {
	peer := peerIP(r.RemoteAddr)
	target, ok := httpsTarget(r)
	viaProxy := proxied(r)
	redirect := ok && !viaProxy && (r.Method == http.MethodGet || r.Method == http.MethodHead)
	if s.plainRefusals.due(peer, time.Now()) {
		answer, setting := "refused", "name the caller in "+env.PlainHTTP+" (massimo service install -plain-http), or call https://"
		if redirect {
			answer = "redirected to https://"
		}
		if viaProxy {
			setting = "a reverse proxy at this address is to be named in " + env.TrustedProxies
		}
		if s.opts.NoPlainHTTP {
			setting = "this server answers no plain HTTP: call https://"
		}
		s.log.Warn("api: plain HTTP refused", "remote", peer, "method", r.Method, "path", r.URL.Path, "answer", answer, "allow", setting)
	}
	w.Header().Set("Cache-Control", "no-store")
	if redirect {
		http.Redirect(w, r, target, http.StatusFound)
		return
	}
	writeRefusal(w, refuse(http.StatusForbidden, codePlainHTTPRefused))
}

// plainRefusedEvery is how often the log says that one address was
// refused plain HTTP.
const plainRefusedEvery = time.Minute

// plainRefusals keeps when an address's refusal was last said, at most
// maxTracked of them; every is how long an address is not said again, zero
// for plainRefusedEvery.
type plainRefusals struct {
	every time.Duration
	mu    sync.Mutex
	at    map[string]time.Time
}

// due reports whether the refusal of addr is to be said now, and notes
// that it was.
func (p *plainRefusals) due(addr string, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	every := p.every
	if every == 0 {
		every = plainRefusedEvery
	}
	if last, ok := p.at[addr]; ok && now.Sub(last) < every {
		return false
	}
	if p.at == nil {
		p.at = map[string]time.Time{}
	}
	if len(p.at) >= maxTracked {
		for a, t := range p.at {
			if now.Sub(t) >= every {
				delete(p.at, a)
			}
		}
		if len(p.at) >= maxTracked {
			return false
		}
	}
	p.at[addr] = now
	return true
}
