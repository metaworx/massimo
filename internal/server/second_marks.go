// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The capabilities that need a second factor (docs/api-v1.md, "Needing a
// second factor"; AP SecondFactor v1.12, Block 13, D98-C), marked once for
// all roles. A user needs a factor where what their role holds, includes
// counted, has a marked capability. A session is marked
// (store.Token.Factor) once it has given a second factor.
//
// A session is limited where it is a session without a parent key, its
// mark is none and its user needs a factor: the marked capabilities are
// off in it (limit), and every check that asks a principal what it holds
// answers so, its event streams and push subscriptions too. An API key, a
// key's session, an integration's call, the settings file's key, an open
// server and a server without a store are never limited (D99-A).
//
// Only capabilities one has are added to a role or an integration
// (grant_own.go, D108-C), so a limited session gives no marked one.
//
// Every refusal of a missing capability is made by refuseCapability, so
// that one a second factor would lift says so, and the client asks for it.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"go.metaworx.ch/massimo/internal/store"
)

// markedCapabilities is the set of the capabilities that need a second
// factor.
func (s *Server) markedCapabilities(ctx context.Context) (map[string]bool, error) {
	list, err := s.opts.Store.SecondFactorCapabilities(ctx)
	if err != nil {
		return nil, err
	}
	return setOf(list), nil
}

// anyMarked reports whether one of caps, what they include counted, is in
// marked.
func anyMarked(marked map[string]bool, caps []string) bool {
	if len(marked) == 0 {
		return false
	}
	return slices.ContainsFunc(heldCaps(setOf(caps), nil), func(c string) bool { return marked[c] })
}

// needsFactor reports whether the users of the role need a second factor:
// what the role holds now, includes counted, has a marked capability. The
// owner holds every one; a scoped user's is asked of its role's whole set
// all the same, its scope being able to end (fails closed; AP Apartments
// v1.4, Block 9); a disabled role none, and a capability disabled
// for every role needs nothing. The role integration's users sign in by no
// password and get no session, so they need none.
func (s *Server) needsFactor(ctx context.Context, role string) (bool, error) {
	if role == store.RoleIntegration {
		return false, nil
	}
	marked, err := s.markedCapabilities(ctx)
	if err != nil || len(marked) == 0 {
		return false, err
	}
	caps, off, _, err := s.opts.Store.Effective(ctx, role, capabilities)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(heldCaps(setOf(caps), setOf(off)), func(c string) bool { return marked[c] }), nil
}

// userNeedsFactor is needsFactor of a regular user's role; an
// integration's user needs none.
func (s *Server) userNeedsFactor(ctx context.Context, u store.User) (bool, error) {
	if u.IntegrationID != 0 {
		return false, nil
	}
	return s.needsFactor(ctx, u.Role)
}

// mayBeLimited reports whether the token and its user are of the kind that
// is limited where the user needs a factor: a session without a parent
// key, not marked, of a regular user.
func mayBeLimited(tok store.Token, u store.User) bool {
	return tok.Kind == store.TokenSession && tok.ParentID == 0 && !tok.Factor && u.IntegrationID == 0
}

// limit takes the marked capabilities out of the set of a limited
// session's principal p and adds them to off, so that nothing includes
// them; withheld lists what that took. Any other principal is left as it
// is.
func (s *Server) limit(ctx context.Context, p *principal) error {
	if !mayBeLimited(p.token, p.user) {
		return nil
	}
	marked, err := s.markedCapabilities(ctx)
	if err != nil || len(marked) == 0 {
		return err
	}
	before := heldCaps(p.caps, p.off)
	if !slices.ContainsFunc(before, func(c string) bool { return marked[c] }) {
		return nil
	}
	if p.off == nil {
		p.off = map[string]bool{}
	}
	for c := range marked {
		delete(p.caps, c)
		p.off[c] = true
	}
	p.limited, p.marked, p.withheld = true, marked, map[string]bool{}
	for _, c := range before {
		if !p.has(c) {
			p.withheld[c] = true
		}
	}
	return nil
}

// needsSecondFor reports which of caps the principal lacks only for want of
// its second factor, "" for none.
func (p *principal) needsSecondFor(caps ...string) string {
	if p == nil {
		return ""
	}
	for _, c := range caps {
		if p.withheld[c] {
			return c
		}
	}
	return ""
}

// refuseCapability is the refusal of a missing capability, every one of the
// server's (TestCapabilityRefusalsGoThroughOne): where the caller lacks it,
// or one of instead, which would have served as well, only for want of its
// second factor, 403 capability_needs_2fa with that one, else
// otherwise.
func refuseCapability(p *principal, capability string, otherwise error, instead ...string) error {
	if c := p.needsSecondFor(append([]string{capability}, instead...)...); c != "" {
		return needsSecondRefusal(c)
	}
	return otherwise
}

// needsSecondRefusal says that the second factor would give the
// capability.
func needsSecondRefusal(capability string) error {
	return refuse(http.StatusForbidden, codeCapabilityNeeds2FA, capability)
}

// putCapabilitySecondFactor handles PUT
// /api/v1/capabilities/{key}/second-factor with {"required": true|false}:
// whether the capability needs a second factor, for every role, the
// owner's too (D98-C). It asks for the password both ways, and a limited
// session switches it neither way (D107-A).
func (s *Server) putCapabilitySecondFactor(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	key := r.PathValue("key")
	if !validCapability(key) {
		return refuseSaying(http.StatusNotFound, fmt.Sprintf("no capability %q", key), codeCapabilityUnknown, key)
	}
	var req struct {
		Required *bool `json:"required"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || req.Required == nil {
		return fail(http.StatusBadRequest, "body must be {\"required\": true|false}")
	}
	if principalOf(r).limited {
		return refuse(http.StatusForbidden, code2FAFullSession)
	}
	own, err := s.confirmAffected(r, needChange{world: func(w *needWorld) {
		if *req.Required {
			w.marked[key] = true
		}
	}})
	if err != nil {
		return err
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	if err := st.SetCapabilitySecondFactor(r.Context(), key, *req.Required, byOf(r), own); err != nil {
		return userFail(err)
	}
	s.tookOwnCode(r, own)
	s.streamNudge.nudge()
	s.log.Info("capability second factor set", "capability", key, "required", *req.Required, "remote", s.clientIP(r))
	off, err := st.DisabledCapabilities(r.Context())
	if err != nil {
		return userFail(err)
	}
	writeJSON(w, http.StatusOK, withOwnCode(capabilityView{Key: key, Disabled: slices.Contains(off, key), SecondFactor: *req.Required}, own))
	return nil
}
