// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The password reset by mail (AP Mail v1.0, Block 10; docs/api-v1.md,
// "Password reset by mail"), off until an owner turns it on:
//
//	GET  /api/v1/password-reset                  → {"offered": …}
//	POST /api/v1/password-reset  {name}          → 202 {"ok": true}
//	POST /api/v1/mail-links/register, …/redeem   the link's (mail_links.go)
//
// The request is anyone's. It takes a login name or an address, and its
// answer says nothing of either: the accounts are looked up after it is
// out (resetRequested), and whatever a limit or a rule keeps from being
// mailed is kept from the answer too. Who may be reset (resetMay) is judged
// when the mail is queued, again when it is sent, and again when the link
// registers and redeems, the last inside the transaction that writes the
// password. A redeem opens no session, leaves a second factor as it is, and
// asks a factor's code where the user has one.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// resetLife is how long a reset link works.
	resetLife = 30 * time.Minute
	// resetHold is how long an address is confirmed before a reset goes to
	// it, the first one too, and one a provider confirmed.
	resetHold = 24 * time.Hour
	// resetsPerHour requests of one client address (an IPv6 client's /64)
	// are looked up within an hour, and as many reset mails of one account
	// queued.
	resetsPerHour = 3
	// resetJobs is the most requests looked up at once; one beyond is
	// dropped.
	resetJobs = 8
	// resetNameMax is the longest login name or address a request takes.
	resetNameMax = 254
)

// resetAlwaysExcluded reports whether no reset by mail ever goes to users of
// the role (D21): owner, the integrations' role, and every role that holds a
// capability no integration may be given. The setting cannot lift it.
func resetAlwaysExcluded(role store.Role) bool {
	if role.Key == store.RoleOwner || role.Key == store.RoleIntegration {
		return true
	}
	return slices.ContainsFunc(heldCaps(setOf(role.Capabilities), nil), func(c string) bool { return !slices.Contains(integrationCeiling, c) })
}

// resetMay is whether the user of f may be reset by mail at now: mail and
// the reset on and no restore's hold, the account one resetAdmits, and its
// address confirmed for resetHold. It is the one judgement of the request, of
// the mail as it is sent, and of the link as it registers and redeems. It
// reads nothing but f, so that a transaction can judge it.
func resetMay(f store.ResetFacts, now time.Time) bool {
	return f.On() && resetAdmits(f, now) && !now.Before(f.Email.SettledAt().Add(resetHold))
}

// resetAdmits is what of the account of f a reset by mail asks: the user
// enabled and not ended, no integration's, with a password (D22), its role not
// excluded (D21), with a second factor where the role needs one, and a
// verified address. An account without a password is admitted besides where a
// removal of all passwords marked it and the address in effect was confirmed
// before the mark's cut-off (AP IncidentTools, Block 13; D11-A, Mail.D48-H).
// What the role needs is judged by its own capabilities, also while the role
// or one of them is switched off: whoever got the password meanwhile would
// set up the factor at the sign-in once it is on again.
func resetAdmits(f store.ResetFacts, now time.Time) bool {
	u := f.User
	switch {
	case u.Disabled || u.Expired(now) || u.IntegrationID != 0:
		return false
	case resetAlwaysExcluded(f.Role) || slices.Contains(f.Mail.ResetExcluded, f.Role.Key):
		return false
	case f.Email.Verified() == "":
		return false
	case !u.HasPassword && (f.ResetBefore.IsZero() || !f.Email.SettledAt().Before(f.ResetBefore)):
		return false
	}
	if u.HasFactor {
		return true
	}
	held := heldCaps(setOf(f.Role.Capabilities), nil)
	return !slices.ContainsFunc(held, func(c string) bool { return slices.Contains(f.Marked, c) })
}

// resetJitter is the most a request's lookup waits after its answer.
const resetJitter = 200 * time.Millisecond

// resetPause is how long one lookup waits.
func resetPause() time.Duration { return rand.N(resetJitter) }

// resetOffered reports whether the server can mail a reset as things stand:
// the reset on, mail on with a password that opens where one is wanted, and
// an https public address.
func (s *Server) resetOffered(ctx context.Context) (bool, error) {
	m, secret, on, err := s.mailSetup(ctx)
	if err != nil {
		return false, err
	}
	return on && m.Reset && s.mailPublicURL() != "" && !s.opts.Store.ReadOnly() &&
		(m.User == "" || secret.Set && !secret.Lost), nil
}

// getPasswordReset handles GET /api/v1/password-reset: whether the sign-in's
// card offers the reset.
func (s *Server) getPasswordReset(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.userStore(); err != nil {
		return err
	}
	offered, err := s.resetOffered(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"offered": offered})
	return nil
}

// postPasswordReset handles POST /api/v1/password-reset.
func (s *Server) postPasswordReset(w http.ResponseWriter, r *http.Request) error {
	// anybody may send this: only a request that is looked up has a row
	a := auditOf(r)
	if a != nil {
		a.skip = true
	}
	if _, err := s.userStore(); err != nil {
		return err
	}
	ctx := r.Context()
	ip := s.clientIP(r)
	net := callerNet(ip)
	if err := s.lockedOut(w, ctx, store.LockoutAddr(net), ""); err != nil {
		return err
	}
	if full := store.LockoutAddr(ip); full != store.LockoutAddr(net) {
		if err := s.lockedOut(w, ctx, full, ""); err != nil {
			return err
		}
	}
	var req struct {
		Name string `json:"name"`
	}
	err := decodeLink(w, r, &req)
	// what was asked for is in no row, whatever the body held
	if a != nil {
		a.body, a.bodyLen = nil, 0
	}
	if err != nil {
		return err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > resetNameMax || strings.ContainsFunc(name, unicode.IsControl) {
		return fail(http.StatusBadRequest, "body must have \"name\", a login name or an address")
	}
	admitted := s.resetByAddress.allow(net, s.mailClock().Now())
	if admitted && a != nil {
		a.skip = false
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"ok": true})
	// the answer is out before anything is looked up
	_ = http.NewResponseController(w).Flush()
	if admitted {
		s.resetRequested(name, ip)
	}
	return nil
}

// resetRequested looks up who the request named and mails them, beside the
// request, which waits for none of it.
func (s *Server) resetRequested(name, from string) {
	select {
	case s.resetSlots <- struct{}{}:
	default:
		s.log.Warn("mail: a password reset not sent: too many requests at once", "remote", from)
		return
	}
	tracked := s.track()
	if tracked == nil {
		<-s.resetSlots
		s.log.Warn("mail: a password reset not sent: the server is stopping")
		return
	}
	s.notices.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.notices.Done()
		defer func() { <-s.resetSlots }()
		defer s.logPanic("mail: a password reset panicked")
		ctx, cancel := context.WithTimeout(context.WithoutCancel(tracked), noticeTimeout)
		defer cancel()
		// what is done for a known name writes more than for an unknown
		// one: a random wait, the same for both, keeps the next request
		// from telling them apart by when it waited for the store
		select {
		case <-time.After(s.opts.resetPause()):
		case <-tracked.Done():
			return
		}
		if h := s.opts.resetLooking; h != nil {
			h(ctx)
		}
		s.mailResets(ctx, name, from)
	}()
}

// mailResets mails a reset to the account of the login name and to every
// account whose confirmed address name is (D23-D).
func (s *Server) mailResets(ctx context.Context, name, from string) {
	failed := func(err error) { s.log.Warn("mail: a password reset not sent", "error", err) }
	if offered, err := s.resetOffered(ctx); err != nil || !offered {
		if err != nil {
			failed(err)
		}
		return
	}
	st := s.opts.Store
	ids := map[int64]bool{}
	u, ok, err := st.User(ctx, name)
	if err != nil {
		failed(err)
		return
	}
	if ok {
		ids[u.ID] = true
	}
	emails, err := st.UserEmails(ctx)
	if err != nil {
		failed(err)
		return
	}
	for id, e := range emails {
		if e.Owns(name) {
			ids[id] = true
		}
	}
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		if err := s.mailReset(ctx, id, from); err != nil {
			failed(err)
		}
	}
}

// mailReset queues the reset mail of one user, where the user may be reset
// and the limits allow it.
func (s *Server) mailReset(ctx context.Context, userID int64, from string) error {
	st := s.opts.Store
	now := s.mailClock().Now()
	f, ok, err := st.ResetFacts(ctx, userID)
	if err != nil || !ok || !resetMay(f, now) {
		return err
	}
	key := strconv.FormatInt(userID, 10)
	if s.resetByAccount.wait(key, now) > 0 {
		s.log.Info("mail: a password reset not sent: the account's limit", "user", f.User.Name)
		return nil
	}
	link, hash, err := s.mintMailLink(store.LinkReset, resetLife)
	if err != nil {
		return err
	}
	subject, body, err := s.mailText(ctx, userID, store.KindResetMail, map[string]string{"link": link, "user": f.User.Name})
	if err != nil {
		return err
	}
	expires := now.Add(resetLife)
	res, err := s.queueMail(ctx, outgoingMail{Kind: store.KindResetMail, To: f.Email.Verified(), UserID: userID, Subject: subject, Body: body, Expires: expires,
		add: func(ctx context.Context, row store.OutboxMail, body string, since time.Time, admit func([]store.OutboxMail) error) (string, error) {
			return st.QueueReset(ctx, hash, expires, row, body, since, func(f store.ResetFacts) bool { return resetMay(f, now) }, admit)
		}})
	switch {
	case errors.Is(err, store.ErrResetRefused), errors.Is(err, store.ErrResetRecent):
		s.log.Info("mail: a password reset not sent", "user", f.User.Name, "why", err)
		return nil
	case err != nil:
		return err
	case res != mailQueued:
		return nil
	}
	s.resetByAccount.allow(key, now)
	if _, err := st.Audit(ctx, store.AuditEntry{Time: time.Now(), Remote: from, Action: "password_reset.mail", Target: "user:" + f.User.Name,
		Detail: json.RawMessage(`{}`), Result: store.ResultOK}); err != nil {
		s.log.Error("api: audit row not written", "action", "password_reset.mail", "error", err)
	}
	return nil
}

// resetMoot reports whether the reset mail of row is for nothing by now.
func (s *Server) resetMoot(ctx context.Context, row store.OutboxMail) (bool, error) {
	f, ok, err := s.opts.Store.ResetFacts(ctx, row.UserID)
	if err != nil {
		return false, err
	}
	return !ok || !resetMay(f, s.mailClock().Now()) || !f.Email.Owns(row.Recipient), nil
}

// resetPassword is the password a redeem of a reset sends: the record of
// OPAQUE's registration, or the password itself where that is taken, checked
// as any new password is.
func (s *Server) resetPassword(r *http.Request, u store.User, req linkRedeemRequest) (store.NewPassword, error) {
	var none store.NewPassword
	ctx := r.Context()
	st := s.opts.Store
	switch {
	case (req.Record == "") == (req.Password == ""):
		return none, fail(http.StatusBadRequest, "body must have either \"record\" or \"password\"")
	case req.Record != "":
		b, err := opaqueB64.DecodeString(req.Record)
		if err != nil {
			return none, fail(http.StatusBadRequest, "record: not base64url: %v", err)
		}
		pw, err := st.RecordPassword(b, req.KSF)
		if err != nil {
			return none, passwordFail(err)
		}
		return pw, nil
	}
	if !st.PasswordLogin(ctx) {
		return none, refuse(http.StatusForbidden, codeLoginPasswordOff)
	}
	if err := s.newPassword(r, req.Password, u.Name, u.DisplayName); err != nil {
		return none, err
	}
	pw, err := st.TypedPassword(ctx, req.Password)
	if err != nil {
		return none, passwordFail(err)
	}
	return pw, nil
}

// resetCode judges the code of the second factor of u that a redeem gives,
// or a recovery code. A wrong one counts against the factor, which closes to
// codes as at the sign-in, against the client's address and against the
// link's own tries, never against the name: whoever only has the link, or
// only types wrong passwords, keeps nobody out. A missing code counts for
// nothing. The caller holds factorMu.
func (s *Server) resetCode(w http.ResponseWriter, r *http.Request, u store.User, token, given string) error {
	ctx := r.Context()
	ip := s.clientIP(r)
	// an IPv6 client's by its /64, as the link routes count
	addrKey := store.LockoutAddr(callerNet(ip))
	if err := s.lockedOut(w, ctx, addrKey, ""); err != nil {
		return err
	}
	f, ok, err := s.opts.Store.Factor(ctx, u.ID)
	code, recovery := given, ""
	if store.RecoveryForm(code) {
		code, recovery = "", code
	}
	switch {
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	case !ok:
		return linkGone()
	case given == "":
		return refuse(http.StatusForbidden, code2FACodeNeeded)
	case f.SecretLost:
		return refuse(http.StatusForbidden, code2FAFactorLost)
	case recovery == "" && f.CodesClosed():
		return refuse(http.StatusForbidden, code2FACodesClosed)
	}
	right, failures, err := s.judgeFactor(ctx, f, code, recovery)
	switch {
	case errors.Is(err, store.ErrNoFactor):
		return linkGone()
	case errors.Is(err, store.ErrFactorLost):
		return refuse(http.StatusForbidden, code2FAFactorLost)
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	case !right:
		s.tellFactor(u.ID, factorWrongCode, toldBy{cause: causeWrongCode, from: ip}, map[string]any{"address": ip})
		if s.limiter.fail(ctx, addrKey) {
			s.logLockout(ip, "logins")
		}
		s.noteWrongCode(ctx, u, ip, failures)
		// wrong codes and registrations together: the link's fifth is its last
		if _, _, err := s.opts.Store.RegisterMailLink(ctx, store.LinkHash(token), store.LinkReset, linkRegisterMost-1, s.mailClock().Now()); err != nil {
			s.log.Warn("mail: a wrong code not counted on its link", "user", u.Name, "error", err)
		}
		return refuse(http.StatusForbidden, code2FACodeWrong)
	}
	if recovery != "" {
		s.recoveryUsed(ctx, u, toldBy{cause: causeMailReset, from: ip, actor: u.Name})
	}
	return nil
}

// redeemReset is the redeem of a reset link (mail_links.go): it sets the
// new password, ends the user's sessions and API keys (D24), and tells the
// user. It opens no session.
func (s *Server) redeemReset(w http.ResponseWriter, r *http.Request, c linkCaller, req linkRedeemRequest, l store.MailLink) error {
	ctx := r.Context()
	st := s.opts.Store
	now := s.mailClock().Now()
	f, ok, err := st.ResetFacts(ctx, l.UserID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || !resetMay(f, now) || !f.Email.Owns(l.Address) {
		return s.refuseLink(ctx, c)
	}
	pw, err := s.resetPassword(r, f.User, req)
	if err != nil {
		return err
	}
	// as the enrolment does, so that no factor comes between the code and
	// the password
	s.factorMu.Lock()
	defer s.factorMu.Unlock()
	if h := s.opts.resetLocked; h != nil {
		h(ctx)
	}
	// everything else judged again once the lock is had, before the code: a
	// recovery code is spent on no redeem that would be refused anyway
	if _, ok, err := st.MailLink(ctx, store.LinkHash(req.Token), s.mailClock().Now()); err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	} else if !ok {
		return s.refuseLink(ctx, c)
	}
	f, ok, err = st.ResetFacts(ctx, l.UserID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || !resetMay(f, now) || !f.Email.Owns(l.Address) {
		return s.refuseLink(ctx, c)
	}
	judged := false
	if f.User.HasFactor {
		if err := s.resetCode(w, r, f.User, req.Token, req.Code); err != nil {
			return err
		}
		judged = true
	}
	if h := s.opts.resetWriting; h != nil {
		h(ctx)
	}
	var ended []int64
	_, _, err = s.redeemMailLink(context.WithoutCancel(ctx), store.LinkReset, req.Token, func(tx *sql.Tx, l store.MailLink) error {
		f, ok, err := st.ResetFactsIn(ctx, tx, l.UserID)
		if err != nil {
			return err
		}
		if !ok || !resetMay(f, now) || !f.Email.Owns(l.Address) || f.User.HasFactor && !judged {
			return linkGone()
		}
		ended, err = st.ResetPasswordIn(ctx, tx, l.UserID, pw)
		return err
	})
	if err != nil {
		var he *httpError
		if errors.As(err, &he) {
			return err
		}
		return fail(http.StatusInternalServerError, "%v", err)
	}
	s.passwordWasReset(r, f.User, ended)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// passwordWasReset is what follows a reset's password written: the ended
// sessions are forgotten, the user is told, with the accounts at sign-in
// providers that stay linked, and the log has the line the owners see.
func (s *Server) passwordWasReset(r *http.Request, u store.User, ended []int64) {
	ctx := context.WithoutCancel(r.Context())
	for _, id := range ended {
		s.forgetMarks(id)
	}
	s.streamNudge.nudge()
	// the new password is the user's: what wrong ones locked is lifted for
	// the name, never for an address
	s.limiter.forgive(ctx, store.LockoutUser(u.Name))
	linked := []string{}
	ids, err := s.opts.Store.Identities(ctx, u.ID)
	if err != nil {
		s.log.Warn("mail: the linked accounts not read", "user", u.Name, "error", err)
	}
	for _, i := range ids {
		if !slices.Contains(linked, i.Provider) {
			linked = append(linked, i.Provider)
		}
	}
	list := "–"
	if len(linked) > 0 {
		list = truncateRunes(strings.Join(linked, ", "), mailValueRunes)
	}
	ip := s.clientIP(r)
	s.tellAccount(u.ID, noticePasswordReset, toldBy{cause: causeMailReset, from: ip, actor: u.Name}, map[string]string{"provider": list})
	s.logServer(event{Kind: "password_reset", Source: "server", Level: "warn", Time: time.Now(), audit: true,
		Summary: map[string]any{"user": u.Name, "remote": ip}})
	auditAction(r, actionPasswordResetRedeem)
	auditTarget(r, "user:"+u.Name)
	auditDetail(r, map[string]any{"tokens_ended": len(ended)})
	s.log.Info("password reset by mail", "user", u.Name, "remote", ip, "tokens_ended", len(ended))
}

// truncateRunes is v cut to most runes.
func truncateRunes(v string, most int) string {
	if r := []rune(v); len(r) > most {
		return string(r[:most-1]) + "…"
	}
	return v
}
