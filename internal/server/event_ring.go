// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"strconv"
	"strings"
	"time"
)

// replaySize is how many of its events a stream's ring keeps for a
// reconnecting stream: about a quarter of an hour of a busy house.
const replaySize = 1024

// eventRing numbers the events of a stream and keeps the last replaySize
// of them, for a client that reconnects with the last id it read: a
// Cube's runtime has one (resume.go), and the server one for the heating
// units (unit_events.go). Its owner holds its own lock around every use.
type eventRing[T any] struct {
	// epoch names the ring's start, so that an id from before it is told
	// apart; seq is the number of the newest event.
	epoch  string
	seq    uint64
	replay []T
}

// newEpoch names a ring's start for its stream ids.
func newEpoch() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}

// streamID is the id a stream writes for the event of the number seq.
func (r *eventRing[T]) streamID(seq uint64) string {
	return r.epoch + "-" + strconv.FormatUint(seq, 10)
}

// next numbers a new event, which keep is then handed.
func (r *eventRing[T]) next() uint64 {
	r.seq++
	return r.seq
}

// keep adds the event numbered last to the ring, and drops the oldest of a
// full one.
func (r *eventRing[T]) keep(v T) {
	r.replay = append(r.replay, v)
	if len(r.replay) > replaySize {
		r.replay = r.replay[len(r.replay)-replaySize:]
	}
}

// after returns the events after the stream id last, oldest first, and
// whether the ring still holds all of them: false for an id of another
// epoch, one not issued yet, a malformed one, or one whose successors the
// ring has dropped.
func (r *eventRing[T]) after(last string) ([]T, bool) {
	epoch, num, ok := strings.Cut(last, "-")
	if !ok || epoch != r.epoch {
		return nil, false
	}
	seq, err := strconv.ParseUint(num, 10, 64)
	if err != nil || seq > r.seq {
		return nil, false
	}
	oldest := r.seq - uint64(len(r.replay)) + 1 // the ring's first event
	if seq+1 < oldest {
		return nil, false
	}
	return r.replay[seq+1-oldest:], true
}
