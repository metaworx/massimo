// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The hash gate (password.go, hashGate): its slots and its queue, served in
// the order the callers came, and the freeze that has the memory of the
// finished hashes collected with none running. The collection is the
// gate's own field, which the tests replace by a recording one and hold
// back with a testkit.Gate; nothing waits for a time.

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// gateRig is a gate whose collections are recorded and checked: each runs
// with the gate shut and none running, and no hash begins while one runs.
// A test holds a collection back with hold.
type gateRig struct {
	*hashGate
	t           *testing.T
	hold        testkit.Gate // a collection waits here while the test holds it
	collections atomic.Int32 // the collections begun
	begun       atomic.Int32 // the holds begun, as their callers saw
	collecting  atomic.Bool  // a collection is running
}

func newGateRig(t *testing.T, slots, queue int) *gateRig {
	r := &gateRig{hashGate: newHashGate(slots, queue), t: t}
	r.collect = r.collection
	return r
}

func (r *gateRig) collection() {
	r.collecting.Store(true)
	if running, _, phase, _ := r.state(); running != 0 || phase != gateCollecting {
		r.t.Errorf("a collection with %d running in phase %d, want none running and the gate shut", running, phase)
	}
	r.collections.Add(1)
	r.hold.Pass()
	r.collecting.Store(false)
}

// state is the gate's counters and the length of its queue, read under its
// lock, where the count of those waiting (read without it by the tests of
// the gate) must be the queue's length.
func (r *gateRig) state() (running, started int, phase gatePhase, waiting int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n := int(r.hashGate.waiting.Load()); n != r.waiters.Len() {
		r.t.Errorf("%d counted as waiting, %d in the queue", n, r.waiters.Len())
	}
	return r.running, r.started, r.phase, r.waiters.Len()
}

// take enters the gate and checks that no collection runs while a hold
// begins.
func (r *gateRig) take(ctx context.Context) (func(), error) {
	leave, err := r.enter(ctx)
	if err == nil {
		r.begun.Add(1)
		if r.collecting.Load() {
			r.t.Errorf("a hash began while a collection ran")
		}
	}
	return leave, err
}

func (r *gateRig) mustTake(t *testing.T) func() {
	t.Helper()
	leave, err := r.take(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return leave
}

// holdBack makes the collections wait until the returned function is
// called, which the test's end calls too.
func (r *gateRig) holdBack(t *testing.T) (release func()) {
	release = r.hold.Hold()
	t.Cleanup(release)
	return release
}

// wantState fails the test unless the gate is as asked.
func (r *gateRig) wantState(t *testing.T, running, started int, phase gatePhase, waiting int) {
	t.Helper()
	if ru, st, ph, wa := r.state(); ru != running || st != started || ph != phase || wa != waiting {
		t.Fatalf("running %d, started %d, phase %d, waiting %d; want %d, %d, %d, %d", ru, st, ph, wa, running, started, phase, waiting)
	}
}

// settle waits until the gate has nothing running, counted or waiting and
// is open, which is where its last collection has ended.
func (r *gateRig) settle(t *testing.T, opts ...testkit.Option) {
	t.Helper()
	testkit.Eventually(t, "the gate to be idle and open", func() bool {
		running, started, phase, waiting := r.state()
		return running == 0 && started == 0 && phase == gateOpen && waiting == 0
	}, opts...)
}

// idle settles the gate and checks that the collections that began are the
// ones asked.
func (r *gateRig) idle(t *testing.T, collections int32, opts ...testkit.Option) {
	t.Helper()
	r.settle(t, opts...)
	if n := r.collections.Load(); n != collections {
		t.Fatalf("%d collections, want %d", n, collections)
	}
}

// queued waits until n callers wait in the queue.
func (r *gateRig) queued(t *testing.T, n int, opts ...testkit.Option) {
	t.Helper()
	testkit.Eventually(t, "the callers to wait", func() bool { _, _, _, w := r.state(); return w == n }, opts...)
}

// gateCaller is a goroutine in the gate's enter.
type gateCaller struct {
	done  chan struct{}
	leave func()
	err   error
}

// arrive has a goroutine enter the gate.
func (r *gateRig) arrive(ctx context.Context) *gateCaller {
	c := &gateCaller{done: make(chan struct{})}
	go func() {
		defer close(c.done)
		c.leave, c.err = r.take(ctx)
	}()
	return c
}

func (c *gateCaller) returned() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

// began waits until c has its hold and returns the function that ends it.
func (c *gateCaller) began(t *testing.T, what string, opts ...testkit.Option) func() {
	t.Helper()
	testkit.Eventually(t, what, c.returned, opts...)
	if c.err != nil {
		t.Fatalf("%s: %v", what, c.err)
	}
	return c.leave
}

// finishGateCallers lets the callers begin and end their holds, in
// whatever order they come to it.
func finishGateCallers(t *testing.T, cs ...*gateCaller) {
	t.Helper()
	ended := make([]bool, len(cs))
	testkit.Eventually(t, "the callers to have been and gone", func() bool {
		all := true
		for i, c := range cs {
			switch {
			case ended[i]:
			case !c.returned():
				all = false
			case c.err != nil:
				t.Errorf("a caller: %v", c.err)
				ended[i] = true
			default:
				c.leave()
				ended[i] = true
			}
		}
		return all
	})
}

// A gate freezes when its slots have all begun a hold since its last
// collection, and not before: a slot that is free then is not given, the
// last running hold's end has the collection run with none running and the
// caller that waited outside it, and the caller begins after it.
func TestHashGateFreezesAfterItsSlots(t *testing.T) {
	t.Parallel()
	for _, slots := range []int{1, 2, 4} {
		t.Run(fmt.Sprintf("slots=%d", slots), func(t *testing.T) {
			t.Parallel()
			r := newGateRig(t, slots, 8)
			release := r.holdBack(t)

			holds := make([]func(), slots)
			for i := range holds {
				holds[i] = r.mustTake(t)
				if i < slots-1 {
					r.wantState(t, i+1, i+1, gateOpen, 0)
				}
			}
			r.wantState(t, slots, slots, gateFrozen, 0)
			late := r.arrive(t.Context())
			r.queued(t, 1)

			// A slot is free and nothing begins, nor is anything collected,
			// while a hold still runs.
			for _, leave := range holds[:slots-1] {
				leave()
			}
			r.wantState(t, 1, slots, gateFrozen, 1)
			if late.returned() || r.collections.Load() != 0 {
				t.Fatalf("a caller began or a collection ran while a hold still ran (%d collections)", r.collections.Load())
			}

			holds[slots-1]()
			r.hold.Held(t, "the collection")
			r.wantState(t, 0, slots, gateCollecting, 1)
			if late.returned() || r.begun.Load() != int32(slots) {
				t.Fatalf("a hash began while the collection ran (%d begun)", r.begun.Load())
			}

			release()
			leave := late.began(t, "the caller that waited, after the collection")
			if slots == 1 {
				r.wantState(t, 1, 1, gateFrozen, 0) // one slot freezes at once
			} else {
				r.wantState(t, 1, 1, gateOpen, 0) // the count began again
			}
			leave()
			r.idle(t, 2) // the second a drain, not a freeze
		})
	}
}

// A gate that drains without a freeze collects too, as often as that is,
// and its count begins again after each collection.
func TestHashGateCollectsWhenItDrains(t *testing.T) {
	t.Parallel()
	r := newGateRig(t, 4, 8)
	r.mustTake(t)()
	r.idle(t, 1)

	a, b, c := r.mustTake(t), r.mustTake(t), r.mustTake(t)
	r.wantState(t, 3, 3, gateOpen, 0)
	a()
	b()
	if n := r.collections.Load(); n != 1 {
		t.Fatalf("%d collections while a hold still ran, want the 1 of before", n)
	}
	r.wantState(t, 1, 3, gateOpen, 0)
	d := r.mustTake(t) // the count goes on while a hold runs
	r.wantState(t, 2, 4, gateFrozen, 0)
	c()
	d()
	r.idle(t, 2)
	r.mustTake(t)()
	r.idle(t, 3)
}

// The queue serves its callers in the order they came: across a freeze,
// where every hold of a batch ends before the collection, and the next
// batch is the first callers of the line.
func TestHashGateQueueOrderAcrossAFreeze(t *testing.T) {
	t.Parallel()
	t.Run("one slot", func(t *testing.T) {
		t.Parallel()
		r := newGateRig(t, 1, 8)
		release := r.holdBack(t)
		first := r.mustTake(t)
		var line []*gateCaller
		for i := range 3 {
			line = append(line, r.arrive(t.Context()))
			r.queued(t, i+1)
		}
		first()
		r.hold.Held(t, "the collection")
		release()
		for i, c := range line {
			leave := c.began(t, fmt.Sprintf("caller %d of the line", i+1))
			for _, behind := range line[i+1:] {
				if behind.returned() {
					t.Fatalf("a caller began before caller %d of the line, which came first", i+1)
				}
			}
			r.wantState(t, 1, 1, gateFrozen, len(line)-i-1)
			leave()
		}
		r.idle(t, 4) // after each of the four holds
	})
	t.Run("two slots", func(t *testing.T) {
		t.Parallel()
		r := newGateRig(t, 2, 8)
		release := r.holdBack(t)
		a, b := r.mustTake(t), r.mustTake(t)
		var line []*gateCaller
		for i := range 3 {
			line = append(line, r.arrive(t.Context()))
			r.queued(t, i+1)
		}
		a()
		b()
		r.hold.Held(t, "the collection")
		release()
		one := line[0].began(t, "the first caller of the line")
		two := line[1].began(t, "the second caller of the line")
		if line[2].returned() {
			t.Fatal("the third caller began with the gate frozen again")
		}
		r.wantState(t, 2, 2, gateFrozen, 1)
		one()
		two()
		line[2].began(t, "the third caller of the line")()
		r.idle(t, 3)
	})
}

// Without a freeze the queue's head has a slot the moment one ends, and the
// others stay behind it, in order.
func TestHashGateQueueOrderWithoutAFreeze(t *testing.T) {
	t.Parallel()
	r := newGateRig(t, 2, 8)
	r.freezeAt = 1 << 30
	a, b := r.mustTake(t), r.mustTake(t)
	var line []*gateCaller
	for i := range 3 {
		line = append(line, r.arrive(t.Context()))
		r.queued(t, i+1)
	}
	r.wantState(t, 2, 2, gateOpen, 3)
	a()
	one := line[0].began(t, "the first caller of the line")
	if line[1].returned() || line[2].returned() {
		t.Fatal("a caller began behind the first of the line")
	}
	b()
	two := line[1].began(t, "the second caller of the line")
	if line[2].returned() {
		t.Fatal("the third caller began before a slot was free")
	}
	one()
	line[2].began(t, "the third caller of the line")()
	two()
	r.idle(t, 1)
}

// A caller that comes while the gate is shut waits behind those who came
// before it, also when the gate opens: the one it opens for is not the
// newcomer.
func TestHashGateNewcomerWaitsBehindTheQueue(t *testing.T) {
	t.Parallel()
	r := newGateRig(t, 1, 8)
	release := r.holdBack(t)
	first := r.mustTake(t)
	old := r.arrive(t.Context())
	r.queued(t, 1)
	first()
	r.hold.Held(t, "the collection")
	newcomer := r.arrive(t.Context())
	r.queued(t, 2)
	release()
	leave := old.began(t, "the caller that waited first")
	if newcomer.returned() {
		t.Fatal("the newcomer began beside the caller that waited before it")
	}
	r.wantState(t, 1, 1, gateFrozen, 1)
	leave()
	newcomer.began(t, "the newcomer")()
	r.idle(t, 3)
}

// The rule that a caller begins at once only where no one waits is its
// own, besides the gate's care that no slot stays free where one does: in
// a state no call of the gate leaves behind, a caller waits at an open gate
// with a free slot, a newcomer waits behind it.
func TestHashGateNewcomerDoesNotPassAWaiter(t *testing.T) {
	t.Parallel()
	r := newGateRig(t, 2, 8)
	planted := &hashWaiter{ready: make(chan struct{})}
	r.mu.Lock()
	planted.elem = r.waiters.PushBack(planted)
	r.hashGate.waiting.Add(1)
	r.mu.Unlock()

	ended, end := context.WithCancel(t.Context())
	end()
	leave, err := r.take(ended)
	if err == nil {
		leave()
		t.Fatal("a newcomer began past a waiter")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("a newcomer with an ended context behind a waiter: %v, want its context's error", err)
	}
	r.wantState(t, 0, 0, gateOpen, 1)
	r.mu.Lock()
	r.waiters.Remove(planted.elem)
	r.hashGate.waiting.Add(-1)
	r.mu.Unlock()
	r.idle(t, 0)
}

// A caller whose context ends while it waits leaves the queue, which has
// room for another, and the callers behind it keep their places.
func TestHashGateContextEndsWhileQueued(t *testing.T) {
	t.Parallel()
	r := newGateRig(t, 1, 2)
	first := r.mustTake(t)
	ctx, end := context.WithCancel(t.Context())
	gone := r.arrive(ctx)
	r.queued(t, 1)
	stays := r.arrive(t.Context())
	r.queued(t, 2)
	if err := r.probe(); !errors.Is(err, ErrBusy) {
		t.Fatalf("a caller of a gate of one slot and two places, one running and two waiting: %v, want ErrBusy", err)
	}

	end()
	testkit.Eventually(t, "the caller whose context ended", gone.returned)
	if !errors.Is(gone.err, context.Canceled) {
		t.Fatalf("a waiter whose context ended: %v, want its context's error", gone.err)
	}
	r.wantState(t, 1, 1, gateFrozen, 1)
	if stays.returned() {
		t.Fatal("the caller behind it began with the slot taken")
	}
	room := r.arrive(t.Context())
	r.queued(t, 2)

	first()
	stays.began(t, "the caller that stayed")()
	room.began(t, "the caller that came after it")()
	r.idle(t, 3)
}

// probe is an arrival whose context has ended: ErrBusy where the gate is
// full, the context's error where it has room to wait, and, which is a
// failure at a gate that cannot begin a hold now, nil.
func (r *gateRig) probe() error {
	ended, end := context.WithCancel(r.t.Context())
	end()
	leave, err := r.take(ended)
	if err == nil {
		leave()
	}
	return err
}

// A caller whose context ends while a hold is given to it, in each order
// of the two, leaves nothing behind: no hold running, no one in the queue,
// no collection missed. The race runs a thousand times for each order, and
// each time the caller ends with its hold, which a caller whose context has
// not ended by then keeps, or with its context's error. The last order ends
// the context in the collection, just before the gate opens and gives the
// hold to the caller that waits. Which of the two comes first is the
// scheduler's here; TestHashGateGivesBackAHoldToACallerWhoseContextEnded
// makes the order certain in which the hold is given back.
func TestHashGateContextEndsAsAHoldIsGiven(t *testing.T) {
	t.Parallel()
	for _, order := range []struct {
		name string
		run  func(r *gateRig, end context.CancelFunc, leave func())
	}{
		{"the context ends, then the hold ends", func(r *gateRig, end context.CancelFunc, leave func()) { end(); leave() }},
		{"the hold ends, then the context", func(r *gateRig, end context.CancelFunc, leave func()) { leave(); end() }},
		{"both at once", func(r *gateRig, end context.CancelFunc, leave func()) {
			var wg sync.WaitGroup
			wg.Go(end)
			wg.Go(leave)
			wg.Wait()
		}},
		{"the context ends in the collection", func(r *gateRig, end context.CancelFunc, leave func()) {
			r.collect = func() { r.collection(); end() }
			leave()
		}},
	} {
		t.Run(order.name, func(t *testing.T) {
			t.Parallel()
			r := newGateRig(t, 1, 1)
			fast := testkit.Every(20 * time.Microsecond)
			var given, refused int
			for range 1000 {
				first := r.mustTake(t)
				ctx, end := context.WithCancel(t.Context())
				c := r.arrive(ctx)
				r.queued(t, 1, fast)
				order.run(r, end, first)
				testkit.Eventually(t, "the caller to return", c.returned, fast)
				if c.err == nil {
					given++
					c.leave()
				} else if !errors.Is(c.err, context.Canceled) {
					t.Fatalf("a caller whose context ended: %v", c.err)
				} else {
					refused++
				}
				r.settle(t, fast)
				end()
			}
			t.Logf("%d callers given a hold, %d refused", given, refused)
		})
	}
}

// A caller whose context has ended when the gate gives it a hold does not
// hash: it gives the hold back and returns its context's error, whichever
// of the two, the hold or the end, its select sees first. The test makes
// the order certain: it holds the gate's lock, ends the context and gives
// the hold by hand, as the opening of the gate after a collection does, and
// only then lets the caller go on, so that the caller finds its hold given
// and its context ended at once. The caller must return the context's error
// and no hold (a hash for a caller that is gone is wasted work), and the
// hold it was given must end, which the collection of the gate's draining
// shows: one for each round.
func TestHashGateGivesBackAHoldToACallerWhoseContextEnded(t *testing.T) {
	t.Parallel()
	r := newGateRig(t, 1, 1)
	fast := testkit.Every(20 * time.Microsecond)
	for round := range int32(200) {
		r.mustTake(t) // the slot's hold, whose end and collection are done by hand below
		ctx, end := context.WithCancel(t.Context())
		c := r.arrive(ctx)
		r.queued(t, 1, fast)

		r.mu.Lock()
		end()
		r.running, r.started, r.phase = 0, 0, gateOpen
		r.give()
		granted := r.running == 1 && r.waiters.Len() == 0
		r.mu.Unlock()
		if !granted {
			t.Fatalf("round %d: the hold was not given to the caller that waited", round)
		}

		testkit.Eventually(t, "the caller to return", c.returned, fast)
		if !errors.Is(c.err, context.Canceled) || c.leave != nil {
			t.Fatalf("round %d: a caller given a hold with its context ended: leave %v, error %v, want no hold and context.Canceled", round, c.leave != nil, c.err)
		}
		r.idle(t, round+1, fast)
		end()
	}
}

// A caller is ErrBusy exactly where the callers running and waiting are as
// many as the slots and the queue's places, whether the gate is open,
// frozen or collecting: the callers that wait for a freeze are among them,
// and a caller may be refused with a slot free.
func TestHashGateBusyWhenRunningAndWaitingFillIt(t *testing.T) {
	t.Parallel()
	for _, shape := range []struct{ slots, queue int }{{1, 0}, {1, 2}, {2, 2}, {4, 3}} {
		// takeAll begins a hold for every slot and returns the functions
		// that end them.
		takeAll := func(t *testing.T, r *gateRig) (holds []func()) {
			for range shape.slots {
				holds = append(holds, r.mustTake(t))
			}
			return holds
		}
		endAll := func(holds []func()) {
			for _, leave := range holds {
				leave()
			}
		}
		for _, at := range []struct {
			name     string
			minSlots int
			set      func(t *testing.T, r *gateRig) (free func())
		}{
			{"open, every slot running", 1, func(t *testing.T, r *gateRig) func() {
				r.freezeAt = 1 << 30
				holds := takeAll(t, r)
				r.wantState(t, shape.slots, shape.slots, gateOpen, 0)
				return func() { endAll(holds) }
			}},
			{"frozen, every slot running", 1, func(t *testing.T, r *gateRig) func() {
				holds := takeAll(t, r)
				r.wantState(t, shape.slots, shape.slots, gateFrozen, 0)
				return func() { endAll(holds) }
			}},
			{"frozen, a slot free", 2, func(t *testing.T, r *gateRig) func() {
				holds := takeAll(t, r)
				holds[0]()
				r.wantState(t, shape.slots-1, shape.slots, gateFrozen, 0)
				return func() { endAll(holds[1:]) }
			}},
			{"collecting", 1, func(t *testing.T, r *gateRig) func() {
				release := r.holdBack(t)
				endAll(takeAll(t, r))
				r.hold.Held(t, "the collection")
				r.wantState(t, 0, shape.slots, gateCollecting, 0)
				return release
			}},
		} {
			if shape.slots < at.minSlots {
				continue
			}
			t.Run(fmt.Sprintf("slots=%d,queue=%d/%s", shape.slots, shape.queue, at.name), func(t *testing.T) {
				t.Parallel()
				r := newGateRig(t, shape.slots, shape.queue)
				free := at.set(t, r)
				running, _, _, _ := r.state()
				var line []*gateCaller
				for {
					_, _, _, waiting := r.state()
					full := running+waiting >= shape.slots+shape.queue
					err := r.probe()
					if full != errors.Is(err, ErrBusy) || !full && !errors.Is(err, context.Canceled) {
						t.Fatalf("with %d running and %d waiting: %v, want ErrBusy where %d are inside at the most (%v)", running, waiting, err, shape.slots+shape.queue, full)
					}
					if full {
						break
					}
					line = append(line, r.arrive(t.Context()))
					r.queued(t, waiting+1)
				}
				if want := shape.slots + shape.queue - running; len(line) != want {
					t.Fatalf("%d callers waited, want %d", len(line), want)
				}
				free()
				finishGateCallers(t, line...)
				r.settle(t)
			})
		}
	}
}

// The function a hold's end is acts once: a second call, or eight at once,
// neither takes running below none nor starts a collection beside a hash
// that runs.
func TestHashGateLeaveActsOnce(t *testing.T) {
	t.Parallel()
	t.Run("a second call", func(t *testing.T) {
		t.Parallel()
		r := newGateRig(t, 2, 0)
		a, b := r.mustTake(t), r.mustTake(t)
		a()
		a()
		r.wantState(t, 1, 2, gateFrozen, 0)
		if n := r.collections.Load(); n != 0 {
			t.Fatalf("%d collections while a hold still ran", n)
		}
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(b)
		}
		wg.Wait()
		r.idle(t, 1)
	})
	t.Run("a late call after the next hold began", func(t *testing.T) {
		t.Parallel()
		r := newGateRig(t, 1, 1)
		first := r.mustTake(t)
		next := r.arrive(t.Context())
		r.queued(t, 1)
		first()
		leave := next.began(t, "the caller that waited")
		first() // its hold ended already
		r.wantState(t, 1, 1, gateFrozen, 0)
		if n := r.collections.Load(); n != 1 {
			t.Fatalf("%d collections, want the 1 of before: a hold ended twice must not collect beside the hash that runs", n)
		}
		leave()
		r.idle(t, 2)
	})
}

// The gate opens however its collection ends: where the collection calls
// runtime.Goexit, and where it panics, which the second case recovers
// itself, since a panic on the gate's goroutine ends the process (runtime.GC
// does not panic: the case shows that the deferred opening runs, and no
// more).
func TestHashGateOpensHoweverTheCollectionEnds(t *testing.T) {
	t.Parallel()
	t.Run("exits", func(t *testing.T) {
		t.Parallel()
		r := newGateRig(t, 1, 1)
		r.collect = runtime.Goexit
		first := r.mustTake(t)
		next := r.arrive(t.Context())
		r.queued(t, 1)
		first()
		next.began(t, "the caller that waited for the collection")()
		r.idle(t, 0, testkit.Every(time.Millisecond))
	})
	t.Run("panics, recovered by the test", func(t *testing.T) {
		t.Parallel()
		// The collection runs on a goroutine of the gate's, where a panic is
		// the process's end once the deferred opening has run; the test runs
		// it where it recovers, from the state the last hold's end leaves.
		r := newGateRig(t, 1, 1)
		r.collect = func() { panic("the collection failed") }
		r.mustTake(t)
		r.mu.Lock()
		r.running = 0
		r.phase = gateCollecting
		r.mu.Unlock()
		func() {
			defer func() {
				if got := recover(); got != "the collection failed" {
					t.Errorf("recovered %v, want the collection's panic", got)
				}
			}()
			r.collectAndOpen()
		}()
		r.idle(t, 0)
		r.collect = func() {}
		r.mustTake(t)() // not stuck
		r.idle(t, 0)
	})
}

// The collection of a gate that no test has replaced forces no collection
// in a test binary: the server's tests open stores that check passwords by
// the hundred, and none of those gates may collect the heap of the whole
// process (collectGarbage). No test of this package forces one, so the
// counter of forced collections stands.
func TestDefaultCollectionIsNothingInATestBinary(t *testing.T) {
	t.Parallel()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range 5 {
		defaultHashGate().collect()
		newHashGate(1, 0).collect()
	}
	runtime.ReadMemStats(&after)
	if n := after.NumForcedGC - before.NumForcedGC; n != 0 {
		t.Fatalf("the default collection of a gate forced %d collections in a test binary, want none", n)
	}
}

// The count that freezes a gate is its factor times its slots, and never
// below its slots.
func TestHashGateFreezeCount(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ slots, factor, want int }{
		{1, 1, 1}, {4, 1, 4}, {4, 2, 8}, {1, 0, 1}, {4, 0, 4}, {2, -3, 2},
	} {
		if got := freezeAfter(c.slots, c.factor); got != c.want {
			t.Errorf("freezeAfter(%d, %d) = %d, want %d", c.slots, c.factor, got, c.want)
		}
	}
	for slots := 1; slots <= maxHashSlots; slots++ {
		g := newHashGate(slots, hashQueue)
		if g.freezeAt != freezeAfter(slots, freezeFactor) || g.freezeAt < slots {
			t.Errorf("a gate of %d slots freezes at %d", slots, g.freezeAt)
		}
	}
	g := defaultHashGate()
	if g.slots != min(runtime.GOMAXPROCS(0), maxHashSlots) || g.queue != hashQueue || g.freezeAt < g.slots {
		t.Errorf("the default gate has %d slots, %d places and freezes at %d", g.slots, g.queue, g.freezeAt)
	}
}

// A store tells the slots and the queue of its gate, the numbers System
// info shows: a slot a processor, four at the most, and eight places
// beside them; the numbers of the gate a store holds, whatever it is.
func TestStorePasswordGate(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	slots, queue := s.PasswordGate()
	if want := min(runtime.GOMAXPROCS(0), maxHashSlots); slots != want || queue != hashQueue {
		t.Errorf("a store's gate has %d slots and %d places, want %d and %d", slots, queue, want, hashQueue)
	}
	s.hashes = newHashGate(2, 16)
	if slots, queue := s.PasswordGate(); slots != 2 || queue != 16 {
		t.Errorf("a store with a gate of 2 and 16 says %d and %d", slots, queue)
	}
}

// Two hundred callers of five holds each, on gates of every shape, all
// finish (no deadlock, no hold lost, a freeze always ends), no more than
// the slots run at once, every collection met the rig's checks, a gate
// collects at least once for each batch of its slots, and it is idle and
// open at the end. The callers inside the gate are bounded by a semaphore
// of its slots plus its places, which the gate never refuses (a caller is
// ErrBusy only where those running and waiting, besides itself, already
// fill it), so a refusal is a failure, and no caller spins on one.
func TestHashGateStress(t *testing.T) {
	t.Parallel()
	for _, shape := range []struct{ slots, queue int }{{1, 1}, {2, 8}, {4, 8}, {4, 0}} {
		t.Run(fmt.Sprintf("slots=%d,queue=%d", shape.slots, shape.queue), func(t *testing.T) {
			t.Parallel()
			const callers, holds = 200, 5
			r := newGateRig(t, shape.slots, shape.queue)
			inside := make(chan struct{}, shape.slots+shape.queue)
			var running, most atomic.Int32
			var wg sync.WaitGroup
			start := time.Now()
			for range callers {
				wg.Go(func() {
					for range holds {
						inside <- struct{}{}
						leave, err := r.take(t.Context())
						if err != nil {
							t.Errorf("a caller with a place in the gate: %v", err)
							<-inside
							return
						}
						now := running.Add(1)
						for m := most.Load(); now > m && !most.CompareAndSwap(m, now); m = most.Load() {
						}
						runtime.Gosched() // the hash
						running.Add(-1)
						leave()
						<-inside
					}
				})
			}
			finished := make(chan struct{})
			go func() { wg.Wait(); close(finished) }()
			testkit.Eventually(t, "the callers to finish", func() bool {
				select {
				case <-finished:
					return true
				default:
					return false
				}
			}, testkit.For(10*time.Second))
			elapsed := time.Since(start)
			r.settle(t)
			if m := int(most.Load()); m < 1 || m > shape.slots {
				t.Errorf("%d hashes at once, want 1 to %d", m, shape.slots)
			}
			if n := int(r.begun.Load()); n != callers*holds {
				t.Errorf("%d holds began, want %d", n, callers*holds)
			}
			if n, want := int(r.collections.Load()), (callers*holds+shape.slots-1)/shape.slots; n < want {
				t.Errorf("%d collections for %d holds, want %d at the least: a collection after every %d holds", n, callers*holds, want, shape.slots)
			}
			t.Logf("%d collections, %v", r.collections.Load(), elapsed)
		})
	}
}

// Every call that hashes takes one hold, and none takes a second inside
// it: a gate of one slot and no queue would refuse it (ErrBusy), and a
// frozen one would wait for itself. A check that matches a stale hash,
// which hashes the password again in its hold, is one hold and one
// collection, as a check of a name that is not there is, whose first one
// makes the dummy hash too.
func TestPasswordCallsTakeOneHold(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := t.Context()
	s.hashes = newHashGate(1, 0)
	var collected atomic.Int32
	s.hashes.collect = func() { collected.Add(1) }
	var holds int32
	oneMore := func() {
		holds++
		testkit.Eventually(t, "the collection of the hold", func() bool { return collected.Load() == holds })
	}

	anna, err := s.AddUser(ctx, User{Name: "anna", Role: RoleViewer}, "correct horse", 0)
	if err != nil {
		t.Fatal(err)
	}
	oneMore()
	if err := s.CheckPassword(ctx, "anna", "wrong"); !errors.Is(err, ErrBadPassword) {
		t.Fatalf("a wrong password: %v", err)
	}
	oneMore()
	if err := s.CheckPassword(ctx, "nobody", "wrong"); !errors.Is(err, ErrBadPassword) {
		t.Fatalf("a name that is not there: %v", err)
	}
	oneMore()
	old, err := hashWith("correct horse", 1, 1024, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, old, anna.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckPassword(ctx, "anna", "correct horse"); err != nil {
		t.Fatalf("a stale hash whose password matches: %v", err)
	}
	oneMore()
	var fresh string
	if err := s.db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE id = ?`, anna.ID).Scan(&fresh); err != nil || stale(fresh) {
		t.Fatalf("the stale hash after the check: %q, %v", fresh, err)
	}
	if err := s.SetPassword(ctx, "anna", "another horse", 0); err != nil {
		t.Fatal(err)
	}
	oneMore()
}
