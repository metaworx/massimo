// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The settings run (AP HouseSettings v1.4, Block 2): per Cube one run on
// the server, an ordered list of units (runUnit) that one goroutine sends
// one command at a time. A unit says what it would send and what that
// costs, sends it, and is judged by what the devices show; here a unit is
// a room's changes (config_run_room.go). Waiting, abort, events and
// progress are the run's, whatever a unit is.
//
// The run waits, outside the Cube's locks, while the Cube is gone, the
// queue holds its radio commands, the ceiling or the free slots do not
// allow the next command, or a member of the next room fell silent. It
// takes lockStructure and lockConfig only while one command is built and
// sent. It ends by itself once it has sent nothing for two hours, with its
// Cube, or where its starter may not send any more; of a starter limited to
// apartments it sends the rooms they hold now, and no other. A run of a Cube with a
// row in the store is kept there (config_run_store.go) and goes on after a
// restart (config_run_resume.go); one held in memory ends with the server.

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// The states of a run, as GET /config/run shows them.
const (
	runNone        = "none"
	runRunning     = "running"
	runWaiting     = "waiting"
	runDone        = "done"
	runAborted     = "aborted"
	runInterrupted = "interrupted"
)

// The lines of a run's log that are no state of it.
const (
	runPaused  = "paused"
	runResumed = "resumed"
)

// Why a run or a unit waits, or why a run was interrupted.
const (
	whyCube    = "cube"    // the Cube is not connected or does not answer
	whyBudget  = "budget"  // the ceiling, the free slots or the queue's hold
	whyQueue   = "queue"   // other commands held the queue
	whyReading = "reading" // a command cut off waits for the device to be read
	whySilent  = "silent"  // a member of the room fell silent
	whyIdle    = "idle"    // nothing sent for too long
	whyStopped = "stopped" // the server stopped or the Cube was removed
	whyRestart = "restart" // the server started again
	whyAway    = "away"    // the server was away too long
	whyStarter = "starter" // the user or the key may not send any more
	whyUpdate  = "update"  // a software update has its turn
	whyStore   = "store"   // the store did not take the run
	whyTurn    = "turn"    // another Cube has its turn
	whyStuck   = "stuck"   // the Cube sends nothing on of what it takes
	whyScope   = "scope"   // the room is none of the starter's apartments' now
)

// runKindSend is the kind of a run of settings sent.
const runKindSend = "send"

// runTimes are the run's waits and limits, each with its default; a test
// sets its own (Options.run).
type runTimes struct {
	// starter is how often at most a run that waits reads again the
	// apartments of a starter limited to them.
	starter time.Duration
	// tick is how often a waiting run, and a run whose devices are not all
	// judged yet, looks again.
	tick time.Duration
	// held is how long a command may wait in the queue before it is
	// withdrawn.
	held time.Duration
	// fresh is how soon the Cube's budget is read again by a reconnect
	// where the ceiling holds the run, counted from the last send: the
	// reply to a send can report the duty cycle before its air time, and
	// the estimate errs high. Not less than lag, within which the read
	// would count the sends once more. While the ceiling goes on holding
	// the run, the time doubles up to reread.
	fresh time.Duration
	// reread is the longest time between two such reads.
	reread time.Duration
	// idle is how long a run may send nothing before it ends as
	// interrupted.
	idle time.Duration
	// finish is how long an aborted restore waits for its Cube to finish a
	// move it parted.
	finish time.Duration
	// silent is how long a room waits for a member that fell silent after
	// the run began, before it is sent to each thermostat.
	silent time.Duration
	// slots is how soon the budget is read again where the free memory
	// slots alone hold the run.
	slots time.Duration
	// pause is how long the run sends nothing after a command the Cube did
	// not answer.
	pause time.Duration
	// split is how long the ceiling holds a room before it goes in parts
	// that fit under it.
	split time.Duration
	// answer is how long after a command its devices can have answered: a
	// C line or a device list read later shows what they made of it.
	answer time.Duration
	// lag is how long before a greeting a send may be missing from its duty
	// cycle.
	lag time.Duration
	// settle is how long after the Cube's first greeting a run goes on
	// after a restart.
	settle time.Duration
	// alive is how often a live run's alive and idle times are stored.
	alive time.Duration
	// away is how long the server may have been away for a run to go on,
	// ahead how far the time it was last alive may be ahead of the clocks.
	away, ahead time.Duration
	// yield is how long a due update holds the runs from each tick of the
	// night, yieldMax how long in all in one window.
	yield, yieldMax time.Duration
	// confirm is how long a restore's step the Cube accepted may take to
	// show before it is not confirmed.
	confirm time.Duration
	// turn is how long after its last send a room that is not confirmed
	// keeps the next one, of any Cube, from being sent.
	turn time.Duration
	// gap is how long after a radiogram of another Cube that took no turn
	// the next turn begins.
	gap time.Duration
	// crash is a test's: called at each point between two writes of the
	// run, "kept", "sending", "replied", "saved", where the test ends the
	// run's goroutine as a killed process would, and at "settled", the end
	// of a resume's wait, where it holds the run; "over" is a round after
	// the run's end.
	crash func(point string)
}

func (t runTimes) withDefaults() runTimes {
	def := func(d *time.Duration, v time.Duration) {
		if *d == 0 {
			*d = v
		}
	}
	def(&t.starter, 30*time.Second)
	def(&t.tick, time.Second)
	def(&t.held, 30*time.Second)
	def(&t.fresh, 2*time.Minute)
	def(&t.reread, 10*time.Minute)
	def(&t.idle, 2*time.Hour)
	def(&t.finish, 5*time.Minute)
	def(&t.silent, time.Hour)
	def(&t.slots, 45*time.Second)
	def(&t.pause, time.Minute)
	def(&t.split, 10*time.Minute)
	def(&t.answer, 30*time.Second)
	def(&t.lag, 2*time.Minute)
	def(&t.settle, 7*time.Minute)
	def(&t.alive, 10*time.Minute)
	def(&t.away, 24*time.Hour)
	def(&t.ahead, 10*time.Minute)
	def(&t.yield, 2*time.Minute)
	def(&t.yieldMax, 15*time.Minute)
	def(&t.confirm, 10*time.Minute)
	def(&t.turn, time.Minute)
	def(&t.gap, 5*time.Second)
	return t
}

// runUnit is one step of a run, such as a room's changes or a step of a
// restore. Its methods
// guard their state with the run's mutex themselves; next, send and judge
// are the run's goroutine's, judge a read's of the run too.
type runUnit interface {
	// pending reports whether something of the unit is still to be sent.
	pending() bool
	// next is what the unit would send now, read without the Cube's locks.
	next(now time.Time) runNext
	// send builds the unit's next command again and sends it, under the
	// Cube's locks; gate says whether it may go now, asked again at its
	// turn in the queue. hooks are called around the send.
	send(ctx, after context.Context, gate func(runNext) bool, hooks runHooks) runSent
	// crowded notes that the ceiling holds the unit's next command.
	crowded(now time.Time, slotsOnly bool)
	// judge compares what was sent with what the devices show.
	judge()
	// confirming reports whether something sent may still be judged anew.
	confirming() bool
	// wait says why the unit is not sent now, "" for no reason.
	wait(why string)
	// stop marks what was not sent as not sent.
	stop()
	// settle gives a run read from the store as over its fields' ends.
	settle()
	// status is the unit's state for its events.
	status() unitStatus
	// view is the unit as GET /config/run shows it; false where the hidden
	// devices leave nothing of it.
	view(hidden view.Hidden) (any, bool)
	// kept are the unit's values as the store keeps them.
	kept() []store.ConfigRunValue
	// resume judges, after a restart, what was on its way, by what was
	// read since readAt.
	resume(readAt time.Time)
}

// runNext is what a unit would send next, and the limits it asks for it:
// the ceiling, and how long it may wait in the queue.
type runNext struct {
	cost    float64
	slots   int
	ceiling float64
	held    time.Duration
	blocked string // why the unit cannot go now, "" where it can
}

// runHooks are what a run does around a unit's send: sending once it is
// marked as being sent and before anything of it is queued, whose error
// keeps it from being queued, replied once the replies are in. quiet says
// that the command is one more try of one that did not get through, which
// the log need not say again.
type runHooks struct {
	sending func() error
	replied func()
	quiet   bool
}

// runSent is what a send did: the estimated cost of what reached the Cube,
// why nothing went and the run is to wait ("" where it need not), and
// whether the Cube left it unanswered, after which the run pauses.
type runSent struct {
	cost       float64
	held       string
	unanswered bool
}

// unitStatus is a unit's state, with its room.
type unitStatus struct {
	room       uint8
	state, why string
}

// runSend is a send of the run, for the budget figure.
type runSend struct {
	at   time.Time
	cost float64
}

// configRun is one run.
type configRun struct {
	id, kind, by string
	userID       int64
	tokenID      int64 // the API key that started it, 0 for none
	// identityID is the integration's user the starting call acted for,
	// 0 for none, with its level and installation id.
	identityID      int64
	level, instance string
	locks           bool // it changes key locks
	nextPos         int  // the next field's place
	resumed         bool // loaded from the store after a restart
	started         time.Time
	command         string // the request's command, "" for none
	// asked is who started the run, for its radio lines: they are sent
	// outside the request, and a setpoint they move is the starter's
	// (asked.go). Under mu: a restore of the server's store forgets its
	// rows (forgetRows).
	asked  any
	units  []runUnit
	cancel context.CancelFunc // ends the waiting, at an abort

	mu         sync.Mutex
	state, why string
	aborted    bool
	endFor     string // why it is to end, set by end
	sends      []runSend
	lastSend   time.Time     // the start until something was sent
	left       time.Duration // the time since then that does not count as idle
	lastRead   time.Time     // the last read of the budget by a reconnect
	pausedTo   time.Time     // nothing is sent before, after an unanswered command
	busy       bool          // a command is being sent
	// suspect says that the Cube may send nothing on (mayBeStuck), freedAt
	// when it was last read with nothing held and nothing sent.
	suspect bool
	freedAt time.Time

	// restore is what a restore restores, nil for a run of settings.
	restore *restoreData
	// heard is when a restore's Cube was last reachable, muteAt when it
	// last left a command unanswered (hear).
	heard, muteAt time.Time
	finished      time.Time // when the run ended

	saveMu sync.Mutex // one write of kept at a time
	kept   keptRun
}

// setSending notes that a command is being sent, or no more.
func (run *configRun) setSending(on bool) {
	run.mu.Lock()
	defer run.mu.Unlock()
	run.busy = on
}

// reached tells a test where a run is (runTimes.crash).
func (s *Server) reached(point string) {
	if f := s.opts.run.crash; f != nil {
		f(point)
	}
}

// sending reports whether a command of the run is being sent.
func (run *configRun) sending() bool {
	run.mu.Lock()
	defer run.mu.Unlock()
	return run.busy
}

// idleFor is how long the run has sent nothing, and a restore how long its
// Cube has not been reachable.
func (run *configRun) idleFor(now time.Time) time.Duration {
	run.mu.Lock()
	defer run.mu.Unlock()
	return run.idleLocked(now)
}

func (run *configRun) idleLocked(now time.Time) time.Duration {
	if run.restore != nil {
		return now.Sub(run.heard) - run.left
	}
	return now.Sub(run.lastSend) - run.left
}

// starter is who the run's radio lines are asked by.
func (run *configRun) starter() any {
	run.mu.Lock()
	defer run.mu.Unlock()
	return run.asked
}

// realUserID is the starter's real user, 0 for none.
func (run *configRun) realUserID() int64 {
	if k, ok := run.starter().(*askedBy); ok {
		return k.realUserID
	}
	return 0
}

// forgetRows keeps of who started the run only that a user did: the user's
// and the command's rows are of a store that is not the server's any more.
func (run *configRun) forgetRows() {
	run.mu.Lock()
	defer run.mu.Unlock()
	if k, ok := run.asked.(*askedBy); ok {
		run.asked = &askedBy{by: k.by}
	}
}

// leaveOut has d not count as idle time.
func (run *configRun) leaveOut(d time.Duration) {
	run.mu.Lock()
	defer run.mu.Unlock()
	run.left += d
}

// live reports whether the run is running or waiting.
func (run *configRun) live() bool {
	run.mu.Lock()
	defer run.mu.Unlock()
	return run.state == runRunning || run.state == runWaiting
}

// end ends a live run as interrupted for why: it sends no more.
func (run *configRun) end(why string) {
	run.mu.Lock()
	defer run.mu.Unlock()
	if run.state == runRunning || run.state == runWaiting {
		run.endFor = why
		run.cancel()
	}
}

// abort ends a live run's waiting and marks it aborted; false where the
// run is over.
func (run *configRun) abort() bool {
	run.mu.Lock()
	defer run.mu.Unlock()
	if run.state != runRunning && run.state != runWaiting {
		return false
	}
	run.aborted = true
	run.cancel()
	return true
}

// aborting reports whether the run was aborted.
func (run *configRun) aborting() bool {
	run.mu.Lock()
	defer run.mu.Unlock()
	return run.aborted
}

// configRuns is a Cube's run and the goroutines of its runs, which end
// with the Cube's runtime.
type configRuns struct {
	mu     sync.Mutex
	ctx    context.Context // the runtime's; nil before it starts
	closed bool
	wg     sync.WaitGroup
	run    *configRun // the last one, going or over
	gen    int        // counts the goroutines started: only the latest judges
	// pending is the goroutine of a run taken up before the runtime
	// started, started with it.
	pending func(rt context.Context)
	// loadMu orders the looks into the store (loadRun); loaded is set by
	// the first that read it, after which no row is taken up any more.
	loadMu sync.Mutex
	loaded bool
	// unreadSaid is set once a failed look is logged.
	unreadSaid bool
}

// latest reports whether gen is the goroutine started last.
func (c *configRuns) latest(gen int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gen == gen
}

// open takes the runtime's context at its start.
func (c *configRuns) open(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ctx, c.closed = ctx, false
	if c.pending != nil {
		c.pending(ctx)
		c.pending = nil
	}
}

// close lets no run start any more and waits for those going; the
// runtime's context has ended by then.
func (c *configRuns) close() {
	c.mu.Lock()
	c.closed = true
	c.pending = nil
	c.mu.Unlock()
	c.wg.Wait()
}

// current is the Cube's run, going or over; nil for none.
func (c *configRuns) current() *configRun {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.run
}

// live is the Cube's run that is running or waiting; nil for none.
func (c *configRuns) live() *configRun {
	if run := c.current(); run != nil && run.live() {
		return run
	}
	return nil
}

// start makes run the Cube's run, unless one is live, and runs f with a
// context of the runtime's that the run's abort ends.
func (c *configRuns) start(run *configRun, f func(abort, rt context.Context, gen int)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ctx == nil || c.closed || c.ctx.Err() != nil {
		return refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	if c.run != nil && c.run.live() {
		return refuse(http.StatusConflict, codeConfigRunRunning)
	}
	c.goLocked(run, f)(c.ctx)
	return nil
}

// adopt makes run, taken up from the store, the Cube's run where it has
// none; it goes on once the runtime has started.
func (c *configRuns) adopt(run *configRun, f func(abort, rt context.Context, gen int)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.run != nil || c.closed {
		return
	}
	start := c.goLocked(run, f)
	if c.ctx == nil {
		c.pending = start
		return
	}
	start(c.ctx)
}

// goLocked makes run the Cube's run and returns what starts its goroutine
// with the runtime's context; both under c.mu.
func (c *configRuns) goLocked(run *configRun, f func(abort, rt context.Context, gen int)) func(context.Context) {
	abort, cancel := context.WithCancel(context.Background())
	run.cancel = cancel
	c.run = run
	c.gen++
	gen := c.gen
	return func(ctx context.Context) {
		stop := context.AfterFunc(ctx, cancel)
		c.wg.Add(1)
		go func() {
			defer c.wg.Done()
			defer cancel()
			defer stop()
			f(abort, ctx, gen)
		}()
	}
}

// runFigure is the share of the hour's budget a run plans with: the duty
// cycle the Cube last reported, or that of its latest H line with the
// estimated cost of what the run sent since it, and in the lag before it,
// whichever is higher.
func (rt *runtime) runFigure(run *configRun, lag time.Duration) float64 {
	figure := float64(rt.client.Budget().DutyCyclePct)
	snap := rt.client.Snapshot()
	h := snap.Hello()
	if h == nil {
		return figure
	}
	since, at := float64(h.DutyCycle), snap.HelloAt().Add(-lag)
	run.mu.Lock()
	defer run.mu.Unlock()
	for _, send := range run.sends {
		if send.at.After(at) {
			since += send.cost
		}
	}
	return max(figure, since)
}

// runBlocked is why next may not go now, "" where it may, and whether
// only the free memory slots are in its way. A command of no cost, which
// sends nothing, always may.
func (rt *runtime) runBlocked(run *configRun, next runNext, lag time.Duration) (why string, slotsOnly bool) {
	if rt.otherCube(run) {
		return whyCube, false // a write without radio too
	}
	if next.cost == 0 {
		return "", false
	}
	b := rt.client.Budget()
	switch {
	case !rt.client.Connected():
		return whyCube, false
	case b.UpdatedAt.IsZero(), rt.queue.Holding(), rt.runFigure(run, lag)+next.cost > next.ceiling:
		return whyBudget, false
	case b.FreeMemorySlots < next.slots+spareSlots:
		return whyBudget, true
	}
	return "", false
}

// runReport is what a run last said of itself and of each unit.
type runReport struct {
	state, why string
	units      map[int]unitStatus
}

// report emits config_run_room for each unit whose state changed, then
// config_run where the run's did: with how many rooms were sent, failed,
// were skipped, not sent or cut off, at warn where it ends with failures.
func (s *Server) report(rt *runtime, run *configRun, last *runReport) {
	b := rt.client.Budget()
	if run.restore != nil {
		s.reportSteps(rt, run)
	}
	for i, u := range run.units {
		if run.restore != nil {
			break
		}
		st := u.status()
		if last.units[i] == st {
			continue
		}
		last.units[i] = st
		ev := systemEvent("config_run_room", run.user(), map[string]any{"id": run.id, "room": st.room, "state": st.state, "why": st.why,
			"duty_pct": b.DutyCyclePct, "free_slots": b.FreeMemorySlots})
		ev.room = st.room
		s.emitBy(rt, ev)
	}
	run.mu.Lock()
	state, why := run.state, run.why
	run.mu.Unlock()
	if state == last.state && why == last.why {
		return
	}
	ev := s.runEvent(rt, run, state, why)
	// The turn passes at every room: no line of its own at info.
	if why == whyTurn || last.why == whyTurn && state == runRunning {
		ev.Level = "debug"
	}
	last.state, last.why = state, why
	s.emitBy(rt, ev)
}

// runEvent is the config_run line of the run in state, for why.
func (s *Server) runEvent(rt *runtime, run *configRun, state, why string) event {
	b := rt.client.Budget()
	counts := map[string]int{}
	for _, u := range run.units {
		counts[u.status().state]++
	}
	summary := map[string]any{"id": run.id, "state": state, "why": why, "rooms": len(run.units),
		"sent":   counts[unitSent] + counts[unitConfirmed] + counts[unitUnconfirmed] + counts[unitPartial],
		"failed": counts[unitFailed], "skipped": counts[unitSkipped], "unsent": counts[unitUnsent], "unknown": counts[unitUnknown],
		"duty_pct": b.DutyCyclePct, "free_slots": b.FreeMemorySlots, "ceiling_pct": int(runCeilingPct)}
	if run.restore != nil {
		delete(summary, "rooms")
		summary["kind"], summary["steps"] = run.kind, len(run.units)
	}
	ev := systemEvent("config_run", run.user(), summary)
	if run.restore == nil {
		// for the apartments' streams (holdsRoom)
		for _, u := range run.units {
			ev.runRooms = append(ev.runRooms, u.status().room)
		}
	}
	over := state == runDone || state == runAborted || state == runInterrupted
	if over && counts[unitFailed]+counts[unitPartial]+counts[unitUnknown] > 0 {
		ev.Level = "warn"
	}
	return ev
}

// set sets the run's state and why.
func (run *configRun) set(state, why string) {
	run.mu.Lock()
	defer run.mu.Unlock()
	run.state, run.why = state, why
	if state != runRunning && state != runWaiting && run.finished.IsZero() {
		run.finished = time.Now()
	}
}

// runConfig runs run until everything of it is sent, it is aborted, or it
// ends by itself; then it judges what the devices do not show yet. abort
// ends at an abort, with rtCtx and, by the hook below, with the server's
// context, after which no command is begun.
func (s *Server) runConfig(abort, rtCtx context.Context, rt *runtime, run *configRun, gen int) {
	abort, stop := context.WithCancel(abort)
	defer stop()
	server := s.runContext()
	defer context.AfterFunc(server, stop)()
	// The commands of the run are steps of its request's command.
	steps := &auditInfo{commandUUID: run.commandUUID()}
	abort = context.WithValue(abort, auditKey, steps)
	// after is what follows a command the Cube took, which an abort lets
	// finish.
	after := context.WithValue(rtCtx, auditKey, steps)
	times := s.opts.run.withDefaults()
	last := &runReport{units: map[int]unitStatus{}}
	if run.resumed {
		last.units, last.state, last.why = run.statuses(), runWaiting, whyRestart
	}
	report := func() {
		s.report(rt, run, last)
		_ = s.saveRun(rt, run, false)
	}
	// stalled says that the last command did not get through: the next
	// try says nothing until it does, or something else changes.
	stalled := false
	unread := false // the starter could not be read, said once
	// turned is the unit to be sent that took the turn, nil where none is
	// needed.
	var turned turnUnit
	// until is when the apartments of a limited starter next change by the
	// clock, as read before the command that is being sent.
	var until time.Time
	// changed is closed by a write that may change who may do what, a stay,
	// an apartment, a user or a role among them (streamNudge), made since a
	// limited starter was asked under the locks; nil for every other
	// starter, whose commands no write withdraws. The gate asks it in place
	// of the store, which it must not read under the Cube's locks. A starter
	// that is limited just while its command waits is held to its
	// apartments from its next command.
	var changed <-chan struct{}
	// scopeMoved reports whether a limited starter's rooms may be others
	// than when it was asked.
	scopeMoved := func() bool {
		select {
		case <-changed:
			return true
		default:
			return !until.IsZero() && !s.now().Before(until)
		}
	}
	gate := func(next runNext) bool {
		why, _ := rt.runBlocked(run, next, times.lag)
		return abort.Err() == nil && server.Err() == nil && !s.holdsRuns() && why == "" &&
			!scopeMoved() &&
			(turned == nil || s.turn.keeps(run, turned, time.Now()))
	}
	defer s.turn.leave(run)
	// pause waits a tick, or until the run is aborted or stopped.
	pause := func(ctx context.Context) {
		select {
		case <-ctx.Done():
		case <-time.After(times.tick):
		}
	}
	waiting := func(why string) {
		if why != whyTurn {
			s.turn.leave(run)
		}
		run.set(runWaiting, why)
		report()
	}
	state, why, over := runDone, "", false
	report()
	s.reached("kept")
	switch {
	case run.resumed && run.aborting():
		state, why, over = runAborted, "", true // only its moves are finished
	case run.resumed:
		if st, w, ended := s.resumeRun(abort, rt, run, waiting); ended {
			state, why, over = st, w, true
		}
	}
	// limited says that the starter was limited to apartments when last
	// asked, at askedAt: a run that only waits reads the store for no other.
	var limited bool
	var askedAt time.Time
	askStarter := func() (bool, starterLimits, error) {
		gone, limits, err := s.starterNow(abort, run)
		askedAt = time.Now()
		if err == nil {
			limited = limits != nil
		}
		return gone, limits, err
	}
	if !over && run.restore == nil {
		_, _, _ = askStarter() // an error is met again before a send
	}
	// slotWait is how long until the next read for the memory slots, which
	// doubles while they stay too few.
	slotWait := times.slots
	// dutyWait is the same for the ceiling.
	dutyWait := min(times.fresh, times.reread)
	for !over {
		if abort.Err() != nil || server.Err() != nil {
			state, why = runInterrupted, whyStopped
			break
		}
		run.hear(rt)
		if run.idleFor(time.Now()) >= times.idle {
			state, why = runInterrupted, whyIdle
			break
		}
		// Nothing of another Cube's is read, judged or sent.
		if rt.otherCube(run) {
			waiting(whyCube)
			pause(abort)
			continue
		}
		for _, u := range run.units {
			u.judge()
		}
		_ = s.saveRun(rt, run, false)
		run.mu.Lock()
		paused := time.Now().Before(run.pausedTo)
		run.mu.Unlock()
		if paused {
			waiting(whyCube)
			pause(abort)
			continue
		}
		var pick runUnit
		var next runNext
		blocked := ""
		// No step of a restore begins while one of an earlier phase is to
		// be sent; the clock, the names and the moves go one by one.
		limit := phaseState
		for _, u := range run.units {
			if !u.pending() {
				continue
			}
			step, ordered := u.(*stepUnit)
			if ordered && step.phase() > limit {
				break
			}
			if next = u.next(time.Now()); next.blocked != "" {
				if blocked == "" {
					blocked = next.blocked
				}
				u.wait(next.blocked)
				if ordered && step.phase() <= phaseMove {
					break
				}
				if ordered {
					limit = step.phase()
				}
				continue
			}
			pick = u
			break
		}
		// A room a limited starter's apartments hold no more is not waited
		// for either, looked for now and then. An error is met again before a
		// send.
		if limited && (pick != nil || blocked != "") && time.Since(askedAt) >= times.starter {
			if _, limits, err := askStarter(); err == nil {
				if left, _ := s.leaveOutside(abort, rt, run, limits); left {
					s.turn.leave(run)
					report()
					continue
				}
			}
		}
		if pick == nil {
			if blocked != "" {
				waiting(blocked)
				pause(abort)
				continue
			}
			break
		}
		// An update that has its turn holds the next room, and the time
		// does not count as idle. The run says it is sending before it
		// asks, as the update asks for that after it has taken its turn.
		run.setSending(true)
		if s.holdsRuns() {
			run.setSending(false)
			pick.wait(whyUpdate)
			waiting(whyUpdate)
			began := time.Now()
			pause(abort)
			run.leaveOut(time.Since(began))
			continue
		}
		if reason, slotsOnly := rt.runBlocked(run, next, times.lag); reason != "" {
			run.setSending(false)
			pick.wait(reason)
			waiting(reason)
			if reason == whyBudget {
				every := &dutyWait
				if slotsOnly {
					every = &slotWait
				}
				pick.crowded(time.Now(), slotsOnly)
				if s.rereadForRun(abort, rt, run, *every) {
					*every = min(2**every, times.reread)
				}
			}
			pause(abort)
			continue
		}
		// The first room shows whether a Cube that holds many slots sends
		// them on; one that does not gets no more.
		if stuck, open := rt.runStuck(run, times.lag); next.cost > 0 && (stuck || open) {
			run.setSending(false)
			pick.wait(whyStuck)
			waiting(whyStuck)
			if s.rereadForRun(abort, rt, run, dutyWait) {
				dutyWait = min(2*dutyWait, times.reread)
			}
			pause(abort)
			continue
		}
		turned = nil
		if u, ok := pick.(turnUnit); ok && next.cost > 0 {
			began := time.Now()
			mine, own := s.turn.take(turnAsk{owner: run, rt: rt, unit: u, ownFree: run.restore != nil, limit: times.turn, gap: times.gap}, began)
			if !mine {
				run.setSending(false)
				pick.wait("")
				if own {
					report() // its last room is still to be confirmed
				} else {
					waiting(whyTurn)
				}
				pause(abort)
				run.leaveOut(time.Since(began))
				continue
			}
			turned = u
		}
		var gone bool
		var err error
		if run.restore == nil { // a restore goes on without its starter
			var limits starterLimits
			gone, limits, err = askStarter()
			until = limits.until()
			if err == nil && !gone {
				var left bool
				if left, err = s.leaveOutside(abort, rt, run, limits); left {
					run.setSending(false)
					s.turn.leave(run)
					report()
					continue
				}
			}
		}
		if abort.Err() != nil {
			run.setSending(false)
			continue // aborted or stopped
		}
		unread = unread && err != nil
		if gone {
			run.setSending(false)
			state, why = runInterrupted, whyStarter
			break
		}
		if err != nil {
			run.setSending(false)
			if !unread {
				s.log.Warn("settings run: the starter not read", "cube", rt.cubeSerial(), "error", err)
				unread = true
			}
			pick.wait(whyStore)
			waiting(whyStore)
			pause(abort)
			continue
		}
		s.reached("locking")
		unlockStructure, err := rt.lockStructure(abort)
		if err != nil {
			run.setSending(false)
			continue // aborted or stopped
		}
		unlockConfig, err := rt.lockConfig(abort)
		if err != nil {
			unlockStructure()
			run.setSending(false)
			continue
		}
		// Asked again right before the send: the locks may have been
		// waited for.
		if rt.otherCube(run) {
			unlockConfig()
			unlockStructure()
			run.setSending(false)
			continue
		}
		if run.restore == nil {
			// Taken before the asking, so that no write between the two is
			// missed.
			nudged := s.streamNudge.wait()
			gone, limits, err := askStarter()
			changed, until = nil, limits.until()
			if limits != nil {
				changed = nudged
			}
			left := false
			if err == nil && !gone {
				left, err = s.leaveOutside(abort, rt, run, limits)
			}
			if gone || err != nil || left {
				unlockConfig()
				unlockStructure()
				run.setSending(false)
				switch {
				case left:
					s.turn.leave(run)
					report()
				case err != nil:
					pause(abort)
				}
				continue // the round before the locks says what became of it
			}
		}
		if !stalled {
			run.set(runRunning, "")
		}
		pick.wait("")
		sent := pick.send(abort, after, gate, runHooks{quiet: stalled, sending: func() error {
			if err := s.saveRun(rt, run, false); err != nil {
				return err
			}
			s.reached("sending")
			if !stalled {
				report()
			}
			return nil
		}, replied: func() {
			s.reached("replied")
			if !stalled {
				report()
			}
		}})
		unlockConfig()
		unlockStructure()
		run.setSending(false)
		now := time.Now()
		run.mu.Lock()
		if sent.cost > 0 {
			run.sends = append(slices.DeleteFunc(run.sends, func(x runSend) bool { return now.Sub(x.at) > time.Hour }), runSend{at: now, cost: sent.cost})
		}
		switch {
		case sent.unanswered:
			run.pausedTo, run.muteAt = now.Add(times.pause), now
		case sent.cost > 0:
			run.lastSend, run.left, run.muteAt = now, 0, time.Time{}
			slotWait, dutyWait = times.slots, min(times.fresh, times.reread)
		}
		run.mu.Unlock()
		kept := turned == nil || s.turn.keeps(run, turned, now)
		switch {
		case sent.held == "":
		case s.holdsRuns():
			sent.held = whyUpdate
		case !kept:
			sent.held = whyTurn // it went to another while this one waited
		case sent.held == whyBudget && scopeMoved():
			// Withdrawn to ask the starter anew, not for the budget.
			sent.held = ""
		}
		stalled = sent.unanswered || sent.held != ""
		if !stalled {
			run.set(runRunning, "")
			report()
		}
		_ = s.saveRun(rt, run, sent.cost > 0)
		s.reached("saved")
		if step, ok := pick.(*stepUnit); ok && step.fatal() {
			break // a failed names step ends a restore
		}
		if sent.held != "" && abort.Err() == nil {
			pick.wait(sent.held)
			waiting(sent.held)
			pause(abort)
		}
	}
	s.turn.leave(run)
	run.mu.Lock()
	aborted, endFor := run.aborted, run.endFor
	run.mu.Unlock()
	switch {
	case aborted:
		state, why = runAborted, ""
	case endFor != "":
		state, why = runInterrupted, endFor
	}
	if server.Err() != nil && run.kept.id != 0 && state == runInterrupted && why == whyStopped {
		// The server stops: the run stays live in the store and goes on
		// after its next start.
		if err := s.saveRun(rt, run, true); err == nil {
			s.noteRun(rt, run, runPaused)
		}
		return
	}
	if run.restore != nil && aborted {
		if !s.finishMoves(after, rt, run, report) && run.kept.id != 0 {
			// The server stops: the run stays live, aborting, in the store.
			_ = s.saveRun(rt, run, true)
			return
		}
	}
	for _, u := range run.units {
		u.wait("")
		if step, ok := u.(*stepUnit); ok {
			step.settle() // a run taken up may hold a step as being sent
		} else {
			u.stop()
		}
	}
	rt.judgeRun(run)
	if run.restore != nil && state == runDone && run.accepted() {
		s.referenceRestored(after, rt, run)
	}
	run.set(state, why)
	report()
	if run.restore != nil {
		s.restoreEnded(rt, run)
	}
	_ = s.saveRun(rt, run, true)
	s.reached("ended")
	s.finishRun(run, state, why)
	// What was sent is judged as the devices show it, a later write that
	// replaced it included, until a new run takes this one's place, for as
	// long as a run may be idle.
	// An end the store did not take is written again until it does, so
	// that no restart takes an ended run up.
	for over := time.Now(); rt.runs.latest(gen) && rtCtx.Err() == nil && server.Err() == nil &&
		(run.unstored() || time.Since(over) < times.idle && slices.ContainsFunc(run.units, runUnit.confirming)); {
		pause(rtCtx)
		if !rt.runs.latest(gen) {
			break
		}
		rt.judgeRun(run)
		report()
		s.reached("over")
	}
	if run.unstored() {
		_ = s.saveRun(rt, run, true) // once more as the server stops
	}
}

// rereadForRun reads the Cube's budget again by a reconnect for a run that
// waits for it: at once where the Cube never reported one, else once the
// time every has passed since the last such read and the last send.
// It reports whether a read was due.
func (s *Server) rereadForRun(ctx context.Context, rt *runtime, run *configRun, every time.Duration) bool {
	if !rt.client.Connected() {
		return false
	}
	unknown := rt.client.Budget().UpdatedAt.IsZero()
	run.mu.Lock()
	since := run.lastRead
	if run.lastSend.After(since) {
		since = run.lastSend
	}
	due := unknown && run.lastRead.IsZero() || time.Since(since) >= every
	if due {
		run.lastRead = time.Now()
	}
	run.mu.Unlock()
	if !due {
		return false
	}
	res := rt.queue.Enqueue(engine.Command{Key: "refresh", Priority: engine.PriorityLow, Reconnect: true}).Wait(ctx)
	if res.Err != nil && ctx.Err() == nil {
		s.log.Warn("settings run: budget not read again", "cube", rt.cubeSerial(), "error", res.Err)
	}
	return true
}

// finishRun ends the request's command with the run: acknowledged where
// it ran to its end and no room failed, was skipped or cut off.
func (s *Server) finishRun(run *configRun, state, why string) {
	counts := map[string]int{}
	left := 0 // rooms not sent since they left the starter's apartments
	for _, u := range run.units {
		st := u.status()
		counts[st.state]++
		if room, ok := u.(*roomUnit); st.state == unitUnsent && st.why == whyScope && !(ok && room.carried) {
			left++
		}
	}
	if run.restore != nil {
		end, f, sent := run.restoreOutcome()
		outcome := map[string]any{"id": run.id, "state": end, "sent": sent, "steps": len(run.units), "error": f.Error}
		f.set(outcome)
		s.finishCommand(run.commandUUID(), end == restoreDone, outcome, restoreAnswer(run.id, len(run.units)))
		return
	}
	outcome := map[string]any{"id": run.id, "state": state, "why": why, "rooms": len(run.units), "counts": counts}
	// A room this run left out as outside the starter's apartments is one the
	// command asked for and did not get. One that a Retry carries along, left
	// out by the run before, was not asked for.
	ok := state == runDone && counts[unitFailed]+counts[unitPartial]+counts[unitSkipped]+left+counts[unitUnknown] == 0
	s.finishCommand(run.commandUUID(), ok, outcome, runAnswer(run.id, len(run.units)))
}

// endUnstarted ends a run that was stored and did not start, and makes it
// the Cube's run where no other is live, as the store has it.
func (s *Server) endUnstarted(rt *runtime, run *configRun) {
	for _, u := range run.units {
		u.stop()
	}
	run.set(runInterrupted, whyStopped)
	rt.runs.mu.Lock()
	if rt.runs.run == nil || !rt.runs.run.live() {
		run.cancel = func() {}
		rt.runs.run = run
	}
	rt.runs.mu.Unlock()
	_ = s.saveRun(rt, run, true)
}

// judgeRun judges the run's units by what the Cube shows, unless it is
// another Cube that answers.
func (rt *runtime) judgeRun(run *configRun) {
	if rt.otherCube(run) {
		return
	}
	for _, u := range run.units {
		u.judge()
	}
}

// runAnswer is the 202 a run's start answers, which its command keeps for
// a replay.
func runAnswer(id string, rooms int) map[string]any { return map[string]any{"id": id, "rooms": rooms} }

// startConfigRun handles POST /config/run?plan=<hash>: the plan is made
// again from the body under the Cube's locks, and where its hash is the
// one given, the Cube's configuration is backed up and the run starts.
func (s *Server) startConfigRun(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.runCube(r, true)
	if err != nil {
		return err
	}
	want := r.URL.Query().Get("plan")
	if want == "" {
		return fail(http.StatusBadRequest, "plan=<hash> from POST …/config/plan is required")
	}
	// The body is read before the locks are taken.
	req, err := s.readPlanRequest(w, r)
	if err != nil {
		return err
	}
	if err := rt.otherSerial(); err != nil {
		return err
	}
	if rt.restoring() != nil {
		return refuse(http.StatusConflict, codeRestoreRunning)
	}
	if rt.runs.live() != nil {
		return refuse(http.StatusConflict, codeConfigRunRunning)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	unlockStructure, err := s.lockForRestore(ctx, rt, "settings run")
	if err != nil {
		return err
	}
	defer unlockStructure()
	unlockConfig, err := rt.lockConfig(ctx)
	if err != nil {
		return err
	}
	defer unlockConfig()
	if rt.restoring() != nil {
		return refuse(http.StatusConflict, codeRestoreRunning)
	}
	// A run the store holds is taken up first, and refuses this one.
	kept, err := s.loadRun(rt)
	if err != nil {
		return storeFail(err)
	}
	if rt.restoring() != nil {
		return refuse(http.StatusConflict, codeRestoreRunning)
	}
	if id, err := s.lockedBy(ctx, rt); err != nil {
		return storeFail(err)
	} else if id != "" {
		return refuse(http.StatusConflict, codeConfigRunRunning)
	}
	var p runPlan
	var old *configRun
	var again againPlan
	if req.Of != "" {
		if old, err = s.runHeld(r, rt, req.Of); err != nil {
			return err
		}
		if again, err = s.planAgain(rt, old, req.Action, uint8(req.RoomID), cubeRoomsOf(r.Context()), limitedCaller(r)); err != nil {
			return err
		}
		p = again.runPlan
	} else if p, err = s.planChanges(rt, req, cubeRoomsOf(r.Context())); err != nil {
		return err
	}
	if p.hash != want {
		return refuse(http.StatusConflict, codeConfigPlanChanged)
	}
	var sends []uint8
	for _, room := range p.rooms {
		sends = append(sends, room.id)
	}
	if limitedCaller(r) {
		for _, v := range again.values {
			sends = append(sends, v.Room)
		}
	}
	if err := s.roomsStill(r, sends); err != nil {
		return err
	}
	user := userIDOf(r)
	// A Cube with a row in the store keeps its configuration before the
	// run, as before a restore.
	if rt.store != nil && rt.storeID.Load() != 0 {
		if _, _, err := s.takeBackup(r.Context(), rt, store.ReasonBeforeRestore, user, "settings run"); err != nil {
			return refuseSaying(http.StatusServiceUnavailable, "the backup before the settings run was not stored: "+err.Error(),
				codeConfigBackupNotStored, refusalOf(err))
		}
	}
	now := time.Now()
	run := newRun(r, now)
	switch {
	case old == nil:
		for _, room := range p.rooms {
			run.units = append(run.units, s.newRoomUnit(rt, run, room))
		}
	case req.Action == actionRetry:
		// The same run, set going again: its id, kind and start.
		run.id, run.kind, run.started = old.id, old.kind, old.started
	default:
		run.kind = runKindUndo
	}
	if old != nil {
		if err := s.unitsAgain(rt, run, again); err != nil {
			return err
		}
	}
	// What the run before sent in the last hour still counts for the
	// ceiling.
	if before := rt.runs.current(); before != nil {
		run.sends = before.recentSends(now)
	}
	run.suspect = s.mayBeStuck(rt) != nil
	if kept {
		if err := s.storeRun(r.Context(), rt, run); err != nil {
			return storeFail(err)
		}
	}
	if err := rt.runs.start(run, func(abort, rtCtx context.Context, gen int) { s.runConfig(abort, rtCtx, rt, run, gen) }); err != nil {
		s.endUnstarted(rt, run)
		return err
	}
	writeJSON(w, http.StatusAccepted, runAnswer(run.id, len(run.units)))
	return nil
}

// newRun is a run of settings as the request starts it.
func newRun(r *http.Request, now time.Time) *configRun {
	run := &configRun{id: restoreID(), kind: runKindSend, userID: userIDOf(r), started: now, command: commandOf(r.Context()),
		asked: askedOf(r.Context()), state: runRunning, lastSend: now, kept: keptRun{values: map[int]store.ConfigRunValue{}}}
	if pr := principalOf(r); pr.named() {
		run.by = pr.user.Name
		if pr.token.Kind == store.TokenAPI {
			run.tokenID = pr.token.ID
		}
		if pr.actsFor != nil {
			run.identityID, run.level, run.instance = pr.actsFor.ID, pr.actsFor.LastLevel, pr.instance
		}
	}
	return run
}

// configRunView is the answer of GET and DELETE /config/run.
type configRunView struct {
	ID         string         `json:"id"`
	Kind       string         `json:"kind"`
	State      string         `json:"state"`
	Why        string         `json:"why,omitempty"`
	By         string         `json:"by,omitempty"`
	Started    time.Time      `json:"started"`
	Rooms      []any          `json:"rooms,omitzero"` // of a run of settings
	Steps      []any          `json:"steps,omitzero"` // of a restore
	Budget     cubelan.Budget `json:"budget"`
	CeilingPct int            `json:"ceiling_pct"`
}

// writeRun answers with run, what the principal may see of it: on an
// apartment's route its rooms alone, and "none" where it has none of them,
// as for every restore.
func writeRun(w http.ResponseWriter, r *http.Request, rt *runtime, run *configRun) {
	rt.judgeRun(run)
	run.mu.Lock()
	v := configRunView{ID: run.id, Kind: run.kind, State: run.state, Why: run.why, By: run.by, Started: run.started,
		Budget: rt.client.Budget(), CeilingPct: int(runCeilingPct)}
	run.mu.Unlock()
	set := cubeRoomsOf(r.Context())
	if set != nil {
		v.Rooms = run.roomViews(rt, set, limitedCaller(r))
		if len(v.Rooms) == 0 {
			writeJSON(w, http.StatusOK, noRunView{State: runNone, Locked: run.live()})
			return
		}
		if limitedCaller(r) {
			own := run.own(r, rt)
			v.Why = limitedWhy(v.Why, v.Rooms, own)
			if !own {
				withoutScopeWhy(v.Rooms)
			}
			writeJSON(w, http.StatusOK, limitedRunView{configRunView: v, Own: own})
			return
		}
		writeJSON(w, http.StatusOK, v)
		return
	}
	hidden := rt.hidden()
	list := []any{}
	for _, u := range run.units {
		if x, ok := u.view(hidden); ok {
			list = append(list, x)
		}
	}
	if run.restore != nil {
		v.Steps = list
	} else {
		v.Rooms = list
	}
	writeJSON(w, http.StatusOK, v)
}

// getConfigRun handles GET /config/run: the Cube's run, going or over, or
// {"state": "none"} where it has none: a run over is read back from the
// store after a restart, a run held in memory ends with the server.
func (s *Server) getConfigRun(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.runCube(r, false)
	if err != nil {
		return err
	}
	run, err := s.keptOrCurrent(r.Context(), rt)
	if err != nil {
		return err
	}
	if run == nil {
		writeJSON(w, http.StatusOK, json.RawMessage(`{"state":"`+runNone+`"}`))
		return nil
	}
	writeRun(w, r, rt, run)
	return nil
}

// keptOrCurrent is the Cube's run, taken from the store where the store
// could not be read before: neither "none" nor 404 is said of a run that
// may be stored.
func (s *Server) keptOrCurrent(ctx context.Context, rt *runtime) (*configRun, error) {
	if run := rt.runs.current(); run != nil {
		return run, nil
	}
	// A Cube configured by its address may be connected before the pump
	// has found its row.
	s.learnStoreID(ctx, rt)
	if _, err := s.loadRun(rt); err != nil {
		return nil, storeFail(err)
	}
	run := rt.runs.current()
	// Where the lock holds for a run that cannot be taken up yet, "none"
	// is not said.
	if run == nil && rt.storeID.Load() == 0 {
		if id, err := s.lockedBy(ctx, rt); err != nil {
			return nil, storeFail(err)
		} else if id != "" {
			return nil, refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
		}
	}
	return run, nil
}

// abortConfigRun handles DELETE /config/run: a room not begun is not
// sent, a command being sent finishes, the waiting ends at once.
func (s *Server) abortConfigRun(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.runCube(r, false)
	if err != nil {
		return err
	}
	run, err := s.keptOrCurrent(r.Context(), rt)
	if err != nil {
		return err
	}
	// On an apartment's route, a limited caller aborts its own run alone
	// (D25-A); nobody aborts one that has none of the route's rooms.
	set := cubeRoomsOf(r.Context())
	if limitedCaller(r) && !run.mine(r, rt) ||
		set != nil && run != nil && run.restore == nil && len(run.roomViews(rt, set, false)) == 0 {
		return refuse(http.StatusNotFound, codeConfigRunNone)
	}
	// A restore is aborted by its own route.
	if run != nil && run.restore != nil && run.live() {
		return refuse(http.StatusConflict, codeRestoreRunning)
	}
	// A run that is over but not stored as over is stored again.
	if run == nil || run.restore != nil || !run.abort() && !run.unstored() {
		return refuse(http.StatusNotFound, codeConfigRunNone)
	}
	// The abort is stored before it is answered, so that a restart does
	// not take the run up again.
	if err := s.saveRun(rt, run, true); err != nil {
		return storeFail(err)
	}
	writeRun(w, r, rt, run)
	return nil
}
