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
// A password sign-in by a user without a factor whose role requires one
// gives a pending step too, one that sets the factor up (AP SecondFactor
// v1.5, Block 8): a new secret, whose first code, sent the same way with
// end_others if wanted, stores the factor and gives the session with its
// recovery codes. The password asked again on a running session does not
// set one up (D92-A).
//
// The pending step lasts secondTTL, is held to the address of the
// password, is used once and takes secondTries codes (D22-A, D63-A). It
// is kept in memory (D64-A); the last code taken, the recovery codes and
// the count of wrong ones are the store's.
//
// A user's factor is turned on and off, and reset, under the user's name
// (AP SecondFactor v1.2, Block 4):
//
//	GET    /api/v1/users/{name}/second-factor            what the user has
//	POST   /api/v1/users/{name}/second-factor            oneself: a new secret to set an app up with
//	PUT    /api/v1/users/{name}/second-factor            oneself: its first code stores the factor
//	DELETE /api/v1/users/{name}/second-factor            oneself with a code; another's: a reset
//	POST   /api/v1/users/{name}/second-factor/recovery   oneself with a code: new recovery codes
//
// A secret not confirmed yet is kept in memory for enrolTTL, one per user,
// and is confirmed by the token that asked for it, which is the one that
// gave the password.
//
// Every code is judged under factorMu, one at a time, from the lockout's
// check to the count of the failure, so that requests at once neither
// pass one pending step twice nor guess past a limit before it is
// counted.

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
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
	// enrolTTL is how long a new secret waits for its first code.
	enrolTTL = 10 * time.Minute
)

// The events of a notification second_factor, its value event (D72-A).
const (
	factorWrongCode    = "wrong_code"    // a wrong code after the right password
	factorRecoveryUsed = "recovery_used" // a recovery code taken
	factorCodesClosed  = "codes_closed"  // recovery codes alone from now (D75-C)
	factorOn           = "on"            // a factor turned on
	factorOff          = "off"           // turned off by its user
	factorReset        = "reset"         // reset by someone else, with the value by
	factorRenewed      = "renewed"       // new recovery codes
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
	// setup is the new secret of a step that sets a factor up, nil for a
	// step that asks for the code of one.
	setup []byte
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
	p := &pendingSecond{}
	id, err := s.holdSecond(ctx, p, u, in)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"second": f.Kind, "pending": id, "expires_at": p.expires, "recovery_left": left})
	return nil
}

// askSetup answers a password sign-in by the user u, whose role requires a
// second factor it has not got, with the pending step that sets one up
// (D26-B): no session until the first code of the new secret.
func (s *Server) askSetup(w http.ResponseWriter, r *http.Request, u store.User, in signIn) error {
	secret, shown, err := s.newSecret(u)
	if err != nil {
		return err
	}
	p := &pendingSecond{setup: secret}
	id, err := s.holdSecond(r.Context(), p, u, in)
	if err != nil {
		return err
	}
	shown["second"], shown["pending"], shown["expires_at"] = "enrol", id, p.expires
	writeJSON(w, http.StatusOK, shown)
	return nil
}

// holdSecond keeps p as the pending step of the sign-in in of u, and
// returns its identifier. No failure is cleared, and a password of version
// 1, which no start has counted, counts here (D62-A).
func (s *Server) holdSecond(ctx context.Context, p *pendingSecond, u store.User, in signIn) (string, error) {
	p.login, p.user, p.version, p.label, p.upgrade = *in.attempt, u.ID, u.Version, in.label, in.upgrade
	if !in.counted {
		p.login.locked = s.countFailure(ctx, p.login.userKey, p.login.addrKey, p.login.ip)
	}
	now := s.askNow()
	p.expires = now.Add(secondTTL)
	id, ok := s.logins.addSecond(p, now)
	if !ok {
		return "", passwordBusy(store.ErrBusy)
	}
	return id, nil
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
// pending step, and its code or one of the recovery codes. EndOthers goes
// with the first code of a step that sets a factor up: the user's other
// sessions and API keys end (D23-A).
type loginSecondRequest struct {
	Pending   string `json:"pending"`
	Code      string `json:"code,omitempty"`
	Recovery  string `json:"recovery,omitempty"`
	EndOthers bool   `json:"end_others,omitempty"`
}

// loginSecond handles POST /api/v1/login/second: the right code of a
// pending step, or a recovery code, gives what the password asked for, a
// session marked as having passed the factor, or a proof of the password.
// The right first code of a step that sets a factor up stores it, and the
// session comes with its recovery codes.
func (s *Server) loginSecond(w http.ResponseWriter, r *http.Request) error {
	if err := s.loginMode(r.Context()); err != nil {
		return err
	}
	var req loginSecondRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Pending == "" || (req.Code == "") == (req.Recovery == "") {
		return fail(http.StatusBadRequest, "body must have \"pending\" and \"code\" or \"recovery\"")
	}
	p, u, codes, err := s.passSecond(w, r, req)
	if err != nil {
		return err
	}
	in := signIn{by: bySecondFactor, label: p.label, attempt: &p.login, upgrade: p.upgrade}
	if p.setup != nil {
		in.extra = map[string]any{"recovery_codes": codes}
		in.then = func(ctx context.Context, session store.Token) map[string]any {
			return s.factorStored(ctx, u, session.ID, req.EndOthers)
		}
	}
	if p.login.purpose == purposeProof {
		return s.givePasswordProof(w, r, u, in)
	}
	err = s.openSessionFrom(w, r, u, in)
	if err == nil || p.setup == nil {
		return err
	}
	// The factor is stored and nobody gets its recovery codes: the answer
	// says so, and how to get new ones.
	s.log.Error("api: no session after a second factor was set up", "user", u.Name, "error", err)
	s.factorStored(context.WithoutCancel(r.Context()), u, 0, false)
	return refuse(http.StatusInternalServerError, codeSecondOnNoSession)
}

// passSecond judges the code of a pending step and, where it is right,
// spends the step and returns it with its user, and for a step that sets
// a factor up the new factor's recovery codes. Anything that changed since
// the password ends the step: the user, its password, the password
// sign-in, its factor.
func (s *Server) passSecond(w http.ResponseWriter, r *http.Request, req loginSecondRequest) (*pendingSecond, store.User, []string, error) {
	ctx := r.Context()
	st := s.opts.Store
	var none store.User
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	ip := s.clientIP(r)
	p, ok := s.logins.second(req.Pending, s.askNow())
	if !ok || p.login.addrKey != store.LockoutAddr(ip) {
		return nil, none, nil, refuse(http.StatusUnauthorized, codeSecondNotStarted)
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
		return nil, none, nil, err
	}
	end := func(err error) (*pendingSecond, store.User, []string, error) {
		s.logins.endSecond(req.Pending)
		return nil, none, nil, err
	}
	gone := refuse(http.StatusUnauthorized, codeSecondNotStarted)
	if !st.PasswordLogin(ctx) {
		return end(refuse(http.StatusForbidden, codeLoginPasswordOff))
	}
	u, ok, err := st.User(ctx, p.login.name)
	if err != nil {
		return nil, none, nil, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || u.ID != p.user || u.Version != p.version {
		return end(gone)
	}
	if p.setup != nil {
		codes, err := s.setUpFactor(r, p, u, req)
		switch {
		case errors.Is(err, store.ErrHasFactor): // set up meanwhile
			return end(gone)
		case err != nil:
			return nil, none, nil, err
		}
		s.logins.endSecond(req.Pending)
		return p, u, codes, nil
	}
	f, ok, err := st.Factor(ctx, u.ID)
	switch {
	case err != nil:
		return nil, none, nil, fail(http.StatusInternalServerError, "%v", err)
	case !ok:
		return end(gone)
	case f.SecretLost:
		return end(refuse(http.StatusForbidden, codeSecondFactorLost))
	case req.Code != "" && f.CodesClosed():
		// Not judged, so neither counted nor a try: a recovery code is
		// still taken.
		return nil, none, nil, refuse(http.StatusForbidden, codeSecondCodesClosed)
	}
	right, failures, err := s.judgeFactor(ctx, f, req.Code, req.Recovery)
	switch {
	case errors.Is(err, store.ErrNoFactor): // reset meanwhile
		return end(gone)
	case errors.Is(err, store.ErrFactorLost):
		return end(refuse(http.StatusForbidden, codeSecondFactorLost))
	case err != nil:
		return nil, none, nil, fail(http.StatusInternalServerError, "%v", err)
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
		return nil, none, nil, refuse(http.StatusUnauthorized, codeSecondWrong, secondTries-p.tries)
	}
	s.logins.endSecond(req.Pending)
	if req.Recovery != "" {
		s.recoveryUsed(ctx, u, ip)
	}
	return p, u, nil, nil
}

// setUpFactor takes the first code of a pending step that sets a factor up,
// stores the factor and returns its recovery codes. A wrong code counts
// nowhere and spends nothing, being a code of a secret the caller was just
// given, as in My profile; store.ErrHasFactor is a factor set up since the
// password. The caller holds factorMu.
func (s *Server) setUpFactor(r *http.Request, p *pendingSecond, u store.User, req loginSecondRequest) ([]string, error) {
	if req.Code == "" {
		return nil, fail(http.StatusBadRequest, "this step sets a second factor up: give \"code\", the app's first")
	}
	now := s.askNow()
	step, ok := totp.Check(p.setup, req.Code, now, 0)
	if !ok {
		return nil, refuse(http.StatusForbidden, codeSecondCodeWrong)
	}
	// Nothing is stored for a user who gets no session, and so would never
	// see the recovery codes.
	if err := mayOpen(u, now); err != nil {
		return nil, err
	}
	codes, err := s.opts.Store.SetFactor(r.Context(), u.ID, p.setup, step)
	if errors.Is(err, store.ErrHasFactor) {
		return nil, err
	}
	if err != nil {
		return nil, userFail(err)
	}
	delete(s.enrolments, u.ID)
	s.logins.dropProofs(u.ID) // given without a code (D86-A)
	ip := s.clientIP(r)
	// A row and a line of their own say that the factor was turned on, by
	// its user; the request's row stays the sign-in's.
	s.auditBeside(r, "second_factor.on", u)
	s.log.Info("second factor turned on", "user", u.Name, "at", "sign-in", "others_ended", req.EndOthers, "remote", ip)
	s.tellFactor(u.ID, factorOn, nil)
	return codes, nil
}

// factorStored is what follows a factor stored, for the user u whose
// session keep set it up: every other session forgets that a password was
// entered on it, since none came with a code (D87-A), and with endOthers
// the user's other sessions and API keys end (D23-A). It returns what the
// answer says of that.
func (s *Server) factorStored(ctx context.Context, u store.User, keep int64, endOthers bool) map[string]any {
	st := s.opts.Store
	if tokens, err := st.Tokens(ctx, u.ID); err != nil {
		s.log.Warn("api: the other sessions not read", "user", u.Name, "error", err)
	} else {
		for _, t := range tokens {
			if t.ID != keep {
				s.marks.forget(t.ID)
			}
		}
	}
	answer := map[string]any{}
	if endOthers {
		ended, err := st.RevokeOtherTokens(ctx, u.ID, keep)
		if err != nil {
			s.log.Error("api: the other sessions and keys not ended", "user", u.Name, "error", err)
			answer["end_failed"] = true
		} else {
			answer["ended"] = append([]int64{}, ended...)
		}
	}
	return answer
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
	s.tellFactor(u.ID, factorWrongCode, map[string]any{"address": ip})
	return s.countWrongCode(ctx, u, ip, failures)
}

// countWrongCode counts a wrong code, whoever gave it: toward the lockout,
// in the log, and, where it is the one that closes the factor to codes,
// with the user told. It returns the keys it locked out.
func (s *Server) countWrongCode(ctx context.Context, u store.User, ip string, failures int) []string {
	locked := s.countFailure(ctx, store.LockoutUser(u.Name), store.LockoutAddr(ip), ip)
	s.logWrongCode(u.Name, ip)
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

// partingPush reads what the sessions of the user of userID subscribed to
// push, before something ends them, and returns what then tells those of
// the event, once it has happened: the end of a session takes its
// subscriptions with it, so that tellFactor reaches only what API keys
// subscribed (D88-A). values, which may be nil, are the notification's
// beside the event.
func (s *Server) partingPush(ctx context.Context, userID int64, event string, values map[string]any) (send func()) {
	told := map[string]any{}
	maps.Copy(told, values)
	told["event"] = event
	n := notify.Notification{Kind: notify.KindSecondFactor, Values: told, Time: time.Now(), URL: "/"}
	subs := s.partingSubscriptions(ctx, userID, n)
	if len(subs) == 0 {
		return func() {}
	}
	return func() {
		s.deliverAside(func(ctx context.Context) { s.webPush.SendTo(ctx, userID, n, subs) })
	}
}

// partingSubscriptions are the push subscriptions of the user's sessions
// that may be sent n now: none for a user who is told nothing of its
// second factor, by its preference or its role.
func (s *Server) partingSubscriptions(ctx context.Context, userID int64, n notify.Notification) []store.PushSubscription {
	if s.webPush == nil || !s.notifiable(ctx, userID, n.Kind) {
		return nil
	}
	prefs, err := s.notifyPrefs(ctx, userID)
	if err != nil {
		s.log.Warn("push: the notify preference not read; the sessions are not told", "user", userID, "error", err)
		return nil
	}
	if !prefs[n.Kind].On {
		return nil
	}
	var subs []store.PushSubscription
	for _, sub := range s.webPush.Subscribers(ctx, userID, n) {
		if tok, ok, err := s.opts.Store.TokenAlive(ctx, sub.TokenID); err == nil && ok && tok.Kind == store.TokenSession {
			subs = append(subs, sub)
		}
	}
	return subs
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

// unlessFactor runs give while the user userID has no second factor, and
// reports instead that it has one. It holds factorMu, as the enrolment
// does, so that nothing a password alone gives, a session or a proof of
// it, is made by a sign-in that read the user before its enrolment and
// ends after it.
func (s *Server) unlessFactor(ctx context.Context, userID int64, give func()) (has bool, err error) {
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	if _, has, err = s.opts.Store.Factor(ctx, userID); err != nil || has {
		return has, err
	}
	give()
	return false, nil
}

// mayGiveKey refuses a key, or a new secret for one, to a token that did
// not pass a second factor, where its user has one or its role requires
// one (D77-A). The rule is the caller's, whoever the key is for (D70-A):
// who manages users is held to its own factor, and may reset the other's
// anyway. A server without users asks nothing.
func (s *Server) mayGiveKey(ctx context.Context, p *principal) error {
	if !p.named() || p.token.Factor {
		return nil
	}
	if !p.user.HasFactor {
		role, ok, err := s.opts.Store.Role(ctx, p.user.Role)
		if err != nil {
			return userFail(err)
		}
		if !ok || !role.SecondFactor {
			return nil
		}
	}
	return refuse(http.StatusForbidden, codeSecondNeededForKey)
}

// byOwnFactor runs give, which writes a key's secret for p, once
// mayGiveKey let p pass. For a token without the mark it looks again as it
// writes (unlessFactor): a request let in before its user turned the
// factor on gets no key after it, one the enrolment's end_others would
// not have seen.
func (s *Server) byOwnFactor(ctx context.Context, p *principal, give func()) error {
	if !p.named() || p.token.Factor {
		give()
		return nil
	}
	has, err := s.unlessFactor(ctx, p.user.ID, give)
	if err != nil {
		return userFail(err)
	}
	if has {
		return refuse(http.StatusForbidden, codeSecondNeededForKey)
	}
	return nil
}

// pendingEnrolment is a new secret waiting for its first code.
type pendingEnrolment struct {
	// token is the session or key that asked for the secret, and gave the
	// password for it: its code alone is taken.
	token   int64
	secret  []byte
	expires time.Time
}

// secondFactorView is the answer of GET /api/v1/users/{name}/second-factor;
// without a factor, enabled false alone.
type secondFactorView struct {
	Enabled      bool       `json:"enabled"`
	Kind         string     `json:"kind,omitempty"`
	Since        *time.Time `json:"since,omitempty"`
	RecoveryLeft *int       `json:"recovery_left,omitempty"`
	// SecretLost says that the factor can only be reset (D83-A).
	SecretLost bool `json:"secret_lost,omitempty"`
	// CodesClosed says that it takes recovery codes alone (D75-C).
	CodesClosed bool `json:"codes_closed,omitempty"`
}

// getSecondFactor handles GET /api/v1/users/{name}/second-factor, for the
// user itself and whoever sees the user.
func (s *Server) getSecondFactor(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, _, err := s.targetUser(r, st, true, needView)
	if err != nil {
		return err
	}
	f, ok, err := st.Factor(r.Context(), u.ID)
	if err != nil {
		return userFail(err)
	}
	if !ok {
		writeJSON(w, http.StatusOK, secondFactorView{})
		return nil
	}
	left, err := st.RecoveryLeft(r.Context(), u.ID)
	if err != nil {
		return userFail(err)
	}
	writeJSON(w, http.StatusOK, secondFactorView{Enabled: true, Kind: f.Kind, Since: optTime(f.CreatedAt), RecoveryLeft: &left,
		SecretLost: f.SecretLost, CodesClosed: f.CodesClosed()})
	return nil
}

// ownSecondFactor is the user of the path where it is the caller's own,
// for what a user alone does with its factor: nobody sets one up for
// another, who would then hold its secret, and a manager, an open server
// and a call through an integration are refused.
func (s *Server) ownSecondFactor(r *http.Request) (*store.Store, store.User, error) {
	st, err := s.userStore()
	if err != nil {
		return nil, store.User{}, err
	}
	u, a, err := s.targetUser(r, st, true, needView)
	if err != nil {
		return nil, store.User{}, err
	}
	if !a.self {
		return nil, store.User{}, refuse(http.StatusForbidden, codeSecondOwnOnly)
	}
	auditTarget(r, "user:"+u.Name)
	return st, u, nil
}

// startSecondFactor handles POST /api/v1/users/{name}/second-factor: a new
// secret for the caller's own user, which has no factor, asked for the
// password as a change that gives access is (D78-B). Nothing is stored:
// the secret waits in memory for its first code, in place of one asked for
// before. The answer holds the secret three ways, in groups of four, as
// the otpauth link and as the link's QR code.
func (s *Server) startSecondFactor(w http.ResponseWriter, r *http.Request) error {
	st, u, err := s.ownSecondFactor(r)
	if err != nil {
		return err
	}
	if _, has, err := st.Factor(r.Context(), u.ID); err != nil {
		return userFail(err)
	} else if has {
		return refuse(http.StatusConflict, codeSecondExists)
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	secret, shown, err := s.newSecret(u)
	if err != nil {
		return err
	}
	e := pendingEnrolment{token: principalOf(r).token.ID, secret: secret, expires: s.askNow().Add(enrolTTL)}
	s.factorMu.Lock()
	if s.enrolments == nil {
		s.enrolments = map[int64]pendingEnrolment{}
	}
	s.enrolments[u.ID] = e
	s.factorMu.Unlock()
	shown["expires_at"] = e.expires
	writeJSON(w, http.StatusOK, shown)
	return nil
}

// newSecret makes a secret for u to set an authenticator app up with, and
// what an answer shows of it: the secret in groups of four, the otpauth
// link and the link's QR code.
func (s *Server) newSecret(u store.User) ([]byte, map[string]any, error) {
	host := s.opts.ServerName
	if host == "" {
		host, _ = hostName()
	}
	secret := totp.NewSecret()
	uri := totp.URI(secret, u.Name, host)
	qr, err := totp.QR(uri)
	if err != nil {
		return nil, nil, fail(http.StatusInternalServerError, "%v", err)
	}
	return secret, map[string]any{"secret": totp.Groups(secret), "uri": uri, "qr": qr}, nil
}

// enrolRequest is the body of PUT /api/v1/users/{name}/second-factor.
type enrolRequest struct {
	Code string `json:"code"`
	// EndOthers ends the user's other sessions and API keys (D23-A).
	EndOthers bool `json:"end_others"`
}

// confirmSecondFactor handles PUT /api/v1/users/{name}/second-factor: the
// first code of the secret the caller's token asked for stores the factor
// and answers its recovery codes, shown once. The calling session is
// marked as having passed it; a key used directly is not, being no
// session. Every proof of the user's password given before is dropped, and
// every other session forgets that a password was entered on it, since
// neither came with a code (D86-A).
func (s *Server) confirmSecondFactor(w http.ResponseWriter, r *http.Request) error {
	st, u, err := s.ownSecondFactor(r)
	if err != nil {
		return err
	}
	var req enrolRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Code == "" {
		return fail(http.StatusBadRequest, "body must have \"code\", and may have \"end_others\"")
	}
	p := principalOf(r)
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	now := s.askNow()
	e, ok := s.enrolments[u.ID]
	if !ok || e.token != p.token.ID || !now.Before(e.expires) {
		return refuse(http.StatusConflict, codeSecondEnrolNotStarted)
	}
	// A wrong first code counts nowhere: it is a code of a secret the
	// caller was just given, so there is nothing to guess.
	step, ok := totp.Check(e.secret, req.Code, now, 0)
	if !ok {
		return refuse(http.StatusForbidden, codeSecondCodeWrong)
	}
	codes, err := st.SetFactor(r.Context(), u.ID, e.secret, step)
	if errors.Is(err, store.ErrHasFactor) {
		delete(s.enrolments, u.ID)
		return refuse(http.StatusConflict, codeSecondExists)
	}
	if err != nil {
		return userFail(err)
	}
	// The factor is stored: what follows is done, and the codes answered,
	// whether or not the client still waits.
	ctx := context.WithoutCancel(r.Context())
	delete(s.enrolments, u.ID)
	s.logins.dropProofs(u.ID)
	if p.token.Kind == store.TokenSession {
		if err := st.MarkTokenFactor(ctx, p.token.ID); err != nil {
			s.log.Warn("api: the session not marked as having passed the second factor", "user", u.Name, "error", err)
		}
	}
	answer := s.factorStored(ctx, u, p.token.ID, req.EndOthers)
	answer["recovery_codes"] = codes
	auditSubject(r, userSubject(u))
	s.log.Info("second factor turned on", "user", u.Name, "others_ended", req.EndOthers, "remote", s.clientIP(r))
	s.tellFactor(u.ID, factorOn, nil)
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// factorProof is the body of a change of one's own factor: its code, or
// where the route takes one a recovery code.
type factorProof struct {
	Code     string `json:"code,omitempty"`
	Recovery string `json:"recovery,omitempty"`
}

// ownChange is what a change of one's own factor takes before a code is
// looked at (D90-A): a session, never an API key used directly, with the
// password entered on it as for turning the factor on (D78-B). Without
// it, whoever holds a key of the user's could send wrong codes until 30
// close the user's, without knowing the password. A user without a factor,
// or with one that cannot be read, is told so first, so that no password
// is spent on it.
func (s *Server) ownChange(r *http.Request, u store.User) error {
	if principalOf(r).token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, codeSecondOwnSession)
	}
	f, ok, err := s.opts.Store.Factor(r.Context(), u.ID)
	switch {
	case err != nil:
		return userFail(err)
	case !ok:
		return refuse(http.StatusNotFound, codeSecondNone)
	case f.SecretLost:
		return refuse(http.StatusForbidden, codeSecondFactorLost)
	}
	return s.asks(r, askGive)
}

// ownCode judges what a signed-in user gives to change its own factor, a
// code or else a recovery code, and takes it where it is right. It is held
// by the lockout and counted as a code at the sign-in is, but sends no
// notification of a wrong code after the password. A right code that was
// used already, as the one the password's dialog took a moment before, is
// said to be so and counts nothing: it passes nowhere again, and the app
// shows the next one within 30 s. Its refusals are 403, never 401, which
// would sign the page out. The caller holds factorMu and has asked
// ownChange.
func (s *Server) ownCode(w http.ResponseWriter, r *http.Request, u store.User, given factorProof) error {
	ctx := r.Context()
	f, ok, err := s.opts.Store.Factor(ctx, u.ID)
	switch {
	case err != nil:
		return userFail(err)
	case !ok:
		return refuse(http.StatusNotFound, codeSecondNone)
	case f.SecretLost:
		return refuse(http.StatusForbidden, codeSecondFactorLost)
	}
	ip := s.clientIP(r)
	if err := s.lockedOut(w, ctx, store.LockoutAddr(ip), store.LockoutUser(u.Name)); err != nil {
		return err
	}
	if given.Recovery == "" {
		if f.CodesClosed() {
			return refuse(http.StatusForbidden, codeSecondCodesClosed)
		}
		if step, ok := totp.Check(f.Secret, given.Code, s.askNow(), 0); ok && step <= f.LastStep {
			return refuse(http.StatusForbidden, codeSecondCodeUsed)
		}
	}
	right, failures, err := s.judgeFactor(ctx, f, given.Code, given.Recovery)
	switch {
	case errors.Is(err, store.ErrNoFactor): // reset meanwhile
		return refuse(http.StatusNotFound, codeSecondNone)
	case errors.Is(err, store.ErrFactorLost):
		return refuse(http.StatusForbidden, codeSecondFactorLost)
	case err != nil:
		return userFail(err)
	case !right:
		s.countWrongCode(ctx, u, ip, failures)
		return refuse(http.StatusForbidden, codeSecondCodeWrong)
	}
	if given.Recovery != "" {
		s.recoveryUsed(ctx, u, ip)
	}
	return nil
}

// deleteSecondFactor handles DELETE /api/v1/users/{name}/second-factor:
// one's own is turned off with a code or a recovery code, from a session
// asked for the password (ownChange), and nothing else does it (D25-A,
// D71-A, D90-A); another's is reset (resetSecondFactor).
func (s *Server) deleteSecondFactor(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true, needView)
	if err != nil {
		return err
	}
	auditTarget(r, "user:"+u.Name)
	if !a.self {
		return s.resetSecondFactor(w, r, st, u, a)
	}
	var req factorProof
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || (req.Code == "") == (req.Recovery == "") {
		return fail(http.StatusBadRequest, "body must have \"code\" or \"recovery\": your own second factor is turned off with one")
	}
	if err := s.ownChange(r, u); err != nil {
		return err
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	if err := s.ownCode(w, r, u, req); err != nil {
		return err
	}
	err = st.DropFactor(context.WithoutCancel(r.Context()), u.ID, false)
	if errors.Is(err, store.ErrNoFactor) {
		return refuse(http.StatusNotFound, codeSecondNone)
	}
	if err != nil {
		return userFail(err)
	}
	auditSubject(r, userSubject(u))
	s.log.Info("second factor turned off", "user", u.Name, "remote", s.clientIP(r))
	s.tellFactor(u.ID, factorOff, nil)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// resetSecondFactor takes another user's factor away and ends that user's
// sessions; its API keys stay (D25-A, D84-A). It is a holder of users'
// who outranks the user, signed in, and asked for the password; an API key
// used directly never does it, one switched to manage users neither, nor
// does an open server or a call through an integration (D79-A). The
// command line on the box does (massimo user totp <name> off).
func (s *Server) resetSecondFactor(w http.ResponseWriter, r *http.Request, st *store.Store, u store.User, a access) error {
	if !a.all {
		return refuse(http.StatusForbidden, codeCapabilityRequired, "users")
	}
	if !a.ranks(u.Role) {
		return a.rankFail(u.Role, "users")
	}
	p := principalOf(r)
	if !p.named() || p.throughIntegration() || p.token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, codeSecondResetSession)
	}
	if _, has, err := st.Factor(r.Context(), u.ID); err != nil {
		return userFail(err)
	} else if !has {
		return refuse(http.StatusNotFound, codeSecondNone)
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	auditAction(r, actionFactorReset)
	values := map[string]any{"by": p.user.Name}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	// read before the reset ends the sessions, and their subscriptions with
	// them (D88-A)
	tellSessions := s.partingPush(r.Context(), u.ID, factorReset, values)
	err := st.DropFactor(r.Context(), u.ID, true)
	if errors.Is(err, store.ErrNoFactor) {
		return refuse(http.StatusNotFound, codeSecondNone)
	}
	if err != nil {
		return userFail(err)
	}
	delete(s.enrolments, u.ID)
	auditSubject(r, userSubject(u))
	s.log.Info("second factor reset", "user", u.Name, "by", p.user.Name, "remote", s.clientIP(r))
	tellSessions()
	s.tellFactor(u.ID, factorReset, values)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// renewRecovery handles POST /api/v1/users/{name}/second-factor/recovery:
// with a code of one's own factor, from a session asked for the password
// (ownChange), ten new recovery codes in place of the old ones, shown
// once.
func (s *Server) renewRecovery(w http.ResponseWriter, r *http.Request) error {
	st, u, err := s.ownSecondFactor(r)
	if err != nil {
		return err
	}
	var req struct {
		Code string `json:"code"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Code == "" {
		return fail(http.StatusBadRequest, "body must have \"code\"")
	}
	if err := s.ownChange(r, u); err != nil {
		return err
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	if err := s.ownCode(w, r, u, factorProof{Code: req.Code}); err != nil {
		return err
	}
	codes, err := st.RenewRecovery(context.WithoutCancel(r.Context()), u.ID)
	switch {
	case errors.Is(err, store.ErrNoFactor):
		return refuse(http.StatusNotFound, codeSecondNone)
	case errors.Is(err, store.ErrFactorLost):
		return refuse(http.StatusForbidden, codeSecondFactorLost)
	case err != nil:
		return userFail(err)
	}
	auditSubject(r, userSubject(u))
	s.log.Info("recovery codes renewed", "user", u.Name, "remote", s.clientIP(r))
	s.tellFactor(u.ID, factorRenewed, nil)
	writeJSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
	return nil
}
