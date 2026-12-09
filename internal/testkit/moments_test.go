// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Moments show by their times, to the millisecond, those of one
// millisecond in the order marked, each with its time since the first;
// a time marked later that lies earlier takes its place.
func TestMomentsString(t *testing.T) {
	m := &Moments{}
	at := time.Date(2026, 12, 9, 1, 0, 47, 324_000_000, time.UTC)
	m.MarkAt("start", at)
	m.MarkAt("rest sent", at.Add(1500*time.Millisecond))
	m.MarkAt("signal sent", at.Add(300*time.Millisecond+700*time.Microsecond))
	// A log record's time has the millisecond only.
	m.MarkAt("serve logged: server stopping", at.Add(300*time.Millisecond))
	want := strings.Join([]string{
		"  01:00:47.324        +0s  start",
		"  01:00:47.624     +300ms  signal sent",
		"  01:00:47.624     +300ms  serve logged: server stopping",
		"  01:00:48.824      +1.5s  rest sent",
	}, "\n")
	if got := m.String(); got != want {
		t.Fatalf("moments\n%s\nwant\n%s", got, want)
	}
}

// logged is a test whose cleanups and log the test of the kit reads,
// where a real test's are run and shown at its end.
type logged struct {
	testing.TB
	cleanups []func()
	logs     []string
}

func (l *logged) Helper()                    {}
func (l *logged) Cleanup(f func())           { l.cleanups = append(l.cleanups, f) }
func (l *logged) Logf(f string, args ...any) { l.logs = append(l.logs, fmt.Sprintf(f, args...)) }

// NewMoments starts with "start" and has the test log the moments at its
// end, not before.
func TestNewMomentsLogsAtTheEnd(t *testing.T) {
	l := &logged{TB: t}
	m := NewMoments(l)
	m.Mark("a step")
	if len(l.logs) != 0 {
		t.Fatalf("logged before the test's end: %q", l.logs)
	}
	for _, f := range l.cleanups {
		f()
	}
	if len(l.logs) != 1 || !strings.HasPrefix(l.logs[0], "moments:\n") ||
		!strings.Contains(l.logs[0], "  start\n") || !strings.HasSuffix(l.logs[0], "  a step") {
		t.Fatalf("logged %q, want the moments, start and a step", l.logs)
	}
}
