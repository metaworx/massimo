// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The sign-in by OPAQUE (docs/store.md section 6, auth_version 2;
// internal/store/opaque.go): no password, hash or key that could be
// replayed crosses the network.
//
//	POST /api/v1/login/start            {user, ke1}   → {login, ke2, ksf, v1,
//	                                                     expires_at, node_id, check}
//	POST /api/v1/login/finish           {login, ke3}  → a session, as POST /api/v1/login
//	POST /api/v1/users/{name}/register  {request}     → {response, ksf}
//
// The registration's record goes to POST /api/v1/users or PUT
// /api/v1/users/{name} as "record" and "ksf", in place of "password".
// The messages are base64url without padding, as @serenity-kit/opaque
// writes them.

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// loginTTL is how long a sign-in started waits for its finish, and
	// holds its address meanwhile.
	loginTTL = time.Minute
	// proofTTL is how long a proof of the password stands, for one's own
	// password change.
	proofTTL = 5 * time.Minute
	// purposeProof asks a sign-in for a proof of the password in place
	// of a session.
	purposeProof = "proof"
)

// opaqueB64 is the encoding of the messages.
var opaqueB64 = base64.RawURLEncoding

// pendingLogin is a sign-in started, waiting for its finish.
type pendingLogin struct {
	name, ip         string
	addrKey, userKey string
	// locked are the keys this start's failure locked out, which a
	// finish that proves the password lifts again.
	locked  []string
	purpose string
	start   store.OpaqueStart
	expires time.Time
}

// cleared clears the failures of a sign-in that proved the password:
// the lockout its own start set lifted, the others' kept as a password
// sign-in keeps them.
func (s *Server) cleared(ctx context.Context, p *pendingLogin) {
	for _, k := range []string{p.userKey, p.addrKey} {
		if slices.Contains(p.locked, k) {
			s.limiter.forgive(ctx, k)
		} else {
			s.limiter.succeed(ctx, k)
		}
	}
}

// passwordProof is a proof of a user's password, good once, and only
// while the password is the one it proved.
type passwordProof struct {
	user     int64
	password store.PasswordState
	expires  time.Time
	// factor says that the code of the user's second factor came with the
	// password.
	factor bool
	// upgrade marks the proof a sign-in gives to move a user of version 1
	// to version 2 (issueUpgradeProof): the record a PUT redeeming it
	// writes is of the same password, and leaves the date it was set.
	upgrade bool
}

// entered is when the proof's password was entered, when it was issued.
func (p passwordProof) entered() time.Time { return p.expires.Add(-proofTTL) }

// opaqueLogins are the sign-ins started, those waiting for their second
// factor and the proofs given, in memory, at most maxTracked of each: a
// restart ends them, and the client starts again.
type opaqueLogins struct {
	mu      sync.Mutex
	pending map[string]*pendingLogin
	seconds map[string]*pendingSecond // second_api.go
	proofs  map[string]passwordProof
}

// addSecond keeps a pending second step under a new identifier; false
// when maxTracked are waiting.
func (o *opaqueLogins) addSecond(p *pendingSecond, now time.Time) (string, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.seconds) >= maxTracked {
		for k, q := range o.seconds {
			if !now.Before(q.expires) {
				delete(o.seconds, k)
			}
		}
		if len(o.seconds) >= maxTracked {
			return "", false
		}
	}
	if o.seconds == nil {
		o.seconds = map[string]*pendingSecond{}
	}
	id := randomID()
	o.seconds[id] = p
	return id, true
}

// second is the pending second step of an identifier, which stays until
// endSecond; false when there is none, or it has ended.
func (o *opaqueLogins) second(id string, now time.Time) (*pendingSecond, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	p, ok := o.seconds[id]
	if ok && !now.Before(p.expires) {
		delete(o.seconds, id)
		return nil, false
	}
	return p, ok
}

// extendSecond keeps the pending step p until until.
func (o *opaqueLogins) extendSecond(p *pendingSecond, until time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	p.expires = until
}

// endSecond spends a pending second step.
func (o *opaqueLogins) endSecond(id string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.seconds, id)
}

// randomID is a random identifier of a sign-in or a proof.
func randomID() string {
	var b [24]byte
	rand.Read(b[:])
	return opaqueB64.EncodeToString(b[:])
}

// add keeps a sign-in started under a new identifier; false when
// maxTracked are waiting.
func (o *opaqueLogins) add(p *pendingLogin, now time.Time) (string, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.pending) >= maxTracked {
		for k, q := range o.pending {
			if !now.Before(q.expires) {
				delete(o.pending, k)
			}
		}
		if len(o.pending) >= maxTracked {
			return "", false
		}
	}
	if o.pending == nil {
		o.pending = map[string]*pendingLogin{}
	}
	id := randomID()
	o.pending[id] = p
	return id, true
}

// take ends a sign-in started; false when there is none of the
// identifier, or it has ended.
func (o *opaqueLogins) take(id string, now time.Time) (*pendingLogin, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	p, ok := o.pending[id]
	delete(o.pending, id)
	if !ok || !now.Before(p.expires) {
		return nil, false
	}
	return p, true
}

// issueProof gives a proof of a user's password, the one of the state;
// empty when maxTracked stand.
func (o *opaqueLogins) issueProof(user int64, password store.PasswordState, now time.Time) (string, time.Time) {
	return o.issue(passwordProof{user: user, password: password, expires: now.Add(proofTTL)}, now)
}

// issueUpgradeProof is issueProof for the proof a sign-in gives to move a
// user of version 1 to version 2.
func (o *opaqueLogins) issueUpgradeProof(user int64, password store.PasswordState, now time.Time) (string, time.Time) {
	return o.issue(passwordProof{user: user, password: password, expires: now.Add(proofTTL), upgrade: true}, now)
}

// issue keeps a proof under a new identifier; empty when maxTracked stand.
func (o *opaqueLogins) issue(p passwordProof, now time.Time) (string, time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for k, p := range o.proofs {
		if !now.Before(p.expires) {
			delete(o.proofs, k)
		}
	}
	if len(o.proofs) >= maxTracked {
		return "", time.Time{}
	}
	if o.proofs == nil {
		o.proofs = map[string]passwordProof{}
	}
	id := randomID()
	o.proofs[id] = p
	return id, p.expires
}

// dropProofs ends every proof of the user's password: an enrolment of a
// second factor, before which they were given without a code (AP
// SecondFactor, D86-A).
func (o *opaqueLogins) dropProofs(user int64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for k, p := range o.proofs {
		if p.user == user {
			delete(o.proofs, k)
		}
	}
}

// redeem spends a proof and returns it, where it stood and was the user's.
// A caller asks Server.redeemProof, which holds the proof to the user's
// password of now.
func (o *opaqueLogins) redeem(id string, user int64, now time.Time) (passwordProof, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	p, ok := o.proofs[id]
	delete(o.proofs, id)
	if !ok || p.user != user || !now.Before(p.expires) {
		return passwordProof{}, false
	}
	return p, true
}

// redeemProof spends a proof of the user's password and returns it: true
// when it stood, was the user's and the password it proved is still the
// user's. A password written on the strength of the proof expects that one
// still (store.SetPasswordIf). A proof of a password changed or removed
// since is as none: nothing is marked by it.
func (s *Server) redeemProof(ctx context.Context, id string, user int64, now time.Time) (passwordProof, bool, error) {
	p, ok := s.logins.redeem(id, user, now)
	if !ok {
		return passwordProof{}, false, nil
	}
	stands, err := s.opts.Store.PasswordStands(ctx, user, p.password)
	if err != nil || !stands {
		return passwordProof{}, false, err
	}
	return p, true, nil
}

// redeemOwn is redeemProof for the request's own user (entered says when
// the password was entered, which is when a session it marks is marked
// from; AP KeyLife v1.3, D29-A). One given with the code of the second
// factor marks the session (provedWithFactor).
func (s *Server) redeemOwn(r *http.Request, id string, user int64, now time.Time) (passwordProof, bool, error) {
	p, ok, err := s.redeemProof(r.Context(), id, user, now)
	if !ok {
		return passwordProof{}, false, err
	}
	if p.factor {
		s.provedWithFactor(r, p.entered())
	}
	return p, true, nil
}

// loginStartRequest is the body of POST /api/v1/login/start.
type loginStartRequest struct {
	User string `json:"user"`
	KE1  string `json:"ke1"`
	// Purpose "proof" ends in a proof of the password, for one's own
	// password change, in place of a session.
	Purpose string `json:"purpose,omitempty"`
}

// maxOpaqueBody bounds the body of an OPAQUE request, whose messages are
// a few hundred bytes: more is refused unread.
const maxOpaqueBody = 8 << 10

// loginStart handles POST /api/v1/login/start: the server's answer to a
// client's KE1 for a name. A name without a record of version 2 is
// answered from a fake one, so that the answer does not say which names
// exist. A start is a guess, since the client can tell from KE2 alone
// whether its password was right: it counts as a failure against the
// address and the name at once, which a finished sign-in clears. The
// address is held until the finish, at most loginTTL. Every answer says
// the node id and the value by which the password confirms the server's
// CA (store.ServerCheck), for a name without a record as for any other; a
// client that needs the check takes a missing one, of a server older than
// 0.19, as a wrong one.
func (s *Server) loginStart(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.loginMode(ctx); err != nil {
		return err
	}
	var req loginStartRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxOpaqueBody)).Decode(&req); err != nil || req.User == "" || req.KE1 == "" {
		return fail(http.StatusBadRequest, "body must have \"user\" and \"ke1\"")
	}
	if req.Purpose != "" && req.Purpose != purposeProof {
		return fail(http.StatusBadRequest, "purpose: want %q or none", purposeProof)
	}
	ke1, err := opaqueB64.DecodeString(req.KE1)
	if err != nil {
		return fail(http.StatusBadRequest, "ke1: not base64url: %v", err)
	}
	st := s.opts.Store
	name := store.NormalName(req.User)
	ip := s.clientIP(r)
	auditTarget(r, "user:"+name)
	addrKey, userKey := store.LockoutAddr(ip), store.LockoutUser(name)
	if err := s.lockedOut(w, ctx, addrKey, userKey); err != nil {
		return err
	}
	switch ok, full := s.signIns.claim(addrKey); {
	case full:
		return passwordBusy(store.ErrBusy)
	case !ok:
		return withRetryAfter(refuse(http.StatusTooManyRequests, codeLoginRunning), 1)
	}
	held := false
	defer func() {
		if !held {
			s.signIns.release(addrKey)
		}
	}()
	start, err := st.StartOpaque(ctx, name, ke1)
	if errors.Is(err, store.ErrBadMessage) {
		return fail(http.StatusBadRequest, "ke1: %v", err)
	}
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	check, err := st.ServerCheck(start)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	locked := s.countFailure(ctx, userKey, addrKey, ip)
	now := time.Now()
	end := now.Add(loginTTL)
	id, ok := s.logins.add(&pendingLogin{name: name, ip: ip, addrKey: addrKey, userKey: userKey, locked: locked, purpose: req.Purpose, start: start, expires: end}, now)
	if !ok {
		return passwordBusy(store.ErrBusy)
	}
	s.signIns.hold(addrKey, end)
	held = true
	answer := map[string]any{"login": id, "ke2": opaqueB64.EncodeToString(start.KE2), "ksf": start.KSF, "v1": st.PasswordLogin(ctx), "expires_at": end}
	if check != "" {
		answer["node_id"], answer["check"] = st.NodeID(), check
	}
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// loginFinishRequest is the body of POST /api/v1/login/finish.
type loginFinishRequest struct {
	Login string `json:"login"`
	KE3   string `json:"ke3"`
	// Label names the session, as in POST /api/v1/login.
	Label string `json:"label,omitempty"`
}

// loginFinish handles POST /api/v1/login/finish: the client's KE3 for a
// sign-in started. A match is a session, or with the purpose proof a
// proof of the password, and for a user with a second factor the pending
// step that gives either (second_api.go); anything else is a wrong
// password, which the start has counted already, and so is a match with a
// password that is no longer the user's.
func (s *Server) loginFinish(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if err := s.loginMode(ctx); err != nil {
		return err
	}
	var req loginFinishRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxOpaqueBody)).Decode(&req); err != nil || req.Login == "" || req.KE3 == "" {
		return fail(http.StatusBadRequest, "body must have \"login\" and \"ke3\"")
	}
	now := time.Now()
	p, ok := s.logins.take(req.Login, now)
	if !ok {
		return refuse(http.StatusUnauthorized, codeLoginNotStarted)
	}
	defer s.signIns.release(p.addrKey)
	auditTarget(r, "user:"+p.name)
	st := s.opts.Store
	ke3, _ := opaqueB64.DecodeString(req.KE3)
	err := st.FinishOpaque(p.start, ke3)
	var u store.User
	if err == nil {
		var ok bool
		u, ok, err = st.User(ctx, p.name)
		if err == nil && (!ok || u.ID != p.start.UserID()) {
			// Removed, or another under the name, since the start.
			err = store.ErrBadPassword
		}
	}
	if err == nil {
		// A new password since the start, whoever stored it.
		var stands bool
		if stands, err = st.PasswordStands(ctx, u.ID, p.start.Password()); err == nil && !stands {
			err = store.ErrBadPassword
		}
	}
	if errors.Is(err, store.ErrBadPassword) {
		return s.wrongPassword(r, p.name, p.ip)
	}
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	state := p.start.Password()
	in := signIn{by: byPassword, label: req.Label, attempt: p, counted: true, password: &state}
	if p.purpose == purposeProof {
		return s.givePasswordProof(w, r, u, in)
	}
	return s.openSessionFrom(w, r, u, in)
}

// givePasswordProof answers a password sign-in with the purpose proof: a
// proof of the password, its attempt's failures cleared, and for a user
// with a second factor the pending step first.
func (s *Server) givePasswordProof(w http.ResponseWriter, r *http.Request, u store.User, in signIn) error {
	if in.needsSecond(u) {
		return s.askSecond(w, r, u, in)
	}
	var proof string
	var end time.Time
	give := func() {
		now := s.askNow()
		proof, end = s.logins.issue(passwordProof{user: u.ID, expires: now.Add(proofTTL), factor: in.factorCode, password: in.state()}, now)
	}
	if in.by == byPassword {
		has, err := s.unlessFactor(r.Context(), u.ID, give)
		switch {
		case err != nil:
			return fail(http.StatusInternalServerError, "%v", err)
		case has: // turned on since the user was read
			return s.askSecond(w, r, u, in)
		}
	} else {
		give()
	}
	s.cleared(r.Context(), in.attempt)
	if proof == "" {
		return passwordBusy(store.ErrBusy)
	}
	writeJSON(w, http.StatusOK, map[string]any{"proof": proof, "expires_at": end})
	return nil
}

// registerRequest is the body of POST /api/v1/users/{name}/register.
type registerRequest struct {
	Request string `json:"request"`
}

// registerOpaque handles POST /api/v1/users/{name}/register: the first step of
// a password of version 2, the server's answer to the client's
// registration request. Nothing is kept. Allowed to whoever may set the
// user's password, or, for a name that has no user, add one.
func (s *Server) registerOpaque(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	name := store.NormalName(r.PathValue("name"))
	if err := s.mayRegister(r, st, name); err != nil {
		return err
	}
	var req registerRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxOpaqueBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Request == "" {
		return fail(http.StatusBadRequest, "body must have \"request\"")
	}
	b, err := opaqueB64.DecodeString(req.Request)
	if err != nil {
		return fail(http.StatusBadRequest, "request: not base64url: %v", err)
	}
	resp, err := st.OpaqueRegistration(name, b)
	if err != nil {
		return passwordFail(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"response": opaqueB64.EncodeToString(resp), "ksf": store.OpaqueKSF})
	return nil
}

// mayRegister checks that the principal may set a password for a name:
// its own, a user it manages, or a user it may add, the first owner from
// the local network on an open server among them.
func (s *Server) mayRegister(r *http.Request, st *store.Store, name string) error {
	p := principalOf(r)
	u, ok, err := st.User(r.Context(), name)
	if err != nil {
		return userFail(err)
	}
	a := s.accessOf(r.Context(), p, name)
	if ok && a.hides(u) {
		// a user a scoped maker did not make is none for it: a name it may
		// add, as for one that is not there (AP Apartments v1.4, D55-A)
		ok = false
	}
	if ok {
		// An integration's user, in every mode, an open server's included.
		if err := noWayIn(u); err != nil {
			return err
		}
	}
	if p.mode == modeOpen {
		if !localPeer(s.clientIP(r)) {
			return refuse(http.StatusForbidden, codeFirstOwnerNotLocal)
		}
		return nil
	}
	switch {
	case ok && (a.maySetPassword(u) || a.self):
		return nil
	case ok:
		return a.manageFail(u, "users")
	case a.mayAdd():
		return nil
	case a.guests:
		// a call through an integration, which adds no user (AP AccessEnds, D41-A4)
		return throughIntegration()
	}
	return refuse(http.StatusNotFound, codeUserUnknown, name)
}
