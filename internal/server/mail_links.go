// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The single-use links of account mail (AP Mail v1.0, Block 5;
// docs/api-v1.md, "Mailed links"). A link is
// <public address>/#mail=<token>: the token is 32 random bytes, of which
// the store keeps the SHA-256 alone, and stands in the fragment, which no
// server, proxy log or Referer ever holds. The public address is the
// server's settings' alone (linkPublicURL), never a request's, and without
// an https one no link is made.
//
//	POST /api/v1/mail-links/open      {token}           → what the link does; consumes nothing
//	POST /api/v1/mail-links/register  {token, request}  → the first half of a password's registration
//	POST /api/v1/mail-links/redeem    {token, purpose}  → does it, once
//
// The routes are anyone's to call. An unknown, used, expired and
// wrong-kind token are one refusal. A refusal counts against the client's
// address in the lockout, an IPv6 client's by its /64. The requests of one
// address are limited, its registrations in a count of their own, and the
// refused tokens of all addresses together: a usable link is never held up
// by what strangers send. No route signs anybody in.
//
// A later block makes a link with newMailLink and, where the act is not the
// redeem route's, consumes it with redeemMailLink.

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/store"
)

const (
	// linkBytes are the random bytes of a token.
	linkBytes = 32
	// linkRegisterMost registrations may be begun with a link; then it is
	// void. A registration runs the OPRF of the user's record, which would
	// test password guesses past the lockout.
	linkRegisterMost = 5
	// Within linkWindow: linkPerAddress requests of one client address,
	// linkRegisterPerAddress registrations of one, and linkOverall refused
	// tokens of all addresses.
	linkPerAddress         = 30
	linkRegisterPerAddress = 10
	linkOverall            = 600
	linkWindow             = 10 * time.Minute
	// maxLinkBody is the longest body of the link routes.
	maxLinkBody = 4 << 10
)

// linkKind is what a kind of link is.
type linkKind struct {
	// life is the longest a link of the kind lives.
	life time.Duration
	// session says that the link is redeemed only with the user's own
	// session (the address's verification).
	session bool
	// factor says that the session of a user with a second factor has given
	// it, whatever their role needs.
	factor bool
	// register says that the register route serves the kind (a new
	// password).
	register bool
	// password says that the redeem sets a password, the link of a reset
	// (mail_reset.go), in place of act.
	password bool
	// act does what the link permits, in the transaction that consumes it
	// (store.RedeemMailLink: tx alone). Nil where the redeem route does not
	// serve the kind, or the block that does is not built yet.
	act func(s *Server, ctx context.Context, tx *sql.Tx, l store.MailLink) error
	// done, where not nil, is run once act's transaction is committed.
	done func(s *Server, r *http.Request, l store.MailLink, was store.UserEmail)
}

// linkKinds are the kinds of link and their longest lives. A verification
// link's act is Block 6's (verifyLink); Blocks 9 and 10 give the others
// theirs.
var linkKinds = map[string]linkKind{
	store.LinkVerify:  {life: verifyLife, session: true, factor: true, act: verifyLink, done: verifiedByLink},
	store.LinkReset:   {life: resetLife, register: true, password: true},
	store.LinkRelease: {life: releaseLife, session: true, factor: true, act: releaseLink, done: releasedByLink},
	store.LinkInvite:  {life: 7 * 24 * time.Hour},
}

// linkKindOf is the kind of link name, one of the tests' first.
func (s *Server) linkKindOf(name string) (linkKind, bool) {
	if k, ok := s.opts.linkKinds[name]; ok {
		return k, true
	}
	k, ok := linkKinds[name]
	return k, ok
}

// mailPublicURL is the address mailed links go to: the server's public one
// (linkPublicURL: its settings, never a request), "" where that is none or
// no https one.
func (s *Server) mailPublicURL() string {
	public, _ := s.linkPublicURL()
	return applink.HTTPS(public)
}

// linkGone is the one refusal of a link that cannot be used.
func linkGone() error { return refuse(http.StatusNotFound, codeMailLinkGone) }

// newMailLink makes the link of kind for a user, mailed to address ("" for
// a kind with none), that lives for life, the kind's life at most, and
// returns it as the value of a mail. A newer link replaces the older one of
// the same kind and user. It is refused (codeMailNoPublicAddress) while the
// server has no https public address.
func (s *Server) newMailLink(ctx context.Context, kind string, userID int64, address string, life time.Duration) (string, error) {
	link, hash, err := s.mintMailLink(kind, life)
	if err != nil {
		return "", err
	}
	now := s.mailClock().Now()
	if err := s.opts.Store.NewMailLink(ctx, hash, kind, userID, address, now.Add(life), now); err != nil {
		return "", err
	}
	return link, nil
}

// mintMailLink is newMailLink but for the store: a link of kind and the
// hash of its token, for a caller that stores it with its mail.
func (s *Server) mintMailLink(kind string, life time.Duration) (link, hash string, err error) {
	k, ok := s.linkKindOf(kind)
	if !ok {
		return "", "", fmt.Errorf("mail link: unknown kind %q", kind)
	}
	if life <= 0 || life > k.life {
		return "", "", fmt.Errorf("mail link %s: a life of %s, at most %s", kind, life, k.life)
	}
	public := s.mailPublicURL()
	if public == "" {
		return "", "", refuse(http.StatusConflict, codeMailNoPublicAddress)
	}
	if s.opts.Store == nil {
		return "", "", errors.New("mail link: no store")
	}
	raw := make([]byte, linkBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("mail link: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return public + "#mail=" + token, store.LinkHash(token), nil
}

// redeemMailLink consumes the token of a link of kind and returns its user
// and the address it was mailed to. act, which may be nil, does what the
// link permits in the same transaction; its error keeps the link. A token
// that cannot be used is linkGone.
//
// What a block that adds an act must do:
//   - use tx alone in act: the store has one connection, and another query
//     waits for it for ever;
//   - check in act that the user's address is still the link's
//     (l.Address), as verifyLink does for the one that waits: a link is
//     bound to the address it was mailed to;
//   - for a reset, check the user's eligibility in register and again in
//     act: a change of a role's capabilities, and a factor the user
//     switches off, drop no link.
func (s *Server) redeemMailLink(ctx context.Context, kind, token string, act func(*sql.Tx, store.MailLink) error) (int64, string, error) {
	if s.opts.Store == nil {
		return 0, "", linkGone()
	}
	l, ok, err := s.opts.Store.RedeemMailLink(ctx, store.LinkHash(token), kind, s.mailClock().Now(), act)
	if err != nil {
		return 0, "", err
	}
	if !ok {
		return 0, "", linkGone()
	}
	return l.UserID, l.Address, nil
}

// linkOpenRequest, linkRegisterRequest and linkRedeemRequest are the bodies
// of the link routes: each takes what it names and refuses the rest.
type linkOpenRequest struct {
	Token string `json:"token"`
}

type linkRegisterRequest struct {
	Token   string `json:"token"`
	Request string `json:"request"`
}

type linkRedeemRequest struct {
	Token   string `json:"token"`
	Purpose string `json:"purpose"`
	// Record with KSF, or Password, is a reset's new password, and Code the
	// code of the user's second factor; no other kind takes them.
	Record   string `json:"record,omitempty"`
	KSF      string `json:"ksf,omitempty"`
	Password string `json:"password,omitempty"`
	Code     string `json:"code,omitempty"`
}

// linkView is what a link does, for its page.
type linkView struct {
	Purpose string `json:"purpose"`
	// User is the login name, Name the display name, the login name where
	// the user has none.
	User string `json:"user"`
	Name string `json:"name"`
	// SignIn says that the link needs the user's own session.
	SignIn bool `json:"sign_in"`
	// Address is the one a verification link confirms, or the old one a
	// release link drops; absent for the other kinds.
	Address string `json:"address,omitempty"`
	// Code says that a reset asks the code of the user's second factor.
	Code bool `json:"code,omitempty"`
}

// linkCaller is one caller of the link routes, as a failure is counted.
type linkCaller struct {
	ip, key string
}

// linkLimited is the refusal of a request over a limit of the link routes.
func linkLimited() error {
	return withRetryAfter(refuse(http.StatusTooManyRequests, codeMailLinkLimit), int(linkWindow/time.Second))
}

// linkGate admits a request of the link routes: a server with a store, the
// address's lockout, an IPv6 client's by its /64, and its requests' limit.
func (s *Server) linkGate(w http.ResponseWriter, r *http.Request) (linkCaller, error) {
	ip := s.clientIP(r)
	net := callerNet(ip)
	c := linkCaller{ip: ip, key: store.LockoutAddr(net)}
	if _, err := s.userStore(); err != nil {
		return c, err
	}
	if err := s.lockedOut(w, r.Context(), c.key, ""); err != nil {
		return c, err
	}
	if full := store.LockoutAddr(ip); full != c.key {
		if err := s.lockedOut(w, r.Context(), full, ""); err != nil {
			return c, err
		}
	}
	if !s.linkByAddress.allow(net, s.mailClock().Now()) {
		return c, linkLimited()
	}
	return c, nil
}

// linkFailed counts a refusal against the caller's address in the lockout.
func (s *Server) linkFailed(ctx context.Context, c linkCaller) {
	if s.limiter.fail(ctx, c.key) {
		s.logLockout(c.ip, "logins")
	}
}

// refuseLink refuses a token: the refusal counts against the address, and
// past the limit of all addresses' refused tokens says so instead.
func (s *Server) refuseLink(ctx context.Context, c linkCaller) error {
	s.linkFailed(ctx, c)
	if !s.linkAll.allow("", s.mailClock().Now()) {
		return linkLimited()
	}
	return linkGone()
}

// linkStore is the store of the link routes: links are of a server with
// users, and of no other.
func (s *Server) linkStore(ctx context.Context) (*store.Store, bool) {
	if s.authMode(ctx) != modeUsers {
		return nil, false
	}
	return s.opts.Store, true
}

// decodeLink reads a body of the link routes into v, known fields alone.
func decodeLink(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxLinkBody)
	return decodeMail(w, r, v)
}

// usableLink is the link of token, or the refusal, which is counted.
func (s *Server) usableLink(ctx context.Context, c linkCaller, token, kind string) (store.MailLink, linkKind, error) {
	var none store.MailLink
	st, ok := s.linkStore(ctx)
	if ok {
		l, found, err := st.MailLink(ctx, store.LinkHash(token), s.mailClock().Now())
		if err != nil {
			return none, linkKind{}, fail(http.StatusInternalServerError, "%v", err)
		}
		if k, known := s.linkKindOf(l.Kind); found && known && (kind == "" || l.Kind == kind) {
			return l, k, nil
		}
	}
	return none, linkKind{}, s.refuseLink(ctx, c)
}

// postLinkOpen handles POST /api/v1/mail-links/open.
func (s *Server) postLinkOpen(w http.ResponseWriter, r *http.Request) error {
	c, err := s.linkGate(w, r)
	if err != nil {
		return err
	}
	var req linkOpenRequest
	if err := decodeLink(w, r, &req); err != nil {
		return err
	}
	l, k, err := s.usableLink(r.Context(), c, req.Token, "")
	if err != nil {
		return err
	}
	name := l.DisplayName
	if strings.TrimSpace(name) == "" {
		name = l.UserName
	}
	v := linkView{Purpose: l.Kind, User: l.UserName, Name: name, SignIn: k.session}
	if k.password {
		f, ok, err := s.opts.Store.ResetFacts(r.Context(), l.UserID)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		if !ok || !resetMay(f, s.mailClock().Now()) || !f.Email.Owns(l.Address) {
			return s.refuseLink(r.Context(), c)
		}
		v.Code = f.User.HasFactor
	}
	if l.Kind == store.LinkVerify || l.Kind == store.LinkRelease {
		// the token was mailed to this address: it says nothing new
		v.Address = l.Address
	}
	writeJSON(w, http.StatusOK, v)
	return nil
}

// postLinkRegister handles POST /api/v1/mail-links/register: the first half
// of a password's registration with a reset link, which consumes nothing.
func (s *Server) postLinkRegister(w http.ResponseWriter, r *http.Request) error {
	c, err := s.linkGate(w, r)
	if err != nil {
		return err
	}
	var req linkRegisterRequest
	if err := decodeLink(w, r, &req); err != nil {
		return err
	}
	b, err := opaqueB64.DecodeString(req.Request)
	if err != nil {
		return fail(http.StatusBadRequest, "request: not base64url: %v", err)
	}
	l, k, err := s.usableLink(r.Context(), c, req.Token, "")
	if err != nil {
		return err
	}
	if !k.register {
		return s.refuseLink(r.Context(), c)
	}
	if k.password {
		f, ok, err := s.opts.Store.ResetFacts(r.Context(), l.UserID)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		if !ok || !resetMay(f, s.mailClock().Now()) || !f.Email.Owns(l.Address) {
			return s.refuseLink(r.Context(), c)
		}
	}
	// Each registration counts against the address, in a count of its own:
	// a right one is no failed sign-in, so the lockout's stays.
	if !s.linkRegisters.allow(callerNet(c.ip), s.mailClock().Now()) {
		return linkLimited()
	}
	st := s.opts.Store
	l, ok, err := st.RegisterMailLink(r.Context(), store.LinkHash(req.Token), l.Kind, linkRegisterMost, s.mailClock().Now())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return s.refuseLink(r.Context(), c)
	}
	resp, err := st.OpaqueRegistration(l.UserName, b)
	if err != nil {
		return passwordFail(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"response": opaqueB64.EncodeToString(resp), "ksf": store.OpaqueKSF})
	return nil
}

// postLinkRedeem handles POST /api/v1/mail-links/redeem: what the link
// permits, once. A refused one is counted in the audit per address and
// minute, in rows of the links' own (linkRefusals), so that no number of
// them writes a row each.
func (s *Server) postLinkRedeem(w http.ResponseWriter, r *http.Request) error {
	err := s.linkRedeem(w, r)
	var he *httpError
	if errors.As(err, &he) && he.status >= 400 && he.status < 500 {
		quietAuditIn(s.linkRefusals, r, s.clientIP(r), he.status)
	}
	return err
}

// linkRedeem is postLinkRedeem but for the audit.
func (s *Server) linkRedeem(w http.ResponseWriter, r *http.Request) error {
	c, err := s.linkGate(w, r)
	if err != nil {
		return err
	}
	var req linkRedeemRequest
	if err := decodeLink(w, r, &req); err != nil {
		return err
	}
	ctx := r.Context()
	// no kind asked is no kind
	purpose := req.Purpose
	if purpose == "" {
		purpose = "-"
	}
	l, k, err := s.usableLink(ctx, c, req.Token, purpose)
	if err != nil {
		return err
	}
	if k.password {
		return s.redeemReset(w, r, c, req, l)
	}
	if req.Record != "" || req.KSF != "" || req.Password != "" || req.Code != "" {
		return fail(http.StatusBadRequest, "record, ksf, password and code go with a reset link alone")
	}
	if k.act == nil {
		return s.refuseLink(ctx, c)
	}
	if k.session {
		if err := s.ownSession(r, l.UserID, k.factor); err != nil {
			return err
		}
	}
	// the addresses before the act, for what done tells
	var was store.UserEmail
	if k.done != nil {
		if was, _, err = s.opts.Store.UserEmail(ctx, l.UserID); err != nil {
			return userFail(err)
		}
	}
	if _, _, err := s.redeemMailLink(ctx, l.Kind, req.Token, func(tx *sql.Tx, l store.MailLink) error {
		return k.act(s, ctx, tx, l)
	}); err != nil {
		var he *httpError
		if errors.As(err, &he) {
			// a refusal keeps the link, and is counted, so that nothing
			// act checks can be guessed past the lockout
			if he.status < 500 {
				s.linkFailed(ctx, c)
			}
			return err
		}
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if k.done != nil {
		k.done(s, r, l, was)
	}
	auditTarget(r, "user:"+l.UserName)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ownSession refuses a request that carries no full session of the user's:
// a limited session, which has given no second factor, is refused as the
// other routes refuse it. With factor, a user who has a second factor is
// refused a session that has not given it, too.
func (s *Server) ownSession(r *http.Request, userID int64, factor bool) error {
	secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return refuse(http.StatusForbidden, codeMailLinkSignIn)
	}
	proof, _ := readKeyProof(r)
	p, err := s.resolve(r.Context(), modeUsers, secret, s.fromOf(r), proof)
	if err != nil || p == nil || p.userID() != userID || p.token.Kind != store.TokenSession || p.token.ParentID != 0 {
		return refuse(http.StatusForbidden, codeMailLinkSignIn)
	}
	if p.limited {
		return refuse(http.StatusForbidden, code2FAFullSession)
	}
	if factor && !p.token.Factor {
		_, has, err := s.opts.Store.Factor(r.Context(), userID)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		if has {
			return refuse(http.StatusForbidden, code2FAFullSession)
		}
	}
	return nil
}
