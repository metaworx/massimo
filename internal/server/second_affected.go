// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A change that makes users need a second factor names them first
// (docs/api-v1.md, "A change that asks for confirmation"; AP SecondFactor
// v1.12, Block 15, D97-A): a capability marked or enabled again, a role
// given a marked one or enabled again, a user given a role that needs a
// factor. The caller, where among them, chooses first: a factor, or with
// own_code=1 a one-time code made with the change. Anyone else is listed,
// and the same request with second_factor=confirmed makes the change.

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// needWorld is what says who needs a second factor: the marked
// capabilities, the disabled ones and the roles.
type needWorld struct {
	marked, off map[string]bool
	roles       map[string]store.Role
}

// needs reports whether the users of the role need a second factor in this
// world, as needsFactor does in the store's.
func (w needWorld) needs(role string) bool {
	r, ok := w.roles[role]
	if !ok || role == store.RoleIntegration {
		return false
	}
	var held []string
	switch {
	case role == store.RoleOwner:
		held = heldCaps(setOf(capabilities), nil)
	case r.Disabled:
		return false
	default:
		set := setOf(r.Capabilities)
		maps.DeleteFunc(set, func(c string, _ bool) bool { return w.off[c] })
		held = heldCaps(set, w.off)
	}
	return slices.ContainsFunc(held, func(c string) bool { return w.marked[c] })
}

func (w needWorld) clone() needWorld {
	return needWorld{marked: maps.Clone(w.marked), off: maps.Clone(w.off), roles: maps.Clone(w.roles)}
}

func readNeedWorld(ctx context.Context, st *store.Store) (needWorld, error) {
	w := needWorld{roles: map[string]store.Role{}}
	marked, err := st.SecondFactorCapabilities(ctx)
	if err != nil {
		return w, err
	}
	off, err := st.DisabledCapabilities(ctx)
	if err != nil {
		return w, err
	}
	roles, err := st.Roles(ctx)
	if err != nil {
		return w, err
	}
	w.marked, w.off = setOf(marked), setOf(off)
	for _, r := range roles {
		w.roles[r.Key] = r
	}
	return w, nil
}

// needChange is a change that may make users need a second factor: world
// changes the capabilities and roles, user the one user it changes. Either
// may be nil.
type needChange struct {
	world func(*needWorld)
	user  func(*store.User)
}

// affectedUser is one of the users a change makes need a second factor, as
// the refusal lists them.
type affectedUser struct {
	Name          string `json:"name"`
	Display       string `json:"display"`
	NeverSignedIn bool   `json:"never_signed_in"`
	HasCode       bool   `json:"has_code"`
}

// affectedBy lists the users that ch makes need a second factor: regular
// users, enabled and not past their end, with a way to sign in with a
// session and no factor, who need none before the change and do after it.
func (s *Server) affectedBy(ctx context.Context, st *store.Store, ch needChange) ([]store.User, error) {
	before, err := readNeedWorld(ctx, st)
	if err != nil {
		return nil, err
	}
	after := before.clone()
	if ch.world != nil {
		ch.world(&after)
	}
	users, err := st.Users(ctx)
	if err != nil {
		return nil, err
	}
	var out []store.User
	for _, u := range users {
		changed := u
		if ch.user != nil {
			ch.user(&changed)
		}
		if u.IntegrationID != 0 || u.HasFactor || changed.Disabled || changed.Expired(time.Now()) ||
			before.needs(u.Role) || !after.needs(changed.Role) {
			continue
		}
		in, err := signsIn(ctx, st, u)
		if err != nil {
			return nil, err
		}
		if in {
			out = append(out, u)
		}
	}
	return out, nil
}

// signsIn reports whether u has a way to a session of a sign-in: a
// password, a one-time code in place of one, or a provider's account. A
// user of keys alone is never limited.
func signsIn(ctx context.Context, st *store.Store, u store.User) (bool, error) {
	if u.HasPassword {
		return true, nil
	}
	if c, ok, err := st.SetupCodeOf(ctx, u.ID); err != nil || ok && c.ReplacesPassword {
		return ok, err
	}
	ids, err := st.Identities(ctx, u.ID)
	return len(ids) > 0, err
}

// confirmAffected stands before the five changes that may make users need a
// second factor, after the caller's rights are checked and before the
// password is asked, so that nobody types it for a change they then cancel.
// A caller's session among those affected, with no good one-time code,
// chooses first (409 2fa_choose_first), or takes a code with the change
// (own_code=1), which the returned value asks the store for; own_code
// where there is nothing to choose is refused. Then, where others are
// affected, 409 2fa_affects names them until the request confirms it. An
// open server, with no users to be one of, asks nothing.
func (s *Server) confirmAffected(r *http.Request, ch needChange) (*store.OwnCode, error) {
	q := r.URL.Query()
	takes := false
	switch q.Get("own_code") {
	case "", "0":
	case "1":
		takes = true
	default:
		return nil, fail(http.StatusBadRequest, "own_code is 1 or 0")
	}
	confirmed := false
	switch q.Get("second_factor") {
	case "":
	case "confirmed":
		confirmed = true
	default:
		return nil, fail(http.StatusBadRequest, "second_factor is confirmed or left out")
	}
	p := principalOf(r)
	var affected []store.User
	if p.named() {
		var err error
		if affected, err = s.affectedBy(r.Context(), s.opts.Store, ch); err != nil {
			return nil, userFail(err)
		}
	}
	ctx := r.Context()
	st := s.opts.Store
	var own *store.OwnCode
	choose := false
	// A key, and a session made from one, is never limited.
	mine := p.named() && p.token.Kind == store.TokenSession && p.token.ParentID == 0 && p.integration == nil
	if mine && slices.ContainsFunc(affected, func(u store.User) bool { return u.ID == p.user.ID }) {
		c, has, err := st.SetupCodeOf(ctx, p.user.ID)
		if err != nil {
			return nil, userFail(err)
		}
		choose = !has || !c.Good(time.Now())
	}
	switch {
	case choose && !takes:
		return nil, refuse(http.StatusConflict, code2FAChooseFirst)
	case !choose && takes:
		return nil, refuse(http.StatusForbidden, code2FACodeNotOwn)
	case choose:
		own = &store.OwnCode{UserID: p.user.ID}
	}
	auditAffected(r, len(affected))
	others := slices.DeleteFunc(affected, func(u store.User) bool { return u.ID == p.userID() })
	if len(others) == 0 || confirmed {
		return own, nil
	}
	listed := []affectedUser{}
	n := st.Namer()
	for _, u := range others {
		if !s.accessOf(ctx, p, u.Name).mayView(u) {
			continue
		}
		c, has, err := st.SetupCodeOf(ctx, u.ID)
		if err != nil {
			return nil, userFail(err)
		}
		display, _ := userDisplay(ctx, n, u)
		listed = append(listed, affectedUser{Name: u.Name, Display: display, NeverSignedIn: u.LastLoginAt.IsZero(), HasCode: has && c.Good(time.Now())})
	}
	he := code2FAAffects.refusal(http.StatusConflict)
	he.extra = map[string]any{"affected": listed, "others": len(others) - len(listed)}
	return nil, he
}

// tookOwnCode is what follows a change that made the caller a one-time
// code: it is logged as a code made, and the caller's streams look again.
func (s *Server) tookOwnCode(r *http.Request, own *store.OwnCode) {
	if own == nil {
		return
	}
	p := principalOf(r)
	s.auditBeside(r, "second_factor.code", p.user)
	s.log.Info("one-time code made", "user", p.user.Name, "by", p.user.Name, "at", "change", "remote", s.clientIP(r))
	s.streamNudge.nudge()
}

// withOwnCode is the answer v of a change, with the caller's one-time code
// where it made one, shown this once.
func withOwnCode(v any, own *store.OwnCode) any {
	if own == nil {
		return v
	}
	out := codeAnswer(own.Code, own.Setup)
	// The view's fields beside the code's: a view is an object of plain
	// values, which marshals and reads back as it is.
	if b, err := json.Marshal(v); err == nil {
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.UseNumber()
		var fields map[string]any
		if dec.Decode(&fields) == nil {
			maps.Copy(out, fields)
		}
	}
	return out
}
