// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The password asked again (AP KeyLife v1.3, Block 9; docs/api-v1.md,
// "The password asked again"): a change that gives access asks for the
// password of the caller's user, and one that takes it away never does
// (D22-A). A session is asked unless a password was entered on it in the
// last 5 minutes (D17-A, D19-A), a window that every ask that passes
// slides on, to 30 minutes from the entry (AP SecondFactor v1.20, Block
// 30), the mark kept here, in memory (D29-A);
// an API key used directly is asked at every such change, the password's
// proof going with the request in the header X-Massimo-Password-Proof
// (D28-A), which POST /api/v1/login/start with the purpose proof, or
// POST /api/v1/login with it (D31-A), gives; for a user with a second
// factor both give it, and mark a session, only after the code
// (second_api.go). A key used directly makes
// keys and users without a way in freely (askMake; D21-A, D22-A). The
// refusal is 403 password_needed, never 401, which would sign the page
// out (D30-A). Calls through an integration, an open server and the
// command line on the box are never asked (D22-A). A key held to
// addresses whose switch is on, used directly, adds users, sets other
// users' passwords and gives them roles unasked (askManage; AP KeyLife
// v1.3, Block 12, D26-A, D45-A).

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// ProofHeader carries a proof of the caller's user's password with a
	// request that asks for it (AP KeyLife, D28-A): the proof POST
	// /api/v1/login/start with the purpose proof, or POST /api/v1/login
	// with it, answers, good once, for its user alone.
	ProofHeader = "X-Massimo-Password-Proof"
	// passwordFresh is how long a session is not asked after a password
	// was entered on it (D17-A): a proof's own life.
	passwordFresh = proofTTL
	// passwordCap is the longest a password's window slides on, from the
	// entry of the password (AP SecondFactor v1.20, Block 30; AP
	// Dropdowns D49-A, D124-A).
	passwordCap = 30 * time.Minute
)

// The ways a user can answer an ask, the refusal's param way (D30-A,
// D37-A): set the server's first password, enter its password, sign in
// through a provider again, or none of its own.
const (
	wayFirst    = "first"
	wayPassword = "password"
	wayProvider = "provider"
	wayCode     = "code"
	wayNone     = "none"
)

// passwordMarks is when a password was last entered on each session, and
// when an ask last passed on it, by the session's token id (D29-A), with
// the state of the password the user had then: in memory, so that a restart
// forgets every mark, at most maxTracked, those that have ended dropped
// first and then the oldest. An API key is never marked (D17-A). A
// password's mark counts only while the user still has that password
// (Server.marked). A code's marks (codeMarks) are of no password and keep
// the zero state, which nothing compares: each change that takes a fresh
// code asks for the password too.
//
// A mark stands passwordFresh after the later of the two, and never past
// passwordCap after the entry (AP SecondFactor v1.20, Block 30; AP
// Dropdowns D49-A, D124-A): an ask that passes renews it (renew), a
// password entered again restarts both (mark). A mark that is never
// renewed ends passwordFresh after the entry, as the code's marks
// (codeMarks, second_fresh.go) do: a one-time code's freshness stays fixed.
type passwordMarks struct {
	mu sync.Mutex
	at map[int64]passwordMark
}

// passwordMark is when a password was entered, when an ask last passed
// on the session, and which password it was.
type passwordMark struct {
	entered, last time.Time
	password      store.PasswordState
}

// end is when the mark ends: passwordFresh after the last ask that
// passed, at the latest passwordCap after the entry.
func (k passwordMark) end() time.Time {
	return minTime(k.last.Add(passwordFresh), k.entered.Add(passwordCap))
}

// minTime is the earlier of two times.
func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

// mark notes the password of the state entered on the session id at now,
// which restarts the window and its cap.
func (m *passwordMarks) mark(id int64, now time.Time, password store.PasswordState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.at == nil {
		m.at = map[int64]passwordMark{}
	}
	if _, ok := m.at[id]; !ok && len(m.at) >= maxTracked {
		var oldest int64
		var first time.Time
		for k, mk := range m.at {
			if !now.Before(mk.end()) {
				delete(m.at, k)
			} else if first.IsZero() || mk.last.Before(first) {
				oldest, first = k, mk.last
			}
		}
		if len(m.at) >= maxTracked {
			delete(m.at, oldest)
		}
	}
	m.at[id] = passwordMark{entered: now, last: now, password: password}
}

// until is when the session id's mark ends, the state of the password it
// is of, and whether its time stands at now; one that has ended is
// forgotten. Whether a password's mark is still of the user's password,
// Server.marked says.
func (m *passwordMarks) until(id int64, now time.Time) (time.Time, store.PasswordState, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mk, ok := m.at[id]
	if !ok {
		return time.Time{}, store.PasswordState{}, false
	}
	end := mk.end()
	if !now.Before(end) {
		delete(m.at, id)
		return time.Time{}, store.PasswordState{}, false
	}
	return end, mk.password, true
}

// follow takes the session id's mark from the password of the state from
// to that of to: the session wrote the new one itself. The times stand.
func (m *passwordMarks) follow(id int64, from, to store.PasswordState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mk, ok := m.at[id]; ok && mk.password == from {
		mk.password = to
		m.at[id] = mk
	}
}

// renew notes an ask that passed on the session id at now, which slides
// the window on, to the cap; a mark that has ended is not brought back.
func (m *passwordMarks) renew(id int64, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mk, ok := m.at[id]; ok && now.Before(mk.end()) && now.After(mk.last) {
		mk.last = now
		m.at[id] = mk
	}
}

// forget drops the session id's mark: a sign-out, a revoke, or the
// caller's DELETE /api/v1/me/password-mark (D29-A, D38-A).
func (m *passwordMarks) forget(id int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.at, id)
}

// askKind is what a change asks: askGive gives access and asks every
// bearer; askMake makes a key, or a user without a way in, and asks a
// session alone, a key used directly making them freely (D21-A, D22-A);
// askManage gives another user access, a user added with a password, a
// password set or a role given (the rows the docs' table marks S), and
// asks as askGive but of an API key used directly whose switch is on
// and whose list of addresses is not empty (switched; D26-A, D45-A).
type askKind int

const (
	askGive askKind = iota
	askMake
	askManage
)

// switched reports whether the request's bearer is an API key used
// directly, held to addresses, whose switch to manage other users is on
// (AP KeyLife v1.3, D26-A, D45-A): a session made from it is not.
func switched(p *principal) bool {
	return p.named() && p.token.Kind == store.TokenAPI && p.token.ManagesUsers && len(p.token.AllowedFrom) > 0
}

// askNow is the time of the marks and of the proofs the asks redeem:
// Options.askClock's, else the real one.
func (s *Server) askNow() time.Time {
	if s.opts.askClock != nil {
		return s.opts.askClock()
	}
	return time.Now()
}

// unasked reports whether the request's caller is never asked: the asks
// off for the tests that predate them (Options.asksOff, D40-A), a server
// without regular users or without a store, and a call through an
// integration (D22-A).
func (s *Server) unasked(r *http.Request) bool {
	p := principalOf(r)
	return s.opts.asksOff || !p.named() || p.throughIntegration()
}

// followAll takes every mark of the password of the state from to that of
// to: the same password, its stored record upgraded. A state is one
// user's, its hash salted.
func (m *passwordMarks) followAll(from, to store.PasswordState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, mk := range m.at {
		if mk.password == from {
			mk.password = to
			m.at[id] = mk
		}
	}
}

// marked is the mark of the session id of the user that counts at now:
// when it ends and the state of its password, false where there is none,
// its time is over, or the user's password is another since.
func (s *Server) marked(ctx context.Context, id, user int64, now time.Time) (time.Time, store.PasswordState, bool, error) {
	end, password, ok := s.marks.until(id, now)
	if !ok {
		return time.Time{}, store.PasswordState{}, false, nil
	}
	stands, err := s.opts.Store.PasswordStands(ctx, user, password)
	if err != nil || !stands {
		return time.Time{}, store.PasswordState{}, false, err
	}
	return end, password, true, nil
}

// asks is a change's ask for the password, after the request was read and
// the caller's rights and the target were checked, before anything is
// written (D32-A): nil where the caller is never asked (unasked), for a
// session marked within passwordFresh with the password the user still
// has, and for askMake with an API key as the bearer; else a proof in ProofHeader that stands, the user's own,
// passes, spent at once even where the write then fails, and marks a
// session; a proof that does not stand, a password changed or removed
// since among the ways, is 403 password_proof_wrong, and none 403
// password_needed with the user and how it can answer (way).
func (s *Server) asks(r *http.Request, k askKind) error {
	_, err := s.asksBy(r, k)
	return err
}

// asksBy is asks, with the state of the password that let the request
// through, a mark's or a proof's, nil where none was needed: what one's
// own password write, and a change that waits for the client after the
// ask, expect the user to have still.
func (s *Server) asksBy(r *http.Request, k askKind) (*store.PasswordState, error) {
	if s.unasked(r) {
		return nil, nil
	}
	p := principalOf(r)
	now := s.askNow()
	session := p.token.Kind == store.TokenSession
	if session {
		_, password, ok, err := s.marked(r.Context(), p.token.ID, p.user.ID, now)
		if err != nil {
			return nil, fail(http.StatusInternalServerError, "%v", err)
		}
		if ok {
			// the window slides (Block 30), also where the handler then
			// fails: the ask passed, and the password was entered
			s.marks.renew(p.token.ID, now)
			return &password, nil
		}
	}
	if k == askMake && p.token.Kind == store.TokenAPI || k == askManage && switched(p) {
		return nil, nil
	}
	if proof := r.Header.Get(ProofHeader); proof != "" {
		spent, ok, err := s.redeemOwn(r, proof, p.user.ID, now)
		if err != nil {
			return nil, fail(http.StatusInternalServerError, "%v", err)
		}
		if !ok {
			return nil, refuse(http.StatusForbidden, codePasswordProofWrong)
		}
		if session {
			s.marks.mark(p.token.ID, spent.entered(), spent.password)
		}
		return &spent.password, nil
	}
	return nil, s.passwordNeeded(r.Context(), p.user)
}

// passwordNeeded is the ask of user u: enter the password.
func (s *Server) passwordNeeded(ctx context.Context, u store.User) error {
	return refuse(http.StatusForbidden, codePasswordNeeded, u.Name, s.way(ctx, u))
}

// asksWayIn is asks for a request that sets a way in, a password, an
// identity or a sign-in provider: nothing is asked while the server has
// never had a password or a provider's account (store.WayInEver; D23-A,
// D36-A), so that its first one is set as the bootstrap's key or a
// server of providers alone sets it; a store that cannot say fails
// closed, as asked.
func (s *Server) asksWayIn(r *http.Request, k askKind) error {
	_, err := s.asksWayInBy(r, k)
	return err
}

// asksWayInBy is asksWayIn, with what asksBy returns.
func (s *Server) asksWayInBy(r *http.Request, k askKind) (*store.PasswordState, error) {
	if s.unasked(r) {
		return nil, nil
	}
	ever, err := s.opts.Store.WayInEver(r.Context())
	if err != nil {
		s.log.Warn("api: the first way in not read; the change is asked", "error", err)
	} else if !ever {
		return nil, nil
	}
	return s.asksBy(r, k)
}

// roleBeyond reports whether giving a user the role to in place of was
// gives it more (AP KeyLife v1.3, Block 10): the owner, which holds
// every capability; an enabled role in place of a disabled one, which
// let the user in to nothing; or a capability was's role does not hold.
// A role not found counts as beyond; the store refuses it after.
func roleBeyond(roles []store.Role, to, was string) bool {
	switch {
	case to == was || was == store.RoleOwner:
		return false
	case to == store.RoleOwner:
		return true
	}
	if !slices.ContainsFunc(roles, func(r store.Role) bool { return r.Key == to }) {
		return true
	}
	old, next := roleOf(roles, was), roleOf(roles, to)
	if old.Disabled && !next.Disabled {
		return true
	}
	for _, c := range next.Capabilities {
		if !slices.Contains(old.Capabilities, c) {
			return true
		}
	}
	return false
}

// provedOwn marks the caller's session where it proved its own password
// (D35-A): the proof or the current password of PUT /api/v1/users/{own},
// one entry, as the header's proof is, from at, when the password was
// entered: a proof's issue, the request's moment for the current password.
func (s *Server) provedOwn(r *http.Request, at time.Time, password store.PasswordState) {
	if p := principalOf(r); p.named() && p.token.Kind == store.TokenSession {
		s.marks.mark(p.token.ID, at, password)
	}
}

// way is how user u can answer an ask (D30-A, D37-A): first while the
// server has never had a way in (D36-A), password for a user with one,
// provider for one with an account at a sign-in provider, code for one who
// signs in with one-time codes alone (AP SecondFactor v1.15, D119-A), none
// else; a store that cannot say counts as password, the common case.
func (s *Server) way(ctx context.Context, u store.User) string {
	st := s.opts.Store
	if ever, err := st.WayInEver(ctx); err == nil && !ever {
		return wayFirst
	}
	if u.HasPassword {
		return wayPassword
	}
	ids, err := st.Identities(ctx, u.ID)
	switch {
	case err != nil:
		return wayPassword
	case len(ids) > 0:
		return wayProvider
	}
	if c, ok, err := st.SetupCodeOf(ctx, u.ID); err == nil && ok && c.ReplacesPassword && c.Good(time.Now()) {
		return wayCode
	}
	return wayNone
}

// noteWayIn latches the server's first way in once a password or an
// identity is set through the API (store.NoteWayIn; D36-A); a failure is
// logged, the next check finding the way in by its query.
func (s *Server) noteWayIn(ctx context.Context) {
	if err := s.opts.Store.NoteWayIn(ctx); err != nil {
		s.log.Warn("api: the first way in not noted", "error", err)
	}
}

// forgetPasswordMark handles DELETE /api/v1/me/password-mark: the
// caller's session forgets when a password was last entered on it, so
// that its next change asks (D29-A); the page sends it when the app
// leaves the screen (D38-A). A key, and a caller without a session,
// have nothing to forget: 204 all the same.
func (s *Server) forgetPasswordMark(w http.ResponseWriter, r *http.Request) error {
	if p := principalOf(r); p.named() && p.token.Kind == store.TokenSession {
		auditTarget(r, "user:"+p.user.Name)
		s.forgetMarks(p.token.ID)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// errJudgeAgain is a store's update callback giving up a write: the row it
// is to write is not the row the change was judged on. The callback asks
// nothing and reads nothing, since its transaction holds the store's one
// connection; the caller judges and asks after it, and writes once more.
var errJudgeAgain = errors.New("server: the row has changed since it was judged")

// judgedAlike reports whether two reads of a user are alike in all that
// judging a change of it rests on: what the caller may manage (mayManage)
// and whether the change gives access.
func judgedAlike(a, b store.User) bool {
	return a.ID == b.ID && a.Role == b.Role && a.GuestRole == b.GuestRole && a.IntegrationID == b.IntegrationID &&
		a.Disabled == b.Disabled && a.ExpiresAt.Equal(b.ExpiresAt)
}

// askRoute is a write route of the people, the sign-ins and the server's
// backups, with what of it asks for the password and what never does:
// the table of docs/api-v1.md, "The password asked again", in words, a
// test holding the two and the routes registered to each other (AP
// KeyLife v1.3, Block 10, D22-A, D33-A).
type askRoute struct {
	route string // the method and the pattern, as api( registers it
	asks  string // what asks, "–" for nothing
	never string // what never asks, "–" for nothing
}

// askRoutes is every write route registered with users, passwords,
// guests, roles, roles.disable, capabilities, auth, integrations,
// settings, mail, backup.server or owner, and every write route of the users
// and their identities, in the order of docs/api-v1.md's table. The stay
// routes are under guests since a scoped maker gives stays (AP Apartments
// v1.4, Block 9e); a stay given asks, a change only where the stay grows
// (an earlier start, a later end, an end or a start removed), an end
// never (D58-A).
var askRoutes = []askRoute{
	{"POST /api/v1/users", "with a password, a record or a one-time code (S); without any, a session", "a key used directly, a user without a password"},
	{"POST /api/v1/invitations", "always, from a session alone", "–"},
	{"PUT /api/v1/users/{name}", "a password or a record, one's own or another's (S for another's); a role beyond the user's, or an enabled one for a disabled (S); a disabled user enabled; an end later, or removed; bound_by_maker or scoped cleared; email, one's own with current_password or a proof and never on a session's mark, another's as any change that gives", "the display name; disabling; a narrower role; an earlier end; a password removed"},
	{"DELETE /api/v1/users/{name}", "–", "always"},
	{"POST /api/v1/users/{name}/register", "–", "always: it stores nothing"},
	{"POST /api/v1/users/{name}/second-factor", "always", "–"},
	{"PUT /api/v1/users/{name}/second-factor", "the password no longer the one its secret was asked with", "else: its secret was asked for"},
	{"DELETE /api/v1/users/{name}/second-factor", "always, from a session alone", "–"},
	{"POST /api/v1/users/{name}/second-factor/recovery", "always, from a session alone", "–"},
	{"POST /api/v1/users/{name}/second-factor/code", "always, from a session alone", "–"},
	{"PUT /api/v1/users/{name}/second-factor/provider", "always, from a session alone", "–"},
	{"POST /api/v1/users/{name}/email/verify", "–", "always: it mails the stored address that waits alone"},
	{"POST /api/v1/users/{name}/tokens", "a session; idle_exempt true; manages_users true", "a key used directly otherwise"},
	{"PUT /api/v1/users/{name}/tokens/{id}", "always", "–"},
	{"POST /api/v1/users/{name}/tokens/{id}/rekey", "always", "–"},
	{"DELETE /api/v1/users/{name}/tokens/{id}", "–", "always"},
	{"POST /api/v1/users/{name}/identities", "always", "–"},
	{"PUT /api/v1/users/{name}/identities/{id}", "always", "–"},
	{"DELETE /api/v1/users/{name}/identities/{id}", "where an address goes with it, as for a removal of the address", "else"},
	{"POST /api/v1/users/{name}/identities/link/{key}", "–", "always: the confirmation asks"},
	{"POST /api/v1/users/{name}/identities/link/pending/{code}", "always", "–"},
	{"DELETE /api/v1/users/{name}/identities/link/pending/{code}", "–", "always"},
	{"PUT /api/v1/me/profile", "a password or a record, one's own or another's (S for another's); a role beyond the user's, or an enabled one for a disabled (S); a disabled user enabled; an end later, or removed; bound_by_maker or scoped cleared; email, one's own with current_password or a proof and never on a session's mark, another's as any change that gives", "the display name; disabling; a narrower role; an earlier end; a password removed"},
	{"POST /api/v1/me/profile/email/verify", "–", "always: it mails the stored address that waits alone"},
	{"POST /api/v1/me/profile/register", "–", "always: it stores nothing"},
	{"POST /api/v1/me/profile/second-factor", "always", "–"},
	{"PUT /api/v1/me/profile/second-factor", "the password no longer the one its secret was asked with", "else: its secret was asked for"},
	{"DELETE /api/v1/me/profile/second-factor", "always, from a session alone", "–"},
	{"POST /api/v1/me/profile/second-factor/recovery", "always, from a session alone", "–"},
	{"POST /api/v1/me/profile/second-factor/code", "always, from a session alone", "–"},
	{"PUT /api/v1/me/profile/second-factor/provider", "always, from a session alone", "–"},
	{"POST /api/v1/me/profile/tokens", "a session; idle_exempt true; manages_users true", "a key used directly otherwise"},
	{"PUT /api/v1/me/profile/tokens/{id}", "always", "–"},
	{"POST /api/v1/me/profile/tokens/{id}/rekey", "always", "–"},
	{"DELETE /api/v1/me/profile/tokens/{id}", "–", "always"},
	{"POST /api/v1/me/profile/identities", "always", "–"},
	{"PUT /api/v1/me/profile/identities/{id}", "always", "–"},
	{"DELETE /api/v1/me/profile/identities/{id}", "where an address goes with it, as for a removal of the address", "else"},
	{"POST /api/v1/me/profile/identities/link/{key}", "–", "always: the confirmation asks"},
	{"POST /api/v1/me/profile/identities/link/pending/{code}", "always", "–"},
	{"DELETE /api/v1/me/profile/identities/link/pending/{code}", "–", "always"},
	{"POST /api/v1/providers", "always", "–"},
	{"PUT /api/v1/providers/{key}", "unless its one field is enabled false", "disabling"},
	{"DELETE /api/v1/providers/{key}", "–", "always"},
	{"POST /api/v1/roles", "always", "–"},
	{"PUT /api/v1/roles/{key}", "a capability added; the guest flag taken away", "the name; capabilities removed; the guest flag set"},
	{"DELETE /api/v1/roles/{key}", "–", "always"},
	{"PUT /api/v1/roles/{key}/labels/{lang}", "–", "always"},
	{"DELETE /api/v1/roles/{key}/labels/{lang}", "–", "always"},
	{"PUT /api/v1/roles/{key}/disabled", "false", "true"},
	{"PUT /api/v1/capabilities/{key}", "enabling", "disabling"},
	{"PUT /api/v1/capabilities/{key}/second-factor", "always", "–"},
	{"POST /api/v1/integrations/{uuid}/approve", "always", "–"},
	{"POST /api/v1/integrations/{uuid}/refuse", "–", "always"},
	{"POST /api/v1/integrations/{uuid}/accept-instance", "always", "–"},
	{"PUT /api/v1/integrations/{uuid}", "a capability added to max_caps; state active from disabled; units_to_integrations turned on", "the name; a narrower maximum; disabling; units_to_integrations turned off"},
	{"PUT /api/v1/integrations/{uuid}/users/{id}", "a user linked", "null"},
	{"DELETE /api/v1/integrations/{uuid}", "–", "always"},
	{"POST /api/v1/maintenance/on", "always, from a session alone", "–"},
	{"POST /api/v1/auth/end-sessions", "always, from a session alone", "–"},
	{"POST /api/v1/auth/remove-passwords", "always, from a session alone", "–"},
	{"POST /api/v1/auth/confirm-addresses", "always, from a session alone", "–"},
	{"PUT /api/v1/settings", "auth.key_idle_days changed; auth.password_login turned on", "every other key"},
	{"PUT /api/v1/mail", "always; where mail goes, silencing it and the reset ask the password itself", "–"},
	{"POST /api/v1/mail/dismiss", "the password itself", "–"},
	{"POST /api/v1/mail/test", "–", "always: it uses the stored settings alone"},
	{"POST /api/v1/server-backups", "–", "always"},
	{"POST /api/v1/server-backups/upload", "always", "–"},
	{"POST /api/v1/server-backups/key-file/settle", "–", "always"},
	{"PUT /api/v1/server-backups/{id}/pin", "–", "always"},
	{"POST /api/v1/server-backups/{id}/check", "–", "always"},
	{"DELETE /api/v1/server-backups/{id}", "–", "always"},
	{"PUT /api/v1/server-backups/{id}/copies/{target}", "–", "always"},
	{"DELETE /api/v1/server-backups/{id}/copies/{target}", "–", "always"},
	{"POST /api/v1/server-backups/{id}/copies/{target}/pull", "always", "–"},
	{"POST /api/v1/server-backups/{id}/retry", "a failed copy on a local target where none on a local target is there, put again from another", "a copy from one on a local target; a copy to another target; a backup made again"},
	{"POST /api/v1/server-backup-targets", "–", "always"},
	{"PUT /api/v1/server-backup-targets/{uuid}", "–", "always"},
	{"DELETE /api/v1/server-backup-targets/{uuid}", "–", "always"},
	{"POST /api/v1/server-backup-targets/{uuid}/test", "–", "always"},
	{"POST /api/v1/server-backup-keys", "always", "–"},
	{"POST /api/v1/server-backup-keys/{uuid}/confirm", "always", "–"},
	{"PUT /api/v1/server-backup-keys/{uuid}", "–", "always"},
	{"DELETE /api/v1/server-backup-keys/{uuid}", "–", "always"},
	{"POST /api/v1/server-backups/{id}/restore/plan", "–", "always"},
	{"POST /api/v1/server-backups/{id}/restore", "always", "the plan"},
	{"POST /api/v1/server-backups/{id}/check-key", "–", "always"},
	{"POST /api/v1/setup/backup", "–", "always: the open server alone"},
	{"POST /api/v1/setup/backup/list", "–", "always: the open server alone"},
	{"POST /api/v1/setup/backup/fetch", "–", "always: the open server alone"},
	{"POST /api/v1/setup/backup/plan", "–", "always: the open server alone"},
	{"POST /api/v1/setup/backup/restore", "–", "always: the open server alone"},
	{"POST /api/v1/apartments/{id}/users/{name}/stays", "always", "–"},
	{"PUT /api/v1/apartments/{id}/users/{name}/stays/{stay}", "an earlier start, a later end, an end or a start removed", "a stay that shrinks or does not change"},
	{"DELETE /api/v1/apartments/{id}/users/{name}/stays/{stay}", "–", "always"},
}
