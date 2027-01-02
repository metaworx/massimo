// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Authentication (docs/store.md section 6): who a request comes from
// and what it may do. A server runs in one of three modes. Without a
// store (serve -addr) the one token of Options.Token is checked as it
// always was. With a store and no regular user yet, an integration's
// users not counting (store.CountUsers), the API is open and every
// request may do everything; POST /api/v1/users then creates the first
// owner (users_api.go). With users, every request carries a session or
// an API token, resolved through the store to its user, whose role
// grants the capabilities; a route is registered with the capability it
// needs (server.go) and refused with 403 without it. Failed checks are
// counted per address, and for a login per user name, and lock the key
// out for a while; with a store the counters survive a restart. A token
// the server issued and that ended is refused as a wrong one is, but
// guesses nothing, and is not counted.

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/store"
)

// Defaults of the failed-token limit, the stream tickets and the
// sessions.
const (
	// DefaultAuthFailures failed token checks from one address within
	// DefaultAuthWindow lock that address out for DefaultAuthLockout.
	DefaultAuthFailures = 10
	DefaultAuthWindow   = time.Minute
	DefaultAuthLockout  = 5 * time.Minute
	// TicketLifetime is how long a stream ticket can be redeemed.
	TicketLifetime = time.Minute
	// SessionLifetime is how long a web session lasts from its last
	// use; a use moves its end.
	SessionLifetime = 30 * 24 * time.Hour
	// touchEvery bounds the writes of a token's last use and a
	// session's end to one an hour, so that a page polling every ten
	// seconds is not a write every ten seconds.
	touchEvery = time.Hour
	// maxTracked bounds the addresses the limiter and the tickets keep;
	// beyond it, expired entries are dropped first, then the oldest.
	maxTracked = 4096
	// tokenQueryDeprecated is the Deprecation header (RFC 9745) of a
	// stream opened with ?token=: deprecated since 2026-11-05.
	tokenQueryDeprecated = "@1793836800"
)

// capabilities lists every capability of the table in docs/api-v1.md
// ("Authentication") in its order; TestCapabilityTableCoversRoutes
// holds the table to it, and TestPageCapabilitiesAreTheServers the
// page's copy. A route is registered with one of them; the roles' sets
// are rows of the store, and what a capability includes is includes'.
// preferences keeps one's settings, notifications is being told (AP
// IntegrationLeftovers, D7-C): neither includes the other.
var capabilities = []string{
	"read", "preferences", "notifications", "setpoint", "lock", "configure", "rename", "structure", "pair", "discover", "backup", "restore", "repair",
	"guests", "users", "passwords", "roles", "roles.disable", "capabilities", "cubes", "cubes.reboot", "factory.reset", "settings", "update", "restart", "reboot", "audit",
	"auth", "integrations", "apartments", "units.read", "units.control", "backup.server", "backup.retry", capMail,
}

// capMail is account mail's capability (AP Mail v1.0, D13-A): the role
// owner holds it by code and the store gives it to no other; its routes are
// checked as capOwner's are, and are no open server's (allowed, authorize).
const capMail = store.CapabilityMail

// integrationCeiling is the fixed role integration's set (migration 0021,
// repair by 0022, notifications by 0105, units.* by 0501): every capability but those that
// manage people, sign-in and the integrations themselves, and the
// server's backups, which hold all that (AP ServerBackup, D15-A), so that
// an integration can never widen its own users, and factory.reset, which
// wipes a Cube (AP ProxyLimits, D13-A). It bounds every call
// through an integration (docs/api-v1.md, "Integrations"); guests is an
// integration's for its own users stored as guest (users_api.go,
// guestOf). The page's copy is INTEGRATION_CEILING
// (TestPageCapabilitiesAreTheServers).
var integrationCeiling = []string{
	"read", "preferences", "notifications", "setpoint", "lock", "configure", "rename", "structure", "pair", "discover", "backup", "restore", "repair",
	"guests", "cubes", "cubes.reboot", "settings", "update", "restart", "reboot", "audit", "units.read", "units.control",
}

// Three more values a route may be registered with, which no role holds:
// capNone, no authentication (the login), capAny, any authenticated
// principal (logout, me), and capOwner, a user of the role owner alone,
// never through an integration (the keys of the server's backups, AP
// ServerBackup, D4-A): what no capability may be given for.
const (
	capNone  = "none"
	capAny   = "any"
	capOwner = "owner"
)

// ownerOnly is the error of a route of capOwner refused.
const ownerOnly = "the owner's alone"

func validCapability(c string) bool {
	for _, k := range capabilities {
		if k == c {
			return true
		}
	}
	return false
}

// includes is what a capability includes (AP StartConfiguration, D37):
// its holder passes every check of the capabilities it names, as their
// holder would. It is taken at the check (D39-A), on a principal's set as
// every bound left it (has), and nowhere else: no role's stored set
// changes, and a capability disabled for every role is not included. One
// step: what an included capability includes is not taken. An update and
// a reboot each restart the server; a reboot does not include an update,
// which may bring new or incompatible features (D40-A). Who adds and
// configures Cubes searches for them too (AP HomePage v1.0, D11-F).
var includes = map[string][]string{
	"cubes":  {"discover"},
	"update": {"restart"},
	"reboot": {"restart"},
	// who makes, pushes and pulls the server's backups sees their state
	// and retries a failed one (AP ServerBackup, D13-A)
	"backup.server": {"backup.retry"},
}

// included reports whether set holds a capability that includes c
// (includes), c not being one of off, the capabilities disabled for
// every role.
func included(set, off map[string]bool, c string) bool {
	if off[c] {
		return false
	}
	for holder, more := range includes {
		if set[holder] && slices.Contains(more, c) {
			return true
		}
	}
	return false
}

// heldCaps lists the capabilities set passes the checks of, sorted: its
// own and what they include (included), none of off; GET /api/v1/me
// lists them.
func heldCaps(set, off map[string]bool) []string {
	out := []string{}
	for c, ok := range set {
		if ok {
			out = append(out, c)
		}
	}
	for _, more := range includes {
		for _, c := range more {
			if !set[c] && !slices.Contains(out, c) && included(set, off, c) {
				out = append(out, c)
			}
		}
	}
	slices.Sort(out)
	return out
}

// setOf is a list of capabilities as a set.
func setOf(list []string) map[string]bool {
	set := map[string]bool{}
	for _, c := range list {
		set[c] = true
	}
	return set
}

// capabilityRequired is the error of a request refused for want of the
// route's capability: `capability "restart" required`.
func capabilityRequired(capability string) string {
	return fmt.Sprintf("capability %q required", capability)
}

// authMode is how a server authenticates.
type authMode int

const (
	modeLegacy authMode = iota // no store: Options.Token, or nothing
	modeOpen                   // a store without regular users: everything is open
	modeUsers                  // users: a token names one, its role grants capabilities
)

// principal is who a request comes from: a user with a token in users
// mode, anyone in the other two.
type principal struct {
	mode  authMode
	user  store.User
	token store.Token
	// caps is the set every bound left (principalFor, onbehalf.go), what
	// it includes not added: has takes that at the check. off are the
	// capabilities disabled for every role that the roles' effective sets
	// left out (store.Effective), none for owner's; has never includes
	// one of them.
	caps map[string]bool
	off  map[string]bool
	// limited marks a session that has given no second factor where its
	// user needs one (limit, second_marks.go): withheld are the
	// capabilities it lacks for that, and marked those that need a factor.
	limited  bool
	withheld map[string]bool
	marked   map[string]bool
	// legacyToken is the one token a server without a store had when it
	// let the principal in, "" for none (stillAdmitted).
	legacyToken string
	// scope is what the user the principal acts as may reach, nil for no
	// limit (scope.go; AP Apartments v1.4, Block 9). It is read at the
	// principal's now by principalFor and actingFor, and never kept from a
	// request before; "scoped" is that it is not nil.
	scope *store.Scope
	// integration is the registered integration whose key it is, and
	// actsFor the integration's user the call acts for (onbehalf.go),
	// with instance, the installation id the call came from, which its
	// event stream asks again at each keep-alive (stillActsFor); "" for
	// every other principal.
	integration *store.Integration
	actsFor     *store.IntegrationIdentity
	instance    string
}

// realUserID is who makes the principal's calls: the integration's user
// a call through an integration acts for, which p.user is linked to
// where that is another; else p.user.
func (p *principal) realUserID() int64 {
	if p.actsFor != nil {
		return p.actsFor.RealUserID
	}
	return p.user.ID
}

// has reports whether the principal holds a capability, or one that
// includes it (included): every check of a capability asks it, so that
// the include is taken on the set as every bound left it. Outside users
// mode everyone holds every one.
func (p *principal) has(c string) bool {
	if p == nil {
		return false
	}
	if p.mode != modeUsers {
		return true
	}
	return p.caps[c] || included(p.caps, p.off, c)
}

// named reports whether the principal is a user of the store.
func (p *principal) named() bool { return p != nil && p.mode == modeUsers }

// throughIntegration reports whether the principal comes through an
// integration: its key, with the header or without, or a key of one of
// its users (principalFor bounds both by the integration).
func (p *principal) throughIntegration() bool {
	return p.named() && (p.integration != nil || p.user.IntegrationID != 0)
}

// userID is the principal's user's row, 0 for none: an open server, the
// token of a server without a store.
func (p *principal) userID() int64 {
	if !p.named() {
		return 0
	}
	return p.user.ID
}

type ctxKey int

const principalKey ctxKey = iota

// principalOf returns the request's principal, set by the api wrapper.
func principalOf(r *http.Request) *principal {
	p, _ := r.Context().Value(principalKey).(*principal)
	return p
}

func withPrincipal(r *http.Request, p *principal) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), principalKey, p))
}

// require is a handler's check of a capability the route's registration
// does not cover: PUT …/devices/{rf} needs structure for room_id.
func (s *Server) require(r *http.Request, capability string) error {
	if p := principalOf(r); !p.has(capability) {
		return refuseCapability(p, capability, refuse(http.StatusForbidden, codeCapabilityRequired, capability))
	}
	return nil
}

// logFailed logs a store failure met on a request's path. Where the
// request's own context is over and the failure is its cancellation (the
// client gave up, as a phone does after its server was frozen and thawed),
// the line is at debug: nothing failed in the store, and a burst of
// error lines for requests nobody waits for is noise. Any other failure
// keeps its level (AP MobileApp, D189-A).
func logFailed(ctx context.Context, log *slog.Logger, level slog.Level, msg string, err error, attrs ...any) {
	if ctx.Err() != nil && errors.Is(err, context.Canceled) {
		level = slog.LevelDebug
	}
	log.Log(ctx, level, msg, append(attrs, "error", err)...)
}

// msgCallerNotRead is the line of a caller of a stream or a push who is
// refused because the store could not be read (admittedNow,
// stillActsFor).
const msgCallerNotRead = "api: the caller of a stream or a push not read; it is refused"

// logUnread logs at Error, as logFailed does, that a caller is refused
// for what could not be read from the store; err is the read's, nil where
// the row is only missing, and then the line names none.
func (s *Server) logUnread(ctx context.Context, msg string, err error, attrs ...any) {
	if err == nil {
		s.log.Log(ctx, slog.LevelError, msg, attrs...)
		return
	}
	logFailed(ctx, s.log, slog.LevelError, msg, err, attrs...)
}

// authMode says how the server authenticates now: the store's count of
// its regular users (store.CountUsers) decides between open and users,
// so a server is open while it has no user that is not an
// integration's, a disabled one counting (AP LooseEnds, D1); a store
// that cannot be read fails closed.
func (s *Server) authMode(ctx context.Context) authMode {
	if s.opts.Store == nil {
		return modeLegacy
	}
	n, err := s.opts.Store.CountUsers(ctx)
	if err != nil {
		logFailed(ctx, s.log, slog.LevelError, "api: users not counted", err)
		return modeUsers
	}
	if n == 0 {
		return modeOpen
	}
	return modeUsers
}

// AuthMode names the mode for the log: "users", "open" (a store without
// regular users), "token" or "none" (no store).
func (s *Server) AuthMode() string {
	switch s.authMode(context.Background()) {
	case modeOpen:
		return "open"
	case modeUsers:
		return "users"
	}
	if s.legacyToken() != "" {
		return "token"
	}
	return "none"
}

// authenticated reports whether the API asks for a token at all, which
// is the condition for replacing the binary from the API.
func (s *Server) authenticated(ctx context.Context) bool {
	switch s.authMode(ctx) {
	case modeUsers:
		return true
	case modeOpen:
		return false
	}
	return s.legacyToken() != ""
}

// legacyToken is the one token of a server without a store: Options.Token
// at the start, or what SetToken gave it since.
func (s *Server) legacyToken() string {
	s.tokenMu.RLock()
	defer s.tokenMu.RUnlock()
	return s.token
}

// SetToken applies a MASSIMO_API_TOKEN that the settings file gained,
// changed or lost while the server runs, as a start would (docs/store.md
// section 6): with a store it becomes an owner's key, or the first owner
// with it, who is told what the open server left (tellOpenSetup), and a
// key the file's token was before is revoked; without a store it is the
// one token. "" is none.
func (s *Server) SetToken(ctx context.Context, token string) error {
	s.tokenMu.Lock()
	s.token = token
	s.tokenMu.Unlock()
	st := s.opts.Store
	if st == nil {
		s.log.Info("api token changed", "auth", s.AuthMode())
		return nil
	}
	res, err := st.Bootstrap(ctx, token)
	if err != nil {
		return err
	}
	s.log.Info("api token applied", "owner_created", res.OwnerCreated, "key_added", res.TokenAdded, "revoked", res.Revoked, "heirs", res.Heirs, "auth", s.AuthMode())
	if res.OwnerCreated {
		s.tellOpenSetup(ctx, store.BootstrapUser, store.RoleOwner)
		s.dropNewBox() // the window of a new box has closed (newbox.go)
	}
	return nil
}

// warnIntegrationUsersOnly warns at the start of a server whose only
// users are an integration's: it is open, as one without users, until
// its first owner is made (AP LooseEnds, D2). A version before counted
// those users, and kept such a server closed. A server kept open on
// purpose (auth.keep_open) is not told.
func (s *Server) warnIntegrationUsersOnly(ctx context.Context) {
	st := s.opts.Store
	if st == nil || s.authMode(ctx) != modeOpen || st.KeepOpen(ctx) {
		return
	}
	n, err := st.CountIntegrationUsers(ctx)
	if err != nil {
		s.log.Error("store: the integrations' users not counted", "error", err)
		return
	}
	if n > 0 {
		s.log.Warn("the server is open: its only users are an integration's; create the owner", "integration_users", n)
	}
}

// DropKeepOpen removes the setting auth.keep_open where the server has
// regular users (store.DropKeepOpen): at the start and at each reload of the
// settings file, for what another process, or an older version, left
// behind (AP FirstOwner, D12). Without a store there is no setting.
func (s *Server) DropKeepOpen(ctx context.Context) {
	if s.opts.Store == nil {
		return
	}
	if _, err := s.opts.Store.DropKeepOpen(ctx); err != nil {
		s.log.Error("store: the keep-open setting not checked", "error", err)
	}
}

// tokenMatches compares a presented token with the configured one in
// constant time, so that response timing reveals nothing about it.
func tokenMatches(want, got string) bool {
	return got != "" && subtle.ConstantTimeCompare([]byte(want), []byte(got)) == 1
}

// clientIP is the address a request came from, without the port: the
// TCP peer's, or, when the peer is one of Options.TrustedProxies, the
// client that proxy names in X-Forwarded-For (the rightmost entry that
// is not a trusted proxy itself, the leftmost when every one is), its
// header lines read as one list, or, only when no X-Forwarded-For came
// at all, X-Real-IP. An entry that does not parse is the peer: what a
// client can set never wins over what the proxy appended. Without
// trusted proxies the headers are ignored: anyone can set them. One
// address serves the lockout, the local-network check of the first
// owner, the audit and the log.
func (s *Server) clientIP(r *http.Request) string {
	peer := peerIP(r.RemoteAddr)
	if len(s.opts.TrustedProxies) == 0 || !s.trustedProxy(peer) {
		return peer
	}
	if lines := r.Header.Values("X-Forwarded-For"); len(lines) > 0 {
		parts := strings.Split(strings.Join(lines, ","), ",")
		client := peer
		for i := len(parts) - 1; i >= 0; i-- {
			a, err := netip.ParseAddr(strings.TrimSpace(parts[i]))
			if err != nil {
				return peer // a proxy would not write this
			}
			client = a.Unmap().String()
			if !s.trustedProxy(client) {
				return client
			}
		}
		return client
	}
	if a, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Real-IP"))); err == nil {
		return a.Unmap().String()
	}
	return peer
}

// peerIP is the host of a remote address.
func peerIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	if a, err := netip.ParseAddr(host); err == nil {
		return a.Unmap().String()
	}
	return host
}

// trustedProxy reports whether an address is one of the trusted proxies,
// whatever zone it names: a link-local proxy's address comes with one.
func (s *Server) trustedProxy(ip string) bool {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	a = a.Unmap().WithZone("")
	for _, p := range s.opts.TrustedProxies {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// ParseTrustedProxies reads serve's -trusted-proxies, whose default is
// MASSIMO_TRUSTED_PROXIES: addresses and CIDRs separated by commas or
// spaces, an address standing for itself. An entry that is neither is a
// *StartCheckError, which the server says by its code where the next
// start would refuse it.
func ParseTrustedProxies(v string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == ';' || r == '\t' }) {
		p, ok := readPrefix(f, true)
		if !ok {
			return nil, &StartCheckError{Check: StartTrustedProxy, Variable: "MASSIMO_TRUSTED_PROXIES", Value: f,
				Err: fmt.Errorf("-trusted-proxies or MASSIMO_TRUSTED_PROXIES: %q is neither an address nor a CIDR", f)}
		}
		out = append(out, unmapPrefix(p))
	}
	return out, nil
}

// readPrefix reads an address or a CIDR range as ParseTrustedProxies and
// a key's allowed_from read them: a range masked to its bits, an address
// standing for itself, an IPv4 address in IPv6 form as IPv4; ok false for
// neither. An address with a zone is read without it where zoned allows
// it, as ParseTrustedProxies has always read one; a key's list, which
// names no interface, refuses it (AP KeyLife v1.3, D44-A).
func readPrefix(f string, zoned bool) (netip.Prefix, bool) {
	if p, err := netip.ParsePrefix(f); err == nil {
		return p.Masked(), true
	}
	a, err := netip.ParseAddr(f)
	if err != nil || a.Zone() != "" && !zoned {
		return netip.Prefix{}, false
	}
	a = a.WithZone("").Unmap()
	return netip.PrefixFrom(a, a.BitLen()), true
}

// unmapPrefix is a range of IPv4 addresses written in IPv6 form
// (::ffff:192.0.2.0/120) as the IPv4 range it names: a peer is compared
// as IPv4, so that the range as written would hold nobody. A range that
// is not wholly within that form stays as it is.
func unmapPrefix(p netip.Prefix) netip.Prefix {
	if p.Addr().Is4In6() && p.Bits() >= 96 {
		return netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
	}
	return p
}

// maxAllowedFrom is how many entries a key's list of addresses holds at
// most (AP KeyLife v1.3, D44-A).
const maxAllowedFrom = 32

// parseAllowedFrom reads a key's allowed_from (AP KeyLife v1.3, D25-A,
// D44-A): addresses and CIDR ranges, read as readPrefix reads them, at
// most maxAllowedFrom; an empty list is anywhere, nil. An entry that is
// neither is 400 key_from_bad, a range of every address (/0) and more
// than maxAllowedFrom entries 400 too: [] says anywhere.
func parseAllowedFrom(entries []string) ([]netip.Prefix, error) {
	if len(entries) > maxAllowedFrom {
		return nil, fail(http.StatusBadRequest, "allowed_from: %d entries, at most %d", len(entries), maxAllowedFrom)
	}
	var out []netip.Prefix
	for _, e := range entries {
		e = strings.TrimSpace(e)
		p, ok := readPrefix(e, false)
		if !ok {
			return nil, refuse(http.StatusBadRequest, codeKeyFromBad, e)
		}
		if p.Bits() == 0 {
			return nil, fail(http.StatusBadRequest, "allowed_from: %s holds every address; give [] for anywhere", e)
		}
		out = append(out, p)
	}
	return out, nil
}

// prefixesWithin reports whether every range of inner lies within one of
// outer, a list of addresses narrowed or kept (AP KeyLife v1.3, D44-A);
// bad is the first that does not.
func prefixesWithin(inner, outer []netip.Prefix) (bad netip.Prefix, ok bool) {
	for _, p := range inner {
		in := false
		for _, o := range outer {
			if o.IsValid() && o.Addr().Is4() == p.Addr().Is4() && o.Bits() <= p.Bits() && o.Contains(p.Addr()) {
				in = true
				break
			}
		}
		if !in {
			return p, false
		}
	}
	return netip.Prefix{}, true
}

// prefixStrings is a list of addresses as the API shows it, each as
// netip.Prefix writes it; nil for none.
func prefixStrings(l []netip.Prefix) []string {
	if len(l) == 0 {
		return nil
	}
	out := make([]string, len(l))
	for i, p := range l {
		out[i] = p.String()
	}
	return out
}

// clientFrom is where a request came from, for a key held to addresses
// (AP KeyLife v1.3, D25-A, D44-A): its address as clientIP reads it;
// whether it names another client than its peer through a peer that is no
// trusted proxy, which such a key refuses whatever the address, as an
// open server refuses it (openAllowed); and realIP, the client a trusted
// proxy's X-Real-IP names where that is no trusted proxy itself and not
// the address read. A proxy that writes X-Real-IP alone and passes the
// client's own X-Forwarded-For on lets the client pick the address
// clientIP reads: such a key refuses the request rather than take either.
// The lockout, the audit and the first owner's check go on reading
// clientIP alone.
type clientFrom struct {
	ip        string
	untrusted bool
	realIP    string
}

// fromOf is where r came from (clientFrom).
func (s *Server) fromOf(r *http.Request) clientFrom {
	peer := peerIP(r.RemoteAddr)
	from := clientFrom{ip: s.clientIP(r), untrusted: forwarded(r) && !s.trustedProxy(peer)}
	if len(s.opts.TrustedProxies) == 0 || !s.trustedProxy(peer) {
		return from
	}
	if a, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Real-IP"))); err == nil {
		if real := a.WithZone("").Unmap().String(); !s.trustedProxy(real) && real != from.ip {
			from.realIP = real
		}
	}
	return from
}

// keyFromRefused is the refusal of a token held to a list of addresses,
// its own or, for a session made from a key, its key's (AP KeyLife v1.3,
// D25-A, D44-A), where the request came from none of them or was
// forwarded through a peer that is no trusted proxy: 401 token_wrong, as
// for a token that ended (errRefusedKey), counted toward no lockout, so
// that no refusal tells a thief that a key lives (AP MobileApp v1.7,
// Block 22, D150-F; v0.18.0-alpha.1 answered 403 key_address_refused).
// The refusal is told to the key's owners alone: a Warn line naming the
// token and the address, and the key's row, refused_from and refused_at
// (keyRefused). nil for a token without a list, which is let in from
// anywhere.
func (s *Server) keyFromRefused(ctx context.Context, tok store.Token, from clientFrom) error {
	if len(tok.AllowedFrom) == 0 {
		return nil
	}
	if a, err := netip.ParseAddr(from.ip); err == nil && !from.untrusted && from.realIP == "" {
		a = a.Unmap()
		for _, p := range tok.AllowedFrom {
			if p.Contains(a) {
				return nil
			}
		}
	}
	line := []any{"token", tok.ID, "remote", from.ip}
	if tok.ParentID != 0 {
		line = append(line, "key", tok.ParentID)
	}
	if from.untrusted {
		line = append(line, "forwarded", "through a peer that is no trusted proxy")
	}
	if from.realIP != "" {
		line = append(line, "x_real_ip", from.realIP, "forwarded",
			"the trusted proxy's X-Real-IP names another client than its X-Forwarded-For: a proxy that does not write X-Forwarded-For itself lets a client pick its address")
	}
	return s.keyRefused(ctx, tok, from, "api: a key held to addresses refused", line)
}

// errRefusedKey is the refusal of a key, or of a session made from it,
// for an address outside its list or for a missing or wrong signature of
// its phone: errEndedToken's words and kind, 401 token_wrong, no guess
// and counted toward no lockout (AP MobileApp v1.7, Block 22, D150-F).
var errRefusedKey = fmt.Errorf("%w: refused", errEndedToken)

// keyRefused tells a refusal of tok to who looks at the key: the Warn
// line with its attributes and the key's row, refused_from and
// refused_at, at most once a minute per key, so that a flood from someone
// holding a copy fills neither the log nor the store. The row is written
// off the request, which costs no more than an ended token's; the minute
// starts when the write has succeeded. It answers errRefusedKey.
func (s *Server) keyRefused(ctx context.Context, tok store.Token, from clientFrom, msg string, line []any) error {
	id := keyIDOf(tok)
	if !s.keyRefusals.due(id, s.proofNow()) {
		return errRefusedKey
	}
	s.log.Warn(msg, line...)
	st := s.opts.Store
	if st == nil {
		s.keyRefusals.done(id, time.Time{}, false)
		return errRefusedKey
	}
	// Counted as the server's other goroutines are (track): once Run's
	// context is done the row is skipped, not written, since an Add then
	// races Run's Wait and the store may close under the write; a
	// refusal in the last moments of a server's life leaves no row.
	if s.track() == nil {
		s.keyRefusals.done(id, time.Time{}, false)
		return errRefusedKey
	}
	ctx = context.WithoutCancel(ctx)
	go func() {
		defer s.wg.Done()
		err := st.NoteRefusal(ctx, id, from.ip)
		if err != nil {
			s.log.Warn("api: a key's refusal not recorded", "key", id, "error", err)
		}
		s.keyRefusals.done(id, s.proofNow(), err == nil)
	}()
	return errRefusedKey
}

// localPeer reports whether an address is on the local network:
// loopback, a private range (RFC 1918, and the unique local addresses
// of IPv6) or link-local. The first owner may be created from there.
func localPeer(ip string) bool {
	a := net.ParseIP(ip)
	if a == nil {
		return false
	}
	return a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast()
}

// openRefused is what a server that asks for no key answers a client
// beyond its local network, with the code server_open_local_only
// (errcodes_users.go).
const openRefused = "this server is open and answers only its local network; create a user or set MASSIMO_API_TOKEN"

// openAllowed reports whether a server that asks for no key, a store
// without regular users or no store and no token, answers a request:
// only a client on the local network (localPeer), and a request that
// names a client in a forwarding header only through a trusted proxy,
// since a reverse proxy on the box would otherwise pass the internet
// through as itself.
func (s *Server) openAllowed(r *http.Request) bool {
	if forwarded(r) && !s.trustedProxy(peerIP(r.RemoteAddr)) {
		return false
	}
	return localPeer(s.clientIP(r))
}

// openHostRefused is what a server that asks for no key answers a
// request to a name that is not its own, with the code
// server_open_host_refused (errcodes_users.go).
const openHostRefused = "this server is open and answers only its own address and names: open it by the box's address or host name, or add the name to MASSIMO_ALLOWED_HOSTS"

// ownHostNames are the host's names an open server answers to, exactly
// and by their first label under a private suffix (openHostAllowed):
// hostNames; the tests add the host httptest.NewRequest names.
var ownHostNames = hostNames

// privateSuffixesFile lists the suffixes under which an open server
// answers its host name's first label: names nobody can make resolve on
// the internet, so that no web page rebinds one of them. The file says
// the rule for adding one.
//
//go:embed private-suffixes.txt
var privateSuffixesFile string

// privateSuffixes are privateSuffixesFile's suffixes without their
// leading dot, parsed once; TestPrivateSuffixesFile fails on a line
// parsePrivateSuffixes refuses.
var privateSuffixes = sync.OnceValue(func() []string {
	out, _ := parsePrivateSuffixes(privateSuffixesFile)
	return out
})

// parsePrivateSuffixes reads a list of suffixes, one per line with its
// leading dot, # lines and blank lines aside, in lower case without
// the dot; a line of another form is left out and named in the error.
func parsePrivateSuffixes(text string) ([]string, error) {
	var out []string
	var errs []error
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		s, ok := strings.CutPrefix(line, ".")
		if !ok || s != strings.ToLower(s) || strings.ContainsAny(s, " \t") || slices.Contains(strings.Split(s, "."), "") {
			errs = append(errs, fmt.Errorf("line %d: %q is not a suffix such as .lan", i+1, line))
			continue
		}
		out = append(out, s)
	}
	return out, errors.Join(errs...)
}

// resolvConf is the resolver's configuration whose search and domain
// lines give the box's own DNS suffixes; none where it is missing, as on
// Windows and macOS.
const resolvConf = "/etc/resolv.conf"

// searchDomains are the box's own DNS suffixes (searchDomainsOf of
// resolvConf), read once; the tests replace them.
var searchDomains = sync.OnceValue(func() []string {
	f, err := os.Open(resolvConf)
	if err != nil {
		return nil
	}
	defer f.Close()
	return searchDomainsOf(f)
})

// searchDomainsOf reads the suffixes of resolv.conf's search and domain
// lines, in lower case without the root's dot. A suffix of one label
// alone is left out: one that is private is in privateSuffixes already,
// and another is a public TLD, under which anyone can register the host
// name's first label.
func searchDomainsOf(r io.Reader) []string {
	var out []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 || f[0] != "search" && f[0] != "domain" {
			continue
		}
		for _, d := range f[1:] {
			d = strings.Trim(strings.ToLower(d), ".")
			if strings.Contains(d, ".") && !slices.Contains(out, d) {
				out = append(out, d)
			}
		}
	}
	return out
}

// firstLabelAllowed reports whether host is the first label of own, the
// host's name, bare or under exactly one of the private suffixes or the
// box's search domains; nothing may follow the suffix. A host name of
// localhost or without a first label allows nothing.
func firstLabelAllowed(host, own string, domains []string) bool {
	label, _, _ := strings.Cut(strings.TrimSuffix(strings.ToLower(own), "."), ".")
	if label == "" || label == "localhost" {
		return false
	}
	if host == label {
		return true
	}
	rest, ok := strings.CutPrefix(host, label+".")
	return ok && (slices.Contains(privateSuffixes(), rest) || slices.Contains(domains, rest))
}

// hostNames is the host's name, as hostName reads it.
func hostNames() []string {
	h, _ := hostName()
	return []string{h}
}

// ParseAllowedHosts reads MASSIMO_ALLOWED_HOSTS: the names, separated by
// commas or spaces, an open server answers to besides its own
// (openHostAllowed), in lower case, without a port or the root's dot.
func ParseAllowedHosts(v string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == ';' }) {
		if n := hostOnly(f); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// hostOnly is the host of a Host header or a name: without its port,
// brackets or the root's dot, in lower case.
func hostOnly(h string) string {
	if hp, _, err := net.SplitHostPort(h); err == nil {
		h = hp
	}
	return strings.TrimSuffix(strings.ToLower(strings.Trim(h, "[]")), ".")
}

// openHostAllowed reports whether a server that asks for no key answers
// a request for the host it names: an address (an IPv6 one with its
// zone too), localhost, the host's name, its first label bare or under
// one private suffix or search domain (firstLabelAllowed: massimo,
// massimo.local, massimo.lan, massimo.fritz.box from resolv.conf), the
// name the announcement gives the box (massimo-<8 hex>.local), a name of
// the server's own certificate, or one of Options.AllowedHosts
// (MASSIMO_ALLOWED_HOSTS and the host of MASSIMO_PUBLIC_URL); the owner's
// decision M1-names: A. A web page
// that rebinds its own name to the box's address names its own host, so
// it is refused (DNS rebinding). Behind a trusted proxy the host the
// proxy names (forwardedTarget) counts, judged alike.
func (s *Server) openHostAllowed(r *http.Request) bool {
	host := r.Host
	if s.trustedProxy(peerIP(r.RemoteAddr)) {
		_, host, _ = forwardedTarget(r.Header, r.Host)
	}
	host = hostOnly(host)
	// An IPv6 address may carry its zone, %25eth0 in a Host; a zone holds
	// no dot, so that no name passes as one.
	addr, zone, zoned := strings.Cut(host, "%")
	if host == "" || host == "localhost" || net.ParseIP(addr) != nil && (!zoned || strings.Contains(addr, ":") && !strings.Contains(zone, ".")) {
		return true
	}
	for _, h := range ownHostNames() {
		own := strings.TrimSuffix(strings.ToLower(h), ".")
		if own != "" && host == own || firstLabelAllowed(host, own, searchDomains()) {
			return true
		}
	}
	if s.opts.Store != nil && host == announce.HostName(s.opts.Store.NodeID()) {
		return true
	}
	if slices.Contains(s.opts.AllowedHosts, host) {
		return true
	}
	if s.opts.TLS != nil {
		var names []string
		if c, ok := s.opts.TLS.(interface{ Names() []string }); ok {
			names = c.Names() // of the box's certificate and the public one
		} else {
			names = s.opts.TLS.Status().Names
		}
		for _, n := range names {
			if strings.EqualFold(strings.TrimSuffix(n, "."), host) {
				return true
			}
		}
	}
	return false
}

// forwarded reports whether a request carries a header that names
// another client than its TCP peer.
func forwarded(r *http.Request) bool {
	for _, h := range []string{"X-Forwarded-For", "X-Real-IP", "Forwarded"} {
		if len(r.Header.Values(h)) > 0 {
			return true
		}
	}
	return false
}

// failureLimiter counts failed checks per key and locks a key out: in
// memory without a store, in auth_failures with one.
type failureLimiter interface {
	lockedFor(ctx context.Context, key string) time.Duration
	fail(ctx context.Context, key string) bool
	succeed(ctx context.Context, key string)
	// forgive forgets the failures of a key and its lockout too: for a
	// sign-in by OPAQUE whose own start locked the key and that then
	// proved the password (opaque_api.go).
	forgive(ctx context.Context, key string)
}

// authLimiter counts failed checks per key in a fixed window and locks
// a key out once it reaches the limit; the in-memory counter of a
// server without a store.
type authLimiter struct {
	max     int
	window  time.Duration
	lockout time.Duration
	now     func() time.Time

	mu    sync.Mutex
	addrs map[string]*authFailures
}

type authFailures struct {
	since  time.Time // start of the current window
	count  int
	locked time.Time // locked out until then
}

func newAuthLimiter(max int, window, lockout time.Duration, now func() time.Time) *authLimiter {
	if max <= 0 {
		max = DefaultAuthFailures
	}
	if window <= 0 {
		window = DefaultAuthWindow
	}
	if lockout <= 0 {
		lockout = DefaultAuthLockout
	}
	if now == nil {
		now = time.Now
	}
	return &authLimiter{max: max, window: window, lockout: lockout, now: now, addrs: map[string]*authFailures{}}
}

// lockedFor reports how long the key is still locked out, 0 if not.
func (l *authLimiter) lockedFor(_ context.Context, key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if f := l.addrs[key]; f != nil {
		if d := f.locked.Sub(l.now()); d > 0 {
			return d
		}
	}
	return 0
}

// fail records a failed check and reports whether it locked the key
// out.
func (l *authLimiter) fail(_ context.Context, key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	f := l.addrs[key]
	if f == nil {
		l.pruneLocked(now)
		f = &authFailures{since: now}
		l.addrs[key] = f
	}
	if now.Sub(f.since) > l.window {
		f.since, f.count = now, 0
	}
	f.count++
	if f.count >= l.max {
		f.locked, f.since, f.count = now.Add(l.lockout), now, 0
		return true
	}
	return false
}

// succeed forgets the failures of a key that passed a check.
func (l *authLimiter) succeed(_ context.Context, key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if f := l.addrs[key]; f != nil && !f.locked.After(l.now()) {
		delete(l.addrs, key)
	}
}

func (l *authLimiter) forgive(_ context.Context, key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.addrs, key)
}

// pruneLocked keeps the map bounded: entries whose window and lockout
// are over go first; if that is not enough, the oldest window goes.
func (l *authLimiter) pruneLocked(now time.Time) {
	if len(l.addrs) < maxTracked {
		return
	}
	for ip, f := range l.addrs {
		if now.Sub(f.since) > l.window && !f.locked.After(now) {
			delete(l.addrs, ip)
		}
	}
	for len(l.addrs) >= maxTracked {
		oldest, at := "", now
		for ip, f := range l.addrs {
			if f.since.Before(at) {
				oldest, at = ip, f.since
			}
		}
		if oldest == "" {
			return
		}
		delete(l.addrs, oldest)
	}
}

// storeLimiter is the limiter on auth_failures; an error of the store
// is logged, and counts as not locked. It keeps the keys that have a
// row in memory, so that the success of every authenticated request
// writes the store only for an address that failed.
type storeLimiter struct {
	l   *store.Lockout
	log *slog.Logger

	mu     sync.Mutex
	failed map[string]bool // keys with failures in the store, up to maxTracked
}

func (l *storeLimiter) lockedFor(ctx context.Context, key string) time.Duration {
	d, err := l.l.LockedFor(ctx, key)
	if err != nil {
		logFailed(ctx, l.log, slog.LevelError, "api: lockout not read", err)
	}
	return d
}

func (l *storeLimiter) fail(ctx context.Context, key string) bool {
	locked, err := l.l.Fail(ctx, key)
	if err != nil {
		logFailed(ctx, l.log, slog.LevelError, "api: failure not counted", err)
	}
	l.mu.Lock()
	if l.failed == nil {
		l.failed = map[string]bool{}
	}
	if len(l.failed) < maxTracked {
		l.failed[key] = true
	}
	l.mu.Unlock()
	return locked
}

func (l *storeLimiter) succeed(ctx context.Context, key string) {
	l.mu.Lock()
	had := l.failed[key]
	l.mu.Unlock()
	if !had {
		return
	}
	if err := l.l.Succeed(ctx, key); err != nil {
		logFailed(ctx, l.log, slog.LevelError, "api: failures not forgotten", err)
		return
	}
	l.mu.Lock()
	delete(l.failed, key)
	l.mu.Unlock()
}

func (l *storeLimiter) forgive(ctx context.Context, key string) {
	if err := l.l.Forgive(ctx, key); err != nil {
		logFailed(ctx, l.log, slog.LevelError, "api: lockout not lifted", err)
		return
	}
	l.mu.Lock()
	delete(l.failed, key)
	l.mu.Unlock()
}

// newLimiter picks the limiter of the options: on the store when there
// is one.
func newLimiter(opts Options, log *slog.Logger) failureLimiter {
	if opts.Store == nil {
		return newAuthLimiter(opts.AuthFailures, opts.AuthWindow, opts.AuthLockout, nil)
	}
	max, window, lockout := opts.AuthFailures, opts.AuthWindow, opts.AuthLockout
	if max <= 0 {
		max = DefaultAuthFailures
	}
	if window <= 0 {
		window = DefaultAuthWindow
	}
	if lockout <= 0 {
		lockout = DefaultAuthLockout
	}
	l := &storeLimiter{l: opts.Store.Lockout(max, window, lockout), log: log, failed: map[string]bool{}}
	// The failures from before a restart go with the next success too.
	keys, err := l.l.Keys(context.Background())
	if err != nil {
		log.Error("api: lockout not read", "error", err)
	}
	for _, k := range keys {
		if len(l.failed) < maxTracked {
			l.failed[k] = true
		}
	}
	return l
}

// ticketStore holds the stream tickets: random, single-use, bound to one
// stream, a Cube's ("cube:<key>"), an apartment's ("apt:<uuid>") or the
// heating units' ("units"), and to
// the principal that asked, valid for TicketLifetime.
type ticketStore struct {
	now func() time.Time

	mu      sync.Mutex
	tickets map[string]ticket
}

type ticket struct {
	target  string // "cube:" and the Cube's lower-case key, "apt:" and the apartment's uuid, allCubesTicket, or "units"
	expires time.Time
	p       *principal
}

func newTicketStore(now func() time.Time) *ticketStore {
	if now == nil {
		now = time.Now
	}
	return &ticketStore{now: now, tickets: map[string]ticket{}}
}

// issue creates a ticket for the event stream of the target (cubeTarget,
// aptTarget, allCubesTicket), on behalf of p.
func (s *ticketStore) issue(target string, p *principal) (string, time.Time, error) {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", time.Time{}, err
	}
	id := hex.EncodeToString(b[:])
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for k, t := range s.tickets {
		if !t.expires.After(now) {
			delete(s.tickets, k)
		}
	}
	if len(s.tickets) >= maxTracked {
		return "", time.Time{}, errTooManyTickets
	}
	exp := now.Add(TicketLifetime)
	s.tickets[id] = ticket{target: target, expires: exp, p: p}
	return id, exp, nil
}

// peek is redeem's answer without using the ticket up, for the check
// before authorize (streamToken).
func (s *ticketStore) peek(id, target string) (*principal, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tickets[id]
	if !ok || !t.expires.After(s.now()) || t.target != target || target == "" {
		return nil, false
	}
	return t.p, true
}

// redeem uses up a ticket and returns its principal when it was valid
// for the target: a ticket of one target never opens the other's stream.
func (s *ticketStore) redeem(id, target string) (*principal, bool) {
	if id == "" {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tickets[id]
	if !ok {
		return nil, false
	}
	delete(s.tickets, id)
	if !t.expires.After(s.now()) || t.target != target || target == "" {
		return nil, false
	}
	return t.p, true
}

type ticketError string

func (e ticketError) Error() string { return string(e) }

const errTooManyTickets = ticketError("too many stream tickets outstanding")

// errBadToken is a token nobody holds; forbiddenError a token whose
// user may not use the API now, which is not a failed check.
var errBadToken = errors.New("missing or wrong token")

// errEndedToken is a token the server issued that has ended: revoked,
// logged out, expired, or a session whose key was revoked or is past its
// end (store.TokenEnded). It is refused as errBadToken is, with its words,
// but is no guess, and does not count toward the lockout (AP MobileApp
// v1.4, D64-A).
var errEndedToken = fmt.Errorf("%w: ended", errBadToken)

// errMovedToken is a session that an exchange of its handover token ended
// (store.TokenEnding, Moved; AP ServerTrust, Block 17, D63-A): an
// errEndedToken in everything but the code it is refused with,
// 401 session_moved, which only a request that presents that very token
// is told: nobody's guess hits its hash.
var errMovedToken = fmt.Errorf("%w: moved", errEndedToken)

// movedError is errMovedToken with the id of the session it ended, for the
// log line of its use again: it is errMovedToken to errors.Is.
type movedError struct{ id int64 }

func (e movedError) Error() string { return errMovedToken.Error() }
func (e movedError) Unwrap() error { return errMovedToken }

// guessed reports whether a token's refusal is a guess, which counts
// toward the lockout: a token nobody holds, and not one that ended.
func guessed(why error) bool {
	return errors.Is(why, errBadToken) && !errors.Is(why, errEndedToken)
}

// bearerEnded refuses a request whose token ended between its admission
// and its write, in errBadToken's words, as the same request would be
// refused now.
func bearerEnded() error {
	return refuse(http.StatusUnauthorized, codeTokenWrong)
}

// forbiddenError is the refusal (refuse) of a token whose user may not
// use the API now: its words, its code and its params (errcodes.go).
type forbiddenError struct{ he *httpError }

func (e *forbiddenError) Error() string { return e.he.msg }

// forbidden is a refusal, made by refuse or refuseSaying with 403, as a
// forbiddenError.
func forbidden(err error) error {
	return &forbiddenError{he: err.(*httpError)}
}

// resolve turns a presented token into a principal, or says why not: a
// token the store issued that has ended is errEndedToken, one it never
// issued errBadToken; a token held to a list of addresses that from lies
// in none of is errRefusedKey (keyFromRefused), before its user is read
// and its use written (AP KeyLife v1.3, D44-A), and so is a key bound to
// its phone, or a session made from one, whose request carries no good
// signature of the phone's in proof (keyProofs.ok; AP MobileApp v1.7,
// Block 22, D150-F).
func (s *Server) resolve(ctx context.Context, mode authMode, secret string, from clientFrom, proof *keyProof) (*principal, error) {
	if mode == modeLegacy {
		if want := s.legacyToken(); tokenMatches(want, secret) {
			return &principal{mode: modeLegacy, legacyToken: want}, nil
		}
		return nil, errBadToken
	}
	if secret == "" {
		return nil, errBadToken
	}
	hash := store.HashToken(secret)
	// A live token alone, its own end and its key's in the rule
	// (store.TokenByHash, AP KeyLife, Block 2).
	tok, ok, err := s.opts.Store.TokenByHash(ctx, hash)
	if err != nil {
		return nil, err
	}
	now := s.now()
	if !ok {
		return nil, s.unknownToken(ctx, hash, now)
	}
	if err := s.keyFromRefused(ctx, tok, from); err != nil {
		return nil, err
	}
	if tok.BindKey != "" && !s.keyProofs.ok(keyIDOf(tok), tok.BindKey, proof, s.proofTime(ctx)) {
		why := "missing"
		if proof != nil {
			why = "wrong or of another window"
		}
		line := []any{"token", tok.ID, "remote", from.ip, "signature", why}
		if proof != nil && proof.hasD {
			line = append(line, "phone_correction", proof.d)
		}
		if tok.ParentID != 0 {
			line = append(line, "key", tok.ParentID)
		}
		return nil, s.keyRefused(ctx, tok, from, "api: a key bound to its phone refused", line)
	}
	p, err := s.principalFor(ctx, tok, now)
	if err != nil {
		return nil, err
	}
	s.touch(ctx, tok, secret, from.ip, now)
	return p, nil
}

// unknownToken says why a hash that is no live token's is refused:
// errEndedToken where the store issued it and it ended, else
// errBadToken. A store that cannot tell is logged, and the token counts
// as a guess, so that an error never lifts the lockout.
func (s *Server) unknownToken(ctx context.Context, hash string, now time.Time) error {
	end, id, err := s.opts.Store.TokenEnding(ctx, hash, now)
	if err != nil {
		logFailed(ctx, s.log, slog.LevelError, "api: ended tokens not read", err)
		return errBadToken
	}
	switch end {
	case store.Moved:
		return movedError{id: id}
	case store.Ended:
		return errEndedToken
	}
	return errBadToken
}

// principalFor is the principal of a live token: its user, who must be
// enabled and not past its end, and the capabilities of the user's
// role, which must be enabled; an integration's user's only while its
// integration is active, and within the role integration and its
// maximum; a limited session lacks the capabilities that need a second
// factor (limit). What the set includes is not added here but at the check
// (has), after these bounds and those of onbehalf.go.
func (s *Server) principalFor(ctx context.Context, tok store.Token, now time.Time) (*principal, error) {
	st := s.opts.Store
	u, ok, err := st.UserByID(ctx, tok.UserID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errBadToken
	}
	if u.Disabled {
		return nil, forbidden(refuse(http.StatusForbidden, codeUserAccountDisabled, u.Name))
	}
	if u.Expired(now) {
		return nil, forbidden(refuse(http.StatusForbidden, codeUserAccountExpired, u.Name))
	}
	caps, off, roleOff, err := st.Effective(ctx, u.Role, capabilities)
	if err != nil {
		return nil, err
	}
	if roleOff {
		return nil, forbidden(refuse(http.StatusForbidden, codeRoleDisabled, u.Role))
	}
	p := &principal{mode: modeUsers, user: u, token: tok, caps: setOf(caps), off: setOf(off)}
	if u.IntegrationID != 0 {
		// An integration's user, by whatever key it came: only while its
		// integration is active, and within the role integration and the
		// integration's maximum, whatever its own role (docs/api-v1.md,
		// "Acting for an integration's users").
		integ, ok, err := st.IntegrationByID(ctx, u.IntegrationID)
		if err != nil {
			return nil, err
		}
		if !ok || integ.State != store.IntegrationActive {
			return nil, forbidden(refuseSaying(http.StatusForbidden, fmt.Sprintf("the integration of user %s is disabled", u.Name), codeIntegrationDisabled))
		}
		p.caps = withinIntegration(p.caps, integ)
	}
	// The scope of the user, and what D4-A takes of its capabilities, before
	// limit: a limited session is told it lacks only what its scope leaves
	// it. An error refuses; it is never unscoped. An integration's own user
	// is read like any other (a call acting for a linked user takes that
	// user's, actingFor).
	if err := s.applyScope(ctx, p, u, now); err != nil {
		if errors.Is(err, store.ErrNoUser) {
			return nil, errBadToken
		}
		return nil, err
	}
	if err := s.limit(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// stillAdmitted reports whether the caller an event stream was opened
// for would be let in now: an open server still open, the one token of a
// server without a store unchanged, a user's token alive (neither
// revoked nor past its end, and a session made from a key only while the
// key is neither: AP KeyLife, Block 2) and still holding the secret it
// was let in with, so that a stream opened with a key's old secret, or a
// ticket taken with it, ends at the key's new secret (store.TokenAliveAs,
// Block 5), its user and role still allowed and holding read, and for a
// call through an integration for one of its users the chain and the
// installation id again (stillActsFor). A store
// that cannot be read ends the stream, as authorize fails closed. The
// stream asks at each keep-alive (server.go, events), and authorize when
// it redeems a stream's ticket.
func (s *Server) stillAdmitted(ctx context.Context, p *principal) bool {
	_, ok := s.admittedNow(ctx, p)
	return ok
}

// admittedNow is stillAdmitted with the principal p would be let in as
// now: p itself on an open server and with the one token of a server
// without a store, the principal of its token now (principalFor), and for
// a call through an integration for one of its users the one the chain
// leaves now (stillActsFor). Through an integration it is one check for
// the event stream and the push subscription: the stream asks it at each
// keep-alive, and takes again from the principal it gives the
// capabilities of the notifications only their holders get (heldNeeds);
// a subscription made with a key of an integration's user asks it before
// each delivery (push_api.go, admitPush), and that principal's
// capabilities decide the same notifications.
func (s *Server) admittedNow(ctx context.Context, p *principal) (*principal, bool) {
	return s.admittedHolding(ctx, p, "read")
}

// admittedHolding is admittedNow with the capability need in the place of
// read: the heating units' stream asks units.read (unit_events.go).
func (s *Server) admittedHolding(ctx context.Context, p *principal, need string) (*principal, bool) {
	if p == nil {
		return nil, false
	}
	mode := s.authMode(ctx)
	switch p.mode {
	case modeOpen, modeLegacy:
		if p.mode != mode || mode == modeLegacy && p.legacyToken != s.legacyToken() {
			return nil, false
		}
		return p, true
	}
	if mode != modeUsers {
		return nil, false
	}
	tok, ok, err := s.opts.Store.TokenAliveAs(ctx, p.token)
	if err != nil {
		s.logUnread(ctx, msgCallerNotRead, err, "token", p.token.ID)
	}
	if err != nil || !ok {
		return nil, false
	}
	now := s.now()
	np, err := s.principalFor(ctx, tok, now)
	// A refusal of the caller's own is no error of ours, and no line.
	var refused *forbiddenError
	if err != nil && !errors.Is(err, errBadToken) && !errors.As(err, &refused) {
		s.logUnread(ctx, msgCallerNotRead, err, "token", p.token.ID)
	}
	// The units' stream, the one that asks units.read, stays open to a
	// source's own key, for its commands.
	if err != nil || !np.has(need) && !(need == "units.read" && ownSourceKey(p)) {
		return nil, false
	}
	if p.actsFor == nil {
		return np, true
	}
	return s.stillActsFor(ctx, p, np, now, need)
}

// touch records a token's use at most once an hour, and moves a
// session's end; a session made from a key records its key's use too,
// with the same address, so that a phone in use keeps its key under the
// idle limit (AP KeyLife, Block 3). A token made before the store kept
// revoke codes gets the hash of its code, from the secret presented, at
// its first use, whatever touchEvery says (AP MobileApp v1.6, D112-A);
// the settings file's key gets none and is touched at most once an hour,
// as no revoke ends it (settingsKey). A token reaches it only once the
// rule has let it in, so an ended key's use is never written, nor the
// hash of its code.
func (s *Server) touch(ctx context.Context, tok store.Token, secret, ip string, now time.Time) {
	var revoke string
	if !tok.RevokeKept && !tokenMatches(s.legacyToken(), secret) {
		revoke = store.HashToken(store.RevokeCode(secret))
	}
	if revoke == "" && !tok.LastUsedAt.IsZero() && now.Sub(tok.LastUsedAt) < touchEvery {
		return
	}
	var end time.Time
	if tok.Kind == store.TokenSession {
		end = now.Add(SessionLifetime)
	}
	if err := s.opts.Store.TouchToken(ctx, tok.ID, ip, end, revoke); err != nil {
		logFailed(ctx, s.log, slog.LevelError, "api: token use not recorded", err, "token", tok.ID)
	}
	if tok.ParentID != 0 {
		// The key's use, not its code: the secret presented is the session's.
		if err := s.opts.Store.TouchToken(ctx, tok.ParentID, ip, time.Time{}, ""); err != nil {
			logFailed(ctx, s.log, slog.LevelError, "api: key use not recorded", err, "token", tok.ParentID, "session", tok.ID)
		}
	}
}

// allowed reports whether a principal may call a route registered with
// a capability. The users routes also admit a guests, passwords or
// integrations holder (AP AccessEnds, D46-A) and a user's own name, but
// not to a call through an integration (users_api.go, selfOf), and the
// device route a structure holder; the handlers narrow what those may
// do (users_api.go, access).
func (s *Server) allowed(p *principal, capability string, r *http.Request) bool {
	if capability == capMail {
		// The owner's alone, as capOwner's, and only where there are users:
		// outside users mode everyone has every capability (D13-A).
		return p.mode == modeUsers && isOwner(p) && p.has(capMail)
	}
	if capability == capOwner {
		// A limited session is no owner's: the role's name alone gives
		// nothing (AP SecondFactor v1.12, Block 13); nor is a scoped one's:
		// an owner is never scoped, so one that is (a restore made it) fails
		// closed (AP Apartments v1.4, Block 9).
		return p.mode != modeUsers || p.user.Role == store.RoleOwner && p.user.IntegrationID == 0 && p.integration == nil && !p.limited && p.scope == nil
	}
	if capability == capAny || p.has(capability) {
		return true
	}
	if capability == "units.read" && (r.Pattern == unitEventsRoute || r.Pattern == unitTicketRoute) && ownSourceKey(p) {
		// A source's own key opens the units' stream for its commands, with
		// no unit of its own to read there (units_commands.go).
		return true
	}
	if capability == "read" && r.Pattern == commandRoute && (p.has("units.control") || p.has("units.read")) {
		// The author of a unit's command reads it without read (D37-A); the
		// handler refuses every other command to who lacks read.
		return true
	}
	if capability == "users" && (p.has("guests") || p.has("passwords") || p.has("integrations") || selfOf(p, r.PathValue("name"))) {
		return true
	}
	if capability == "guests" && p.has("apartments") && isStayRoute(r) {
		// The stay routes are a scoped maker's too, which holds guests, and
		// stay an unscoped holder of apartments's (stay_maker.go).
		return true
	}
	if capability == "rename" && r.Pattern == "PUT /api/v1/cubes/{sn}/devices/{rf}" && p.has("structure") {
		// A move: the handler asks for structure with room_id and rename with name.
		return true
	}
	if capability == "pair" && r.Pattern == "POST /api/v1/cubes/{sn}/devices/{rf}/life" && p.has("structure") {
		// A predecessor: the handler asks for structure with replaces and
		// pair with revive or new (devicelife_api.go).
		return true
	}
	return false
}

// isStayRoute says that r is one of the three stay routes (apartments_api.go),
// which a scoped maker holds with guests and an unscoped holder of
// apartments (allowed) as before.
func isStayRoute(r *http.Request) bool {
	return strings.Contains(r.Pattern, "/apartments/{id}/users/{name}/stays")
}

// authorize checks a request to an /api route registered with a
// capability. It writes the error response and returns false when the
// request may not proceed, else the principal. The event stream also
// opens with ?ticket=<ticket> from issueTicket and, deprecated,
// ?token=<token>, because browsers open it without headers. route is the
// route's scope mode (route_modes.go).
func (s *Server) authorize(w http.ResponseWriter, r *http.Request, capability string, route routeMode) (*principal, bool) {
	ctx := r.Context()
	mode := s.authMode(ctx)
	if capability == capMail && (mode == modeOpen || mode == modeLegacy && s.legacyToken() == "") {
		writeRefusal(w, refuse(http.StatusForbidden, codeMailNeedsUsers))
		return nil, false
	}
	if mode == modeOpen || mode == modeLegacy && s.legacyToken() == "" {
		// A server that asks for no key answers its local network only.
		if !s.openAllowed(r) {
			writeRefusal(w, refuse(http.StatusForbidden, codeServerOpenLocalOnly))
			return nil, false
		}
		if !s.openHostAllowed(r) {
			writeRefusal(w, refuse(http.StatusForbidden, codeServerOpenHostRefused))
			return nil, false
		}
		return &principal{mode: mode}, true
	}
	if capability == capNone {
		// The sign-ins: nobody yet. Each checks the address's lockout
		// itself (lockedOut), since one that goes on with a sign-in by
		// OPAQUE started was checked and counted at the start, and a
		// lockout that start set is its own to lift (opaque_api.go).
		return &principal{mode: mode}, true
	}
	from := s.fromOf(r)
	ip := from.ip
	key := store.LockoutAddr(ip)
	if d := s.limiter.lockedFor(ctx, key); d > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(d.Round(time.Second)/time.Second)))
		writeRefusal(w, refuse(http.StatusTooManyRequests, codeAddressLockedOut))
		return nil, false
	}
	// The phone's time is read before any token: a header more than 30 s
	// off the server's is 401 clock_off whatever the token, known or not,
	// so that it tells nothing about a key, and counts toward no lockout,
	// since no token was checked (AP MobileApp v1.7, Block 22, D152-C,
	// D161-C).
	proof, hasProof := readKeyProof(r)
	if hasProof && mode == modeUsers {
		if err := proofClockOff(proof, s.proofTime(ctx)); err != nil {
			if proof.hasD {
				s.log.Debug("api: a phone's clock off", "remote", from.ip, "phone_correction", proof.d)
			}
			writeRefusal(w, err)
			return nil, false
		}
	}
	var p *principal
	var why error
	// guess: the request presented something to check that is a guess,
	// a Bearer header (an empty one included, which arrives as "Bearer",
	// its space trimmed), a stream ticket or a stream token, that no
	// live token or ticket matched and that is no token the server
	// issued and that ended. Only such a request guesses, and only its
	// refusal counts toward the lockout; one that offers nothing, or
	// only a token that ended (revoked, logged out, expired, a session
	// whose key was revoked: D64-A), is refused all the same,
	// uncounted, so that a page before its sign-in, a client sending
	// again a session that ended, or a scanner behind a proxy that is
	// not trusted, does not lock the address out. A guessed secret
	// never hits the hash of a token that was issued. A Bearer header
	// that is a guess is refused as it is, the stream's ticket and token
	// beside it not read, so that a live one neither answers for the
	// guess, nor tells by its Deprecation header whether the guess was
	// right, nor clears the address's count with its success.
	h := r.Header.Get("Authorization")
	guess := h == "Bearer"
	if strings.HasPrefix(h, "Bearer ") {
		p, why = s.resolve(ctx, mode, strings.TrimPrefix(h, "Bearer "), from, proof)
		guess = guessed(why)
	}
	if p == nil && !guess && r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/events") {
		q := r.URL.Query()
		ticket, tok := q.Get("ticket"), q.Get("token")
		target := ""
		if ticket != "" {
			target = s.streamTarget(ctx, r)
		}
		if tp, ok := s.tickets.redeem(ticket, target); ok {
			// The ticket's caller is asked again before the stream sends
			// anything, as at each keep-alive: one no longer let in since
			// the ticket was issued (its key revoked, its user disabled,
			// another installation accepted) is refused as a token that
			// ended is, uncounted, and the page's next ticket asks it to
			// sign in. A key held to addresses, or its session, is held
			// to them where the ticket is redeemed too, by its list as it
			// stands now (AP KeyLife v1.3, D44-A): a ticket taken at an
			// allowed address opens no stream elsewhere.
			if np, ok := s.admittedHolding(ctx, tp, streamNeeds(target)); !ok {
				why = errEndedToken
			} else if err := s.keyFromRefused(ctx, np.token, from); err != nil {
				why = err
			} else {
				// The ticket's caller, holding what it holds now: a
				// capability marked since the ticket was issued is off.
				cp := *tp
				cp.token, cp.caps, cp.off = np.token, np.caps, np.off
				cp.limited, cp.withheld, cp.marked = np.limited, np.withheld, np.marked
				// and with the scope of now: the stream opens with the one of
				// its redeem, which its keep-alives compare (apartmentEvents)
				cp.scope = np.scope
				p = &cp
			}
		} else {
			guess = guess || ticket != ""
			if tok != "" {
				if p, why = s.resolve(ctx, mode, tok, from, proof); p != nil {
					w.Header().Set("Deprecation", tokenQueryDeprecated)
				}
				guess = guess || guessed(why)
			}
		}
	}
	if p == nil {
		var fe *forbiddenError
		switch {
		case errors.As(why, &fe):
			// A real token whose user may not use the API now: not a
			// failed check, and the message says why; a guess beside it
			// (a wrong ticket beside such a Bearer header) counts all the
			// same.
			if guess && s.limiter.fail(ctx, key) {
				s.logLockout(ip, "tokens")
			}
			writeRefusal(w, fe.he)
		case why != nil && !errors.Is(why, errBadToken):
			logFailed(ctx, s.log, slog.LevelError, "api: token not resolved", why)
			writeError(w, http.StatusInternalServerError, "authentication failed; see the log")
		case errors.Is(why, errMovedToken) && !guess:
			// a session an exchange ended, its own token sent again: the
			// same status as token_wrong, so that a client that reads the
			// status alone ends its session as before; counts nothing. The
			// owner may trace a relay: the address and the session's id,
			// never a token.
			var moved movedError
			if errors.As(why, &moved) {
				s.log.InfoContext(ctx, "api: a session taken over at the home address is used again", "remote", ip, "token", moved.id)
			}
			writeRefusal(w, refuse(http.StatusUnauthorized, codeSessionMoved))
		default:
			if guess && s.limiter.fail(ctx, key) {
				s.logLockout(ip, "tokens")
			}
			writeRefusal(w, refuse(http.StatusUnauthorized, codeTokenWrong)) // errBadToken's words
		}
		return nil, false
	}
	s.limiter.succeed(ctx, key)
	q, no := s.integrationPrincipal(ctx, r, p)
	if no != nil {
		body := map[string]any{"error": no.msg}
		if no.code != nil {
			body["code"] = no.code.name
		}
		writeJSON(w, no.status, body)
		return p, false // the audit names who was refused
	}
	p = q
	// Every request of an integration's own key is its sign of life
	// (HeatSource.D42-B). Here and not where a stream asks again, which is
	// no request.
	if ownSourceKey(p) {
		s.hearSource(ctx, p.integration.ID)
	}
	// A scoped principal's answers are not kept, and its route's mode is
	// applied before the capability, so that the answer is the same whatever
	// the principal holds (AP Apartments v1.5, Block 10, part 10e).
	if p.scoped() {
		w.Header().Set("Cache-Control", "no-store")
		if !s.modesOff.Load() && s.refuseByMode(w, r, p, route) {
			return p, false // the audit names who was refused
		}
	}
	if !s.allowed(p, capability, r) {
		if capability == capMail && p.mode != modeUsers {
			// a server with no users but an API token
			writeRefusal(w, refuse(http.StatusForbidden, codeMailNeedsUsers))
			return p, false
		}
		if capability == capOwner || capability == capMail {
			if p.limited && p.user.Role == store.RoleOwner {
				writeRefusal(w, refuse(http.StatusForbidden, code2FAFullSession))
				return p, false
			}
			writeRefusal(w, refuse(http.StatusForbidden, codeCapabilityOwnerOnly))
			return p, false
		}
		var instead []string // the others that admit to the route (allowed)
		switch {
		case capability == "users":
			instead = []string{"guests", "passwords", "integrations"}
		case capability == "rename" && r.Pattern == "PUT /api/v1/cubes/{sn}/devices/{rf}":
			instead = []string{"structure"}
		case capability == "guests" && isStayRoute(r) && !p.scoped():
			// the stay routes were apartments' before a maker held them
			capability, instead = "apartments", []string{"guests"}
		}
		refuseMissing(w, p, capability, instead...)
		return p, false // the audit names who was refused
	}
	return p, true
}

// refuseMissing answers a request whose principal lacks the capability, as
// authorize does: through an integration 403 with the plain text of its
// own, else capability_required (capability_needs_2fa where the second
// factor would give it, or one of instead).
func refuseMissing(w http.ResponseWriter, p *principal, capability string, instead ...string) {
	if p.integration != nil {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": capabilityRequired(capability), "code": codeForbidden.name})
		return
	}
	writeRefusal(w, refuseCapability(p, capability, refuse(http.StatusForbidden, codeCapabilityRequired, capability), instead...))
}

// lockedOut answers a sign-in from an address or for a name that is
// locked out: 429 with Retry-After, nil when neither is. A key "" is
// not checked: the revoke by code checks the address alone.
func (s *Server) lockedOut(w http.ResponseWriter, ctx context.Context, addrKey, userKey string) error {
	locked := func(key string) bool {
		if key == "" {
			return false
		}
		d := s.limiter.lockedFor(ctx, key)
		if d > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(d.Round(time.Second)/time.Second)))
		}
		return d > 0
	}
	switch {
	case locked(addrKey):
		return refuse(http.StatusTooManyRequests, codeAddressLockedOut)
	case locked(userKey):
		return refuse(http.StatusTooManyRequests, codeUserLockedOut)
	}
	return nil
}

// cubeTarget is the ticket target of a Cube's event stream.
func cubeTarget(sn string) string { return "cube:" + strings.ToLower(sn) }

// aptTarget is the ticket target of an apartment's event stream.
func aptTarget(uuid string) string { return "apt:" + uuid }

// streamNeeds is the capability the stream of the ticket target asks of
// its caller.
func streamNeeds(target string) string {
	if target == unitsTarget {
		return "units.read"
	}
	return "read"
}

// streamTarget is the ticket target of the event stream the request opens,
// by its route: the heating units', the stream of all Cubes, the Cube's of
// {sn}, or the apartment's of {id}, a key or a uid, which is bound by its
// uuid. "" for an apartment the store does not know, which no ticket is for.
func (s *Server) streamTarget(ctx context.Context, r *http.Request) string {
	if r.Pattern == unitEventsRoute {
		return unitsTarget
	}
	if r.Pattern == "GET /api/v1/events" {
		return allCubesTicket
	}
	if sn := r.PathValue("sn"); sn != "" {
		return cubeTarget(sn)
	}
	ref := r.PathValue("id")
	if ref == "" || s.opts.Store == nil {
		return ""
	}
	a, ok, err := s.opts.Store.Apartment(ctx, ref)
	if err != nil || !ok {
		return ""
	}
	return aptTarget(a.UUID)
}

// issueTicket handles POST /cubes/{sn}/events/ticket: a single-use
// ticket that opens that Cube's event stream within TicketLifetime, so
// that the token never has to go into a URL.
func (s *Server) issueTicket(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.cube(r); err != nil {
		return err
	}
	return s.writeTicket(w, cubeTarget(r.PathValue("sn")), principalOf(r))
}

// issueApartmentTicket handles POST /apartments/{id}/events/ticket: the
// ticket of an apartment's event stream, bound to the apartment's uuid.
func (s *Server) issueApartmentTicket(w http.ResponseWriter, r *http.Request) error {
	a, _ := r.Context().Value(apartmentKey).(*store.Apartment)
	if a == nil {
		return fail(http.StatusInternalServerError, "the apartment was not resolved")
	}
	return s.writeTicket(w, aptTarget(a.UUID), principalOf(r))
}

// writeTicket issues a ticket for the target and answers it.
func (s *Server) writeTicket(w http.ResponseWriter, target string, p *principal) error {
	id, exp, err := s.tickets.issue(target, p)
	if errors.Is(err, errTooManyTickets) {
		return refuseSaying(http.StatusServiceUnavailable, err.Error(), codeStreamTicketsTooMany)
	}
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": id, "expires_at": exp})
	return nil
}

// isOwner reports whether the principal passes a route of the owner's alone
// as allowed(capOwner) does: outside users mode everyone, in it a user of the
// role owner, signed in or by a key of its own, not one that comes through an
// integration and not a limited session: the settings that only an owner
// changes (settingOwnerOnly) and the findings an owner settles of their own
// (AP SecondFactor v1.20, Block 32).
func isOwner(p *principal) bool {
	return !p.named() || p.user.Role == store.RoleOwner && !p.throughIntegration() && !p.limited && p.scope == nil
}
