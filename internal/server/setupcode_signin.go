// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The sign-in's steps with a one-time code (docs/api-v1.md, "The second
// step"; AP SecondFactor v1.12, Block 21). After a reset of the factor the
// password alone signs nobody in: it gives a step that asks the one-time
// code (D96-B), and the right one turns it into a step that sets a factor
// up, with the reset it follows (D94-E). A first sign-in that needs a
// factor gets that step without a code (freeFirstSetup). Skip takes a new
// one-time code for later, which the next sign-in after a reset asks again
// (D103-A). The code is spent only where the last step succeeds, with the
// factor or the next code and the session, in one transaction of the
// store: of several sign-ins opened with one code, the first to end gets a
// session. A code that a manager made for another reason holds nobody up
// here (D105-C).

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/totp"
)

// freeFirstSetup reports whether a password sign-in of u sets a second
// factor up without a one-time code: u has none and needs one, has never
// signed in, no code was ever made for it and no password of its removed
// (users.factor_begun). This is D116 of AP
// SecondFactor, built as its option A until the owner answers it; under B
// this function and its one use go, and such a sign-in gets a session,
// limited as any other without a factor.
func (s *Server) freeFirstSetup(ctx context.Context, u store.User) (bool, error) {
	if u.HasFactor || !u.LastLoginAt.IsZero() {
		return false, nil
	}
	if begun, err := s.opts.Store.FactorBegun(ctx, u.ID); err != nil || begun {
		return false, err
	}
	return s.userNeedsFactor(ctx, u)
}

// heldBy is what keeps a password alone from a session.
type heldBy int

const (
	heldByNothing heldBy = iota
	// heldByFactor is a second factor, whose code is asked.
	heldByFactor
	// heldByCode is a reset of the factor, whose one-time code is asked.
	heldByCode
	// heldWithoutPassword is a code that has taken the password's place
	// since the password was checked.
	heldWithoutPassword
)

// unlessHeld runs give while nothing keeps the password of the user userID
// from a session, and says else what does. It holds factorMu, as the
// enrolment, the reset and the making of a code do, so that a sign-in that
// read the user before one of them and ends after it gives nothing.
func (s *Server) unlessHeld(ctx context.Context, userID int64, give func()) (heldBy, error) {
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	st := s.opts.Store
	if _, has, err := st.Factor(ctx, userID); err != nil {
		return heldByNothing, err
	} else if has {
		return heldByFactor, nil
	}
	c, has, err := st.SetupCodeOf(ctx, userID)
	switch {
	case err != nil:
		return heldByNothing, err
	case has && c.ReplacesPassword:
		return heldWithoutPassword, nil
	case has && c.AtSignIn:
		// An expired or void code holds the sign-in as a good one does.
		return heldByCode, nil
	}
	give()
	return heldByNothing, nil
}

// askOneTimeCode answers a password sign-in by the user u, whose factor
// was reset, with the pending step that asks the one-time code: no session,
// and nothing cleared.
func (s *Server) askOneTimeCode(w http.ResponseWriter, r *http.Request, u store.User, in signIn) error {
	p := &pendingSecond{asks: asksOneTimeCode}
	id, err := s.holdSecond(r.Context(), p, u, in)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"second": "setup_code", "pending": id, "expires_at": p.expires})
	return nil
}

// passOneTimeCode judges the one-time code of a pending step that waits for
// one. The right one turns the step into one that sets a factor up, and
// spends nothing. A wrong one counts as wrongOneTimeCode says, and the
// third spends the step. The caller holds factorMu.
func (s *Server) passOneTimeCode(r *http.Request, p *pendingSecond, u store.User, req loginSecondRequest) (secondPassed, error) {
	ctx := r.Context()
	c, ok, failures, err := s.opts.Store.JudgeSetupCode(ctx, u.ID, req.Code, true)
	if err != nil {
		return secondPassed{}, userFail(err)
	}
	if !ok {
		auditAction(r, "login.failed")
		s.tried(req.Pending, p, s.wrongOneTimeCode(ctx, u, s.clientIP(r), failures))
		return secondPassed{}, refuse(http.StatusForbidden, code2FASetupCodeWrong)
	}
	if c.ReplacesPassword {
		// Only a provider's sign-in asks such a code here; as at the
		// sign-in with it, the password is next (D112-A).
		p.asks, p.code, p.byCode, p.fromReset, p.tries = asksPassword, c.UUID, true, c.AtSignIn, 0
		return secondPassed{next: s.passwordStep(r, req.Pending, p, u)}, nil
	}
	secret, next, err := s.newSecret(u)
	if err != nil {
		return secondPassed{}, err
	}
	p.asks, p.setup, p.code, p.tries = asksSetup, secret, c.UUID, 0
	next["second"], next["pending"], next["expires_at"] = "enrol", req.Pending, p.expires
	if reset := s.openReset(ctx, u); reset != nil {
		next["reset"] = reset
	}
	return secondPassed{next: next}, nil
}

// openReset is the newest reset of u's second factor since u last set one
// up, as the step that sets a new one up shows it: when, and by whom, absent
// for the server's command line (D94-E; AP SecondFactor v1.20, Block 32:
// settled or not, since the finding is the audit's to settle). nil for none,
// and where the log cannot be read.
func (s *Server) openReset(ctx context.Context, u store.User) map[string]any {
	resets := s.factorResetsOf(ctx, u)
	if len(resets) == 0 {
		return nil
	}
	out := map[string]any{"time": resets[0].Time}
	if resets[0].By != "" {
		out["by"] = resets[0].By
	}
	return out
}

// wrongOneTimeCode is what follows a wrong one-time code of the user u, as
// a wrong code of a factor: it counts toward the lockout, is a failed
// sign-in in the log with the step setup_code, and the user is told.
// failures is the code's count with it, 0 where nothing was counted
// against one; the one that makes the code void is logged. It returns the
// keys it locked out.
func (s *Server) wrongOneTimeCode(ctx context.Context, u store.User, ip string, failures int) []string {
	s.tellFactor(u.ID, factorWrongCode, toldBy{cause: causeWrongCode, from: ip}, map[string]any{"address": ip})
	locked := s.countFailure(ctx, store.LockoutUser(u.Name), store.LockoutAddr(ip), ip)
	s.logWrongCode(u.Name, ip, "setup_code")
	if failures == store.FactorMaxFailures {
		s.log.Warn("api: too many wrong one-time codes in a row; the code is void", "user", u.Name, "failures", failures)
	}
	return locked
}

// finishSetup ends a pending step that sets a factor up: the first code of
// its secret stores the factor, or skip makes the next one-time code, and
// the sign-in ends (endCodeSignIn). A wrong first code counts nowhere and
// spends nothing, being a code of a secret the caller was just given, as in
// My profile. The caller holds factorMu.
func (s *Server) finishSetup(r *http.Request, p *pendingSecond, u store.User, req loginSecondRequest) (secondPassed, error) {
	in := store.CodeSignIn{Skip: req.Skip}
	if !req.Skip {
		step, ok := totp.Check(p.setup, req.Code, s.askNow(), 0)
		if !ok {
			return secondPassed{}, refuse(http.StatusForbidden, code2FACodeWrong)
		}
		in.Secret, in.Step = p.setup, step
	}
	return s.endCodeSignIn(r, p, u, req, in)
}

// endCodeSignIn is the last step of a sign-in that sets a factor up, skips
// that, or came with a code in place of the password: the code that opened
// it is spent, a provider's account is linked where one was confirmed, what
// in says is stored and the session made, all or nothing
// (store.FinishCodeSignIn). The session is marked where a factor was given
// or set up, or a code was entered beside the password after a reset
// (D96-B). It is not marked where the code stood in place of the password
// (D113-C), which asks the user for the next code or a factor to unlock it,
// nor where a first sign-in by password skips. A step whose code serves no
// longer ends. The caller holds factorMu.
func (s *Server) endCodeSignIn(r *http.Request, p *pendingSecond, u store.User, req loginSecondRequest, in store.CodeSignIn) (secondPassed, error) {
	var none secondPassed
	in.UserID, in.Code, in.Label = u.ID, p.code, p.label
	in.Password, in.KeepCodes = p.password, p.keepCodes
	in.Expect = p.state
	if a := p.identity; a != nil {
		in.Identity = &store.IdentityLink{ProviderID: a.providerID, Subject: a.subject, Details: a.details}
	}
	in.Expires = time.Now().Add(SessionLifetime)
	in.Passed = in.Secret != nil || p.factorCode || p.code != "" && !p.byCode
	// Nothing is stored for a user who gets no session, and so would never
	// see what the answer shows once.
	if err := mayOpen(u, s.askNow()); err != nil {
		return none, err
	}
	ctx := r.Context()
	if h := s.opts.signInChecked; h != nil && p.state != nil {
		h(u.Name)
	}
	// an account linked in place of another at its provider takes that
	// one's address (AP Mail): its notices go once the step is written
	dropped := func(toldBy) {}
	if in.Identity != nil {
		dropped = s.watchProviderAddresses(ctx)
	}
	done, err := s.opts.Store.FinishCodeSignIn(ctx, in)
	switch {
	case errors.Is(err, store.ErrPasswordChanged):
		// A new password since the sign-in began, whoever stored it: the
		// step is gone, as one found so before its code is judged.
		s.logins.endSecond(req.Pending)
		return none, refuse(http.StatusUnauthorized, code2FANotStarted)
	case errors.Is(err, store.ErrCodeSpent) && p.code != "":
		s.logins.endSecond(req.Pending)
		return none, refuse(http.StatusForbidden, code2FASetupCodeWrong)
	case errors.Is(err, store.ErrCodeSpent), errors.Is(err, store.ErrHasFactor):
		s.logins.endSecond(req.Pending)
		return none, refuse(http.StatusUnauthorized, code2FANotStarted)
	case errors.Is(err, store.ErrIdentityTaken):
		// Nothing was written: the step asks its password again, to be
		// answered another way.
		p.asks, p.identity, p.tries = asksPassword, nil, 0
		return none, refuse(http.StatusConflict, codeIdentityTaken)
	case errors.Is(err, store.ErrNoProvider):
		key := p.identity.provider
		p.asks, p.identity, p.tries = asksPassword, nil, 0
		return none, refuse(http.StatusNotFound, codeProviderUnknown, key)
	case err != nil:
		return none, userFail(err)
	}
	s.logins.endSecond(req.Pending)
	p.factorCode = p.factorCode || in.Secret != nil
	ip := s.clientIP(r)
	// Rows and lines of their own say what was made, by its user; the
	// request's row stays the sign-in's.
	if in.Password != nil {
		hadPassword := u.HasPassword
		s.noteWayIn(ctx)
		s.auditBeside(r, "user.update", u)
		s.log.Info("password set", "user", u.Name, "by_self", true, "remote", ip)
		s.tellPassword(u.ID, hadPassword, true, toldBy{cause: causeSignIn, from: ip, actor: u.Name})
		// The session is made for the user as the password left it.
		if again, ok, err := s.opts.Store.User(ctx, u.Name); err == nil && ok {
			u = again
		}
	}
	if a := p.identity; a != nil {
		s.noteWayIn(ctx)
		s.auditBeside(r, "identity.link", u, identitySubject(done.Linked, u))
		s.log.Info("account linked", "provider", a.provider, "user", u.Name, "remote", ip)
		by := toldBy{cause: causeSignIn, from: ip, actor: u.Name}
		dropped(by)
		s.wakeMail()
		s.tellAccount(u.ID, noticeAccountLinked, by, map[string]string{"provider": done.Linked.Provider})
	}
	if done.Code != "" {
		s.auditBeside(r, "second_factor.code", u)
		s.log.Info("one-time code made", "user", u.Name, "by", u.Name, "at", "sign-in", "remote", ip)
	}
	if in.Secret != nil {
		delete(s.enrolments, u.ID)
		s.logins.dropProofs(u.ID) // given without a code (D86-A)
		s.auditBeside(r, "second_factor.on", u)
		s.log.Info("second factor turned on", "user", u.Name, "at", "sign-in", "others_ended", req.EndOthers, "remote", ip)
		s.tellFactor(u.ID, factorOn, toldBy{cause: causeSignIn, from: ip, actor: u.Name}, nil)
	}
	second := p.passedBy
	switch {
	case in.Skip:
		second = "skip"
	case in.Secret != nil:
		second = "setup"
	}
	return secondPassed{p: p, u: u, made: &done, second: second}, nil
}
