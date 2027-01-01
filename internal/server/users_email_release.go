// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The mail to the address before with the link that drops it at once (AP
// Mail v1.0, Block 6; docs/api-v1.md, "The e-mail address"). The store says
// what is due (store.ReleaseDue), after every change that leaves an address
// before, by whatever way, and the mail worker sends it.

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/mail"
	"go.metaworx.ch/massimo/internal/store"
)

const (
	// releaseLife is the longest a release link lives: as long as an address
	// before lasts.
	releaseLife = 7 * 24 * time.Hour
	// releasePerDay is the most release mails one address of a user gets.
	releasePerDay = 2
	// releaseRetry is when a release mail that a limit held back is tried
	// again: each window of a limit frees within it of its end.
	releaseRetry       = time.Hour
	kindReleaseMail    = store.LinkRelease
	kindReleaseRemoved = "release_removed"
)

// errReleaseOff and errReleaseHeld say that a release mail cannot go as
// things stand, and may later: mail off or no public address, or a limit.
var (
	errReleaseOff  = errors.New("release mail: mail is off or has no public address")
	errReleaseHeld = errors.New("release mail: held back by a limit")
)

// releaseWait is a release mail that a limit held back: of the change at
// changed, tried again from next on.
type releaseWait struct {
	changed, next time.Time
}

// sendReleases queues the release mails that are due. One that cannot go as
// things stand stays due: with mail off or no public address until they are
// there, with a limit until it has room. It is given up where its user is
// disabled, or the address before is over, and where no mail ever goes to
// that address.
func (s *Server) sendReleases(ctx context.Context) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return
	}
	due, err := st.ReleaseDue(ctx)
	if err != nil {
		if ctx.Err() == nil {
			s.log.Warn("mail: the addresses to release not read", "error", err)
		}
		return
	}
	for id, e := range due {
		now := s.mailClock().Now()
		if w, ok := s.outbox.releases[id]; ok && w.changed.Equal(e.ChangedAt) && now.Before(w.next) {
			continue
		}
		delete(s.outbox.releases, id)
		err := s.sendRelease(ctx, id, e)
		switch {
		case errors.Is(err, errReleaseOff):
			continue // the next pass looks again
		case errors.Is(err, errReleaseHeld):
			if s.outbox.releases == nil {
				s.outbox.releases = map[int64]releaseWait{}
			}
			s.outbox.releases[id] = releaseWait{changed: e.ChangedAt, next: now.Add(releaseRetry)}
			continue
		}
		if err == nil || errors.Is(err, store.ErrEmailChanged) {
			err = st.ReleaseHandled(ctx, id, e.ChangedAt)
		}
		if err != nil && ctx.Err() == nil {
			s.log.Warn("mail: the release mail not queued", "user", id, "error", err)
		}
	}
}

// sendRelease queues the release mail of the user's address before, with its
// link, which lives as long as that address lasts.
func (s *Server) sendRelease(ctx context.Context, userID int64, e store.UserEmail) error {
	now := s.mailClock().Now()
	old := e.OldAt(now)
	u, ok, err := s.opts.Store.UserByID(ctx, userID)
	if err != nil || !ok || old == "" || u.Disabled || u.Expired(now) {
		return err
	}
	// an address before with no end is mailed no link: the one it gets once
	// its days start says until when it lasts
	if e.OldOpen() {
		return nil
	}
	if s.mailPublicURL() == "" {
		return errReleaseOff
	}
	// the end was written by another reading of the clock, which may have
	// stood ahead of this one: the link lives no longer than its kind may
	life := min(e.OldUntil.Sub(now), releaseLife)
	link, hash, err := s.mintMailLink(store.LinkRelease, life)
	if err != nil {
		return err
	}
	zone, _ := s.opts.Store.ServerZone(ctx)
	when := func(t time.Time) string { return t.In(zone).Format("2006-01-02 15:04 MST") }
	text := kindReleaseMail
	if e.Verified() == "" {
		text = kindReleaseRemoved
	}
	subject, body, err := s.mailText(ctx, userID, text, map[string]string{"link": link, "user": u.Name, "when": when(e.ChangedAt), "until": when(e.OldUntil)})
	if err != nil {
		return err
	}
	queued, err := s.queueMail(ctx, outgoingMail{Kind: kindReleaseMail, To: old, UserID: userID, Subject: subject, Body: body, Expires: e.OldUntil, perKind: releasePerDay,
		add: func(ctx context.Context, row store.OutboxMail, body string, since time.Time, admit func([]store.OutboxMail) error) (string, error) {
			return s.opts.Store.QueueRelease(ctx, hash, now.Add(life), row, body, since, admit)
		}})
	switch {
	case err != nil:
		return err
	case queued == mailOff || queued == mailNoAddress:
		return errReleaseOff
	case queued == mailLimited || queued == mailFull:
		return errReleaseHeld
	}
	return nil
}

// releaseLink is what a release link permits, in the transaction that
// consumes it: the address it was mailed to is dropped, where it is still
// the one before. The redeem route has checked the user's own full session.
func releaseLink(s *Server, ctx context.Context, tx *sql.Tx, l store.MailLink) error {
	err := s.opts.Store.ReleaseOldAddress(ctx, tx, l, s.mailClock().Now())
	if errors.Is(err, store.ErrEmailChanged) || errors.Is(err, store.ErrNoUser) || errors.Is(err, store.ErrIntegrationUser) {
		return linkGone()
	}
	return err
}

// releasedByLink logs a release that is written and tells the address in
// effect of it.
func releasedByLink(s *Server, r *http.Request, l store.MailLink, _ store.UserEmail) {
	s.log.Info("old address dropped by its link", "user", l.UserName, "address", mail.Mask(l.Address))
	// to the address in effect alone: the one dropped receives nothing more
	s.tellAccount(l.UserID, noticeAddressReleased, toldBy{cause: causeSession, from: s.clientIP(r), actor: l.UserName}, nil)
}
