// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A user's e-mail address and its verification (AP Mail v1.0, Block 6;
// docs/api-v1.md, "The e-mail address").
//
//	PUT  /api/v1/users/{name}               {email}  → the address set, pending, or removed with ""
//	PUT  /api/v1/users/{name}        {drop_pending}  → the address that waits given up, named
//	POST /api/v1/users/{name}/email/verify           → the verification mail again
//
// and their twins under /api/v1/me/profile. An address set is stored as the
// one that waits (store.SetEmail) and its verification mail is queued; the
// verified address stays the account's until the user redeems the
// mailed link with a session of its own (verifyLink), and nothing but that
// link, or a provider that vouches for the address (takeVouched), ever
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
	"sync"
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
	emailMailUserOff = "user_off"          // the user is disabled or has ended
	emailMailFailed  = "failed"            // the mail could not be queued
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

// seesEmail says whether the principal is shown the address of u, self
// where u is its own user: as mayEmail, but no limited session, which has
// given no second factor, reads an address, its own among them.
func (a access) seesEmail(u store.User, self bool) bool {
	return !a.p.limited && a.mayEmail(u, self)
}

// showEmail puts the address of u into its view, and for one that waits why
// no mail can go to it now, where none can.
func (s *Server) showEmail(v *userView, u store.User, e store.UserEmail, server func() (string, error)) {
	v.Email, v.EmailVerified, v.EmailPending = e.Email, e.Verified() != "", e.Pending
	// removed, replaced or set back, and mailed the account's security
	// notices: for its seven days, or with no end yet
	if kept := e.OldAt(s.mailClock().Now()); kept != "" {
		v.EmailKept = kept
		if !e.OldOpen() {
			v.EmailKeptUntil = e.OldUntil.UTC().Format(time.RFC3339)
		}
	}
	if e.Pending == "" {
		return
	}
	why, err := s.verifyBlocked(u, server)
	if err != nil {
		s.log.Warn("api: whether mail can go not read", "user", u.Name, "error", err)
		return
	}
	v.EmailBlocked = why
}

// withEmail reads the address of u into v, for a caller who may see it.
func (s *Server) withEmail(ctx context.Context, st *store.Store, v *userView, u store.User) {
	e, _, err := st.UserEmail(ctx, u.ID)
	if err != nil {
		s.log.Warn("api: a user's address not read", "user", u.Name, "error", err)
		return
	}
	s.showEmail(v, u, e, s.mailBlockedOnce(ctx))
}

// mailBlockedOnce is mailBlocked read at most once, when it is first asked.
func (s *Server) mailBlockedOnce(ctx context.Context) func() (string, error) {
	return sync.OnceValues(func() (string, error) { return s.mailBlocked(ctx) })
}

// verifyBlocked says why no verification mail can go to u as things stand,
// one of emailMailUserOff, emailMailOff and emailMailNoURL, or "" where one
// can; an error is the store's. It says nothing of a recipient or its
// limits. server is mailBlocked, which a list of users reads once.
func (s *Server) verifyBlocked(u store.User, server func() (string, error)) (string, error) {
	if u.Disabled || u.Expired(s.mailClock().Now()) {
		return emailMailUserOff, nil
	}
	return server()
}

// mailBlocked says why this server sends no link now: emailMailOff,
// emailMailNoURL or "".
func (s *Server) mailBlocked(ctx context.Context) (string, error) {
	if h := s.opts.mailBlockedRead; h != nil {
		h()
	}
	_, _, on, err := s.mailSetup(ctx)
	switch {
	case err != nil:
		return "", err
	case !on || s.opts.Store.ReadOnly():
		return emailMailOff, nil
	case s.mailPublicURL() == "":
		return emailMailNoURL, nil
	}
	return "", nil
}

// emailAlone reports whether a request that sets the address changes
// nothing else: the address is proved and written by itself.
func (req userRequest) emailAlone() bool {
	return req.DisplayName == nil && req.Role == nil && req.Disabled == nil && req.Password == nil && req.Record == nil && req.KSF == "" &&
		len(req.ExpiresAt) == 0 && req.BoundByMaker == nil && req.Scoped == nil && !req.EndOthers
}

// putUserEmail is putUser for a request that sets or removes the address
// of u (req.Email, or req.DropPending), which the caller may see and change as targetUser
// found.
func (s *Server) putUserEmail(w http.ResponseWriter, r *http.Request, st *store.Store, u store.User, a access, req userRequest) error {
	ctx := r.Context()
	p := principalOf(r)
	if !req.emailAlone() || req.Email != nil && req.DropPending != nil {
		return refuse(http.StatusBadRequest, codeEmailAlone)
	}
	if u.IntegrationID != 0 {
		return refuse(http.StatusForbidden, codeEmailIntegrationUser, u.Name)
	}
	var address string
	if req.Email != nil {
		address = strings.ToLower(strings.TrimSpace(*req.Email))
	}
	if address != "" && mail.CheckUserAddress(address) != nil {
		return refuse(http.StatusBadRequest, codeMailAddressBad)
	}
	// checked is the password one's own proof was checked against, which the
	// write expects still; nil for another user's.
	var checked *store.PasswordState
	var changed error
	if a.self {
		proved, err := s.provesOwn(w, r, st, u, req)
		if err != nil {
			return err
		}
		checked, changed = &proved.state, proved.changed
		if h := s.opts.passwordChecked; h != nil {
			h(u.Name)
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
	var e store.UserEmail
	if req.DropPending != nil {
		e, err = st.DropPendingEmail(ctx, u.ID, strings.TrimSpace(*req.DropPending), now, by, checked)
	} else {
		e, err = st.SetEmailIf(ctx, u.ID, address, now, by, checked)
	}
	switch {
	case errors.Is(err, store.ErrEmailChanged):
		return refuse(http.StatusConflict, codeEmailPendingChanged)
	case errors.Is(err, store.ErrPasswordChanged):
		// a mark this request made was by a password that is gone
		if p.named() && p.token.Kind == store.TokenSession {
			s.forgetMarks(p.token.ID)
		}
		return changed
	case errors.Is(err, store.ErrBadEmail):
		return refuse(http.StatusBadRequest, codeMailAddressBad)
	case errors.Is(err, store.ErrIntegrationUser):
		return refuse(http.StatusForbidden, codeEmailIntegrationUser, u.Name)
	case err != nil:
		return userFail(err)
	}
	sent := ""
	if e.Pending != "" {
		sent, _ = s.sendVerification(ctx, u, e.Pending)
	}
	// a removal: of the confirmed address, or with one set back to be confirmed
	// again, which is told as that of a confirmed one (Mail.D49-A, D50-A)
	if was.Verified() != "" && e.Verified() == "" || (was.OldOpen() || was.WaitsAsBefore(now)) && e.Pending == "" {
		s.tellAddress(u.ID, was, "", toldBy{cause: causeSession, from: s.clientIP(r), actor: actorName(p), viaKey: keyActs(p)})
	}
	// what changed, without the address: whether one waits, and whether one
	// is in effect
	auditChange(r, "email_pending", was.Pending != "", e.Pending != "")
	if (was.Email != "") != (e.Email != "") {
		auditChange(r, "email", was.Email != "", e.Email != "")
	}
	s.wakeMail() // for the release link of a change
	s.log.Info("address changed", "user", u.Name, "by_self", a.self, "pending", mail.Mask(e.Pending), "removed", e.Email == "" && e.Pending == "", "dropped", req.DropPending != nil, "mail", sent, "remote", s.clientIP(r))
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
	if a.seesEmail(u, a.self) {
		s.showEmail(&v, u, e, s.mailBlockedOnce(ctx))
	}
	writeJSON(w, http.StatusOK, userEmailView{userView: v, EmailMail: sent})
	return nil
}

// provesOwn is the proof a user gives to change its own address: the
// current password, the second factor's code beside it for a user who has
// one, or a proof of it from a sign-in by OPAQUE, as putUser takes one's own
// password change (proveOwnPassword), and nothing less. A limited session is
// refused, and a user without a password has none to give.
func (s *Server) provesOwn(w http.ResponseWriter, r *http.Request, st *store.Store, u store.User, req userRequest) (ownProved, error) {
	if principalOf(r).limited {
		return ownProved{}, refuse(http.StatusForbidden, code2FAFullSession)
	}
	if !u.HasPassword {
		return ownProved{}, refuse(http.StatusForbidden, codeEmailNeedsPassword)
	}
	proof := req.Proof
	if proof == "" && req.CurrentPassword == "" {
		proof = r.Header.Get(ProofHeader)
	}
	if proof == "" && req.CurrentPassword == "" {
		// never the session's mark, however fresh
		return ownProved{}, s.passwordNeeded(r.Context(), u)
	}
	return s.proveOwnPassword(w, r, st, u, proof, req.CurrentPassword, req.Code, true)
}

// sendVerification queues the verification mail of the address a user waits
// to have verified, with its link, in one write (store.QueueVerification),
// and says what became of it (emailMail…): the link before stays where no
// mail is queued. The account's limit is counted here, for an address set
// and a mail sent again alike; where it is used up, retry says how long
// until it has room. A mail that the recipient's own limits hold back is
// answered as sent: the limit of an unverified address is over all accounts,
// and would tell that another account mailed it.
func (s *Server) sendVerification(ctx context.Context, u store.User, address string) (said string, retry time.Duration) {
	why, err := s.verifyBlocked(u, s.mailBlockedOnce(ctx))
	failed := func(what string, err error) (string, time.Duration) {
		s.log.Warn("mail: the verification mail "+what, "user", u.Name, "error", err)
		return emailMailFailed, 0
	}
	switch {
	case err != nil:
		return failed("not queued", err)
	case why != "":
		return why, 0
	}
	now := s.mailClock().Now()
	key := strconv.FormatInt(u.ID, 10)
	if wait := max(s.verifyHour.wait(key, now), s.verifyDay.wait(key, now)); wait > 0 || !s.verifyHour.allow(key, now) || !s.verifyDay.allow(key, now) {
		s.log.Warn("mail: the verification mail not queued: the account's limit", "user", u.Name)
		return emailMailLimited, wait
	}
	link, hash, err := s.mintMailLink(store.LinkVerify, verifyLife)
	if err != nil {
		return failed("link not made", err)
	}
	subject, body, err := s.mailText(ctx, u.ID, kindVerifyMail, map[string]string{"link": link, "user": u.Name})
	if err != nil {
		return failed("not written", err)
	}
	expires := now.Add(verifyLife)
	res, err := s.queueMail(ctx, outgoingMail{Kind: kindVerifyMail, To: address, UserID: u.ID, Subject: subject, Body: body, Expires: expires,
		add: func(ctx context.Context, row store.OutboxMail, body string, since time.Time, admit func([]store.OutboxMail) error) (string, error) {
			return s.opts.Store.QueueVerification(ctx, hash, expires, row, body, since, admit)
		}})
	switch {
	case errors.Is(err, store.ErrEmailChanged):
		// another request set another address meanwhile, and mails its own
		return failed("not queued: the address waits no longer", err)
	case err != nil:
		return failed("not queued", err)
	case res == mailQueued || res == mailLimited:
		return emailMailSent, 0
	case res == mailOff:
		return emailMailOff, 0
	case res == mailNoAddress:
		return emailMailNoURL, 0
	}
	s.log.Warn("mail: the verification mail not queued", "user", u.Name)
	return emailMailFailed, 0
}

// emailMailView is the answer of the verification mail sent again.
type emailMailView struct {
	EmailMail string `json:"email_mail"`
}

// postEmailVerify handles POST /api/v1/users/{name}/email/verify: the
// verification mail of the address that waits, again, with a new link; the
// one mailed before works too until one of them is used. The user's own, and whoever may set the address,
// from no limited session; it asks nothing, since it mails the stored
// address alone, and counts into the account's limit with every address set.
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
	if principalOf(r).limited {
		return refuse(http.StatusForbidden, code2FAFullSession)
	}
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
	sent, retry := s.sendVerification(context.WithoutCancel(ctx), u, e.Pending)
	if sent == emailMailLimited {
		return withRetryAfter(refuse(http.StatusTooManyRequests, codeEmailVerifyLimit, verifyPerHour, verifyPerDay),
			int((retry+time.Second-1)/time.Second))
	}
	s.log.Info("verification mail asked again", "user", u.Name, "by_self", a.self, "to", mail.Mask(e.Pending), "mail", sent, "remote", s.clientIP(r))
	writeJSON(w, http.StatusOK, emailMailView{EmailMail: sent})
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
	return err
}

// verifiedByLink logs a verification that is written and tells the change it
// made, where it replaced an address.
func verifiedByLink(s *Server, r *http.Request, l store.MailLink, was store.UserEmail) {
	s.wakeMail()
	s.log.Info("address verified by its link", "user", l.UserName, "address", mail.Mask(l.Address))
	s.tellAddress(l.UserID, was, l.Address, toldBy{cause: causeSession, from: s.clientIP(r), actor: l.UserName})
}

// vouchedAddress is an address a sign-in provider says it verified, kept
// from the provider's callback until the sign-in's session is made in full.
type vouchedAddress struct {
	provider string // its key
	identity int64  // the user's, which the address is recorded with
	address  string
}

// vouchedBy is the address of the claims that provider p vouches for and
// Massimo takes, nil for none: where the provider's switch is on and the
// claim says the address is verified (D6-A).
func vouchedBy(p store.AuthProvider, u store.User, identity int64, c oidcClaims) *vouchedAddress {
	if p.EmailNotCounted || !c.verified() || u.IntegrationID != 0 {
		return nil
	}
	address := strings.ToLower(strings.TrimSpace(c.Email))
	if address == "" || mail.CheckUserAddress(address) != nil {
		return nil
	}
	return &vouchedAddress{provider: p.Key, identity: identity, address: address}
}

// takeVouched takes the provider's address for u once its sign-in opened the
// session of secret. A limited session, which has given no second factor
// where its user needs one, takes none, and so does a session without the
// factor's mark of a user who has a factor: the provider's account alone
// sets no address of theirs. It fills an empty address or verifies the same
// one (store.ProviderEmail), never replaces one the user set, and fills none
// that was removed. A failure
// is logged and fails no sign-in.
func (s *Server) takeVouched(r *http.Request, u store.User, secret string, v *vouchedAddress) {
	ctx := context.WithoutCancel(r.Context())
	proof, _ := readKeyProof(r)
	p, err := s.resolve(ctx, modeUsers, secret, s.fromOf(r), proof)
	if err != nil || p == nil || p.limited {
		return
	}
	if !p.token.Factor {
		if _, has, err := s.opts.Store.Factor(ctx, u.ID); err != nil || has {
			return
		}
	}
	was, _, err := s.opts.Store.UserEmail(ctx, u.ID)
	if err != nil {
		s.log.Warn("api: a provider's address not taken", "provider", v.provider, "user", u.Name, "error", err)
		return
	}
	took, err := s.opts.Store.ProviderEmail(ctx, u.ID, v.identity, v.address, s.mailClock().Now())
	if err != nil {
		s.log.Warn("api: a provider's address not taken", "provider", v.provider, "user", u.Name, "error", err)
		return
	}
	if took {
		s.wakeMail()
		s.log.Info("address verified by a provider", "provider", v.provider, "user", u.Name, "address", mail.Mask(v.address))
		s.tellAddress(u.ID, was, v.address, toldBy{cause: causeSignIn, from: s.clientIP(r), actor: u.Name})
	}
}

// addressVerified reports whether address is a verified one of the user for
// a mail at now, by what the store holds: the account's, and, for a mail the
// address before gets too (a security notice, the release link), that one.
// No caller of the outbox says so itself.
func (s *Server) addressVerified(ctx context.Context, userID int64, address string, before bool, now time.Time) (bool, error) {
	if userID == 0 || s.opts.Store == nil {
		return false, nil
	}
	e, ok, err := s.opts.Store.UserEmail(ctx, userID)
	if err != nil || !ok {
		return false, err
	}
	return e.Owns(address) || before && e.Receiving(address, now), nil
}
