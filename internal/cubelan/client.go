// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package cubelan is the driver for a MAX! Cube reached over the LAN
// (TCP port 62910). It keeps one persistent connection, because the Cube
// accepts a single client at a time and has been observed to lose its
// configuration when clients connect and disconnect too often.
package cubelan

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/slogx"
)

// Options configure a Client.
type Options struct {
	Addr         string        // host[:port]; the default port is 62910
	PollInterval time.Duration // how often to request the device list; 0 disables polling
	ReplyTimeout time.Duration // how long to wait for a command's reply
	Logger       *slog.Logger
	Dialer       func(ctx context.Context, addr string) (net.Conn, error) // for tests; nil uses net.Dialer
	// Backoff is the wait after the first failed attempt; it doubles
	// with each failure to about a minute. 0 is one second; the tests
	// set less.
	Backoff time.Duration
	// RemindEvery is how often a Cube that stays unreachable is warned
	// of again. 0 is a day; the tests set less.
	RemindEvery time.Duration
	// EventLines says that the caller writes a line of its own for each
	// event (serve's server, which logs every event it keeps): the
	// client's lines of a connection, a loss, a device paired and a
	// device forgotten go to debug then, so that the log says each once.
	EventLines bool
	// Hold is how long a lost connection is held open, so that it
	// resumes when the network is back (hold.go): 0 is DefaultHold, a
	// negative value holds nothing. Without polling nothing is held.
	Hold time.Duration
	// HoldHeard ends a hold once discovery has heard the Cube (Heard)
	// this long without the connection resuming; 0 is DefaultHoldHeard.
	HoldHeard time.Duration

	// readSpare is readDeadline's margin over three polls: 0 is 30 s;
	// tests set less.
	readSpare time.Duration
}

// Client is a persistent, reconnecting connection to one Cube.
type Client struct {
	opts Options
	snap *Snapshot
	log  *slog.Logger
	// evlog writes the client's lines of its events: log, or log at
	// debug where the caller writes each event's own line
	// (Options.EventLines).
	evlog *slog.Logger
	evs   chan Event
	ready chan struct{} // closed when the first greeting is complete
	once  sync.Once
	// greetedOnce is set by the first complete greeting: a later one is
	// after a loss or a reconnect asked for (EventConnected's Cause).
	greetedOnce atomic.Bool

	mu       sync.Mutex
	conn     net.Conn
	connAddr string // the address conn was dialled at
	// connEnded is set when the reader of conn has ended: nothing more
	// is read on it, so a command written now waits for a reply that
	// cannot come. It is cleared with each new conn.
	connEnded bool
	pending   *pendingReply
	// turn, of capacity 1, is held by the Send whose command waits for
	// its reply, from before the write until Send returns: one command
	// at a time, as the Cube answers them.
	turn    chan struct{}
	writeMu sync.Mutex
	budget  budgetTracker
	// greeted is closed, and replaced, whenever a greeting is complete.
	greeted chan struct{}
	// reconnecting marks a connection closed on purpose by Reconnect.
	reconnecting atomic.Bool
	// online is set while a connection is up and its greeting complete.
	// It is stored through setOnline alone, which tells Changed.
	online atomic.Bool
	// lost is set from a loss to the next complete greeting or a held
	// connection's resumption, see Lost. It is stored through setLost
	// alone, which tells Changed and keeps LostSince with it.
	lost atomic.Bool
	// changeMu guards changed, lostSince and lastLoss, and holds each
	// store of online and lost together with the close it brings
	// (setState), and a store of lost with lostSince (setLost). A
	// greeting takes it under mu; nothing takes mu under it.
	changeMu sync.Mutex
	// changed is closed, and replaced, at each change of online or lost
	// (Changed).
	changed chan struct{}
	// lostSince is the time of the current loss, zero while lost is not
	// set (LostSince); lastLoss is the time of the latest loss, kept
	// after it ends, so that the next one is later.
	lostSince, lastLoss time.Time
	// inclusion is the pairing state, see inclusion.go.
	inclusion inclusion
	// held is set while a lost connection is held open (hold.go).
	held atomic.Bool
	// heardMu guards what discovery heard (Heard) and the hold's end. A
	// greeting takes it under mu (greet, endReboot); nothing takes mu
	// under it.
	heardMu     sync.Mutex
	lastHeard   time.Time // discovery last heard the Cube at its address
	heardInHold time.Time // first heard since the hold began
	holdUntil   time.Time // the hold ends then at the latest
	lostAt      time.Time // the held connection was lost then
	// The link state's record (link.go): whether our side ended the last
	// connection, the dials that timed out in a row since one and when
	// the first of them did, and the state last logged.
	lastEndOurs  bool
	timeouts     int
	timeoutSince time.Time
	linkLogged   LinkState
	// rebootAt and rebootUntil: a reboot was sent then, and is waited
	// for until then (reboot.go).
	rebootAt, rebootUntil time.Time
	// warned holds what fold has warned of, for the client's whole run:
	// a C line kept as received by its text, and the entry at 000000
	// (zeroEntryKey); see warnOnce and forgetWarned. warnMu guards it.
	warnMu sync.Mutex
	warned map[string]bool

	addrMu sync.Mutex
	addr   string        // host:port; "" until known, see SetAddress
	hasAdr chan struct{} // closed once addr is set
	// wake cuts Run's wait between two dials short: a new address, or
	// a Reconnect while disconnected.
	wake chan struct{}
	// beforeApply, set by a test before Run, is called with each line
	// right before it goes into the snapshot; nil otherwise.
	beforeApply func(cube.Message)
	// atGreeting is a test hook: set by a test before Run, it is called
	// at each complete greeting right after Connected turns true, with
	// c.mu held, so that it must not take c.mu; nil otherwise.
	atGreeting func()
	// probeSilent says whether a connection's keepalive probes went
	// unanswered, looked at every probeEvery while nothing is held:
	// keepaliveSilent on Linux, nil elsewhere; tests set their own.
	probeSilent func(net.Conn) bool
	probeEvery  time.Duration

	// emitMu makes emit's numbering (Event.Seq) the order of evs; sent
	// is the Seq of the last event put on evs, and handling counts the
	// Cube's lines being handled, those ApplyLocal takes included: for
	// tests (EventCounts). sent and handling change nothing the client
	// does; emitMu, one emit at a time, also keeps two emits on a full
	// channel from losing the newer event, which a drop of the oldest
	// now always makes room for.
	emitMu   sync.Mutex
	sent     atomic.Uint64
	handling atomic.Int64
}

type pendingReply struct {
	want byte
	left int // replies still due: one, or one A per device of a t:
	ch   chan cube.Message
}

// Errors returned by Send.
var (
	ErrNotConnected = errors.New("cubelan: not connected")
	// ErrBusy is the poll's: it finds another command waiting for its
	// reply and sends nothing. Send itself waits its turn.
	ErrBusy = errors.New("cubelan: another command is waiting for its reply")
	// ErrReplyTimeout is the errors.Is target of Send's error for a
	// command the Cube did not answer within the reply timeout, whose
	// own text names the reply and the command (replyTimeout): the API
	// gives it its code by it (AP ErrorCodes, Block 5).
	ErrReplyTimeout = errors.New("cubelan: no reply within the reply timeout")
)

// unsentError marks Send's error for a command that was not written.
type unsentError struct{ err error }

func (e *unsentError) Error() string { return e.err.Error() }
func (e *unsentError) Unwrap() error { return e.err }

// errNotSent is ErrNotConnected for a command that was not written.
var errNotSent error = &unsentError{ErrNotConnected}

// Unsent reports whether err is Send's for a command that certainly was
// not written to the Cube. An ErrNotConnected without it says nothing of
// that: the connection may have ended under the wait for the reply.
func Unsent(err error) bool {
	var u *unsentError
	return errors.As(err, &u)
}

// replyTimeout is Send's error for a command the Cube did not answer
// within the reply timeout; it is ErrReplyTimeout to errors.Is.
type replyTimeout struct {
	want, cmd byte
	after     time.Duration
}

func (e *replyTimeout) Error() string {
	return fmt.Sprintf("cubelan: no %c reply to %c command within %s", e.want, e.cmd, e.after)
}

// Is reports whether target is ErrReplyTimeout.
func (e *replyTimeout) Is(target error) bool { return target == ErrReplyTimeout }

// keepAlive finds a dead Cube between polls: after 15 s without traffic
// a probe every 5 s, and three unanswered ones mark the loss, about 30 s
// after the Cube went: on Linux from the kernel's count of them
// (keepaliveSilent), and without a hold by the end of the connection.
// A held connection (hold.go) is not ended by them: TCP_USER_TIMEOUT
// or a count that covers the hold (keepAliveFor). The Cube acknowledges
// the probes (checked on hardware on 2026-11-09). Go's default, 15 s
// apart and 9 probes, needs 150 s of silence, which a poll every minute
// never leaves. A probe is not sent while a poll's bytes are
// unacknowledged; that case is pollMisses'.
var keepAlive = net.KeepAliveConfig{Enable: true, Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3}

// pollMisses is how many polls in a row, with no line from the Cube
// between them, the Cube may leave unanswered before its connection is
// taken for lost: one may be late, two are a Cube that is gone, as one
// whose network cable is out, which TCP would notice only after many
// minutes. The read deadline is the backstop.
const pollMisses = 2

// New creates a client; Run starts it.
func New(opts Options) *Client {
	if opts.ReplyTimeout == 0 {
		opts.ReplyTimeout = 10 * time.Second
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.Backoff == 0 {
		opts.Backoff = time.Second
	}
	if opts.RemindEvery == 0 {
		opts.RemindEvery = 24 * time.Hour
	}
	if opts.Dialer == nil {
		d := holdDialer(opts.kernelHold())
		opts.Dialer = func(ctx context.Context, addr string) (net.Conn, error) { return d.DialContext(ctx, "tcp", addr) }
	}
	evlog := opts.Logger
	if opts.EventLines {
		evlog = slogx.AtDebug(opts.Logger)
	}
	c := &Client{opts: opts, snap: newSnapshot(), log: opts.Logger, evlog: evlog, evs: make(chan Event, 64), ready: make(chan struct{}), greeted: make(chan struct{}),
		changed: make(chan struct{}), hasAdr: make(chan struct{}), wake: make(chan struct{}, 1), turn: make(chan struct{}, 1),
		probeSilent: keepaliveSilent, probeEvery: keepAlive.Interval}
	if opts.Addr != "" {
		c.SetAddress(opts.Addr)
	}
	return c
}

// withPort adds the Cube's port to an address that has none.
func withPort(addr string) string {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return net.JoinHostPort(addr, "62910")
	}
	return addr
}

// Address is the Cube's address, host:port, or "" while it is unknown.
func (c *Client) Address() string {
	c.addrMu.Lock()
	defer c.addrMu.Unlock()
	return c.addr
}

// SetAddress sets the Cube's address, for a Cube found by discovery,
// and reports whether it changed. A client created without an address
// waits for it before it connects; a client between connections dials
// the new one at once; a connected one takes it with the next
// connection, so a caller that wants it now reconnects (through the
// queue, engine.Command.Reconnect).
func (c *Client) SetAddress(addr string) bool {
	addr = withPort(addr)
	c.addrMu.Lock()
	defer c.addrMu.Unlock()
	if addr == c.addr {
		return false
	}
	first := c.addr == ""
	c.addr = addr
	if first {
		close(c.hasAdr)
	}
	c.wakeDial()
	return true
}

// wakeDial ends Run's wait before its next dial.
func (c *Client) wakeDial() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// DialNow ends Run's wait before its next dial, for a search for Cubes
// that was asked for (internal/server, postDiscover): a Cube that is
// back is connected at once, not after the rest of the backoff. A
// connected Cube and a held connection (hold.go) stay as they are.
func (c *Client) DialNow() {
	if c.online.Load() || c.held.Load() {
		return
	}
	c.wakeDial()
}

// Snapshot returns the client's view of the Cube.
func (c *Client) Snapshot() *Snapshot { return c.snap }

// Events delivers connection and state events. The channel is buffered;
// if nobody reads it, old events are dropped rather than blocking the reader.
func (c *Client) Events() <-chan Event { return c.evs }

// EventCounts reports, for a test that waits until the reader of Events
// has handled what the client sent out (the server's pumpSync), how many
// of the Cube's lines the client is handling now, and the Seq of the
// last event it put on Events, in that order. A line's change shows in
// the snapshot before its events are sent: once handling is 0, every
// line read before has sent its events. An event is read or dropped in
// the order of its Seq, and a dropped one is followed by a newer one, so
// a reader that has handled an event of Seq sent or later has every
// event up to it behind it. The counts exist for tests and change
// nothing the client does.
func (c *Client) EventCounts() (handling int64, sent uint64) {
	handling = c.handling.Load()
	return handling, c.sent.Load()
}

// Connected reports whether the client is connected now and has
// received the connection's complete greeting. Changed tells each
// change of it.
func (c *Client) Connected() bool { return c.online.Load() }

// Lost reports whether the Cube is lost: from the loss Run reports
// (EventDisconnected and the warning "cube connection lost") to the next
// complete greeting, or to the resumption of a held connection
// (hold.go). Unlike Connected it stays false while the client connects
// again on purpose (Reconnect), and while it has not tried yet. Changed
// tells each change of it.
func (c *Client) Lost() bool { return c.lost.Load() }

// LostSince is the time of the current loss: zero while the Cube is not
// lost (Lost), the time Lost turned true otherwise. Each loss has a new
// time, later than the one before, so that a caller tells a new loss
// from the one it saw before, a greeting or a resumption between the
// two unseen. It is stored with Lost, and with Changed's close, under
// the lock Changed takes: a reader of Changed sees it together with
// Lost, and a caller that took the channel before it read the time is
// woken by the end of this loss or by the next one.
func (c *Client) LostSince() time.Time {
	c.changeMu.Lock()
	defer c.changeMu.Unlock()
	return c.lostSince
}

// Ready is closed after the first complete greeting, and stays closed
// whatever comes after it: a caller that needs the connection as it is
// now waits through Changed.
func (c *Client) Ready() <-chan struct{} { return c.ready }

// Changed returns a channel that is closed at the next change of
// Connected or Lost, and replaced by a new one then: at a greeting, at
// the end of a connection, at a loss, and at the beginning of a hold and
// at its resumption (hold.go). A resumption brings no greeting, so
// neither Ready nor the return of a Reconnect tells it. A caller takes
// the channel first, then reads Connected and Lost, then waits on the
// channel, so that a change between the read and the wait is not
// missed; the close can then be that of a change the read already saw,
// and the caller takes the channel and reads again. A channel taken
// after a read is closed only by a change the read did not see.
func (c *Client) Changed() <-chan struct{} {
	c.changeMu.Lock()
	defer c.changeMu.Unlock()
	return c.changed
}

// setOnline stores online, and tells Changed where that changes it.
func (c *Client) setOnline(on bool) { c.setState(&c.online, on) }

// setLost stores lost, and tells Changed where that changes it. The
// loss's time (LostSince) is set where lost turns true and cleared where
// it turns false, in the same section of changeMu as the store and the
// close. A clock that has not moved on since the last loss, as a coarse
// one can, gives the new loss a nanosecond more, so that each loss has
// a time of its own.
func (c *Client) setLost(lost bool) {
	c.changeMu.Lock()
	defer c.changeMu.Unlock()
	if !c.setStateLocked(&c.lost, lost) {
		return
	}
	if !lost {
		c.lostSince = time.Time{}
		return
	}
	now := time.Now()
	if !now.After(c.lastLoss) {
		now = c.lastLoss.Add(time.Nanosecond)
	}
	c.lostSince, c.lastLoss = now, now
}

// setState stores v in b, online or lost, and where b was not v closes
// the channel Changed returns and puts a new one in its place. The
// store and the close are made under changeMu, which Changed takes too,
// so that a caller that has read the new value takes the new channel,
// never the one its change is about to close.
func (c *Client) setState(b *atomic.Bool, v bool) {
	c.changeMu.Lock()
	defer c.changeMu.Unlock()
	c.setStateLocked(b, v)
}

// setStateLocked is setState with changeMu held, and reports whether b
// changed.
func (c *Client) setStateLocked(b *atomic.Bool, v bool) bool {
	if b.Swap(v) == v {
		return false
	}
	close(c.changed)
	c.changed = make(chan struct{})
	return true
}

// Run connects and keeps the connection alive until ctx is cancelled.
// It reconnects with exponential backoff after failures; the backoff
// starts over after a connection that got its greeting.
//
// A loss is reported once, with an EventDisconnected and a warning: the
// end of a connection that got its greeting, or the first attempt that
// fails since the start or since a deliberate reconnect. The attempts
// after it are logged at Debug, a reminder is warned every RemindEvery
// while the Cube stays unreachable, and the next greeting logs that the
// connection is re-established and how long the Cube was down. A
// connection closed by Reconnect is no loss. A connection lost after
// its greeting is held first (hold.go): its session reports the loss,
// and Run dials once the hold ends without a resumption.
func (c *Client) Run(ctx context.Context) error {
	select {
	case <-c.hasAdr:
	case <-ctx.Done():
		return ctx.Err()
	}
	backoff := c.opts.Backoff
	st := &runState{} // when the Cube was lost and last warned of; zero while it is up
	for {
		end, err := c.session(ctx, st)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		c.noteEnd(end, err)
		if end.greeted {
			backoff = c.opts.Backoff
			if !end.reported {
				st.lost = time.Time{}
			}
		}
		if c.reconnecting.Swap(false) {
			c.log.Info("cube reconnecting", "addr", c.Address())
			continue
		}
		switch now := time.Now(); {
		case c.rebooting(now):
			// The Cube restarts on purpose (Rebooting): no loss.
			c.log.Debug("cube connection attempt failed", "addr", c.Address(), "error", err, "retry_in", backoff, "rebooting", true)
		case st.lost.IsZero():
			// The warning first, then Lost with Changed's close, then the
			// event: whoever sees Lost, or wakes at Changed, sees the
			// warning, and whoever reads the event sees Lost.
			st.lost, st.warned = now, now
			c.evlog.Warn("cube connection lost", "addr", c.Address(), "error", err, "retry_in", backoff)
			c.setLost(true)
			c.emit(Event{Kind: EventDisconnected, Err: err})
		case end.reported:
			// The hold reported the loss; its end without a resumption,
			// the Cube's reset among them, is a line of its own.
			c.log.Warn("cube held connection ended", "addr", c.Address(), "down_for", now.Sub(st.lost).Round(time.Second), "error", err, "retry_in", backoff)
		case now.Sub(st.warned) >= c.opts.RemindEvery:
			st.warned = now
			c.log.Warn("cube still unreachable", "addr", c.Address(), "down_for", now.Sub(st.lost).Round(time.Second), "error", err)
		default:
			c.log.Debug("cube connection attempt failed", "addr", c.Address(), "error", err, "retry_in", backoff)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
			if backoff < time.Minute {
				backoff *= 2
			}
		case <-c.wake:
			// A wake is no attempt of the backoff's own: it does not
			// push the next one further out.
		}
	}
}

// session runs one connection until it fails and says how it ended.
// st.lost is when the Cube was lost, zero if it was not; a hold that
// begins in the session sets it, and a resumption clears it.
func (c *Client) session(ctx context.Context, st *runState) (end ending, err error) {
	select { // a wake from before this dial is spent
	case <-c.wake:
	default:
	}
	addr := c.Address()
	conn, err := c.opts.Dialer(ctx, addr)
	if err != nil {
		return ending{}, err
	}
	c.mu.Lock()
	c.conn, c.connAddr, c.connEnded = conn, addr, false
	c.mu.Unlock()
	readerDone := make(chan struct{}) // closed by the reader as it returns
	var greeted atomic.Bool           // set by the reader at the greeting's end
	defer func() {
		// The end first takes the connection away from the client, in
		// one section of c.mu: from then on a Send answers
		// ErrNotConnected, the one waiting for its reply too (its
		// channel closed, where the reader's end has not closed it
		// already), a Reconnect waits for the next greeting rather than
		// closing this connection and taking this greeting's channel,
		// and a greeting the reader reads on it completes nothing
		// (greet). A reply the reader took before the section goes to
		// its Send, and the end finds no pending reply to close; one it
		// reads after finds no Send waiting and goes into the snapshot
		// as a line of the Cube's own.
		c.mu.Lock()
		c.conn, c.connAddr = nil, ""
		c.endPendingLocked()
		c.mu.Unlock()
		// Then it closes the connection, which ends the reader's Read,
		// and waits for the reader to return before it stores Connected
		// false: nothing the reader does makes the client look
		// connected after the end. The reader blocks on nothing the end
		// releases after the wait: a reply goes into its Send's
		// channel, which has room for it, an event drops the oldest
		// where nobody reads them, and c.mu is not held by the end.
		conn.Close()
		<-readerDone
		if greeted.Load() {
			// A greeting the reader completed before the end took the
			// connection away, as the session's loop returned, is one
			// too: it stored Connected true and cleared Lost, and Run,
			// told of it, reports the loss after it as after any
			// greeting, Lost with a new time included. Told nothing,
			// Run would take the session for an attempt that failed, and
			// after an earlier loss leave Lost cleared, the Cube gone.
			end.greeted = true
		}
		c.setOnline(false)
		c.endHold()
	}()

	// The greeting ends with the L message; it replaces what the
	// snapshot knew from earlier connections.
	c.snap.beginGreeting()
	r := cube.NewReader(conn)
	lost := st.lost        // for the greeting's line; the reader must not touch st
	var lines atomic.Int64 // read on this connection, for the missed polls
	readErr := make(chan error, 1)
	got := make(chan struct{}, 1) // a line was read: ends a hold
	go func() {
		defer close(readerDone)
		dropped := false // a greeting found the connection taken away
		for {
			conn.SetReadDeadline(c.readUntil(time.Now()))
			m, err := r.Read()
			if err != nil {
				// The connection's end ends the reply a command waits
				// for, the poll's too, so that it fails at once rather
				// than after its reply timeout: the session loop, which
				// sends the poll itself, reads readErr only once the poll
				// has returned. A Send that comes after it fails at once
				// too (connEnded). Connected stays as it is: the session's
				// end stores it, after the reader has returned.
				c.mu.Lock()
				c.connEnded = true
				c.endPendingLocked()
				c.mu.Unlock()
				readErr <- err
				return
			}
			c.handling.Add(1) // to the line's end, the connected event included (EventCounts)
			lines.Add(1)
			c.handle(m)
			select {
			case got <- struct{}{}:
			default:
			}
			greeting := m.Type == 'L' && !greeted.Load() && !dropped
			if greeting && !c.greet(conn, &greeted) {
				// The session's end took the connection away first: the
				// greeting is of a connection that is gone. The snapshot
				// has its lines, which are the Cube's own; nothing else
				// is told of it, and the session is not greeted.
				dropped, greeting = true, false
				c.log.Debug("cube greeting after the connection's end, dropped", "addr", c.Address())
			}
			if greeting {
				c.once.Do(func() { close(c.ready) })
				ev := Event{Kind: EventConnected, Cause: CauseReconnect}
				switch {
				case !c.greetedOnce.Swap(true):
					ev.Cause = CauseStart
				case !lost.IsZero():
					ev.Cause, ev.DownFor = CauseLoss, time.Since(lost)
				}
				c.log.Debug("greeting: list", "addr", c.Address(), "devices", len(c.snap.Devices()))
				// The line before the event, as for a loss: whoever reads
				// the event sees the connection's line.
				if lost.IsZero() {
					c.evlog.Info("cube connected", "addr", c.Address())
				} else {
					c.evlog.Info("cube connection re-established", "addr", c.Address(), "down_for", time.Since(lost).Round(time.Second))
				}
				c.noteLink()
				c.emit(ev)
			}
			c.handling.Add(-1)
		}
	}()

	hold := c.opts.holdFor()
	var poll <-chan time.Time
	if c.opts.PollInterval > 0 {
		t := time.NewTicker(c.opts.PollInterval)
		defer t.Stop()
		poll = t.C
	}
	// The kernel's count of unanswered keepalive probes marks a loss
	// between polls (keepaliveSilent), where the platform has it.
	var probe <-chan time.Time
	if hold > 0 && c.probeSilent != nil && c.probeEvery > 0 {
		t := time.NewTicker(c.probeEvery)
		defer t.Stop()
		probe = t.C
	}
	// While held, holdTick looks at the hold's end and at discovery.
	var holdTick <-chan time.Time
	var holdTicker *time.Ticker
	defer func() {
		if holdTicker != nil {
			holdTicker.Stop()
		}
	}()
	held := false
	var linesAtHold int64 // read when the hold began: a later line resumes it
	startHold := func(why error) {
		held = true
		linesAtHold = lines.Load()
		c.beginHold(st, why)
		// Nothing is read while held: the read deadline must not end
		// the hold before HeldUntil does (readUntil).
		conn.SetReadDeadline(c.readUntil(time.Now()))
		holdTicker = time.NewTicker(c.holdCheckEvery())
		holdTick = holdTicker.C
	}
	// missed counts the polls in a row that went unanswered with no line
	// read between them (pollMisses); linesAtMiss is lines at the last.
	missed, linesAtMiss := 0, int64(0)
	for {
		select {
		case <-ctx.Done():
			c.write(cube.CmdQuit)
			return ending{connected: true, ours: true, greeted: greeted.Load(), reported: held}, ctx.Err()
		case err := <-readErr:
			return ending{connected: true, ours: endedByUs(err), greeted: greeted.Load(), reported: held}, err
		case <-got:
			if held && lines.Load() > linesAtHold {
				// The Cube answered on the held connection: the missed
				// polls' L, as TCP delivered them once the network was
				// back.
				held = false
				holdTicker.Stop()
				holdTicker, holdTick = nil, nil
				missed = 0
				c.resumeHold(st)
				conn.SetReadDeadline(c.readUntil(time.Now()))
			}
		case now := <-holdTick:
			switch {
			case !now.Before(c.HeldUntil()):
				return ending{connected: true, ours: true, greeted: true, reported: true}, &errHoldEnded{why: fmt.Sprintf("held for %s", hold)}
			case c.heardTooLong(now):
				return ending{connected: true, ours: true, greeted: true, reported: true}, &errHoldEnded{why: fmt.Sprintf("the Cube answered discovery for %s", c.opts.holdHeard())}
			}
		case <-probe:
			if held || !greeted.Load() || !c.probeSilent(conn) {
				continue
			}
			startHold(fmt.Errorf("cubelan: the kernel counts %d probes unanswered", keepAlive.Count))
			// Nothing is in flight to bring an answer once the network
			// is back: a poll is.
			c.write(cube.CmdList)
		case <-poll:
			if held {
				continue // the missed polls are on their way
			}
			_, err := c.trySend(ctx, cube.CmdList)
			var timeout *replyTimeout
			switch {
			case err == nil:
				missed = 0
			case err == ErrNotConnected || err == errNotSent:
				// The bare error, with no cause of its own: the
				// connection ended under the poll, before its line went
				// out or while it waited for its reply, and readErr says
				// how, next. A write that fails answers ErrNotConnected
				// too, with its cause beside it (write), and is logged
				// below as any failed poll.
			case errors.Is(err, ErrBusy):
				// Another command waits for its reply, which tells the
				// same: trySend sent nothing, and nothing is counted. The
				// poll does not wait its turn, so that the loop stays free
				// for the context and a read error.
			case errors.As(err, &timeout) && c.Inclusion().Active:
				// While pairing runs, a poll the Cube leaves unanswered
				// counts nothing: whether the Cube answers l: then is
				// not confirmed.
				missed = 0
				c.log.Warn("poll failed", "error", err)
			case errors.As(err, &timeout):
				if n := lines.Load(); missed > 0 && n == linesAtMiss {
					missed++
				} else {
					missed, linesAtMiss = 1, n
				}
				if missed >= pollMisses {
					lossErr := fmt.Errorf("cubelan: %d polls in a row unanswered: %w", missed, err)
					if hold > 0 && greeted.Load() {
						startHold(lossErr)
						continue
					}
					return ending{connected: true, ours: true, greeted: greeted.Load()}, lossErr
				}
				c.log.Warn("poll failed", "error", err)
			default:
				c.log.Warn("poll failed", "error", err)
			}
		}
	}
}

// greet completes the greeting of conn, whose L line the reader has
// handled, and reports whether it did. It does so in one section of
// c.mu, where it first checks that conn is still the client's: a
// session's end takes its connection away (c.conn nil) before it closes
// it, and a greeting read meanwhile completes nothing, its session's
// greeted left false, its reboot's wait not ended, Connected and Lost
// as they were. Otherwise it ends a reboot's wait, stores Connected and
// Lost and swaps the greeted channel, under which reconnect reads the
// channel: a Reconnect by a caller that saw Connected true, or woke at
// Changed, waits for the swap and takes the next greeting's channel.
// With this one it would return at this greeting, while the connection
// it closed is dialled again. Ready, closed after the swap, tells the
// same. It marks the session greeted last, so that the session's loop,
// which begins a hold only on a greeted connection, begins none before
// Connected is stored, and a loop that returns meanwhile finds it
// marked once the end has waited for the reader. The lock order is
// c.mu, then heardMu (endReboot) or changeMu (setOnline, setLost);
// nothing takes c.mu under either.
func (c *Client) greet(conn net.Conn, greeted *atomic.Bool) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != conn {
		return false
	}
	c.endReboot() // before online: Link says rebooting first
	c.setOnline(true)
	if c.atGreeting != nil {
		c.atGreeting()
	}
	c.setLost(false)
	close(c.greeted)
	c.greeted = make(chan struct{})
	greeted.Store(true)
	return true
}

// readDeadline is generous: the Cube is silent between polls, and with
// polling disabled it may be silent for a long time. The keepalive
// (keepAlive) and, with polling, two unanswered polls (pollMisses) end
// the connection to a dead Cube sooner; the deadline is the backstop.
func (c *Client) readDeadline() time.Duration {
	if c.opts.PollInterval > 0 {
		spare := c.opts.readSpare
		if spare <= 0 {
			spare = 30 * time.Second
		}
		return 3*c.opts.PollInterval + spare
	}
	return 24 * time.Hour
}

// readUntil is the read deadline of a read that starts at now:
// readDeadline from now, and while a hold lasts no sooner than
// readDeadline past HeldUntil, so that the hold's own end (its check in
// the session loop) ends it, not the reader's timeout.
func (c *Client) readUntil(now time.Time) time.Time {
	until := now.Add(c.readDeadline())
	if held := c.HeldUntil(); !held.IsZero() && held.Add(c.readDeadline()).After(until) {
		until = held.Add(c.readDeadline())
	}
	return until
}

// handle routes a line the Cube sent: an N line to the pairing, a reply
// to the waiting Send, and every other line into the snapshot (fold),
// an L or C reply before it goes to its Send.
func (c *Client) handle(m cube.Message) {
	if m.Type == 'N' {
		// Inclusion mode reports devices whenever they join, long after
		// n: was written; n: and x: therefore wait for no reply.
		c.handleNewDevice(m)
		return
	}
	c.mu.Lock()
	p := c.pending
	if p != nil && m.Type == p.want && p.left > 1 {
		// An A of a t: for several devices; the last answers the Send.
		p.left--
		c.mu.Unlock()
		return
	}
	var reply *pendingReply
	if p != nil && m.Type == p.want {
		c.pending = nil
		reply = p
	}
	c.mu.Unlock()
	if reply != nil && m.Type != 'L' && m.Type != 'C' {
		reply.ch <- m
		return
	}
	// L and C replies also carry state, which goes into the snapshot
	// before the reply goes to Send, so that Send returns with it there.
	// A C line of the greeting may answer a re-read sent while the
	// greeting still comes, and the device it describes must not drop
	// out of the snapshot at the greeting's end.
	c.fold(m)
	if reply != nil {
		reply.ch <- m // buffered for the one reply: never blocks
	}
}

// fold puts a line into the snapshot and emits its events: a line of the
// Cube's that answers no command, an L or C reply before handle hands it
// to its Send, and a line ApplyLocal is given. It answers no Send.
func (c *Client) fold(m cube.Message) {
	if c.beforeApply != nil {
		c.beforeApply(m)
	}
	greeting := c.snap.inGreeting()
	evs, err := c.snap.apply(m, time.Now())
	switch {
	case errors.Is(err, ErrKeptAsReceived):
		c.warnOnce(m.String())("cube: a line it sent cannot be read; kept as received for the proxy and backups",
			"addr", c.Address(), "type", string(m.Type), "error", err)
	case err != nil:
		c.log.Warn("bad message from cube", "type", string(m.Type), "error", err)
	}
	if greeting && m.Type == 'L' && !c.snap.inGreeting() {
		zero := c.snap.listsZero()
		c.forgetWarned(zero)
		if zero {
			c.warnOnce(zeroEntryKey)("cube: its device list has an entry at radio address 000000; it is no device, not shown and sent nothing",
				"addr", c.Address())
		}
	}
	if m.Type == 'H' {
		c.noteBudget(c.snap.Hello())
	}
	for _, e := range evs {
		if e.Greeting {
			c.logGreeting(e)
		}
		c.emit(e) // never blocks: it drops the oldest event
	}
}

// zeroEntryKey stands for the device list's entry at radio address
// 000000 among the lines the client has warned of (Client.warned),
// where a C line kept as received stands by its text.
const zeroEntryKey = "L entry 000000"

// warnOnce gives the level a warning of key is logged at: Warn the first
// time, Debug while the greetings after it repeat it (forgetWarned), so
// that a line the Cube sends at every greeting is not warned of at every
// re-read.
func (c *Client) warnOnce(key string) func(msg string, args ...any) {
	c.warnMu.Lock()
	defer c.warnMu.Unlock()
	if c.warned[key] {
		return c.log.Debug
	}
	if c.warned == nil {
		c.warned = map[string]bool{}
	}
	c.warned[key] = true
	return c.log.Warn
}

// forgetWarned, at a greeting's end, forgets the warnings of what the
// greeting did not repeat: a C line the snapshot no longer keeps as
// received, and the entry at 000000 where zero is false. One that comes
// back is warned of again.
func (c *Client) forgetWarned(zero bool) {
	kept := c.snap.keptLines()
	c.warnMu.Lock()
	defer c.warnMu.Unlock()
	for key := range c.warned {
		if !kept[key] && (key != zeroEntryKey || !zero) {
			delete(c.warned, key)
		}
	}
}

// emit puts an event on Events and numbers it (Seq), dropping the oldest
// where the channel is full. One emit at a time, so that the numbers are
// the channel's order; each is a few selects that never wait.
func (c *Client) emit(e Event) {
	c.emitMu.Lock()
	defer c.emitMu.Unlock()
	e.seq = c.sent.Load() + 1
	select {
	case c.evs <- e:
	default:
		// drop the oldest to make room
		select {
		case <-c.evs:
		default:
		}
		select {
		case c.evs <- e:
		default:
			return
		}
	}
	c.sent.Store(e.seq)
}

// write sends a line on the client's connection. It answers
// ErrNotConnected without one, and for a write that fails, then with the
// cause kept beside it (errors.Is finds both): on a connection closed
// after write took it, by a session's end, which takes it away first, by
// Reconnect or by Rebooting; on one the Cube reset, or a broken pipe; on
// one the kernel gave up on (ETIMEDOUT). To the caller all of these are
// no connection, as a Send that finds none answers. A write that runs
// into its own deadline (os.ErrDeadlineExceeded) keeps its error: it
// says only that the line did not go out in time, and the connection is
// not known to be gone.
func (c *Client) write(m cube.Message) error {
	c.mu.Lock()
	conn := c.conn
	c.mu.Unlock()
	if conn == nil {
		return errNotSent
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	n, err := conn.Write([]byte(m.Wire()))
	if err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		return err
	}
	err = fmt.Errorf("%w: %w", ErrNotConnected, err)
	if n == 0 {
		return &unsentError{err} // no byte of the line left
	}
	return err
}

// replyType says which message type answers a command. Commands without a
// reply return 0.
func replyType(cmd byte) byte {
	switch cmd {
	case 's', 'r':
		return 'S'
	case 'l':
		return 'L'
	case 'f':
		return 'F'
	case 'e':
		return 'E'
	case 'd':
		return 'D'
	case 'c':
		return 'C'
	case 'u', 'i', 'v', 't', 'z', 'a', 'w', 'm':
		return 'A'
	}
	return 0
}

// replies is how many lines answer a command: one, or for a t: one A
// for each device it deletes, as the Cube answered on hardware.
func replies(m cube.Message) int {
	if m.Type == 't' {
		if _, addrs, err := cube.ParseDeleteDevices(m.Data); err == nil && len(addrs) > 1 {
			return len(addrs)
		}
	}
	return 1
}

// Send writes a command and waits for its reply, the last of them for a
// t: that deletes several devices. Only one command can be in flight at
// a time, which matches how the Cube behaves: while another waits for
// its reply, Send waits for it first, as long as ctx allows. The reply
// timeout counts from the write. An L or C reply is in the snapshot,
// its events emitted, when Send returns it. The connection's end fails
// a command waiting for its reply, or for its turn, with ErrNotConnected
// at once, as it does one sent after it.
func (c *Client) Send(ctx context.Context, m cube.Message) (cube.Message, error) {
	return c.send(ctx, m, true)
}

// trySend is Send for the poll: while another command waits for its
// reply it returns ErrBusy at once, and the session loop goes on.
func (c *Client) trySend(ctx context.Context, m cube.Message) (cube.Message, error) {
	return c.send(ctx, m, false)
}

func (c *Client) send(ctx context.Context, m cube.Message, wait bool) (cube.Message, error) {
	// Nothing goes to radio address 000000 as a device, whoever asks: the
	// API, a rule, a client of the proxy (cube.CheckZero).
	if err := cube.CheckZero(m); err != nil {
		return cube.Message{}, &unsentError{err}
	}
	want := replyType(m.Type)
	if want == 0 {
		if c.held.Load() {
			return cube.Message{}, errNotSent
		}
		return cube.Message{}, c.write(m)
	}
	if !c.isConnected() {
		return cube.Message{}, errNotSent
	}
	select {
	case c.turn <- struct{}{}:
	default:
		if !wait {
			return cube.Message{}, ErrBusy
		}
		select {
		case c.turn <- struct{}{}:
		case <-ctx.Done():
			return cube.Message{}, &unsentError{ctx.Err()}
		}
	}
	defer func() { <-c.turn }()
	// While the turn is held, pending is nil or this Send's: only the
	// holder sets it.
	p := &pendingReply{want: want, left: replies(m), ch: make(chan cube.Message, 1)}
	c.mu.Lock()
	if c.conn == nil || c.connEnded || c.held.Load() { // dropped, or held, while this Send waited its turn
		c.mu.Unlock()
		return cube.Message{}, errNotSent
	}
	c.pending = p
	c.mu.Unlock()

	if err := c.write(m); err != nil {
		c.clearPending(p)
		return cube.Message{}, err
	}
	select {
	case reply, ok := <-p.ch:
		if !ok {
			return cube.Message{}, ErrNotConnected
		}
		return reply, nil
	case <-time.After(c.opts.ReplyTimeout):
		c.clearPending(p)
		return cube.Message{}, &replyTimeout{want: want, cmd: m.Type, after: c.opts.ReplyTimeout}
	case <-ctx.Done():
		c.clearPending(p)
		return cube.Message{}, ctx.Err()
	}
}

// isConnected reports whether a connection is open and read, its
// greeting complete or not, and not held (hold.go).
func (c *Client) isConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn != nil && !c.connEnded && !c.held.Load()
}

// endPendingLocked ends the reply a command waits for, if one does: its
// Send returns ErrNotConnected. c.mu is held. The channel is closed
// only by whoever takes pending from c.pending under c.mu, and a reply
// is put into it only by the reader, after it took it: so it is closed
// once, and never after a reply.
func (c *Client) endPendingLocked() {
	if c.pending != nil {
		close(c.pending.ch)
		c.pending = nil
	}
}

func (c *Client) clearPending(p *pendingReply) {
	c.mu.Lock()
	if c.pending == p {
		c.pending = nil
	}
	c.mu.Unlock()
}

// Reconnect closes the connection and waits until the client has
// connected again and received a complete greeting, which replaces the
// snapshot with what the Cube holds now: a full refresh, in case a write
// the Cube acknowledged did not take effect. A command waiting for its
// reply fails with ErrNotConnected, so callers run it through the
// command queue (engine.Command.Reconnect). Between connections it
// dials at once and waits for the greeting. While a lost connection is
// held (hold.go) it answers ErrNotConnected at once: a new connection
// would be refused while the Cube holds the old one.
func (c *Client) Reconnect(ctx context.Context) error { return c.reconnect(ctx, false) }

// ReconnectIfMoved is Reconnect for a Cube found at a new address
// (SetAddress): it drops only a connection to another address than the
// client's now, a held one too. A client between connections dials the
// new address at once, and one connected to it has done so since, so
// nothing is dropped then: that would make a second connection to the
// Cube.
func (c *Client) ReconnectIfMoved(ctx context.Context) error { return c.reconnect(ctx, true) }

func (c *Client) reconnect(ctx context.Context, onlyMoved bool) error {
	addr := c.Address()
	c.mu.Lock()
	conn, greeted := c.conn, c.greeted
	if onlyMoved && (conn == nil || c.connAddr == addr) {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()
	if !onlyMoved && conn != nil && c.held.Load() {
		return ErrNotConnected
	}
	if conn == nil {
		c.wakeDial()
		select {
		case <-greeted:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	c.reconnecting.Store(true)
	c.write(cube.CmdQuit)
	conn.Close()
	select {
	case <-greeted:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// logGreeting writes a line of the greeting into the text log, at Debug:
// the steps of a connection are worth seeing when one looks for them.
func (c *Client) logGreeting(e Event) {
	snap := c.snap
	switch e.Kind {
	case EventHello:
		if h := snap.Hello(); h != nil {
			c.log.Debug("greeting: hello", "addr", c.Address(), "serial", h.Serial, "firmware", h.FirmwareVersion,
				"duty_cycle_pct", h.DutyCycle, "free_memory_slots", h.FreeMemorySlots)
		}
	case EventMetadata:
		if md := snap.Metadata(); md != nil {
			c.log.Debug("greeting: metadata", "addr", c.Address(), "rooms", len(md.Rooms), "devices", len(md.Devices))
		}
	case EventConfig:
		if cfg := snap.Config(e.Device); cfg != nil {
			c.log.Debug("greeting: config", "addr", c.Address(), "device", e.Device, "serial", cfg.Serial, "type", cfg.Type)
		}
	}
}

// ApplyLocal folds a line into the snapshot as if the Cube had sent it,
// and emits its events. Its caller is the mirror of a metadata write
// (ApplyMetadataWrite), whose new M lines the Cube does not echo. It
// answers no Send: a line it is given while a command waits for its
// reply is not taken for that reply, which only the Cube sends.
func (c *Client) ApplyLocal(m cube.Message) {
	c.handling.Add(1) // a line as the Cube's (EventCounts)
	defer c.handling.Add(-1)
	c.fold(m)
}

// ForgetDevice drops a device the Cube deleted with t: from the
// snapshot (Snapshot.Forget) and tells the observers with an
// EventForgotten, when the snapshot knew it; the event carries what the
// snapshot knew of the device.
func (c *Client) ForgetDevice(rf cube.RFAddress) {
	if gone, ok := c.snap.Forget(rf); ok {
		c.emit(Event{Kind: EventForgotten, Device: rf, Gone: &gone})
		c.evlog.Info("device forgotten", "addr", c.Address(), "device", rf, "serial", gone.Serial)
	}
}

// ApplyMetadataWrite mirrors a metadata write (the m: commands as sent,
// one per part) into the snapshot, since the Cube acknowledges such a
// write without echoing the new M lines.
func (c *Client) ApplyMetadataWrite(cmds []cube.Message) {
	for _, m := range cmds {
		idx, data, ok := strings.Cut(m.Data, ",")
		if !ok {
			return
		}
		c.ApplyLocal(cube.Message{Type: 'M', Data: idx + "," + fmt.Sprintf("%02x", len(cmds)) + "," + data})
	}
}

// SendRadio sends an s command and decodes the Cube's S reply.
func (c *Client) SendRadio(ctx context.Context, m cube.Message) (*cube.SendResult, error) {
	if m.Type != 's' && m.Type != 'r' {
		return nil, fmt.Errorf("cubelan: SendRadio needs an s or r command, got %c", m.Type)
	}
	reply, err := c.Send(ctx, m)
	if err != nil {
		return nil, err
	}
	res, err := cube.ParseSendResult(reply.Data)
	if err != nil {
		return nil, err
	}
	c.noteSendResult(res)
	return res, nil
}
