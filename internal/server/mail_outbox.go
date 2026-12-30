// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The outbox of account mail (AP Mail v1.0, Block 3; docs/store.md section
// 5). queueMail is the one way a mail is queued: it refuses while mail is
// off (mailSetup, the one check), for an address that is none, for one that
// is not verified where the kind needs that, and over the recipient's limit, and stores the mail with its body sealed. One worker,
// started by Run, sends the queued mails one at a time, at least once, each
// try with the same Message-ID:
//
//   - a temporary failure is tried again after 1, 5 and 30 minutes, 2 hours,
//     then every 6 hours, until 24 hours or the mail's expiry, which give it
//     up; a 5xx to RCPT or DATA gives it up at once; no mail waits longer
//     than 72 hours, whatever stopped its 24;
//   - a configuration fault pauses the outbox: it keeps its rows, counts no
//     try and probes with the oldest mail after 1, 5 and 30 minutes, then
//     hourly, and at once when the settings change (mailChanged);
//   - a mail over the server's limit waits; the 24 hours run neither then
//     nor while the outbox is paused, the expiry does;
//   - after a restore of the users mail is off until a person answers
//     (store/mail_off.go): nothing is sent and no waiting mail ages;
//   - a warning line of kind mail says that mail fails, that the smarthost
//     refuses one recipient after another, or that the outbox is paused, and
//     one line that mail goes out again (logalerts.go settles the alert).
//
// No address goes unmasked into a log line.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.metaworx.ch/massimo/internal/mail"
	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/store"
)

// The limits of the outbox beside the server's two of the settings.
const (
	mailNoticesPerHour       = 30                            // security notices, a budget of their own
	mailNoticesPerDay        = store.MailNoticesPerDay       // that no other kind counts against
	mailFirstsPerHour        = 60                            // the firsts of the takeover kinds (firstOfKind),
	mailFirstsPerDay         = 400                           // a reserve beside the notices' budget
	mailNoticesPerRecipient  = store.MailNoticesPerRecipient // a day
	mailPerRecipient         = 10                            // any other mail, a day
	mailResetsPerRecipient   = 3                             // a day
	mailAsksPerHour          = 30                            // requests to managers, a budget of their own
	mailAsksPerDay           = 200                           // that no other kind counts against
	mailUnverifiedPerAddress = 4                             // a day, of all accounts together
	// mailUnverifiedPerAddressCap bounds, a day, what an account with no
	// mail to the address yet is still admitted beyond the above
	mailUnverifiedPerAddressCap = 8
	mailRefusedRecipients       = 3 // in a row, before the warning (refused)
)

const (
	mailGiveUp = store.MailGiveUp
	mailKeep   = 30 * 24 * time.Hour // a row sent or given up
	// mailMaxAge is the longest a mail waits, its 24 hours stopped or not.
	mailMaxAge = store.MailMaxAge
	// mailIdle is the longest the worker sleeps, so that old rows go.
	mailIdle = time.Hour
	// mailTrouble is when the worker tries again after the store failed it.
	mailTrouble = time.Minute
)

var (
	mailBackoff = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour}
	mailProbes  = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, time.Hour}
)

// stepOf is the n-th step of steps from 0, the last one repeating.
func stepOf(steps []time.Duration, n int) time.Duration {
	return steps[min(max(n, 0), len(steps)-1)]
}

// addMail stores a mail's row, as store.NewMail does.
type addMail func(ctx context.Context, row store.OutboxMail, body string, since time.Time, admit func([]store.OutboxMail) error) (string, error)

// outgoingMail is a mail for the outbox. The sender comes from the settings
// at the time it is sent.
type outgoingMail struct {
	Kind string // what the mail is, such as test (mailKinds)
	To   string // the recipient's address
	// UserID is the user it is about, 0 for none: cancelled with it. Whether
	// To is a verified address is read from that user's row (addressVerified),
	// never said by the caller.
	UserID  int64
	ToName  string // the recipient's name; empty for none
	Subject string
	Body    string
	Expires time.Time // of its link; zero for none
	// perKind is the most mails of Kind that one user's recipient gets a
	// day; 0 for no such limit.
	perKind int
	// again says of a NoticeMore that a notice of a reserved kind was
	// dropped: it goes unless one went in the last MailMoreAgain.
	again bool
	// add, where not nil, stores the row in place of store.NewMail, with what
	// the same transaction must do (store.QueueVerification).
	add addMail
	// former says that the account's change that the mail tells took To
	// from it: it is admitted, for a security notice alone (queueTo)
	former bool
	// always says that the recipient's bounds do not hold this mail back: a
	// notice of a change that cost the password itself (toldBy.always)
	always bool
	// asBefore says that To is q's user's address that waits and is its
	// address before too (WaitsAsBefore); queueMail reads it
	asBefore bool
}

// mailKind is what a kind of mail is: its class, and the placeholders its
// texts take (mail_texts.go).
type mailKind struct {
	class store.MailClass
	// serverValues are written by the server, such as a time or the client's
	// address, and the login name in a mail to that account's own verified
	// address, which stays whole. Nothing a user typed may go here: a
	// name a user set goes into names alone.
	serverValues []string
	// logins are those of serverValues that are login names, shown so that
	// no mail program makes a link of one (unlinked).
	logins []string
	// names are set by a user, such as a display name: a mail shows them as
	// plain words (mailName).
	names []string
	// link says that the mail holds a link (mail_links.go): it is not
	// queued while the server has no https public address.
	link bool
	// unverified says that the kind goes to an address that is not a
	// verified one of its user: the verification mail, and an invitation
	// (Block 9). Every other kind is refused for one (mailUnverified).
	unverified bool
	// before says that the kind goes to the address before too, as every
	// security notice (class store.MailNotice) does.
	before bool
}

// mailKinds are the kinds of mail. A later kind of mail is added here,
// with its template mail/<kind>.tmpl and its texts mail.<kind>.* in
// ui/i18n.
var mailKinds = map[string]mailKind{
	kindTestMail: {class: store.MailNormal, unverified: true},
	// the login name is set by whoever made the user, and the mail goes to
	// an address nobody has verified: it is a name, shown as plain words
	kindVerifyMail: {class: store.MailNormal, serverValues: []string{"link"}, names: []string{"user"}, link: true, unverified: true},
	// the request to a manager (second_ask.go): the asking user's stored
	// login name, shown so that no mail program makes a link of it
	kindFactorAsk: {class: store.MailAsk, serverValues: []string{"user", "when", "from"}, logins: []string{"user"}},
	// and the one that says that more asked than a manager is mailed about
	kindFactorAskMore: {class: store.MailAsk},
	// the link of a password reset, to the confirmed address (mail_reset.go)
	store.KindResetMail: {class: store.MailReset, serverValues: []string{"link", "user"}, logins: []string{"user"}, link: true},
	// to the address before, which was verified: the link that drops it;
	// release_removed holds its texts after a removal, and is queued as it
	kindReleaseMail:    releaseKind,
	kindReleaseRemoved: releaseKind,
}

var releaseKind = mailKind{class: store.MailNormal, serverValues: []string{"link", "when", "until"}, names: []string{"user"}, link: true, before: true}

// kindTestMail is the kind of the test mail.
const kindTestMail = "test"

func init() {
	for kind, k := range noticeKinds() {
		mailKinds[kind] = k
	}
}

// mailKindOf is the kind named; false for one that is none.
func (s *Server) mailKindOf(kind string) (mailKind, bool) {
	if k, ok := mailKinds[kind]; ok {
		return k, true
	}
	k, ok := s.opts.mailKinds[kind]
	return k, ok
}

// mailQueueResult says whether queueMail queued a mail, or why not.
type mailQueueResult int

const (
	mailQueued     mailQueueResult = iota
	mailOff                        // not in users mode, switched off, or not set up
	mailLimited                    // over the recipient's limit
	mailFull                       // too many mails wait
	mailBadAddress                 // no bare ASCII address
	mailExpired                    // its expiry is past
	mailNoAddress                  // it holds a link and there is no https public address
	mailUnverified                 // its kind goes to a verified address alone, and this is none
)

// sealedMail is what the sealed body of a row holds.
type sealedMail = store.MailContent

// mailState is what the server holds of the outbox's worker.
type mailState struct {
	wake    chan struct{}
	resume  atomic.Bool  // the settings changed: a pause ends
	changes atomic.Int64 // of the settings, so that an older send pauses nothing
	armed   atomic.Int64 // the worker's waits begun, for the tests
	// releases are the release mails a limit held back, by the user; the
	// worker's alone
	releases map[int64]releaseWait
	telling  sync.Mutex // one job at a time tells the owners of a change of the settings
}

// mailWorker is the worker's own state.
type mailWorker struct {
	s       *Server
	st      *store.Store
	paused  bool
	probes  int       // the probes that failed
	probeAt time.Time // the next one
	// alert is the state of the warning that is out, "" for none; rearmed
	// lets the next failure warn anew, after a change of the settings.
	alert   string
	rearmed bool
	// refused are the recipients refused for good since the last mail that
	// went.
	refused map[string]bool
	// noticesOff says that the log's last word on the security notices is
	// that they are off (stands).
	noticesOff bool
	waiting    bool // the warning of notices that wait with mail off is out
}

var (
	errMailLimit = errors.New("over the recipient's limit")
	errMailFull  = errors.New("too many mails wait")
)

// mailSetup answers the settings mail is sent by, and whether it is sent:
// only in users mode, switched on, with a smarthost and a sender. It is the
// one check of every queueing and every send: the settings stay on when the
// server leaves users mode.
func (s *Server) mailSetup(ctx context.Context) (store.Mail, store.MailSecret, bool, error) {
	if s.opts.Store == nil || s.authMode(ctx) != modeUsers {
		return store.Mail{}, store.MailSecret{}, false, nil
	}
	m, secret, err := s.opts.Store.Mail(ctx)
	if err != nil {
		return store.Mail{}, store.MailSecret{}, false, err
	}
	// off by a restore, also where a later one brought the switch on
	restored, err := s.opts.Store.MailRestore(ctx)
	if err != nil {
		return store.Mail{}, store.MailSecret{}, false, err
	}
	return m, secret, m.Enabled() && !restored.Off, nil
}

// mailClock is the outbox's clock: Options.mailClock in the tests.
func (s *Server) mailClock() notify.Clock {
	if s.opts.mailClock != nil {
		return s.opts.mailClock
	}
	return realClock{}
}

// wakeMail wakes the worker.
func (s *Server) wakeMail() {
	select {
	case s.outbox.wake <- struct{}{}:
	default:
	}
}

// mailChanged tells the worker that the settings changed.
func (s *Server) mailChanged() {
	s.outbox.changes.Add(1)
	s.outbox.resume.Store(true)
	s.wakeMail()
}

// queueMail queues a mail for the outbox, or says why not; an error is the
// store's, or a kind that is none.
//
// Two rules bind a later block's public route that queues a mail for an
// address a stranger typed: it answers the same whether or not the address
// is known, and queues off the request's path, so that neither the answer
// nor its time says which; and a notice that a stranger can cause has a
// limit of its own per trigger in front of it, since the notices' budget is
// shared by every user.
func (s *Server) queueMail(ctx context.Context, q outgoingMail) (mailQueueResult, error) {
	k, known := s.mailKindOf(q.Kind)
	class := k.class
	if !known {
		return mailOff, fmt.Errorf("mail: unknown kind %q", q.Kind)
	}
	m, _, on, err := s.mailSetup(ctx)
	if err != nil {
		return mailOff, err
	}
	// a security notice waits while mail is set up and off, as the rows
	// queued before it was switched off do
	if !on && !(class == store.MailNotice && m.Ready()) || s.opts.Store.ReadOnly() {
		return mailOff, nil
	}
	if class == store.MailNotice && m.NoticesOff && !noticeOfTheSwitch(q.Kind) {
		return mailOff, nil
	}
	if k.link && s.mailPublicURL() == "" {
		s.log.Warn("mail not queued: no https public address, set MASSIMO_PUBLIC_URL", "mail", q.Kind)
		return mailNoAddress, nil
	}
	if mail.CheckAddress(q.To) != nil {
		s.log.Warn("mail not queued: no address", "mail", q.Kind, "to", mail.Mask(q.To))
		return mailBadAddress, nil
	}
	now := s.mailClock().Now()
	if !q.Expires.IsZero() && !q.Expires.After(now) {
		return mailExpired, nil
	}
	// by the stored state alone: no caller can claim an address verified
	verified, err := s.addressVerified(ctx, q.UserID, q.To, k.before || class == store.MailNotice, now)
	if err != nil {
		return mailOff, err
	}
	// the one exception: a notice of the change that took the address
	verified = verified || q.former && class == store.MailNotice
	if !verified && !k.unverified {
		s.log.Warn("mail not queued: its address is not a verified one", "mail", q.Kind, "to", mail.Mask(q.To))
		return mailUnverified, nil
	}
	if !verified && q.UserID != 0 {
		e, ok, err := s.opts.Store.UserEmail(ctx, q.UserID)
		if err != nil {
			return mailOff, err
		}
		q.asBefore = ok && e.WaitsAsBefore(now) && strings.EqualFold(e.Pending, q.To)
	}
	id, err := mail.NewMessageID(m.From)
	if err != nil {
		return mailOff, err
	}
	body, err := json.Marshal(sealedMail{To: q.To, UserID: q.UserID, ToName: q.ToName, Subject: q.Subject, Body: q.Body})
	if err != nil {
		return mailOff, err
	}
	row := store.OutboxMail{MessageID: id, Kind: q.Kind, Class: class, Recipient: q.To, UserID: q.UserID,
		Expires: q.Expires, GiveUp: now.Add(mailGiveUp), NextTry: now, Created: now}
	since := now.Add(-24 * time.Hour)
	add := q.add
	if add == nil {
		add = s.opts.Store.NewMail
	}
	_, err = add(ctx, row, string(body), since, func(rows []store.OutboxMail) error {
		// a reserved notice is bound by its kind's limit, and the one for
		// what was dropped by its own
		if !q.always && q.Kind != store.NoticeMore && !store.NoticeReserved(q.Kind) && queueFull(rows, class, m.PerDay) {
			return errMailFull
		}
		if !q.always && (overRecipient(s.opts.Store, rows, since, q, class, verified) || overKind(s.opts.Store, rows, since, q)) {
			return errMailLimit
		}
		return nil
	})
	switch {
	case errors.Is(err, errMailLimit):
		s.log.Warn("mail not queued: the recipient's limit", "mail", q.Kind, "user", q.UserID, "to", mail.Mask(q.To))
		return mailLimited, nil
	case errors.Is(err, errMailFull):
		s.log.Warn("mail not queued: too many mails wait", "mail", q.Kind, "user", q.UserID, "to", mail.Mask(q.To))
		return mailFull, nil
	case err != nil:
		return mailOff, err
	}
	s.wakeMail()
	return mailQueued, nil
}

// queueFull reports whether as many mails of class wait in rows as twice
// what a day sends: security notices, requests to managers, password resets
// (a third of the day's) and every other mail apart.
func queueFull(rows []store.OutboxMail, class store.MailClass, perDay int) bool {
	bound := 2 * perDay
	switch class {
	case store.MailNotice:
		bound = 2 * mailNoticesPerDay
	case store.MailAsk:
		bound = 2 * mailAsksPerDay
	case store.MailReset:
		bound = 2 * max(perDay/3, 1)
	}
	n := 0
	for _, m := range rows {
		if (m.State == store.MailQueued || m.State == store.MailSending) && m.Class == class {
			n++
		}
	}
	return n >= bound
}

// sendRank is a class's turn: security notices first, a password reset
// last, a request to a manager before the resets.
func sendRank(class store.MailClass) int {
	switch class {
	case store.MailNotice:
		return 0
	case store.MailNormal:
		return 1
	case store.MailAsk:
		return 2
	}
	return 3
}

// overKind reports whether q's recipient has had q.perKind mails of q's kind
// for q's user since since.
func overKind(st *store.Store, rows []store.OutboxMail, since time.Time, q outgoingMail) bool {
	if q.perKind == 0 {
		return false
	}
	n := 0
	for _, m := range rows {
		if m.Kind == q.Kind && m.UserID == q.UserID && st.SentTo(m, q.To) && m.Created.After(since) && m.State != store.MailCancelled {
			n++
		}
	}
	return n >= q.perKind
}

// overRecipient reports whether q's recipient has had what one day gives it,
// of the mails of rows queued since since.
func overRecipient(st *store.Store, rows []store.OutboxMail, since time.Time, q outgoingMail, class store.MailClass, verified bool) bool {
	// a manager's requests are counted by the manager, and apart from all
	// else the recipient gets
	if class == store.MailAsk {
		asks := 0
		if q.Kind != kindFactorAsk {
			return false // the one that says that more asked: once, by its kind
		}
		for _, m := range rows {
			if m.Kind == kindFactorAsk && m.UserID == q.UserID && m.Created.After(since) && m.State != store.MailCancelled {
				asks++
			}
		}
		return asks >= factorAsksPerManager
	}
	notices, others, resets := 0, 0, 0
	// the share of an unverified address, over all accounts and the user's own
	all, own := 0, 0
	for _, m := range rows {
		if m.Class == store.MailAsk || !st.SentTo(m, q.To) || !m.Created.After(since) || m.State == store.MailCancelled {
			continue
		}
		// a confirmation of the address starts its unverified count anew, and
		// no other limit
		// nor the account's own security notices to an address it had confirmed,
		// which gets them as the address before (Mail.D49-A): they would hold
		// back the link that confirms it again
		if !m.Reset && !(q.asBefore && m.Class == store.MailNotice && m.UserID == q.UserID) {
			all++
			if m.UserID == q.UserID {
				own++
			}
		}
		switch m.Class {
		case store.MailNotice:
			notices++
		case store.MailReset:
			resets++
			others++
		default:
			others++
		}
	}
	// An unverified address is held to its share whatever the kind, over all
	// accounts; an account that mailed it nothing within the day is admitted
	// once beyond it, so that others do not keep it from confirming.
	if !verified && (all >= mailUnverifiedPerAddressCap || all >= mailUnverifiedPerAddress && own > 0) {
		return true
	}
	if class == store.MailNotice {
		if q.again {
			since = since.Add(24*time.Hour - store.MailMoreAgain)
		}
		return st.NoticeFull(rows, since, q.Kind, q.To)
	}
	return others >= mailPerRecipient || class == store.MailReset && resets >= mailResetsPerRecipient
}

// windowFree is when a window of length d that takes limit mails has room
// again, the sends at sent in their order; the zero time where it has room
// now.
func windowFree(sent []time.Time, now time.Time, d time.Duration, limit int) time.Time {
	from, _ := slices.BinarySearchFunc(sent, now.Add(-d), func(a, b time.Time) int {
		return cmp.Or(a.Compare(b), -1) // after those at the edge
	})
	if in := sent[from:]; len(in) >= limit {
		return in[len(in)-limit].Add(d)
	}
	return time.Time{}
}

// budgetFree is when the server's limits take a mail of class again, the
// mails sent within a day in sent; the zero time where they take it now. A
// reset takes at most a third of the hourly and of the daily limit, one at
// least, so that resets alone use up neither.
func budgetFree(class store.MailClass, sent []store.OutboxMail, m store.Mail, now time.Time) time.Time {
	var notices, others, resets, asks []time.Time
	for _, row := range sent {
		if row.Class == store.MailAsk {
			asks = append(asks, row.SentAt)
			continue
		}
		if row.Class == store.MailNotice {
			notices = append(notices, row.SentAt)
			continue
		}
		others = append(others, row.SentAt)
		if row.Class == store.MailReset {
			resets = append(resets, row.SentAt)
		}
	}
	for _, t := range [][]time.Time{notices, others, resets, asks} {
		slices.SortFunc(t, time.Time.Compare)
	}
	var free []time.Time
	if class == store.MailAsk {
		free = []time.Time{windowFree(asks, now, time.Hour, mailAsksPerHour),
			windowFree(asks, now, 24*time.Hour, mailAsksPerDay)}
	} else if class == store.MailNotice {
		free = []time.Time{windowFree(notices, now, time.Hour, mailNoticesPerHour),
			windowFree(notices, now, 24*time.Hour, mailNoticesPerDay)}
	} else {
		free = []time.Time{windowFree(others, now, time.Hour, m.PerHour),
			windowFree(others, now, 24*time.Hour, m.PerDay)}
		if class == store.MailReset {
			free = append(free, windowFree(resets, now, time.Hour, max(m.PerHour/3, 1)),
				windowFree(resets, now, 24*time.Hour, max(m.PerDay/3, 1)))
		}
	}
	return slices.MaxFunc(free, time.Time.Compare)
}

// firstOfKind reports whether row is the first notice of a reserved kind
// that its user's address gets in the day of sent: it goes outside the
// server's budget of notices and the user's share, so that no number of
// other users' notices, nor the user's own, holds the news of a takeover.
// The firsts have a reserve of their own (reserveFree), since a server has
// as many of them as users.
func firstOfKind(st *store.Store, row store.OutboxMail, sent []store.OutboxMail) bool {
	if row.Class != store.MailNotice || row.UserID == 0 || !store.NoticeReserved(row.Kind) {
		return false
	}
	return !slices.ContainsFunc(sent, func(o store.OutboxMail) bool {
		return o.Kind == row.Kind && o.UserID == row.UserID && st.SentTo(o, row.Recipient)
	})
}

// countedMail are the mails of sent, the oldest first, that the budgets
// count: all but the first of each reserved kind to each of its user's
// addresses (firstOfKind).
func countedMail(st *store.Store, sent []store.OutboxMail) []store.OutboxMail {
	out := make([]store.OutboxMail, 0, len(sent))
	sorted := slices.SortedStableFunc(slices.Values(sent), func(a, b store.OutboxMail) int { return a.SentAt.Compare(b.SentAt) })
	for i, row := range sorted {
		if !firstOfKind(st, row, sorted[:i]) {
			out = append(out, row)
		}
	}
	return out
}

// reserveFree is when the reserve of the firsts takes another, the mails of
// a day in sent and those of them the budgets count in counted; the zero
// time where it takes one now.
func reserveFree(sent, counted []store.OutboxMail, now time.Time) time.Time {
	held := map[int64]bool{}
	for _, row := range counted {
		held[row.ID] = true
	}
	var firsts []time.Time
	for _, row := range sent {
		if !held[row.ID] {
			firsts = append(firsts, row.SentAt)
		}
	}
	slices.SortFunc(firsts, time.Time.Compare)
	a := windowFree(firsts, now, time.Hour, mailFirstsPerHour)
	if b := windowFree(firsts, now, 24*time.Hour, mailFirstsPerDay); b.After(a) {
		return b
	}
	return a
}

// shareFree is when row's user may send a security notice again, the
// counted mails of a day in sent; the zero time where it may now. One user's
// notices take at most a third of the server's hourly and daily budget of
// them, over all their recipients, so that no user holds the others'. The
// one that says that more were dropped is outside it.
func shareFree(row store.OutboxMail, sent []store.OutboxMail, now time.Time) time.Time {
	if row.Class != store.MailNotice || row.UserID == 0 || row.Kind == store.NoticeMore {
		return time.Time{}
	}
	var own []time.Time
	for _, o := range sent {
		if o.Class == store.MailNotice && o.UserID == row.UserID && o.Kind != store.NoticeMore {
			own = append(own, o.SentAt)
		}
	}
	slices.SortFunc(own, time.Time.Compare)
	a := windowFree(own, now, time.Hour, mailNoticesPerHour/3)
	if b := windowFree(own, now, 24*time.Hour, mailNoticesPerDay/3); b.After(a) {
		return b
	}
	return a
}

// turnOf is a mail's place among those of its class: the first of each
// takeover kind goes ahead of everything (first), then the other notices
// that tell of a takeover.
func turnOf(m store.OutboxMail, first bool) int {
	switch {
	case first:
		return 0
	case m.Class == store.MailNotice && (store.NoticeReserved(m.Kind) || m.Kind == store.NoticeMore):
		return 1
	}
	return 2
}

// earlierOf is the earlier of two times, the zero time counting as none.
func earlierOf(a, b time.Time) time.Time {
	if a.IsZero() || !b.IsZero() && b.Before(a) {
		return b
	}
	return a
}

// mailOutboxLoop is the worker: it sends what is due until ctx ends, woken
// by a new mail, a change of the settings and the next time something is
// due. A mail found being sent, left by a server that ended, is sent again.
func (s *Server) mailOutboxLoop(ctx context.Context) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return
	}
	w := &mailWorker{s: s, st: st, refused: map[string]bool{}}
	clock := s.mailClock()
	w.readAlert(ctx)
	// What a server that ended left as being sent, and what a store that
	// failed did not write, is queued again, until that succeeds: the worker
	// is the only sender, and it sends nothing now.
	requeue := true
	// once, before the first mail: the addresses no identity vouches for any
	// more, which an older binary may have left
	dropped := s.watchProviderAddresses(ctx)
	if err := st.DropUnvouched(ctx); err != nil && ctx.Err() == nil {
		s.log.Warn("mail: the addresses of unlinked accounts not dropped", "error", err)
	}
	dropped(toldBy{cause: causeServer})
	for ctx.Err() == nil {
		now := clock.Now()
		if requeue {
			if n, err := st.RequeueSending(ctx, now); err != nil {
				s.log.Warn("mail: the mails being sent not queued again", "error", err)
			} else {
				requeue = false
				if n > 0 {
					s.log.Info("mail: sending again what was being sent", "count", n)
				}
			}
		}
		if err := st.PruneMail(ctx, now.Add(-mailKeep)); err != nil && ctx.Err() == nil {
			s.log.Warn("mail: old rows not removed", "error", err)
		}
		if err := st.PruneMailResets(ctx, now); err != nil && ctx.Err() == nil {
			s.log.Warn("mail: old confirmations not removed", "error", err)
		}
		if err := st.PruneMailLinks(ctx, now); err != nil && ctx.Err() == nil {
			s.log.Warn("mail: expired links not removed", "error", err)
		}
		if err := st.PruneEmailOld(ctx, now); err != nil && ctx.Err() == nil {
			s.log.Warn("mail: the addresses replaced not forgotten", "error", err)
		}
		if restored, err := w.stands(ctx); err != nil {
			if ctx.Err() == nil {
				s.log.Warn("mail: the switches not read", "error", err)
			}
		} else if !restored {
			// while a restore holds mail off, the release mails stay due
			s.sendReleases(ctx)
		}
		next, err := w.pass(ctx)
		if err != nil && ctx.Err() == nil {
			s.log.Warn("mail: the outbox failed", "error", err)
			next = clock.Now().Add(mailTrouble)
			requeue = true
		}
		if requeue {
			next = earlierOf(next, clock.Now().Add(mailTrouble))
		}
		now = clock.Now()
		wait := mailIdle
		if !next.IsZero() {
			wait = min(max(next.Sub(now), time.Millisecond), mailIdle)
		}
		t := clock.AfterFunc(wait, s.wakeMail)
		s.outbox.armed.Add(1)
		select {
		case <-ctx.Done():
		case <-s.outbox.wake:
		}
		t.Stop()
	}
}

// readAlert takes the warnings that are out from the log, so that a restart
// writes none a second time.
func (w *mailWorker) readAlert(ctx context.Context) {
	evs, err := w.st.Events(ctx, store.EventQuery{Server: true, Kind: "mail", Limit: 100})
	if err != nil {
		w.s.log.Warn("mail: the log's mail lines not read", "error", err)
		return
	}
	slices.SortFunc(evs, func(a, b store.Event) int { return cmp.Compare(b.ID, a.ID) }) // the newest first
	sending, notices, waiting := false, false, false                                    // each found
	for _, ev := range evs {
		var data struct {
			Summary struct {
				State string `json:"state"`
			} `json:"summary"`
		}
		if json.Unmarshal(ev.Data, &data) != nil {
			continue
		}
		switch state := data.Summary.State; state {
		case mailStateOK, mailStateFailing, mailStateRefusing, mailStatePaused:
			if !sending && state != mailStateOK {
				w.alert = state
			}
			sending = true
		case mailStateNoticesOff, mailStateNoticesOn:
			if !notices {
				w.noticesOff = state == mailStateNoticesOff
			}
			notices = true
		case mailStateWaiting, mailStateWaitOver:
			if !waiting {
				w.waiting = state == mailStateWaiting
			}
			waiting = true
		}
	}
}

// stands writes the warnings of the two switches where the log has not got
// them, that a restore switched mail off and that the security notices are
// off, and reports the former.
func (w *mailWorker) stands(ctx context.Context) (bool, error) {
	w.s.settleMu.Lock()
	defer w.s.settleMu.Unlock()
	restored, err := w.st.MailRestore(ctx)
	if err != nil {
		return false, err
	}
	m, _, err := w.st.Mail(ctx)
	if err != nil {
		return restored.Off, err
	}
	if restored.Off && !restored.Logged && m.Ready() {
		if err := w.st.MailRestoreLogged(ctx); err != nil {
			return true, err
		}
		w.s.logMail(mailStateRestored, "warn")
	}
	if m.NoticesOff != w.noticesOff {
		w.noticesOff = m.NoticesOff
		if m.NoticesOff {
			w.s.logMail(mailStateNoticesOff, "warn")
		} else {
			w.s.logMail(mailStateNoticesOn, "info")
		}
	}
	return restored.Off, nil
}

// waits writes the warning that security notices wait with mail off, and the
// line that settles it, once each.
func (w *mailWorker) waits(waiting bool) {
	if waiting == w.waiting {
		return
	}
	w.waiting = waiting
	if waiting {
		w.s.logMail(mailStateWaiting, "warn")
	} else {
		w.s.logMail(mailStateWaitOver, "info")
	}
}

// pass sends every mail that is due, and returns when the next thing is
// due, the zero time for nothing.
func (w *mailWorker) pass(ctx context.Context) (time.Time, error) {
	for ctx.Err() == nil {
		now := w.s.mailClock().Now()
		if w.s.outbox.resume.Swap(false) {
			w.paused, w.rearmed = false, true
			clear(w.refused)
			if err := w.st.ReleaseMail(ctx, 0, now); err != nil {
				return time.Time{}, err
			}
		}
		restored, err := w.st.MailRestore(ctx)
		if err != nil {
			return time.Time{}, err
		}
		// a restore gave the store another key: the rows are sealed with it
		// and wait for the restart, whose worker sends them
		if w.st.KeyReplaced() {
			return w.held(ctx, now, restored)
		}
		// off by a restore: nothing is sent and nothing ages
		if restored.Off {
			// the restore's own warning stands for what waits now
			w.waits(false)
			w.paused = false
			return time.Time{}, nil
		}
		rows, err := w.st.QueuedMail(ctx)
		if err != nil {
			return time.Time{}, err
		}
		m, secret, on, err := w.s.mailSetup(ctx)
		if err != nil {
			return time.Time{}, err
		}
		if !on {
			// off is neither a limit nor a pause: the 24 hours run
			w.paused = false
			if err := w.st.ReleaseMail(ctx, 0, now); err != nil {
				return time.Time{}, err
			}
			if rows, err = w.st.QueuedMail(ctx); err != nil {
				return time.Time{}, err
			}
		}
		var next time.Time
		live := rows[:0]
		for _, row := range rows {
			old := ageFrom(row, restored).Add(mailMaxAge)
			if expired := !row.Expires.IsZero() && !now.Before(row.Expires); expired || !now.Before(old) || !on && !now.Before(row.GiveUp) {
				w.s.log.Warn("mail given up unsent", "mail", row.Kind, "to", mail.Mask(row.Recipient), "expired", expired)
				if err := w.st.EndMail(ctx, row.ID, store.MailFailed, row.Tries, row.ReplyCode, now); err != nil {
					return time.Time{}, err
				}
				continue
			}
			live = append(live, row)
			next = earlierOf(earlierOf(next, row.Expires), old)
			if !on {
				next = earlierOf(next, row.GiveUp)
			}
		}
		w.waits(!on && slices.ContainsFunc(live, func(m store.OutboxMail) bool { return m.Class == store.MailNotice }))
		if !on || len(live) == 0 {
			return next, nil
		}
		if w.paused {
			if err := w.st.HoldMail(ctx, 0, now); err != nil {
				return time.Time{}, err
			}
			if now.Before(w.probeAt) {
				return earlierOf(next, w.probeAt), nil
			}
			// the oldest mail, whatever its next try
			if live, err = w.st.QueuedMail(ctx); err != nil {
				return time.Time{}, err
			}
		}
		sent, err := w.st.SentMailSince(ctx, now.Add(-24*time.Hour))
		if err != nil {
			return time.Time{}, err
		}
		counted := countedMail(w.st, sent)
		if !w.paused {
			// by class, the news of a takeover first, and among equals the
			// user who has had the fewest
			had := map[int64]int{}
			for _, row := range sent {
				had[row.UserID]++
			}
			first := map[int64]bool{}
			for _, row := range live {
				first[row.ID] = firstOfKind(w.st, row, sent)
			}
			slices.SortStableFunc(live, func(a, b store.OutboxMail) int {
				return cmp.Or(cmp.Compare(sendRank(a.Class), sendRank(b.Class)), cmp.Compare(turnOf(a, first[a.ID]), turnOf(b, first[b.ID])),
					cmp.Compare(had[a.UserID], had[b.UserID]))
			})
		}
		var due *store.OutboxMail
		for i, row := range live {
			if !w.paused && row.NextTry.After(now) {
				next = earlierOf(next, row.NextTry)
				continue
			}
			var free time.Time
			if firstOfKind(w.st, row, sent) {
				free = reserveFree(sent, counted, now)
			} else {
				free = budgetFree(row.Class, counted, m, now)
				if share := shareFree(row, counted, now); share.After(free) {
					free = share
				}
			}
			if !free.IsZero() {
				if err := w.st.HoldMail(ctx, row.ID, now); err != nil {
					return time.Time{}, err
				}
				next = earlierOf(next, free)
				continue
			}
			due = &live[i]
			break
		}
		if due == nil {
			return next, nil
		}
		if err := w.send(ctx, *due, m, secret); err != nil {
			return time.Time{}, err
		}
	}
	return time.Time{}, nil
}

// ageFrom is when row's longest wait began: its making, or the end of the
// time a restore held mail off.
func ageFrom(row store.OutboxMail, restored store.MailRestore) time.Time {
	if restored.Lifted.After(row.Created) {
		return restored.Lifted
	}
	return row.Created
}

// held is pass while a restore's key waits for the restart: nothing is sent
// or given up for what does not open, a warning says so, and a mail past its
// expiry or its longest wait goes, as it would after the restart; a security
// notice stays.
func (w *mailWorker) held(ctx context.Context, now time.Time, restored store.MailRestore) (time.Time, error) {
	rows, err := w.st.QueuedMail(ctx)
	if err != nil {
		return time.Time{}, err
	}
	w.fails(mailStatePaused, "restart", 0)
	var next time.Time
	for _, row := range rows {
		if row.Class == store.MailNotice || restored.Off {
			continue
		}
		old := ageFrom(row, restored).Add(mailMaxAge)
		if !row.Expires.IsZero() && row.Expires.Before(old) {
			old = row.Expires
		}
		if now.Before(old) {
			next = earlierOf(next, old)
			continue
		}
		w.s.log.Warn("mail given up unsent", "mail", row.Kind, "to", mail.Mask(row.Recipient))
		if err := w.st.EndMail(ctx, row.ID, store.MailFailed, row.Tries, row.ReplyCode, now); err != nil {
			return time.Time{}, err
		}
	}
	return next, nil
}

// send makes one try of a queued mail and writes how it went. A send that
// the server's stop cuts short leaves the row as being sent, so that the
// next start sends it again.
func (w *mailWorker) send(ctx context.Context, row store.OutboxMail, m store.Mail, secret store.MailSecret) error {
	s, st := w.s, w.st
	// what was begun is written although the server stops
	keep := context.WithoutCancel(ctx)
	now := s.mailClock().Now()
	// a disabled or removed user is still told what changed on the account
	if row.UserID != 0 && row.Class != store.MailNotice {
		gone, err := st.MailUserGone(ctx, row.UserID)
		if err != nil {
			return err
		}
		if gone {
			return st.EndMail(ctx, row.ID, store.MailCancelled, row.Tries, row.ReplyCode, now)
		}
	}
	if row.Kind == store.KindResetMail {
		moot, err := s.resetMoot(ctx, row)
		if err != nil {
			return err
		}
		if moot {
			return st.EndMail(ctx, row.ID, store.MailCancelled, row.Tries, row.ReplyCode, now)
		}
	}
	if row.Kind == kindFactorAsk {
		moot, err := s.askMoot(ctx, row)
		if err != nil {
			return err
		}
		if moot {
			return st.EndMail(ctx, row.ID, store.MailCancelled, row.Tries, row.ReplyCode, now)
		}
	}
	sealed, err := st.MailBody(ctx, row.ID)
	if err != nil {
		return err
	}
	row.Body = sealed
	var held sealedMail
	body, lost := st.OpenMailBody(row)
	if lost && st.KeyReplaced() {
		return nil // the restore came between: the next start's
	}
	if lost || json.Unmarshal([]byte(body), &held) != nil {
		s.log.Warn("mail given up: its sealed body does not open", "mail", row.Kind, "to", mail.Mask(row.Recipient))
		return st.EndMail(ctx, row.ID, store.MailFailed, row.Tries, row.ReplyCode, now)
	}
	if held.To != row.Recipient || held.UserID != row.UserID {
		s.log.Warn("mail given up: its row is not the one sealed", "mail", row.Kind, "to", mail.Mask(row.Recipient))
		return st.EndMail(ctx, row.ID, store.MailFailed, row.Tries, row.ReplyCode, now)
	}
	giveUp := row.GiveUp
	if !row.HeldSince.IsZero() {
		giveUp = giveUp.Add(max(now.Sub(row.HeldSince), 0))
		if err := st.ReleaseMail(ctx, row.ID, now); err != nil {
			return err
		}
	}
	if ok, err := st.ClaimMail(ctx, row.ID, now); err != nil || !ok {
		return err
	}
	changes := s.outbox.changes.Load()
	if m.User != "" && (secret.Lost || !secret.Set) {
		// no password to send with: a configuration fault without a dial
		return w.pause(keep, row, "password", 0, changes)
	}
	client := s.mailClient(m, secret)
	client.FinalTimeout = 0 // the default: a smarthost may check a mail for minutes
	err = client.Send(ctx, "", mail.Message{FromName: m.FromName, From: m.From, ReplyTo: m.ReplyTo, ToName: held.ToName,
		To: row.Recipient, Subject: held.Subject, Body: held.Body, MessageID: row.MessageID})
	now = s.mailClock().Now()
	var refusal *mail.Refusal
	switch {
	case err == nil:
		if s.opts.mailCrash != nil && s.opts.mailCrash() {
			return nil // a test's: the server ends before the write
		}
		if err := st.MailDelivered(keep, row.ID, now); err != nil {
			return err
		}
		s.log.Debug("mail sent", "mail", row.Kind, "to", mail.Mask(row.Recipient))
		if err := w.resumed(keep, now); err != nil {
			return err
		}
		w.works()
		return nil
	case ctx.Err() != nil:
		return nil
	case !errors.As(err, &refusal):
		s.log.Warn("mail given up: it cannot be written", "mail", row.Kind, "to", mail.Mask(row.Recipient), "error", err)
		return st.EndMail(keep, row.ID, store.MailFailed, row.Tries, 0, now)
	}
	var line string
	if refusal.Code != 0 {
		line = refusal.Line
	}
	s.log.Info("mail refused", "mail", row.Kind, "to", mail.Mask(row.Recipient), "stage", refusal.Stage, "code", refusal.Code, "line", line)
	// a reply to RCPT or DATA says that the settings work
	past := refusal.Stage == mail.StageRCPT || refusal.Stage == mail.StageDATA
	switch kind := refusal.Kind(); {
	case kind == mail.MailFault:
		s.log.Warn("mail refused for good", "mail", row.Kind, "to", mail.Mask(row.Recipient), "stage", refusal.Stage, "code", refusal.Code)
		if err := st.EndMail(keep, row.ID, store.MailFailed, row.Tries+1, refusal.Code, now); err != nil {
			return err
		}
		w.refusedRecipient(row.Recipient, string(refusal.Stage), refusal.Code)
		return w.resumed(keep, now)
	case kind == mail.ConfigFault:
		return w.pause(keep, row, string(refusal.Stage), refusal.Code, changes)
	case w.paused && !past:
		return w.pause(keep, row, string(refusal.Stage), refusal.Code, changes)
	}
	if err := w.resumed(keep, now); err != nil {
		return err
	}
	// a 4xx to one recipient, or to its mail, says nothing of the others
	if !past {
		w.fails(mailStateFailing, string(refusal.Stage), refusal.Code)
	}
	tries := row.Tries + 1
	if !now.Before(giveUp) {
		s.log.Warn("mail given up after its tries", "mail", row.Kind, "to", mail.Mask(row.Recipient), "tries", tries)
		return st.EndMail(keep, row.ID, store.MailFailed, tries, refusal.Code, now)
	}
	next := earlierOf(earlierOf(now.Add(stepOf(mailBackoff, tries-1)), giveUp), row.Expires)
	return st.MailRetry(keep, row.ID, tries, refusal.Code, next, now)
}

// pause puts a claimed mail back, no try counted, and pauses the outbox or
// sets the next probe. A send begun before the settings changed pauses
// nothing: the mail is tried again by the new ones.
func (w *mailWorker) pause(ctx context.Context, row store.OutboxMail, stage string, code int, changes int64) error {
	now := w.s.mailClock().Now()
	if err := w.st.MailRetry(ctx, row.ID, row.Tries, code, now, now); err != nil {
		return err
	}
	if w.s.outbox.changes.Load() != changes {
		return nil
	}
	if err := w.st.HoldMail(ctx, 0, now); err != nil {
		return err
	}
	if w.paused {
		w.probes++
	} else {
		w.paused, w.probes = true, 0
	}
	w.fails(mailStatePaused, stage, code)
	w.probeAt = now.Add(stepOf(mailProbes, w.probes))
	return nil
}

// resumed ends a pause: what waited for it waits no longer.
func (w *mailWorker) resumed(ctx context.Context, now time.Time) error {
	if !w.paused {
		return nil
	}
	w.paused = false
	return w.st.ReleaseMail(ctx, 0, now)
}

// The states of the warning line.
const (
	mailStateFailing  = "failing"  // not sent, tried again
	mailStateRefusing = "refusing" // one recipient after another refused for good
	mailStatePaused   = "paused"   // the outbox paused
)

// The states of mail going out again and of the two switches, whose warnings
// only their own answers settle (sameMailAlert).
const (
	mailStateOK         = "ok"
	mailStateRestored   = "restored"    // a restore switched mail off
	mailStateSwitchedOn = "switched_on" // and it was switched on again
	mailStateDismissed  = "dismissed"   // or the warning dismissed
	mailStateNoticesOff = "notices_off" // the security notices are off
	mailStateNoticesOn  = "notices_on"
	mailStateWaiting    = "notices_waiting"      // notices wait with mail off
	mailStateWaitOver   = "notices_waiting_over" // and they do no more
	// the settings changed, or mail was switched off on the box, without
	// every owner being told by the settings of before
	mailStateUntold = "untold"
)

// MailUntoldEvent is the log's warning that mail was switched off on the box,
// where no owner is told: for the command, which runs no server.
func MailUntoldEvent() store.Event {
	ev := systemEvent("mail", 0, map[string]any{"state": mailStateUntold})
	ev.Level = "warn"
	ev.server = true
	return storedEvent(0, ev)
}

// logMail writes a line of kind mail of state.
func (s *Server) logMail(state, level string) {
	ev := systemEvent("mail", 0, map[string]any{"state": state})
	ev.Level = level
	s.logServer(ev)
}

// sameMailAlert reports whether a later line of kind mail settles an alert of
// that kind: each switch's by its own answers, any other by mail going out.
func sameMailAlert(alert, later *event) bool {
	state := summaryText(later, "state")
	switch summaryText(alert, "state") {
	case mailStateRestored:
		return state == mailStateSwitchedOn || state == mailStateDismissed
	case mailStateNoticesOff:
		return state == mailStateNoticesOn
	case mailStateWaiting:
		return state == mailStateWaitOver
	case mailStateUntold:
		return state == mailStateUntold // a later one says it anew
	}
	return state == mailStateOK
}

// mailStateRank says which warning says more than another.
var mailStateRank = map[string]int{mailStateFailing: 1, mailStateRefusing: 2, mailStatePaused: 3}

// fails writes the warning of state, unless one that says as much is out
// and no change of the settings has come since.
func (w *mailWorker) fails(state, stage string, code int) {
	if !w.rearmed && mailStateRank[w.alert] >= mailStateRank[state] {
		return
	}
	w.alert, w.rearmed = state, false
	ev := systemEvent("mail", 0, map[string]any{"state": state, "stage": stage, "code": code})
	ev.Level = "warn"
	w.s.logServer(ev)
}

// refusedRecipient counts a mail refused for good: after three recipients in
// a row, with no mail taken between, it is the set-up's fault, such as a
// relay denied at RCPT, and a warning says so. Nothing pauses.
func (w *mailWorker) refusedRecipient(to, stage string, code int) {
	w.refused[strings.ToLower(to)] = true
	if len(w.refused) >= mailRefusedRecipients {
		w.fails(mailStateRefusing, stage, code)
	}
}

// works writes that mail goes out again, where a warning is out.
func (w *mailWorker) works() {
	clear(w.refused)
	if w.alert == "" {
		return
	}
	w.alert, w.rearmed = "", false
	w.s.logServer(systemEvent("mail", 0, map[string]any{"state": mailStateOK}))
}
