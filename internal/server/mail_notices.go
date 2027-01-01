// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Security notices (AP Mail v1.0, Block 7; docs/user-manual.md, "Security
// notices"): a user with a verified address is told by mail what changed on
// the account. The functions that make a change tell it (tellFactor,
// tellPassword, tellAccount, tellAddress); none of them is a route's own
// business, and a user cannot turn the mails off. A notice says when, from
// which address and by whom, and holds no secret and no link.
//
// The mail is rendered and queued beside the change, never in its path: a
// mail that fails, is slow, limited or not set up fails and delays nothing.
// Each kind has a limit of its own per user, kind and recipient a day, held
// by the outbox's rows (store.MailNoticesPerKind). The kinds that tell of a
// takeover are bound by that alone (store.NoticeReserved); where a notice is
// dropped for a limit, one a day says that more changes followed. A disabled
// user is told too. The command line sends none: it calls none of these.
//
// An invalidation for all, from the command line too, is told once to every
// enabled user (AP IncidentTools v1.3, Block 8): the step records that it is
// not told, and the server queues the notices (tellInvalidated).

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/mail"
	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// The kinds of security notice (mailKinds).
const (
	noticePasswordSet       = store.NoticePasswordSet
	noticePasswordChanged   = store.NoticePasswordChanged
	noticePasswordRemoved   = store.NoticePasswordRemoved
	noticeCodeGiven         = store.NoticeCodeGiven
	noticeCodePassword      = store.NoticeCodePassword
	noticeFactorOn          = store.NoticeFactorOn
	noticeFactorOff         = store.NoticeFactorOff
	noticeFactorReset       = store.NoticeFactorReset
	noticeFactorRenewed     = store.NoticeFactorRenewed
	noticeRecoveryUsed      = store.NoticeRecoveryUsed
	noticeCodesClosed       = store.NoticeCodesClosed
	noticeUnlocked          = store.NoticeUnlocked
	noticeKeyMade           = store.NoticeKeyMade
	noticeKeyRekeyed        = store.NoticeKeyRekeyed
	noticeAccountLinked     = store.NoticeAccountLinked
	noticeAccountRemoved    = store.NoticeAccountRemoved
	noticeAddressChanged    = store.NoticeAddressChanged
	noticeAddressRemoved    = store.NoticeAddressRemoved
	noticeMore              = store.NoticeMore
	noticeUserDisabled      = store.NoticeUserDisabled
	noticeUserEnabled       = store.NoticeUserEnabled
	noticeRoleRaised        = store.NoticeRoleRaised
	noticeRoleLowered       = store.NoticeRoleLowered
	noticeProviderFactorOff = store.NoticeProviderFactorOff
	noticeProviderFactorOn  = store.NoticeProviderFactorOn
	noticeKeyWidened        = store.NoticeKeyWidened
	noticeProviderChanged   = store.NoticeProviderChanged
	noticeSessionsEnded     = store.NoticeSessionsEnded
	noticeInvalidated       = store.NoticeInvalidated
	noticeRestored          = store.NoticeRestored
	noticeUserEndLater      = store.NoticeUserEndLater
	noticeScopeCleared      = store.NoticeScopeCleared
	noticeBoundCleared      = store.NoticeBoundCleared
	noticeAddressReleased   = store.NoticeAddressReleased
	noticeFactorAsked       = store.NoticeFactorAsked
	noticePasswordReset     = store.NoticePasswordReset
	noticeAddressUnvouched  = store.NoticeAddressUnvouched
	noticeNoticesOff        = store.NoticeNoticesOff
	noticeNoticesOn         = store.NoticeNoticesOn
	noticeMailChanged       = store.NoticeMailChanged
	noticeUserDeleted       = store.NoticeUserDeleted
	noticeOwnerWait         = store.NoticeOwnerWait
)

// noticeTimeout bounds the queueing of a notice, which goes on although the
// server stops.
const noticeTimeout = 10 * time.Second

// invalidatedTimeout bounds one queueing of an invalidation's notices, of
// all the server's users, on the tick that reads the maintenance mode too;
// invalidatedRetry is how long a failed one waits for the next.
const (
	invalidatedTimeout = 30 * time.Second
	invalidatedRetry   = time.Minute
)

// noticeKinds are the notices' entries of mailKinds. Every notice says the
// login name it is about; all but the one of further changes say when and
// from which address, and all but that, the closing of the code entry and
// the request to a manager, which somebody who is not known brought about,
// by whom. That of an invalidation for all says when alone: not by whom.
func noticeKinds() map[string]mailKind {
	out := map[string]mailKind{}
	for _, kind := range store.NoticeKinds() {
		k := mailKind{class: store.MailNotice, serverValues: []string{"user"}, logins: []string{"user", "by"}}
		if kind == noticeInvalidated {
			k.serverValues = append(k.serverValues, "when")
		} else if kind != noticeMore {
			k.serverValues = append(k.serverValues, "when", "from")
			if kind != noticeCodesClosed && kind != noticeFactorAsked {
				k.serverValues = append(k.serverValues, "by")
			}
		}
		switch kind {
		case noticeKeyMade, noticeKeyRekeyed:
			k.serverValues = append(k.serverValues, "key", "created")
		case noticeAccountLinked, noticeAccountRemoved, noticeProviderChanged, noticePasswordReset:
			k.serverValues = append(k.serverValues, "provider")
		case noticeKeyWidened:
			k.serverValues = append(k.serverValues, "key", "created")
		case noticeRoleRaised, noticeRoleLowered:
			k.serverValues = append(k.serverValues, "role")
		case noticeRestored:
			k.serverValues = append(k.serverValues, "backup")
		case noticeAddressUnvouched:
			k.serverValues = append(k.serverValues, "until")
		case noticeOwnerWait:
			k.serverValues = append(k.serverValues, "account", "until")
			k.logins = append(k.logins, "account")
		}
		if tellsMailWait(kind) {
			k.serverValues = append(k.serverValues, "until")
		}
		out[kind] = k
	}
	return out
}

// tellsMailWait reports whether the notice of kind says, where the account
// waits for the sensitive mail settings, until when (AP Mail v1.0, Block
// 11): those of a password set or changed and of a role raised, the writes
// that start a wait.
func tellsMailWait(kind string) bool {
	return kind == noticePasswordSet || kind == noticePasswordChanged || kind == noticeRoleRaised
}

// withMailWait is more with the end of the wait of the user userID, where
// one runs.
func (s *Server) withMailWait(userID int64, more map[string]string) map[string]string {
	from, err := s.opts.Store.PasswordMailFrom(context.Background(), userID)
	if err != nil {
		s.log.Warn("mail: a security notice: the wait for the mail settings not read", "user", userID, "error", err)
		return more
	}
	if !s.askNow().Before(from) {
		return more
	}
	out := map[string]string{"until": from.Format(time.RFC3339)}
	maps.Copy(out, more)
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
	causeInvitedAgain    toldCause = "invited_again"     // an invitation renewed: a code, and no password to replace
	causePasswordRemoved toldCause = "password_removed"  // another user removed the password
	causeUpgrade         toldCause = "upgrade"           // a sign-in renewed the password's stored form
	causeServer          toldCause = "server"            // the server itself, at its start
	causeMailReset       toldCause = "mail_reset"        // by a mailed reset link
)

// toldBy is who brought about a change that is told: the cause, the
// client's address, and the login name of who acted, "" where nobody is
// known.
type toldBy struct {
	cause toldCause
	from  string
	actor string
	// viaKey says that an API key of the actor's acted.
	viaKey bool
	// outcome picks the intro of a notice that has several: what became of
	// the address of noticeAddressUnvouched (outcomeRemoved, outcomeGone,
	// outcomeKept), outcomeOff of noticeMailChanged.
	outcome string
	// reset adds to the notice of a removal of all passwords the sentence
	// that the sign-in offers a reset by mail.
	reset bool
	// always says that no bound of a day holds the notice back: the change
	// it tells cost the password itself, so nobody can repeat it freely
	always bool
	// lang, where not "", is the recipient's language, read before a change
	// that removed what says it.
	lang string
}

// actorName is the login name of the principal as a notice names it. A
// principal that is no user changes nothing a notice is sent for, mail
// being off without users: "" is for that alone.
func actorName(p *principal) string {
	if p.named() {
		return p.user.Name
	}
	return ""
}

// keyActs reports whether p is an API key.
func keyActs(p *principal) bool { return p.named() && p.token.Kind == store.TokenAPI }

// byLine is the text of a notice that says by whom: at a sign-in no account
// is named, since whoever had its password may have been anybody.
func byLine(by toldBy) string {
	switch {
	case by.cause == causeSignIn || by.cause == causeUpgrade:
		return "notice.by_sign_in"
	case by.cause == causeMailReset:
		return "notice.by_mail_link"
	case by.viaKey:
		return "notice.by_key"
	}
	return "notice.by"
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
	// the recipients are those of the moment the change was made; a change
	// made while the server stops is told too, in its request
	e, ok, err := st.UserEmail(context.Background(), userID)
	if err != nil {
		s.log.Warn("mail: a security notice not queued: the address not read", "mail", kind, "user", userID, "error", err)
		return
	}
	var to []string
	if ok {
		to = e.Receives(s.mailClock().Now())
	}
	if len(to) > 0 && tellsMailWait(kind) {
		more = s.withMailWait(userID, more)
	}
	s.queueTo(userID, kind, to, nil, by, more)
}

// queueTo queues the notice of kind to each of to and of former, and returns
// at once. former are addresses that the change the notice tells took from
// the account, read before it was made: the outbox admits them for this one
// notice, though the store holds them no more.
func (s *Server) queueTo(userID int64, kind string, to, former []string, by toldBy, more map[string]string) {
	s.queueJobs([]noticeJob{{userID: userID, kind: kind, to: to, former: former, by: by, more: more}})
}

// noticeJob is one notice to queue (queueTo).
type noticeJob struct {
	userID     int64
	kind       string
	to, former []string
	by         toldBy
	more       map[string]string
}

// queueJobs queues the notices of jobs one after another in one job beside
// the change, and returns at once: a change of many users starts no more.
func (s *Server) queueJobs(jobs []noticeJob) {
	st := s.opts.Store
	jobs = slices.DeleteFunc(jobs, func(j noticeJob) bool { return len(j.to)+len(j.former) == 0 })
	if st == nil || st.ReadOnly() || len(jobs) == 0 {
		return
	}
	now := s.mailClock().Now()
	s.background(jobs[0].kind, jobs[0].userID, func(ctx context.Context) {
		for _, j := range jobs {
			s.queueOne(ctx, j.userID, j.kind, j.to, j.former, now, j.by, j.more)
		}
	})
}

// formerAddresses are those of was that got notices at now and that is does
// not mail any more.
func formerAddresses(was, is store.UserEmail, now time.Time) []string {
	var out []string
	for _, a := range was.Receives(now) {
		if !is.Receiving(a, now) {
			out = append(out, a)
		}
	}
	return out
}

// restoreNoticesMax is the most users one restore tells that the users came
// from a backup: a day of the server's notices.
const restoreNoticesMax = store.MailNoticesPerDay

// tellUsers is tellAccount for every user of ids, one after another in one
// goroutine, so that a change that touches many takes one connection at a
// time; the outbox's limits pace the sending. It tells at most max of those
// that have an address, every one for 0.
func (s *Server) tellUsers(ids []int64, kind string, by toldBy, more map[string]string, max int) {
	st := s.opts.Store
	if st == nil || len(ids) == 0 || st.ReadOnly() {
		return
	}
	now := s.mailClock().Now()
	s.background(kind, 0, func(ctx context.Context) {
		told := 0
		for _, id := range ids {
			e, ok, err := st.UserEmail(ctx, id)
			if err != nil {
				s.log.Warn("mail: a security notice not queued: the address not read", "mail", kind, "user", id, "error", err)
				continue
			}
			var to []string
			if ok {
				to = e.Receives(now)
			}
			if len(to) == 0 {
				continue
			}
			if max > 0 && told >= max {
				s.log.Warn("mail: security notices not queued: more users than one change tells", "mail", kind, "told", told)
				return
			}
			told++
			s.queueOne(ctx, id, kind, to, nil, now, by, more)
		}
	})
}

// background runs do beside the change, which Run waits for before the
// store closes; in place where the server stops.
func (s *Server) background(kind string, userID int64, do func(context.Context)) {
	ctx := s.track()
	tracked := ctx != nil
	if !tracked {
		ctx = context.Background()
	}
	run := func() {
		defer s.logPanic("mail: queueing a security notice panicked", "mail", kind, "user", userID)
		do(context.WithoutCancel(ctx))
	}
	if !tracked {
		run()
		return
	}
	s.notices.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.notices.Done()
		run()
	}()
}

// queueOne is queueNotice bounded in time, its failure logged.
func (s *Server) queueOne(ctx context.Context, userID int64, kind string, to, former []string, at time.Time, by toldBy, more map[string]string) {
	ctx, cancel := context.WithTimeout(ctx, noticeTimeout)
	defer cancel()
	if h := s.opts.noticeQueuing; h != nil {
		h(ctx, kind)
	}
	if err := s.queueNotice(ctx, userID, kind, to, former, at, by, more, nil); err != nil {
		s.log.Warn("mail: a security notice not queued", "mail", kind, "user", userID, "cause", string(by.cause), "error", err)
	}
}

// queueNotice writes the notice of kind to each of to and former (queueTo);
// a failure for one does not keep it from the others. add is
// outgoingMail.add: nil writes each row at once.
func (s *Server) queueNotice(ctx context.Context, userID int64, kind string, to, former []string, at time.Time, by toldBy, more map[string]string, add addMail) error {
	m, _, on, err := s.mailSetup(ctx)
	if err != nil {
		return err
	}
	if !on && !m.Ready() {
		s.log.Info("mail: a security notice not queued: mail is not set up", "mail", kind, "user", userID)
		return nil
	}
	if m.NoticesOff && !noticeOfTheSwitch(kind) {
		s.log.Info("mail: a security notice not queued: the security notices are switched off", "mail", kind, "user", userID)
		return nil
	}
	login, subject, body, err := s.noticeMail(ctx, userID, kind, at, by, more)
	if err != nil || login == "" {
		return err
	}
	var failed []error
	for i, address := range slices.Concat(to, former) {
		isFormer := i >= len(to)
		res, err := s.queueMail(ctx, outgoingMail{Kind: kind, To: address, UserID: userID, Subject: subject, Body: body,
			perKind: store.MailNoticesPerKind, former: isFormer, always: by.always, add: add})
		if err == nil && (res == mailLimited || res == mailFull) {
			err = s.queueMore(ctx, userID, login, address, store.NoticeReserved(kind), isFormer)
		}
		failed = append(failed, err)
	}
	return errors.Join(failed...)
}

// noticeMail is the notice of kind about the user of userID as sent: the
// user's login name, "" for no such user, its subject and body.
func (s *Server) noticeMail(ctx context.Context, userID int64, kind string, at time.Time, by toldBy, more map[string]string) (string, string, string, error) {
	u, ok, err := s.opts.Store.UserByID(ctx, userID)
	if err != nil || !ok {
		return "", "", "", err
	}
	zone, _ := s.opts.Store.ServerZone(ctx)
	when := func(t time.Time) string { return t.In(zone).Format("2006-01-02 15:04 MST") }
	k := mailKinds[kind]
	values := map[string]string{}
	for _, name := range slices.Concat(k.serverValues, k.names) {
		switch name {
		case "user":
			values[name] = u.Name
		case "when":
			values[name] = when(at)
		case "from":
			values[name] = by.from
		case "by":
			values[name] = by.actor
		case "created", "backup", "until":
			// no wait runs: the notice says none
			if name == "until" && more[name] == "" && (tellsMailWait(kind) || kind == noticeOwnerWait) {
				values[name] = ""
				continue
			}
			made, err := time.Parse(time.RFC3339, more[name])
			if err != nil {
				return "", "", "", fmt.Errorf("mail: a time of a security notice: %w", err)
			}
			values[name] = when(made)
		default:
			values[name] = more[name]
		}
	}
	subject, body, err := s.noticeText(ctx, userID, kind, by, values)
	return u.Name, subject, body, err
}

// queueMore tells address that a notice to it was dropped: once a day, or
// again an hour after the last where reserved, the dropped one telling of a
// takeover.
func (s *Server) queueMore(ctx context.Context, userID int64, login, address string, reserved, former bool) error {
	subject, body, err := s.mailText(ctx, userID, noticeMore, map[string]string{"user": login})
	if err != nil {
		return err
	}
	_, err = s.queueMail(ctx, outgoingMail{Kind: noticeMore, To: address, UserID: userID, Subject: subject, Body: body, again: reserved, former: former})
	return err
}

// noticeText is mailText with the line of by whom that the kind's template
// names as "notice.by" read as byLine's. A password's stored form renewed at
// a sign-in has a subject and intro of its own (mail.notice_upgrade.*) and no
// line of what to check, which the intro says: it is no change the user made.
// So has the code of a renewed invitation (mail.notice_code_invited.*), whose
// user has no password to have had removed or to change.
func (s *Server) noticeText(ctx context.Context, userID int64, kind string, by toldBy, values map[string]string) (string, string, error) {
	layout, err := mailTemplates.ReadFile("mail/" + kind + ".tmpl")
	if err != nil {
		return "", "", fmt.Errorf("mail: template of %s: %w", kind, err)
	}
	texts, err := mailTexts()
	if err != nil {
		return "", "", err
	}
	lang := cmp.Or(by.lang, s.mailLanguage(ctx, userID))
	text := strings.Replace(string(layout), `"notice.by"`, `"`+byLine(by)+`"`, 1)
	// a restore onto a new box is nobody's account's
	if by.actor == "" && kind == noticeRestored {
		text = strings.Replace(text, "{{t \""+byLine(by)+"\"}}\n", "", 1)
	}
	// the texts of its own, where the kind's would not be true
	own := ""
	switch {
	case by.cause == causeUpgrade && kind == noticePasswordChanged:
		own = "notice_upgrade"
	case by.cause == causeInvitedAgain && kind == noticeCodePassword:
		own = "notice_code_invited"
	}
	if own != "" {
		text = strings.Replace(text, `"`+kind+`.intro"`, `"`+own+`.intro"`, 1)
		text = strings.Replace(text, "{{t \"notice.check\"}}\n", "", 1)
	}
	if by.outcome != "" && by.outcome != outcomeRemoved {
		text = strings.Replace(text, `"`+kind+`.intro"`, `"`+kind+`_`+by.outcome+`.intro"`, 1)
	}
	// one sentence for everybody, which says nothing of who gets a link
	if by.reset && kind == noticeInvalidated {
		intro := `{{t "` + kind + `_` + by.outcome + `.intro"}}`
		text = strings.Replace(text, intro, intro+` {{t "`+kind+`_offer.reset"}}`, 1)
	}
	// nobody made a change the server made at its start, from nowhere
	if by.cause == causeServer {
		text = strings.Replace(text, "{{t \"notice.from\"}}\n", "", 1)
		text = strings.Replace(text, "{{t \""+byLine(by)+"\"}}\n", "", 1)
	}
	subject, body, err := fillMail(s.log, kind, mailKinds[kind], text, texts, lang, values)
	if err != nil || own == "" {
		return subject, body, err
	}
	key := "mail." + own + ".subject"
	return cmp.Or(texts[lang][key], texts[mailDefaultLanguage][key], subject), body, nil
}

// tellKey tells the user u that its API key tok was made or given a new
// secret. The key is named by its id and when it was made: its label is
// text of anybody's who may make a key.
func (s *Server) tellKey(r *http.Request, u store.User, kind string, tok store.Token) {
	p := principalOf(r)
	s.tellAccount(u.ID, kind, toldBy{cause: causeSession, from: s.clientIP(r), actor: actorName(p), viaKey: keyActs(p)},
		map[string]string{"key": strconv.FormatInt(tok.ID, 10), "created": tok.CreatedAt.Format(time.RFC3339)})
}

// tellIdentity tells the user u that an account at the provider of the key
// was linked to it or removed from it. The provider is named by its key: its
// display name is text of anybody's who may set up providers.
func (s *Server) tellIdentity(r *http.Request, u store.User, kind, provider string) {
	p := principalOf(r)
	s.tellAccount(u.ID, kind, toldBy{cause: causeSession, from: s.clientIP(r), actor: actorName(p), viaKey: keyActs(p)}, map[string]string{"provider": provider})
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

// tellAddress tells the user of userID that the account's address was
// replaced by address, or removed where address is "". was are its
// addresses before the change: one that the change dropped is told too.
func (s *Server) tellAddress(userID int64, was store.UserEmail, address string, by toldBy) {
	st := s.opts.Store
	if st == nil {
		return
	}
	kind := noticeAddressChanged
	if address == "" {
		kind = noticeAddressRemoved
	}
	e, ok, err := st.UserEmail(context.Background(), userID)
	if err != nil || !ok {
		if err != nil {
			s.log.Warn("mail: a security notice not queued: the address not read", "mail", kind, "user", userID, "error", err)
		}
		return
	}
	now := s.mailClock().Now()
	to, former := e.Receives(now), formerAddresses(was, e, now)
	// the first address of an account replaces none
	if address != "" && len(former) == 0 && !slices.ContainsFunc(to, func(a string) bool { return !strings.EqualFold(a, address) }) {
		return
	}
	s.queueTo(userID, kind, to, former, by, nil)
}

// The outcomes of an address whose provider account no longer confirms it
// (toldBy.outcome): outcomeRemoved leaves it to receive security notices for
// a while, outcomeGone takes it at once, outcomeKept makes it the user's own.
const (
	outcomeRemoved = "removed"
	outcomeGone    = "gone"
	outcomeKept    = "kept"
	outcomeOff     = "off"
	// outcomeReset of noticeMailChanged: the password reset by mail switched,
	// or the roles it leaves out changed.
	outcomeReset = "reset"
)

// untiedNotices are the notices that tell the user of userID what became of
// its addresses that stood on a sign-in provider's account and do not any
// more: was before the change, is after it. An address dropped by it is told
// too: the account's, where the address before takes the place it would have
// had (outcomeGone).
func (s *Server) untiedNotices(userID int64, was, is store.UserEmail, by toldBy) (jobs []noticeJob) {
	now := s.mailClock().Now()
	current := ""
	if was.Identity != 0 && was.Verified() != "" {
		switch {
		case is.Owns(was.Email):
			if is.Identity == 0 {
				current = outcomeKept
			}
		case strings.EqualFold(is.OldAt(now), was.Email):
			current = outcomeRemoved
		default:
			current = outcomeGone
		}
	}
	tell := func(outcome string, to, former []string) {
		by.outcome = outcome
		until := is.OldUntil
		if until.IsZero() {
			until = now
		}
		jobs = append(jobs, noticeJob{userID: userID, kind: noticeAddressUnvouched, to: to, former: former, by: by, more: map[string]string{"until": until.Format(time.RFC3339)}})
	}
	// the address before keeps its seven days whatever happened to its
	// identity, so only the account's has something to tell
	if current != "" {
		var former []string
		if current == outcomeGone {
			former = []string{was.Email}
		}
		tell(current, is.Receives(now), former)
	}
	return jobs
}

// tellsDeleted reads, before u is removed, where its security notices go and
// in which language, and returns what tells them that it was.
func (s *Server) tellsDeleted(r *http.Request, u store.User) func() {
	st := s.opts.Store
	ctx := context.WithoutCancel(r.Context())
	e, ok, err := st.UserEmail(ctx, u.ID)
	if err != nil {
		s.log.Warn("mail: a security notice not queued: the address not read", "mail", noticeUserDeleted, "user", u.ID, "error", err)
	}
	if err != nil || !ok {
		return func() {}
	}
	to := e.Receives(s.mailClock().Now())
	by := s.requestBy(r)
	by.lang = s.mailLanguage(ctx, u.ID)
	return func() { s.queueTo(u.ID, noticeUserDeleted, nil, to, by, nil) }
}

// requestBy is who brought about a change made by the request r.
func (s *Server) requestBy(r *http.Request) toldBy {
	p := principalOf(r)
	return toldBy{cause: causeSession, from: s.clientIP(r), actor: actorName(p), viaKey: keyActs(p)}
}

// tellUserChanged tells the user that was that it is disabled or enabled
// again, that its end is later or gone, and that its role is another: more where the new one gives anything
// the old one did not (roleBeyond).
func (s *Server) tellUserChanged(r *http.Request, roles []store.Role, was, now store.User) {
	by := s.requestBy(r)
	if laterEnd(was.ExpiresAt, now.ExpiresAt) {
		s.tellAccount(now.ID, noticeUserEndLater, by, nil)
	}
	switch {
	case now.Disabled && !was.Disabled:
		s.tellAccount(now.ID, noticeUserDisabled, by, nil)
	case was.Disabled && !now.Disabled:
		s.tellAccount(now.ID, noticeUserEnabled, by, nil)
	}
	if now.Role == was.Role {
		return
	}
	kind := noticeRoleLowered
	if roleBeyond(roles, now.Role, was.Role) {
		kind = noticeRoleRaised
	}
	s.tellAccount(now.ID, kind, by, map[string]string{"role": now.Role})
}

// tellRole tells every user of the role that its rights changed: more where
// gains says so.
func (s *Server) tellRole(r *http.Request, key string, gains bool) {
	st := s.opts.Store
	users, err := st.Users(context.WithoutCancel(r.Context()))
	if err != nil {
		s.log.Warn("mail: security notices not queued: the users of a role not read", "role", key, "error", err)
		return
	}
	var ids []int64
	for _, u := range users {
		if u.Role == key {
			ids = append(ids, u.ID)
		}
	}
	kind := noticeRoleLowered
	if gains {
		kind = noticeRoleRaised
	}
	s.tellUsers(ids, kind, s.requestBy(r), map[string]string{"role": key}, 0)
}

// widerKey reports whether the key now can do more than it was: held to
// fewer addresses or none, switched to manage users, kept from the idle
// limit, or its end later or removed.
func widerKey(was, now store.Token) bool {
	if now.ManagesUsers && !was.ManagesUsers || now.IdleExempt && !was.IdleExempt || laterEnd(was.ExpiresAt, now.ExpiresAt) {
		return true
	}
	if len(was.AllowedFrom) == 0 {
		return false
	}
	if len(now.AllowedFrom) == 0 {
		return true
	}
	return slices.ContainsFunc(now.AllowedFrom, func(n netip.Prefix) bool {
		return !slices.ContainsFunc(was.AllowedFrom, func(w netip.Prefix) bool { return w.Bits() <= n.Bits() && w.Contains(n.Addr()) })
	})
}

// tellRestored tells the users a restore of the users brought that they come
// from a backup, at the addresses they hold now: not for a restricted one,
// whose backup is not trusted.
func (s *Server) tellRestored(r *http.Request, res serverbackup.Restored) {
	st := s.opts.Store
	if st == nil || res.Restricted || !res.Committed {
		return
	}
	// the addresses the restore took from their provider accounts, those of
	// a restore of providers without users too
	var jobs []noticeJob
	for i, u := range res.Report.Untied {
		if i >= restoreNoticesMax {
			s.log.Warn("mail: security notices not queued: more users than one change tells", "mail", noticeAddressUnvouched, "told", i)
			break
		}
		jobs = append(jobs, s.untiedNotices(u.UserID, u.Was, u.Is, s.requestBy(r))...)
	}
	s.queueJobs(jobs)
	if !res.Selection.Has(serverbackup.ScopeUsers) {
		return
	}
	users, err := st.Users(context.WithoutCancel(r.Context()))
	if err != nil {
		s.log.Warn("mail: security notices not queued: the restored users not read", "error", err)
		return
	}
	ids := make([]int64, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}
	s.tellUsers(ids, noticeRestored, s.requestBy(r), map[string]string{"backup": res.BackupTime.Format(time.RFC3339)}, restoreNoticesMax)
}

// watchProviderAddresses reads the addresses that stand on a sign-in
// provider's account, before a change of accounts or providers, and returns
// what tells their users, after it, of those that do not any more.
func (s *Server) watchProviderAddresses(ctx context.Context) func(by toldBy) {
	st := s.opts.Store
	ctx = context.WithoutCancel(ctx)
	before, err := st.UserEmails(ctx)
	if err != nil {
		s.log.Warn("mail: security notices not queued: the addresses not read", "error", err)
		return func(toldBy) {}
	}
	return func(by toldBy) {
		var jobs []noticeJob
		for id, was := range before {
			if was.Identity == 0 && was.OldIdentity == 0 {
				continue
			}
			is, ok, err := st.UserEmail(ctx, id)
			if err != nil {
				s.log.Warn("mail: a security notice not queued: the address not read", "mail", noticeAddressUnvouched, "user", id, "error", err)
				continue
			}
			if ok {
				jobs = append(jobs, s.untiedNotices(id, was, is, by)...)
			}
		}
		s.queueJobs(jobs)
	}
}

// tellOwnersOfOwner tells every owner but the account of userID that
// somebody else's write made that account an owner, or gave that owner a way
// in: a password, a one-time code, an account at a provider (AP Mail v1.0,
// Block 11). The account has its own notices. The notice names the end of the
// wait for the sensitive mail settings where one runs and a password is set.
// It goes whatever the day's bounds and the security notices' switch say, as
// those of the mail settings do. It tells nothing where the account is no
// owner, the writer is the account, or the server has had no way in.
func (s *Server) tellOwnersOfOwner(r *http.Request, userID int64) {
	st := s.opts.Store
	if st == nil || principalOf(r).mode == modeOpen || principalOf(r).user.ID == userID {
		return
	}
	ctx := context.WithoutCancel(r.Context())
	u, ok, err := st.UserByID(ctx, userID)
	if err == nil && (!ok || u.Role != store.RoleOwner) {
		return
	}
	var from time.Time
	if err == nil && u.HasPassword {
		from, err = st.PasswordMailFrom(ctx, userID)
	}
	var users []store.User
	if err == nil {
		users, err = st.Users(ctx)
	}
	if err != nil {
		s.log.Warn("mail: security notices not queued: an owner not read", "mail", noticeOwnerWait, "user", userID, "error", err)
		return
	}
	var ids []int64
	for _, o := range users {
		if o.Role == store.RoleOwner && o.ID != userID {
			ids = append(ids, o.ID)
		}
	}
	more := map[string]string{"account": u.Name}
	if s.askNow().Before(from) {
		more["until"] = from.Format(time.RFC3339)
	}
	by := s.requestBy(r)
	by.always = true
	s.tellUsers(ids, noticeOwnerWait, by, more, 0)
}

// ownerNoticesPerDay is the most notices of a change of the mail settings
// that one address of an owner gets a day, so that changing them to and fro
// floods nobody.
const ownerNoticesPerDay = 6

// tellOwnersOfMail tells every owner's addresses of a change of the mail
// settings, by the notices of told in their order. With direct they are sent
// by the settings m and their password, those of before the change: the
// outbox sends by the settings it finds. A mail that does not go then is
// queued, so that it is not lost, and without direct, mail being off before,
// all are. An address takes ownerNoticesPerDay a day of those of a change
// that cost no password (toldBy.always). A warning in
// the log says that not every owner was told so. It returns at once.
func (s *Server) tellOwnersOfMail(r *http.Request, told []ownerNotice, m store.Mail, secret store.MailSecret, direct bool) {
	st := s.opts.Store
	users, err := st.Users(context.WithoutCancel(r.Context()))
	if err != nil {
		s.log.Warn("mail: security notices not queued: the owners not read", "mail", told[0].kind, "error", err)
		return
	}
	now := s.mailClock().Now()
	type owner struct {
		id int64
		to []string
	}
	var owners []owner
	for _, u := range users {
		if u.Role != store.RoleOwner {
			continue
		}
		e, ok, err := st.UserEmail(r.Context(), u.ID)
		if err != nil {
			s.log.Warn("mail: a security notice not queued: the address not read", "mail", told[0].kind, "user", u.ID, "error", err)
			continue
		}
		if to := e.Receives(now); ok && len(to) > 0 {
			owners = append(owners, owner{u.ID, to})
		}
	}
	client := s.mailClient(m, secret)
	s.background(told[0].kind, 0, func(ctx context.Context) {
		// one job at a time, so that the count of the day holds
		s.outbox.telling.Lock()
		defer s.outbox.telling.Unlock()
		untold := false
		defer func() {
			if untold {
				s.logMail(mailStateUntold, "warn")
			}
		}()
		for _, o := range owners {
			for _, n := range told {
				_, subject, body, err := s.noticeMail(ctx, o.id, n.kind, now, n.by, nil)
				if err != nil {
					s.log.Warn("mail: a security notice not sent", "mail", n.kind, "user", o.id, "error", err)
					untold = true
					continue
				}
				for _, address := range o.to {
					if !n.by.always && s.ownerNoticesFull(ctx, address, now) {
						s.log.Warn("mail: a security notice not sent: the address has had the day's", "mail", n.kind, "to", mail.Mask(address))
						untold = true
						continue
					}
					if !direct {
						s.queueOne(ctx, o.id, n.kind, []string{address}, nil, now, n.by, nil)
						continue
					}
					id, err := mail.NewMessageID(m.From)
					if err == nil {
						send, cancel := s.mailSendContext(ctx, s.mailDeadline)
						err = client.Send(send, "", mail.Message{FromName: m.FromName, From: m.From, ReplyTo: m.ReplyTo, To: address, Subject: subject, Body: body, MessageID: id})
						cancel()
					}
					if err != nil {
						s.log.Warn("mail: a security notice not sent by the settings of before, queued", "mail", n.kind, "to", mail.Mask(address), "error", err)
						untold = true
						s.queueOne(ctx, o.id, n.kind, []string{address}, nil, now, n.by, nil)
						continue
					}
					if err := st.SentMailTo(ctx, id, n.kind, store.MailNotice, o.id, address, now); err != nil {
						s.log.Warn("mail: a security notice not counted", "mail", n.kind, "error", err)
					}
				}
			}
		}
	})
}

// ownerNotice is one notice of a change of the mail settings.
type ownerNotice struct {
	kind string
	by   toldBy
}

// ownerNoticesFull reports whether address has had its notices of changes of
// the mail settings for the day before now, sent or waiting.
func (s *Server) ownerNoticesFull(ctx context.Context, address string, now time.Time) bool {
	rows, err := s.opts.Store.OutboxMails(ctx)
	if err != nil {
		s.log.Warn("mail: the day's security notices not counted", "error", err)
		return false
	}
	n := 0
	for _, m := range rows {
		if (m.Kind == noticeMailChanged || m.Kind == noticeNoticesOff) && m.State != store.MailCancelled &&
			m.Created.After(now.Add(-24*time.Hour)) && s.opts.Store.SentTo(m, address) {
			n++
		}
	}
	return n >= ownerNoticesPerDay
}

// noticeOfTheSwitch reports whether kind goes whatever the security notices'
// switch says: those of the mail settings, of that switch itself, of an
// owner made or given a way in by somebody else, and of an invalidation for
// all.
func noticeOfTheSwitch(kind string) bool {
	return kind == noticeMailChanged || kind == noticeNoticesOff || kind == noticeNoticesOn || kind == noticeOwnerWait || kind == noticeInvalidated
}

// tellInvalidated queues the notices of the step of an invalidation that is
// not told yet, one for each enabled user who receives mail, whoever ran it
// from the page among them, and clears the record of it in the transaction that queues them: a server that ends
// before has told nobody and tells at its next start. The tick, the start
// and a button's route call it. One attempt ends within invalidatedTimeout,
// so that the tick reads the maintenance mode again; a failed one is logged
// once and tried again invalidatedRetry later at the soonest.
func (s *Server) tellInvalidated(ctx context.Context) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return
	}
	s.untold.Lock()
	defer s.untold.Unlock()
	// the second bound keeps a clock set back from holding the retry
	now := s.mailClock().Now()
	if wait := s.untoldNext.Sub(now); wait > 0 && wait <= invalidatedRetry {
		return
	}
	bounded, cancel := context.WithTimeout(ctx, invalidatedTimeout)
	defer cancel()
	err := s.queueInvalidated(bounded)
	s.untoldNext = time.Time{}
	if err != nil {
		s.untoldNext = now.Add(invalidatedRetry)
		if ctx.Err() == nil && !s.untoldFailed {
			logFailed(ctx, s.log, slog.LevelWarn, "mail: the notices of an invalidation not queued, tried again", err)
		}
	}
	s.untoldFailed = err != nil
}

// queueInvalidated is tellInvalidated under s.untold.
func (s *Server) queueInvalidated(ctx context.Context) error {
	st := s.opts.Store
	untold, version, ok, err := st.InvalidationUntold(ctx)
	if err != nil || !ok {
		return err
	}
	var mails []store.QueuedMail
	collect := func(_ context.Context, row store.OutboxMail, body string, since time.Time, admit func([]store.OutboxMail) error) (string, error) {
		mails = append(mails, store.QueuedMail{Mail: row, Body: body, Since: since, Admit: admit})
		return "", nil
	}
	logins := map[int64]string{}
	var users []store.User
	if untold.Step != "" {
		if users, err = st.Users(ctx); err != nil {
			return err
		}
	}
	by := toldBy{cause: causeServer}
	// the sessions' step is the template's own text
	if untold.Step != store.StepSessions {
		by.outcome = untold.Step
		// only where the sign-in offers it and no removal left it off
		if untold.Reset {
			if by.reset, err = s.resetOffered(ctx); err != nil {
				return err
			}
		}
	}
	now := s.mailClock().Now()
	for _, u := range users {
		if u.IntegrationID != 0 || u.Disabled || u.Expired(now) {
			continue
		}
		e, ok, err := st.UserEmail(ctx, u.ID)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if to := e.Receives(now); len(to) > 0 {
			logins[u.ID] = u.Name
			if err := s.queueNotice(ctx, u.ID, noticeInvalidated, to, nil, untold.At, by, nil, collect); err != nil {
				return err
			}
		}
	}
	refused, done, err := st.ToldInvalidation(ctx, version, mails)
	if err != nil || !done {
		return err
	}
	// cleared now, so said once; the value stays out of the log
	if untold.Step == "" {
		s.log.Warn("mail: the record of an invalidation to tell did not read, cleared: no notice is sent")
	}
	s.wakeMail()
	for _, i := range refused {
		m := mails[i].Mail
		s.log.Warn("mail not queued: the recipient's limit", "mail", m.Kind, "user", m.UserID, "to", mail.Mask(m.Recipient))
		if err := s.queueMore(ctx, m.UserID, logins[m.UserID], m.Recipient, true, false); err != nil {
			s.log.Warn("mail: a security notice not queued", "mail", noticeMore, "user", m.UserID, "error", err)
		}
	}
	return nil
}

// tellOwners queues the notice of kind to every owner's addresses, before it
// returns: the last one before the security notices are switched off, and the
// first after they are switched on.
func (s *Server) tellOwnersBy(r *http.Request, kind string, by toldBy) {
	st := s.opts.Store
	ctx := context.WithoutCancel(r.Context())
	users, err := st.Users(ctx)
	if err != nil {
		s.log.Warn("mail: security notices not queued: the owners not read", "mail", kind, "error", err)
		return
	}
	now := s.mailClock().Now()
	for _, u := range users {
		if u.Role != store.RoleOwner {
			continue
		}
		e, ok, err := st.UserEmail(ctx, u.ID)
		if err != nil {
			s.log.Warn("mail: a security notice not queued: the address not read", "mail", kind, "user", u.ID, "error", err)
			continue
		}
		if to := e.Receives(now); ok && len(to) > 0 {
			s.queueOne(ctx, u.ID, kind, to, nil, now, by, nil)
		}
	}
}
