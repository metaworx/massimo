// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Signing in with a one-time code in place of a password (docs/api-v1.md,
// "Signing in with a one-time code"; AP SecondFactor v1.12, Block 23): a
// new user's, or one given for a forgotten password.
//
//	POST /api/v1/login/code     {user, code}          → the first pending step
//	POST /api/v1/login/second   {pending, …}          → the next one, then the session
//
// A user with a factor is asked its code first (D112-A); then a new
// password, or a new one-time code to stay with; then, where the user needs
// a factor and has none, or had it reset, the step that sets one up.
// Nothing is spent or stored before the last step.
//
// The route is anyone's to call, so a failure there counts in the lockout
// alone and never against the code, or anybody could void the code of a
// user who has nothing else.

import (
	"encoding/json"
	"net/http"

	"go.metaworx.ch/massimo/internal/store"
)

// loginCodeRequest is the body of POST /api/v1/login/code.
type loginCodeRequest struct {
	User string `json:"user"`
	Code string `json:"code"`
	// Label names the session as Label of loginRequest does.
	Label string `json:"label,omitempty"`
}

// loginCode handles POST /api/v1/login/code: the right code of a user whose
// code stands in place of a password opens the sign-in. Every other case,
// the right code of a reset included, is one refusal.
func (s *Server) loginCode(w http.ResponseWriter, r *http.Request) error {
	if err := s.loginMode(r.Context()); err != nil {
		return err
	}
	var req loginCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.User == "" || req.Code == "" {
		return fail(http.StatusBadRequest, "body must have \"user\" and \"code\"")
	}
	ctx := r.Context()
	st := s.opts.Store
	name := store.NormalName(req.User)
	ip := s.clientIP(r)
	addrKey, userKey := store.LockoutAddr(ip), store.LockoutUser(name)
	auditTarget(r, "user:"+name)
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	if err := s.lockedOut(w, ctx, addrKey, userKey); err != nil {
		return err
	}
	u, known, err := st.User(ctx, name)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	// judged for a name nobody has too, so that the time taken does not say
	// which names there are
	c, right, _, err := st.JudgeSetupCode(ctx, u.ID, req.Code, false)
	if err != nil {
		return userFail(err)
	}
	if !known || !right || !c.ReplacesPassword {
		s.countFailure(ctx, userKey, addrKey, ip)
		auditAction(r, "login.failed")
		s.logSignIn("login_failed", name, 0, ip)
		return refuse(http.StatusForbidden, code2FASetupCodeWrong)
	}
	if err := mayOpen(u, s.askNow()); err != nil {
		return err
	}
	p := &pendingSecond{asks: asksPassword, code: c.UUID, byCode: true, fromReset: c.AtSignIn}
	var f store.Factor
	if u.HasFactor {
		var has bool
		if f, has, err = st.Factor(ctx, u.ID); err != nil || !has {
			return fail(http.StatusInternalServerError, "the second factor of %s: %v", name, err)
		}
		if f.SecretLost {
			s.log.Warn("api: a second factor does not open with this identity.key; reset it", "user", u.Name)
			return refuse(http.StatusForbidden, code2FAFactorLost)
		}
		p.asks = asksFactor
	}
	left, err := st.RecoveryLeft(ctx, u.ID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	// the code stands in the password's place: the user has none
	none := store.NoPassword
	in := signIn{by: byPassword, password: &none, label: sessionLabel(r, req.Label), attempt: &pendingLogin{name: name, ip: ip, addrKey: addrKey, userKey: userKey}}
	id, err := s.holdSecond(ctx, p, u, in)
	if err != nil {
		return err
	}
	if p.asks == asksFactor {
		writeJSON(w, http.StatusOK, map[string]any{"second": "code", "pending": id, "expires_at": p.expires, "recovery_left": left})
		return nil
	}
	writeJSON(w, http.StatusOK, s.passwordStep(r, id, p, u))
	return nil
}

// passwordStep is the answer of the step that asks the user u a new
// password, whichever sign-in reaches it: with the providers a user may
// link in its place, and for a guest with who invited it (invitationOf).
func (s *Server) passwordStep(r *http.Request, id string, p *pendingSecond, u store.User) map[string]any {
	providers, err := s.enabledProviders(r.Context())
	if err != nil {
		s.log.Warn("api: the providers for the password step not read", "user", u.Name, "error", err)
		providers = []map[string]string{}
	}
	out := map[string]any{"second": "password", "pending": id, "expires_at": p.expires, "providers": providers}
	if inv := s.invitationOf(r, u); inv != nil {
		out["invitation"] = inv
	}
	return out
}

// passPassword takes the answer to the step that asks a new password:
// new_code to stay with one-time codes, or a password, by the two halves of
// its registration or as it is, or an account at a provider
// (signin_provider.go). A request is answered and nothing kept.
// What follows is the step that sets a factor up, where the user has none
// and needs one or had it reset, and else the end of the sign-in. The
// caller holds factorMu.
func (s *Server) passPassword(r *http.Request, p *pendingSecond, u store.User, req loginSecondRequest) (secondPassed, error) {
	ctx := r.Context()
	st := s.opts.Store
	var none secondPassed
	switch {
	case req.Request != "":
		b, err := opaqueB64.DecodeString(req.Request)
		if err != nil {
			return none, fail(http.StatusBadRequest, "request: not base64url: %v", err)
		}
		resp, err := st.OpaqueRegistration(u.Name, b)
		if err != nil {
			return none, passwordFail(err)
		}
		return secondPassed{next: map[string]any{"response": opaqueB64.EncodeToString(resp), "ksf": store.OpaqueKSF}}, nil
	case req.Record != "":
		b, err := opaqueB64.DecodeString(req.Record)
		if err != nil {
			return none, fail(http.StatusBadRequest, "record: not base64url: %v", err)
		}
		pw, err := st.RecordPassword(b, req.KSF)
		if err != nil {
			return none, passwordFail(err)
		}
		p.password, p.keepCodes, p.identity = &pw, false, nil
	case req.Password != "":
		// A password sent as it is would not sign in where that is off.
		if !st.PasswordLogin(ctx) {
			return none, refuse(http.StatusForbidden, codeLoginPasswordOff)
		}
		if err := s.newPassword(r, req.Password, u.Name, u.DisplayName); err != nil {
			return none, err
		}
		pw, err := st.TypedPassword(ctx, req.Password)
		if err != nil {
			return none, passwordFail(err)
		}
		p.password, p.keepCodes, p.identity = &pw, false, nil
	case req.Provider != "":
		return s.startAtStep(r, p, req)
	case req.Resume:
		return secondPassed{next: s.stepAgain(r, req.Pending, p, u)}, nil
	case req.Confirm != "":
		a, prov, err := s.heldStepAccount(r, p, req.Confirm)
		if err != nil {
			return none, err
		}
		if !req.Link {
			next, err := s.accountAgain(r, req.Pending, p, u, a, prov)
			if err != nil {
				return none, err
			}
			return secondPassed{next: next}, nil
		}
		p.password, p.keepCodes, p.identity, p.account = nil, false, a, nil
	case req.NewCode:
		p.password, p.keepCodes, p.identity = nil, true, nil
	default:
		return none, fail(http.StatusBadRequest, "this step does not take that answer")
	}
	setup := p.fromReset && !u.HasFactor
	if !setup && !u.HasFactor {
		needs, err := s.userNeedsFactor(ctx, u)
		if err != nil {
			return none, fail(http.StatusInternalServerError, "%v", err)
		}
		setup = needs
	}
	if !setup {
		return s.endCodeSignIn(r, p, u, req, store.CodeSignIn{})
	}
	secret, next, err := s.newSecret(u)
	if err != nil {
		return none, err
	}
	p.asks, p.setup, p.tries = asksSetup, secret, 0
	next["second"], next["pending"], next["expires_at"] = "enrol", req.Pending, p.expires
	if p.fromReset {
		if reset := s.openReset(ctx, u); reset != nil {
			next["reset"] = reset
		}
	}
	return secondPassed{next: next}, nil
}
