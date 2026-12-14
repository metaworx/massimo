// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A read of the user that ended at its deadline is logged, rate-limited
// (readstall.go): the first of a window at once, the rest counted, and the
// count in one line where the window ends, by a timer, so that a flood that
// has stopped is logged too. The tests of the log itself move a
// testkit.Clock for its timer, so that no window takes any time and no line
// depends on a race with the real one; one test lets the real timer end a
// short window, and the two of the whole path hold a real stall (as
// password_read_test.go does) and see its line.

import (
	"errors"
	"log/slog"
	"maps"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// stallWait is the deadline the logs of these tests are told of: the
// attribute "wait" of every line.
const stallWait = 500 * time.Millisecond

// stallRig is a log that writes to a watch and counts its windows by a
// clock the test moves.
type stallRig struct {
	l     *readStallLog
	clock *testkit.Clock
	rec   *testkit.Watch[testkit.Record]
}

func newStallRig(t *testing.T) *stallRig {
	t.Helper()
	logger, rec := testkit.FailureLog(t, slog.LevelDebug)
	r := &stallRig{
		l:     newReadStallLog(func() *slog.Logger { return logger }),
		clock: testkit.NewClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)),
		rec:   rec,
	}
	r.l.after = r.clockAfter
	t.Cleanup(r.l.stop)
	return r
}

// clockAfter starts a timer of the rig's clock.
func (r *stallRig) clockAfter(d time.Duration, f func()) stallTimer {
	return r.clock.AfterFunc(d, f)
}

// notes records n stalls.
func (r *stallRig) notes(n int) {
	for range n {
		r.l.note(stallWait)
	}
}

// lines is what the log wrote, one word for each line: "first" for the line
// of a window's first stall, "more N" for the line that counts N, and what
// is not one of them as it is. A line whose attributes are not exactly the
// deadline, and for a count its size, the window and the deadline, says so:
// no user, no address, no password.
func (r *stallRig) lines() []string {
	var out []string
	for _, rec := range r.rec.Since(0, nil) {
		switch {
		case rec.Level != slog.LevelWarn:
			out = append(out, "not a warning: "+rec.String())
		case rec.Msg == stallFirstMsg:
			if !maps.Equal(rec.Attrs, map[string]string{"wait": "500ms"}) {
				out = append(out, "first with attributes "+rec.String())
				continue
			}
			out = append(out, "first")
		case rec.Msg == stallMoreMsg:
			want := map[string]string{"count": rec.Attrs["count"], "window": "30s", "wait": "500ms"}
			if !maps.Equal(rec.Attrs, want) {
				out = append(out, "more with attributes "+rec.String())
				continue
			}
			out = append(out, "more "+rec.Attrs["count"])
		default:
			out = append(out, "other: "+rec.String())
		}
	}
	return out
}

// want fails the test unless the log has written exactly these lines, in
// this order (see lines), and has as many timers pending as pending says:
// one while a window runs, none while it is over.
func (r *stallRig) want(t *testing.T, pending int, lines ...string) {
	t.Helper()
	got := r.lines()
	if strings.Join(got, "|") != strings.Join(lines, "|") {
		t.Fatalf("the log's lines:\n\t%s\nwant:\n\t%s", strings.Join(got, "\n\t"), strings.Join(lines, "\n\t"))
	}
	if n := r.clock.Pending(); n != pending {
		t.Fatalf("%d timers pending, want %d", n, pending)
	}
}

// The first stall of a window is logged at once, as a warning that names
// the deadline and nothing else, and starts the window.
func TestReadStallLogFirstAtOnce(t *testing.T) {
	t.Parallel()
	r := newStallRig(t)
	r.want(t, 0)

	r.notes(1)
	r.want(t, 1, "first")
	rec := r.rec.Since(0, nil)[0]
	if rec.Level != slog.LevelWarn || rec.Msg != stallFirstMsg {
		t.Fatalf("the first line is %s", rec)
	}
}

// Stalls inside the window are counted and logged at no time: the first
// line stands alone until the window ends.
func TestReadStallLogBurstIsOnlyCounted(t *testing.T) {
	t.Parallel()
	r := newStallRig(t)
	r.notes(1)
	r.notes(9)
	r.want(t, 1, "first")

	// Not yet at the last instant before the window's end.
	r.clock.Add(stallLogWindow - time.Nanosecond)
	r.notes(3)
	r.want(t, 1, "first")
}

// The window's end logs the count by the timer, though no stall comes
// after the burst: the flood may have stopped. Nothing is logged earlier,
// and not again.
func TestReadStallLogCountComesWithoutAnotherStall(t *testing.T) {
	t.Parallel()
	r := newStallRig(t)
	r.notes(1 + 7)
	r.clock.Add(stallLogWindow - time.Nanosecond)
	r.want(t, 1, "first")

	r.clock.Add(time.Nanosecond)
	// A new window begins after the line, and counts nothing yet.
	r.want(t, 1, "first", "more 7")

	// Its end, with nothing counted, logs nothing and ends the log's window.
	r.clock.Add(stallLogWindow)
	r.want(t, 0, "first", "more 7")
	r.clock.Add(10 * stallLogWindow)
	r.want(t, 0, "first", "more 7")
}

// A flood that goes on is one line in each window: a stall after the line
// that counted is counted again, and not logged at once.
func TestReadStallLogOneLinePerWindow(t *testing.T) {
	t.Parallel()
	r := newStallRig(t)
	r.notes(1)
	want := []string{"first"}
	for _, n := range []int{5, 1, 40, 2} {
		r.notes(n)
		r.want(t, 1, want...)
		r.clock.Add(stallLogWindow)
		want = append(want, "more "+strconv.Itoa(n))
		r.want(t, 1, want...)
	}
	// And a last stall is counted in a window that ends without one more.
	r.notes(1)
	r.want(t, 1, want...)
	r.clock.Add(stallLogWindow)
	r.want(t, 1, append(want, "more 1")...)
}

// A window that ends with nothing counted is simply over: it logs nothing,
// holds no timer, and the next stall is the first of a new window, logged
// at once.
func TestReadStallLogEmptyWindowEnds(t *testing.T) {
	t.Parallel()
	r := newStallRig(t)
	r.notes(1)
	r.clock.Add(stallLogWindow)
	r.want(t, 0, "first")

	r.notes(1)
	r.want(t, 1, "first", "first")
	r.notes(2)
	r.clock.Add(stallLogWindow)
	r.want(t, 1, "first", "first", "more 2")
	r.clock.Add(stallLogWindow)
	r.want(t, 0, "first", "first", "more 2")

	r.notes(1)
	r.want(t, 1, "first", "first", "more 2", "first")
}

// After stop no line comes and no timer is pending, with a count that was
// not logged dropped, a timer's function that was on its way when stop was
// called doing nothing, and a stall that comes after it counting for
// nothing. Stopping again is harmless.
func TestReadStallLogStop(t *testing.T) {
	t.Parallel()
	r := newStallRig(t)
	r.notes(4)
	r.want(t, 1, "first")

	r.l.stop()
	r.want(t, 0, "first")
	r.clock.Add(10 * stallLogWindow)
	r.want(t, 0, "first")
	r.notes(3)
	r.want(t, 0, "first")
	r.l.stop()
	r.want(t, 0, "first")
}

// The function of a timer that had fired before stop was called, and
// waited for its lock, writes nothing once stop has run.
func TestReadStallLogStopBeatsAFiredTimer(t *testing.T) {
	t.Parallel()
	r := newStallRig(t)
	var fire func()
	r.l.after = func(_ time.Duration, f func()) stallTimer {
		fire = f
		return r.clockAfter(time.Hour, func() {})
	}
	r.notes(3)
	r.want(t, 1, "first")

	r.l.stop()
	fire()
	r.want(t, 0, "first")
}

// Every stall is counted once, by a line of its own or by one of a count,
// whatever goroutine notes it and whenever the window ends: eight
// goroutines note while another moves the clock over the windows, and what
// the lines say adds up to the stalls, with no line that counts none.
func TestReadStallLogCountsEveryStall(t *testing.T) {
	t.Parallel()
	r := newStallRig(t)
	const workers, each = 8, 300
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() { r.notes(each) })
	}
	stop, moved := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(moved)
		for {
			select {
			case <-stop:
				return
			default:
				r.clock.Add(stallLogWindow)
			}
		}
	}()
	wg.Wait()
	close(stop)
	<-moved

	// What is left counted comes with the next window's end, and then the
	// log's window is over.
	r.clock.Add(stallLogWindow)
	r.clock.Add(stallLogWindow)
	total := 0
	for _, line := range r.lines() {
		switch n, more := strings.CutPrefix(line, "more "); {
		case line == "first":
			total++
		case more:
			c, err := strconv.Atoi(n)
			if err != nil || c <= 0 {
				t.Fatalf("a line that counts %q", n)
			}
			total += c
		default:
			t.Fatalf("a line that is not the log's: %s", line)
		}
	}
	if total != workers*each {
		t.Fatalf("the lines account for %d stalls, want %d", total, workers*each)
	}
	if n := r.clock.Pending(); n != 0 {
		t.Fatalf("%d timers pending once the stalls are logged", n)
	}
}

// The real timer ends a window: a burst of three stalls is one line at once
// and one with the count of the two others when the window is over, with no
// stall after it.
func TestReadStallLogRealTimerEndsTheWindow(t *testing.T) {
	t.Parallel()
	logger, rec := testkit.FailureLog(t, slog.LevelDebug)
	l := newReadStallLog(func() *slog.Logger { return logger })
	l.window = testkit.Scale(200 * time.Millisecond)
	t.Cleanup(l.stop)

	start := rec.Mark()
	for range 3 {
		l.note(stallWait)
	}
	if got := rec.Count(start, nil); got != 1 {
		t.Fatalf("%d lines at once, want the first", got)
	}
	rec.Await(t, start, "the line that counts the window's two", testkit.MsgAt(slog.LevelWarn, stallMoreMsg,
		"count", "2", "window", l.window.String(), "wait", stallWait.String()))
	if got := rec.Count(start, nil); got != 2 {
		t.Fatalf("%d lines, want the first and the count", got)
	}
}

// The whole path: a read that waits for the store's connection past its
// deadline is ErrBusy, as before, and one warning is logged, a flood of
// them counted and not logged, and nothing in it names the user, the
// password or the name's case: the deadline alone. The default window is
// the 30 seconds the documents say.
func TestCheckPasswordReadStallIsLogged(t *testing.T) {
	t.Parallel()
	s, rig := readRig(t)
	logger, rec := testkit.FailureLog(t, slog.LevelDebug)
	s.log = logger
	s.readWait = 30 * time.Millisecond
	if s.stall.window != stallLogWindow || stallLogWindow != 30*time.Second {
		t.Fatalf("a new store's window is %v, stallLogWindow %v, want 30 s", s.stall.window, stallLogWindow)
	}
	ctx := t.Context()
	release := holdConn(t, s)
	start := rec.Mark()

	for i := range 3 {
		if err := s.CheckPassword(ctx, "Anna", "correct horse"); !errors.Is(err, ErrBusy) {
			t.Fatalf("stalled check %d: %v, want ErrBusy", i+1, err)
		}
		if got := rec.Count(start, nil); got != 1 {
			t.Fatalf("%d lines after stalled check %d, want the first only", got, i+1)
		}
	}
	got := rec.Since(start, nil)[0]
	if got.Level != slog.LevelWarn || got.Msg != stallFirstMsg || !maps.Equal(got.Attrs, map[string]string{"wait": "30ms"}) {
		t.Fatalf("the line: %s, want the warning %q with the wait alone", got, stallFirstMsg)
	}
	for _, r := range rec.Since(0, nil) {
		line := strings.ToLower(r.Line)
		if strings.Contains(line, "anna") || strings.Contains(line, "horse") || strings.Contains(line, "correct") {
			t.Fatalf("a record names the user or the password: %s", r.Line)
		}
	}
	release()
	rig.idle(t, 3)

	// A check that does not stall logs nothing, a wrong password included.
	s.readWait = time.Minute
	if err := s.CheckPassword(ctx, "anna", "correct horse"); err != nil {
		t.Fatalf("the check after the stalls: %v", err)
	}
	if err := s.CheckPassword(ctx, "anna", "wrong"); !errors.Is(err, ErrBadPassword) {
		t.Fatalf("a wrong password: %v", err)
	}
	if got := rec.Count(start, nil); got != 1 {
		t.Fatalf("%d lines after the checks that did not stall, want the first only", got)
	}
}

// Close stops the log of a store whose window runs: no timer is pending
// after it, the count that was not logged is dropped, and neither the
// window's end nor a stall after the close writes a line.
func TestCloseStopsTheStallLog(t *testing.T) {
	t.Parallel()
	s, rig := readRig(t)
	logger, rec := testkit.FailureLog(t, slog.LevelDebug)
	s.log = logger
	clock := testkit.NewClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC))
	s.stall.after = func(d time.Duration, f func()) stallTimer { return clock.AfterFunc(d, f) }
	s.readWait = 30 * time.Millisecond
	ctx := t.Context()
	release := holdConn(t, s)
	start := rec.Mark()

	for range 2 {
		if err := s.CheckPassword(ctx, "anna", "correct horse"); !errors.Is(err, ErrBusy) {
			t.Fatalf("a stalled check: %v, want ErrBusy", err)
		}
	}
	if n := clock.Pending(); n != 1 {
		t.Fatalf("%d timers pending while the window runs, want 1", n)
	}
	release()
	rig.idle(t, 2)

	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if n := clock.Pending(); n != 0 {
		t.Fatalf("%d timers pending after the close", n)
	}
	clock.Add(10 * stallLogWindow)
	s.stall.note(s.readWait)
	if got := rec.Count(start, nil); got != 1 {
		t.Fatalf("%d lines at the end, want the first only: %v", got, rec.Since(start, nil))
	}
}
