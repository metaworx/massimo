// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A code of the second factor entered a moment ago (docs/api-v1.md,
// "Turning it off, and new recovery codes"; AP SecondFactor v1.12, Block
// 16, D90-D): turning one's factor off, new recovery codes and switching
// the factor off at the provider sign-in take a code of the last five
// minutes on the session, or one in the request. The marks are kept and
// forgotten as the password's are (asks.go). A code of the factor sets one,
// the app's or a recovery code: never a password alone, a provider's
// sign-in or a one-time code.

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// codeEntered notes a code of the factor entered at on the request's
// session; a key keeps nothing.
func (s *Server) codeEntered(r *http.Request, at time.Time) {
	if p := principalOf(r); p.named() && p.token.Kind == store.TokenSession {
		s.codeMarks.mark(p.token.ID, at, store.PasswordState{})
	}
}

// freshOn reports whether a code was entered on p's session within the
// last five minutes.
func (s *Server) freshOn(p *principal) bool {
	if !p.named() || p.token.Kind != store.TokenSession {
		return false
	}
	_, _, ok := s.codeMarks.until(p.token.ID, s.askNow())
	return ok
}

// codeFresh is freshOn of the request's caller.
func (s *Server) codeFresh(r *http.Request) bool { return s.freshOn(principalOf(r)) }

// forgetMarks forgets when a password and a code were last entered on the
// session id.
func (s *Server) forgetMarks(id int64) {
	s.marks.forget(id)
	s.codeMarks.forget(id)
}

// optionalCode reads the code of a body that may be left out.
func optionalCode(r *http.Request) (string, error) {
	var req struct {
		Code string `json:"code"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		return "", fail(http.StatusBadRequest, "the body, where there is one, has \"code\"")
	}
	return req.Code, nil
}

// freshCodeOr lets a change of u's factor pass where a code was entered on
// the session a moment ago, whatever is typed then (the password's question
// may have taken the same code just before, which does not pass twice), or
// with the code typed; else 403 2fa_code_needed. A wrong code counts, and is logged; the user is not told
// of it by a notification (D89-A). The caller holds factorMu.
func (s *Server) freshCodeOr(w http.ResponseWriter, r *http.Request, u store.User, typed string) error {
	if s.codeFresh(r) {
		return nil
	}
	if typed == "" {
		return refuse(http.StatusForbidden, code2FACodeNeeded)
	}
	f, has, err := s.opts.Store.Factor(r.Context(), u.ID)
	if err != nil {
		return userFail(err)
	}
	if !has {
		return refuse(http.StatusNotFound, code2FANone)
	}
	return s.codeOfFactor(w, r, u, f, typed, s.countWrongCode)
}
