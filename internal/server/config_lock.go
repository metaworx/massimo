// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The settings lock (AP HouseSettings v1.13, Block 4): while a Cube's
// settings run is running or waiting, nobody writes its settings, its
// week programmes or its key locks past it: not the API, and so not the
// page, an API key or an integration, and not a client of the LAN proxy.
// Setpoints and modes, the other repairs, renames and pairing stay free.
//
// A write of the API asks again once it holds lockConfig, which the run's
// registration holds too, so that none goes between a run's plan and its
// registration. The lock needs nothing stored: it is the run's, which a
// restart takes up again.

import (
	"context"
	"net/http"
)

// lockedBy is the id of the settings run that locks rt's settings, "" for
// none. An error is a store that could not be read, which leaves open
// whether a run is kept there: the caller then refuses as well.
func (s *Server) lockedBy(ctx context.Context, rt *runtime) (string, error) {
	if _, err := s.loadRun(rt); err != nil {
		return "", err
	}
	if run := rt.runs.live(); run != nil {
		return run.id, nil
	}
	// A Cube configured by its address is connected before the pump has
	// found its row and taken its run up: the store is asked by the
	// serial number of the greeting.
	st := rt.store
	if st == nil || st.ReadOnly() || rt.storeID.Load() != 0 {
		return "", nil
	}
	serial := rt.cubeSerial()
	if h := rt.client.Snapshot().Hello(); serial == "" && h != nil {
		serial = h.Serial
	}
	if serial == "" {
		return "", nil
	}
	row, ok, err := st.Cube(ctx, serial)
	if err != nil || !ok {
		return "", err
	}
	kept, ok, err := st.ConfigRunOf(ctx, row.ID)
	if err != nil || !ok || !kept.Live() {
		return "", err
	}
	return kept.UUID, nil
}

// checkUnlocked refuses a write of rt's settings while a run locks them.
// A caller limited to apartments is told no more than that: the run is the
// whole Cube's, so neither it nor what it writes is named.
func (s *Server) checkUnlocked(ctx context.Context, rt *runtime) error {
	id, err := s.lockedBy(ctx, rt)
	switch {
	case err != nil:
		return storeFail(err)
	case id != "":
		if p, _ := ctx.Value(principalKey).(*principal); p.scoped() {
			// The code without its parameter, the run.
			he := codeConfigLocked.refusal(http.StatusConflict)
			he.msg = "the settings cannot be changed at the moment: try again later"
			return he
		}
		return refuse(http.StatusConflict, codeConfigLocked, id)
	}
	return nil
}

// lockSettings takes lockConfig for a write of settings, which a run that
// is going refuses: at once, without waiting for the run's command being
// sent, and again under the lock, where a run registered meanwhile.
func (s *Server) lockSettings(ctx context.Context, rt *runtime) (func(), error) {
	if err := s.checkUnlocked(ctx, rt); err != nil {
		return nil, err
	}
	s.reached("unlocked")
	unlock, err := rt.lockConfig(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.checkUnlocked(ctx, rt); err != nil {
		unlock()
		return nil, err
	}
	return unlock, nil
}
