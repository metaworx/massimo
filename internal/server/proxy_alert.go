// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The shared-LAN alert (AP Apartments v1.4, Block 8, part 8b): the log's
// proxy_apartments line at warn, while a Cube proxy listens and an
// apartment has a user. The proxy has no sign-in, so a client on the LAN
// reads and sets every room through it, apartments' rooms included.
//
// The condition holds where some listener run is in s.proxies, bound or
// retrying, those fixed by -proxy too, and the store counts at least one
// apartment with a user (store.ApartmentsWithUsers, whose time rule is
// D52). proxyAlert evaluates it, at the start, at each change that can
// turn it (a stay, a user or an apartment removed, a listener started or
// stopped, a restore) and once a minute (proxyAlertLoop), since a stay's
// end passes with no write:
//
//   - it holds while the maintenance mode holds every listener closed:
//     nothing, so that the line comes once somebody reaches one;
//   - it holds and was not told: the line, with the occasion, the
//     listeners' count and the apartments' count and no names (the line is
//     no audit line, and a reader of a scope sees the server's lines);
//   - it does not hold: the server settles the open lines with a settled
//     line (user 0), as settleFactorResets does for a factor's reset, and
//     clears the record; whatever the record says, since a restore brings
//     back a line without one, and a crash can part the two;
//   - otherwise nothing.
//
// "Told" is the box's own record store.ProxyApartmentsToldKey, which no
// restore replaces, as server.time_zone_told is: "open" from the raise, and
// "settled" once a holder of settings settled the line by hand (logAlerts,
// settleLogAlert), so that the alert stays quiet, across a restart too, until
// the condition ends and forms again; the end clears it.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// kindProxyApartments is the alert's kind of the log.
const kindProxyApartments = "proxy_apartments"

// proxyApartmentsMessage is serve's log line of the alert.
const proxyApartmentsMessage = "the Cube proxy has no sign-in and an apartment has a user: anyone on the LAN can read and set every room through the proxy; " +
	"turn it off on the Cubes card, for all Cubes or per Cube"

// The occasions of the line: what made the condition hold.
const (
	proxyAlertStart   = "start"   // found at the server's start
	proxyAlertStay    = "stay"    // a stay, a user or an apartment made the first user
	proxyAlertSwitch  = "switch"  // a listener started
	proxyAlertRestore = "restore" // a restore left it holding
	proxyAlertClock   = "clock"   // found by the regular check
)

// proxyAlertEvery is how often the condition is read again where nothing
// else triggers it (Options.proxyAlertEvery changes it in the tests).
const proxyAlertEvery = time.Minute

// proxyListenerCount counts the listener runs of the served Cubes, bound
// or retrying.
func (s *Server) proxyListenerCount() int {
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	return len(s.proxies)
}

// proxiesAllShut reports whether the maintenance mode holds every listener
// run closed.
func (s *Server) proxiesAllShut() bool {
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	return !slices.ContainsFunc(s.proxies, func(pr *proxyRun) bool { return !pr.shut })
}

// proxyAlertLoop reads the condition again every proxyAlertEvery until ctx
// ends, and the time zone's warning beside it (zoneAlert).
func (s *Server) proxyAlertLoop(ctx context.Context) {
	t := time.NewTicker(cmp.Or(s.opts.proxyAlertEvery, proxyAlertEvery))
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.proxyAlert(ctx, proxyAlertClock)
			s.zoneAlert(ctx)
		}
	}
}

// proxyTold reads the box's record of the alert: "", toldOpen or
// toldSettled.
func (s *Server) proxyTold(ctx context.Context) (string, error) {
	st := s.opts.Store
	raw, ok, err := st.Setting(ctx, store.ProxyApartmentsToldKey)
	if err != nil || !ok {
		return "", err
	}
	var v string
	if json.Unmarshal(raw, &v) != nil {
		return toldOpen, nil // anything else but a settled record is an open one
	}
	return v, nil
}

// proxyAlert brings the alert in line with the condition, as the file's
// comment says; occasion is what to say if it raises the line. A store
// that cannot be read or written leaves the alert as it is.
//
// The record says what was told: "open" is a line told and not settled by a
// person, so that a line a restore took away, or one lost with a crash
// between the record and the log's writer, is raised again at the next read
// while the condition holds; "settled" is a person's settle, which keeps it
// quiet. The record is written before the line, so that one that cannot be
// written raises nothing, and so no line at each read.
func (s *Server) proxyAlert(ctx context.Context, occasion string) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return
	}
	ctx = context.WithoutCancel(ctx)
	s.settleMu.Lock()
	defer s.settleMu.Unlock()
	told, err := s.proxyTold(ctx)
	if err != nil {
		s.log.Warn("log: the shared-LAN alert's record not read", "error", err)
		return
	}
	listeners, apartments := s.proxyListenerCount(), 0
	if listeners > 0 {
		if apartments, err = st.ApartmentsWithUsers(ctx, st.Now()); err != nil {
			s.log.Warn("log: the apartments with a user not counted", "error", err)
			return
		}
	}
	switch {
	case listeners > 0 && apartments > 0:
		// Nobody reaches a Cube through a listener the maintenance mode
		// holds closed, so the line waits; what was told stays as it is.
		if told == toldSettled || s.proxiesAllShut() {
			return
		}
		if told == toldOpen {
			lost, err := s.alertLost(ctx, kindProxyApartments, told)
			if err != nil {
				s.log.Warn("log: the shared-LAN alert's lines not read", "error", err)
				return
			}
			if !lost {
				return
			}
		} else if err := st.SetSetting(ctx, store.ProxyApartmentsToldKey, toldOpen); err != nil {
			s.log.Warn("log: the shared-LAN alert's record not written", "error", err)
			return
		}
		ev := systemEvent("proxy_apartments", 0, map[string]any{"occasion": occasion, "listeners": listeners, "apartments": apartments})
		ev.Level = "warn"
		s.logServer(ev)
	default:
		open, err := s.openAlertLines(ctx, kindProxyApartments)
		if err == nil {
			for _, a := range open {
				s.logServer(systemEvent("settled", 0, map[string]any{"line": a.ID, "kind": a.Kind}))
			}
			if told != "" {
				err = st.DeleteSetting(ctx, store.ProxyApartmentsToldKey)
			}
		}
		if err != nil && !errors.Is(err, errAlertsPending) {
			// the record stays, and the next read settles and clears again
			s.log.Warn("log: the shared-LAN alert not settled", "error", err)
		}
	}
}
