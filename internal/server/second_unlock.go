// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A code in a running session (docs/api-v1.md, "Unlocking a session"; AP
// SecondFactor v1.12, Block 22).
//
//	POST /api/v1/me/second-factor   {code}   → the session marked
//
// A limited session is unlocked by the code of the user's factor or a
// recovery code, or, for a user without a factor, by a one-time code, whose
// next one the answer holds (D101-C, D102-A). A proof of the password given
// with a factor's code marks the session that redeems it. And setting a
// factor up takes a one-time code wherever the password alone would not be
// enough (needsSetupCode).

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// unlockRequest is the body of POST /api/v1/me/second-factor.
type unlockRequest struct {
	Code string `json:"code"`
	// Proof asks for a proof of the password too, of a user who has none
	// and signs in with one-time codes: Code is then the one-time code, and
	// FactorCode the code of the factor where the user has one.
	Proof      bool   `json:"proof,omitempty"`
	FactorCode string `json:"factor_code,omitempty"`
}

// unlockSession handles POST /api/v1/me/second-factor: the right code marks
// the calling session as having passed a second factor. A session alone: an
// API key keeps the mark it was made with.
func (s *Server) unlockSession(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	p := principalOf(r)
	if !p.named() || p.throughIntegration() || p.token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, code2FAOwnSession)
	}
	u := p.user
	auditTarget(r, "user:"+u.Name)
	var req unlockRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Code == "" {
		return fail(http.StatusBadRequest, "body must have \"code\"")
	}
	ctx := r.Context()
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	f, has, err := st.Factor(ctx, u.ID)
	if err != nil {
		return userFail(err)
	}
	answer := map[string]any{"ok": true}
	if req.Proof {
		if answer, err = s.proofByCode(w, r, u, f, has, req); err != nil {
			return err
		}
	} else if has {
		if err := s.codeOfFactor(w, r, u, f, req.Code, s.wrongCode); err != nil {
			return err
		}
		if err := st.MarkTokenFactor(context.WithoutCancel(ctx), p.token.ID); err != nil {
			return userFail(err)
		}
	} else {
		c, err := s.oneTimeCodeOf(w, r, u, req.Code)
		if err != nil {
			return err
		}
		if answer, err = s.spendForUnlock(r, u, c); err != nil {
			return err
		}
	}
	s.streamNudge.nudge()
	auditSubject(r, userSubject(u))
	s.log.Info("session unlocked", "user", u.Name, "by_code", req.Proof || !has, "remote", s.clientIP(r))
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// spendForUnlock spends the one-time code c of u, makes the next one and
// marks the request's session, and returns the answer that shows the next
// one; the user is told. The caller holds factorMu.
func (s *Server) spendForUnlock(r *http.Request, u store.User, c store.SetupCode) (map[string]any, error) {
	code, next, err := s.opts.Store.UnlockWithCode(r.Context(), u.ID, principalOf(r).token.ID, c.UUID)
	if errors.Is(err, store.ErrCodeSpent) {
		return nil, refuse(http.StatusForbidden, code2FASetupCodeWrong)
	}
	if err != nil {
		return nil, userFail(err)
	}
	answer := codeAnswer(code, next)
	answer["ok"] = true
	s.tellFactor(u.ID, factorUnlocked, toldBy{cause: causeSession, from: s.clientIP(r), actor: u.Name, viaKey: keyActs(principalOf(r))}, map[string]any{"address": s.clientIP(r)})
	return answer, nil
}

// proofByCode answers the password question of a user who has no password
// with its one-time code (D119-A): the code is spent as an unlock spends
// it, and the answer holds the next one and a proof for the change asked.
// A user with a factor gives its code too, as beside a password; a code
// that does not stand in place of a password proves nothing. The caller
// holds factorMu.
func (s *Server) proofByCode(w http.ResponseWriter, r *http.Request, u store.User, f store.Factor, has bool, req unlockRequest) (map[string]any, error) {
	c, err := s.oneTimeCodeOf(w, r, u, req.Code)
	if err != nil {
		return nil, err
	}
	if u.HasPassword || !c.ReplacesPassword {
		return nil, refuse(http.StatusForbidden, code2FASetupCodeWrong)
	}
	if has {
		if req.FactorCode == "" {
			return nil, refuse(http.StatusForbidden, code2FACodeNeeded)
		}
		if err := s.codeOfFactor(w, r, u, f, req.FactorCode, s.wrongCode); err != nil {
			return nil, err
		}
	}
	answer, err := s.spendForUnlock(r, u, c)
	if err != nil {
		return nil, err
	}
	now := s.askNow()
	if proof, end := s.logins.issue(passwordProof{user: u.ID, password: store.NoPassword, expires: now.Add(proofTTL), factor: has}, now); proof != "" {
		answer["proof"], answer["expires_at"] = proof, end
	}
	return answer, nil
}

// codeOfFactor takes a code or recovery code of u's factor f in a running
// session, judged and counted as at the sign-in. Its refusals are 403,
// never 401, which would sign the page out. The caller holds factorMu.
func (s *Server) codeOfFactor(w http.ResponseWriter, r *http.Request, u store.User, f store.Factor, typed string, wrong func(context.Context, store.User, string, int) []string) error {
	ctx := r.Context()
	ip := s.clientIP(r)
	if err := s.lockedOut(w, ctx, store.LockoutAddr(ip), store.LockoutUser(u.Name)); err != nil {
		return err
	}
	if f.SecretLost {
		return refuse(http.StatusForbidden, code2FAFactorLost)
	}
	code, recovery := typed, ""
	if store.RecoveryForm(typed) {
		code, recovery = "", typed
	}
	if recovery == "" && f.CodesClosed() {
		return refuse(http.StatusForbidden, code2FACodesClosed)
	}
	right, failures, err := s.judgeFactor(ctx, f, code, recovery)
	switch {
	case errors.Is(err, store.ErrNoFactor):
		return refuse(http.StatusNotFound, code2FANone)
	case errors.Is(err, store.ErrFactorLost):
		return refuse(http.StatusForbidden, code2FAFactorLost)
	case err != nil:
		return userFail(err)
	case !right:
		wrong(ctx, u, ip, failures)
		return refuse(http.StatusForbidden, code2FACodeWrong)
	}
	if recovery != "" {
		s.recoveryUsed(ctx, u, toldBy{cause: causeSession, from: ip, actor: u.Name, viaKey: keyActs(principalOf(r))})
	}
	s.codeEntered(r, s.askNow())
	return nil
}

// oneTimeCodeOf judges the one-time code of u, a user without a factor, in
// a running session, counted as at the sign-in, and spends nothing. The
// caller holds factorMu.
func (s *Server) oneTimeCodeOf(w http.ResponseWriter, r *http.Request, u store.User, typed string) (store.SetupCode, error) {
	ctx := r.Context()
	ip := s.clientIP(r)
	if err := s.lockedOut(w, ctx, store.LockoutAddr(ip), store.LockoutUser(u.Name)); err != nil {
		return store.SetupCode{}, err
	}
	c, right, failures, err := s.opts.Store.JudgeSetupCode(ctx, u.ID, typed, true)
	if err != nil {
		return store.SetupCode{}, userFail(err)
	}
	if !right {
		s.wrongOneTimeCode(ctx, u, ip, failures)
		return store.SetupCode{}, refuse(http.StatusForbidden, code2FASetupCodeWrong)
	}
	return c, nil
}

// provedWithFactor marks the request's session as having passed a second
// factor, once it redeemed a proof of the password that was given with the
// factor's code at: the code was entered for it.
func (s *Server) provedWithFactor(r *http.Request, at time.Time) {
	p := principalOf(r)
	if !p.named() || p.token.Kind != store.TokenSession || !p.user.HasFactor {
		return
	}
	s.codeEntered(r, at)
	if p.token.Factor {
		return
	}
	if err := s.opts.Store.MarkTokenFactor(context.WithoutCancel(r.Context()), p.token.ID); err != nil {
		s.log.Warn("api: the session not marked as having passed the second factor", "user", p.user.Name, "error", err)
		return
	}
	s.streamNudge.nudge()
}

// needsSetupCode reports whether setting a second factor up for u with the
// request's token takes u's one-time code: it does where a code has been
// made for u or u needs a factor, or the password and a token would tie a
// phone to the account. A marked session of a sign-in needs none, having
// given a factor or a code; nor does a user who signs in only through a
// provider and for whom no code was ever made (setupWithoutCode). A key,
// and a session made from one, needs it whatever its mark.
func (s *Server) needsSetupCode(ctx context.Context, p *principal, u store.User) (bool, error) {
	if p.token.Kind == store.TokenSession && p.token.ParentID == 0 && p.token.Factor {
		return false, nil
	}
	// A code of a factor entered a moment ago: so a user who has just
	// turned the factor off sets up a new one (D90-D).
	if s.freshOn(p) {
		return false, nil
	}
	_, has, err := s.opts.Store.SetupCodeOf(ctx, u.ID)
	if err != nil {
		return false, err
	}
	if !has {
		needs, err := s.userNeedsFactor(ctx, u)
		if err != nil || !needs {
			return false, err
		}
	}
	free, err := s.setupWithoutCode(ctx, u)
	return !free, err
}

// setupWithoutCode reports whether u, who signs in only through a provider,
// may set a factor up without a one-time code: no password, an account at a
// provider, and no factor or code ever made (D110-C) and no password ever
// removed, which u's session can do itself. A row of a code gone and a
// password gone say nothing of that, users.factor_begun does.
func (s *Server) setupWithoutCode(ctx context.Context, u store.User) (bool, error) {
	if u.HasPassword || u.HasFactor || u.IntegrationID != 0 {
		return false, nil
	}
	st := s.opts.Store
	if begun, err := st.FactorBegun(ctx, u.ID); err != nil || begun {
		return false, err
	}
	ids, err := st.Identities(ctx, u.ID)
	return len(ids) > 0, err
}

// startRequest is the optional body of POST
// /api/v1/users/{name}/second-factor.
type startRequest struct {
	// Code is the user's one-time code, where the setup takes it.
	Code string `json:"code"`
}

// setupCodeFor reads what a request to set a factor up needs of a one-time
// code: it returns the code's uuid for the enrolment to spend, "" where
// none is needed. It asks the password where the rest holds, so that none
// is spent on a request that lacks the code, and returns the state of the
// password that let the request through, nil where none was asked.
func (s *Server) setupCodeFor(w http.ResponseWriter, r *http.Request, u store.User, typed string) (string, *store.PasswordState, error) {
	needs, err := s.needsSetupCode(r.Context(), principalOf(r), u)
	if err != nil {
		return "", nil, userFail(err)
	}
	if needs && typed == "" {
		return "", nil, refuse(http.StatusForbidden, code2FASetupCodeNeeded)
	}
	password, err := s.asksBy(r, askGive)
	if err != nil {
		return "", nil, err
	}
	if !needs {
		return "", password, nil
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	c, err := s.oneTimeCodeOf(w, r, u, typed)
	if err != nil {
		return "", nil, err
	}
	return c.UUID, password, nil
}
