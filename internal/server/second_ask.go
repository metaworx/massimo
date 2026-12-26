// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The request to a manager (AP Mail v1.0, Block 8, D9-A; docs/api-v1.md,
// "Asking a manager to reset the factor"): a user at the code step of a
// password sign-in, who lost the second factor, has those who may reset it
// mailed:
//
//	POST /api/v1/login/second/ask   {pending}   → {"ok": true}
//
// It changes nothing on the account, spends no step and counts no code. The
// answer is the same whether or not anybody is mailed: all that depends on
// who may be, the limit among it, happens beside the request (askManagers).
// A user asks once a day, as the store holds it (ClaimFactorAsk), and one
// manager gets factorAsksPerManager such mails a day, whoever asks. The mail
// is no security notice: it has a class of its own (store.MailAsk), whose
// limits no other mail counts against. Where
// mail goes, the user's own verified address is told of the request
// (noticeFactorAsked), so that a request made with a stolen password is
// seen by whom it names.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// kindFactorAsk is the kind of the mail to a manager (mailKinds).
	kindFactorAsk = "factor_ask"
	// factorAskWindow is the time between two requests of one user.
	factorAskWindow = 24 * time.Hour
	// factorAsksPerManager is the most such mails one manager gets a day.
	factorAsksPerManager = 5
)

// offersAsk reports whether the answer of the pending step p offers the
// request: a step that asks the code of a factor after the password, of a
// sign-in, on a server that sends mail. It says nothing of who would be
// mailed.
func (s *Server) offersAsk(ctx context.Context, p *pendingSecond) bool {
	if !p.mayAsk() {
		return false
	}
	_, _, on, err := s.mailSetup(ctx)
	if err != nil {
		s.log.Warn("mail: the settings not read", "error", err)
	}
	return on
}

// mayAsk reports whether p is a step of a sign-in that asks the code of a
// factor from a user who gave the password: no one-time code in its place,
// no provider, and no password asked again on a running session.
func (p *pendingSecond) mayAsk() bool {
	return p.asks == asksFactor && !p.byCode && !p.provider && p.login.purpose != purposeProof
}

// loginSecondAsk handles POST /api/v1/login/second/ask.
func (s *Server) loginSecondAsk(w http.ResponseWriter, r *http.Request) error {
	if err := s.loginMode(r.Context()); err != nil {
		return err
	}
	var req struct {
		Pending string `json:"pending"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Pending == "" {
		return fail(http.StatusBadRequest, "body must have \"pending\"")
	}
	if err := s.takeAsk(w, r, req.Pending); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// takeAsk judges a request of the pending step id, as passSecond judges an
// answer to it, but ends and counts nothing; a step asks once.
func (s *Server) takeAsk(w http.ResponseWriter, r *http.Request, id string) error {
	ctx := r.Context()
	st := s.opts.Store
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	ip := s.clientIP(r)
	gone := refuse(http.StatusUnauthorized, code2FANotStarted)
	p, ok := s.logins.second(id, s.askNow())
	if !ok || p.login.addrKey != store.LockoutAddr(ip) {
		return gone
	}
	auditTarget(r, "user:"+p.login.name)
	if err := s.stepLockedOut(w, ctx, p); err != nil {
		return err
	}
	u, ok, err := st.User(ctx, p.login.name)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || u.ID != p.user || u.Version != p.version {
		return gone
	}
	if !p.mayAsk() {
		return fail(http.StatusBadRequest, "this step does not take that answer")
	}
	if !st.PasswordLogin(ctx) {
		return refuse(http.StatusForbidden, codeLoginPasswordOff)
	}
	if _, has, err := st.Factor(ctx, u.ID); errors.Is(err, store.ErrNoFactor) || err == nil && !has {
		return gone // reset meanwhile
	} else if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if _, _, on, err := s.mailSetup(ctx); err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	} else if !on {
		return refuse(http.StatusConflict, codeMailOff)
	}
	if !p.asked {
		p.asked = true
		s.askManagers(u, ip)
	}
	return nil
}

// askManagers takes the day's one request of u and mails it, and returns at
// once: nothing the caller sees or waits for depends on the limit or on who
// is mailed.
func (s *Server) askManagers(u store.User, from string) {
	ctx := s.track()
	if ctx == nil {
		s.log.Warn("mail: a request for a factor's reset not sent: the server is stopping", "user", u.Name)
		return
	}
	now := s.mailClock().Now()
	s.notices.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.notices.Done()
		claimed, err := s.opts.Store.ClaimFactorAsk(ctx, u.ID, now, factorAskWindow)
		if err != nil || !claimed {
			if err != nil {
				s.log.Warn("mail: a request for a factor's reset not sent", "user", u.Name, "error", err)
			} else {
				s.log.Info("mail: a request for a factor's reset not sent again within a day", "user", u.Name, "remote", from)
			}
			return
		}
		s.tellAccount(u.ID, noticeFactorAsked, toldBy{cause: causeSignIn, from: from}, nil)
		if err := s.mailResetters(ctx, u, from, now); err != nil {
			s.log.Warn("mail: a request for a factor's reset not sent", "user", u.Name, "error", err)
		}
	}()
}

// resetter is who is mailed of a request: a user who may reset the factor,
// with the verified address.
type resetter struct {
	id      int64
	address string
}

// mailResetters queues the request of u, made at at from the address from,
// to everyone who may reset its factor and has a verified address.
func (s *Server) mailResetters(ctx context.Context, u store.User, from string, at time.Time) error {
	// rights and ends are judged as a request of the manager would be
	to, err := s.factorResetters(ctx, u, s.now())
	if err != nil {
		return err
	}
	// the log alone says that nobody is reached; the caller is not told
	s.log.Info("mail: a reset of a second factor was asked for", "user", u.Name, "remote", from, "mailed", len(to))
	zone, _ := s.opts.Store.ServerZone(ctx) // as the notices say a time
	values := map[string]string{"user": u.Name, "when": at.In(zone).Format("2006-01-02 15:04 MST"), "from": from}
	var failed error
	for _, m := range to {
		subject, body, err := s.mailText(ctx, m.id, kindFactorAsk, values)
		if err == nil {
			_, err = s.queueMail(ctx, outgoingMail{Kind: kindFactorAsk, To: m.address, UserID: m.id, Subject: subject, Body: body})
		}
		failed = errors.Join(failed, err)
	}
	return failed
}

// factorResetters are the users who may reset the factor of u and have a
// verified address.
func (s *Server) factorResetters(ctx context.Context, u store.User, now time.Time) ([]resetter, error) {
	st := s.opts.Store
	users, err := st.Users(ctx)
	if err != nil {
		return nil, err
	}
	emails, err := st.UserEmails(ctx)
	if err != nil {
		return nil, err
	}
	var out []resetter
	for _, m := range users {
		address := emails[m.ID].Verified()
		if m.ID == u.ID || address == "" || !s.mayResetFactorOf(ctx, m, u, now) {
			continue
		}
		out = append(out, resetter{m.ID, address})
	}
	return out, nil
}

// mayResetFactorOf reports whether the user m, signed in with its second
// factor, would be let reset the factor of u: the judgement of DELETE
// /api/v1/users/{name}/second-factor (targetUser, mayReset), on the session
// m would have. A user who is disabled, past its end or of a disabled role
// has none.
func (s *Server) mayResetFactorOf(ctx context.Context, m, u store.User, now time.Time) bool {
	p, err := s.principalFor(ctx, store.Token{UserID: m.ID, Kind: store.TokenSession, Factor: true}, now)
	if err != nil {
		var refused *httpError
		if !errors.As(err, &refused) {
			s.log.Warn("mail: a user's rights not read", "user", m.Name, "error", err)
		}
		return false
	}
	a := s.accessOf(ctx, p, u.Name)
	return !a.self && !a.hides(u) && a.mayView(u) && s.mayReset(withPrincipal(&http.Request{}, p), u, a) == nil
}
