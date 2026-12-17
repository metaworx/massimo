// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A browser takes its session to the home address (AP ServerTrust, Block
// 14, D46-B, D52-A; docs/api-v1.md, "Taking a session to the home
// address"). A session of a sign-in is given a handover token, which the
// page puts into the link "Open at home address"; the page at home
// exchanges it for a session of its own, and the exchange ends the one it
// came from. The token is exchanged at the box's home address alone: from
// the home network, straight to the box, under one of the names the app's
// link lists (atHome).

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/store"
)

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

// atHome reports whether a request came from the home network straight to
// one of the box's addresses there: over TLS, from a private or link-local
// address that is neither the loopback nor a trusted proxy, with no header
// a proxy adds, its Host one of the LAN addresses the app's link lists. A
// proxy that passes the TCP connection through unread adds no header and is
// not told apart (docs/reverse-proxy.md).
func (s *Server) atHome(r *http.Request) bool {
	if r.TLS == nil || proxyHeader(r) {
		return false
	}
	peer := peerIP(r.RemoteAddr)
	a, err := netip.ParseAddr(peer)
	if err != nil || a.IsLoopback() || !(a.IsPrivate() || a.IsLinkLocalUnicast()) || s.trustedProxy(peer) {
		return false
	}
	reach, link := s.appLink()
	return link.Node != "" && applink.AtHome(reach, r.Host)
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

// loginHandover handles POST /api/v1/login/handover: a session of the user
// whose handover token the body holds, in place of the session that was
// given it, which ends (D52-A). It is answered as a sign-in is. The new
// session has the second factor's mark of the old one and neither a password
// nor a code entered on it, so that its first change that gives access asks
// for the password, and it gets no handover token of its own.
func (s *Server) loginHandover(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.loginMode(ctx); err != nil {
		return err
	}
	// Before the token is read: where the request does not come from home it
	// is neither used up nor counted.
	if !s.atHome(r) {
		return refuse(http.StatusForbidden, codeHandoverNotHome)
	}
	var req handoverRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "the body has \"token\"")
	}
	ip := s.clientIP(r)
	addrKey := store.LockoutAddr(ip)
	if err := s.lockedOut(w, ctx, addrKey, ""); err != nil {
		return err
	}
	st := s.opts.Store
	now := time.Now()
	got, err := st.ExchangeHandover(ctx, req.Token, now.Add(SessionLifetime), func(old string) string {
		if old == "" {
			return "Moved home"
		}
		return cutLabel("Moved home from " + old)
	}, func(u store.User) error { return mayOpen(u, now) })
	var refused *httpError
	switch {
	case errors.Is(err, store.ErrNoHandover):
		// A wrong token counts against the address, as a wrong bearer does.
		if s.limiter.fail(ctx, addrKey) {
			s.logLockout(ip, "tokens")
		}
		return refuse(http.StatusUnauthorized, codeHandoverGone)
	case errors.Is(err, store.ErrHandoverEnded):
		return refuse(http.StatusUnauthorized, codeHandoverGone)
	case errors.As(err, &refused):
		return refused
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	}
	s.limiter.succeed(ctx, addrKey)
	s.forgetMarks(got.From.ID)
	auditHandover(r, got)
	if err := st.TouchToken(ctx, got.To.ID, ip, time.Time{}, ""); err != nil {
		logFailed(ctx, s.log, slog.LevelWarn, "api: session not touched", err)
	}
	s.log.Info("api: session handed over", "user", got.User.Name, "from", got.From.ID, "to", got.To.ID, "remote", ip)
	s.logSignIn("login", got.User.Name, got.User.ID, ip)
	// The session is made and the old one ended: the answer goes out whatever
	// the request's context says by now.
	answer, err := s.sessionAnswer(r.WithContext(context.WithoutCancel(ctx)), got.User, got.To, got.Secret)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, answer)
	return nil
}
