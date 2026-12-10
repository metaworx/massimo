// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import "sync"

// stepCount counts the steps of a watch that the tests wait for: a step
// is counted once its events are out, through emit, so that a test that
// saw the count has the step's events in the log's reach. A count taken
// before the emit lets the test read the log in the gap between the two.
// It has its own mutex, so that the step's emit never runs under the
// watch's.
type stepCount struct {
	mu sync.Mutex
	c  int
}

// done counts a step; the caller has emitted its events.
func (s *stepCount) done() {
	s.mu.Lock()
	s.c++
	s.mu.Unlock()
}

// n is how many steps are counted.
func (s *stepCount) n() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.c
}
