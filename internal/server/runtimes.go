// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The runtimes and their proxy listeners come and go while the server
// runs: Run starts those of Options, and the Cube routes (cubes_api.go)
// add a Cube, change its configuration and remove it. Each runtime and
// each listener has a context of its own under Run's, so that one can
// be stopped without the others; a runtime's is under the Cubes'
// context, which outlives Run's by the stop's backups (backupsAtStop).
// A listener that cannot listen - an address the host does not carry
// yet, a port in use - is tried again with a backoff until it listens
// or is stopped (docs/proxy.md). While the maintenance mode shuts the proxies
// (maintenance_follow.go), a listener keeps its place in s.proxies with
// nothing running, and starts when they open again.

import (
	"cmp"
	"context"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/battery"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/sharedport"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// proxyRun is one proxy listener, from its first try until it is
// stopped: listening, or trying again after a failure. The fields after
// done are under s.proxyMu.
type proxyRun struct {
	pl     ProxyListener
	rt     *runtime
	p      *proxy.Proxy
	cancel context.CancelFunc
	done   chan struct{}
	// shut says that the maintenance mode holds the listener closed:
	// no proxy, nothing running, done closed. It is never changed: a
	// listener is shut or opened by another proxyRun in its place.
	shut bool

	listening bool
	err       failure   // the last failure while not listening, with its cause (causeFailure)
	since     time.Time // the first failure of those since it last listened
	next      time.Time // the next try
	tries     int       // the failed tries since it last listened
}

// The waits between a proxy listener's tries: the first, doubled after
// each failure up to the longest (Options.proxyRetry for the tests).
const (
	proxyRetryFirst = time.Second
	proxyRetryMax   = 30 * time.Second
)

// listenProxy opens a proxy's listener: net.Listen, or the tests'
// Options.ProxyListen, which fails as an address the host does not
// carry does.
func (s *Server) listenProxy(addr string) (net.Listener, error) {
	if s.opts.ProxyListen != nil {
		return s.opts.ProxyListen(addr)
	}
	return net.Listen("tcp", addr)
}

// CubeFromRow is the configuration of a Cube row of the store.
func CubeFromRow(row store.Cube) (CubeConfig, error) {
	c := CubeConfig{Serial: row.Serial, Name: row.Name, Addr: row.Address, FollowDiscovery: row.FollowDiscovery, Source: row.Source,
		ProxyAddress: row.ProxyAddress, ProxySerial: row.ProxySerial, ProxyOff: row.ProxyOff, StoreID: row.ID}
	for _, a := range row.Hidden {
		rf, err := cube.ParseRFAddress(a)
		if err != nil {
			return CubeConfig{}, refuseSaying(http.StatusConflict, err.Error(), codeCubeHiddenBad, a)
		}
		c.Hidden = append(c.Hidden, rf)
	}
	return c, nil
}

// hiddenStrings writes a hidden list as the API shows it.
func hiddenStrings(list []cube.RFAddress) []string {
	out := []string{}
	for _, rf := range list {
		out = append(out, rf.String())
	}
	return out
}

// config returns the runtime's configuration. Its Hidden slice is
// shared and never changed in place: setConfig installs a new one, so
// the views and the proxy, which ask for it per event and per message,
// get it without a copy.
func (rt *runtime) config() CubeConfig {
	rt.cfgMu.RLock()
	defer rt.cfgMu.RUnlock()
	return rt.cfg
}

// setConfig changes the runtime's configuration; a new hidden list is
// a new slice, never a change of the old one (see config).
func (rt *runtime) setConfig(change func(*CubeConfig)) {
	rt.cfgMu.Lock()
	defer rt.cfgMu.Unlock()
	change(&rt.cfg)
}

// newRuntime makes the runtime of a Cube whose client starts at addr
// ("" waits for discovery).
func (s *Server) newRuntime(c CubeConfig, addr string) *runtime {
	opts := s.opts
	rt := &runtime{evlog: s.opts.Logger, cfg: c, serial: strings.ToUpper(c.Serial), showHidden: opts.ShowHidden, last: map[cube.RFAddress]*view.State{}, subs: map[chan event]*subscriber{}, eventRing: eventRing[published]{epoch: newEpoch()},
		structure: make(chan struct{}, 1),
		configs:   make(chan struct{}, 1),
		follow:    newFollowUp(opts.FollowUpDelays, opts.FollowUpReconnectGap, opts.RefreshInterval > 0, opts.StructureChecks)}
	rt.battery = &battery.Tracker{DecalcOf: rt.decalcOf}
	rt.devClocks = newDeviceClocks(rt)
	rt.confirms.within = cmp.Or(opts.confirmWithin, defaultConfirmWithin)
	rt.clock = s.checkNow
	// Not the context of the request that brought it: its end must not cut
	// the check's reads of the store.
	rt.judge = func() { s.checkMismatches(context.Background(), rt) }
	rt.ring = &s.ring
	rt.resets.hold = rt.errWatch.hold // a flag that keeps coming back (errorwatch.go)
	copts := cubelan.Options{Addr: addr, PollInterval: max(opts.PollInterval, 0), Hold: opts.CubeHold, Logger: s.partLog("cube", rt), EventLines: true}
	if opts.cubeOptions != nil {
		opts.cubeOptions(&copts)
	}
	rt.client = cubelan.New(copts)
	qopts := opts.Queue
	qopts.Observer = s.newObserver(rt)
	qopts.OnHold = rt.held
	if gate := opts.holdGate; gate != nil {
		// the hold's event first, which a test may wait for
		qopts.OnHold = func(h engine.Hold) { rt.held(h); gate(h) }
	}
	// The record of who asked for what (asked.go), made as each line is
	// sent.
	rt.asked.now = s.checkNow
	if next := qopts.OnRadio; next != nil { // a test's own, beside it
		qopts.OnRadio = func(cmd engine.Command, l cube.Message) func(*cube.SendResult, error) {
			done, theirs := rt.onRadio(cmd, l), next(cmd, l)
			return func(r *cube.SendResult, err error) {
				for _, f := range []func(*cube.SendResult, error){done, theirs} {
					if f != nil {
						f(r, err)
					}
				}
			}
		}
	} else {
		qopts.OnRadio = rt.onRadio
	}
	// The queue's lines went to slog.Default() before: serve gave it no
	// logger of its own.
	if qopts.Logger == nil {
		qopts.Logger = s.partLog("queue", rt)
	}
	// The queue's radio lines are readings of the Cube's free slots
	// (slots.go).
	gw := slotsGateway{Client: rt.client, sent: func(m cube.Message, r *cube.SendResult) { s.slotsSent(rt, m, r) }}
	rt.queue = engine.NewQueue(gw, qopts)
	rt.store = opts.Store
	rt.proxyLines = newProxyCounter(rt.write, opts.proxyAfter)
	rt.commandLines = newLineCounter(commandLineRules, rt.write, opts.proxyAfter)
	rt.proxyLimits = proxy.NewLimits()
	rt.bk.look = make(chan struct{}, 1)
	if opts.Store != nil {
		rt.storeID.Store(c.StoreID)
		rt.loadOptions(context.Background())
		s.resumeBackupWatch(context.Background(), rt)
		s.loadRun(rt)
	}
	return rt
}

// register adds a runtime to the Cubes the server serves, by serial,
// or by address while the serial is not known; a key that is taken
// already is refused, so that no runtime runs unreferenced.
func (s *Server) register(rt *runtime) error {
	key := strings.ToLower(rt.cubeSerial())
	if key == "" {
		key = strings.ToLower(rt.config().Addr)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, taken := s.cubes[key]; taken {
		return refuse(http.StatusConflict, codeCubeServedAlready, key)
	}
	s.cubes[key] = rt
	s.order = append(s.order, key)
	s.cubesChanged.nudge()
	return nil
}

// track counts a goroutine of the server in s.wg, unless Run has not
// started or its context is done: Run waits for s.wg after the end, and
// an Add then would race with that Wait. It returns Run's context, or
// nil when nothing may start.
func (s *Server) track() context.Context {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.trackLocked()
}

// trackLocked is track with s.mu held.
func (s *Server) trackLocked() context.Context {
	if s.ctx == nil || s.ctx.Err() != nil {
		return nil
	}
	s.wg.Add(1)
	return s.ctx
}

// unregister removes a runtime under every key it has.
func (s *Server) unregister(rt *runtime) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.cubes {
		if v == rt {
			delete(s.cubes, k)
		}
	}
	kept := s.order[:0]
	for _, k := range s.order {
		if _, ok := s.cubes[k]; ok {
			kept = append(kept, k)
		}
	}
	s.order = kept
	s.cubesChanged.nudge()
}

// trackRuntime is track for a runtime: counted while Run's context
// lives, it returns the Cubes' context, which ends after Run's once the
// stop's backups are taken (Run, backupsAtStop).
func (s *Server) trackRuntime() context.Context {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.trackLocked() == nil {
		return nil
	}
	return s.cubesCtx
}

// startRuntime starts a runtime's connection, queue and loops under the
// Cubes' context; before Run it does nothing, and Run starts it. A
// runtime is started once: addCube starts a Cube added while Run is
// starting, and Run's loop then meets it among the runtimes, so a second
// start does nothing, where a second set of loops would run beside the
// first, two pumps on one runtime among them, and stopRuntime would stop
// only one set. Nothing restarts a runtime: a removed one is made anew.
func (s *Server) startRuntime(rt *runtime) {
	parent := s.trackRuntime()
	if parent == nil {
		return
	}
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	rt.runMu.Lock()
	if rt.done != nil {
		rt.runMu.Unlock()
		cancel()
		s.wg.Done() // trackRuntime's
		return
	}
	rt.cancel, rt.done, rt.life = cancel, done, ctx.Done()
	rt.runMu.Unlock()
	rt.runs.open(ctx)
	var wg sync.WaitGroup
	run := func(f func()) {
		wg.Add(1)
		go func() { defer wg.Done(); f() }()
	}
	run(func() { rt.client.Run(ctx) })
	run(func() { rt.queue.Run(ctx) })
	run(func() { s.pump(ctx, rt) })
	run(func() { s.followUps(ctx, rt) })
	run(func() { s.backupLoop(ctx, rt) })
	run(func() { s.batteryTicks(ctx, rt) })
	run(func() { s.roomCheckLoop(ctx, rt) })
	if s.opts.RefreshInterval > 0 {
		run(func() { s.refresh(ctx, rt) })
	}
	// A settings run starts later, by a request: its goroutine is waited
	// for with the runtime's own.
	go func() { defer s.wg.Done(); wg.Wait(); rt.runs.close(); close(done) }()
}

// stopped is closed once the runtime's context has ended, at the Cube's
// removal or the server's stop; nil, which never is, before its start.
func (rt *runtime) stopped() <-chan struct{} {
	rt.runMu.Lock()
	defer rt.runMu.Unlock()
	return rt.life
}

// stopRuntime stops a runtime's goroutines and waits for them.
func (s *Server) stopRuntime(rt *runtime) {
	rt.runMu.Lock()
	cancel, done := rt.cancel, rt.done
	rt.runMu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

// ensureResponder returns the proxies' discovery socket, opening it on
// first use; nil when the discovery port is taken. The port is shared,
// so that a program on this host that searches for Cubes, such as the
// original software, can bind it too, and the socket is dual-stack
// (discoveryNetwork), so that such a program's IPv4 socket gets the
// Cubes' answers while it is open.
func (s *Server) ensureResponder() *proxy.Responder {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.responder != nil || s.ctx == nil || s.ctx.Err() != nil {
		return s.responder
	}
	pc, err := sharedport.ListenPacket(discoveryNetwork, s.discoveryAddr())
	if err != nil {
		s.log.Warn("proxy: discovery port not available, clients must be given the address", "port", cubelan.DiscoveryPort, "error", err)
		return nil
	}
	r := proxy.NewResponder(s.partLog("proxy", nil))
	s.responder = r
	ctx := s.trackLocked()
	go func() { defer s.wg.Done(); r.Serve(ctx, pc) }()
	return r
}

// startProxy plans one proxy listener (planProxy) and reports whether
// it listens now; none while the maintenance mode shuts the proxies.
// The port is bound once, so that the caller learns at once whether it
// listens; a listener that cannot listen yet is in s.proxies all the
// same, and tried again (runProxy). Only one that listens is in the
// discovery replies and among the listening ones (proxyListening). Where
// a switch is off (proxy_switch.go) it is only kept as a plan, and
// false.
func (s *Server) startProxy(pl ProxyListener) bool {
	rt, err := s.proxyRuntime(pl)
	if err != nil {
		s.log.Error("proxy listener not started", "addr", pl.Addr, "error", err)
		return false
	}
	s.proxySwitchMu.Lock()
	defer s.proxySwitchMu.Unlock()
	return s.planProxy(rt, pl)
}

// startProxyOn is startProxy for the runtime rt. A runtime removeCube
// has begun to remove gets no listener: the check and the listener's
// place in s.proxies are under s.proxyMu, where removeCube marks it, so
// that a start that found the runtime before it was unregistered does
// not listen for a Cube no longer served.
func (s *Server) startProxyOn(rt *runtime, pl ProxyListener) bool {
	parent := s.track()
	if parent == nil {
		return false
	}
	shut, read := s.proxiesToShut(parent)
	pr, ctx := s.newProxyRun(parent, rt, pl)
	s.proxyMu.Lock()
	if rt.removed {
		s.proxyMu.Unlock()
		pr.cancel()
		s.wg.Done() // track's
		s.log.Info("proxy listener not started: its cube is no longer served", "addr", pl.Addr, "serial", rt.cubeSerial())
		return false
	}
	// The mode as read now, and as the tick last applied it: a listener
	// held closed by either is opened by the tick once the mode is off.
	if s.proxiesShut || read && shut {
		done := make(chan struct{})
		close(done)
		s.proxies = append(s.proxies, shutProxyRun(rt, pl, done))
		why := "maintenance mode"
		if s.shutUnread {
			why = "maintenance mode not read"
		}
		s.proxyMu.Unlock()
		pr.cancel()
		s.wg.Done() // track's
		s.log.Info("proxy listener not started: "+why, "addr", pl.Addr, "serial", rt.cubeSerial())
		return false
	}
	s.proxies = append(s.proxies, pr)
	s.proxyMu.Unlock()
	return s.openProxy(ctx, pr)
}

// newProxyRun is a listener about to be opened by openProxy, with its
// proxy and its context under parent.
func (s *Server) newProxyRun(parent context.Context, rt *runtime, pl ProxyListener) (*proxyRun, context.Context) {
	p := proxy.New(proxy.Options{Client: rt.client, Queue: rt.queue, DiscoverySerial: pl.DiscoverySerial, HiddenList: func() []cube.RFAddress { return rt.config().Hidden },
		ShowHidden: rt.showHidden, Limits: rt.proxyLimits, BeforeWrite: rt.proxyWriting, OnWrite: rt.proxyWrote, Logger: s.partLog("proxy", rt),
		OnEvent: rt.proxyEvent, Command: s.proxyCommand(rt), Reset: s.proxyReset(rt), Locked: func() bool { return s.proxyLocked(rt) },
		StructureLocked: func() bool { return s.proxyStructureLocked(rt) }, Virtual: func() []proxy.Virtual { return s.proxyVirtuals(rt) }})
	ctx, cancel := context.WithCancel(parent)
	return &proxyRun{pl: pl, rt: rt, p: p, cancel: cancel, done: make(chan struct{})}, ctx
}

// openProxy makes the first try of a listener that is in s.proxies, hands
// it to runProxy, which ends track's count, and reports whether it
// listens.
func (s *Server) openProxy(ctx context.Context, pr *proxyRun) bool {
	first, _ := s.proxyRetry()
	ln, err := s.listenProxy(pr.pl.Addr)
	if err != nil {
		s.proxyFailed(pr, "proxy listener not started", err, first)
	} else {
		s.proxyUp(pr)
	}
	go s.runProxy(ctx, pr, ln)
	return err == nil
}

// shutProxyRun is the place of a listener the maintenance mode holds
// closed. done is closed once its port is free: the run's before it,
// where it had one, so that stopProxies waits for that too.
func shutProxyRun(rt *runtime, pl ProxyListener, done chan struct{}) *proxyRun {
	return &proxyRun{pl: pl, rt: rt, cancel: func() {}, done: done, shut: true}
}

// shutProxies closes every proxy listener, those trying to listen too,
// drops their clients and takes them out of the discovery replies, and
// waits until their ports are free; from then on none is started
// (startProxyOn). The discovery socket stays, and so does the server's
// own connection to each Cube. With none open it does nothing more.
func (s *Server) shutProxies() {
	s.proxyMu.Lock()
	s.proxiesShut = true
	var stop []*proxyRun
	for i, pr := range s.proxies {
		if !pr.shut {
			stop = append(stop, pr)
			s.proxies[i] = shutProxyRun(pr.rt, pr.pl, pr.done)
		}
	}
	s.proxyMu.Unlock()
	for _, pr := range stop {
		pr.cancel() // serveProxy takes it out of the discovery replies
		<-pr.done
		s.log.Info("cube proxy stopped: maintenance mode", "addr", pr.pl.Addr, "serial", pr.rt.cubeSerial())
	}
}

// openProxies starts the listeners shutProxies and startProxyOn hold
// closed. One removed meanwhile (stopProxies) is left out.
func (s *Server) openProxies() {
	s.proxyMu.Lock()
	s.proxiesShut = false
	var shut []*proxyRun
	for _, pr := range s.proxies {
		if pr.shut {
			shut = append(shut, pr)
		}
	}
	s.proxyMu.Unlock()
	for _, old := range shut {
		parent := s.track()
		if parent == nil {
			return
		}
		pr, ctx := s.newProxyRun(parent, old.rt, old.pl)
		s.proxyMu.Lock()
		i := slices.Index(s.proxies, old)
		if i < 0 || old.rt.removed {
			s.proxyMu.Unlock()
			pr.cancel()
			s.wg.Done() // track's
			continue
		}
		s.proxies[i] = pr
		s.proxyMu.Unlock()
		s.openProxy(ctx, pr)
	}
}

// proxyRetry returns the first and the longest wait between a proxy
// listener's tries.
func (s *Server) proxyRetry() (first, longest time.Duration) {
	first, longest = s.opts.proxyRetry[0], s.opts.proxyRetry[1]
	if first <= 0 {
		first = proxyRetryFirst
	}
	if longest <= 0 {
		longest = proxyRetryMax
	}
	return first, max(first, longest)
}

// runProxy serves a proxy listener while it listens, and tries to
// listen again after a failure, with a wait that doubles from the first
// to the longest, until ctx ends. ln is the listener of startProxy's
// try, nil where it failed.
func (s *Server) runProxy(ctx context.Context, pr *proxyRun, ln net.Listener) {
	defer s.wg.Done()
	defer close(pr.done)
	first, longest := s.proxyRetry()
	wait := first
	for {
		if ln != nil {
			err := s.serveProxy(ctx, pr, ln)
			if ctx.Err() != nil {
				return
			}
			wait = first
			s.proxyFailed(pr, "proxy listener failed", err, wait)
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		var err error
		if ln, err = s.listenProxy(pr.pl.Addr); err != nil {
			wait = min(wait*2, longest)
			s.proxyFailed(pr, "proxy listener not started", err, wait)
			continue
		}
		if ctx.Err() != nil {
			ln.Close()
			return
		}
		s.proxyUp(pr)
	}
}

// proxyUp marks a proxy listener as listening, adds it to the discovery
// replies where it answers discovery, and logs it.
func (s *Server) proxyUp(pr *proxyRun) {
	discovery := false
	if pr.pl.Discovery {
		if r := s.ensureResponder(); r != nil {
			host, _, _ := net.SplitHostPort(pr.pl.Addr)
			if err := r.Add(pr.p, net.ParseIP(host)); err != nil {
				s.log.Error("proxy discovery not started", "addr", pr.pl.Addr, "error", err)
			} else {
				discovery = true
			}
		}
	}
	s.proxyMu.Lock()
	tries := pr.tries
	pr.listening, pr.err, pr.since, pr.next, pr.tries = true, failure{}, time.Time{}, time.Time{}, 0
	s.proxyMu.Unlock()
	attrs := []any{"addr", pr.pl.Addr, "serial", pr.rt.cubeSerial(), "discovery", discovery, "discovery_serial", pr.pl.DiscoverySerial}
	if tries > 0 {
		attrs = append(attrs, "tries", tries+1)
	}
	s.log.Info("cube proxy listening", attrs...)
}

// serveProxy serves a listening proxy listener until ctx ends or the
// listener fails, then takes it out of the discovery replies.
func (s *Server) serveProxy(ctx context.Context, pr *proxyRun, ln net.Listener) error {
	sctx, cancel := context.WithCancel(ctx)
	err := pr.p.ServeTCP(sctx, ln)
	cancel()
	s.proxyMu.Lock()
	pr.listening = false
	s.proxyMu.Unlock()
	s.mu.RLock()
	r := s.responder
	s.mu.RUnlock()
	if r != nil {
		r.Remove(pr.p)
	}
	return err
}

// proxyFailed records a proxy listener's failure and when it is tried
// again, and logs it: at Error the first failure and one whose error
// differs from the last, at Debug a failure that repeats the last.
func (s *Server) proxyFailed(pr *proxyRun, msg string, err error, wait time.Duration) {
	now := time.Now()
	f := causeFailure(err)
	s.proxyMu.Lock()
	repeat := pr.tries > 0 && pr.err.Error == f.Error
	if pr.tries == 0 {
		pr.since = now
	}
	pr.tries++
	pr.err, pr.next = f, now.Add(wait)
	tries := pr.tries
	s.proxyMu.Unlock()
	if repeat {
		s.log.Debug("proxy listener retry", "addr", pr.pl.Addr, "serial", pr.rt.cubeSerial(), "error", err, "tries", tries, "retry_in", wait)
		return
	}
	s.log.Error(msg, "addr", pr.pl.Addr, "serial", pr.rt.cubeSerial(), "error", err, "retry_in", wait)
}

// stopProxies stops the proxy listeners of a runtime, those trying to
// listen too, and waits until their ports are free.
func (s *Server) stopProxies(rt *runtime) {
	s.proxyMu.Lock()
	var stop []*proxyRun
	kept := s.proxies[:0]
	for _, pr := range s.proxies {
		if pr.rt == rt {
			stop = append(stop, pr)
		} else {
			kept = append(kept, pr)
		}
	}
	s.proxies = kept
	s.proxyMu.Unlock()
	s.mu.RLock()
	r := s.responder
	s.mu.RUnlock()
	for _, pr := range stop {
		pr.cancel()
		if r != nil {
			r.Remove(pr.p)
		}
		<-pr.done
		s.log.Info("cube proxy stopped", "addr", pr.pl.Addr, "serial", rt.cubeSerial())
	}
}

// proxyListening returns the addresses a runtime's proxies listen on.
func (s *Server) proxyListening(rt *runtime) []string {
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	var out []string
	for _, pr := range s.proxies {
		if pr.rt == rt && pr.listening {
			out = append(out, pr.pl.Addr)
		}
	}
	return out
}

// proxyFailure is a proxy listener that does not listen, as a Cube in
// the API shows it: its address, the last error, with the code and
// params of its cause where that is known (causeFailure), since when it
// fails, when it is tried next, and the tries so far.
type proxyFailure struct {
	Addr        string         `json:"addr"`
	Error       string         `json:"error"`
	ErrorCode   string         `json:"error_code,omitempty"`
	ErrorParams map[string]any `json:"error_params,omitempty"`
	Since       time.Time      `json:"since"`
	NextTry     time.Time      `json:"next_try"`
	Tries       int            `json:"tries"`
}

// proxyStatus is a proxy listener as GET /api/v1/system shows it: its
// Cube, its address, whether it listens, and, where it does not, the
// fields of proxyFailure.
type proxyStatus struct {
	Serial string `json:"serial,omitempty"`
	// DiscoverySerial is the serial the listener answers discovery with:
	// the Cube's proxy serial where one is set, else the Cube's own; ""
	// where it answers no discovery (only one on the Cube port does).
	DiscoverySerial string         `json:"discovery_serial,omitempty"`
	Addr            string         `json:"addr"`
	Listening       bool           `json:"listening"`
	Error           string         `json:"error,omitempty"`
	ErrorCode       string         `json:"error_code,omitempty"`
	ErrorParams     map[string]any `json:"error_params,omitempty"`
	Since           *time.Time     `json:"since,omitempty"`
	NextTry         *time.Time     `json:"next_try,omitempty"`
	Tries           int            `json:"tries,omitempty"`
	// StoppedBy is the switch that keeps a planned listener stopped,
	// "server" (proxy.enabled) or "cube" (the Cube's proxy_enabled);
	// absent for one that runs or tries to (proxy_switch.go).
	StoppedBy string `json:"stopped_by,omitempty"`
}

// failure returns a slot's failure, with s.proxyMu held; false while it
// listens, or before its first try has ended.
func (pr *proxyRun) failure() (proxyFailure, bool) {
	if pr.listening || pr.tries == 0 {
		return proxyFailure{}, false
	}
	return proxyFailure{Addr: pr.pl.Addr, Error: pr.err.Error, ErrorCode: pr.err.Code, ErrorParams: pr.err.Params,
		Since: pr.since, NextTry: pr.next, Tries: pr.tries}, true
}

// proxyFailing returns a runtime's proxy listeners that do not listen.
func (s *Server) proxyFailing(rt *runtime) []proxyFailure {
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	var out []proxyFailure
	for _, pr := range s.proxies {
		if f, ok := pr.failure(); ok && pr.rt == rt {
			out = append(out, f)
		}
	}
	return out
}

// proxyStatuses returns every proxy listener, listening or not.
func (s *Server) proxyStatuses() []proxyStatus {
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	out := []proxyStatus{}
	for _, pr := range s.proxies {
		st := proxyStatus{Serial: pr.rt.cubeSerial(), Addr: pr.pl.Addr, Listening: pr.listening}
		if pr.pl.Discovery {
			st.DiscoverySerial = cmp.Or(pr.pl.DiscoverySerial, st.Serial)
		}
		if f, ok := pr.failure(); ok {
			st.Error, st.ErrorCode, st.ErrorParams = f.Error, f.ErrorCode, f.ErrorParams
			st.Since, st.NextTry, st.Tries = &f.Since, &f.NextTry, f.Tries
		}
		out = append(out, st)
	}
	for _, p := range s.proxyPlans {
		if s.proxyRunning(p) || s.proxyAllowed(p.rt) {
			continue
		}
		st := proxyStatus{Serial: p.rt.cubeSerial(), Addr: p.pl.Addr, StoppedBy: proxyStoppedCube}
		if s.proxyDisabled.Load() {
			st.StoppedBy = proxyStoppedServer
		}
		if p.pl.Discovery {
			st.DiscoverySerial = cmp.Or(p.pl.DiscoverySerial, st.Serial)
		}
		out = append(out, st)
	}
	return out
}

// proxyRunning reports whether a plan has a run, with s.proxyMu held.
func (s *Server) proxyRunning(p proxyPlan) bool {
	for _, pr := range s.proxies {
		if pr.rt == p.rt && pr.pl.Addr == p.pl.Addr {
			return true
		}
	}
	return false
}

// proxyAddress is the proxy address configured for a runtime.
func (s *Server) proxyAddress(rt *runtime) string { return rt.config().ProxyAddress }

// startCubeProxy plans and starts the listener of a Cube configured
// through the API: on its proxy address, or on the Cube port when it is
// the only Cube and nothing else is planned; with -proxy on the command
// line, the listeners are left as they are. The caller holds
// s.proxySwitchMu.
func (s *Server) startCubeProxy(rt *runtime) {
	if s.opts.ProxyFixed {
		return
	}
	cfg := rt.config()
	addr := cfg.ProxyAddress
	if addr == "" {
		if s.proxiesPlannedBesides(rt) || len(s.runtimes()) != 1 {
			s.log.Warn("cube served without a proxy: other cubes are served and this one has no proxy address", "serial", rt.cubeSerial())
			return
		}
		addr = ":" + strconv.Itoa(cubelan.CubePort)
	}
	addr = withCubePort(addr)
	_, port, _ := net.SplitHostPort(addr)
	pl := ProxyListener{Serial: rt.cubeSerial(), Addr: addr, Discovery: port == strconv.Itoa(cubelan.CubePort), DiscoverySerial: cfg.ProxySerial}
	s.planProxy(rt, pl)
}

// withCubePort adds the Cube's port to an address that has none.
func withCubePort(addr string) string {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return net.JoinHostPort(addr, strconv.Itoa(cubelan.CubePort))
	}
	return addr
}

// addCube starts serving a Cube row: its runtime, its proxy, and a
// search for its address when it has none.
func (s *Server) addCube(row store.Cube) (*runtime, error) {
	cfg, err := CubeFromRow(row)
	if err != nil {
		return nil, err
	}
	addr := cfg.Addr
	if addr == "" {
		if f, ok := s.foundInfo(row.Serial); ok && f.Address != "" {
			addr = net.JoinHostPort(f.Address, strconv.Itoa(s.cubePort()))
		}
	}
	rt := s.newRuntime(cfg, addr)
	if err := s.register(rt); err != nil {
		return nil, err
	}
	s.startRuntime(rt)
	s.proxySwitchMu.Lock()
	s.startCubeProxy(rt)
	s.proxySwitchMu.Unlock()
	s.proxyAlert(context.Background(), proxyAlertSwitch) // the Cube may have brought a listener
	if addr == "" {
		s.wakeDiscovery()
	}
	return rt, nil
}

// removeCube stops serving a Cube. It marks the runtime removed first,
// so that no listener starts for it while it goes (startProxyOn).
func (s *Server) removeCube(rt *runtime) {
	s.proxyMu.Lock()
	rt.removed = true
	s.dropProxyPlansLocked(rt)
	s.proxyMu.Unlock()
	s.stopProxies(rt)
	s.stopRuntime(rt)
	rt.proxyLines.close() // while the Cube's lines still have their place
	rt.commandLines.close()
	s.unregister(rt)
	s.proxyAlert(context.Background(), proxyAlertSwitch) // its listeners are gone
}

// cubePort is the TCP port of a Cube whose address comes from discovery.
func (s *Server) cubePort() int {
	if s.opts.CubePort != 0 {
		return s.opts.CubePort
	}
	return cubelan.CubePort
}
