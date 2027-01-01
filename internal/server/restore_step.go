// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The unit of a run that is a step of a Cube's restore (AP HouseSettings
// v1.16, Block 8): the clock and the portal, the names, one move, one
// device's settings and week programme, or one room's mode and setpoint,
// sent in that order. No command lines are kept: at its turn, after a
// restart and on a retry the planner (internal/backup) runs again for the
// step's part. Nothing left to send is done, else what it gives is sent.
//
// A move is one unit: nothing parts its two halves, the join is sent
// whatever the ceiling says and is not withdrawn, and a move cut off
// cannot be judged, the links not being read: both halves are sent again,
// three tries at most. A move never ends parted without its result saying
// so, by the device's address, and a Retry sends it again.

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// Why a step was skipped or did not come to an end, besides skipChanged
// and skipGone.
const (
	skipMoveFailed = "move_failed" // the device's move did not get through
	skipEnded      = "ended"       // the backup's holiday has ended
	skipSilent     = "silent"      // no member shows a state to compare with
	stepRestart    = "restart"     // sent again after a restart already
	stepSlots      = "slots"       // more memory slots than the Cube has
)

// The phases of a restore's steps: no step begins while one of an earlier
// phase is to be sent, and the clock, the names and the moves go strictly
// one after the other.
const (
	phaseClock = iota
	phaseNames
	phaseMove
	phaseDevice
	phaseState
)

// stepTries is how often a move cut off is sent, and the clock step's NTP
// configuration read without an answer, before the step fails.
const stepTries = 3

// stepData is what a step keeps beside its state: what the plan saw and
// what a judgement needs, after a restart too.
type stepData struct {
	Key string `json:"key"`
	// From is the room a move takes its device out of, as last seen
	// before a half of it was sent.
	From uint8 `json:"from,omitempty"`
	// State and Members are a state step's target and thermostats, Seen
	// what each showed at the plan, and Since that time on the room
	// checks' clock.
	State   *view.State            `json:"state,omitempty"`
	Members []cube.RFAddress       `json:"members,omitempty"`
	Seen    map[string]*view.State `json:"seen,omitempty"`
	// Also is what the devices of the rooms a move of this run takes from
	// and puts into showed at the plan: a member the run moved in that
	// shows one of these was changed by the move.
	Also  []*view.State `json:"also,omitempty"`
	Since time.Time     `json:"since,omitzero"`
	Radio bool          `json:"radio,omitempty"`
	// Begun says that a line of the step may have gone: a names step is
	// then written although the lists agree, and a move sends both halves
	// whatever the C line says. Left says that a move's leave half was
	// accepted and its join is still owed, Linked that both were.
	Begun  bool `json:"begun,omitempty"`
	Left   bool `json:"left,omitempty"`
	Linked bool `json:"linked,omitempty"`
	// Again has a step that was sent and is not shown sent again once its
	// confirmation has run out.
	Again bool `json:"again,omitempty"`
	// SentAt is when the Cube accepted it, Stale that the devices showed
	// it already then; CutAt when it was cut off, while still to be judged.
	SentAt time.Time `json:"sent_at,omitzero"`
	CutAt  time.Time `json:"cut_at,omitzero"`
	Stale  bool      `json:"stale,omitempty"`
	// Resent says that it was sent again after a cut, Restarted after a
	// restart.
	Resent    bool        `json:"resent,omitempty"`
	Restarted bool        `json:"restarted,omitempty"`
	Result    *stepResult `json:"result,omitempty"`
}

// stepUnit is one step of a restore. Its state is guarded by the run's
// mutex; kind, device, room and text do not change.
type stepUnit struct {
	s      *Server
	rt     *runtime
	run    *configRun
	pos    int
	kind   string
	device cube.RFAddress // 0 for a step of no device
	room   uint8
	text   string

	state, why, waitWhy string
	attempts            int
	d                   stepData
	askedAt             time.Time
	reported            bool // its restore_step is out
	// The wait for the store (roomsInStep): the pause between the tries,
	// 0 for none waited, and when the next one is.
	storeEvery time.Duration
	storeNext  time.Time
}

func (u *stepUnit) phase() int {
	switch u.kind {
	case backup.StepNames:
		return phaseNames
	case backup.StepMove:
		return phaseMove
	case backup.StepDevice:
		return phaseDevice
	case backup.StepState:
		return phaseState
	}
	return phaseClock
}

// structural reports whether the step changes names, rooms or links.
func (u *stepUnit) structural() bool { return u.kind == backup.StepNames || u.kind == backup.StepMove }

// fatal reports whether the restore ends with the step: a names step that
// is over and not done (D12-C).
func (u *stepUnit) fatal() bool {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	if u.kind != backup.StepNames || u.pendingLocked() {
		return false
	}
	return u.state != unitConfirmed && u.state != unitSent && u.state != unitSending
}

// pendingLocked reports, under run.mu, whether something of the step is
// still to be sent, or to be judged before it can be.
func (u *stepUnit) pendingLocked() bool {
	return u.state == unitWaiting || !u.d.CutAt.IsZero() || u.state == unitSent && u.d.Again
}

func (u *stepUnit) pending() bool {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	return u.pendingLocked()
}

func (u *stepUnit) confirming() bool {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	return u.state == unitSent || u.state == unitUnconfirmed
}

func (u *stepUnit) wait(why string) {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	u.waitWhy = why
}

// crowded notes nothing: a step is not split.
func (u *stepUnit) crowded(time.Time, bool) {}

func (u *stepUnit) stop() {
	b := u.rt.client.Budget()
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	begun := u.kind == backup.StepMove && (u.d.Begun || u.d.Linked)
	switch {
	case !u.d.CutAt.IsZero():
		u.state, u.d.CutAt = unitUnknown, time.Time{}
		if begun {
			u.partedLocked(b)
		}
	case u.state == unitWaiting && begun:
		u.partedLocked(b)
	case u.state == unitWaiting:
		u.state = unitUnsent
	}
}

// partedLocked ends, under run.mu, a move begun and not through as unknown.
// Where its links are not through, the result says by the device's address
// that it may be linked in neither room.
func (u *stepUnit) partedLocked(b cubelan.Budget) {
	u.state = unitUnknown
	if u.d.Linked {
		return // the list alone is missing
	}
	u.d.Result = &stepResult{Budget: b, Time: time.Now(), failure: asFailure(u.moveRefusal(u.d.From))}
	u.reported = false
}

// moveRefusal is the failure of the move out of room from.
func (u *stepUnit) moveRefusal(from uint8) error {
	return refuse(409, codeRestoreMoveFailed, u.deviceName(), from, u.room)
}

func (u *stepUnit) settle() {
	u.storeOver("the restore ends")
	u.stop()
	b := u.rt.client.Budget()
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	if u.state != unitSending {
		return
	}
	u.state = unitUnknown
	if u.kind == backup.StepMove {
		u.partedLocked(b)
	}
}

func (u *stepUnit) status() unitStatus {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	why := u.why
	if u.state == unitWaiting {
		why = u.waitWhy
	}
	return unitStatus{room: u.room, state: u.state, why: why}
}

// deviceName is the step's device as the API and the log name it.
func (u *stepUnit) deviceName() string {
	if u.device == 0 {
		return ""
	}
	return u.device.String()
}

func (u *stepUnit) view(hidden view.Hidden) (any, bool) {
	if u.device != 0 && hidden[u.device] {
		return nil, false
	}
	st := u.status()
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	v := restoreStep{What: u.text, Kind: u.kind, NoRoom: u.noRoomLocked(), Radio: u.d.Radio, Device: u.deviceName(), State: st.state, Why: st.why, Result: u.d.Result}
	if u.kind == backup.StepMove || u.kind == backup.StepDevice || u.kind == backup.StepState {
		v.Room = u.room
	}
	return v, true
}

// noRoomLocked reports, under run.mu, whether the step is a move that ended
// with its links not through: its leave accepted, or the move cut off.
func (u *stepUnit) noRoomLocked() bool {
	res := u.d.Result
	if u.kind != backup.StepMove || u.d.Linked || !u.d.CutAt.IsZero() || res == nil || res.Code != codeRestoreMoveFailed.name {
		return false
	}
	return u.d.Left || u.state == unitUnknown || u.attempts >= stepTries
}

// kept is nil: a step is kept in a row of its own (keptStep).
func (u *stepUnit) kept() []store.ConfigRunValue { return nil }

// done ends the step in state with its result.
func (u *stepUnit) done(state, why string, f failure) {
	b := u.rt.client.Budget()
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	u.state, u.why = state, why
	u.d.CutAt, u.d.Again = time.Time{}, false
	// A step that was not run has no result.
	if state == unitSkipped {
		return
	}
	u.d.Result = &stepResult{OK: state != unitFailed && state != unitUnknown, Discarded: f.Code == codeCommandDiscarded.name, failure: f, Budget: b, Time: time.Now()}
}

// stepPart is what a step would do now.
type stepPart struct {
	verdict string // partSend, partDone, partSkip or partWait, or partFail
	why     string
	fail    failure
	cmds    []engine.Command // a move's: leave, where it has lines, then join
}

const (
	partSend = "send"
	partDone = "done"
	partSkip = "skip"
	partFail = "fail"
	partWait = "wait"
)

// plan runs the planner over the Cube as it is now, for the step's part,
// false where nothing of it is left. force writes the names although they
// agree; written takes what is on its way for held.
func (u *stepUnit) plan(ntp []string, written, force bool) (backup.Step, bool, error) {
	data := u.run.restore
	opts := data.options.planOptions(u.rt)
	opts.ForceNames = force
	cur := backup.Current{Snapshot: u.rt.client.Snapshot(), NTP: ntp}
	if written {
		cur.Written = u.rt.written
	}
	p, err := backup.NewPlan(data.file, cur, opts)
	if err != nil {
		return backup.Step{}, false, err
	}
	i := slices.IndexFunc(p.Steps, func(st backup.Step) bool { return st.Command.Key == u.d.Key })
	if i < 0 {
		return backup.Step{}, false, nil
	}
	return p.Steps[i], true, nil
}

// listedRoomOf is the room the Cube's list has rf in, 0 for none.
func listedRoomOf(snap *cubelan.Snapshot, rf cube.RFAddress) uint8 {
	if md := snap.Metadata(); md != nil {
		for _, d := range md.Devices {
			if d.RFAddress == rf {
				return d.RoomID
			}
		}
	}
	return 0
}

// moveFailed reports whether the restore's move of rf did not get
// through.
func (u *stepUnit) moveFailed(rf cube.RFAddress) bool {
	for _, x := range u.run.units {
		m, ok := x.(*stepUnit)
		if !ok || m.kind != backup.StepMove || m.device != rf {
			continue
		}
		u.run.mu.Lock()
		failed := m.state == unitFailed || m.state == unitUnsent || m.state == unitSkipped && m.why == skipGone ||
			m.state == unitUnknown && m.d.CutAt.IsZero()
		u.run.mu.Unlock()
		return failed
	}
	return false
}

// movedInto reports whether the run's move of rf into the step's room is
// through: the Cube's list and C line may not say so yet.
func (u *stepUnit) movedInto(rf cube.RFAddress) bool {
	for _, x := range u.run.units {
		m, ok := x.(*stepUnit)
		if !ok || m.kind != backup.StepMove || m.device != rf || m.room != u.room {
			continue
		}
		u.run.mu.Lock()
		through := m.state == unitSent || m.state == unitConfirmed || m.state == unitUnconfirmed
		u.run.mu.Unlock()
		return through
	}
	return false
}

// part is what the step would do now; read asks the Cube for what the
// planner needs beyond the snapshot, as before a send, and without it the
// part is a guess of the cost.
func (u *stepUnit) part(ctx context.Context, read bool) stepPart {
	snap := u.rt.client.Snapshot()
	hidden := u.rt.hidden()
	u.run.mu.Lock()
	d := u.d
	u.run.mu.Unlock()
	if snap.Hello() == nil || snap.Metadata() == nil {
		return stepPart{verdict: partWait, why: whyCube}
	}
	planned := func(ntp []string, force bool) stepPart {
		st, ok, err := u.plan(ntp, true, force)
		switch {
		case err != nil:
			return stepPart{verdict: partFail, fail: badFile(err)}
		case !ok:
			return stepPart{verdict: partDone}
		}
		return stepPart{verdict: partSend, cmds: []engine.Command{st.Command}}
	}
	switch u.kind {
	case backup.StepClock:
		var ntp []string
		if d.Key == "restore:ntp" {
			if !read {
				return stepPart{verdict: partSend}
			}
			var err error
			if ntp, err = u.s.readNTP(ctx, u.rt); err != nil {
				return stepPart{verdict: partWait, why: whyCube, fail: asFailure(err)}
			}
		}
		return planned(ntp, false)
	case backup.StepPortal:
		return planned(nil, false)
	case backup.StepNames:
		return planned(nil, d.Begun)
	case backup.StepMove:
		c := snap.Config(u.device)
		if c == nil || hidden[u.device] {
			return stepPart{verdict: partSkip, why: skipGone}
		}
		if d.Linked {
			return stepPart{verdict: partSend} // the list alone
		}
		from := c.RoomID
		if d.Begun {
			from = d.From
		} else if c.RoomID == u.room {
			if listedRoomOf(snap, u.device) == u.room {
				return stepPart{verdict: partDone}
			}
			return stepPart{verdict: partSend} // the list alone
		}
		out, in := backup.MoveHalves(u.run.restore.file, snap, u.device, from, u.room)
		p := stepPart{verdict: partSend}
		if len(out.Lines) > 0 {
			p.cmds = append(p.cmds, out)
		}
		p.cmds = append(p.cmds, in)
		return p
	case backup.StepDevice:
		if u.moveFailed(u.device) {
			return stepPart{verdict: partSkip, why: skipMoveFailed}
		}
		c := snap.Config(u.device)
		if c == nil || hidden[u.device] || c.RoomID != u.room && listedRoomOf(snap, u.device) != u.room && !u.movedInto(u.device) {
			return stepPart{verdict: partSkip, why: skipGone}
		}
		p := planned(nil, false)
		if p.verdict == partSend {
			// The room the device is to be in, which its own wakeup reaches
			// until its C line names it.
			p.cmds[0].RoomID, p.cmds[0].WakeTarget = u.room, c.RoomID != u.room
		}
		return p
	}
	return u.statePart(snap, hidden, d)
}

// setpointQueued reports whether a setpoint to the room, or to one of
// members, waits in the queue.
func (u *stepUnit) setpointQueued(members []cube.RFAddress) bool {
	return u.rt.queue.Pending(func(c engine.Command) bool {
		if strings.HasPrefix(c.Key, "restore:") {
			return false
		}
		for _, l := range c.Lines {
			if l.Type != 's' {
				continue
			}
			rc, err := cube.ParseRadioCommand(l.Data)
			if err != nil || rc.Command != cube.RFSetTemperature {
				continue
			}
			if rc.Target.Room && u.room != 0 && rc.Target.RoomID == u.room || slices.Contains(members, rc.Target.RFAddress) {
				return true
			}
		}
		return false
	})
}

// statePart is a state step's part, built with the room as it is now. A
// state somebody changed since the plan is left alone: another mode than
// the plan saw, outside auto another setpoint or end, or a change on its
// way (D7-A). What shows the target already is nobody's change, the run's
// own writes among it.
func (u *stepUnit) statePart(snap *cubelan.Snapshot, hidden view.Hidden, d stepData) stepPart {
	var members []cube.RFAddress
	for _, rf := range d.Members {
		c := snap.Config(rf)
		if c == nil || hidden[rf] || u.moveFailed(rf) || u.room != 0 && c.RoomID != u.room && listedRoomOf(snap, rf) != u.room && !u.movedInto(rf) {
			continue
		}
		members = append(members, rf)
	}
	if len(members) == 0 {
		return stepPart{verdict: partSkip, why: skipGone}
	}
	target := d.State
	if target.Mode == cube.ModeVacation && target.Until != nil {
		now := time.Now()
		if wall, ok := u.rt.cubeWall(now); ok {
			now = wall
		}
		if !target.Until.Time(time.Local).After(now) {
			return stepPart{verdict: partSkip, why: skipEnded}
		}
	}
	known := false
	var differs []cube.RFAddress
	changed := false
	for _, rf := range members {
		st, ok := snap.State(rf)
		if !ok || !st.Valid {
			continue
		}
		known = true
		now := view.StateOf(st)
		if backup.SameState(now, target) {
			continue
		}
		differs = append(differs, rf)
		seen := d.Seen[rf.String()]
		// A device this run moved in may show what its old or new room
		// showed, by the move itself; any other change is somebody's.
		if seen != nil && !backup.SameState(now, seen) &&
			!(u.movedInto(rf) && slices.ContainsFunc(d.Also, func(s *view.State) bool { return backup.SameState(now, s) })) {
			changed = true
		}
	}
	switch {
	case !known:
		return stepPart{verdict: partSkip, why: skipSilent}
	case len(differs) == 0:
		return stepPart{verdict: partDone}
	case changed:
		return stepPart{verdict: partSkip, why: skipChanged}
	}
	if u.room != 0 {
		if in, ok := u.rt.intentAfter(u.room, d.Since); ok && !backup.SameState(intentState(in), target) {
			return stepPart{verdict: partSkip, why: skipChanged}
		}
	}
	if u.setpointQueued(members) {
		return stepPart{verdict: partWait, why: whyQueue}
	}
	cmd, err := backup.StateCommand(differs[0], u.room, target)
	if err != nil {
		return stepPart{verdict: partFail, fail: badFile(err)}
	}
	return stepPart{verdict: partSend, cmds: []engine.Command{cmd}}
}

// badFile is a step's failure for a backup the planner refuses.
func badFile(err error) failure {
	return asFailure(refuseSaying(400, "bad backup file: "+err.Error(), codeRestoreFileBad, err.Error()))
}

// intentState is a setpoint of Massimo's as a state.
func intentState(in roomIntent) *view.State {
	temp, until := in.temp, in.until
	return &view.State{Mode: in.mode, Setpoint: &temp, Until: &until}
}

// cost is the estimate of cmds' share of the hour's budget and the memory
// slots their radiograms take.
func (u *stepUnit) cost(cmds []engine.Command) (float64, int) {
	wakeups, radiograms, slots := 0, 0, 0
	snap := u.rt.client.Snapshot()
	for _, cmd := range cmds {
		wakeups += wakeupsOf(cmd)
		radiograms += radioLines(cmd)
		slots += slotsOf(u.rt, snap, cmd)
	}
	if radiograms == 0 {
		return 0, 0
	}
	return radioCostEstimate(wakeups, radiograms), slots
}

// slotsOf is the memory slots cmd's radiograms take: one each, a room's
// one per member.
func slotsOf(rt *runtime, snap *cubelan.Snapshot, cmd engine.Command) int {
	n := 0
	for _, l := range cmd.Lines {
		if l.Type != 's' {
			continue
		}
		n++
		if rc, err := cube.ParseRadioCommand(l.Data); err == nil && rc.Target.Room {
			n += max(len(cubeio.ConfigMembers(snap, rc.Target.RoomID, rt.hidden()))-1, 0)
		}
	}
	return n
}

// stepCeiling is the ceiling of a step of cost: the run's, and for one
// that alone is above it, that the Cube's figure is at most 5 %.
func stepCeiling(cost float64) float64 {
	if cost > runCeilingPct {
		return cost + 5
	}
	return runCeilingPct
}

// askConfig has the Cube give the device's C line again.
func (u *stepUnit) askConfig(now time.Time) {
	u.rt.queue.Enqueue(engine.Command{Lines: []cube.Message{cube.CmdConfig(u.device)}})
	u.run.mu.Lock()
	u.askedAt = now
	u.run.mu.Unlock()
}

// resolve judges a step that was cut off, once the Cube has had time to
// answer: what can be read is compared, the names, a move, the clock and
// the portal are simply sent again.
func (u *stepUnit) resolve(ctx context.Context, now time.Time) {
	times := u.s.opts.run.withDefaults()
	u.run.mu.Lock()
	cutAt, askedAt := u.d.CutAt, u.askedAt
	u.run.mu.Unlock()
	if cutAt.IsZero() || !u.rt.client.Connected() || now.Sub(cutAt) < times.answer {
		return
	}
	snap := u.rt.client.Snapshot()
	unknown := func() {
		u.done(unitUnknown, "", asFailure(cubelan.ErrReplyTimeout))
	}
	switch u.kind {
	case backup.StepDevice, backup.StepState:
		late := cutAt.Add(times.answer)
		read := snap.ListAt().After(late)
		if u.kind == backup.StepDevice {
			read = snap.ConfigAt(u.device).After(late)
		}
		if !read {
			switch {
			case now.Sub(cutAt) >= times.silent:
				unknown()
			case u.kind == backup.StepDevice && (askedAt.IsZero() || now.Sub(askedAt) >= times.answer):
				u.askConfig(now)
			}
			return
		}
		p := u.part(ctx, false)
		switch p.verdict {
		case partWait:
			return
		case partDone:
			u.done(unitConfirmed, "", failure{})
		case partSkip:
			u.done(unitSkipped, p.why, failure{})
		case partFail:
			u.done(unitFailed, p.why, p.fail)
		default:
			u.run.mu.Lock()
			resent := u.d.Resent
			u.run.mu.Unlock()
			if resent {
				unknown()
				return
			}
			u.run.mu.Lock()
			u.state, u.d.Resent, u.d.CutAt = unitWaiting, true, time.Time{}
			u.run.mu.Unlock()
		}
	case backup.StepMove:
		// The C line is read again first: what the Cube took of the move
		// may show in it.
		if !snap.ConfigAt(u.device).After(cutAt) && now.Sub(cutAt) < times.silent {
			if askedAt.IsZero() || now.Sub(askedAt) >= times.answer {
				u.askConfig(now)
			}
			return
		}
		u.listAloneIfNamed()
		u.run.mu.Lock()
		tried, from, linked := u.attempts, u.d.From, u.d.Linked
		u.run.mu.Unlock()
		// The list alone costs the radio nothing, and is written however
		// often the links were tried.
		if tried >= stepTries && !linked {
			u.done(unitFailed, "", asFailure(u.moveRefusal(from)))
			break
		}
		u.run.mu.Lock()
		u.state, u.d.CutAt = unitWaiting, time.Time{}
		u.run.mu.Unlock()
	default:
		u.run.mu.Lock()
		u.state, u.d.CutAt = unitWaiting, time.Time{}
		u.run.mu.Unlock()
	}
	u.run.mu.Lock()
	u.askedAt = time.Time{}
	u.run.mu.Unlock()
}

func (u *stepUnit) next(now time.Time) runNext {
	ctx := u.s.runContext()
	u.resolve(ctx, now)
	u.run.mu.Lock()
	cut, again := !u.d.CutAt.IsZero(), u.state == unitSent && u.d.Again
	u.run.mu.Unlock()
	switch {
	case !u.rt.client.Connected():
		return runNext{blocked: whyCube}
	case cut || again:
		return runNext{blocked: whyReading}
	case u.storeHolds(now):
		return runNext{blocked: whyStore}
	case !u.pending():
		return runNext{}
	}
	p := u.part(ctx, false)
	if p.verdict == partWait {
		return runNext{blocked: p.why}
	}
	n := runNext{ceiling: runCeilingPct, held: u.s.opts.run.withDefaults().held}
	if p.verdict != partSend {
		return n // nothing to send: send settles it
	}
	cost, slots := u.cost(p.cmds)
	if u.kind == backup.StepMove && slots+spareSlots > slotCapacity(u.rt.client.Budget()) {
		return n // send fails it, before its leave
	}
	n.cost, n.slots, n.ceiling = cost, slots, stepCeiling(cost)
	return n
}

// asked is who the step's commands are asked by.
func (u *stepUnit) asked() any { return askedVia(u.run.starter(), viaRestore) }

// heldBack is why a send goes nowhere although it was due: the Cube is
// gone, or the budget does not let it by.
func (u *stepUnit) heldBack() string {
	if !u.rt.client.Connected() {
		return whyCube
	}
	return whyBudget
}

func (u *stepUnit) send(ctx, after context.Context, gate func(runNext) bool, hooks runHooks) runSent {
	// A judgement in next may have ended the step: nothing of it goes then.
	if !u.pending() {
		return runSent{}
	}
	p := u.part(ctx, true)
	switch p.verdict {
	case partDone:
		u.done(unitConfirmed, "", failure{})
		return runSent{}
	case partSkip:
		u.done(unitSkipped, p.why, failure{})
		return runSent{}
	case partFail:
		u.done(unitFailed, p.why, p.fail)
		return runSent{}
	case partWait:
		// A clock step's read that got no answer from a Cube that is
		// connected: after a few the step fails, and the restore goes on.
		if u.kind == backup.StepClock && p.fail.Error != "" && u.rt.client.Connected() {
			u.run.mu.Lock()
			u.attempts++
			tried := u.attempts
			u.run.mu.Unlock()
			if tried >= stepTries {
				u.done(unitFailed, "", p.fail)
				return runSent{}
			}
			return runSent{held: p.why, unanswered: true}
		}
		return runSent{held: p.why}
	}
	cost, slots := u.cost(p.cmds)
	next := runNext{cost: cost, slots: slots, ceiling: stepCeiling(cost), held: u.s.opts.run.withDefaults().held}
	if u.kind == backup.StepMove && cost > 0 && slots+spareSlots > slotCapacity(u.rt.client.Budget()) {
		u.done(unitFailed, stepSlots, asFailure(refuse(409, codeRestoreMoveSlots, u.deviceName(), slots)))
		return runSent{}
	}
	wanted := func() bool {
		if !gate(next) {
			return false
		}
		// A setpoint of somebody's taken while the command waited.
		if u.kind == backup.StepState && u.room != 0 {
			u.run.mu.Lock()
			since, target := u.d.Since, u.d.State
			u.run.mu.Unlock()
			if in, ok := u.rt.intentAfter(u.room, since); ok && !backup.SameState(intentState(in), target) {
				return false
			}
		}
		return true
	}
	if cost > 0 && !wanted() {
		return runSent{held: u.heldBack()}
	}
	u.run.mu.Lock()
	was := u.d
	u.state = unitSending
	u.attempts++
	// Kept before anything is queued: a restart finds that a line may have
	// gone.
	u.d.Begun = true
	if u.kind == backup.StepMove && !was.Begun && !was.Linked {
		if c := u.rt.client.Snapshot().Config(u.device); c != nil {
			u.d.From = c.RoomID
		}
	}
	// The C line names the room already: the links are there, and the list
	// alone is to be written.
	if u.kind == backup.StepMove && len(p.cmds) == 0 {
		u.d.Linked = true
	}
	u.run.mu.Unlock()
	// nothing went: the step is as before.
	back := func(why string) runSent {
		u.run.mu.Lock()
		u.state, u.d = unitWaiting, was
		u.attempts--
		u.run.mu.Unlock()
		return runSent{held: why}
	}
	if err := hooks.sending(); err != nil {
		return back(whyStore)
	}
	var sent runSent
	switch u.kind {
	case backup.StepMove:
		sent = u.sendMove(ctx, after, p, wanted, hooks, back, was.Begun || was.Linked)
	case backup.StepDevice, backup.StepState:
		sent = u.sendRadio(ctx, after, p.cmds[0], wanted, hooks, back)
	default:
		sent = u.sendPlain(after, p.cmds[0], back)
	}
	hooks.replied()
	return sent
}

// sendOutcome is how a radio command of a step went.
type sendOutcome struct {
	held       string // nothing went, the run waits for why
	unanswered bool
	discarded  error // the Cube refused a line of it
	cut        bool  // a line went unanswered
	cost       float64
}

// outcomeOf judges res, the result of cmd, sent with withdraw.
func (u *stepUnit) outcomeOf(cmd engine.Command, res engine.Result, withdraw context.Context) sendOutcome {
	wakeups := float64(wakeupsOf(cmd)) * wakeupCostPct
	if res.Sent == 0 {
		switch {
		case errors.Is(res.Err, engine.ErrDiscarded):
			return sendOutcome{discarded: res.Err, cost: wakeups}
		case errors.Is(res.Err, engine.ErrUnwanted), errors.Is(res.Err, context.Canceled):
			return sendOutcome{held: u.heldBack()}
		case errors.Is(res.Err, context.DeadlineExceeded) && withdraw != nil && withdraw.Err() != nil:
			return sendOutcome{held: whyQueue}
		}
		o := sendOutcome{held: whyCube, unanswered: true}
		if !errors.Is(res.Err, cubelan.ErrNotConnected) {
			o.cost = wakeups // the wakeup may have gone
		}
		return o
	}
	n := radioLines(engine.Command{Lines: cmd.Lines[:min(res.Sent, len(cmd.Lines))]})
	o := sendOutcome{cost: wakeups + radioCostPct*float64(n)}
	if res.Retried {
		o.cost += radioCostPct
	}
	for i := range min(len(res.Replies), len(cmd.Lines)) {
		if cmd.Lines[i].Type != 's' {
			continue
		}
		if sr, err := cube.ParseSendResult(res.Replies[i].Data); err == nil && sr.Discarded {
			o.discarded = engine.ErrDiscarded
		}
	}
	switch {
	case errors.Is(res.Err, engine.ErrDiscarded):
		o.discarded = res.Err
	case o.discarded == nil && len(res.Replies) < len(cmd.Lines):
		o.cut, o.unanswered = true, true
	}
	return o
}

// sendRadio sends a device's settings or a room's state, one command.
func (u *stepUnit) sendRadio(ctx, after context.Context, cmd engine.Command, wanted func() bool, hooks runHooks, back func(string) runSent) runSent {
	rt := u.rt
	snap := rt.client.Snapshot()
	var before *cube.DeviceConfig
	stale := false
	if u.kind == backup.StepDevice {
		before = snap.Config(u.device)
		_, open, err := u.plan(nil, false, false)
		stale = err == nil && !open
	}
	cmd.Asked, cmd.Priority, cmd.Wanted, cmd.Quiet = u.asked(), engine.PriorityLow, wanted, hooks.quiet
	withdraw, cancel := context.WithTimeout(ctx, u.s.opts.run.withDefaults().held)
	defer cancel()
	res := rt.sendWrite(withdraw, cmd)
	o := u.outcomeOf(cmd, res, withdraw)
	switch {
	case o.held != "":
		sent := back(o.held)
		sent.cost, sent.unanswered = o.cost, o.unanswered
		return sent
	case o.discarded != nil:
		u.done(unitFailed, "", asFailure(o.discarded))
		u.followPart(after, cmd, res, before)
	case o.cut:
		u.run.mu.Lock()
		u.state, u.d.CutAt = unitUnknown, time.Now()
		u.run.mu.Unlock()
		u.followPart(after, cmd, res, before)
	default:
		u.accepted(stale)
		u.follow(after, cmd, before, true)
		u.judge()
	}
	return runSent{cost: o.cost, unanswered: o.unanswered}
}

// followPart follows up the lines the Cube accepted of a command whose
// later ones it discarded or did not answer: a next write is built on them.
func (u *stepUnit) followPart(ctx context.Context, cmd engine.Command, res engine.Result, before *cube.DeviceConfig) {
	n := 0
	for i := range min(len(res.Replies), len(cmd.Lines)) {
		if sr, err := cube.ParseSendResult(res.Replies[i].Data); err == nil && sr.Discarded {
			break
		}
		n++
	}
	if n == 0 || u.kind != backup.StepDevice {
		return
	}
	cmd.Lines = cmd.Lines[:n]
	u.follow(ctx, cmd, before, false)
}

// accepted notes that the Cube took the step.
func (u *stepUnit) accepted(stale bool) {
	b := u.rt.client.Budget()
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	now := time.Now()
	u.state, u.why = unitSent, ""
	u.d.SentAt, u.d.Stale, u.d.CutAt, u.d.Again = now, stale, time.Time{}, false
	u.d.Result = &stepResult{OK: true, Budget: b, Time: now}
}

// follow follows up and starts to confirm what the Cube accepted of cmd, as
// the API does for a write. whole says that every line of the step's went:
// only then the backup's week programme counts as the device's.
func (u *stepUnit) follow(ctx context.Context, cmd engine.Command, before *cube.DeviceConfig, whole bool) {
	rt := u.rt
	if u.kind == backup.StepState {
		u.run.mu.Lock()
		st := u.d.State
		u.run.mu.Unlock()
		temp := 0.0
		if st.Setpoint != nil && st.Mode != cube.ModeAuto {
			temp = *st.Setpoint
		}
		var until cube.Until
		if st.Until != nil && st.Mode == cube.ModeVacation {
			until = *st.Until
		}
		// The room's intended state for the room checks: the restore's
		// setpoint is Massimo's own.
		rt.intend(u.room, st.Mode, temp, until, u.s.roomNow())
		rt.afterWrite()
		return
	}
	rt.afterWrite(u.device)
	days, display := false, false
	for _, l := range cmd.Lines {
		if rc, err := cube.ParseRadioCommand(l.Data); err == nil {
			days = days || rc.Command == cube.RFSetWeekProgram
			display = display || rc.Command == cube.RFSetDisplayMode
		}
	}
	want, _ := u.run.restore.file.Device(u.device)
	if days && whole {
		if prog, _, ok := rt.programOf(u.device); ok {
			var w cube.WeekProgram
			switch {
			case want.Thermostat != nil:
				w = want.Thermostat.WeekProgram
			case want.Wall != nil:
				w = want.Wall.WeekProgram
			}
			for d := range w {
				if len(w[d]) > 0 {
					prog[d] = w[d]
				}
			}
			rt.programs.note(u.device, prog)
			rt.follow.rouse()
		}
	}
	reading, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	rt.writerOf(reading).Reread(reading, u.device)
	rt.configConfirm(ctx, u.device, cmd.Lines, roomTarget(u.room), u.room, before)
	if display && want.Wall != nil && want.Wall.DisplayActual != nil {
		rt.beginConfirm(&confirmWrite{what: writeDisplay, target: "device:" + u.device.String(), source: "api", command: commandOf(ctx),
			want: map[string]any{fieldDisplay: *want.Wall.DisplayActual}}, []cube.RFAddress{u.device})
	}
}

// sendPlain sends a step without radio: the names, the clock, the portal.
func (u *stepUnit) sendPlain(after context.Context, cmd engine.Command, back func(string) runSent) runSent {
	// The names may make a room, so the store's rows of rooms are first in
	// step with the Cube's list (vwt.go, roomsInStep): no new room takes
	// over a deleted one's row, and with it its apartments. A store that
	// does not answer makes the step wait, with nothing written.
	if u.kind == backup.StepNames && u.roomsInStep(after, true) != nil {
		return back(whyStore)
	}
	err := u.write(after, cmd)
	switch {
	case err == nil:
		u.accepted(false)
		u.run.mu.Lock()
		u.state = unitConfirmed
		u.run.mu.Unlock()
		return runSent{}
	case transportError(err):
		// Written again: a list may take several lines, and some may have
		// arrived.
		u.run.mu.Lock()
		u.state = unitWaiting
		u.run.mu.Unlock()
		return runSent{held: whyCube, unanswered: true}
	}
	u.done(unitFailed, "", asFailure(err))
	return runSent{}
}

// storeWaitTicks is how many ticks of a run the pause between two tries of
// the store grows to: 30 s.
const storeWaitTicks = 30

// roomsInStep is the server's, within a minute. Where the step waits at its
// error (waits), the tries are further apart each time (storeHolds), and the
// log says the wait once as it begins and once as it ends.
func (u *stepUnit) roomsInStep(after context.Context, waits bool) error {
	ctx, cancel := context.WithTimeout(after, time.Minute)
	defer cancel()
	err := u.s.roomsInStepUnsaid(ctx, u.rt)
	switch {
	case err == nil:
		u.storeOver("the store answers again")
	case !waits:
		u.s.log.Error("restore: rooms not kept in step with the cube", "cube", u.rt.cubeSerial(), "id", u.run.id, "step", u.pos+1, "error", err)
	default:
		tick := u.s.opts.run.withDefaults().tick
		u.run.mu.Lock()
		first := u.storeEvery == 0
		u.storeEvery = min(max(2*u.storeEvery, tick), storeWaitTicks*tick)
		u.storeNext = time.Now().Add(u.storeEvery)
		u.run.mu.Unlock()
		if first {
			u.s.log.Error("restore: rooms not kept in step with the cube; the step waits for the store", "cube", u.rt.cubeSerial(), "id", u.run.id, "step", u.pos+1, "error", err)
		}
	}
	return err
}

// storeHolds reports whether the step's next try of the store is not due.
func (u *stepUnit) storeHolds(now time.Time) bool {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	return now.Before(u.storeNext)
}

// storeOver ends a wait for the store, and says why, where there was one.
func (u *stepUnit) storeOver(why string) {
	u.run.mu.Lock()
	waited := u.storeEvery != 0
	u.storeEvery, u.storeNext = 0, time.Time{}
	u.run.mu.Unlock()
	if waited {
		u.s.log.Info("restore: the wait for the store is over", "cube", u.rt.cubeSerial(), "id", u.run.id, "step", u.pos+1, "why", why)
	}
}

// write sends a command without radio and mirrors a metadata write.
func (u *stepUnit) write(after context.Context, cmd engine.Command) error {
	w := u.rt.writerOf(after)
	w.Asked = u.asked()
	ctx, cancel := context.WithTimeout(after, u.s.opts.run.withDefaults().held)
	defer cancel()
	cmd.Asked, cmd.Priority = w.Asked, engine.PriorityLow
	return w.Do(ctx, cmd).Err
}

// transportError reports whether err says that the Cube did not answer,
// not that it refused.
func transportError(err error) bool {
	return errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, cubelan.ErrNotConnected) || errors.Is(err, cubelan.ErrReplyTimeout) || errors.Is(err, cubelan.ErrBusy) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || errors.Is(err, engine.ErrSuperseded)
}

// tookRadio reports whether the Cube accepted a radiogram of cmd.
func tookRadio(cmd engine.Command, res engine.Result) bool {
	for i := range min(len(res.Replies), len(cmd.Lines)) {
		if cmd.Lines[i].Type != 's' {
			continue
		}
		if sr, err := cube.ParseSendResult(res.Replies[i].Data); err == nil && !sr.Discarded {
			return true
		}
	}
	return false
}

// sendMove sends a move: the leave half, the join, then the list with the
// device in its new room. Once the leave was accepted the join goes
// whatever happens to the run: it waits in the queue, past an abort and
// the ceiling.
func (u *stepUnit) sendMove(ctx, after context.Context, p stepPart, wanted func() bool, hooks runHooks, back func(string) runSent, begun bool) runSent {
	rt := u.rt
	var cost float64
	// failed ends the move as failed: the Cube refused a line of it.
	failed := func() {
		c := rt.client.Snapshot().Config(u.device)
		u.run.mu.Lock()
		from := u.d.From
		// A try before this one may have taken the device out already,
		// which its C line shows.
		if c != nil && c.RoomID != from && c.RoomID != u.room {
			u.d.Left = true
		}
		u.run.mu.Unlock()
		u.done(unitFailed, "", asFailure(u.moveRefusal(from)))
		// For a Retry to leave the room the device is then in.
		u.askConfig(time.Now())
	}
	// parted leaves the move to be sent again, both halves.
	parted := func() {
		u.run.mu.Lock()
		u.state, u.d.CutAt = unitUnknown, time.Now()
		u.run.mu.Unlock()
	}
	// The list written below may make a room, as the names may, so the
	// store's rows are brought in step here, while nothing of the move has
	// gone: after the join nothing may depend on the store until the list
	// is written, or a device would stay listed in the room it left, and
	// with it in that room's apartment. A move begun before this send,
	// one whose leave was cut off too, waits.
	if err := u.roomsInStep(after, begun); err != nil {
		if begun {
			return back(whyStore)
		}
		u.done(unitFailed, "", asFailure(err))
		return runSent{}
	}
	// unlisted ends a move that failed after its join: the C line, which
	// names the room the device is in, is asked for again.
	unlisted := func(f failure) runSent {
		u.done(unitFailed, "", f)
		u.askConfig(time.Now())
		rt.afterWrite(u.device)
		return runSent{cost: cost}
	}
	u.run.mu.Lock()
	linked, leftOnly := u.d.Linked, false
	u.run.mu.Unlock()
	var watch *structureWatch
	if len(p.cmds) > 0 && !linked {
		in := p.cmds[len(p.cmds)-1]
		var held before
		if c := rt.client.Snapshot().Config(u.device); c != nil && c.Type.IsThermostat() {
			held = u.s.roomBefore(rt, u.room, u.device)
		}
		u.run.mu.Lock()
		from := u.d.From
		u.run.mu.Unlock()
		watch = rt.beginStructure("move", u.device, from, u.room)
		if len(p.cmds) > 1 {
			out := p.cmds[0]
			out.Asked, out.Wanted, out.Quiet = u.asked(), wanted, hooks.quiet
			withdraw, cancel := context.WithTimeout(ctx, u.s.opts.run.withDefaults().held)
			defer cancel()
			res := rt.sendWrite(withdraw, out)
			o := u.outcomeOf(out, res, withdraw)
			cost = o.cost
			// A line of the leave taken: the device is out of its room.
			if o.discarded != nil && tookRadio(out, res) {
				u.run.mu.Lock()
				u.d.Left = true
				u.run.mu.Unlock()
			}
			switch {
			case o.held != "":
				sent := back(o.held)
				sent.cost, sent.unanswered = o.cost, o.unanswered
				return sent
			case o.discarded != nil:
				failed()
				return runSent{cost: cost}
			case o.cut:
				parted()
				return runSent{cost: cost, unanswered: true}
			}
			u.run.mu.Lock()
			u.d.Left = true
			u.run.mu.Unlock()
			_ = u.s.saveRun(rt, u.run, false)
			leftOnly = true
			u.s.reached("left")
		}
		in.Asked, in.Wanted, in.Quiet = u.asked(), nil, hooks.quiet
		if len(p.cmds) == 1 {
			in.Wanted = wanted
		}
		res := rt.sendWrite(after, in)
		held.hold(rt, cubeio.Reached(in, res))
		o := u.outcomeOf(in, res, nil)
		cost += o.cost
		switch {
		case o.held != "" && !leftOnly && !o.unanswered:
			sent := back(o.held)
			sent.cost = cost
			return sent
		case o.discarded != nil:
			failed()
			return runSent{cost: cost}
		case o.held != "" || o.cut:
			parted()
			return runSent{cost: cost, unanswered: true}
		}
		u.run.mu.Lock()
		u.d.Linked, u.d.Left = true, false
		u.run.mu.Unlock()
		rt.watchStructure(watch)
		_ = u.s.saveRun(rt, u.run, false)
	}
	// The list with the device in its new room, its masters settled.
	snap := rt.client.Snapshot()
	if md, changed := backup.MovedList(u.run.restore.file, snap.Metadata(), u.device, u.room); changed {
		cmd, err := cubeio.MetadataCommand(md)
		if err != nil {
			return unlisted(asFailure(passed(400, err, codeMetadataNotWritten)))
		}
		cmd.Key = "restore:list:" + u.deviceName()
		if err := u.write(after, cmd); err != nil {
			if !transportError(err) {
				return unlisted(asFailure(err))
			}
			u.run.mu.Lock()
			u.state = unitWaiting
			u.run.mu.Unlock()
			return runSent{cost: cost, held: whyCube, unanswered: true}
		}
	}
	u.accepted(false)
	reading, cancel := context.WithTimeout(after, time.Minute)
	defer cancel()
	rt.writerOf(reading).Reread(reading, u.device)
	rt.afterWrite(u.device) // the C line names the new room once the device acknowledged
	u.judge()
	return runSent{cost: cost}
}

// owedLocked reports, under run.mu, whether the step is a move an abort
// still has to finish: this run sent something of it, and it is neither
// through nor over. A move that failed is owed nothing.
func (u *stepUnit) owedLocked() bool {
	open := u.state == unitWaiting || u.state == unitSending || u.state == unitUnknown && !u.d.CutAt.IsZero()
	return u.kind == backup.StepMove && open && (u.d.Begun || u.d.Linked) && u.attempts > 0
}

// finish completes, after an abort, a move whose leave was accepted and
// whose join or list did not get through: an abort does not part a move.
// It reports whether it sent anything. The caller holds the Cube's locks;
// after ends with the time the finishing has, which what the queue holds
// is withdrawn at.
func (u *stepUnit) finish(after context.Context) bool {
	u.run.mu.Lock()
	owed := u.owedLocked()
	u.run.mu.Unlock()
	if !owed || u.storeHolds(time.Now()) || !u.rt.client.Connected() || !u.readAfterCut(time.Now()) {
		return false
	}
	u.listAloneIfNamed()
	u.run.mu.Lock()
	left := u.d.Left
	u.run.mu.Unlock()
	p := u.part(after, true)
	if p.verdict != partSend {
		return false
	}
	if left && len(p.cmds) > 1 {
		p.cmds = p.cmds[len(p.cmds)-1:] // the join alone
	}
	u.run.mu.Lock()
	u.state, u.d.CutAt = unitSending, time.Time{}
	u.attempts++
	u.run.mu.Unlock()
	always := func() bool { return true }
	if len(p.cmds) == 0 {
		u.run.mu.Lock()
		u.d.Linked = true
		u.run.mu.Unlock()
	}
	sent := u.sendMove(after, after, p, always, runHooks{}, func(why string) runSent {
		// Nothing went: the move is owed as before.
		u.run.mu.Lock()
		u.state = unitWaiting
		u.attempts--
		u.run.mu.Unlock()
		return runSent{held: why}
	}, true)
	return sent.held == ""
}

// readAfterCut reports whether a move cut off may be gone on with: its C
// line was read since, or the Cube stayed silent about it. It asks for the
// line meanwhile.
func (u *stepUnit) readAfterCut(now time.Time) bool {
	times := u.s.opts.run.withDefaults()
	u.run.mu.Lock()
	cutAt, askedAt := u.d.CutAt, u.askedAt
	u.run.mu.Unlock()
	if cutAt.IsZero() || u.rt.client.Snapshot().ConfigAt(u.device).After(cutAt) || now.Sub(cutAt) >= times.silent {
		return true
	}
	if askedAt.IsZero() || now.Sub(askedAt) >= times.answer {
		u.askConfig(now)
	}
	return false
}

// listAloneIfNamed leaves a move cut off with the room list alone to
// write, where the C line read since names the new room: the Cube took the
// join's last line, so the links are through.
func (u *stepUnit) listAloneIfNamed() {
	snap := u.rt.client.Snapshot()
	c := snap.Config(u.device)
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	if u.d.CutAt.IsZero() || c == nil || c.RoomID != u.room || !snap.ConfigAt(u.device).After(u.d.CutAt) {
		return
	}
	u.d.Linked, u.d.Left = true, false
}

// judge turns a step sent into confirmed once the devices show it, and into
// unconfirmed once its time has run out; one to be sent again then waits.
func (u *stepUnit) judge() {
	times := u.s.opts.run.withDefaults()
	u.run.mu.Lock()
	state, d, askedAt := u.state, u.d, u.askedAt
	u.run.mu.Unlock()
	if state != unitSent && state != unitUnconfirmed {
		return
	}
	snap := u.rt.client.Snapshot()
	if snap.Hello() == nil || snap.Metadata() == nil {
		return
	}
	now := time.Now()
	since := now.Sub(d.SentAt)
	shown, expired := false, since >= times.confirm
	switch u.kind {
	case backup.StepMove:
		c := snap.Config(u.device)
		shown = c != nil && c.RoomID == u.room
	case backup.StepDevice:
		fresh := !d.Stale || snap.ConfigAt(u.device).After(d.SentAt.Add(times.answer))
		if !fresh && since >= times.answer && askedAt.IsZero() {
			u.rt.queue.Enqueue(engine.Command{Lines: []cube.Message{cube.CmdConfig(u.device)}})
			u.run.mu.Lock()
			u.askedAt = now
			u.run.mu.Unlock()
		}
		_, open, err := u.plan(nil, false, false)
		shown = fresh && err == nil && !open && snap.Config(u.device) != nil
		pending, _, _ := u.rt.onWay(u.device)
		expired = expired || fresh && since >= times.answer && len(pending) == 0 && snap.ConfigAt(u.device).After(d.SentAt.Add(times.answer))
	case backup.StepState:
		if snap.ListAt().After(d.SentAt) {
			shown = true
			for _, rf := range d.Members {
				if st, ok := snap.State(rf); ok && st.Valid && !u.moveFailed(rf) && !backup.SameState(view.StateOf(st), d.State) {
					shown = false
				}
			}
		}
	default:
		shown = true
	}
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	if u.state != state {
		return
	}
	switch {
	case shown:
		u.state, u.why, u.d.Again = unitConfirmed, "", false
	case expired && u.d.Again:
		u.state, u.d.Again, u.d.Result, u.reported = unitWaiting, false, nil, false
		if u.kind == backup.StepMove {
			u.d.Linked = false // the C line does not name the room: both halves
		}
	case expired:
		u.state = unitUnconfirmed
	}
}

// resume judges, after a restart, what of the step was on its way: what
// can be read is compared with what the Cube shows now, a move, the names,
// the clock and the portal are sent again. A move or a device's step is
// given up where it was on its way at a second restart too; what only
// waits stays waiting.
func (u *stepUnit) resume(readAt time.Time) {
	times := u.s.opts.run.withDefaults()
	u.judgeRead()
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	switch {
	case u.state == unitSending || u.state == unitSent || u.state == unitUnknown && !u.d.CutAt.IsZero():
	default:
		return
	}
	again := u.kind == backup.StepNames || u.kind == backup.StepClock || u.kind == backup.StepPortal
	if u.d.Restarted && !again {
		if u.state == unitSent {
			u.state, u.d.Again = unitUnconfirmed, false
			return
		}
		u.why, u.d.CutAt = stepRestart, time.Time{}
		if u.kind == backup.StepMove {
			u.partedLocked(u.rt.client.Budget())
			return
		}
		u.state, u.d.Result = unitUnknown, &stepResult{Time: time.Now(), failure: asFailure(cubelan.ErrReplyTimeout)}
		return
	}
	u.d.Restarted, u.d.Resent = true, false
	u.d.Result, u.reported = nil, false
	u.state, u.d.CutAt = unitUnknown, readAt.Add(-times.answer)
}

// judgeRead confirms a step sent before a restart that the Cube shows.
func (u *stepUnit) judgeRead() {
	u.run.mu.Lock()
	state := u.state
	u.run.mu.Unlock()
	if state == unitSent {
		u.judge()
	}
}
