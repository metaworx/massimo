// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// POST /api/v1/invitations (docs/api-v1.md, "Invitations"; AP Apartments
// v1.6, Block 15): a guest made, or one that has not signed in yet, with a
// one-time code in place of a password, and its stays, in one; a user that
// signs in already is given the stays alone. There is no other route of an
// invitation: the guest signs in as with any one-time code, and is told there
// who invited it (invitationOf). The code leaves the server in the one
// answer that made it, in its links and QR code too: no log line, audit row,
// command row or push carries it.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/qrcode"
	"go.metaworx.ch/massimo/internal/store"
)

// maxInvitationStays bounds the entries of one invitation: each is judged
// on the store, which has one connection, before the password is asked.
const maxInvitationStays = 50

// invitationRequest is the body of POST /api/v1/invitations. Life is the
// code's, in seconds; DisplayName, Role and ExpiresAt are a new user's
// alone.
type invitationRequest struct {
	Name        string          `json:"name"`
	DisplayName *string         `json:"display_name"`
	Role        *string         `json:"role"`
	Life        *int64          `json:"life"`
	ExpiresAt   json.RawMessage `json:"expires_at"`
	Apartments  []struct {
		Key         string  `json:"key"`
		StartsLocal *string `json:"starts_local"`
		EndsLocal   *string `json:"ends_local"`
	} `json:"apartments"`
}

// invitationLinks are the links of an invitation and their QR code, absent
// where the server has none to give (applink.Invitation).
type invitationLinks struct {
	Link        string `json:"link,omitempty"`
	LinkBare    string `json:"link_bare,omitempty"`
	Direct      string `json:"direct,omitempty"`
	DirectBare  string `json:"direct_bare,omitempty"`
	DirectOwnCA *bool  `json:"direct_own_ca,omitempty"`
	QR          string `json:"qr,omitempty"`
}

// invitationMade is the answer of POST /api/v1/invitations.
type invitationMade struct {
	State              string     `json:"state"`
	User               userView   `json:"user"`
	Stays              []stayView `json:"stays"`
	SetupCode          string     `json:"setup_code,omitempty"`
	SetupCodeExpiresAt *time.Time `json:"setup_code_expires_at,omitempty"`
	invitationLinks
}

// invitationLinksOf are the links that invite user, who gets in by way, from
// the server's own addresses. It never fails: the code is written by now,
// and a QR code that cannot be drawn is left out.
func (s *Server) invitationLinksOf(way applink.Way, user string) invitationLinks {
	reach, link := s.appLink()
	var inv applink.Invitation
	if link.Node != "" {
		inv = link.Invitation(reach, way, user)
	}
	out := invitationLinks{Link: inv.Link, LinkBare: inv.LinkBare, Direct: inv.Direct, DirectBare: inv.DirectBare}
	if inv.DirectBare != "" {
		out.DirectOwnCA = &inv.DirectOwnCA
	}
	// the link with the code, else the server's page; for a user that signs
	// in already, the bare one of either
	texts := []string{inv.Link, inv.Direct}
	if way == applink.SignsIn() {
		texts = []string{inv.LinkBare, inv.DirectBare}
	}
	for _, text := range texts {
		if text == "" {
			continue
		}
		qr, err := qrcode.PNGURL(text)
		if err != nil {
			s.log.Warn("api: the QR code of an invitation not made", "error", err)
			continue
		}
		out.QR = qr
		break
	}
	return out
}

// into adds the links to an answer that is a map.
func (l invitationLinks) into(out map[string]any) {
	for k, v := range map[string]string{"link": l.Link, "link_bare": l.LinkBare, "direct": l.Direct, "direct_bare": l.DirectBare, "qr": l.QR} {
		if v != "" {
			out[k] = v
		}
	}
	if l.DirectOwnCA != nil {
		out["direct_own_ca"] = *l.DirectOwnCA
	}
}

// postInvitation handles POST /api/v1/invitations. It refuses in this order,
// writing nothing: the caller, the body's form, a user the caller may not
// manage, one that is no guest, the stays and then what making a user
// refuses. The password is asked once for all of it, after that (D58-A).
func (s *Server) postInvitation(w http.ResponseWriter, r *http.Request) error {
	p := principalOf(r)
	if err := stayCapability(p); err != nil {
		return err
	}
	if err := signedInOnly(p); err != nil {
		return err
	}
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ctx := r.Context()

	// The body's form.
	var req invitationRequest
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if len(req.Apartments) > maxInvitationStays {
		return fail(http.StatusBadRequest, "body names more than %d apartments", maxInvitationStays)
	}
	name := store.NormalName(req.Name)
	if !store.GoodName(name) {
		return userFail(fmt.Errorf("%w: %q", store.ErrBadName, name))
	}
	auditTarget(r, "user:"+name)
	invited := store.User{Name: name, Role: store.RoleGuest}
	if req.DisplayName != nil {
		if len(*req.DisplayName) > maxDisplayName {
			return refuse(http.StatusBadRequest, codeUserDisplayNameLong, maxDisplayName)
		}
		invited.DisplayName = strings.TrimSpace(*req.DisplayName)
	}
	life, err := codeLife(req.Life)
	if err != nil {
		return err
	}
	if end, set, err := expiresOf(req.ExpiresAt); err != nil {
		return err
	} else if set {
		invited.ExpiresAt = end
	}
	if req.Role != nil && *req.Role != "" {
		invited.Role = *req.Role
	}
	roles, err := st.Roles(ctx)
	if err != nil {
		return userFail(err)
	}
	if !roleOf(roles, invited.Role).Guest {
		return refuse(http.StatusBadRequest, codeInvitationRoleNotGuest, invited.Role)
	}
	if len(req.Apartments) == 0 {
		return fail(http.StatusBadRequest, "body must name at least one apartment")
	}

	// The user. One the caller may not manage is a taken name and no more,
	// whatever that user is.
	u, known, err := st.User(ctx, name)
	if err != nil {
		return userFail(err)
	}
	if known {
		if a := s.accessOf(ctx, p, ""); !a.mayManage(u) || p.scoped() && !a.made(u) {
			return userFail(fmt.Errorf("%w: %s", store.ErrUserExists, u.Name))
		}
		if !u.GuestRole {
			return refuse(http.StatusConflict, codeInvitationNotGuest, u.Name)
		}
		if err := stayRefused(u); err != nil {
			return err
		}
	}

	entries, err := s.invitationStays(r, st, req, u, known)
	if err != nil {
		return err
	}
	in := store.Invitation{User: invited, Stays: entries, Life: life, By: p.userID(), DryRun: true}
	if known {
		in.Expect = &u
	}
	// What only the store can judge, the overlap and the maker's chain,
	// judged by writing it all and taking it back.
	if _, err := st.Invite(ctx, in); err != nil {
		return invitationFail(p, name, err)
	}
	// The form auth.user_names asks of a name that is made: one that
	// exists is left as it is.
	level := ""
	if !known {
		if err := s.mayNewUser(ctx, p, invited); err != nil {
			return err
		}
		if level, err = st.CheckNewName(ctx, name); err != nil {
			return userFail(err)
		}
	}
	if err := s.asks(r, askGive); err != nil {
		return err
	}

	// outside factorMu: DNS may take a while
	if err := s.lookupNameDomain(ctx, level, name, p.userID()); err != nil {
		return err
	}

	in.DryRun = false
	made, err := func() (store.Invited, error) {
		// as every making of a code is, so that no sign-in under way ends
		// between the judgement of the user and the write
		s.factorMu.Lock()
		defer s.factorMu.Unlock()
		return st.Invite(ctx, in)
	}()
	if err != nil {
		return invitationFail(p, name, err)
	}

	out := invitationMade{State: made.State, Stays: []stayView{}, SetupCode: made.Code}
	if made.Code != "" {
		end := made.Setup.ExpiresAt.UTC().Truncate(time.Second)
		out.SetupCodeExpiresAt = &end
		s.noteWayIn(ctx)
		s.log.Info("one-time code made", "user", made.User.Name, "by", p.user.Name, "replaces_password", true, "remote", s.clientIP(r))
	}
	auditSubject(r, userSubject(made.User))
	s.log.Info("user invited", "user", made.User.Name, "state", made.State, "stays", len(made.Stays), "by", p.user.Name, "remote", s.clientIP(r))
	if made.State == store.InviteRenewed {
		s.tellFactor(made.User.ID, factorCode, toldBy{cause: causeInvitedAgain, from: s.clientIP(r), actor: actorName(p), viaKey: keyActs(p)}, map[string]any{"by": p.user.Name})
	}
	s.proxyAlert(ctx, proxyAlertStay) // a stay may make the first user of an apartment
	s.streamNudge.nudge()             // the user's streams look at their scope again at once
	out.User = s.viewUserOf(r, st, nil, made.User)
	for _, stay := range made.Stays {
		out.Stays = append(out.Stays, viewStay(stay, st.Now()))
	}
	way := applink.ByCode(made.Code)
	if made.State == store.InviteExisting {
		way = applink.SignsIn()
	}
	out.invitationLinks = s.invitationLinksOf(way, made.User.Name)
	status := http.StatusOK
	if made.State == store.InviteMade {
		status = http.StatusCreated
	}
	writeJSON(w, status, out)
	return nil
}

// invitationStays reads the stays of an invitation of the user u, where
// known, as the caller may give them: every apartment first, then every
// date, then, for a scoped maker, its own stays' windows, which an entry
// that is a stay the user has already is not held to.
func (s *Server) invitationStays(r *http.Request, st *store.Store, req invitationRequest, u store.User, known bool) ([]store.InviteStay, error) {
	ctx := r.Context()
	p := principalOf(r)
	out := make([]store.InviteStay, len(req.Apartments))
	apts := make([]*makerStay, len(req.Apartments))
	for i, e := range req.Apartments {
		ref := strings.ToLower(strings.TrimSpace(e.Key))
		if p.scoped() {
			j := slices.IndexFunc(p.scope.Apartments, func(a store.ScopeApartment) bool {
				return strings.ToLower(a.UUID) == ref || a.Key == ref
			})
			if j < 0 {
				return nil, outsideYours()
			}
			apts[i] = &makerStay{user: u, apt: p.scope.Apartments[j]}
			out[i].Apartment = apts[i].apt.UUID
			continue
		}
		a, ok, err := st.Apartment(ctx, ref)
		if err != nil {
			return nil, userFail(err)
		}
		if !ok {
			return nil, refuse(http.StatusNotFound, codeApartmentUnknown, e.Key)
		}
		out[i].Apartment = a.UUID
	}
	for i, e := range req.Apartments {
		starts, ends, err := stayRequest{StartsLocal: e.StartsLocal, EndsLocal: e.EndsLocal}.locals()
		if err != nil {
			var he *httpError
			if errors.As(err, &he) && he.code == codeStayLocalBad {
				return nil, refuse(http.StatusBadRequest, codeStayLocalBad, fmt.Sprintf("apartments[%d].%s", i, he.params["field"]))
			}
			return nil, err
		}
		out[i].StartsLocal, out[i].EndsLocal = starts, ends
	}
	if !p.scoped() {
		return out, nil
	}
	var rows []store.UserStay
	if known {
		var err error
		if rows, err = st.StaysOf(ctx, u.UUID); err != nil {
			return nil, userFail(err)
		}
	}
	for i := range out {
		out[i].Had = slices.ContainsFunc(rows, func(row store.UserStay) bool {
			return row.ApartmentUUID == apts[i].apt.UUID && row.StartsLocal == out[i].StartsLocal && row.EndsLocal == out[i].EndsLocal
		})
		if out[i].Had {
			continue
		}
		if err := apts[i].within(ctx, st, p, out[i].StartsLocal, out[i].EndsLocal, st.Now()); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// invitationFail maps what the store refused of an invitation of the user
// name, made by p.
func invitationFail(p *principal, name string, err error) error {
	var entry *store.InviteError
	switch {
	case errors.Is(err, store.ErrNotGuest):
		return refuse(http.StatusConflict, codeInvitationNotGuest, name)
	case errors.Is(err, store.ErrScopeChainTooDeep):
		return refuse(http.StatusBadRequest, codeScopeChainTooDeep, store.MaxScopeDepth)
	case errors.Is(err, store.ErrNoRole):
		return refuseSaying(http.StatusBadRequest, err.Error(), codeRoleNotFound)
	case errors.Is(err, store.ErrStayGone), p.scoped() && errors.Is(err, store.ErrNoApartment):
		return outsideYours() // ErrStayGone is a scoped maker's alone (Had)
	case errors.As(err, &entry):
		refused := apartmentFail(entry.Err, entry.Apartment, name)
		var he *httpError
		if errors.Is(entry.Err, store.ErrStayOverlap) && errors.As(refused, &he) {
			he.params["apartment"] = entry.Apartment
		}
		if errors.Is(entry.Err, store.ErrBadStay) && errors.As(refused, &he) {
			he.msg = fmt.Sprintf("apartments[%d]: %s", entry.Index, he.msg)
		}
		return refused
	case errors.Is(err, store.ErrNoUser):
		return scopeFailure(err) // the maker is gone
	}
	return userFail(err)
}

// signInInvitation is who invited a user that signs in, and where to.
type signInInvitation struct {
	By         string                  `json:"by"`
	Apartments []signInInviteApartment `json:"apartments"`
}

type signInInviteApartment struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// invitationOf is what the password step of a sign-in says of an invitation
// of the user u: its maker, where u's role carries the guest flag and the
// maker still exists, and the apartments of u's current and coming stays.
// nil otherwise, and where the store cannot be read, which holds no sign-in
// up.
func (s *Server) invitationOf(r *http.Request, u store.User) *signInInvitation {
	st := s.opts.Store
	if st == nil || !u.GuestRole || u.InvitedBy == 0 {
		return nil
	}
	ctx := r.Context()
	by, err := makerName(ctx, st, u.InvitedBy)
	if err != nil {
		s.log.Warn("api: who invited a user not read", "user", u.Name, "error", err)
		return nil
	}
	if by == "" {
		return nil
	}
	rows, err := st.StaysOf(ctx, u.UUID)
	if err != nil {
		s.log.Warn("api: the stays of an invited user not read", "user", u.Name, "error", err)
		return nil
	}
	out := &signInInvitation{By: by, Apartments: []signInInviteApartment{}}
	ls := s.newLabels(ctx, u.ID, r.Header.Get("Accept-Language"))
	seen := map[string]bool{}
	now := s.now()
	for _, us := range rows {
		if us.ApartmentRemoved || seen[us.ApartmentUUID] || us.StateAt(now) == store.StayPast {
			continue
		}
		seen[us.ApartmentUUID] = true
		out.Apartments = append(out.Apartments, signInInviteApartment{Key: us.ApartmentKey, Name: ls.apartment(us.ApartmentUUID, us.ApartmentName)})
	}
	return out
}

// makerName is the display name of the user of id, else its login name; ""
// where it is removed.
func makerName(ctx context.Context, st *store.Store, id int64) (string, error) {
	m, ok, err := st.UserByID(ctx, id)
	if err != nil || !ok {
		return "", err
	}
	// a removed user: the name's user is another, or none
	live, ok, err := st.User(ctx, m.Name)
	if err != nil || !ok || live.ID != m.ID {
		return "", err
	}
	if live.DisplayName != "" {
		return live.DisplayName, nil
	}
	return live.Name, nil
}
