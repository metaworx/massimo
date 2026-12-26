// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The second factor at a sign-in through a provider (docs/api-v1.md,
// "Sign-in through OpenID Connect"; AP SecondFactor v1.12, Block 24).
//
//	PUT /api/v1/users/{name}/second-factor/provider   {required, code}
//
// A provider's sign-in gives a session as it is, unless the user chose
// otherwise (D100-C, D104-C). Where they did, it gives a pending step as a
// password does: the factor's code, or after a reset the one-time code and
// what follows it. A key's sign-in is not touched.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"go.metaworx.ch/massimo/internal/store"
)

// unlessProviderHeld runs give while nothing keeps a provider's sign-in of
// the user userID from a session, and says else what does: only where the
// user chose it, their factor, or after a reset of it the one-time code.
// It holds factorMu, as unlessHeld does.
func (s *Server) unlessProviderHeld(ctx context.Context, userID int64, give func()) (heldBy, error) {
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	st := s.opts.Store
	asked, err := st.ProviderFactor(ctx, userID)
	if err != nil {
		return heldByNothing, err
	}
	if asked {
		if _, has, err := st.Factor(ctx, userID); err != nil {
			return heldByNothing, err
		} else if has {
			return heldByFactor, nil
		}
		// An expired or void code holds the sign-in as a good one does.
		c, has, err := st.SetupCodeOf(ctx, userID)
		if err != nil {
			return heldByNothing, err
		}
		if has && (c.AtSignIn || c.ReplacesPassword) {
			return heldByCode, nil
		}
	}
	give()
	return heldByNothing, nil
}

// askAtProvider answers a provider's sign-in of u that held keeps from a
// session with the pending step that asks for it, counted against the name
// and the address as a password's step is, until it passes.
func (s *Server) askAtProvider(w http.ResponseWriter, r *http.Request, u store.User, in signIn, label string, held heldBy) error {
	ip := s.clientIP(r)
	addrKey, userKey := store.LockoutAddr(ip), store.LockoutUser(u.Name)
	if err := s.lockedOut(w, r.Context(), addrKey, userKey); err != nil {
		return err
	}
	in.label, in.attempt = label, &pendingLogin{name: u.Name, ip: ip, addrKey: addrKey, userKey: userKey}
	if held == heldByCode {
		return s.askOneTimeCode(w, r, u, in)
	}
	return s.askSecond(w, r, u, in)
}

// providerFactorRequest is the body of PUT
// /api/v1/users/{name}/second-factor/provider.
type providerFactorRequest struct {
	Required *bool  `json:"required"`
	Code     string `json:"code"`
}

// putProviderFactor handles PUT
// /api/v1/users/{name}/second-factor/provider: the user's own choice,
// whether their sign-in through a provider asks the second factor, from a
// signed-in session asked for the password. Switching it on takes a code of
// the factor, which marks the session: whoever holds the provider's account
// alone does not lock the user out with it, nor get a marked session.
// Switching it off takes a code of the last five minutes, or one in the
// request.
func (s *Server) putProviderFactor(w http.ResponseWriter, r *http.Request) error {
	st, u, err := s.ownSecondFactor(r)
	if err != nil {
		return err
	}
	var req providerFactorRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Required == nil {
		return fail(http.StatusBadRequest, "body must have \"required\"")
	}
	p := principalOf(r)
	if p.token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, code2FAOwnSession)
	}
	on := *req.Required
	ctx := r.Context()
	if on {
		f, has, err := st.Factor(ctx, u.ID)
		switch {
		case err != nil:
			return userFail(err)
		case !has:
			return refuse(http.StatusNotFound, code2FANone)
		case f.SecretLost:
			return refuse(http.StatusForbidden, code2FAFactorLost)
		case req.Code == "":
			return refuse(http.StatusForbidden, code2FACodeNeeded)
		}
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	if on {
		f, has, err := st.Factor(ctx, u.ID)
		if err != nil {
			return userFail(err)
		}
		if !has {
			return refuse(http.StatusNotFound, code2FANone)
		}
		if err := s.codeOfFactor(w, r, u, f, req.Code, s.wrongCode); err != nil {
			return err
		}
	}
	if !on {
		// Off takes what turning the factor off takes (D115-A), where
		// there is a factor to give a code of: after a reset there is none.
		if _, has, err := st.Factor(ctx, u.ID); err != nil {
			return userFail(err)
		} else if has {
			if err := s.freshCodeOr(w, r, u, req.Code); err != nil {
				return err
			}
		}
	}
	was, err := st.ProviderFactor(ctx, u.ID)
	if err != nil {
		return userFail(err)
	}
	err = st.SetProviderFactor(context.WithoutCancel(ctx), u.ID, on)
	if errors.Is(err, store.ErrNoFactor) {
		return refuse(http.StatusNotFound, code2FANone)
	}
	if err != nil {
		return userFail(err)
	}
	if on {
		if err := st.MarkTokenFactor(context.WithoutCancel(ctx), p.token.ID); err != nil {
			return userFail(err)
		}
		s.streamNudge.nudge()
	}
	if was != on {
		kind := noticeProviderFactorOff
		if on {
			kind = noticeProviderFactorOn
		}
		s.tellAccount(u.ID, kind, s.requestBy(r), nil)
	}
	auditSubject(r, userSubject(u))
	s.log.Info("second factor at the provider sign-in set", "user", u.Name, "required", on, "remote", s.clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "required": on})
	return nil
}
