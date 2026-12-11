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
	"net/http"
	"strconv"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// mayReset refuses what takes another user's second factor away, or gives
// one a code, to all but a holder of users who outranks the user, signed in
// and not limited: an API key used directly never does it, one switched to
// manage users neither, nor does an open server or a call through an
// integration (D79-A).
func (s *Server) mayReset(r *http.Request, u store.User, a access) error {
	p := principalOf(r)
	if p.limited {
		return refuse(http.StatusForbidden, code2FAFullSession)
	}
	if !a.all {
		return refuseCapability(a.p, "users", refuse(http.StatusForbidden, codeCapabilityRequired, "users"))
	}
	if !a.ranks(u.Role) {
		return a.rankFail(u.Role, "users")
	}
	if !p.named() || p.throughIntegration() || p.token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, code2FAResetSession)
	}
	return nil
}

// codeAnswer is the answer that shows a code, once.
func codeAnswer(code string, c store.SetupCode) map[string]any {
	return map[string]any{"setup_code": code, "setup_code_expires_at": c.ExpiresAt.UTC().Truncate(time.Second)}
}

// postFactorCode handles POST /api/v1/users/{name}/second-factor/code: a
// new one-time code for another user, in place of any it had, from whoever
// may reset a factor (mayReset), asked for the password. A user with a
// factor has one only in place of a password: 409 2fa_exists. No body is
// read.
func (s *Server) postFactorCode(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true)
	if err != nil {
		return err
	}
	auditTarget(r, "user:"+u.Name)
	if a.self {
		return refuse(http.StatusForbidden, code2FACodeNotOwn)
	}
	if err := s.mayReset(r, u, a); err != nil {
		return err
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	code, c, err := st.MakeSetupCode(r.Context(), u.ID, store.SetupCodeUse{})
	if errors.Is(err, store.ErrHasFactor) {
		return refuse(http.StatusConflict, code2FAExists)
	}
	if err != nil {
		return userFail(err)
	}
	p := principalOf(r)
	auditSubject(r, userSubject(u))
	s.log.Info("one-time code made", "user", u.Name, "by", p.user.Name, "remote", s.clientIP(r))
	s.tellFactor(u.ID, factorCode, map[string]any{"by": p.user.Name})
	writeJSON(w, http.StatusOK, codeAnswer(code, c))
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
		s.marks.forget(k.ID)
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
