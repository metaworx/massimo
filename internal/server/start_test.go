// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The one start of the server's tests (AP TestInfrastructure, Block 5),
// the recorded greeting they share, and the kit's clock as the server
// takes it. docs/testing.md, "The start".

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// fixture is the greeting recorded from a Cube with firmware 1.1.3, the
// fake Cube's KEQ0000100.
const fixture = "../protocol/cube/testdata/cube-fw0113-greeting.txt"

// recorded returns a copy of the recorded greeting, the test's to
// change.
func recorded(t testing.TB) []cube.Message {
	t.Helper()
	return cubewatch.Greeting(t)
}

// awayWait is how long a test waits for the Cube client to see that a
// fake Cube closed: the kit's wait. A poll on its way at the close ends
// with the connection, and waits out no reply timeout first (AP
// SteadyTests, Block 42); before that fix the wait added the client's
// reply timeout of 10 s.
var awayWait = testkit.For(testkit.Wait)

// regreeted has fc drop its clients' connections, as a Cube that closes
// them does, and waits until the Cube client of rt has read fc's next
// greeting, on a connection made after the drop, and the pump has
// handled it: the greeting's lines in the snapshot, its log lines kept.
// It waits awayWait: the client dials again after its backoff, a poll on
// its way at the drop included, which ends with the connection (AP
// SteadyTests, Blocks 31 and 42).
func regreeted(t *testing.T, fc *fakecube.Server, rt *runtime) {
	t.Helper()
	n := fc.Connections()
	fc.Drop()
	testkit.Eventually(t, "the Cube client's next greeting after the drop", func() bool {
		return fc.Connections() > n && rt.client.Connected()
	}, awayWait)
	rt.pumpSync(t)
}

// kitClock is the kit's clock as the notify.Clock of the server's
// options (Options.clock, Options.notifyClock).
type kitClock struct{ *testkit.Clock }

func (c kitClock) AfterFunc(d time.Duration, f func()) notify.Timer { return c.Clock.AfterFunc(d, f) }

// rig is a server startServer started for a test, and what the test
// reaches it by.
type rig struct {
	t     *testing.T
	fc    *fakecube.Server             // the fake Cube KEQ0000100; nil with withCubes
	addr  string                       // fc's address
	lines *testkit.Watch[cube.Message] // every line fc received, from its first
	s     *Server
	ts    *httptest.Server               // the server's API
	st    *store.Store                   // nil without a store
	saved bool                           // the Cube is a row of st (stored, onStore)
	rt    *runtime                       // KEQ0000100's runtime; nil with withCubes
	log   *testkit.Watch[testkit.Record] // the server's log, with withLog; nil without
	// gate is where the holds of the server's queues wait while the test
	// holds it (holdQueue); open otherwise.
	gate testkit.Gate
	// tickets is the clock of the server's stream tickets, which stands
	// until the test moves it on: a ticket the test redeems late is
	// refused for what the test did meanwhile, never for its age
	// (lateTicket). docs/testing.md, "The kit".
	tickets *testkit.Clock
	// stop stops the server: the gate opened, the API, then Run, whose
	// end it waits for. It is the cleanup's too, and does nothing the
	// second time.
	stop func()
}

// holdQueue holds the queue's holds from now on, of each Cube the rig
// serves: a hold that begins - too few free memory slots, the duty cycle
// used up - waits at its start, after its event, until the release,
// whatever its own wait (engine.Options.SlotWait, DutyWait), so that a
// test acts within a hold for as long as it needs. Holds nest; the rig's
// stop lets them go too. docs/testing.md, "A write's deadline".
func (r *rig) holdQueue() (release func()) { return r.gate.Hold() }

// queueHeld waits until a hold of the queue waits at the rig's gate
// (holdQueue).
func (r *rig) queueHeld() {
	r.t.Helper()
	r.gate.Held(r.t, "a hold of the queue held by the test")
}

// startConfig is what the options of startServer chose.
type startConfig struct {
	t        *testing.T
	opts     Options
	optsSet  bool
	edits    []func(*Options)
	st       *store.Store
	storeNow func() time.Time          // the clock of the store the start opens: storeOn
	stored   bool                      // the Cube is a row of the store
	seed     func(*store.Store, int64) // writes to the store before the start
	greeting []cube.Message
	fake     []func(*fakecube.Server)
	fc       *fakecube.Server // the test's, started: overFake
	fcAddr   string
	cube     []func(*CubeConfig)
	cubes    []CubeConfig // withCubes
	given    bool         // withCubes was given
	also     []CubeConfig // alsoCube
	prep     []func(*Server)
	quiet    bool
	clock    func() time.Time // clockChecked
	log      bool
	level    slog.Leveler
}

// A startOpt is an option of startServer.
type startOpt func(*startConfig)

// noFollowUp is the follow-up's one re-read an hour after a
// configuration write, past the end of every test: the start's where the
// options set no FollowUpDelays. The product's own, DefaultFollowUpDelays,
// re-read the written devices' C lines 15 s after the write, which a slow
// runner reaches inside a test that counts the lines the fake Cube
// received (AP SteadyTests, Block 22). A test that checks a re-read sets
// its own delays (fastFollowUps, confirming).
var noFollowUp = []time.Duration{time.Hour}

// withOptions gives the server's options, which the other options then
// change. The start sets their Cubes (withCubes gives others), the
// queue's gap to 1 ms where they set none, and the follow-up's delays to
// noFollowUp where they set none. Given once at most.
func withOptions(o Options) startOpt {
	return func(c *startConfig) {
		if c.optsSet {
			c.t.Fatal("startServer: withOptions given twice")
		}
		c.opts, c.optsSet = o, true
	}
}

// editOptions changes the server's options, after withOptions in
// whatever order the two are given.
func editOptions(f func(*Options)) startOpt {
	return func(c *startConfig) { c.edits = append(c.edits, f) }
}

// stored gives the server a store in a temporary directory, or the one
// its options name, and serves the fake Cube as the store's row
// KEQ0000100, added with the fake's address, as serve does.
func stored() startOpt { return func(c *startConfig) { c.stored = true } }

// storeOn counts the store's own times on clock's, not on the real ones,
// for a test whose clock stands in the past: the store keeps its events
// log.keep_days, 30 days, from its time, and the real one, 30 days past
// the test's start, found the events of a restart's first start too old
// and pruned them as the next start began (storekit.OpenAt). With stored;
// a store given through onStore or again keeps the clock it has.
func storeOn(clock *testkit.Clock) startOpt {
	return func(c *startConfig) { c.storeNow = clock.Now }
}

// onStore is stored over st, the store of an earlier start: its row of
// KEQ0000100 is served where it has one.
func onStore(st *store.Store) startOpt {
	return func(c *startConfig) { c.st, c.stored = st, true }
}

// seedStore writes to the store before the server starts, given the
// Cube's row id; with stored or onStore.
func seedStore(f func(st *store.Store, cubeID int64)) startOpt {
	return func(c *startConfig) { c.seed = f }
}

// seedEvent writes ev to the store at once, as the store keeps an event
// (storedEvent), for the function seedStore is given, which has no t of
// its own: the test's is the one to give. It fails the test on an error.
// An event st.AddEvent hands over is only queued for the writer, which
// starts in Run, after the seed, and which Run flushes before it starts a
// Cube: the seed does not depend on that start. The store prunes at the
// writer's start what is older than log.keep_days, 30 days, from its
// time: an event seeded with a date in the past needs the store on the
// test's clock (storeOn).
func seedEvent(t *testing.T, st *store.Store, cubeID int64, ev event) {
	t.Helper()
	if err := st.InsertEvent(t.Context(), storedEvent(cubeID, ev)); err != nil {
		t.Fatal(err)
	}
}

// withGreeting gives the fake Cube a greeting in place of the recorded
// one.
func withGreeting(g []cube.Message) startOpt { return func(c *startConfig) { c.greeting = g } }

// changeGreeting changes the fake Cube's greeting, the recorded one or
// another given, before the fake starts.
func changeGreeting(f func([]cube.Message) []cube.Message) startOpt {
	return withFake(func(fc *fakecube.Server) { fc.Greeting = f(fc.Greeting) })
}

// rooms gives the fake Cube the rooms fixture (fakecube.RoomsFixture):
// room 1 with a wall thermostat and two radiator thermostats, room 2
// with three radiator thermostats, room 3 with a window contact; the
// fake carries out the commands it takes (fakecube.Server.Apply).
func rooms() startOpt {
	return func(c *startConfig) {
		g, err := fakecube.RoomsFixture()
		if err != nil {
			c.t.Fatal(err)
		}
		c.greeting = g
		c.fake = append(c.fake, func(fc *fakecube.Server) { fc.Apply = true })
	}
}

// withFake changes the fake Cube before it starts.
func withFake(f func(*fakecube.Server)) startOpt {
	return func(c *startConfig) { c.fake = append(c.fake, f) }
}

// overFake serves fc at addr, a fake Cube the test or an earlier start
// started, in place of one of the start's own; the rig does not close
// it.
func overFake(fc *fakecube.Server, addr string) startOpt {
	return func(c *startConfig) { c.fc, c.fcAddr = fc, addr }
}

// again starts over the store and the fake Cube of r, an earlier start,
// as a server starts again after a restart. A store r took through its
// options, not stored, is the test's to give again the same way: again
// does not make its Cube a row of it.
func again(r *rig) startOpt {
	return func(c *startConfig) {
		if r.st != nil && r.saved {
			onStore(r.st)(c)
		}
		overFake(r.fc, r.addr)(c)
	}
}

// withCube changes the configuration of the fake Cube's KEQ0000100.
func withCube(f func(*CubeConfig)) startOpt {
	return func(c *startConfig) { c.cube = append(c.cube, f) }
}

// withCubes serves cubes in place of the fake Cube: the start starts no
// fake and waits for no Cube, for a test of a Cube that is not there
// yet, held by another client, or found by discovery. With none, the
// server serves no Cube.
func withCubes(cubes ...CubeConfig) startOpt {
	return func(c *startConfig) { c.cubes, c.given = cubes, true }
}

// alsoCube serves cfg beside the fake Cube, after it; the start does not
// wait for it. With a store it is a row too, added where the store has
// none.
func alsoCube(cfg CubeConfig) startOpt {
	return func(c *startConfig) { c.also = append(c.also, cfg) }
}

// beforeRun changes the server once it is made, before it runs.
func beforeRun(f func(*Server)) startOpt {
	return func(c *startConfig) { c.prep = append(c.prep, f) }
}

// quiet keeps the server from reading the Cube by itself during a test:
// a poll an hour apart, and no refresh.
func quiet() startOpt { return func(c *startConfig) { c.quiet = true } }

// clockChecked checks the Cube's clock at each greeting against now,
// the server's clock of the Cubes' clocks (cube_clock.go; AP ClockWakeup
// v1.1, Block 3), and reads a clock set back 1 ms after the Cube took
// it. Without it the start leaves the check out and reads no clock back:
// the recorded greeting's clock is weeks behind every test's, and its
// warning would be in every test's log.
func clockChecked(now func() time.Time) startOpt {
	return func(c *startConfig) { c.clock = now }
}

// withLog hands the server a logger at level (nil for Info) whose
// records the rig's log watches.
func withLog(level slog.Leveler) startOpt {
	return func(c *startConfig) { c.log, c.level = true, level }
}

// startServer starts a server for a test, over a fake Cube KEQ0000100
// with the recorded greeting unless the options say otherwise, and
// returns once the Cube is connected, the pump has handled its greeting
// (pumpSync) and the store's writer has written what came before: the
// same for every test. With withCubes it waits for no Cube. The server
// stops at the test's cleanup, or at the rig's stop.
func startServer(t *testing.T, opts ...startOpt) *rig {
	t.Helper()
	c := &startConfig{t: t}
	for _, o := range opts {
		o(c)
	}
	o := c.opts
	if o.Cubes != nil {
		t.Fatal("startServer: the Cubes are withCubes', not the options'")
	}
	if o.Queue.Gap == 0 {
		o.Queue.Gap = time.Millisecond
	}
	for _, f := range c.edits {
		f(&o)
	}
	if o.DiscoveryAddr == "127.0.0.1:0" {
		// The server shares that socket (internal/sharedport), and at port 0
		// the system can give it a port another test's holds.
		o.DiscoveryAddr = testkit.FreeUDPAddr(t)
	}
	if len(o.FollowUpDelays) == 0 { // the product's default (newFollowUp)
		o.FollowUpDelays = noFollowUp
	}
	if (o.Update.Channel != "" || o.Update.Flavour != "") && o.Update.Finder == nil {
		// the server's own check (updateLoop) would ask GitHub
		t.Fatal("startServer: an update channel without UpdateOptions.Finder")
	}
	if c.quiet {
		o.PollInterval, o.RefreshInterval = time.Hour, 0
	}
	if c.clock != nil {
		o.cubeClock, o.clockReadBack = c.clock, time.Millisecond
	} else {
		o.noClockCheck, o.clockReadBack = true, -1
	}
	r := &rig{t: t, st: o.Store, saved: c.stored}
	o.holdGate = func(engine.Hold) { r.gate.Pass() } // open unless the test holds it
	if c.st != nil {
		r.st = c.st
	}
	if r.st == nil && c.stored {
		r.st = storekit.OpenAt(t, "", c.storeNow)
	}
	o.Store = r.st
	if c.given {
		o.Cubes = c.cubes
	} else {
		r.fc, r.addr = c.fc, c.fcAddr
		if r.fc == nil {
			g := c.greeting
			if g == nil {
				g = recorded(t)
			}
			// Before anything else that can fail the test; registered
			// before the server's, so closed after its Run ended.
			r.fc, r.addr = cubewatch.Start(t, append([]func(*fakecube.Server){cubewatch.WithGreeting(g)}, c.fake...)...)
		}
		r.lines = cubewatch.Lines(r.fc)
		cfg := CubeConfig{Serial: "KEQ0000100", Addr: r.addr}
		if c.stored {
			cfg = storedCube(t, r.st, cfg, c.seed)
		}
		for _, f := range c.cube {
			f(&cfg)
		}
		o.Cubes = []CubeConfig{cfg}
	}
	for _, cfg := range c.also {
		if c.stored {
			cfg = storedCube(t, r.st, cfg, nil)
		}
		o.Cubes = append(o.Cubes, cfg)
	}
	if c.log {
		o.Logger, r.log = testkit.LogWatch(c.level)
	}
	r.s = New(o)
	// Before Run and the API, which read the ticket store.
	r.tickets = testkit.NewClock(time.Now())
	r.s.tickets = newTicketStore(r.tickets.Now)
	for _, f := range c.prep {
		f(r.s)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { r.s.Run(ctx); close(done) }()
	r.ts = httptest.NewServer(r.s.Handler())
	var once sync.Once
	r.stop = func() {
		once.Do(func() {
			// A hold the test still holds would hold up the queue's
			// goroutine, and a request waiting behind it the API's close.
			r.gate.Open()
			r.ts.Close()
			cancel()
			// Run ends once the server's goroutines have, the steps of
			// the commands it drained are written (5 s at most) and the
			// log's writer has stopped.
			select {
			case <-done:
			case <-time.After(testkit.Scale(10 * time.Second)):
				t.Errorf("%s waiting for the server's Run to end after its stop", testkit.TimedOut(testkit.Scale(10*time.Second)))
			}
		})
	}
	// Not t.Cleanup: the finished test would keep the rig, the server and
	// its routes among them (testkit.Cleanup).
	testkit.Cleanup(t, r.stop)
	if !c.given {
		r.s.mu.RLock()
		r.rt = r.s.cubes[strings.ToLower(o.Cubes[0].Serial)]
		r.s.mu.RUnlock()
		if r.rt == nil {
			t.Fatalf("startServer: no runtime for %q", o.Cubes[0].Serial)
		}
		testkit.Ready(t, r.rt.client)
		// The greeting's events through the pump: a test that counts the
		// stream's events or the log's lines, or measures a change against
		// the greeting, would otherwise meet them.
		pumpSync(t, r.s)
	}
	if r.st != nil {
		// What the start wrote (server_started) waits in the writer's
		// batch; a line the test writes itself does not, and written in
		// the same millisecond would come before it.
		if err := r.st.FlushEvents(context.Background()); err != nil {
			t.Fatal(err)
		}
		// A store with a log has its alerts once the backfill is through.
		if r.s.beforeBackfill == nil {
			testkit.Eventually(t, "the state of the log's alerts", r.st.AlertsSettled)
		}
	}
	return r
}

// storedCube is cfg as the store's row of its serial, added as a
// configured Cube of the settings file where st has none; seed, where
// given, writes to the store first, given the row's id.
func storedCube(t *testing.T, st *store.Store, cfg CubeConfig, seed func(*store.Store, int64)) CubeConfig {
	t.Helper()
	ctx := context.Background()
	row, ok, err := st.Cube(ctx, cfg.Serial)
	if err != nil {
		t.Fatal(err)
	}
	switch {
	case !ok:
		if row, err = st.AddCube(ctx, store.Cube{Serial: cfg.Serial, Configured: true, Address: cfg.Addr, Source: store.SourceEnv}, 0); err != nil {
			t.Fatal(err)
		}
	case row.Address != cfg.Addr:
		t.Fatalf("startServer: the store's row of %s is at %q, the Cube at %q", cfg.Serial, row.Address, cfg.Addr)
	}
	if seed != nil {
		seed(st, row.ID)
	}
	out, err := CubeFromRow(row)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
