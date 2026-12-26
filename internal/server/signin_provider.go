// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The provider choice at the first sign-in (docs/api-v1.md, "A provider at
// the password step"; AP Apartments v1.6, Block 18, D37-C): the step that
// asks a new password after a one-time code lists the providers, and links
// an account at one of them in the password's place.
//
//	POST /api/v1/login/second   {pending, provider, redirect}  → {url}
//	GET  /api/v1/login/oidc/callback                           → 303, #invite-back=<confirm> or #invite-back-error=<reason>
//	POST /api/v1/login/second   {pending, resume}              → the step again
//	POST /api/v1/login/second   {pending, confirm}             → {account, step}
//	POST /api/v1/login/second   {pending, confirm, link}       → the end, as a password's
//
// The callback of such a flow looks no user up, binds no e-mail, makes no
// session and counts nothing against the address: it holds the account
// under the step, in memory. The account is stored only at the step's end,
// in one transaction with the code spent and the session made
// (store.FinishCodeSignIn). The pending id and the confirm code are secrets
// for minutes: they go into no log line, audit row or error text. The way
// back carries the confirm code alone (D72-A): the tab that started keeps
// the step's id, so that a leaked address of the provider's is worth
// nothing to who follows it.

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// providerStepTTL is what a pending step lasts from its first start at
	// a provider on: the flow's ten minutes, and one more for the way back.
	providerStepTTL = oidcStartTTL + time.Minute
	// providerStarts is how many sign-ins at a provider one step starts,
	// which ends a retry loop.
	providerStarts = 5
	// providerErrorLog is how much of the error a callback names is logged:
	// anyone who started a flow writes it.
	providerErrorLog = 200
)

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

// stepAccount is the provider's account a callback holds under a pending
// step, until the step ends with it.
type stepAccount struct {
	// code is the one-time handle the page shows and links the account by.
	code       string
	providerID int64
	provider   string // the provider's key
	subject    string
	details    store.IdentityDetails
}

// stepStart is a sign-in at a provider that a pending step asked for, begun
// once factorMu is free, since it may ask the provider.
type stepStart struct {
	p        *pendingSecond
	provider store.AuthProvider
	redirect string
	what     oidcStarted
}

// startAtStep judges {pending, provider, redirect} of the step p, counts the
// start and keeps the step for as long as the provider may take. The account
// a callback held before is dropped, and that flow's callback counts no
// more. The caller holds factorMu.
func (s *Server) startAtStep(r *http.Request, p *pendingSecond, req loginSecondRequest) (secondPassed, error) {
	ctx := r.Context()
	var none secondPassed
	redirect, ok := pageAddress(req.Redirect)
	if !ok {
		return none, fail(http.StatusBadRequest, "redirect: an http or https address without a query or fragment")
	}
	key := strings.ToLower(req.Provider)
	prov, ok, err := s.opts.Store.Provider(ctx, key)
	if err != nil {
		return none, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || !prov.Enabled {
		return none, refuse(http.StatusNotFound, codeProviderUnknown, key)
	}
	if p.starts >= providerStarts {
		return none, refuse(http.StatusConflict, code2FAProviderStarts)
	}
	if p.flows == 0 {
		s.logins.extendSecond(p, s.askNow().Add(providerStepTTL))
	}
	p.starts++
	p.flows++
	p.account = nil
	auditAction(r, "login.start")
	return secondPassed{start: &stepStart{p: p, provider: prov, redirect: redirect, what: oidcStarted{step: req.Pending, flow: p.flows}}}, nil
}

// beginAtStep sends the browser's way to the provider of the start st. A
// sign-in that could not begin, the provider not reached say, is not one of
// the step's starts.
func (s *Server) beginAtStep(w http.ResponseWriter, r *http.Request, st *stepStart) error {
	err := s.oidcStartFlow(w, r, st.provider, st.redirect, st.what)
	if err != nil {
		s.factorMu.Lock()
		defer s.factorMu.Unlock()
		st.p.starts--
	}
	return err
}

// stepAgain is the password step as the page reads it again after the way to
// a provider, which left it neither the name nor the step. It extends
// nothing.
func (s *Server) stepAgain(r *http.Request, id string, p *pendingSecond, u store.User) map[string]any {
	out := s.passwordStep(r, id, p, u)
	out["user"] = u.Name
	return out
}

// accountAgain is the answer of {pending, confirm}: the account held, with
// the identities of the user at its provider that a link would replace, and
// the step again.
func (s *Server) accountAgain(r *http.Request, id string, p *pendingSecond, u store.User, a *stepAccount, prov store.AuthProvider) (map[string]any, error) {
	list, err := s.opts.Store.Identities(r.Context(), u.ID)
	if err != nil {
		return nil, providerFail(err)
	}
	return map[string]any{
		"account": map[string]any{"provider": prov.Key, "provider_name": cmpOr(prov.Name, prov.Key), "email": a.details.Email,
			"name": a.details.Name, "username": a.details.Username, "subject": a.subject,
			"replaces": replacedBy(list, a.providerID, a.subject)},
		"step": s.stepAgain(r, id, p, u),
	}, nil
}

// heldStepAccount is the account held under the step p, where confirm is its
// code and its provider is still there and switched on. The caller holds
// factorMu.
func (s *Server) heldStepAccount(r *http.Request, p *pendingSecond, confirm string) (*stepAccount, store.AuthProvider, error) {
	a := p.account
	if a == nil || subtle.ConstantTimeCompare([]byte(a.code), []byte(confirm)) != 1 {
		return nil, store.AuthProvider{}, refuse(http.StatusNotFound, codeIdentityLinkUnknown)
	}
	prov, ok, err := s.opts.Store.Provider(r.Context(), a.provider)
	if err != nil {
		return nil, store.AuthProvider{}, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || !prov.Enabled || prov.ID != a.providerID {
		p.account = nil
		return nil, store.AuthProvider{}, refuse(http.StatusNotFound, codeProviderUnknown, a.provider)
	}
	return a, prov, nil
}

// oidcStepCallback is the callback of a sign-in that a pending step started:
// the account is held under the step and the page sent back with the
// account's confirm code, or the reason there is none, and never with the
// step's id. It is no sign-in: no user is looked up by it and nothing counts
// against the address.
func (s *Server) oidcStepCallback(w http.ResponseWriter, r *http.Request, started *oidcStarted) error {
	ctx := r.Context()
	q := r.URL.Query()
	ip := s.clientIP(r)
	back := func(fragment string) error {
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, started.redirect+fragment, http.StatusSeeOther)
		return nil
	}
	refused := func(reason string, err error) error {
		s.log.Warn("api: OpenID Connect link at the sign-in refused", "provider", started.provider, "remote", ip, "reason", reason, "error", err)
		return back("#invite-back-error=" + reason)
	}
	if e := q.Get("error"); e != "" {
		return refused(oidcDenied, fmt.Errorf("the provider answered %s", cutBytes(e, providerErrorLog)))
	}
	prov, ok, err := s.opts.Store.Provider(ctx, started.provider)
	if err != nil || !ok || !prov.Enabled {
		return refused(oidcFailed, fmt.Errorf("the provider %s is gone or disabled: %v", started.provider, err))
	}
	claims, err := s.exchange(ctx, prov, started, q.Get("code"))
	if err != nil {
		return refused(oidcFailed, err)
	}
	if !prov.AdmitsGroups(claims.groupsOf(prov.GroupsClaim)) {
		return refused(oidcGroup, nil)
	}
	code, reason, err := s.holdStepAccount(r, started, prov, claims)
	if reason != "" {
		return refused(reason, err)
	}
	return back("#invite-back=" + code)
}

// holdStepAccount keeps the account of the claims under the step that
// started the flow, where the step still waits for a password, is asked from
// the same address and started no other flow since; and returns its confirm
// code, or else the reason for the page.
func (s *Server) holdStepAccount(r *http.Request, started *oidcStarted, prov store.AuthProvider, c oidcClaims) (code, reason string, err error) {
	ctx := r.Context()
	st := s.opts.Store
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	p, ok := s.logins.second(started.step, s.askNow())
	switch {
	case !ok:
		return "", oidcFailed, errors.New("the step is gone")
	case p.login.addrKey != store.LockoutAddr(s.clientIP(r)):
		return "", oidcFailed, errors.New("the step is asked from another address")
	case p.asks != asksPassword:
		return "", oidcFailed, errors.New("the step asks no password any more")
	case p.flows != started.flow:
		return "", oidcFailed, errors.New("a newer sign-in was started for the step")
	}
	u, ok, err := st.User(ctx, p.login.name)
	if err != nil {
		return "", oidcFailed, err
	}
	if !ok || u.ID != p.user || u.Version != p.version {
		return "", oidcFailed, errors.New("the user changed meanwhile")
	}
	other, _, taken, err := st.UserBySubject(ctx, prov.ID, c.Subject)
	if err != nil {
		return "", oidcFailed, err
	}
	if taken && other.ID != u.ID {
		return "", oidcTaken, nil
	}
	code = randomID()
	p.account = &stepAccount{code: code, providerID: prov.ID, provider: prov.Key, subject: c.Subject, details: store.CleanDetails(c.details(prov))}
	return code, "", nil
}
