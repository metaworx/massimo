// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package engine holds the parts that sit between the drivers and the API:
// the command queue, later the arbitration and scheduler.
package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/slogx"
)

// Gateway is what the queue needs from a Cube driver. *cubelan.Client
// satisfies it.
type Gateway interface {
	Send(ctx context.Context, m cube.Message) (cube.Message, error)
	SendRadio(ctx context.Context, m cube.Message) (*cube.SendResult, error)
	Snapshot() *cubelan.Snapshot
	Budget() cubelan.Budget
}

// Priority orders queued commands; higher runs first.
type Priority int

const (
	PriorityLow    Priority = 0 // bulk work such as restores
	PriorityNormal Priority = 1
	PriorityHigh   Priority = 2 // direct user actions
)

// Command is a unit of work for the Cube.
type Command struct {
	// Key coalesces commands: a new command with the same non-empty Key
	// replaces one still waiting in the queue (e.g. "setpoint:room:3").
	Key      string
	Priority Priority
	// Target is the device the radio command addresses; used to decide
	// whether an r: (reset error) must precede it. Zero for none.
	Target cube.RFAddress
	// RoomID with Wakeup set sends z: for the room first, as the original
	// software does before configuration writes.
	RoomID uint8
	Wakeup bool
	// LogRoom is the room a command concerns where RoomID does not say
	// it, for the server's log alone; the queue does not read it.
	LogRoom uint8
	// WakeTarget sends z: for the Target device itself, after the room's
	// wakeup: a room's wakeup reaches only the devices whose C line names
	// the room (the test Cube, firmware 1.1.3, 2026-11-26,
	// docs/cube-protocol.md), so a device in no group, or in another,
	// hears the command's radiograms only after a wakeup of its own.
	WakeTarget bool
	// Lines are sent in order. s: and r: lines are radio commands and
	// consume budget; everything else is a plain Cube command, a z: line
	// among them, which waits for the budget's holds as a radiogram does.
	Lines []cube.Message
	// Passthrough sends the lines exactly as given, for clients of the
	// LAN proxy that speak the Cube protocol themselves: no budget wait,
	// no wakeup or error-reset prelude, no retry, and a discarded reply
	// is reported in Replies rather than as ErrDiscarded.
	Passthrough bool
	// Reconnect, with no Lines, drops the connection to the Cube and
	// waits for a fresh greeting, which re-reads everything the Cube
	// holds; run in queue order, it never cuts off another command. The
	// gateway must support it (see Reconnector).
	Reconnect bool
	// Moved, with Reconnect, is the reconnect for a Cube found at a new
	// address: it drops only a connection to the old one, since the
	// gateway may have dialled the new one already (see Mover).
	Moved bool
	// ID names the request the command belongs to (the server's command
	// row), for the Observer; empty for work of the server's own, which
	// is not observed.
	ID string
	// Asked says who or what asked for the command, set where it is
	// built and read by Options.OnRadio alone: the queue does not look
	// into it.
	Asked any
	// Seq is the queue's number of the command, set by Enqueue, which
	// tells the Observer's calls for one command from another's.
	Seq uint64
	// Wanted, where set, is asked once the command's turn has come and
	// the duty and slot holds have let it pass: false drops it with
	// ErrUnwanted, nothing sent. An automatic correction asks it, so
	// that a newer command or a person's change that came while it
	// waited makes it moot (AP RadioHealth v1.3, Block 8). It is asked
	// too after each wait of a duty-cycle hold, so that a command no
	// longer wanted, such as one whose request has ended, holds up the
	// queue for one wait at most. It is called without the queue's lock
	// held and may ask the queue.
	Wanted func() bool
	// Quiet marks one more try of a command that did not get through: the
	// server's log has no line for it unless it is acknowledged. The queue
	// does not read it.
	Quiet bool
	// Radio marks a command with radio traffic of its own that its lines
	// do not show: a v: with the time, which the Cube answers A: and then
	// pushes to its devices by radio on its own (AP ClockWakeup v1.1,
	// Block 3). Its lines go as plain Cube commands, but it waits for the
	// budget's holds as a radiogram does, and for nothing more: the push's
	// cost is shown to the person before (v1.2, ClockWakeup.D16-A),
	// since a hold until the duty cycle had room for it held the whole queue.
	Radio bool
	// Stamp, where set, builds the command's lines again once the holds
	// and Wanted have let it pass, right before they are sent, in place of
	// Lines: a line that carries the time, such as a v: that sets the
	// Cube's clock, would carry that of its enqueue after a hold (AP
	// ClockWakeup v1.1, Block 3). Lines are what the observer counts.
	Stamp func() ([]cube.Message, error)
}

// Observer is told what becomes of every command with an ID: that it
// joined the queue, that the queue began sending it, and its result,
// also when it was superseded by a newer command with its Key or
// drained at the end. The server writes the commands table with it.
// Enqueued, and Finished for a command it supersedes, are called with
// the queue's lock held, before the command can run, so that they come
// before its Started: they must return at once and not call the queue.
type Observer interface {
	Enqueued(cmd Command)
	Started(cmd Command)
	Finished(cmd Command, res Result)
}

// Reconnector is a Gateway that can drop its connection and wait for a
// fresh greeting. *cubelan.Client satisfies it.
type Reconnector interface {
	Reconnect(ctx context.Context) error
}

// Mover is a Reconnector that can drop only a connection to an address
// it has since left (Command.Moved). *cubelan.Client satisfies it.
type Mover interface {
	ReconnectIfMoved(ctx context.Context) error
}

// Result is the outcome of a Command.
type Result struct {
	Discarded bool // the Cube rejected a radio command (budget exhausted)
	// Retried says the Cube discarded a radio command, and the queue
	// reset the communication error of the devices it reaches and sent
	// it again.
	Retried bool
	Budget  cubelan.Budget
	Err     error
	// Replies holds the Cube's answer to each of the command's Lines, in
	// order, up to the first failure. Radio replies are S lines.
	Replies []cube.Message
	// Sent counts the command's Lines the queue began to send, the one
	// that failed included: a line counted without a reply may have
	// reached the Cube, its answer lost.
	Sent int
}

// Errors reported through Result.Err.
var (
	ErrSuperseded = errors.New("engine: command superseded by a newer one with the same key")
	ErrDiscarded  = errors.New("engine: command discarded by the cube")
	// ErrUnwanted is the result of a command its Wanted dropped.
	ErrUnwanted = errors.New("engine: command no longer wanted when its turn came")
)

// Ticket lets the caller wait for a command's result.
type Ticket struct {
	done chan Result
}

// Wait blocks until the command finished or ctx ends.
func (t *Ticket) Wait(ctx context.Context) Result {
	select {
	case r := <-t.done:
		return r
	case <-ctx.Done():
		return Result{Err: ctx.Err()}
	}
}

// Done returns a channel that receives the result once.
func (t *Ticket) Done() <-chan Result { return t.done }

// Options tune the queue's policy.
type Options struct {
	// MaxDutyPct is the duty cycle above which radio commands wait. The
	// Cube reports 0..100.
	MaxDutyPct int
	// DutyWait is how long radio commands wait while the duty cycle is
	// at MaxDutyPct before the queue reads the Cube's budget again: by a
	// reconnect, which costs no radio time, where the gateway can, else
	// from the next command's reply. The duty cycle falls within the hour,
	// probably the share of the last 60 minutes (docs/cube-protocol.md),
	// so the queue does not wait for the next full hour.
	// DefaultDutyWait where 0.
	DutyWait time.Duration
	// MinFreeSlots is the number of free memory slots below which radio
	// commands wait, so unreachable devices cannot fill the Cube's memory.
	MinFreeSlots int
	// SlotWait is how long to wait for slots to free up before sending
	// one command anyway (which refreshes the numbers).
	SlotWait time.Duration
	// Gap is the pause between consecutive commands.
	Gap time.Duration
	// RadioBurst and RadioEvery are the rate of the radio lines the queue
	// keeps to (pace.go); the constants of those names where 0.
	RadioBurst int
	RadioEvery time.Duration
	// WakeupSeconds is the z: duration before configuration writes.
	WakeupSeconds uint8
	Logger        *slog.Logger
	// Now exists for tests.
	Now func() time.Time
	// Observer, when set, is told of every command with an ID; the
	// queue's own lines of such a command's outcome go to debug then,
	// since the observer records it.
	Observer Observer
	// OnRadio, when set, is called right before each radio line of a
	// command's Lines is sent, after every hold and prelude, a line sent
	// again after a reset too; the r: resets of the queue's own are not
	// its lines. The function it returns, where not nil, is told what
	// became of that send: the Cube's S line, or the error. Both run in
	// the queue: they must not block, wait for the store or call the
	// queue.
	OnRadio func(cmd Command, line cube.Message) func(*cube.SendResult, error)
	// OnHold, when set, is told of each time radio commands wait for the
	// duty cycle or for free memory slots, and the queue's own warning of
	// it goes to debug.
	OnHold func(Hold)
}

// Hold is a wait of the radio commands: Reason HoldDutyCycle until
// Until, when the budget is read again, with the duty cycle at DutyPct,
// or HoldMemorySlots for Wait, with FreeSlots free.
type Hold struct {
	Reason    string
	DutyPct   int
	FreeSlots int
	Until     time.Time
	Wait      time.Duration
}

// The reasons of a Hold.
const (
	HoldDutyCycle   = "duty_cycle"
	HoldMemorySlots = "memory_slots"
)

// stepLog takes the queue's lines of a command's outcome: at debug
// where an observer records the command.
func (q *Queue) stepLog(cmd Command) *slog.Logger {
	if cmd.ID != "" && q.opts.Observer != nil {
		return q.quiet
	}
	return q.opts.Logger
}

// holdLog takes the queue's warning of a hold: at debug where OnHold
// records it.
func (q *Queue) holdLog() *slog.Logger {
	if q.opts.OnHold != nil {
		return q.quiet
	}
	return q.opts.Logger
}

func (o *Options) defaults() {
	if o.MaxDutyPct == 0 {
		o.MaxDutyPct = 95
	}
	if o.MinFreeSlots == 0 {
		o.MinFreeSlots = 5
	}
	if o.SlotWait == 0 {
		o.SlotWait = 5 * time.Minute
	}
	if o.Gap == 0 {
		o.Gap = 200 * time.Millisecond
	}
	if o.RadioBurst == 0 {
		o.RadioBurst = RadioBurst
	}
	if o.RadioEvery == 0 {
		o.RadioEvery = RadioEvery
	}
	if o.WakeupSeconds == 0 {
		o.WakeupSeconds = 30
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.DutyWait == 0 {
		o.DutyWait = DefaultDutyWait
	}
}

// DefaultDutyWait is how long radio commands wait at a full duty cycle
// before the budget is read again, where Options.DutyWait is 0.
const DefaultDutyWait = 10 * time.Minute

type entry struct {
	cmd    Command
	ticket *Ticket
	seq    uint64
	// begun says that the queue has begun to send it, past the holds, or
	// has its result: Withdraw leaves it alone from then on.
	begun bool
}

// Queue serialises commands to one Cube and enforces the radio budget.
type Queue struct {
	gw   Gateway
	opts Options
	// quiet is opts.Logger at debug, for the lines an observer or OnHold
	// records as well.
	quiet *slog.Logger

	mu      sync.Mutex
	items   []*entry
	seq     uint64
	wake    chan struct{}
	inFlght *entry

	// radioFull is when the radio rate allows a whole burst again
	// (pace.go); Run's goroutine alone.
	radioFull time.Time
}

// NewQueue creates a queue for gw; Run starts it.
func NewQueue(gw Gateway, opts Options) *Queue {
	opts.defaults()
	return &Queue{gw: gw, opts: opts, quiet: slogx.AtDebug(opts.Logger), wake: make(chan struct{}, 1)}
}

// Enqueue adds a command and returns its ticket. A waiting command with
// the same Key is replaced and resolved with ErrSuperseded.
func (q *Queue) Enqueue(cmd Command) *Ticket {
	t := &Ticket{done: make(chan Result, 1)}
	q.mu.Lock()
	if cmd.Key != "" {
		kept := q.items[:0]
		for _, e := range q.items {
			if e.cmd.Key == cmd.Key {
				e.ticket.done <- Result{Err: ErrSuperseded}
				q.observe(e.cmd, func(o Observer) { o.Finished(e.cmd, Result{Err: ErrSuperseded}) })
				continue
			}
			kept = append(kept, e)
		}
		q.items = kept
	}
	q.seq++
	cmd.Seq = q.seq
	// Told before Run can take the command, so that the observer has
	// recorded it when Started and Finished come.
	q.observe(cmd, func(o Observer) { o.Enqueued(cmd) })
	q.items = append(q.items, &entry{cmd: cmd, ticket: t, seq: q.seq})
	q.mu.Unlock()
	select {
	case q.wake <- struct{}{}:
	default:
	}
	return t
}

// Withdraw takes a command of which nothing was sent yet out of the
// queue, one waiting for its turn or one held for the radio budget, and
// resolves its ticket with err, as Finished tells the observer; it
// reports whether it did. A command the queue has begun to send, or ran,
// is left alone, and its ticket gets its result.
func (q *Queue) Withdraw(t *Ticket, err error) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, e := range q.items {
		if e.ticket == t {
			q.items = append(q.items[:i], q.items[i+1:]...)
			e.ticket.done <- Result{Err: err}
			q.observe(e.cmd, func(o Observer) { o.Finished(e.cmd, Result{Err: err}) })
			return true
		}
	}
	if e := q.inFlght; e != nil && e.ticket == t && !e.begun {
		q.inFlght = nil // begin tells Run that it is gone
		e.ticket.done <- Result{Err: err}
		q.observe(e.cmd, func(o Observer) { o.Finished(e.cmd, Result{Err: err}) })
		return true
	}
	return false
}

// begin marks e, the command in flight, so that it cannot be withdrawn
// any more; false where it was withdrawn meanwhile, its ticket and the
// observer told by then.
func (q *Queue) begin(e *entry) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.inFlght != e {
		return false
	}
	e.begun = true
	return true
}

// Len returns the number of waiting commands.
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

func (q *Queue) next() *entry {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return nil
	}
	sort.SliceStable(q.items, func(i, j int) bool {
		if q.items[i].cmd.Priority != q.items[j].cmd.Priority {
			return q.items[i].cmd.Priority > q.items[j].cmd.Priority
		}
		return q.items[i].seq < q.items[j].seq
	})
	e := q.items[0]
	q.items = q.items[1:]
	q.inFlght = e
	return e
}

// Run processes commands until ctx ends. Waiting commands are then
// resolved with ctx.Err().
func (q *Queue) Run(ctx context.Context) error {
	defer func() { q.drain(ctx.Err()) }()
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		e := q.next()
		if e == nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-q.wake:
				continue
			}
		}
		q.observe(e.cmd, func(o Observer) { o.Started(e.cmd) })
		res := q.execute(ctx, e)
		if !q.begin(e) {
			continue
		}
		q.observe(e.cmd, func(o Observer) { o.Finished(e.cmd, res) })
		// Out of flight before its result goes out, so that whoever
		// holds the result never finds the command waiting or running
		// (Pending, Concerns) (AP SteadyTests v1.5, Block 29).
		q.mu.Lock()
		q.inFlght = nil
		q.mu.Unlock()
		e.ticket.done <- res
		q.sleep(ctx, q.opts.Gap)
	}
}

func (q *Queue) drain(err error) {
	q.mu.Lock()
	items := q.items
	q.items = nil
	q.mu.Unlock()
	for _, e := range items {
		e.ticket.done <- Result{Err: err}
		q.observe(e.cmd, func(o Observer) { o.Finished(e.cmd, Result{Err: err}) })
	}
}

// observe tells the Observer about a command with an ID.
func (q *Queue) observe(cmd Command, call func(Observer)) {
	if cmd.ID != "" && q.opts.Observer != nil {
		call(q.opts.Observer)
	}
}

func (q *Queue) sleep(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func isRadio(m cube.Message) bool { return m.Type == 's' || m.Type == 'r' }

// wakeUp sends a wakeup of the queue's duration to target in scope, a room
// or a device, logs it as what with attrs, and keeps the gap after it.
func (q *Queue) wakeUp(ctx context.Context, scope cube.WakeupScope, target, what string, attrs ...any) error {
	wake := cube.CmdWakeup(q.opts.WakeupSeconds, scope, target)
	reply, err := q.gw.Send(ctx, wake)
	if err != nil {
		return fmt.Errorf("wakeup: %w", err)
	}
	q.opts.Logger.Info(what, append(attrs, "command", wake.String(), "reply", reply.String())...)
	q.sleep(ctx, q.opts.Gap)
	return nil
}

// execute runs one command with the budget policy and the preludes the
// original software uses. Of one withdrawn while it was held it sends
// nothing, and its result counts for nothing (begin).
func (q *Queue) execute(ctx context.Context, e *entry) Result {
	cmd := e.cmd
	var res Result
	if cmd.Reconnect {
		if !q.begin(e) {
			return res
		}
		rc, ok := q.gw.(Reconnector)
		if !ok {
			return Result{Err: errors.New("engine: the gateway cannot reconnect"), Budget: q.gw.Budget()}
		}
		// Bounded, so that a Cube that does not come back cannot hold up
		// the queue; the commands after it then fail until it does.
		rctx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		if m, ok := q.gw.(Mover); ok && cmd.Moved {
			return Result{Err: m.ReconnectIfMoved(rctx), Budget: q.gw.Budget()}
		}
		return Result{Err: rc.Reconnect(rctx), Budget: q.gw.Budget()}
	}
	needsRadio, radiograms, wakes := false, false, false
	for _, l := range cmd.Lines {
		needsRadio = needsRadio || isRadio(l)
		radiograms = radiograms || l.Type == 's'
		wakes = wakes || l.Type == 'z'
	}
	// A command of r: lines alone, the Cube's bookkeeping, takes no memory
	// slot and no air time (docs/cube-protocol.md), so it passes both
	// holds: an automatic reset does not wait behind a Cube whose slots are
	// few (AP RadioHealth v1.2, D183-B). A wakeup is radio traffic, and
	// waits: the queue's own before a command's radio lines, and a z: line
	// of the command's, a wakeup on demand, which cost about 3 points of
	// the duty cycle and held a slot for at least a minute on hardware
	// (docs/cube-protocol.md; AP ClockWakeup v1.1, Block 2). So does a
	// command with radio traffic of its own not in its lines (Radio,
	// Block 3), for these holds alone (v1.2, ClockWakeup.D16-A).
	if !cmd.Passthrough && (radiograms || wakes || cmd.Radio || needsRadio && (cmd.Wakeup || cmd.WakeTarget)) {
		if err := q.waitForBudget(ctx, cmd.Wanted); err != nil {
			return Result{Err: err, Budget: q.gw.Budget()}
		}
	}
	if cmd.Wanted != nil && !cmd.Wanted() {
		return Result{Err: ErrUnwanted, Budget: q.gw.Budget()}
	}
	if !q.begin(e) {
		// Its reply would have told the free slots after the hold: they are
		// read again, so that the next command is not held for old numbers.
		if q.Holding() {
			q.rereadBudget(ctx)
		}
		return res
	}
	if cmd.Stamp != nil {
		lines, err := cmd.Stamp()
		if err != nil {
			return Result{Err: err, Budget: q.gw.Budget()}
		}
		cmd.Lines = lines
	}
	if cmd.Wakeup && !cmd.Passthrough {
		if err := q.wakeUp(ctx, cube.WakeupRoom, fmt.Sprintf("%02x", cmd.RoomID), "room woken up", "room", cmd.RoomID); err != nil {
			return Result{Err: err, Budget: q.gw.Budget()}
		}
	}
	if cmd.WakeTarget && cmd.Target != 0 && !cmd.Passthrough {
		if err := q.wakeUp(ctx, cube.WakeupDevice, cmd.Target.String(), "device woken up", "device", cmd.Target); err != nil {
			return Result{Err: err, Budget: q.gw.Budget()}
		}
	}
	// The prelude's resets, as PreludeOf names them, by which a repair's
	// preview counts them too (AP RadioHealth v1.3, D204-A).
	pre := PreludeOf(q.gw.Snapshot(), cmd)
	if pre.Target != 0 {
		if _, err := q.sendRadio(ctx, cube.CmdResetError(pre.Target), !cmd.Passthrough); err != nil {
			return Result{Err: fmt.Errorf("reset the communication error: %w", err), Budget: q.gw.Budget()}
		}
		q.opts.Logger.Info("communication error reset before a command", "device", pre.Target, "room", cmd.RoomID)
		q.sleep(ctx, q.opts.Gap)
	}
	for _, room := range pre.Rooms {
		if err := q.resetMembers(ctx, room, pre.Members[room], !cmd.Passthrough); err != nil {
			return Result{Err: fmt.Errorf("reset the communication error: %w", err), Budget: q.gw.Budget()}
		}
	}
	for _, rf := range pre.Addressees {
		if resetForRoom(pre.Members, rf) {
			continue
		}
		if err := q.resetAddressee(ctx, rf, !cmd.Passthrough); err != nil {
			return Result{Err: fmt.Errorf("reset the communication error: %w", err), Budget: q.gw.Budget()}
		}
	}
	members, addressees := pre.Members, pre.Addressees
	for i, l := range cmd.Lines {
		if i > 0 {
			q.sleep(ctx, q.opts.Gap)
		}
		res.Sent = i + 1
		if !isRadio(l) {
			reply, err := q.gw.Send(ctx, l)
			if err != nil {
				res.Err = err
				break
			}
			res.Replies = append(res.Replies, reply)
			continue
		}
		r, err := q.sendLine(ctx, cmd, l)
		if err != nil {
			res.Err = err
			break
		}
		if cmd.Passthrough {
			res.Replies = append(res.Replies, sendResultLine(r))
			res.Discarded = res.Discarded || r.Discarded
			q.stepLog(cmd).Info("proxy client's command sent", "command", l.String(), "discarded", r.Discarded,
				"duty_pct", r.DutyCycle, "free_slots", r.FreeMemorySlots)
			continue
		}
		room, dev := lineRoom(l), lineDevice(l)
		again, direct := members[room], dev != 0 && slices.Contains(addressees, dev)
		if r.Discarded && (cmd.Target != 0 || len(again) > 0 || direct) {
			// Observed on hardware: a command to a device with a
			// communication error is discarded unless r: was sent first.
			// Reset once and retry: the target, the flagged members of
			// the room a room-flagged line names, and the flagged device a
			// direct line addresses, those the prelude reset.
			q.stepLog(cmd).Info("command discarded, resetting the communication error and retrying", "target", cmd.Target, "room", room, "command", l.String(),
				"duty_pct", r.DutyCycle, "free_slots", r.FreeMemorySlots)
			res.Retried = true
			if cmd.Target != 0 {
				if _, err := q.sendRadio(ctx, cube.CmdResetError(cmd.Target), !cmd.Passthrough); err != nil {
					res.Err = err
					break
				}
				q.sleep(ctx, q.opts.Gap)
			}
			if err := q.resetMembers(ctx, room, again, !cmd.Passthrough); err != nil {
				res.Err = err
				break
			}
			if direct {
				if err := q.resetAddressee(ctx, dev, !cmd.Passthrough); err != nil {
					res.Err = err
					break
				}
			}
			if r, err = q.sendLine(ctx, cmd, l); err != nil {
				res.Err = err
				break
			}
		}
		res.Replies = append(res.Replies, sendResultLine(r))
		if !r.Discarded {
			q.stepLog(cmd).Info("command accepted by the cube", "target", cmd.Target, "command", l.String(),
				"duty_pct", r.DutyCycle, "free_slots", r.FreeMemorySlots)
		}
		if r.Discarded {
			q.stepLog(cmd).Warn("command discarded by the cube", "target", cmd.Target, "command", l.String(),
				"duty_pct", r.DutyCycle, "free_slots", r.FreeMemorySlots)
			res.Discarded = true
			res.Err = ErrDiscarded
			break
		}
	}
	res.Budget = q.gw.Budget()
	return res
}

// sendLine sends a radio line of cmd's, telling OnRadio of it before and
// of its result after.
func (q *Queue) sendLine(ctx context.Context, cmd Command, l cube.Message) (*cube.SendResult, error) {
	if !cmd.Passthrough {
		// Held before OnRadio is told: it is told right before the send.
		if err := q.holdForRate(ctx); err != nil {
			return nil, err
		}
	}
	var done func(*cube.SendResult, error)
	if q.opts.OnRadio != nil {
		done = q.opts.OnRadio(cmd, l)
	}
	r, err := q.sendRadio(ctx, l, false)
	if done != nil {
		done(r, err)
	}
	return r, err
}

// sendResultLine rebuilds the S line the Cube answered with.
func sendResultLine(r *cube.SendResult) cube.Message {
	d := 0
	if r.Discarded {
		d = 1
	}
	return cube.Message{Type: 'S', Data: fmt.Sprintf("%02x,%d,%02x", r.DutyCycle, d, r.FreeMemorySlots)}
}

// Prelude is what the queue sends before a command's lines: an r: for
// each device whose communication error would make the Cube hold the
// command back (AP RadioHealth v1.2, Block 2, D182-A). PreludeOf gives
// it, which the queue runs before each command and a repair's preview
// counts by (AP RadioHealth v1.3, D204-A), so that the two cannot
// differ.
type Prelude struct {
	// Target is the command's Target where its error flag is set, else
	// zero.
	Target cube.RFAddress
	// Rooms are the rooms the command's room-flagged s: lines name, in
	// their order, and Members by room the flagged members each reaches,
	// in the Cube's order.
	Rooms   []uint8
	Members map[uint8][]cube.RFAddress
	// Addressees are the flagged devices the command's direct s: lines
	// address, in the order the lines name them, each once, a member of
	// Members included: the prelude resets it for its room, and a retry
	// of its direct line resets it again.
	Addressees []cube.RFAddress
}

// Resets are the devices the prelude sends an r: for, in its order:
// the Target, each room's members, then the addressees no room's reset
// covers, each once.
func (p Prelude) Resets() []cube.RFAddress {
	var out []cube.RFAddress
	if p.Target != 0 {
		out = append(out, p.Target)
	}
	for _, room := range p.Rooms {
		out = append(out, p.Members[room]...)
	}
	for _, rf := range p.Addressees {
		if !resetForRoom(p.Members, rf) {
			out = append(out, rf)
		}
	}
	return out
}

// PreludeOf gives the resets the queue's prelude sends before cmd, by
// the flags snap shows, without sending anything: the Target where its
// communication error is set; for each room a room-flagged s: line
// names, its members whose error flag is set (RadioHealth.D110-A),
// since such a line sets every device whose C line names the room,
// whichever member its header names (docs/cube-protocol.md, 2026-11-15);
// the flagged devices a direct s: line addresses (RadioHealth.D182-A),
// as the room configuration write's 0x11 and 0x12 to each thermostat do.
// The original software resets every flagged device in a command's scope the
// same way. The Target and the devices of the command's own r:
// lines (cubeio's removals and moves) are no member's or addressee's reset.
// Only the communication error, byte 5's 0x08, counts:
// the Cube's last radiogram to the device failed, and it may hold back the next
// one until an r:; the link error (byte 6's 0x40) is the device's own report of
// its partners, which r: does not touch (RadioHealth.D111-A).
// A command without radio lines, a LAN client's (Passthrough) and a reconnect
// have no prelude.
func PreludeOf(snap *cubelan.Snapshot, cmd Command) Prelude {
	var p Prelude
	if cmd.Passthrough || cmd.Reconnect || !slices.ContainsFunc(cmd.Lines, isRadio) {
		return p
	}
	if cmd.Target != 0 && inError(snap, cmd.Target) {
		p.Target = cmd.Target
	}
	skip := ownResets(cmd)
	for _, l := range cmd.Lines {
		if room := lineRoom(l); room != 0 && !slices.Contains(p.Rooms, room) {
			p.Rooms = append(p.Rooms, room)
		}
		if rf := lineDevice(l); rf != 0 && !skip[rf] && !slices.Contains(p.Addressees, rf) && inError(snap, rf) {
			p.Addressees = append(p.Addressees, rf)
		}
	}
	if len(p.Rooms) == 0 {
		return p
	}
	p.Members = map[uint8][]cube.RFAddress{}
	for _, rf := range snap.Devices() {
		c := snap.Config(rf)
		if c == nil || c.Type == cube.DeviceCube || skip[rf] || !slices.Contains(p.Rooms, c.RoomID) {
			continue
		}
		if inError(snap, rf) {
			p.Members[c.RoomID] = append(p.Members[c.RoomID], rf)
		}
	}
	return p
}

// inError reports whether rf's communication error, the error flag
// (byte 5's 0x08), is set in snap.
func inError(snap *cubelan.Snapshot, rf cube.RFAddress) bool {
	st, ok := snap.State(rf)
	return ok && st.Error
}

// ownResets is the set of devices a command resets itself: its Target,
// by the prelude, and the devices of its own r: lines (cubeio's
// removals and moves).
func ownResets(cmd Command) map[cube.RFAddress]bool {
	skip := map[cube.RFAddress]bool{cmd.Target: true}
	for _, l := range cmd.Lines {
		if l.Type != 'r' {
			continue
		}
		addrs, _ := cube.ParseResetError(l.Data)
		for _, a := range addrs {
			skip[a] = true
		}
	}
	return skip
}

// resetForRoom reports whether rf is among the flagged members the
// prelude reset for a room.
func resetForRoom(members map[uint8][]cube.RFAddress, rf cube.RFAddress) bool {
	for _, devs := range members {
		if slices.Contains(devs, rf) {
			return true
		}
	}
	return false
}

// resetMembers sends one r: for each of devs, flagged members of room,
// and logs each.
func (q *Queue) resetMembers(ctx context.Context, room uint8, devs []cube.RFAddress, hold bool) error {
	for _, rf := range devs {
		if _, err := q.sendRadio(ctx, cube.CmdResetError(rf), hold); err != nil {
			return err
		}
		q.opts.Logger.Info("communication error reset before a room command", "device", rf, "room", room)
		q.sleep(ctx, q.opts.Gap)
	}
	return nil
}

// resetAddressee sends one r: for rf, a flagged device a direct line of
// the command addresses, and logs it with the room of its C line.
func (q *Queue) resetAddressee(ctx context.Context, rf cube.RFAddress, hold bool) error {
	if _, err := q.sendRadio(ctx, cube.CmdResetError(rf), hold); err != nil {
		return err
	}
	var room uint8
	if c := q.gw.Snapshot().Config(rf); c != nil {
		room = c.RoomID
	}
	q.opts.Logger.Info("communication error reset before a command", "device", rf, "room", room)
	q.sleep(ctx, q.opts.Gap)
	return nil
}

// lineRoom is the room a room-flagged s: line names; 0 for any other
// line.
func lineRoom(l cube.Message) uint8 {
	if l.Type != 's' {
		return 0
	}
	rc, err := cube.ParseRadioCommand(l.Data)
	if err != nil || !rc.Target.Room {
		return 0
	}
	return rc.Target.RoomID
}

// LineRoom is the room a room-flagged s: line names; 0 for any other
// line (lineRoom, for the server's log).
func LineRoom(l cube.Message) uint8 { return lineRoom(l) }

// lineDevice is the device an s: line without the room flag addresses;
// 0 for any other line.
func lineDevice(l cube.Message) cube.RFAddress {
	if l.Type != 's' {
		return 0
	}
	rc, err := cube.ParseRadioCommand(l.Data)
	if err != nil || rc.Target.Room {
		return 0
	}
	return rc.Target.RFAddress
}

// Concerns reports whether a command of Massimo's own that is waiting
// or in flight addresses rf or its room (the room of its C line): by
// its Target or its RoomID, or by one of its lines, a room-flagged s:
// by its room, any other s: or an r: by its device. Commands of the
// LAN proxy's clients (Passthrough) and reconnects do not count. The
// server's automatic resets ask it, so that they leave a device alone
// while a command to it or its room may reset it (AP RadioHealth v1.2,
// Block 4).
func (q *Queue) Concerns(rf cube.RFAddress) bool {
	var room uint8
	if c := q.gw.Snapshot().Config(rf); c != nil {
		room = c.RoomID
	}
	q.mu.Lock()
	cmds := make([]Command, 0, len(q.items)+1)
	for _, e := range q.items {
		cmds = append(cmds, e.cmd)
	}
	if q.inFlght != nil {
		cmds = append(cmds, q.inFlght.cmd)
	}
	q.mu.Unlock()
	for _, cmd := range cmds {
		if concerns(cmd, rf, room) {
			return true
		}
	}
	return false
}

// concerns reports whether cmd addresses rf or room (0 for none).
func concerns(cmd Command, rf cube.RFAddress, room uint8) bool {
	if cmd.Passthrough || cmd.Reconnect {
		return false
	}
	if cmd.Target == rf || room != 0 && cmd.RoomID == room {
		return true
	}
	for _, l := range cmd.Lines {
		switch l.Type {
		case 's':
			rc, err := cube.ParseRadioCommand(l.Data)
			if err == nil && (rc.Target.Room && room != 0 && rc.Target.RoomID == room || !rc.Target.Room && rc.Target.RFAddress == rf) {
				return true
			}
		case 'r':
			addrs, _ := cube.ParseResetError(l.Data)
			if slices.Contains(addrs, rf) {
				return true
			}
		}
	}
	return false
}

// rereadBudget reads the Cube's budget again by reconnecting, which
// costs no radio time: the Cube sends its H line with the duty cycle and
// the free slots at every connection. It reports false where the gateway
// cannot reconnect or the reconnect failed.
func (q *Queue) rereadBudget(ctx context.Context) bool {
	rc, ok := q.gw.(Reconnector)
	if !ok {
		return false
	}
	rctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if err := rc.Reconnect(rctx); err != nil {
		q.opts.Logger.Warn("radio budget not read again", "error", err)
		return false
	}
	return true
}

// onHold tells OnHold, where set, that the radio commands wait.
func (q *Queue) onHold(h Hold) {
	if q.opts.OnHold != nil {
		q.opts.OnHold(h)
	}
}

// waitForBudget blocks while the duty cycle or free slots are exhausted:
// at a full duty cycle for DutyWait at a time, reading the budget again
// after each, until it has fallen or cannot be read again, or wanted,
// where set, says no. execute asks it for a command with a radiogram, a
// wakeup, its own or a z: line, or radio traffic of its own (Radio), not
// for r: lines alone.
func (q *Queue) waitForBudget(ctx context.Context, wanted func() bool) error {
	b := q.gw.Budget()
	for b.DutyCyclePct >= q.opts.MaxDutyPct {
		until := q.opts.Now().Add(q.opts.DutyWait)
		q.onHold(Hold{Reason: HoldDutyCycle, DutyPct: b.DutyCyclePct, Until: until})
		q.holdLog().Warn("radio duty cycle exhausted, holding radio commands until the budget is read again", "duty_pct", b.DutyCyclePct, "until", until)
		q.sleep(ctx, q.opts.DutyWait)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if wanted != nil && !wanted() {
			return ErrUnwanted
		}
		if !q.rereadBudget(ctx) {
			break // the next command's reply reads it
		}
		b = q.gw.Budget()
	}
	if b.UpdatedAt.IsZero() {
		return nil // nothing known yet; the first command tells us
	}
	if b.FreeMemorySlots < q.opts.MinFreeSlots {
		q.onHold(Hold{Reason: HoldMemorySlots, FreeSlots: b.FreeMemorySlots, Wait: q.opts.SlotWait})
		q.holdLog().Warn("few free memory slots on the cube, holding radio commands", "free", b.FreeMemorySlots, "wait", q.opts.SlotWait)
		q.sleep(ctx, q.opts.SlotWait)
		return ctx.Err()
	}
	return nil
}
