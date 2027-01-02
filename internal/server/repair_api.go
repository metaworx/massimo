// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The repairs of a Cube's rooms and devices (AP RadioHealth v1.2, Blocks
// 11 and 12, D163; docs/api-v1.md, "Repairs"). Each is a route under the
// capability repair. Its GET is the preview: what a run would send, line
// by line, and what that costs, the radiograms and their duty cycle, the
// memory slots they take, the resets (free) and the wakeups, sending
// nothing. Its POST with ?plan=<the preview's hash> runs it: the repair
// is built again from the Cube as it is then and refused where it
// differs, so that what is sent is what was shown, and refused where it
// would reach the queue's hold for the duty cycle or the memory slots
// and stop halfway. A run is judged by what the Cube shows: the lines it
// accepted; for radiograms, the structure read-back (structure.go), the
// Cube's free slots back at their count and no member left with a flag
// it did not have, in the log; for resets, the flags in the device list
// read after them.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// DefaultResetSettle is how long after a repair's resets the device list
// is read for their flags: the Cube showed a reset's flag cleared in the
// next device list, 2 to 13 s later (docs/cube-protocol.md).
const DefaultResetSettle = 2 * time.Second

// repairRunTimeout bounds a repair's run: a run that fits the budget
// sends a few dozen lines, each answered within seconds.
const repairRunTimeout = 10 * time.Minute

// repairRoutes registers the repairs, each a GET (the preview) and a
// POST (the run) under repair; "unlink all and re-link" needs structure
// as well, which its handler checks. The wakeups on demand of a room and
// of a device are under repair too, a POST alone (wakeup_api.go).
func (s *Server) repairRoutes(api func(pattern, capability string, h func(http.ResponseWriter, *http.Request) error)) {
	api("POST /api/v1/cubes/{sn}/rooms/{id}/wakeup", "repair", s.wakeRoom)
	api("POST /api/v1/cubes/{sn}/devices/{rf}/wakeup", "repair", s.wakeDevice)
	api("GET /api/v1/cubes/{sn}/repair/reset", "repair", s.repair("reset", s.buildCubeReset, false))
	api("POST /api/v1/cubes/{sn}/repair/reset", "repair", s.repair("reset", s.buildCubeReset, true))
	api("GET /api/v1/cubes/{sn}/rooms/{id}/repair/reset", "repair", s.repair("reset", s.buildRoomReset, false))
	api("POST /api/v1/cubes/{sn}/rooms/{id}/repair/reset", "repair", s.repair("reset", s.buildRoomReset, true))
	api("GET /api/v1/cubes/{sn}/rooms/{id}/repair/master", "repair", s.repair("master", s.buildMaster, false))
	api("POST /api/v1/cubes/{sn}/rooms/{id}/repair/master", "repair", s.repair("master", s.buildMaster, true))
	api("GET /api/v1/cubes/{sn}/rooms/{id}/repair/relink", "repair", s.repair("relink", s.buildRelink, false))
	api("POST /api/v1/cubes/{sn}/rooms/{id}/repair/relink", "repair", s.repair("relink", s.buildRelink, true))
	api("GET /api/v1/cubes/{sn}/rooms/{id}/repair/unlink-relink", "repair", s.repair("unlink_relink", s.buildUnlinkRelink, false))
	api("POST /api/v1/cubes/{sn}/rooms/{id}/repair/unlink-relink", "repair", s.repair("unlink_relink", s.buildUnlinkRelink, true))
	api("GET /api/v1/cubes/{sn}/devices/{rf}/repair/config", "repair", s.repair("config", s.buildResend, false))
	api("POST /api/v1/cubes/{sn}/devices/{rf}/repair/config", "repair", s.repair("config", s.buildResend, true))
	api("GET /api/v1/cubes/{sn}/devices/{rf}/repair/place", "repair", s.repair("move", s.buildPlace, false))
	api("POST /api/v1/cubes/{sn}/devices/{rf}/repair/place", "repair", s.repair("move", s.buildPlace, true))
	api("GET /api/v1/cubes/{sn}/devices/{rf}/repair/list", "repair", s.repair("list", s.buildList, false))
	api("POST /api/v1/cubes/{sn}/devices/{rf}/repair/list", "repair", s.repair("list", s.buildList, true))
}

// repairAction is one repair as it would run now: its commands in
// order, then a metadata write, and what its run is judged by.
type repairAction struct {
	name     string // as the log's structure line names it
	steps    []repairCmd
	metadata *cube.Metadata   // written after the steps; nil for none
	device   cube.RFAddress   // the device repaired, 0 for a room's or the Cube's
	rooms    []uint8          // the rooms concerned, for the read-back
	reread   []cube.RFAddress // the C lines followed up after a run
	resets   []cube.RFAddress // the devices whose flags the run resets
	notes    []string
	untested bool           // not yet run on hardware
	details  map[string]any // what the preview says of the repair's own
	// structure says the run holds the Cube's structure lock, as the
	// moves and removals do; config, the lock of the configuration
	// writes (lockConfig).
	structure bool
	// after, where set, runs once every step and the metadata went
	// through, still under the structure lock: what the run writes beside
	// the Cube, as a replacement's link in the store (devicelife_replace.go).
	// Its error is the run's last step's, its what afterWhat.
	after     func(ctx context.Context) error
	afterWhat string
	// config says the run holds the Cube's lock of the configuration
	// writes and its lines are held as sent (lockConfig, noteSent).
	config bool
	// days are the days of the week programme the run writes to device.
	days map[cube.Weekday]cube.DayProgram
	// hold is the room a placement brings a thermostat into, whose state
	// the run reads before its steps and holds for the room checks once
	// its last step, the link half, reached a member (Server.roomBefore,
	// AP RoomMajority, D15-A); 0 for none.
	hold uint8
	// bind is what the run writes beside the lines, which the plan's
	// hash covers too: a replacement's Cube, device and life, its
	// predecessor, state and choice, the end it writes to the store, and
	// the name, room and room master the metadata leaves the device with,
	// and each other master it changes (AP Apartments v1.2, Block 2a, T1,
	// T5), so that a plan holds for the
	// inputs it was shown with alone, also where it sends nothing.
	bind []string
	// left is, for a replacement, the predecessor's state on the Cube
	// before the run's first step; the steps' leaves and metadataLeaves
	// its state once each went through: "unchanged" (as before the
	// run), "unlinked" (out of its room's links, still listed in its
	// room), "unpaired" (no longer paired, still in the room and device
	// list), "parked" (in room 0 under its parked name, paired) or
	// "removed" (gone from the Cube; devicelife_predecessor.go). A run
	// that stops answers the last as predecessor_left; "" for a repair
	// with no predecessor.
	left           string
	metadataLeaves string
}

// repairCmd is one command of a repair and what it does; done, where
// set, runs once the Cube took it, as a removal's t: drops the device
// from the snapshot (cubelan.Client.ForgetDevice); leaves, where set, the
// state a replacement's predecessor is in once it went through
// (repairAction.left).
type repairCmd struct {
	what   string
	cmd    engine.Command
	done   func()
	leaves string
}

// repairPlan is the answer of a repair's GET, its preview.
type repairPlan struct {
	Action string       `json:"action"`
	Plan   string       `json:"plan"`
	Steps  []repairStep `json:"steps"`
	// Radiograms counts the s: lines; DutyCostPct is about what they
	// and the wakeups cost of the hourly radio budget, a high estimate
	// (radioCostEstimate).
	Radiograms  int     `json:"radiograms"`
	DutyCostPct float64 `json:"duty_cost_pct"`
	// Slots is the memory slots the radiograms take: one each, a
	// radiogram with the room flag one per member of the room
	// (docs/cube-protocol.md, 2026-11-15);
	// Held, those that stay taken until the members' next wakeup, about
	// ten minutes: a room radiogram's but the addressee's.
	Slots int `json:"slots"`
	Held  int `json:"held_slots"`
	// Resets counts the r: lines, those the queue's prelude sends before
	// each command included (engine.PreludeOf), which cost no radio
	// time; Wakeups the wakeups before the commands, a room's and a
	// device's own.
	Resets   int  `json:"resets"`
	Wakeups  int  `json:"wakeups"`
	Metadata bool `json:"metadata"`
	// Budget is what the Cube last reported; Refused, why a run would be
	// refused now: it would reach the queue's hold and stop halfway.
	Budget  cubelan.Budget `json:"budget"`
	Refused string         `json:"refused,omitempty"`
	// Nothing says why the repair has nothing to send now, without a
	// plan; a run of it is refused with 409.
	Nothing string   `json:"nothing,omitempty"`
	Notes   []string `json:"notes"`
	// Code and Params are the code of nothing or of refused, whichever
	// is set, and its parameters, as an error answer has them
	// (errcodes_rooms.go), so that a client says why in its own words.
	Code   string         `json:"code,omitempty"`
	Params map[string]any `json:"params,omitempty"`
	// Untested says that the repair has not yet run on hardware.
	Untested bool           `json:"untested,omitempty"`
	Details  map[string]any `json:"details,omitempty"`
}

// repairStep is one command of a preview: the device it addresses, the
// room woken up before it, whether the queue's prelude resets flags
// first (the device's, the flagged members its room lines reach, the
// flagged devices its direct lines address), and its lines as they go
// to the Cube.
type repairStep struct {
	What   string   `json:"what"`
	Device string   `json:"device,omitempty"`
	Room   uint8    `json:"room,omitempty"`
	Reset  bool     `json:"reset,omitempty"`
	Lines  []string `json:"lines"`
}

// repairStepResult is how one command of a run went.
type repairStepResult struct {
	What      string `json:"what"`
	Lines     int    `json:"lines"`
	Accepted  int    `json:"accepted"`
	Discarded bool   `json:"discarded,omitempty"`
	// failure is the step's error, with its code (asFailure).
	failure
}

// repair is the handler of a repair's route: the preview, or with run
// the run, of the repair build makes, which action names. A preview of a
// repair with nothing to do, which a run refuses with 409, answers what
// it is and why (nothing), so that a client shows it as it shows a
// preview.
func (s *Server) repair(action string, build func(*http.Request, *runtime) (*repairAction, error), run bool) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		rt, err := s.cube(r)
		if err != nil {
			return err
		}
		if run {
			// A repair that writes settings: a settings run refuses it before
			// it says anything else.
			if action == repairResend || action == repairLifeRestore {
				if err := s.checkUnlocked(r.Context(), rt); err != nil {
					return err
				}
			}
			return s.runRepair(w, r, rt, build)
		}
		a, err := build(r, rt)
		var need *errRoomNameNeeded
		var he *httpError
		switch {
		case errors.As(err, &need):
			why := refuse(http.StatusConflict, codeRoomNameNeeded, need.room)
			writeJSON(w, http.StatusOK, repairNothing(rt, action, why, map[string]any{"code": codeRoomNameNeeded.name, "room": need.room}))
			return nil
		case errors.As(err, &he) && he.status == http.StatusConflict:
			writeJSON(w, http.StatusOK, repairNothing(rt, action, err, nil))
			return nil
		case err != nil:
			return err
		}
		writeJSON(w, http.StatusOK, s.repairView(rt, a))
		return nil
	}
}

// The repairs that write settings: the re-send of a configuration, and a
// device given the settings of its predecessor or of its own last life.
const (
	repairResend      = "config"
	repairLifeRestore = "life_restore"
)

// repairNothing is the preview of a repair with nothing to send now:
// no plan and no steps, nothing saying why, with why's code and params,
// and in details what a client may give to change that (a listing's room
// name).
func repairNothing(rt *runtime, action string, why error, details map[string]any) repairPlan {
	p := repairPlan{Action: action, Steps: []repairStep{}, Notes: []string{}, Budget: rt.client.Budget(), Nothing: why.Error(), Details: details}
	p.Code, p.Params = codeOf(why)
	return p
}

// errRoomNameNeeded refuses a listing into a room the Cube's list does
// not have, without the name to list it under.
type errRoomNameNeeded struct{ room uint8 }

func (e *errRoomNameNeeded) Error() string {
	return fmt.Sprintf(codeRoomNameNeeded.format, e.room)
}

// repairRefusal writes a refusal of a repair: an httpError as it is,
// errRoomNameNeeded with its code and room, top-level as before and in
// its params, so that a client can ask for the name.
func repairRefusal(w http.ResponseWriter, err error) error {
	var need *errRoomNameNeeded
	if errors.As(err, &need) {
		he := refuse(http.StatusConflict, codeRoomNameNeeded, need.room).(*httpError)
		body := he.body()
		body["room"] = need.room
		writeJSON(w, he.status, body)
		return nil
	}
	return err
}

// repairView is a repair's preview, its plan the hash over what it
// sends.
func (s *Server) repairView(rt *runtime, a *repairAction) repairPlan {
	snap := rt.client.Snapshot()
	v := repairPlan{Action: a.name, Steps: []repairStep{}, Metadata: a.metadata != nil, Budget: rt.client.Budget(), Notes: a.notes,
		Untested: a.untested, Details: a.details}
	if v.Notes == nil {
		v.Notes = []string{}
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\n", a.name)
	if len(a.bind) > 0 {
		fmt.Fprintf(h, "b %s\n", strings.Join(a.bind, "\x1f"))
	}
	for _, st := range a.steps {
		step := repairStep{What: st.what, Lines: wireLines(st.cmd.Lines)}
		for _, l := range st.cmd.Lines {
			switch l.Type {
			case 's':
				v.Radiograms++
				v.Slots++
				// The members are the snapshot's before the run: a step
				// that comes after one taking a device out of the room
				// (a replacement's out half, then its in half) counts
				// that device too, one slot more than the Cube holds.
				// The count errs on the safe side, deliberately.
				if rc, err := cube.ParseRadioCommand(l.Data); err == nil && rc.Target.Room {
					if n := len(cubeio.ConfigMembers(snap, rc.Target.RoomID, rt.hidden())); n > 1 {
						v.Slots += n - 1
						v.Held += n - 1
					}
				}
			case 'r':
				v.Resets++
			}
		}
		if st.cmd.Target != 0 {
			step.Device = st.cmd.Target.String()
		}
		// The resets the queue's prelude sends before the step, by the
		// engine's own list (AP RadioHealth v1.3, D204-A): the Target's,
		// the flagged members its room lines reach, the flagged devices
		// its direct lines address.
		if n := len(engine.PreludeOf(snap, st.cmd).Resets()); n > 0 {
			step.Reset = true
			v.Resets += n
		}
		if st.cmd.Wakeup {
			step.Room = st.cmd.RoomID
		}
		v.Wakeups += wakeupsOf(st.cmd)
		fmt.Fprintf(h, "%d %v %v %s\n", st.cmd.RoomID, st.cmd.Wakeup, st.cmd.WakeTarget, strings.Join(step.Lines, " "))
		v.Steps = append(v.Steps, step)
	}
	if a.metadata != nil {
		if lines, err := cube.WriteMetadataCommands(a.metadata); err == nil {
			step := repairStep{What: "write the room and device list", Lines: wireLines(lines)}
			fmt.Fprintf(h, "m %s\n", strings.Join(step.Lines, " "))
			v.Steps = append(v.Steps, step)
		}
	}
	// A warning the preview did not show is a change of the repair too.
	if u, ok := a.details["unconfirmed"].([]string); ok {
		fmt.Fprintf(h, "unconfirmed %s\n", strings.Join(u, " "))
	}
	v.Plan = hex.EncodeToString(h.Sum(nil))
	v.DutyCostPct = radioCostEstimate(v.Wakeups, v.Radiograms)
	if err := s.repairRefused(v); err != nil {
		v.Refused = err.Error()
		v.Code, v.Params = codeOf(err)
	}
	return v
}

// wireLines writes protocol lines as they go to the Cube.
func wireLines(lines []cube.Message) []string {
	out := []string{}
	for _, l := range lines {
		out = append(out, l.String())
	}
	return out
}

// repairRefused is the refusal of a run of v now (409), nil where it
// fits the budget the Cube last reported: with its cost the duty cycle
// would reach the queue's hold, or the slots its room radiograms hold
// would leave fewer free than the queue waits for; either would stop it
// halfway (engine.Options.MaxDutyPct, MinFreeSlots).
func (s *Server) repairRefused(v repairPlan) error {
	b := v.Budget
	if v.Radiograms == 0 || b.UpdatedAt.IsZero() {
		return nil
	}
	maxDuty, minFree := s.opts.Queue.MaxDutyPct, s.opts.Queue.MinFreeSlots
	if maxDuty == 0 {
		maxDuty = 95
	}
	if minFree == 0 {
		minFree = 5
	}
	// The refusal counts the radiograms alone, not the preview's
	// DutyCostPct, which errs high with the wakeups: a repair is not
	// refused for a figure nobody measured (AP ServerLeftovers, D6-B).
	cost := float64(v.Radiograms) * radioCostPct
	if float64(b.DutyCyclePct)+cost >= float64(maxDuty) {
		return refuse(http.StatusConflict, codeRepairDutyCycle, b.DutyCyclePct, cost, maxDuty)
	}
	if b.FreeMemorySlots-v.Held < minFree {
		return refuse(http.StatusConflict, codeRepairSlots, b.FreeMemorySlots, v.Held, minFree)
	}
	return nil
}

// runRepair runs a repair whose preview's hash the request names: built
// again, compared, sent command by command until one fails, then its
// metadata; it answers how each step went, the budget, and for
// radiograms that the read-back is pending, for resets the devices
// still flagged.
func (s *Server) runRepair(w http.ResponseWriter, r *http.Request, rt *runtime, build func(*http.Request, *runtime) (*repairAction, error)) error {
	want := r.URL.Query().Get("plan")
	if want == "" {
		return fail(http.StatusBadRequest, "plan required: the hash of the repair's preview (GET %s)", r.URL.Path)
	}
	ctx, cancel := context.WithTimeout(r.Context(), repairRunTimeout)
	defer cancel()
	a, err := build(r, rt)
	if err != nil {
		return repairRefusal(w, err)
	}
	if a.structure {
		unlock, err := s.lockStructureFree(ctx, rt)
		if err != nil {
			return err
		}
		defer unlock()
		// Built again under the lock: another change may have run while
		// this one waited for it.
		if a, err = build(r, rt); err != nil {
			return repairRefusal(w, err)
		}
		if a.details["new_room"] == true {
			if err := s.roomsInStep(ctx, rt); err != nil { // no deleted room's row for the new room
				return err
			}
		}
	}
	// A repair that writes settings (repairResend, repairLifeRestore) waits
	// for the settings' lock, which a settings run holds.
	if a.config {
		unlock, err := s.lockSettingsInTurn(ctx, rt)
		if err != nil {
			return err
		}
		defer unlock()
		// Built again under the lock: a write that ran meanwhile is on
		// its way now.
		if a, err = build(r, rt); err != nil {
			return repairRefusal(w, err)
		}
	}
	v := s.repairView(rt, a)
	if v.Plan != want {
		msg := fmt.Sprintf("the repair changed since its preview (plan %s, now %s); preview it again", want, v.Plan)
		return refuseSaying(http.StatusConflict, msg, codeRepairChanged)
	}
	if v.Refused != "" {
		return s.repairRefused(v)
	}
	if !rt.client.Connected() {
		return refuseSaying(http.StatusServiceUnavailable, "cube not connected", codeCubeNotConnected)
	}
	var was before
	if a.hold != 0 {
		was = s.roomBefore(rt, a.hold, a.device) // before the link half
	}
	var watch *structureWatch
	if v.Radiograms > 0 {
		watch = rt.beginStructure(a.name, a.device, a.rooms...)
	}
	s.log.Info("repair started", append(a.logAttrs(rt), "radiograms", v.Radiograms, "resets", v.Resets, "remote", s.clientIP(r))...)
	answer := map[string]any{"action": a.name}
	var results []repairStepResult
	var failed error
	// changed says that the Cube took a line of the run; left is the
	// predecessor's state after the last step that went through.
	changed, left := false, a.left
	writer := rt.writerOf(ctx)
	var answered []engine.Result // of the steps run, in their order
	for i, st := range a.steps {
		res := writer.Do(ctx, st.cmd)
		answered = append(answered, res)
		if a.hold != 0 && i == len(a.steps)-1 {
			was.hold(rt, cubeio.Reached(st.cmd, res)) // the link half reached the room
		}
		sr := repairStepResult{What: st.what, Lines: len(st.cmd.Lines), Discarded: res.Discarded}
		took := false // the Cube took a line of the step other than an r:
		for j, rep := range res.Replies {
			accepted := rep.Type != 'S'
			if !accepted {
				p, err := cube.ParseSendResult(rep.Data)
				accepted = err == nil && !p.Discarded
			}
			if accepted {
				sr.Accepted++
				// The replies are the lines', in order (engine.Result).
				took = took || j < len(st.cmd.Lines) && st.cmd.Lines[j].Type != 'r'
			}
		}
		changed = changed || sr.Accepted > 0
		// A step that stopped after the Cube took some of its lines has
		// left the predecessor as it leaves it, in part: an unlink half
		// done is an unlinked predecessor still. The r:s of the flagged
		// members, which an unlink half begins with (cubeio.MoveCommands),
		// change no link, and alone leave it as it was.
		if st.leaves != "" && (res.Err == nil || took) {
			left = st.leaves
		}
		if res.Err != nil {
			failed = s.commandError(rt, res, 0)
			sr.failure = asFailure(failed)
		} else if st.done != nil {
			st.done()
		}
		results = append(results, sr)
		if failed != nil {
			break
		}
	}
	if failed == nil && a.metadata != nil {
		failed = s.writeMetadata(ctx, rt, a.metadata)
		sr := repairStepResult{What: "write the room and device list", Lines: 1}
		if failed == nil {
			sr.Accepted, changed = 1, true
			if a.metadataLeaves != "" {
				left = a.metadataLeaves
			}
		} else {
			sr.failure = asFailure(failed)
		}
		results = append(results, sr)
	}
	afterFailed := false
	if failed == nil && a.after != nil {
		failed = a.after(ctx)
		sr := repairStepResult{What: a.afterWhat}
		if failed != nil {
			sr.failure = asFailure(failed)
			afterFailed = true
		}
		results = append(results, sr)
	}
	if v.Radiograms > 0 {
		if a.config {
			for i, res := range answered { // before the follow-up, which waits for it
				rt.recordRepair(a, a.steps[i].cmd, res)
			}
		}
		for _, rf := range a.reread {
			rt.writer().Reread(ctx, rf)
		}
		rt.afterWrite(a.reread...)
		if rt.watchStructure(watch) {
			answer["confirmation"] = "pending"
		}
	}
	answer["steps"], answer["budget"] = results, rt.client.Budget()
	if failed != nil {
		var he *httpError
		status := http.StatusBadGateway
		if errors.As(failed, &he) && !(afterFailed && changed) {
			// The store's refusal after every write of the Cube went
			// through is no refusal of the run: the Cube changed, and
			// the answer says so with 502, the refusal nested (T3).
			status = he.status
		}
		// What the stop left: whether the Cube took any of the run's
		// lines, and where a predecessor is concerned, its state then.
		answer["cube_changed"] = changed
		if left != "" {
			answer["predecessor_left"] = left
		}
		s.log.Warn("repair stopped", append(a.logAttrs(rt), "steps_done", len(results)-1, "steps", len(a.steps), "cube_changed", changed, "error", failed)...)
		// error, code and params, the refusal that stopped it the reason
		total := len(v.Steps)
		if a.after != nil {
			total++ // the store's step, which the preview does not list as lines
		}
		msg := fmt.Sprintf("%s: stopped at step %d of %d: %v", a.name, len(results), total, failed)
		stopped := refuseSaying(status, msg, codeRepairStopped, len(results), total, refusalOf(failed))
		maps.Copy(answer, refusalOf(stopped))
		writeJSON(w, status, answer)
		return nil
	}
	if len(a.resets) > 0 {
		answer["still_flagged"] = s.stillFlagged(ctx, rt, a.resets)
	}
	answer["ok"] = true
	s.log.Info("repair sent", append(a.logAttrs(rt), "steps", len(results))...)
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// recordRepair records what a repair's step sent to its device: held as a
// copy's lines are (noteSent), so that a later configuration write builds
// on it and the follow-up waits for every value of it, and not reported as
// a write of the API is (AP ConfigWrites v1.1, D5-A); the days count as
// written (programs.note) where the whole step was taken.
func (rt *runtime) recordRepair(a *repairAction, cmd engine.Command, res engine.Result) {
	if res.Err == nil && !res.Discarded && len(a.days) > 0 {
		if prog, _, ok := rt.programOf(cmd.Target); ok {
			for d, p := range a.days {
				prog[d] = p
			}
			rt.programs.note(cmd.Target, prog)
		}
	}
	rt.noteSent(takenLines(cmd, res))
}

// takenLines are the lines of cmd the Cube may have taken: those sent,
// but for one it answered discarded; all where the wait ended before the
// command did, their fate unknown.
func takenLines(cmd engine.Command, res engine.Result) []cube.Message {
	if errors.Is(res.Err, context.Canceled) || errors.Is(res.Err, context.DeadlineExceeded) {
		return cmd.Lines
	}
	var out []cube.Message
	for i, l := range cmd.Lines[:min(res.Sent, len(cmd.Lines))] {
		if i < len(res.Replies) {
			if sr, err := cube.ParseSendResult(res.Replies[i].Data); err == nil && sr.Discarded {
				continue
			}
		}
		out = append(out, l)
	}
	return out
}

// unconfirmedConfig reports whether a configuration write to rf was not
// seen taken by its follow-up's last re-read: its write is open and late,
// or its C line never changed (unseen). followedRooms counts neither.
func (rt *runtime) unconfirmedConfig(rf cube.RFAddress) bool {
	c := &rt.confirms
	c.mu.Lock()
	late := slices.ContainsFunc(c.writes, func(w *confirmWrite) bool {
		_, open := w.open[rf]
		return open && w.byConfig && w.late
	})
	c.mu.Unlock()
	f := rt.follow
	if f == nil {
		return late
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	_, unseen := f.unseen[rf]
	return late || unseen
}

// givenUp reports whether rf has an unconfirmed change (unconfirmedConfig)
// and nothing follows it: a newer write is followed, and counts as on its
// way.
func (rt *runtime) givenUp(rf cube.RFAddress) bool {
	if !rt.unconfirmedConfig(rf) {
		return false
	}
	f := rt.follow
	if f == nil {
		return true
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.devices[rf] == nil
}

// logAttrs are the key-value pairs that name a repair in the log: the
// Cube, the action, the device where it has one, the rooms as numbers.
func (a *repairAction) logAttrs(rt *runtime) []any {
	attrs := []any{"cube", rt.cubeSerial(), "action", a.name}
	if a.device != 0 {
		attrs = append(attrs, "device", a.device)
	}
	var rooms []int
	for _, r := range a.rooms {
		if r != 0 {
			rooms = append(rooms, int(r))
		}
	}
	if len(rooms) > 0 {
		attrs = append(attrs, "rooms", rooms)
	}
	return attrs
}

// stillFlagged reads the device list once the resets settled and lists
// those of devices still flagged.
func (s *Server) stillFlagged(ctx context.Context, rt *runtime, devices []cube.RFAddress) []string {
	settle := s.opts.ResetSettle
	if settle <= 0 {
		settle = DefaultResetSettle
	}
	select {
	case <-ctx.Done():
	case <-time.After(settle):
	}
	rt.writer().Do(ctx, engine.Command{Lines: []cube.Message{cube.CmdList}})
	snap := rt.client.Snapshot()
	out := []string{}
	for _, rf := range devices {
		if st, ok := snap.State(rf); ok && st.Error {
			out = append(out, rf.String())
		}
	}
	return out
}

// The repairs.

// buildCubeReset is the reset of every flagged device of the Cube: one
// r: each, at no radio cost (item 1).
func (s *Server) buildCubeReset(r *http.Request, rt *runtime) (*repairAction, error) {
	if rt.client.Snapshot().Metadata() == nil {
		return nil, refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	flagged := cubeio.Flagged(rt.client.Snapshot(), 0, rt.hidden())
	if len(flagged) == 0 {
		return nil, refuse(http.StatusConflict, codeRepairNoneFlagged)
	}
	return resetAction(rt, "reset", flagged, "repair-reset"), nil
}

// buildRoomReset is the reset of the flagged devices of a room, by their
// C lines (item 1).
func (s *Server) buildRoomReset(r *http.Request, rt *runtime) (*repairAction, error) {
	room, _, err := s.visibleRoom(rt, r)
	if err != nil {
		return nil, err
	}
	flagged := cubeio.Flagged(rt.client.Snapshot(), room.ID, rt.hidden())
	if len(flagged) == 0 {
		return nil, refuse(http.StatusConflict, codeRepairRoomUnflagged, room.ID)
	}
	a := resetAction(rt, "reset", flagged, fmt.Sprintf("repair-reset:room:%d", room.ID))
	a.rooms = []uint8{room.ID}
	return a, nil
}

// resetAction is the reset of devices, one command.
func resetAction(rt *runtime, name string, devices []cube.RFAddress, key string) *repairAction {
	var names []string
	for _, rf := range devices {
		names = append(names, rf.String())
	}
	return &repairAction{name: name, resets: devices,
		steps:   []repairCmd{{what: "reset the communication error of " + strings.Join(names, ", "), cmd: cubeio.ResetCommand(key, devices)}},
		details: map[string]any{"devices": names}}
}

// buildMaster names a thermostat of the room its master in the metadata,
// its wall thermostat, else its first radiator thermostat, a dead one
// passed over (cubeio.MasterCandidate, RoomMajority.D9, in place of
// DeviceUnPairingFix.D167), where the metadata's master is no thermostat of the
// room (item 3). An empty room, with no RT or WT by its C lines and the
// metadata alike, hidden devices counted (cubeio.RoomEmpty), gets none,
// 000000, where it names another master (AP FakeGroup v1.2, Block 7),
// the metadata alone, as a move that empties a room writes it. A room
// without a thermostat by its C lines that is at 000000 already, or
// whose metadata still holds an RT or WT, has nothing to name: the
// placement repairs the latter first.
func (s *Server) buildMaster(r *http.Request, rt *runtime) (*repairAction, error) {
	room, md, err := s.visibleRoom(rt, r)
	if err != nil {
		return nil, err
	}
	snap, hidden := rt.client.Snapshot(), rt.hidden()
	if cubeio.MasterValid(snap, room.ID, hidden) {
		return nil, refuse(http.StatusConflict, codeRepairMasterValid, room.ID, room.RFAddress.String())
	}
	next, ok := cubeio.MasterCandidate(snap, room.ID, hidden)
	if !ok {
		if room.RFAddress == 0 || !cubeio.RoomEmpty(snap, md, room.ID, nil) {
			return nil, refuse(http.StatusConflict, codeRepairMasterNone, room.ID)
		}
		next = 0 // an empty room's master: none
	}
	cp := *md
	cp.Rooms = append([]cube.RoomMeta(nil), md.Rooms...)
	for i := range cp.Rooms {
		if cp.Rooms[i].ID == room.ID {
			cp.Rooms[i].RFAddress = next
		}
	}
	return &repairAction{name: "master", metadata: &cp, rooms: []uint8{room.ID}, structure: true,
		details: map[string]any{"room": room.ID, "master": room.RFAddress.String(), "new_master": next.String()}}, nil
}

// roomToLink is a room a re-link may run on: visible, its list and the
// Cube agreeing on its members.
func (s *Server) roomToLink(r *http.Request, rt *runtime) (cube.RoomMeta, error) {
	room, _, err := s.visibleRoom(rt, r)
	if err != nil {
		return room, err
	}
	if off := cubeio.RoomDisagreement(rt.client.Snapshot(), room.ID, rt.hidden()); len(off) > 0 {
		var names []string
		for _, rf := range off {
			names = append(names, rf.String())
		}
		msg := fmt.Sprintf("the Cube and its list disagree on the devices of room %d (%s): place or list them first", room.ID, strings.Join(names, ", "))
		return room, refuseSaying(http.StatusConflict, msg, codeRepairRoomDisagrees, room.ID, names)
	}
	return room, nil
}

// buildRelink is the re-link of a room, adding only (item 4).
func (s *Server) buildRelink(r *http.Request, rt *runtime) (*repairAction, error) {
	room, err := s.roomToLink(r, rt)
	if err != nil {
		return nil, err
	}
	cmds := cubeio.RelinkCommands(rt.client.Snapshot(), room.ID, rt.hidden())
	if len(cmds) < 2 {
		return nil, refuse(http.StatusConflict, codeRepairLinkTooFew, room.ID)
	}
	a := &repairAction{name: "relink", rooms: []uint8{room.ID}, structure: true}
	for _, c := range cmds {
		a.steps = append(a.steps, repairCmd{what: "link " + c.Target.String() + " with its partners in room " + fmt.Sprint(room.ID), cmd: c})
	}
	return a, nil
}

// buildUnlinkRelink is "unlink all and re-link" of a room (Block 12,
// RadioHealth.D163-B): every link removed, then built again.
// It needs structure as well as repair, its preview included.
func (s *Server) buildUnlinkRelink(r *http.Request, rt *runtime) (*repairAction, error) {
	if err := s.require(r, "structure"); err != nil {
		return nil, err
	}
	room, err := s.roomToLink(r, rt)
	if err != nil {
		return nil, err
	}
	cmds := cubeio.UnlinkRelinkCommands(rt.client.Snapshot(), room.ID, rt.hidden())
	links := 0
	for _, c := range cmds {
		if strings.HasPrefix(c.Key, "repair-relink:") {
			links++
		}
	}
	if links < 2 {
		return nil, refuse(http.StatusConflict, codeRepairLinkTooFew, room.ID)
	}
	a := &repairAction{name: "unlink_relink", rooms: []uint8{room.ID}, structure: true, untested: true,
		notes: []string{"not yet run on hardware: every link of the room is removed before it is built again, and a run that stops halfway leaves the room's devices without their partners until it is run again"}}
	for _, c := range cmds {
		what := fmt.Sprintf("link %s with its partners in room %d", c.Target, room.ID)
		if strings.HasPrefix(c.Key, "repair-unlink:") {
			what = fmt.Sprintf("unlink %s from its partners in room %d", c.Target, room.ID)
		}
		a.steps = append(a.steps, repairCmd{what: what, cmd: c})
	}
	return a, nil
}

// repairDevice is the device a device's repair names: visible, no
// virtual wall thermostat, with its C line and its metadata entry, nil
// where it has none.
func (s *Server) repairDevice(r *http.Request, rt *runtime) (*cube.DeviceConfig, *cube.DeviceMeta, *cube.Metadata, error) {
	if _, ok := virtualOf(rt, r.PathValue("rf")); ok {
		return nil, nil, nil, fail(http.StatusBadRequest, "a virtual wall thermostat is no device of the cube; repair its room")
	}
	_, c, err := s.visibleDevice(rt, r)
	if err != nil {
		return nil, nil, nil, err
	}
	if c.Type == cube.DeviceCube {
		return nil, nil, nil, fail(http.StatusBadRequest, "%s is the cube itself", c.RFAddress)
	}
	md := rt.client.Snapshot().Metadata()
	if md == nil {
		return nil, nil, nil, refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	for i := range md.Devices {
		if md.Devices[i].RFAddress == c.RFAddress {
			return c, &md.Devices[i], md, nil
		}
	}
	return c, nil, md, nil
}

// buildResend re-sends a thermostat's configuration, its temperatures
// and the days of its week programme that differ, from its room's by
// their C lines (item 2; cubeio.RoomAgreement). With two or more other
// thermostats it is the one rule of AP RoomMajority's D9 over the room's,
// the device's included, as the report of members that differ decides
// it: what most of them share, else the first of the room's order's,
// those the Cube holds no valid state for passed over. With one other it
// is that one's (AP SetpointModes, D6-B), and the preview names it
// (details, source); such a repair is refused while a configuration
// write to the room is still on its way (followedRooms: a C line
// followed, a programme pending), since the C lines lag one to four
// minutes and both directions, run one after the other, would swap the
// two configurations. For that its run holds the lock of the
// configuration writes, and is built again under it.
func (s *Server) buildResend(r *http.Request, rt *runtime) (*repairAction, error) {
	c, listed, _, err := s.repairDevice(r, rt)
	if err != nil {
		return nil, err
	}
	if !c.Type.IsThermostat() {
		return nil, fail(http.StatusBadRequest, "device %s is a %s and has no configuration to re-send", c.RFAddress, c.Type)
	}
	room := c.RoomID
	if room == 0 {
		return nil, refuse(http.StatusConflict, codeRepairDeviceNoRoom, c.RFAddress.String())
	}
	if listed != nil && listed.RoomID != room {
		return nil, refuse(http.StatusConflict, codeRepairRoomsDiffer, c.RFAddress.String(), room, listed.RoomID)
	}
	snap := rt.client.Snapshot()
	// The writes still on their way count (written), but not for a
	// thermostat that has not shown its last change by the follow-up's
	// last re-read (D3-A), what a repair sent to it included, while no
	// newer write is followed: it counts as its C line shows it.
	config := func(rf cube.RFAddress) *cube.DeviceConfig {
		if rt.givenUp(rf) {
			return snap.Config(rf)
		}
		return rt.written(rf)
	}
	cmds, sent, agree, others, err := cubeio.ResendCommands(snap, c.RFAddress, room, rt.hidden(), config)
	// What would be sent by the C lines alone, which lag what is written.
	byLines, _, _, _, _ := cubeio.ResendCommands(snap, c.RFAddress, room, rt.hidden(), nil)
	var none *cubeio.NoMajorityError
	switch {
	case errors.As(err, &none) && none.Dead == 0:
		return nil, refuseSaying(http.StatusConflict, err.Error(), codeRepairNoOther, none.Room)
	case errors.As(err, &none):
		return nil, refuseSaying(http.StatusConflict, err.Error(), codeRepairNoneValid, none.Room, none.Dead)
	case err != nil:
		return nil, passed(http.StatusBadRequest, err, codeRepairNotResendable, c.RFAddress.String())
	// Of two thermostats either is copied to the other (sent.Source), so
	// that while a write to one is on its way both directions could be run
	// and swap them.
	case sent.Source != 0 && len(cmds)+len(byLines) > 0 && rt.followedRooms(snap)[room]:
		return nil, refuse(http.StatusConflict, codeRepairConfigPending, room)
	case len(cmds) == 0:
		return nil, refuse(http.StatusConflict, codeRepairConfigSame, c.RFAddress.String(), room, agree.Others)
	}
	days := []string{}
	for _, d := range sent.Days {
		days = append(days, d.String())
	}
	a := &repairAction{name: "config", config: true, device: c.RFAddress, rooms: []uint8{room}, reread: []cube.RFAddress{c.RFAddress},
		details: map[string]any{"room": room, "others": others, "thermostats": agree.Others, "temperatures_by": agree.TempsBy, "program_by": agree.ProgramBy(),
			"temperatures": sent.Temperatures, "days": days, "agreed_temperatures": agree.Temps}}
	if sent.Source != 0 {
		a.details["source"] = sent.Source.String()
	}
	if len(sent.Days) > 0 {
		a.days = map[cube.Weekday]cube.DayProgram{}
		for _, d := range sent.Days {
			a.days[d] = agree.Program[d]
		}
	}
	var unconfirmed []string
	for _, d := range cubeio.ConfigMembers(snap, room, rt.hidden()) {
		if d.Type.IsThermostat() && rt.unconfirmedConfig(d.RFAddress) {
			unconfirmed = append(unconfirmed, d.RFAddress.String())
		}
	}
	if len(unconfirmed) > 0 {
		a.details["unconfirmed"] = unconfirmed
	}
	for _, cmd := range cmds {
		what := "temperatures of " + c.RFAddress.String()
		if len(days) > 0 {
			what = "week programme (" + strings.Join(days, ", ") + ") and temperatures of " + c.RFAddress.String()
		}
		a.steps = append(a.steps, repairCmd{what: what, cmd: cmd})
	}
	return a, nil
}

// buildPlace places a device in the room the metadata lists it in, where
// its C line names another room or none: a move from its C line's room,
// cubeio.MoveCommands, or the placement's link half alone from none
// (item 3), planned by planDeviceMove. The metadata stays as it is; the
// room's settings are not copied (item 2 re-sends them). A thermostat's
// run holds the room's state before its steps, as an add does (hold; AP
// RoomMajority, D15-A): a placed device brings its state as an added one.
func (s *Server) buildPlace(r *http.Request, rt *runtime) (*repairAction, error) {
	c, listed, md, err := s.repairDevice(r, rt)
	if err != nil {
		return nil, err
	}
	switch {
	case listed == nil:
		return nil, refuse(http.StatusConflict, codeRepairUnlisted, c.RFAddress.String())
	case listed.RoomID == 0:
		return nil, refuse(http.StatusConflict, codeRepairListNoRoom, c.RFAddress.String())
	case listed.RoomID == c.RoomID:
		return nil, refuse(http.StatusConflict, codeRepairPlacedAlready, c.RFAddress.String(), c.RoomID)
	case c.RoomID == cube.HiddenRoom:
		return nil, refuse(http.StatusConflict, codeRepairHiddenRoom, c.RFAddress.String(), cube.HiddenRoom)
	}
	to := listed.RoomID
	if _, ok := rt.hidden().Room(md, to); !ok {
		return nil, refuse(http.StatusNotFound, codeRoomUnknown, to)
	}
	// The plan half edits a copy that is never written: the repair leaves
	// the metadata as it is.
	cp := *md
	cp.Devices = append([]cube.DeviceMeta(nil), md.Devices...)
	m, err := planDeviceMove(rt.client.Snapshot(), rt.hidden(), &cp, c, c.RoomID, to, nil)
	if err != nil {
		return nil, err
	}
	a := &repairAction{name: "move", device: c.RFAddress, reread: []cube.RFAddress{c.RFAddress}, structure: true,
		details: map[string]any{"from": c.RoomID, "to": to}}
	m.addSteps(a)
	return a, nil
}

// buildList lists a device in the room its C line names, metadata only
// (item 3): its entry moved there, or one made for a device the list
// does not have, named as the request's name says, else by
// defaultDeviceName (RadioHealth.D185). A room the list does not have is made
// with room_name, its master the room's wall thermostat, else its first
// radiator thermostat, a dead one passed over (cubeio.MasterCandidate);
// without the name the request is refused. A room left whose master
// was the device, and a room entered at 000000, have their masters
// settled (cubeio.SettleMasters, the owner's rule of 2026-12-08); the
// other rooms' masters stay: the list and the C lines disagree where
// this repair runs, and a master the list misplaces may still be a
// thermostat of its room by its C line (cubeio.MasterValid).
func (s *Server) buildList(r *http.Request, rt *runtime) (*repairAction, error) {
	c, listed, md, err := s.repairDevice(r, rt)
	if err != nil {
		return nil, err
	}
	to := c.RoomID
	switch {
	case to == 0:
		return nil, refuse(http.StatusConflict, codeRepairDeviceNoRoom, c.RFAddress.String())
	case to == cube.HiddenRoom:
		return nil, refuse(http.StatusConflict, codeRepairHiddenRoom, c.RFAddress.String(), cube.HiddenRoom)
	case listed != nil && listed.RoomID == to:
		return nil, refuse(http.StatusConflict, codeRepairListedAlready, c.RFAddress.String(), to)
	}
	if other, ok := secondWall(md, c.RFAddress, to); ok && c.Type == cube.DeviceWallThermostat {
		return nil, refuse(http.StatusConflict, codeRoomWallTaken, to, other.String())
	}
	cp := *md
	cp.Rooms = append([]cube.RoomMeta(nil), md.Rooms...)
	cp.Devices = append([]cube.DeviceMeta(nil), md.Devices...)
	newRoom := !slices.ContainsFunc(md.Rooms, func(m cube.RoomMeta) bool { return m.ID == to })
	var roomName string
	if newRoom {
		roomName = strings.TrimSpace(r.URL.Query().Get("room_name"))
		if roomName == "" {
			return nil, &errRoomNameNeeded{room: to}
		}
		if err := checkName(roomName); err != nil {
			return nil, err
		}
		master, _ := cubeio.MasterCandidate(rt.client.Snapshot(), to, rt.hidden())
		cp.Rooms = append(cp.Rooms, cube.RoomMeta{ID: to, Name: roomName, RFAddress: master})
	} else if room, ok := rt.hidden().Room(md, to); ok {
		roomName = room.Name
	} else {
		return nil, refuse(http.StatusNotFound, codeRoomUnknown, to)
	}
	details := map[string]any{"to": to, "listed": listed != nil, "new_room": newRoom}
	from := uint8(0)
	if listed != nil {
		from = listed.RoomID
		for i := range cp.Devices {
			if cp.Devices[i].RFAddress == c.RFAddress {
				cp.Devices[i].RoomID = to
			}
		}
		if roomMasterOf(md, from) == c.RFAddress {
			cubeio.SettleMasters(&cp, from) // the master left
		}
	} else {
		name := strings.TrimSpace(r.URL.Query().Get("name"))
		if name != "" {
			if err := checkName(name); err != nil {
				return nil, err
			}
		} else {
			name = defaultDeviceName(roomName, c.Type, roomDeviceNames(md, to))
		}
		cp.Devices = append(cp.Devices, cube.DeviceMeta{Type: c.Type, RFAddress: c.RFAddress, Serial: c.Serial, Name: name, RoomID: to})
		details["name"], details["room_name"], details["type"] = name, roomName, c.Type.String()
	}
	if !newRoom && roomMasterOf(md, to) == 0 {
		cubeio.SettleMasters(&cp, to) // the room entered had none; a new one has its master already
	}
	details["from"] = from
	return &repairAction{name: "list", device: c.RFAddress, metadata: &cp, rooms: []uint8{from, to}, structure: true, details: details}, nil
}

// roomMasterOf is the master md names for room, 0 where it names none or
// does not have the room.
func roomMasterOf(md *cube.Metadata, room uint8) cube.RFAddress {
	for _, r := range md.Rooms {
		if r.ID == room {
			return r.RFAddress
		}
	}
	return 0
}

// deviceTypeWords are the device types' words in a default name, as the
// web UI's English table has them (type.<type>).
var deviceTypeWords = map[cube.DeviceType]string{
	cube.DeviceRadiatorThermostat:     "radiator thermostat",
	cube.DeviceRadiatorThermostatPlus: "radiator thermostat plus",
	cube.DeviceWallThermostat:         "wall thermostat",
	cube.DeviceShutterContact:         "window contact",
	cube.DeviceEcoSwitch:              "eco button",
}

// roomDeviceNames are the names of the devices the metadata lists in a
// room.
func roomDeviceNames(md *cube.Metadata, room uint8) []string {
	var out []string
	for _, d := range md.Devices {
		if d.RoomID == room {
			out = append(out, d.Name)
		}
	}
	return out
}

// defaultDeviceName is the name a device listed into a room (RadioHealth.D185),
// or put into one (RadioHealth.D200-A), gets where the request names none:
// "<room name> <type> <n>", the type in English (deviceTypeWords), n the
// lowest number from 1 that no name of the room's (taken) has in that
// form, which a name matches whatever its case. Where the whole would
// pass maxNameBytes, the room's name is dropped, "<type> <n>", n the
// lowest free in that form: nobody is there to shorten it, as the web
// UI asks its user to (RadioHealth.D201).
func defaultDeviceName(room string, typ cube.DeviceType, taken []string) string {
	word, ok := deviceTypeWords[typ]
	if !ok {
		word = strings.ReplaceAll(typ.String(), "_", " ")
	}
	if room = strings.TrimSpace(room); room != "" {
		prefix := room + " " + word
		if name := prefix + " " + strconv.Itoa(freeNumber(prefix, taken)); len(name) <= maxNameBytes {
			return name
		}
	}
	return word + " " + strconv.Itoa(freeNumber(word, taken))
}

// freeNumber is the lowest number from 1 that no name of taken has in
// the form "<prefix> <n>", whatever its case.
func freeNumber(prefix string, taken []string) int {
	used := map[int]bool{}
	for _, name := range taken {
		name = strings.TrimSpace(name)
		if len(name) <= len(prefix)+1 || !strings.EqualFold(name[:len(prefix)], prefix) || name[len(prefix)] != ' ' {
			continue
		}
		rest := name[len(prefix)+1:]
		if strings.Trim(rest, "0123456789") != "" {
			continue
		}
		if n, err := strconv.Atoi(rest); err == nil && n > 0 {
			used[n] = true
		}
	}
	n := 1
	for used[n] {
		n++
	}
	return n
}
