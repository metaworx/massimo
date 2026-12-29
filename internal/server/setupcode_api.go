// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The one-time codes through the API (docs/api-v1.md, "One-time codes"; AP
// SecondFactor v1.12, Block 14): a reset of a second factor gives one, and
// whoever manages the users makes one for another user. Nobody makes their
// own here: a limited session that could would unlock itself with the
// password alone. The code itself leaves the server in the one answer that
// made it: no log line, audit row, command row, event or push carries it.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/store"
)

// mayReset refuses what takes another user's second factor away, or gives
// one a code, to all but whoever may set that user's password, which is
// users, passwords, or guests for a guest it reaches, each held to the rank
// rule (AP SecondFactor v1.20, Block 31; AP Dropdowns D57-C), signed in and
// not limited: an API key used directly never does it, one switched to
// manage users neither, nor does an open server or a call through an
// integration (D79-A, Dropdowns.D61-A).
func (s *Server) mayReset(r *http.Request, u store.User, a access) error {
	p := principalOf(r)
	if p.limited {
		return refuse(http.StatusForbidden, code2FAFullSession)
	}
	if !a.maySetPassword(u) {
		return a.manageFail(u, "passwords")
	}
	return signedInOnly(p)
}

// signedInOnly refuses what makes a one-time code, or resets a factor, to a
// limited session and to anything but a signed-in session of a user: an API
// key used directly, an integration's call and an open server.
func signedInOnly(p *principal) error {
	switch {
	case p.limited:
		return refuse(http.StatusForbidden, code2FAFullSession)
	case !p.named() || p.throughIntegration() || p.token.Kind != store.TokenSession:
		return refuse(http.StatusForbidden, code2FAResetSession)
	}
	return nil
}

// mayGivePasswordCode refuses a one-time code in place of u's password to
// all but whoever may set that password, signed in and not limited (AP
// SecondFactor v1.12, Block 23). An integration's user signs in by neither.
func (s *Server) mayGivePasswordCode(r *http.Request, u store.User, a access) error {
	p := principalOf(r)
	if p.limited {
		return refuse(http.StatusForbidden, code2FAFullSession)
	}
	if !a.maySetPassword(u) {
		return a.manageFail(u, "passwords")
	}
	if err := noWayIn(u); err != nil {
		return err
	}
	return signedInOnly(p)
}

// codeAnswer is the answer that shows a code, once.
func codeAnswer(code string, c store.SetupCode) map[string]any {
	return map[string]any{"setup_code": code, "setup_code_expires_at": c.ExpiresAt.UTC().Truncate(time.Second)}
}

// factorCodeRequest is the optional body of POST
// /api/v1/users/{name}/second-factor/code.
type factorCodeRequest struct {
	// ReplacesPassword gives the code in place of the password, which goes.
	ReplacesPassword bool `json:"replaces_password"`
	// Life is how long the code is good for, in seconds (codeLife).
	Life *int64 `json:"life"`
}

// codeLife is the life a request asks of a one-time code, in seconds; zero,
// the store's SetupCodeLife, where it asks none (AP Apartments v1.6, D40-A).
func codeLife(seconds *int64) (time.Duration, error) {
	if seconds == nil {
		return 0, nil
	}
	min, max := int64(store.SetupCodeMinLife/time.Second), int64(store.SetupCodeMaxLife/time.Second)
	if *seconds < min || *seconds > max {
		return 0, refuse(http.StatusBadRequest, codeCodeLifeBad, min, max)
	}
	return time.Duration(*seconds) * time.Second, nil
}

// postFactorCode handles POST /api/v1/users/{name}/second-factor/code: a
// new one-time code for another user, in place of any it had, from whoever
// may reset a factor (mayReset: whoever may set the password), asked for the
// password. A user with a
// factor has one only in place of a password: 409 2fa_exists. With
// replaces_password the password goes and the user's sessions end, and
// whoever may set that password may do it (mayGivePasswordCode).
func (s *Server) postFactorCode(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	var req factorCodeRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	life, err := codeLife(req.Life)
	if err != nil {
		return err
	}
	// whoever may set the password may make the plain code too (Block 31)
	may := s.mayReset
	if req.ReplacesPassword {
		may = s.mayGivePasswordCode
	}
	u, a, err := s.targetUser(r, st, true, needPassword)
	if err != nil {
		return err
	}
	auditTarget(r, "user:"+u.Name)
	if a.self {
		return refuse(http.StatusForbidden, code2FACodeNotOwn)
	}
	if err := may(r, u, a); err != nil {
		return err
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	ctx := r.Context()
	p := principalOf(r)
	by := map[string]any{"by": p.user.Name}
	var code string
	var c store.SetupCode
	told := func() {}
	if req.ReplacesPassword {
		// Read before the sessions end, which takes what they subscribed.
		told = s.partingPush(ctx, u.ID, factorCode, by)
		code, c, err = st.GivePasswordCode(ctx, u.ID, p.user.ID, life)
	} else {
		code, c, err = st.MakeSetupCode(ctx, u.ID, store.SetupCodeUse{Life: life})
	}
	if errors.Is(err, store.ErrHasFactor) {
		return refuse(http.StatusConflict, code2FAExists)
	}
	if err != nil {
		return userFail(err)
	}
	if req.ReplacesPassword {
		s.logins.dropProofs(u.ID) // of the password that went
		s.noteWayIn(ctx)
		told()
	}
	auditSubject(r, userSubject(u))
	s.log.Info("one-time code made", "user", u.Name, "by", p.user.Name, "remote", s.clientIP(r))
	cause := causeReplacesCode
	if req.ReplacesPassword {
		cause = causeReplacesPass
	}
	s.tellFactor(u.ID, factorCode, toldBy{cause: cause, from: s.clientIP(r), actor: actorName(p), viaKey: keyActs(p)}, by)
	s.tellOwnersOfOwner(r, u.ID)
	out := codeAnswer(code, c)
	// A guest's new code in place of the password is shown as an invitation
	// is, with the links and the QR code.
	if req.ReplacesPassword && u.GuestRole {
		s.invitationLinksOf(applink.ByCode(code), u.Name).into(out)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// revokeKeys revokes the user's API keys with a reset that asks for it
// (?revoke_keys=1), the settings file's key excepted, and writes a row of
// the audit for each one ended.
func (s *Server) revokeKeys(r *http.Request, st *store.Store, u store.User) ([]map[string]any, error) {
	ctx := context.WithoutCancel(r.Context())
	ended, err := st.RevokeKeys(ctx, u.ID)
	if err != nil {
		return nil, userFail(err)
	}
	p := principalOf(r)
	out := []map[string]any{}
	for _, k := range ended {
		s.forgetMarks(k.ID)
		detail, _ := json.Marshal(map[string]any{"user": u.Name, "with": actionFactorReset})
		e := store.AuditEntry{Time: time.Now(), Remote: s.clientIP(r), Action: "token.revoke", Target: "token:" + strconv.FormatInt(k.ID, 10),
			Detail: detail, Result: store.ResultOK, EffectiveUserID: p.user.ID, RealUserID: p.realUserID(), TokenID: p.token.ID}
		if _, err := st.Audit(ctx, e); err != nil {
			s.log.Error("api: audit row not written", "action", e.Action, "error", err)
		}
		s.log.Info("token revoked", "token", k.ID, "kind", store.TokenAPI, "with", actionFactorReset, "remote", s.clientIP(r))
		out = append(out, map[string]any{"id": k.ID, "label": k.Label})
	}
	return out, nil
}
