// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A Cube's restore as a run (AP HouseSettings v1.16, Block 8): the run of
// config_run.go with a step per unit (restore_step.go). The waiting, the
// ceiling, the abort, the store, the resume and the run's events are the
// run's. What a restore does differently is here: it never ends for the
// budget or for its starter (D13-A), only where the Cube is not reachable
// for two hours, the server was away a day or the Cube is removed; a
// failed names step ends it (D12-C); an abort finishes a move it parted;
// and it reports its steps as restore_step and restore_done.

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// runKindRestore is the kind of a run that restores a backup.
const runKindRestore = "restore"

// The states of a restore, as GET …/restore and restore_done show them.
const (
	restoreRunning = "running"
	restoreDone    = "done"
	restoreFailed  = "failed"
)

// restoreData is what a run restores; it does not change.
type restoreData struct {
	file    *backup.File
	raw     []byte // the file as JSON
	options restoreFlags
	// hash is the file's configuration's, plan the plan's.
	hash, plan    string
	radioCommands int
	beforeBackup  int64 // 0 for none
}

// restoreFlags are the options of a restore's plan.
type restoreFlags struct {
	Portal       bool `json:"portal,omitempty"`
	State        bool `json:"state,omitempty"`
	SkipNames    bool `json:"skip_names,omitempty"`
	SkipSettings bool `json:"skip_settings,omitempty"`
	SkipPrograms bool `json:"skip_programs,omitempty"`
	SkipClock    bool `json:"skip_clock,omitempty"`
}

func restoreFlagsOf(o backup.PlanOptions) restoreFlags {
	return restoreFlags{Portal: o.Portal, State: o.State, SkipNames: o.SkipNames, SkipSettings: o.SkipSettings, SkipPrograms: o.SkipPrograms, SkipClock: o.SkipClock}
}

// planOptions are the planner's, with the Cube's hidden devices as they
// are now.
func (f restoreFlags) planOptions(rt *runtime) backup.PlanOptions {
	return backup.PlanOptions{Portal: f.Portal, State: f.State, SkipNames: f.SkipNames, SkipSettings: f.SkipSettings, SkipPrograms: f.SkipPrograms,
		SkipClock: f.SkipClock, Hidden: rt.config().Hidden, ShowHidden: rt.showHidden, ByStep: true}
}

// newStepUnit is the run's step of the plan's st, the pos-th.
func (s *Server) newStepUnit(rt *runtime, run *configRun, pos int, st backup.Step) *stepUnit {
	u := &stepUnit{s: s, rt: rt, run: run, pos: pos, kind: st.Kind, device: st.Device, room: st.Room, text: st.What, state: unitWaiting,
		d: stepData{Key: st.Command.Key, From: st.From, State: st.State, Members: st.Members}}
	for _, c := range st.Commands() {
		u.d.Radio = u.d.Radio || radioLines(c) > 0
	}
	if st.Kind == backup.StepState {
		// What each shows now, against which a later change is seen.
		u.d.Since = s.roomNow()
		u.d.Seen = map[string]*view.State{}
		snap := rt.client.Snapshot()
		for _, rf := range st.Members {
			if now, ok := snap.State(rf); ok && now.Valid {
				u.d.Seen[rf.String()] = view.StateOf(now)
			}
		}
	}
	return u
}

// noteMoves gives each state step of a room that a move of the run takes a
// device from, or puts one into, what the devices of the move's two rooms
// show at the plan.
func noteMoves(rt *runtime, units []runUnit) {
	snap := rt.client.Snapshot()
	for _, x := range units {
		u := x.(*stepUnit)
		if u.kind != backup.StepState || u.room == 0 {
			continue
		}
		for _, y := range units {
			m := y.(*stepUnit)
			if m.kind != backup.StepMove || m.room != u.room && m.d.From != u.room {
				continue
			}
			for _, rf := range snap.Devices() {
				c := snap.Config(rf)
				if c == nil || rf != m.device && c.RoomID != m.room && c.RoomID != m.d.From {
					continue
				}
				if now, ok := snap.State(rf); ok && now.Valid {
					u.d.Also = append(u.d.Also, view.StateOf(now))
				}
			}
		}
	}
}

// keptStep is the step as the store keeps it.
func (u *stepUnit) keptStep() store.ConfigRunStep {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	data, err := json.Marshal(u.d)
	if err != nil {
		data = []byte("{}") // nothing of a step fails to encode
	}
	return store.ConfigRunStep{Pos: u.pos, Kind: u.kind, Device: u.deviceName(), Room: u.room, Text: u.text,
		State: u.state, Why: u.why, Attempts: u.attempts, Data: data}
}

// keptSteps are a restore's steps as the store keeps them; none for a run
// of settings.
func (run *configRun) keptSteps() []store.ConfigRunStep {
	var out []store.ConfigRunStep
	for _, u := range run.units {
		if st, ok := u.(*stepUnit); ok {
			out = append(out, st.keptStep())
		}
	}
	return out
}

// keptData is what the run restores as the store keeps it.
func (d *restoreData) keptData() (*store.ConfigRunRestore, error) {
	options, err := json.Marshal(d.options)
	if err != nil {
		return nil, err
	}
	return &store.ConfigRunRestore{Backup: d.raw, Options: options, Hash: d.hash, Plan: d.plan, RadioCommands: d.radioCommands,
		BeforeBackupID: d.beforeBackup}, nil
}

// loadRestore makes the run's restore and steps of what is stored.
func (s *Server) loadRestore(rt *runtime, run *configRun, r store.ConfigRun) error {
	x := r.Restore
	if x == nil {
		return fmt.Errorf("a restore without its backup")
	}
	file, err := backup.Unmarshal(x.Backup, false)
	if err != nil {
		return fmt.Errorf("its backup: %w", err)
	}
	data := &restoreData{file: file, raw: x.Backup, hash: x.Hash, plan: x.Plan, radioCommands: x.RadioCommands, beforeBackup: x.BeforeBackupID}
	if err := json.Unmarshal(x.Options, &data.options); err != nil {
		return fmt.Errorf("its options: %w", err)
	}
	run.restore = data
	for _, v := range r.Steps {
		u := &stepUnit{s: s, rt: rt, run: run, pos: v.Pos, kind: v.Kind, room: v.Room, text: v.Text, state: v.State, why: v.Why, attempts: v.Attempts}
		if v.Device != "" {
			if u.device, err = cube.ParseRFAddress(v.Device); err != nil {
				return err
			}
		}
		if err := json.Unmarshal(v.Data, &u.d); err != nil {
			return fmt.Errorf("step %d: %w", v.Pos, err)
		}
		u.reported = u.d.Result != nil
		run.units = append(run.units, u)
		run.kept.steps[v.Pos] = v
	}
	return nil
}

// hear counts a restore's Cube as reachable, from which its two hours
// without run: connected, and, after a command it did not answer, greeted
// again since.
func (run *configRun) hear(rt *runtime) {
	if run.restore == nil || !rt.client.Connected() || rt.otherCube(run) {
		return
	}
	greeted := rt.client.Snapshot().HelloAt()
	run.mu.Lock()
	defer run.mu.Unlock()
	if run.muteAt.IsZero() || greeted.After(run.muteAt) {
		run.heard, run.left = time.Now(), 0
	}
}

// disown forgets who started a restore that a restore of the store's users
// or integrations leaves going: their ids may be somebody else's now.
func (run *configRun) disown() {
	run.forgetRows()
	run.mu.Lock()
	defer run.mu.Unlock()
	run.userID, run.tokenID, run.identityID, run.level, run.instance, run.by, run.command = 0, 0, 0, "", "", "", ""
}

// user is the id of the run's starter, 0 for none.
func (run *configRun) user() int64 {
	run.mu.Lock()
	defer run.mu.Unlock()
	return run.userID
}

// commandUUID is the command of the request that started the run.
func (run *configRun) commandUUID() string {
	run.mu.Lock()
	defer run.mu.Unlock()
	return run.command
}

// restoring is the Cube's restore that is running or waiting; nil for
// none.
func (rt *runtime) restoring() *configRun {
	if run := rt.runs.live(); run != nil && run.restore != nil {
		return run
	}
	return nil
}

// structural reports whether a names or a move step of the run is still to
// be sent or being sent, during which the Cube's structure is locked.
func (run *configRun) structural() bool {
	for _, u := range run.units {
		st, ok := u.(*stepUnit)
		if !ok || !st.structural() {
			continue
		}
		run.mu.Lock()
		open := st.pendingLocked() || st.state == unitSending
		run.mu.Unlock()
		if open {
			return true
		}
	}
	return false
}

// storedStructural is structural for the steps of a run the store alone
// holds; a step that cannot be read counts as open.
func storedStructural(steps []store.ConfigRunStep) bool {
	for _, v := range steps {
		u := &stepUnit{kind: v.Kind, state: v.State}
		if !u.structural() {
			continue
		}
		if json.Unmarshal(v.Data, &u.d) != nil || u.pendingLocked() || u.state == unitSending {
			return true
		}
	}
	return false
}

// reportSteps emits restore_step for each step that has a result and has
// not been reported.
func (s *Server) reportSteps(rt *runtime, run *configRun) {
	for _, x := range run.units {
		u := x.(*stepUnit)
		run.mu.Lock()
		res := u.d.Result
		if u.reported || res == nil {
			run.mu.Unlock()
			continue
		}
		u.reported = true
		run.mu.Unlock()
		ev := event{Kind: "restore_step", Error: res.Error, Code: res.Code, Params: res.Params, Time: res.Time, Device: u.deviceName(),
			Restore: &restoreProgress{ID: run.id, Step: u.pos + 1, Steps: len(run.units), What: u.text, OK: res.OK, Discarded: res.Discarded, failure: res.failure}}
		rt.emit(ev)
		if !res.OK {
			b := res.Budget
			s.log.Warn("restore step failed", "cube", rt.cubeSerial(), "id", run.id, "step", u.pos+1, "what", u.text, "error", res.Error,
				"duty_pct", b.DutyCyclePct, "free_slots", b.FreeMemorySlots)
		}
	}
}

// restoreOutcome is what the restore, in the run's state, has come to: its
// state, why it failed, and the steps the Cube accepted.
func (run *configRun) restoreOutcome() (state string, why failure, sent int) {
	var first, parted *failure
	unsent := false
	for _, x := range run.units {
		u := x.(*stepUnit)
		run.mu.Lock()
		switch u.state {
		case unitSent, unitConfirmed, unitUnconfirmed:
			sent++
		case unitUnsent:
			unsent = true
		case unitFailed, unitUnknown, unitPartial:
			if parted == nil && u.kind == backup.StepMove && u.d.CutAt.IsZero() && u.d.Result != nil && u.d.Result.Code == codeRestoreMoveFailed.name {
				f := u.d.Result.failure
				parted = &f
			}
			if first == nil && u.d.CutAt.IsZero() {
				f := asFailure(cubelan.ErrReplyTimeout)
				if u.d.Result != nil && u.d.Result.Error != "" {
					f = u.d.Result.failure
				}
				first = &f
			}
		}
		run.mu.Unlock()
	}
	run.mu.Lock()
	of := run.state
	run.mu.Unlock()
	switch {
	case of == runRunning || of == runWaiting:
		return restoreRunning, failure{}, sent
	case parted != nil: // a device that may be linked nowhere is named first
		return restoreFailed, *parted, sent
	}
	switch of {
	case runAborted:
		return restoreFailed, asFailure(refuse(http.StatusConflict, codeRestoreAborted)), sent
	case runInterrupted:
		return restoreFailed, asFailure(refuse(http.StatusConflict, codeRestoreInterrupted)), sent
	}
	switch {
	case first != nil:
		return restoreFailed, *first, sent
	case unsent:
		return restoreFailed, asFailure(refuse(http.StatusConflict, codeRestoreInterrupted)), sent
	}
	return restoreDone, failure{}, sent
}

// accepted reports whether the Cube took every step that had something to
// send and was not left alone on purpose.
func (run *configRun) accepted() bool {
	run.mu.Lock()
	defer run.mu.Unlock()
	return !slices.ContainsFunc(run.units, func(x runUnit) bool {
		u := x.(*stepUnit)
		switch u.state {
		case unitSent, unitConfirmed, unitUnconfirmed:
			return false
		case unitSkipped:
			return u.why == skipGone || u.why == skipMoveFailed
		}
		return true
	})
}

// referenceRestored makes the restored file's configuration the backup
// reference, before the run reads done, so that no backup check in between
// compares the Cube with its state before the restore (backups.go).
func (s *Server) referenceRestored(ctx context.Context, rt *runtime, run *configRun) {
	rt.bk.rows.Lock()
	defer rt.bk.rows.Unlock()
	if rt.bk.restored(run.restore.hash) {
		s.dropKept(ctx, rt)
	}
}

// restoreEnded emits restore_done.
func (s *Server) restoreEnded(rt *runtime, run *configRun) {
	state, why, sent := run.restoreOutcome()
	finished := time.Now()
	done := restoreProgress{ID: run.id, Steps: len(run.units), OK: state == restoreDone, failure: why, State: state, Sent: sent}
	ev := event{Kind: "restore_done", Error: done.Error, Code: done.Code, Params: done.Params, Time: finished, Restore: &done}
	if done.Error != "" {
		ev.Level = "warn"
	}
	rt.emit(ev)
}

// owes reports whether a move of the run is still to be finished after an
// abort.
func (run *configRun) owes() bool {
	for _, x := range run.units {
		u, ok := x.(*stepUnit)
		if !ok {
			continue
		}
		run.mu.Lock()
		// The list alone costs no radio: it is not counted.
		owed := u.owedLocked() && (u.d.Linked || u.attempts < stepTries)
		run.mu.Unlock()
		if owed {
			return true
		}
	}
	return false
}

// finishMoves completes, after an abort, the moves that would be left
// parted: a leave accepted or cut off, a join or a list not through. While
// the Cube is not reachable the run stays live and waits for it, up to
// runTimes.finish. It reports false where the server stops meanwhile: the
// run then goes on, aborting, after the next start.
func (s *Server) finishMoves(after context.Context, rt *runtime, run *configRun, report func()) bool {
	times := s.opts.run.withDefaults()
	server := s.runContext()
	deadline := time.Now().Add(times.finish)
	// read says that the Cube is to be read again first: a run taken up
	// after a restart has not seen it yet.
	read := run.resumed
	// An abort ends a pause between two tries of the store.
	run.mu.Lock()
	for _, x := range run.units {
		if u, ok := x.(*stepUnit); ok {
			u.storeNext = time.Time{}
		}
	}
	run.mu.Unlock()
	for run.owes() {
		if server.Err() != nil {
			return false
		}
		if after.Err() != nil || !time.Now().Before(deadline) {
			break
		}
		if rt.client.Connected() && !rt.otherCube(run) {
			if run.resumed && rt.sinceAlive(run.kept.alive, time.Now()) > times.away {
				break // too long ago to send anything of it
			}
			if read {
				res := rt.queue.Enqueue(engine.Command{Key: "refresh", Priority: engine.PriorityLow, Reconnect: true}).Wait(after)
				read = res.Err != nil
			}
			if !read {
				within, stop := context.WithDeadline(after, deadline)
				sent := s.finishOwed(within, rt, run)
				stop()
				if sent {
					report()
					continue
				}
			}
		}
		run.set(runWaiting, whyCube)
		report()
		select {
		case <-after.Done():
		case <-server.Done():
		case <-time.After(times.tick):
		}
	}
	return true
}

// finishOwed sends what is owed of the run's moves, under the Cube's
// locks. It reports whether it sent anything.
func (s *Server) finishOwed(after context.Context, rt *runtime, run *configRun) bool {
	ctx, cancel := context.WithTimeout(after, time.Minute)
	defer cancel()
	unlockStructure, err := rt.lockStructure(ctx)
	if err != nil {
		return false
	}
	defer unlockStructure()
	unlockConfig, err := rt.lockConfig(ctx)
	if err != nil {
		return false
	}
	defer unlockConfig()
	if rt.otherCube(run) {
		return false
	}
	run.set(runRunning, "")
	run.setSending(true)
	defer run.setSending(false)
	sent := false
	for _, x := range run.units {
		if u, ok := x.(*stepUnit); ok && u.finish(after) {
			sent = true
		}
	}
	return sent
}

// retryOf is a new run of the restore old that is over: what is confirmed
// stays, what is on its way is sent again once its confirmation runs out,
// and everything else is to be sent. A move whose C line does not name its
// new room has its links sent again, and leaves the room the C line names
// now. false where nothing is.
func (s *Server) retryOf(rt *runtime, run, old *configRun) bool {
	left := false
	for _, x := range old.units {
		o := x.(*stepUnit)
		old.mu.Lock()
		u := &stepUnit{s: s, rt: rt, run: run, pos: o.pos, kind: o.kind, device: o.device, room: o.room, text: o.text,
			state: o.state, why: o.why, attempts: o.attempts, d: o.d, reported: o.reported}
		old.mu.Unlock()
		if c := rt.client.Snapshot().Config(u.device); u.kind == backup.StepMove && u.state != unitConfirmed && c != nil && c.RoomID != u.room {
			if u.state == unitSent || u.state == unitUnconfirmed {
				u.d.Linked = u.d.Linked && u.state == unitSent // judge clears it for one sent
			}
			if c.RoomID != 0 && c.RoomID != u.d.From {
				u.d.From = c.RoomID
			}
		}
		// A move refused before anything of it was taken starts over: an
		// abort while it waits owes it nothing.
		if u.kind == backup.StepMove && u.state == unitFailed && !u.d.Linked && !u.noRoomLocked() {
			u.d.Begun = false
		}
		switch u.state {
		case unitConfirmed:
		case unitSent:
			u.d.Again, left = true, true
		default:
			u.state, u.why, left = unitWaiting, "", true
			u.d.CutAt, u.d.SentAt, u.d.Result, u.reported = time.Time{}, time.Time{}, nil, false
			u.d.Resent, u.d.Restarted, u.d.Left, u.d.Again = false, false, false, false
			u.attempts = 0
		}
		run.units = append(run.units, u)
	}
	return left
}

// restoreRunView is the answer of GET and DELETE …/restore.
type restoreRunView struct {
	ID    string `json:"id"`
	State string `json:"state"` // running, done or failed
	// Waiting is why a running restore sends nothing now.
	Waiting string `json:"waiting,omitempty"`
	// Why is why an aborted or interrupted restore ended: aborted, or the
	// reason it was interrupted for, as GET …/config/run gives it.
	Why           string         `json:"why,omitempty"`
	Plan          string         `json:"plan"`
	By            string         `json:"by,omitempty"`
	Started       time.Time      `json:"started"`
	Finished      time.Time      `json:"finished,omitzero"`
	Steps         []any          `json:"steps"`
	Sent          int            `json:"sent"`
	RadioCommands int            `json:"radio_commands"`
	Budget        cubelan.Budget `json:"budget"`
	CeilingPct    int            `json:"ceiling_pct"`
	// CountedPct is what the restore counts the budget at while it waits
	// for it: the Cube's figure, or what was sent since its last greeting
	// where that is more.
	CountedPct int `json:"counted_pct,omitempty"`
	// BeforeBackupID is the backup taken before the restore.
	BeforeBackupID int64 `json:"before_backup_id,omitempty"`
	failure
}

// writeRestore answers with the restore run, what the principal may see of
// it.
func (s *Server) writeRestore(ctx context.Context, w http.ResponseWriter, rt *runtime, run *configRun) {
	rt.judgeRun(run)
	state, why, sent := run.restoreOutcome()
	d := run.restore
	v := restoreRunView{ID: run.id, State: state, Plan: d.plan, Started: run.started, Steps: []any{}, Sent: sent,
		RadioCommands: d.radioCommands, Budget: rt.client.Budget(), CeilingPct: int(runCeilingPct), failure: why}
	// The backup from before is offered while the store has it.
	if d.beforeBackup != 0 && rt.store != nil {
		if _, ok, err := rt.store.StoredBackup(ctx, rt.storeID.Load(), d.beforeBackup); err != nil || ok {
			v.BeforeBackupID = d.beforeBackup
		}
	}
	counted := int(math.Ceil(rt.runFigure(run, s.opts.run.withDefaults().lag)))
	run.mu.Lock()
	v.By = run.by
	if run.state == runWaiting {
		v.Waiting = run.why
		if run.why == whyBudget {
			v.CountedPct = counted
		}
	}
	if state != restoreRunning {
		v.Finished = run.finished
		switch run.state {
		case runAborted:
			v.Why = runAborted
		case runInterrupted:
			v.Why = run.why
		}
	}
	run.mu.Unlock()
	hidden := rt.hidden()
	for _, u := range run.units {
		if step, ok := u.view(hidden); ok {
			v.Steps = append(v.Steps, step)
		}
	}
	writeJSON(w, http.StatusOK, v)
}
