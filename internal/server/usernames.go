// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A new user's name where the server makes it (AP Apartments v1.6, Block
// 14): the store holds the rule (store.CheckNewName), the server looks
// the domain up where auth.user_names asks it, and bounds those lookups,
// which would else tell a caller which names the server's DNS knows.

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// mailLookupsAtOnce is the most lookups under way, over all callers:
	// one more is turned away at once, none waits, so that requests are
	// not held up behind a DNS that does not answer.
	mailLookupsAtOnce = 4
	// mailLookupsEach is the most lookups one user has made in
	// mailLookupWindow; one of them at a time, so that no user takes the
	// places of all.
	mailLookupsEach  = 30
	mailLookupWindow = time.Minute
)

// mailGate counts the lookups under way and each user's of late.
type mailGate struct {
	mu      sync.Mutex
	running int
	busy    map[int64]bool // the users with a lookup under way
	each    map[int64][]time.Time
}

// enter takes a place for a lookup of the user by (0: nobody in
// particular, counted with those under way alone). It returns 0 and the
// place's release, else the seconds after which to try again.
func (g *mailGate) enter(by int64, now time.Time) (int, func()) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.running >= mailLookupsAtOnce || g.busy[by] {
		return int(store.MailLookupTimeout / time.Second), nil
	}
	if by != 0 {
		late := g.each[by]
		for len(late) > 0 && now.Sub(late[0]) >= mailLookupWindow {
			late = late[1:]
		}
		if len(late) >= mailLookupsEach {
			g.each[by] = late
			return int((mailLookupWindow-now.Sub(late[0]))/time.Second) + 1, nil
		}
		if g.each == nil {
			g.each = map[int64][]time.Time{}
		}
		g.each[by] = append(late, now)
		if g.busy == nil {
			g.busy = map[int64]bool{}
		}
		g.busy[by] = true
	}
	g.running++
	return 0, func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.running--
		delete(g.busy, by)
	}
}

// lookupNameDomain looks up, where level asks it, whether the domain of
// name takes mail (store.LookupNameDomain), for the user by: 400
// user_name_no_mail_domain where it takes none, logged at Info, and 503
// user_name_lookup_unanswered with Retry-After where DNS does not answer
// or too many ask. It is called with no lock held.
func (s *Server) lookupNameDomain(ctx context.Context, level, name string, by int64) error {
	if level != store.UserNamesEmailMX {
		return nil
	}
	_, domain, _ := strings.Cut(name, "@")
	wait, done := s.mail.enter(by, time.Now())
	if done == nil {
		return withRetryAfter(refuse(http.StatusServiceUnavailable, codeUserNameUnanswered, domain), wait)
	}
	var resolver store.MailResolver = net.DefaultResolver
	if s.opts.MailResolver != nil {
		resolver = s.opts.MailResolver
	}
	err := store.LookupNameDomain(ctx, resolver, level, name, done)
	switch {
	case errors.Is(err, store.ErrNameNoMail):
		s.log.Info("api: a user's name refused: its domain takes no mail", "domain", domain, "by", by)
		return refuse(http.StatusBadRequest, codeUserNameNoMail, domain)
	case errors.Is(err, store.ErrNameUnanswered):
		s.log.Info("api: a user's name not made: its domain could not be looked up", "domain", domain, "error", err)
		return withRetryAfter(refuse(http.StatusServiceUnavailable, codeUserNameUnanswered, domain), int(store.MailLookupTimeout/time.Second))
	}
	if err != nil {
		return userFail(err)
	}
	return nil
}
