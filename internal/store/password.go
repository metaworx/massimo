// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Passwords are hashed with argon2id (docs/store.md section 6) and
// stored as PHC strings, which carry the parameters, so that a release
// can change them and verify the old hashes meanwhile.

import (
	"container/list"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"golang.org/x/crypto/argon2"
)

// The parameters of a new hash: OWASP's argon2id configuration of
// 19 MiB, two passes and one lane, which a Raspberry Pi 1 computes in
// about 60 % of the time the library's 64 MiB and one pass took, with
// a 16-byte salt and a 32-byte key.
const (
	argonTime    = 2
	argonMemory  = 19 * 1024 // KiB
	argonThreads = 1
	argonKeyLen  = 32
	argonSaltLen = 16
)

// The largest parameters a stored hash may ask for: a row beyond them
// is refused rather than allocated. A release that raises the
// parameters above them raises these first.
const (
	maxArgonMemory  = 256 * 1024 // KiB
	maxArgonTime    = 16
	maxArgonThreads = 16
)

// How many hashes run at once: one a core, at most maxHashSlots, so
// that a box holds at most that many times argonMemory for passwords,
// whatever arrives; hashQueue more wait for a slot, and any beyond
// them are ErrBusy.
const (
	maxHashSlots = 4
	hashQueue    = 8
)

// freezeFactor times the slots is how many holds a gate lets begin
// between two collections of the memory of the finished hashes, and so
// how many states a box holds for passwords beyond the running ones,
// whatever arrives (hashGate).
const freezeFactor = 1

// ErrBusy is the error of a password check or hash that found the gate
// full: as many callers running and waiting as there are slots and queue
// places (hashGate); or of a check whose read of the user waited longer
// than userReadWait for the database (CheckPassword); the caller asks to
// try again shortly.
var ErrBusy = errors.New("store: too many password checks at once")

// argonKey computes an argon2id key; the tests replace it to count and
// slow the calls.
var argonKey = argon2.IDKey

// hashGate bounds the argon2id computations running at once and the
// callers waiting for one, which it serves in the order they came, and
// keeps the memory of the finished computations from piling up.
//
// The state of a hash, argonMemory, is garbage once the hash has
// finished. On a 32-bit ARM the collector keeps it all the same where a
// collection meets a goroutine that asynchronous preemption stopped in
// the middle of a hash: it scans that goroutine's stack conservatively,
// and a random word of the state looks like a pointer to a dead one. A
// collection that runs while no hash does meets no such goroutine and
// frees them. A flooded gate with several slots never drains, though, so
// a gate does not wait for that: after freezeAt holds have begun since
// the last collection it freezes, begins none, lets the running ones
// finish, collects with none running and opens again; and it collects
// whenever it drains. The memory a box holds for passwords is then its
// base plus about freezeAt states, whatever the load. A hold is one
// hash's, but a CheckPassword that rehashes runs two argon2 calls in its
// one hold, so started counts holds and the worst case is twice that.
// A slot that frees up while the gate is frozen stays free until the
// collection has run, and one slot makes a collection after every hash,
// which is meant: a hash takes seconds on a Raspberry Pi 1, a collection
// about 50 ms.
//
// A hold is the time from enter to its leave, and takes in what its caller
// does under it: CheckPassword's SELECT of the user, and the UPDATE of a
// rehash, run inside its hold, so that a slow database keeps a frozen gate
// shut until they end. The user's read has its own deadline, userReadWait,
// after which the hold ends and the caller gets ErrBusy, so that a stalled
// database holds the gate for that long at most; the rehash's write has
// none. The state is under mu:
//   - running is the holds now, at most slots;
//   - started is the holds begun since the last collection;
//   - phase says whether a hold may begin: gateOpen yes; gateFrozen no,
//     freezeAt have begun and the running ones are to finish;
//     gateCollecting no, none runs and the collection does;
//   - waiters are the callers that wait to begin a hold, oldest first.
//
// A hold begins at once only where the gate is open, a slot is free and
// no one waits; otherwise its caller waits at the end of the queue. Each
// time a hold may begin, after one has ended with others still running
// and after the gate has opened, the queue's head is given it, then the
// next, while the gate is open and a slot is free: a newcomer never
// passes a caller that waits, which a legitimate sign-in behind a flood
// would otherwise lose again and again. A caller whose context ends
// leaves the queue, or gives back the hold it was just given; none is
// lost either way.
//
// The last hold to end shuts the gate and hands the collection to a
// goroutine of the gate's own, the only one it starts, so that the request
// that ended the hold is answered at once. The gate stays shut, with none
// running, until the collection has ended, and then opens, however it
// ended, a runtime.Goexit included. runtime.GC does not panic, and a panic
// on that goroutine would end the process all the same. The callers that
// arrive meanwhile wait for the collection, as they do for a freeze. A hold
// never calls enter again: it would wait for the gate its own hash keeps
// frozen. The collection is a field, collectGarbage unless a test replaces
// it.
//
// ErrBusy is where running plus waiting is slots plus queue or more as a
// caller arrives, frozen or not. So up to slots plus queue minus running
// callers wait while the gate is frozen or collecting, a caller can be
// refused while a slot is free, and the gate never holds more callers
// than that.
type hashGate struct {
	slots    int // the holds at once, at least 1
	queue    int // the callers beyond the slots that may wait
	freezeAt int // the gate freezes once this many holds have begun since a collection; at least slots

	// collect frees the memory of the finished hashes, with none running
	// and none able to begin; the tests replace it.
	collect func()

	// waiting is len(waiters), written under mu only; the tests read it
	// without.
	waiting atomic.Int32

	mu      sync.Mutex
	running int
	started int
	phase   gatePhase
	waiters list.List // of *hashWaiter, oldest first
}

// A gatePhase says whether a hold of the gate may begin.
type gatePhase int

const (
	gateOpen gatePhase = iota
	gateFrozen
	gateCollecting
)

// A hashWaiter is a caller of enter that waits for its hold: ready is
// closed when it has been given one, and elem is its place in the queue,
// nil once it is not in it.
type hashWaiter struct {
	elem  *list.Element
	ready chan struct{}
}

// freezeAfter is how many holds begin between two collections of a gate
// of slots slots: factor times the slots, never fewer than the slots.
func freezeAfter(slots, factor int) int { return max(factor*slots, slots) }

// collectGarbage is the collection of a gate that no test has replaced: a
// full runtime.GC, and nothing in a test binary. The server's tests open
// stores that check passwords by the hundred, and each drained gate would
// collect the whole heap of the process, which costs more under the race
// detector and in the emulated armv6 job than the checks do; the tests of
// the gate itself put a collection of their own in the field, so its phases
// and its order stay tested. testing.Testing is the standard library's
// question for this, and the import registers no flag: the testing
// package's flags are made by a test binary's own main.
func collectGarbage() {
	if testing.Testing() {
		return
	}
	runtime.GC()
}

func newHashGate(slots, queue int) *hashGate {
	return &hashGate{slots: slots, queue: queue, freezeAt: freezeAfter(slots, freezeFactor), collect: collectGarbage}
}

// defaultHashGate is the gate of a store: a slot a core, at most
// maxHashSlots, and hashQueue waiting.
func defaultHashGate() *hashGate {
	return newHashGate(min(runtime.GOMAXPROCS(0), maxHashSlots), hashQueue)
}

// PasswordGate tells how many password checks the store's gate runs at
// once, slots, and how many callers beyond them it lets wait, queue: a
// caller that finds slots plus queue running and waiting is refused
// (ErrBusy). System info shows both.
func (s *Store) PasswordGate() (slots, queue int) { return s.hashes.slots, s.hashes.queue }

// enter takes a hold of the gate, waiting for it behind those who came
// first, and returns the function that gives it back, which acts once
// however often it is called: ErrBusy when the gate is full, the
// context's error when it ends first.
func (g *hashGate) enter(ctx context.Context) (func(), error) {
	g.mu.Lock()
	if g.waiters.Len() == 0 && g.mayBegin() {
		g.begin()
		g.mu.Unlock()
		return g.leaveOnce(), nil
	}
	if g.running+g.waiters.Len() >= g.slots+g.queue {
		g.mu.Unlock()
		return nil, ErrBusy
	}
	w := &hashWaiter{ready: make(chan struct{})}
	w.elem = g.waiters.PushBack(w)
	g.waiting.Add(1)
	g.mu.Unlock()
	select {
	case <-w.ready:
	case <-ctx.Done():
		g.mu.Lock()
		if w.elem != nil {
			g.waiters.Remove(w.elem)
			w.elem = nil
			g.waiting.Add(-1)
			g.mu.Unlock()
			return nil, fmt.Errorf("store: password check: %w", ctx.Err())
		}
		// Given the hold in the meantime.
		g.mu.Unlock()
	}
	leave := g.leaveOnce()
	if err := ctx.Err(); err != nil {
		// A hash for a caller that is gone is work wasted: the hold ends
		// before a hash began in it, whichever of the two the select saw.
		leave()
		return nil, fmt.Errorf("store: password check: %w", err)
	}
	return leave, nil
}

// mayBegin reports whether a hold may begin now, if no one waits before
// it; g.mu is held.
func (g *hashGate) mayBegin() bool { return g.phase == gateOpen && g.running < g.slots }

// begin counts a hold; the freezeAt-th since the last collection shuts
// the gate behind it. g.mu is held.
func (g *hashGate) begin() {
	g.running++
	g.started++
	if g.started >= g.freezeAt {
		g.phase = gateFrozen
	}
}

// give begins a hold for each caller at the head of the queue, in order,
// while one may; g.mu is held.
func (g *hashGate) give() {
	for g.mayBegin() {
		e := g.waiters.Front()
		if e == nil {
			return
		}
		w := g.waiters.Remove(e).(*hashWaiter)
		w.elem = nil
		g.waiting.Add(-1)
		g.begin()
		close(w.ready)
	}
}

// leaveOnce returns the function that ends one hold, once: a second call
// of it does nothing, so it can neither take running below none nor start
// a collection beside a hash that runs.
func (g *hashGate) leaveOnce() func() {
	var left atomic.Bool
	return func() {
		if left.CompareAndSwap(false, true) {
			g.leave()
		}
	}
}

// leave ends a hold. With others still running, the queue's head may
// have a hold now; the last to end shuts the gate and has the collection
// run.
func (g *hashGate) leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.running--
	if g.running > 0 {
		g.give()
		return
	}
	g.phase = gateCollecting
	go g.collectAndOpen()
}

// collectAndOpen runs the collection and then opens the gate, which it
// does however the collection ends: a deferred call runs where the
// collection returns, calls runtime.Goexit or panics, though a panic that
// nothing recovers ends the process after it.
func (g *hashGate) collectAndOpen() {
	defer g.open()
	g.collect()
}

// open ends a collection: the count begins again and the queue's callers
// go on.
func (g *hashGate) open() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.started = 0
	g.phase = gateOpen
	g.give()
}

// hashPassword hashes a password in a slot of the store's gate.
func (s *Store) hashPassword(ctx context.Context, password string) (string, error) {
	leave, err := s.hashes.enter(ctx)
	if err != nil {
		return "", err
	}
	defer leave()
	return HashPassword(password)
}

// HashPassword returns the argon2id hash of password as a PHC string.
func HashPassword(password string) (string, error) {
	return hashWith(password, argonTime, argonMemory, argonThreads)
}

// hashWith hashes with the parameters given; HashPassword's, or old
// ones for the tests.
func hashWith(password string, time, memory uint32, threads uint8) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("store: salt: %w", err)
	}
	key := argonKey([]byte(password), salt, time, memory, threads, argonKeyLen)
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memory, time, threads, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// phc is a parsed argon2id PHC string.
type phc struct {
	memory, time uint32
	threads      uint8
	salt, key    []byte
}

// minSaltLen is the shortest salt a stored hash may have: the PHC
// string format's minimum; HashPassword makes argonSaltLen.
const minSaltLen = 8

// parseHash reads a PHC string of argon2id; false for an empty or
// malformed one, one of another argon2 version than the one computed
// here, one with a salt shorter than minSaltLen, or one whose parameters
// exceed the ceiling.
func parseHash(hash string) (phc, bool) {
	var h phc
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v="+strconv.Itoa(argon2.Version) {
		return h, false
	}
	for _, kv := range strings.Split(parts[3], ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return h, false
		}
		n, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return h, false
		}
		switch k {
		case "m":
			h.memory = uint32(n)
		case "t":
			h.time = uint32(n)
		case "p":
			if n > maxArgonThreads {
				return h, false
			}
			h.threads = uint8(n)
		}
	}
	if h.memory == 0 || h.time == 0 || h.threads == 0 || h.memory > maxArgonMemory || h.time > maxArgonTime {
		return h, false
	}
	enc := base64.RawStdEncoding
	var err error
	if h.salt, err = enc.DecodeString(parts[4]); err != nil || len(h.salt) < minSaltLen {
		return h, false
	}
	if h.key, err = enc.DecodeString(parts[5]); err != nil || len(h.key) == 0 {
		return h, false
	}
	return h, true
}

// stale reports whether a hash that parses was made with parameters
// other than a new hash's.
func stale(hash string) bool {
	h, ok := parseHash(hash)
	return ok && (h.memory != argonMemory || h.time != argonTime || h.threads != argonThreads || len(h.key) != argonKeyLen || len(h.salt) != argonSaltLen)
}

// VerifyPassword reports whether password matches the PHC string hash;
// an empty or malformed hash, or one beyond the ceiling, never matches.
func VerifyPassword(hash, password string) bool {
	h, ok := parseHash(hash)
	if !ok {
		return false
	}
	got := argonKey([]byte(password), h.salt, h.time, h.memory, h.threads, uint32(len(h.key)))
	return subtle.ConstantTimeCompare(got, h.key) == 1
}

var (
	dummyOnce sync.Once
	dummyHash string
)

// DummyVerify spends the time a password check costs, for a login of a
// user that does not exist or has no password, so that the answer's
// timing does not say which.
func DummyVerify(password string) {
	dummyOnce.Do(func() { dummyHash, _ = HashPassword("massimo") })
	VerifyPassword(dummyHash, password)
}

// ErrBadPassword is the error of a wrong or missing password.
var ErrBadPassword = errors.New("store: wrong password")
