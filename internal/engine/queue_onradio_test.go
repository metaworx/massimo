// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package engine

import (
	"context"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
)

// radioRecorder keeps what OnRadio is told, in order.
type radioRecorder struct {
	mu  sync.Mutex
	got []string
}

func (r *radioRecorder) note(s string) { r.mu.Lock(); r.got = append(r.got, s); r.mu.Unlock() }

func (r *radioRecorder) list() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.got...)
}

func (r *radioRecorder) hook(cmd Command, l cube.Message) func(*cube.SendResult, error) {
	asked, _ := cmd.Asked.(string)
	r.note("send " + asked + " " + l.String())
	return func(res *cube.SendResult, err error) {
		switch {
		case err != nil:
			r.note("error")
		case res.Discarded:
			r.note("discarded")
		default:
			r.note("accepted")
		}
	}
}

// OnRadio is told of a radio line when it is sent, past the holds, and
// of its result; of a line sent again after a reset too, not of the reset.
func TestQueueTellsOnRadioAtTheSend(t *testing.T) {
	var rec radioRecorder
	held := make(chan struct{})
	release := make(chan struct{})
	srv, q, _ := setup(t, Options{SlotWait: time.Millisecond, OnRadio: rec.hook, OnHold: func(Hold) {
		close(held)
		<-release
	}})
	m := roomSetpoint(t)
	// The first radio command learns the budget: 2 slots free.
	srv.SetFreeSlots(2)
	q.Enqueue(Command{Asked: "first", Lines: []cube.Message{m}}).Wait(context.Background())
	ticket := q.Enqueue(Command{Asked: "held", Target: 0x0a010d, Lines: []cube.Message{m}})
	select {
	case <-held:
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("not held")
	}
	before := []string{"send first " + m.String(), "accepted"}
	if got := rec.list(); len(got) != len(before) {
		t.Fatalf("told before the hold ended: %v", got)
	}
	srv.DiscardIf = func(l cube.Message) bool { return l.Type == 's' }
	close(release)
	ticket.Wait(context.Background())
	want := append(before, "send held "+m.String(), "discarded", "send held "+m.String(), "discarded")
	got := rec.list()
	if len(got) != len(want) {
		t.Fatalf("told %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("told %v, want %v", got, want)
		}
	}
}
