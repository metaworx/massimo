// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package testkit is what the tests share for waiting: one scale for
// every wait, a wait until a condition holds, a check that something
// does not happen before a given end, and a watch of what comes - log
// records, a stream's events, a channel's values - that waits for the
// next one of a kind (Watch), a clock the test moves on in place of
// waiting for the real one (Clock), a gate that holds a wait of the
// product's until the test lets it go (Gate), the wait for a Cube
// client's first greeting (Ready), a check of a time the product set
// between the moments the test saw (Between), and of a date it took from
// its clock (DayBetween), a request held half sent while the test acts
// on the server that holds it (HoldRequest) and the moments of a test's
// steps, logged as it ends (Moments), a port the test holds while it
// hands its listener on (Listen, ListenPacket), the check that a product
// closed a listener it was handed (Closed), an address where a dial is
// refused until the test ends (RefusedAddr), the rule of parallel tests,
// which a package's guard holds its tests to
// (ParallelOrListed, Swapping), the check that a text holds a secret, a
// one-time code only where its digits stand alone (HoldsSecret), a file
// made once per test binary, of which each test writes a copy
// (FileTemplate, WriteNew), the short
// timings of a quick test Cube client (QuickReplyTimeout,
// QuickPollInterval), and the reply timeout of one whose connection must
// stay up (LiveReplyTimeout). Of its subpackages, cubewatch watches the
// lines a fake Cube receives, and storekit opens a copy of a store the
// migrations made once per test binary.
//
// Every wait is scaled by MASSIMO_TEST_SCALE, a positive number: make
// race sets 2 and make test-armv6 under QEMU 4, so that a slow runner waits longer
// and a fast one no longer than it needs. Where it is not set, the scale
// is the host's load per core where that is above 1, at most 8, so that
// a run beside others on a loaded host waits as long as the load needs;
// 1 elsewhere. A wait that holds returns at once, so the scale costs
// time only where a test would fail, and a wait's failure names the
// scale it used and where it came from (TimedOut).
//
// Only test files import the package (TestOnlyTestsImportTheKit).
// docs/testing.md says how a test waits.
package testkit

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Wait is how long a wait lasts where it does not say otherwise, before
// the scale.
const Wait = 5 * time.Second

// Tick is how often a wait checks its condition where it does not say
// otherwise: often enough to go on soon after it holds, seldom enough
// that a condition asking the server's API does not load a busy runner.
const Tick = 10 * time.Millisecond

// QuickReplyTimeout is the reply timeout of a quick test Cube client
// (cubelan.Options.ReplyTimeout), so short that a fake that answers
// nothing is soon lost. It is a deadline for the fake's answers too, one
// a loaded runner misses. Only a test that waits it out against a silent
// fake, and goes on without that connection, takes it, as it is: the test
// checks the loss it brings. A connection that must stay up takes
// LiveReplyTimeout.
const QuickReplyTimeout = 50 * time.Millisecond

// LiveReplyTimeout is the reply timeout of a test Cube client
// (cubelan.Options.ReplyTimeout) whose connection must stay up: one that
// the test uses, or checks, once the fake speaks, a held one that is to
// resume among them. It is a deadline for answers that come, so it is a
// second and takes the scale, as a wait does: two answers a slow runner
// delays past a short timeout would end a connection, or count it lost
// once more, and a command's late answer fails its Send. A silent fake is
// then lost after two polls of that length.
func LiveReplyTimeout() time.Duration { return Scale(time.Second) }

// QuickPollInterval is the poll interval of a quick test Cube client
// (cubelan.Options.PollInterval, or the server's option of that name),
// so short that the two polls whose silence loses the Cube soon come. It
// is the client's own pace and no wait of the test's, so it takes no
// scale.
const QuickPollInterval = 100 * time.Millisecond

// ScaleVar is the environment variable that scales every wait.
const ScaleVar = "MASSIMO_TEST_SCALE"

// maxLoadScale is the ceiling of the scale the host's load gives: a host
// loaded beyond it runs no test steadily, and the ceiling keeps a failing
// test's waits within go test's own timeout of ten minutes per binary,
// the kit's 5 s becoming 40 s and a scaled minute 8 minutes.
// MASSIMO_TEST_SCALE, where it is set, has none.
const maxLoadScale = 8

// loadavg is the file the host's load is read from, Linux's.
const loadavg = "/proc/loadavg"

// A scaling is the run's scale, and what a wait's failure says of it:
// its value and where it came from.
type scaling struct {
	f    float64
	said string
}

// scale is the run's scaling, read once: ScaleVar's value where it is
// set, the host's load per core otherwise (loadScale). A value of
// ScaleVar that is not a positive number stops the tests at their first
// wait, rather than letting them run with waits nobody asked for.
var scale = sync.OnceValue(func() scaling {
	s, err := runScale(os.Getenv(ScaleVar), hostLoad)
	if err != nil {
		panic("testkit: " + err.Error())
	}
	return s
})

// runScale is the scaling of a run whose ScaleVar is v: v's value where
// it is set, which leaves the load unread; otherwise the scale of the
// load that load reads, 1 where it reads none.
func runScale(v string, load func() (avg float64, cpus int, ok bool)) (scaling, error) {
	if v != "" {
		f, err := parseScale(v)
		if err != nil {
			return scaling{}, err
		}
		return scaling{f, "scale " + formatScale(f) + " from " + ScaleVar}, nil
	}
	avg, cpus, ok := load()
	if !ok || cpus < 1 {
		return scaling{1, "scale 1: " + ScaleVar + " unset, the host's load not read"}, nil
	}
	return loadScale(avg, cpus), nil
}

// loadScale is the scaling of a host whose one-minute load average is
// avg on cpus: the load per core where that is above 1, to the
// hundredth, at most maxLoadScale; 1 otherwise. It is the rule of the
// emulator's first boot (tools/app-emulator/run.sh, budget): a test's
// goroutines get the share of the host's CPUs that the load leaves them.
func loadScale(avg float64, cpus int) scaling {
	per := avg / float64(cpus)
	switch {
	case per <= 1:
		return scaling{1, fmt.Sprintf("scale 1: %s unset, the host's load per core %.2f", ScaleVar, per)}
	case per >= maxLoadScale:
		return scaling{maxLoadScale, fmt.Sprintf("scale %d from the host's load per core, %.2f, at its ceiling", maxLoadScale, per)}
	}
	f := math.Round(per*100) / 100
	return scaling{f, "scale " + formatScale(f) + " from the host's load per core"}
}

// hostLoad reads the host's one-minute load average and its CPUs, on
// Linux; ok is false elsewhere, or where the load cannot be read.
func hostLoad() (avg float64, cpus int, ok bool) {
	if runtime.GOOS != "linux" {
		return 0, 0, false
	}
	b, err := os.ReadFile(loadavg)
	if err != nil {
		return 0, 0, false
	}
	avg, ok = parseLoad(string(b))
	return avg, runtime.NumCPU(), ok
}

// parseLoad reads the one-minute load average, the first field of
// /proc/loadavg.
func parseLoad(s string) (float64, bool) {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0, false
	}
	avg, err := strconv.ParseFloat(f[0], 64)
	if err != nil || !(avg >= 0) || math.IsInf(avg, 0) {
		return 0, false
	}
	return avg, true
}

// parseScale reads a value of ScaleVar: empty is 1.
func parseScale(v string) (float64, error) {
	if v == "" {
		return 1, nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || !(f > 0) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("%s is a positive number, not %q", ScaleVar, v)
	}
	return f, nil
}

// formatScale writes a scale as its shortest number: 2, 1.5, 2.62.
func formatScale(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// Scale returns d times the run's scale: the time a test waits for
// something that takes d on an unhurried machine.
func Scale(d time.Duration) time.Duration {
	return time.Duration(float64(d) * scale().f)
}

// TimedOut is how a wait's failure begins: "timed out after d", d the
// length it waited, scaled, then the scale and where it came from, as in
// "timed out after 10s (scale 2 from MASSIMO_TEST_SCALE)". A helper that
// waits through the kit and words its own failure begins it so too.
func TimedOut(d time.Duration) string {
	return fmt.Sprintf("timed out after %v (%s)", d, scale().said)
}

// An Option changes how long a wait lasts or how often it checks.
type Option func(*wait)

// For makes a wait last d, before the scale, in place of Wait.
func For(d time.Duration) Option { return func(w *wait) { w.d = d } }

// Every makes a wait check its condition every d, in place of Tick; a d
// of 0 or less is Tick.
func Every(d time.Duration) Option { return func(w *wait) { w.tick = d } }

// wait is a wait's length, scaled, and its tick.
type wait struct{ d, tick time.Duration }

// newWait applies the options to Wait and Tick, and scales the length.
func newWait(opts []Option) wait {
	w := wait{d: Wait, tick: Tick}
	for _, o := range opts {
		o(&w)
	}
	if w.tick <= 0 {
		w.tick = Tick // a wait that never sleeps would spin
	}
	w.d = Scale(w.d)
	return w
}

// poll checks cond every tick until it holds or the wait is over; the
// last sleep ends with the wait, and cond is checked once more then.
func poll(w wait, cond func() bool) bool {
	deadline := time.Now().Add(w.d)
	for {
		if cond() {
			return true
		}
		if !sleep(deadline, w.tick) {
			return false
		}
	}
}

// sleep sleeps a tick, or until the deadline where that comes first, and
// reports whether there was time left to sleep.
func sleep(deadline time.Time, tick time.Duration) bool {
	left := time.Until(deadline)
	if left <= 0 {
		return false
	}
	time.Sleep(min(tick, left))
	return true
}

// Eventually checks cond until it holds, and fails the test where it has
// not held within Wait, scaled: "timed out after 5s (scale 1: …) waiting
// for <what>" (TimedOut). Like t.Fatal, it is called from the test's own
// goroutine.
func Eventually(t testing.TB, what string, cond func() bool, opts ...Option) {
	t.Helper()
	w := newWait(opts)
	if !poll(w, cond) {
		t.Fatalf("%s waiting for %s", TimedOut(w.d), what)
	}
}

// Within reports whether cond holds within d, scaled, and fails nothing:
// for a test that says itself what it saw where the wait ran out
// (`if !testkit.Within(…) { t.Fatalf(…) }`), or goes on either way. The
// options are Eventually's; d stands for For(d).
func Within(d time.Duration, cond func() bool, opts ...Option) bool {
	return poll(newWait(append([]Option{For(d)}, opts...)), cond)
}

// Never is the check that something did not happen, what naming it ("a
// backup without a change"): it fails the test where cond holds before
// end does, or where end has not held within Wait, scaled. Once end
// holds, cond is checked once more. The end is what shows that the thing
// would have happened by then - a later line, an event, a count - never
// a fixed time.
func Never(t testing.TB, what string, cond, end func() bool, opts ...Option) {
	t.Helper()
	w := newWait(opts)
	deadline := time.Now().Add(w.d)
	for {
		if cond() {
			t.Fatalf("came, and was not to: %s", what)
			return
		}
		if end() {
			if cond() {
				t.Fatalf("came, and was not to: %s", what)
			}
			return
		}
		if !sleep(deadline, w.tick) {
			t.Fatalf("%s waiting for the end of the check for %s", TimedOut(w.d), what)
			return
		}
	}
}
