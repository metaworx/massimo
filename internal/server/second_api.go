// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The second step of a password sign-in (docs/api-v1.md, "The second
// step"; AP SecondFactor v1.2, Block 3). A password sign-in by a user with
// a second factor, by OPAQUE or of version 1, gives neither a session nor
// a proof of the password but a pending step:
//
//	POST /api/v1/login/second       {pending, code}   → the session, or the proof
//	POST /api/v1/login/second/ask   {pending}         → ok; who may reset the factor is mailed (second_ask.go)
//
// One field takes the app's code, a recovery code and a one-time code,
// told apart by the step and their form.
//
// After a reset of the factor the password gives a step that asks for the
// one-time code, which then becomes a step that sets a factor up; so does
// a first sign-in that needs one (setupcode_signin.go; AP SecondFactor
// v1.12, Block 21). A new secret's first code, sent the same way with
// end_others if wanted, stores the factor and gives the session with its
// recovery codes; skip takes a new one-time code for later in its place.
// The password asked again on a running session asks no one-time code and
// sets nothing up (D92-A).
//
// The pending step lasts secondTTL, is held to the address of the
// password, is used once and takes secondTries codes (D22-A, D63-A). It
// is kept in memory (D64-A); the last code taken, the recovery codes, the
// one-time codes and the counts of wrong ones are the store's.
//
// A user's factor is turned on and off, and reset, under the user's name
// (AP SecondFactor v1.2, Block 4):
//
//	GET    /api/v1/users/{name}/second-factor            what the user has
//	POST   /api/v1/users/{name}/second-factor            oneself: a new secret to set an app up with
//	PUT    /api/v1/users/{name}/second-factor            oneself: its first code stores the factor
//	DELETE /api/v1/users/{name}/second-factor            oneself: turned off; another's: a reset
//	POST   /api/v1/users/{name}/second-factor/recovery   oneself: new recovery codes
//
// One's own is turned off, and given new recovery codes, with what other
// changes that give access take, and no code of its own (D90-C): a
// session whose password was entered within five minutes (asks.go), which
// the dialog that asks takes with a code. A sign-in through a provider
// counts as one, the provider's own factor standing in (D23-A).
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
	"io"
	"maps"
	"net/http"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push"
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
	factorCode         = "code"          // a one-time code made by someone else, with the value by
	factorUnlocked     = "unlocked"      // a one-time code unlocked a session, with the value address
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
	// state is that of the password the sign-in matched, or none for one by
	// a code in its place; nil for a provider's. The session is made only
	// while the user's password is still it.
	state *store.PasswordState
	// label names the session to be made.
	label string
	// upgrade has the session come with a proof to upgrade a user of
	// version 1 with (D66-A).
	upgrade bool
	// asks is what the step waits for.
	asks stepAsks
	// setup is the new secret of a step that sets a factor up.
	setup []byte
	// code is the uuid of the one-time code that opened the sign-in or a
	// step of it, "" for none: what its end spends.
	code string
	// byCode says that the sign-in was opened with a code in place of the
	// password (setupcode_password.go), and fromReset that its factor was
	// reset besides.
	byCode, fromReset bool
	// provider says that the sign-in is a provider's, whose account the
	// user chose to have the factor asked at (second_provider.go), and
	// extra are the fields its session's answer has.
	provider bool
	extra    map[string]any
	vouched  *vouchedAddress
	// password is the one chosen in a sign-in by a code, and keepCodes the
	// choice to stay with codes; neither is stored before the last step.
	password  *store.NewPassword
	keepCodes bool
	// starts counts the sign-ins at a provider this step started, and flows
	// numbers them, only rising; account is what the newest one's callback
	// holds, and identity the account the
	// user confirmed to link at the step's end (signin_provider.go).
	starts   int
	flows    int
	account  *stepAccount
	identity *stepAccount
	// factorCode says that a code of the user's factor was entered in the
	// sign-in, which the session it gives then counts as fresh
	// (second_fresh.go).
	factorCode bool
	// passedBy is how the user's factor passed in this sign-in, once it
	// did: code or recovery; "" before.
	passedBy string
	// asked says that this step has asked for a reset of the factor
	// (second_ask.go).
	asked bool
	// tries counts the wrong codes. It, asks, setup, code, password,
	// keepCodes, starts, flows, account, identity, factorCode, asked and
	// login.locked change under Server.factorMu alone, expires also under
	// opaqueLogins.mu (extendSecond).
	tries   int
	expires time.Time
}

// stepAsks is what a pending step waits for.
type stepAsks int

const (
	// asksFactor is the code of the user's factor, or a recovery code.
	asksFactor stepAsks = iota
	// asksOneTimeCode is the one-time code, after a reset of the factor.
	asksOneTimeCode
	// asksSetup is the first code of a new secret, or skip.
	asksSetup
	// asksPassword is a new password, or a new one-time code to stay with,
	// after a code in place of the password.
	asksPassword
)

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
		return refuse(http.StatusUnauthorized, code2FANotStarted)
	case f.SecretLost:
		s.log.Warn("api: a second factor does not open with this identity.key; reset it", "user", u.Name)
		return refuse(http.StatusForbidden, code2FAFactorLost)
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
	answer := map[string]any{"second": f.Kind, "pending": id, "expires_at": p.expires, "recovery_left": left}
	if s.offersAsk(ctx, p) {
		answer["ask_manager"] = true
	}
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// askSetup answers a first sign-in by the user u, who needs a second
// factor (freeFirstSetup), with the pending step that sets one up: no
// session until the first code of the new secret, or skip.
func (s *Server) askSetup(w http.ResponseWriter, r *http.Request, u store.User, in signIn) error {
	secret, shown, err := s.newSecret(u)
	if err != nil {
		return err
	}
	p := &pendingSecond{asks: asksSetup, setup: secret}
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
	p.provider, p.extra, p.vouched = in.by == byProvider, in.extra, in.vouched
	p.state = in.password
	if !in.counted {
		p.login.locked = s.countFailure(ctx, p.login.userKey, p.login.addrKey, p.login.ip)
	}
	now := s.askNow()
	p.expires = now.Add(secondTTL)
	id, ok := s.logins.addSecond(p, now)
	if !ok {
		return "", passwordBusy(store.ErrBusy)
	}
	// A proof of the password is no sign-in. A move from one step of a
	// sign-in to the next is no second line: the step is held once.
	if p.login.purpose != purposeProof {
		s.logSignInWith("login_pending", u.Name, u.ID, p.login.ip, p.asks.word(), "")
	}
	return id, nil
}

// word is what the step asks, as the log's login_pending names it.
func (a stepAsks) word() string {
	switch a {
	case asksOneTimeCode:
		return "setup_code"
	case asksSetup:
		return "setup"
	case asksPassword:
		return "password"
	}
	return "code"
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
// pending step, and what it waits for. Code is the one field for every
// kind of code; Skip answers a step that sets
// a factor up in place of its first code. EndOthers goes with that code:
// the user's other sessions and API keys end (D23-A). The step that asks a
// password takes NewCode, to stay with one-time codes; Request, the first
// half of registering a password; Record with KSF, the second; or
// Password, the password itself; or, for an account at a provider in the
// password's place (signin_provider.go), Provider with Redirect to start a
// sign-in there, Resume to read the step again, and Confirm, with Link to
// link the account.
type loginSecondRequest struct {
	Pending   string `json:"pending"`
	Code      string `json:"code,omitempty"`
	Skip      bool   `json:"skip,omitempty"`
	EndOthers bool   `json:"end_others,omitempty"`
	NewCode   bool   `json:"new_code,omitempty"`
	Request   string `json:"request,omitempty"`
	Record    string `json:"record,omitempty"`
	KSF       string `json:"ksf,omitempty"`
	Password  string `json:"password,omitempty"`
	Provider  string `json:"provider,omitempty"`
	Redirect  string `json:"redirect,omitempty"`
	Resume    bool   `json:"resume,omitempty"`
	Confirm   string `json:"confirm,omitempty"`
	Link      bool   `json:"link,omitempty"`
}

// valid reports whether the request names a step and answers it one way.
func (r loginSecondRequest) valid() bool {
	given := 0
	for _, g := range []bool{r.Code != "", r.Skip, r.NewCode, r.Request != "", r.Record != "", r.Password != "",
		r.Provider != "", r.Resume, r.Confirm != ""} {
		if g {
			given++
		}
	}
	return r.Pending != "" && given == 1 && (r.Redirect == "" || r.Provider != "") && (!r.Link || r.Confirm != "")
}

// fits reports whether the request answers what a step of asks waits for:
// a password's step takes none of the codes, and the others take no
// password; skip is a setup's alone.
func (r loginSecondRequest) fits(asks stepAsks) bool {
	ofPassword := r.NewCode || r.Request != "" || r.Record != "" || r.Password != "" || r.Provider != "" || r.Resume || r.Confirm != ""
	switch {
	case asks == asksPassword:
		return ofPassword
	case ofPassword:
		return false
	case r.Skip:
		return asks == asksSetup
	}
	return true
}

// secondPassed is what the answer to a pending step led to.
type secondPassed struct {
	p *pendingSecond
	u store.User
	// next, where not nil, is the answer of the step that follows: nothing
	// is given yet.
	next map[string]any
	// start, where not nil, is a sign-in at a provider to begin.
	start *stepStart
	// made, where not nil, is the session the store made with the end of a
	// step that sets a factor up.
	made *store.CodeSignedIn
	// second is how the factor passed: code, recovery, setup or skip; ""
	// where the sign-in ends with no factor (a one-time code in place of
	// the password).
	second string
}

// loginSecond handles POST /api/v1/login/second: the right code of a
// pending step gives what the password asked for, a session marked as
// having passed the factor, or a proof of the password. A right one-time
// code gives the step that sets a factor up; the right first code of such
// a step stores the factor, and the session comes with its recovery
// codes; skip makes the next one-time code, which the session comes with.
func (s *Server) loginSecond(w http.ResponseWriter, r *http.Request) error {
	if err := s.loginMode(r.Context()); err != nil {
		return err
	}
	var req loginSecondRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	// A confirm code is nothing without the step it is held under: who
	// followed a leaked way back has no step (AP Apartments v1.6, Block 18,
	// D72-A).
	if err == nil && req.Pending == "" && req.Confirm != "" {
		return refuse(http.StatusNotFound, codeIdentityLinkUnknown)
	}
	if err != nil || !req.valid() {
		return fail(http.StatusBadRequest, "body must have \"pending\" and one answer: \"code\", \"skip\", \"new_code\", \"request\", \"record\", \"password\", \"provider\", \"resume\" or \"confirm\"")
	}
	passed, err := s.passSecond(w, r, req)
	if err != nil {
		return err
	}
	if passed.next != nil {
		writeJSON(w, http.StatusOK, passed.next)
		return nil
	}
	if st := passed.start; st != nil {
		return s.beginAtStep(w, r, st)
	}
	p, u := passed.p, passed.u
	in := signIn{by: bySecondFactor, password: p.state, label: p.label, attempt: &p.login, upgrade: p.upgrade, made: passed.made, factorCode: p.factorCode, second: passed.second, vouched: p.vouched}
	factorSet := passed.made != nil && passed.made.RecoveryCodes != nil
	if passed.made != nil {
		in.extra = map[string]any{}
		if passed.made.Code != "" {
			in.extra = codeAnswer(passed.made.Code, passed.made.Next)
		}
	}
	if len(p.extra) > 0 {
		if in.extra == nil {
			in.extra = map[string]any{}
		}
		maps.Copy(in.extra, p.extra)
	}
	if factorSet {
		in.extra["recovery_codes"] = passed.made.RecoveryCodes
		in.then = func(ctx context.Context, session store.Token) map[string]any {
			return s.factorStored(ctx, u, session.ID, req.EndOthers, s.clientIP(r))
		}
	}
	if p.login.purpose == purposeProof {
		return s.givePasswordProof(w, r, u, in)
	}
	err = s.openSessionFrom(w, r, u, in)
	if err == nil || !factorSet {
		return err
	}
	// The factor is stored and nobody gets its recovery codes: the answer
	// says so, and how to get new ones.
	s.log.Error("api: no answer after a second factor was set up", "user", u.Name, "error", err)
	s.factorStored(context.WithoutCancel(r.Context()), u, 0, false, s.clientIP(r))
	return refuse(http.StatusInternalServerError, code2FAOnNoSession)
}

// stepLockedOut answers a locked out address or name as lockedOut does, for
// the pending step p: the lockout holds the codes as it holds the
// passwords, but not by what this step's own password counted.
func (s *Server) stepLockedOut(w http.ResponseWriter, ctx context.Context, p *pendingSecond) error {
	held := func(key string) string {
		if slices.Contains(p.login.locked, key) {
			return ""
		}
		return key
	}
	return s.lockedOut(w, ctx, held(p.login.addrKey), held(p.login.userKey))
}

// passSecond judges the answer to a pending step. Where it ends the
// sign-in, the step is spent. Anything that changed since the password
// ends the step: the user, its password, the password sign-in, its factor
// or the one-time code that opened it.
func (s *Server) passSecond(w http.ResponseWriter, r *http.Request, req loginSecondRequest) (secondPassed, error) {
	ctx := r.Context()
	st := s.opts.Store
	var none secondPassed
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	ip := s.clientIP(r)
	p, ok := s.logins.second(req.Pending, s.askNow())
	if !ok || p.login.addrKey != store.LockoutAddr(ip) {
		return none, refuse(http.StatusUnauthorized, code2FANotStarted)
	}
	auditTarget(r, "user:"+p.login.name)
	// Before anything is written: every step of a session the maintenance
	// key opened ends in a session the store makes, with a password or a
	// linked account, before openSessionFrom could refuse it. A factor's
	// code for a proof of the password alone goes on.
	if s.fromMaintenance(r) && (p.login.purpose != purposeProof || p.asks != asksFactor || p.byCode) {
		return none, refuse(http.StatusForbidden, codeMaintenanceSession)
	}
	if err := s.stepLockedOut(w, ctx, p); err != nil {
		return none, err
	}
	end := func(err error) (secondPassed, error) {
		s.logins.endSecond(req.Pending)
		return none, err
	}
	gone := refuse(http.StatusUnauthorized, code2FANotStarted)
	// A sign-in by a code in place of the password, and a provider's, send
	// none, and so go on where the password sign-in is off.
	if !p.byCode && !p.provider && !st.PasswordLogin(ctx) {
		return end(refuse(http.StatusForbidden, codeLoginPasswordOff))
	}
	u, ok, err := st.User(ctx, p.login.name)
	if err != nil {
		return none, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || u.ID != p.user || u.Version != p.version {
		return end(gone)
	}
	if !req.fits(p.asks) {
		return none, fail(http.StatusBadRequest, "this step does not take that answer")
	}
	switch p.asks {
	case asksPassword:
		return s.passPassword(r, p, u, req)
	case asksOneTimeCode:
		return s.passOneTimeCode(r, p, u, req)
	case asksSetup:
		return s.finishSetup(r, p, u, req)
	}
	f, ok, err := st.Factor(ctx, u.ID)
	code, recovery := req.Code, ""
	if store.RecoveryForm(code) {
		code, recovery = "", code
	}
	switch {
	case err != nil:
		return none, fail(http.StatusInternalServerError, "%v", err)
	case !ok:
		return end(gone)
	case f.SecretLost:
		return end(refuse(http.StatusForbidden, code2FAFactorLost))
	case recovery == "" && f.CodesClosed():
		// Not judged, so neither counted nor a try: a recovery code is
		// still taken.
		return none, refuse(http.StatusForbidden, code2FACodesClosed)
	}
	right, failures, err := s.judgeFactor(ctx, f, code, recovery)
	switch {
	case errors.Is(err, store.ErrNoFactor): // reset meanwhile
		return end(gone)
	case errors.Is(err, store.ErrFactorLost):
		return end(refuse(http.StatusForbidden, code2FAFactorLost))
	case err != nil:
		return none, fail(http.StatusInternalServerError, "%v", err)
	}
	if !right {
		auditAction(r, "login.failed")
		s.tried(req.Pending, p, s.wrongCode(ctx, u, ip, failures))
		return none, refuse(http.StatusUnauthorized, code2FAWrong, secondTries-p.tries)
	}
	p.passedBy = "code"
	if recovery != "" {
		s.recoveryUsed(ctx, u, toldBy{cause: causeSignIn, from: ip, actor: u.Name})
		p.passedBy = "recovery"
	}
	p.factorCode = true
	if p.byCode {
		// The factor passed, the password is next (D112-A).
		p.asks, p.tries = asksPassword, 0
		return secondPassed{next: s.passwordStep(r, req.Pending, p, u)}, nil
	}
	s.logins.endSecond(req.Pending)
	return secondPassed{p: p, u: u, second: p.passedBy}, nil
}

// tried counts a wrong code against the pending step p of the identifier
// id, whose third spends it. locked are the keys the code locked out: a
// lockout these codes set holds this step too. The caller holds factorMu.
func (s *Server) tried(id string, p *pendingSecond, locked []string) {
	p.login.locked = slices.DeleteFunc(p.login.locked, func(k string) bool { return slices.Contains(locked, k) })
	p.tries++
	if p.tries >= secondTries {
		s.logins.endSecond(id)
	}
}

// factorStored is what follows a factor stored, for the user u whose
// session keep set it up: the resets of the one before are not settled by it
// (AP SecondFactor v1.20, Block 32, Dropdowns.D59-A: an impersonator who
// reset a factor would settle the finding by enrolling a new one), every
// other session forgets that a password was
// entered on it, since none came with a code (D87-A), and with endOthers
// the user's other sessions and API keys end (D23-A). It returns what the
// answer says of that.
func (s *Server) factorStored(ctx context.Context, u store.User, keep int64, endOthers bool, from string) map[string]any {
	st := s.opts.Store
	if tokens, err := st.Tokens(ctx, u.ID); err != nil {
		s.log.Warn("api: the other sessions not read", "user", u.Name, "error", err)
	} else {
		for _, t := range tokens {
			if t.ID != keep {
				s.forgetMarks(t.ID)
			}
		}
	}
	if endOthers {
		return s.endOthers(ctx, u, keep, toldBy{cause: causeSession, from: from, actor: u.Name})
	}
	return map[string]any{}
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
	// who gives the factor asks no manager to reset it
	defer func() {
		if !right || err != nil {
			return
		}
		if err := st.CancelAsks(context.WithoutCancel(ctx), f.UUID); err != nil {
			s.log.Warn("mail: a waiting request for a factor's reset not cancelled", "user", f.UserID, "error", err)
		}
	}()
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
// it; the one that closes the factor to codes is told too. It returns the
// keys it locked out.
func (s *Server) wrongCode(ctx context.Context, u store.User, ip string, failures int) []string {
	s.tellFactor(u.ID, factorWrongCode, toldBy{cause: causeWrongCode, from: ip}, map[string]any{"address": ip})
	return s.countWrongCode(ctx, u, ip, failures)
}

// countWrongCode is wrongCode without telling the user of the one wrong
// code, as where they change their own factor from a session (D89-A).
func (s *Server) countWrongCode(ctx context.Context, u store.User, ip string, failures int) []string {
	locked := s.countFailure(ctx, store.LockoutUser(u.Name), store.LockoutAddr(ip), ip)
	s.noteWrongCode(ctx, u, ip, failures)
	return locked
}

// noteWrongCode logs a wrong code, and tells the user where it is the one
// that closes the factor to codes.
func (s *Server) noteWrongCode(ctx context.Context, u store.User, ip string, failures int) {
	s.logWrongCode(u.Name, ip, "code")
	if failures == store.FactorMaxFailures {
		s.log.Warn("api: too many wrong codes in a row; the second factor takes recovery codes alone", "user", u.Name, "failures", failures)
		s.tellFactor(u.ID, factorCodesClosed, toldBy{cause: causeWrongCode, from: ip}, nil)
	}
}

// recoveryUsed logs and tells a recovery code taken.
func (s *Server) recoveryUsed(ctx context.Context, u store.User, by toldBy) {
	ip := by.from
	values := map[string]any{"address": ip}
	if left, err := s.opts.Store.RecoveryLeft(ctx, u.ID); err != nil {
		s.log.Warn("api: recovery codes not counted", "user", u.Name, "error", err)
	} else {
		values["left"] = left
	}
	s.log.Info("recovery code used", "user", u.Name, "remote", ip)
	s.tellFactor(u.ID, factorRecoveryUsed, by, values)
}

// factorNotices are the mails of the events of tellFactor; a wrong code
// has none, since a stranger could fill a mailbox with it.
var factorNotices = map[string]string{
	factorCode:         noticeCodeGiven,
	factorOn:           noticeFactorOn,
	factorOff:          noticeFactorOff,
	factorReset:        noticeFactorReset,
	factorRenewed:      noticeFactorRenewed,
	factorRecoveryUsed: noticeRecoveryUsed,
	factorCodesClosed:  noticeCodesClosed,
	factorUnlocked:     noticeUnlocked,
}

// tellFactor tells the user of userID, and nobody else, what happened to
// its second factor: by push, and by mail (by says how it came about, from
// which address and by whom).
func (s *Server) tellFactor(userID int64, event string, by toldBy, values map[string]any) {
	kind := factorNotices[event]
	if event == factorCode && (by.cause == causeReplacesPass || by.cause == causeInvitedAgain) {
		kind = noticeCodePassword
	}
	if kind != "" {
		s.tellAccount(userID, kind, by, nil)
	}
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
		s.deliverAside(func(ctx context.Context) { s.webPush.SendTo(ctx, userID, subs) })
	}
}

// partingSubscriptions are the push subscriptions of the user's sessions
// that may be sent n now: none for a user who is told nothing of its
// second factor, by its preference or its role.
func (s *Server) partingSubscriptions(ctx context.Context, userID int64, n notify.Notification) []push.Delivery {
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
	var subs []push.Delivery
	for _, sub := range s.webPush.Subscribers(ctx, userID, n) {
		if tok, ok, err := s.opts.Store.TokenAlive(ctx, sub.Sub.TokenID); err == nil && ok && tok.Kind == store.TokenSession {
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
		return refuse(http.StatusForbidden, code2FAFactorLost)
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
		return refuse(http.StatusForbidden, code2FACodeNeeded)
	case f.CodesClosed():
		return refuse(http.StatusForbidden, code2FACodesClosed)
	}
	right, failures, err := s.judgeFactor(ctx, f, code, "")
	switch {
	case errors.Is(err, store.ErrNoFactor): // reset meanwhile: nothing is proven
		return refuse(http.StatusForbidden, code2FACodeWrong)
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	case !right:
		s.wrongCode(ctx, u, ip, failures)
		return refuse(http.StatusForbidden, code2FACodeWrong)
	}
	s.codeEntered(r, s.askNow())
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
// not pass a second factor, where its user has one or needs one (D77-A). The rule is the caller's, whoever the key is for (D70-A):
// who manages users is held to its own factor, and may reset the other's
// anyway. A server without users asks nothing.
func (s *Server) mayGiveKey(ctx context.Context, p *principal) error {
	if !p.named() || p.token.Factor {
		return nil
	}
	if !p.user.HasFactor {
		needs, err := s.userNeedsFactor(ctx, p.user)
		if err != nil {
			return userFail(err)
		}
		if !needs {
			return nil
		}
	}
	return refuse(http.StatusForbidden, code2FANeededForKey)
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
		return refuse(http.StatusForbidden, code2FANeededForKey)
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
	// code is the uuid of the one-time code the setup was started with,
	// which storing the factor spends; "" where none was needed. fresh
	// says that none was needed since a code of a factor had just been
	// entered on the session.
	code  string
	fresh bool
	// password is the state of the password the secret was asked with, nil
	// where none was asked (asksEnrolment).
	password *store.PasswordState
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
		return nil, store.User{}, refuse(http.StatusForbidden, code2FAOwnOnly)
	}
	auditTarget(r, "user:"+u.Name)
	return st, u, nil
}

// startSecondFactor handles POST /api/v1/users/{name}/second-factor: a new
// secret for the caller's own user, which has no factor, asked for the
// password as a change that gives access is (D78-B), and for the user's
// one-time code where that is not enough (needsSetupCode). Nothing is stored:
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
		return refuse(http.StatusConflict, code2FAExists)
	}
	var req startRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		return fail(http.StatusBadRequest, "the body, where there is one, has \"code\"")
	}
	uuid, password, err := s.setupCodeFor(w, r, u, req.Code)
	if err != nil {
		return err
	}
	secret, shown, err := s.newSecret(u)
	if err != nil {
		return err
	}
	e := pendingEnrolment{token: principalOf(r).token.ID, secret: secret, expires: s.askNow().Add(enrolTTL), code: uuid, fresh: s.codeFresh(r), password: password}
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
// neither came with a code (D86-A). Where the user's password is another
// than the one the secret was asked with, the current one is asked first
// (asksEnrolment).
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
	if err := s.asksEnrolment(r, st, u.ID); err != nil {
		return err
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	now := s.askNow()
	e, ok := s.enrolments[u.ID]
	if !ok || e.token != p.token.ID || !now.Before(e.expires) {
		return refuse(http.StatusConflict, code2FAEnrolNotStarted)
	}
	// A wrong first code counts nowhere: it is a code of a secret the
	// caller was just given, so there is nothing to guess.
	step, ok := totp.Check(e.secret, req.Code, now, 0)
	if !ok {
		return refuse(http.StatusForbidden, code2FACodeWrong)
	}
	// A code made, or a factor needed, since the secret was asked for holds
	// as it would have then.
	if e.code == "" && !e.fresh {
		needs, err := s.needsSetupCode(r.Context(), p, u)
		if err != nil {
			return userFail(err)
		}
		if needs {
			delete(s.enrolments, u.ID)
			return refuse(http.StatusForbidden, code2FASetupCodeNeeded)
		}
	}
	var codes []string
	if e.code == "" {
		codes, err = st.SetFactor(r.Context(), u.ID, e.secret, step)
	} else {
		codes, err = st.SetFactorWithCode(r.Context(), u.ID, e.secret, step, e.code)
	}
	if errors.Is(err, store.ErrCodeSpent) {
		delete(s.enrolments, u.ID)
		return refuse(http.StatusForbidden, code2FASetupCodeWrong)
	}
	if errors.Is(err, store.ErrHasFactor) {
		delete(s.enrolments, u.ID)
		return refuse(http.StatusConflict, code2FAExists)
	}
	if err != nil {
		return userFail(err)
	}
	// The factor is stored: what follows is done, and the codes answered,
	// whether or not the client still waits.
	ctx := context.WithoutCancel(r.Context())
	s.codeEntered(r, s.askNow())
	delete(s.enrolments, u.ID)
	s.logins.dropProofs(u.ID)
	if p.token.Kind == store.TokenSession {
		if err := st.MarkTokenFactor(ctx, p.token.ID); err != nil {
			s.log.Warn("api: the session not marked as having passed the second factor", "user", u.Name, "error", err)
		}
		s.streamNudge.nudge()
	}
	answer := s.factorStored(ctx, u, p.token.ID, req.EndOthers, s.clientIP(r))
	answer["recovery_codes"] = codes
	auditSubject(r, userSubject(u))
	s.log.Info("second factor turned on", "user", u.Name, "others_ended", req.EndOthers, "remote", s.clientIP(r))
	s.tellFactor(u.ID, factorOn, toldBy{cause: causeSession, from: s.clientIP(r), actor: u.Name, viaKey: keyActs(principalOf(r))}, nil)
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// asksEnrolment asks for the password where the user has another than the
// one the waiting secret of the caller's token was asked with: a change of
// the password ends what a mark or a proof of the old one started. The
// secret waits meanwhile, for the request sent again with a proof. Called
// without factorMu, which the ask does not take.
func (s *Server) asksEnrolment(r *http.Request, st *store.Store, user int64) error {
	s.factorMu.Lock()
	e, ok := s.enrolments[user]
	s.factorMu.Unlock()
	if !ok || e.password == nil || e.token != principalOf(r).token.ID || !s.askNow().Before(e.expires) {
		return nil // nothing waits for this caller: refused below
	}
	stands, err := st.PasswordStands(r.Context(), user, *e.password)
	if err != nil {
		return userFail(err)
	}
	if stands {
		return nil
	}
	return s.asks(r, askGive)
}

// passwordUpgraded takes what was asked with the password of the state
// from to that of to, the same password with its stored record upgraded:
// every session's mark and every waiting enrolment.
func (s *Server) passwordUpgraded(from, to store.PasswordState) {
	s.marks.followAll(from, to)
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	for id, e := range s.enrolments {
		if e.password != nil && *e.password == from {
			e.password = &to
			s.enrolments[id] = e
		}
	}
}

// ownChange is what a change of one's own factor takes (D90-C): a
// session, never an API key used directly, with the password entered on it
// as for turning the factor on (D78-B), which the password's dialog asks
// for with a code of the factor. A sign-in through a provider satisfies it
// too. A user without a factor, or with one that cannot be read, is told
// so first, so that no password is spent on it.
func (s *Server) ownChange(r *http.Request, u store.User) error {
	if principalOf(r).token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, code2FAOwnSession)
	}
	f, ok, err := s.opts.Store.Factor(r.Context(), u.ID)
	switch {
	case err != nil:
		return userFail(err)
	case !ok:
		return refuse(http.StatusNotFound, code2FANone)
	case f.SecretLost:
		return refuse(http.StatusForbidden, code2FAFactorLost)
	}
	return s.asks(r, askGive)
}

// deleteSecondFactor handles DELETE /api/v1/users/{name}/second-factor:
// one's own is turned off from a session asked for the password
// (ownChange), no body read (D90-C); another's is reset
// (resetSecondFactor).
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
	typed, err := optionalCode(r)
	if err != nil {
		return err
	}
	if err := s.ownChange(r, u); err != nil {
		return err
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	if err := s.freshCodeOr(w, r, u, typed); err != nil {
		return err
	}
	err = st.DropFactor(context.WithoutCancel(r.Context()), u.ID, false)
	if errors.Is(err, store.ErrNoFactor) {
		return refuse(http.StatusNotFound, code2FANone)
	}
	if err != nil {
		return userFail(err)
	}
	s.streamNudge.nudge() // every session of the user lost its mark
	auditSubject(r, userSubject(u))
	s.log.Info("second factor turned off", "user", u.Name, "remote", s.clientIP(r))
	s.tellFactor(u.ID, factorOff, toldBy{cause: causeSession, from: s.clientIP(r), actor: u.Name, viaKey: keyActs(principalOf(r))}, nil)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// resetSecondFactor takes another user's factor away and ends that user's
// sessions; its API keys stay (D25-A, D84-A), unless the request asks
// with ?revoke_keys=1 for them to go too (D99-A). The answer holds the
// one-time code the user then signs in with, beside the password (AP
// SecondFactor v1.12, Block 14, D96-B). A warning in the log says so,
// which the user is told of until it is settled (D88-C, D94-C). It is
// for whoever mayReset lets, asked for the password; the command line on
// the box does it too (massimo user totp <name> off).
func (s *Server) resetSecondFactor(w http.ResponseWriter, r *http.Request, st *store.Store, u store.User, a access) error {
	if err := s.mayReset(r, u, a); err != nil {
		return err
	}
	var revoke bool
	switch r.URL.Query().Get("revoke_keys") {
	case "", "0":
	case "1":
		revoke = true
	default:
		return fail(http.StatusBadRequest, "revoke_keys is 1 or 0")
	}
	if _, has, err := st.Factor(r.Context(), u.ID); err != nil {
		return userFail(err)
	} else if !has {
		return refuse(http.StatusNotFound, code2FANone)
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	auditAction(r, actionFactorReset)
	p := principalOf(r)
	values := map[string]any{"by": p.user.Name}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	// read before the reset ends the sessions, and their subscriptions with
	// them (D88-A)
	tellSessions := s.partingPush(r.Context(), u.ID, factorReset, values)
	code, c, err := st.ResetFactor(r.Context(), u.ID)
	if errors.Is(err, store.ErrNoFactor) {
		return refuse(http.StatusNotFound, code2FANone)
	}
	if err != nil {
		return userFail(err)
	}
	delete(s.enrolments, u.ID)
	auditSubject(r, userSubject(u))
	s.logFactorReset(u.Name, p.user, s.clientIP(r))
	tellSessions()
	s.tellFactor(u.ID, factorReset, toldBy{cause: causeAdminReset, from: s.clientIP(r), actor: actorName(p), viaKey: keyActs(p)}, values)
	answer := codeAnswer(code, c)
	answer["ok"] = true
	if revoke {
		// The factor is reset and the code exists whatever comes of this:
		// the answer shows the code, and says where the keys stayed.
		revoked, err := s.revokeKeys(r, st, u)
		if err != nil {
			s.log.Error("api: the keys not revoked with a reset", "user", u.Name, "error", err)
			answer["revoke_failed"] = true
		} else {
			answer["revoked"] = revoked
		}
	}
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// renewRecovery handles POST /api/v1/users/{name}/second-factor/recovery:
// from a session asked for the password (ownChange), ten new recovery
// codes in place of the old ones, shown once, no body read (D90-C).
func (s *Server) renewRecovery(w http.ResponseWriter, r *http.Request) error {
	st, u, err := s.ownSecondFactor(r)
	if err != nil {
		return err
	}
	typed, err := optionalCode(r)
	if err != nil {
		return err
	}
	if err := s.ownChange(r, u); err != nil {
		return err
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	if err := s.freshCodeOr(w, r, u, typed); err != nil {
		return err
	}
	codes, err := st.RenewRecovery(context.WithoutCancel(r.Context()), u.ID)
	switch {
	case errors.Is(err, store.ErrNoFactor):
		return refuse(http.StatusNotFound, code2FANone)
	case errors.Is(err, store.ErrFactorLost):
		return refuse(http.StatusForbidden, code2FAFactorLost)
	case err != nil:
		return userFail(err)
	}
	auditSubject(r, userSubject(u))
	s.log.Info("recovery codes renewed", "user", u.Name, "remote", s.clientIP(r))
	s.tellFactor(u.ID, factorRenewed, toldBy{cause: causeSession, from: s.clientIP(r), actor: u.Name, viaKey: keyActs(principalOf(r))}, nil)
	writeJSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
	return nil
}
