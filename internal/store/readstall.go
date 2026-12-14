// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The log of a stalled database. A password check whose read of the user
// ended at its deadline (users.go, userReadWait) is answered 503, and that
// answer alone leaves no trace; the trace cannot be a row of the store, as
// the store is what stalled. It is a line of the store's own logger, which
// the server points at its log file and stderr, never at SQL. A stall
// comes in floods, each sign-in that waits for the database ends the same
// way, so the lines are rate-limited: the first of a window at once, the
// rest counted, and the count in one line when the window ends.

import (
	"log/slog"
	"sync"
	"time"
)

// stallLogWindow is how long the log of stalled reads counts without a
// line: the first stall of a window is logged at once, and a stall that
// follows within the window only adds to the count that the window's end
// logs, so that a flood is one line in each window.
const stallLogWindow = 30 * time.Second

// The messages of the two lines. Neither names a user, an address or a
// password: the attributes are the deadline, and for the count its size and
// the window.
const (
	stallFirstMsg = "password check: the database did not answer within the read deadline, the sign-in was told to try again"
	stallMoreMsg  = "password check: the database did not answer within the read deadline, more sign-ins were told to try again"
)

// stallTimer is what the log needs of a timer: to stop it. A *time.Timer
// is one, and so is the timer of testkit.Clock.
type stallTimer interface{ Stop() bool }

// A readStallLog writes the log lines of reads that ended at their
// deadline, as stallLogWindow says. Its timer ends each window, so that
// the count of a flood that has stopped is logged all the same, and not at
// the next stall, which may never come; stop ends it for good.
//
// Everything is done under mu, a line's write included: a line is then
// never written after stop returned, and the first line of a window comes
// before the line that ends it. A write holds back another caller of note,
// and the timer's function, no longer than it holds back another logger of
// the same handler. Under mu only that write and the starting and stopping
// of a timer are called, and none of them calls back into the store, so
// that the timer's function waits for nothing that a caller of note holds.
type readStallLog struct {
	// log is the logger of the store, read at each line, so that a store
	// whose logger is replaced logs to the new one.
	log func() *slog.Logger
	// window is how long the log counts, stallLogWindow where the store is
	// made, which a test may shorten on its own store.
	window time.Duration
	// after starts a timer that calls f once d has passed: time.AfterFunc
	// where the store is made, which a test replaces on its own store by
	// the timer of a clock it moves.
	after func(d time.Duration, f func()) stallTimer

	mu     sync.Mutex
	open   bool          // a window runs, and timer ends it
	count  int           // the stalls of the window that no line has counted
	wait   time.Duration // the deadline of the last stall
	timer  stallTimer    // the window's end; nil while none runs
	closed bool          // stop was called: no line, no timer
}

// newReadStallLog returns a log that writes to the logger log returns, in
// windows of stallLogWindow by the real time.
func newReadStallLog(log func() *slog.Logger) *readStallLog {
	return &readStallLog{
		log:    log,
		window: stallLogWindow,
		after:  func(d time.Duration, f func()) stallTimer { return time.AfterFunc(d, f) },
	}
}

// note records a read that ended at its deadline, wait. The first of a
// window is logged at once and starts the window; one within a window is
// only counted.
func (l *readStallLog) note(wait time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	l.wait = wait
	if l.open {
		l.count++
		return
	}
	l.open = true
	l.timer = l.after(l.window, l.end)
	l.log().Warn(stallFirstMsg, "wait", wait)
}

// end is the timer's function, at the end of a window. Where stalls were
// counted it logs their number, and a new window begins after the line, so
// that a flood that goes on is one line in each window; where none were,
// the window is over and the next stall is logged at once.
func (l *readStallLog) end() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	n := l.count
	l.count = 0
	if n == 0 {
		l.open, l.timer = false, nil
		return
	}
	l.timer = l.after(l.window, l.end)
	l.log().Warn(stallMoreMsg, "count", n, "window", l.window, "wait", l.wait)
}

// stop ends the log, at the store's close: the timer is stopped, a call of
// its function that was on its way does nothing, no line is written after
// stop returns, and what was counted but not logged is dropped. It may be
// called again.
func (l *readStallLog) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	if l.timer != nil {
		l.timer.Stop()
		l.timer = nil
	}
}
