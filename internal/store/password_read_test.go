// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// CheckPassword reads the user inside its hold of the gate, and the read has
// a deadline of its own (users.go, userReadWait, the store's readWait): a
// read that waits for the store's one connection longer than that ends, the
// hold is given back and the caller has ErrBusy. These tests give their
// store a readWait of their own, hold its connection themselves and read the
// gate's counters through the rig of password_gate_test.go, a gate of one
// slot and no queue, which a hold not given back would keep full: the next
// check would be refused. Nothing but the deadline itself waits for a time.

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// readRig is a store with a user, anna, whose password is "correct horse",
// and a gate of one slot and no queue.
func readRig(t *testing.T) (*Store, *gateRig) {
	t.Helper()
	s := open(t, t.TempDir())
	if _, err := s.AddUser(t.Context(), User{Name: "anna", Role: RoleViewer}, "correct horse", 0); err != nil {
		t.Fatal(err)
	}
	rig := newGateRig(t, 1, 0)
	s.hashes = rig.hashGate
	return s, rig
}

// holdConn takes the store's one connection, so that every query of the
// store waits for it, until release is called, which the test's end calls
// too, before the store closes.
func holdConn(t *testing.T, s *Store) (release func()) {
	t.Helper()
	conn, err := s.db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var once sync.Once
	release = func() { once.Do(func() { conn.Close() }) }
	t.Cleanup(release)
	return release
}

// A read that waits for the store's connection longer than its deadline is
// ErrBusy, and its hold is back with the gate: the one slot is free for the
// next check, which is not refused, and the gate has collected twice, once
// for each hold.
func TestCheckPasswordReadWaitsTooLong(t *testing.T) {
	t.Parallel()
	s, rig := readRig(t)
	ctx := t.Context()
	s.readWait = 30 * time.Millisecond
	release := holdConn(t, s)

	err := s.CheckPassword(ctx, "anna", "correct horse")
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("a read that waited past its deadline: %v, want ErrBusy", err)
	}
	if ctx.Err() != nil {
		t.Fatalf("the caller's context ended: %v", ctx.Err())
	}
	release()
	rig.idle(t, 1)

	// The deadline of this store is not what the second check tests.
	s.readWait = time.Minute
	if err := s.CheckPassword(ctx, "anna", "correct horse"); err != nil {
		t.Fatalf("the check after the busy one: %v", err)
	}
	rig.idle(t, 2)
}

// A caller whose own context ends before the read's deadline keeps the
// error of that context, as it did before the read had a deadline: not
// ErrBusy, whether the context's deadline passes while the read waits or
// the context was canceled before the check began. The hold is given back
// in both.
func TestCheckPasswordCallerContextEndsFirst(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		ctx  func(t *testing.T) context.Context
		want error
	}{
		{"deadline", func(t *testing.T) context.Context {
			// Built by hand, not through Scale: the caller's own deadline is
			// all that can end the check on a held connection; a slow runner
			// only tests the wait less.
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
			t.Cleanup(cancel)
			return ctx
		}, context.DeadlineExceeded},
		{"canceled", func(t *testing.T) context.Context {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			return ctx
		}, context.Canceled},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s, rig := readRig(t)
			// A read deadline that no caller's can pass in a test: the
			// caller's own context is what ends the read.
			s.readWait = time.Hour
			release := holdConn(t, s)
			ctx := c.ctx(t)

			err := s.CheckPassword(ctx, "anna", "correct horse")
			if !errors.Is(err, c.want) || errors.Is(err, ErrBusy) {
				t.Fatalf("a caller whose context ended: %v, want %v and not ErrBusy", err, c.want)
			}
			if ctx.Err() == nil {
				t.Fatal("the caller's context had not ended")
			}
			release()
			rig.idle(t, 1)
		})
	}
}

// A deadline that is not reached changes no answer: with the store's own,
// userReadWait, the right password, a wrong one and a name that is not there
// are answered as before; and a read that waits for the connection, inside
// its hold, and gets it before its deadline is read after the wait and
// answers as one that never waited.
func TestCheckPasswordReadWithinItsDeadline(t *testing.T) {
	t.Parallel()
	s, rig := readRig(t)
	ctx := t.Context()
	if s.readWait != userReadWait {
		t.Fatalf("a new store's read wait is %v, want userReadWait %v", s.readWait, userReadWait)
	}
	for _, c := range []struct {
		name, password string
		want           error
	}{
		{"anna", "correct horse", nil},
		{"anna", "wrong", ErrBadPassword},
		{"nobody", "correct horse", ErrBadPassword},
	} {
		if err := s.CheckPassword(ctx, c.name, c.password); !errors.Is(err, c.want) {
			t.Fatalf("%s with %q: %v, want %v", c.name, c.password, err, c.want)
		}
	}
	rig.idle(t, 3)

	s.readWait = time.Hour
	release := holdConn(t, s)
	waits := s.db.Stats().WaitCount
	done := make(chan error, 1)
	go func() { done <- s.CheckPassword(ctx, "anna", "correct horse") }()
	testkit.Eventually(t, "the read to wait for the store's connection", func() bool {
		return s.db.Stats().WaitCount > waits
	})
	if running, _, _, _ := rig.state(); running != 1 {
		t.Fatalf("%d holds while the read waits, want its own", running)
	}
	if len(done) != 0 {
		t.Fatalf("the check answered while the connection was held: %v", <-done)
	}
	release()
	// The answer comes after a hash, which a loaded 32-bit ARM runner can
	// draw out past testkit.Wait: the bound here is for a hang, and the
	// failure says where the check stood: with a hold of the gate and the
	// connection free it was hashing, with the connection in use it waited
	// for it.
	const hang = time.Minute
	if !testkit.Within(hang, func() bool { return len(done) == 1 }) {
		running, _, phase, queued := rig.state()
		db := s.db.Stats()
		t.Fatalf("%s waiting for the check to answer: the gate has %d holds in phase %d and %d queued; the store's connection has %d in use and %d waits",
			testkit.TimedOut(testkit.Scale(hang)), running, phase, queued, db.InUse, db.WaitCount)
	}
	if err := <-done; err != nil {
		t.Fatalf("a read that waited within its deadline: %v", err)
	}
	rig.idle(t, 4)
}

// The hold comes before the read: a check the gate refuses costs no SQL, so
// it is ErrBusy at once, though the store's connection is held and its
// read could only have waited, and it never queued for the connection.
func TestCheckPasswordRefusedBeforeItsRead(t *testing.T) {
	t.Parallel()
	s, rig := readRig(t)
	s.readWait = time.Hour
	holdConn(t, s)
	leave := rig.mustTake(t)
	// A check that read first would wait here until the context ends.
	ctx, cancel := context.WithTimeout(t.Context(), testkit.Scale(testkit.Wait))
	defer cancel()

	if err := s.CheckPassword(ctx, "anna", "correct horse"); !errors.Is(err, ErrBusy) {
		t.Fatalf("a check at a full gate: %v, want ErrBusy", err)
	}
	if n := s.db.Stats().WaitCount; n != 0 {
		t.Fatalf("a refused check waited %d times for the connection", n)
	}
	leave()
	rig.idle(t, 1)
}
