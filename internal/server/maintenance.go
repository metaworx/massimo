// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The maintenance mode (AP IncidentTools v1.0, Block 1; docs/api-v1.md,
// "Maintenance mode"): while the store's setting is on, every API route
// answers 503 maintenance, checked in the api wrapper before authorize,
// so that it holds in every mode of authentication. Let in are the routes
// of maintenanceOpen, a session the maintenance key opened, and the
// settings file's key from the box itself. Sessions and API keys are
// refused, not ended. The server's own work does not ask the mode. A
// session the maintenance key opened makes no credential that would
// outlive the mode (credentialRoutes, openSessionFrom). Event streams
// end (streamShut), and the proxies close (maintenance_follow.go). An
// owner's session switches it on from the page, the password entered just
// before (maintenanceOn; AP IncidentTools v1.1, Block 10).

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

var (
	codeMaintenance           = errorCode("maintenance", "the server is in maintenance mode")
	codeMaintenanceOffKeyOnly = errorCode("maintenance_off_key_only", "only a session the maintenance key opened switches the mode off; on the box: massimo maintenance off")
	codeMaintenanceSession    = errorCode("maintenance_session", "a session the maintenance key opened makes no session, key or token that would outlive the mode")

	codeMaintenanceOnSessionOnly = errorCode("maintenance_on_session_only", "only an owner's sign-in switches the maintenance mode on, no API key and no token; on the box: massimo maintenance on")
	codeMaintenanceNotHere       = errorCode("maintenance_not_here", "this server has no maintenance mode: nothing on it would switch the mode off again")
)

// maintenanceOpen are the routes the mode does not shut: each only closes
// a door or shows the box's own identity, but for the entry with the
// maintenance key.
var maintenanceOpen = map[string]bool{
	"GET /api/v1/key-statements":     true,
	"POST /api/v1/server-proof":      true,
	"POST /api/v1/tokens/revoke":     true,
	"POST /api/v1/maintenance/enter": true,
}

// credentialRoutes classifies, for a session the maintenance key opened,
// every route whose pattern names a token, a key or a handover (a path
// parameter aside), and the others that make a way in the mode's end would
// not take back: true refuses it (403 maintenance_session), false leaves
// it, for what it says beside it. The sign-ins that answer a session are
// refused in openSessionFrom, since the same routes give the password's
// proof, which such a session needs. User administration stays open, the
// one-time codes for other users among it: the incident's work, audited.
var credentialRoutes = map[string]bool{
	"POST /api/v1/me/handover":    true,
	"POST /api/v1/login/handover": true,
	"POST /api/v1/login/key":      true,
	// its step ends in a session the store makes before openSessionFrom
	"POST /api/v1/login/code":                     true,
	"POST /api/v1/users/{name}/tokens":            true,
	"POST /api/v1/users/{name}/tokens/{id}/rekey": true,
	"POST /api/v1/integrations/{uuid}/approve":    true, // makes its key
	// the own account's twins of the users' routes (profile_twins.go)
	"POST /api/v1/me/profile/tokens":            true,
	"POST /api/v1/me/profile/tokens/{id}/rekey": true,
	// a new mode, with a new key, is the command's on the box
	"POST /api/v1/maintenance/on": true,

	// an owner's invalidation is the incident's work, in the mode too (AP
	// IncidentTools v1.3, Block 7, P16-A): it ends ways in, and what it
	// makes, one's own new password (D17-A) and the other owners' one-time
	// codes, user administration gives such a session already
	"POST /api/v1/auth/end-sessions":     false,
	"POST /api/v1/auth/remove-passwords": false,
	// Block 9: it takes addresses' standing and makes nothing
	"POST /api/v1/auth/confirm-addresses": false,

	// make nothing: they read, check or end
	"POST /api/v1/login/handover/check":          false,
	"POST /api/v1/login/handover/discard":        false,
	"POST /api/v1/tokens/revoke":                 false,
	"DELETE /api/v1/me/token":                    false,
	"GET /api/v1/users/{name}/tokens":            false,
	"DELETE /api/v1/users/{name}/tokens/{id}":    false,
	"GET /api/v1/me/profile/tokens":              false,
	"DELETE /api/v1/me/profile/tokens/{id}":      false,
	"GET /api/v1/key-statements":                 false,
	"GET /api/v1/server-backup-keys":             false,
	"DELETE /api/v1/server-backup-keys/{uuid}":   false,
	"POST /api/v1/server-backups/{id}/check-key": false,
	// the life of a key that is there; no new secret
	"PUT /api/v1/users/{name}/tokens/{id}": false,
	"PUT /api/v1/me/profile/tokens/{id}":   false,
	// keys that backups are encrypted for, none that lets anyone in
	"POST /api/v1/server-backup-keys":                false,
	"POST /api/v1/server-backup-keys/{uuid}/confirm": false,
	"PUT /api/v1/server-backup-keys/{uuid}":          false,
	"POST /api/v1/server-backups/key-file/settle":    false,
	// the names a heating unit's source gave its units, no secret
	"GET /api/v1/unit-source-keys": false,
}

// fromMaintenance reports whether the request's bearer is a session the
// maintenance key opened, while the mode is on. A token that cannot be
// read counts as one.
func (s *Server) fromMaintenance(r *http.Request) bool {
	m := s.maintenance(r)
	secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !m.On || !ok || secret == "" {
		return false
	}
	tok, found, err := s.opts.Store.TokenByHash(r.Context(), store.HashToken(secret))
	if err != nil {
		logFailed(r.Context(), s.log, slog.LevelError, "api: token not resolved", err)
		return true
	}
	return found && m.Opened(tok)
}

// maintenance is the mode as the store has it now; off without a store,
// and on, with a line in the log, where the store cannot be read.
func (s *Server) maintenance(r *http.Request) store.Maintenance {
	if s.opts.Store == nil {
		return store.Maintenance{}
	}
	m, err := s.opts.Store.Maintenance(r.Context())
	if err != nil {
		logFailed(r.Context(), s.log, slog.LevelError, "api: maintenance mode not read; it counts as on", err)
	}
	return m
}

// healthMaintenance adds the mode to /healthz's answer h: maintenance is
// there while the mode is on alone, and beside it maintenance_key, false,
// where the mode of a phone's server has no key, which the app's App
// settings end and no key does (AP IncidentTools v1.2, Block 12, P12). A
// store that cannot be read says nothing of a key.
func (s *Server) healthMaintenance(r *http.Request, h map[string]any) {
	m, err := s.opts.Store.Maintenance(r.Context())
	if err != nil {
		logFailed(r.Context(), s.log, slog.LevelError, "api: maintenance mode not read; it counts as on", err)
	}
	if !m.On {
		return
	}
	h["maintenance"] = true
	if s.opts.NoMaintenanceSwitch && m.KeyHash == "" && (err == nil || errors.Is(err, store.ErrMaintenanceValue)) {
		h["maintenance_key"] = false
	}
}

// maintenanceShut reports whether the mode shuts the request on the route
// pattern out. Where the request passes by its token alone, a session the
// maintenance key opened or the settings file's key from the box itself,
// via is that token's id, which authorize must let in as well
// (admit), so that no other credential of the request does.
func (s *Server) maintenanceShut(r *http.Request, pattern string) (shut bool, via int64) {
	m := s.maintenance(r)
	if !m.On || maintenanceOpen[pattern] {
		return false, 0
	}
	ctx := r.Context()
	st := s.opts.Store
	secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || secret == "" {
		// a browser's stream carries no header, but a ticket
		if tok, found := s.streamToken(r); found && m.Opened(tok) {
			return false, tok.ID
		}
		return true, 0
	}
	// The settings file's key may be a word its owner chose: from the box,
	// where it opens the mode, a guess is counted and a locked address is
	// shut whatever it presents. From elsewhere no answer tells a guess
	// from the key.
	local := onTheBox(r)
	lockKey := store.LockoutAddr(s.clientIP(r))
	if local && s.limiter.lockedFor(ctx, lockKey) > 0 {
		return true, 0
	}
	hash := store.HashToken(secret)
	tok, found, err := st.TokenByHash(ctx, hash)
	if err != nil {
		logFailed(ctx, s.log, slog.LevelError, "api: token not resolved", err)
		return true, 0
	}
	if !found {
		if local && guessed(s.unknownToken(ctx, hash, time.Now())) && s.limiter.fail(ctx, lockKey) {
			s.logLockout(s.clientIP(r), "tokens")
		}
		return true, 0
	}
	switch {
	case m.Opened(tok):
		if _, err := s.principalFor(ctx, tok, time.Now()); err != nil {
			return true, 0
		}
		return false, tok.ID
	case local && tok.Kind == store.TokenAPI && tok.SettingsKey:
		return false, tok.ID
	}
	return true, 0
}

// streamToken is the token an event stream's request would open it with
// in place of a header: its ticket's, not used up, or ?token='s.
func (s *Server) streamToken(r *http.Request) (store.Token, bool) {
	if r.Method != http.MethodGet || !strings.HasSuffix(r.URL.Path, "/events") {
		return store.Token{}, false
	}
	q := r.URL.Query()
	if p, ok := s.tickets.peek(q.Get("ticket"), s.streamTarget(r.Context(), r)); ok {
		return p.token, p.named()
	}
	secret := q.Get("token")
	if secret == "" {
		return store.Token{}, false
	}
	tok, found, err := s.opts.Store.TokenByHash(r.Context(), store.HashToken(secret))
	if err != nil {
		logFailed(r.Context(), s.log, slog.LevelError, "api: token not resolved", err)
		return store.Token{}, false
	}
	return tok, found
}

// streamShut reports whether the mode ends, or does not open, the event
// stream of p: every one but that of a session the maintenance key
// opened.
func (s *Server) streamShut(r *http.Request, p *principal) bool {
	m := s.maintenance(r)
	return m.On && !(p.named() && m.Opened(p.token))
}

// onTheBox reports whether a request comes from the box itself: its TCP
// peer is loopback and it carries no header a proxy would add (forwarded,
// proxyHeaders, and the wider proxyHeader), whatever
// Options.TrustedProxies says.
func onTheBox(r *http.Request) bool {
	ip := net.ParseIP(peerIP(r.RemoteAddr))
	return ip != nil && ip.IsLoopback() && !forwarded(r) && !proxyHeaders(r.Header) && !proxyHeader(r)
}

// admit is authorize behind the maintenance mode, for the api wrapper and
// for a handler that asks again after a long body.
func (s *Server) admit(w http.ResponseWriter, r *http.Request, pattern, capability string, route routeMode) (*principal, bool) {
	shut, via := s.maintenanceShut(r, pattern)
	if shut {
		writeRefusal(w, refuse(http.StatusServiceUnavailable, codeMaintenance))
		return nil, false
	}
	p, ok := s.authorize(w, r, capability, route)
	// a route without authentication takes no credential: the pass above
	// is all there is
	if ok && via != 0 && capability != capNone && p.token.ID != via {
		writeRefusal(w, refuse(http.StatusServiceUnavailable, codeMaintenance))
		return p, false
	}
	if ok && credentialRoutes[pattern] && s.fromMaintenance(r) {
		writeRefusal(w, refuse(http.StatusForbidden, codeMaintenanceSession))
		return p, false
	}
	return p, ok
}

// maintenanceEnterRequest is the body of POST /api/v1/maintenance/enter.
type maintenanceEnterRequest struct {
	Key string `json:"key"`
}

// maintenanceEnter handles POST /api/v1/maintenance/enter: a session of
// the maintenance key's user, noted in the mode. A wrong key is refused
// and counted against the address as a sign-in's wrong password is, and
// so is any key while the mode is off. A session of a user that needs a
// second factor is limited until it gives one, as one of a sign-in
// without it.
func (s *Server) maintenanceEnter(w http.ResponseWriter, r *http.Request) error {
	st := s.opts.Store
	if st == nil {
		return refuse(http.StatusUnauthorized, codeTokenWrong) // no store, no key
	}
	ctx := r.Context()
	ip := s.clientIP(r)
	key := store.LockoutAddr(ip)
	if err := s.lockedOut(w, ctx, key, ""); err != nil {
		return err
	}
	var req maintenanceEnterRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxProofBody)).Decode(&req); err != nil || req.Key == "" {
		return fail(http.StatusBadRequest, `the body is {"key": "…"}`)
	}
	wrong := func() error {
		if s.limiter.fail(ctx, key) {
			s.logLockout(ip, "tokens")
		}
		return refuse(http.StatusUnauthorized, codeTokenWrong)
	}
	hash := store.HashToken(req.Key)
	m := s.maintenance(r)
	if !m.On || m.KeyHash == "" || !tokenMatches(m.KeyHash, hash) {
		return wrong()
	}
	users, err := st.Users(ctx)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	var u store.User
	for _, x := range users {
		if x.UUID == m.User {
			u = x
		}
	}
	if u.ID == 0 {
		return wrong()
	}
	auditTarget(r, "user:"+u.Name)
	now := time.Now()
	if err := mayOpen(u, now); err != nil {
		return err
	}
	tok, secret, err := st.EnterMaintenance(ctx, hash, sessionLabel(r, ""), now.Add(SessionLifetime))
	if errors.Is(err, store.ErrMaintenanceKey) {
		return wrong() // switched off, or given a new key, meanwhile
	}
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	s.limiter.succeed(ctx, key)
	if err := st.TouchToken(ctx, tok.ID, ip, time.Time{}, ""); err != nil {
		logFailed(ctx, s.log, slog.LevelWarn, "api: session not touched", err)
	}
	s.logSignInWith("login", u.Name, u.ID, ip, "", "")
	answer, err := s.sessionAnswer(r, u, tok, secret, nil, false)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// maintenanceOnRequest is the body of POST /api/v1/maintenance/on, which
// may be left out.
type maintenanceOnRequest struct {
	// KeepProxies leaves the Cube proxies and discovery open, as
	// maintenance on -proxies keep does (D6-B).
	KeepProxies bool `json:"keep_proxies"`
}

// maintenanceOnAnswer is the answer of POST /api/v1/maintenance/on: the
// maintenance key, which nothing else ever gives or keeps, and since when
// the mode is on.
type maintenanceOnAnswer struct {
	Key   string    `json:"key"`
	Since time.Time `json:"since"`
}

// maintenanceOn handles POST /api/v1/maintenance/on (AP IncidentTools
// v1.1, Block 10; D7-D, D21-A, D22-A): an owner's own session, with the
// password entered on it in the last 5 minutes or a proof of it, switches
// the mode on and is answered the maintenance key of its own user, once.
// The mode shuts that session out from then on, as every other. A mode
// that is on is left as it is, its key with it. The key goes into the
// answer alone: no line, row, alert or error holds it, and the route keeps
// no command to replay (noCommand).
func (s *Server) maintenanceOn(w http.ResponseWriter, r *http.Request) error {
	p := principalOf(r)
	st := s.opts.Store
	if st == nil || !p.named() {
		return refuse(http.StatusForbidden, codeCapabilityOwnerOnly)
	}
	auditTarget(r, "server")
	// an API key, the settings file's among them, proves no person is there
	if p.token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, codeMaintenanceOnSessionOnly)
	}
	if s.opts.NoMaintenanceSwitch {
		return refuse(http.StatusForbidden, codeMaintenanceNotHere)
	}
	var req maintenanceOnRequest
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	key, err := store.NewSecret()
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	m := store.Maintenance{Since: time.Now().UTC().Truncate(time.Second), By: p.user.Name, KeepProxies: req.KeepProxies,
		KeyHash: store.HashToken(key), User: p.user.UUID}
	err = st.SwitchMaintenanceOn(r.Context(), m)
	if errors.Is(err, store.ErrMaintenanceOn) {
		return refuse(http.StatusServiceUnavailable, codeMaintenance)
	}
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	// At once, so that the closing lines name the user: the tick and a
	// client's a: close a window too, for nobody.
	s.closeResetWindows(p.user.ID, p.realUserID())
	// one entry of the password switches on once
	s.forgetMarks(p.token.ID)
	s.streamNudge.nudge()
	remote := s.clientIP(r)
	s.log.Warn("api: maintenance mode on", "user", p.user.Name, "remote", remote, "proxies_kept", m.KeepProxies)
	ev := maintenanceEvent(true, map[string]any{"by": p.user.Name, "remote": remote, "proxies_kept": m.KeepProxies, "since": m.Since})
	ev.userID = p.user.ID
	s.logServer(ev)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, maintenanceOnAnswer{Key: key, Since: m.Since})
	return nil
}

// maintenanceOff handles POST /api/v1/maintenance/off, for a session the
// maintenance key opened alone: the mode goes off, and every session the
// key opened ends, this one with them.
func (s *Server) maintenanceOff(w http.ResponseWriter, r *http.Request) error {
	p := principalOf(r)
	if s.opts.Store == nil || !p.named() {
		return refuse(http.StatusForbidden, codeMaintenanceOffKeyOnly)
	}
	auditTarget(r, "server")
	ended, done, err := s.opts.Store.ClearMaintenanceBy(r.Context(), p.token)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !done {
		return refuse(http.StatusForbidden, codeMaintenanceOffKeyOnly)
	}
	s.forgetMarks(p.token.ID)
	s.streamNudge.nudge()
	remote := s.clientIP(r)
	s.log.Info("api: maintenance mode off", "user", p.user.Name, "remote", remote, "sessions_ended", ended)
	ev := maintenanceEvent(false, map[string]any{"by": p.user.Name, "remote": remote})
	ev.userID = p.user.ID
	s.logServer(ev)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// maintenanceEvent is the log's line of the mode: at warn while it is on,
// written at the page's switch, at the switch of a phone's app and at each
// start, an alert for who holds audit (logalerts.go), and at info when it
// goes off, which settles the alert.
func maintenanceEvent(on bool, summary map[string]any) event {
	level := "info"
	if on {
		level = "warn"
	}
	summary["on"] = on
	// the kind as a literal, which TestWrittenKindsAreListed reads
	return event{Kind: "maintenance", Source: "server", Level: level, Time: time.Now(), audit: true, Summary: summary}
}

// CommandLineMaintenanceOff is the log's line of the mode switched off on
// the server's command line, for the command to write into the store.
func CommandLineMaintenanceOff() store.Event {
	return storedEvent(0, maintenanceEvent(false, map[string]any{"via": "cli"}))
}

// AppMaintenance is the log's line of the mode switched on or off in the
// app of a phone, since the time given where on, for the core to write into
// the store (AP IncidentTools v1.2, Block 12).
func AppMaintenance(on bool, since time.Time) store.Event {
	summary := map[string]any{"via": "app"}
	if on {
		summary["proxies_kept"], summary["since"] = false, since
	}
	return storedEvent(0, maintenanceEvent(on, summary))
}

// CommandLineInvalidated is the log's line of a step of the invalidation
// run on the server's command line (massimo user end-sessions,
// remove-passwords, end-keys), at warn and an alert until a person settles
// it (logalerts.go): counts, no names. The command writes it into the
// store.
func CommandLineInvalidated(step string, sessions, passwords, keys int) store.Event {
	// the kind as a literal, which TestWrittenKindsAreListed reads
	ev := event{Kind: "invalidated", Source: "server", Level: "warn", Time: time.Now(), audit: true,
		Summary: map[string]any{"step": step, "via": "cli", "sessions": sessions, "passwords": passwords, "keys": keys}}
	return storedEvent(0, ev)
}

// CommandLineAddresses is the log's line of massimo user confirm-addresses,
// as CommandLineInvalidated's of a step: the count, no address.
func CommandLineAddresses(addresses int) store.Event {
	// the kind as a literal, which TestWrittenKindsAreListed reads
	ev := event{Kind: "invalidated", Source: "server", Level: "warn", Time: time.Now(), audit: true,
		Summary: map[string]any{"step": store.StepAddresses, "via": "cli", "addresses": addresses}}
	return storedEvent(0, ev)
}
