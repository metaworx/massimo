// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// An owner's two buttons of the invalidation for all (AP IncidentTools
// v1.3, Block 7; D10-A, D12-A; docs/api-v1.md, "Invalidating for all from
// the page"):
//
//	GET  /api/v1/auth/invalidation?step=…  what a step would end
//	POST /api/v1/auth/end-sessions         every session but the caller's
//	POST /api/v1/auth/remove-passwords     and every password, the caller's
//	                                       replaced by a new one; who may
//	                                       reset theirs by mail afterwards
//	                                       (reset_after_removal.go)
//	POST /api/v1/auth/confirm-addresses    every address is to be confirmed
//	                                       again, the caller's too
//
// The steps are those of the command line (store's invalidate.go), which
// spare nobody; here the caller's session stays and, at the passwords'
// step, the caller's user gets the new password it sends, in the step's own
// transaction. There is no button for the keys' step. The answer holds the
// other owners' one-time codes, once: no row, line or stored answer has a
// code or a password (noCommand, secretFields).
//
// The third button is no step of those (AP IncidentTools v1.3, Block 9;
// store's confirm_addresses.go): it ends no way in, spares nobody and sends
// no mail.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

var codeInvalidationSessionOnly = errorCode("invalidation_session_only", "only an owner's sign-in does this for all users, no API key and no token; on the box: massimo user end-sessions -all, remove-passwords -all, confirm-addresses -all")

// invalidationView is the answer of GET /api/v1/auth/invalidation: what a
// step would end, and the ways back of the users it would reach. The
// caller's session, and at the passwords' step its user, are left out.
type invalidationView struct {
	Step          string `json:"step"`
	Sessions      int    `json:"sessions"`
	Subscriptions int    `json:"subscriptions"`
	Passwords     int    `json:"passwords"`
	Codes         int    `json:"codes"`
	// Addresses are the verified addresses "confirm again" would set back,
	// Waiting those of them for whom another address waits already.
	Addresses int             `json:"addresses"`
	Waiting   int             `json:"waiting"`
	Ways      invalidatedWays `json:"ways"`
	// ResetAdmitted are, at the passwords' step, the accounts a reset by mail
	// would admit after it with the choice asked for, and ResetOn says that
	// reset by mail is on at all.
	ResetAdmitted *int  `json:"reset_admitted,omitempty"`
	ResetOn       *bool `json:"reset_on,omitempty"`
	// AddressesSetBack are, at the passwords' step, the users whose address,
	// set or confirmed at or after AddressesSetBackFrom, is to be confirmed
	// again.
	AddressesSetBack     *int       `json:"addresses_set_back,omitempty"`
	AddressesSetBackFrom *time.Time `json:"addresses_set_back_from,omitempty"`
}

// invalidatedWays are store.WaysBack.
type invalidatedWays struct {
	Users    int `json:"users"`
	Provider int `json:"provider"`
	Code     int `json:"code"`
	Box      int `json:"box"`
}

// invalidatedView is the answer of the two steps and of "confirm again".
type invalidatedView struct {
	Sessions  int `json:"sessions"`
	Passwords int `json:"passwords"`
	Codes     int `json:"codes"`
	Addresses int `json:"addresses"`
	// ResetAdmitted are, after the passwords' step, the accounts a reset by
	// mail admits.
	ResetAdmitted *int `json:"reset_admitted,omitempty"`
	// AddressesSetBack and AddressesSetBackFrom are invalidationView's, after
	// the passwords' step.
	AddressesSetBack     *int       `json:"addresses_set_back,omitempty"`
	AddressesSetBackFrom *time.Time `json:"addresses_set_back_from,omitempty"`
	// Owners are the other enabled owners' one-time codes, shown this once.
	Owners []invalidatedOwner `json:"owners"`
}

// invalidatedOwner is one owner's one-time code.
type invalidatedOwner struct {
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

// removePasswordsRequest is the body of POST
// /api/v1/auth/remove-passwords: the caller's new password, a record of
// POST /api/v1/me/profile/register with its ksf, or typed; and the choice
// for reset by mail: the cut-off another than the usual, or none.
type removePasswordsRequest struct {
	Record          string `json:"record"`
	KSF             string `json:"ksf"`
	Password        string `json:"password"`
	AddressesBefore string `json:"addresses_before"`
	NoResetByMail   bool   `json:"no_reset_by_mail"`
}

// resetChoice is the choice for reset by mail of a request's two fields, a
// date of it counted in the server's zone.
func (s *Server) resetChoice(ctx context.Context, before string, off bool) (store.ResetChoice, error) {
	zone, _ := s.opts.Store.ServerZone(ctx)
	return ParseResetChoice(before, off, zone, s.mailClock().Now())
}

// invalidator is the principal of an invalidation's route and the store: a
// signed-in user, so that there is somebody to spare. The capability has
// let an owner alone this far.
func (s *Server) invalidator(r *http.Request) (*principal, *store.Store, error) {
	p, st := principalOf(r), s.opts.Store
	if st == nil || !p.named() {
		return nil, nil, refuse(http.StatusForbidden, codeCapabilityOwnerOnly)
	}
	return p, st, nil
}

// getInvalidation handles GET /api/v1/auth/invalidation: the counts a step
// shows before it asks, as the command prints them.
func (s *Server) getInvalidation(w http.ResponseWriter, r *http.Request) error {
	p, st, err := s.invalidator(r)
	if err != nil {
		return err
	}
	step := r.URL.Query().Get("step")
	spare := store.Spare{}
	if p.token.Kind == store.TokenSession {
		spare.Session = p.token.ID
	}
	q := r.URL.Query()
	before, off := q.Get("addresses_before"), false
	if v := q.Get("no_reset_by_mail"); v != "" {
		if off, err = strconv.ParseBool(v); err != nil {
			return fail(http.StatusBadRequest, "no_reset_by_mail is true or false")
		}
	}
	if step != store.StepPasswords && (before != "" || off) {
		return refuse(http.StatusBadRequest, codeResetStep)
	}
	var plan store.Invalidation
	switch step {
	case store.StepSessions:
		plan, err = st.InvalidationPlanSparing(r.Context(), step, spare)
	case store.StepPasswords:
		spare.User = p.user.ID
		if spare.Reset, err = s.resetChoice(r.Context(), before, off); err != nil {
			return err
		}
		plan, err = st.InvalidationPlanSparing(r.Context(), step, spare)
	case store.StepAddresses:
		plan, err = st.ConfirmAddressesPlan(r.Context())
	default:
		return fail(http.StatusBadRequest, "step is sessions, passwords or addresses")
	}
	if err != nil {
		return invalidationFail(err)
	}
	view := invalidationView{Step: step, Sessions: plan.Sessions, Subscriptions: plan.Subscriptions,
		Passwords: plan.Passwords, Codes: plan.Codes, Addresses: plan.Addresses, Waiting: plan.Waiting, Ways: invalidatedWays(plan.Ways)}
	if step == store.StepPasswords {
		admitted, on := ResetAdmitted(plan.Reset, s.mailClock().Now()), plan.ResetOn
		view.ResetAdmitted, view.ResetOn = &admitted, &on
		view.AddressesSetBack, view.AddressesSetBackFrom = &plan.AddressesSetBack, &plan.SetBackFrom
	}
	writeJSON(w, http.StatusOK, view)
	return nil
}

// postEndSessions handles POST /api/v1/auth/end-sessions.
func (s *Server) postEndSessions(w http.ResponseWriter, r *http.Request) error {
	p, st, err := s.invalidator(r)
	if err != nil {
		return err
	}
	auditTarget(r, "server")
	if p.token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, codeInvalidationSessionOnly)
	}
	if err := decodeBody(r, &struct{}{}); err != nil {
		return err
	}
	// one entry of the password runs one step: asked, run and spent with no
	// other step between
	s.invalidateMu.Lock()
	defer s.invalidateMu.Unlock()
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	return s.invalidateStep(w, r, store.StepSessions, func(ctx context.Context, record store.StepRecord) (store.Invalidation, error) {
		return st.EndAllSessionsSparing(ctx, store.Spare{Session: p.token.ID}, record)
	})
}

// postConfirmAddresses handles POST /api/v1/auth/confirm-addresses.
func (s *Server) postConfirmAddresses(w http.ResponseWriter, r *http.Request) error {
	p, st, err := s.invalidator(r)
	if err != nil {
		return err
	}
	auditTarget(r, "server")
	if p.token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, codeInvalidationSessionOnly)
	}
	if err := decodeBody(r, &struct{}{}); err != nil {
		return err
	}
	s.invalidateMu.Lock()
	defer s.invalidateMu.Unlock()
	if err := s.asks(r, askGive); err != nil {
		return err
	}
	return s.invalidateStep(w, r, store.StepAddresses, func(ctx context.Context, record store.StepRecord) (store.Invalidation, error) {
		return st.ConfirmAddressesAgain(ctx, record)
	})
}

// postRemovePasswords handles POST /api/v1/auth/remove-passwords. The new
// password is checked as any new one before anything is asked or written.
func (s *Server) postRemovePasswords(w http.ResponseWriter, r *http.Request) error {
	p, st, err := s.invalidator(r)
	if err != nil {
		return err
	}
	auditTarget(r, "server")
	if p.token.Kind != store.TokenSession {
		return refuse(http.StatusForbidden, codeInvalidationSessionOnly)
	}
	var req removePasswordsRequest
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	choice, err := s.resetChoice(r.Context(), req.AddressesBefore, req.NoResetByMail)
	if err != nil {
		return err
	}
	pw, err := s.resetPassword(r, p.user, linkRedeemRequest{Record: req.Record, KSF: req.KSF, Password: req.Password})
	if err != nil {
		return err
	}
	s.invalidateMu.Lock()
	defer s.invalidateMu.Unlock()
	had, err := s.asksBy(r, askGive)
	if err != nil {
		return err
	}
	return s.invalidateStep(w, r, store.StepPasswords, func(ctx context.Context, record store.StepRecord) (store.Invalidation, error) {
		return st.RemoveAllPasswordsSparing(ctx, store.Spare{Session: p.token.ID, User: p.user.ID, Password: &pw, Expect: had, Reset: choice}, record)
	})
}

// invalidationFail answers a store's error of a step: who was to be spared
// gone meanwhile is a session that has ended.
func invalidationFail(err error) error {
	if errors.Is(err, store.ErrSpareGone) {
		return refuse(http.StatusUnauthorized, codeTokenWrong)
	}
	return fail(http.StatusInternalServerError, "%v", err)
}

// invalidateStep runs a step with its record, and does what follows it:
// the password's mark spent, the ended sessions' streams closed, the log's
// lines sent on, the answer. The audit's row is written in the step's
// transaction, so that no step is without it, and the wrapper writes none
// beside it.
func (s *Server) invalidateStep(w http.ResponseWriter, r *http.Request, step string,
	run func(context.Context, store.StepRecord) (store.Invalidation, error)) error {
	p := principalOf(r)
	a := auditOf(r)
	remote := s.clientIP(r)
	action := "auth.end_sessions"
	switch step {
	case store.StepPasswords:
		action = "auth.remove_passwords"
	case store.StepAddresses:
		action = "auth.confirm_addresses"
	}
	var lines []event
	var admitted *int
	record := func(done store.Invalidation) (store.AuditEntry, []store.Event) {
		counts := map[string]any{"step": step, "sessions": done.Sessions, "passwords": done.Passwords, "codes": done.Codes,
			"subscriptions": done.Subscriptions, "owner_codes": len(done.Owners)}
		ended := map[string]any{"step": step, "by": p.user.Name, "remote": remote, "sessions": done.Sessions,
			"passwords": done.Passwords, "keys": done.Keys}
		if step == store.StepAddresses {
			counts = map[string]any{"step": step, "addresses": done.Addresses, "waiting": done.Waiting}
			ended = map[string]any{"step": step, "by": p.user.Name, "remote": remote, "addresses": done.Addresses}
		}
		if step == store.StepPasswords {
			n := ResetAdmitted(done.Reset, s.mailClock().Now())
			admitted = &n
			before := ResetCutOffText(done.ResetBefore)
			counts["reset_before"], counts["reset_admitted"] = before, n
			ended["reset_before"], ended["reset_admitted"] = before, n
			counts["addresses_set_back"], ended["addresses_set_back"] = done.AddressesSetBack, done.AddressesSetBack
		}
		detail := map[string]any{"method": r.Method, "path": r.URL.Path, "status": http.StatusOK}
		for k, v := range counts {
			detail[k] = v
		}
		row := store.AuditEntry{Time: time.Now(), Remote: remote, Action: action, Target: "server", Result: store.ResultOK,
			EffectiveUserID: p.user.ID, RealUserID: p.realUserID(), TokenID: p.token.ID}
		if a != nil {
			row.Time = a.started
			detail["ms"] = time.Since(a.started).Milliseconds()
		}
		row.Detail, _ = json.Marshal(detail)
		// both lines are the audit's alone: who pressed and what ended is not
		// for every reader of the log, whose keys the step leaves
		change := event{Kind: "change", Source: "config", Time: time.Now(), audit: true,
			Summary: map[string]any{"action": action, "target": "server", "set": counts}}
		// the kind as a literal, which TestWrittenKindsAreListed reads
		invalidated := event{Kind: "invalidated", Source: "server", Level: "warn", Time: time.Now(), audit: true,
			Summary: ended}
		lines = []event{change, invalidated}
		events := make([]store.Event, len(lines))
		for i := range lines {
			lines[i].userID, lines[i].realUserID = p.user.ID, p.realUserID()
			events[i] = storedEvent(0, lines[i])
		}
		return row, events
	}
	// a step begun is finished, whether or not the client still waits
	done, err := run(context.WithoutCancel(r.Context()), record)
	if errors.Is(err, store.ErrPasswordChanged) {
		s.forgetMarks(p.token.ID)
		return s.passwordNeeded(r.Context(), p.user)
	}
	if err != nil {
		return invalidationFail(err)
	}
	if a != nil {
		a.skip = true
	}
	s.forgetMarks(p.token.ID)
	s.streamNudge.nudge()
	for _, ev := range lines {
		s.publishServer(ev)
	}
	// every user is told of the step by mail, as after a command's, without
	// waiting for the tick; "confirm again" mails nobody
	if step != store.StepAddresses {
		s.background(noticeInvalidated, 0, s.tellInvalidated)
	}
	// one's own new password is told as any change of it beside that
	if step == store.StepPasswords {
		s.tellPassword(p.user.ID, p.user.HasPassword, true, toldBy{cause: causeSession, from: remote, actor: actorName(p)})
	}
	out := invalidatedView{Sessions: done.Sessions, Passwords: done.Passwords, Codes: done.Codes, Addresses: done.Addresses, ResetAdmitted: admitted, Owners: []invalidatedOwner{}}
	if step == store.StepPasswords {
		out.AddressesSetBack, out.AddressesSetBackFrom = &done.AddressesSetBack, &done.SetBackFrom
	}
	for _, o := range done.Owners {
		out.Owners = append(out.Owners, invalidatedOwner{Name: o.Name, Code: o.Code, ExpiresAt: o.SetupCode.ExpiresAt})
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
	return nil
}
