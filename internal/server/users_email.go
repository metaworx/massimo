// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A user's e-mail address and its verification (AP Mail v1.0, Block 6;
// docs/api-v1.md, "The e-mail address").
//
//	PUT  /api/v1/users/{name}               {email}  → the address set, pending, or removed with ""
//	POST /api/v1/users/{name}/email/verify           → the verification mail again
//
// and their twins under /api/v1/me/profile. An address set is stored as the
// one that waits (store.SetEmail) and its verification mail is queued; the
// verified address in effect stays in effect until the user redeems the
// mailed link with a session of its own (verifyLink), and nothing but that
// link, or a provider that vouches for the address (providerAddress), ever
// makes an address the verified one.
//
// One's own address is set and removed only with the current password, the
// second factor's code beside it, or a proof of it, never on a password
// mark however fresh: a stolen session must not set an address, verify it
// and reset the password by it. Another user's is set by whoever may set
// that user's password, asked as askGive (D19-A), who cannot verify it.
//
// The answer never says whether another account has the address, and no
// address goes into an audit row or a log line unmasked.

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/mail"
	"go.metaworx.ch/massimo/internal/store"
)

const (
	// verifyLife is how long a verification link lives.
	verifyLife = 24 * time.Hour
	// Setting an address and sending its mail again count together, per
	// account: verifyPerHour within an hour and verifyPerDay within a day.
	verifyPerHour = 3
	verifyPerDay  = 6
	// kindVerifyMail is the kind of the verification mail.
	kindVerifyMail = store.LinkVerify
)

// What became of the verification mail of an address set or sent again
// (userEmailView.EmailMail).
const (
	emailMailSent    = "sent"              // queued, as far as the recipient's limits take it
	emailMailOff     = "off"               // mail is switched off or not set up
	emailMailNoURL   = "no_public_address" // no https public address to link to
	emailMailLimited = "limited"           // the account's limit of verification mails
)

// userEmailView is a user with what became of its verification mail: the
// answer of an address set and of its mail sent again.
type userEmailView struct {
	userView
	// EmailMail says what became of the verification mail; absent where
	// none was due.
	EmailMail string `json:"email_mail,omitempty"`
}

// mayEmail says whether the principal sees and sets the address of u, self
// where u is its own user: its own, or that of a user whose password it
// may set (D19-A); a scoped principal no address but its own, and nobody
// an integration's user's, which has none.
func (a access) mayEmail(u store.User, self bool) bool {
	if u.IntegrationID != 0 {
		return false
	}
	return self || a.maySetPassword(u) && !a.p.scoped()
}

// showEmail puts the address of a user into its view.
func showEmail(v *userView, e store.UserEmail) {
	v.Email, v.EmailVerified, v.EmailPending = e.Email, e.Verified() != "", e.Pending
}

// withEmail reads the address of u into v, for a caller who may see it.
func (s *Server) withEmail(ctx context.Context, st *store.Store, v *userView, u store.User) {
	e, _, err := st.UserEmail(ctx, u.ID)
	if err != nil {
		s.log.Warn("api: a user's address not read", "user", u.Name, "error", err)
		return
	}
	showEmail(v, e)
}

// emailAlone reports whether a request that sets the address changes
// nothing else: the address is proved and written by itself.
func (req userRequest) emailAlone() bool {
	return req.DisplayName == nil && req.Role == nil && req.Disabled == nil && req.Password == nil && req.Record == nil && req.KSF == "" &&
		len(req.ExpiresAt) == 0 && req.BoundByMaker == nil && req.Scoped == nil && !req.EndOthers
}

// putUserEmail is putUser for a request that sets or removes the address
// of u (req.Email), which the caller may see and change as targetUser
// found.
func (s *Server) putUserEmail(w http.ResponseWriter, r *http.Request, st *store.Store, u store.User, a access, req userRequest) error {
	ctx := r.Context()
	p := principalOf(r)
	if !req.emailAlone() {
		return refuse(http.StatusBadRequest, codeEmailAlone)
	}
	if u.IntegrationID != 0 {
		return refuse(http.StatusForbidden, codeEmailIntegrationUser, u.Name)
	}
	address := strings.ToLower(strings.TrimSpace(*req.Email))
	if address != "" && mail.CheckAddress(address) != nil {
		return refuse(http.StatusBadRequest, codeMailAddressBad)
	}
	if a.self {
		if err := s.provesOwn(w, r, st, u, req); err != nil {
			return err
		}
	} else {
		if req.CurrentPassword != "" || req.Proof != "" || req.Code != "" {
			return fail(http.StatusBadRequest, "current_password, code and proof go with one's own address alone")
		}
		if !a.mayEmail(u, false) {
			return a.manageFail(u, "passwords")
		}
		if err := s.asks(r, askGive); err != nil {
			return err
		}
	}
	var by int64
	if p.named() {
		by = p.user.ID
	}
	now := s.mailClock().Now()
	was, _, err := st.UserEmail(ctx, u.ID)
	if err != nil {
		return userFail(err)
	}
	// The address is proved or asked: it is written whether or not the client
	// still waits, and its mail follows.
	ctx = context.WithoutCancel(ctx)
	e, err := st.SetEmail(ctx, u.ID, address, now, by)
	switch {
	case errors.Is(err, store.ErrBadEmail):
		return refuse(http.StatusBadRequest, codeMailAddressBad)
	case errors.Is(err, store.ErrIntegrationUser):
		return refuse(http.StatusForbidden, codeEmailIntegrationUser, u.Name)
	case err != nil:
		return userFail(err)
	}
	sent := ""
	if e.Pending != "" {
		sent = s.sendVerification(ctx, u, e.Pending)
	}
	// what changed, without the address: whether one waits, and whether one
	// is in effect
	auditChange(r, "email_pending", was.Pending != "", e.Pending != "")
	if (was.Email != "") != (e.Email != "") {
		auditChange(r, "email", was.Email != "", e.Email != "")
	}
	s.log.Info("address changed", "user", u.Name, "by_self", a.self, "pending", mail.Mask(e.Pending), "removed", address == "", "mail", sent, "remote", s.clientIP(r))
	if u, _, err = st.User(ctx, u.Name); err != nil {
		return userFail(err)
	}
	auditSubject(r, userSubject(u))
	roles, err := st.Roles(ctx)
	if err != nil {
		return userFail(err)
	}
	maxCaps, err := maxOf(ctx, st, u)
	if err != nil {
		return userFail(err)
	}
	v := s.viewUserOf(r, st, nil, u)
	v.May = a.mayOf(u, a.self, roles, maxCaps)
	showEmail(&v, e)
	writeJSON(w, http.StatusOK, userEmailView{userView: v, EmailMail: sent})
	return nil
}

// provesOwn is the proof a user gives to change its own address: the
// current password, the second factor's code beside it for a user who has
// one, or a proof of it from a sign-in by OPAQUE, as putUser takes one's own
// password change, and nothing less. A limited session is refused, and a
// user without a password has none to give. A wrong password counts as a
// failed sign-in does.
func (s *Server) provesOwn(w http.ResponseWriter, r *http.Request, st *store.Store, u store.User, req userRequest) error {
	ctx := r.Context()
	p := principalOf(r)
	if p.limited {
		return refuse(http.StatusForbidden, code2FAFullSession)
	}
	if !u.HasPassword {
		return refuse(http.StatusForbidden, codeEmailNeedsPassword)
	}
	proof := req.Proof
	if proof == "" && req.CurrentPassword == "" {
		proof = r.Header.Get(ProofHeader)
	}
	switch {
	case proof != "":
		spent, ok, err := s.redeemOwn(r, proof, u.ID, s.askNow())
		if err != nil {
			return userFail(err)
		}
		if !ok {
			return refuse(http.StatusForbidden, codePasswordProofWrong)
		}
		// a proof of a user with a second factor is given after its code
		if u.HasFactor && !spent.factor {
			return refuse(http.StatusForbidden, code2FACodeNeeded)
		}
		s.provedOwn(r, spent.entered(), spent.password)
	case req.CurrentPassword != "":
		ip := s.clientIP(r)
		addrKey, userKey := store.LockoutAddr(ip), store.LockoutUser(u.Name)
		if err := s.lockedOut(w, ctx, addrKey, userKey); err != nil {
			return err
		}
		state, err := st.CheckPasswordState(ctx, u.Name, req.CurrentPassword)
		if err != nil {
			if errors.Is(err, store.ErrBadPassword) {
				s.limiter.fail(ctx, userKey)
				if s.limiter.fail(ctx, addrKey) {
					s.logLockout(ip, "logins")
				}
				return refuse(http.StatusForbidden, codePasswordCurrentWrong)
			}
			return passwordFail(err)
		}
		if err := s.currentCode(w, r, u, req.Code); err != nil {
			return err
		}
		s.provedOwn(r, s.askNow(), state)
	default:
		// never the session's mark, however fresh
		return s.passwordNeeded(ctx, u)
	}
	return nil
}

// sendVerification makes the verification link of the address a user
// waits to have verified and queues its mail, and says what became of it
// (emailMail…). The account's limit is counted here, for an address set
// and a mail sent again alike. A mail that the recipient's own limits hold
// back is answered as sent: the limit of an unverified address is over all
// accounts, and would tell that another account mailed it.
func (s *Server) sendVerification(ctx context.Context, u store.User, address string) string {
	_, _, on, err := s.mailSetup(ctx)
	if err != nil {
		s.log.Warn("mail: the verification mail not queued", "user", u.Name, "error", err)
		return emailMailOff
	}
	switch {
	case !on || s.opts.Store.ReadOnly():
		return emailMailOff
	case s.mailPublicURL() == "":
		return emailMailNoURL
	}
	now := s.mailClock().Now()
	key := strconv.FormatInt(u.ID, 10)
	if !s.verifyHour.allow(key, now) || !s.verifyDay.allow(key, now) {
		s.log.Warn("mail: the verification mail not queued: the account's limit", "user", u.Name)
		return emailMailLimited
	}
	link, err := s.newMailLink(ctx, store.LinkVerify, u.ID, address, verifyLife)
	if err != nil {
		s.log.Warn("mail: the verification link not made", "user", u.Name, "error", err)
		return emailMailOff
	}
	subject, body, err := s.mailText(ctx, u.ID, kindVerifyMail, map[string]string{"link": link, "user": u.Name})
	if err != nil {
		s.log.Warn("mail: the verification mail not written", "user", u.Name, "error", err)
		return emailMailOff
	}
	res, err := s.queueMail(ctx, outgoingMail{Kind: kindVerifyMail, To: address, UserID: u.ID, Subject: subject, Body: body, Expires: now.Add(verifyLife)})
	switch {
	case err != nil:
		s.log.Warn("mail: the verification mail not queued", "user", u.Name, "error", err)
		return emailMailOff
	case res == mailOff:
		return emailMailOff
	case res == mailNoAddress:
		return emailMailNoURL
	}
	return emailMailSent
}

// postEmailVerify handles POST /api/v1/users/{name}/email/verify: the
// verification mail of the address that waits, again, with a new link in
// place of the one before. The user's own, and whoever may set the address;
// it asks nothing, since it mails the stored address alone, and counts into
// the account's limit with every address set.
func (s *Server) postEmailVerify(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	u, a, err := s.targetUser(r, st, true, needPassword)
	if err != nil {
		return err
	}
	auditTarget(r, "user:"+u.Name)
	if !a.mayEmail(u, a.self) {
		if u.IntegrationID != 0 {
			return refuse(http.StatusForbidden, codeEmailIntegrationUser, u.Name)
		}
		return a.manageFail(u, "passwords")
	}
	ctx := r.Context()
	e, ok, err := st.UserEmail(ctx, u.ID)
	if err != nil {
		return userFail(err)
	}
	if !ok || e.Pending == "" {
		return refuse(http.StatusConflict, codeEmailNonePending)
	}
	sent := s.sendVerification(context.WithoutCancel(ctx), u, e.Pending)
	if sent == emailMailLimited {
		return withRetryAfter(refuse(http.StatusTooManyRequests, codeEmailVerifyLimit, verifyPerHour, verifyPerDay), int(time.Hour/time.Second))
	}
	s.log.Info("verification mail asked again", "user", u.Name, "by_self", a.self, "to", mail.Mask(e.Pending), "mail", sent, "remote", s.clientIP(r))
	writeJSON(w, http.StatusOK, map[string]string{"email_mail": sent})
	return nil
}

// verifyLink is what a verification link permits, in the transaction that
// consumes it (redeemMailLink): the address it was mailed to becomes the
// user's verified one, where it is still the one that waits. The redeem
// route has checked the user's own full session before (linkKind.session).
// A link whose address is no longer the one that waits is gone as any
// other.
func verifyLink(s *Server, ctx context.Context, tx *sql.Tx, l store.MailLink) error {
	err := s.opts.Store.VerifyEmail(ctx, tx, l, s.mailClock().Now())
	if errors.Is(err, store.ErrEmailChanged) || errors.Is(err, store.ErrNoUser) || errors.Is(err, store.ErrIntegrationUser) {
		return linkGone()
	}
	if err != nil {
		return err
	}
	s.log.Info("address verified by its link", "user", l.UserName, "address", mail.Mask(l.Address))
	return nil
}

// providerAddress takes the address a provider vouches for at a user's
// sign-in through it (D6-A): where the provider's switch is on and the
// claim says the address is verified, it fills an empty address or
// verifies the same one (store.ProviderEmail), and never replaces one the
// user set. A failure is logged and fails no sign-in.
func (s *Server) providerAddress(ctx context.Context, p store.AuthProvider, u store.User, c oidcClaims) {
	if p.EmailNotCounted || !c.verified() || u.IntegrationID != 0 {
		return
	}
	address := strings.ToLower(strings.TrimSpace(c.Email))
	if address == "" || mail.CheckAddress(address) != nil {
		return
	}
	took, err := s.opts.Store.ProviderEmail(ctx, u.ID, address, s.mailClock().Now())
	if err != nil {
		s.log.Warn("api: a provider's address not taken", "provider", p.Key, "user", u.Name, "error", err)
		return
	}
	if took {
		s.log.Info("address verified by a provider", "provider", p.Key, "user", u.Name, "address", mail.Mask(address))
	}
}

// addressVerified reports whether address is a verified one of the user at
// now, by what the store holds: the one in effect or the one before. No
// caller of the outbox says so itself.
func (s *Server) addressVerified(ctx context.Context, userID int64, address string, now time.Time) (bool, error) {
	if userID == 0 || s.opts.Store == nil {
		return false, nil
	}
	e, ok, err := s.opts.Store.UserEmail(ctx, userID)
	if err != nil || !ok {
		return false, err
	}
	return e.Holds(address, now), nil
}
