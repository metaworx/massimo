// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Security notices (AP Mail v1.0, Block 7; docs/ui.md, "Security
// notices"): a user with a verified address is told by mail what changed on
// the account. The functions that make a change tell it (tellFactor,
// tellPassword, tellAccount, tellAddress); none of them is a route's own
// business, and a user cannot turn the mails off. A notice says when, from
// which address and by whom, and holds no secret and no link.
//
// The mail is rendered and queued beside the change, never in its path: a
// mail that fails, is slow, limited or not set up fails and delays nothing.
// Each kind has a limit of its own per user, kind and recipient a day, held
// by the outbox's rows (store.MailNoticesPerKind), so that a session that
// repeats a change cannot use up the budget of the others. The command line
// sends none: it calls none of these.

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// The kinds of security notice (mailKinds).
const (
	noticePasswordSet     = "notice_password_set"
	noticePasswordChanged = "notice_password_changed"
	noticePasswordRemoved = "notice_password_removed"
	noticeCodeGiven       = "notice_code_given"
	noticeCodePassword    = "notice_code_password"
	noticeFactorOn        = "notice_factor_on"
	noticeFactorOff       = "notice_factor_off"
	noticeFactorReset     = "notice_factor_reset"
	noticeFactorRenewed   = "notice_factor_renewed"
	noticeRecoveryUsed    = "notice_recovery_used"
	noticeCodesClosed     = "notice_codes_closed"
	noticeUnlocked        = "notice_unlocked"
	noticeKeyMade         = "notice_key_made"
	noticeKeyRekeyed      = "notice_key_rekeyed"
	noticeAccountLinked   = "notice_account_linked"
	noticeAccountRemoved  = "notice_account_removed"
	noticeAddressChanged  = "notice_address_changed"
	noticeAddressRemoved  = "notice_address_removed"
	noticeFactorAsked     = "notice_factor_asked"
)

// noticeKinds are the notices' entries of mailKinds. Every notice says when
// and from which address, the login name it is about, and, but for the
// closing of the code entry, which somebody who is not known brought about,
// by whom; extra names the name a user set that a kind shows beside them.
func noticeKinds() map[string]mailKind {
	out := map[string]mailKind{}
	add := func(kind string, byWhom bool, extra ...string) {
		k := mailKind{class: store.MailNotice, serverValues: []string{"user", "when", "from"}, names: extra}
		if byWhom {
			k.names = append([]string{"by"}, extra...)
		}
		out[kind] = k
	}
	for _, kind := range []string{noticePasswordSet, noticePasswordChanged, noticePasswordRemoved, noticeCodeGiven, noticeCodePassword,
		noticeFactorOn, noticeFactorOff, noticeFactorReset, noticeFactorRenewed, noticeRecoveryUsed, noticeUnlocked,
		noticeAddressChanged, noticeAddressRemoved} {
		add(kind, true)
	}
	add(noticeCodesClosed, false)
	add(noticeFactorAsked, false) // somebody who passed the password alone (second_ask.go)
	add(noticeKeyMade, true, "key")
	add(noticeKeyRekeyed, true, "key")
	add(noticeAccountLinked, true, "provider")
	add(noticeAccountRemoved, true, "provider")
	return out
}

// toldCause is how a change that is told came about.
type toldCause string

const (
	causeSignIn          toldCause = "sign_in"           // at a sign-in
	causeSession         toldCause = "session"           // by a signed-in request
	causeWrongCode       toldCause = "wrong_code"        // by wrong codes
	causeAdminReset      toldCause = "admin_reset"       // another user reset the factor
	causeReplacesCode    toldCause = "one_time_code"     // a one-time code beside the password
	causeReplacesPass    toldCause = "replaces_password" // a one-time code in place of it
	causePasswordRemoved toldCause = "password_removed"  // another user removed the password
)

// toldBy is who brought about a change that is told: the cause, the
// client's address, and the login name of who acted, "" where nobody is
// known.
type toldBy struct {
	cause toldCause
	from  string
	actor string
}

// actorName is the login name of the principal as a notice names it; the
// server's own token is no user.
func actorName(p *principal) string {
	if p.named() && p.user.Name != "" {
		return p.user.Name
	}
	return "API token"
}

// tellAccount queues the notice of kind to every address the user of
// userID receives notices at now, and returns at once; more holds the
// values a kind has beside the common ones. It tells nothing where the user
// has no verified address.
func (s *Server) tellAccount(userID int64, kind string, by toldBy, more map[string]string) {
	st := s.opts.Store
	if st == nil || userID == 0 || st.ReadOnly() {
		return
	}
	ctx := s.track()
	if ctx == nil {
		s.log.Warn("mail: a security notice not queued: the server is stopping", "mail", kind, "user", userID)
		return
	}
	now := s.mailClock().Now()
	// the recipients are those of the moment the change was made
	e, ok, err := st.UserEmail(context.WithoutCancel(ctx), userID)
	var to []string
	if ok {
		to = e.Receives(now)
	}
	if err != nil || len(to) == 0 {
		s.wg.Done()
		if err != nil {
			s.log.Warn("mail: a security notice not queued: the address not read", "mail", kind, "user", userID, "error", err)
		}
		return
	}
	s.notices.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.notices.Done()
		if err := s.queueNotice(ctx, userID, kind, to, now, by, more); err != nil {
			s.log.Warn("mail: a security notice not queued", "mail", kind, "user", userID, "cause", string(by.cause), "error", err)
		}
	}()
}

// queueNotice writes the notice of kind to each of to.
func (s *Server) queueNotice(ctx context.Context, userID int64, kind string, to []string, at time.Time, by toldBy, more map[string]string) error {
	if _, _, on, err := s.mailSetup(ctx); err != nil || !on {
		return err
	}
	u, ok, err := s.opts.Store.UserByID(ctx, userID)
	if err != nil || !ok {
		return err
	}
	k := mailKinds[kind]
	values := map[string]string{"user": u.Name, "when": at.Local().Format("2006-01-02 15:04 MST"), "from": by.from}
	for _, name := range k.names {
		values[name] = more[name]
		if name == "by" {
			values[name] = by.actor
		}
	}
	subject, body, err := s.mailText(ctx, userID, kind, values)
	if err != nil {
		return err
	}
	for _, address := range to {
		if _, err := s.queueMail(ctx, outgoingMail{Kind: kind, To: address, UserID: userID, Subject: subject, Body: body,
			perKind: store.MailNoticesPerKind}); err != nil {
			return err
		}
	}
	return nil
}

// tellIdentity tells the user u that an account at the provider of the key
// was linked to it or removed from it.
func (s *Server) tellIdentity(r *http.Request, u store.User, kind, provider string) {
	name := provider
	if p, ok, err := s.opts.Store.Provider(r.Context(), provider); err == nil && ok && p.Name != "" {
		name = p.Name
	}
	s.tellAccount(u.ID, kind, toldBy{cause: causeSession, from: s.clientIP(r), actor: actorName(principalOf(r))}, map[string]string{"provider": name})
}

// tellPassword tells the user of userID that its password was set, changed
// or removed.
func (s *Server) tellPassword(userID int64, had, has bool, by toldBy) {
	switch {
	case has && had:
		s.tellAccount(userID, noticePasswordChanged, by, nil)
	case has:
		s.tellAccount(userID, noticePasswordSet, by, nil)
	case had:
		s.tellAccount(userID, noticePasswordRemoved, by, nil)
	}
}

// tellAddress tells the user of userID that the address in effect was
// replaced by address, or removed for "": to the addresses that receive its
// notices, the one before among them. A first address is no change.
func (s *Server) tellAddress(userID int64, address string, by toldBy) {
	if address == "" {
		s.tellAccount(userID, noticeAddressRemoved, by, nil)
		return
	}
	st := s.opts.Store
	if st == nil {
		return
	}
	e, ok, err := st.UserEmail(context.Background(), userID)
	if err != nil || !ok {
		if err != nil {
			s.log.Warn("mail: a security notice not queued: the address not read", "mail", noticeAddressChanged, "user", userID, "error", err)
		}
		return
	}
	for _, a := range e.Receives(s.mailClock().Now()) {
		if !strings.EqualFold(a, address) {
			s.tellAccount(userID, noticeAddressChanged, by, nil)
			return
		}
	}
}
