// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package core is the Massimo server as a library for the apps: the
// server of internal/serve that massimo serve runs, started and stopped
// by a few calls, so that an app carries it. golang.org/x/mobile's
// gomobile binds the package into an .aar for Android and an XCFramework
// for iOS (make app-core-android, make app-core-ios; docs/app.md, "The
// core"); the package lives in the root module because it imports
// internal/serve, which a module of its own could not.
//
// # The API
//
//	Start(dataDir, listen, optionsJSON string) error
//	Stop() error
//	Status() string
//	SetEvents(Events)
//	Users(dataDir string) (string, error)
//	CreateOwner(dataDir, name, password string) (string, error)
//	SetPassword(dataDir, name, password string, secondFactorOff bool) (string, error)
//	Maintenance(dataDir string) (string, error)
//	SetMaintenance(dataDir string, on bool) (string, error)
//	CA(dataDir string) (string, error)
//
// Start opens the store in dataDir and serves the API
// and the web UI on listen until Stop. An empty listen is 127.0.0.1:8099,
// the loopback; port 0 takes a free port, which Status gives. It speaks
// TLS alone, under its own certificate authority (CA), at the loopback as
// at every address: a plain HTTP request is redirected to https:// or
// refused. The loopback is the device's, not the app's: every program on
// the same device can reach the port, on Android every app, so what
// carries the core has to treat the port as open to all of them. It never
// runs open: Start refuses a data directory whose store has no user
// ("no owner"), which the app makes first with CreateOwner; no HTTP
// request of the server makes one. There is one server at a time: Start while one
// runs is an error, and Stop where none runs does nothing. Stop returns
// once the server has stopped and the store is closed, or with an error
// after 30 seconds, and then the server still counts as running (Status
// says so, and Start is refused) until its goroutine has ended. Every
// call is safe beside the others, from any thread.
//
// Status is a JSON object, with these keys always present:
//
//	running  whether the server runs
//	address  the address the API listens on, "" while it does not run
//	url      the URL of the API on this device, "" while it does not run:
//	         the address, but 127.0.0.1 where that is every address
//	version  the version the server was given (the options' version)
//	cubes    the Cubes the store holds, each {serial, name, address,
//	         configured}, [] while the server does not run
//	error    only when set: how the last run ended, where it ended by
//	         itself and not by Stop, or what a call to Status met
//
// Users, CreateOwner and SetPassword are what the app does to the users,
// with the store alone (owner.go), whether the server runs or not.
// Maintenance and SetMaintenance read and switch the maintenance mode the
// same way (maintenance.go), which a phone has no command line for. CA is
// the public key of the server's certificate authority, which the app
// pins the server by.
//
// The server's certificate is made at its first start, signed by its own
// certificate authority (internal/certs). A phone changes networks and has
// no command that makes a certificate, so a Start at which the phone has an
// IPv4 address on the LAN that the certificate lacks, and the authority may
// sign, makes a new one under the same authority (serve.TLS's
// RenewForAddress), where listen lets others on the LAN connect, which a
// loopback address alone does not. An app that pinned the authority, and a
// browser that installed it, ask nothing; a browser that only let the
// certificate pass asks once more. The addresses on the LAN are those of
// certs.LANAddresses, not a mobile network's or a VPN's. An IPv6 address
// renews nothing, since a phone may get temporary ones that change. A
// server that runs looks for such an address every 30 seconds too, and
// serves the new certificate from the next handshake. Where a new
// certificate is not written, the server logs that, once for as long as the
// same addresses are lacking, and serves the old one.
//
// Events, which SetEvents registers (nil takes it away), is what the app
// implements to be told:
//
//	OnStatus(json string)        Status's JSON, whenever the server has
//	                             started or stopped, Stop's end and a
//	                             run's own end included
//	OnNotification(json string)  a notification of the server's rules for
//	                             a user, as the server's local deliverer
//	                             takes it (internal/push, Local): the
//	                             notification as Web Push carries it, with
//	                             the user's id added as user_id
//
// The callbacks are made by one goroutine of the core's, one after the
// other, in the order of the events, and never while the core holds a
// lock: a callback may call Status, Start, Stop and SetEvents, and Start
// and Stop never wait for one. The order is the order of the states: a
// status is queued by the change it tells, so a run's end is told before
// the next Start's beginning. A status is the state at its time, which
// Status may have moved on from by the time the app is told. A callback
// that does not return holds the later ones back in a queue that is not
// bounded and does not drop or merge anything; the goroutine exists only
// while the queue holds something. With the Events taken away, what is
// queued is dropped, and nothing is queued while none is registered. A
// callback that panics is logged and does not stop the server.
//
// # The options
//
// optionsJSON is a JSON object, or empty for none. Every key is optional,
// and a key not listed here is refused, as is a value of the wrong kind:
//
//	version            string; the app's version, which the store and the
//	                   API's /healthz name; default "v0.0.0-dev"
//	proxy              array of strings; the Cube proxy's listeners as
//	                   massimo serve -proxy gives them (an address, or
//	                   <serial>=<address>); default ["off"], none
//	announce           bool; announce the server on the LAN by mDNS;
//	                   default false
//	name               string; the name the announcement carries; default
//	                   the device's host name
//	poll_interval      string; a Go duration (10s, 1m); how often each
//	                   Cube is asked for its device list; "0" never
//	refresh_interval   string; a Go duration; how often each Cube is
//	                   read again whole; "0" never
//	discover_interval  string; a Go duration; how often the LAN is
//	                   searched for Cubes; "0" only on request
//
// A key left out takes the server's default, and for the three intervals
// the store's setting where there is one (System settings in the web UI),
// as massimo serve does for its flags. It does not for proxy and
// announce: left out, there is no proxy and no announcement, whatever the
// store holds. And since the proxy is always given to the server, "off"
// where the options give none, the server takes it as fixed by the
// command line: a proxy address changed in the web UI is stored, and
// takes effect at no start of the core. The Cubes themselves are in the
// store, which the web UI (System settings, Cubes) and discovery fill.
//
// A Start that fails returns the server's own error, whose text names
// the command line's flags and variables ("-listen or MASSIMO_LISTEN:
// ...") and means nothing in an app: the app shows words of its own, and
// may log this text.
//
// # What gomobile binds
//
// Only types gomobile binds are exported: strings, an error, the Events
// interface of string methods. A panic that crossed the boundary would
// end the app's process, so every entry point recovers one and returns
// it as an error (Status gives it in the error key), and so does each
// callback and the goroutine the server runs on.
package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"runtime"
	"runtime/debug"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/store"
)

// Events is what the app implements to be told what the server does
// (SetEvents). Its methods take JSON as text, which is what gomobile
// binds.
type Events interface {
	// OnStatus is told the server's state, Status's JSON, whenever the
	// server has started or stopped.
	OnStatus(json string)
	// OnNotification is told a notification the server's rules made for a
	// user: the notification's JSON, as Web Push carries it, with user_id.
	OnNotification(json string)
}

const (
	// defaultListen is where the server listens where Start is given no
	// address: plain HTTP on the loopback, which every program of the
	// device reaches, not the app's page alone (see the package comment).
	defaultListen = "127.0.0.1:8099"
	// defaultVersion is the version of a server the options give none.
	defaultVersion = "v0.0.0-dev"
	// stopWait is how long Stop waits for the server to stop: serve's own
	// grace for the server and the store's closing is 10 s each.
	stopWait = 30 * time.Second
	// statusWait is how long Status waits for the store to list the Cubes.
	statusWait = 5 * time.Second
)

// std is the one server of the process, which the exported functions
// work on; the tests of the host's behaviour make hosts of their own.
var std = newHost()

// Start opens the store in dataDir and serves the API and the web UI on
// listen, 127.0.0.1:8099 where listen is empty, until Stop. A store without
// a user is refused ("no owner"). optionsJSON is a JSON object of options, or empty
// for none; a key it does not know is refused (docs/app.md, "The core").
// Start returns once the server listens, and is an error while one runs.
func Start(dataDir, listen, optionsJSON string) error {
	return guard(std, "Start", func() error { return std.start(dataDir, listen, optionsJSON) })
}

// Stop stops the server and closes the store, and returns when both are
// done, or with an error after 30 seconds, the server then still counted
// as running until it has ended; where none runs it does nothing.
func Stop() error {
	return guard(std, "Stop", func() error { return std.stop() })
}

// Status is the server's state as a JSON object: running, address, url,
// version, cubes, and error where something failed.
func Status() string {
	return std.statusJSON()
}

// SetEvents registers the app's Events, or takes it away with nil.
func SetEvents(e Events) {
	_ = guard(std, "SetEvents", func() error { std.setEvents(e); return nil })
}

// guard runs f and returns its error, or the panic it ended with as one:
// a panic across the boundary gomobile makes ends the app's process.
func guard(h *host, entry string, f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = h.panicError(entry, r)
		}
	}()
	return f()
}

// panicError is a panic of entry as an error, and logs it with the stack.
func (h *host) panicError(entry string, r any) error {
	h.log().Error("core: panic", "entry", entry, "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
	return fmt.Errorf("core: %s panicked: %v", entry, r)
}

// host is the server of one process and what goes with it. The exported
// functions work on std; a test makes a host of its own.
type host struct {
	// lifecycle makes Start and Stop one at a time.
	lifecycle sync.Mutex
	// mu guards the fields below. It is never held across a call out, and
	// a call out is never made by a goroutine that holds lifecycle.
	mu      sync.Mutex
	run     *running
	events  Events
	version string // of the last Start, or the default
	lastErr string // how the last run ended, where it ended by itself
	// queue holds what the app is still to be told, in the order of the
	// states; dispatching says that a goroutine (dispatch) is making the
	// calls, which it does while the queue holds something and no longer.
	queue       []delivery
	dispatching bool

	// open, serveRun and cubes are serve.Open, the instance's Run and the
	// read of its store's Cubes, which a test replaces; logger is the
	// log, nil the process's.
	open     func(context.Context, serve.Config) (*serve.Instance, error)
	serveRun func(context.Context, *serve.Instance) error
	cubes    func(context.Context, *serve.Instance) ([]cubeStatus, error)
	logger   *slog.Logger
}

// delivery is a call to the app, queued with what it tells: a status
// (OnStatus) or a notification (OnNotification), as JSON.
type delivery struct {
	status bool
	json   string
}

// running is a server that was started, until its goroutine ends.
type running struct {
	address string
	url     string
	// dataDir and store are the data directory served and its open store,
	// for the writes of the users while the server runs.
	dataDir string
	store   *store.Store
	cancel  context.CancelFunc
	done    chan struct{} // closed when the goroutine has ended
	// cubes lists the Cubes of the server's store.
	cubes func(context.Context) ([]cubeStatus, error)
}

func newHost() *host {
	return &host{
		version:  defaultVersion,
		open:     serve.Open,
		serveRun: func(ctx context.Context, inst *serve.Instance) error { return inst.Run(ctx) },
		cubes:    cubesOf,
	}
}

func (h *host) log() *slog.Logger {
	if h.logger != nil {
		return h.logger
	}
	return slog.Default()
}

// start is Start.
func (h *host) start(dataDir, listen, optionsJSON string) error {
	o, err := parseOptions(optionsJSON)
	if err != nil {
		return err
	}
	if dataDir == "" {
		return errors.New("core: Start: no data directory")
	}
	if listen == "" {
		listen = defaultListen
	}
	h.lifecycle.Lock()
	defer h.lifecycle.Unlock()
	h.mu.Lock()
	if r := h.run; r != nil {
		h.mu.Unlock()
		return fmt.Errorf("core: the server is running already, at %s; Stop it first", r.address)
	}
	h.mu.Unlock()
	if err := h.requireOwner(dataDir); err != nil {
		return err
	}

	cfg := o.config(dataDir, listen)
	cfg.Logger = h.logger
	cfg.Deliverers = []push.Deliverer{push.Local(h.deliver)}
	ctx, cancel := context.WithCancel(context.Background())
	inst, err := h.open(ctx, cfg)
	if err != nil {
		cancel()
		return fmt.Errorf("core: %w", err)
	}
	r := &running{
		address: inst.Addr(),
		url:     localURL(inst.Addr()),
		dataDir: dataDir,
		store:   inst.Store(),
		cancel:  cancel,
		done:    make(chan struct{}),
		cubes: func(ctx context.Context) ([]cubeStatus, error) {
			return h.cubes(ctx, inst)
		},
	}
	// The Cubes are read here, before the state changes, so that the status
	// is queued in the critical section that makes the state: a read of
	// the store under mu would hold every other call for it.
	cubes, cubesErr := h.readCubes(r)
	h.mu.Lock()
	h.run = r
	h.version = o.version()
	h.lastErr = ""
	h.tellStatusLocked(cubes, cubesErr)
	h.mu.Unlock()
	go h.serve(ctx, r, inst)
	return nil
}

// localURL is the URL of the API as the device reaches it: the address
// listened on, but 127.0.0.1 in place of an unspecified host, which a
// listen on every address gives (0.0.0.0, ::) and no client connects to.
func localURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "https://" + addr
	}
	if ip := net.ParseIP(host); host == "" || ip != nil && ip.IsUnspecified() {
		host = "127.0.0.1"
	}
	return "https://" + net.JoinHostPort(host, port)
}

// serve runs the instance until ctx ends or it fails, then says so.
func (h *host) serve(ctx context.Context, r *running, inst *serve.Instance) {
	defer close(r.done)
	err := func() (err error) {
		defer func() {
			if p := recover(); p != nil {
				err = h.panicError("the server", p)
			}
		}()
		return h.serveRun(ctx, inst)
	}()
	stopped := ctx.Err() != nil // Stop's cancel, before the cancel below
	r.cancel()
	h.mu.Lock()
	if h.run == r {
		h.run = nil
	}
	h.lastErr = ""
	if err != nil && !stopped {
		// Not a stop's end: the server went down by itself.
		h.lastErr = err.Error()
	}
	// Queued with the state it tells, so that the next Start's status
	// cannot come before it; the deferred close of r.done is after it,
	// which Stop waits for.
	h.tellStatusLocked(nil, nil)
	h.mu.Unlock()
	if err != nil && !stopped {
		h.log().Error("core: the server ended", "error", err)
	}
}

// stop is Stop.
func (h *host) stop() error {
	h.lifecycle.Lock()
	defer h.lifecycle.Unlock()
	h.mu.Lock()
	r := h.run
	h.mu.Unlock()
	if r == nil {
		return nil
	}
	r.cancel()
	select {
	case <-r.done:
		return nil
	case <-time.After(stopWait):
		return fmt.Errorf("core: the server did not stop within %s", stopWait)
	}
}

// setEvents is SetEvents.
func (h *host) setEvents(e Events) {
	h.mu.Lock()
	h.events = e
	h.mu.Unlock()
}

// tellStatusLocked queues the status of the state as it is now, with the
// Cubes as they were read (or why they were not), where the app has
// registered; h.mu is held, so that the queue is in the order of the
// states.
func (h *host) tellStatusLocked(cubes []cubeStatus, cubesErr error) {
	if h.events == nil {
		return
	}
	st, _ := h.snapshotLocked()
	h.queueLocked(delivery{status: true, json: compose(st, cubes, cubesErr)})
}

// deliver is the server's local deliverer: the notification, as Web Push
// carries it plus the user's id, queued for the app. It never waits for
// the app.
func (h *host) deliver(userID int64, n notify.Notification) {
	b, err := json.Marshal(struct {
		UserID int64 `json:"user_id"`
		notify.Notification
	}{userID, n})
	if err != nil {
		h.log().Warn("core: a notification was not encoded", "user", userID, "kind", n.Kind, "error", err)
		return
	}
	h.mu.Lock()
	h.queueLocked(delivery{json: string(b)})
	h.mu.Unlock()
}

// queueLocked adds d to the queue, where the app has registered, and has
// a goroutine make the calls unless one does; h.mu is held.
func (h *host) queueLocked(d delivery) {
	if h.events == nil {
		return
	}
	h.queue = append(h.queue, d)
	if !h.dispatching {
		h.dispatching = true
		go h.dispatch()
	}
}

// dispatch makes the queued calls to the app, one after the other, with
// the Events registered at the time of each, and ends where the queue is
// empty. It holds no lock across a call.
func (h *host) dispatch() {
	for {
		h.mu.Lock()
		if len(h.queue) == 0 {
			h.queue = nil
			h.dispatching = false
			h.mu.Unlock()
			return
		}
		d := h.queue[0]
		h.queue[0] = delivery{}
		h.queue = h.queue[1:]
		ev := h.events
		h.mu.Unlock()
		switch {
		case ev == nil:
			// Taken away since it was queued.
		case d.status:
			h.callOut("OnStatus", func() { ev.OnStatus(d.json) })
		default:
			h.callOut("OnNotification", func() { ev.OnNotification(d.json) })
		}
	}
}

// callOut calls the app, and keeps what it panics with from the server.
func (h *host) callOut(what string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			h.log().Error("core: the app's callback panicked", "callback", what, "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
		}
	}()
	f()
}

// status is what Status says.
type status struct {
	Running bool         `json:"running"`
	Address string       `json:"address"`
	URL     string       `json:"url"`
	Version string       `json:"version"`
	Cubes   []cubeStatus `json:"cubes"`
	Error   string       `json:"error,omitempty"`
}

// cubeStatus is a Cube of the store, as Status lists it.
type cubeStatus struct {
	Serial     string `json:"serial"`
	Name       string `json:"name"`
	Address    string `json:"address"`
	Configured bool   `json:"configured"`
}

// snapshot is the state that needs no call into the server.
func (h *host) snapshot() (st status, r *running) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.snapshotLocked()
}

// snapshotLocked is snapshot with h.mu held.
func (h *host) snapshotLocked() (st status, r *running) {
	st = status{Version: h.version, Cubes: []cubeStatus{}, Error: h.lastErr}
	if h.run != nil {
		st.Running, st.Address, st.URL = true, h.run.address, h.run.url
		r = h.run
	}
	return st, r
}

// statusJSON is Status, which never panics: where it would, the state
// that needs no call is given with the error.
func (h *host) statusJSON() (js string) {
	defer func() {
		if r := recover(); r != nil {
			err := h.panicError("Status", r)
			st, _ := h.snapshot()
			st.Error = err.Error()
			js = encode(st)
		}
	}()
	st, r := h.snapshot()
	var cubes []cubeStatus
	var cubesErr error
	if r != nil {
		cubes, cubesErr = h.readCubes(r)
	}
	return compose(st, cubes, cubesErr)
}

// readCubes lists the Cubes of the server r, within statusWait; a panic
// of the read is its error.
func (h *host) readCubes(r *running) (cubes []cubeStatus, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = h.panicError("Status", p)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), statusWait)
	defer cancel()
	return r.cubes(ctx)
}

// compose is the JSON of the status st of a running server with its
// Cubes, or with why they were not read in the error.
func compose(st status, cubes []cubeStatus, cubesErr error) string {
	if cubesErr != nil {
		st.Error = fmt.Sprintf("core: the Cubes were not read: %v", cubesErr)
	} else if cubes != nil {
		st.Cubes = cubes
	}
	return encode(st)
}

// encode is the JSON of a status; it has no field that fails.
func encode(st status) string {
	b, err := json.Marshal(st)
	if err != nil {
		return fmt.Sprintf(`{"running":false,"address":"","url":"","version":%q,"cubes":[],"error":%q}`, defaultVersion, err.Error())
	}
	return string(b)
}

// cubesOf lists the Cubes of the instance's store.
func cubesOf(ctx context.Context, inst *serve.Instance) ([]cubeStatus, error) {
	st := inst.Store()
	if st == nil {
		return nil, nil
	}
	rows, err := st.Cubes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]cubeStatus, 0, len(rows))
	for _, c := range rows {
		out = append(out, cubeStatus{Serial: c.Serial, Name: c.Name, Address: c.Address, Configured: c.Configured})
	}
	return out, nil
}

// versionString is the version as the server names itself, the command's
// way: the version and the build's Go and platform.
func versionString(version string) string {
	return fmt.Sprintf("massimo %s (%s, %s/%s)", version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}
