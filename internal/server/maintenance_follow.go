// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What the maintenance mode closes in the running server (AP
// IncidentTools v1.0, Block 2; docs/server.md, "Maintenance mode"). The
// command line writes the mode beside the server, so the server reads it
// on a short tick and acts: it closes the proxy listeners, with their
// clients and their discovery replies, unless the mode keeps them
// (-proxies keep), and has every event stream ask at once whether it may
// go on (streamShut). It closes every factory reset window too
// (reset_window.go), the proxies kept or not. Its own connection to each Cube, the discovery
// socket, the polls and every scheduler are left as they are (D8-A).

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// maintenanceTick is how often the server reads the mode
// (Options.maintenanceEvery for the tests).
const maintenanceTick = 2 * time.Second

// maintenanceSeen is what the server last read of the mode: a change of
// it has the event streams ask again, a new maintenance key too, whose
// sessions before have ended.
type maintenanceSeen struct {
	on, keep bool
	key      string
	// unread says that the last read failed, which is logged once.
	unread bool
}

// proxiesToShut reports whether the mode as the store has it now closes
// the proxies; read is false where the store could not be read, and then
// nothing is known.
func (s *Server) proxiesToShut(ctx context.Context) (shut, read bool) {
	if s.opts.Store == nil {
		return false, true
	}
	m, err := s.opts.Store.Maintenance(ctx)
	if err != nil && !errors.Is(err, store.ErrMaintenanceValue) {
		return false, false
	}
	return m.On && !m.KeepProxies, true
}

// startMaintenance applies the mode before the first listener starts. A
// store that cannot be read closes them, until a tick reads it.
func (s *Server) startMaintenance(ctx context.Context) maintenanceSeen {
	var seen maintenanceSeen
	if s.opts.Store == nil {
		return seen
	}
	m, err := s.opts.Store.Maintenance(ctx)
	if err != nil && !errors.Is(err, store.ErrMaintenanceValue) {
		seen.unread = true
		logFailed(ctx, s.log, slog.LevelWarn, "maintenance mode not read; the proxies stay shut until it can be", err)
		s.proxyMu.Lock()
		s.shutUnread = true
		s.proxyMu.Unlock()
		s.shutProxies()
		return seen
	}
	if m.On && !m.KeepProxies {
		s.shutProxies()
	}
	seen.on, seen.keep, seen.key = m.On, m.KeepProxies, m.KeyHash
	return seen
}

// followMaintenance reads the mode and acts on it. A store that cannot be
// read, as a busy one, changes nothing: the next tick reads again.
func (s *Server) followMaintenance(ctx context.Context, seen *maintenanceSeen) {
	m, err := s.opts.Store.Maintenance(ctx)
	if err != nil && !errors.Is(err, store.ErrMaintenanceValue) {
		if !seen.unread {
			logFailed(ctx, s.log, slog.LevelWarn, "maintenance mode not read; the proxies stay as they are", err)
		}
		seen.unread = true
		return
	}
	s.proxyMu.Lock()
	s.shutUnread = false
	s.proxyMu.Unlock()
	// At every tick, not at a change alone: a listener startProxyOn held
	// closed for a mode that went off within one tick opens too.
	if m.On && !m.KeepProxies {
		s.shutProxies()
	} else {
		s.openProxies()
	}
	// The proxies kept open pass no a: in the mode.
	if m.On {
		s.closeResetWindows(0, 0)
	}
	now := maintenanceSeen{on: m.On, keep: m.KeepProxies, key: m.KeyHash}
	changed := now.on != seen.on || now.keep != seen.keep || now.key != seen.key
	*seen = now
	if changed {
		s.streamNudge.nudge()
	}
}

// maintenanceLoop follows the mode until ctx ends. On the same tick, and
// at the start, it queues the notices of an invalidation that a command ran
// beside the server, or before it started (tellInvalidated).
func (s *Server) maintenanceLoop(ctx context.Context, seen maintenanceSeen) {
	t := time.NewTicker(cmp.Or(s.opts.maintenanceEvery, maintenanceTick))
	defer t.Stop()
	s.tellInvalidated(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.followMaintenance(ctx, &seen)
			s.tellInvalidated(ctx)
		}
	}
}
