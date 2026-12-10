// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// Moments are the times a test's steps came, one line each in the order
// marked: the clock's time of day, as serve's own log writes its times
// (UTC), and how long after the first moment. A test whose steps wait for
// one another keeps them, so that a failure says where the time went:
// which step the runner held up, and which wait it ran out in.
//
// The zero value is not ready: NewMoments makes one. Mark may be called
// from any goroutine.
type Moments struct {
	mu   sync.Mutex
	list []moment
}

// A moment is a step's name and the time it came.
type moment struct {
	what string
	at   time.Time
}

// NewMoments returns the moments of the test t, marked "start", and has
// the test log them as it ends: go test shows a test's log where it
// failed, and for every test with -v.
func NewMoments(t testing.TB) *Moments {
	m := &Moments{}
	m.Mark("start")
	t.Cleanup(func() { t.Logf("moments:\n%s", m) })
	return m
}

// Mark records that the step what came now.
func (m *Moments) Mark(what string) {
	m.MarkAt(what, time.Now())
}

// MarkAt records that the step what came at the time at, for a step
// whose time the test did not take itself, such as a log record's. The
// moments are kept to the millisecond, the precision of serve's log, so
// that a record's time and the test's meet in the order they were marked.
func (m *Moments) MarkAt(what string, at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.list = append(m.list, moment{what, at.Truncate(time.Millisecond)})
}

// String is the moments as a failure shows them, a line each, by their
// times, those of one millisecond in the order marked: the time of day
// in UTC to the millisecond, the time since the first moment, and the
// step's name.
func (m *Moments) String() string {
	m.mu.Lock()
	list := slices.Clone(m.list)
	m.mu.Unlock()
	slices.SortStableFunc(list, func(a, b moment) int { return a.at.Compare(b.at) })
	var b strings.Builder
	for i, mo := range list {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "  %s  %9s  %s", mo.at.UTC().Format("15:04:05.000"),
			"+"+mo.at.Sub(list[0].at).Round(time.Millisecond).String(), mo.what)
	}
	return b.String()
}
