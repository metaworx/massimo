// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Sign-in through an OpenID Connect provider (docs/api-v1.md, "Sign-in
// through OpenID Connect"; the providers and identities are the store's,
// providers.go and identities.go):
//
//	GET  /api/v1/login/providers        → the enabled providers, for the buttons
//	POST /api/v1/login/oidc/{key}       {redirect} → {url}, the provider's page
//	GET  /api/v1/login/oidc/callback    ?code&state → 303 to the page, #oidc=<code>
//	POST /api/v1/login/oidc/finish      {code} → a session, as POST /api/v1/login
//	POST /api/v1/users/{name}/identities/link/{key}  {redirect} → {url}, a link
//	                                    of the user's own account; the callback
//	                                    sends the page back with #oidc-link-confirm=<code>
//	                                    or #oidc-link-error=<reason>
//	POST /api/v1/login/second           {pending, provider, redirect} → {url}, a link
//	                                    at the first sign-in (signin_provider.go)
//	GET, POST, DELETE /api/v1/users/{name}/identities/link/pending/{code}
//	                                    the link come back: shown, stored, dropped
//
// The authorization code flow with PKCE, the server a confidential
// client. The id_token comes straight from the token endpoint over TLS,
// which OpenID Connect Core 1.0, 3.1.3.7 lets stand in for checking its
// signature; its iss, aud, exp and nonce are checked. Where the
// discovery names a userinfo endpoint, its answer for the same subject
// fills in what the id_token lacks: Nextcloud's OIDC app, since its 2.0,
// puts the e-mail and the profile there only. The callback hands
// the page a one-time code in the fragment, which the page trades for the
// session, so that the session's token never sits in a URL.

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// oidcStartTTL is how long a sign-in started waits for the provider.
	oidcStartTTL = 10 * time.Minute
	// oidcCodeTTL is how long the page has to trade the callback's code.
	oidcCodeTTL = time.Minute
	// oidcDiscoveryTTL is how long a discovery document is kept.
	oidcDiscoveryTTL = time.Hour
	// oidcCallback is the callback's path under the page's address: the
	// redirect URI to register at a provider.
	oidcCallback = "api/v1/login/oidc/callback"
	// oidcLeeway is the clock skew an id_token's exp is given.
	oidcLeeway = time.Minute
	// oidcLogError is how many bytes a log line takes of an error that may
	// hold a provider's text: more than maxLogValue, since the reason comes
	// last, behind the address asked.
	oidcLogError = 500
)

// The reasons a callback sends the page in #oidc-error=.
const (
	oidcDenied   = "denied"   // the provider said no, or the user cancelled there
	oidcFailed   = "failed"   // the provider's answer did not do
	oidcRefused  = "refused"  // no user here for that account
	oidcDisabled = "disabled" // the user is disabled or has expired
	// oidcNoEmail and oidcUnverified are a refusal (no user here) where
	// the provider sent no e-mail, or one it did not mark verified, and
	// a waiting e-mail would have bound
	oidcNoEmail    = "noemail"
	oidcUnverified = "unverified"
	// oidcTaken is a link of an account another user has
	oidcTaken = "taken"
	// oidcGroup is a sign-in or link of an account in none of the
	// groups the provider admits
	oidcGroup = "group"
)

// oidcClient talks to the providers.
var oidcClient = &http.Client{Timeout: 10 * time.Second}

// adminCapabilities are the capabilities a role that a provider gives
// the users it creates may not hold (AP Oidc v1.0, D4-A: never above
// operator), owner aside; and the server's backups, which hold the
// people, the sign-in and the integrations (AP ServerBackup, D15-A).
var adminCapabilities = []string{"guests", "users", "passwords", "roles", "roles.disable", "capabilities", "cubes", "cubes.reboot", "factory.reset", "settings",
	"update", "restart", "reboot", "audit", "auth", "apartments", "backup.server", "backup.retry", capMail}

// cutBytes is s, cut to at most n bytes where a character starts.
func cutBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// oidcErrorText is an error of the flow as the log takes it.
func oidcErrorText(err error) string { return cutBytes(err.Error(), oidcLogError) }

// providerUnreached is the answer for a provider a flow cannot be started
// at. Its error may hold what the provider sent, of any size, and is cut
// as the log's: who follows an invitation gets it too.
func providerUnreached(key string, err error) error {
	why := oidcErrorText(err)
	return refuseSaying(http.StatusBadGateway, fmt.Sprintf("provider %s: %s", key, why), codeProviderUnreached, key, why)
}

// oidcDiscovery is the part of a provider's discovery document the flow
// uses.
type oidcDiscovery struct {
	Issuer                string   `json:"issuer"`
	AuthorizationEndpoint string   `json:"authorization_endpoint"`
	TokenEndpoint         string   `json:"token_endpoint"`
	UserinfoEndpoint      string   `json:"userinfo_endpoint"`
	TokenAuthMethods      []string `json:"token_endpoint_auth_methods_supported"`
	fetched               time.Time
}

// oidcStarted is a sign-in sent to its provider.
type oidcStarted struct {
	provider string
	nonce    string
	verifier string
	redirect string // the page's address
	linkUser int64  // a link of this user's, not a sign-in
	step     string // a link for this pending step, not a sign-in
	flow     int    // which of the step's starts this is
	expires  time.Time
}

// oidcProven is a callback's one-time code: the user it found.
type oidcProven struct {
	userID   int64
	provider string
	vouched  *vouchedAddress
	ip       string
	expires  time.Time
}

// oidcFlows are the sign-ins started, the codes given and the discovery
// documents read, in memory, at most maxTracked of the first two: a
// restart ends them, and the user starts again.
type oidcFlows struct {
	mu        sync.Mutex
	started   map[string]*oidcStarted     // by state
	proven    map[string]*oidcProven      // by code
	pending   map[string]*oidcPendingLink // by code
	discovery map[string]oidcDiscovery
}

// oidcPendingLink is a link come back from its provider, shown to its
// user before it is stored (AP Oidc v1.2, D38-A): the account's subject
// and details, for the user who started it, from its address.
type oidcPendingLink struct {
	userID     int64
	providerID int64
	provider   string
	subject    string
	details    store.IdentityDetails
	ip         string
	expires    time.Time
}

// hold keeps a pending link under a new code; empty when maxTracked
// wait.
func (o *oidcFlows) hold(p *oidcPendingLink, now time.Time) string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.pending == nil {
		o.pending = map[string]*oidcPendingLink{}
	}
	for k, v := range o.pending {
		if !now.Before(v.expires) {
			delete(o.pending, k)
		}
	}
	if len(o.pending) >= maxTracked {
		return ""
	}
	code := randomID()
	o.pending[code] = p
	return code
}

// pendingLink finds a pending link for its user from its address, and
// with take ends it; false for none, one too old, another user's or one
// from another address, which stays.
func (o *oidcFlows) pendingLink(code string, userID int64, ip string, now time.Time, take bool) (*oidcPendingLink, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	p, ok := o.pending[code]
	if !ok || p.userID != userID || p.ip != ip {
		return nil, false
	}
	if !now.Before(p.expires) {
		delete(o.pending, code)
		return nil, false
	}
	if take {
		delete(o.pending, code)
	}
	return p, true
}

// start keeps a sign-in under a new state; false when maxTracked wait.
func (o *oidcFlows) start(st *oidcStarted, now time.Time) (string, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.started == nil {
		o.started = map[string]*oidcStarted{}
	}
	for k, v := range o.started {
		if !now.Before(v.expires) {
			delete(o.started, k)
		}
	}
	if len(o.started) >= maxTracked {
		return "", false
	}
	id := randomID()
	o.started[id] = st
	return id, true
}

// takeStarted ends a sign-in started; false for none, or one too old.
func (o *oidcFlows) takeStarted(state string, now time.Time) (*oidcStarted, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	st, ok := o.started[state]
	delete(o.started, state)
	return st, ok && now.Before(st.expires)
}

// prove gives a one-time code for a user found; empty when maxTracked
// wait.
func (o *oidcFlows) prove(p *oidcProven, now time.Time) string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.proven == nil {
		o.proven = map[string]*oidcProven{}
	}
	for k, v := range o.proven {
		if !now.Before(v.expires) {
			delete(o.proven, k)
		}
	}
	if len(o.proven) >= maxTracked {
		return ""
	}
	code := randomID()
	o.proven[code] = p
	return code
}

// takeProven spends a code: false for none, one too old, or one given to
// another address.
func (o *oidcFlows) takeProven(code, ip string, now time.Time) (*oidcProven, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	p, ok := o.proven[code]
	delete(o.proven, code)
	return p, ok && now.Before(p.expires) && p.ip == ip
}

// oidcDiscover reads a provider's discovery document, kept for an hour; its
// issuer must be the provider's, its endpoints https (http on loopback,
// as the issuer may be).
func (s *Server) oidcDiscover(ctx context.Context, p store.AuthProvider) (oidcDiscovery, error) {
	now := time.Now()
	s.oidc.mu.Lock()
	d, ok := s.oidc.discovery[p.Issuer]
	s.oidc.mu.Unlock()
	if ok && now.Sub(d.fetched) < oidcDiscoveryTTL {
		return d, nil
	}
	d, err := fetchDiscovery(ctx, p.Issuer)
	if err != nil {
		return oidcDiscovery{}, err
	}
	if d.Issuer != p.Issuer {
		return oidcDiscovery{}, fmt.Errorf("discovery: the document's issuer %q is not the provider's %q", d.Issuer, p.Issuer)
	}
	d.fetched = now
	s.oidc.mu.Lock()
	if s.oidc.discovery == nil {
		s.oidc.discovery = map[string]oidcDiscovery{}
	}
	s.oidc.discovery[p.Issuer] = d
	s.oidc.mu.Unlock()
	return d, nil
}

// fetchDiscovery reads the discovery document of an issuer, uncached,
// and checks its endpoints: https, or http where the issuer is.
func fetchDiscovery(ctx context.Context, issuer string) (oidcDiscovery, error) {
	var d oidcDiscovery
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(issuer, "/")+"/.well-known/openid-configuration", nil)
	if err != nil {
		return d, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := oidcClient.Do(req)
	if err != nil {
		return d, fmt.Errorf("discovery: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return d, fmt.Errorf("discovery: %s", resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&d); err != nil {
		return d, fmt.Errorf("discovery: %w", err)
	}
	if !endpointOK(d.AuthorizationEndpoint, issuer) || !endpointOK(d.TokenEndpoint, issuer) {
		return d, errors.New("discovery: the endpoints are missing, or not https")
	}
	if d.UserinfoEndpoint != "" && !endpointOK(d.UserinfoEndpoint, issuer) {
		d.UserinfoEndpoint = ""
	}
	return d, nil
}

// checkIssuer reads the discovery document of the issuer a provider is
// saved with (AP Oidc v1.1, D27-A) and returns the issuer to keep: the
// one given, or the document's where the two differ only by a trailing
// slash, since the sign-in compares them exactly; its error is the
// refusal of the issuer (400, with its code).
func checkIssuer(ctx context.Context, issuer string) (string, error) {
	d, err := fetchDiscovery(ctx, issuer)
	switch {
	case err != nil:
		why := oidcErrorText(err) // it may hold what the provider sent
		return "", refuseSaying(http.StatusBadRequest, fmt.Sprintf("the provider was not reached at %s: %s", issuer, why), codeProviderIssuerUnreach, issuer, why)
	case d.Issuer == issuer:
		return issuer, nil
	case strings.TrimSuffix(d.Issuer, "/") == strings.TrimSuffix(issuer, "/"):
		return d.Issuer, nil
	}
	return "", refuse(http.StatusBadRequest, codeProviderIssuerOther, cutBytes(d.Issuer, oidcLogError), issuer)
}

// endpointOK reports whether an endpoint is an absolute https URL, or
// http where the issuer itself is (a provider on loopback).
func endpointOK(v, issuer string) bool {
	u, err := url.Parse(v)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && strings.HasPrefix(issuer, "http://")
}

// pageAddress checks the page's address a start sends: an absolute http
// or https URL without a query or fragment, ending with a slash.
func pageAddress(v string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(v))
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", false
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	return u.String(), true
}

// loginProviders handles GET /api/v1/login/providers: the providers a
// user may sign in through, by key and name, for the sign-in's buttons;
// none on a server without users.
func (s *Server) loginProviders(w http.ResponseWriter, r *http.Request) error {
	out := []map[string]string{}
	if s.opts.Store != nil && s.authMode(r.Context()) == modeUsers {
		var err error
		if out, err = s.enabledProviders(r.Context()); err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	// The day every password was removed, for the sign-in card's line, the
	// same for every caller: nothing of any account.
	if st := s.opts.Store; st != nil {
		at, recent, err := st.PasswordsRemovedWithin(r.Context(), passwordsRemovedShown)
		if err != nil {
			logFailed(r.Context(), s.log, slog.LevelWarn, "api: when the passwords were removed not read", err)
		} else if recent {
			// the day alone, on the server's clock: a caller without a
			// token learns no time of it
			w.Header().Set(PasswordsRemovedHeader, at.Local().Format(time.DateOnly))
		}
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// enabledProviders are the providers switched on, by key and name.
func (s *Server) enabledProviders(ctx context.Context) ([]map[string]string, error) {
	list, err := s.opts.Store.Providers(ctx)
	if err != nil {
		return nil, err
	}
	out := []map[string]string{}
	for _, p := range list {
		if p.Enabled {
			out = append(out, map[string]string{"key": p.Key, "name": cmpOr(p.Name, p.Key)})
		}
	}
	return out, nil
}

const (
	// PasswordsRemovedHeader is on GET /api/v1/login/providers for
	// passwordsRemovedShown after every password was removed (AP
	// IncidentTools v1.0, Block 4): the time of it.
	PasswordsRemovedHeader = "X-Massimo-Passwords-Removed"
	passwordsRemovedShown  = 14 * 24 * time.Hour
)

// cmpOr is the first of the strings that is not empty.
func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// oidcStartRequest is the body of POST /api/v1/login/oidc/{key}.
type oidcStartRequest struct {
	// Redirect is the page's address, under which the callback is the
	// redirect URI, and to which the callback sends the browser back.
	Redirect string `json:"redirect"`
}

// oidcStartLogin handles POST /api/v1/login/oidc/{key}: the provider's
// authorization URL for a new sign-in, with its state, nonce and PKCE
// challenge, which the page opens. An address locked out is refused, as
// for a password.
func (s *Server) oidcStartLogin(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.loginMode(ctx); err != nil {
		return err
	}
	key := strings.ToLower(r.PathValue("key"))
	auditTarget(r, "provider:"+key)
	var req oidcStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "body must have \"redirect\", the page's address")
	}
	redirect, ok := pageAddress(req.Redirect)
	if !ok {
		return fail(http.StatusBadRequest, "redirect: an http or https address without a query or fragment")
	}
	if d := s.limiter.lockedFor(ctx, store.LockoutAddr(s.clientIP(r))); d > 0 {
		w.Header().Set("Retry-After", fmt.Sprint(int(d.Round(time.Second)/time.Second)))
		return refuseSaying(http.StatusTooManyRequests, "too many failed sign-ins from this address; try again later", codeAddressLockedOut)
	}
	p, ok, err := s.opts.Store.Provider(ctx, key)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || !p.Enabled {
		return refuse(http.StatusNotFound, codeProviderUnknown, key)
	}
	return s.oidcStartFlow(w, r, p, redirect, oidcStarted{})
}

// oidcStartFlow keeps a sign-in, or the link what names (a user's, or a
// pending step's), started at the provider p and answers its authorization
// URL, with its state, nonce and PKCE challenge.
func (s *Server) oidcStartFlow(w http.ResponseWriter, r *http.Request, p store.AuthProvider, redirect string, what oidcStarted) error {
	ctx := r.Context()
	d, err := s.oidcDiscover(ctx, p)
	if err != nil {
		s.log.Warn("api: OpenID Connect provider not reached", "provider", p.Key, "error", oidcErrorText(err))
		return providerUnreached(p.Key, err)
	}
	now := time.Now()
	verifier := randomID() + randomID()
	what.provider, what.nonce, what.verifier = p.Key, randomID(), verifier
	what.redirect, what.expires = redirect, now.Add(oidcStartTTL)
	started := &what
	state, ok := s.oidc.start(started, now)
	if !ok {
		return passwordBusy(store.ErrBusy)
	}
	auth, err := url.Parse(d.AuthorizationEndpoint)
	if err != nil {
		return providerUnreached(p.Key, err)
	}
	sum := sha256.Sum256([]byte(verifier)) // PKCE's S256 of a random value (RFC 7636)
	q := auth.Query()
	for k, v := range map[string]string{
		"response_type": "code", "client_id": p.ClientID, "redirect_uri": redirect + oidcCallback, "scope": p.Scopes,
		"state": state, "nonce": started.nonce,
		"code_challenge": base64.RawURLEncoding.EncodeToString(sum[:]), "code_challenge_method": "S256",
	} {
		q.Set(k, v)
	}
	auth.RawQuery = q.Encode()
	writeJSON(w, http.StatusOK, map[string]any{"url": auth.String(), "expires_at": started.expires})
	return nil
}

// oidcClaims are the id_token's claims the sign-in reads.
type oidcClaims struct {
	Issuer            string          `json:"iss"`
	Subject           string          `json:"sub"`
	Audience          json.RawMessage `json:"aud"`
	AuthorizedParty   string          `json:"azp"`
	Expiry            float64         `json:"exp"`
	Nonce             string          `json:"nonce"`
	Email             string          `json:"email"`
	EmailVerified     json.RawMessage `json:"email_verified"`
	Name              string          `json:"name"`
	PreferredUsername string          `json:"preferred_username"`
	// raw are all the claims, for the groups (groupsOf)
	raw map[string]json.RawMessage
}

// decodeClaims reads the claims of a JSON object: those the sign-in
// reads, and all of them raw.
func decodeClaims(data []byte, c *oidcClaims) error {
	if err := json.Unmarshal(data, c); err != nil {
		return err
	}
	return json.Unmarshal(data, &c.raw)
}

// groupsOf reads a claim of groups: a list of strings, or one string;
// none where the claim is absent or of another kind.
func (c oidcClaims) groupsOf(claim string) []string {
	v, ok := c.raw[claim]
	if !ok {
		return nil
	}
	var many []string
	if json.Unmarshal(v, &many) == nil {
		return many
	}
	var one string
	if json.Unmarshal(v, &one) == nil && one != "" {
		return []string{one}
	}
	return nil
}

// details are what the claims say of the account, kept on its identity,
// its groups from the provider's claim.
func (c oidcClaims) details(p store.AuthProvider) store.IdentityDetails {
	return store.IdentityDetails{Email: c.Email, Name: c.Name, Username: c.PreferredUsername, Groups: c.groupsOf(p.GroupsClaim)}
}

// verified reports whether the provider vouches for the e-mail: true,
// or "true" as some providers write it.
func (c oidcClaims) verified() bool {
	v := strings.Trim(string(c.EmailVerified), `"`)
	return v == "true"
}

// audiences is aud, one or a list.
func (c oidcClaims) audiences() []string {
	var one string
	if json.Unmarshal(c.Audience, &one) == nil {
		return []string{one}
	}
	var many []string
	json.Unmarshal(c.Audience, &many)
	return many
}

// exchange trades the code for the provider's tokens and returns the
// id_token's claims, checked against the provider and the sign-in.
func (s *Server) exchange(ctx context.Context, p store.AuthProvider, started *oidcStarted, code string) (oidcClaims, error) {
	d, err := s.oidcDiscover(ctx, p)
	if err != nil {
		return oidcClaims{}, err
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {started.redirect + oidcCallback}, "code_verifier": {started.verifier}}
	post := len(d.TokenAuthMethods) > 0 && !slices.Contains(d.TokenAuthMethods, "client_secret_basic") && slices.Contains(d.TokenAuthMethods, "client_secret_post")
	if post {
		form.Set("client_id", p.ClientID)
		form.Set("client_secret", p.ClientSecret)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return oidcClaims{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if !post {
		// RFC 6749, 2.3.1: each form-encoded before the basic scheme
		req.SetBasicAuth(url.QueryEscape(p.ClientID), url.QueryEscape(p.ClientSecret))
	}
	resp, err := oidcClient.Do(req)
	if err != nil {
		return oidcClaims{}, fmt.Errorf("token: %w", err)
	}
	defer resp.Body.Close()
	var answer struct {
		IDToken     string `json:"id_token"`
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&answer)
	if resp.StatusCode != http.StatusOK || answer.IDToken == "" {
		return oidcClaims{}, fmt.Errorf("token: %s %s", resp.Status, answer.Error)
	}
	var c oidcClaims
	if err := jwtClaims(answer.IDToken, &c); err != nil {
		return oidcClaims{}, fmt.Errorf("id_token: %w", err)
	}
	exp := time.Unix(int64(c.Expiry), 0)
	switch {
	case c.Issuer != p.Issuer:
		return oidcClaims{}, fmt.Errorf("id_token: issuer %q, not %q", c.Issuer, p.Issuer)
	case !slices.Contains(c.audiences(), p.ClientID):
		return oidcClaims{}, errors.New("id_token: not for this client")
	case c.AuthorizedParty != "" && c.AuthorizedParty != p.ClientID:
		return oidcClaims{}, errors.New("id_token: authorized for another client")
	case c.Expiry == 0 || time.Now().After(exp.Add(oidcLeeway)):
		return oidcClaims{}, errors.New("id_token: expired")
	case c.Nonce != started.nonce:
		return oidcClaims{}, errors.New("id_token: the nonce is not this sign-in's")
	case c.Subject == "":
		return oidcClaims{}, errors.New("id_token: no subject")
	}
	if d.UserinfoEndpoint != "" && answer.AccessToken != "" {
		if err := s.userinfo(ctx, d.UserinfoEndpoint, answer.AccessToken, &c); err != nil {
			if errors.Is(err, errOtherSubject) {
				return oidcClaims{}, err
			}
			s.log.Warn("api: OpenID Connect userinfo not read; the id_token's claims alone", "provider", p.Key, "error", oidcErrorText(err))
		}
	}
	return c, nil
}

// jwtClaims decodes the payload of a JWT into c, unchecked: the token
// came straight from the provider over TLS.
func jwtClaims(token string, c *oidcClaims) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errors.New("not a JWT")
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return err
	}
	return decodeClaims(raw, c)
}

// errOtherSubject is a userinfo answer for another subject than the
// id_token's, which OpenID Connect Core 1.0, 5.3.4 says must not be
// used: the sign-in fails.
var errOtherSubject = errors.New("userinfo: the answer is for another subject")

// userinfo reads the provider's userinfo endpoint with the access token
// and fills in the claims the id_token lacks: the e-mail with its
// verification, the name and the user name. An answer may be JSON or,
// where the client asked for it signed, a JWT.
func (s *Server) userinfo(ctx context.Context, endpoint, accessToken string, c *oidcClaims) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	resp, err := oidcClient.Do(req)
	if err != nil {
		return fmt.Errorf("userinfo: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("userinfo: %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("userinfo: %w", err)
	}
	var u oidcClaims
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "application/jwt") {
		err = jwtClaims(strings.TrimSpace(string(body)), &u)
	} else {
		err = decodeClaims(body, &u)
	}
	if err != nil {
		return fmt.Errorf("userinfo: %w", err)
	}
	if u.Subject != c.Subject {
		return errOtherSubject
	}
	c.fill(u)
	return nil
}

// fill takes from u, the userinfo's claims, what c lacks: the e-mail
// with its verification, or the verification of the same e-mail, the
// name and the user name.
func (c *oidcClaims) fill(u oidcClaims) {
	switch {
	case c.Email == "":
		c.Email, c.EmailVerified = u.Email, u.EmailVerified
	case len(c.EmailVerified) == 0 && strings.EqualFold(c.Email, u.Email):
		c.EmailVerified = u.EmailVerified
	}
	c.Name = cmpOr(c.Name, u.Name)
	c.PreferredUsername = cmpOr(c.PreferredUsername, u.PreferredUsername)
	for k, v := range u.raw {
		if _, ok := c.raw[k]; !ok {
			if c.raw == nil {
				c.raw = map[string]json.RawMessage{}
			}
			c.raw[k] = v
		}
	}
}

// autoRoleAllowed checks the role a provider gives the users it creates:
// one that exists, not owner, and holding none of adminCapabilities;
// the last two refused with their codes.
func autoRoleAllowed(ctx context.Context, st *store.Store, key string) error {
	if key == "" {
		key = store.RoleViewer
	}
	if key == store.RoleOwner {
		return refuse(http.StatusBadRequest, codeProviderAutoRoleOwner, key)
	}
	role, ok, err := st.Role(ctx, key)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: %s", store.ErrNoRole, key)
	}
	for _, c := range role.Capabilities {
		if slices.Contains(adminCapabilities, c) {
			return refuse(http.StatusBadRequest, codeProviderAutoRoleAdmin, key, c)
		}
	}
	return nil
}

// nameChars are the characters a login name may not have.
var nameChars = regexp.MustCompile(`[^a-z0-9` + regexp.QuoteMeta(store.UserNameSigns) + `]+`)

// newUserName makes a login name of a provider's claim: lower case, the
// characters a name may not have replaced, at most store.MaxUserName, starting
// with a letter or a digit; empty where nothing is left.
func newUserName(v string) string {
	v = nameChars.ReplaceAllString(strings.ToLower(strings.TrimSpace(v)), "-")
	v = strings.TrimLeft(v, store.UserNameSigns)
	if len(v) > store.MaxUserName {
		v = v[:store.MaxUserName]
	}
	return strings.TrimRight(v, store.UserNameSigns)
}

// oidcUser finds the user of a provider's claims: by its subject, else
// by a pre-link of its verified e-mail, which it binds, else a user
// created where the provider creates users for the e-mail's domain. The
// reason says why there is none.
func (s *Server) oidcUser(ctx context.Context, p store.AuthProvider, c oidcClaims) (store.User, int64, string, error) {
	st := s.opts.Store
	if u, i, ok, err := st.UserBySubject(ctx, p.ID, c.Subject); err != nil || ok {
		return u, i.ID, "", err
	}
	if c.Email != "" && c.verified() {
		if u, i, ok, err := st.BindIdentity(ctx, p.ID, c.Email, c.Subject); err != nil || ok {
			if ok {
				s.noteWayIn(ctx) // a sign-in, not asked: the server's first way in (AP KeyLife v1.3, Block 10)
				s.log.Info("OpenID Connect identity bound", "provider", p.Key, "user", u.Name)
			}
			return u, i.ID, "", err
		}
	}
	if c.Email == "" {
		return store.User{}, 0, oidcNoEmail, nil
	}
	if !c.verified() {
		// unverified where it would have counted: a waiting e-mail, or a
		// user created
		waits, err := st.EmailWaits(ctx, p.ID, c.Email)
		if err != nil {
			return store.User{}, 0, "", err
		}
		if waits || p.AutoCreate && p.AllowsDomain(c.Email) {
			return store.User{}, 0, oidcUnverified, nil
		}
		return store.User{}, 0, oidcRefused, nil
	}
	if !p.AutoCreate || !p.AllowsDomain(c.Email) {
		return store.User{}, 0, oidcRefused, nil
	}
	if err := autoRoleAllowed(ctx, st, p.AutoRole); err != nil {
		s.log.Warn("api: a provider's users are not created", "provider", p.Key, "error", err)
		return store.User{}, 0, oidcRefused, nil
	}
	role := cmpOr(p.AutoRole, store.RoleViewer)
	level, err := st.UserNames(ctx)
	if err != nil {
		return store.User{}, 0, "", err
	}
	if level != store.UserNamesAny {
		return s.newAddressUser(ctx, p, c, role)
	}
	name := newUserName(c.PreferredUsername)
	if name == "" {
		name = newUserName(c.Email[:strings.LastIndexByte(c.Email, '@')])
	}
	if name == "" {
		name = "user"
	}
	u, i, err := st.AddIdentityUser(ctx, store.User{Name: name, DisplayName: strings.TrimSpace(c.Name), Role: role}, p.ID, c.Subject, c.Email)
	if errors.Is(err, store.ErrBadName) {
		u, i, err = st.AddIdentityUser(ctx, store.User{Name: "user", DisplayName: strings.TrimSpace(c.Name), Role: role}, p.ID, c.Subject, c.Email)
	}
	if err != nil {
		return store.User{}, 0, "", err
	}
	s.noteWayIn(ctx)
	s.log.Info("user created by an OpenID Connect sign-in", "provider", p.Key, "user", u.Name, "role", u.Role)
	return u, i.ID, "", nil
}

// newAddressUser creates the user of a provider's claims where
// auth.user_names asks for an e-mail address: its name is the verified
// e-mail, as it is, or no user is made. An address that is no name and
// one that is taken are refused, none changed or suffixed to fit. Its
// domain is not looked up, under email_mx neither: the provider has
// verified the mailbox, and a DNS that fails would refuse the sign-in,
// which counts against the caller's address.
func (s *Server) newAddressUser(ctx context.Context, p store.AuthProvider, c oidcClaims, role string) (store.User, int64, string, error) {
	st := s.opts.Store
	refused := func(reason string, why error) (store.User, int64, string, error) {
		text := ""
		if why != nil {
			text = oidcErrorText(why)
		}
		s.log.Warn("api: a provider's user not created", "provider", p.Key, "error", text)
		return store.User{}, 0, reason, nil
	}
	// Judged before it is lower-cased: a letter outside ASCII may fold to
	// one inside it, and make another's address of this one.
	name := ""
	if !strings.ContainsFunc(c.Email, func(r rune) bool { return r > unicode.MaxASCII }) {
		name = store.NormalName(c.Email)
	}
	if !store.EmailName(name) {
		return refused(oidcRefused, fmt.Errorf("%w: %q", store.ErrNameNotEmail, c.Email))
	}
	if _, taken, err := st.User(ctx, name); err != nil {
		return store.User{}, 0, "", err
	} else if taken {
		return refused(oidcRefused, fmt.Errorf("%w: %s", store.ErrUserExists, name))
	}
	u, i, err := st.AddIdentityUser(ctx, store.User{Name: name, DisplayName: strings.TrimSpace(c.Name), Role: role}, p.ID, c.Subject, c.Email)
	switch {
	case errors.Is(err, store.ErrUserExists):
		return refused(oidcRefused, err)
	case err != nil:
		return store.User{}, 0, "", err
	}
	s.noteWayIn(ctx)
	s.log.Info("user created by an OpenID Connect sign-in", "provider", p.Key, "user", u.Name, "role", u.Role)
	return u, i.ID, "", nil
}

// oidcCallback handles GET /api/v1/login/oidc/callback, where the
// provider sends the browser: the code traded, the user found, and the
// browser sent back to the page with a one-time code in the fragment, or
// with the reason it was refused. A refusal counts as a failed sign-in
// of the address.
func (s *Server) oidcCallback(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	q := r.URL.Query()
	started, ok := s.oidc.takeStarted(q.Get("state"), time.Now())
	if !ok {
		return fail(http.StatusBadRequest, "no sign-in started under this state, or it took too long; sign in again from the page")
	}
	if started.step != "" {
		return s.oidcStepCallback(w, r, started)
	}
	ip := s.clientIP(r)
	back := func(fragment string) error {
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, started.redirect+"#"+fragment, http.StatusSeeOther)
		return nil
	}
	refuse := func(reason, who string, err error) error {
		if err != nil {
			s.log.Warn("api: OpenID Connect sign-in failed", "provider", started.provider, "remote", ip, "error", oidcErrorText(err))
		} else {
			s.log.Warn("api: OpenID Connect sign-in refused", "provider", started.provider, "remote", ip, "account", who, "reason", reason)
		}
		if reason != oidcDenied {
			if s.limiter.fail(ctx, store.LockoutAddr(ip)) {
				s.logLockout(ip, "logins")
			}
			s.logSignIn("login_failed", who, 0, ip)
		}
		return back("oidc-error=" + reason)
	}
	if e := q.Get("error"); e != "" {
		return refuse(oidcDenied, "", fmt.Errorf("the provider answered %s", cutBytes(e, maxLogValue)))
	}
	p, ok, err := s.opts.Store.Provider(ctx, started.provider)
	if err != nil || !ok || !p.Enabled {
		return refuse(oidcFailed, "", fmt.Errorf("the provider %s is gone or disabled: %v", started.provider, err))
	}
	claims, err := s.exchange(ctx, p, started, q.Get("code"))
	if err != nil {
		if started.linkUser != 0 {
			s.log.Warn("api: OpenID Connect link failed", "provider", started.provider, "remote", ip, "error", oidcErrorText(err))
			return back("oidc-link-error=" + oidcFailed)
		}
		return refuse(oidcFailed, "", err)
	}
	// the account as the log names it
	who := cutName(cmpOr(claims.Email, p.Key+":"+claims.Subject))
	if !p.AdmitsGroups(claims.groupsOf(p.GroupsClaim)) {
		if started.linkUser != 0 {
			s.log.Warn("api: OpenID Connect link refused", "provider", p.Key, "remote", ip, "account", who, "reason", oidcGroup)
			return back("oidc-link-error=" + oidcGroup)
		}
		return refuse(oidcGroup, who, nil)
	}
	if started.linkUser != 0 {
		return back(s.oidcLink(ctx, p, started.linkUser, claims, ip))
	}
	u, identity, reason, err := s.oidcUser(ctx, p, claims)
	switch {
	case err != nil:
		return refuse(oidcFailed, who, err)
	case reason != "":
		return refuse(reason, who, nil)
	case u.Disabled || u.Expired(time.Now()):
		return refuse(oidcDisabled, u.Name, nil)
	}
	if err := s.opts.Store.TouchIdentity(ctx, identity, claims.details(p)); err != nil {
		s.log.Warn("api: identity not touched", "error", err)
	}
	// the address the provider vouches for is taken once the session is made
	// (takeVouched), after a second factor where one is asked
	code := s.oidc.prove(&oidcProven{userID: u.ID, provider: p.Key, vouched: vouchedBy(p, u, identity, claims), ip: ip, expires: time.Now().Add(oidcCodeTTL)}, time.Now())
	if code == "" {
		return refuse(oidcFailed, u.Name, store.ErrBusy)
	}
	return back("oidc=" + code)
}

// oidcLink keeps the account of the claims as a pending link of the user
// who started the link (AP Oidc v1.2, Block 10), for the user to see
// before it is stored, and returns the fragment for the page:
// oidc-link-confirm=<code>, or oidc-link-error=taken where another user
// has the account (failed where it failed), which a page signed in
// shows in My profile, not on the sign-in card. A link is no sign-in: no session, nothing counted against
// the address.
func (s *Server) oidcLink(ctx context.Context, p store.AuthProvider, userID int64, c oidcClaims, ip string) string {
	st := s.opts.Store
	u, ok, err := st.UserByID(ctx, userID)
	if err != nil || !ok {
		s.log.Warn("api: OpenID Connect link failed", "provider", p.Key, "remote", ip, "error", cmpOr(fmt.Sprint(err), "the user is gone"))
		return "oidc-link-error=" + oidcFailed
	}
	if other, _, ok, err := st.UserBySubject(ctx, p.ID, c.Subject); err != nil {
		s.log.Warn("api: OpenID Connect link failed", "provider", p.Key, "user", u.Name, "remote", ip, "error", err)
		return "oidc-link-error=" + oidcFailed
	} else if ok && other.ID != u.ID {
		s.log.Warn("api: OpenID Connect link refused", "provider", p.Key, "user", u.Name, "remote", ip, "reason", oidcTaken)
		return "oidc-link-error=" + oidcTaken
	}
	code := s.oidc.hold(&oidcPendingLink{userID: u.ID, providerID: p.ID, provider: p.Key, subject: c.Subject, details: store.CleanDetails(c.details(p)), ip: ip,
		expires: time.Now().Add(oidcStartTTL)}, time.Now())
	if code == "" {
		s.log.Warn("api: OpenID Connect link failed", "provider", p.Key, "user", u.Name, "remote", ip, "error", store.ErrBusy)
		return "oidc-link-error=" + oidcFailed
	}
	return "oidc-link-confirm=" + code
}

// pendingLinkView is a pending link as GET …/link/pending/{code}
// answers it: the account at the provider, and the identities of the
// user at that provider a link would replace.
type pendingLinkView struct {
	Provider     string         `json:"provider"`
	ProviderName string         `json:"provider_name"`
	Subject      string         `json:"subject"`
	Email        string         `json:"email"`
	Name         string         `json:"name"`
	Username     string         `json:"username"`
	Groups       []string       `json:"groups"`
	Replaces     []identityView `json:"replaces"`
	ExpiresAt    time.Time      `json:"expires_at"`
}

// pendingLink finds the request's pending link, the user's own, and
// with take ends it.
func (s *Server) pendingLink(r *http.Request, take bool) (store.User, *oidcPendingLink, error) {
	st, err := s.userStore()
	if err != nil {
		return store.User{}, nil, err
	}
	u, a, err := s.targetUser(r, st, true)
	if err != nil {
		return store.User{}, nil, err
	}
	auditTarget(r, "user:"+u.Name)
	if !a.self {
		return store.User{}, nil, refuse(http.StatusForbidden, codeIdentityConfirmOwnOnly)
	}
	p, ok := s.oidc.pendingLink(r.PathValue("code"), u.ID, s.clientIP(r), time.Now(), take)
	if !ok {
		return store.User{}, nil, refuse(http.StatusNotFound, codeIdentityLinkUnknown)
	}
	return u, p, nil
}

// getPendingLink handles GET /api/v1/users/{name}/identities/link/pending/{code}:
// the link come back, for the user to confirm (AP Oidc v1.2, D38-A).
func (s *Server) getPendingLink(w http.ResponseWriter, r *http.Request) error {
	u, p, err := s.pendingLink(r, false)
	if err != nil {
		return err
	}
	st := s.opts.Store
	v := pendingLinkView{Provider: p.provider, ProviderName: p.provider, Subject: p.subject, Email: p.details.Email, Name: p.details.Name,
		Username: p.details.Username, Groups: p.details.Groups, ExpiresAt: p.expires}
	if v.Groups == nil {
		v.Groups = []string{}
	}
	if prov, ok, err := st.Provider(r.Context(), p.provider); err == nil && ok {
		v.ProviderName = cmpOr(prov.Name, prov.Key)
	}
	list, err := st.Identities(r.Context(), u.ID)
	if err != nil {
		return providerFail(err)
	}
	// the link is the user's own to see (pendingLink)
	stands, err := s.standingAddresses(r.Context(), st, u, access{self: true})
	if err != nil {
		return userFail(err)
	}
	v.Replaces = replacedBy(list, p.providerID, p.subject)
	for k := range v.Replaces {
		v.Replaces[k].Addresses = stands[v.Replaces[k].ID]
	}
	writeJSON(w, http.StatusOK, v)
	return nil
}

// replacedBy are the identities of list that a link of the account subject
// at the provider replaces (store.LinkIdentity); empty, not null, for none.
func replacedBy(list []store.Identity, providerID int64, subject string) []identityView {
	out := []identityView{}
	for _, i := range list {
		if i.ProviderID == providerID && i.Subject != subject {
			out = append(out, viewIdentity(i))
		}
	}
	return out
}

// confirmPendingLink handles POST /api/v1/users/{name}/identities/link/pending/{code}:
// the link stored, replacing the user's other identities at the provider.
// A link is a way in: the confirm asks for the password but while the
// server has never had one (asks.go; AP KeyLife, Block 9, D36-A), and
// notes the server's first way in. One that could give the account its
// first address asks for the password itself (asksLink).
func (s *Server) confirmPendingLink(w http.ResponseWriter, r *http.Request) error {
	// the link looked at, then asked, and taken only then: an ask keeps it
	// waiting under its code for the request sent again with the proof
	u, p, err := s.pendingLink(r, false)
	if err != nil {
		return err
	}
	// where the link replaces the identity an address stands on, it takes
	// the address, and asks for that in the other's place: the password
	list, err := s.opts.Store.Identities(r.Context(), u.ID)
	if err != nil {
		return providerFail(err)
	}
	var replaced []int64
	for _, i := range list {
		if i.ProviderID == p.providerID && i.Subject != p.subject {
			replaced = append(replaced, i.ID)
		}
	}
	drops, err := s.vouchesFor(r.Context(), s.opts.Store, u.ID, replaced...)
	if err != nil {
		return userFail(err)
	}
	if drops {
		err = s.asksAddressDrop(w, r, s.opts.Store, u, access{self: true})
	} else {
		err = s.asksLink(w, r, s.opts.Store, u, true, func(pr store.AuthProvider) bool { return pr.ID == p.providerID })
	}
	if err != nil {
		return err
	}
	fate, err := addressFate(r, "remove_address", store.AddressRemove)
	if err != nil {
		return err
	}
	u, p, err = s.pendingLink(r, true)
	if err != nil {
		return err
	}
	dropped := s.watchProviderAddresses(r.Context())
	i, err := s.opts.Store.LinkIdentity(r.Context(), u.ID, p.providerID, p.subject, p.details, fate)
	if errors.Is(err, store.ErrIdentityTaken) {
		return refuse(http.StatusConflict, codeIdentityTaken)
	}
	if err != nil {
		return providerFail(err)
	}
	dropped(s.requestBy(r))
	s.noteWayIn(r.Context())
	s.wakeMail()
	auditSubject(r, identitySubject(i, u))
	s.log.Info("account linked", "provider", p.provider, "user", u.Name, "remote", s.clientIP(r))
	s.tellIdentity(r, u, noticeAccountLinked, i.Provider)
	writeJSON(w, http.StatusOK, viewIdentity(i))
	return nil
}

// cancelPendingLink handles DELETE /api/v1/users/{name}/identities/link/pending/{code}:
// the link dropped, nothing stored.
func (s *Server) cancelPendingLink(w http.ResponseWriter, r *http.Request) error {
	if _, p, err := s.pendingLink(r, true); err != nil {
		return err
	} else {
		auditSubject(r, map[string]any{"provider": p.provider})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// oidcStartLink handles POST /api/v1/users/{name}/identities/link/{key}:
// a user links its own account at a provider (AP Oidc v1.1, D21-A), a
// sign-in there whose callback binds the account to the user. Only the
// user itself starts it: nobody else signs in at the provider for it.
func (s *Server) oidcStartLink(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true)
	if err != nil {
		return err
	}
	auditTarget(r, "user:"+u.Name)
	if err := noWayIn(u); err != nil {
		return err
	}
	if !a.self {
		return refuse(http.StatusForbidden, codeIdentityLinkOwnOnly)
	}
	var req oidcStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "body must have \"redirect\", the page's address")
	}
	redirect, ok := pageAddress(req.Redirect)
	if !ok {
		return fail(http.StatusBadRequest, "redirect: an http or https address without a query or fragment")
	}
	key := strings.ToLower(r.PathValue("key"))
	p, ok, err := st.Provider(r.Context(), key)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || !p.Enabled {
		return refuse(http.StatusNotFound, codeProviderUnknown, key)
	}
	auditSubject(r, map[string]any{"provider": p.Key, "user": u.Name})
	return s.oidcStartFlow(w, r, p, redirect, oidcStarted{linkUser: u.ID})
}

// oidcFinishRequest is the body of POST /api/v1/login/oidc/finish.
type oidcFinishRequest struct {
	Code  string `json:"code"`
	Label string `json:"label,omitempty"`
}

// oidcFinish handles POST /api/v1/login/oidc/finish: the callback's code
// traded for a session, from the address the callback came from, once.
func (s *Server) oidcFinish(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.loginMode(ctx); err != nil {
		return err
	}
	var req oidcFinishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Code == "" {
		return fail(http.StatusBadRequest, "body must have \"code\"")
	}
	proven, ok := s.oidc.takeProven(req.Code, s.clientIP(r), time.Now())
	if !ok {
		return refuse(http.StatusUnauthorized, codeOidcCodeUnknown)
	}
	// by its id, and live under its name: not removed since the callback
	u, ok, err := s.opts.Store.UserByID(ctx, proven.userID)
	if err == nil && ok {
		var live store.User
		live, ok, err = s.opts.Store.User(ctx, u.Name)
		ok = ok && live.ID == u.ID
	}
	if err != nil || !ok {
		return refuse(http.StatusUnauthorized, codeOidcUserGone)
	}
	auditTarget(r, "user:"+u.Name)
	return s.openSessionFrom(w, r, u, signIn{by: byProvider, label: req.Label, vouched: proven.vouched, extra: map[string]any{"provider": proven.provider}})
}
