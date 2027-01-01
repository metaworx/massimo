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
// A user asks once a day, as the store holds it (ClaimFactorAsk; taken back
// where nothing could be queued), one ask reaches factorAsksPerAsk managers
// at most, and one manager gets factorAsksPerManager such mails a day,
// whoever asks, and one that says that more asked. The mail is no security
// notice: it has a class of its own (store.MailAsk), whose limits no other
// mail counts against. A request lasts a day, and is judged again when it is
// sent (askMoot): a factor reset, turned off, set up anew or used since asks
// for nothing. Where mail goes, the user's own verified address is told of the request
// (noticeFactorAsked), so that a request made with a stolen password is
// seen by whom it names.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// kindFactorAsk is the kind of the mail to a manager (mailKinds).
	kindFactorAsk = store.KindFactorAsk
	// kindFactorAskMore is the kind of the mail that says that more asked
	// than a manager is mailed about.
	kindFactorAskMore = store.KindFactorAskMore
	// factorAsksPerAsk is the most managers one ask is mailed to.
	factorAsksPerAsk = 10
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
	// anybody may send this, so only the first ask of a live step has a row
	if a := auditOf(r); a != nil {
		a.skip = true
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
	f, has, err := st.Factor(ctx, u.ID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !has {
		return gone // reset meanwhile
	}
	if _, _, on, err := s.mailSetup(ctx); err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	} else if !on {
		return refuse(http.StatusConflict, codeMailOff)
	}
	if !p.asked {
		p.asked = true
		if a := auditOf(r); a != nil {
			a.skip = false
		}
		auditTarget(r, "user:"+p.login.name)
		// the mail that says more asked points here
		s.log.Info("a reset of a second factor asked", "user", u.Name, "remote", ip)
		s.askManagers(u, f.UUID, ip)
	}
	return nil
}

// logPanic, deferred, logs a panic of a goroutine that works beside a
// request, which would end the server.
func (s *Server) logPanic(msg string, args ...any) {
	if p := recover(); p != nil {
		s.log.Error(msg, append(args, "panic", p, "stack", string(debug.Stack()))...)
	}
}

// askManagers takes the day's one request of u, about the factor of uuid
// factor, and mails it, and returns at once: nothing the caller sees or
// waits for depends on the limit or on who is mailed. A stop of the server
// does not cut short what was begun.
func (s *Server) askManagers(u store.User, factor, from string) {
	tracked := s.track()
	if tracked == nil {
		s.log.Warn("mail: a request for a factor's reset not sent: the server is stopping", "user", u.Name)
		return
	}
	now := s.mailClock().Now()
	s.notices.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.notices.Done()
		defer s.logPanic("mail: a request for a factor's reset panicked", "user", u.Name)
		ctx, cancel := context.WithTimeout(context.WithoutCancel(tracked), noticeTimeout)
		defer cancel()
		claimed, err := s.opts.Store.ClaimFactorAsk(ctx, u.ID, now, factorAskWindow)
		if err != nil || !claimed {
			if err != nil {
				s.log.Warn("mail: a request for a factor's reset not sent", "user", u.Name, "error", err)
			} else {
				s.log.Info("mail: a request for a factor's reset not sent again within a day", "user", u.Name, "remote", from)
			}
			return
		}
		// the day is spent where the request is queued, or nobody may get it
		spent := false
		defer func() {
			if spent {
				return
			}
			ctx, cancel := context.WithTimeout(context.WithoutCancel(tracked), noticeTimeout)
			defer cancel()
			if err := s.opts.Store.ReleaseFactorAsk(ctx, u.ID, now); err != nil {
				s.log.Warn("mail: a request for a factor's reset stays counted", "user", u.Name, "error", err)
			}
		}()
		if s.opts.askQueuing != nil {
			s.opts.askQueuing(ctx)
		}
		s.tellAccount(u.ID, noticeFactorAsked, toldBy{cause: causeSignIn, from: from}, nil)
		queued, anyone, err := s.mailResetters(ctx, u, factor, from, now)
		spent = queued > 0 || err == nil && !anyone
		if err != nil {
			s.log.Warn("mail: a request for a factor's reset not sent", "user", u.Name, "error", err)
		}
	}()
}

// resetter is who may be mailed of a request: a user who may reset the
// factor, with the verified address, its role's rank and the requests it
// had today.
type resetter struct {
	id         int64
	address    string
	rank, asks int
}

// mailResetters queues the request of u, made at at from the address from,
// to those who may reset its factor and have a verified address. It returns
// how many were queued, and whether there is anybody to mail.
func (s *Server) mailResetters(ctx context.Context, u store.User, factor, from string, at time.Time) (queued int, anyone bool, err error) {
	// rights and ends are judged as a request of the manager would be
	to, err := s.factorResetters(ctx, u, at, s.now())
	if err != nil {
		return 0, false, err
	}
	zone, _ := s.opts.Store.ServerZone(ctx) // as the notices say a time
	values := map[string]string{"user": u.Name, "when": at.In(zone).Format("2006-01-02 15:04 MST"), "from": from}
	var failed error
	for _, m := range to {
		res, err := s.mailAsk(ctx, m, kindFactorAsk, factor, values, at)
		switch {
		case res == mailQueued:
			queued++
		case res == mailLimited:
			// the manager's day is full: it hears once that more asked
			_, err = s.mailAsk(ctx, m, kindFactorAskMore, "", nil, at)
		}
		failed = errors.Join(failed, err)
	}
	// the log alone says who is reached; the caller is not told
	s.log.Info("mail: a reset of a second factor was asked for", "user", u.Name, "remote", from, "mailed", queued)
	return queued, len(to) > 0, failed
}

// mailAsk queues one mail of the kinds of a request to the manager m, which
// lasts a day from at.
func (s *Server) mailAsk(ctx context.Context, m resetter, kind, factor string, values map[string]string, at time.Time) (mailQueueResult, error) {
	subject, body, err := s.mailText(ctx, m.id, kind, values)
	if err != nil {
		return mailOff, err
	}
	q := outgoingMail{Kind: kind, To: m.address, UserID: m.id, Subject: subject, Body: body, Expires: at.Add(factorAskWindow),
		add: func(ctx context.Context, row store.OutboxMail, body string, since time.Time, admit func([]store.OutboxMail) error) (string, error) {
			return s.opts.Store.QueueAsk(ctx, factor, row, body, since, admit)
		}}
	if kind == kindFactorAskMore {
		q.perKind = 1
	}
	return s.queueMail(ctx, q)
}

// factorResetters are the users who may reset the factor of u and have a
// verified address: factorAsksPerAsk at most, those whose day is not full
// first, among them the lowest rank that suffices, then those with the
// fewest requests today.
func (s *Server) factorResetters(ctx context.Context, u store.User, at, now time.Time) ([]resetter, error) {
	st := s.opts.Store
	users, err := st.Users(ctx)
	if err != nil {
		return nil, err
	}
	emails, err := st.UserEmails(ctx)
	if err != nil {
		return nil, err
	}
	roles, err := st.Roles(ctx)
	if err != nil {
		return nil, err
	}
	asks, err := st.AsksSince(ctx, kindFactorAsk, at.Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	rank := map[string]int{store.RoleOwner: len(capabilities) + 1}
	for _, r := range roles {
		if r.Key != store.RoleOwner {
			rank[r.Key] = len(r.Capabilities)
		}
	}
	var out []resetter
	for _, m := range users {
		address := emails[m.ID].Verified()
		if address == "" || !s.mayResetFactorOf(ctx, m, u, now) {
			continue
		}
		out = append(out, resetter{m.ID, address, rank[m.Role], asks[m.ID]})
	}
	full := func(r resetter) int {
		if r.asks >= factorAsksPerManager {
			return 1
		}
		return 0
	}
	slices.SortFunc(out, func(a, b resetter) int {
		return cmp.Or(cmp.Compare(full(a), full(b)), cmp.Compare(a.rank, b.rank), cmp.Compare(a.asks, b.asks), cmp.Compare(a.id, b.id))
	})
	return out[:min(len(out), factorAsksPerAsk)], nil
}

// askMoot reports whether the request of row is for nothing by now: its
// factor is gone, who asked is disabled or has ended (a new password
// cancels it at the write), or its recipient may not reset it any more or holds the
// address no longer.
func (s *Server) askMoot(ctx context.Context, row store.OutboxMail) (bool, error) {
	st := s.opts.Store
	asker, ok, err := st.AskedBy(ctx, row.ID)
	if err != nil || !ok {
		return !ok, err
	}
	users, err := st.Users(ctx)
	if err != nil {
		return false, err
	}
	var u, m store.User
	for _, x := range users {
		switch x.ID {
		case asker:
			u = x
		case row.UserID:
			m = x
		}
	}
	if u.ID == 0 || m.ID == 0 || u.Disabled || u.Expired(s.now()) || !s.mayResetFactorOf(ctx, m, u, s.now()) {
		return true, nil
	}
	// the address of today, not one that a removal still tells of changes
	emails, err := st.UserEmails(ctx)
	if err != nil {
		return false, err
	}
	return !strings.EqualFold(emails[m.ID].Verified(), row.Recipient), nil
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
