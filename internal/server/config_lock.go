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
	"fmt"
	"net/http"

	"go.metaworx.ch/massimo/internal/store"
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
	kept, err := s.storedRun(ctx, rt)
	if err != nil || !kept.Live() {
		return "", err
	}
	return kept.UUID, nil
}

// storedRun is the run the store holds for the Cube rt is connected to,
// found by the serial number of its greeting; the zero run for none.
func (s *Server) storedRun(ctx context.Context, rt *runtime) (store.ConfigRun, error) {
	st := rt.store
	serial := rt.cubeSerial()
	if h := rt.client.Snapshot().Hello(); serial == "" && h != nil {
		serial = h.Serial
	}
	if serial == "" {
		return store.ConfigRun{}, nil
	}
	row, ok, err := st.Cube(ctx, serial)
	if err != nil || !ok {
		return store.ConfigRun{}, err
	}
	kept, _, err := st.ConfigRunOf(ctx, row.ID)
	return kept, err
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
			return lockedRefusal()
		}
		return refuse(http.StatusConflict, codeConfigLocked, id)
	}
	return nil
}

// lockedRefusal is config_locked for a limited caller: the code without
// its parameter, the run.
func lockedRefusal() error {
	he := codeConfigLocked.refusal(http.StatusConflict)
	he.msg = "the settings cannot be changed at the moment: try again later"
	return he
}

// structureRefusal refuses a change of rt's names, rooms or links while a
// restore's names or moves are still to be sent (AP HouseSettings v1.16,
// Block 8): they are one change of the Cube's structure, although no lock
// is held between two steps. A restore the store alone holds yet refuses
// too.
func (s *Server) structureRefusal(ctx context.Context, rt *runtime) error {
	id, err := s.lockedBy(ctx, rt)
	if err != nil {
		return storeFail(err)
	}
	if id == "" {
		return nil
	}
	// A caller limited to apartments is told no more than checkUnlocked
	// tells it: neither the run nor who started it (D64-A).
	if p, _ := ctx.Value(principalKey).(*principal); p.scoped() {
		return s.checkUnlocked(ctx, rt)
	}
	if run := rt.runs.current(); run != nil {
		// The run in memory says: one over, since lockedBy too, locks none.
		if !run.live() || run.restore == nil || !run.structural() {
			return nil
		}
		run.mu.Lock()
		by := run.by
		run.mu.Unlock()
		return structureLocked(run.id, by)
	}
	// The store alone holds the run: it is read once more, as it may have
	// ended meanwhile.
	kept, err := s.storedRun(ctx, rt)
	if err != nil {
		return storeFail(err)
	}
	if !kept.Live() || kept.Kind != runKindRestore || !storedStructural(kept.Steps) {
		return nil
	}
	by := ""
	if u, ok, err := rt.store.LiveUser(ctx, kept.UserID); err == nil && ok {
		by = u.Name
	}
	return structureLocked(kept.UUID, by)
}

// structureLocked is the refusal of a change of names, rooms or links while
// the restore id, started by by ("" for nobody signed in), writes them.
func structureLocked(id, by string) error {
	who := by
	if who == "" {
		who = "nobody signed in"
	}
	he := codeConfigLocked.refusal(http.StatusConflict, id)
	he.msg = fmt.Sprintf("names, rooms and links cannot be changed while the restore %s, started by %s, writes them", id, who)
	he.params["by"] = by
	return he
}

// lockStructureFree is structureRefusal asked before the structure lock is
// taken and again under it, where a restore registered meanwhile; it
// returns what releases the lock.
func (s *Server) lockStructureFree(ctx context.Context, rt *runtime) (func(), error) {
	if err := s.structureRefusal(ctx, rt); err != nil {
		return nil, err
	}
	s.reached("unlocked")
	unlock, err := rt.lockStructure(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.structureRefusal(ctx, rt); err != nil {
		unlock()
		return nil, err
	}
	return unlock, nil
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
