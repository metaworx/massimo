// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The second step of a password sign-in (docs/api-v1.md, "The second
// step"; AP SecondFactor v1.2, Block 3). A password sign-in by a user with
// a second factor, by OPAQUE or of version 1, gives neither a session nor
// a proof of the password but a pending step:
//
//	POST /api/v1/login/second   {pending, code | recovery}   → the session, or the proof
//
// The pending step lasts secondTTL, is held to the address of the
// password, is used once and takes secondTries codes (D22-A, D63-A). It
// is kept in memory (D64-A); the last code taken, the recovery codes and
// the count of wrong ones are the store's.
//
// Every code is judged under factorMu, one at a time, from the lockout's
// check to the count of the failure, so that requests at once neither
// pass one pending step twice nor guess past a limit before it is
// counted.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/totp"
)

const (
	// secondTTL is how long a pending step waits for its code.
	secondTTL = 5 * time.Minute
	// secondTries is how many codes a pending step takes: the third wrong
	// one spends it.
	secondTries = 3
)

// The events of a notification second_factor, its value event (D72-A).
const (
	factorWrongCode    = "wrong_code"    // a wrong code after the right password
	factorRecoveryUsed = "recovery_used" // a recovery code taken
	factorCodesClosed  = "codes_closed"  // recovery codes alone from now (D75-C)
)

// pendingSecond is a password sign-in waiting for its second factor.
type pendingSecond struct {
	// login is the password's attempt: its name, address, lockout keys
	// and purpose. locked are the keys the password's own count locked
	// out, which do not hold up this step, and which its success lifts.
	login pendingLogin
	// user is the user whose password matched, and version its row then:
	// one changed since, a password set anew say, ends the step.
	user, version int64
	// label names the session to be made.
	label string
	// upgrade has the session come with a proof to upgrade a user of
	// version 1 with (D66-A).
	upgrade bool
	// tries counts the wrong codes. It and login.locked change under
	// Server.factorMu alone.
	tries   int
	expires time.Time
}

// askSecond answers a password sign-in by the user u, who has a second
// factor, with a pending step: no session, no proof, and no failure
// cleared (D62-A). A sign-in by OPAQUE has counted its start; one of
// version 1 counts here, once, as a start does. A factor whose secret
// does not open is refused: it is reset only (D83-A).
func (s *Server) askSecond(w http.ResponseWriter, r *http.Request, u store.User, in signIn) error {
	ctx := r.Context()
	st := s.opts.Store
	f, ok, err := st.Factor(ctx, u.ID)
	switch {
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	case !ok: // reset since the user was read
		return refuse(http.StatusUnauthorized, codeSecondNotStarted)
	case f.SecretLost:
		s.log.Warn("api: a second factor does not open with this opaque.key; reset it", "user", u.Name)
		return refuse(http.StatusForbidden, codeSecondFactorLost)
	}
	left, err := st.RecoveryLeft(ctx, u.ID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	p := &pendingSecond{login: *in.attempt, user: u.ID, version: u.Version, label: in.label, upgrade: in.upgrade}
	if !in.counted {
		p.login.locked = s.countFailure(ctx, p.login.userKey, p.login.addrKey, p.login.ip)
	}
	now := s.askNow()
	p.expires = now.Add(secondTTL)
	id, ok := s.logins.addSecond(p, now)
	if !ok {
		return passwordBusy(store.ErrBusy)
	}
	writeJSON(w, http.StatusOK, map[string]any{"second": f.Kind, "pending": id, "expires_at": p.expires, "recovery_left": left})
	return nil
}

// countFailure counts a failed sign-in against a name and an address, and
// returns the keys it locked out.
func (s *Server) countFailure(ctx context.Context, userKey, addrKey, ip string) (locked []string) {
	if s.limiter.fail(ctx, userKey) {
		locked = append(locked, userKey)
	}
	if s.limiter.fail(ctx, addrKey) {
		locked = append(locked, addrKey)
		s.logLockout(ip, "logins")
	}
	return locked
}

// loginSecondRequest is the body of POST /api/v1/login/second: the
// pending step, and its code or one of the recovery codes.
type loginSecondRequest struct {
	Pending  string `json:"pending"`
	Code     string `json:"code,omitempty"`
	Recovery string `json:"recovery,omitempty"`
}

// loginSecond handles POST /api/v1/login/second: the right code of a
// pending step, or a recovery code, gives what the password asked for, a
// session marked as having passed the factor, or a proof of the password.
func (s *Server) loginSecond(w http.ResponseWriter, r *http.Request) error {
	if err := s.loginMode(r.Context()); err != nil {
		return err
	}
	var req loginSecondRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Pending == "" || (req.Code == "") == (req.Recovery == "") {
		return fail(http.StatusBadRequest, "body must have \"pending\" and \"code\" or \"recovery\"")
	}
	p, u, err := s.passSecond(w, r, req)
	if err != nil {
		return err
	}
	in := signIn{by: bySecondFactor, label: p.label, attempt: &p.login, upgrade: p.upgrade}
	if p.login.purpose == purposeProof {
		return s.givePasswordProof(w, r, u, in)
	}
	return s.openSessionFrom(w, r, u, in)
}

// passSecond judges the code of a pending step and, where it is right,
// spends the step and returns it with its user. Anything that changed
// since the password ends the step: the user, its password, the password
// sign-in, its factor.
func (s *Server) passSecond(w http.ResponseWriter, r *http.Request, req loginSecondRequest) (*pendingSecond, store.User, error) {
	ctx := r.Context()
	st := s.opts.Store
	var none store.User
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	ip := s.clientIP(r)
	p, ok := s.logins.second(req.Pending, s.askNow())
	if !ok || p.login.addrKey != store.LockoutAddr(ip) {
		return nil, none, refuse(http.StatusUnauthorized, codeSecondNotStarted)
	}
	auditTarget(r, "user:"+p.login.name)
	// The lockout holds the codes as it holds the passwords, but not by
	// what this step's own password counted.
	held := func(key string) string {
		if slices.Contains(p.login.locked, key) {
			return ""
		}
		return key
	}
	if err := s.lockedOut(w, ctx, held(p.login.addrKey), held(p.login.userKey)); err != nil {
		return nil, none, err
	}
	end := func(err error) (*pendingSecond, store.User, error) {
		s.logins.endSecond(req.Pending)
		return nil, none, err
	}
	gone := refuse(http.StatusUnauthorized, codeSecondNotStarted)
	if !st.PasswordLogin(ctx) {
		return end(refuse(http.StatusForbidden, codeLoginPasswordOff))
	}
	u, ok, err := st.User(ctx, p.login.name)
	if err != nil {
		return nil, none, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || u.ID != p.user || u.Version != p.version {
		return end(gone)
	}
	f, ok, err := st.Factor(ctx, u.ID)
	switch {
	case err != nil:
		return nil, none, fail(http.StatusInternalServerError, "%v", err)
	case !ok:
		return end(gone)
	case f.SecretLost:
		return end(refuse(http.StatusForbidden, codeSecondFactorLost))
	case req.Code != "" && f.CodesClosed():
		// Not judged, so neither counted nor a try: a recovery code is
		// still taken.
		return nil, none, refuse(http.StatusForbidden, codeSecondCodesClosed)
	}
	right, failures, err := s.judgeFactor(ctx, f, req.Code, req.Recovery)
	switch {
	case errors.Is(err, store.ErrNoFactor): // reset meanwhile
		return end(gone)
	case errors.Is(err, store.ErrFactorLost):
		return end(refuse(http.StatusForbidden, codeSecondFactorLost))
	case err != nil:
		return nil, none, fail(http.StatusInternalServerError, "%v", err)
	}
	if !right {
		auditAction(r, "login.failed")
		// A lockout these codes set holds this step too.
		locked := s.wrongCode(ctx, u, ip, failures)
		p.login.locked = slices.DeleteFunc(p.login.locked, func(k string) bool { return slices.Contains(locked, k) })
		p.tries++
		if p.tries >= secondTries {
			s.logins.endSecond(req.Pending)
		}
		return nil, none, refuse(http.StatusUnauthorized, codeSecondWrong, secondTries-p.tries)
	}
	s.logins.endSecond(req.Pending)
	if req.Recovery != "" {
		s.recoveryUsed(ctx, u, ip)
	}
	return p, u, nil
}

// judgeFactor judges a code, or else a recovery code, against the factor
// f as it was read for it, and takes it where it is right: a code's time
// step, or the recovery code, is used. A wrong one is counted against the
// factor, failures being the count with it. Its errors are the store's:
// ErrNoFactor for a factor reset since, ErrFactorLost for a recovery code
// whose key does not open. The caller holds factorMu and has refused a
// code for a factor closed to codes.
func (s *Server) judgeFactor(ctx context.Context, f store.Factor, code, recovery string) (right bool, failures int, err error) {
	st := s.opts.Store
	if recovery != "" {
		return st.UseRecovery(ctx, f.UUID, recovery)
	}
	if step, ok := totp.Check(f.Secret, code, s.askNow(), f.LastStep); ok {
		if used, err := st.UseStep(ctx, f.UUID, step); used || err != nil {
			return used, 0, err
		}
	}
	failures, err = st.FactorFailed(ctx, f.UUID)
	return false, failures, err
}

// wrongCode is what follows a wrong code after a right password: it
// counts toward the lockout as a failed sign-in, is a failed sign-in in
// the log with its step, and the user is told, since whoever gave it
// knows the password (D25-A, D72-A). failures is the factor's count with
// it. It returns the keys it locked out.
func (s *Server) wrongCode(ctx context.Context, u store.User, ip string, failures int) []string {
	locked := s.countFailure(ctx, store.LockoutUser(u.Name), store.LockoutAddr(ip), ip)
	s.logWrongCode(u.Name, ip)
	s.tellFactor(u.ID, factorWrongCode, map[string]any{"address": ip})
	if failures == store.FactorMaxFailures {
		s.log.Warn("api: too many wrong codes in a row; the second factor takes recovery codes alone", "user", u.Name, "failures", failures)
		s.tellFactor(u.ID, factorCodesClosed, nil)
	}
	return locked
}

// recoveryUsed logs and tells a recovery code taken.
func (s *Server) recoveryUsed(ctx context.Context, u store.User, ip string) {
	values := map[string]any{"address": ip}
	if left, err := s.opts.Store.RecoveryLeft(ctx, u.ID); err != nil {
		s.log.Warn("api: recovery codes not counted", "user", u.Name, "error", err)
	} else {
		values["left"] = left
	}
	s.log.Info("recovery code used", "user", u.Name, "remote", ip)
	s.tellFactor(u.ID, factorRecoveryUsed, values)
}

// tellFactor tells the user of userID, and nobody else, what happened to
// its second factor.
func (s *Server) tellFactor(userID int64, event string, values map[string]any) {
	if values == nil {
		values = map[string]any{}
	}
	values["event"] = event
	s.pushNotify(notify.Event{Kind: notify.KindSecondFactor, User: userID, Values: values})
}

// currentCode is the second factor's part of one's own password change by
// current_password, after the password matched: a user with a factor
// gives a code beside it (D66-A), judged and counted as at the sign-in;
// a right password without one counts once, as at the sign-in. Its
// refusals are 403, never 401, which would sign the page out.
func (s *Server) currentCode(w http.ResponseWriter, r *http.Request, u store.User, code string) error {
	ctx := r.Context()
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	f, ok, err := s.opts.Store.Factor(ctx, u.ID)
	switch {
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	case !ok:
		return nil
	case f.SecretLost:
		return refuse(http.StatusForbidden, codeSecondFactorLost)
	}
	ip := s.clientIP(r)
	addrKey, userKey := store.LockoutAddr(ip), store.LockoutUser(u.Name)
	// Asked again here: wrong codes counted since the password's check.
	if err := s.lockedOut(w, ctx, addrKey, userKey); err != nil {
		return err
	}
	switch {
	case code == "":
		s.countFailure(ctx, userKey, addrKey, ip)
		return refuse(http.StatusForbidden, codeSecondCodeNeeded)
	case f.CodesClosed():
		return refuse(http.StatusForbidden, codeSecondCodesClosed)
	}
	right, failures, err := s.judgeFactor(ctx, f, code, "")
	switch {
	case errors.Is(err, store.ErrNoFactor): // reset meanwhile: nothing is proven
		return refuse(http.StatusForbidden, codeSecondCodeWrong)
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	case !right:
		s.wrongCode(ctx, u, ip, failures)
		return refuse(http.StatusForbidden, codeSecondCodeWrong)
	}
	return nil
}
