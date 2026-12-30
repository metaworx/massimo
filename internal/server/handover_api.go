// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A browser takes its session to the home address (AP ServerTrust, Block
// 14, D46-B, D52-A; docs/api-v1.md, "A session taken to the home
// address"). A session of a sign-in is given a handover token, which the
// page puts into the link "Open at home address"; the page at home
// exchanges it for a session of its own, and the exchange ends the one it
// came from. The token is exchanged at the box's home address alone: from
// the home network, straight to the box, under one of the names the app's
// link lists (notHome). The page at home asks first whether the exchange
// would take the token, so that it asks its user nothing about a link the
// box refuses (Block 20), and discards one its user does not take, both by
// the same rule. Every refusal of the three is logged, with its reason and
// the peer, never the token.

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/store"
)

// handoverLogEvery is how long a refused handover is not logged at warn again
// for the same address and reason.
const handoverLogEvery = 5 * time.Minute

// postMyHandover handles POST /api/v1/me/handover: a handover token for the
// session that calls, in the place of any it holds. It is given to a session
// of a sign-in alone: an API key, a session made from a key, a call of an
// integration, on a user's behalf or not, and a session handed over are
// refused. It is not audited: the page renews the token while it is
// connected, and a token is audited as it is exchanged.
func (s *Server) postMyHandover(w http.ResponseWriter, r *http.Request) error {
	p := principalOf(r)
	if !p.named() || p.token.Kind != store.TokenSession || p.token.ParentID != 0 || p.integration != nil || p.actsFor != nil {
		return refuse(http.StatusForbidden, codeHandoverRefused)
	}
	secret, until, err := s.opts.Store.SetHandover(r.Context(), p.token.ID)
	if errors.Is(err, store.ErrNoToken) {
		return refuse(http.StatusForbidden, codeHandoverRefused)
	}
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": secret, "expires_at": until})
	return nil
}

// handoverRequest is the body of POST /api/v1/login/handover. The token is
// named token, which an audit row never keeps (secretFields).
type handoverRequest struct {
	Token string `json:"token"`
}

// noALPNReason is the reason of a handshake that negotiated no protocol.
const noALPNReason = "no ALPN in the TLS handshake (a proxy that ends TLS may send none)"

// notHome is why a request did not come from the home network straight to
// one of the box's addresses there, "" where it did: over TLS, from a
// private or link-local address, or a global IPv6 one inside the prefix of
// one of the box's own interfaces (an IPv6 network of the box's has its
// global addresses at home too), that is neither the loopback, one of the
// box's own nor a trusted proxy, with no header a proxy adds, its Host one of
// the LAN addresses the app's link lists and the name in TLS's SNI, where it
// sends one, the Host's. A forwarder that passes the TCP connection through
// unread adds no header: one routing by a public name is told by the SNI,
// another is not told apart, nor is a container's port publishing that
// rewrites the source address (docs/reverse-proxy.md). A handshake that
// negotiated no protocol (no ALPN) is refused too, being what a proxy that
// ends TLS may send.
func (s *Server) notHome(r *http.Request) string {
	switch {
	case r.TLS == nil:
		return "no TLS"
	case proxyHeader(r):
		return "a header a proxy adds"
	case !sniNames(r.TLS.ServerName, r.Host):
		return "the name in SNI is not the Host's"
	}
	peer := peerIP(r.RemoteAddr)
	if s.trustedProxy(peer) {
		return "the peer is a trusted proxy"
	}
	a, err := netip.ParseAddr(peer)
	if err != nil || a.IsLoopback() || !(a.IsPrivate() || a.IsLinkLocalUnicast() || s.inOwnIPv6Prefix(a)) {
		return "the peer is no address of the home network"
	}
	if s.ownAddress(a) {
		return "the peer is the box's own address"
	}
	if reach, link := s.appLink(); link.Node == "" || !applink.AtHome(reach, r.Host) {
		return "the Host is no home address of the box"
	}
	// A net for a proxy that ends TLS and sends no ALPN: every browser
	// offers h2 or http/1.1 (from memory, not verified), and the listener
	// offers both (certs.Config). Which proxies send none is from memory
	// too and unverified (nginx's default is the one the browser checks
	// run). A proxy that offers ALPN and a TCP forwarder pass, so a refusal
	// proves a proxy no more than a pass proves a browser (D61-B;
	// docs/api-v1.md). The last test, so that the reason names the one
	// refusal nothing else explains.
	if r.TLS.NegotiatedProtocol == "" {
		return noALPNReason
	}
	return ""
}

// logHandoverRefused writes the log's line of a refused check, exchange or
// discard of a handover token: the reason, the peer and the Host, never the
// token. These requests need no sign-in, so the line is a warning once for an
// address and a reason in handoverLogEvery and a debug line for the rest.
func (s *Server) logHandoverRefused(r *http.Request, reason string) {
	peer := peerIP(r.RemoteAddr)
	level := slog.LevelDebug
	if s.handoverRefusals.due(peer+" "+reason, time.Now()) {
		level = slog.LevelWarn
	}
	s.log.Log(r.Context(), level, "api: handover refused, "+reason, "peer", peer, "path", r.URL.Path, "host", cutLabel(r.Host))
}

// sniNames reports whether the name a TLS client sent (SNI) is the host of
// the request: a browser sends the name it connects to, and none for an IP
// address.
func sniNames(sni, host string) bool {
	if sni == "" {
		return true
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.EqualFold(strings.TrimSuffix(sni, "."), strings.TrimSuffix(host, "."))
}

// ownAddress reports whether a is an address of one of the box's
// interfaces, whose connections are the box's own as the loopback's are;
// true where they cannot be read.
func (s *Server) ownAddress(a netip.Addr) bool {
	nets := s.hostNetworks()
	ip := net.IP(a.AsSlice())
	for _, n := range nets {
		if n.IP.Equal(ip) {
			return true
		}
	}
	return len(nets) == 0
}

// tunnelPrefixes are the IPv6 prefixes of the tunnels that give every host of
// the internet an address of them: 6to4 and Teredo. No peer in them is at
// home, whatever an interface says.
var tunnelPrefixes = []netip.Prefix{netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("2001::/32")}

// inOwnIPv6Prefix reports whether a is a global IPv6 address inside the
// prefix of one of the box's interfaces: on an IPv6 home network the
// browsers have global addresses of the network's prefix, which no private
// range names. Only a prefix of 64 bits or more, which a home network is
// (the far end of a /127 is the box's own link and a /128 is the box
// alone), of an interface that is up and no tunnel (homeNetworks), counts,
// and no address of 6to4 or Teredo. An IPv4 prefix does not count, a public
// one being a hosting provider's, not a home.
func (s *Server) inOwnIPv6Prefix(a netip.Addr) bool {
	a = a.Unmap()
	if !a.Is6() || !a.IsGlobalUnicast() {
		return false
	}
	for _, t := range tunnelPrefixes {
		if t.Contains(a) {
			return false
		}
	}
	ip := net.IP(a.AsSlice())
	for _, n := range s.homeNetworks() {
		if ones, bits := n.Mask.Size(); n.IP.To4() == nil && bits == 128 && ones >= 64 && ones < 127 && n.Contains(ip) {
			return true
		}
	}
	return false
}

// proxyHeader reports whether a request carries a header a proxy adds.
func proxyHeader(r *http.Request) bool {
	for name := range r.Header {
		switch n := strings.ToLower(name); n {
		case "x-real-ip", "forwarded", "cf-connecting-ip", "true-client-ip", "via":
			return true
		default:
			if strings.HasPrefix(n, "x-forwarded-") {
				return true
			}
		}
	}
	return false
}

// discardHandover handles POST /api/v1/login/handover/discard: the token
// the body holds is good no longer, as the page at home asks where its user
// does not take the session. It needs the token alone, is taken from home as
// the exchange is, and ends the token and nothing else. It answers the same
// for a token the box does not know, so that it says nothing and counts
// nothing.
func (s *Server) discardHandover(w http.ResponseWriter, r *http.Request) error {
	req, err := s.handoverAtHome(w, r)
	if err != nil {
		return err
	}
	if err := s.opts.Store.DiscardHandover(r.Context(), req.Token); err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// maxHandoverBody bounds the body of a check, an exchange and a discard,
// which holds a token alone.
const maxHandoverBody = 1 << 10

// handoverAtHome reads the token of a request without a sign-in: where the
// request does not come from home the token is not read, so that it is
// neither used up nor counted. Of the body no more than maxHandoverBody is
// read: nothing else bounds the discard's, which has no audit.
func (s *Server) handoverAtHome(w http.ResponseWriter, r *http.Request) (handoverRequest, error) {
	var req handoverRequest
	if err := s.loginMode(r.Context()); err != nil {
		s.logHandoverRefused(r, "the server has no users or no store")
		return req, err
	}
	if reason := s.notHome(r); reason != "" {
		s.logHandoverRefused(r, reason)
		return req, refuse(http.StatusForbidden, codeHandoverNotHome)
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxHandoverBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		s.logHandoverRefused(r, "the body holds no token")
		return req, fail(http.StatusBadRequest, "the body has \"token\"")
	}
	return req, nil
}

// handoverUnlocked refuses a check or an exchange from an address that is
// locked out, before its token is looked up.
func (s *Server) handoverUnlocked(w http.ResponseWriter, r *http.Request) error {
	err := s.lockedOut(w, r.Context(), store.LockoutAddr(s.clientIP(r)), "")
	if err != nil {
		s.logHandoverRefused(r, "the address is locked out")
	}
	return err
}

// handoverRefusal is the answer to what the store refused a check or an
// exchange for, the same for both. A token the box does not know counts
// against the address, as a wrong bearer does.
func (s *Server) handoverRefusal(r *http.Request, err error) error {
	var refused *httpError
	switch {
	case errors.Is(err, store.ErrNoHandover):
		s.logHandoverRefused(r, "the token is unknown")
		if ip := s.clientIP(r); s.limiter.fail(r.Context(), store.LockoutAddr(ip)) {
			s.logLockout(ip, "tokens")
		}
		return refuse(http.StatusUnauthorized, codeHandoverGone)
	case errors.Is(err, store.ErrHandoverEnded):
		s.logHandoverRefused(r, "the token has ended")
		return refuse(http.StatusUnauthorized, codeHandoverGone)
	case errors.As(err, &refused):
		why := "the account may not sign in"
		if refused.code != nil {
			why += " (" + refused.code.name + ")"
		}
		s.logHandoverRefused(r, why)
		return refused
	}
	return fail(http.StatusInternalServerError, "%v", err)
}

// checkHandover handles POST /api/v1/login/handover/check: 204 where the
// exchange of the body's token would be taken now, else what the exchange
// would answer. It changes nothing but what a refused exchange changes too:
// the token is not used up, and a passing check lifts no count of the
// address's, so that a token held buys no guesses. The page at home asks it
// before it asks its user (Block 20).
func (s *Server) checkHandover(w http.ResponseWriter, r *http.Request) error {
	req, err := s.handoverAtHome(w, r)
	if err != nil {
		return err
	}
	if err := s.handoverUnlocked(w, r); err != nil {
		return err
	}
	now := time.Now()
	from, u, err := s.opts.Store.CheckHandover(r.Context(), req.Token, func(u store.User) error { return mayOpen(u, now) })
	if err != nil {
		return s.handoverRefusal(r, err)
	}
	auditHandoverCheck(r, u, from)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// loginHandover handles POST /api/v1/login/handover: a session of the user
// whose handover token the body holds, in place of the session that was
// given it, which ends (D52-A). It is answered as a sign-in is. The new
// session has the second factor's mark of the old one and neither a password
// nor a code entered on it, so that its first change that gives access asks
// for the password, and it gets no handover token of its own.
func (s *Server) loginHandover(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	req, err := s.handoverAtHome(w, r)
	if err != nil {
		return err
	}
	if err := s.handoverUnlocked(w, r); err != nil {
		return err
	}
	ip := s.clientIP(r)
	st := s.opts.Store
	now := time.Now()
	got, err := st.ExchangeHandover(ctx, req.Token, now.Add(SessionLifetime), func(old string) string {
		if old == "" {
			return "Moved home"
		}
		return cutLabel("Moved home from " + old)
	}, func(u store.User) error { return mayOpen(u, now) })
	if err != nil {
		return s.handoverRefusal(r, err)
	}
	s.limiter.succeed(ctx, store.LockoutAddr(ip))
	s.forgetMarks(got.From.ID)
	auditHandover(r, got)
	if err := st.TouchToken(ctx, got.To.ID, ip, time.Time{}, ""); err != nil {
		logFailed(ctx, s.log, slog.LevelWarn, "api: session not touched", err)
	}
	s.log.Info("api: session handed over", "user", got.User.Name, "from", got.From.ID, "to", got.To.ID, "remote", ip)
	s.logSignIn("login", got.User.Name, got.User.ID, ip)
	// The session is made and the old one ended: the answer goes out whatever
	// the request's context says by now.
	answer, err := s.sessionAnswer(r.WithContext(context.WithoutCancel(ctx)), got.User, got.To, got.Secret, nil, false)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, answer)
	return nil
}
