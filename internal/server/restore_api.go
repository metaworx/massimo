// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Restore endpoints: a backup file is compared with the Cube and the
// differences are written back, the way massimo cube restore does it from
// the command line, in two requests. POST …/restore/plan answers what would
// be sent, with the cost and a hash of the plan; POST …/restore with that
// hash runs it as a Cube's run (restore_run.go), which GET shows and
// DELETE aborts. The comparison and the commands are the planner's
// (internal/backup); nothing here builds protocol bytes.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// Limits and costs of a restore.
const (
	// maxBackupBytes is the largest backup file accepted.
	maxBackupBytes = 1 << 20
	// ntpReadTimeout bounds the read of the Cube's NTP servers for the
	// clock group of a plan.
	ntpReadTimeout = 30 * time.Second
)

// restoreStep is one step of a plan as the API shows it.
type restoreStep struct {
	What string `json:"what"`
	// Kind is clock, portal, names, move, device or state.
	Kind string `json:"kind,omitempty"`
	// NoRoom marks a move that ended parted: its device may be linked in
	// neither room.
	NoRoom bool `json:"no_room,omitempty"`
	// Radio says the step sends radio commands, which cost budget.
	Radio bool `json:"radio"`
	// Device is the device the command addresses, Room the room woken
	// up before it; absent for Cube commands (names, NTP, time zone).
	Device string `json:"device,omitempty"`
	Room   uint8  `json:"room,omitempty"`
	// State is how far the step of a run got, Why the reason where the
	// state has one; absent in a plan.
	State string `json:"state,omitempty"`
	Why   string `json:"why,omitempty"`
	// Result is set once the step ran (GET …/restore).
	Result *stepResult `json:"result,omitempty"`
}

// stepResult is the outcome of one step: its error with its code
// where it failed (failure).
type stepResult struct {
	OK        bool `json:"ok"`
	Discarded bool `json:"discarded,omitempty"`
	failure
	Budget cubelan.Budget `json:"budget"`
	Time   time.Time      `json:"time"`
}

// restorePlan is the answer of POST …/restore/plan.
type restorePlan struct {
	// Plan identifies the step list; POST …/restore takes it and refuses
	// to send when the plan it computes then differs.
	Plan          string        `json:"plan"`
	Steps         []restoreStep `json:"steps"`
	Notes         []string      `json:"notes"`
	RadioCommands int           `json:"radio_commands"`
	// DutyCostPct is about what the radio commands and their wakeups
	// will cost in duty cycle, a high estimate (radioCostEstimate).
	DutyCostPct float64        `json:"duty_cost_pct"`
	Budget      cubelan.Budget `json:"budget"`
	// CeilingPct is the share of the hour's budget a restore keeps under,
	// Waits whether it would wait for budget before its end.
	CeilingPct int  `json:"ceiling_pct"`
	Waits      bool `json:"waits"`
}

// restoreProgress is the payload of the restore_step and restore_done
// events.
type restoreProgress struct {
	ID string `json:"id"`
	// Step counts from 1 (restore_step only), Steps is the plan's total.
	Step      int    `json:"step,omitempty"`
	Steps     int    `json:"steps"`
	What      string `json:"what,omitempty"`
	OK        bool   `json:"ok"`
	Discarded bool   `json:"discarded,omitempty"`
	// failure is the step's error, or the run's, with its code.
	failure
	// State and Sent come with restore_done: done or failed, and the
	// steps the Cube accepted.
	State string `json:"state,omitempty"`
	Sent  int    `json:"sent,omitempty"`
}

// planRestore handles POST …/restore/plan: the backup in the body is
// compared with the Cube and the steps a restore would send are
// answered, nothing is written; a Cube no runtime serves is 409
// (servedCube).
func (s *Server) planRestore(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.servedCube(r)
	if err != nil {
		return err
	}
	src, err := s.readRestoreSource(w, r, rt)
	if err != nil {
		return err
	}
	p, _, err := s.makeRestorePlan(r, rt, src)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, p)
	return nil
}

// startRestore handles POST …/restore?plan=<hash>: the plan is made again
// from the body under the Cube's locks, and where its hash is the one
// given, the Cube's configuration is backed up and the restore runs
// (restore_run.go). With retry=<id> in place of the plan it sends the steps
// not done of the restore that is over. A Cube no runtime serves is 409
// (servedCube).
func (s *Server) startRestore(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.servedCube(r)
	if err != nil {
		return err
	}
	want, retry := r.URL.Query().Get("plan"), r.URL.Query().Get("retry")
	if want == "" && retry == "" {
		return fail(http.StatusBadRequest, "plan=<hash> from POST …/restore/plan is required")
	}
	if run := rt.restoring(); run != nil {
		return s.refuseRestore(rt, restoreAlready(run))
	}
	if rt.runs.live() != nil {
		return s.refuseRestore(rt, refuse(http.StatusConflict, codeConfigRunRunning))
	}
	// The body is read before the locks are taken, so that a slow upload
	// does not hold up the Cube's other changes.
	var src *restoreSource
	if retry == "" {
		if src, err = s.readRestoreSource(w, r, rt); err != nil {
			return err
		}
	}
	// The plan is made and the run registered under both locks, so that no
	// rename, move or write comes between them.
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	unlockStructure, err := s.lockForRestore(ctx, rt, "restore")
	if err != nil {
		return s.refuseRestore(rt, err)
	}
	defer unlockStructure()
	unlockConfig, err := rt.lockConfig(ctx)
	if err != nil {
		return err
	}
	defer unlockConfig()
	// A run the store holds is taken up first, and refuses this one.
	kept, err := s.loadRun(rt)
	if err != nil {
		return s.refuseRestore(rt, storeFail(err))
	}
	if run := rt.restoring(); run != nil {
		return s.refuseRestore(rt, restoreAlready(run))
	}
	if id, err := s.lockedBy(ctx, rt); err != nil {
		return s.refuseRestore(rt, storeFail(err))
	} else if id != "" {
		return s.refuseRestore(rt, refuse(http.StatusConflict, codeConfigRunRunning))
	}
	now := time.Now()
	run := newRun(r, now)
	run.kind, run.heard = runKindRestore, now
	before := rt.runs.current()
	if retry != "" {
		if before == nil || before.restore == nil || before.id != retry {
			return s.refuseRestore(rt, refuse(http.StatusNotFound, codeRestoreNone))
		}
		if !rt.client.Connected() {
			return refuseSaying(http.StatusServiceUnavailable, "cube not connected", codeCubeNotConnected)
		}
		// The plan was made for one Cube: another may answer at its address
		// by now.
		if found, _ := rt.sameCube(); !strings.EqualFold(found, before.restore.file.Cube.Serial) {
			return s.refuseRestore(rt, refuse(http.StatusBadRequest, codeRestoreBackupOfOther, before.restore.file.Cube.Serial, found))
		}
		if err := rt.otherSerial(); err != nil {
			return s.refuseRestore(rt, err)
		}
		// The same restore, set going again: its id, start and backup.
		run.id, run.started, run.restore = before.id, before.started, before.restore
		if !s.retryOf(rt, run, before) {
			return refuse(http.StatusBadRequest, codeConfigNothingToSend)
		}
	} else if err := s.newRestore(r, rt, run, src, want); err != nil {
		return err
	}
	// What the run before sent in the last hour still counts for the
	// ceiling.
	if before != nil {
		run.sends = before.recentSends(now)
	}
	if kept {
		if err := s.storeRun(r.Context(), rt, run); err != nil {
			return s.refuseRestore(rt, storeFail(err))
		}
	}
	// Said before the run goes, so that no step comes first.
	s.emitBy(rt, systemEvent("restore_started", userIDOf(r), map[string]any{"id": run.id, "steps": len(run.units),
		"radio_commands": run.restore.radioCommands, "duty_pct": rt.client.Budget().DutyCyclePct}))
	if err := rt.runs.start(run, func(abort, rtCtx context.Context, gen int) { s.runConfig(abort, rtCtx, rt, run, gen) }); err != nil {
		// The store has the new run already: memory holds it too, as one
		// that ended before it sent anything.
		s.endUnstarted(rt, run)
		s.restoreEnded(rt, run)
		return err
	}
	writeJSON(w, http.StatusAccepted, restoreAnswer(run.id, len(run.units)))
	return nil
}

// restoreAlready refuses a restore while run goes.
func restoreAlready(run *configRun) error {
	return refuseSaying(http.StatusConflict, fmt.Sprintf("a restore is already running (%s)", run.id), codeRestoreRunning)
}

// newRestore fills run with the restore of src, whose plan's hash is to be
// want, after the backup of what the Cube has now.
func (s *Server) newRestore(r *http.Request, rt *runtime, run *configRun, src *restoreSource, want string) error {
	v, p, err := s.makeRestorePlan(r, rt, src)
	if err != nil {
		return err
	}
	if v.Plan != want {
		return s.refuseRestore(rt, refuseSaying(http.StatusConflict,
			fmt.Sprintf("the plan has changed since it was made (%s, now %s); plan again", want, v.Plan), codeRestorePlanChanged))
	}
	opts, err := restoreOptions(r.URL.Query())
	if err != nil {
		return err
	}
	raw, err := src.file.Marshal(false)
	if err != nil {
		return err
	}
	data := &restoreData{file: src.file, raw: raw, options: restoreFlagsOf(opts), hash: backup.ConfigHash(src.file), plan: v.Plan, radioCommands: v.RadioCommands}
	// A Cube with a row in the store keeps its configuration before the
	// restore, and the file the restore was sent (docs/store.md 9 (e)).
	if rt.store != nil && rt.storeID.Load() != 0 {
		user := userIDOf(r)
		kept, _, err := s.takeBackup(r.Context(), rt, store.ReasonBeforeRestore, user, "")
		if err != nil {
			return s.refuseRestore(rt, refuseSaying(http.StatusServiceUnavailable, "the backup before the restore was not stored: "+err.Error(),
				codeRestoreBackupUnsaved, refusalOf(err)))
		}
		data.beforeBackup = kept.ID
		if src.data != nil {
			format := "json"
			if src.yaml {
				format = "yaml"
			}
			if _, err := rt.store.AddBackup(r.Context(), store.Backup{CubeID: rt.storeID.Load(), Reason: store.ReasonUpload, Format: format, Tool: src.file.Tool, UserID: user}, src.data); err != nil {
				s.log.Warn("the file of the restore was not stored", "cube", rt.cubeSerial(), "error", err)
			}
		}
	}
	run.restore = data
	for i, st := range p.Steps {
		run.units = append(run.units, s.newStepUnit(rt, run, i, st))
	}
	noteMoves(rt, run.units)
	return nil
}

// restoreAnswer is the 202 a restore's start answers, which its command
// keeps for a replay.
func restoreAnswer(id string, steps int) map[string]any {
	return map[string]any{"id": id, "steps": steps}
}

// getRestore handles GET …/restore: the Cube's restore, going or over, or
// {"state": "none"} where its run is none.
func (s *Server) getRestore(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	run, err := s.keptOrCurrent(r.Context(), rt)
	if err != nil {
		return err
	}
	if run == nil || run.restore == nil {
		writeJSON(w, http.StatusOK, map[string]any{"state": "none"})
		return nil
	}
	s.writeRestore(r.Context(), w, rt, run)
	return nil
}

// abortRestore handles DELETE …/restore: the step being sent finishes, a
// move with both its halves, and the rest is not sent.
func (s *Server) abortRestore(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	run, err := s.keptOrCurrent(r.Context(), rt)
	if err != nil {
		return err
	}
	if run == nil || run.restore == nil || !run.abort() && !run.unstored() {
		return refuse(http.StatusNotFound, codeRestoreNone)
	}
	// Stored before it is answered, so that a restart does not take the
	// restore up again.
	if err := s.saveRun(rt, run, true); err != nil {
		return storeFail(err)
	}
	s.writeRestore(r.Context(), w, rt, run)
	return nil
}

// refuseRestore logs a refused restore and returns its error, err.
func (s *Server) refuseRestore(rt *runtime, err error) error {
	s.log.Warn("restore refused", "cube", rt.cubeSerial(), "reason", err.Error())
	return err
}

// restoreSource is the backup a plan or a restore is made from: a
// stored one (backup=<id>), or the file in the body as it came.
type restoreSource struct {
	file   *backup.File
	data   []byte // the body as sent; nil for a stored backup
	yaml   bool   // the body is YAML
	stored int64  // the stored backup's id; 0 for a body
}

// readRestoreSource reads the backup of a plan or restore request: the
// stored backup backup=<id> names, else the file in the body.
func (s *Server) readRestoreSource(w http.ResponseWriter, r *http.Request, rt *runtime) (*restoreSource, error) {
	q := r.URL.Query().Get("backup")
	if q == "" {
		f, data, yaml, err := readBackup(w, r)
		if err != nil {
			return nil, err
		}
		return &restoreSource{file: f, data: data, yaml: yaml}, nil
	}
	if rt.store == nil || rt.storeID.Load() == 0 {
		return nil, errNoHistory
	}
	id, err := strconv.ParseInt(q, 10, 64)
	if err != nil || id < 1 {
		return nil, fail(http.StatusBadRequest, "backup=%q is not a backup's id", q)
	}
	f, err := s.storedFile(r, servedHistory(rt), id)
	if err != nil {
		return nil, err
	}
	return &restoreSource{file: f, stored: id}, nil
}

// makeRestorePlan reads the options of a plan or restore request and
// computes the plan from src, the backup readRestoreSource read, with
// the checks both requests share: the Cube is connected, the backup is
// this Cube's, the file and the options are good.
func (s *Server) makeRestorePlan(r *http.Request, rt *runtime, src *restoreSource) (restorePlan, *backup.Plan, error) {
	opts, err := restoreOptions(r.URL.Query())
	if err != nil {
		return restorePlan{}, nil, err
	}
	f := src.file
	snap := rt.client.Snapshot()
	h := snap.Hello()
	if h == nil || !rt.client.Connected() {
		return restorePlan{}, nil, refuseSaying(http.StatusServiceUnavailable, "cube not connected", codeCubeNotConnected)
	}
	if err := rt.otherSerial(); err != nil {
		return restorePlan{}, nil, s.refuseRestore(rt, err)
	}
	if f.Cube.Serial == "" {
		return restorePlan{}, nil, s.refuseRestore(rt, refuse(http.StatusBadRequest, codeRestoreBackupNoCube, h.Serial))
	}
	if !strings.EqualFold(f.Cube.Serial, h.Serial) {
		return restorePlan{}, nil, s.refuseRestore(rt, refuse(http.StatusBadRequest, codeRestoreBackupOfOther, f.Cube.Serial, h.Serial))
	}
	opts = restoreFlagsOf(opts).planOptions(rt)
	cur := backup.Current{Snapshot: snap, Written: rt.written}
	var ntpErr error
	if !opts.SkipClock {
		cur.NTP, ntpErr = s.readNTP(r.Context(), rt)
	}
	p, err := backup.NewPlan(f, cur, opts)
	if err != nil {
		return restorePlan{}, nil, refuseSaying(http.StatusBadRequest, "bad backup file: "+err.Error(), codeRestoreFileBad, err.Error())
	}
	if ntpErr != nil {
		p.Notes = append(p.Notes, "the cube's NTP servers were not read ("+ntpErr.Error()+"); they are not compared")
	}
	return planView(rt, p), p, nil
}

// readNTP asks the Cube for its NTP servers through the queue, ahead of
// the queued work, so that a plan is not held up by a running restore.
func (s *Server) readNTP(ctx context.Context, rt *runtime) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, ntpReadTimeout)
	defer cancel()
	res := rt.enqueue(ctx, engine.Command{Priority: engine.PriorityHigh, Lines: []cube.Message{cube.CmdGetNTP}}).Wait(ctx)
	if res.Err != nil {
		return nil, res.Err
	}
	if len(res.Replies) != 1 || res.Replies[0].Type != 'F' {
		return nil, errors.New("no F reply")
	}
	return cube.ParseNTPServers(res.Replies[0].Data), nil
}

// readBackup reads the backup file from the body: JSON, or YAML when
// the Content-Type says so or the body does not start with a brace.
func readBackup(w http.ResponseWriter, r *http.Request) (*backup.File, []byte, bool, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBackupBytes)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, nil, false, refuse(http.StatusRequestEntityTooLarge, codeRestoreFileTooLarge, maxBackupBytes)
		}
		return nil, nil, false, fail(http.StatusBadRequest, "reading the body: %v", err)
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil, false, refuse(http.StatusBadRequest, codeRestoreFileEmpty)
	}
	yaml := isYAML(r.Header.Get("Content-Type")) || trimmed[0] != '{'
	f, err := backup.Unmarshal(data, yaml)
	if err != nil {
		return nil, nil, false, refuseSaying(http.StatusBadRequest, "bad backup file: "+err.Error(), codeRestoreFileBad, err.Error())
	}
	return f, data, yaml, nil
}

// isYAML reports whether a Content-Type names YAML.
func isYAML(contentType string) bool {
	mt, _, _ := mime.ParseMediaType(contentType)
	switch mt {
	case "application/yaml", "application/x-yaml", "text/yaml", "text/x-yaml":
		return true
	}
	return false
}

// restoreOptions reads the plan options from the query: portal and
// state as flags, skip as a comma-separated list of groups, the same
// as the flags of massimo cube restore.
func restoreOptions(q url.Values) (backup.PlanOptions, error) {
	var opts backup.PlanOptions
	var err error
	if opts.Portal, err = queryFlag(q, "portal"); err != nil {
		return opts, err
	}
	if opts.State, err = queryFlag(q, "state"); err != nil {
		return opts, err
	}
	for _, g := range strings.Split(q.Get("skip"), ",") {
		switch strings.TrimSpace(g) {
		case "":
		case "names":
			opts.SkipNames = true
		case "settings":
			opts.SkipSettings = true
		case "programs":
			opts.SkipPrograms = true
		case "clock":
			opts.SkipClock = true
		default:
			return opts, fail(http.StatusBadRequest, "unknown skip group %q; names, settings, programs or clock", g)
		}
	}
	return opts, nil
}

// queryFlag reads a boolean query parameter: absent is false, present
// without a value is true, otherwise true, false, 1 or 0.
func queryFlag(q url.Values, name string) (bool, error) {
	if !q.Has(name) {
		return false, nil
	}
	v := q.Get(name)
	if v == "" {
		return true, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fail(http.StatusBadRequest, "%s must be true or false", name)
	}
	return b, nil
}

// planView turns a plan into its API answer: what it would send and cost,
// and whether a restore would wait for budget before its end. rt is the
// Cube it would run on, nil for a comparison of two files, which knows
// neither budget nor memory slots.
func planView(rt *runtime, p *backup.Plan) restorePlan {
	var b cubelan.Budget
	var snap *cubelan.Snapshot
	if rt != nil {
		b, snap = rt.client.Budget(), rt.client.Snapshot()
	}
	v := restorePlan{Plan: planHash(p), Steps: []restoreStep{}, Notes: p.Notes, Budget: b, CeilingPct: int(runCeilingPct)}
	if v.Notes == nil {
		v.Notes = []string{}
	}
	wakeups, slots := 0, 0
	for _, st := range p.Steps {
		radiograms, woken, taken := 0, 0, 0
		for _, c := range st.Commands() {
			radiograms += radioLines(c)
			woken += wakeupsOf(c)
			if rt != nil {
				taken += slotsOf(rt, snap, c)
			}
		}
		v.RadioCommands += radiograms
		wakeups, slots = wakeups+woken, slots+taken
		step := restoreStep{What: st.What, Radio: radiograms > 0}
		switch {
		case st.Kind == backup.StepState:
			step.Room = st.Room
			if st.Device != 0 {
				step.Device = st.Device.String()
			}
		case st.Device != 0:
			step.Device, step.Room = st.Device.String(), st.Room
		}
		v.Steps = append(v.Steps, step)
		if st.Kind != backup.StepMove {
			continue
		}
		if cost := radioCostEstimate(woken, radiograms); cost > runCeilingPct {
			v.Notes = append(v.Notes, fmt.Sprintf("%s: one move of about %.0f %% of the hour's budget, above the ceiling of %.0f %%: it is sent once the cube reports at most 5 %%", st.Device, cost, runCeilingPct))
		}
		if taken+spareSlots > slotCapacity(b) {
			v.Notes = append(v.Notes, fmt.Sprintf("%s: the move needs %d memory slots, more than the cube ever reports free: it fails before the device leaves its room", st.Device, taken))
		}
	}
	v.DutyCostPct = radioCostEstimate(wakeups, v.RadioCommands)
	v.Waits = v.RadioCommands > 0 && (b.UpdatedAt.IsZero() || float64(b.DutyCyclePct)+v.DutyCostPct > runCeilingPct || b.FreeMemorySlots < slots+spareSlots)
	return v
}

// radioLines counts the radio commands (s: lines) of a command.
func radioLines(cmd engine.Command) int {
	n := 0
	for _, l := range cmd.Lines {
		if l.Type == 's' {
			n++
		}
	}
	return n
}

// planHash identifies a plan by its steps: the texts and the command
// lines, so that a plan made from the same backup against an unchanged
// Cube hashes the same and any change to what would be sent shows.
func planHash(p *backup.Plan) string {
	h := sha256.New()
	for _, st := range p.Steps {
		fmt.Fprintln(h, st.What)
		for _, c := range st.Commands() {
			fmt.Fprintf(h, "%s %d %v %v\n", c.Target, c.RoomID, c.Wakeup, c.WakeTarget)
			for _, l := range c.Lines {
				fmt.Fprintln(h, l.String())
			}
		}
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// restoreID returns a random identifier for a restore.
func restoreID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b[:])
}

// runContext is the server's run context, for work that outlives a
// request; Background before Run.
func (s *Server) runContext() context.Context {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ctx == nil {
		return context.Background()
	}
	return s.ctx
}

// restoreLockPoll is how often a restore waiting for the structure lock
// looks whether another restore has started meanwhile.
const restoreLockPoll = 200 * time.Millisecond

// lockForRestore takes the Cube's structure lock for a restore, waiting
// as long as ctx lets it, as lockStructure does. A restore that another
// restore started while this one waited is refused as running (409
// restore_running) rather than after the wait.
func (s *Server) lockForRestore(ctx context.Context, rt *runtime, what string) (func(), error) {
	select {
	case rt.structure <- struct{}{}:
		return func() { <-rt.structure }, nil
	default:
	}
	s.log.Info(what+" waits for the structure lock", "cube", rt.cubeSerial())
	tick := time.NewTicker(restoreLockPoll)
	defer tick.Stop()
	for {
		select {
		case rt.structure <- struct{}{}:
			return func() { <-rt.structure }, nil
		case <-ctx.Done():
			return nil, refuse(http.StatusServiceUnavailable, codeStructureBusy)
		case <-tick.C:
			if run := rt.restoring(); run != nil {
				return nil, restoreAlready(run)
			}
		}
	}
}
