// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Follow-up after writes. The Cube acknowledges a radio write at once but
// changes a device's C line only when the device has acknowledged it,
// which took one to four minutes on hardware, and it reports its budget
// (free memory slots, so the pending radiograms) only in S replies and
// in the H line of a new connection. After a configuration write, its
// own or one a client of the LAN proxy sent (proxyWrote), the server
// therefore re-reads the device's C line a few times with growing
// pauses until it shows what was written (confirm_config.go), or for a
// write that does not decode until it changes. A write that changes
// nothing, whose every radiogram decodes to values the C line held
// already before it, to a device no earlier write is still awaited from,
// is re-read once only (AP SteadyTests v1.12, Block 58, D59-B): every
// other write keeps all its re-reads. After any radio write, once those
// re-reads are done, or when they would have been for a write re-read
// once, it reconnects once to get a fresh H line if radiograms were
// still pending, at most every FollowUpReconnectGap and only with the
// periodic refresh switched on. The changes reach the event stream as
// config and hello events.
//
// A re-read counts only for the write it was due for: a newer write to
// the device that arrives while it is on its way keeps all its own
// re-reads, and its expectation is not judged as at the older write's
// last re-read (AP SteadyTests v1.13, Block 59, D62-B).

import (
	"context"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// Defaults of the follow-up.
var (
	// DefaultFollowUpDelays are the pauses before each re-read of a
	// written device's C line, about six minutes in all.
	DefaultFollowUpDelays = []time.Duration{15 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute, 2 * time.Minute}
	// DefaultFollowUpReconnectGap is the shortest time between two
	// reconnects for the budget.
	DefaultFollowUpReconnectGap = 15 * time.Minute
)

// budgetSettle is how long after the last radio write the budget
// reconnect waits at least, so that devices can acknowledge first.
const budgetSettle = 2 * time.Minute

type followUp struct {
	delays    []time.Duration
	gap       time.Duration
	settle    time.Duration
	reconnect bool // reconnects allowed (the periodic refresh is on)

	checks []time.Duration // when a structure change's budget is read back

	mu      sync.Mutex
	devices map[cube.RFAddress]*followed
	// unseen are the devices whose last follow-up ended at its last
	// re-read without their C line changing: what was written to them may
	// still be on its way. Each entry holds what a copy or a repair had
	// sent that the C line did not show, nil for none: a later C line that
	// shows it ends the entry (seenLate).
	unseen        map[cube.RFAddress]map[string]any
	budgetAfter   time.Time // a radio write wants a budget refresh after this
	lastReconnect time.Time
	watches       []*structureWatch // structure changes read back (structure.go)
	wake          chan struct{}
}

type followed struct {
	baseline string // the C line right after the write
	step     int
	next     time.Time
	until    time.Time // when the last re-read is due, from the write on
	// earlier marks a write after one the device may still take: the
	// follow-up of a write that changed something, or of one for another
	// reason, was still running at it, or the device was unseen.
	earlier bool
	// unchanged marks a write that changes nothing (changesNothing): its
	// follow-up ends at the first re-read.
	unchanged bool
	// noted marks one a copy or a repair sent to (noteSent) while no
	// follow-up of the device was running: it ends at a re-read where the C
	// line shows all of it, unchanged since its start too. A follow-up it
	// replaced may wait for more, as a move's for the device's room.
	noted bool
}

func newFollowUp(delays []time.Duration, gap time.Duration, reconnect bool, checks []time.Duration) *followUp {
	if len(delays) == 0 {
		delays = DefaultFollowUpDelays
	}
	if gap <= 0 {
		gap = DefaultFollowUpReconnectGap
	}
	if len(checks) == 0 {
		checks = DefaultStructureChecks
	}
	f := &followUp{delays: delays, gap: gap, reconnect: reconnect, checks: checks,
		devices: map[cube.RFAddress]*followed{}, unseen: map[cube.RFAddress]map[string]any{}, wake: make(chan struct{}, 1)}
	f.settle = min(budgetSettle, f.total())
	return f
}

// total is how long a follow-up runs from the write to its last re-read.
func (f *followUp) total() time.Duration {
	var total time.Duration
	for _, d := range f.delays {
		total += d
	}
	return total
}

// afterWrite records a radio write to the Cube and, for each device in
// configured, a configuration write whose C line is to be followed.
func (rt *runtime) afterWrite(configured ...cube.RFAddress) {
	f := rt.follow
	if f == nil {
		return
	}
	snap := rt.client.Snapshot()
	now := time.Now()
	f.mu.Lock()
	for _, rf := range configured {
		line, _ := snap.ConfigLine(rf)
		prior := f.devices[rf]
		_, unseen := f.unseen[rf]
		f.devices[rf] = &followed{baseline: line.Data, next: now.Add(f.delays[0]), until: now.Add(f.total()),
			earlier: prior != nil && !prior.unchanged || unseen, noted: rt.claimSent(rf) && prior == nil}
	}
	f.budgetAfter = now.Add(f.settle)
	f.mu.Unlock()
	f.rouse()
}

// rouse has the follow-up's loop work out its next step anew; nothing
// without a follow-up.
func (f *followUp) rouse() {
	if f == nil {
		return
	}
	select {
	case f.wake <- struct{}{}:
	default:
	}
}

// changesNothing marks the write to rf just followed (afterWrite) as one
// that changes nothing: each of its radiograms decoded, the C line held
// every value written already before it, and no earlier write to rf is
// still awaited (confirm_config.go). Its follow-up ends at the first
// re-read, unless an earlier write's follow-up was still running or rf is
// unseen: the device may still take that write, and its C line change.
func (f *followUp) changesNothing(rf cube.RFAddress) {
	if f == nil {
		return
	}
	f.mu.Lock()
	if d := f.devices[rf]; d != nil && !d.earlier {
		d.unchanged = true
	}
	f.mu.Unlock()
}

// seenLate takes rf off unseen once its C line shows what a copy or a
// repair sent it that its follow-up did not see.
func (rt *runtime) seenLate(rf cube.RFAddress) {
	f := rt.follow
	if f == nil {
		return
	}
	cfg := rt.client.Snapshot().Config(rf)
	f.mu.Lock()
	defer f.mu.Unlock()
	if sent := f.unseen[rf]; len(sent) > 0 && len(missingConfig(cfg, sent)) == 0 {
		delete(f.unseen, rf)
	}
}

// forget stops following a device the Cube deleted, whose C line a
// re-read would not find any more.
func (f *followUp) forget(rf cube.RFAddress) {
	if f == nil {
		return
	}
	f.mu.Lock()
	delete(f.devices, rf)
	delete(f.unseen, rf)
	f.mu.Unlock()
}

// proxyWriting notes a setpoint a client of the LAN proxy sends, before
// it is queued, as the API notes its own (setpointAsked), and counts its
// room as written to until the function returned is called, once the
// write has ended: by then proxyWrote has registered its confirmation
// (AP ServerLeftovers v1.4, Block 7, D12-A). A write the Cube then
// refuses only drops a re-send or a command of the room checks.
func (rt *runtime) proxyWriting(c cube.RadioCommand) (done func()) {
	if c.Command != cube.RFSetTemperature {
		return func() {}
	}
	room := rt.roomOf(c.Target)
	if room == 0 {
		return func() {}
	}
	rt.confirms.startUnderWay(room) // before the note: no check sees neither
	rt.setpointAsked(c.Target)
	return func() { rt.confirms.endUnderWay(room) }
}

// proxyWrote follows up a radio write that a client of the LAN proxy
// sent, as the API follows up its own: a configuration write (week
// programme, preset temperatures, valve settings, room group) has the C
// line of the device followed, or of every thermostat of the room when it
// was sent to the room, as the original software sends them; a setpoint,
// a key lock and a display mode are confirmed by the devices' L entries
// (confirm.go), which the C line does not hold; every write wants the
// budget refresh.
func (rt *runtime) proxyWrote(c cube.RadioCommand) {
	switch c.Command {
	case cube.RFSetTemperature, cube.RFLockControls, cube.RFSetDisplayMode:
		rt.afterWrite()
		rt.proxyConfirm(c)
	case cube.RFSetWeekProgram, cube.RFSetTemperatures, cube.RFSetValveConfig, cube.RFSetGroupAddress, cube.RFRemoveGroup:
		if c.Target.Room {
			radiators, walls := roomThermostats(rt, c.Target.RoomID)
			rt.afterWrite(append(radiators, walls...)...)
		} else {
			rt.afterWrite(c.Target.RFAddress)
		}
		rt.proxyConfigConfirm(c) // the 0x10, 0x11 and 0x12 that decode
	default:
		rt.afterWrite()
	}
}

// followUps runs the follow-up of one Cube until ctx ends.
func (s *Server) followUps(ctx context.Context, rt *runtime) {
	f := rt.follow
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		now := time.Now()
		due := f.nextDue(now, rt)
		timer.Reset(max(due.Sub(now), 0))
		select {
		case <-ctx.Done():
			return
		case <-f.wake:
			continue
		case <-timer.C:
		}
		s.followUpStep(ctx, rt)
	}
}

// nextDue is when the follow-up has to act next.
func (f *followUp) nextDue(now time.Time, rt *runtime) time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	due := now.Add(time.Hour)
	for _, d := range f.devices {
		if d.next.Before(due) {
			due = d.next
		}
	}
	for _, w := range f.watches {
		if w.next.Before(due) {
			due = w.next
		}
	}
	if at, ok := rt.confirms.nextDue(); ok && at.Before(due) {
		due = at
	}
	if at, ok := rt.nextLapse(now); ok && at.Before(due) {
		due = at
	}
	if len(f.devices) == 0 && !f.budgetAfter.IsZero() {
		at := f.budgetAfter
		if next := f.lastReconnect.Add(f.gap); next.After(at) {
			at = next
		}
		if at.Before(due) {
			due = at
		}
	}
	return due
}

// followUpStep re-reads the C lines that are due, and reconnects for the
// budget when nothing else is left. A re-read counts for the entry that
// was due for it only: a write that arrived meanwhile has replaced the
// entry (afterWrite), and its follow-up is neither counted nor ended. The
// entry is looked up, the open writes judged (judgeConfig) and the
// re-read counted under f.mu, so that no newer write comes in between:
// f.mu is taken before rt.confirms.mu, as in nextDue.
func (s *Server) followUpStep(ctx context.Context, rt *runtime) {
	s.structureStep(ctx, rt)
	s.confirmStep(ctx, rt)
	f := rt.follow
	now := time.Now()
	type dueEntry struct {
		rf cube.RFAddress
		d  *followed
	}
	f.mu.Lock()
	var due []dueEntry
	for rf, d := range f.devices {
		if !d.next.After(now) {
			due = append(due, dueEntry{rf, d})
		}
	}
	f.mu.Unlock()
	w := rt.writer()
	for _, e := range due {
		rf := e.rf
		w.Reread(ctx, rf)
		line, _ := rt.client.Snapshot().ConfigLine(rf)
		f.mu.Lock()
		d := f.devices[rf]
		if d != e.d {
			// A newer write, or the device deleted (forget): the newer
			// write's own re-reads judge what is open.
			f.mu.Unlock()
			continue
		}
		last := d.step+1 >= len(f.delays)
		// What was written, compared field by field where it decoded; else
		// whether the line changed at all.
		check := s.judgeConfig(rt, rf, last)
		// What a copy or a repair sent is waited for too (noteSent).
		sent := rt.sentUnshown(rf)
		check.waiting = check.waiting || sent && !last
		switch {
		case check.expected && !check.waiting && !check.failed && !sent:
			delete(f.devices, rf)
			delete(f.unseen, rf)
			s.log.Info("device configuration taken over by the device", "cube", rt.cubeSerial(), "device", rf)
		case check.expected && !check.waiting && check.failed:
			delete(f.devices, rf) // not confirmed: its unconfirmed event says so
		// Notes that ran out show nothing: without one, only the C line's
		// change counts.
		case !check.expected && !sent && (d.noted && len(rt.sentValues(rf)) > 0 || line.Data != d.baseline):
			delete(f.devices, rf)
			delete(f.unseen, rf)
			s.log.Info("device configuration taken over by the device", "cube", rt.cubeSerial(), "device", rf)
		case d.unchanged && !sent:
			// Nothing to wait for: the budget's reconnect still waits
			// for when the last re-read would have been.
			delete(f.devices, rf)
			if d.until.After(f.budgetAfter) {
				f.budgetAfter = d.until
			}
			s.log.Info("device configuration unchanged by the write, its follow-up ended", "cube", rt.cubeSerial(), "device", rf)
		case last:
			delete(f.devices, rf)
			var missed map[string]any
			if sent {
				missed = rt.sentValues(rf)
			}
			f.unseen[rf] = missed
			s.log.Info("device configuration unchanged after the follow-up", "cube", rt.cubeSerial(), "device", rf)
		default:
			d.step++
			d.next = time.Now().Add(f.delays[d.step])
		}
		f.mu.Unlock()
		s.configEvents(rt, &check)
		for _, ev := range check.events {
			rt.emit(ev)
		}
		// Each re-read is judged at once. A room that is on its way still,
		// by another member, a pending programme or a hold, only lets a
		// warning go that its members agree on; it is judged in full once
		// that ends (congruence.go). Not at the server's end, where a
		// re-read that failed has read nothing.
		if ctx.Err() == nil {
			s.checkMismatches(ctx, rt)
		}
	}
	// No event tells of a pending programme or a hold that ran out.
	if rt.dropLapsed() {
		s.checkMismatches(ctx, rt)
	}

	f.mu.Lock()
	ready := len(f.devices) == 0 && !f.budgetAfter.IsZero() && !now.Before(f.budgetAfter) && !now.Before(f.lastReconnect.Add(f.gap))
	if ready {
		f.budgetAfter = time.Time{}
	}
	f.mu.Unlock()
	if !ready || !f.reconnect {
		return
	}
	if rt.client.Budget().Pending() == 0 {
		return // nothing pending as far as the Cube last said
	}
	f.mu.Lock()
	f.lastReconnect = now
	f.mu.Unlock()
	res := rt.queue.Enqueue(engine.Command{Key: "refresh", Priority: engine.PriorityLow, Reconnect: true}).Wait(ctx)
	if res.Err != nil && ctx.Err() == nil {
		s.log.Warn("budget refresh failed", "cube", rt.cubeSerial(), "error", res.Err)
		return
	}
	s.log.Info("budget refreshed after writes", "cube", rt.cubeSerial(), "pending", rt.client.Budget().Pending())
}
