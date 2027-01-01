// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package proxy makes a Massimo server look like a MAX! Cube on the LAN.
// The real Cube serves a single TCP client, so every other program (the
// original software, FHEM, openHAB, the massimo commands) connects to
// the proxy instead: reads are answered from the server's snapshot of
// the Cube, writes go through the command queue to the real Cube and the
// Cube's own answers are relayed. The greeting is the connected Cube's:
// a client is greeted only while the server is connected to the Cube,
// and otherwise waits up to Options.ConnectWait, which covers the
// server's start and its own reconnects, and is refused without the
// connection, so that no client takes a Cube the server has lost for a
// live one. The clients connected when the Cube is lost are closed once
// it has been lost for Options.LostGrace (watchLost), the grace counted
// from each loss: the server's own reconnects are no loss, and a held
// connection that resumes within the grace keeps them. The proxy also
// answers the UDP discovery request while the server has the Cube, so
// clients find it like a Cube, and see it go with the Cube. Each client
// address has limits on what it may ask (limits.go).
package proxy

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/netif"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/slogx"
	"go.metaworx.ch/massimo/internal/view"
)

// Options configure a Proxy.
type Options struct {
	Client *cubelan.Client
	Queue  *engine.Queue
	// DiscoverySerial is the serial used in UDP discovery replies; empty
	// means the Cube's real serial. The TCP greeting always carries the
	// real serial. The original software keeps only the first discovery
	// answer per serial, so a different serial here lets the user pick
	// the proxy next to the real Cube.
	DiscoverySerial string
	// MaxDutyPct is the duty cycle at which radio commands from clients
	// are answered as discarded without being sent (default 80).
	MaxDutyPct int
	// Limits holds what each client address has asked; the proxies of one
	// Cube share one. Nil is one of the proxy's own.
	Limits *Limits
	// ReplyTimeout bounds how long a client waits for the Cube's answer
	// to a passed-through command (default one minute).
	ReplyTimeout time.Duration
	// ConnectWait bounds how long a new client waits for the server's
	// connection to the Cube before it is refused: 0 is 15 s, which
	// covers the server's own reconnects, and the tests set less.
	ConnectWait time.Duration
	// LostGrace is how long the Cube may be lost (cubelan.Client.Lost)
	// before the clients connected are closed: 0 is 2 min, within which
	// TCP's retransmissions resume a held connection, and the tests set
	// less.
	LostGrace time.Duration
	// Hidden lists devices hidden from clients, in addition to those of
	// cube.HiddenRoom: they are left out of the greeting, the L line and
	// the C lines, and put back, with their rooms, into every metadata
	// write a client sends, so the Cube keeps them exactly as they are.
	// Room 255 is hidden too; other rooms stay visible, empty.
	Hidden []cube.RFAddress
	// HiddenList, when set, is asked for the hidden list instead of
	// Hidden at every use, so that the list can change while the proxy
	// runs.
	HiddenList func() []cube.RFAddress
	// Locked, when set, is asked before a radio command of a client that
	// writes settings (week programme, temperatures, valve, display, key
	// lock) whether the server has the settings locked, as while it sends
	// a settings run; such a command is then answered as discarded and not
	// sent. Setpoints and everything else pass.
	Locked func() bool
	// StructureLocked, when set, is asked before a client's command that
	// changes names, rooms or links, whether the server is writing them
	// itself, as a restore does: a metadata write and a deletion are then
	// answered as taken, a link radiogram as discarded, and pairing is not
	// started; nothing is sent. Clock, portal, setpoints and the rest pass.
	StructureLocked func() bool
	// Virtual, when set, lists the rooms' virtual wall thermostats that
	// clients see in place of the real wall thermostats (virtual.go);
	// none while the Cube's setting proxy_virtual is off.
	Virtual func() []Virtual
	// ShowHidden shows the hidden devices and room 255 instead.
	ShowHidden bool
	// BeforeWrite, when set, is called with the header of each radio
	// write (s:) of a client before it is queued; the function it returns
	// is called once the write has ended, however it ends, after OnWrite
	// where that is called; it may be nil.
	BeforeWrite func(cube.RadioCommand) (done func())
	// OnWrite, when set, is called after each radio write (s:) of a
	// client that the Cube took, not discarded, with the command's
	// header, so that the server can follow the write up as it does
	// its own.
	OnWrite func(cube.RadioCommand)
	// Reset is asked whether a client's a:, the Cube's factory reset, may
	// be passed on, before it is (AP ProxyLimits, Block 3): the Reset is nil
	// where it may not, why then saying why ("" for no open window, else one
	// of the Reset… reasons). A nil func refuses every a:.
	Reset func(remote string) (r *Reset, why string)
	// OnEvent, when set, is told of what the proxy's clients do and of
	// its warnings (Event), so that the server keeps them in its log;
	// the proxy's own lines of them go to debug then.
	OnEvent func(Event)
	// Command, when set, is asked for the command a client's line
	// passed on to the Cube is (the server's commands row), before it is
	// queued: it returns the command's id, which the queue's steps
	// carry, what says who asked (engine.Command.Asked), and done, which
	// takes the outcome; done is nil where there is no row to finish.
	Command func(remote string, m cube.Message, target cube.RFAddress) (id string, asked any, done func(engine.Result))
	Logger  *slog.Logger
}

// Event is something a proxy's client did, or a warning of the proxy's:
// a Kind (the Event… constants), its level, the client's address and
// what it says in short.
type Event struct {
	Kind    string
	Level   slog.Level
	Remote  string
	Summary map[string]any
	Err     error
}

// The kinds of an Event.
const (
	EventConnected      = "proxy_connected"       // a client connected
	EventDisconnected   = "proxy_disconnected"    // a client went
	EventRefused        = "proxy_refused"         // a client turned away: the Cube is not connected, or its address has too many connections
	EventDiscarded      = "proxy_discarded"       // a client's radio command answered as discarded, not sent: the duty cycle, too many a minute, or locked settings
	EventDeleted        = "proxy_deleted"         // devices a client deleted
	EventDeleteRefused  = "proxy_delete_refused"  // a client's delete of hidden devices refused
	EventPairing        = "proxy_pairing"         // pairing for a client, or a client joining it
	EventWarning        = "proxy_warning"         // a warning of the proxy's: a pairing not started, a metadata write passed unchanged
	EventResetRefused   = "proxy_reset_refused"   // a client's a:, a factory reset, not passed on
	EventCommandRefused = "proxy_command_refused" // a client's command that addresses radio address 000000 as a device, not passed on
)

// Why a factory reset is refused beyond that no window is open.
const (
	ResetWaiting   = "waiting" // another one waits for the Cube's answer
	ResetBusy      = "busy"    // a restore, a settings run or a change of the Cube is going
	ResetWrongCube = "cube"    // the Cube connected is not the listener's
	ResetDropped   = "dropped" // it was not sent when its turn came
	ResetOffline   = "offline" // the Cube is not connected
)

// Reset is a client's a: that may be passed on.
type Reset struct {
	// Wanted is asked when the command's turn has come, while the client
	// is still there: false drops it, nothing sent.
	Wanted func() bool
	// Done is told the command's result once the queue is done with it,
	// however long after the client's wait that is.
	Done func(engine.Result)
}

// note tells OnEvent of an event and writes the proxy's line of it, at
// debug where OnEvent takes it.
func (p *Proxy) note(ev Event, msg string, attrs ...any) {
	log := p.log
	if p.opts.OnEvent != nil {
		p.opts.OnEvent(ev)
		log = p.quiet
	}
	log.Log(context.Background(), ev.Level, msg, attrs...)
}

// cmdLog takes the proxy's line of a client's command: at debug where the
// server keeps the command's row, which says it.
func (p *Proxy) cmdLog(cmd engine.Command) *slog.Logger {
	if cmd.ID != "" {
		return p.quiet
	}
	return p.log
}

// Proxy serves Cube-protocol clients over TCP and discovery over UDP.
type Proxy struct {
	opts Options
	log  *slog.Logger
	// quiet is log at debug, for the lines the server records as well
	// (OnEvent, Command).
	quiet *slog.Logger

	mu    sync.Mutex
	conns map[*session]struct{}

	// beforeWatchRead is a test hook: set by a test before ServeTCP, it is
	// called by watchLost right before each time it takes Changed and
	// reads the Cube's state, so that the test can hold the watch between
	// two reads. It is nil otherwise.
	beforeWatchRead func()
}

type session struct {
	conn net.Conn
	wmu  sync.Mutex
	// cubeLost, guarded by Proxy.mu, is set by watchLost before it
	// closes the connection: the client goes for a Cube lost too long.
	cubeLost bool

	pmu       sync.Mutex
	stopWatch func() // ends this client's watch of a running pairing
}

// watchPairing replaces the client's pairing watch.
func (s *session) watchPairing(stop func()) {
	s.pmu.Lock()
	old := s.stopWatch
	s.stopWatch = stop
	s.pmu.Unlock()
	if old != nil {
		old()
	}
}

// New creates a proxy for one Cube.
func New(opts Options) *Proxy {
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.MaxDutyPct == 0 {
		opts.MaxDutyPct = DefaultDutyPct
	}
	if opts.Limits == nil {
		opts.Limits = NewLimits()
	}
	if opts.ReplyTimeout == 0 {
		opts.ReplyTimeout = time.Minute
	}
	if opts.ConnectWait == 0 {
		opts.ConnectWait = 15 * time.Second
	}
	if opts.LostGrace == 0 {
		opts.LostGrace = 2 * time.Minute
	}
	return &Proxy{opts: opts, log: opts.Logger, quiet: slogx.AtDebug(opts.Logger), conns: map[*session]struct{}{}}
}

// Run listens on tcpAddr for Cube-protocol clients until ctx ends or
// the listener fails. Discovery is served by a Responder shared by every
// proxy of a host, see NewResponder.
func (p *Proxy) Run(ctx context.Context, tcpAddr string) error {
	ln, err := net.Listen("tcp", tcpAddr)
	if err != nil {
		return err
	}
	return p.ServeTCP(ctx, ln)
}

// ServeTCP accepts clients on ln until ctx ends. While it runs, it
// closes the clients connected once the Cube has been lost for
// LostGrace (watchLost).
func (p *Proxy) ServeTCP(ctx context.Context, ln net.Listener) error {
	wctx, stop := context.WithCancel(ctx)
	defer stop()
	go p.watchLost(wctx)
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		<-ctx.Done()
		ln.Close()
		p.mu.Lock()
		for s := range p.conns {
			s.conn.Close()
		}
		p.mu.Unlock()
	}()
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				<-closed // the clients held are closed when ServeTCP returns
				return ctx.Err()
			}
			return err
		}
		go p.serve(ctx, conn)
	}
}

// watchLost closes the clients connected once the Cube has been lost
// (cubelan.Client.Lost) for LostGrace, until ctx ends. The grace counts
// from each loss, from the time cubelan.Client.LostSince gives it, not
// from the moment the watch sees the loss: a greeting and a new loss
// that both come before the watch reads again are a new loss, with a
// grace of its own, not the one before. The watch follows the Cube
// client through Changed, as its comment says: the channel first, then
// LostSince, then the wait on the channel. A loss the grace is not armed
// for arms it, at the start too where the Cube is lost already, and the
// Cube back stops it. When the grace runs out, the clients are closed
// only where the Cube is still lost from the loss the grace was armed
// for; while it stays lost after the close, nothing is armed again. The
// server's own reconnects leave the Cube not lost, and a held connection
// that resumes within the grace ends the loss, so neither closes a
// client.
func (p *Proxy) watchLost(ctx context.Context) {
	c := p.opts.Client
	var grace *time.Timer
	var due <-chan time.Time
	stop := func() {
		if grace != nil {
			grace.Stop()
			grace, due = nil, nil
		}
	}
	defer stop()
	// armed is the loss the grace was armed for, kept after the grace ran
	// out; zero while the Cube is not lost.
	var armed time.Time
	for {
		if p.beforeWatchRead != nil {
			p.beforeWatchRead()
		}
		changed := c.Changed()
		since := c.LostSince()
		switch {
		case since.IsZero():
			stop()
			armed = time.Time{}
		case !since.Equal(armed):
			stop()
			armed = since
			grace = time.NewTimer(max(0, time.Until(since.Add(p.opts.LostGrace))))
			due = grace.C
		}
		select {
		case <-ctx.Done():
			return
		case <-changed:
		case <-due:
			grace, due = nil, nil
			// The Cube can have come back, or been lost anew, as the grace
			// ran out: the next read stops the grace, or arms it for the
			// new loss.
			if c.LostSince().Equal(armed) {
				p.closeLost()
			}
		}
	}
}

// closeLost closes the connections of the clients connected, for a Cube
// lost LostGrace: each is marked first, so that its proxy_disconnected
// says why (serve).
func (p *Proxy) closeLost() {
	p.mu.Lock()
	closing := make([]*session, 0, len(p.conns))
	for s := range p.conns {
		s.cubeLost = true
		closing = append(closing, s)
	}
	p.mu.Unlock()
	if len(closing) == 0 {
		return
	}
	p.log.Info("proxy: cube lost, closing clients", "clients", len(closing), "grace", p.opts.LostGrace)
	for _, s := range closing {
		s.conn.Close()
	}
}

// write sends one line to the client, serialised per connection.
func (s *session) write(m cube.Message) error {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	s.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := s.conn.Write([]byte(m.Wire()))
	return err
}

// serve handles one client connection: the greeting, then one command
// per line until q: or the connection ends. The greeting is the
// connected Cube's: a client that comes while the server is not
// connected to the Cube waits for the connection, ConnectWait at most,
// which covers the server's start and its own reconnects (the refresh,
// a follow-up after a write, a new address), and is refused without it:
// its connection is closed without a greeting. So is one of an address
// that holds its connections already. The greeting and the lines are
// delayed where their address is over its limits (limits.go).
func (p *Proxy) serve(ctx context.Context, conn net.Conn) {
	s := &session{conn: conn}
	remote := conn.RemoteAddr().String()
	addr, _, err := net.SplitHostPort(remote)
	if err != nil {
		addr = remote
	}
	if !p.opts.Limits.open(addr) {
		conn.Close()
		p.note(Event{Kind: EventRefused, Level: slog.LevelWarn, Remote: remote, Summary: map[string]any{"why": "connections"}},
			"proxy: too many connections from the address, refusing client", "remote", remote)
		return
	}
	defer p.opts.Limits.close(addr)
	defer func() {
		conn.Close()
		s.watchPairing(nil)
		p.mu.Lock()
		delete(p.conns, s)
		lost := s.cubeLost
		p.mu.Unlock()
		ev, attrs := Event{Kind: EventDisconnected, Level: slog.LevelInfo, Remote: remote}, []any{"remote", remote}
		if lost {
			// Closed by watchLost: the Cube has been lost LostGrace.
			ev.Summary = map[string]any{"why": "cube_lost"}
			attrs = append(attrs, "why", "cube_lost")
		}
		p.note(ev, "proxy: client disconnected", attrs...)
	}()
	// The client's lines are read by a goroutine of their own, so that
	// the connection's end, by either side, ends a wait: sctx is done
	// then.
	sctx, ended := context.WithCancel(ctx)
	lines, done := make(chan string), make(chan struct{})
	defer close(done)
	go readLines(conn, lines, done, ended)
	if !p.waitConnected(sctx) {
		if sctx.Err() != nil {
			return
		}
		p.note(Event{Kind: EventRefused, Level: slog.LevelWarn, Remote: remote, Summary: map[string]any{"why": "cube not connected"}},
			"proxy: cube not connected, refusing client", "remote", remote)
		return
	}
	p.mu.Lock()
	p.conns[s] = struct{}{}
	p.mu.Unlock()
	// The Cube is connected even where the listener has stopped
	// meanwhile: a client accepted at the stop gets no greeting, and
	// none is counted among its address's reads. A later stop finds the
	// client listed and closes it.
	if ctx.Err() != nil {
		return
	}
	if !p.opts.Limits.delay(sctx, addr, 'H', greetingReads) {
		return
	}
	p.note(Event{Kind: EventConnected, Level: slog.LevelInfo, Remote: remote}, "proxy: client connected", "remote", remote)
	for _, m := range p.greeting() {
		if err := s.write(m); err != nil {
			return
		}
	}

	// The lines read ahead while an a: waited for its turn come first.
	var pending []string
	for {
		var line string
		if len(pending) > 0 {
			line, pending = pending[0], pending[1:]
		} else {
			var ok bool
			if line, ok = <-lines; !ok {
				break
			}
		}
		// Once the listener has stopped, nothing more of the client's is
		// passed on or counted: a line can be on its way before the
		// connection closed, and a stop before the client was listed
		// closed none.
		if ctx.Err() != nil {
			return
		}
		m, err := cube.ParseLine(line)
		if err == nil && strings.IndexFunc(m.Data, isControl) >= 0 {
			// A CR, a NUL or another control character inside a line could
			// end it for the Cube, and what follows it, an a: among it,
			// would pass unseen.
			err = errors.New("a control character inside the line")
		}
		if err != nil {
			p.log.Debug("proxy: ignoring malformed line", "remote", remote, "error", err)
			continue
		}
		if m.Type == 'q' {
			// Let the client close first, as it expects from the Cube;
			// a server-side close while it still reads shows up as an
			// exception in the original software.
			select {
			case <-lines:
			case <-time.After(time.Second):
			}
			return
		}
		if m.Type == 's' || m.Type == 'r' {
			if reply, ok := p.discard(m, addr, remote); ok {
				if err := s.write(reply); err != nil {
					return
				}
				continue
			}
		} else if !p.opts.Limits.delay(sctx, addr, m.Type, 1) {
			return
		}
		if m.Type == 'a' || m.Type == 'A' {
			if !p.factoryReset(ctx, sctx, s, m, remote, lines, &pending) {
				return
			}
			continue
		}
		if m.Type == 'n' || m.Type == 'x' {
			p.pairing(ctx, s, m, remote)
			continue
		}
		if reply, ok := p.local(m); ok {
			if reply.Type != 0 {
				if err := s.write(reply); err != nil {
					return
				}
			}
			continue
		}
		for _, reply := range p.passthrough(ctx, m, remote) {
			if err := s.write(reply); err != nil {
				return
			}
		}
	}
}

// isControl reports whether r is a control character, which no line of
// the protocol holds.
func isControl(r rune) bool { return r < 0x20 || r == 0x7f }

// resetAhead is how many of a client's lines are read ahead while its a:
// waits, so that the client's leaving is seen.
const resetAhead = 100

// factoryReset passes a client's a: on where Reset lets it, and writes
// the Cube's answer to the client; false where the client is gone. A
// refused one gets no reply, since an invented A: would claim a reset.
// sctx ends with the client's connection.
func (p *Proxy) factoryReset(ctx, sctx context.Context, s *session, m cube.Message, remote string, lines <-chan string, pending *[]string) bool {
	refused := func(why string) {
		summary := map[string]any{}
		if why != "" {
			summary["why"] = why
		}
		p.note(Event{Kind: EventResetRefused, Level: slog.LevelWarn, Remote: remote, Summary: summary},
			"proxy: factory reset refused", "remote", remote, "why", why)
	}
	var reset *Reset
	why := ""
	if p.opts.Reset != nil {
		reset, why = p.opts.Reset(remote)
	}
	if reset == nil {
		refused(why)
		return true
	}
	m.Type = 'a'
	cmd := engine.Command{Priority: engine.PriorityNormal, Passthrough: true, Lines: []cube.Message{m},
		Wanted: func() bool { return sctx.Err() == nil && reset.Wanted() }}
	var done func(engine.Result)
	if p.opts.Command != nil {
		cmd.ID, cmd.Asked, done = p.opts.Command(remote, m, 0)
	}
	t := p.opts.Queue.Enqueue(cmd)
	limit := time.NewTimer(p.opts.ReplyTimeout)
	defer limit.Stop()
	var res engine.Result
	for waiting, ahead, expired := true, lines, limit.C; waiting; {
		select {
		case res = <-t.Done():
			waiting = false
		case <-expired:
			// Still waiting for its turn: not sent. Being sent: its result
			// is waited for, so that no second a: goes beside it.
			expired = nil
			p.opts.Queue.Withdraw(t, context.DeadlineExceeded)
		case <-sctx.Done():
			p.opts.Queue.Withdraw(t, sctx.Err())
			res, waiting = <-t.Done(), false
		case line, ok := <-ahead:
			if !ok {
				ahead = nil
				continue
			}
			if *pending = append(*pending, line); len(*pending) >= resetAhead {
				ahead = nil
			}
		}
	}
	if done != nil {
		done(res)
	}
	reset.Done(res)
	if res.Err != nil {
		p.cmdLog(cmd).Warn("proxy: command failed", "remote", remote, "command", m.String(), "error", res.Err)
	}
	if res.Sent == 0 || cubelan.Unsent(res.Err) {
		if p.opts.Client.Connected() {
			refused(ResetDropped)
		} else {
			refused(ResetOffline)
		}
	}
	for _, reply := range res.Replies {
		if err := s.write(reply); err != nil {
			return false
		}
	}
	return true
}

// readLines hands the client's lines to lines, which it closes once the
// connection ends, having called ended; done closed ends it too.
func readLines(conn net.Conn, lines chan<- string, done <-chan struct{}, ended context.CancelFunc) {
	defer close(lines)
	defer ended()
	r := cube.NewReader(conn)
	for {
		conn.SetReadDeadline(time.Now().Add(24 * time.Hour))
		line, err := r.ReadRaw()
		if err != nil {
			return
		}
		select {
		case lines <- line:
		case <-done:
			return
		}
	}
}

// discard is the answer to a radio command that is not to be sent: the
// duty cycle at the proxy's limit, the settings locked, or the address
// over its rate (limits.go), asked in this order, so that only a command
// that goes on counts for the rate.
func (p *Proxy) discard(m cube.Message, addr, remote string) (cube.Message, bool) {
	b := p.opts.Client.Budget()
	summary := map[string]any{"line": string(m.Type)}
	msg := "proxy: duty cycle exhausted, answering client with a discard"
	switch {
	case !b.UpdatedAt.IsZero() && b.DutyCyclePct >= p.opts.MaxDutyPct:
		summary["duty_pct"] = b.DutyCyclePct
		p.refreshBudget(b)
	case m.Type == 's' && p.opts.Locked != nil && writesSettings(m) && p.opts.Locked():
		summary["duty_pct"], summary["why"] = b.DutyCyclePct, "locked"
		msg = "proxy: settings locked while the server sends a settings run, answering client with a discard"
	case m.Type == 's' && p.structureLocked() && writesLinks(m):
		summary["duty_pct"], summary["why"] = b.DutyCyclePct, "locked"
		msg = "proxy: rooms locked while the server restores a backup, answering client with a discard"
	case !p.opts.Limits.radio(addr):
		summary["why"] = "rate"
		msg = "proxy: too many radio commands a minute, answering client with a discard"
	default:
		return cube.Message{}, false
	}
	p.note(Event{Kind: EventDiscarded, Level: slog.LevelWarn, Remote: remote, Summary: summary},
		msg, "remote", remote, "command", m.String(), "duty_pct", b.DutyCyclePct)
	return cube.Message{Type: 'S', Data: fmt.Sprintf("%02x,1,%02x", b.DutyCyclePct, b.FreeMemorySlots)}, true
}

// waitConnected waits until the server is connected to the Cube,
// ConnectWait at most, and reports whether it is: false where the wait
// ran out or ctx ended first. It waits through the Cube client's
// Changed, as its comment says: the channel first, then Connected, then
// the wait on the channel, so that no change in between is missed. A
// held connection that resumes brings no greeting, and Changed tells it
// all the same.
func (p *Proxy) waitConnected(ctx context.Context) bool {
	c := p.opts.Client
	timer := time.NewTimer(p.opts.ConnectWait)
	defer timer.Stop()
	for {
		changed := c.Changed()
		if c.Connected() {
			return true
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return false
		case <-timer.C:
			return false
		}
	}
}

// greeting builds what a fresh connection to the Cube receives: H with
// a new connection id and the current budget and clock, then M, C… and L.
func (p *Proxy) greeting() []cube.Message {
	snap := p.opts.Client.Snapshot()
	md := snap.Metadata()
	vs := p.virtuals()
	skip, skipRooms := p.clientHidden(md, vs), p.hiddenRooms(md)
	lines := snap.LinesExcluding(skip, skipRooms)
	for i, m := range lines {
		if m.Type == 'H' {
			lines[i] = p.hello(snap.Hello())
		}
	}
	if len(vs) > 0 && md != nil {
		lines = p.virtualGreeting(lines, md, skip, skipRooms, vs)
	}
	return lines
}

// hello builds the H line for a new client from the Cube's greeting with
// a fresh connection id, the current budget and the local clock.
func (p *Proxy) hello(h *cube.Hello) cube.Message {
	f := append([]string(nil), h.Fields...)
	for len(f) < 9 {
		f = append(f, "")
	}
	var id [4]byte
	rand.Read(id[:])
	f[4] = hex.EncodeToString(id[:])
	duty, slots := h.DutyCycle, h.FreeMemorySlots
	if b := p.opts.Client.Budget(); !b.UpdatedAt.IsZero() {
		duty, slots = b.DutyCyclePct, b.FreeMemorySlots
	}
	f[5] = fmt.Sprintf("%02x", duty)
	f[6] = fmt.Sprintf("%02x", slots)
	now := time.Now()
	f[7] = fmt.Sprintf("%02x%02x%02x", now.Year()-2000, int(now.Month()), now.Day())
	f[8] = fmt.Sprintf("%02x%02x", now.Hour(), now.Minute())
	return cube.Message{Type: 'H', Data: strings.Join(f, ",")}
}

// local answers the commands that never need the Cube. The returned
// message has type 0 when nothing is to be written.
func (p *Proxy) local(m cube.Message) (cube.Message, bool) {
	snap := p.opts.Client.Snapshot()
	vs := p.virtuals()
	hidden := p.clientHidden(snap.Metadata(), vs)
	switch m.Type {
	case 'l':
		if l, ok := snap.DeviceListLineExcluding(hidden); ok {
			if len(vs) > 0 {
				l = withVirtualEntries(l, vs)
			}
			return l, true
		}
		return cube.Message{}, true
	case 'c':
		rf, err := cube.ParseRFAddress(strings.TrimSpace(m.Data))
		if v, ok := vs[rf]; ok && err == nil {
			return virtualConfigLine(v), true
		}
		if err != nil || hidden[rf] {
			return cube.Message{}, true
		}
		if c, ok := snap.ConfigLine(rf); ok {
			return c, true
		}
	}
	return cube.Message{}, false
}

// passthrough sends one client command to the Cube through the queue and
// returns the Cube's replies.
func (p *Proxy) passthrough(ctx context.Context, m cube.Message, remote string) []cube.Message {
	if (m.Type == 'm' || m.Type == 't') && p.structureLocked() {
		p.noteLocked(m, remote)
		if m.Type == 't' {
			return deleteAnswer(m)
		}
		return []cube.Message{{Type: 'A'}}
	}
	vs := p.virtuals()
	if m.Type == 's' && len(vs) > 0 {
		routed, send := p.routeVirtual(m, vs, remote)
		if !send {
			b := p.opts.Client.Budget()
			return []cube.Message{{Type: 'S', Data: fmt.Sprintf("%02x,0,%02x", b.DutyCyclePct, b.FreeMemorySlots)}}
		}
		m = routed
	}
	lines := []cube.Message{m}
	if m.Type == 't' && (!p.opts.ShowHidden || len(vs) > 0) {
		kept, ok := p.withoutHidden(m, remote)
		if !ok {
			// The Cube acknowledges t: with an empty A line per device.
			return deleteAnswer(m)
		}
		lines = []cube.Message{kept}
	}
	if m.Type == 'm' && (!p.opts.ShowHidden || len(vs) > 0) {
		merged, ok, refuse := p.withHidden(m, vs, remote)
		if refuse {
			// The client expects the Cube's A; nothing was written.
			return []cube.Message{{Type: 'A'}}
		}
		if ok {
			lines = merged
		}
	}
	// What the Cube client would refuse is refused here, by the same
	// function, on the lines as they would go: no command is made of it,
	// so that a client cannot fail commands for devices of its choosing at
	// no cost (AP AlertsStored, D16-B). It gets no reply, as for any
	// command that fails.
	if slices.ContainsFunc(lines, func(l cube.Message) bool { return cube.CheckZero(l) != nil }) {
		p.note(Event{Kind: EventCommandRefused, Level: slog.LevelWarn, Remote: remote, Summary: map[string]any{"line": string(m.Type), "why": "zero_address"}},
			"proxy: a command to radio address 000000 refused", "remote", remote, "command", m.String())
		return nil
	}
	p.log.Debug("proxy: passing command to the cube", "remote", remote, "command", m.String())
	wctx, cancel := context.WithTimeout(ctx, p.opts.ReplyTimeout)
	defer cancel()
	// A metadata write is mirrored into the snapshot, which the Cube
	// does not echo it to. The C line of a c: is in the snapshot when Do
	// returns, a device the server did not know yet, such as one just
	// paired, included: the Cube client's Send applied it. A command that
	// runs as the listener stops is waited for (Stopped), so that its row
	// and its follow-up are those of the Cube's answer.
	w := cubeio.Writer{Client: p.opts.Client, Queue: p.opts.Queue, Stopped: ctx}
	cmd := engine.Command{Priority: engine.PriorityNormal, Passthrough: true, Lines: lines}
	if m.Type == 's' {
		// The device the line is for: the step's, and its new state's.
		if rc, err := cube.ParseRadioCommand(m.Data); err == nil {
			cmd.Target = rc.Target.RFAddress
		}
	}
	if m.Type == 's' && p.opts.BeforeWrite != nil {
		if rc, err := cube.ParseRadioCommand(m.Data); err == nil {
			if done := p.opts.BeforeWrite(rc); done != nil {
				defer done()
			}
		}
	}
	var done func(engine.Result)
	if p.opts.Command != nil {
		cmd.ID, cmd.Asked, done = p.opts.Command(remote, m, cmd.Target)
	}
	res := w.Do(wctx, cmd)
	if done != nil {
		done(res)
	}
	if res.Err != nil {
		p.cmdLog(cmd).Warn("proxy: command failed", "remote", remote, "command", m.String(), "error", res.Err)
		return res.Replies
	}
	if m.Type == 's' && !res.Discarded && p.opts.OnWrite != nil {
		if rc, err := cube.ParseRadioCommand(m.Data); err == nil {
			p.opts.OnWrite(rc)
		} else {
			p.log.Debug("proxy: radio command not understood, not followed up", "remote", remote, "command", m.String(), "error", err)
		}
	}
	if m.Type == 't' && len(res.Replies) > 0 && res.Replies[0].Type == 'A' {
		// The Cube deletes the devices once they answer; the server's
		// copy drops them now, so that the deletion shows at once.
		if _, addrs, err := cube.ParseDeleteDevices(lines[0].Data); err == nil {
			for _, rf := range addrs {
				p.opts.Client.ForgetDevice(rf)
			}
			p.note(Event{Kind: EventDeleted, Level: slog.LevelInfo, Remote: remote, Summary: map[string]any{"devices": rfList(addrs)}},
				"proxy: devices deleted by a client", "remote", remote, "devices", len(addrs))
		}
	}
	if m.Type == 't' && len(res.Replies) > 0 && res.Replies[0].Type == 'A' {
		// The client expects an A line per device it named, as the Cube
		// sends them, also for the hidden ones it left out.
		return deleteAnswer(m)
	}
	// The client sent one line and expects one answer.
	if len(res.Replies) > 1 {
		return res.Replies[len(res.Replies)-1:]
	}
	return res.Replies
}

// refreshBudget has the queue read the Cube's budget again where the one
// that discards is older than the queue's DutyWait: a discard sends
// nothing, so no reply would tell that the duty cycle has fallen. The
// reconnect takes no air time.
func (p *Proxy) refreshBudget(b cubelan.Budget) {
	wait := p.opts.Queue.DutyWait()
	if time.Since(b.UpdatedAt) < wait || !p.opts.Limits.refreshDue(wait) {
		return
	}
	p.opts.Queue.Enqueue(engine.Command{Key: "refresh", Priority: engine.PriorityLow, Reconnect: true})
}

func (p *Proxy) structureLocked() bool {
	return p.opts.StructureLocked != nil && p.opts.StructureLocked()
}

// noteLocked notes a client's command that changes names, rooms or links
// and is not passed on.
func (p *Proxy) noteLocked(m cube.Message, remote string) {
	p.note(Event{Kind: EventDiscarded, Level: slog.LevelWarn, Remote: remote, Summary: map[string]any{"line": string(m.Type), "why": "locked"}},
		"proxy: rooms locked while the server restores a backup, command not passed on", "remote", remote, "line", string(m.Type))
}

// writesLinks reports whether the s: command m changes links or a
// device's room.
func writesLinks(m cube.Message) bool {
	rc, err := cube.ParseRadioCommand(m.Data)
	if err != nil {
		return false
	}
	switch rc.Command {
	case cube.RFAddLinkPartner, cube.RFRemoveLink, cube.RFSetGroupAddress, cube.RFRemoveGroup:
		return true
	}
	return false
}

// writesSettings reports whether the s: command m writes a device's
// settings: a week programme's day, temperatures, valve settings, the
// display mode or the key lock.
func writesSettings(m cube.Message) bool {
	rc, err := cube.ParseRadioCommand(m.Data)
	if err != nil {
		return false
	}
	switch rc.Command {
	case cube.RFSetWeekProgram, cube.RFSetTemperatures, cube.RFSetValveConfig, cube.RFSetDisplayMode, cube.RFLockControls:
		return true
	}
	return false
}

// rfList is a list of radio addresses as text.
func rfList(addrs []cube.RFAddress) []string {
	out := make([]string, len(addrs))
	for i, rf := range addrs {
		out[i] = rf.String()
	}
	return out
}

// deleteAnswer is the Cube's answer to a client's t:, an empty A line
// for each device it names.
func deleteAnswer(m cube.Message) []cube.Message {
	n := 1
	if _, addrs, err := cube.ParseDeleteDevices(m.Data); err == nil && len(addrs) > 1 {
		n = len(addrs)
	}
	out := make([]cube.Message, n)
	for i := range out {
		out[i] = cube.Message{Type: 'A'}
	}
	return out
}

// pairing handles n: and x: from a client. Inclusion mode runs through
// the server (cubeio.Writer.StartPairing), so that every N line reaches
// the client however late the Cube sends it, and the server's own
// device list learns the new devices; a client that sends n: while
// pairing already runs joins it. A time longer than a Cube keeps
// (cubeio.MaxPairingTime) is capped, the time asked logged. x: ends
// pairing for everyone. Neither
// line has a reply of its own; the Cube's N lines, including the empty
// one at the end, are relayed as they come.
func (p *Proxy) pairing(ctx context.Context, s *session, m cube.Message, remote string) {
	w := cubeio.Writer{Client: p.opts.Client, Queue: p.opts.Queue}
	wctx, cancel := context.WithTimeout(ctx, p.opts.ReplyTimeout)
	defer cancel()
	if m.Type == 'x' {
		if err := w.StopPairing(wctx); err != nil {
			p.note(Event{Kind: EventWarning, Level: slog.LevelWarn, Remote: remote, Summary: map[string]any{"what": "pairing_not_stopped"}, Err: err},
				"proxy: stopping pairing failed", "remote", remote, "error", err)
		}
		return
	}
	if p.structureLocked() {
		p.noteLocked(m, remote)
		return
	}
	timeout := 60 * time.Second
	if secs, err := strconv.ParseUint(strings.TrimSpace(m.Data), 16, 16); err == nil && secs > 0 {
		timeout = time.Duration(secs) * time.Second
	}
	summary := map[string]any{}
	attrs := []any{"remote", remote}
	if timeout > cubeio.MaxPairingTime {
		// The Cube would read only the low byte: 300 s would be 44.
		summary["asked"] = int(timeout.Seconds())
		attrs = append(attrs, "asked", int(timeout.Seconds()))
		timeout = cubeio.MaxPairingTime
	}
	summary["seconds"] = int(timeout.Seconds())
	attrs = append(attrs, "seconds", int(timeout.Seconds()))
	lines, stop, err := w.StartPairing(wctx, timeout)
	switch {
	case errors.Is(err, cubelan.ErrInclusionActive):
		lines, stop = p.opts.Client.WatchInclusion()
		p.note(Event{Kind: EventPairing, Level: slog.LevelInfo, Remote: remote, Summary: map[string]any{"joined": true}}, "proxy: client joins the running pairing", "remote", remote)
	case err != nil:
		p.note(Event{Kind: EventWarning, Level: slog.LevelWarn, Remote: remote, Summary: map[string]any{"what": "pairing_not_started"}, Err: err},
			"proxy: pairing not started", "remote", remote, "error", err)
		return
	default:
		p.note(Event{Kind: EventPairing, Level: slog.LevelInfo, Remote: remote, Summary: summary}, "proxy: pairing for a client", attrs...)
	}
	s.watchPairing(stop)
	go func() {
		for l := range lines {
			if s.write(l) != nil {
				return
			}
		}
	}()
}

// withoutHidden removes the hidden devices from a client's t: (delete
// devices) command and logs the refusal: a client that never saw them
// must not delete them, which would also make the Cube send them a
// factory reset. It returns false when nothing is left to send; a t:
// that cannot be decoded is refused as a whole, since it might name a
// hidden device.
func (p *Proxy) withoutHidden(m cube.Message, remote string) (cube.Message, bool) {
	force, addrs, err := cube.ParseDeleteDevices(m.Data)
	if err != nil {
		p.note(Event{Kind: EventDeleteRefused, Level: slog.LevelWarn, Remote: remote, Summary: map[string]any{"why": "not_understood"}, Err: err},
			"proxy: delete command not understood, refused", "remote", remote, "command", m.String(), "error", err)
		return cube.Message{}, false
	}
	vs := p.virtuals()
	hidden := p.clientHidden(p.opts.Client.Snapshot().Metadata(), vs)
	for rf := range vs {
		hidden[rf] = true // a virtual wall thermostat is no device to delete
	}
	var kept []cube.RFAddress
	var refused []string
	for _, rf := range addrs {
		if hidden[rf] {
			refused = append(refused, rf.String())
		} else {
			kept = append(kept, rf)
		}
	}
	if len(refused) == 0 {
		return m, true
	}
	p.note(Event{Kind: EventDeleteRefused, Level: slog.LevelWarn, Remote: remote, Summary: map[string]any{"why": "hidden", "devices": refused, "passed_on": len(kept)}},
		"proxy: refused to delete hidden devices", "remote", remote, "devices", strings.Join(refused, ","), "passed_on", len(kept))
	if len(kept) == 0 {
		return cube.Message{}, false
	}
	return cube.CmdDeleteDevices(force, kept...), true
}

// withHidden puts the hidden devices, and their rooms, back into a
// client's metadata write, so that a client that never saw them cannot
// remove them from the Cube; with virtual wall thermostats (vs) it takes
// them out and puts the real wall thermostats back. The result may need
// several m: parts. refuse is set for a write that must not reach the
// Cube: one that may hold a virtual wall thermostat the proxy cannot
// take out.
func (p *Proxy) withHidden(m cube.Message, vs map[cube.RFAddress]Virtual, remote string) (lines []cube.Message, ok, refuse bool) {
	idx, data, ok := strings.Cut(m.Data, ",")
	if !ok || idx != "00" {
		if len(vs) > 0 {
			p.refuseMetadata("metadata_multipart", remote, nil)
			return nil, false, true
		}
		p.note(Event{Kind: EventWarning, Level: slog.LevelWarn, Summary: map[string]any{"what": "metadata_multipart"}},
			"proxy: multi-part metadata write passed through unchanged; hidden devices may be lost", "index", idx)
		return nil, false, false
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		if len(vs) > 0 {
			p.refuseMetadata("metadata_not_understood", remote, err)
			return nil, false, true
		}
		return nil, false, false
	}
	md, err := cube.DecodeMetadata(raw)
	if err != nil {
		if len(vs) > 0 {
			p.refuseMetadata("metadata_not_understood", remote, err)
			return nil, false, true
		}
		p.note(Event{Kind: EventWarning, Level: slog.LevelWarn, Summary: map[string]any{"what": "metadata_not_understood"}, Err: err},
			"proxy: metadata write not understood, passed through unchanged", "error", err)
		return nil, false, false
	}
	cur := p.opts.Client.Snapshot().Metadata()
	if cur == nil {
		return nil, false, len(vs) > 0
	}
	stripped := stripVirtual(md, vs)
	added := cubeio.KeepHidden(md, cur, p.clientHidden(cur, vs))
	if added == 0 && stripped == 0 {
		return nil, false, false
	}
	cmds, err := cube.WriteMetadataCommands(md)
	if err != nil {
		if len(vs) > 0 {
			p.refuseMetadata("metadata_not_encoded", remote, err)
			return nil, false, true
		}
		p.note(Event{Kind: EventWarning, Level: slog.LevelWarn, Summary: map[string]any{"what": "metadata_not_encoded"}, Err: err},
			"proxy: metadata write with hidden devices could not be encoded, passed through unchanged", "error", err)
		return nil, false, false
	}
	p.log.Info("proxy: hidden devices put back into a client's metadata write", "devices", added, "virtual_taken_out", stripped)
	return cmds, true, false
}

// hidden is the set of devices left out for clients.
func (p *Proxy) hidden(md *cube.Metadata) view.Hidden {
	list := p.opts.Hidden
	if p.opts.HiddenList != nil {
		list = p.opts.HiddenList()
	}
	return view.NewHidden(list, md, p.opts.ShowHidden)
}

// hiddenRooms lists the rooms left out of the greeting: room 255,
// when it holds only hidden devices. Other parking rooms stay visible,
// empty, so that a client allocating the lowest free id cannot reuse
// theirs.
func (p *Proxy) hiddenRooms(md *cube.Metadata) map[uint8]bool {
	if p.opts.ShowHidden {
		return nil
	}
	hidden := p.hidden(md).Rooms(md)
	if !hidden[cube.HiddenRoom] {
		return nil
	}
	return map[uint8]bool{cube.HiddenRoom: true}
}

// discoveryReply builds the reply to a discovery request for the
// serial it names ("" for any), or returns false when the request is
// not for this proxy's Cube, or while the server has lost the Cube
// (cubelan.Client.Lost): a discovery answer says that a Cube is there,
// and other servers and the original software are to see it go. The
// TCP side greets no new client meanwhile (serve), and a client
// connected already reads the last snapshot until the Cube has been lost
// for LostGrace, when it is closed (watchLost).
func (p *Proxy) discoveryReply(serial string, op byte) ([]byte, bool) {
	h := p.opts.Client.Snapshot().Hello()
	if h == nil {
		return nil, false
	}
	mine := p.opts.DiscoverySerial
	if mine == "" {
		mine = h.Serial
	}
	if serial != "" && !strings.EqualFold(serial, h.Serial) && !strings.EqualFold(serial, mine) {
		return nil, false
	}
	if op != cubelan.UDPIdentify {
		p.log.Debug("proxy: discovery request not answered", "op", string(op), "serial", mine)
		return nil, false
	}
	if p.opts.Client.Lost() {
		p.log.Debug("proxy: discovery request not answered, the cube is lost", "serial", mine)
		return nil, false
	}
	fw, _ := strconv.ParseUint(h.Firmware, 16, 16)
	return cubelan.UDPReply(mine, cubelan.UDPIdentify, cubelan.UDPIdentifyData(h.RFAddress, uint16(fw))), true
}

// Responder answers discovery requests for several proxies on one UDP
// socket. A discovery reply carries no address: the client takes the
// packet's source address, so a proxy that listens on a specific IP
// answers from that IP, which lets one host present several Cubes.
//
// The same socket also runs discovery for the server (Discover): the
// Cubes answer to the discovery port, which this socket holds, so the
// request goes out from it and the answers are taken out of what it
// reads.
//
// The port is shared with other programs on the host, such as the
// original software, and a datagram to its unicast address reaches one
// of the sockets only, typically this one. A request from the host
// itself is therefore also answered by the broadcast of the subnet,
// which reaches every socket on the port (replyTargets).
type Responder struct {
	log     *slog.Logger
	mu      sync.Mutex
	members []responderMember

	pc         net.PacketConn
	serving    chan struct{}                    // closed once Serve has its socket
	collectors map[chan cubelan.Packet]struct{} // of Discover and Reboot

	ownSend     time.Time            // the last request Discover or Reboot sent
	opEnd       time.Time            // when the last Discover or Reboot ended
	otherSearch time.Time            // the last search of another program on this host
	others      int                  // such searches seen, for Discover's cut short
	warned      map[string]time.Time // unasked's last line per source and opcode

	// hostNets returns the host's IPv4 networks, each with the host's
	// address in it; nil is hostNetworks.
	hostNets func() []*net.IPNet
	// sent, when set, is told of every reply sent, for the tests.
	sent func(to net.Addr)
	// The timings, zero for their defaults (the constants below).
	searchWindow, searchWaitMax, ownEcho, opGrace, warnEvery time.Duration
}

// Defaults of the Responder's timings.
const (
	// defaultSearchWindow is how long after another program's search on
	// this host Discover and Reboot wait: the original software listens
	// 2 s after each of its searches.
	defaultSearchWindow = 3 * time.Second
	// defaultSearchWaitMax caps that wait.
	defaultSearchWaitMax = 30 * time.Second
	// defaultOwnEcho is how soon after the responder's own request a
	// request from this host is that request, come back through the
	// loopback (within microseconds).
	defaultOwnEcho = 200 * time.Millisecond
	// defaultOpGrace is how long after a Discover or Reboot an answer is
	// a late one to it.
	defaultOpGrace = 5 * time.Second
	// defaultWarnEvery is how often an answer no operation asked for is
	// logged, per source and opcode.
	defaultWarnEvery = time.Minute
)

// ErrSearchShared is Discover's error when another program on this
// host searched while it ran: the Cubes' answers went to that program's
// socket from then on (discoveryNetwork in internal/server), so a Cube
// that did not answer may still be there.
var ErrSearchShared = errors.New("proxy: another program on this host searched for Cubes meanwhile")

// orDefault is d, or def where d is zero.
func orDefault(d, def time.Duration) time.Duration {
	if d == 0 {
		return def
	}
	return d
}

type responderMember struct {
	p    *Proxy
	from *net.UDPConn // bound to the proxy's IP; nil answers from the shared socket
}

// NewResponder creates an empty responder; Add registers proxies.
func NewResponder(log *slog.Logger) *Responder {
	if log == nil {
		log = slog.Default()
	}
	return &Responder{log: log, serving: make(chan struct{}), collectors: map[chan cubelan.Packet]struct{}{}}
}

// Discover runs a search (cubelan.Search) from the responder's socket,
// handed what Serve reads that is no request, and returns its answers.
// Answers of this host's own proxies are among them; the caller tells
// them apart. It waits for Serve to have its socket, and while another
// program on this host searches (waitOtherSearch). Where one searched
// while it ran, it returns its answers with ErrSearchShared.
func (r *Responder) Discover(ctx context.Context, o cubelan.SearchOptions) ([]cubelan.Discovered, error) {
	select {
	case <-r.serving:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := r.waitOtherSearch(ctx); err != nil {
		return nil, err
	}
	ch, pc := r.startOp()
	r.mu.Lock()
	others := r.others
	r.mu.Unlock()
	defer r.endOp(ch)
	o.Packets = ch
	answers, err := cubelan.Search(ctx, pc, o)
	r.mu.Lock()
	cut := r.others != others
	r.mu.Unlock()
	if err == nil && cut {
		err = ErrSearchShared
	}
	return answers, err
}

// startOp registers a Discover or Reboot: a channel for what Serve reads
// that is no request, and the socket, which notes the requests sent.
func (r *Responder) startOp() (chan cubelan.Packet, net.PacketConn) {
	ch := make(chan cubelan.Packet, 64)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.collectors[ch] = struct{}{}
	return ch, ownSends{r.pc, r}
}

// endOp unregisters a Discover or Reboot.
func (r *Responder) endOp(ch chan cubelan.Packet) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.collectors, ch)
	r.opEnd = time.Now()
}

// waitOtherSearch waits until another program on this host has not
// searched for the search window, at most searchWaitMax: while its
// socket is open, the Cubes' answers go to it.
func (r *Responder) waitOtherSearch(ctx context.Context) error {
	limit := time.Now().Add(orDefault(r.searchWaitMax, defaultSearchWaitMax))
	for {
		r.mu.Lock()
		until := r.otherSearch.Add(orDefault(r.searchWindow, defaultSearchWindow))
		r.mu.Unlock()
		if until.After(limit) {
			until = limit
		}
		wait := time.Until(until)
		if wait <= 0 {
			return nil
		}
		r.log.Debug("proxy: waiting for another program's search on this host", "for", wait)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

// ownSends is the responder's socket as Discover and Reboot write to
// it: it notes when they send a request, so that Serve tells the
// request, back through the loopback, from another program's.
type ownSends struct {
	net.PacketConn
	r *Responder
}

// WriteTo notes a request and sends it.
func (c ownSends) WriteTo(b []byte, to net.Addr) (int, error) {
	if _, _, ok := cubelan.ParseUDPRequest(b); ok {
		c.r.mu.Lock()
		c.r.ownSend = time.Now()
		c.r.mu.Unlock()
	}
	return c.PacketConn.WriteTo(b, to)
}

// Reboot sends a Cube's restart request (cubelan.Reboot) from the
// responder's socket, so that the answer, which a Cube sends to port
// 23272 only, comes back here; first it waits while another program on
// this host searches (waitOtherSearch).
func (r *Responder) Reboot(ctx context.Context, addr, serial string) (cubelan.RebootResult, error) {
	select {
	case <-r.serving:
	case <-ctx.Done():
		return cubelan.RebootResult{}, ctx.Err()
	}
	if err := r.waitOtherSearch(ctx); err != nil {
		return cubelan.RebootResult{}, err
	}
	ch, pc := r.startOp()
	defer r.endOp(ch)
	return cubelan.Reboot(ctx, pc, ch, addr, serial)
}

// replyTargets are where a discovery reply to the request from src goes:
// to src, and to the discovery port at src's address, where clients such
// as the original software listen. A request from one of the host's own
// addresses (nets) is also answered by the broadcast of a subnet, at port,
// the port the responder holds: unicast to a shared port reaches one
// socket only, and the requester's may not be the one. The subnet is that
// of from, the address the reply is sent from, or src's where it is sent
// from the wildcard. Not for own, the responder's own request come back
// through the loopback.
func replyTargets(src *net.UDPAddr, from net.IP, port int, nets []*net.IPNet, own bool) []*net.UDPAddr {
	out := []*net.UDPAddr{src}
	if src.Port != cubelan.DiscoveryPort {
		out = append(out, &net.UDPAddr{IP: src.IP, Port: cubelan.DiscoveryPort})
	}
	n := hostNet(nets, src.IP)
	if own || port == 0 || n == nil {
		return out
	}
	if from != nil && !from.IsUnspecified() {
		n = hostNet(nets, from)
	}
	if b := broadcast(n); b != nil {
		out = append(out, &net.UDPAddr{IP: b, Port: port})
	}
	return out
}

// unasked logs a Cube's answer that no Discover or Reboot asked for, at
// Warn, once per source and opcode every warnEvery: another program on
// this host works with a Cube (its network settings, its firmware), and
// the answer came here, so that program misses it. An identify answer
// is logged at Debug only, since another server's proxies answer a
// search on their own host by the subnet's broadcast too, which comes
// here as well. Answers from this host, its own proxies', are not
// logged.
func (r *Responder) unasked(from *net.UDPAddr, b []byte) {
	serial, op, ok := cubelan.ParseUDPReply(b)
	if !ok {
		return
	}
	if op == cubelan.UDPIdentify {
		r.log.Debug("proxy: an identify answer no search of serve's asked for", "from", from.String(), "serial", strings.Trim(serial, "*"))
		return
	}
	r.mu.Lock()
	hostNets := r.hostNets
	r.mu.Unlock()
	if hostNets == nil {
		hostNets = hostNetworks
	}
	if from.IP.IsLoopback() || hostNet(hostNets(), from.IP) != nil {
		return
	}
	key := from.IP.String() + "/" + string(op)
	now := time.Now()
	r.mu.Lock()
	if r.warned == nil {
		r.warned = map[string]time.Time{}
	}
	last, seen := r.warned[key]
	if seen && now.Sub(last) < orDefault(r.warnEvery, defaultWarnEvery) {
		r.mu.Unlock()
		return
	}
	r.warned[key] = now
	r.mu.Unlock()
	r.log.Warn("proxy: a Cube answered another program on this host, and the answer came to serve",
		"from", from.String(), "serial", strings.Trim(serial, "*"), "op", string(op),
		"hint", "stop serve while that program works with the Cube on UDP 23272")
}

// hostNet returns the network of nets whose address is ip, or nil.
func hostNet(nets []*net.IPNet, ip net.IP) *net.IPNet {
	for _, n := range nets {
		if n.IP.Equal(ip) {
			return n
		}
	}
	return nil
}

// broadcast is the directed broadcast address of an IPv4 network, nil
// for one without (a /31, a /32, IPv6).
func broadcast(n *net.IPNet) net.IP {
	if n == nil {
		return nil
	}
	ip, mask := n.IP.To4(), n.Mask
	if ones, bits := mask.Size(); ip == nil || bits == 0 || ones >= bits-1 {
		return nil
	}
	mask = mask[len(mask)-net.IPv4len:]
	b := make(net.IP, net.IPv4len)
	for i := range b {
		b[i] = ip[i] | ^mask[i]
	}
	return b
}

// hostNetworks returns the host's IPv4 networks, but the loopback's,
// each with the host's address in it.
func hostNetworks() []*net.IPNet {
	addrs, err := netif.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var out []*net.IPNet
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() {
			out = append(out, n)
		}
	}
	return out
}

// localPort is the UDP port pc is bound to, or 0.
func localPort(pc net.PacketConn) int {
	if a, ok := pc.LocalAddr().(*net.UDPAddr); ok {
		return a.Port
	}
	return 0
}

// Add registers a proxy. With ip set, replies for it are sent from a
// socket bound to that IP.
func (r *Responder) Add(p *Proxy, ip net.IP) error {
	m := responderMember{p: p}
	if ip != nil && !ip.IsUnspecified() {
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip})
		if err != nil {
			return fmt.Errorf("discovery replies from %s: %w", ip, err)
		}
		m.from = c
	}
	r.mu.Lock()
	r.members = append(r.members, m)
	r.mu.Unlock()
	return nil
}

// Remove unregisters a proxy and closes its reply socket.
func (r *Responder) Remove(p *Proxy) {
	r.mu.Lock()
	defer r.mu.Unlock()
	kept := r.members[:0]
	for _, m := range r.members {
		if m.p == p {
			if m.from != nil {
				m.from.Close()
			}
			continue
		}
		kept = append(kept, m)
	}
	r.members = kept
}

// Serve answers requests on pc until ctx ends, and hands every other
// datagram to the running searches (Discover).
func (r *Responder) Serve(ctx context.Context, pc net.PacketConn) error {
	r.mu.Lock()
	r.pc = pc
	r.mu.Unlock()
	close(r.serving)
	go func() {
		<-ctx.Done()
		pc.Close()
		r.mu.Lock()
		for _, m := range r.members {
			if m.from != nil {
				m.from.Close()
			}
		}
		r.mu.Unlock()
	}()
	buf := make([]byte, 1024)
	for {
		n, src, err := pc.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, net.ErrClosed) {
				return err
			}
			continue
		}
		u, _ := src.(*net.UDPAddr)
		if u != nil {
			// A dual-stack socket gives IPv4 sources IPv4-mapped.
			if ip4 := u.IP.To4(); ip4 != nil && len(u.IP) != net.IPv4len {
				u = &net.UDPAddr{IP: ip4, Port: u.Port}
				src = u
			}
		}
		serial, op, ok := cubelan.ParseUDPRequest(buf[:n])
		if !ok {
			if u != nil {
				pkt := cubelan.Packet{Data: append([]byte(nil), buf[:n]...), From: u}
				r.mu.Lock()
				for ch := range r.collectors {
					select {
					case ch <- pkt:
					default:
					}
				}
				unasked := len(r.collectors) == 0 && time.Since(r.opEnd) > orDefault(r.opGrace, defaultOpGrace)
				r.mu.Unlock()
				if unasked {
					r.unasked(u, pkt.Data)
				}
			}
			continue
		}
		r.mu.Lock()
		members := append([]responderMember(nil), r.members...)
		hostNets, sent := r.hostNets, r.sent
		own := time.Since(r.ownSend) <= orDefault(r.ownEcho, defaultOwnEcho)
		r.mu.Unlock()
		if hostNets == nil {
			hostNets = hostNetworks
		}
		var nets []*net.IPNet
		if u != nil && u.Port == localPort(pc) && !own {
			// A search from this host and this port that is not the
			// responder's own: another program's socket shares the port
			// and gets the Cubes' answers while it is open.
			if nets = hostNets(); hostNet(nets, u.IP) != nil {
				r.mu.Lock()
				r.otherSearch = time.Now()
				r.others++
				r.mu.Unlock()
				r.log.Debug("proxy: another program on this host searches for Cubes", "from", u.String())
			}
		}
		for _, m := range members {
			reply, ok := m.p.discoveryReply(serial, op)
			if !ok {
				continue
			}
			var from net.IP
			conn := pc
			if m.from != nil {
				from, conn = m.from.LocalAddr().(*net.UDPAddr).IP, m.from
			}
			write := func(to net.Addr) {
				conn.WriteTo(reply, to)
				if sent != nil {
					sent(to)
				}
			}
			if u == nil {
				write(src)
				continue
			}
			if nets == nil && !own {
				nets = hostNets()
			}
			for _, to := range replyTargets(u, from, localPort(pc), nets, own) {
				write(to)
			}
			r.log.Debug("proxy: answered discovery", "from", src.String())
		}
	}
}
