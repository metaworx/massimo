// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A settings run kept in the store (AP HouseSettings v1.5, Block 3), so
// that it goes on after a restart: the run with its values before the
// first radiogram, a room's rows as being sent before its command is
// queued, then what came of them; alive and idle every ten minutes. A
// Cube without a row in a writable store keeps its run in memory alone.

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// keptRun is what the run holds of its row in the store.
type keptRun struct {
	id int64 // 0 where the run is held in memory alone
	// The last write, under run.saveMu: what it wrote and when.
	values     map[int]store.ConfigRunValue
	steps      map[int]store.ConfigRunStep // of a restore
	state, why string
	at         time.Time
	// alive is the time the run was last alive, as loaded; judged that
	// the run may write it anew, which a loaded run may only once it has
	// judged how long the server was away.
	alive  time.Time
	judged bool
	// failing is set while the store refuses the run, so that it is
	// said once.
	failing bool
}

// keeps reports whether rt keeps its runs in the store.
func (s *Server) keeps(rt *runtime) bool {
	return rt.store != nil && !rt.store.ReadOnly() && rt.storeID.Load() != 0
}

// encodeRunValue is a field's value as the store keeps it.
func encodeRunValue(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage("null") // no value of a field fails to encode
	}
	return b
}

// decodeRunValue reads a field's value back, with the type a C line or an
// L entry gives it (configValue), so that sameValue finds it equal.
func decodeRunValue(field string, raw json.RawMessage) (any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var p any
	switch field {
	case cfgComfort, cfgEco, cfgMax, cfgMin, cfgOffset, cfgWindowTemp:
		p = new(float64)
	case cfgWindowMins, cfgBoostMins, cfgBoostValve, cfgDecalcHour, cfgMaxValve, cfgValveOffset:
		p = new(int)
	case cfgDecalcDay:
		p = new(cube.Weekday)
	case fieldDisplay, fieldLocked:
		p = new(bool)
	default:
		if _, ok := fieldDay(field); !ok {
			return nil, fmt.Errorf("field %q", field)
		}
		p = new(cube.DayProgram)
	}
	if err := json.Unmarshal(raw, p); err != nil {
		return nil, fmt.Errorf("value of %s: %w", field, err)
	}
	return reflect.ValueOf(p).Elem().Interface(), nil
}

// keptValues are the values of all the run's units as the store keeps
// them.
func (run *configRun) keptValues() []store.ConfigRunValue {
	var out []store.ConfigRunValue
	for _, u := range run.units {
		out = append(out, u.kept()...)
	}
	return out
}

// storeRun keeps a new run, before anything of it is sent, and has the
// file hold it.
func (s *Server) storeRun(ctx context.Context, rt *runtime, run *configRun) error {
	values, steps := run.keptValues(), run.keptSteps()
	row := store.ConfigRun{UUID: run.id, CubeID: rt.storeID.Load(), Kind: run.kind,
		State: run.state, Command: run.command, UserID: run.userID, TokenID: run.tokenID,
		RealUserID: run.realUserID(), IdentityID: run.identityID, Level: run.level, Instance: run.instance, Started: run.started, Alive: run.lastSend, Values: values, Steps: steps}
	if run.restore != nil {
		var err error
		if row.Restore, err = run.restore.keptData(); err != nil {
			return err
		}
	}
	id, err := rt.store.ReplaceConfigRun(ctx, row)
	if err != nil {
		return err
	}
	run.kept = keptRun{id: id, values: map[int]store.ConfigRunValue{}, steps: map[int]store.ConfigRunStep{}, state: run.state, at: time.Now(), alive: run.lastSend, judged: true}
	for _, v := range values {
		run.kept.values[v.Pos] = v
	}
	for _, v := range steps {
		run.kept.steps[v.Pos] = v
	}
	return nil
}

// saveRun writes what changed of the run since the last write: its state,
// the values, and every while (runTimes.alive) alive and idle. With now,
// it writes alive and idle whatever changed. A run held in memory writes
// nothing.
func (s *Server) saveRun(rt *runtime, run *configRun, now bool) error {
	run.saveMu.Lock()
	defer run.saveMu.Unlock()
	k := &run.kept
	if k.id == 0 {
		return nil
	}
	at := time.Now()
	// An aborted restore that still has a move to finish is live, aborting.
	owes := run.restore != nil && run.owes()
	run.mu.Lock()
	u := store.ConfigRunUpdate{UUID: run.id, State: run.state, Why: run.why, Idle: run.idleLocked(at)}
	if run.aborted {
		u.Aborting = run.restore != nil
		if !owes || run.state != runRunning && run.state != runWaiting {
			u.State, u.Why = runAborted, ""
		}
	}
	run.mu.Unlock()
	values := run.keptValues()
	for _, v := range values {
		if !reflect.DeepEqual(k.values[v.Pos], v) {
			u.Values = append(u.Values, v)
		}
	}
	for _, v := range run.keptSteps() {
		if !reflect.DeepEqual(k.steps[v.Pos], v) {
			u.Steps = append(u.Steps, v)
		}
	}
	over := u.State != runRunning && u.State != runWaiting
	due := now || at.Sub(k.at) >= s.opts.run.withDefaults().alive
	if !due && len(u.Values) == 0 && len(u.Steps) == 0 && u.State == k.state && u.Why == k.why {
		return nil
	}
	// An abort is on the disk before it is answered.
	u.Durable = u.State == runAborted || u.Aborting
	if over {
		u.Ended = at
	}
	if k.judged {
		u.Alive = at
	}
	if err := rt.store.UpdateConfigRun(context.Background(), k.id, u); err != nil {
		if !k.failing {
			s.log.Warn("settings run: not stored", "cube", rt.cubeSerial(), "error", err)
		}
		k.failing = true
		return err
	}
	if k.failing {
		s.log.Warn("settings run: stored again", "cube", rt.cubeSerial())
		k.failing = false
	}
	for _, v := range u.Values {
		k.values[v.Pos] = v
	}
	for _, v := range u.Steps {
		k.steps[v.Pos] = v
	}
	k.state, k.why, k.at = u.State, u.Why, at
	return nil
}

// unstored reports whether the run is over and the store does not say so
// yet.
func (run *configRun) unstored() bool {
	if run.live() {
		return false
	}
	run.saveMu.Lock()
	defer run.saveMu.Unlock()
	k := run.kept
	return k.id != 0 && (k.state == runRunning || k.state == runWaiting)
}

// loadRun takes up the Cube's run the store holds. A live one, as a server
// that starts again finds it, waits, why restart, and goes on once the
// Cube has been read again (resumeRun); one that is over is held again, for
// Retry and Undo. It does nothing where the runtime has a run already.
//
// It looks until it has read the store once, so that a greeting during a
// request does not take the request's new row up: startConfigRun calls it
// before it stores one, and stores one only where it reports true. An
// error is a store that could not be read.
func (s *Server) loadRun(rt *runtime) (bool, error) {
	rt.runs.loadMu.Lock()
	defer rt.runs.loadMu.Unlock()
	if !s.keeps(rt) {
		return false, nil
	}
	if rt.runs.loaded {
		return true, nil
	}
	ctx := context.Background()
	r, ok, err := rt.store.ConfigRunOf(ctx, rt.storeID.Load())
	if err != nil {
		if !rt.runs.unreadSaid {
			s.log.Error("settings run: not read", "cube", rt.cubeSerial(), "error", err)
		}
		rt.runs.unreadSaid = true
		return false, err
	}
	rt.runs.loaded = true
	if !ok || rt.runs.current() != nil {
		return true, nil
	}
	now := time.Now()
	run := &configRun{id: r.UUID, kind: r.Kind, userID: r.UserID, tokenID: r.TokenID, identityID: r.IdentityID, level: r.Level, instance: r.Instance, started: r.Started, command: r.Command,
		state: runWaiting, why: whyRestart, lastSend: now.Add(-r.Idle), resumed: true,
		heard: now.Add(-r.Idle), finished: r.Ended,
		kept: keptRun{id: r.ID, values: map[int]store.ConfigRunValue{}, steps: map[int]store.ConfigRunStep{}, state: r.State, why: r.Why, at: now, alive: r.Alive}}
	// The run's radio lines stay its starter's.
	run.asked = &askedBy{by: setByUser, userID: r.UserID, realUserID: r.RealUserID, commandID: r.CommandID}
	if u, ok, err := rt.store.LiveUser(ctx, r.UserID); err == nil && ok {
		run.by = u.Name
	}
	err = nil
	run.aborted = r.Restore != nil && r.Restore.Aborting && r.Live()
	if r.Kind == runKindRestore {
		err = s.loadRestore(rt, run, r)
	} else {
		err = s.loadUnits(rt, run, r.Values)
	}
	if err != nil {
		if !r.Live() {
			s.log.Error("settings run: over, and not read", "cube", rt.cubeSerial(), "error", err)
			return true, nil
		}
		s.log.Error("settings run: not read, so it ends", "cube", rt.cubeSerial(), "error", err)
		if err := rt.store.UpdateConfigRun(ctx, r.ID, store.ConfigRunUpdate{UUID: r.UUID, State: runInterrupted, Why: whyStopped, Ended: now, Idle: r.Idle}); err != nil {
			s.log.Warn("settings run: not stored", "cube", rt.cubeSerial(), "error", err)
		}
		return true, nil
	}
	if !r.Live() {
		run.state, run.why, run.resumed = r.State, r.Why, false
		s.holdOver(rt, run)
		return true, nil
	}
	rt.runs.adopt(run, func(abort, rtCtx context.Context, gen int) { s.runConfig(abort, rtCtx, rt, run, gen) })
	return true, nil
}

// holdOver holds a run that is over, read from the store. A server killed
// right after an abort may have left rows as being sent or waiting; one
// killed before the run's command was finished left that to the next
// start, which had dropped it as unfinished.
func (s *Server) holdOver(rt *runtime, run *configRun) {
	for _, u := range run.units {
		u.settle()
	}
	run.cancel = func() {}
	rt.runs.mu.Lock()
	if rt.runs.run == nil {
		rt.runs.run = run
	}
	rt.runs.mu.Unlock()
	if c, ok, err := rt.store.CommandByUUID(context.Background(), run.command); err == nil && ok && c.State == store.StateDropped {
		s.finishRun(run, run.state, run.why)
	}
}

// loadUnits makes the run's units of the stored values, a room's in
// the order they are sent.
func (s *Server) loadUnits(rt *runtime, run *configRun, values []store.ConfigRunValue) error {
	rooms := map[uint8]*roomUnit{}
	devices := map[uint8]map[cube.RFAddress]*runDevice{}
	for _, v := range values {
		rf, err := cube.ParseRFAddress(v.Device)
		if err != nil {
			return err
		}
		f := &runField{pos: v.Pos, name: v.Field, state: v.State, why: v.Why, attempts: v.Attempts, partial: v.Partial, resent: v.Resent,
			restarted: v.Restarted, cutAt: v.CutAt, force: v.Force}
		if f.old, err = decodeRunValue(v.Field, v.Old); err != nil {
			return err
		}
		if f.new, err = decodeRunValue(v.Field, v.New); err != nil {
			return err
		}
		if f.was, err = decodeRunValue(v.Field, v.Was); err != nil {
			return err
		}
		f.sentAt, f.stale = v.SentAt, v.Stale
		run.kept.values[v.Pos] = v
		run.locks = run.locks || v.Field == fieldLocked
		u := rooms[v.Room]
		if u == nil {
			u = &roomUnit{s: s, rt: rt, run: run, room: v.Room, silent: map[cube.RFAddress]bool{}}
			rooms[v.Room], devices[v.Room] = u, map[cube.RFAddress]*runDevice{}
			run.units = append(run.units, u)
		}
		d := devices[v.Room][rf]
		if d == nil {
			d = &runDevice{rf: rf}
			devices[v.Room][rf] = d
			u.devices = append(u.devices, d)
		}
		d.fields = append(d.fields, f)
	}
	return nil
}

func (u *roomUnit) kept() []store.ConfigRunValue {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	var out []store.ConfigRunValue
	for _, d := range u.devices {
		for _, f := range d.fields {
			out = append(out, store.ConfigRunValue{Pos: f.pos, Room: u.room, Device: d.rf.String(), Field: f.name,
				Old: encodeRunValue(f.old), New: encodeRunValue(f.new), Was: encodeRunValue(f.was), State: f.state, Why: f.why,
				Attempts: f.attempts, Partial: f.partial, Resent: f.resent, Restarted: f.restarted, CutAt: f.cutAt, SentAt: f.sentAt, Stale: f.stale, Force: f.force})
		}
	}
	slices.SortFunc(out, func(a, b store.ConfigRunValue) int { return a.Pos - b.Pos })
	return out
}

// statuses are the units' states by their place, what a loaded run has
// said of them already.
func (run *configRun) statuses() map[int]unitStatus {
	out := map[int]unitStatus{}
	for i, u := range run.units {
		out[i] = u.status()
	}
	return out
}
